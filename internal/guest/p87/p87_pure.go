//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86"
	"math"
	"unsafe"
)

func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, I, J, ah, ai, aj, ak, al, am, an, ao, ap, d, q, x, h int32
	var aq, ar, y, as, z, l, at, i, K, r, au, L, N, s, av, O int32
	var aw, P, A, Q, ax, ay, az, aA, aB, aC, aD, e, R, B, C, j int32
	var aE, aF, D, aG, E, n, aH, k, S, t, aI, T, U, u, aJ, V int32
	var aK, W, F, X, aL, aM, aN, aO, aP, aQ, aR, f, G, Y, Z, aa int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, b, ab, o, ac, ad int32
	var ae, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, c, p, be, H int32
	var af, bf, bg, bh, bi, bj, bk, bl, bm, bn, g, v, w int32
	_, _, _, _, _, _ = ar, as, at, aF, aG, aH
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ag + -23 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	default:
		w = l1
	}
e:
	return w
p:
	be = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = Fn110(m, l0, be, l2)
	a = m.M
	if H != 0 {
		goto t
	}
	return 0
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = 20
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	if ac != 0 {
		goto u
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a9, 16913400)
	a = m.M
	p = a8
a:
	return p
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = 20
	aS = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if Y != 0 {
		goto v
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aY, 16789993)
	a = m.M
	o = aX
b:
	return o
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(j) < 1073741825 {
		goto w
	}
	aF = Fn4137(m)
	a = m.M
	k = 0
f:
	if k == 0 {
		goto c
	}
	if j < 1 {
		F = k
		goto j
	}
	S = j
	t = 8
x:
	aI = *(*int32)(unsafe.Add(a, uint32(C+t)))
	T = Fn110(m, l0, aI, l2)
	a = m.M
	if T == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+t))) = T
	U = S + -1
	if U != 0 {
		S = U
		t = t + 4
		goto x
	}
	F = k
j:
	X = 20
	aL = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if l2 != 0 {
		goto y
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aR, 16788597)
	a = m.M
	G = aQ
k:
	return G
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(h) < 1073741825 {
		goto z
	}
	ar = Fn4137(m)
	a = m.M
	i = 0
g:
	if i == 0 {
		goto d
	}
	if h < 1 {
		A = i
		goto l
	}
	K = h
	r = 8
A:
	au = *(*int32)(unsafe.Add(a, uint32(x+r)))
	L = Fn110(m, l0, au, l2)
	a = m.M
	if L == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i+r))) = L
	N = K + -1
	if N != 0 {
		K = N
		r = r + 4
		goto A
	}
	A = i
l:
	Q = 20
	ax = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	az = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if l2 != 0 {
		goto B
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aD, 16925190)
	a = m.M
	B = aC
m:
	return B
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = 20
	ah = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if I != 0 {
		goto C
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, an, 16922581)
	a = m.M
	q = am
h:
	return q
C:
	if l2 == 0 {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, ap, 16922548)
		a = m.M
		q = ao
		goto h
	}
	d = Fn4698(m, al, 36)
	a = m.M
	if d == 0 {
		q = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 26
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+28))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ai
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+4))) = I
	q = d
	goto h
d:
	s = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if O == s {
		P = s
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aw
D:
	if P != 0 {
		w = s
		goto e
	}
	A = s
	goto l
z:
	if h != 0 {
		goto E
	}
	y = 0
F:
	if !(uint32(y) < 4294967284) {
		as = Fn4137(m)
		a = m.M
		i = 0
		goto g
	}
	z = y + 12
	l = Fn4698(m, aq, z)
	a = m.M
	if l != 0 {
		goto G
	}
	at = Fn4137(m)
	a = m.M
	i = 0
	goto g
E:
	y = h<<2 + -4
	goto F
G:
	if z == 0 {
		goto H
	}
	base.MemoryFill(m, l, int32(0), z)
H:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	i = l
	goto g
B:
	e = Fn4698(m, aB, 36)
	a = m.M
	if e == 0 {
		B = 0
		goto m
	}
	R = 28
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aA
	*(*int32)(unsafe.Add(a, uint32(e+R))) = az
	*(*int32)(unsafe.Add(a, uint32(e+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(e+4))) = A
	B = e
	goto m
c:
	u = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if V == u {
		W = u
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aK
I:
	if W != 0 {
		w = u
		goto e
	}
	F = u
	goto j
w:
	if j != 0 {
		goto J
	}
	D = 0
K:
	if !(uint32(D) < 4294967284) {
		aG = Fn4137(m)
		a = m.M
		k = 0
		goto f
	}
	E = D + 12
	n = Fn4698(m, aE, E)
	a = m.M
	if n != 0 {
		goto L
	}
	aH = Fn4137(m)
	a = m.M
	k = 0
	goto f
J:
	D = j<<2 + -4
	goto K
L:
	if E == 0 {
		goto M
	}
	base.MemoryFill(m, n, int32(0), E)
M:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n + 8
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	k = n
	goto f
y:
	f = Fn4698(m, aP, 36)
	a = m.M
	if f == 0 {
		G = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 27
	*(*int32)(unsafe.Add(a, uint32(f+32))) = aO
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(f+24))) = aM
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aL
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(f+4))) = F
	G = f
	goto k
v:
	if Z == 0 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, a0, 16790033)
		a = m.M
		o = aZ
		goto b
	}
	if l2 == 0 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, a2, 16789955)
		a = m.M
		o = a1
		goto b
	}
	b = Fn4698(m, aW, 36)
	a = m.M
	if b == 0 {
		o = 0
		goto b
	}
	ab = 24
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+4))) = Y
	o = b
	goto b
u:
	if ad == 0 {
		ba = 0
		bb = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bb, 16913361)
		a = m.M
		p = ba
		goto a
	}
	if l2 == 0 {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bd, 16913323)
		a = m.M
		p = bc
		goto a
	}
	c = Fn4698(m, a7, 36)
	a = m.M
	if c == 0 {
		p = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	*(*int32)(unsafe.Add(a, uint32(c+32))) = a6
	*(*int32)(unsafe.Add(a, uint32(c+28))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a4
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ac
	p = c
	goto a
t:
	af = 20
	bf = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if H != 0 {
		goto N
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bl, 16951008)
	a = m.M
	v = bk
i:
	w = v
	goto e
N:
	if l2 == 0 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bn, 16950972)
		a = m.M
		v = bm
		goto i
	}
	g = Fn4698(m, bj, 36)
	a = m.M
	if g == 0 {
		v = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	*(*int32)(unsafe.Add(a, uint32(g+32))) = bi
	*(*int32)(unsafe.Add(a, uint32(g+28))) = bh
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bg
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bf
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g+4))) = H
	v = g
	goto i
}
func Fn236(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, b, w, x, f, l, y, z, ao, A, B, C, D, ap, aq, E int32
	var ar, F, G, as, at, au, H, av, aw, I, g, ax, J, ay, az, K int32
	var o, L, aA, h, aB, aC, N, aD, aE, O, aF, aG, P, aH, Q, aI int32
	var R, aJ, aK, aL, p, aM, S, aN, T, U, q, V, r, aO, s, W int32
	var t, X, Y, i, Z, aP, aa, ab, aQ, aR, aS, aT, aU, c, n, aV int32
	var j, aW, aX, aY, aZ, k, a0, ac, a1, ad, a2, ae, a3, af, a4, a5 int32
	var ag, a6, ah, u, v, a7, e, ai, a8, aj, a9, ak, ba, al, bb, bc int32
	var am, bd, be, d int32
	an = m.G0
	b = an - 16
	m.G0 = b
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq == 0 {
		goto m
	}
	E = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + -1
	d = 0
a:
	m.G0 = b + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ap, 16915269)
	a = m.M
	goto d
l:
	l = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(f+788)))
	z = 8192
	if uint32(y+z) < uint32(l) {
		D = 0
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if ao != 0 {
		B = 1
		C = y
		goto o
	}
	Fn3722(m, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f+788)))
	B = base.B2i32(uint32(l) <= uint32(A+z))
	C = A
o:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(l))
n:
	m.G0 = l
	if D == 0 {
		goto d
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if G != as {
		H = G
		goto p
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = au
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+H<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if I == 0 {
		goto e
	}
	g = I
r:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax != 1143 {
		goto s
	}
	J = 8
	ay = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(l0+J))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b+F))) = az
	o = 1
f:
	if o == 0 {
		goto t
	}
	L = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + -1
u:
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = be
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != aB {
		goto g
	}
	aC = Fn64(m, l0)
	a = m.M
	if -1 < aC {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + -1
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = -1
	goto f
e:
	o = 0
	goto f
s:
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if K != 0 {
		g = K
		goto r
	}
	goto e
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		O = l0 + 88
		aF = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(O))) = aF + -1
		d = 0
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aG+h<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(P+16)))
	Q = 12
	aI = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if R != aJ {
		p = R
		goto v
	}
	aK = Fn64(m, l0)
	a = m.M
	if aK < 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aL
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aM+p<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if aN != 598 {
		T = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	T = S
x:
	U = T
y:
	if U == 0 {
		goto h
	}
	q = Fn237(m, l0)
	a = m.M
	if q == 0 {
		goto h
	}
	V = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < V {
		i = V
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + aO + -4
	W = r
z:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(X+-4) < 3 {
		goto A
	}
	if X != 0 {
		i = t
		goto i
	}
A:
	Y = W + -1
	if 0 < Y {
		s = s + -4
		W = Y
		goto z
	}
	i = t
i:
	if i != 0 {
		goto B
	}
	Z = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + -1
	d = 0
	goto a
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, a7, 16)
	a = m.M
	if e != 0 {
		goto C
	}
D:
	am = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + -1
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 == 0 {
		goto E
	}
	ag = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + -1
	d = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = 0
	goto y
B:
	aa = 5
	ab = 20
	aQ = *(*int32)(unsafe.Add(a, uint32(i+ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	if q != 0 {
		goto F
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aU, 16796366)
	a = m.M
	n = aT
j:
	aV = m.G0
	j = aV - 16
	m.G0 = j
	if n != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
k:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if k == 0 {
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 == 0 {
		v = k
		goto b
	}
H:
	ac = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ad == ac {
		ae = ac
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a2
I:
	if ae != 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = a3
	goto b
F:
	c = Fn4698(m, aS, 36)
	a = m.M
	if c == 0 {
		n = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aI
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	n = c
	goto j
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if aa <= aW {
		k = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 16916939
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = Fn88(m, l0, aY, aX, 16867267, j)
	a = m.M
	k = aZ
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	af = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + -1
	d = 0
	goto a
E:
	ah = Fn237(m, l0)
	a = m.M
	if ah != 0 {
		u = ah
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	u = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = u
	goto b
C:
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(e+ai))) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	aj = a8 + h<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 28
	ba = *(*int32)(unsafe.Add(a, uint32(a9+ak)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ba
	*(*int32)(unsafe.Add(a, uint32(e))) = 1143
	al = 8
	bb = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	*(*int32)(unsafe.Add(a, uint32(e+al))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(bc+ak))) = e
	goto D
}
func Fn246(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, d, h, u, v, am, w, x, y, z, an, i, ao, e, ap int32
	var aq, ar, as, A, at, au, av, aw, B, ax, ay, az, k, aA, C, aB int32
	var D, E, aC, aD, F, G, f, j, H, I, aE, J, K, L, N, aF int32
	var aG, O, l, aH, aI, aJ, n, aK, P, aL, Q, R, S, aM, T, aN int32
	var U, aO, V, aP, W, X, aQ, Y, aR, aS, Z, aa, o, aT, p, ab int32
	var q, ac, ad, g, ae, aU, aV, aW, b, aX, af, aY, ag, aZ, ah, a0 int32
	var r, a1, ai, a2, aj, a3, ak, c, al, a4 int32
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		c = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != ap {
		goto f
	}
	aq = Fn64(m, l0)
	a = m.M
	if -1 < aq {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	c = 0
a:
	al = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, an, 16915269)
	a = m.M
	goto e
m:
	h = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(d+788)))
	v = 8192
	if uint32(u+v) < uint32(h) {
		z = 0
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if am != 0 {
		x = 1
		y = u
		goto p
	}
	Fn3722(m, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d+788)))
	x = base.B2i32(uint32(h) <= uint32(w+v))
	y = w
p:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(h))
o:
	m.G0 = h
	if z == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(as+e<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(A+16)))
	au = *(*int32)(unsafe.Add(a, uint32(A+12)))
	av = Fn165(m, l0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != ax {
		k = B
		goto q
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = az
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aA+k<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB != 11 {
		D = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	D = C
s:
	E = D
t:
	if E == 0 {
		goto u
	}
	aC = Fn165(m, l0)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		goto c
	}
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = i
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		c = i
		goto a
	}
	r = Fn171(m, l0)
	a = m.M
	if r == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 == 0 {
		c = r
		goto a
	}
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if aj == ai {
		ak = ai
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a3
x:
	if ak == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = 0
	goto t
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto i
	}
	O = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aH {
		n = l
		goto y
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aJ
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if aL != 11 {
		Q = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	Q = P
A:
	R = Q
B:
	if R == 0 {
		goto j
	}
	S = Fn165(m, l0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto j
	}
	if S == 0 {
		goto C
	}
	T = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + -1
	Z = S
D:
	aa = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o+-1 < aa {
		g = aa
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o<<2 + aT + -4
	ab = o
E:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ac+-4) < 3 {
		goto F
	}
	if ac != 0 {
		g = q
		goto k
	}
F:
	ad = ab + -1
	if 0 < ad {
		p = p + -4
		ab = ad
		goto E
	}
	g = q
k:
	if g == 0 {
		c = i
		goto a
	}
	ae = 20
	aU = *(*int32)(unsafe.Add(a, uint32(g+ae)))
	aV = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	b = Fn4698(m, aW, 36)
	a = m.M
	if b == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 29
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+24))) = at
	*(*int32)(unsafe.Add(a, uint32(b+20))) = au
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+4))) = av
G:
	if b == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX == 0 {
		c = b
		goto a
	}
H:
	af = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ag == af {
		ah = af
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aZ
I:
	if ah == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aF, 16915269)
	a = m.M
	goto h
v:
	j = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(f+788)))
	I = 8192
	if uint32(H+I) < uint32(j) {
		N = 0
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aE != 0 {
		K = 1
		L = H
		goto K
	}
	Fn3722(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f+788)))
	K = base.B2i32(uint32(j) <= uint32(J+I))
	L = J
K:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(j))
J:
	m.G0 = j
	if N == 0 {
		goto h
	}
	goto g
l:
	Y = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + -1
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto c
	}
	Z = 0
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	goto l
i:
	X = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + -1
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto B
C:
	U = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if V == U {
		W = U
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aP
L:
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto b
}
func Fn326(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, g, B, C, h, n, D, E, aO, F, G, H, I, aP, i, aQ int32
	var o, aR, aS, aT, aU, J, aV, K, aW, L, aX, aY, aZ, q, a0, N int32
	var a1, O, P, Q, a2, R, r, a3, s, S, t, T, U, j, V, a4 int32
	var a5, a6, c, a7, W, a8, X, a9, Y, ba, bb, Z, aa, k, p, ab int32
	var ac, bc, ad, ae, af, ag, bd, be, ah, bf, bg, bh, u, bi, ai, bj int32
	var aj, ak, v, f, l, bk, d, al, am, an, w, ao, x, ap, bl, aq int32
	var ar, as, y, at, z, au, bm, av, aw, ax, bn, bo, ay, b, az, bp int32
	var aA, bq, aB, aC, br, aD, bs, bt, bu, bv, A, aE, aF, aG, aH, bw int32
	var aI, bx, aJ, by, aK, aL, bz, e, aM, bA int32
	_ = bw
	aN = m.G0
	g = aN - 16
	m.G0 = g
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		e = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aR {
		goto h
	}
	aS = Fn64(m, l0)
	a = m.M
	if -1 < aS {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	e = 0
b:
	aM = l0 + 88
	bA = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bA + -1
	m.G0 = g + 16
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aP, 16915269)
	a = m.M
	goto g
p:
	n = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(n) {
		I = 0
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aO != 0 {
		G = 1
		H = D
		goto s
	}
	Fn3722(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(n) <= uint32(F+E))
	H = F
s:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(n))
r:
	m.G0 = n
	if I == 0 {
		goto g
	}
	goto f
h:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aU+o<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(J+16)))
	K = 12
	aW = *(*int32)(unsafe.Add(a, uint32(J+K)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	if L != aX {
		q = L
		goto t
	}
	aY = Fn64(m, l0)
	a = m.M
	if aY < 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aZ
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(a0+q<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 != 634 {
		O = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	O = N
v:
	P = O
w:
	if P == 0 {
		goto e
	}
	Q = Fn348(m, l0)
	a = m.M
	if Q == 0 {
		goto e
	}
	a2 = Fn66(m, 1, 30, l0)
	a = m.M
	if a2 == 0 {
		goto e
	}
	R = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < R {
		j = R
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + a3 + -4
	S = r
x:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(T+-4) < 3 {
		goto y
	}
	if T != 0 {
		j = t
		goto j
	}
y:
	U = S + -1
	if 0 < U {
		s = s + -4
		S = U
		goto x
	}
	j = t
j:
	if j == 0 {
		e = i
		goto b
	}
	V = 20
	a4 = *(*int32)(unsafe.Add(a, uint32(j+V)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	c = Fn4698(m, a6, 48)
	a = m.M
	if c == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+44))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+40))) = a4
	*(*int32)(unsafe.Add(a, uint32(c+36))) = aV
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+4))) = Q
z:
	if c == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		e = c
		goto b
	}
A:
	W = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if X == W {
		Y = W
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a9
B:
	if Y == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		e = i
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	ba = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ba == 0 {
		e = i
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb != 0 {
		e = i
		goto b
	}
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto C
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto w
l:
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != bf {
		u = ah
		goto D
	}
	bg = Fn64(m, l0)
	a = m.M
	if bg < 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bh
D:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bi+u<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bj != 634 {
		aj = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	aj = ai
F:
	ak = aj
G:
	if ak == 0 {
		goto d
	}
	v = Fn192(m, l0)
	a = m.M
	if v == 0 {
		goto d
	}
	if v == 0 {
		goto a
	}
	f = v
	l = 1
H:
	if l != 1 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bk + -23 {
	case 0, 1, 3:
		goto a
	default:
		b = f
	case 4:
		an = f
		goto m
	case 5:
		as = f
		goto n
	}
c:
	if b != 0 {
		goto J
	}
	az = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aA == az {
		aB = az
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bq
K:
	if aB == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	aI = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aJ == aI {
		aK = aI
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = by
L:
	if aK == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	aL = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bz + -1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bd, 16915269)
	a = m.M
	goto l
C:
	p = m.G0
	ab = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ac = 8192
	if uint32(ab+ac) < uint32(p) {
		ag = 0
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bc != 0 {
		ae = 1
		af = ab
		goto N
	}
	Fn3722(m, k)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ae = base.B2i32(uint32(p) <= uint32(ad+ac))
	af = ad
N:
	ag = ae & base.B2i32(uint32(af+-16384) <= uint32(p))
M:
	m.G0 = p
	if ag == 0 {
		goto l
	}
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto G
J:
	aC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	br = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	bu = Fn142(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	bv = m.G0
	A = bv - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	aE = -5
	if aD == aE {
		goto O
	}
	aF = aD + 1
P:
	aG = -5
	if aC == aG {
		goto Q
	}
	aH = aC + 1
R:
	bw = Fn89(m, l0, bt, bs, aF, br, aH, 16858948, g)
	a = m.M
	m.G0 = A + 16
	goto o
a:
	b = 0
	goto c
S:
	if l != 2 {
		b = d
		goto c
	}
	ax = 8
	bn = *(*int32)(unsafe.Add(a, uint32(d+ax)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ax)))
	if bo != 9 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		f = ay
		l = 2
		goto H
	}
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if y == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at < 1 {
		goto a
	}
	z = y + 8
	au = at
T:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	av = Fn145(m, bm, l)
	a = m.M
	if av != 0 {
		b = av
		goto c
	}
	aw = au + -1
	if aw == 0 {
		goto a
	}
	z = z + 4
	au = aw
	goto T
m:
	w = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if w == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao < 1 {
		goto a
	}
	x = w + 8
	ap = ao
U:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = Fn145(m, bl, l)
	a = m.M
	if aq != 0 {
		b = aq
		goto c
	}
	ar = ap + -1
	if ar == 0 {
		goto a
	}
	x = x + 4
	ap = ar
	goto U
I:
	d = f
V:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 25 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if am == 0 {
		goto a
	}
	d = am
	goto V
W:
	switch al + -16 {
	case 0:
		goto S
	default:
		b = d
		goto c
	case 7, 8, 10:
		goto a
	case 11:
		an = d
		goto m
	case 12:
		as = d
		goto n
	}
O:
	aF = aE
	goto P
Q:
	aH = aG
	goto R
}
func Fn552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, p, b, ah, q, r, s, t, u, v, w, ai, x, y, aj, l int32
	var z, A, B, C, D, E, F, ak, al, G, am, j, d, H, an, n int32
	var I, J, ao, ap, aq, ar, K, as, at, au, f, L, N, g, O, av int32
	var P, aw, Q, ax, R, S, T, ay, az, U, aA, k, e, V, aB, o int32
	var W, X, aC, aD, aE, aF, Y, aG, aH, aI, h, Z, aa, i, ab, aJ int32
	var ac, aK, ad, aL, ae, aM, af, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, c int32
	_, _, _, _, _ = au, aI, aS, aW, a0
	ag = m.G0
	p = 48
	b = ag - p
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(ah+p)))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if r == 0 {
		goto b
	}
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if s != 20199428 {
		c = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, _consts[4])) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
b:
	v = Fn524(m, l0, l1, 8)
	a = m.M
	if v != 20199428 {
		c = v
		goto a
	}
	w = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = 52
	y = *(*int32)(unsafe.Add(a, uint32(ai+x)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	l = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	if A != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	if l == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if B != 0 {
		D = B
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if C == 0 {
		goto e
	}
	D = C
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if F == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if ak == 0 {
		goto i
	}
	al = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	am = m.G0
	j = am - 16
	m.G0 = j
	d = Fn507(m, l1)
	a = m.M
	if d != 0 {
		goto o
	}
	g = -1
f:
	m.G0 = j + 16
	if g != -1 {
		goto p
	}
	O = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if P == O {
		Q = O
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aw
q:
	if Q != 0 {
		c = al
		goto a
	}
p:
	ax = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	c = ax
a:
	m.G0 = b + 48
	return c
j:
	aX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = Fn4103(m, aZ, 17044820, b+16)
	a = m.M
	c = aY
	goto a
i:
	aT = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = Fn4103(m, aV, 17044820, b+32)
	a = m.M
	c = aU
	goto a
e:
	ae = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	af = 12
	aN = *(*int32)(unsafe.Add(a, uint32(aM+af)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+af)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16999278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = Fn4103(m, aR, 17045799, b)
	a = m.M
	c = aQ
	goto a
m:
	if y == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if R == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if T == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(T+132)))
	if ay == 0 {
		goto j
	}
	az = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = m.G0
	k = aA - 16
	m.G0 = k
	e = Fn507(m, l0)
	a = m.M
	if e != 0 {
		goto r
	}
	i = -1
g:
	m.G0 = k + 16
	if i != -1 {
		goto s
	}
	ab = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if ac == ab {
		ad = ab
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aK
t:
	if ad != 0 {
		c = az
		goto a
	}
s:
	aL = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	c = aL
	goto a
o:
	H = Fn1656(m, d)
	a = m.M
	if H != -1 {
		f = H
		goto k
	}
	an = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if I == an {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if J == 0 {
		goto c
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn4118(m, J, ap)
	a = m.M
	if aq == ao {
		goto c
	}
	Fn4109(m, n)
	a = m.M
	if G != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ar&3 == 2 {
		goto v
	}
	K = 2147483647
w:
	f = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		g = f
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		g = f
		goto f
	}
	Fn2144(m, d)
	a = m.M
	g = f
	goto f
c:
	f = -1
	goto k
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	au = Fn4108(m, n, G, 16871016, j)
	a = m.M
	goto c
v:
	K = -2147483648
	goto w
r:
	V = Fn1656(m, e)
	a = m.M
	if V != -1 {
		h = V
		goto l
	}
	aB = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if W == aB {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if X == 0 {
		goto d
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = Fn4118(m, X, aD)
	a = m.M
	if aE == aC {
		goto d
	}
	Fn4109(m, o)
	a = m.M
	if U != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aF&3 == 2 {
		goto y
	}
	Y = 2147483647
z:
	h = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		i = h
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		i = h
		goto g
	}
	Fn2144(m, e)
	a = m.M
	i = h
	goto g
d:
	h = -1
	goto l
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = Fn4108(m, o, U, 16871016, k)
	a = m.M
	goto d
y:
	Y = -2147483648
	goto z
}
func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+l))))
	if J < K {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if U <= T {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, o, I, J, p, c, K, L, g, h, N, q, r, s, t int32
	var u, v, O, w, f, i, j, k, x, y, z, d, P, Q, l, R int32
	var A, S, B, C, T, U, V, D, E, n, F, W, G, b int32
	_, _ = J, Q
	H = m.G0
	e = H - 16
	m.G0 = e
	o = -1
	if o < l1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn4103(m, I, 16937725, e)
	a = m.M
	b = o
a:
	m.G0 = e + 16
	return b
e:
	p = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == l1 {
		b = p
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if !(K < 1) {
		L = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, L, 16946906)
		a = m.M
		b = -1
		goto a
	}
	if l1 != 0 {
		goto f
	}
	g = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 16
	u = s + t
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = u
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = u
	v = 8
	O = *(*int32)(unsafe.Add(a, uint32(s+v)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = O
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+v))) = w
	b = w
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = l1 + f
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(k) < uint32(i-j) {
		goto g
	}
	if uint32(l1) < uint32(int32(uint32(k)>>1)) {
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	b = x
	goto a
b:
	if uint32(d) < 2147483631 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = Fn1132(m, P)
	a = m.M
	b = -1
	goto a
g:
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(k), float64(1.125)), base.F64_convert_i32_u(l1)) != 0 {
		d = l1
		goto b
	}
	y = 3
	if uint32(l1) < 9 {
		goto i
	}
	z = 6
j:
	d = int32(uint32(l1)>>(uint(y)%32)) + l1 + z
	goto b
i:
	z = y
	goto j
h:
	if f == j {
		goto k
	}
	if l1 < c {
		goto l
	}
	l = c
m:
	if l == 0 {
		goto n
	}
	base.MemoryCopy(m, j, f, l)
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = R
k:
	A = l0 + 28
	S = Fn779(m, A, d)
	a = m.M
	if -1 < S {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == B {
		goto c
	}
	if c <= l1 {
		goto c
	}
	C = c - l1
	if C == 0 {
		goto c
	}
	base.MemoryCopy(m, B+l1, i, C)
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(V)
	b = -1
	goto a
l:
	l = l1
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	E = 16
	n = D + E
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = n
	F = 8
	W = *(*int32)(unsafe.Add(a, uint32(D+F)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = W
	*(*int32)(unsafe.Add(a, uint32(l0+F))) = l1
	if d == l1 {
		b = p
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(n+l1))) = uint8(G)
	b = G
	goto a
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+l))))
	if J < K {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if U <= T {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, aA, aB, aC, A, aD, aE, aF, B, aG, aH, aI, C, e, n, aJ int32
	var D, E, h, F, G, i, H, I, J, aK, aL, K, aM, aN, aO, L int32
	var f, o, aP, N, O, j, P, Q, k, R, S, T, aQ, aR, aS, g int32
	var U, V, W, X, aT, p, Y, Z, aU, aa, aV, q, r, s, ab, ac int32
	var ad, ae, af, t, u, ag, ah, b, c, aW, l, ai, aj, aX, ak, aY int32
	var al, v, w, x, am, an, ao, ap, aq, y, d, ar, as, at, au, av int32
	var aw, ax, ay, aZ, z int32
	_ = aW
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&8 == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&8 != 0 {
		goto n
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A != 0 {
		goto o
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return z
n:
	if l0 != l1 {
		goto p
	}
	if uint32(l2) < 6 {
		goto q
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn3052(m, 16885718)
	a = m.M
	if g == aQ {
		goto b
	}
	Fn4107(m, aS, aR, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	return 0
r:
	if l2&-2 != 2 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
	if aE == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if B&268435456 != 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&16 == 0 {
		K = B
		goto t
	}
s:
	aI = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn3052(m, 16902438)
	a = m.M
	if e != 0 {
		goto u
	}
	J = -1
v:
	if J != 0 {
		z = aI
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	K = aL
t:
	if K&16777216 != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if aN&1 == 0 {
		goto c
	}
w:
	aO = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	f = Fn3052(m, 16791224)
	a = m.M
	if f != 0 {
		goto x
	}
	T = -1
y:
	if T != 0 {
		z = aO
		goto a
	}
c:
	return 20199428
o:
	aD = *(*int32)(unsafe.Add(a, uint32(A+8)))
	goto r
u:
	n = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if C != 0 {
		goto z
	}
	D = aJ
A:
	E = 0
	h = Fn3416(m, e, D, 1, E, E)
	a = m.M
	if h != 0 {
		goto B
	}
	i = -1
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	J = i
	goto v
B:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = n
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		i = n
		goto d
	}
	Fn2144(m, h)
	a = m.M
	i = n
	goto d
z:
	D = C
	goto A
x:
	o = 0
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if L != 0 {
		goto C
	}
	N = aP
D:
	O = 0
	j = Fn3416(m, f, N, 1, O, O)
	a = m.M
	if j != 0 {
		goto E
	}
	k = -1
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	T = k
	goto y
E:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		k = o
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		k = o
		goto e
	}
	Fn2144(m, j)
	a = m.M
	k = o
	goto e
C:
	N = L
	goto D
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[12])))
	z = aZ
	goto a
p:
	if l2&-2 != 2 {
		goto F
	}
	W = 0
	X = 8
	aT = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if aT != p {
		u = W
		goto h
	}
	Y = 16
	Z = l0 + Y
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = l1 + Y
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aU != aV {
		u = W
		goto h
	}
	q = 0
	if p == q {
		t = q
		goto i
	}
	r = Z
	s = aa
	ab = p
G:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ac != ad {
		goto H
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		r = r + ae
		s = s + ae
		ab = af
		goto G
	}
	t = q
i:
	u = base.B2i32(t == 0)
h:
	if u^base.B2i32(l2 == 3) != 0 {
		goto I
	}
	ag = 20150632
J:
	return ag
F:
	ah = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	aW = base.B2i32(b < c)
	if b < c {
		goto K
	}
	l = c
L:
	if l < 1 {
		goto j
	}
	ai = 16
	aj = l0 + ai
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = l1 + ai
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = aX - aY
	if al != 0 {
		d = al
		goto M
	}
	v = 0
	if l == v {
		y = v
		goto k
	}
	w = aj
	x = ak
	am = l
N:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if an != ao {
		goto O
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		w = w + ap
		x = x + ap
		am = aq
		goto N
	}
	y = v
k:
	d = y
M:
	if d == 0 {
		goto j
	}
	switch l2 {
	default:
	case 1:
		goto P
	case 2, 3:
		goto l
	case 4:
		goto Q
	case 5:
		goto R
	}
	if d < 0 {
		goto S
	}
	ar = 20150632
T:
	return ar
H:
	t = ac - ad
	goto i
I:
	ag = 20150616
	goto J
l:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	switch l2 {
	default:
	case 1:
		goto U
	case 2, 3:
		goto l
	case 4:
		goto V
	case 5:
		goto W
	}
	if b < c {
		goto X
	}
	av = 20150632
Y:
	return av
K:
	l = b
	goto L
O:
	y = an - ao
	goto k
R:
	if -1 < d {
		goto Z
	}
	au = 20150632
aa:
	return au
P:
	if d < 1 {
		goto ab
	}
	at = 20150632
ac:
	return at
Q:
	if 0 < d {
		goto ad
	}
	as = 20150632
ae:
	return as
S:
	ar = 20150616
	goto T
ad:
	as = 20150616
	goto ae
ab:
	at = 20150616
	goto ac
Z:
	au = 20150616
	goto aa
W:
	if b < c {
		goto af
	}
	ay = 20150616
ag:
	return ay
U:
	if c < b {
		goto ah
	}
	ax = 20150616
ai:
	return ax
V:
	if c < b {
		goto aj
	}
	aw = 20150632
ak:
	return aw
X:
	av = 20150616
	goto Y
aj:
	aw = 20150616
	goto ak
ah:
	ax = 20150632
	goto ai
af:
	ay = 20150632
	goto ag
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(l0+h+l))))
	if J < K {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if U <= T {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn1182(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, c, at, F, au, av, aw, G, H, v, w, ax, ay, az, f, I int32
	var aA, aB, J, K, aC, g, L, aD, aE, N, aF, l, x, aG, aH, O int32
	var aI, e, aJ, b, aK, P, Q, y, z, aL, aM, R, aN, h, S, aO int32
	var aP, T, U, aQ, i, V, aR, aS, W, d, X, aT, A, aU, Y, n int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, o, p, Z, aa int32
	var ab, a7, a8, ac, ad, a9, B, ae, ba, af, ag, bb, ah, ai, aj, bc int32
	var bd, ak, al, be, C, am, bf, an, k, bg, bh, ao, bi, bj, j, D int32
	var bk, bl, E, ap, bm, q, bn, bo, r, aq, ar, s, bp, bq, t int32
	var u int64
	_, _, _ = aY, a1, a5
	as = m.G0
	c = as - 96
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(at+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if au != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if av != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = Fn12692(m, G, 46)
	a = m.M
	if H != 0 {
		goto m
	}
	v = G
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ax != 1 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	az = m.G0
	f = az - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	I = f + 12
	Fn2994(m, I)
	a = m.M
	aA = Fn3065(m, I, 17037326, c)
	a = m.M
	if -1 < aA {
		goto p
	}
	Fn2998(m, f+12)
	a = m.M
	J = 0
q:
	m.G0 = f + 48
	t = J
b:
	m.G0 = c + 96
	return t
e:
	aF = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if x == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = aH + -1
	e = x
s:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(aJ)
	b = e
t:
	if b == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	Q = Fn12692(m, P, 46)
	a = m.M
	if Q != 0 {
		goto u
	}
	y = P
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aL != 1 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	R = c + 64
	aN = m.G0
	h = aN - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	S = h + 12
	Fn2994(m, S)
	a = m.M
	aO = Fn3065(m, S, 17037326, R)
	a = m.M
	if -1 < aO {
		goto x
	}
	Fn2998(m, h+12)
	a = m.M
	T = 0
y:
	m.G0 = h + 48
	d = T
z:
	if d == 0 {
		goto a
	}
	X = 0
	aT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = aT + -1
	aU = m.G0
	Y = 16
	n = aU - Y
	m.G0 = n
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&Y != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = Fn4103(m, aX, 16973985, n)
	a = m.M
	o = -1
c:
	m.G0 = n + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < o {
		goto B
	}
	if 1073741823 < p {
		goto a
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	if bp != 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = b
D:
	t = 0
	goto b
m:
	v = H + 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	K = c + 16
	aC = m.G0
	g = aC - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	L = g + 12
	Fn2994(m, L)
	a = m.M
	aD = Fn3065(m, L, 16979925, K)
	a = m.M
	if -1 < aD {
		goto E
	}
	Fn2998(m, g+12)
	a = m.M
	N = 0
F:
	m.G0 = g + 48
	t = N
	goto b
p:
	aB = Fn3011(m, f+12)
	a = m.M
	J = aB
	goto q
E:
	aE = Fn3011(m, g+12)
	a = m.M
	N = aE
	goto F
r:
	O = Fn2362(m, 36)
	a = m.M
	if O != 0 {
		e = O
		goto s
	}
	aI = Fn4137(m)
	a = m.M
	b = aI
	goto t
u:
	y = Q + 1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = y
	U = c + 80
	aQ = m.G0
	i = aQ - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	V = i + 12
	Fn2994(m, V)
	a = m.M
	aR = Fn3065(m, V, 16979925, U)
	a = m.M
	if -1 < aR {
		goto G
	}
	Fn2998(m, i+12)
	a = m.M
	W = 0
H:
	m.G0 = i + 48
	d = W
	goto z
x:
	aP = Fn3011(m, h+12)
	a = m.M
	T = aP
	goto y
G:
	aS = Fn3011(m, i+12)
	a = m.M
	W = aS
	goto H
A:
	if !(X <= A) {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		a1 = Fn4103(m, a0, 16791655, aZ)
		a = m.M
		o = -1
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(A <= a2) {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[0]))
		a5 = Fn4103(m, a4, 16792670, a3)
		a = m.M
		o = -1
		goto c
	}
	a6 = Fn3007(m, b, d, X, A)
	a = m.M
	o = a6
	goto c
B:
	if 1073741823 < p {
		goto g
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ab == 0 {
		goto I
	}
	if F == 0 {
		ac = ab
		goto J
	}
	a7 = Fn3006(m, b, 17053331, 2)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ac = a8
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	ad = c + 48
	a9 = m.G0
	B = a9 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ad
	ae = b + 20
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = Fn3065(m, b, 16979939, ad)
	a = m.M
	if -1 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
K:
	m.G0 = B + 16
	if af < 0 {
		goto a
	}
	ag = l0 + 44
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bb != 0 {
		aj = ag
		goto h
	}
i:
	k = 41
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bg) < uint32(k) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bh-ao {
		j = ao
		goto j
	}
L:
	bi = Fn2996(m, b, 1, k)
	a = m.M
	if 0 <= bi {
		goto M
	}
	ap = -1
N:
	if ap < 0 {
		goto a
	}
	bm = Fn3011(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	if bn != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = b
P:
	t = bm
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak
	al = c + 32
	be = m.G0
	C = be - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = al
	am = b + 20
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	an = Fn3065(m, b, 16979930, al)
	a = m.M
	if -1 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bf
Q:
	m.G0 = C + 16
	if an < 0 {
		goto a
	}
	goto i
h:
	bc = Fn3006(m, b, 17053331, 2)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bd
	goto k
I:
	ah = l0 + 44
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 0 {
		goto i
	}
	if F == 0 {
		ak = ai
		goto k
	}
	aj = ah
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bk + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+j<<2))) = k
	E = j
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E + 1
	ap = 0
	goto N
M:
	bj = *(*int32)(unsafe.Add(a, uint32(b+20)))
	j = bj
	goto j
S:
	*(*uint16)(unsafe.Add(a, uint32(D+j<<1))) = uint16(k)
	E = j
	goto l
R:
	*(*uint8)(unsafe.Add(a, uint32(D+j))) = uint8(k)
	bl = *(*int32)(unsafe.Add(a, uint32(b+20)))
	E = bl
	goto l
O:
	Fn2365(m, b)
	a = m.M
	goto P
f:
	goto D
C:
	Fn2365(m, b)
	a = m.M
	goto f
}
func Fn1346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, d, v, I, w, x, J, K, L, y, N, ax, O, z, A, ay int32
	var az, P, aA, p, aB, aC, aD, aE, aF, Q, k, R, aG, S, T, aH int32
	var aI, B, aJ, q, aK, aL, aM, U, aN, aO, l, V, C, aP, W, D int32
	var X, Y, r, aQ, s, aR, aS, aT, aU, aV, aW, E, t, n, Z, aa int32
	var F, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an, h int32
	var ao, i int32
	var b, aX, ap, aY, aZ, o, a0, aq, u, g, ar, as, a1, a2, G, a3 float64
	var e, f float64
	var H, at, j, au, av int64
	_, _ = aE, a0
	aw = m.G0
	d = aw - 16
	m.G0 = d
	b = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 20182860 {
		goto o
	}
	I = 20182860
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto p
	}
	x = v
q:
	if x != I {
		goto r
	}
	A = 1
k:
	if A == 0 {
		goto s
	}
o:
	aX = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	e = b
	f = aX
a:
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	default:
		h = 0
	}
b:
	if h != 0 {
		goto z
	}
	ao = 20150632
A:
	i = ao
c:
	m.G0 = d + 16
	return i
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	P = az & 16777216
	if uint64(base.I64_reinterpret_f64(b)<<1) < 18437736874454810624 {
		goto B
	}
	if P != 0 {
		e = b
		f = float64(0)
		goto a
	}
	i = 20199428
	goto c
f:
	A = z
	goto k
p:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if L < 1 {
		z = K
		goto f
	}
	y = w + 16
	N = L
C:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax == I {
		goto D
	}
	O = N + -1
	if O == 0 {
		z = K
		goto f
	}
	y = y + 4
	N = O
	goto C
E:
	z = 0
	goto f
r:
	J = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if J != 0 {
		x = J
		goto q
	}
	goto E
D:
	A = 1
	goto k
B:
	if P == 0 {
		i = 20199428
		goto c
	}
	aA = m.G0
	p = aA - 16
	m.G0 = p
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = Fn4103(m, aD, 16976927, p)
	a = m.M
G:
	m.G0 = p + 16
	if base.F64_lt(b, float64(0)) != 0 {
		goto H
	}
	Q = 1
I:
	if base.F64_eq(b, float64(0)) != 0 {
		goto J
	}
	k = Q
K:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == R {
		goto L
	}
	e = base.F64_convert_i32_s(k)
	f = base.F64_convert_i32_s(R)
	goto a
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1 - aF&3
	goto G
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	S = int32(uint32(aG) >> 3)
	if S != 0 {
		goto M
	}
	H = 0
N:
	if H < 1025 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = base.F64_convert_i32_s(aI)
	e = base.F64_convert_i32_s(k)
	f = base.F64_add(ap, ap)
	goto a
H:
	Q = -1
	goto I
J:
	k = 0
	goto K
O:
	B = base.I32_wrap_i64(H)
	if 48 < B {
		goto P
	}
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	if l1 != 0 {
		goto Q
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	o = float64(-1)
e:
	m.G0 = q + 16
	e = b
	f = o
	goto a
M:
	T = S + -1
	aH = *(*int32)(unsafe.Add(a, uint32(l1+T<<2+12)))
	H = base.I64_extend_i32_u(T)*30 + base.I64_extend_i32_u(32-base.I32_clz(aH))
	goto N
P:
	l = d + 8
	V = 2047
	C = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>52)) & V
	if C == V {
		goto l
	}
	if C != 0 {
		goto R
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B <= W {
		goto T
	}
	e = float64(0)
	f = b
	goto a
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+87))))
	if aL&1 == 0 {
		aM = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aM, 16951298)
		a = m.M
		o = float64(-1)
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(U)) {
		aN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		o = base.F64_convert_i32_s(aN * (1 - U&3))
		goto e
	}
	aY = Fn1695(m, l1, q+8)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if !(at < 1025) {
		aO = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aO, 16802109)
		a = m.M
		o = float64(-1)
		goto e
	}
	aZ = Fn12583(m, aY, base.I32_wrap_i64(at))
	a = m.M
	o = aZ
	goto e
l:
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1022
	goto l
S:
	a0 = Fn12581(m, base.F64_mul(b, float64(1.8446744073709552e+19)), l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP + -64
	goto m
T:
	if !(uint32(W) <= uint32(B)) {
		e = b
		f = float64(0)
		goto a
	}
	j = base.I64_reinterpret_f64(b)
	D = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	X = D + -1023
	if uint32(D) < 1075 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = b
	if j&4503599627370495 == 0 {
		goto V
	}
	if X == 1024 {
		aq = b
		goto n
	}
V:
	u = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
g:
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(u, float64(0)) != 0 {
		r = l2
		goto h
	}
	switch l2 {
	case 0, 1:
		goto W
	case 2:
		i = 20150632
		goto c
	case 3:
		goto X
	case 4, 5:
		goto Y
	default:
		r = l2
	}
h:
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	ar = base.F64_abs(g)
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	aR = Fn1648(m, base.I32_trunc_sat_f64_s(g))
	a = m.M
	c = aR
d:
	m.G0 = s + 16
	if c != 0 {
		goto aa
	}
	af = 0
	if c == af {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	i = af
	goto c
n:
	u = aq
	goto g
U:
	if !(1022 < uint32(D)) {
		*(*int64)(unsafe.Add(a, uint32(d))) = j & int64(-9223372036854775807-1)
		u = b
		goto g
	}
	au = base.I64_extend_i32_u(X)
	if j<<(uint(au)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(d))) = b
		u = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
		goto g
	}
	av = int64(-4503599627370496) >> (uint(au) % 64) & j
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	aq = base.F64_sub(b, base.F64_reinterpret_i64(av))
	goto n
X:
	i = 20150616
	goto c
Y:
	if 0 < k {
		goto ab
	}
	Y = 4
ac:
	r = Y
	goto h
W:
	r = base.F64_le(b, float64(0))
	goto h
ab:
	Y = 5
	goto ac
aa:
	ai = 0
	aj = Fn2162(m, c, l1, r)
	a = m.M
	if aj < ai {
		al = ai
		goto ad
	}
	if aj != 0 {
		goto ae
	}
	ak = 20150632
af:
	al = ak
ad:
	if c == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	i = al
	goto c
Z:
	if base.F64_ne(ar, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aT, 16870035)
		a = m.M
		c = aS
		goto d
	}
	if base.F64_eq(g, g) == 0 {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, aV, 16870076)
		a = m.M
		c = aU
		goto d
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto ag
	}
	as = g
ah:
	a1 = Fn12581(m, as, s+12)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	E = aW + -1
	t = base.I32_div_s(E, int32(30))
	n = Fn1646(m, t+1)
	a = m.M
	if n != 0 {
		goto ai
	}
	c = 0
	goto d
ag:
	as = base.F64_neg(g)
	goto ah
ai:
	if E < -29 {
		goto aj
	}
	Z = 2
	a2 = Fn12583(m, a1, E-t*30+1)
	a = m.M
	G = a2
	aa = t + Z
	F = t<<(uint(Z)%32) + n + 12
ak:
	ab = base.I32_trunc_sat_f64_u(G)
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	a3 = Fn12583(m, base.F64_sub(G, base.F64_convert_i32_u(ab)), 30)
	a = m.M
	ac = aa + -1
	if 1 < ac {
		G = a3
		aa = ac
		F = F + -4
		goto ak
	}
aj:
	if base.F64_lt(g, float64(0)) == 0 {
		c = n
		goto d
	}
	ad = n + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2 - ae&3 | ae&-8
	c = n
	goto d
ae:
	ak = 20150616
	goto af
x:
	h = base.F64_gt(e, f)
	goto b
t:
	h = base.F64_lt(e, f)
	goto b
y:
	h = base.F64_ge(e, f)
	goto b
u:
	h = base.F64_le(e, f)
	goto b
w:
	h = base.F64_ne(e, f)
	goto b
v:
	h = base.F64_eq(e, f)
	goto b
z:
	ao = 20150616
	goto A
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, S, T, j, s, U, t, k, V, W, u, v, X, l int32
	var w, Y, Z, aa, n, ab, ac, ad, x, d, o, ae, y, z, f, A int32
	var B, g, C, D, E, af, h, F, p, q, ag, ah, ai, aj, G, r int32
	var H, I, ak, al, J, K, am, L, i, N, e, O, P, c int32
	_ = aa
	Q = m.G0
	b = Q - 48
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R == 20157512 {
		goto e
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, S, 16801130)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16966672
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	T = 0
	j = -1
	s = b + 32
	U = m.G0
	t = 16
	k = U - t
	m.G0 = k
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	W = Fn5018(m, V, 16965161, 16984598, s)
	a = m.M
	m.G0 = k + t
	if W < 0 {
		c = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if v == 0 {
		l = T
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(v+8)))
	l = X
f:
	if l != u {
		w = 16
		Y = *(*int32)(unsafe.Add(a, uint32(l0+w)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
		Z = *(*int32)(unsafe.Add(a, _consts[0]))
		aa = Fn4103(m, Z, 16956793, b+w)
		a = m.M
		c = j
		goto a
	}
	n = 24
	ab = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	if (ab^ad)&672 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	d = Fn3052(m, 17029256)
	a = m.M
	if d != 0 {
		goto h
	}
	E = -1
i:
	if E < 0 {
		c = j
		goto a
	}
g:
	af = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	if F == af {
		goto j
	}
	p = F
	q = h + 4464
k:
	if p&1 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, 2, l0, l1)
	a = m.M
	if !(-1 < ah) {
		ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
		*(*int32)(unsafe.Add(a, uint32(b))) = 16991389
		aj = m.G0
		G = 16
		r = aj - G
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
		Fn4120(m, 16875422, b, 0)
		a = m.M
		m.G0 = r + G
	}
l:
	H = int32(uint32(p)>>1) & 127
	if H != 0 {
		p = H
		q = q + 4
		goto k
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))))
	if I == 255 {
		goto m
	}
	ak = I + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = uint8(ak)
m:
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(J) < 2 {
		goto n
	}
	K = al + J&4095<<3
	am = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	if am != l0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
n:
	L = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = l1
	e = 0
	if i == e {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		c = e
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		c = e
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = e
	goto a
h:
	o = 0
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 0 {
		goto q
	}
	y = ae
r:
	z = 0
	f = Fn3416(m, d, y, 1, z, z)
	a = m.M
	if f != 0 {
		goto s
	}
	g = -1
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	E = g
	goto i
s:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		g = o
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		g = o
		goto b
	}
	Fn2144(m, f)
	a = m.M
	g = o
	goto b
q:
	y = x
	goto r
}
func Fn1580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, ai, aj, ak, A, B, h, C, D, al, am, an, ao, j int32
	var e, k, E, F, q, G, H, I, J, f, K, L, g, b, r, d int32
	var N, O, P, Q, R, l, c, S, T, U, V, n, W, ap, aq, ar int32
	var s, as, X, o, p, Y, t, Z, u, aa, ab, v, ac, ad, ae, w int32
	var af, at, au, i, ag, ah int32
	_ = au
	if l1 != 0 {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if z == x {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ai != 0 {
		g = x
		goto a
	}
k:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, y, ak, 16920368)
	a = m.M
	b = aj
d:
	if b == 0 {
		return -1
	}
	r = 0
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d == r {
		i = r
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != 0 {
		goto l
	}
	P = d + 1
	if 536870911 < uint32(P) {
		goto e
	}
	Q = P & -2
	R = Fn2362(m, Q<<2)
	a = m.M
	if R == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = R
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&2 == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ar
n:
	if d < 1 {
		i = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = as + N<<2
	if d == 1 {
		ad = 0
		goto o
	}
	o = X
	p = s
	Y = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	u = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = u
	ab = 8
	v = Y + 2
	if d&2147483646 != v {
		o = o + ab
		p = p + ab
		Y = v
		goto p
	}
	ac = 0
	if d&1 == ac {
		i = ac
		goto c
	}
	ad = v
o:
	ae = ad << 2
	w = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
s:
	*(*int32)(unsafe.Add(a, uint32(X+ae))) = w
	i = 0
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	return i
a:
	b = g
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 20187664 {
		goto t
	}
	if A != 20216096 {
		goto u
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
	b = l1
	goto d
u:
	h = Fn571(m, l1)
	a = m.M
	if h != 0 {
		goto v
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = Fn4121(m, D, al)
	a = m.M
	if am == C {
		g = C
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, D, ao, 16927531)
	a = m.M
	b = an
	goto d
v:
	j = 0
	e = Fn1558(m, j)
	a = m.M
	if e == j {
		f = j
		goto b
	}
	k = Fn1575(m, e, h)
	a = m.M
	if k != 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		f = j
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	q = 0
	if F == q {
		I = q
		J = e
		goto h
	}
	f = q
b:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		g = f
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		g = f
		goto a
	}
	Fn2144(m, h)
	a = m.M
	g = f
	goto a
h:
	Fn2144(m, J)
	a = m.M
	f = I
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(G <= 1073741823) {
		f = e
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		f = e
		goto b
	}
	I = e
	J = k
	goto h
e:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1132(m, at)
	a = m.M
	i = -1
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = N + d
	if l < c {
		goto i
	}
	if l < 33 {
		goto x
	}
	if c < l>>1 {
		goto i
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto f
i:
	S = 3
	T = -4
	U = (c + c>>(uint(S)%32) + 6) & T
	if U-c < d {
		goto y
	}
	V = U
z:
	if c != 0 {
		goto A
	}
	n = 0
B:
	if 536870911 < uint32(n) {
		goto C
	}
	W = Fn2364(m, O, n<<2)
	a = m.M
	if W != 0 {
		goto D
	}
C:
	if l <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = W
	goto f
y:
	V = (c + S) & T
	goto z
A:
	n = V
	goto B
m:
	s = b + 16
	goto n
}
func Fn1599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, b, L, N, O, n, P, aI, x, aJ, y, Q, R, aK, S, aL int32
	var aM, T, z, c, aN, aO, f, o, A, B, U, V, p, C, D, g int32
	var q, aP, aQ, d, aR, r, s, aS, aT, W, X, E, Y, Z, aU, aV int32
	var aa, ab, h, ac, aW, k, aX, aY, ad, t, u, aZ, a0, ae, e, a1 int32
	var af, ag, ah, ai, F, aj, a2, ak, a3, al, am, an, a4, ao, l, ap int32
	var aq, ar, as, v, w, at, au, G, av, H, aw, ax, I, ay, az, J int32
	var aA, i, a5, aB, aC, aD, aE, K, aF, a6, aG, a7, j int32
	aH = m.G0
	b = aH - 32
	m.G0 = b
	L = b + 20
	N = 16
	O = b + N
	n = b + 12
	P = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	if P != 20198636 {
		goto k
	}
	y = 1
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	Q = y
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R != 20198636 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Q >> 31 & 2147483647
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if S != 20198636 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aL>>31 ^ 2147483647
q:
	z = 0
c:
	if z < 0 {
		j = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = b + 28
	A = b + 24
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < B {
		goto r
	}
	U = B + f
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if -1 < U {
		goto d
	}
	V = c >> 31
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = V
d:
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if -1 < p {
		goto t
	}
	C = p + f
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	if -1 < C {
		g = C
		goto e
	}
	D = c >> 31
u:
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	g = D
e:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < c {
		goto v
	}
	if g < q {
		goto w
	}
	d = 0
b:
	if 0 < d {
		goto x
	}
	aR = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	if s == aR {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))) = aT + -1
	Fn2197(m, s)
	a = m.M
	i = s
z:
	a5 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+3836)))
	aD = aC + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	K = i + -8
	*(*int32)(unsafe.Add(a, uint32(aE))) = K
	aF = i + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE | a6&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = a5
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 0
	aG = aB + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	j = i
a:
	m.G0 = b + 32
	return j
f:
	z = T
	goto c
k:
	aI = Fn3784(m, P, n)
	a = m.M
	if aI == 0 {
		T = -1
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x == -2147483648 {
		y = -2147483647
		goto l
	}
	if x != 0 {
		Q = x
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aJ, 16875844)
	a = m.M
	z = -1
	goto c
g:
	T = -1
	goto f
n:
	aK = Fn3784(m, R, L)
	a = m.M
	if aK == 0 {
		goto g
	}
	goto o
p:
	aM = Fn3784(m, S, O)
	a = m.M
	if aM != 0 {
		goto q
	}
	goto g
x:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c != 1 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = Fn1569(m, l0, k, aX)
	a = m.M
	j = aY
	goto a
r:
	if B < f {
		goto d
	}
	V = c>>31 + f
	goto s
t:
	if p < f {
		g = p
		goto e
	}
	D = c>>31 + f
	goto u
v:
	if q < g {
		goto B
	}
	d = 0
	goto b
w:
	aP = base.I32_div_s(q+(g^-1), 0-c)
	d = aP + 1
	goto b
B:
	aQ = base.I32_div_s(g+(q^-1), c)
	d = aQ + 1
	goto b
y:
	W = 20187664
	X = 0
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	if E&4 == X {
		ab = Y
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	aU = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	aa = aU + aV
	ab = Y + aa<<2 + (aa+3)&-4 + 4
C:
	h = Fn4221(m, ab, (int32(uint32(E)>>14)&1+base.B2i32(E&24 != X))<<3)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = W
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ac + 1
D:
	Fn2197(m, h)
	a = m.M
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if aW&4 == 0 {
		goto h
	}
	Fn1893(m, h, W)
	a = m.M
h:
	if h != 0 {
		i = h
		goto z
	}
	j = 0
	goto a
A:
	ad = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	if u == ad {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = a0 + -1
	Fn2197(m, u)
	a = m.M
	e = u
F:
	a1 = 0
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = e + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	aj = e + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | a2&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	ak = af + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	if 536870911 < uint32(d) {
		goto G
	}
	al = Fn2362(m, d<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = al
	if al != 0 {
		goto H
	}
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	a4 = Fn4137(m)
	a = m.M
	l = a4
I:
	if l == 0 {
		j = 0
		goto a
	}
	ap = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l+ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	if d == 1 {
		ay = k
		az = 0
		goto J
	}
	as = 2
	v = ar
	w = aq
	at = k
	au = 0
K:
	G = *(*int32)(unsafe.Add(a, uint32(v+k<<(uint(as)%32))))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
L:
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	H = *(*int32)(unsafe.Add(a, uint32(v+(k+c)<<(uint(as)%32))))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
M:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = H
	ax = at + c + c
	I = au + 2
	if d&2147483646 != I {
		v = v + c<<3
		w = w + 8
		at = ax
		au = I
		goto K
	}
	if d&1 == 0 {
		goto N
	}
	ay = ax
	az = I
J:
	J = *(*int32)(unsafe.Add(a, uint32(ar+ay<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(aq+az<<2))) = J
N:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = d
	j = l
	goto a
j:
	l = ao
	goto I
E:
	ae = Fn4220(m, 20187664)
	a = m.M
	if ae == 0 {
		ao = ad
		goto j
	}
	e = ae
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	ao = e
	goto j
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, q, r, O, at, P, f, Q, s, R, t, u, v, au, S, T int32
	var U, d, w, V, W, av, c, aw, ax, ay, az, g, h, aA, aB, X int32
	var e, aC, Y, x, b, Z, aa, i, y, j, ab, ac, z, A, ad, ae int32
	var k, B, l, af, ag, C, D, ah, n, ai, o, aD, aj, E, F, G int32
	var ak, H, p, aE, al, am, aF int32
	var an, ao, aG, ap, aq, I, J, ar, aH, K, L, as int64
	_, _ = ay, aC
	if l1 == 0 {
		return 20252432
	}
	N = l0 + l1 + -1
	if l2 != 0 {
		goto d
	}
	q = l0
e:
	r = 0
	if l3 == r {
		f = 1
		Q = r
		goto f
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	at = base.B2i32(-1 < O)
	if -1 < O {
		goto g
	}
	P = 255
h:
	f = at
	Q = P
f:
	if l2 != 0 {
		goto i
	}
	s = -1
j:
	if l2 != 0 {
		goto k
	}
	R = 1
l:
	if l2 != 0 {
		goto m
	}
	t = N
n:
	u = q
	v = r
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q != au {
		T = v
		goto p
	}
	S = v + 1
	if l1 != S {
		u = u + R
		v = S
		goto o
	}
	T = l1
p:
	U = l1 - T
	d = U + (f^-1)&base.B2i32(uint32(U) < uint32(l1))
	w = 30
	V = base.I32_div_u_s(d, w)
	W = 3
	av = base.I32_div_u_s(((d-V*w)<<(uint(W)%32)+28)&65532, w)
	c = V<<(uint(W)%32) + av
	if c < 536870909 {
		goto q
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ax, 16870112)
	a = m.M
	b = aw
a:
	if b != 0 {
		goto r
	}
	return 0
d:
	q = N
	goto e
g:
	P = 0
	goto h
i:
	s = 1
	goto j
k:
	R = -1
	goto l
m:
	t = l0
	goto n
r:
	if d == 0 {
		goto s
	}
	Z = b + 12
	if f != 0 {
		goto t
	}
	aa = 0
	i = aa
	y = t
	j = aa
	ab = d
	an = 1
	ao = 0
u:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	ap = 255
	aq = an + (aG ^ ap)
	I = aq&ap<<(uint(base.I64_extend_i32_u(j))%64) | ao
	ac = j + 8
	if 30 <= uint32(ac) {
		goto v
	}
	z = i
	A = ac
	J = I
w:
	ad = ab + -1
	if ad != 0 {
		i = z
		y = y + s
		j = A
		ab = ad
		an = int64(uint64(aq) >> 8)
		ao = J
		goto u
	}
	n = z
	ai = A
	as = J
x:
	if ai == 0 {
		o = n
		goto y
	}
	*(*uint32)(unsafe.Add(a, uint32(b+n<<2+12))) = uint32(as)
	o = n + 1
y:
	if o != 0 {
		goto z
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1
	aD = Fn1662(m, b)
	a = m.M
	return aD
q:
	ay = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto b
	}
	az = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if h == az {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = aB + -1
	Fn2197(m, h)
	a = m.M
	x = h
A:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = c<<3 | base.B2i32(c == 0)
	b = x
	goto a
b:
	if 1 < uint32(c) {
		goto B
	}
	X = 1
C:
	e = Fn2372(m, X<<2+12)
	a = m.M
	if e == 0 {
		aC = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	Y = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = Y + 1
D:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	x = e
	goto A
B:
	X = c
	goto C
z:
	aj = 0
	E = b + 8
	if f != 0 {
		goto E
	}
	F = 2
F:
	*(*int32)(unsafe.Add(a, uint32(E))) = o<<3 | F
	G = o & 536870911
	if G == 0 {
		goto c
	}
	ak = G << 2
	H = F | G<<3
	p = aj
G:
	aE = *(*int32)(unsafe.Add(a, uint32(E+ak+p)))
	if aE != 0 {
		goto H
	}
	al = p + -4
	if ak+al != 0 {
		H = H + -8
		p = al
		goto G
	}
	am = 1
I:
	*(*int32)(unsafe.Add(a, uint32(E))) = am
c:
	aF = Fn1662(m, b)
	a = m.M
	return aF
t:
	ae = 0
	k = ae
	B = t
	l = ae
	af = d
	ar = 0
J:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	K = aH<<(uint(base.I64_extend_i32_u(l))%64) | ar
	ag = l + 8
	if 30 <= uint32(ag) {
		goto K
	}
	C = k
	D = ag
	L = K
L:
	ah = af + -1
	if ah != 0 {
		k = C
		B = B + s
		l = D
		af = ah
		ar = L
		goto J
	}
	n = C
	ai = D
	as = L
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(Z+i<<2))) = base.I32_wrap_i64(I) & 1073741823
	z = i + 1
	A = j + -22
	J = int64(uint64(I) >> 30)
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(Z+k<<2))) = base.I32_wrap_i64(K) & 1073741823
	C = k + 1
	D = l + -22
	L = int64(uint64(K) >> 30)
	goto L
E:
	F = aj
	goto F
H:
	if p == 0 {
		goto c
	}
	am = H
	goto I
}
func Fn1703(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var e, H, aw, ax, f, ay, az, k, l, aA, aB, g, aC, I, n, w int32
	var J, K, x, o, y, h, z, L, N, aD, c, aE, aF, aG, aH, p int32
	var q, aI, aJ, O, i, aK, P, A, b, aL, Q, R, S, T, r, U int32
	var V, s, t, W, X, Y, Z, u, aa, ab, ac, ad, ae, B, af, C int32
	var ag, ah, v, D, aM, ai, aj, aN int32
	var ak, al, j, d, am, an, E, ao, F, ap, aO, aq, aP, ar, as, G int64
	var at, aQ, au, av int64
	_, _, _, _ = aC, aD, aG, aK
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = e & 3
	if H == 1 {
		return 20252432
	}
	if !(l1 < 16106127241) {
		aw = 0
		ax = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ax, 16870112)
		a = m.M
		return aw
	}
	ak = 30
	al = base.I64_div_s(l1, ak)
	j = l1 - al*ak
	f = base.I32_wrap_i64(al)
	if f != 0 {
		goto b
	}
	if 15 < uint32(e) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = base.I64_extend_i32_s(ay*(1-H)) << (uint(j&4294967295) % 64)
	if 1029 < uint64(d+5) {
		goto f
	}
	h = base.I32_wrap_i64(d)<<4 + 20252432
a:
	return h
b:
	z = int32(uint32(e) >> 3)
	L = z + f
	N = L + 1
	aD = base.B2i32(j == 0)
	if j == 0 {
		goto g
	}
	c = N
h:
	if c < 536870909 {
		goto i
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aF, 16870112)
	a = m.M
	b = aE
c:
	if b != 0 {
		goto j
	}
	return 0
f:
	if uint64(d+-1073741824) < 18446744071562067969 {
		goto k
	}
	az = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = aB + -1
	Fn2197(m, l)
	a = m.M
	n = l
m:
	w = base.I32_wrap_i64(d)
	J = w >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = w ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(n+K))) = int32(uint32(w)>>30)&2 | K
	h = n
	goto a
k:
	am = d >> 63
	an = d ^ am - am
	if uint64(an) < 1152921504606846976 {
		goto n
	}
	x = 3
o:
	o = Fn1646(m, x)
	a = m.M
	if o != 0 {
		goto p
	}
	h = 0
	goto a
l:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		aC = Fn4137(m)
		a = m.M
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = I + 1
q:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = x<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	y = o + 12
	E = an
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = base.I32_wrap_i64(E) & 1073741823
	ao = int64(uint64(E) >> 30)
	if ao != 0 {
		y = y + 4
		E = ao
		goto r
	}
	h = o
	goto a
n:
	x = 2
	goto o
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aL&3 != 2 {
		goto s
	}
	Q = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2 - R&3 | R&-8
s:
	S = 0
	if f < 1 {
		r = S
		goto t
	}
	T = f << 2
	if T == 0 {
		goto u
	}
	base.MemoryFill(m, b+12, int32(0), T)
u:
	r = f
t:
	if z == 0 {
		ae = S
		goto v
	}
	F = j & 4294967295
	if z != 1 {
		goto w
	}
	at = 0
	aa = 0
	ab = r
x:
	ac = 12
	ad = 2
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0+ac+aa<<(uint(ad)%32)))))
	au = aQ<<(uint(F)%64) | at
	*(*int32)(unsafe.Add(a, uint32(b+ac+ab<<(uint(ad)%32)))) = base.I32_wrap_i64(au) & 1073741823
	av = int64(uint64(au) >> 30)
y:
	ae = base.I32_wrap_i64(av)
v:
	if j == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+N<<2+8))) = ae
z:
	B = b + 8
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = int32(uint32(af) >> 3)
	if C == 0 {
		goto d
	}
	ag = 3
	ah = C << 2
	v = 0
	D = C<<(uint(ag)%32) | af&ag
A:
	aM = *(*int32)(unsafe.Add(a, uint32(B+ah+v)))
	if aM != 0 {
		goto B
	}
	ai = v + -4
	if ah+ai != 0 {
		v = ai
		D = D + -8
		goto A
	}
	aj = 1
C:
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
d:
	aN = Fn1662(m, b)
	a = m.M
	return aN
g:
	c = L
	goto h
i:
	aG = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto e
	}
	aH = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	if q == aH {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28]))) = aJ + -1
	Fn2197(m, q)
	a = m.M
	A = q
D:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = c<<3 | base.B2i32(c == 0)
	b = A
	goto c
e:
	if 1 < uint32(c) {
		goto E
	}
	O = 1
F:
	i = Fn2372(m, O<<2+12)
	a = m.M
	if i == 0 {
		aK = Fn4137(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	P = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = P + 1
G:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	A = i
	goto D
E:
	O = c
	goto F
w:
	U = 16
	V = 0
	ap = 0
	s = l0 + U
	t = r<<2 + b + U
	W = V
H:
	X = -4
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(s+X))))
	aq = aO<<(uint(F)%64) | ap
	Y = 1073741823
	*(*int32)(unsafe.Add(a, uint32(t+X))) = base.I32_wrap_i64(aq) & Y
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	ar = 30
	as = aP<<(uint(F)%64) | int64(uint64(aq)>>(uint(ar)%64))
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(as) & Y
	G = int64(uint64(as) >> (uint(ar) % 64))
	Z = 8
	u = W + -2
	if V-int32(uint32(e)>>3)&536870910 != u {
		ap = G
		s = s + Z
		t = t + Z
		W = u
		goto H
	}
	if e&8 == 0 {
		av = G
		goto y
	}
	at = G
	aa = 0 - u
	ab = r - u
	goto x
B:
	if v == 0 {
		goto d
	}
	aj = D
	goto C
}
func Fn1765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, e, ak, n, i, z, j, o, g, b, al, am, an, f, ao, ap int32
	var aq, A, ar, B, as, C, D, at, E, p, F, G, au, H, q, I int32
	var J, r, K, L, av, N, O, aw, P, ax, s, Q, R, S, ay, T int32
	var t, U, V, u, W, X, az, Y, Z, aA, aa, aB, v, ab, w, k int32
	var l, aC, aD, aE, aF, ac, aG, ad, ae, aH, aI, aJ, aK, h, aL, x int32
	var af, ag, d, y, ah, ai, aM, aN, c int32
	_ = ar
	aj = m.G0
	e = aj - 64
	m.G0 = e
	if l3 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = ak + l2
c:
	i = 0
	z = Fn4244(m, l1, l2, i, l3, 20189612, 1, 2, i, i, e+8)
	a = m.M
	if z == i {
		c = i
		goto a
	}
	j = z
	o = n
h:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != 1 {
		goto i
	}
	w = 0
d:
	k = 0
	l = w
j:
	aC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aC != 20154224 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aE = Fn1661(m, g+16, aD, k, l)
	a = m.M
	d = aE
b:
	if l0 != 20189268 {
		goto l
	}
	c = d
a:
	m.G0 = e + 64
	return c
g:
	if l1 == 0 {
		n = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		n = l2
		goto c
	}
	j = l1
	o = l2
	goto h
m:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aN, 17048069)
	a = m.M
	c = aM
	goto a
i:
	b = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if b == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 != 0 {
		goto o
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	if b != 20198636 {
		goto p
	}
	A = 16920033
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17047632
	*(*int32)(unsafe.Add(a, uint32(f))) = 16840998
	ar = Fn4103(m, ao, 16847981, f)
	a = m.M
	m.G0 = f + 16
	c = 0
	goto a
o:
	if o == 2 {
		p = 0
		goto r
	}
	D = 0
	at = *(*int32)(unsafe.Add(a, uint32(j+8)))
	E = Fn2163(m, at)
	a = m.M
	if E < D {
		c = D
		goto a
	}
	p = E
r:
	F = 20293572
	if b != F {
		goto s
	}
	Q = 1
t:
	if Q == 0 {
		goto u
	}
	k = 1
	l = p
	goto j
n:
	B = 0
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	C = Fn2163(m, as)
	a = m.M
	if B <= C {
		w = C
		goto d
	}
	c = B
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	A = aq
	goto q
u:
	R = 20284744
	if b != R {
		goto v
	}
	ab = 1
w:
	if ab == 0 {
		goto m
	}
	w = p
	goto d
s:
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[30]))
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if au != H {
		s = G
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	I = 2
	J = 7
	r = *(*int32)(unsafe.Add(a, uint32(b+16)))
	K = int32(uint32(r)>>(uint(I)%32)) & J
	if int32(uint32(q)>>(uint(I)%32))&J != K {
		s = G
		goto e
	}
	if r&32 == 0 {
		goto x
	}
	if r&64 != 0 {
		goto y
	}
	L = 28
z:
	N = b + L
A:
	if q&32 == 0 {
		goto B
	}
	if q&64 != 0 {
		goto C
	}
	O = 28
D:
	P = F + O
E:
	ax = Fn12675(m, N, P, K*H)
	a = m.M
	s = base.B2i32(ax == 0)
e:
	Q = s
	goto t
x:
	av = *(*int32)(unsafe.Add(a, uint32(b+28)))
	N = av
	goto A
y:
	L = 20
	goto z
B:
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	P = aw
	goto E
C:
	O = 20
	goto D
v:
	S = 0
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay != T {
		v = S
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	U = 2
	V = 7
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	W = int32(uint32(u)>>(uint(U)%32)) & V
	if int32(uint32(t)>>(uint(U)%32))&V != W {
		v = S
		goto f
	}
	if u&32 == 0 {
		goto F
	}
	if u&64 != 0 {
		goto G
	}
	X = 28
H:
	Y = b + X
I:
	if t&32 == 0 {
		goto J
	}
	if t&64 != 0 {
		goto K
	}
	Z = 28
L:
	aa = R + Z
M:
	aB = Fn12675(m, Y, aa, W*T)
	a = m.M
	v = base.B2i32(aB == 0)
f:
	ab = v
	goto w
F:
	az = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = az
	goto I
G:
	X = 20
	goto H
J:
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	aa = aA
	goto M
K:
	Z = 20
	goto L
k:
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aF+80)))
	if ac != 0 {
		goto N
	}
	ad = 0
O:
	if ad == 0 {
		goto P
	}
	ae = 0
	aH = Fn516(m, g, e+20, ae)
	a = m.M
	if aH != 0 {
		c = ae
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = Fn1661(m, aI, aJ, k, l)
	a = m.M
	Fn515(m, e+20)
	a = m.M
	d = aK
	goto b
P:
	h = Fn2155(m, g)
	a = m.M
	if h != 0 {
		goto Q
	}
	c = 0
	goto a
N:
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = base.B2i32(aG != 0)
	goto O
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	x = Fn1661(m, h+16, aL, k, l)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = x
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		d = x
		goto b
	}
	Fn2144(m, h)
	a = m.M
	d = x
	goto b
l:
	if d == 0 {
		c = d
		goto a
	}
	y = Fn862(m, l0, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = y
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = y
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = y
	goto a
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, an, y, z, c, A, ao, ap, B, k, i, aq, ar, as, d, f int32
	var at, C, au, D, E, l, F, G, n, H, I, av, J, K, aw, L int32
	var N, o, p, q, O, P, Q, R, S, r, T, U, j, ax, ay, az int32
	var e, g, aA, V, aB, W, X, s, Y, Z, t, aa, ab, aC, ac, ad int32
	var aD, ae, af, u, v, w, ag, ah, ai, aj, ak, x, al, am, h int32
	_, _ = ao, ap
	b = l0 + 20
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	y = int32(int64(b) + int64(int32(1)<<(uint(an)%32)))
	z = -1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	A = int32(int64(z<<(uint(c)%32)) ^ int64(z))
	ao = base.B2i32(7 < uint32(c))
	ap = base.B2i32(15 < uint32(c))
	B = l2
	k = l2
h:
	i = B & A
	if 7 < uint32(c) {
		goto i
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+i))))
	d = aq
d:
	if d < 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(y+d<<3)))
	if f == l1 {
		h = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if at != l2 {
		goto b
	}
	C = 8
	au = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	D = *(*int32)(unsafe.Add(a, uint32(f+C)))
	if au != D {
		goto b
	}
	E = 16
	l = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	F = 2
	G = 7
	n = *(*int32)(unsafe.Add(a, uint32(f+E)))
	H = int32(uint32(n)>>(uint(F)%32)) & G
	if int32(uint32(l)>>(uint(F)%32))&G != H {
		goto b
	}
	if n&32 == 0 {
		goto k
	}
	if n&64 != 0 {
		goto l
	}
	I = 28
m:
	J = f + I
n:
	if l&32 == 0 {
		goto o
	}
	if l&64 != 0 {
		goto p
	}
	K = 28
q:
	L = l1 + K
r:
	N = H * D
	o = 0
	if N == o {
		r = o
		goto e
	}
	p = J
	q = L
	O = N
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P != Q {
		goto t
	}
	R = 1
	S = O + -1
	if S != 0 {
		p = p + R
		q = q + R
		O = S
		goto s
	}
	r = o
e:
	if r != 0 {
		goto b
	}
	h = d
a:
	return h
i:
	if !(15 < uint32(c)) {
		ar = int32(*(*int16)(unsafe.Add(a, uint32(b+i<<1))))
		d = ar
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+i<<2)))
	d = as
	goto d
b:
	U = 5
	j = (int32(uint32(k)>>(uint(U)%32)) + i*U + 1) & A
	if 7 < uint32(c) {
		goto u
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(b+j))))
	e = ax
f:
	if e < 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(y+e<<3)))
	if g == l1 {
		h = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aA != l2 {
		goto c
	}
	V = 8
	aB = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	W = *(*int32)(unsafe.Add(a, uint32(g+V)))
	if aB != W {
		goto c
	}
	X = 16
	s = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	Y = 2
	Z = 7
	t = *(*int32)(unsafe.Add(a, uint32(g+X)))
	aa = int32(uint32(t)>>(uint(Y)%32)) & Z
	if int32(uint32(s)>>(uint(Y)%32))&Z != aa {
		goto c
	}
	if t&32 == 0 {
		goto w
	}
	if t&64 != 0 {
		goto x
	}
	ab = 28
y:
	ac = g + ab
z:
	if s&32 == 0 {
		goto A
	}
	if s&64 != 0 {
		goto B
	}
	ad = 28
C:
	ae = l1 + ad
D:
	af = aa * W
	u = 0
	if af == u {
		x = u
		goto g
	}
	v = ac
	w = ae
	ag = af
E:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ah != ai {
		goto F
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		v = v + aj
		w = w + aj
		ag = ak
		goto E
	}
	x = u
g:
	if x == 0 {
		h = e
		goto a
	}
c:
	am = int32(uint32(k) >> 10)
	B = am + j*5 + 1
	k = am
	goto h
j:
	T = -1
	if d == T {
		h = T
		goto a
	}
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(f+28)))
	J = av
	goto n
l:
	I = 20
	goto m
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = aw
	goto r
p:
	K = 20
	goto q
t:
	r = P - Q
	goto e
u:
	if !(15 < uint32(c)) {
		ay = int32(*(*int16)(unsafe.Add(a, uint32(b+j<<1))))
		e = ay
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	e = az
	goto f
v:
	al = -1
	if e == al {
		h = al
		goto a
	}
	goto c
w:
	aC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ac = aC
	goto z
x:
	ab = 20
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = aD
	goto D
B:
	ad = 20
	goto C
F:
	x = ah - ai
	goto g
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, X, Y, h, Z, t, u, v, aa, ab, i, ac, j, ad, w, x int32
	var ae, y, b, z, A, k, f, c, e, af, B, C, D, E, F, l int32
	var ag, G, ah, ai, H, I, J, K, n, aj, L, ak, o, al, N, O int32
	var P, Q, p, am, R, an, ao, d, ap, S, T, q, aq, U, r, ar int32
	var V, W, as, s int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if X == 0 {
		i = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 20225472 {
		i = g
		goto a
	}
	h = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	t = Z * 3
	if h < t {
		goto d
	}
	u = h
e:
	v = 0
	aa = Fn1830(m, l0, (32-base.I32_clz(u+-1))&255, v)
	a = m.M
	if aa < v {
		s = -1
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	i = ab
a:
	ac = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 0 < ac {
		goto f
	}
	j = 8
	ad = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	w = ad * 3
	if j < w {
		goto g
	}
	x = j
h:
	ae = Fn1830(m, l0, (32-base.I32_clz(x+-1))&255, 1)
	a = m.M
	if ae < 0 {
		s = -1
		goto b
	}
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if y == 0 {
		goto i
	}
	Fn1789(m, y, 0, l0, l2, l3)
	a = m.M
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(b+z))) = 0
	A = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	f = int32(int64(A<<(uint(k)%32)) ^ int64(A))
	c = l1 & f
	if uint32(k) < uint32(z) {
		goto j
	}
	e = b + 20
	if 15 < uint32(k) {
		goto k
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(e+c<<1))))
	if af < 0 {
		G = c
		goto l
	}
	B = c
	C = l1
m:
	D = 5
	E = int32(uint32(C) >> (uint(D) % 32))
	F = 1
	l = (E + B*D + F) & f
	ag = int32(*(*int16)(unsafe.Add(a, uint32(e+l<<(uint(F)%32)))))
	if 0 <= ag {
		B = l
		C = E
		goto m
	}
	G = l
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(e+G<<1))) = uint16(ah)
	d = b
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	S = int32(int64(d)+int64(int32(1)<<(uint(ap)%32))) + 20
	T = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if aq == 0 {
		goto n
	}
	U = S + q<<3
	*(*int32)(unsafe.Add(a, uint32(U))) = l2
	*(*int32)(unsafe.Add(a, uint32(U+4))) = l3
	V = q
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = V + 1
	W = d + 12
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = as + -1
	s = 0
b:
	return s
d:
	u = t
	goto e
g:
	x = w
	goto h
j:
	o = b + 20
	al = int32(*(*int8)(unsafe.Add(a, uint32(o+c))))
	if al < 0 {
		R = c
		goto p
	}
	N = c
	O = l1
q:
	P = 5
	Q = int32(uint32(O) >> (uint(P) % 32))
	p = (Q + N*P + 1) & f
	am = int32(*(*int8)(unsafe.Add(a, uint32(o+p))))
	if 0 <= am {
		N = p
		O = Q
		goto q
	}
	R = p
p:
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(o+R))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	d = ao
	goto c
k:
	ai = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	if ai < 0 {
		L = c
		goto r
	}
	H = c
	I = l1
s:
	J = 5
	K = int32(uint32(I) >> (uint(J) % 32))
	n = (K + H*J + 1) & f
	aj = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	if 0 <= aj {
		H = n
		I = K
		goto s
	}
	L = n
r:
	ak = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(e+L<<2))) = ak
	d = b
	goto c
n:
	r = S + q*12
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(r+4))) = l2
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	V = ar
	goto o
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bS, D, aE, aF, bT, T, aG, bU, bV, bW, bX, bY, bZ, b0, U, d int32
	var V, b1, W, X, Y, b2, Z, aH, E, i, b3, aI, aa, j, aJ, aK int32
	var aL, b4, F, G, ab, b5, aM, b6, aN, b7, aO, b8, b9, H, I, aP int32
	var ca, cb, aQ, aR, ac, aS, aT, aU, aV, aW, b, k, cc, cd, aX, ce int32
	var cf, cg, aY, o, ch, ci, cj, ck, aZ, cl, cm, s, ad, a0, a1, a2 int32
	var a3, a4, J, c, K, a5, p, ae, a6, cn, co, cp, t, a7, cq, e int32
	var l, a8, a9, ba, bb, L, cr, u, v, bc, bd, be, bf, bg, af, ag int32
	var w, bh, ah, bi, ai, bj, aj, bk, f, bl, bm, ak, al, cs, h, bn int32
	var ct, bo, am, bp, n, bq, br, bs, bt, N, cu, x, y, bu, bv, bw int32
	var bx, by, an, ao, z, bz, ap, aq, bA, bB, ar, g, bC, bD, A, as int32
	var at, bE, bF, au, cv, bG, cw, cx, bH, bI, cy, cz, av, aw, ax, cA int32
	var cB, ay, cC, B, O, bJ, C, az, bK, bL, P, aA, aB, bM, q, Q int32
	var aC, cD, bN, cE, cF, cG, bO, bP, cH, bQ, cI, cJ, r int32
	var cK, aD, cL, R, S, bR, cM int64
	_, _, _, _, _ = bT, bX, bY, bZ, b3
	bS = m.G0
	D = bS - 16
	m.G0 = D
	if l0 == 0 {
		goto q
	}
	if l0 != 17113984 {
		d = l0
		goto r
	}
q:
	aE = 0
	Fn2280(m)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF == 1 {
		goto f
	}
	if aF == 20203648 {
		goto f
	}
	Fn2238(m, 20517112)
	a = m.M
	bT = 0
	T = *(*int32)(unsafe.Add(a, _consts[36]))
	if T != 0 {
		goto s
	}
	aG = 20203648
t:
	*(*int32)(unsafe.Add(a, _consts[36])) = aG
	if T != 0 {
		goto u
	}
	Fn2281(m)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bU) < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
u:
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = bV
f:
	bW = Fn2282(m)
	a = m.M
	if bW != 0 {
		goto v
	}
	bX = 0
	cK = *(*int64)(unsafe.Add(a, _consts[38]))
	aD = cK + 1
	*(*int64)(unsafe.Add(a, _consts[38])) = aD
	cL = *(*int64)(unsafe.Add(a, _consts[39]))
	R = cL
w:
	if aD <= R {
		goto x
	}
	bY = 0
	S = *(*int64)(unsafe.Add(a, _consts[39]))
	if S == R {
		goto y
	}
	bR = S
z:
	*(*int64)(unsafe.Add(a, _consts[39])) = bR
	if S != R {
		R = S
		goto w
	}
x:
	bZ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[40])) = cM + 1
	b0 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = b0 + 1
v:
	U = *(*int32)(unsafe.Add(a, _consts[42]))
	if U == 0 {
		r = aE
		goto a
	}
	if U == 17113984 {
		r = aE
		goto a
	}
	d = U
r:
	V = d + 180
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W < 100 {
		goto j
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	Y = d + 184
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2 + W
	Fn2228(m, d, X)
	a = m.M
	Z = d + 4
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aH == X {
		goto k
	}
	E = aH
A:
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	b3 = base.B2i32(i == E)
	if i == E {
		goto B
	}
	aI = i
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI
	if i == E {
		goto D
	}
	if i != 0 {
		E = i
		goto A
	}
D:
	if i == 0 {
		goto k
	}
	aa = d + 4
	j = i
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = (j + -1) & -4194304
	aL = aK + int32(uint32(j-aK)>>15)*60
	b4 = *(*int32)(unsafe.Add(a, uint32(aL+128)))
	F = aL - b4
	G = F + 124
	ab = 0
	b5 = Fn2223(m, G, ab, ab)
	a = m.M
	if b5 == ab {
		goto F
	}
	Fn2224(m, G, 0)
	a = m.M
	aM = F + 144
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	*(*int32)(unsafe.Add(a, uint32(aM))) = j
	aN = F + 148
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	aO = b7 + -1
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(aO)
	if aO&65535 != 0 {
		goto G
	}
	Fn2220(m, G)
	a = m.M
g:
	if aJ != 0 {
		j = aJ
		goto E
	}
k:
	ca = *(*int32)(unsafe.Add(a, _consts[43]))
	if ca != 0 {
		goto H
	}
	Fn2216(m, 20206064)
	a = m.M
H:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, _consts[44]))
	aR = 1
	if aR < aQ {
		goto I
	}
	ac = aR
J:
	aS = 1000000
	if ac < aS {
		goto K
	}
	aT = aS
L:
	if cb < aT {
		goto j
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d+184))) = aU
	Fn2230(m, d, aU)
	a = m.M
j:
	aV = Fn2231(m, d, l1, l3)
	a = m.M
	if aV != 0 {
		b = aV
		goto l
	}
	Fn2230(m, d, 1)
	a = m.M
	aW = Fn2231(m, d, l1, l3)
	a = m.M
	if aW != 0 {
		b = aW
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	Fn2215(m, 48, 17058196, D)
	a = m.M
	r = 0
a:
	m.G0 = D + 16
	return r
s:
	aG = T
	goto t
y:
	bR = aD
	goto z
B:
	aI = 0
	goto C
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	H = b9
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	I = *(*int32)(unsafe.Add(a, uint32(aa)))
	if I == H {
		goto N
	}
	aP = I
O:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP
	if I != H {
		H = I
		goto M
	}
	goto g
G:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F+138))))
	if b8&1 == 0 {
		goto g
	}
	Fn2221(m, G)
	a = m.M
	goto g
N:
	aP = j
	goto O
I:
	ac = aQ
	goto J
K:
	aT = ac
	goto L
l:
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if k != 0 {
		goto P
	}
	cc = Fn2226(m, d, l1, l2, 0, l4)
	a = m.M
	o = cc
c:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ch != ci {
		r = o
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if cj&1 != 0 {
		r = o
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aZ = 73
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if cl&4 != 0 {
		J = aZ
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+32)))
	s = cm + 3
	ad = int32(uint32(s) >> 2)
	if 19 < uint32(s) {
		goto Q
	}
	a0 = 1
	if 7 < uint32(s) {
		goto R
	}
	a1 = a0
S:
	J = a1
h:
	c = *(*int32)(unsafe.Add(a, uint32(b+44)))
	K = ck + J*12
	a5 = K + 712
	p = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if ae == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae+48))) = p
T:
	if p == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p+52))) = ae
U:
	a6 = K + 716
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b != cn {
		goto V
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = co
V:
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b != cp {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = p
	t = *(*int32)(unsafe.Add(a, uint32(K+720)))
	if 512 < uint32(t) {
		goto b
	}
	a7 = t + 3
	cq = *(*int32)(unsafe.Add(a, uint32(c+a7&-4+196)))
	if p != 0 {
		goto W
	}
	e = 17113920
X:
	if cq == e {
		goto b
	}
	l = int32(uint32(a7) >> 2)
	if uint32(t) < 5 {
		w = 0
		goto Y
	}
	if 16 < uint32(t) {
		goto Z
	}
	bb = (l + 1) & 14
aa:
	L = K + 700
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(L+8)))
	u = cr + 3
	v = int32(uint32(u) >> 2)
	if 19 < uint32(u) {
		goto ac
	}
	bc = 1
	if 7 < uint32(u) {
		goto ad
	}
	bd = bc
ae:
	af = bd
m:
	if uint32(L) <= uint32(c+712) {
		goto af
	}
	if bb == af {
		L = L + -12
		goto ab
	}
af:
	if uint32(v) < uint32(l) {
		goto ag
	}
	ag = l
ah:
	if uint32(l) < uint32(ag) {
		goto b
	}
	w = ag
Y:
	bh = l - w
	ah = (bh + 1) & 7
	if ah == 0 {
		aj = w
		goto ai
	}
	bi = ah
	ai = w<<2 + c + 196
aj:
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	bj = bi + -1
	if bj != 0 {
		bi = bj
		ai = ai + 4
		goto aj
	}
	aj = w + ah
ai:
	if uint32(bh) < 7 {
		goto b
	}
	bk = l - aj + 1
	f = c + aj<<2
ak:
	*(*int32)(unsafe.Add(a, uint32(f+224))) = e
	*(*int32)(unsafe.Add(a, uint32(f+220))) = e
	*(*int32)(unsafe.Add(a, uint32(f+216))) = e
	*(*int32)(unsafe.Add(a, uint32(f+212))) = e
	*(*int32)(unsafe.Add(a, uint32(f+208))) = e
	*(*int32)(unsafe.Add(a, uint32(f+204))) = e
	*(*int32)(unsafe.Add(a, uint32(f+200))) = e
	*(*int32)(unsafe.Add(a, uint32(f+196))) = e
	bl = bk + -8
	if bl != 0 {
		bk = bl
		f = f + 32
		goto ak
	}
b:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	ak = c + 1604
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = al
	if al == bm {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b
	*(*int32)(unsafe.Add(a, uint32(al+48))) = b
	cs = *(*int32)(unsafe.Add(a, uint32(c+1608)))
	A = cs
d:
	as = base.B2i32(A == 32776)
	at = b + 14
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if as == bE&1 {
		av = at
		aw = as
		ax = bE
		goto n
	}
	bF = at
	au = as
am:
	cv = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bG = cv + 176
	cw = *(*int32)(unsafe.Add(a, uint32(b+32)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	bH = cw * cx
	if au != 0 {
		goto an
	}
	bI = 0 - bH
ao:
	cy = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	av = bF
	aw = au
	ax = cz
n:
	cA = ax&254 | aw
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(cB) < 4 {
		goto e
	}
	ay = b + 40
	cC = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = cC
ap:
	O = *(*int32)(unsafe.Add(a, uint32(ay)))
	if O == B {
		goto aq
	}
	bJ = O
ar:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ
	if O != B {
		B = O
		goto ap
	}
	C = B & -4
	if C == 0 {
		goto e
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	bK = 1
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if bL != 0 {
		goto as
	}
	q = bK
	Q = C
i:
	if uint32(q) <= uint32(az) {
		goto at
	}
	Fn2215(m, 21, 17058476, 0)
	a = m.M
e:
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bO == 0 {
		goto o
	}
	bP = b + 16
	cH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if cH == 0 {
		goto au
	}
o:
	r = o
	goto a
P:
	if l4 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
av:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cd
	aX = b + 24
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cf = ce + 1
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(cf)
	if l2 == 0 {
		o = k
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if cg&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		o = k
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aY == 0 {
		o = k
		goto c
	}
	base.MemoryFill(m, k, int32(0), aY)
	o = k
	goto c
Q:
	if 32771 < uint32(s) {
		J = aZ
		goto h
	}
	if uint32(s) < 68 {
		goto aw
	}
	a2 = ad
ax:
	a3 = a2 + -1
	a4 = base.I32_clz(a3)
	J = int32(uint32(a3)>>(uint(29-a4)%32))&3 - a4<<2 + 121
	goto h
R:
	a1 = (ad + a0) & 14
	goto S
aw:
	a2 = (ad + 3) & 60
	goto ax
W:
	e = p
	goto X
Z:
	if uint32(t) < 65 {
		goto ay
	}
	a8 = l
az:
	a9 = a8 + -1
	ba = base.I32_clz(a9)
	bb = int32(uint32(a9)>>(uint(29-ba)%32))&3 - ba<<2 + 121
	goto aa
ay:
	a8 = (l + 3) & 60
	goto az
ac:
	if uint32(u) <= 32771 {
		goto aA
	}
	af = 73
	goto m
ad:
	bd = (v + bc) & 14
	goto ae
aA:
	if uint32(u) < 68 {
		goto aB
	}
	be = v
aC:
	bf = be + -1
	bg = base.I32_clz(bf)
	af = int32(uint32(bf)>>(uint(29-bg)%32))&3 - bg<<2 + 121
	goto m
aB:
	be = (v + 3) & 60
	goto aC
ag:
	ag = v + 1
	goto ah
al:
	*(*int32)(unsafe.Add(a, uint32(c+1600))) = b
	*(*int32)(unsafe.Add(a, uint32(ak))) = b
	h = *(*int32)(unsafe.Add(a, uint32(c+1608)))
	if 512 < uint32(h) {
		A = h
		goto d
	}
	bn = h + 3
	ct = *(*int32)(unsafe.Add(a, uint32(c+bn&-4+196)))
	if ct != b {
		goto aD
	}
	bo = 0
	am = b + 14
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bp&1 != 0 {
		bF = am
		au = bo
		goto am
	}
	av = am
	aw = bo
	ax = bp
	goto n
aD:
	n = int32(uint32(bn) >> 2)
	if uint32(h) < 5 {
		z = 0
		goto aE
	}
	if 16 < uint32(h) {
		goto aF
	}
	bt = (n + 1) & 14
aG:
	N = c + 1588
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(N+8)))
	x = cu + 3
	y = int32(uint32(x) >> 2)
	if 19 < uint32(x) {
		goto aI
	}
	bu = 1
	if 7 < uint32(x) {
		goto aJ
	}
	bv = bu
aK:
	an = bv
p:
	if uint32(N) <= uint32(c+712) {
		goto aL
	}
	if bt == an {
		N = N + -12
		goto aH
	}
aL:
	if uint32(y) < uint32(n) {
		goto aM
	}
	ao = n
aN:
	if uint32(n) < uint32(ao) {
		A = h
		goto d
	}
	z = ao
aE:
	bz = n - z
	ap = (bz + 1) & 7
	if ap == 0 {
		ar = z
		goto aO
	}
	aq = z<<2 + c + 196
	bA = ap
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = b
	bB = bA + -1
	if bB != 0 {
		aq = aq + 4
		bA = bB
		goto aP
	}
	ar = z + ap
aO:
	if uint32(bz) < 7 {
		A = h
		goto d
	}
	g = c + ar<<2
	bC = n - ar + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(g+224))) = b
	*(*int32)(unsafe.Add(a, uint32(g+220))) = b
	*(*int32)(unsafe.Add(a, uint32(g+216))) = b
	*(*int32)(unsafe.Add(a, uint32(g+212))) = b
	*(*int32)(unsafe.Add(a, uint32(g+208))) = b
	*(*int32)(unsafe.Add(a, uint32(g+204))) = b
	*(*int32)(unsafe.Add(a, uint32(g+200))) = b
	*(*int32)(unsafe.Add(a, uint32(g+196))) = b
	bD = bC + -8
	if bD != 0 {
		g = g + 32
		bC = bD
		goto aQ
	}
	A = h
	goto d
aF:
	if uint32(h) < 65 {
		goto aR
	}
	bq = n
aS:
	br = bq + -1
	bs = base.I32_clz(br)
	bt = int32(uint32(br)>>(uint(29-bs)%32))&3 - bs<<2 + 121
	goto aG
aR:
	bq = (n + 3) & 60
	goto aS
aI:
	if uint32(x) <= 32771 {
		goto aT
	}
	an = 73
	goto p
aJ:
	bv = (y + bu) & 14
	goto aK
aT:
	if uint32(x) < 68 {
		goto aU
	}
	bw = y
aV:
	bx = bw + -1
	by = base.I32_clz(bx)
	an = int32(uint32(bx)>>(uint(29-by)%32))&3 - by<<2 + 121
	goto p
aU:
	bw = (y + 3) & 60
	goto aV
aM:
	ao = y + 1
	goto aN
an:
	bI = bH
	goto ao
aq:
	bJ = B & 3
	goto ar
as:
	if az == 0 {
		q = bK
		Q = C
		goto i
	}
	P = bL
	aA = 1
aW:
	aB = aA + 1
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if bM == 0 {
		q = aB
		Q = P
		goto i
	}
	if uint32(aA) < uint32(az) {
		P = bM
		aA = aB
		goto aW
	}
	q = aB
	Q = P
	goto i
at:
	aC = b + 24
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if !(uint32(q) <= uint32(cD)) {
		Fn2215(m, 21, 17053793, 0)
		a = m.M
		goto e
	}
	bN = b + 20
	cE = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	*(*int32)(unsafe.Add(a, uint32(bN))) = C
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	cG = cF - q
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(cG)
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	bQ = b + 15
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	cJ = cI & 254
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(cJ)
	goto o
}
func Fn2516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, d, at, A, B, j, C, k, l, D, E, F, n, G, au, H int32
	var o, p, q, av, aw, I, ax, J, ay, e, az, K, b, aA, L, aB int32
	var aC, N, g, O, P, aD, Q, R, S, aE, T, h, U, V, r, W int32
	var X, s, Y, Z, aa, ab, t, ac, u, ad, ae, af, v, ag, ah, f int32
	var ai, aF, aj, ak, w, al, i, am, x, aG, y, an, ao, ap, aq, z int32
	var ar, c int32
	_ = aD
	as = m.G0
	d = as - 16
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if at != 20225472 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if A != -1 {
		f = A
		goto b
	}
h:
	B = Fn2165(m, l1)
	a = m.M
	if B != -1 {
		f = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20213584 {
		goto i
	}
	C = 20213584
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto j
	}
	l = j
k:
	if l != C {
		goto l
	}
	p = 1
f:
	if p == 0 {
		goto m
	}
i:
	q = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if I == q {
		J = q
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ax
n:
	ay = Fn4118(m, J, av)
	a = m.M
	if ay != 0 {
		goto o
	}
m:
	e = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	K = az + 88
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if aA == L {
		goto p
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aC + 88
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	if g == aB {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	c = e
a:
	m.G0 = d + 16
	return c
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = f
	ak = f
q:
	w = aj & ai
	if uint32(ai) < uint32(w+9) {
		goto r
	}
	al = 10
s:
	i = aF + w<<3
	am = al
t:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 0 {
		goto u
	}
	z = 0
g:
	if z != 0 {
		goto v
	}
	ar = 20150632
w:
	c = ar
	goto a
o:
	S = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aE + 88
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if h == S {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	X = r + W<<3
	if uint32(X) < uint32(r) {
		t = q
		goto x
	}
	s = r
	Y = 0
y:
	Z = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aa = (Z^Z<<16^89869747)*-650169129 ^ Y
	ab = s + 8
	if uint32(ab) <= uint32(X) {
		s = ab
		Y = aa
		goto y
	}
	t = aa
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (ac+W)&1 != 0 {
		goto z
	}
	u = t ^ -444359339
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (ac-ad)&1 != 0 {
		goto B
	}
	ae = u
C:
	af = 1927868237
	v = ae ^ (ad*af + af)
	ag = (int32(uint32(v)>>25)^int32(uint32(v)>>11)^v)*69069 + 907133923
	if ag == -1 {
		goto D
	}
	ah = ag
E:
	f = ah
	goto b
e:
	p = o
	goto f
j:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto e
	}
	n = k + 16
	G = F
F:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au == C {
		goto G
	}
	H = G + -1
	if H == 0 {
		o = E
		goto e
	}
	n = n + 4
	G = H
	goto F
H:
	o = 0
	goto e
l:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto k
	}
	goto H
G:
	p = 1
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	aD = Fn4103(m, L, 17037031, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		c = e
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = e
	goto a
z:
	u = t
	goto A
B:
	ae = u ^ 1827548628
	goto C
D:
	ah = 590923713
	goto E
I:
	aq = 0
	if y < aq {
		c = aq
		goto a
	}
	z = y
	goto g
r:
	al = 1
	goto s
J:
	ao = 5
	ap = int32(uint32(ak) >> (uint(ao) % 32))
	aj = ap + w*ao + 1
	ak = ap
	goto q
u:
	if x == l1 {
		z = 1
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != f {
		goto K
	}
	y = Fn2162(m, x, l1, 2)
	a = m.M
	if y != 0 {
		goto I
	}
K:
	an = am + -1
	if an != 0 {
		i = i + 8
		am = an
		goto t
	}
	goto J
v:
	ar = 20150616
	goto w
}
func Fn2549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, v, w, x, l, n, i, y, z, o, A, W, B, p, C int32
	var D, q, d, E, e, F, X, Y, Z, j, r, G, k, H, g, I int32
	var J, aa, s, K, ab, L, ac, N, ad, t, c, h, ae, af, ag, O int32
	var u, P, Q, ah, R, ai, aj, S, ak, T, U, f int32
	_, _ = W, Y
	V = m.G0
	b = V - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto c
	}
	x = 0
	q = x
	d = x
d:
	E = d - q + 1
	if 107374182 < uint32(E) {
		goto b
	}
	e = Fn2362(m, E*20)
	a = m.M
	if e == 0 {
		goto b
	}
	F = 0
	if F < d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1124
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 66
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1125
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 52
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1127
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 71
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 72
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1126
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 65
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 20215216
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 56
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	L = 4
	ac = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 | 16384
	N = 12
	ad = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (d+(ad^-1))<<2 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	t = 0
	c = Fn2642(m, t, b+N, t, t, 20216096)
	a = m.M
	Fn2365(m, e)
	a = m.M
	h = 0
	if c == h {
		f = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if ae&2 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+180)))
	O = ag + -1
	u = af + O*28
	P = u + 91548
	if 10 < uint32(O) {
		goto h
	}
	Q = u + 97240
i:
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	if ah == c {
		goto j
	}
	R = Q
k:
	ai = *(*int32)(unsafe.Add(a, uint32(R+16)))
	S = ai
l:
	ak = Fn2547(m, l0, S, d, q)
	a = m.M
	if ak <= -1 {
		goto m
	}
	f = c
a:
	m.G0 = b + 96
	return f
c:
	l = 0
	n = v + 8
	i = w
	y = l
	z = l
	o = l
n:
	A = o + 1
	W = base.B2i32(i == 16945670)
	if i == 16945670 {
		goto o
	}
	B = o
p:
	if i == 16945670 {
		goto q
	}
	p = y
r:
	C = z + 1
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != 0 {
		n = n + 8
		i = D
		y = p
		z = C
		o = B
		goto n
	}
	q = p
	d = C
	goto d
o:
	B = A
	goto p
q:
	p = A
	goto r
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Z
	r = 16
	G = d
	k = F
s:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == 16945670 {
		s = k
		goto t
	}
	g = e + k*20
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = I
	*(*int32)(unsafe.Add(a, uint32(g+8))) = r
	J = 4
	*(*int32)(unsafe.Add(a, uint32(g+J))) = 6
	aa = *(*int32)(unsafe.Add(a, uint32(j+J)))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aa
	s = k + I
t:
	K = G + -1
	if K != 0 {
		j = j + 8
		r = r + 4
		G = K
		k = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+s*20))) = 0
	goto f
b:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn1132(m, X)
	a = m.M
	f = 0
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = h
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = h
	goto a
g:
	aj = *(*int32)(unsafe.Add(a, uint32(c+132)))
	S = aj
	goto l
h:
	Q = P
	goto i
j:
	R = P
	goto k
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, U, V, A, n, o, p, B, C, D, E, F, q, G, W, r int32
	var s, t, H, I, J, K, L, u, N, k, O, X, l, f, P, a int32
	var v, w, x, Q, Y, Z, aa, e, R, ab, y, ac, ad, g, ae, af int32
	var ag, h, ah, ai, aj, ak, i, S, T, c, d, z int32
	j = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if j&64 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if l2 == U {
		goto h
	}
	return 0
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if G == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if l2 == W {
		goto j
	}
	return 0
h:
	if j&32 == 0 {
		goto k
	}
	A = l0 + 20
l:
	n = 0
	if l2 == n {
		q = n
		goto c
	}
	o = A
	p = l1
	B = l2
m:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if C != D {
		goto n
	}
	E = 1
	F = B + -1
	if F != 0 {
		o = o + E
		p = p + E
		B = F
		goto m
	}
	q = n
c:
	return base.B2i32(q == 0)
k:
	V = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	A = V
	goto l
n:
	q = C - D
	goto c
i:
	N = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if uint32(l2) <= uint32(k) {
		z = N
		goto d
	}
	if uint32(k) < uint32(int32(uint32(l2)>>2)) {
		z = N
		goto d
	}
	O = l0 + 28
	if j&32 != 0 {
		l = O
		goto o
	}
	X = *(*int32)(unsafe.Add(b, uint32(O)))
	l = X
o:
	f = l1 + l2
	P = 1
	if k < P {
		c = l1
		d = P
		goto a
	}
	a = l1
	v = l
	w = l
	x = l
	Q = k
p:
	switch int32(uint32(j)>>2)&7 + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	aa = *(*int32)(unsafe.Add(b, uint32(x)))
	e = aa
e:
	if 127 < uint32(e) {
		goto s
	}
	R = 0
	if f != a {
		goto t
	}
	c = f
	d = R
a:
	z = d & base.B2i32(c == f)
d:
	return z
j:
	r = 0
	if l2 == r {
		u = r
		goto f
	}
	s = G
	t = l1
	H = l2
u:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if I != J {
		goto v
	}
	K = 1
	L = H + -1
	if L != 0 {
		s = s + K
		t = t + K
		H = L
		goto u
	}
	u = r
f:
	return base.B2i32(u == 0)
v:
	u = I - J
	goto f
w:
	c = i
	d = S
	goto a
r:
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	e = Z
	goto e
q:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	e = Y
	goto e
b:
	S = 1
	T = Q + -1
	if T != 0 {
		a = i
		v = v + S
		w = w + 2
		x = x + 4
		Q = T
		goto p
	}
	goto w
s:
	if 2047 < uint32(e) {
		goto x
	}
	y = 0
	if f-a < 2 {
		c = a
		d = y
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if int32(uint32(e)>>6)|192 != ac {
		c = a
		d = y
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if e&63|128 != ad {
		c = a
		d = y
		goto a
	}
	i = a + 2
	goto b
t:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if e != ab {
		c = a
		d = R
		goto a
	}
	i = a + 1
	goto b
x:
	if 65535 < uint32(e) {
		goto y
	}
	g = 0
	if e&63488 == 55296 {
		c = a
		d = g
		goto a
	}
	if f-a < 3 {
		c = a
		d = g
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if int32(uint32(e)>>12)|224 != ae {
		c = a
		d = g
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if int32(uint32(e)>>6)&63|128 != af {
		c = a
		d = g
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if e&63|128 != ag {
		c = a
		d = g
		goto a
	}
	i = a + 3
	goto b
y:
	h = 0
	if f-a < 4 {
		c = a
		d = h
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if int32(uint32(e)>>18)|240 != ah {
		c = a
		d = h
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if int32(uint32(e)>>12)&63|128 != ai {
		c = a
		d = h
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if int32(uint32(e)>>6)&63|128 != aj {
		c = a
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if e&63|128 != ak {
		c = a
		d = h
		goto a
	}
	i = a + 4
	goto b
}
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, z, I, h, i, f, l, J, K, L, n, an, N, O, P, c int32
	var o, p, q, Q, A, R, S, j, r, k, g, T, U, V, s, ao int32
	var W, X, Y, t, u, d, v, Z, ap, e, aa, B, C, D, E, ab int32
	var ac, ad, ae, af, w, aq, ag, ah, ai, ar, x, as, aj, ak, y, al int32
	var F, G, at, am int32
	var b int64
	_, _, _ = an, ao, ap
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	z = 1
	I = z
	h = H
	i = z
	f = z
	l = H
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h+l))))
	if uint32(J) < uint32(K) {
		goto e
	}
	if J == K {
		goto f
	}
	L = 1
	c = i
	o = i + L
	p = L
	q = 0
a:
	Q = o + q
	if Q < l1 {
		I = Q
		h = c
		i = o
		f = p
		l = q
		goto d
	}
	A = 1
	R = 0
	S = A
	j = A
	r = R
	k = R
	g = A
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k+r))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S))))
	if uint32(U) <= uint32(T) {
		goto h
	}
	V = j + r + 1
	t = V
	u = 0
	d = k
	v = V - k
b:
	Z = t + u
	if Z < l1 {
		S = Z
		j = t
		r = u
		k = d
		g = v
		goto g
	}
	ap = base.B2i32(d < c)
	if d < c {
		goto i
	}
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = e
	aa = l2 + 12
	if d < c {
		goto k
	}
	B = v
l:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	C = 0
	if e == C {
		w = C
		goto c
	}
	D = l0
	E = l0 + B
	ab = e
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != ad {
		goto n
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto m
	}
	w = C
c:
	aq = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aq
	if w == 0 {
		goto o
	}
	ag = l1 - e
	if ag < e {
		goto p
	}
	ah = ag
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ah + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	ai = l1 + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai))))
	x = 0
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l0+-2+x))))
	if (as^ar)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1 - x
t:
	ak = 255
	if uint32(l1) < uint32(ak) {
		goto u
	}
	y = ak
v:
	b = base.I64_extend_i32_u(y) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	al = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(al))) = b
	F = l1 - y
	G = y + -1
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+at&63))) = uint8(G)
	am = F + 1
	if am < l1 {
		F = am
		G = G + -1
		goto w
	}
	return
e:
	P = i + l + 1
	c = h
	o = P
	p = P - h
	q = 0
	goto a
f:
	n = l + 1
	an = base.B2i32(n == f)
	if n == f {
		goto x
	}
	N = n
y:
	if n == f {
		goto z
	}
	O = 0
A:
	c = h
	o = O + i
	p = f
	q = N
	goto a
x:
	N = 0
	goto y
z:
	O = f
	goto A
h:
	if U != T {
		goto B
	}
	s = r + 1
	ao = base.B2i32(s == g)
	if s == g {
		goto C
	}
	W = s
D:
	if s == g {
		goto E
	}
	X = 0
F:
	t = X + j
	u = W
	d = k
	v = g
	goto b
B:
	Y = 1
	t = j + Y
	u = 0
	d = j
	v = Y
	goto b
C:
	W = 0
	goto D
E:
	X = g
	goto F
i:
	e = c
	goto j
k:
	B = p
	goto l
n:
	w = ac - ad
	goto c
p:
	ah = e
	goto q
s:
	aj = x + -1
	if 0 < ai+aj {
		x = aj
		goto r
	}
	goto t
u:
	y = l1
	goto v
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, as, b, i, C, at, o, D, au, av, aw, ax, ay, u, az int32
	var aA, E, aB, aC, v, d, aD, j, aE, aF, F, G, aG, k, aH, aI int32
	var H, I, w, f, J, p, q, aJ, aK, K, c, L, N, O, aL, P int32
	var Q, R, S, T, x, U, aM, V, aN, e, r, W, aO, aP, X, Y int32
	var Z, aQ, aa, ab, ac, s, t, aR, aS, ad, g, ae, af, ag, ah, y int32
	var ai, aT, aj, aU, z, h, aV, aW, ak, al, aX, l, aY, aZ, am, an int32
	var n, ao, ap, aq, ar int32
	_, _ = ax, aB
	if l1 == 0 {
		return 20198636
	}
	A = 16879720
	B = 0
	as = m.G0
	b = as - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(C) <= uint32(b) {
		u = B
		goto e
	}
	if uint32(b) < uint32(C+-16384) {
		u = B
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(b) < uint32(at) {
		goto m
	}
	o = i + 44
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	av = base.I32_div_s(au-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = Fn4108(m, i, aw, 16857192, b+16)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + -1
n:
	u = base.B2i32(D == 0)
e:
	m.G0 = b + 112
	if u != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+672)))
	v = 0
	d = Fn2626(m, aC, v, v)
	a = m.M
	if d == v {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3540(m, l0, aD)
	a = m.M
	if j == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	aF = Fn2171(m, d, aE, j)
	a = m.M
	if aF == -1 {
		n = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = Fn3540(m, l0, aG)
	a = m.M
	if k == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	aI = Fn2171(m, d, aH, k)
	a = m.M
	if aI == -1 {
		n = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if w == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < f {
		goto p
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	e = 0
h:
	if e == 0 {
		goto a
	}
	if f < 1 {
		h = e
		goto d
	}
	r = 0
	W = f
q:
	aO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+r)))
	X = Fn3540(m, l0, aP)
	a = m.M
	if X != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	return 0
m:
	az = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	aA = base.I32_div_s(az-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	E = b + 32
	aB = Fn12657(m, E, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	aW = Fn2171(m, d, aV, h)
	a = m.M
	if aW == -1 {
		n = h
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	l = Fn1648(m, aX)
	a = m.M
	if l == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+764)))
	aZ = Fn2171(m, d, aY, l)
	a = m.M
	if aZ == -1 {
		n = l
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	return d
o:
	ab = 0
	ac = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if t == ac {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))) = aS + -1
	Fn2197(m, t)
	a = m.M
	g = t
t:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = g + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = g + -4
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aT&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ab
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ab
	aj = ae + 3824
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	z = g
u:
	if z == 0 {
		goto a
	}
	h = z
	goto d
p:
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if q == J {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = aK + -1
	Fn2197(m, q)
	a = m.M
	c = q
w:
	if f != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
y:
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	x = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	U = c + -4
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aM&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	V = Q + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	e = c
	goto h
k:
	e = P
	goto h
v:
	K = Fn4220(m, 20187664)
	a = m.M
	if K == 0 {
		P = J
		goto k
	}
	c = K
	goto w
x:
	L = Fn2363(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = L
	if L != 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	aL = Fn4137(m)
	a = m.M
	P = aL
	goto k
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(aQ+r))) = X
	aa = W + -1
	if aa != 0 {
		r = r + 4
		W = aa
		goto q
	}
	h = e
	goto d
z:
	z = ac
	goto u
s:
	ad = Fn4220(m, 20187664)
	a = m.M
	if ad == 0 {
		goto z
	}
	g = ad
	goto t
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, c, t, u, e, v, w, f, x, y, g, z, A, h, B int32
	var C, i, D, E, j, F, G, k, H, I, l, J, K, n, L, N int32
	var o, O, P, p, Q, R, q, S, T, r, U, V, b int32
	_ = V
	s = m.G0
	d = 16
	c = s - d
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn586(m, u, l1, t)
	a = m.M
	switch e + 1 {
	case 0:
		b = e
	case 1:
		v = *(*int32)(unsafe.Add(a, uint32(l0+488)))
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		f = Fn586(m, w, l1, v)
		a = m.M
		switch f + 1 {
		case 0:
			b = f
		case 1:
			x = *(*int32)(unsafe.Add(a, uint32(l0+380)))
			y = *(*int32)(unsafe.Add(a, _consts[1]))
			g = Fn586(m, y, l1, x)
			a = m.M
			switch g + 1 {
			case 0:
				b = g
			case 1:
				z = *(*int32)(unsafe.Add(a, uint32(l0+324)))
				A = *(*int32)(unsafe.Add(a, _consts[1]))
				h = Fn586(m, A, l1, z)
				a = m.M
				switch h + 1 {
				case 0:
					b = h
				case 1:
					B = *(*int32)(unsafe.Add(a, uint32(l0+144)))
					C = *(*int32)(unsafe.Add(a, _consts[1]))
					i = Fn586(m, C, l1, B)
					a = m.M
					switch i + 1 {
					case 0:
						b = i
					case 1:
						D = *(*int32)(unsafe.Add(a, uint32(l0+368)))
						E = *(*int32)(unsafe.Add(a, _consts[1]))
						j = Fn586(m, E, l1, D)
						a = m.M
						switch j + 1 {
						case 0:
							b = j
						case 1:
							F = *(*int32)(unsafe.Add(a, uint32(l0+440)))
							G = *(*int32)(unsafe.Add(a, _consts[1]))
							k = Fn586(m, G, l1, F)
							a = m.M
							switch k + 1 {
							case 0:
								b = k
							case 1:
								H = *(*int32)(unsafe.Add(a, uint32(l0+280)))
								I = *(*int32)(unsafe.Add(a, _consts[1]))
								l = Fn586(m, I, l1, H)
								a = m.M
								switch l + 1 {
								case 0:
									b = l
								case 1:
									J = *(*int32)(unsafe.Add(a, uint32(l0+448)))
									K = *(*int32)(unsafe.Add(a, _consts[1]))
									n = Fn586(m, K, l1, J)
									a = m.M
									switch n + 1 {
									case 0:
										b = n
									case 1:
										L = *(*int32)(unsafe.Add(a, uint32(l0+80)))
										N = *(*int32)(unsafe.Add(a, _consts[1]))
										o = Fn586(m, N, l1, L)
										a = m.M
										switch o + 1 {
										case 0:
											b = o
										case 1:
											O = *(*int32)(unsafe.Add(a, uint32(l0+88)))
											P = *(*int32)(unsafe.Add(a, _consts[1]))
											p = Fn586(m, P, l1, O)
											a = m.M
											switch p + 1 {
											case 0:
												b = p
											case 1:
												Q = *(*int32)(unsafe.Add(a, uint32(l0+72)))
												R = *(*int32)(unsafe.Add(a, _consts[1]))
												q = Fn586(m, R, l1, Q)
												a = m.M
												switch q + 1 {
												case 0:
													b = q
												case 1:
													S = *(*int32)(unsafe.Add(a, uint32(l0+172)))
													T = *(*int32)(unsafe.Add(a, _consts[1]))
													r = Fn586(m, T, l1, S)
													a = m.M
													switch r + 1 {
													case 0:
														b = r
													case 1:
														*(*int32)(unsafe.Add(a, uint32(c))) = l1
														U = *(*int32)(unsafe.Add(a, _consts[5]))
														V = Fn4103(m, U, 16980487, c)
														a = m.M
														b = -1
													default:
														*(*int32)(unsafe.Add(a, uint32(l2))) = 13
														b = 0
													}
												default:
													*(*int32)(unsafe.Add(a, uint32(l2))) = 12
													b = 0
												}
											default:
												*(*int32)(unsafe.Add(a, uint32(l2))) = 11
												b = 0
											}
										default:
											*(*int32)(unsafe.Add(a, uint32(l2))) = 10
											b = 0
										}
									default:
										*(*int32)(unsafe.Add(a, uint32(l2))) = 9
										b = 0
									}
								default:
									*(*int32)(unsafe.Add(a, uint32(l2))) = 8
									b = 0
								}
							default:
								*(*int32)(unsafe.Add(a, uint32(l2))) = 7
								b = 0
							}
						default:
							*(*int32)(unsafe.Add(a, uint32(l2))) = 6
							b = 0
						}
					default:
						*(*int32)(unsafe.Add(a, uint32(l2))) = 5
						b = 0
					}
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
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, j, af, ag, s, ah, h, z, A, ai, c, aj, n, ak int32
	var al, am, an, ao, B, ap, C, aq, ar, D, as, at, t, au, o, E int32
	var F, av, aw, f, G, H, i, I, J, ax, d, ay, p, az, aA, aB int32
	var aC, aD, K, aE, L, aF, aG, N, aH, aI, u, aJ, q, O, P, Q int32
	var aK, aL, R, S, k, T, U, aM, aN, e, V, v, w, W, X, Y int32
	var Z, aa, aO, aP, ab, l, r, ac, x, ad, g int32
	_, _, _, _ = ao, as, aD, aH
	y = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	j = -1
	af = *(*int32)(unsafe.Add(a, uint32(l0+676)))
	ag = Fn2158(m, l1, af, b+12)
	a = m.M
	if ag < y {
		g = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ah, 16891792)
	a = m.M
	g = j
a:
	m.G0 = b + 16
	return g
h:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(z) <= uint32(b) {
		t = s
		goto f
	}
	if uint32(b) < uint32(z+-16384) {
		t = s
		goto f
	}
	A = 16932420
	ai = m.G0
	c = ai - 112
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(c) < uint32(aj) {
		goto i
	}
	n = h + 44
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak != 0 {
		C = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	al = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	am = base.I32_div_s(al-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	ao = Fn4108(m, h, an, 16857192, c+16)
	a = m.M
	B = -1
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + B
	C = B
j:
	m.G0 = c + 112
	if C != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = at
f:
	au = Fn3546(m, l0, t, b+8, l3)
	a = m.M
	if au != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0+876)))
	aw = Fn2158(m, l1, av, b+12)
	a = m.M
	if aw < 0 {
		g = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto k
	}
	if f != 20198636 {
		goto l
	}
k:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aK, 16891746)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		g = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		g = j
		goto a
	}
	x = -1
	ad = ac + x
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		g = x
		goto a
	}
	Fn2144(m, r)
	a = m.M
	g = x
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aL
	g = 0
	goto a
i:
	aq = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	ar = base.I32_div_s(aq-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	D = c + 32
	as = Fn12657(m, D, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(I) <= uint32(b) {
		u = f
		goto g
	}
	if uint32(b) < uint32(I+-16384) {
		u = f
		goto g
	}
	J = 16932420
	ax = m.G0
	d = ax - 112
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(d) < uint32(ay) {
		goto p
	}
	p = i + 44
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != 0 {
		L = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	aA = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	aB = base.I32_div_s(aA-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[46]))
	aD = Fn4108(m, i, aC, 16857192, d+16)
	a = m.M
	K = -1
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + K
	L = K
q:
	m.G0 = d + 112
	if L != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = aI
g:
	aJ = Fn3546(m, l0, u, b+4, l3)
	a = m.M
	if aJ != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
p:
	aF = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	aG = base.I32_div_s(aF-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	N = d + 32
	aH = Fn12657(m, N, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = 8
	S = 4
	k = *(*int32)(unsafe.Add(a, uint32(l3+S)))
	T = *(*int32)(unsafe.Add(a, uint32(k+S)))
	U = T + R
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aM) < uint32(U) {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	W = k
	X = T
	Y = U
	Z = aN
s:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = Y
	aa = Z + X
	if aa != 0 {
		goto t
	}
u:
	aO = Fn4137(m)
	a = m.M
	l = aO
v:
	if l != 0 {
		goto o
	}
	goto n
t:
	aP = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if ab == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = ab
w:
	l = aa
	goto v
r:
	e = Fn2362(m, 8208)
	a = m.M
	if e == 0 {
		goto u
	}
	V = 8
	*(*int32)(unsafe.Add(a, uint32(e+V))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 8192
	v = e + 16
	*(*int32)(unsafe.Add(a, uint32(e+12))) = v
	*(*int32)(unsafe.Add(a, uint32(k+V))) = e
	w = (e+23)&-8 - v
	*(*int32)(unsafe.Add(a, uint32(e+4))) = w
	W = e
	X = w
	Y = w + R
	Z = v
	goto s
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, f, aG, t, k, u, J, aH, i, K, v, aI, aJ, L, aK, N int32
	var O, o, w, aL, aM, aN, p, P, g, x, aO, Q, R, aP, y, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, S, T, U, V, b, aY, aZ, a0, q int32
	var W, h, z, a1, X, Y, a2, A, a3, a4, a5, a6, a7, a8, a9, ba int32
	var Z, aa, ab, ac, bb, d, ad, B, ae, bc, bd, r, s, be, bf, af int32
	var ag, C, l, ah, ai, aj, ak, al, D, am, bg, an, bh, e, E, ao int32
	var ap, aq, n, F, G, ar, bi, bj, bk, bl, bm, bn, j, as, at, H int32
	var au, av, aw, ax, ay, I, az, aA, bo, aB, aC, aD, aE, c int32
	var bp, bq, br, bs, bt, bu, bv int64
	aF = m.G0
	f = aF - 32
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	k = -1
	u = 16
	J = f + u
	aH = m.G0
	i = aH - u
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	K = t + 8
	br = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(i))) = br
	v = t + u
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = Fn3828(m, i, aI+1)
	a = m.M
	if aJ == k {
		w = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = aK
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if O == 0 {
		w = k
		goto e
	}
	o = L + N*44
	*(*int32)(unsafe.Add(a, uint32(o))) = 33
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	bs = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = bt
	w = 0
e:
	m.G0 = i + 16
	if -1 < w {
		goto q
	}
	aL = Fn4125(m)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aM != 1 {
		g = 0
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	g = p
f:
	x = l0 + 48
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn3919(m, aO)
	a = m.M
	Q = l0 + 52
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aP = *(*int32)(unsafe.Add(a, uint32(R+8)))
	y = aP + -1
	if y < 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+y<<2)))
	aS = Fn880(m, aR, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	aU = Fn513(m, aT, y)
	a = m.M
	if -1 < aU {
		goto s
	}
	Fn4119(m, 16891908, 0)
	a = m.M
s:
	if g == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	aX = Fn4546(m, aW, g)
	a = m.M
	if -1 < aX {
		goto g
	}
	Fn4119(m, 16935205, 0)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	Fn4105(m, aL)
	a = m.M
	c = k
a:
	m.G0 = f + 32
	return c
q:
	V = 1
	b = Fn3954(m, l0, V)
	a = m.M
	aY = Fn4125(m)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aZ != V {
		h = 0
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	q = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	h = q
h:
	z = l0 + 48
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn3919(m, a1)
	a = m.M
	X = l0 + 52
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = a2 + -1
	if A < 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+A<<2)))
	a5 = Fn880(m, a4, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = Fn513(m, a6, A)
	a = m.M
	if -1 < a7 {
		goto u
	}
	Fn4119(m, 16891908, 0)
	a = m.M
u:
	if h == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	ba = Fn4546(m, a9, h)
	a = m.M
	if -1 < ba {
		goto i
	}
	Fn4119(m, 16935205, 0)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	Fn4105(m, aY)
	a = m.M
	if b == 0 {
		c = k
		goto a
	}
	ac = -1
	bb = *(*int32)(unsafe.Add(a, uint32(b+72)))
	d = Fn501(m, bb)
	a = m.M
	if d != ac {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		c = ac
		goto a
	}
	B = -1
	ae = ad + B
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		c = B
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = B
	goto a
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	if g == S {
		goto b
	}
	goto g
t:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	if h == Z {
		goto c
	}
	goto i
v:
	if d != 0 {
		goto w
	}
	e = 20309452
d:
	if e != 0 {
		goto x
	}
	E = -1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		c = E
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		c = E
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = E
	goto a
x:
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < aq {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = aq + 1
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 20290248
	if d < 2 {
		goto j
	}
	n = 1
	F = e + 20
z:
	G = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ar = 4
	bi = *(*int32)(unsafe.Add(a, uint32(G+ar)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&ar != 0 {
		goto A
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	j = 0
k:
	if j != 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	H = -1
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		c = H
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		c = H
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = H
	goto a
w:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto d
	}
	if 20 < uint32(d) {
		goto C
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	r = bd + d<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	if s == bc {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))) = bf + -1
	Fn2197(m, s)
	a = m.M
	C = s
D:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	l = C
E:
	ah = d << 2
	if ah == 0 {
		goto F
	}
	base.MemoryFill(m, l+16, int32(0), ah)
F:
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	D = l + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	am = l + -4
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bg&3
	an = ai + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	e = l
	goto d
n:
	e = 0
	goto d
G:
	ag = Fn4137(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto E
	}
	goto n
m:
	af = Fn4222(m, 20216096, d)
	a = m.M
	if af != 0 {
		C = af
		goto D
	}
	goto n
C:
	if 536870907 < uint32(d) {
		goto G
	}
	goto m
j:
	ay = b + 72
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = e
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	if aA != 0 {
		goto o
	}
	Fn2144(m, I)
	a = m.M
o:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bv
	bo = Fn3870(m, l0, f, b, 0)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	aD = -1
	if bo == aD {
		goto H
	}
	aE = 0
I:
	c = aE
	goto a
B:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
J:
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	ax = n + 1
	if d != ax {
		n = ax
		F = F + 4
		goto z
	}
	goto j
A:
	if n < 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if n < bk {
		goto L
	}
K:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4116(m, bm, 16929500)
	a = m.M
	j = bl
	goto k
L:
	bn = *(*int32)(unsafe.Add(a, uint32(G+n<<2+16)))
	j = bn
	goto k
H:
	aE = aD
	goto I
}
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, q, b, B, g, C, aE, D, E, h, F, G, H, x, I, aF int32
	var aG, aH, aI, J, K, i, j, L, N, O, P, Q, R, aJ, aK, y int32
	var c, S, z, T, aL, aM, U, aN, e, r, V, k, aO, aP, s, W int32
	var X, Y, Z, aa, ab, aQ, aR, ac, aS, f, t, ad, l, aT, aU, u int32
	var ae, af, ag, ah, ai, n, aj, ak, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, al, am, an, a9, ao, ap, o, p, aq, ar int32
	var as, at, au, av, ba, aw, v, ax, ay, az, w, aA, aB, d int32
	var aC, A int64
	_, _ = aZ, a6
	aD = m.G0
	q = aD - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto q
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l1 == 0 {
		goto r
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == B {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto j
	}
	Fn2361(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if D == 0 {
		goto t
	}
	Fn2361(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if E == 0 {
		goto u
	}
	Fn2361(m, E)
	a = m.M
u:
	h = l0 + 20
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if F == 0 {
		goto v
	}
	Fn2361(m, F)
	a = m.M
v:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(h))) = aC
	G = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if G == 0 {
		goto w
	}
	Fn2361(m, G)
	a = m.M
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if H == 0 {
		goto x
	}
	Fn2361(m, H)
	a = m.M
x:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	d = 0
a:
	m.G0 = q + 16
	return d
r:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	switch I + 9 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	a5 = *(*int32)(unsafe.Add(a, _consts[50]))
	a6 = Fn4103(m, a5, 16958337, q)
	a = m.M
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a7 != 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if a8 != 0 {
		goto l
	}
	d = 0
	goto a
z:
	a4 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, a4, 16810397)
	a = m.M
	goto b
A:
	a3 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, a3, 16886669)
	a = m.M
	goto b
B:
	a2 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, a2, 16965662)
	a = m.M
	goto b
C:
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, a1, 16936714)
	a = m.M
	goto b
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, a0, 16903935)
	a = m.M
	goto b
E:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = Fn1132(m, aY)
	a = m.M
	goto b
F:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[51]))
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, aX, aW, aV)
	a = m.M
	goto b
y:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aG != 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aH != 0 {
		goto m
	}
	y = x
	c = 0
G:
	if y != 0 {
		goto H
	}
	S = l0 + 36
I:
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	if z == 0 {
		goto J
	}
	T = Fn12685(m, z)
	a = m.M
	if -1 < T {
		goto K
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aM, 16900328)
	a = m.M
	e = aL
L:
	if e == 0 {
		goto c
	}
	r = Fn4110(m, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if V != -5524 {
		goto M
	}
	Fn4127(m)
	a = m.M
N:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	s = aP
f:
	Fn4107(m, b, s, e)
	a = m.M
	Fn4130(m, b, r)
	a = m.M
	if c == 0 {
		goto O
	}
	W = Fn4110(m, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
P:
	Fn1102(m, W, c)
	a = m.M
	Fn4100(m, b, W)
	a = m.M
O:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z == 0 {
		ai = e
		goto n
	}
c:
	n = 0
	if c == n {
		d = n
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = n
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		d = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = n
	goto a
k:
	aF = Fn4054(m, l0+20)
	a = m.M
	d = aF
	goto a
m:
	aI = 0
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	K = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if K == aI {
		goto Q
	}
	i = Fn3052(m, K)
	a = m.M
	if i != 0 {
		goto R
	}
	Fn4127(m)
	a = m.M
Q:
	j = Fn4048(m, l0+20)
	a = m.M
	Fn4111(m, J, j)
	a = m.M
	if j == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N == 0 {
		Q = j
		goto o
	}
d:
	R = b + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = aK
	c = aJ
	goto G
o:
	Fn2144(m, Q)
	a = m.M
	goto d
R:
	Fn4111(m, J, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	Q = i
	goto o
n:
	Fn2144(m, ai)
	a = m.M
	goto c
J:
	aa = 16962247
	ab = Fn12685(m, aa)
	a = m.M
	if -1 < ab {
		goto S
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aR, 16900328)
	a = m.M
	f = aQ
T:
	if f == 0 {
		goto c
	}
	t = Fn4110(m, b)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad != -5524 {
		goto U
	}
	Fn4127(m)
	a = m.M
V:
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	u = aU
g:
	Fn4107(m, b, u, f)
	a = m.M
	Fn4130(m, b, t)
	a = m.M
	if c == 0 {
		goto W
	}
	ae = Fn4110(m, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
X:
	Fn1102(m, ae, c)
	a = m.M
	Fn4100(m, b, ae)
	a = m.M
W:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto c
	}
	ai = f
	goto n
H:
	S = y + 4
	goto I
K:
	U = 0
	aN = Fn3050(m, z, T, 1, U, U)
	a = m.M
	e = aN
	goto L
M:
	k = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	if k == 0 {
		goto N
	}
	if r == 0 {
		s = k
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aO != k {
		s = k
		goto f
	}
	Fn4100(m, b, r)
	a = m.M
	s = k
	goto f
S:
	ac = 0
	aS = Fn3050(m, aa, ab, 1, ac, ac)
	a = m.M
	f = aS
	goto T
U:
	l = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[52])))
	if l == 0 {
		goto V
	}
	if t == 0 {
		u = l
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aT != l {
		u = l
		goto g
	}
	Fn4100(m, b, t)
	a = m.M
	u = l
	goto g
l:
	al = 0
	am = b + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	a9 = 0
	ao = *(*int32)(unsafe.Add(a, _consts[51]))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ap == a9 {
		goto Y
	}
	o = Fn3052(m, ap)
	a = m.M
	if o != 0 {
		goto Z
	}
	Fn4127(m)
	a = m.M
Y:
	p = Fn4048(m, l0+20)
	a = m.M
	Fn4111(m, ao, p)
	a = m.M
	if p == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar == 0 {
		au = p
		goto p
	}
e:
	av = b + 88
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = an + 24
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba
	if v == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	az = b + 88
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = an
	if w == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	d = al
	goto a
p:
	Fn2144(m, au)
	a = m.M
	goto e
Z:
	Fn4111(m, ao, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto e
	}
	au = o
	goto p
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, A, d, j, B, C, c, k, l, f, n, D, o, g, p int32
	var q, r, s, h, t, u, v, w, x, i, y, z int32
	e = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = m.G0
	d = A - 48
	m.G0 = d
	j = d + 12
	Fn2994(m, j)
	a = m.M
	B = Fn3065(m, j, l2, l3)
	a = m.M
	if -1 < B {
		C = Fn3011(m, d+12)
		a = m.M
		c = C
	} else {
		Fn2998(m, d+12)
		a = m.M
		c = 0
	}
	m.G0 = d + 48
	if c == 0 {
	} else {
		Fn4107(m, l0, l1, c)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(D)
	o = f + 28
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	if g == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = q
			if q != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	}
	s = f + 24
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	if h == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = u
			if u != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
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
	x = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	if i == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = z
			if z != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	return
}
func Fn4168(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, w, j, x, X, Y, y, z, A, b, Z, aa, B, ab, ac int32
	var C, k, c, e, l, h, D, ad, E, n, F, ae, af, G, ag, ah int32
	var ai, H, I, J, aj, d, K, L, N, O, o, f, p, ak, P, Q int32
	var al, q, r, am, an, ao, ap, R, S, T, aq, s, t, U, u, g int32
	var ar, V, as, at, W int32
	_ = aa
	if l0 != 0 {
		goto d
	}
	A = 0
e:
	b = Fn2362(m, A)
	a = m.M
	if b != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn1132(m, Z)
	a = m.M
	return -1
d:
	i = l0
g:
	*(*int32)(unsafe.Add(a, uint32(i+40))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if v != 0 {
		i = v
		goto g
	}
	w = 0
	j = l0
h:
	x = j + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Y = X & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Y)
	y = w + 4
	z = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if z != 0 {
		w = y
		j = z
		goto h
	}
	A = y
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	B = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = ab | 2
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ac)
	C = b + 4
	if uint32(C) <= uint32(b) {
		goto i
	}
	k = C
j:
	c = k + -4
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == 0 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if D < 1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+12)))
	E = ad + D<<5 + -32
	if E == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	F = n + -74
	if 30 < uint32(F) {
		goto k
	}
	if int32(1)<<(uint(F)%32)&1610612743 != 0 {
		d = c
		goto a
	}
k:
	switch n + -257 {
	case 0, 3:
		d = c
		goto a
	case 1, 2:
		goto b
	default:
	}
	if n == 33 {
		d = c
		goto a
	}
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+48))))
	if ae&2 != 0 {
		H = h
		I = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	G = af + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ah = ag | 2
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	H = ai
	I = k
l:
	J = H + 40
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
	d = I
a:
	K = e + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1 <= L {
		goto m
	}
	u = d
n:
	if uint32(b) < uint32(u) {
		k = u
		goto j
	}
	Fn2365(m, b)
	a = m.M
	if l0 != 0 {
		goto c
	}
o:
	return 0
c:
	g = l0
p:
	ar = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if ar != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	V = g + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	at = as & 251
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(at)
q:
	W = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if W != 0 {
		g = W
		goto p
	}
	goto o
i:
	Fn2365(m, b)
	a = m.M
	goto c
m:
	N = 0
	O = N
	o = N
	f = d
	p = L
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e+12)))
	P = ak + o
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 4294967292 < uint32(Q+-266) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[53])))
	if al&8 == 0 {
		s = f
		t = p
		goto t
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(P+24)))
	r = q + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if am&2 != 0 {
		R = f
		S = p
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = an | 2
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	R = f + 4
	S = ap
u:
	T = q + 40
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	s = R
	t = S
t:
	U = O + 1
	if U < t {
		O = U
		o = o + 32
		f = s
		p = t
		goto r
	}
	u = s
	goto n
}
func Fn4177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, e, d, k, w, x, y, z int64
	var A, B, C, l, D, S, g, h, E, n, T, F, U, V, G, o int32
	var H, I, c, i, W, J, p, K, L, q, X, N, Y, Z, aa, f int32
	var j, ab, O, P, ac, ad, r, Q, s, ae, R, af, ag int32
	t = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	A = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 1 {
		k = t
		c = B
		goto h
	}
	C = 0
	b = t
	l = C
	D = C
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = S + l
	h = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if h == 0 {
		goto c
	}
	E = h + 32
	u = *(*int64)(unsafe.Add(a, uint32(E)))
	v = u | b
	if u == v {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = v
	n = h + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T&2 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = U | 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
c:
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if 63 < G {
		d = b
		goto a
	}
	e = int64(1) << (uint(base.I64_extend_i32_u(G)) % 64)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	switch o + -83 {
	case 0:
		goto j
	case 1:
		goto g
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		d = b
		goto a
	case 4:
		goto k
	case 28:
		goto l
	default:
	}
	if o == 266 {
		goto g
	}
	if o != 61 {
		d = b
		goto a
	}
g:
	d = e | b
a:
	H = D + 1
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if H < I {
		b = d
		l = l + 32
		D = H
		goto i
	}
	k = d
	c = I
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i == 0 {
		f = c
		goto d
	}
	if c < 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = W + c<<5 + -32
	if J == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = p + -74
	if 30 < uint32(K) {
		goto m
	}
	if int32(1)<<(uint(K)%32)&1610612743 != 0 {
		j = c
		goto f
	}
m:
	switch p + -257 {
	case 0, 3:
		j = c
		goto f
	case 1, 2:
		goto e
	default:
	}
	if p == 33 {
		j = c
		goto f
	}
e:
	L = i + 32
	w = *(*int64)(unsafe.Add(a, uint32(L)))
	x = w | k
	if w == x {
		f = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = x
	q = i + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X&2 != 0 {
		f = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = Y | 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = aa
d:
	if f < 1 {
		goto b
	}
	j = f
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	O = ab + j<<5
	P = O + -32
	if P == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac<<3)+uint32(_consts[53]))))
	if ad&8 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(O+-8)))
	Q = r + 32
	y = *(*int64)(unsafe.Add(a, uint32(Q)))
	z = y | k
	if y == z {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = z
	s = r + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae&2 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ag = af | 2
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
b:
	return
j:
	if e&b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 87
n:
	d = b & (e ^ -1)
	goto a
k:
	d = b & (e ^ -1)
	goto a
l:
	d = b & (e ^ -1)
	goto a
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, g, Q, R, d, aM, aN, k, aO, aP, aQ, l, S, aR, T int32
	var aS, U, aT, aU, n, aV, aW, aX, o, V, aY, W, aZ, X, a0, a1 int32
	var p, a2, a3, a4, q, Y, a5, Z, a6, aa, ab, a7, a8, r, a9, ba int32
	var bb, s, ac, bc, ad, bd, ae, af, be, bf, t, bg, bh, bi, u, ag int32
	var bj, ah, bk, ai, bl, bm, v, bn, bo, bp, I, aj, ak, J, bq, h int32
	var K, al, am, an, br, ao, bs, w, ap, L, aq, bt, x, bu, ar, y int32
	var as, z, A, bv, B, at, bw, au, av, e, i, bx, aw, by, ax, ay int32
	var az, N, bz, j, O, aA, aB, aC, bA, aD, bB, C, aE, P, aF, bC int32
	var D, bD, aG, E, aH, F, G, bE, H, aI, bF, aJ, aK, f, c int32
	var bG, bH int64
	_, _, _, _, _, _ = bs, bu, bv, bB, bD, bE
	aL = m.G0
	b = aL - 48
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	if l2 != 6 {
		goto f
	}
	if l3 == 0 {
		d = l1
		goto i
	}
f:
	g = 0
	Q = 6
	R = Fn4244(m, l1, l2, g, l3, 20238020, Q, Q, g, g, b)
	a = m.M
	if R == g {
		c = g
		goto a
	}
	d = R
i:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = m.G0
	k = aN - 16
	m.G0 = k
	aO = Fn1653(m, aM, k+12)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aP == 0 {
		l = aO
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aQ, 16791302)
	a = m.M
	l = -1
j:
	m.G0 = k + 16
	if l != -1 {
		goto g
	}
	S = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if T == S {
		U = S
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aS
k:
	if U == 0 {
		goto g
	}
	c = 0
a:
	m.G0 = b + 48
	return c
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aU = m.G0
	n = aU - 16
	m.G0 = n
	aV = Fn1653(m, aT, n+12)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aW == 0 {
		o = aV
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aX, 16791302)
	a = m.M
	o = -1
l:
	m.G0 = n + 16
	if o != -1 {
		goto m
	}
	V = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if W == V {
		X = V
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aZ
n:
	if X != 0 {
		c = 0
		goto a
	}
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a1 = m.G0
	p = a1 - 16
	m.G0 = p
	a2 = Fn1653(m, a0, p+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a3 == 0 {
		q = a2
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a4, 16791302)
	a = m.M
	q = -1
o:
	m.G0 = p + 16
	if q != -1 {
		goto p
	}
	Y = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if Z == Y {
		aa = Y
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = a6
q:
	if aa != 0 {
		c = 0
		goto a
	}
p:
	ab = 12
	a7 = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	a8 = m.G0
	r = a8 - 16
	m.G0 = r
	a9 = Fn1653(m, a7, r+ab)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ba == 0 {
		s = a9
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bb, 16791302)
	a = m.M
	s = -1
r:
	m.G0 = r + 16
	if s != -1 {
		goto s
	}
	ac = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if ad == ac {
		ae = ac
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = bd
t:
	if ae != 0 {
		c = 0
		goto a
	}
s:
	af = 16
	be = *(*int32)(unsafe.Add(a, uint32(d+af)))
	bf = m.G0
	t = bf - af
	m.G0 = t
	bg = Fn1653(m, be, t+12)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bh == 0 {
		u = bg
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bi, 16791302)
	a = m.M
	u = -1
u:
	m.G0 = t + 16
	if u != -1 {
		goto v
	}
	ag = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if ah == ag {
		ai = ag
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bk
w:
	if ai != 0 {
		c = 0
		goto a
	}
v:
	bl = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bm = m.G0
	v = bm - 16
	m.G0 = v
	bn = Fn1653(m, bl, v+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bo == 0 {
		I = bn
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bp, 16791302)
	a = m.M
	I = -1
x:
	m.G0 = v + 16
	if I == -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 429496729644
	aj = l0 + 8
	bG = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	ak = b + 32
	J = l0 + 16
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	h = bq + 1
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if K != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if h < al {
		goto A
	}
	am = h
B:
	an = am + al
	br = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ao = Fn2363(m, an, br)
	a = m.M
	if ao != 0 {
		z = ao
		A = an
		goto b
	}
	bs = Fn4137(m)
	a = m.M
	B = -1
d:
	if B != -1 {
		goto C
	}
	c = 0
	goto a
h:
	c = 20198636
	goto a
y:
	i = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aw == i {
		ax = i
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = by
D:
	if ax != 0 {
		c = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 429496729644
	ay = l0 + 8
	bH = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	az = b + 32
	N = l0 + 16
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	j = bz + 1
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	if O != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if j < aA {
		goto F
	}
	aB = j
G:
	aC = aB + aA
	bA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aD = Fn2363(m, aC, bA)
	a = m.M
	if aD != 0 {
		F = aD
		G = aC
		goto c
	}
	bB = Fn4137(m)
	a = m.M
	H = -1
e:
	if H == -1 {
		c = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aI
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bF
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK == 0 {
		c = i
		goto a
	}
	f = aI + aJ*44
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = u
	*(*int32)(unsafe.Add(a, uint32(f+12))) = s
	*(*int32)(unsafe.Add(a, uint32(f+8))) = q
	*(*int32)(unsafe.Add(a, uint32(f+4))) = o
	goto h
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aj))) = at
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bw
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	if av != 0 {
		goto H
	}
	c = 0
	goto a
I:
	bv = Fn4137(m)
	a = m.M
	B = -1
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(b+36))) = A
	B = 0
	goto d
z:
	w = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h < w {
		z = K
		A = w
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+40)))
	L = ap * w
	aq = w << 1
	if h < aq {
		x = aq
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+44)))
	x = bt + h
J:
	if -1 < L {
		goto K
	}
	bu = Fn4137(m)
	a = m.M
	B = -1
	goto d
A:
	am = 0
	goto B
K:
	ar = x * ap
	y = Fn2364(m, K, ar)
	a = m.M
	if y == 0 {
		goto I
	}
	as = ar - L
	if as == 0 {
		z = y
		A = x
		goto b
	}
	base.MemoryFill(m, y+L, int32(0), as)
	z = y
	A = x
	goto b
H:
	e = at + au*44
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e+20))) = I
	*(*int32)(unsafe.Add(a, uint32(e+16))) = u
	*(*int32)(unsafe.Add(a, uint32(e+12))) = s
	*(*int32)(unsafe.Add(a, uint32(e+8))) = q
	*(*int32)(unsafe.Add(a, uint32(e+4))) = o
	goto h
L:
	bE = Fn4137(m)
	a = m.M
	H = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(az))) = F
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	H = 0
	goto e
E:
	C = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if j < C {
		F = O
		G = C
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	P = aE * C
	aF = C << 1
	if j < aF {
		D = aF
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+44)))
	D = bC + j
M:
	if -1 < P {
		goto N
	}
	bD = Fn4137(m)
	a = m.M
	H = -1
	goto e
F:
	aB = 0
	goto G
N:
	aG = D * aE
	E = Fn2364(m, O, aG)
	a = m.M
	if E == 0 {
		goto L
	}
	aH = aG - P
	if aH == 0 {
		F = E
		G = D
		goto c
	}
	base.MemoryFill(m, E+P, int32(0), aH)
	F = E
	G = D
	goto c
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, O, b, n, P, y, o, Q, R, p, z, S, T, A, i, B int32
	var q, r, c, s, C, U, V, W, X, j, Y, D, E, F, f, d int32
	var Z, G, H, g, t, u, v, w, aa, k, ab, I, J, K, h, e int32
	var ac, L, ad int32
	var l, N int64
	_, _, _, _, _, _, _, _, _ = R, S, T, X, Y, Z, aa, ab, ac
	x = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	if l1 == x {
		goto a
	}
	n = 0
	P = m.G0
	y = 16
	o = P - y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	Q = Fn5018(m, l1, 16786290, n, n)
	a = m.M
	m.G0 = o + y
	if -1 < Q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952688
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786266
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 16
	return
a:
	R = 920
	p = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if p != 0 {
		goto j
	}
	z = 1
k:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(z)
	if p == 0 {
		goto l
	}
	S = Fn4595(m, 20243960, -1, 0)
	a = m.M
l:
	T = 936
	l = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = l + 1
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	if A != 0 {
		goto m
	}
	i = 20309512
	*(*int32)(unsafe.Add(a, _consts[56])) = i
	*(*int32)(unsafe.Add(a, _consts[57])) = i
	Fn4758(m, b, i, l, 0)
	a = m.M
	s = i
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = s
	t = U
	u = V
	v = W
	w = C
c:
	aa = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto p
	}
	I = k
q:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(I)
	if k == 1 {
		goto d
	}
	J = 20243960
	K = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if K&1 == 0 {
		goto e
	}
	h = K
r:
	if h&2 == 0 {
		goto s
	}
	Fn4674(m, J, 1904, J)
	a = m.M
d:
	if g == 0 {
		goto f
	}
	if g == 20309512 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	Fn2361(m, ad)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
j:
	z = p
	goto k
g:
	H = 0
	g = H
	t = H
	u = 16952822
	v = B
	w = q
	goto c
m:
	B = 16786266
	q = 1
	r = Fn2359(m, q, 115707)
	a = m.M
	if r == 0 {
		goto g
	}
	c = (r + 11) & -8
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = r
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, c, int32(17369208), int32(115696))
	if !(0 <= l) {
		g = c
		t = 0
		u = 16992101
		v = B
		w = q
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = c
	Fn4758(m, b, c, l, A)
	a = m.M
	s = c
	goto n
o:
	X = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	Y = base.B2i32(j == 1)
	if j == 1 {
		goto t
	}
	D = j
u:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(D)
	if j == 1 {
		goto h
	}
	E = 20243960
	F = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if F&1 == 0 {
		goto i
	}
	f = F
v:
	if f&2 == 0 {
		goto w
	}
	Fn4674(m, E, 1904, E)
	a = m.M
h:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
t:
	D = 0
	goto u
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto i
w:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	Z = base.B2i32(d == f&255)
	if d == f&255 {
		goto y
	}
	G = d
z:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(G)
	if d == f&255 {
		goto h
	}
	if d&1 != 0 {
		f = d
		goto v
	}
	goto x
y:
	G = 0
	goto z
p:
	I = 0
	goto q
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto e
s:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	ac = base.B2i32(e == h&255)
	if e == h&255 {
		goto B
	}
	L = e
C:
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(L)
	if e == h&255 {
		goto d
	}
	if e&1 != 0 {
		h = e
		goto r
	}
	goto A
B:
	L = 0
	goto C
}
func Fn4762(m *base.Module, l0 int32) {
	a := m.M
	var I, J, f, h, d, K, L, s, N, i, O, t, u, c, P, v int32
	var w, x, b, n, y, Q, z, o, p, q, A, R, S, B, T, U int32
	var j, V, C, D, g, e, W, E, X, F, Y, G, Z, H, aa, ab int32
	var ac, k, l, ad, ae, af, ag, ah, ai, aj, r, ak, al, am, an, ao int32
	var ap int32
	_, _, _, _, _, _, _, _, _, _ = Q, V, W, ab, ad, af, ag, ah, ai, aj
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == I {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l0 != K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if L != 0 {
	}
	s = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N & -17
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = i
	*(*int32)(unsafe.Add(a, _consts[13])) = i
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4267(m, O, d, i)
	a = m.M
a:
	t = l0 + 3696
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto e
	}
	c = u
f:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == P {
		goto g
	}
	v = 0
	Fn4763(m, c, v, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != w+114856 {
		goto h
	}
	base.MemoryCopy(m, c, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(w+3700))) = c
i:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if x != 0 {
		c = x
		goto f
	}
e:
	b = h + 920
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto j
	}
	y = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if n == 0 {
		goto l
	}
	Q = Fn4595(m, b, -1, 0)
	a = m.M
l:
	z = h + 924
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o == 0 {
		goto b
	}
	if o == l0 {
		A = z
		goto m
	}
	p = o
n:
	q = *(*int32)(unsafe.Add(a, uint32(p+3644)))
	if q == 0 {
		goto b
	}
	if q != l0 {
		p = q
		goto n
	}
	A = p + 3644
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if R != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+3644)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	B = h + 928
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != l0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h+924)))
	if U != 0 {
		goto q
	}
p:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	V = base.B2i32(j == 1)
	if j == 1 {
		goto r
	}
	C = j
s:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	if j == 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D&1 == 0 {
		goto d
	}
	g = D
t:
	if g&2 == 0 {
		goto u
	}
	Fn4674(m, b, 1904, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	Fn2361(m, X)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))) = 0
	Fn4467(m, l0+4136)
	a = m.M
	if l0 == 20309512 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	Fn2361(m, Y)
	a = m.M
v:
	m.G0 = f + 16
	return
q:
	ao = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = Fn12625(m, ao)
	a = m.M
	Fn4723(m, ap, 1, 16913923, 16810238, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, _consts[62]))
	an = Fn12625(m, am)
	a = m.M
	Fn4723(m, an, 1, 16913923, 16846771, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	al = Fn12625(m, ak)
	a = m.M
	Fn4723(m, al, 1, 16913923, 16866261, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	G = 16846573
	Z = m.G0
	H = Z - 16
	m.G0 = H
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aa != 0 {
		goto w
	}
	ab = 0
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(ac)
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	l = Fn12625(m, k)
	a = m.M
	ad = Fn5242(m, l, 17052848, 20)
	a = m.M
	ae = Fn12685(m, G)
	a = m.M
	af = Fn5242(m, l, G, ae)
	a = m.M
	ag = Fn5242(m, l, 17053073, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f
	ah = Fn12717(m, k, 16791537, f)
	a = m.M
	ai = Fn12637(m, 10, k)
	a = m.M
	aj = Fn12620(m, k)
	a = m.M
	r = 0
	Fn4723(m, l, r, r, r, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2361(m, c)
	a = m.M
	goto i
j:
	y = n
	goto k
r:
	C = 0
	goto s
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto d
u:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	W = base.B2i32(e == g&255)
	if e == g&255 {
		goto y
	}
	E = e
z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto t
	}
	goto x
y:
	E = 0
	goto z
w:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4845(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, a4, l, a5, a6, O, a7, P, a8, Q, a9, ba, D, bb, bc, R int32
	var bd, S, be, bf, bg, bh, bi, T, e, b, U, bj, V, s, W, X int32
	var bk, bl, bm, n, bn, bo, Y, Z, h, aa, bp, ab, E, bq, ac, ad int32
	var ae, af, ag, br, ah, bs, ai, aj, bt, ak, t, al, am, u, an, ao int32
	var v, ap, aq, ar, as, c, at, F, bu, au, w, bv, bw, bx, by, bz int32
	var bA, bB, bC, av, bD, G, aw, bE, ax, x, ay, az, y, bF, H, f int32
	var o, aA, aB, aC, z, aD, aE, aF, aG, I, aH, aI, i, J, aJ, bG int32
	var aK, A, aL, aM, j, bH, d, p, bI, aN, aO, bJ, bK, bL, bM, bN int32
	var bO, bP, q, K, bQ, bR, bS, aP, aQ, aR, bT, bU, bV, k, aS, bW int32
	var aT, B, aU, aV, bX, aW, bY, aX, L, bZ, C, aY, aZ, a0, a1, a2 int32
	var g int32
	var b0, a3, N int64
	_, _, _, _, _, _ = bh, bz, bL, bP, bV, bX
	r = 0
	a4 = m.G0
	l = a4 - 16
	m.G0 = l
	a5 = *(*int32)(unsafe.Add(a, _consts[64]))
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if O == r {
		P = r
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = a7
z:
	a8 = Fn4118(m, P, a5)
	a = m.M
	if a8 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 1
	g = r
a:
	m.G0 = l + 16
	return g
A:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q != 0 {
		goto B
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[65])))
	if ba != 0 {
		g = r
		goto a
	}
	D = 0
	bb = *(*int32)(unsafe.Add(a, _consts[66]))
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if R == D {
		S = D
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = bd
D:
	be = Fn4118(m, S, bb)
	a = m.M
	if be == 0 {
		g = D
		goto a
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[67]))
	bh = Fn12620(m, bg)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bi + 88
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	b = Fn2167(m, e, 20286924)
	a = m.M
	if b != 0 {
		goto E
	}
	U = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bj + 88
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	if s == U {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	c = e
F:
	at = 20299796
	F = l + 12
	bu = m.G0
	au = 16
	w = bu - au
	m.G0 = w
	bv = *(*int32)(unsafe.Add(a, _consts[68]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&au != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = Fn4103(m, by, 17050044, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	G = -1
m:
	m.G0 = w + 16
	if -1 < G {
		goto H
	}
	aw = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bE + 88
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if x == aw {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto c
	}
	Fn2144(m, x)
	a = m.M
c:
	aW = 0
	bY = m.G0
	aX = 16
	L = bY - aX
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aW
	bZ = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn5016(m, 20299796, bZ, 17063705, aW)
	a = m.M
	m.G0 = L + aX
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if C == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	if c == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2
	g = a2
	goto a
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	goto C
E:
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == 0 {
		goto I
	}
	bm = m.G0
	n = bm - 16
	m.G0 = n
	if b != 0 {
		goto J
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	N = -1
n:
	m.G0 = n + 16
	af = base.I32_wrap_i64(N)
	if af != -1 {
		u = af
		goto i
	}
	ag = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if ah == ag {
		ai = ag
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bs
K:
	if ai != 0 {
		goto L
	}
	u = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	v = 1
	if e == 0 {
		g = v
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		g = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		g = v
		goto a
	}
	Fn2144(m, e)
	a = m.M
	g = v
	goto a
M:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	c = b
	goto F
I:
	if b != 20198636 {
		goto M
	}
	u = 0
	goto i
J:
	bn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+84)))
	Y = bo & 16777216
	if Y != 0 {
		h = b
		goto q
	}
	Z = Fn507(m, b)
	a = m.M
	if Z != 0 {
		h = Z
		goto q
	}
	N = -1
	goto n
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(aa) {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_s(bp * (1 - aa&3))
	ac = 0
O:
	if Y != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	b0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if ac != 0 {
		goto P
	}
	a3 = b0
Q:
	N = a3
	goto n
N:
	ab = 8
	E = 1
	bq = Fn1664(m, h, n+ab, ab, E, E, E)
	a = m.M
	ac = int32(uint32(bq) >> 31)
	goto O
P:
	a3 = -1
	goto Q
L:
	aj = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bt + 88
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	if t == aj {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	u = -1
	goto i
H:
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if y == 0 {
		goto r
	}
	if y == 20198636 {
		goto r
	}
	if y != 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bF, 16925952)
	a = m.M
	J = -1
s:
	if -1 < J {
		goto c
	}
	aJ = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = bG + 88
	A = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	if A == aJ {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto l
	}
	Fn2144(m, A)
	a = m.M
l:
	goto c
G:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	av = *(*int32)(unsafe.Add(a, uint32(bC+3840)))
	if av == 0 {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = bA
		goto m
	}
	bD = Fn1799(m, av, at, F)
	a = m.M
	G = bD
	goto m
r:
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	bH = m.G0
	d = bH - 16
	m.G0 = d
	p = -1
	bI = Fn6923(m)
	a = m.M
	if bI != 0 {
		k = p
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+788)))
	if uint32(aO) <= uint32(d) {
		goto t
	}
	if uint32(d) < uint32(aO+-16384) {
		goto t
	}
	bJ = Fn3723(m, aN, 16799826)
	a = m.M
	if bJ != 0 {
		k = p
		goto d
	}
t:
	Fn12616(m, j)
	a = m.M
	if c != 0 {
		goto S
	}
	bK = Fn4272(m)
	a = m.M
	bL = Fn12646(m, 16998195, 5, 1, j)
	a = m.M
	Fn4273(m, bK)
	a = m.M
u:
	bT = Fn12619(m, j)
	a = m.M
	if bT != 0 {
		goto v
	}
	k = 0
d:
	m.G0 = d + 16
	if -1 < k {
		goto e
	}
	aS = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = bW + 88
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	if B == aS {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	bX = Fn12620(m, j)
	a = m.M
	goto c
R:
	H = -1
	f = Fn2167(m, y, 20302124)
	a = m.M
	if f == 0 {
		i = H
		goto b
	}
	o = Fn2152(m, c)
	a = m.M
	if o != 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		i = H
		goto b
	}
	aB = -1
	aC = aA + aB
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		i = aB
		goto b
	}
	Fn2144(m, f)
	a = m.M
	J = -1
	goto s
b:
	J = i
	goto s
T:
	z = Fn862(m, f, o)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto w
	}
	Fn2144(m, o)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
x:
	if z == 0 {
		i = H
		goto b
	}
	I = 0
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		i = I
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		i = I
		goto b
	}
	Fn2144(m, z)
	a = m.M
	i = I
	goto b
v:
	bU = *(*int32)(unsafe.Add(a, _consts[69]))
	bV = Fn4141(m, bU)
	a = m.M
	Fn12616(m, j)
	a = m.M
	k = p
	goto d
S:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(0 < bM) {
		bN = Fn4272(m)
		a = m.M
		bO = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(d))) = bO
		bP = Fn12634(m, j, 16997898, d)
		a = m.M
		Fn4273(m, bN)
		a = m.M
		goto u
	}
	q = Fn2152(m, c)
	a = m.M
	if q == 0 {
		k = p
		goto d
	}
	K = Fn3114(m, q, d+12)
	a = m.M
	if K != 0 {
		goto U
	}
	aP = 1
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto y
	}
	Fn2144(m, q)
	a = m.M
y:
	if K == 0 {
		k = p
		goto d
	}
	if aP == 0 {
		goto v
	}
	goto u
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = Fn12646(m, K, 1, bQ, j)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = base.B2i32(bR == bS)
	goto V
}
func Fn4908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, d, p, F, G, aj, q, ak, r, s, H, b, al, t, am, j int32
	var u, I, e, J, K, v, an, ao, ap, w, aq, k, x, L, f, N int32
	var O, l, ar, as, P, Q, at, E, R, S, n, T, au, y, av, z int32
	var A, U, g, V, aw, ax, ay, B, az, o, C, W, h, X, Y, D int32
	var i, Z, aA, aa, ab, aB, ac, ad, ae, af, ag, aC, ah, aD, c int32
	_, _, _ = am, aq, az
	ai = m.G0
	d = ai - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if p != 131 {
		goto q
	}
	n = 0
b:
	T = d + 8
	au = m.G0
	y = au - 16
	m.G0 = y
	av = Fn2629(m, l0, l1, y+12)
	a = m.M
	if T == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av
r:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 1 {
		g = 0
		goto c
	}
	if z&1 != 0 {
		goto s
	}
	g = z
c:
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if p == 131 {
		goto t
	}
	V = d + 12
u:
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	ax = Fn3169(m, l1, 16964689)
	a = m.M
	if ax != 0 {
		goto h
	}
	ay = m.G0
	B = ay - 16
	m.G0 = B
	az = Fn2629(m, 20217688, l1, B+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if o == 1 {
		goto i
	}
	if o&1 == 0 {
		goto v
	}
	C = o & -2
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		h = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	h = C
j:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		D = h
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		D = h
		goto d
	}
	Fn2144(m, h)
	a = m.M
	D = h
d:
	m.G0 = B + 16
	if g != D {
		goto h
	}
	c = 11
a:
	m.G0 = d + 16
	return c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aD
	c = 12
	goto a
q:
	if p == 1254 {
		goto x
	}
	if p != 1177 {
		goto w
	}
x:
	F = 12
	G = d + F
	aj = m.G0
	q = aj - 16
	m.G0 = q
	ak = Fn2629(m, l0, 20278472, q+F)
	a = m.M
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
y:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 1 {
		b = 0
		goto e
	}
	if r&1 != 0 {
		goto z
	}
	b = r
e:
	m.G0 = q + 16
	if b != 0 {
		goto A
	}
	al = m.G0
	t = al - 16
	m.G0 = t
	am = Fn2629(m, l0, 20278440, t+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if j == 1 {
		goto k
	}
	if j&1 == 0 {
		goto B
	}
	u = j & -2
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		e = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
	e = u
l:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		v = e
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		v = e
		goto f
	}
	Fn2144(m, e)
	a = m.M
	v = e
f:
	m.G0 = t + 16
	n = base.B2i32(v != 0)
	goto b
A:
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71])))
	ap = m.G0
	w = ap - 16
	m.G0 = w
	aq = Fn2629(m, l0, 20278440, w+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k == 1 {
		goto m
	}
	if k&1 == 0 {
		goto C
	}
	x = k & -2
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		f = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
	f = x
n:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		l = f
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		l = f
		goto g
	}
	Fn2144(m, f)
	a = m.M
	l = f
g:
	m.G0 = w + 16
	if b == ao {
		goto D
	}
	if l != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ar != 20184656 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = as
	c = 13
	goto a
z:
	s = r & -2
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		b = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	b = s
	goto e
k:
	v = 0
	goto f
B:
	if j != 0 {
		e = j
		goto l
	}
	goto k
m:
	l = 0
	goto g
C:
	if k != 0 {
		f = k
		goto n
	}
	goto m
D:
	E = base.B2i32(l != 0)
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		n = E
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		n = E
		goto b
	}
	Fn2144(m, b)
	a = m.M
	n = E
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = at
	c = 12
	goto a
s:
	A = z & -2
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		g = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	g = A
	goto c
t:
	V = d + 8
	goto u
h:
	if g != 0 {
		goto E
	}
	c = 10
	goto a
i:
	D = 0
	goto d
v:
	if o != 0 {
		h = o
		goto j
	}
	goto i
E:
	i = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if Z&256 == 0 {
		c = 9
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i+140)))
	if aA == 0 {
		goto F
	}
	if i != 20159212 {
		goto G
	}
	aa = 3
	ab = 4
	aB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(aB+ab)))
	if ac == 6 {
		goto H
	}
	ad = ab
I:
	if ac == 16 {
		goto J
	}
	ae = ad
K:
	c = ae
	goto a
F:
	aC = *(*int32)(unsafe.Add(a, uint32(i+136)))
	if aC != 0 {
		goto L
	}
	c = 8
	goto a
G:
	if n != 0 {
		goto M
	}
	af = 2
N:
	if i == 20161212 {
		goto O
	}
	ag = 0
P:
	c = ag
	goto a
H:
	ad = aa
	goto I
J:
	ae = aa
	goto K
M:
	af = 12
	goto N
O:
	ag = af
	goto P
L:
	if Z&131072 != 0 {
		c = 1
		goto a
	}
	if i == 20158932 {
		c = 6
		goto a
	}
	if i == 20185076 {
		goto Q
	}
	ah = 5
R:
	c = ah
	goto a
Q:
	ah = 7
	goto R
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, l, s, t, u, b, v, w, x, y, z, A, B, g, C int32
	var ad, ae, c, af, h, D, n, ag, E, o, F, G, H, I, J, K int32
	var L, i, N, ah, ai, O, aj, j, P, ak, Q, R, al, S, am, e int32
	var f, T, U, an, V, ao, k, W, ap, X, aq, Y, p, Z, aa, ar int64
	var ab, ac, q int64
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = 1
	if r < d {
		goto d
	}
	l = r
e:
	s = l & 3
	t = l0 + 20
	f = base.I64_extend_i32_s(l1)
	T = base.I64_extend_i32_s(l2)
	if d < 4 {
		A = t
		Z = T
		goto f
	}
	u = l & 2147483644
	b = t
	U = T
g:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	V = an*f + U
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(V)
	v = b + 4
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	k = 32
	W = ao*f + int64(uint64(V)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(W)
	w = b + 8
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	X = ap*f + int64(uint64(W)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(X)
	x = b + 12
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	Y = aq*f + int64(uint64(X)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(Y)
	p = int64(uint64(Y) >> (uint(k) % 64))
	y = b + 16
	z = u + -4
	if z != 0 {
		u = z
		b = y
		U = p
		goto g
	}
	if s == 0 {
		q = p
		goto h
	}
	A = y
	Z = p
f:
	B = s
	g = A
	aa = Z
i:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	ab = ar*f + aa
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(ab)
	ac = int64(uint64(ab) >> 32)
	C = B + -1
	if C != 0 {
		B = C
		g = g + 4
		aa = ac
		goto i
	}
	q = ac
h:
	if base.B2i32(q == 0) == 0 {
		goto j
	}
	return l0
d:
	l = d
	goto e
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad <= d {
		goto k
	}
	e = l0
a:
	*(*uint32)(unsafe.Add(a, uint32(e+d<<2+20))) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d + 1
	return e
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = ae + 1
	if 7 < c {
		goto l
	}
	af = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	D = h + c<<2
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	if n == af {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72]))) = ag
	j = n
n:
	P = j + 12
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Q = ak<<2 + 8
	if Q == 0 {
		goto o
	}
	base.MemoryCopy(m, P, l0+12, Q)
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R < 8 {
		goto p
	}
	Fn2365(m, l0)
	a = m.M
	e = j
	goto a
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N < 8 {
		goto r
	}
	Fn2365(m, l0)
	a = m.M
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = L
	*(*int32)(unsafe.Add(a, uint32(i+4))) = c
	j = i
	goto n
c:
	K = Fn2362(m, I&-8)
	a = m.M
	if K == 0 {
		goto q
	}
	L = J
	i = K
	goto b
l:
	I = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	J = int32(1) << (uint(c) % 32)
	goto c
m:
	E = int32(1) << (uint(c) % 32)
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	F = 3
	G = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	H = int32(uint32(G) >> (uint(F) % 32))
	if 288 < uint32((o-h+-6224)>>(uint(F)%32)+H) {
		I = G
		J = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73]))) = o + H<<3
	L = E
	i = o
	goto b
r:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	O = ai + N<<2
	aj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[72]))) = l0
	return ah
p:
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	S = al + R<<2
	am = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72]))) = l0
	e = j
	goto a
}
func Fn5305(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, aY, aZ, a0, e, G, L, d, H, N, I, O, P, J, a1, E int32
	var Q, a2, a3, R, a4, a5, S, a6, a7, a8, a9, h, T, ba, F, U int32
	var bb, bc, V, bd, be, W, bf, bg, bh, bi, i, j, bj, X, Y, k int32
	var bk, Z, aa, l, bl, ab, ac, n, bm, ad, ae, af, o, bn, ag, ah int32
	var p, bo, ai, aj, q, bp, ak, al, c, r, bq, am, an, s, br, ao int32
	var ap, t, bs, aq, ar, u, bt, as, at, v, bu, au, av, aw, w, bv int32
	var ax, ay, az, x, bw, aA, aB, y, bx, aC, aD, z, by, aE, aF, A int32
	var bz, aG, aH, B, bA, aI, aJ, C, bB, aK, aL, D, bC, aM, aN, aO int32
	var aP, bD, bE, aQ, bF, f, bG, aR, aS, aT, aU, bH, bI, aV, bJ, g int32
	var bK, aW, aX, b int32
	_, _, _ = aZ, a8, bh
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 20198044 {
		goto z
	}
	aY = Fn2627(m, K, 20198044)
	a = m.M
	if aY != 0 {
		goto z
	}
	aZ = Fn4136(m)
	a = m.M
	e = 0
C:
	G = 0
	L = Fn2642(m, G, 20431284, G, l0, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	d = -1
	if L == 0 {
		b = d
		goto a
	}
	H = 0
	N = Fn2642(m, H, 20431304, H, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+4))) = N
	if N == 0 {
		b = d
		goto a
	}
	I = 0
	O = Fn2642(m, I, 20431324, I, l0, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = O
	if O == 0 {
		b = d
		goto a
	}
	P = 0
	J = Fn4149(m, 16862424, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = J
	a1 = m.G0
	E = a1 - 16
	m.G0 = E
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q == 20198044 {
		goto A
	}
	a2 = Fn2627(m, Q, 20198044)
	a = m.M
	if a2 != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a3, 16923486)
	a = m.M
	h = -1
b:
	m.G0 = E + 16
	if h < 0 {
		b = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ba = m.G0
	F = ba - 16
	m.G0 = F
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 20198044 {
		goto B
	}
	bb = Fn2627(m, U, 20198044)
	a = m.M
	if bb != 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bc, 16923486)
	a = m.M
	i = -1
c:
	m.G0 = F + 16
	if i < 0 {
		b = d
		goto a
	}
	j = Fn1648(m, 15)
	a = m.M
	bj = Fn4654(m, l0, 16977699, j)
	a = m.M
	if j == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	if bj < 0 {
		b = d
		goto a
	}
	k = Fn1648(m, 8)
	a = m.M
	bk = Fn4654(m, l0, 16992322, k)
	a = m.M
	if k == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	if bk < 0 {
		b = d
		goto a
	}
	l = Fn1648(m, 8)
	a = m.M
	bl = Fn4654(m, l0, 16986854, l)
	a = m.M
	if l == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	if bl < 0 {
		b = d
		goto a
	}
	n = Fn1648(m, 16384)
	a = m.M
	bm = Fn4654(m, l0, 16989808, n)
	a = m.M
	if n == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	if bm < 0 {
		b = d
		goto a
	}
	af = 0
	o = Fn1648(m, af)
	a = m.M
	bn = Fn4654(m, l0, 16985370, o)
	a = m.M
	if o == af {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if bn < 0 {
		b = d
		goto a
	}
	p = Fn1648(m, 1)
	a = m.M
	bo = Fn4654(m, l0, 16992620, p)
	a = m.M
	if p == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	Fn2144(m, p)
	a = m.M
i:
	if bo < 0 {
		b = d
		goto a
	}
	q = Fn1648(m, 9)
	a = m.M
	bp = Fn4654(m, l0, 16985329, q)
	a = m.M
	if q == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto j
	}
	Fn2144(m, q)
	a = m.M
j:
	if bp < 0 {
		b = d
		goto a
	}
	c = -1
	r = Fn1648(m, c)
	a = m.M
	bq = Fn4654(m, l0, 16985348, r)
	a = m.M
	if r == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	if bq < 0 {
		b = c
		goto a
	}
	s = Fn1648(m, 1)
	a = m.M
	br = Fn4654(m, l0, 16992383, s)
	a = m.M
	if s == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, s)
	a = m.M
l:
	if br < 0 {
		b = c
		goto a
	}
	t = Fn1648(m, 2)
	a = m.M
	bs = Fn4654(m, l0, 16968755, t)
	a = m.M
	if t == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto m
	}
	Fn2144(m, t)
	a = m.M
m:
	if bs < 0 {
		b = c
		goto a
	}
	u = Fn1648(m, 3)
	a = m.M
	bt = Fn4654(m, l0, 16990914, u)
	a = m.M
	if u == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto n
	}
	Fn2144(m, u)
	a = m.M
n:
	if bt < 0 {
		b = c
		goto a
	}
	v = Fn1648(m, 4)
	a = m.M
	bu = Fn4654(m, l0, 16992172, v)
	a = m.M
	if v == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto o
	}
	Fn2144(m, v)
	a = m.M
o:
	if bu < 0 {
		b = c
		goto a
	}
	aw = 0
	w = Fn1648(m, aw)
	a = m.M
	bv = Fn4654(m, l0, 16968826, w)
	a = m.M
	if w == aw {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto p
	}
	Fn2144(m, w)
	a = m.M
p:
	if bv < 0 {
		b = c
		goto a
	}
	az = 0
	x = Fn1648(m, az)
	a = m.M
	bw = Fn4654(m, l0, 16987940, x)
	a = m.M
	if x == az {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto q
	}
	Fn2144(m, x)
	a = m.M
q:
	if bw < 0 {
		b = c
		goto a
	}
	y = Fn1648(m, 1)
	a = m.M
	bx = Fn4654(m, l0, 16987964, y)
	a = m.M
	if y == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto r
	}
	Fn2144(m, y)
	a = m.M
r:
	if bx < 0 {
		b = c
		goto a
	}
	z = Fn1648(m, 2)
	a = m.M
	by = Fn4654(m, l0, 16987980, z)
	a = m.M
	if z == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto s
	}
	Fn2144(m, z)
	a = m.M
s:
	if by < 0 {
		b = c
		goto a
	}
	A = Fn1648(m, 3)
	a = m.M
	bz = Fn4654(m, l0, 16987951, A)
	a = m.M
	if A == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	if aH != 0 {
		goto t
	}
	Fn2144(m, A)
	a = m.M
t:
	if bz < 0 {
		b = c
		goto a
	}
	B = Fn1648(m, 4)
	a = m.M
	bA = Fn4654(m, l0, 16987993, B)
	a = m.M
	if B == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto u
	}
	Fn2144(m, B)
	a = m.M
u:
	if bA < 0 {
		b = c
		goto a
	}
	C = Fn1648(m, 5)
	a = m.M
	bB = Fn4654(m, l0, 16987378, C)
	a = m.M
	if C == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto v
	}
	Fn2144(m, C)
	a = m.M
v:
	if bB < 0 {
		b = c
		goto a
	}
	D = Fn1648(m, 6)
	a = m.M
	bC = Fn4654(m, l0, 16978591, D)
	a = m.M
	if D == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto w
	}
	Fn2144(m, D)
	a = m.M
w:
	if bC < 0 {
		b = c
		goto a
	}
	aO = 17002206
	aP = Fn12685(m, aO)
	a = m.M
	if -1 < aP {
		goto D
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bE, 16900328)
	a = m.M
	f = bD
E:
	bG = Fn4654(m, l0, 16985517, f)
	a = m.M
	if f == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
x:
	if bG < 0 {
		b = c
		goto a
	}
	aT = 17002206
	aU = Fn12685(m, aT)
	a = m.M
	if -1 < aU {
		goto F
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bI, 16900328)
	a = m.M
	g = bH
G:
	bK = Fn4654(m, l0, 16985439, g)
	a = m.M
	if g == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto y
	}
	Fn2144(m, g)
	a = m.M
y:
	b = bK >> 31
a:
	return b
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = a0
	goto C
A:
	if J != 0 {
		goto H
	}
	R = -1
	a4 = Fn4117(m)
	a = m.M
	if a4 != 0 {
		h = R
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, a5, 16986391)
	a = m.M
	h = R
	goto b
H:
	S = Fn2105(m, l0)
	a = m.M
	if S == 0 {
		a6 = *(*int32)(unsafe.Add(a, _consts[20]))
		a7 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(E))) = a7
		a8 = Fn4103(m, a6, 16964383, E)
		a = m.M
		h = -1
		goto b
	}
	a9 = Fn1870(m, S, 16862873, J)
	a = m.M
	h = a9
	goto b
B:
	if T != 0 {
		goto I
	}
	V = -1
	bd = Fn4117(m)
	a = m.M
	if bd != 0 {
		i = V
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, be, 16986391)
	a = m.M
	i = V
	goto c
I:
	W = Fn2105(m, l0)
	a = m.M
	if W == 0 {
		bf = *(*int32)(unsafe.Add(a, _consts[20]))
		bg = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(F))) = bg
		bh = Fn4103(m, bf, 16964383, F)
		a = m.M
		i = -1
		goto c
	}
	bi = Fn1870(m, W, 16862270, T)
	a = m.M
	i = bi
	goto c
D:
	aQ = 0
	bF = Fn3050(m, aO, aP, 1, aQ, aQ)
	a = m.M
	f = bF
	goto E
F:
	aV = 0
	bJ = Fn3050(m, aT, aU, 1, aV, aV)
	a = m.M
	g = bJ
	goto G
}
func Fn6190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, h, s, t, u, o, I, J, K, L, N, v, O, w, P int32
	var Q, x, R, S, T, U, V, p, d, q, y, W, X, Y, Z, aa int32
	var k, ab, z, A, i, f, ac, B, e, r, C, ad, ae, af, ag, D int32
	var l, ah, E, F, j, g, ai, G, n, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, c int32
	_, _, _, _, _, _, _, _ = W, ab, ac, ad, ah, ai, aq, at
	H = m.G0
	b = H - 64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		u = l1
		goto g
	}
c:
	h = 0
	s = 1
	t = Fn4244(m, l1, l2, h, l3, 20453612, s, s, h, h, b+16)
	a = m.M
	if t == h {
		c = h
		goto a
	}
	u = t
g:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 == 0 {
		goto h
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, L, 16904423)
	a = m.M
	c = K
a:
	m.G0 = b + 64
	return c
h:
	N = *(*int32)(unsafe.Add(a, uint32(o+4)))
	v = *(*int32)(unsafe.Add(a, uint32(N+80)))
	if v != 0 {
		goto i
	}
	w = 0
j:
	if w == 0 {
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, Q, 16951514)
		a = m.M
		c = P
		goto a
	}
	x = 0
	R = Fn516(m, o, b+20, x)
	a = m.M
	if R == -1 {
		c = x
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if S < 2 {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, U, 16887575)
	a = m.M
	Fn515(m, b+20)
	a = m.M
	c = T
	goto a
i:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = base.B2i32(O != 0)
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V < 2049 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, p)
	a = m.M
	d = l0 + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 0 {
		goto m
	}
	y = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(y)
	if q != 0 {
		W = Fn4595(m, d, -1, 1)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = Fn8230(m, X, Y, Z)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(k == 1)
	if k == 1 {
		goto o
	}
	z = k
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if k == 1 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A&1 == 0 {
		goto e
	}
	i = A
q:
	if i&2 == 0 {
		goto r
	}
	Fn4674(m, d, 1904, d)
	a = m.M
d:
	if p != 0 {
		goto s
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, b+20)
	a = m.M
	switch n {
	case 0:
		c = 20198636
		goto a
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	at = Fn4103(m, as, 16787032, b)
	a = m.M
	c = ar
	goto a
l:
	e = l0 + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		goto x
	}
	C = 1
y:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	if r != 0 {
		ad = Fn4595(m, e, -1, 1)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = Fn8230(m, ae, af, ag)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = base.B2i32(l == 1)
	if l == 1 {
		goto z
	}
	E = l
A:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	if l == 1 {
		n = D
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F&1 == 0 {
		goto f
	}
	j = F
B:
	if j&2 == 0 {
		goto C
	}
	Fn4674(m, e, 1904, e)
	a = m.M
D:
	n = D
	goto b
m:
	y = q
	goto n
o:
	z = 0
	goto p
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto e
r:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(f == i&255)
	if f == i&255 {
		goto F
	}
	B = f
G:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	if f == i&255 {
		goto d
	}
	if f&1 != 0 {
		i = f
		goto q
	}
	goto E
F:
	B = 0
	goto G
H:
	n = aa
	goto b
s:
	Fn4781(m, p)
	a = m.M
	goto H
x:
	C = r
	goto y
z:
	E = 0
	goto A
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto f
C:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = base.B2i32(g == j&255)
	if g == j&255 {
		goto J
	}
	G = g
K:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	if g == j&255 {
		goto D
	}
	if g&1 != 0 {
		j = g
		goto B
	}
	goto I
J:
	G = 0
	goto K
w:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn1132(m, ap)
	a = m.M
	c = 0
	goto a
v:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ao, 16954925)
	a = m.M
	c = an
	goto a
u:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, am, 16898950)
	a = m.M
	c = al
	goto a
t:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ak, 16891659)
	a = m.M
	c = aj
	goto a
}
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, X, r, Y, s, b, Z, t, u, aa, ab, n, v, ac, g, c int32
	var o, h, ad, w, ae, af, ag, x, d, p, i, y, z, A, B, C int32
	var D, E, F, G, j, k, H, l, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, q, V, W, e int32
	f = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if r == f {
		s = f
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = Y
d:
	if s != 0 {
		e = f
		goto a
	}
	b = Fn3079(m, 17598576, 256, l1, 16936858)
	a = m.M
	if b == 0 {
		e = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Z == 256 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ab, 16948416)
	a = m.M
	return aa
a:
	return e
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n&32 == 0 {
		goto f
	}
	if n&64 != 0 {
		goto g
	}
	v = 28
h:
	g = b + v
i:
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	j = -1024
l:
	k = l2 + j
	H = 1024
	l = g + j
	I = *(*int32)(unsafe.Add(a, uint32(l+H)))
	if I == 65533 {
		goto m
	}
	J = I
n:
	*(*int32)(unsafe.Add(a, uint32(k+H))) = J
	K = 1028
	L = *(*int32)(unsafe.Add(a, uint32(l+K)))
	if L == 65533 {
		goto o
	}
	N = L
p:
	*(*int32)(unsafe.Add(a, uint32(k+K))) = N
	O = 1032
	P = *(*int32)(unsafe.Add(a, uint32(l+O)))
	if P == 65533 {
		goto q
	}
	Q = P
r:
	*(*int32)(unsafe.Add(a, uint32(k+O))) = Q
	R = 1036
	S = *(*int32)(unsafe.Add(a, uint32(l+R)))
	if S == 65533 {
		goto s
	}
	T = S
t:
	*(*int32)(unsafe.Add(a, uint32(k+R))) = T
	U = j + 16
	if U != 0 {
		j = U
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2+1032))) = 0
	*(*int64)(unsafe.Add(a, uint32(l2+1024))) = 0
	q = 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		e = q
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		e = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = q
	goto a
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g = ac
	goto i
g:
	v = 20
	goto h
k:
	d = l2
	p = -512
u:
	i = g + p
	y = int32(*(*uint16)(unsafe.Add(a, uint32(i+512))))
	if y == 65533 {
		goto v
	}
	z = y
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i+514))))
	if A == 65533 {
		goto x
	}
	B = A
y:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = B
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i+516))))
	if C == 65533 {
		goto z
	}
	D = C
A:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = D
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i+518))))
	if E == 65533 {
		goto B
	}
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = F
	G = p + 8
	if G != 0 {
		d = d + 16
		p = G
		goto u
	}
	goto c
j:
	c = l2
	o = -256
D:
	h = g + o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+256))))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	w = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+257))))
	*(*int32)(unsafe.Add(a, uint32(c+w))) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+258))))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+259))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	x = o + w
	if x != 0 {
		c = c + 16
		o = x
		goto D
	}
	goto c
v:
	z = -1
	goto w
x:
	B = -1
	goto y
z:
	D = -1
	goto A
B:
	F = -1
	goto C
m:
	J = -1
	goto n
o:
	N = -1
	goto p
q:
	Q = -1
	goto r
s:
	T = -1
	goto t
}
func Fn6356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aR, j, k, J, K, L, f, N, O, P, aS, aT, aU, Q, R, l int32
	var S, T, aV, aW, aX, aY, n, d, o, U, V, v, W, X, Y, Z int32
	var e, aa, ab, i, b, ac, aZ, p, a0, ad, ae, a1, a2, a3, a4, a5 int32
	var af, ag, w, q, ah, a6, a7, a8, ai, c, aj, x, r, y, z, ak int32
	var al, am, A, an, a9, ao, B, C, ba, bb, bc, bd, ap, s, be, bf int32
	var g, bg, aq, ar, D, as, t, at, au, E, av, F, aw, ax, ay, u int32
	var az, bh, aA, bi, G, aB, bj, H, aC, aD, aE, aF, bk, aG, aH, aI int32
	var aJ, aK, aL, I, aM, aN, aO, aP, aQ, h int32
	_, _, _, _ = a4, bd, bg, bj
	aR = m.G0
	j = aR - 16
	m.G0 = j
	if l2 == 0 {
		goto g
	}
	if l3 != 1 {
		goto g
	}
	if l4 == 0 {
		L = l2
		goto r
	}
g:
	k = 0
	J = 1
	K = Fn4244(m, l2, l3, k, l4, 20458548, J, J, k, k, j+12)
	a = m.M
	if K == k {
		h = k
		goto a
	}
	L = K
r:
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	if f != 0 {
		goto s
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P == N {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if aS != 0 {
		i = N
		goto b
	}
t:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, O, aU, 16920368)
	a = m.M
	b = aT
d:
	if b != 0 {
		goto u
	}
	h = 0
a:
	m.G0 = j + 16
	return h
u:
	ac = 16
	aZ = m.G0
	p = aZ - ac
	m.G0 = p
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if a0&2 != 0 {
		goto v
	}
	ae = 16917258
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = Fn4103(m, a3, ae, p)
	a = m.M
	af = a2
x:
	m.G0 = p + 16
	ag = 0
	w = ag
	q = ag
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if a7&2 != 0 {
		goto z
	}
	if q < ah {
		ai = b + ac
		goto h
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM <= 1073741823 {
		goto B
	}
	h = 20198636
	goto a
b:
	b = i
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Q == 20187664 {
		goto C
	}
	if Q != 20216096 {
		goto D
	}
C:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	b = f
	goto d
D:
	l = Fn571(m, f)
	a = m.M
	if l != 0 {
		goto E
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = Fn4121(m, T, aV)
	a = m.M
	if aW == S {
		i = S
		goto b
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, T, aY, 16927500)
	a = m.M
	b = aX
	goto d
E:
	n = 0
	d = Fn1558(m, n)
	a = m.M
	if d == n {
		e = n
		goto c
	}
	o = Fn1575(m, d, l)
	a = m.M
	if o != 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		e = n
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	v = 0
	if V == v {
		Y = v
		Z = d
		goto i
	}
	e = v
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		i = e
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		i = e
		goto b
	}
	Fn2144(m, l)
	a = m.M
	i = e
	goto b
i:
	Fn2144(m, Z)
	a = m.M
	e = Y
	goto c
F:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(W <= 1073741823) {
		e = d
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		e = d
		goto c
	}
	Y = d
	Z = o
	goto i
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	af = a5
	goto x
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ad != 0 {
		goto G
	}
	ae = 16923433
	goto w
j:
	Fn2144(m, aP)
	a = m.M
	h = aQ
	goto a
H:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto I
	}
	h = 0
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(ai+w)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
J:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if x == r {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto K
	}
	z = x
L:
	if z != r {
		goto M
	}
	C = 1
m:
	if C != 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = Fn4103(m, bc, 17051574, j)
	a = m.M
N:
	goto H
z:
	if ah <= q {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ai = a8
	goto h
l:
	ap = l0 + 20
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s == 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ar = be
	D = s
	as = bf
P:
	t = as + 1
	if t <= ar {
		goto n
	}
	at = 3
	if t < 9 {
		goto Q
	}
	au = 6
R:
	E = t>>(uint(at)%32) + t + au
	if 536870911 < uint32(E) {
		goto o
	}
	av = 1
	if uint32(av) < uint32(E) {
		goto S
	}
	F = av
T:
	aw = F << 2
	ax = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ax == D+16 {
		goto U
	}
	ay = Fn2364(m, ax, aw)
	a = m.M
	if ay != 0 {
		G = ay
		goto e
	}
o:
	bj = Fn4137(m)
	a = m.M
	H = -1
p:
	if H < 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aE = aD + 4
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
	bk = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bk+aF<<2))) = c
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	w = w + 4
	q = q + 1
	goto y
f:
	C = B
	goto m
K:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if am < 1 {
		B = al
		goto f
	}
	A = y + 16
	an = am
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a9 == r {
		goto X
	}
	ao = an + -1
	if ao == 0 {
		B = al
		goto f
	}
	A = A + 4
	an = ao
	goto W
Y:
	B = base.B2i32(r == 20217688)
	goto f
M:
	ak = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if ak != 0 {
		z = ak
		goto L
	}
	goto Y
X:
	C = 1
	goto m
O:
	g = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap))) = g
	if g == 0 {
		bg = Fn4137(m)
		a = m.M
		H = -1
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = g + 16
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aq
	ar = aq
	D = g
	as = 0
	goto P
n:
	H = 0
	goto p
Q:
	au = at
	goto R
S:
	F = E
	goto T
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = G
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = F
	goto n
U:
	u = Fn2362(m, aw)
	a = m.M
	if u == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bh << 2
	if aA == 0 {
		G = u
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(az+12)))
	base.MemoryCopy(m, u, bi, aA)
	G = u
	goto e
I:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	I = 0
	if aL == I {
		aP = c
		aQ = I
		goto j
	}
	h = I
	goto a
B:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = 20198636
	if aN != 0 {
		h = aO
		goto a
	}
	aP = b
	aQ = aO
	goto j
}
func Fn6426(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, f, q, K, L, N, b, r, c, s, j, t, u, v, d, w int32
	var k, x, y, e, z, l, A, n, B, C, O, D, o, E, P, Q int32
	var p, R, S, T, U, g, h, V, F, G, H, W, i int32
	var I int64
	_, _ = L, S
	J = m.G0
	f = J - 256
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20198044 {
		goto c
	}
	K = Fn2627(m, q, 20198044)
	a = m.M
	if K != 0 {
		goto c
	}
	L = Fn4136(m)
	a = m.M
	b = 0
f:
	r = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = Fn2363(m, r, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	s = -1
	if c == 0 {
		i = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17733392
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 16846811
	*(*int32)(unsafe.Add(a, uint32(c+32))) = j
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 17848928
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 16874476
	*(*int32)(unsafe.Add(a, uint32(c+20))) = j
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 17788256
	t = 12
	*(*int32)(unsafe.Add(a, uint32(c+t))) = 16874493
	u = b + 4
	v = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	d = Fn2363(m, v, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+t))) = d
	if d == j {
		i = s
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3077
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3078
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3079
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = 16846811
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	if k < 1 {
		goto d
	}
	x = k & 7
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(k) < 8 {
		A = 0
		goto g
	}
	e = y
	z = 0
h:
	*(*int32)(unsafe.Add(a, uint32(e+316))) = b
	*(*int32)(unsafe.Add(a, uint32(e+276))) = b
	*(*int32)(unsafe.Add(a, uint32(e+236))) = b
	*(*int32)(unsafe.Add(a, uint32(e+196))) = b
	*(*int32)(unsafe.Add(a, uint32(e+156))) = b
	*(*int32)(unsafe.Add(a, uint32(e+116))) = b
	*(*int32)(unsafe.Add(a, uint32(e+76))) = b
	*(*int32)(unsafe.Add(a, uint32(e+36))) = b
	l = z + 8
	if k&2147483640 != l {
		e = e + 320
		z = l
		goto h
	}
	if x == 0 {
		goto d
	}
	A = l
g:
	n = A*40 + y + 36
	B = x
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	C = B + -1
	if C != 0 {
		n = n + 40
		B = C
		goto i
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= O {
		goto j
	}
	i = 0
a:
	m.G0 = f + 256
	return i
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = N
	goto f
j:
	D = 0
	o = D
	E = D
k:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, f, int32(0), int32(256))
	Q = 24432
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(f))) = 1634557791
	p = P + o
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = Fn12680(m, f|6, R)
	a = m.M
	if p != 0 {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, U, 16865333)
	a = m.M
	h = T
e:
	V = Fn4654(m, l0, f, h)
	a = m.M
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	if V <= -1 {
		i = -1
		goto a
	}
	H = E + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if H < W {
		o = o + 12
		E = H
		goto k
	}
	i = 0
	goto a
l:
	g = Fn4220(m, 20155396)
	a = m.M
	if g == 0 {
		h = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 16874846
	*(*int32)(unsafe.Add(a, uint32(g+8))) = p
	h = g
	goto e
}
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var q, c, e, H, I, J, b, K, L, N, O, r, h, d, s, i int32
	var t, P, j, Q, R, u, k, v, S, f, T, l, w, x, U, y int32
	var z, n, V, A, B, C, W, D, E, o, X, F, G, Y, p, Z int32
	var g int32
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= q {
		goto e
	}
	c = l7
	e = q
i:
	switch l2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = J
f:
	if 128 < uint32(b) {
		goto l
	}
	if 1 <= c {
		goto m
	}
	return -1
a:
	return g
e:
	g = 0
	goto a
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = I
	goto f
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = H
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = Z + G
	if p < l5 {
		c = c + F
		e = p
		goto i
	}
	goto e
d:
	F = -1
	G = 1
	goto g
l:
	if 62 < uint32(b+-65377) {
		goto n
	}
	if 1 <= c {
		goto o
	}
	return -1
m:
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b)
	goto d
n:
	if b&-4 != 63728 {
		goto p
	}
	if 1 <= c {
		goto q
	}
	return -1
o:
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	N = b + 64
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	goto d
p:
	h = 1
	if 65535 < uint32(b) {
		g = h
		goto a
	}
	if 2 <= c {
		goto r
	}
	return -1
q:
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	if b == 63728 {
		goto s
	}
	r = b | 12
t:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(r)
	goto d
s:
	r = -96
	goto t
r:
	d = int32(uint32(b)>>8) << 3
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if s == 0 {
		goto b
	}
	i = b & 255
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))))
	if uint32(i) < uint32(t) {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	if uint32(P) < uint32(i) {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(s+(i-t)<<1))))
	if j == 65535 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	R = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	o = j
h:
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(X+1))) = uint8(o)
	F = -2
	G = 2
	goto g
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if u == 0 {
		goto c
	}
	k = b & 255
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))))
	if uint32(k) < uint32(v) {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))))
	if uint32(S) < uint32(k) {
		goto c
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(u+(k-v)<<1))))
	if f == -1 {
		goto c
	}
	if f < 0 {
		g = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	l = int32(uint32(f&65280)>>8) + -33
	if uint32(l&510) < 62 {
		goto u
	}
	w = 193
v:
	x = 1
	U = w + int32(uint32(l)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	y = (0-l&x)&94 + (f+223)&65535
	if uint32(y&255) < 63 {
		goto w
	}
	z = 65
x:
	o = z + y
	goto h
c:
	n = b + -57344
	if 1879 < uint32(n) {
		g = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = 65535
	B = 188
	C = base.I32_div_u_s(n&A, B)
	W = C | 240
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	D = n - C*B
	if uint32(D&A) < 63 {
		goto y
	}
	E = 65
z:
	o = E + D
	goto h
u:
	w = 129
	goto v
w:
	z = 64
	goto x
y:
	E = 64
	goto z
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, b int32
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
	o = *(*int32)(unsafe.Add(a, uint32(c+68)))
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
	q = *(*int32)(unsafe.Add(a, uint32(c+40)))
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
	s = *(*int32)(unsafe.Add(a, uint32(c+36)))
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
	u = *(*int32)(unsafe.Add(a, uint32(c+64)))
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
	w = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if w == 0 {
		goto k
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if y == 0 {
		goto l
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if A == 0 {
		goto m
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(c+48)))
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
	E = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if E == 0 {
		goto o
	}
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if G == 0 {
		goto p
	}
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	if H != 0 {
		b = H
		goto a
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if I == 0 {
		goto q
	}
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, I, l2)
	a = m.M
	if J != 0 {
		b = J
		goto a
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if K == 0 {
		goto r
	}
	L = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	if L != 0 {
		b = L
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if N == 0 {
		goto s
	}
	O = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, N, l2)
	a = m.M
	if O != 0 {
		b = O
		goto a
	}
s:
	b = 0
a:
	return b
}
func Fn6669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, s, W, k, t, f, C, D, E, l, X, Y, n, u, Z, aa int32
	var v, w, F, G, b, g, o, ab, ac, H, p, I, x, J, y, ad int32
	var z, A, K, ae, B, L, q, af, i, N, O, d, ag, e, r, ah int32
	var P, Q, j, h, ai, R, S, T, U, c int32
	_, _, _ = ae, ah, ai
	V = m.G0
	s = V - 16
	m.G0 = s
	if l3 == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = W
c:
	f = 0
	C = Fn4244(m, l1, l2, f, l3, 20464356, f, 1, f, f, s+12)
	a = m.M
	if C == f {
		c = f
		goto a
	}
	D = C
	E = t
k:
	if l2 == 0-E {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if l != 20198636 {
		goto m
	}
l:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(Y+804)))
	if n == X {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if u < 1073741824 {
		w = n
		F = u
		goto d
	}
	b = n
	g = u
e:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(o+804)))
	if ab != b {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o+808)))
	if ac == 0 {
		goto p
	}
	if 1073741823 < g {
		goto f
	}
	H = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(o+808)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	c = p
a:
	m.G0 = s + 16
	return c
j:
	k = 0
	if l1 == k {
		t = k
		goto c
	}
	if uint32(l2) < 2 {
		D = l1
		E = k
		goto k
	}
	t = k
	goto c
d:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	b = w
	g = G
	goto e
m:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		b = l
		g = v
		goto e
	}
	w = l
	F = v
	goto d
n:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, aa, 16873912)
	a = m.M
	c = Z
	goto a
g:
	Fn2144(m, b)
	a = m.M
	c = U
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(y+3720)))
	z = ad + 920
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A != 0 {
		goto q
	}
	K = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(K)
	if A == 0 {
		goto s
	}
	ae = Fn4595(m, z, -1, 0)
	a = m.M
s:
	B = 20198636
	L = *(*int32)(unsafe.Add(a, uint32(y+3696)))
	if L == 0 {
		d = B
		goto b
	}
	q = L
t:
	af = *(*int32)(unsafe.Add(a, uint32(q+804)))
	if af != b {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+808)))
	if i == 0 {
		d = B
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N <= 1073741823 {
		goto v
	}
	d = i
b:
	ag = *(*int32)(unsafe.Add(a, uint32(y+3720)))
	e = ag + 920
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = base.B2i32(r == 1)
	if r == 1 {
		goto w
	}
	P = r
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	if r == 1 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q&1 == 0 {
		goto i
	}
	j = Q
y:
	if j&2 == 0 {
		goto z
	}
	Fn4674(m, e, 1904, e)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = d
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = d
		goto a
	}
	U = d
	goto g
p:
	x = 20198636
	if 1073741823 < g {
		c = x
		goto a
	}
	J = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J == 0 {
		U = x
		goto g
	}
	c = x
	goto a
q:
	K = A
	goto r
A:
	d = B
	goto b
u:
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if O != 0 {
		q = O
		goto t
	}
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	d = i
	goto b
w:
	P = 0
	goto x
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto i
z:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = base.B2i32(h == j&255)
	if h == j&255 {
		goto C
	}
	R = h
D:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	if h == j&255 {
		goto h
	}
	if h&1 != 0 {
		j = h
		goto y
	}
	goto B
C:
	R = 0
	goto D
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, af, b, f, ag, w, ah, ai, x, aj, ak, al, y, l, am, an int32
	var z, c, ao, A, ap, aq, ar, q, B, g, as, r, C, n, D, E int32
	var F, G, H, j, I, at, au, av, s, J, h, aw, t, K, o, L int32
	var N, O, P, Q, R, u, S, i, ax, v, T, p, U, V, W, X int32
	var ay, Y, az, aA, Z, k, aa, aB, aC, ab, ac, ad, ae, d int32
	_, _, _, _, _, _ = ai, al, ar, av, aA, aC
	e = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(f+804)))
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ag == w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	ah = *(*int32)(unsafe.Add(a, _consts[50]))
	ai = Fn4103(m, ah, 16874056, b+80)
	a = m.M
	d = e
a:
	m.G0 = b + 96
	return d
j:
	x = *(*int32)(unsafe.Add(a, uint32(f+808)))
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[50]))
		al = Fn4103(m, ak, 17016752, b+64)
		a = m.M
		d = aj
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(f+808))) = l1
	l = Fn6694(m, l0, l1, l2)
	a = m.M
	if l != 0 {
		goto l
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	z = an + 88
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	ao = *(*int32)(unsafe.Add(a, uint32(f+804)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ao == A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	ar = Fn4103(m, aq, 16874056, b+16)
	a = m.M
	if c == ap {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	B = q + 88
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c
e:
	d = e
	goto a
l:
	ay = *(*int32)(unsafe.Add(a, uint32(f+804)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ay == Y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	az = *(*int32)(unsafe.Add(a, _consts[50]))
	aA = Fn4103(m, az, 16874056, b+48)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		d = e
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		d = e
		goto a
	}
	Fn2144(m, l)
	a = m.M
	d = e
	goto a
m:
	H = f + 808
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	if j == l1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if j != 0 {
		goto r
	}
	I = 20198636
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	av = Fn4103(m, au, 17017283, b)
	a = m.M
	if c == at {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	J = s + 88
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c
f:
	d = e
	goto a
b:
	goto e
n:
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as == 0 {
		goto u
	}
	r = q + 88
	C = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	Fn1104(m, g, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	if n == C {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(q+88))) = c
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	S = u + 88
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	if i != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c
h:
	d = e
	goto a
r:
	I = j
	goto s
c:
	goto f
t:
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aw == 0 {
		goto w
	}
	t = s + 88
	K = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	Fn1104(m, h, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if o == K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(s+88))) = c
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
	goto c
d:
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ax == 0 {
		goto x
	}
	v = u + 88
	T = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	Fn1104(m, i, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	if p == T {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(u+88))) = c
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
o:
	Z = f + 808
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == l1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	if k != 0 {
		goto z
	}
	aa = 20198636
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	aB = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = Fn4103(m, aB, 17017283, b+32)
	a = m.M
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	d = l
	goto a
z:
	aa = k
	goto A
}
func Fn6784(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, i, d, A, u, ai, e, aj, ak, al, am, an, ao, ap, aq, B int32
	var ar, as, at, au, av, g, aw, ax, C, v, D, E, ay, F, h, w int32
	var az, G, H, j, I, J, k, K, L, N, aA, l, aB, aC, aD, n int32
	var O, aE, P, aF, Q, aG, R, c, f, x, S, T, aH, aI, aJ, o int32
	var U, aK, aL, V, y, W, X, Y, aM, Z, z, aa, p, aN, q, r int32
	var ab, ac, s, ad, aO, ae, t, af, ag, b int32
	_, _, _ = an, au, aw
	ah = m.G0
	i = ah - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto k
	}
	if d != 20198636 {
		goto l
	}
k:
	A = -1
	u = 20299796
	ai = m.G0
	e = ai - 32
	m.G0 = e
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	an = Fn4103(m, am, 17050044, e)
	a = m.M
	g = al
f:
	m.G0 = e + 32
	if g == 0 {
		b = A
		goto a
	}
	if g != 20198636 {
		c = g
		goto c
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, ax, 16919079)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < C {
		b = A
		goto a
	}
	v = -1
	D = C + v
	*(*int32)(unsafe.Add(a, _consts[80])) = D
	if D != 0 {
		b = v
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	b = v
a:
	m.G0 = i + 16
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	f = Fn873(m, 20289856, i+12, -2147483647, 0)
	a = m.M
	if f != 0 {
		goto n
	}
	x = -1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		b = x
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		b = x
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = x
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if ay&1 == 0 {
		goto o
	}
	if E != 20150792 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	h = Fn3052(m, 16860708)
	a = m.M
	if h != 0 {
		goto p
	}
	N = -1
q:
	if N == 0 {
		goto g
	}
	b = -1
	goto a
m:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	B = *(*int32)(unsafe.Add(a, uint32(aq+3840)))
	if B == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[50]))
		Fn4116(m, ar, 16922840)
		a = m.M
		g = ao
		goto f
	}
	as = Fn1799(m, B, u, e+28)
	a = m.M
	if as != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	au = Fn4103(m, at, 16970224, e+16)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = av
	goto f
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
	c = d
	goto c
g:
	aA = m.G0
	l = aA - 16
	m.G0 = l
	aB = Fn1653(m, d, l+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aC == 0 {
		n = aB
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aD, 16791302)
	a = m.M
	n = -1
s:
	m.G0 = l + 16
	if n != -1 {
		goto t
	}
	O = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if P == O {
		Q = O
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aF
u:
	if Q == 0 {
		goto h
	}
	b = -1
	goto a
p:
	w = 0
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	if F != 0 {
		goto v
	}
	G = az
w:
	H = 0
	j = Fn3416(m, h, G, 1, H, H)
	a = m.M
	if j != 0 {
		goto x
	}
	k = -1
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	N = k
	goto q
x:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		k = w
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		k = w
		goto d
	}
	Fn2144(m, j)
	a = m.M
	k = w
	goto d
v:
	G = F
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = n
	goto a
h:
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aG, 16860627)
	a = m.M
	b = -1
	goto a
t:
	if -1 < n {
		goto y
	}
	goto h
n:
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 == 0 {
		y = -1
		goto z
	}
	aJ = m.G0
	o = aJ - 16
	m.G0 = o
	U = Fn1653(m, f, o+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aK == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aL, 16900847)
	a = m.M
A:
	m.G0 = o + 16
	if uint32(U) < 2147483647 {
		goto B
	}
	V = -1
C:
	y = V
z:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	Y = -1
	if y != Y {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, aM, 16860663)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		b = Y
		goto a
	}
	z = -1
	aa = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		b = z
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = z
	goto a
B:
	V = U
	goto C
D:
	p = 0
	aN = m.G0
	q = aN - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	r = Fn873(m, 20290124, q+12, -2147483647, p)
	a = m.M
	if r != 0 {
		goto E
	}
	s = -1
e:
	m.G0 = q + 16
	if -1 < s {
		goto b
	}
	ad = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = aO + 88
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if t == ad {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	b = y
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		s = p
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		s = p
		goto e
	}
	Fn2144(m, r)
	a = m.M
	s = p
	goto e
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, d, al, v, e, H, l, n, w, I, f, J, K, L, N, x int32
	var y, am, c, an, ao, ap, o, aq, O, P, Q, R, ar, z, A, S int32
	var as, p, T, U, at, V, q, W, X, B, au, Y, av, Z, g, h int32
	var i, aa, C, r, D, aw, ax, s, ab, ac, ay, E, j, az, t, ad int32
	var ae, u, af, ag, ah, k, F, ai, aA, aB, aC, aD, aE, aF, G, aj int32
	var b int32
	ak = m.G0
	d = ak - 16
	m.G0 = d
	if l3 == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = al + l2
e:
	e = 0
	H = Fn4244(m, l1, l2, e, l3, 20467832, e, 2, e, e, d)
	a = m.M
	if H == e {
		b = e
		goto a
	}
	l = H
	n = v
m:
	w = 100
	I = 1
	if n != 0 {
		goto n
	}
	g = I
	h = 0
	i = w
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aa = 0
	C = Fn6784(m, d+12)
	a = m.M
	if C < aa {
		b = aa
		goto a
	}
	r = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if D != 0 {
		goto o
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, ax, 16914421)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == aw {
		b = r
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		b = r
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		b = r
		goto a
	}
	Fn2144(m, s)
	a = m.M
	b = r
a:
	m.G0 = d + 16
	return b
l:
	if l1 == 0 {
		v = l2
		goto e
	}
	if 3 <= uint32(l2) {
		v = l2
		goto e
	}
	l = l1
	n = l2
	goto m
n:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		K = n
		goto p
	}
	J = n + -1
	if J == 0 {
		g = I
		h = f
		i = w
		goto b
	}
	K = J
p:
	L = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if L != 0 {
		goto q
	}
	y = 1
r:
	am = *(*int32)(unsafe.Add(a, uint32(l+8)))
	c = Fn507(m, am)
	a = m.M
	if c == 0 {
		goto s
	}
	if c != 0 {
		goto t
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	V = -1
u:
	q = V
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	if q != -1 {
		g = y
		h = f
		i = q
		goto b
	}
s:
	B = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if Y == B {
		Z = B
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = av
v:
	if Z != 0 {
		b = B
		goto a
	}
	g = y
	h = f
	i = -1
	goto b
q:
	N = 0
	x = Fn2163(m, L)
	a = m.M
	if x < N {
		b = N
		goto a
	}
	if K == 1 {
		g = x
		h = f
		i = w
		goto b
	}
	y = x
	goto r
t:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&1 == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ap, 16951298)
		a = m.M
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(o)) {
		aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
		q = aq * (1 - o&3)
		goto g
	}
	O = 3
	P = int32(uint32(o) >> (uint(O) % 32))
	Q = o & O
	R = P<<2 + c
	ar = *(*int32)(unsafe.Add(a, uint32(R+8)))
	z = ar
	A = R + 4
	S = P + -1
w:
	if 3 < uint32(z) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	p = as | z<<30
	T = S + -1
	if 0 < T {
		z = p
		A = A + -4
		S = T
		goto w
	}
	if p < 0 {
		goto x
	}
	q = p * (1 - Q)
	goto g
c:
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, at, 16803312)
	a = m.M
	goto f
x:
	if uint32(Q) < 2 {
		goto c
	}
	U = -2147483648
	if p == U {
		V = U
		goto u
	}
	goto c
o:
	if g == 0 {
		goto y
	}
	ay = Fn5147(m, C, 0, D, i)
	a = m.M
	E = ay
z:
	if E == 0 {
		goto A
	}
	j = 0
	az = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, az, E)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == j {
		b = j
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		b = j
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		b = j
		goto a
	}
	Fn2144(m, t)
	a = m.M
	b = j
	goto a
y:
	Fn5146(m, C, D, 1)
	a = m.M
	E = 0
	goto z
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	ah = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	F = k + 12
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if ai&16 == ah {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aA & -17
	Fn4219(m, k)
	a = m.M
B:
	if ai&8 == 0 {
		goto i
	}
	aB = Fn4282(m, k)
	a = m.M
	if 0 <= aB {
		goto i
	}
	G = -1
j:
	if G != 0 {
		goto C
	}
	aj = 20198636
D:
	b = aj
	goto a
i:
	aC = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aD = Fn4829(m)
	a = m.M
	if aD == 0 {
		goto k
	}
	aE = Fn4809(m)
	a = m.M
	if aC != aE {
		goto k
	}
	aF = Fn6924(m, k)
	a = m.M
	if !(0 <= aF) {
		G = -1
		goto j
	}
k:
	G = 0
	goto j
C:
	aj = ah
	goto D
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, b, S, s, T, U, e, t, u, l, n, V, W, f, X int32
	var v, Y, w, Z, aa, ab, x, y, z, ac, ad, i, ae, af, ag, ah int32
	var g, ai, A, B, C, aj, ak, al, am, h, an, d, D, E, F, ao int32
	var ap, G, o, aq, ar, p, as, at, q, H, I, au, av, J, K, L int32
	var aw, ax, c, ay, j, N, O, k, P, Q int32
	var az, aA, aB, aC, aD, aE, aF int64
	_, _ = ac, ax
	r = 0
	R = m.G0
	b = R - 96
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = S
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	az = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l1 == T {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto i
	}
f:
	e = 0
	t = 1
	u = Fn4244(m, l1, l2, e, l3, 20470204, t, t, e, e, b+88)
	a = m.M
	if u == e {
		c = e
		goto a
	}
	l = u
i:
	n = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn6812(m, V, b+24)
	a = m.M
	if W == n {
		c = n
		goto a
	}
	if s+l2 == 1 {
		d = -2
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 20198636 {
		d = -2
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if v != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = Fn12692(m, x, 46)
	a = m.M
	if y != 0 {
		goto m
	}
	z = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ac = Fn4103(m, aa, 16850624, b+16)
	a = m.M
	c = Z
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2365(m, ay)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	m.G0 = b + 96
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if d == -2 {
		goto o
	}
	E = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = 0
	ap = m.G0
	G = 16
	o = ap - G
	m.G0 = o
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = Fn5018(m, aq, 16864649, 16898118, b)
	a = m.M
	m.G0 = o + G
	if ar < 0 {
		c = ao
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, p)
	a = m.M
	if d == -2 {
		goto q
	}
	as = Fn12403(m, d, F)
	a = m.M
	K = as
r:
	if p != 0 {
		goto s
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 20150792 {
		goto t
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn3418(m, ag, 16860708, 1)
	a = m.M
	if ah != 0 {
		h = af
		goto b
	}
t:
	g = Fn507(m, f)
	a = m.M
	if g != 0 {
		goto u
	}
	h = 0
b:
	m.G0 = i + 16
	if h == 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = an
	goto c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(Y != 0)
	goto k
m:
	z = y + 1
	goto n
u:
	ai = Fn1653(m, g, i+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if !(C < 1) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ak, 16890969)
		a = m.M
		h = aj
		goto b
	}
	if !(-1 < C) {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, am, 16891150)
		a = m.M
		h = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	h = 1
	goto b
o:
	E = -1
	goto p
q:
	at = m.G0
	q = at - 16
	m.G0 = q
	H = Fn12405(m, F, q+12, 20539868, 20539872, 1)
	a = m.M
	I = -1
	if H != I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 44
	J = I
w:
	m.G0 = q + 16
	K = J
	goto r
v:
	au = *(*int32)(unsafe.Add(a, _consts[90]))
	av = Fn12393(m, H, au)
	a = m.M
	J = av
	goto w
x:
	if K != 0 {
		goto y
	}
	c = 20198636
	goto a
s:
	Fn4781(m, p)
	a = m.M
	goto x
y:
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[69]))
	ax = Fn4139(m, aw, D, L)
	a = m.M
	c = L
	goto a
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, b, S, s, T, U, e, t, u, l, n, V, W, f, X int32
	var v, Y, w, Z, aa, ab, x, y, z, ac, ad, i, ae, af, ag, ah int32
	var g, ai, A, B, C, aj, ak, al, am, h, an, d, D, E, ao, ap int32
	var F, o, aq, ar, p, G, as, at, q, H, I, au, av, J, K, L int32
	var aw, ax, c, ay, j, N, O, k, P, Q int32
	var az, aA, aB, aC, aD, aE, aF int64
	_, _ = ac, ax
	r = 0
	R = m.G0
	b = R - 96
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = S
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	az = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l1 == T {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto i
	}
f:
	e = 0
	t = 1
	u = Fn4244(m, l1, l2, e, l3, 20470364, t, t, e, e, b+88)
	a = m.M
	if u == e {
		c = e
		goto a
	}
	l = u
i:
	n = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn6812(m, V, b+24)
	a = m.M
	if W == n {
		c = n
		goto a
	}
	if s+l2 == 1 {
		d = -2
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 20198636 {
		d = -2
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if v != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = Fn12692(m, x, 46)
	a = m.M
	if y != 0 {
		goto m
	}
	z = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ac = Fn4103(m, aa, 16850624, b+16)
	a = m.M
	c = Z
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2365(m, ay)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	m.G0 = b + 96
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if d == -2 {
		goto o
	}
	E = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ao = 0
	ap = m.G0
	F = 16
	o = ap - F
	m.G0 = o
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = Fn5018(m, aq, 16907963, 16898118, b)
	a = m.M
	m.G0 = o + F
	if ar < 0 {
		c = ao
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, p)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == -2 {
		goto q
	}
	as = Fn12402(m, d, G)
	a = m.M
	K = as
r:
	if p != 0 {
		goto s
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 20150792 {
		goto t
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn3418(m, ag, 16860708, 1)
	a = m.M
	if ah != 0 {
		h = af
		goto b
	}
t:
	g = Fn507(m, f)
	a = m.M
	if g != 0 {
		goto u
	}
	h = 0
b:
	m.G0 = i + 16
	if h == 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = an
	goto c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(Y != 0)
	goto k
m:
	z = y + 1
	goto n
u:
	ai = Fn1653(m, g, i+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if !(C < 1) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ak, 16890969)
		a = m.M
		h = aj
		goto b
	}
	if !(-1 < C) {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, am, 16891150)
		a = m.M
		h = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	h = 1
	goto b
o:
	E = -1
	goto p
q:
	at = m.G0
	q = at - 16
	m.G0 = q
	H = Fn12405(m, G, q+12, 20539868, 20539872, 1)
	a = m.M
	I = -1
	if H != I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 44
	J = I
w:
	m.G0 = q + 16
	K = J
	goto r
v:
	au = *(*int32)(unsafe.Add(a, _consts[90]))
	av = Fn12392(m, H, au)
	a = m.M
	J = av
	goto w
x:
	if K != 0 {
		goto y
	}
	c = 20198636
	goto a
s:
	Fn4781(m, p)
	a = m.M
	goto x
y:
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[69]))
	ax = Fn4139(m, aw, D, L)
	a = m.M
	c = L
	goto a
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, b, S, s, T, U, e, t, u, l, n, V, W, f, X int32
	var v, Y, w, Z, aa, ab, x, y, z, ac, ad, i, ae, af, ag, ah int32
	var g, ai, A, B, C, aj, ak, al, am, h, an, d, D, E, ao, ap int32
	var F, o, aq, ar, p, G, as, at, q, H, I, au, av, J, K, L int32
	var aw, ax, c, ay, j, N, O, k, P, Q int32
	var az, aA, aB, aC, aD, aE, aF int64
	_, _ = ac, ax
	r = 0
	R = m.G0
	b = R - 96
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = S
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	az = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l1 == T {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto i
	}
f:
	e = 0
	t = 1
	u = Fn4244(m, l1, l2, e, l3, 20470440, t, t, e, e, b+88)
	a = m.M
	if u == e {
		c = e
		goto a
	}
	l = u
i:
	n = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = Fn6812(m, V, b+24)
	a = m.M
	if W == n {
		c = n
		goto a
	}
	if s+l2 == 1 {
		d = -2
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 20198636 {
		d = -2
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(X+48)))
	if v != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	y = Fn12692(m, x, 46)
	a = m.M
	if y != 0 {
		goto m
	}
	z = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	ac = Fn4103(m, aa, 16850624, b+16)
	a = m.M
	c = Z
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2365(m, ay)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	m.G0 = b + 96
	return c
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if d == -2 {
		goto o
	}
	E = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ao = 0
	ap = m.G0
	F = 16
	o = ap - F
	m.G0 = o
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = Fn5018(m, aq, 16907963, 16898118, b)
	a = m.M
	m.G0 = o + F
	if ar < 0 {
		c = ao
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, p)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == -2 {
		goto q
	}
	as = Fn12402(m, d, G)
	a = m.M
	K = as
r:
	if p != 0 {
		goto s
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = m.G0
	i = ad - 16
	m.G0 = i
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 20150792 {
		goto t
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = Fn3418(m, ag, 16860708, 1)
	a = m.M
	if ah != 0 {
		h = af
		goto b
	}
t:
	g = Fn507(m, f)
	a = m.M
	if g != 0 {
		goto u
	}
	h = 0
b:
	m.G0 = i + 16
	if h == 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = an
	goto c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(Y != 0)
	goto k
m:
	z = y + 1
	goto n
u:
	ai = Fn1653(m, g, i+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if !(C < 1) {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ak, 16890969)
		a = m.M
		h = aj
		goto b
	}
	if !(-1 < C) {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, am, 16891150)
		a = m.M
		h = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	h = 1
	goto b
o:
	E = -1
	goto p
q:
	at = m.G0
	q = at - 16
	m.G0 = q
	H = Fn12405(m, G, q+12, 20539868, 20539872, 1)
	a = m.M
	I = -1
	if H != I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 44
	J = I
w:
	m.G0 = q + 16
	K = J
	goto r
v:
	au = *(*int32)(unsafe.Add(a, _consts[90]))
	av = Fn12392(m, H, au)
	a = m.M
	J = av
	goto w
x:
	if K != 0 {
		goto y
	}
	c = 20198636
	goto a
s:
	Fn4781(m, p)
	a = m.M
	goto x
y:
	L = 0
	aw = *(*int32)(unsafe.Add(a, _consts[69]))
	ax = Fn4139(m, aw, D, L)
	a = m.M
	c = L
	goto a
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, ac, b, ad, i, z, A, o, ae, af, j, ag, f, ah, ai, B int32
	var C, d, D, aj, E, p, ak, F, G, H, I, al, J, am, K, an int32
	var L, ao, ap, N, q, aq, ar, r, O, P, s, as, Q, g, t, R int32
	var at, au, av, aw, ax, ay, u, v, az, aA, S, aB, w, T, aC, x int32
	var aD, aE, y, aF, k, aG, aH, aI, aJ, aK, U, V, W, aL, aM, c int32
	var aN, l, X, Y, n, Z, aa int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, ab, e int64
	_, _, _, _ = aA, aH, aJ, aM
	h = 0
	ac = m.G0
	b = ac - 112
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	aO = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	if l1 == h {
		goto e
	}
	if l2 != 2 {
		goto e
	}
	if l3 == 0 {
		o = l1
		goto m
	}
e:
	i = 0
	z = 2
	A = Fn4244(m, l1, l2, i, l3, 20471060, z, z, i, i, b+104)
	a = m.M
	if A == i {
		c = h
		goto a
	}
	o = A
m:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = Fn6812(m, ae, b+40)
	a = m.M
	if af == 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = m.G0
	f = ag - 16
	m.G0 = f
	if j != 0 {
		goto n
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	e = -1
f:
	m.G0 = f + 16
	I = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if J == I {
		K = I
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = am
o:
	if K != 0 {
		c = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if an&1 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	ao = 0
	ap = m.G0
	N = 16
	q = ap - N
	m.G0 = q
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	ar = Fn5018(m, aq, 16915036, 16888742, b)
	a = m.M
	m.G0 = q + N
	if ar < 0 {
		c = ao
		goto a
	}
q:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, r)
	a = m.M
	if 0 <= e {
		goto r
	}
	P = 28
s:
	*(*int32)(unsafe.Add(a, _consts[89])) = P
	s = -1
t:
	if r != 0 {
		goto u
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2365(m, aN)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	m.G0 = b + 112
	return c
n:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	B = ai & 16777216
	if B != 0 {
		d = j
		goto g
	}
	C = Fn507(m, j)
	a = m.M
	if C != 0 {
		d = C
		goto g
	}
	e = -1
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(D) {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(aj * (1 - D&3))
	F = 0
w:
	if B != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	aV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if F != 0 {
		goto x
	}
	ab = aV
y:
	e = ab
	goto f
v:
	E = 8
	p = 1
	ak = Fn1664(m, d, f+E, E, p, p, p)
	a = m.M
	F = int32(uint32(ak) >> 31)
	goto w
x:
	ab = -1
	goto y
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	aB = 0
	w = 16
	T = b + w
	aC = m.G0
	x = aC - w
	m.G0 = x
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	aE = Fn5018(m, aD, 16915036, 16890628, T)
	a = m.M
	m.G0 = x + w
	if aE < 0 {
		c = aB
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, y)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = Fn12421(m, aF, 268435456)
	a = m.M
	if k < 0 {
		U = -1
		goto h
	}
	aG = Fn12329(m, k, e)
	a = m.M
	if aG == 0 {
		goto z
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[89]))
	aJ = Fn12338(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[89])) = aI
	V = -1
A:
	if y != 0 {
		goto B
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if s != 0 {
		goto C
	}
	c = 20198636
	goto a
r:
	O = Fn12349(m, L, e)
	a = m.M
	if O != 0 {
		P = O
		goto s
	}
	s = 0
	goto t
D:
	if s == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[89]))
	if as != 27 {
		goto i
	}
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	t = g + 12
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R&16 == Q {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = at & -17
	Fn4219(m, g)
	a = m.M
E:
	if R&8 == 0 {
		goto j
	}
	au = Fn4282(m, g)
	a = m.M
	if 0 <= au {
		goto j
	}
	u = -1
k:
	if u == 0 {
		goto q
	}
	c = Q
	goto a
u:
	Fn4781(m, r)
	a = m.M
	goto D
j:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aw = Fn4829(m)
	a = m.M
	if aw == 0 {
		goto l
	}
	ax = Fn4809(m)
	a = m.M
	if av != ax {
		goto l
	}
	ay = Fn6924(m, g)
	a = m.M
	if !(0 <= ay) {
		u = -1
		goto k
	}
l:
	u = 0
	goto k
C:
	v = 0
	az = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = Fn4139(m, az, v, v)
	a = m.M
	c = v
	goto a
h:
	V = U
	goto A
z:
	aK = Fn12338(m, k)
	a = m.M
	U = aK
	goto h
F:
	if V <= -1 {
		goto G
	}
	c = 20198636
	goto a
B:
	Fn4781(m, y)
	a = m.M
	goto F
G:
	W = 0
	aL = *(*int32)(unsafe.Add(a, _consts[69]))
	aM = Fn4139(m, aL, S, W)
	a = m.M
	c = W
	goto a
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, f, c, k, b, n, o, O, P, Q, R, p, q, r, S, T int32
	var U, s, V, t, u, v, W, h, w, x, X, i, j, y, z, A int32
	var d, B, C, l, D, E, e, F, G, H, I, J, K, L, g int32
	_ = R
	N = m.G0
	f = N - 16
	m.G0 = f
	c = Fn6983(m, l0)
	a = m.M
	if c != 0 {
		goto h
	}
	g = 0
a:
	m.G0 = f + 16
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	k = 0
	b = Fn873(m, 20284472, f+12, -2147483647, k)
	a = m.M
	if b == k {
		goto b
	}
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(b+n)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if O&n != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = Fn4103(m, Q, 17044315, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q == 0 {
		goto e
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		g = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = 0
	if I != 0 {
		g = J
		goto a
	}
	K = J
	L = c
j:
	Fn2144(m, L)
	a = m.M
	g = K
	goto a
k:
	v = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(v+l2<<2)))
	h = Fn532(m, c, W)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	if h != 0 {
		goto l
	}
	e = 0
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		g = e
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		g = e
		goto a
	}
	K = e
	L = b
	goto j
e:
	Fn2144(m, b)
	a = m.M
	goto b
i:
	r = 4
	S = *(*int32)(unsafe.Add(a, uint32(b+r)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&r != 0 {
		goto m
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	s = -1
n:
	if s == 2 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, V, 16923708)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	goto e
m:
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = U
	goto n
l:
	X = *(*int32)(unsafe.Add(a, uint32(v+(l2^1)<<2)))
	i = Fn1709(m, h, X)
	a = m.M
	if i != 0 {
		goto o
	}
	d = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	if d != 0 {
		goto p
	}
	e = 0
	goto c
o:
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
q:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		d = j
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		d = j
		goto d
	}
	Fn2144(m, i)
	a = m.M
	d = j
	goto d
p:
	l = Fn6980(m, d, 20474960)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		e = l
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		e = l
		goto c
	}
	Fn2144(m, d)
	a = m.M
	e = l
	goto c
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, e, ac, l, ad, ae, af, g, ag, ah, ai, G, aj, n, ak, al int32
	var c, am, r, an, s, ao, H, t, ap, w, k, I, J, K, L, x int32
	var N, O, P, y, Q, R, aq, o, S, ar, as, p, at, au, z, f int32
	var A, av, aw, T, B, C, b, U, h, ax, ay, az, aA, aB, aC, aD int32
	var V, aE, aF, aG, i, W, aH, j, aI, aJ, aK, X, aL, Y, D, aM int32
	var aN, E, Z, aa, F, aO, d, u, aP, aQ, aR, v, q int32
	_, _, _ = aj, aC, aL
	ab = m.G0
	e = ab - 16
	m.G0 = e
	if uint32(l2+-1) < 2 {
		goto l
	}
	ac = Fn4245(m, 16934004, l2, 1, 2)
	a = m.M
	if ac == 0 {
		goto d
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		goto m
	}
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	if l != 20198636 {
		goto n
	}
	G = 16920033
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(g))) = 16934004
	aj = Fn4103(m, ag, 16847981, g)
	a = m.M
	m.G0 = g + 16
d:
	q = 0
e:
	m.G0 = e + 16
	return q
h:
	D = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if D == 0 {
		E = f
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if aM == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aN
i:
	Z = Fn744(m, f, Y-E)
	a = m.M
	if Z == 0 {
		q = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 16890631
	F = 0
	aO = m.G0
	d = aO - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	u = Fn4648(m, aa, F)
	a = m.M
	if u < F {
		v = F
		goto f
	}
	if u != 0 {
		goto q
	}
	v = 20198636
f:
	m.G0 = d + 16
	q = v
	goto e
m:
	if l2 < 2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20198636 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&16 == 0 {
		goto r
	}
	c = Fn3114(m, n, e+12)
	a = m.M
	if c == 0 {
		goto d
	}
	if c&3 == 0 {
		k = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 0 {
		goto s
	}
	S = c - c
t:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, as, 16867040)
	a = m.M
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	G = ai
	goto o
r:
	aH = m.G0
	j = aH - 16
	m.G0 = j
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if n != 20198636 {
		goto u
	}
	X = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(j))) = 16934004
	aL = Fn4103(m, aI, 16847981, j)
	a = m.M
	m.G0 = j + 16
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if p < 536870912 {
		goto w
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, au, 16934155)
	a = m.M
	q = at
	goto e
b:
	S = o - c
	goto t
a:
	I = k + -5
	J = k + -4
x:
	K = 4
	L = I + K
	x = J + K
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = x
		goto x
	}
	P = L
	y = x
y:
	Q = 1
	R = P + Q
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aq != 0 {
		P = R
		y = y + Q
		goto y
	}
	o = R
	goto b
s:
	r = c + 1
	if r&3 == 0 {
		k = r
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		o = r
		goto b
	}
	s = c + 2
	if s&3 == 0 {
		k = s
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		o = s
		goto b
	}
	H = 3
	t = c + H
	if t&H == 0 {
		k = t
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ap == 0 {
		o = t
		goto b
	}
	w = c + 4
	if w&3 != 0 {
		o = w
		goto b
	}
	k = w
	goto a
w:
	z = 0
	f = Fn743(m, p<<2, z)
	a = m.M
	if f == 0 {
		q = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if A == 0 {
		T = f
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if av == 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A+20)))
	B = aw
A:
	if p < 1 {
		Y = B
		goto h
	}
	C = l + 16
	b = B
	U = p
B:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch h + -9 {
	case 0:
		goto C
	case 1:
		goto D
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		goto k
	case 4:
		goto E
	case 30:
		goto F
	default:
	}
	if h != 92 {
		goto k
	}
F:
	ax = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(h)
	i = b + 2
c:
	W = U + -1
	if W != 0 {
		C = C + 1
		b = i
		U = W
		goto B
	}
	Y = i
	goto h
j:
	B = T
	goto A
z:
	T = A + 16
	goto j
k:
	if 160 < uint32((h+-127)&255) {
		goto G
	}
	aB = 30812
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aB)
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[115]))
	V = 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(h)>>(uint(V)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+h&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aG)
	i = b + V
	goto c
E:
	aA = 29276
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aA)
	i = b + 2
	goto c
D:
	az = 28252
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(az)
	i = b + 2
	goto c
C:
	ay = 29788
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ay)
	i = b + 2
	goto c
G:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	i = b + 1
	goto c
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	X = aK
	goto v
p:
	E = D + 16
	goto i
q:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
	if u == 1 {
		aQ = Fn4649(m, d+8, d+4)
		a = m.M
		v = aQ
		goto f
	}
	aR = Fn4650(m, d+8, d+4, 0, u)
	a = m.M
	v = aR
	goto f
}
func Fn7457(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, as, b, at, au, av, aw, F, G, H, ax, f, I, ay, az, u int32
	var v, J, w, aA, K, x, aB, n, y, aC, z, L, aD, N, aE, k int32
	var o, aF, aG, aH, O, aI, aJ, P, aK, Q, aL, R, aM, S, p, T int32
	var U, V, W, aN, g, X, aO, aP, c, A, Y, Z, aa, ab, aQ, aR int32
	var ac, aS, ad, aT, h, ae, aU, aV, d, B, af, ag, ah, ai, aj, ak int32
	var aW, aX, i, al, aY, aZ, q, C, am, an, r, ao, ap, j, a0, aq int32
	var l, a1, a2, D, a3, E, s, a4, ar, a5, t int32
	_, _ = aG, a5
	e = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < at {
		goto l
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, av, 16801249)
	a = m.M
	t = au
f:
	m.G0 = b + 80
	return t
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(aw+F)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = b + 64
	ax = m.G0
	f = ax - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	I = f + F
	Fn2994(m, I)
	a = m.M
	ay = Fn3065(m, I, 16855132, H)
	a = m.M
	if -1 < ay {
		goto m
	}
	Fn2998(m, f+12)
	a = m.M
	u = 0
n:
	m.G0 = f + 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u == 0 {
		t = e
		goto f
	}
	v = Fn4796(m)
	a = m.M
	if v != 0 {
		goto o
	}
	o = 0
p:
	if o == 0 {
		goto q
	}
	if o < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	aF = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = Fn4103(m, aF, 16965256, b+48)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	if o != 0 {
		t = e
		goto f
	}
	j = e
c:
	a0 = Fn4125(m)
	a = m.M
	aq = Fn4796(m)
	a = m.M
	if aq == 0 {
		goto a
	}
	l = Fn1801(m, aq, 20276392)
	a = m.M
	if l == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&2 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D+-1 < 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	E = D<<2 + a3 + -4
	s = D
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a4 == l0 {
		goto s
	}
	ar = s + -1
	if ar < 1 {
		goto a
	}
	E = E + -4
	s = ar
	goto r
m:
	az = Fn3011(m, f+12)
	a = m.M
	u = az
	goto n
q:
	aH = Fn2158(m, l0, 20294932, b+76)
	a = m.M
	if -1 < aH {
		goto d
	}
	O = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if P == O {
		Q = O
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aK
t:
	aL = Fn4118(m, Q, aI)
	a = m.M
	if aL == 0 {
		goto b
	}
	R = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aM + 88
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
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = b + 32
	aN = m.G0
	g = aN - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	X = g + 12
	Fn2994(m, X)
	a = m.M
	aO = Fn3065(m, X, 16979938, W)
	a = m.M
	if -1 < aO {
		goto v
	}
	Fn2998(m, g+12)
	a = m.M
	c = 0
w:
	m.G0 = g + 48
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if Z != 0 {
		goto j
	}
	Fn2144(m, A)
	a = m.M
j:
	if c == 0 {
		goto b
	}
	Fn3176(m, b+68, c)
	a = m.M
	if c == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aQ == 0 {
		j = e
		goto c
	}
u:
	aR = Fn2158(m, l0, 20294540, b+72)
	a = m.M
	if aR < 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = aS
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	aX = m.G0
	i = aX - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	al = i + 12
	Fn2994(m, al)
	a = m.M
	aY = Fn3065(m, al, 16998881, b)
	a = m.M
	if -1 < aY {
		goto z
	}
	Fn2998(m, i+12)
	a = m.M
	q = 0
A:
	m.G0 = i + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		j = q
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		j = q
		goto c
	}
	Fn2144(m, C)
	a = m.M
	j = q
	goto c
o:
	J = Fn1801(m, v, 20276392)
	a = m.M
	if J != 0 {
		n = J
		goto B
	}
	w = -1
	aA = Fn4117(m)
	a = m.M
	if aA != 0 {
		k = w
		goto e
	}
	K = 0
	x = Fn1558(m, K)
	a = m.M
	if x == K {
		k = w
		goto e
	}
	aB = Fn1804(m, v, 20276392, x)
	a = m.M
	if aB < 0 {
		k = w
		goto e
	}
	n = x
B:
	y = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if y+-1 < 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	z = y<<2 + aC + -4
	L = y
D:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == l0 {
		k = 1
		goto e
	}
	N = L + -1
	if 1 <= N {
		z = z + -4
		L = N
		goto D
	}
C:
	aE = Fn1567(m, n, l0)
	a = m.M
	k = aE >> 31
e:
	o = k
	goto p
v:
	aP = Fn3011(m, g+12)
	a = m.M
	c = aP
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = b + 16
	aT = m.G0
	h = aT - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	ae = h + 12
	Fn2994(m, ae)
	a = m.M
	aU = Fn3065(m, ae, 16979947, ad)
	a = m.M
	if -1 < aU {
		goto E
	}
	Fn2998(m, h+12)
	a = m.M
	d = 0
F:
	m.G0 = h + 48
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	if ag != 0 {
		goto k
	}
	Fn2144(m, B)
	a = m.M
k:
	if d == 0 {
		goto b
	}
	Fn3176(m, b+68, d)
	a = m.M
	if d == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		j = e
		goto c
	}
	ak = aj
	goto y
E:
	aV = Fn3011(m, h+12)
	a = m.M
	d = aV
	goto F
z:
	aZ = Fn3011(m, i+12)
	a = m.M
	q = aZ
	goto A
G:
	t = j
	goto f
a:
	Fn4105(m, a0)
	a = m.M
	goto G
s:
	a5 = Fn1573(m, l, s+-1, s, 0)
	a = m.M
	goto a
}
func Fn7481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, H, g, I, J, K, L, N, O, P, Q, l, R, c, S, T int32
	var n, e, o, p, q, r, s, t, u, U, V, W, f, v, X, w int32
	var h, x, y, Y, Z, z, A, B, aa, C, ab, d, i, D, ac, E int32
	var j, F, G, b int32
	k = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k < I {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, J, 16801249)
	a = m.M
	b = k
a:
	m.G0 = g + 16
	return b
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, N, 16954031)
		a = m.M
		b = L
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+60)))
	if O != Q {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l+8)))
	u = int32(uint32(R) >> 31)
i:
	if !(u < 1) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, V, 17015398)
		a = m.M
		b = U
		goto a
	}
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(aa)
	C = 0
	ab = Fn7466(m, l0)
	a = m.M
	if ab < C {
		b = C
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d != 0 {
		goto k
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i < ac {
		goto l
	}
	Fn4116(m, D, 16801249)
	a = m.M
	b = i
	goto a
g:
	W = m.G0
	f = W - 16
	m.G0 = f
	v = Fn2158(m, l0, 20286236, f+12)
	a = m.M
	if v < 1 {
		z = v
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = Fn2163(m, X)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	if w < 1 {
		z = w
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Z, 17015398)
	a = m.M
	B = Y
m:
	m.G0 = f + 16
	if B != 0 {
		goto j
	}
	b = 0
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == 0 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, T, 16954031)
		a = m.M
		b = S
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
n:
	e = Fn2167(m, c, 20286236)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if e == 0 {
		b = 0
		goto a
	}
	q = Fn2163(m, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	t = 0
	if q < t {
		b = t
		goto a
	}
	u = q
	goto i
b:
	if z != 0 {
		goto o
	}
	A = 20198636
p:
	B = A
	goto m
o:
	A = 0
	goto p
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	j = Fn873(m, 20290124, g+12, -2147483647, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		b = j
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		b = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = j
	goto a
l:
	Fn4116(m, D, 16954031)
	a = m.M
	b = i
	goto a
}
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, x, n, y, o, h, z, A, p, X, Y, e, Z, aa, ab, k int32
	var ac, B, C, D, E, ad, q, r, F, ae, l, G, H, af, I, b int32
	var J, K, s, ag, L, ah, N, ai, aj, g, ak, i, O, c, d, P int32
	var Q, t, u, v, R, w, S, T, al, f, am, an, U, V, j int32
	_ = an
	W = m.G0
	x = 16
	n = W - x
	m.G0 = n
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o = l1 + x
	if o == 0 {
		goto d
	}
	if l2 != 0 {
		goto d
	}
	if y == 2 {
		p = o
		goto l
	}
d:
	h = 0
	z = 2
	A = Fn4244(m, o, y, l2, h, 20491008, z, z, h, h, n+8)
	a = m.M
	if A == h {
		j = h
		goto a
	}
	p = A
l:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p+4)))
	e = Fn507(m, Y)
	a = m.M
	if e == 0 {
		goto m
	}
	if e != 0 {
		goto n
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	I = -1
o:
	b = I
f:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	if b != -1 {
		goto p
	}
m:
	s = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if L == s {
		N = s
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ah
q:
	if N == 0 {
		goto h
	}
	j = s
a:
	m.G0 = n + 16
	return j
r:
	g = Fn570(m, X)
	a = m.M
	if g == 0 {
		goto b
	}
	if 536870911 < uint32(b) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	i = Fn2362(m, b<<2)
	a = m.M
	if i == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	O = b & 7
	if uint32(b) < 8 {
		u = 0
		goto s
	}
	c = 0
	d = i
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	P = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + P
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(d+P))) = c + 1
	t = c + Q
	if t != b&536870904 {
		c = t
		d = d + 32
		goto t
	}
	if O == 0 {
		goto j
	}
	u = t
s:
	v = u
	R = O
	w = i + u<<2
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	S = R + -1
	if S != 0 {
		v = v + 1
		R = S
		w = w + 4
		goto u
	}
j:
	T = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	f = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, T)
	a = m.M
	if f == T {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = base.B2i32(ak < b)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = b
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	j = f
	goto a
h:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aj, 16908635)
	a = m.M
	j = ai
	goto a
p:
	if -1 < b {
		goto r
	}
	goto h
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&1 == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ab, 16951298)
		a = m.M
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(k)) {
		ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
		b = ac * (1 - k&3)
		goto f
	}
	B = 3
	C = int32(uint32(k) >> (uint(B) % 32))
	D = k & B
	E = C<<2 + e
	ad = *(*int32)(unsafe.Add(a, uint32(E+8)))
	q = ad
	r = E + 4
	F = C + -1
w:
	if 3 < uint32(q) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	l = ae | q<<30
	G = F + -1
	if 0 < G {
		q = l
		r = r + -4
		F = G
		goto w
	}
	if l < 0 {
		goto x
	}
	b = l * (1 - D)
	goto f
c:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, af, 16803312)
	a = m.M
	goto e
x:
	if uint32(D) < 2 {
		goto c
	}
	H = -2147483648
	if l == H {
		I = H
		goto o
	}
	goto c
b:
	j = 0
	goto a
k:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
i:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn1132(m, am)
	a = m.M
	goto k
v:
	Fn2365(m, i)
	a = m.M
	goto k
}
func Fn7822(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, F, aB, i, aC, aD, aE, u, aF, aG, aH, aI, v, N, O int32
	var aJ, P, w, aK, x, aL, aM, aN, aO, y, Q, R, aP, aQ, z, aR int32
	var S, G, H, j, aS, T, U, k, aT, V, W, l, aU, X, Y, Z int32
	var I, aV, c, A, aW, aX, aY, B, n, aZ, aa, ab, o, a0, ac, ad int32
	var p, a1, ae, af, ag, ah, ai, J, a2, d, C, a3, a4, a5, D, f int32
	var g, a6, aj, ak, al, a7, am, a8, an, q, a9, ao, ap, r, ba, aq int32
	var ar, s, bb, as, at, h, bc, bd, be, bf, au, e int32
	var av, bg, aw, bh, ax, E, ay, K, t, L, az, bi, bj int64
	_, _, _, _, _ = aC, aI, aJ, aO, aP
	aA = m.G0
	b = aA - 96
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aB = m.G0
	i = aB - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	av = 1000000000
	aC = Fn12342(m, 0, av, i+8)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aw = base.I64_div_u_s(bg, av)
	m.G0 = i + 16
	bh = base.I64_rem_s(aw, int64(31557600))
	ax = aw - bh
	aD = 0
	aE = m.G0
	u = aE - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, _consts[89])) = aD
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ax
	aF = Fn12523(m, u+8, b+48)
	a = m.M
	if aF != 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
	if aG != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 28
q:
	aH = *(*int32)(unsafe.Add(a, _consts[69]))
	aI = Fn4141(m, aH)
	a = m.M
p:
	m.G0 = u + 16
	v = b + 38
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		goto r
	}
	O = 17053419
s:
	aJ = Fn12688(m, v, O, 9)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(P)
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = m.G0
	x = aK - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, _consts[89])) = P
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ax + 15778800
	aL = Fn12523(m, x+8, b+48)
	a = m.M
	if aL != 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	if aM != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 28
u:
	aN = *(*int32)(unsafe.Add(a, _consts[69]))
	aO = Fn4141(m, aN)
	a = m.M
t:
	m.G0 = x + 16
	y = b + 28
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		goto v
	}
	R = 17053419
w:
	aP = Fn12688(m, y, R, 9)
	a = m.M
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+9)) = uint8(aQ)
	if uint64(base.I64_extend_i32_s(w)+-172801) < 18446744073709206015 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 18446744073709206014 < uint64(base.I64_extend_i32_s(z)+-172801) {
		goto y
	}
x:
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, aR, 16796861)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 96
	return e
r:
	O = N
	goto s
v:
	R = Q
	goto w
y:
	S = 0
	G = S - w
	H = S - z
	if H <= G {
		goto z
	}
	j = Fn1648(m, H)
	a = m.M
	aS = Fn4654(m, l0, 16918970, j)
	a = m.M
	if j == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	if aS < 0 {
		goto a
	}
	k = Fn1648(m, G)
	a = m.M
	aT = Fn4654(m, l0, 16918942, k)
	a = m.M
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	if aT < 0 {
		goto a
	}
	l = Fn1648(m, base.B2i32(z != w))
	a = m.M
	aU = Fn4654(m, l0, 16796492, l)
	a = m.M
	if l == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	if aU < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Z = 17022742
	I = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	A = Fn4648(m, Z, I)
	a = m.M
	if A < I {
		B = I
		goto f
	}
	if A != 0 {
		goto A
	}
	B = 20198636
f:
	m.G0 = c + 16
	f = B
B:
	g = -1
	a6 = Fn4654(m, l0, 16921558, f)
	a = m.M
	if f == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if a6 <= -1 {
		goto a
	}
	al = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if am == al {
		an = al
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = a8
C:
	if an != 0 {
		e = g
		goto b
	}
	q = Fn1648(m, 20130276)
	a = m.M
	a9 = Fn4654(m, l0, 16990797, q)
	a = m.M
	if q == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	if a9 < 0 {
		e = g
		goto b
	}
	r = Fn1648(m, 20130272)
	a = m.M
	ba = Fn4654(m, l0, 16993328, r)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	if ba < 0 {
		e = g
		goto b
	}
	s = Fn1648(m, 11)
	a = m.M
	bb = Fn4654(m, l0, 16978146, s)
	a = m.M
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	Fn2144(m, s)
	a = m.M
j:
	if bb != 0 {
		e = g
		goto b
	}
	h = Fn2549(m, 20497828, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	if h == 0 {
		e = g
		goto b
	}
	bc = Fn2608(m, h)
	a = m.M
	if bc != 0 {
		goto o
	}
	bd = Fn2678(m, h)
	a = m.M
	if 0 <= bd {
		goto o
	}
	au = -1
D:
	if au != 0 {
		e = g
		goto b
	}
	E = 1000000000
	K = E
	L = E
	ay = K
	t = L
E:
	az = base.I64_rem_u_s(ay, t)
	if az != 0 {
		K = t
		L = az
		ay = K
		t = L
		goto E
	}
	bi = base.I64_div_u_s(E, t)
	*(*int64)(unsafe.Add(a, uint32(F+16))) = bi
	bj = base.I64_div_u_s(E, t)
	*(*int64)(unsafe.Add(a, uint32(F+8))) = bj
	e = 0
	goto b
z:
	n = Fn1648(m, G)
	a = m.M
	aZ = Fn4654(m, l0, 16918970, n)
	a = m.M
	if n == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	if aZ < 0 {
		goto a
	}
	o = Fn1648(m, H)
	a = m.M
	a0 = Fn4654(m, l0, 16918942, o)
	a = m.M
	if o == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto l
	}
	Fn2144(m, o)
	a = m.M
l:
	if a0 < 0 {
		goto a
	}
	p = Fn1648(m, base.B2i32(z != w))
	a = m.M
	a1 = Fn4654(m, l0, 16796492, p)
	a = m.M
	if p == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	if a1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	ag = 17022742
	ah = 16
	ai = b + ah
	J = 0
	a2 = m.G0
	d = a2 - ah
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	C = Fn4648(m, ag, J)
	a = m.M
	if C < J {
		D = J
		goto n
	}
	if C != 0 {
		goto F
	}
	D = 20198636
n:
	m.G0 = d + 16
	f = D
	goto B
A:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	if A == 1 {
		aX = Fn4649(m, c+8, c+4)
		a = m.M
		B = aX
		goto f
	}
	aY = Fn4650(m, c+8, c+4, 0, A)
	a = m.M
	B = aY
	goto f
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a3
	if C == 1 {
		a4 = Fn4649(m, d+8, d+4)
		a = m.M
		D = a4
		goto n
	}
	a5 = Fn4650(m, d+8, d+4, 0, C)
	a = m.M
	D = a5
	goto n
o:
	be = Fn2619(m, h)
	a = m.M
	bf = Fn4654(m, l0, be, h)
	a = m.M
	au = bf
	goto D
}
func Fn8051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, i, E, W, X, Y, Z, f, aa, r, c, ab, ac, j, k, s int32
	var F, t, u, ad, ae, v, af, G, ag, w, H, I, J, l, K, x int32
	var L, n, y, b, o, ah, p, N, z, d, ai, A, O, aj, B, P int32
	var ak, q, g, al, h, Q, am, an, ao, R, C, ap, aq, ar, S, D int32
	var T, as, U, at, au, av, e int32
	_, _, _ = ac, ak, au
	V = m.G0
	i = V - 16
	m.G0 = i
	E = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&E != 0 {
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, Z, 16806754)
	a = m.M
	e = Y
a:
	m.G0 = i + 16
	return e
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[116]))
		e = aa
		goto a
	}
	r = f << 2
	c = Fn2362(m, r)
	a = m.M
	if c == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[1]))
		ac = Fn1132(m, ab)
		a = m.M
		e = 0
		goto a
	}
	if r == 0 {
		goto h
	}
	base.MemoryFill(m, c, int32(0), r)
h:
	if 0 < f {
		goto i
	}
	Fn2365(m, c)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, _consts[116]))
	e = av
	goto a
i:
	j = 0
	k = j
	s = j
	F = j
	t = j
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1+16+k)))
	if u != 20198636 {
		goto l
	}
	w = t
	H = 0
m:
	I = F + H
	J = 1
	l = I + J
	K = s + J
	if f != K {
		k = k + 4
		s = K
		F = l
		t = w
		goto k
	}
	if l < 1 {
		S = l
		goto e
	}
	x = Fn2362(m, l<<2)
	a = m.M
	if x == 0 {
		goto c
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	n = c
	y = L
	b = x
n:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		h = b
		goto o
	}
	if y < w {
		g = b
		goto b
	}
	if b == 0 {
		g = b
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 0 {
		goto p
	}
	p = 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(o+p)))
	*(*int32)(unsafe.Add(a, uint32(b+p))) = N
	if N != 0 {
		p = p + 4
		goto q
	}
	g = b
b:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2365(m, al)
	a = m.M
	h = g
o:
	Q = y + 1
	if f != Q {
		n = n + 4
		y = Q
		b = h
		goto n
	}
	Fn2365(m, c)
	a = m.M
	if h != 0 {
		goto r
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, an, 16838431)
	a = m.M
	e = am
	goto a
e:
	D = c
	T = f
s:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn2365(m, as)
	a = m.M
	U = T + -1
	if U != 0 {
		D = D + 4
		T = U
		goto s
	}
	Fn2365(m, c)
	a = m.M
	if S == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn1132(m, at)
	a = m.M
	e = 0
	goto a
c:
	S = -1
	goto e
t:
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ar, 16919241)
	a = m.M
	goto c
l:
	ad = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&16 == 0 {
		goto t
	}
	v = Fn3074(m, u, i+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+k))) = v
	if v == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 47 {
		goto u
	}
	G = t
v:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = G
	H = ag
	goto m
u:
	G = s
	goto v
p:
	z = -1
	d = Fn12700(m, b)
	a = m.M
	ai = Fn12700(m, o)
	a = m.M
	A = I + 0
	if 4096 < uint32(A) {
		q = z
		goto d
	}
	if uint32(A) <= uint32(d) {
		q = z
		goto d
	}
	if uint32(A-d) <= uint32(ai) {
		q = z
		goto d
	}
	switch d {
	case 0:
		P = b
		goto w
	case 1:
		B = d
		goto f
	default:
	}
	O = b + d<<2
	aj = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	if aj == 47 {
		B = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 47
	B = d + 1
f:
	P = b + B<<2
w:
	ak = Fn12699(m, P, o)
	a = m.M
	q = 0
d:
	if -1 < q {
		g = b
		goto b
	}
	Fn2365(m, b)
	a = m.M
	g = 0
	goto b
r:
	ao = m.G0
	R = 16
	C = ao - R
	m.G0 = C
	ap = Fn5250(m, h, -1, C+12)
	a = m.M
	m.G0 = C + R
	aq = Fn3047(m, ap, -1)
	a = m.M
	Fn2365(m, h)
	a = m.M
	e = aq
	goto a
}
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, s, P, Q, t, u, c, v, w, R, x, y, z, A, B int32
	var C, S, T, d, e, D, U, V, W, f, E, F, X, k, Y, Z int32
	var l, aa, h, ab, ac, ad, n, ae, o, g int32
	var G, H, I, p, J, af, q, i, r, j int64
	var K, ag, L, N float32
	_, _, _ = R, W, aa
	O = m.G0
	b = O - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l2, b+44)
	a = m.M
	switch Q + 2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		n = l1
	case 16:
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4465
	ae = Fn8362(m, l0, n, l2, l3)
	a = m.M
	g = ae
a:
	m.G0 = b + 48
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	g = 0
	goto a
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ad == 0 {
		o = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = l1
	g = 6
	goto a
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ac == 0 {
		o = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = l1
	g = 5
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = -1
	c = l0
g:
	v = u + 1
	w = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if w != 0 {
		u = v
		c = w
		goto g
	}
	R = base.B2i32(l0 == c)
	if l0 == c {
		goto h
	}
	x = 568
i:
	G = *(*int64)(unsafe.Add(a, uint32(c+x)))
	y = t - l1
	H = base.I64_extend_i32_s(y)
	if uint64(H^-1) < uint64(G) {
		goto j
	}
	z = c + 560
	A = c + 568
	if l0 == c {
		goto k
	}
	B = A
l:
	*(*int64)(unsafe.Add(a, uint32(B))) = G + H
	I = *(*int64)(unsafe.Add(a, uint32(A)))
	p = *(*int64)(unsafe.Add(a, uint32(z)))
	J = I + p
	if p == 0 {
		goto m
	}
	K = base.F32_div(base.F32_convert_i64_u(J), base.F32_convert_i64_u(p))
n:
	af = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(J) < uint64(af) {
		C = 0
		goto o
	}
	ag = *(*float32)(unsafe.Add(a, uint32(c+580)))
	C = base.F32_le(K, ag) ^ 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(S) < 2 {
		goto p
	}
	T = m.G0
	d = T - 48
	m.G0 = d
	e = c
q:
	D = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if D != 0 {
		e = D
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+576)))
	if U == 0 {
		goto r
	}
	q = *(*int64)(unsafe.Add(a, uint32(e+568)))
	i = *(*int64)(unsafe.Add(a, uint32(e+560)))
	if i == 0 {
		goto s
	}
	L = base.F32_div(base.F32_convert_i64_u(q+i), base.F32_convert_i64_u(i))
t:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(d+24))) = base.F64_promote_f32(L)
	*(*int64)(unsafe.Add(a, uint32(d+16))) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	V = *(*int32)(unsafe.Add(a, _consts[62]))
	W = Fn12634(m, V, 16856936, d)
	a = m.M
r:
	m.G0 = d + 48
	Fn8346(m, c, v, l1, t, y, 3475, 0)
	a = m.M
p:
	if C == 0 {
		goto u
	}
j:
	f = l0
v:
	E = *(*int32)(unsafe.Add(a, uint32(f+516)))
	if E != 0 {
		f = E
		goto v
	}
	F = 43
	X = *(*int32)(unsafe.Add(a, uint32(f+576)))
	if X == 0 {
		g = F
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(f+568)))
	j = *(*int64)(unsafe.Add(a, uint32(f+560)))
	if j == 0 {
		goto w
	}
	N = base.F32_div(base.F32_convert_i64_u(r+j), base.F32_convert_i64_u(j))
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(N)
	k = 16
	*(*int64)(unsafe.Add(a, uint32(b+k))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	Z = m.G0
	l = Z - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	aa = Fn12717(m, Y, 16856936, b)
	a = m.M
	m.G0 = l + k
	g = F
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h != l2 {
		n = h
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if ab != 0 {
		n = h
		goto c
	}
	o = h
	goto b
h:
	x = 560
	goto i
k:
	B = z
	goto l
m:
	K = base.F32_div(base.F32_convert_i64_u(I+22), float32(22))
	goto n
s:
	L = base.F32_div(base.F32_convert_i64_u(q+22), float32(22))
	goto t
w:
	N = base.F32_div(base.F32_convert_i64_u(r+22), float32(22))
	goto x
}
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, k, d, l, f, n, o, p, e, q, r, u, v, s, g, w int32
	var x, y, z, A, B, C, h, D, E, i, F, G, H, t, j, I int32
	var J, c int32
	if !(uint32(l3) < uint32(l4)) {
		return -4
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	k = l3 + 1
	if k != l4 {
		goto g
	}
	d = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if uint32((l+-3)&255) < 3 {
		c = d
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	n = f + -239
	if 16 < uint32(n) {
		goto d
	}
	if int32(1)<<(uint(n)%32)&98305 == 0 {
		goto d
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if l&255 == 0 {
		goto a
	}
	c = d
b:
	return c
a:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1+69))))
	t = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0+H<<(uint(t)%32))))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	I = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(t)%32))))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l3, l4, l5)
	a = m.M
	return J
d:
	if f == 0 {
		c = d
		goto b
	}
	if f == 60 {
		c = d
		goto b
	}
	goto a
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = (o<<8 | p) & 65535
	if 65278 < e {
		goto h
	}
	if e == 15360 {
		goto i
	}
	if e != 61371 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if 5 < uint32(q) {
		goto f
	}
	if int32(1)<<(uint(q)%32)&57 != 0 {
		goto a
	}
f:
	r = l3 + 2
	if r != l4 {
		goto j
	}
	return -1
e:
	if o&255 != 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if C == 5 {
		goto a
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	D = *(*int32)(unsafe.Add(a, uint32(h+l2<<2)))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l3, l4, l5)
	a = m.M
	return E
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A != 191 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + 3
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	return 14
m:
	if l2 == 0 {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if y&255 == 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + 2
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return 14
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if s == 4 {
		goto o
	}
	if l2 == 0 {
		goto c
	}
	if s != 3 {
		goto c
	}
	goto a
h:
	if e == 65534 {
		goto m
	}
	if e != 65279 {
		goto e
	}
	if l2 == 0 {
		goto p
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+69))))
	if u&255 == 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3 + 2
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	return 14
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	w = *(*int32)(unsafe.Add(a, uint32(g+l2<<2)))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l3, l4, l5)
	a = m.M
	return x
o:
	if l2 != 0 {
		goto a
	}
	goto c
k:
	if l2 != 0 {
		goto a
	}
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l3, l4, l5)
	a = m.M
	c = G
	goto b
}
func Fn8448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, g, e, l, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, h, n, o, f, b, i, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, j, p, q, c, d int32
	k = 1
	g = l2 - l1
	if !(k <= g) {
		return -1
	}
	e = 0
	l = l0 + 72
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l+r))))
	switch s + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		c = l1
		d = e
	case 17, 19:
		h = k
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
b:
	n = l1 + h
	o = l2 - n
	if 1 <= o {
		goto g
	}
	return -20
f:
	if 4 <= uint32(g) {
		goto h
	}
	return -2
e:
	if 3 <= uint32(g) {
		goto i
	}
	return -2
d:
	if g == 1 {
		return -2
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if u != 0 {
		c = l1
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if w == 0 {
		c = l1
		d = e
		goto a
	}
	h = 2
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if y != 0 {
		c = l1
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if A == 0 {
		c = l1
		d = e
		goto a
	}
	h = 3
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C != 0 {
		c = l1
		d = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if E == 0 {
		c = l1
		d = e
		goto a
	}
	h = 4
	goto b
g:
	f = 0
	b = n
	i = o
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
	switch G + -5 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		c = b
		d = f
		goto a
	case 4, 5, 6, 16, 25, 27, 31:
	case 17, 19, 20, 21, 22:
		j = 1
		goto c
	}
	c = b
	d = 20
	goto a
n:
	return -20
c:
	p = b + j
	q = l2 - p
	if 0 < q {
		b = p
		i = q
		goto j
	}
	goto n
m:
	if 4 <= uint32(i) {
		goto o
	}
	return -2
l:
	if 3 <= uint32(i) {
		goto p
	}
	return -2
k:
	if i == 1 {
		return -2
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if I != 0 {
		c = b
		d = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if K == 0 {
		c = b
		d = f
		goto a
	}
	j = 2
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if N != 0 {
		c = b
		d = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if P == 0 {
		c = b
		d = f
		goto a
	}
	j = 3
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if R != 0 {
		c = b
		d = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if T == 0 {
		c = b
		d = f
		goto a
	}
	j = 4
	goto c
}
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, p, Z, aa, ab, ac, i, q, w, ad, x, y, z, A, B int32
	var C, ae, r, s, D, E, F, af, G, H, e, ag, ah, I, J, j int32
	var K, ai, aj, ak, al, c, am, an, ao, ap, aq, k, l, ar, as, L int32
	var f, N, O, P, Q, t, R, at, S, au, h, av, aw, ax, T, n int32
	var u, ay, az, U, o, V, W, aA, g, aB, aC, X, aD, aE, aF, v int32
	var aG, d, aH int32
	var aI int64
	_, _ = ad, aD
	Y = m.G0
	b = Y - 128
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	if p <= -1 {
		goto e
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = p + 1
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aa == Z {
		goto f
	}
	ab = 0
	ac = m.G0
	i = ac - 16
	m.G0 = i
	q = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if q == 1 {
		goto g
	}
	w = q
h:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(w)
	if q != 1 {
		goto b
	}
	ad = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(x)
	if x == y {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	if A == z {
		goto j
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[121]))
	ae = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = B
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(B)
	r = z
k:
	s = *(*int32)(unsafe.Add(a, uint32(C+r)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
c:
	F = r + 4
	if A<<2 != F {
		r = F
		goto k
	}
	if ae == 0 {
		goto b
	}
	Fn12725(m, C)
	a = m.M
b:
	m.G0 = i + 16
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn8626(m, b+16, 19598056, l1, l2, l3, b, 2)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aI == 1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == G {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah&32 != 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < I {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = I + 1
o:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
p:
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(K)
	Fn8641(m, b+64, 19593804, 11, b+96)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	T = ai
	n = ak
	u = aj
r:
	if T != 1 {
		goto s
	}
	if u != 0 {
		goto t
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	U = az + 88
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	if o == ay {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	X = 0
u:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aE + -1
	m.G0 = b + 128
	return X
q:
	Fn11121(m, 8, 4)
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
l:
	aG = m.G0
	d = aG - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759420
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G0
	v = aF - 16
	m.G0 = v
	if p != -1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, v+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = ab
	goto h
j:
	af = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(af)
	goto b
i:
	Fn10203(m, i+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = ax
	n = av
	u = aw
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn8642(m, b+16, H, b+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	if l == aq {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))) = as + -1
	Fn2197(m, l)
	a = m.M
	f = l
y:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	base.MemoryFill(m, f+16, int32(0), int32(8))
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	t = f + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = t
	R = f + -4
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | at&3
	S = N + 3824
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = t
	h = f
z:
	if h == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ap
	X = h
	goto u
m:
	al = m.G0
	c = al - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19759420
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	h = 0
	goto z
x:
	L = Fn4222(m, 20216096, 2)
	a = m.M
	if L != 0 {
		f = L
		goto y
	}
	goto A
t:
	aB = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, u, aB, aC)
	a = m.M
	goto a
s:
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ac, b, ad, f, ae, i, A, af, B, ag, C, D, ah, E, n int32
	var ai, aj, ak, o, v, al, am, an, g, F, ao, j, G, ap, H, aq int32
	var I, J, ar, K, p, as, at, au, q, w, av, aw, r, l, ax, h int32
	var L, ay, k, N, az, O, aA, P, Q, aB, R, s, aC, aD, aE, t int32
	var x, aF, aG, y, S, T, u, U, V, W, aH, X, aI, aJ, c, aK int32
	var d, aL, e, Y int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var Z, a2, a3, a4, a5, aa, a6, a7, a8, a9, ab int64
	_, _, _ = ag, aq, aA
	z = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = b + 8
	ae = m.G0
	i = ae - 48
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A == z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	v = z
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	m.G0 = i + 48
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al == 1 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if ad == an {
		goto k
	}
	g = b + 8
	F = 0
	ao = m.G0
	j = ao - 48
	m.G0 = j
	G = *(*int32)(unsafe.Add(a, _consts[126]))
	if G == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	w = F
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	m.G0 = j + 48
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av == 1 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(aw)+12))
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
	ax = Fn8717(m, l1)
	a = m.M
	if ax != 0 {
		goto n
	}
	h = b + 8
	L = 0
	ay = m.G0
	k = ay - 48
	m.G0 = k
	N = *(*int32)(unsafe.Add(a, _consts[126]))
	if N == L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	x = L
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	m.G0 = k + 48
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF == 1 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < T {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
r:
	u = Fn12723(m, 8)
	a = m.M
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	Y = V
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 80
	return
i:
	af = *(*int32)(unsafe.Add(a, _consts[126]))
	if af != 0 {
		goto e
	}
	B = Fn882(m, 16987679, 1)
	a = m.M
	if B == 0 {
		goto e
	}
	ag = 0
	C = *(*int32)(unsafe.Add(a, _consts[126]))
	if C != 0 {
		goto u
	}
	D = B
v:
	*(*int32)(unsafe.Add(a, _consts[126])) = D
e:
	ah = 0
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	if E == ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	v = 0
	goto b
u:
	D = C
	goto v
w:
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, _consts[127]))
	if aj == 2 {
		goto y
	}
	Fn8564(m, i+47)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	if ai == ak {
		goto z
	}
	Fn8565(m, i+8, n)
	a = m.M
A:
	o = i + 8
	aM = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aP
	v = 1
	goto b
z:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8566(m, i+8)
	a = m.M
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	Y = 0
	goto t
s:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	aL = m.G0
	e = aL - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 48
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ab)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ab)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	aK = m.G0
	d = aK - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aa)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aa)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Z)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Z)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
B:
	aI = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aI)
	goto f
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
C:
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aH)
	goto f
l:
	ap = *(*int32)(unsafe.Add(a, _consts[126]))
	if ap != 0 {
		goto g
	}
	H = Fn882(m, 16987679, 1)
	a = m.M
	if H == 0 {
		goto g
	}
	aq = 0
	I = *(*int32)(unsafe.Add(a, _consts[126]))
	if I != 0 {
		goto D
	}
	J = H
E:
	*(*int32)(unsafe.Add(a, _consts[126])) = J
g:
	ar = 0
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	if K == ar {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	w = 0
	goto c
D:
	J = I
	goto E
F:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	at = *(*int32)(unsafe.Add(a, _consts[127]))
	if at == 2 {
		goto H
	}
	Fn8564(m, j+47)
	a = m.M
H:
	au = *(*int32)(unsafe.Add(a, _consts[128]))
	if as == au {
		goto I
	}
	Fn8565(m, j+8, p)
	a = m.M
J:
	q = j + 8
	aQ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
	w = 1
	goto c
I:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8566(m, j+8)
	a = m.M
	goto J
o:
	az = *(*int32)(unsafe.Add(a, _consts[126]))
	if az != 0 {
		goto h
	}
	O = Fn882(m, 16987679, 1)
	a = m.M
	if O == 0 {
		goto h
	}
	aA = 0
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	if P != 0 {
		goto K
	}
	Q = O
L:
	*(*int32)(unsafe.Add(a, _consts[126])) = Q
h:
	aB = 0
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	if R == aB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	x = 0
	goto d
K:
	Q = P
	goto L
M:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = *(*int32)(unsafe.Add(a, _consts[127]))
	if aD == 2 {
		goto O
	}
	Fn8564(m, k+47)
	a = m.M
O:
	aE = *(*int32)(unsafe.Add(a, _consts[128]))
	if aC == aE {
		goto P
	}
	Fn8565(m, k+8, s)
	a = m.M
Q:
	t = k + 8
	aU = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aX
	x = 1
	goto d
P:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8566(m, k+8)
	a = m.M
	goto Q
}
func Fn8815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, y, X, Y, j, z, A, B, Z, aa, ab, C, k, a2, l, a3 int32
	var a4, a5, ac, D, ad, ae, af, ag, E, a6, ah, ai, aj, ak, F, a7 int32
	var al, a8, am, a9, n, f, G, g, an, h, H, ao, ap, c, aq, ar int32
	var o, p, q, r, as, at, au, av, aw, I, ax, ay, J, az, aA, aB int32
	var aC, aD, s, aE, aF, aG, aH, aI, K, t, ba, u, bb, bc, bd, L int32
	var N, aJ, aK, aL, aM, O, be, aN, aO, P, Q, b, R, aP, v, aQ int32
	var aR, aS, aT, aU, d, e, aV, S, aW, w, aX, T, U, V, aY, aZ int32
	var bf, bg, bh, bi, W, a0, bj, bk, a1, bl, bm, bn, bo, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&402653184 == 0 {
		a1 = l2
		goto d
	}
	if i&268435456 == 0 {
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if y != 0 {
		goto i
	}
	aS = 0
j:
	aT = aS
	aU = 0
k:
	d = aT
	e = y - aU
a:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(aV) <= uint32(e) {
		a1 = d
		goto d
	}
	S = aV - e
	aW = 0
	switch int32(uint32(i)>>29) & 3 {
	default:
		w = aW
	case 1:
		goto l
	case 2:
		goto m
	}
e:
	aX = i & 2097151
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = aW
n:
	aY = 65535
	if uint32(w&aY) <= uint32(V&aY) {
		goto o
	}
	aZ = 1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, U, aX)
	a = m.M
	if bg != 0 {
		x = aZ
		goto b
	}
	V = V + aZ
	goto n
b:
	return x
d:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, l1, a1)
	a = m.M
	x = bo
	goto b
i:
	P = 0
	Q = y
	b = l1
p:
	if b == l1+l2 {
		aT = P
		aU = Q
		goto k
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if R <= -1 {
		goto q
	}
	v = b + 1
f:
	aQ = v - b + P
	aR = Q + -1
	if aR != 0 {
		P = aQ
		Q = aR
		b = v
		goto p
	}
	aS = aQ
	goto j
h:
	if uint32(l2) < 16 {
		goto r
	}
	X = 0
	Y = 3
	j = (l1 + Y) & -4
	z = l1 - j
	A = l2 + z
	B = A & Y
	if l1 == j {
		ak = X
		goto s
	}
	Z = 0
	if 4294967292 < uint32(z) {
		ad = Z
		ae = Z
		goto t
	}
	aa = 0
	ab = aa
	C = aa
u:
	k = l1 + C
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = -65
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	ac = ab + base.B2i32(l < a2) + base.B2i32(l < a3) + base.B2i32(l < a4) + base.B2i32(l < a5)
	D = C + 4
	if D != 0 {
		ab = ac
		C = D
		goto u
	}
	ad = ac
	ae = D
t:
	af = ad
	ag = z
	E = l1 + ae
v:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ah = af + base.B2i32(-65 < a6)
	ai = 1
	aj = ag + ai
	if aj != 0 {
		af = ah
		ag = aj
		E = E + ai
		goto v
	}
	ak = ah
s:
	if B == 0 {
		n = X
		goto c
	}
	F = j + A&2147483644
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	al = base.B2i32(-65 < a7)
	if B == 1 {
		n = al
		goto c
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	am = al + base.B2i32(-65 < a8)
	if B == 2 {
		n = am
		goto c
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	n = am + base.B2i32(-65 < a9)
c:
	f = j
	G = n + ak
	g = int32(uint32(A) >> 2)
w:
	if g == 0 {
		aE = G
		goto x
	}
	an = 192
	if uint32(g) < uint32(an) {
		goto y
	}
	h = an
z:
	H = h & 3
	ao = h << 2
	ap = ao & 1008
	if ap != 0 {
		goto A
	}
	I = 0
B:
	ax = 16711935
	ay = int32(uint32((int32(uint32(I)>>8)&ax+I&ax)*65537)>>16) + G
	if H == 0 {
		f = f + ao
		G = ay
		g = g - h
		goto w
	}
	J = f + h&252<<2
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = (int32(uint32(az^-1)>>7) | int32(uint32(az)>>6)) & 16843009
	if H == 1 {
		s = aA
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aC = (int32(uint32(aB^-1)>>7)|int32(uint32(aB)>>6))&16843009 + aA
	if H == 2 {
		s = aC
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	s = (int32(uint32(aD^-1)>>7)|int32(uint32(aD)>>6))&16843009 + aC
g:
	aE = int32(uint32((int32(uint32(s)>>8)&459007+s&16711935)*65537)>>16) + ay
x:
	d = l2
	e = aE
	goto a
r:
	if l2 != 0 {
		goto C
	}
	d = l2
	e = 0
	goto a
y:
	h = g
	goto z
A:
	c = f
	aq = 0
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = -1
	p = 7
	q = 6
	r = 16843009
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	at = *(*int32)(unsafe.Add(a, uint32(c+4)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = (int32(uint32(ar^o)>>(uint(p)%32))|int32(uint32(ar)>>(uint(q)%32)))&r + ((int32(uint32(as^o)>>(uint(p)%32))|int32(uint32(as)>>(uint(q)%32)))&r + ((int32(uint32(at^o)>>(uint(p)%32))|int32(uint32(at)>>(uint(q)%32)))&r + ((int32(uint32(au^o)>>(uint(p)%32))|int32(uint32(au)>>(uint(q)%32)))&r + aq)))
	aw = c + 16
	if aw != f+ap {
		c = aw
		aq = av
		goto D
	}
	I = av
	goto B
C:
	aF = l2 & 3
	aG = 0
	if uint32(l2) < 4 {
		aJ = aG
		aK = aG
		goto E
	}
	aH = 0
	aI = aH
	K = aH
F:
	t = l1 + K
	ba = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = -65
	bb = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	L = aI + base.B2i32(u < ba) + base.B2i32(u < bb) + base.B2i32(u < bc) + base.B2i32(u < bd)
	N = K + 4
	if l2&12 != N {
		aI = L
		K = N
		goto F
	}
	if aF == 0 {
		d = l2
		e = L
		goto a
	}
	aJ = L
	aK = N
E:
	aL = aJ
	aM = aF
	O = l1 + aK
G:
	be = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aN = aL + base.B2i32(-65 < be)
	aO = aM + -1
	if aO != 0 {
		aL = aN
		aM = aO
		O = O + 1
		goto G
	}
	d = l2
	e = aN
	goto a
q:
	if !(4294967264 <= uint32(R)) {
		v = b + 2
		goto f
	}
	if 4294967279 < uint32(R) {
		goto H
	}
	aP = 3
I:
	v = b + aP
	goto f
H:
	aP = 4
	goto I
m:
	w = int32(uint32(S&65534) >> 1)
	goto e
l:
	w = S
	goto e
o:
	bh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, U, l1, d)
	a = m.M
	if bi != 0 {
		x = 1
		goto b
	}
	W = 0
J:
	if !(uint32(W&65535) < uint32((S-w)&65535)) {
		return 0
	}
	a0 = 1
	bj = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, U, aX)
	a = m.M
	if bk != 0 {
		x = a0
		goto b
	}
	W = W + a0
	goto J
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var D, b, E, F, G, H, e, f, I, o, J, K, L, N, O, P int32
	var Q, R, c, S, i, p, q, T, d, j, r, s, U, t, u, k int32
	var l, V, W, X, Y, Z, n, aa, ab, ac, ad, ae, g, h, v, w int32
	var x, y, z, A, B, C int32
	var af, ag, ah, ai, aj int64
	D = m.G0
	b = D - 80
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8921(m, b+8, E, F, l2, l4)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 1 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
j:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I&base.B2i32(o == 20198636) != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = e
	L = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = f
	N = *(*int32)(unsafe.Add(a, uint32(l6)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9084(m, b+8, l7, O, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != -1 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if R == 1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(S-i) {
		n = i
		goto g
	}
	p = 2
	q = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	j = p + i
	if uint32(p) <= uint32(j) {
		goto k
	}
	r = 0
	Fn8633(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if f == 0 {
		goto c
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
	Fn2144(m, f)
	a = m.M
c:
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = K
	h = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = L
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ae)
	goto h
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 2
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 8250
	*(*uint16)(unsafe.Add(a, uint32(aa+n))) = uint16(ab)
	Fn8997(m, b+8, N+8, l3, c, l4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == -1 {
		goto l
	}
	goto f
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = Z
	goto g
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 8
	u = s << 1
	if uint32(j) < uint32(u) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(t) {
		goto p
	}
	l = k
q:
	Fn8635(m, d+4, s, U, l, q, q)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = u
	goto o
p:
	l = t
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	m.G0 = d + 16
	goto m
}
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var D, b, E, F, G, H, e, f, I, o, J, K, L, N, O, P int32
	var Q, R, c, S, i, p, q, T, d, j, r, s, U, t, u, k int32
	var l, V, W, X, Y, Z, n, aa, ab, ac, ad, ae, g, h, v, w int32
	var x, y, z, A, B, C int32
	var af, ag, ah, ai, aj int64
	D = m.G0
	b = D - 80
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8921(m, b+8, E, F, l2, l4)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 1 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
j:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I&base.B2i32(o == 20198636) != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = e
	L = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = f
	N = *(*int32)(unsafe.Add(a, uint32(l6)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9112(m, b+8, l7, O, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != -1 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if R == 1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(S-i) {
		n = i
		goto g
	}
	p = 2
	q = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	j = p + i
	if uint32(p) <= uint32(j) {
		goto k
	}
	r = 0
	Fn8633(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if f == 0 {
		goto c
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
	Fn2144(m, f)
	a = m.M
c:
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = K
	h = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = L
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ae)
	goto h
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 2
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 8250
	*(*uint16)(unsafe.Add(a, uint32(aa+n))) = uint16(ab)
	Fn8998(m, b+8, N+8, l3, c, l4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == -1 {
		goto l
	}
	goto f
m:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = Z
	goto g
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 8
	u = s << 1
	if uint32(j) < uint32(u) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(t) {
		goto p
	}
	l = k
q:
	Fn8635(m, d+4, s, U, l, q, q)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = u
	goto o
p:
	l = t
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	m.G0 = d + 16
	goto m
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, D, E, b, F, G, l, H, I, d, n, o, J, K, L, N int32
	var p, O, P, Q, R, e, S, q, c, r, T, U, V, W, X, Y int32
	var Z, s, aa, k, h, ab, ac, ad, ae, af, t, ag, u, v, f, w int32
	var ah, g, i, j, ai, x, y, z, aj, A, B int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	_ = D
	C = l2
	D = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	ak = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ak
	F = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 95
	if F == 2 {
		p = 20504996
		goto e
	}
	G = 20504992
	l = b + 80
	H = 0
	I = m.G0
	d = I - 32
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = H
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	al = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	K = *(*int32)(unsafe.Add(a, _consts[130]))
	if K != 2 {
		goto f
	}
	Fn4273(m, o)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = n
	N = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if N == L {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 32
	p = 20504996
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn9339(m, b, O, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != 1 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
a:
	m.G0 = b + 96
	return
f:
	Fn8670(m, G, d+8)
	a = m.M
	goto d
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		S = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(C)
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c = Fn3114(m, e, b)
	a = m.M
	if c == q {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	switch r + -4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 7:
		goto k
	case 12:
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4730))<<32 | base.I64_extend_i32_u(b+80)
	f = l0 + 8
	w = 16780212
	ah = m.G0
	g = ah - 16
	m.G0 = g
	if b&1 == 0 {
		goto m
	}
	i = Fn12722(m, 8)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32(b) >> 1)
	x = 19578008
	y = i
o:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	m.G0 = g + 16
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
p:
	Fn2144(m, e)
	a = m.M
	goto a
h:
	s = b + 48
	aa = m.G0
	k = aa - 16
	m.G0 = k
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[127]))
	if ac == 2 {
		goto r
	}
	Fn8564(m, k+15)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, _consts[128]))
	if ab == ad {
		goto s
	}
	Fn8565(m, s, h)
	a = m.M
t:
	m.G0 = k + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	av = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	t = b + 52
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	aw = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aw
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	goto p
l:
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int64)(unsafe.Add(a, uint32(c+8)))
	if as^7813311241521165162|(at^7308901764268520293) != 0 {
		goto b
	}
	Z = 768
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Z)
	goto c
i:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 1852797802 {
		goto b
	}
	Y = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Y)
	goto c
k:
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	ar = *(*int64)(unsafe.Add(a, uint32(c+3)))
	if aq^7939128657584090741|(ar^7308901764268520293) != 0 {
		goto b
	}
	W = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(W)
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if T^1635216481|(U^29561) != 0 {
		goto b
	}
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(V)
	goto c
s:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8566(m, s)
	a = m.M
	goto t
u:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8591(m, g+4, w, b)
	a = m.M
	j = Fn12722(m, 12)
	a = m.M
	if j == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	ax = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(j))) = ax
	x = 19578024
	y = j
	goto o
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, b, z, A, j, B, C, d, k, l, D, E, F, G, n int32
	var H, I, J, c, K, o, p, L, N, O, P, h, Q, R, S, q int32
	var r, T, i, s, t, e, U, V, W, u, v, g, w, X, Y, f int32
	var Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	_, _ = x, R
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	aa = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aa
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if z == 2 {
		n = 20511852
		goto f
	}
	A = 20511848
	j = b + 48
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = B
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	E = *(*int32)(unsafe.Add(a, _consts[132]))
	if E != 2 {
		goto g
	}
	Fn4273(m, l)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = k
	G = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if G == F {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	n = 20511852
f:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9338(m, b+8, H, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 1 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
g:
	Fn8670(m, A, d+8)
	a = m.M
	goto c
i:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn9226(m, b+8, b+48, l2, l3)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K == 0 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn9480(m, b+8, l1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = am
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + -1
	if v != u {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn8868(m, g+8)
	a = m.M
	if g == -1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w + -1
	if w != 1 {
		goto d
	}
	Fn12725(m, g)
	a = m.M
d:
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		e = i
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		e = i
		goto b
	}
	Fn2144(m, c)
	a = m.M
	e = i
	goto b
j:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if L == 3 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	switch N {
	default:
	case 2:
		goto n
	case 3:
		goto e
	}
	O = 0
	P = 2
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(P)
	h = Fn12722(m, 112)
	a = m.M
	if h == O {
		goto o
	}
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	R = 0
	S = 3
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(S)
	*(*int32)(unsafe.Add(a, _consts[134])) = h
e:
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r <= -1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, _consts[134]))
	e = T
	goto b
n:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	Z = 22
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn9634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, e, c, G, n, f, H, I, o, p, g, q, r, k int32
	var s, J, t, K, L, d, l, u, N, v, w, O, P, x, y, h int32
	var z, A, i, Q, R, S, B, T, U, V, W, j, C, D, X, Y int32
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F == 20150792 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[135]))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = e + 1
	if e == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = e
	if e != 0 {
		goto c
	}
	Fn2144(m, 20150792)
	a = m.M
c:
	c = b + 8
	G = m.G0
	n = 16
	f = G - n
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if I&n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = o + 1
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
h:
	g = Fn12722(m, 8)
	a = m.M
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = r
j:
	m.G0 = f + 16
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if L == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto m
	}
	m.T0[u].(func(*base.Module, int32))(m, l)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N != 0 {
		Fn12726(m, l)
		a = m.M
	}
a:
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 76
	*(*int32)(unsafe.Add(a, uint32(h))) = 19760760
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19760836
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
b:
	m.G0 = b + 48
	return
o:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch Q + -3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
d:
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 76
	*(*int32)(unsafe.Add(a, uint32(j))) = 19760760
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19760016
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	goto b
l:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	if O < P {
		goto r
	}
	Fn8601(m, d)
	a = m.M
	goto a
e:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if l1 == 20150616 {
		goto s
	}
	w = 2
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	goto b
i:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	s = Fn3114(m, l1, f+12)
	a = m.M
	if s == k {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = k
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto j
u:
	Fn8616(m, b+16)
	a = m.M
	t = 1
	goto v
s:
	w = v
	goto t
r:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
w:
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(X)
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T != 1937335659 {
		goto x
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(U)
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	goto b
p:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if (R^27745|(S^108))&65535 != 0 {
		goto d
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto b
x:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == 1701736302 {
		goto w
	}
	goto d
	goto d
}
func Fn9785(m *base.Module, l0 int32) {
	a := m.M
	var at, b, j, H, k, I, l, n, J, o, K, L, p, N, O, q int32
	var c, au, P, Q, R, S, av, aw, ax, r, T, s, t, U, u, V int32
	var v, W, X, w, Y, d, ay, az, Z, aa, ab, ac, aA, x, ad, y int32
	var z, A, ae, af, B, ag, ah, C, ai, D, e, aB, aC, aj, ak, aD int32
	var aE, al, am, aF, f int32
	var aG, E, aH, an, ao, g, aI, F, aJ, ap, aq, h, aK, G, aL, ar int64
	var as, i int64
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch at {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int64)(unsafe.Add(a, uint32(k)))
	I = H
	l = k
	n = k + 8
	E = (aG ^ -1) & -9187201950435737472
j:
	if E != 0 {
		p = l
		N = n
		g = E
		goto k
	}
	J = l
	o = n
l:
	K = o + 8
	L = J + -1088
	aH = *(*int64)(unsafe.Add(a, uint32(o)))
	an = -9187201950435737472
	ao = aH & an
	if ao == an {
		J = L
		o = K
		goto l
	}
	p = L
	N = K
	g = ao ^ -9187201950435737472
k:
	O = 0
	q = p + (O-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*136
	c = *(*int32)(unsafe.Add(a, uint32(q+-136)))
	au = *(*int32)(unsafe.Add(a, _consts[117]))
	if O < au {
		goto m
	}
	Fn8601(m, c)
	a = m.M
b:
	Fn9798(m, q+-120)
	a = m.M
	Fn9799(m, q+-72)
	a = m.M
	R = I + -1
	if R != 0 {
		I = R
		l = p
		n = N
		E = (g + -1) & g
		goto j
	}
i:
	S = j * 136
	if S+j == -145 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12725(m, av-S+-136)
	a = m.M
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw == 0 {
		f = b
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12726(m, ax)
	a = m.M
	f = b
c:
	Fn12726(m, f)
	a = m.M
a:
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ad == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(y)))
	z = y
	A = y + 8
	G = (aK ^ -1) & -9187201950435737472
	ae = ad
o:
	if G != 0 {
		C = z
		ai = A
		i = G
		goto p
	}
	af = z
	B = A
q:
	ag = B + 8
	ah = af + -256
	aL = *(*int64)(unsafe.Add(a, uint32(B)))
	ar = -9187201950435737472
	as = aL & ar
	if as == ar {
		af = ah
		B = ag
		goto q
	}
	C = ah
	ai = ag
	i = as ^ -9187201950435737472
p:
	D = C - base.I32_wrap_i64(base.I64_ctz(i))<<2&480
	e = *(*int32)(unsafe.Add(a, uint32(D+-32)))
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[117]))
	if aB < aC {
		goto r
	}
	Fn8601(m, e)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if !(uint32(aD) < 2) {
		aE = *(*int32)(unsafe.Add(a, uint32(D+-12)))
		Fn12726(m, aE)
		a = m.M
	}
	al = ae + -1
	if al != 0 {
		z = C
		A = ai
		G = (i + -1) & i
		ae = al
		goto o
	}
n:
	am = x << 5
	if am+x == -41 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = aF - am + -32
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T == 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(s)))
	t = s
	U = T
	u = s + 8
	F = (aI ^ -1) & -9187201950435737472
t:
	if F != 0 {
		w = t
		Y = u
		h = F
		goto u
	}
	V = t
	v = u
v:
	W = v + 8
	X = V + -128
	aJ = *(*int64)(unsafe.Add(a, uint32(v)))
	ap = -9187201950435737472
	aq = aJ & ap
	if aq == ap {
		V = X
		v = W
		goto v
	}
	w = X
	Y = W
	h = aq ^ -9187201950435737472
u:
	d = *(*int32)(unsafe.Add(a, uint32(w-base.I32_wrap_i64(base.I64_ctz(h))<<1&240+-16)))
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[117]))
	if ay < az {
		goto w
	}
	Fn8601(m, d)
	a = m.M
e:
	ab = U + -1
	if ab != 0 {
		t = w
		U = ab
		u = Y
		F = (h + -1) & h
		goto t
	}
s:
	ac = r << 4
	if ac+r == -25 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = aA - ac + -16
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
w:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
}
func Fn9916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, j, d, k, e, t, u, h, v, f, l, w, x, y int32
	var z, A, i, g, n, o, B, C, D, E, F, p, q, G, H, I int32
	var J, K, c int32
	var L int64
	r = m.G0
	b = r - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == -1 {
		goto b
	}
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if t != 0 {
		c = j
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto c
	}
	h = 1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19614072
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19616260
	f = 19616244
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 28
	l = 6
	w = Fn9323(m, l1, 19616328, 19, 19616280, l, b+44, l)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = x
	q = z
d:
	G = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 96
	return c
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 20102543, 4)
	a = m.M
	c = K
	goto a
c:
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if A != 0 {
		c = j
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19614072
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19616260
	g = 19616244
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 20
	n = 92
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + n
	o = 6
	B = Fn9323(m, b+28, 19616328, 19, 19616280, o, b+44, o)
	a = m.M
	if B != 0 {
		c = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
	a = m.M
	if F != 0 {
		c = i
		goto a
	}
	p = d
	q = e
	goto d
}
func Fn9960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, o, f, p, i, x, j, g, y, k, q, z, A, B int32
	var r, l, C, s, D, E, F, G, H, I, t, J, K, L, N, O int32
	var P, Q, R, S, T, U, c int32
	var V, n int64
	var d, u, e, v float64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	if V != 1 {
		goto e
	}
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 20102547, 4)
	a = m.M
	if x != 0 {
		c = o
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j&8388608 != 0 {
		goto f
	}
	g = 1
	y = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, g)
	a = m.M
	if y != 0 {
		c = g
		goto a
	}
	k = j & 2097152
	d = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if j&268435456 != 0 {
		goto g
	}
	u = base.F64_abs(d)
	if base.F64_ge(u, float64(1e+16)) != 0 {
		goto h
	}
	if base.F64_ne(d, float64(0))&base.F64_lt(u, float64(0.0001)) == 0 {
		goto i
	}
h:
	q = 0
	z = Fn9899(m, l1, d, base.B2i32(k != q))
	a = m.M
	if z == q {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	c = 1
	goto a
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19775928, 1)
	a = m.M
	c = U
	goto a
g:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	Q = Fn9390(m, l1, d, base.B2i32(k != 0), P)
	a = m.M
	if Q != 0 {
		c = g
		goto a
	}
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 20102543, 4)
	a = m.M
	c = O
	goto a
i:
	t = 1
	J = Fn9185(m, l1, d, base.B2i32(k != 0), t)
	a = m.M
	if J != 0 {
		c = t
		goto a
	}
	goto b
f:
	A = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if A != 0 {
		c = o
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	r = base.I32_wrap_i64(n)
	l = r & 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	e = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if r&268435456 != 0 {
		goto j
	}
	v = base.F64_abs(e)
	if base.F64_ge(v, float64(1e+16)) != 0 {
		goto k
	}
	if base.F64_ne(e, float64(0))&base.F64_lt(v, float64(0.0001)) == 0 {
		goto l
	}
k:
	C = Fn9899(m, b+16, e, base.B2i32(l != 0))
	a = m.M
	if C != 0 {
		goto c
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19630309, 2)
	a = m.M
	if I == 0 {
		goto b
	}
	c = 1
	goto a
j:
	E = Fn9390(m, b+16, e, base.B2i32(l != 0), base.I32_wrap_i64(int64(uint64(n)>>48)))
	a = m.M
	if E != 0 {
		goto c
	}
	goto d
l:
	s = 0
	D = Fn9185(m, b+16, e, base.B2i32(l != s), 1)
	a = m.M
	if D == s {
		goto d
	}
	goto c
	goto c
}
func Fn10199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, t, e, W, u, X, Y, d, v, w, Z, x, aa, y int32
	var ab, z, ac, A, ad, ae, B, C, g, p, D, E, h, F, af, q int32
	var G, ag, ah, ai, aj, H, ak, al, f, I, J, am, an, ao, ap, K int32
	var aq, r, ar, as, L, k, at, au, av, aw, i, N, O, ax, ay, az int32
	var aA, l, P, aB, Q, c, aC, j, n, R, o, s, S, T int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW int64
	_ = ah
	U = m.G0
	b = U - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19599420
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19582856
	V = *(*int32)(unsafe.Add(a, _consts[137]))
	t = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 127
	if V != 2 {
		goto g
	}
	B = 20539384
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		E = p
		goto i
	}
	D = p + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	E = D
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		q = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	q = af
j:
	if 1073741823 < q {
		goto c
	}
	G = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if h != ag {
		s = 0
		goto d
	}
	ah = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aJ
	ai = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 127
	if ai == 2 {
		K = 20507620
		goto k
	}
	aj = 20507616
	H = b + 24
	ak = 0
	al = m.G0
	f = al - 32
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ak
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	aK = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aK
	an = *(*int32)(unsafe.Add(a, _consts[140]))
	if an != 2 {
		goto l
	}
	Fn4273(m, J)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = I
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ap == ao {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 32
	K = 20507620
k:
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	r = Fn2167(m, C, aq)
	a = m.M
	if r != 0 {
		s = r
		goto d
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	L = as + 88
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	if k == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = *(*int32)(unsafe.Add(a, _consts[127]))
	if au == 2 {
		goto n
	}
	av = 0
	aw = m.G0
	i = aw - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = av
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 127
	ax = *(*int32)(unsafe.Add(a, _consts[127]))
	if ax != 2 {
		goto o
	}
	Fn4273(m, O)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = N
	az = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if az == ay {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = i + 16
n:
	aA = *(*int32)(unsafe.Add(a, _consts[128]))
	if at == aA {
		goto p
	}
	l = b + 88
	P = 0
	aB = m.G0
	Q = 48
	c = aB - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aC)
	Fn11411(m, c+36, c+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aO
	m.G0 = c + Q
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	o = b + 88
	aP = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn8816(m, b+24)
	a = m.M
	s = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	m.G0 = b + 128
	return
p:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	e = b + 24
	W = 20539380
	u = b + 68
	X = 0
	Y = m.G0
	d = Y - 64
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = X
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	Z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	x = 20539384
	aa = *(*int32)(unsafe.Add(a, _consts[137]))
	if aa != 2 {
		goto s
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	Fn4273(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[117])) = v
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ab == y {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 64
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = ae
	goto h
s:
	Fn8982(m, d+24, W, d)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aE == 1 {
		aF = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	ac = *(*int32)(unsafe.Add(a, _consts[138]))
	if ac != 0 {
		goto t
	}
	A = z
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	goto b
t:
	A = x
	goto u
l:
	Fn8670(m, aj, f+8)
	a = m.M
	goto e
m:
	j = b + 88
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, i+4)
	a = m.M
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(R)
	goto q
}
func Fn10298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, o, s, O, P, Q, R, t, f, S, T, u, U, V, d int32
	var W, X, v, w, h, Y, Z, x, y, i, aa, ab, z, A, j, ac int32
	var ad, B, C, k, ae, af, D, E, ag, p, F, ah, ai, c, G, aj int32
	var l, n, H, I, ak, al, J, q, am, r, K, an, g, ao, e int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, L int64
	N = m.G0
	b = N - 288
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
	if s < 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn10418(m, b+8, 19579860, 17, o, l3, O, P)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if Q == 3 {
		u = 20514816
		goto h
	}
	R = m.G0
	t = 16
	f = R - t
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 19605888
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Fn8573(m, b+240, 20514776, 4897, 19579860, 17, f+4)
	a = m.M
	m.G0 = f + t
	S = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if S != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+244))
	u = T
h:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn8599(m, b+240, 20217688, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if V == 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	d = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if W == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+156))
	Fn12725(m, X)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+164))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	if w != 1 {
		goto l
	}
	Fn9750(m, b+172)
	a = m.M
l:
	h = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if h == 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	if Y < Z {
		goto m
	}
	Fn8601(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if i == 0 {
		goto b
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	if aa < ab {
		goto n
	}
	Fn8601(m, i)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if j == 0 {
		goto c
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[117]))
	if ac < ad {
		goto o
	}
	Fn8601(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if k == 0 {
		goto d
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[117]))
	if ae < af {
		goto p
	}
	Fn8601(m, k)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto f
	}
	F = p << 3
	if F+p == -17 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, ah-F+-8)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aA
	ai = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
e:
	m.G0 = b + 288
	return
q:
	ao = m.G0
	e = ao - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(e))) = 19766285
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589496
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 287
	L = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(L)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(L)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19580716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = m.G0
	g = an - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(g))) = 19579860
	Fn11408(m, b+248)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16963262, g+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+244))
	G = 8
	base.MemoryCopy(m, c+G, b+G, int32(200))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	Fn10421(m, l0, l1, b+240, l2, l3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	l = aj
r:
	if l == -1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if n == l {
		goto s
	}
	H = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = H
	if n != l {
		l = n
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ak)
	aB = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aB
	al = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = al + -1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto e
	}
	q = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		r = q
		goto v
	}
	Fn2144(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	r = am
v:
	if 1073741823 < r {
		goto e
	}
	K = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
	goto d
s:
	H = l + 1
	goto t
}
func Fn10331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, g, D, h, E, F, f, G, k, H, I, c, l, n, J int32
	var o, K, p, L, q, N, r, O, P, s, j, i, d, t, u, Q int32
	var v, R, e int32
	var S, T, U, V, W, X, Y, w, x, y, z, A, Z, aa, ab, ac int64
	var B int64
	_ = Q
	C = m.G0
	b = C - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D == 20190240 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < h {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = h + 1
	if h == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20190240)
	a = m.M
a:
	E = Fn8824(m, g)
	a = m.M
	if E != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19759534
	F = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if F != 2 {
		goto g
	}
	s = 20539704
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = i + 1
	if i == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if i != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	u = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	Q = 0
	w = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	x = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	y = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
	z = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	A = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 112
	return
i:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	v = 8
	R = m.G0
	e = R - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + v
	B = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(B)%64) | base.I64_extend_i32_u(e+v)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(B)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto d
g:
	f = b + 56
	G = 20539700
	k = b + 8
	H = 0
	I = m.G0
	c = I - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = H
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	o = 20539704
	K = *(*int32)(unsafe.Add(a, _consts[142]))
	if K != 2 {
		goto l
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	Fn4273(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[117])) = l
	L = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if L == p {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = c + 64
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = P
	goto h
l:
	Fn9145(m, c+24, G, c)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if T == 1 {
		U = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = U
		V = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = V
		W = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
		X = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
		*(*int32)(unsafe.Add(a, uint32(f))) = 1
		goto c
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	N = *(*int32)(unsafe.Add(a, _consts[148]))
	if N != 0 {
		goto m
	}
	r = q
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	goto c
m:
	r = o
	goto n
}
func Fn10333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, D, E, o, h, e, f, s, t, W, X, Y, i, Z, aa int32
	var d, k, F, G, u, ab, H, l, ac, ad, ae, p, I, J, q, af int32
	var ag, v, n, w, K, L, N, O, x, ah, P, ai, aj, ak, j, r int32
	var y, al, c, am, an, Q, ao, g, R, S, ap, aq, T, z, A, B int32
	var C int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, U, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0 int64
	V = m.G0
	b = V - 224
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if D == E {
		goto b
	}
	o = 4
	h = b + 40
	e = b + 32 | o
	f = D
k:
	s = f + 24
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch W {
	default:
	case 1:
		goto l
	case 2:
		goto m
	}
	i = b + 104
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = m.G0
	d = aa - 64
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
n:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	u = Fn1799(m, Z, k, d+12)
	a = m.M
	if u < G {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 0 {
		goto p
	}
	H = 0
q:
	p = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	if -1 < u {
		goto r
	}
	q = d + 24
	az = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aC
	x = 1
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	m.G0 = d + 64
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah != 0 {
		goto s
	}
	P = b + 104 | o
t:
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	A = ai
u:
	if A == 0 {
		goto f
	}
	B = A
	C = -1
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(f)
v:
	m.G0 = b + 224
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2
	goto v
f:
	if s != E {
		f = s
		goto k
	}
	goto b
w:
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	if z != -2 {
		B = T
		C = z
		goto g
	}
	goto f
m:
	j = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto x
	}
	y = 0
y:
	al = m.G0
	c = al - 96
	m.G0 = c
	if y == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn8989(m, c+8, f, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
h:
	m.G0 = c + 96
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != -1 {
		goto w
	}
	A = T
	goto u
i:
	U = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	aL = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	aN = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = ak
	C = 1
	goto g
s:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK
	aj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	goto i
l:
	Fn10334(m, b+144, f, t)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if X == 0 {
		P = b + 144 | o
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ay
	Y = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	goto i
o:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, _consts[127]))
	if ad == 2 {
		goto B
	}
	Fn8564(m, d+63)
	a = m.M
B:
	ae = *(*int32)(unsafe.Add(a, _consts[128]))
	if ac == ae {
		goto C
	}
	Fn8565(m, d+24, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	p = l
	goto c
p:
	H = ab
	goto q
C:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn8566(m, d+24)
	a = m.M
	p = l
	goto c
r:
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = ag
	n = p
	w = af << 4
E:
	if w == 0 {
		goto F
	}
	K = Fn8993(m, v, n)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	if K != 0 {
		v = v + 16
		n = K
		w = w + -16
		goto E
	}
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	x = O
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	x = 0
	goto e
x:
	y = l1 + o
	goto y
a:
	Fn8987(m, c+8, f, r)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao == 0 {
		goto G
	}
	aO = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aR
	Fn10400(m, c+84, c+48)
	a = m.M
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483637
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	S = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	aS = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = aS
	ap = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967296
	goto h
z:
	Fn8988(m, c+8)
	a = m.M
	goto a
H:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	goto h
}
func Fn10372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, d, W, X, Y, Z, aa, ab, ac, g, ad, ae, C, s, af, ag int32
	var ah, ai, i, D, E, aj, ak, al, am, t, F, an, G, e, ao, h int32
	var ap, aq, H, u, ar, as, at, au, j, I, J, av, aw, ax, ay, v int32
	var K, az, L, f, aA, aB, aC, k, l, w, N, x, aD, n, A, O int32
	var aE, q, aF, P, Q, o, y, R, z, aG, p, B, S, aH, r, aI int32
	var T, U, b, c int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ int64
	V = m.G0
	d = V - 96
	m.G0 = d
	switch l1 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	k = aC
b:
	b = 1
	c = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = d + 96
	return
l:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = 0
	aG = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aG == z {
		b = z
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+80))
	B = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if B == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S == 0 {
		goto o
	}
	m.T0[S].(func(*base.Module, int32))(m, B)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aH == 0 {
		b = z
		c = h
		goto a
	}
	Fn12726(m, B)
	a = m.M
	b = z
	c = h
	goto a
p:
	o = d + 56
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = 0
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aD == x {
		b = x
		c = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+40))
	A = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if A == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O == 0 {
		goto s
	}
	m.T0[O].(func(*base.Module, int32))(m, A)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aE == 0 {
		b = x
		c = g
		goto a
	}
	Fn12726(m, A)
	a = m.M
	b = x
	c = g
	goto a
t:
	l = d + 16
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = Fn501(m, l2)
	a = m.M
	if -1 < h {
		k = h
		goto b
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aq + 88
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	if u == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	as = *(*int32)(unsafe.Add(a, _consts[127]))
	if as == 2 {
		goto v
	}
	at = 0
	au = m.G0
	j = au - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = at
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d + 95
	av = *(*int32)(unsafe.Add(a, _consts[127]))
	if av != 2 {
		goto w
	}
	Fn4273(m, J)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = I
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ax == aw {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = j + 16
v:
	ay = *(*int32)(unsafe.Add(a, _consts[128]))
	if ar == ay {
		goto l
	}
	v = d + 56
	K = 0
	az = m.G0
	L = 48
	f = az - L
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(K)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aA)
	Fn11411(m, f+36, f+47)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = aQ
	m.G0 = f + L
	goto c
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = Fn501(m, ac)
	a = m.M
	if -1 < g {
		k = g
		goto b
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ae + 88
	s = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	if s == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[127]))
	if ag == 2 {
		goto x
	}
	ah = 0
	ai = m.G0
	i = ai - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ah
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d + 95
	aj = *(*int32)(unsafe.Add(a, _consts[127]))
	if aj != 2 {
		goto y
	}
	Fn4273(m, E)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = D
	al = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if al == ak {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = i + 16
x:
	am = *(*int32)(unsafe.Add(a, _consts[128]))
	if af == am {
		goto m
	}
	t = d + 16
	F = 0
	an = m.G0
	G = 48
	e = an - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(F)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ao)
	Fn11411(m, e+36, e+47)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aM
	m.G0 = e + G
	goto d
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	k = ab
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	k = Z
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	k = X
	goto b
y:
	Fn11406(m, i+4)
	a = m.M
	goto f
w:
	Fn11406(m, j+4)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(N)
	goto d
r:
	q = 0
	aF = *(*int32)(unsafe.Add(a, _consts[117]))
	if !(q < aF) {
		Fn8601(m, n)
		a = m.M
		b = q
		c = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		b = q
		c = g
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		b = q
		c = g
		goto a
	}
	Fn2144(m, n)
	a = m.M
	b = q
	c = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	goto c
n:
	r = 0
	aI = *(*int32)(unsafe.Add(a, _consts[117]))
	if !(r < aI) {
		Fn8601(m, p)
		a = m.M
		b = r
		c = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		b = r
		c = h
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		b = r
		c = h
		goto a
	}
	Fn2144(m, p)
	a = m.M
	b = r
	c = h
	goto a
}
func Fn10378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, f, p, q, r, C, D, E, s, g, aj, h, ak, al, am int32
	var F, t, G, H, I, J, u, an, K, L, N, O, v, ao, P, ap int32
	var Q, aq, i, c, w, d, R, e, x, S, T, b, U, V, j, k int32
	var l, n, W, X, Y, Z, aa, y, ab, ac, z, ad, ae, af, ag, ah int32
	var o, ai int32
	A = 0
	B = 3
	f = (l0 + B) & -4
	p = l0 - f
	q = l1 + p
	r = q & B
	if l0 == f {
		O = A
		goto c
	}
	C = 0
	if 4294967292 < uint32(p) {
		G = C
		H = C
		goto d
	}
	D = 0
	E = D
	s = D
e:
	g = l0 + s
	aj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	h = -65
	ak = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	F = E + base.B2i32(h < aj) + base.B2i32(h < ak) + base.B2i32(h < al) + base.B2i32(h < am)
	t = s + 4
	if t != 0 {
		E = F
		s = t
		goto e
	}
	G = F
	H = t
d:
	I = G
	J = p
	u = l0 + H
f:
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	K = I + base.B2i32(-65 < an)
	L = 1
	N = J + L
	if N != 0 {
		I = K
		J = N
		u = u + L
		goto f
	}
	O = K
c:
	if r == 0 {
		i = A
		goto a
	}
	v = f + q&2147483644
	ao = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	P = base.B2i32(-65 < ao)
	if r == 1 {
		i = P
		goto a
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	Q = P + base.B2i32(-65 < ap)
	if r == 2 {
		i = Q
		goto a
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	i = Q + base.B2i32(-65 < aq)
a:
	c = f
	w = i + O
	d = int32(uint32(q) >> 2)
g:
	if d == 0 {
		ai = w
		goto h
	}
	R = 192
	if uint32(d) < uint32(R) {
		goto i
	}
	e = R
j:
	x = e & 3
	S = e << 2
	T = S & 1008
	if T != 0 {
		goto k
	}
	y = 0
l:
	ab = 16711935
	ac = int32(uint32((int32(uint32(y)>>8)&ab+y&ab)*65537)>>16) + w
	if x == 0 {
		c = c + S
		w = ac
		d = d - e
		goto g
	}
	z = c + e&252<<2
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = (int32(uint32(ad^-1)>>7) | int32(uint32(ad)>>6)) & 16843009
	if x == 1 {
		o = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ag = (int32(uint32(af^-1)>>7)|int32(uint32(af)>>6))&16843009 + ae
	if x == 2 {
		o = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = (int32(uint32(ah^-1)>>7)|int32(uint32(ah)>>6))&16843009 + ag
b:
	ai = int32(uint32((int32(uint32(o)>>8)&459007+o&16711935)*65537)>>16) + ac
h:
	return ai
i:
	e = d
	goto j
k:
	b = c
	U = 0
m:
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = -1
	k = 7
	l = 6
	n = 16843009
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = (int32(uint32(V^j)>>(uint(k)%32))|int32(uint32(V)>>(uint(l)%32)))&n + ((int32(uint32(W^j)>>(uint(k)%32))|int32(uint32(W)>>(uint(l)%32)))&n + ((int32(uint32(X^j)>>(uint(k)%32))|int32(uint32(X)>>(uint(l)%32)))&n + ((int32(uint32(Y^j)>>(uint(k)%32))|int32(uint32(Y)>>(uint(l)%32)))&n + U)))
	aa = b + 16
	if aa != c+T {
		b = aa
		U = Z
		goto m
	}
	y = Z
	goto l
}
func Fn10435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, c, f, g, x, d, h, i, y, e, j, k int32
	var z, l, n, o, p, q, A, r, s, t, u, v int64
	_, _ = x, y
	w = m.G0
	b = w - 48
	m.G0 = b
	if l1 == 2 {
		goto c
	}
	if l3&1 == 0 {
		goto d
	}
	if l1 != 1 {
		goto b
	}
	if l2 != l4 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 48
	return
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
i:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483728
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
d:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l5
	i = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	y = 0
	r = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	u = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	v = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
c:
	if l3 != 1 {
		goto b
	}
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = f + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	x = 0
	l = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	p = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn10450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, D, E, h, e, f, t, k, U, i, V, W, X, d, l int32
	var F, G, u, Y, H, n, Z, aa, ab, p, I, J, q, ac, ad, v int32
	var o, w, K, L, N, O, x, ae, af, ag, ah, ai, aj, j, r, ak int32
	var y, al, c, am, an, P, ao, g, Q, R, ap, aq, S, z, s, ar int32
	var as, at, au, av, aw, A, B, C, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5 int64
	T = m.G0
	b = T - 192
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if D == E {
		goto b
	}
	h = b + 44
	e = b + 32 | 4
	f = D
l:
	t = f + 24
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	switch U {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	i = b + 72
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.G0
	d = X - 64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
o:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	u = Fn1799(m, W, l, d+12)
	a = m.M
	if u < G {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 0 {
		goto q
	}
	H = 0
r:
	p = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	if -1 < u {
		goto s
	}
	q = d + 24
	ay = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aB
	x = 1
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	m.G0 = d + 64
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = af
f:
	if s == 0 {
		goto g
	}
	A = f
	B = s
	C = -1
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
u:
	m.G0 = b + 192
	return
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = av
	B = aw
	C = 1
	goto h
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(e))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aZ
	at = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto u
g:
	if t != E {
		f = t
		goto l
	}
	goto b
w:
	aP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	ar = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	if z == -2 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = S
	B = as
	C = z
	goto h
n:
	j = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ak != 0 {
		goto x
	}
	y = 0
y:
	al = m.G0
	c = al - 96
	m.G0 = c
	if y == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn8989(m, c+8, f, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
j:
	m.G0 = c + 96
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != -1 {
		goto w
	}
	s = S
	goto f
t:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(e))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aJ
	aj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	goto i
m:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn10334(m, b+112, f, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah != 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s = ai
	goto f
p:
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[127]))
	if aa == 2 {
		goto B
	}
	Fn8564(m, d+63)
	a = m.M
B:
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	if Z == ab {
		goto C
	}
	Fn8565(m, d+24, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
	p = n
	goto c
q:
	H = Y
	goto r
C:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn8566(m, d+24)
	a = m.M
	p = n
	goto c
s:
	if p == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = ad
	o = p
	w = ac << 4
E:
	if w == 0 {
		goto F
	}
	K = Fn8993(m, v, o)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	if K != 0 {
		v = v + 16
		o = K
		w = w + -16
		goto E
	}
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	x = O
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	x = 0
	goto e
x:
	y = k + 4
	goto y
a:
	Fn8987(m, c+8, f, r)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao == 0 {
		goto G
	}
	aK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aN
	Fn10400(m, c+84, c+48)
	a = m.M
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483637
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	R = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	aO = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = aO
	ap = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967296
	goto j
z:
	Fn8988(m, c+8)
	a = m.M
	goto a
H:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	goto j
}
func Fn10495(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, t, c, u, v, b, e, w, i, n, x, j, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, f, L, k, g, h, l, N int32
	var p, q, O, r, s, P, d, Q, R, S, T int32
	var U, V, W, X, Y, Z int64
	o = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 2 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	r = v
f:
	s = r & 255
	if uint32(s) < 2 {
		goto a
	}
	switch s + -2 {
	default:
	case 1:
		goto g
	}
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 20103324
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e != 0 {
		goto h
	}
	n = 1
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(x)
	j = 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if K == j {
		goto i
	}
	g = 0
	h = o
	l = o
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	Y = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = Z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	r = g
	goto f
j:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = Fn12723(m, e)
	a = m.M
	if i == 0 {
		goto k
	}
	if e == 0 {
		n = i
		goto c
	}
	base.MemoryCopy(m, i, w, e)
	n = i
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if f == 0 {
		g = j
		h = 0
		l = 1
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+84)))
	k = Fn12723(m, f)
	a = m.M
	if k == 0 {
		goto j
	}
	if f == 0 {
		g = j
		h = f
		l = k
		goto b
	}
	base.MemoryCopy(m, k, L, f)
	g = j
	h = f
	l = k
	goto b
a:
	m.G0 = c + 48
	return l0
g:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 4294967293 < uint32(S+-1) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn12726(m, T)
	a = m.M
	goto a
	goto a
}
func Fn10654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, k, L, N, O, P, g, l, t, Q, u, v, w, x, y int32
	var z, R, n, o, A, B, C, S, T, U, V, p, D, E, q, W int32
	var X, Y, Z, h, aa, ab, ac, ad, r, f, i, ae, af, F, j, G int32
	var H, ag, e, ah, ai, I, aj, ak, al, s, am, d, an, ao, c int32
	var ap, aq, ar, J int64
	_, _ = Q, aj
	K = m.G0
	b = K - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	if k <= -1 {
		goto f
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = k + 1
	N = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if N == L {
		goto g
	}
	O = 0
	P = m.G0
	g = P - 16
	m.G0 = g
	l = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if l == 1 {
		goto h
	}
	t = l
i:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(t)
	if l != 1 {
		goto b
	}
	Q = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(u)
	if u == v {
		goto j
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	if x == w {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[121]))
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = y
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(y)
	n = w
l:
	o = *(*int32)(unsafe.Add(a, uint32(z+n)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	C = n + 4
	if x<<2 != C {
		n = C
		goto l
	}
	if R == 0 {
		goto b
	}
	Fn12725(m, z)
	a = m.M
b:
	m.G0 = g + 16
g:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn8609(m, b+24, 19596784, l1, l2, b+8, 2)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ap != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = V
	f = T
	i = U
d:
	if r != 1 {
		goto n
	}
	if i != 0 {
		goto o
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	F = af + 88
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	if j == ae {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
a:
	I = 0
p:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ak + -1
	m.G0 = b + 112
	return I
q:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ao = m.G0
	c = ao - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	J = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(J)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(J)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	am = m.G0
	d = am - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759420
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G0
	s = al - 16
	m.G0 = s
	if k != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, s+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = O
	goto i
k:
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(S)
	goto b
j:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if p != 0 {
		goto u
	}
	D = -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = D
	if p != 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto e
	}
	if q == 20198636 {
		goto e
	}
	Fn9690(m, b+88, q)
	a = m.M
x:
	Fn10617(m, b+24, l0+8, b+20, b+88)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W != 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	I = X
	goto p
u:
	D = p
	goto v
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	r = ad
	f = ab
	i = ac
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 76
	Y = Fn8815(m, b+88, 19766309, 16)
	a = m.M
	if Y != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aa
	ar = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(h))) = ar
	r = 1
	f = 19765380
	i = h
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	goto x
o:
	ah = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn8567(m, i, ah, ai)
	a = m.M
	goto a
n:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, e, h, k, c, f, i, l, d, g, j int32
	var n, o, p, q, r, s, t, u, v, w int64
	_, _ = k, l
	if l1 == 2 {
		goto e
	}
	if l3&1 == 0 {
		goto f
	}
	if l1 != 1 {
		goto a
	}
	if l2 != l4 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
h:
	Fn8571(m, 1, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 1, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8571(m, 1, l6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto i
	}
	if l6 == 0 {
		j = 1
		goto b
	}
	g = Fn12723(m, l6)
	a = m.M
	if g == 0 {
		goto h
	}
	if l6 == 0 {
		j = g
		goto b
	}
	base.MemoryCopy(m, g, l5, l6)
	j = g
b:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 2147483728
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
f:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto k
	}
	if l6 == 0 {
		i = 1
		goto c
	}
	f = Fn12723(m, l6)
	a = m.M
	if f == 0 {
		goto j
	}
	if l6 == 0 {
		i = f
		goto c
	}
	base.MemoryCopy(m, f, l5, l6)
	i = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	l = 0
	s = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	t = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	v = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	w = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	return
e:
	if l3 != 1 {
		goto a
	}
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto m
	}
	if l6 == 0 {
		h = 1
		goto d
	}
	e = Fn12723(m, l6)
	a = m.M
	if e == 0 {
		goto l
	}
	if l6 == 0 {
		h = e
		goto d
	}
	base.MemoryCopy(m, e, l5, l6)
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	k = 0
	n = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	return
}
func Fn11068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, j, t, h, u, v, i, w, x, y, z, A, B, C int32
	var D, E, F, k, G, H, I, J, e, l, K, L, N, n, O, P int32
	var Q, R, S, T, U, c, o, V, W, p, q, r, d, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, f int32
	var ag, ah int64
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 8
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776179, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if u != 0 {
		c = 1
	} else {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if v&128 != 0 {
			J = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if J != 0 {
				c = 1
			} else {
				ag = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
				ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				l = b + 16
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
				K = Fn9216(m, l, 19776187, 3)
				a = m.M
				if K != 0 {
					c = e
				} else {
					L = Fn9216(m, b+16, 19776222, 2)
					a = m.M
					if L != 0 {
						c = e
					} else {
						N = *(*int32)(unsafe.Add(a, uint32(l0)))
						n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						O = *(*int32)(unsafe.Add(a, uint32(n)+8))
						P = *(*int32)(unsafe.Add(a, uint32(n)+12))
						Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, N+(O+-1)&-8+8, b+32)
						a = m.M
						if Q != 0 {
							c = e
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(b)+32))
							S = *(*int32)(unsafe.Add(a, uint32(b)+36))
							T = *(*int32)(unsafe.Add(a, uint32(S)+12))
							U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630309, 2)
							a = m.M
							c = U
						}
					}
				}
			}
		} else {
			i = 1
			w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if w != 0 {
				c = i
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776187, 3)
				a = m.M
				if A != 0 {
					c = i
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(l1)))
					C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					D = *(*int32)(unsafe.Add(a, uint32(C)+12))
					E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19776222, 2)
					a = m.M
					if E != 0 {
						c = i
					} else {
						F = *(*int32)(unsafe.Add(a, uint32(l0)))
						k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						G = *(*int32)(unsafe.Add(a, uint32(k)+8))
						H = *(*int32)(unsafe.Add(a, uint32(k)+12))
						I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F+(G+-1)&-8+8, l1)
						a = m.M
						c = I
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
	V = Fn8678(m, b+8, 19776190, 12, l0+j, 4637)
	a = m.M
	W = Fn8678(m, V, 19775348, 11, b+4, 4711)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	r = p | q
	if p != o {
		f = r
	} else {
		if q&1 != 0 {
			f = r
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(W)))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if X&128 != 0 {
				ac = *(*int32)(unsafe.Add(a, uint32(d)))
				ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
				ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
				af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
				a = m.M
				f = af
			} else {
				Y = *(*int32)(unsafe.Add(a, uint32(d)))
				Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
				aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
				ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630533, 2)
				a = m.M
				f = ab
			}
		}
	}
	m.G0 = b + 48
	return f & 1
}
func Fn11185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, e, O, P, Q, i, y, f, z, j, R, S, T, U, A int32
	var B, C, D, k, l, n, c, E, o, V, W, d, X, g, F, p int32
	var G, q, Y, Z, aa, r, H, h, I, s, t, u, J, ab, ac, ad int32
	var v, K, ae, af, w, x int32
	var L int64
	N = m.G0
	b = N - 16
	m.G0 = b
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn11186(m, O, P, l1)
	a = m.M
	x = Q
c:
	m.G0 = b + 16
	return x
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	j = base.I32_wrap_i64(L)
	if j&16777216 == 0 {
		k = e
		l = f
		n = j
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, z, f)
	a = m.M
	if U != 0 {
		goto a
	}
	A = j&-1612709888 | 536870960
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	B = 0
	C = e - f&65535
	if uint32(e) < uint32(C) {
		goto i
	}
	D = C
j:
	k = D
	l = B
	n = A
h:
	if i == 0 {
		q = l
		goto k
	}
	c = y
	E = i
	o = l
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch V {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	g = W
b:
	F = o + g
	if uint32(F) < uint32(o) {
		goto o
	}
	p = F
p:
	G = E + -1
	if G != 0 {
		c = c + 12
		E = G
		o = p
		goto l
	}
	q = p
k:
	if uint32(q) < uint32(k&65535) {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = Fn11186(m, Y, Z, b)
	a = m.M
	w = aa
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	x = w
	goto c
a:
	x = 1
	goto c
i:
	D = B
	goto j
r:
	g = int32(uint32((d+393206)&(d+524188)^(d+916504)&(d+514288))>>17) + 1
	goto b
n:
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = X
	goto b
m:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if d != 0 {
		goto r
	}
	g = 1
	goto b
o:
	p = -1
	goto p
q:
	r = k - q
	H = 0
	switch int32(uint32(n)>>29) & 3 {
	default:
		h = H
	case 1, 3:
		goto s
	case 2:
		goto t
	}
e:
	I = n & 2097151
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = H
u:
	J = 65535
	if uint32(h&J) <= uint32(u&J) {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	if ac == 0 {
		u = u + 1
		goto u
	}
	goto a
t:
	h = int32(uint32(r&65534) >> 1)
	goto e
s:
	h = r
	goto e
v:
	ad = Fn11186(m, t, s, b)
	a = m.M
	if ad != 0 {
		goto a
	}
	v = 0
w:
	if uint32(v&65535) < uint32((r-h)&65535) {
		goto x
	}
	w = 0
	goto d
f:
	w = K
	goto d
x:
	K = 1
	ae = *(*int32)(unsafe.Add(a, uint32(s)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	if af == 0 {
		v = v + K
		goto w
	}
	goto f
	goto f
}
func Fn11376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, r, s, t, x, y, z, j, A, B, C, D, E, F, G int32
	var h, H, I, J, K, k, u, L, ab, l, n, ac, N, ad, e, ae int32
	var af, O, g, d, o, v, P, Q, p, q, ag, f, ah int32
	var i, R, S, ai, T, U, aj, V, W, w, X, ak, Y, Z, aa int64
	if l2 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l2) < 65536 {
		goto e
	}
	if b == 0 {
		goto c
	}
	i = base.I64_extend_i32_u(l2)
	r = b << 2
	s = r + -4
	if s != 0 {
		goto f
	}
	J = c + r
	X = 0
g:
	K = J + -4
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	Y = X<<32 | ak
	Z = base.I64_div_u_s(Y, i)
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(Z)
	aa = Y - Z*i
h:
	k = base.I32_wrap_i64(aa)
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = b << 2
	ab = *(*int32)(unsafe.Add(a, uint32(c+L+-4)))
	if ab != 0 {
		g = u
		d = b
		o = k
		goto a
	}
	l = L
	n = b & 1073741823
j:
	if l != 0 {
		goto k
	}
	g = u
	d = 0
	o = k
a:
	if uint32(d) < uint32(int32(uint32(g)>>2)) {
		goto l
	}
	p = g
	q = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = 0
	g = af
	d = O
	o = O
	goto a
d:
	ad = m.G0
	e = ad - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19762028
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19762152
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = 0
	G = (int32(uint32(s)>>2) + 1) & 2147483646
	h = c + r + -8
m:
	H = h + 4
	S = 32
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	T = R<<(uint(S)%64) | ai
	U = base.I64_div_u_s(T, i)
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(U)
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	V = (T-U*i)<<(uint(S)%64) | aj
	W = base.I64_div_u_s(V, i)
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(W)
	w = V - W*i
	I = G + -2
	if I != 0 {
		R = w
		G = I
		h = h + -8
		goto m
	}
	if s&4 != 0 {
		aa = w
		goto h
	}
	J = h
	X = w
	goto g
e:
	if b == 0 {
		goto c
	}
	t = b << 2
	x = 0
n:
	y = c + -4 + t
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = 16
	A = int32(uint32(z) >> (uint(j) % 32))
	B = base.I32_div_u_s(A|x<<(uint(j)%32), l2)
	C = (A-B*l2)<<(uint(j)%32) | z&65535
	D = base.I32_div_u_s(C, l2)
	*(*int32)(unsafe.Add(a, uint32(y))) = D | B<<(uint(j)%32)
	E = C - D*l2
	F = t + -4
	if F != 0 {
		t = F
		x = E
		goto n
	}
	k = E
	goto i
o:
	if uint32(n) < uint32(b) {
		goto p
	}
	N = b
q:
	g = u
	d = N
	o = k
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c+-4+l)))
	if ac == 0 {
		l = l + -4
		n = n + -1
		goto j
	}
	goto o
p:
	N = n
	goto q
r:
	Fn8571(m, 4, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = m.G0
	f = ag - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19771872
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(g) < uint32(d) {
		goto s
	}
	v = 0
	if g == v {
		p = v
		q = c
		goto b
	}
	if d == 0 {
		Fn12726(m, c)
		a = m.M
		p = v
		q = 4
		goto b
	}
	P = d << 2
	Q = Fn12728(m, c, P)
	a = m.M
	if Q == 0 {
		goto r
	}
	p = d
	q = Q
	goto b
}
func Fn11581(m *base.Module, l0 int32) {
	a := m.M
	var t, u, v, f, ap, aq, w, ar, x, y, h, d, z, A, B, C int32
	var i, D, j, E, as, F, at, G, H, I, J, k, K, au, L, N int32
	var av, O, P, l, e, aw, Q, R, S, c, T, U, V, W, n, X int32
	var Y, ax, o, Z, ay, az, aA, aa, ab, aB, p, ac, aC, b, q, ad int32
	var ae, af, r, ag, ah, aD, s, ai, aE, aF, aG, aj, aH, ak, aI, al int32
	var am, an, g, aJ, aK, ao, aL, aM, aN int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto i
	}
	v = u
	f = t
j:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
		Fn12726(m, aq)
		a = m.M
	}
	w = v + -1
	if w != 0 {
		v = w
		f = f + 36
		goto j
	}
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar != 0 {
		Fn12726(m, t)
		a = m.M
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y == 0 {
		goto k
	}
	h = 0
l:
	d = x + h*112
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == -1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto n
	}
	C = B
	i = A
o:
	Fn11601(m, i)
	a = m.M
	D = C + -1
	if D != 0 {
		C = D
		i = i + 8
		goto o
	}
n:
	if z != 0 {
		Fn12726(m, A)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if j < 0 {
		goto p
	}
	E = 1
q:
	switch E {
	case 0:
		goto c
	case 1:
		goto r
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if as == 0 {
		goto c
	}
	F = 44
s:
	at = *(*int32)(unsafe.Add(a, uint32(d+F)))
	Fn12726(m, at)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(d)+80))
	Fn11601(m, G)
	a = m.M
	L = G
t:
	Fn12726(m, L)
	a = m.M
u:
	N = h + 1
	if N != y {
		h = N
		goto l
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av != 0 {
		Fn12726(m, x)
		a = m.M
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P == 0 {
		goto v
	}
	l = 0
w:
	e = O + l*152
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw == -2 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+120))
	R = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if R == 0 {
		goto y
	}
	S = R
	c = Q
z:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(T) {
		goto A
	}
	U = 2
B:
	switch U {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto C
	case 6:
		goto D
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto E
	}
	n = V
	X = W
F:
	Fn11655(m, n)
	a = m.M
	Y = X + -1
	if Y != 0 {
		n = n + 88
		X = Y
		goto F
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ax == 0 {
		goto b
	}
	p = V
e:
	Fn12725(m, p)
	a = m.M
b:
	ac = S + -1
	if ac != 0 {
		S = ac
		c = c + 88
		goto z
	}
y:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if aC == 0 {
		b = e
		goto f
	}
	Fn12726(m, Q)
	a = m.M
	b = e
f:
	Fn11657(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto G
	}
	if 1114111 < uint32(q) {
		goto H
	}
	ad = 2
I:
	switch ad {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto J
	case 6:
		goto K
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto L
	}
	r = ae
	ag = af
M:
	Fn11655(m, r)
	a = m.M
	ah = ag + -1
	if ah != 0 {
		r = r + 88
		ag = ah
		goto M
	}
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 0 {
		goto a
	}
	Fn12725(m, ae)
	a = m.M
d:
	ak = l + 1
	if ak != P {
		l = ak
		goto w
	}
v:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI != 0 {
		Fn12726(m, O)
		a = m.M
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if am == 0 {
		goto N
	}
	an = am
	g = al
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
		Fn12726(m, aK)
		a = m.M
	}
	ao = an + -1
	if ao != 0 {
		an = ao
		g = g + 40
		goto O
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aL != 0 {
		Fn12726(m, al)
		a = m.M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		Fn12726(m, aN)
		a = m.M
	}
	return
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == 0 {
		goto P
	}
	J = I
	k = H
Q:
	Fn11601(m, k)
	a = m.M
	K = J + -1
	if K != 0 {
		J = K
		k = k + 8
		goto Q
	}
P:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au == 0 {
		goto u
	}
	L = H
	goto t
r:
	if j == 0 {
		goto c
	}
	F = 40
	goto s
p:
	E = j ^ -2147483648
	goto q
x:
	b = e + 4
	goto f
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c+4+ab)))
	p = aB
	goto e
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11656(m, aa)
	a = m.M
	p = aa
	goto e
C:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < 0 {
		goto R
	}
	Z = 2
S:
	switch Z {
	case 0:
		goto b
	case 1:
		goto T
	default:
	}
	if o == 0 {
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, ay)
	a = m.M
U:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if az == 0 {
		goto b
	}
	ab = 16
	goto g
A:
	U = T + -1114112
	goto B
T:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA == 0 {
		goto b
	}
	ab = 8
	goto g
R:
	Z = o ^ -2147483648
	goto S
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b+4+aj)))
	Fn12725(m, aH)
	a = m.M
	goto d
a:
	goto d
G:
	Fn11658(m, b+4)
	a = m.M
	Fn11658(m, b+8)
	a = m.M
	goto a
K:
	Fn11654(m, b+4)
	a = m.M
	goto d
J:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s < 0 {
		goto V
	}
	ai = 2
W:
	switch ai {
	case 0:
		goto a
	case 1:
		goto X
	default:
	}
	if s == 0 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, aE)
	a = m.M
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aF == 0 {
		goto a
	}
	aj = 16
	goto h
H:
	ad = q + -1114112
	goto I
X:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG == 0 {
		goto a
	}
	aj = 8
	goto h
V:
	ai = s ^ -2147483648
	goto W
}
func Fn11736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, h, d, i, e, p, q, f, r, j, s, t, u, v, w int32
	var g, k, x, y, z, A, B, l, n, C, c int32
	var D int64
	o = m.G0
	b = o - 96
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776580, 19)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto b
	}
	f = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19775196
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19776948
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19776932
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19776916
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19775180
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19776900
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19776884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 608
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 352
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 96
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 644
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 640
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 648
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 20
	j = 7
	s = Fn9323(m, l1, 19777076, 3, 19777020, j, b+36, j)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = t
	n = v
c:
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775928, 1)
	a = m.M
	c = C
a:
	m.G0 = b + 96
	return c
b:
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19775196
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19776948
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19776932
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19776916
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19775180
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19776900
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19776884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 608
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 352
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 96
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 644
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 640
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 648
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 92
	k = 7
	x = Fn9323(m, b+20, 19777076, 3, 19777020, k, b+36, k)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19630309, 2)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	l = d
	n = e
	goto c
}
func Fn12151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aP, B, j, aQ, aR, k, s, P, aS, d, aT, C, t, aU, ah, Q int32
	var aV, ai, aW, D, aX, l, u, R, aY, e, aZ, E, v, a0, aj, S int32
	var a1, ak, a2, F, c, al, n, am, o, an, T, a3, ao, ap, aq, U int32
	var ar, V, f, W, a4, as, a5, G, a6, p, w, X, a7, g, a8, H int32
	var x, a9, at, Y, ba, au, bb, I, bc, q, y, Z, bd, h, be, J int32
	var z, bf, av, aa, bg, aw, bh, K, bi, L, N, i, bj, bk, ab, ax int32
	var ay, bl, az, aA, aB, O, ac, ad, aC, aD, aE, aF, aG, ae, af, aH int32
	var aI, bm, aJ, aK, aL, ag, aM, bn, aN, A, bo, b, bp, r int32
	var bq, br, aO int64
	aP = m.G0
	B = aP - 16
	m.G0 = B
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+101)))
	if aQ == 0 {
		goto s
	}
	aR = m.G0
	k = aR - 16
	m.G0 = k
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	if d == 0 {
		goto e
	}
	if uint32(d) < uint32(s) {
		goto t
	}
	if d == s {
		goto e
	}
u:
	Fn8634(m, P, s, d, s, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if uint32(i) < uint32(c) {
		goto c
	}
	if uint32(L) < uint32(i) {
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(j)+84))
	if c == L {
		goto n
	}
	if c == 0 {
		goto v
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(N+c))))
	if bj <= -65 {
		goto c
	}
v:
	if i == L {
		goto n
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(N+i))))
	if bk <= -65 {
		goto c
	}
n:
	ab = N + c
	ax = i - c
	switch ax {
	case 0:
		A = 0
		goto a
	case 1:
		goto w
	default:
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	az = bl
x:
	aA = base.B2i32(az&255 == 43)
	aB = ab + aA
	O = ax - aA
	if uint32(O) < 9 {
		goto y
	}
	ac = aB
	ad = 0
	aC = O
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 536870911 < uint32(ad) {
		goto A
	}
	aE = aD + -48
	if 8 <= uint32(aE) {
		goto B
	}
	aF = aE | ad<<3
	aG = aC + -1
	if aG == 0 {
		ag = aF
		goto o
	}
	ac = ac + 1
	ad = aF
	aC = aG
	goto z
p:
	Fn8594(m, 19780700, 117, 19780760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8594(m, 19780644, 75, 19780684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if uint32(D) < 48 {
		goto p
	}
	aX = m.G0
	l = aX - 16
	m.G0 = l
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(aY)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	if e == 0 {
		goto f
	}
	if uint32(e) < uint32(u) {
		goto D
	}
	if e == u {
		goto f
	}
E:
	Fn8634(m, R, u, e, u, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == s {
		goto F
	}
	C = P + d
	t = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if t <= -1 {
		goto G
	}
	D = t & 255
g:
	m.G0 = k + 16
	goto C
t:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(P+d))))
	if aT < -64 {
		goto u
	}
	goto e
H:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	D = ai<<6 | aW&63 | Q<<18&1835008
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(k+4)
	Fn8594(m, 16778016, k+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ah = aU & 63
	Q = t & 31
	if !(4294967263 < uint32(t)) {
		D = Q<<6 | ah
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	ai = ah<<6 | aV&63
	if 4294967280 <= uint32(t) {
		goto H
	}
	D = ai | Q<<12
	goto g
I:
	if 56 <= uint32(F) {
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(j)+84))
	c = *(*int32)(unsafe.Add(a, uint32(j)+80))
J:
	al = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am == o {
		G = al
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+88))
	T = *(*int32)(unsafe.Add(a, uint32(n)+84))
	a3 = Fn11568(m, l1)
	a = m.M
	if a3 != 10 {
		goto K
	}
	if T == -1 {
		goto L
	}
	ao = 1
	ap = ao
	aq = T + ao
M:
	U = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(U) {
		goto N
	}
	V = 1
q:
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = aq
	f = V + am
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = f
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto h
	}
	if uint32(f) < uint32(o) {
		goto O
	}
	if f == o {
		goto h
	}
P:
	Fn8634(m, W, o, f, o, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e == u {
		goto Q
	}
	E = R + e
	v = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if v <= -1 {
		goto R
	}
	F = v & 255
i:
	m.G0 = l + 16
	goto I
D:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(R+e))))
	if aZ < -64 {
		goto E
	}
	goto f
S:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	F = ak<<6 | a2&63 | S<<18&1835008
	goto i
Q:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(l+4)
	Fn8594(m, 16778016, l+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	aj = a0 & 63
	S = v & 31
	if !(4294967263 < uint32(v)) {
		F = S<<6 | aj
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ak = aj<<6 | a1&63
	if 4294967280 <= uint32(v) {
		goto S
	}
	F = ak | S<<12
	goto i
T:
	if G == 0 {
		goto b
	}
	a6 = m.G0
	p = a6 - 16
	m.G0 = p
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	if g == 0 {
		goto j
	}
	if uint32(g) < uint32(w) {
		goto U
	}
	if g == w {
		goto j
	}
V:
	Fn8634(m, X, w, g, w, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto T
L:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if an != -1 {
		ap = an + 1
		aq = T
		goto M
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if !(2048 <= uint32(U)) {
		V = 2
		goto q
	}
	if uint32(U) < 65536 {
		goto W
	}
	ar = 4
X:
	V = ar
	goto q
W:
	ar = 3
	goto X
h:
	if f == o {
		G = al
		goto d
	}
	as = 1
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(W+f))))
	if -1 < a5 {
		G = as
		goto d
	}
	G = as
	goto d
O:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(W+f))))
	if a4 < -64 {
		goto P
	}
	goto h
Y:
	if uint32(I) < 48 {
		goto b
	}
	bc = m.G0
	q = bc - 16
	m.G0 = q
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bd)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	if h == 0 {
		goto k
	}
	if uint32(h) < uint32(y) {
		goto Z
	}
	if h == y {
		goto k
	}
aa:
	Fn8634(m, Z, y, h, y, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if g == w {
		goto ab
	}
	H = X + g
	x = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if x <= -1 {
		goto ac
	}
	I = x & 255
l:
	m.G0 = p + 16
	goto Y
U:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(X+g))))
	if a8 < -64 {
		goto V
	}
	goto j
ad:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	I = au<<6 | bb&63 | Y<<18&1835008
	goto l
ab:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(p+4)
	Fn8594(m, 16778016, p+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	at = a9 & 63
	Y = x & 31
	if !(4294967263 < uint32(x)) {
		I = Y<<6 | at
		goto l
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	au = at<<6 | ba&63
	if 4294967280 <= uint32(x) {
		goto ad
	}
	I = au | Y<<12
	goto l
ae:
	if 55 < uint32(K) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if uint32(bi-c) < 3 {
		goto J
	}
	goto b
k:
	if h == y {
		goto af
	}
	J = Z + h
	z = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if z <= -1 {
		goto ag
	}
	K = z & 255
m:
	m.G0 = q + 16
	goto ae
Z:
	be = int32(*(*int8)(unsafe.Add(a, uint32(Z+h))))
	if be < -64 {
		goto aa
	}
	goto k
ah:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	K = aw<<6 | bh&63 | aa<<18&1835008
	goto m
af:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(q+4)
	Fn8594(m, 16778016, q+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	av = bf & 63
	aa = z & 31
	if !(4294967263 < uint32(z)) {
		K = aa<<6 | av
		goto m
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	aw = av<<6 | bg&63
	if 4294967280 <= uint32(z) {
		goto ah
	}
	K = aw | aa<<12
	goto m
c:
	Fn11158(m, N, L, c, i, 19780776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bp = m.G0
	r = bp - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(r))) = 19780792
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(r)
	Fn8594(m, 16780778, r+8, 19780812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(A)
	bo = m.G0
	b = bo - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(b))) = 19780844
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19780828
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B + 15
	aO = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aO)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aO)%64) | base.I64_extend_i32_u(b)
	Fn8594(m, 16780435, b+16, 19780864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch ay + -43 {
	case 0, 2:
		A = 1
		goto a
	default:
		az = ay
		goto x
	}
A:
	if aD&248 == 48 {
		goto aj
	}
	aN = 1
ak:
	A = aN
	goto a
r:
	bn = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	m.G0 = B + 16
	return
o:
	if uint32(ag^55296+-1114112) < 4293855232 {
		goto ai
	}
	aM = ag
	goto r
y:
	ae = 0
	if O == ae {
		aM = ae
		goto r
	}
	af = aB
	aH = ae
	aI = O
al:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aJ = bm + -48
	if 7 < uint32(aJ) {
		A = 1
		goto a
	}
	aK = aJ | aH<<3
	aL = aI + -1
	if aL != 0 {
		af = af + 1
		aH = aK
		aI = aL
		goto al
	}
	ag = aK
	goto o
B:
	A = 1
	goto a
aj:
	aN = 2
	goto ak
}
func Fn12160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, b, u, l, v, w, c, x, y, z, e, A, B, h, C int32
	var f, D, d, i, n, E, o, j, F, G, H, I, J, k, p, K int32
	var q, L, g int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, r, ao, ap int64
	s = l2
	t = m.G0
	b = t - 272
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch u {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	e = 1114119
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ah
	A = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn12172(m, b+184, l1, b+8)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h != C {
		goto b
	}
	f = l1 + 36
	D = m.G0
	d = D - 16
	m.G0 = d
	i = 4
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = n << 1
	if uint32(i) < uint32(o) {
		goto f
	}
	j = i
g:
	Fn12063(m, d+i, n, E, j, 4, 152)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, c)
	a = m.M
	e = y
	goto a
c:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	l = 1114112
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == 0 {
		e = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn12726(m, w)
	a = m.M
	e = l
	goto a
e:
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(g+15)
	Fn8594(m, 16780778, g, 19779648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	k = J + h*152
	*(*int32)(unsafe.Add(a, uint32(k))) = -2
	base.MemoryCopy(m, k+4, b+184, int32(88))
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(s)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h + p
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = K + p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	r = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	ap = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ap
	m.G0 = b + 272
	return
f:
	j = o
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	m.G0 = d + 16
	goto b
}
func Fn12164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, e, c, f, g, h, i, j, k, d, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q int32
	var R, l, n, o, p, q, r, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af int64
	s = m.G0
	b = s - 64
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == -1 {
		goto c
	}
	c = l1 + 40
	f = l1 + 28
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != t {
		goto a
	}
	switch e + -13 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 4:
		goto f
	case 10:
		goto g
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = R
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ac
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = af
	return
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	return
g:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != N {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h != K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g == L {
		goto b
	}
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h != E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g != F {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d != u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h != y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g != z {
		goto a
	}
	goto b
	goto b
}
func Fn12172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, i, n, u, e, v, w, g, j, o, p, q, d, k int32
	var r, x, c, y, z, f, l, A, h, B int32
	var C, D, E, F, G int64
	s = m.G0
	b = s - 112
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if i == 0 {
		goto c
	}
	n = i + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = u + n*152
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	switch v + 3 {
	case 0:
		goto c
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	base.MemoryCopy(m, l0, l2, int32(88))
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = B + 1
	m.G0 = b + 112
	return
g:
	Fn11121(m, 88, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 88, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G0
	h = A - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(h+15)
	Fn8594(m, 16780778, h, 19779600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	o = b + 8
	p = e + 12
	base.MemoryCopy(m, o, p, int32(80))
	if g != -1 {
		goto i
	}
	d = b + 12
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != -1 {
		goto j
	}
	c = l2 + 12
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	C = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	f = Fn12723(m, 88)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	base.MemoryCopy(m, f+8, p, int32(80))
	l = Fn12723(m, 88)
	a = m.M
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l2, int32(88))
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = G
	goto f
c:
	Fn8594(m, 19779544, 81, 19779584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 1114111 < uint32(g) {
		goto k
	}
	q = 2
l:
	switch q {
	default:
		d = b + 4
		goto b
	case 1:
		goto m
	case 2:
		goto n
	case 4:
		goto o
	case 6:
		goto p
	case 7:
	}
	d = b + 16
	goto b
p:
	d = j + 88
	goto b
o:
	d = b + 32
	goto b
n:
	d = b + 64
	goto b
m:
	d = o
	goto b
k:
	q = g + -1114112
	goto l
j:
	if 1114111 < uint32(k) {
		goto q
	}
	r = 2
r:
	switch r {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	}
	c = l2 + 4
	goto a
y:
	c = l2 + 16
	goto a
x:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = x + 88
	goto a
w:
	c = l2 + 4
	goto a
v:
	c = l2 + 32
	goto a
u:
	c = l2 + 4
	goto a
t:
	c = l2 + 64
	goto a
s:
	c = l2 + 8
	goto a
q:
	r = k + -1114112
	goto r
}
func Fn12270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, L, c, q, z, N, A, B, O, P, Q, i, R, h, S, d int32
	var j, T, g, r, C, U, e, V, s, D, W, X, Y, Z, k, E int32
	var l, aa, b, ab, n, F, t, u, ac, o, v, ad, G, ae, H, af int32
	var w int32
	var p, I, J, x, K, y int64
	f = l1
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(f) < 128 {
		goto e
	}
	q = f&63 | -128
	z = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(q)
	N = z | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(N)
	i = 2
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	d = i
	j = c + 4
h:
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	r = Fn12360(m, 2, g+8, 1, g+4)
	a = m.M
	if r == 0 {
		goto i
	}
	if r == 76 {
		goto j
	}
	C = r
k:
	*(*int32)(unsafe.Add(a, _consts[89])) = C
	e = -1
l:
	m.G0 = g + 16
	if e != -1 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[159]))
	if V == 20103312 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = 20103312
n:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(s)
	W = *(*int32)(unsafe.Add(a, _consts[159]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if Y != 0 {
		k = d
		E = j
		goto c
	}
	F = c + 8
o:
	x = *(*int64)(unsafe.Add(a, uint32(F)))
	K = x & 4294967040
	t = base.I32_wrap_i64(int64(uint64(x) >> 32))
	u = base.I32_wrap_i64(x)
	if u&255 != 0 {
		o = u
		v = t
		y = K
		goto b
	}
	if t != 8 {
		o = u
		v = t
		y = K
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac + 1
	w = 0
d:
	m.G0 = c + 16
	return w
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(f)
	i = 1
	goto a
f:
	A = int32(uint32(f) >> 12)
	B = z&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(B)
		O = A | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(O)
		i = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(B)
	P = A&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(P)
	Q = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(Q)
	i = 4
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad + 1
	G = 255
	if o&G != G {
		goto p
	}
	w = 0
	goto d
g:
	ab = m.G0
	n = ab - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(n+15)
	Fn8594(m, 16780778, n, 20105024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = 20105040
	aa = m.G0
	b = aa - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto r
	}
	if uint32(d) < uint32(d) {
		goto s
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	o = 255
	v = k
	y = 0
	goto b
c:
	if k != 0 {
		d = k
		j = E
		goto h
	}
	goto u
m:
	Z = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e != 0 {
		goto v
	}
	F = 20104552
	goto o
i:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = U
	goto l
j:
	C = 8
	goto k
v:
	if uint32(d) < uint32(e) {
		goto q
	}
	k = d - e
	E = j + e
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	J = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae != 3 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.T0[af].(func(*base.Module, int32))(m, H)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(v)<<32 | y | base.I64_extend_i32_u(o)&255
	w = 1
	goto d
}
func Fn12310(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, i, O, B, P, Q, C, e, b, j, D, k, E, F, p, R int32
	var as, q, S, T, r, at, s, U, V, t, au, u, W, X, v, av int32
	var Y, f, c, d, aw, y, G, ax, Z, aa, ab, H, I, z, l, n int32
	var A, ac, ay, ad, ae, af, ag, w, az, J, aA, ah, aB, x, K, ai int32
	var aC, aj, aD, aE, g, o, aF, aG, aH, aI, ak, al, aJ, aK, aL, am int32
	var aM, aN, aO, an, aP, ao, L, aQ, h, ap int32
	var aq, aR, aS, aT, N int64
	ar = m.G0
	i = ar - 144
	m.G0 = i
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = O - B
	if 23 < uint32(P) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Q) <= uint32(O) {
		goto o
	}
	h = 0
b:
	m.G0 = i + 144
	return h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(F)
	o = g + 9
	if b == 0 {
		goto p
	}
	base.MemoryCopy(m, o, p, b)
p:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(aF)
	if aq != 0 {
		L = F
		N = aq
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG != 46 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if aH != 46 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if aI != 0 {
		goto d
	}
	L = F
	N = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aQ + j
	h = g
	goto b
q:
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = 48
	h = aE
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	ai = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = Fn12356(m, aC, K, x, aS, l0+28)
	a = m.M
	if aj == ai {
		ap = ai
		goto h
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = aj
	h = aD
	goto b
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q
	K = aB
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = C + B
	b = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = b + 24
	if b == 0 {
		goto k
	}
	if uint32(j) <= uint32(P) {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) < uint32(j) {
		goto s
	}
	x = D
	K = C
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = b + 10
	if uint32(ag) <= uint32(af) {
		goto u
	}
	w = af
v:
	if uint32(w) < uint32(ag) {
		w = w << 1
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = Fn12728(m, az, w)
	a = m.M
	if J == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	goto i
k:
	ap = j + B
	goto h
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	p = e + 24
	R = 0
	if p&3 == R {
		goto l
	}
	if b == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as != 0 {
		goto x
	}
	l = p
	n = b
c:
	A = l
	ac = n
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ay != 0 {
		goto z
	}
	ae = A
A:
	if ae == 0 {
		goto t
	}
	goto k
s:
	k = D
B:
	if uint32(k) < uint32(j) {
		k = k << 1
		goto B
	}
	E = Fn12728(m, C, k)
	a = m.M
	if E == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	x = k
	K = E
	goto e
f:
	ae = 0
	goto A
a:
	if f == 0 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		I = c
		z = d
		goto m
	}
	if uint32(d) < 4 {
		I = c
		z = d
		goto m
	}
	y = c
	G = d
C:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = ax ^ 0
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		l = y
		n = G
		goto c
	}
	ab = y + 4
	H = G + -4
	if 3 < uint32(H) {
		y = ab
		G = H
		goto C
	}
	I = ab
	z = H
m:
	if z == 0 {
		goto f
	}
	l = I
	n = z
	goto c
l:
	f = base.B2i32(b != R)
	c = p
	d = b
	goto a
x:
	q = b + -1
	S = 0
	T = base.B2i32(q != S)
	r = e + 25
	if r&3 == S {
		f = T
		c = r
		d = q
		goto a
	}
	if q == 0 {
		f = T
		c = r
		d = q
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 0 {
		l = r
		n = q
		goto c
	}
	s = b + -2
	U = 0
	V = base.B2i32(s != U)
	t = e + 26
	if t&3 == U {
		f = V
		c = t
		d = s
		goto a
	}
	if s == 0 {
		f = V
		c = t
		d = s
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au == 0 {
		l = t
		n = s
		goto c
	}
	u = b + -3
	W = 0
	X = base.B2i32(u != W)
	v = e + 27
	if v&3 == W {
		f = X
		c = v
		d = u
		goto a
	}
	if u == 0 {
		f = X
		c = v
		d = u
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av == 0 {
		l = v
		n = u
		goto c
	}
	Y = b + -4
	f = base.B2i32(Y != 0)
	c = e + 28
	d = Y
	goto a
z:
	ad = ac + -1
	if ad != 0 {
		A = A + 1
		ac = ad
		goto y
	}
	goto f
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ah != 0 {
		g = ah
		goto i
	}
	h = 0
	goto b
w:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = 48
	h = aA
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = 1
	if ak == -2 {
		goto D
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 47 {
		goto E
	}
D:
	aK = Fn12435(m, o, i, al)
	a = m.M
	am = aK
F:
	if am == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	if aM == 44 {
		goto H
	}
	h = 0
	goto b
G:
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	an = base.I32_rotl(aO&61440, int32(20)) + -1
	if 11 < uint32(an) {
		ao = 0
		goto I
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[160]))))
	ao = aP
I:
	L = ao
	N = aT
	goto j
E:
	aL = Fn12388(m, ak, o, i, al)
	a = m.M
	am = aL
	goto F
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + j
	goto g
}
