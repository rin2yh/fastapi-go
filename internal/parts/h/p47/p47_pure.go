//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p46"
	"math"
	"unsafe"
)

func Fn222(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, f, h, z, A, ai, B, C, D, E, aj, j, ak, k, al int32
	var am, an, ao, F, ap, G, aq, H, ar, as, at, l, au, I, av, J int32
	var K, L, aw, N, ax, ay, az, n, aA, O, aB, P, Q, o, R, p int32
	var aC, q, S, r, T, U, g, aD, aE, s, V, aF, W, t, aG, X int32
	var u, Y, aH, Z, v, aI, aa, w, ab, aJ, ac, ad, aK, aL, c, i int32
	var aM, aN, aO, aP, aQ, b, d, aR, ae, aS, af, aT, ag, e, ah, aU int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != al {
		goto g
	}
	am = Fn64(m, l0)
	a = m.M
	if -1 < am {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	e = 0
a:
	ah = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + -1
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aj, 16891482)
	a = m.M
	goto f
k:
	h = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(f+788)))
	A = 8192
	if uint32(z+A) < uint32(h) {
		E = 0
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if ai != 0 {
		C = 1
		D = z
		goto n
	}
	Fn4007(m, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f+788)))
	C = base.B2i32(uint32(h) <= uint32(B+A))
	D = B
n:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(h))
m:
	m.G0 = h
	if E == 0 {
		goto f
	}
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ao+k<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(F+16)))
	G = 12
	aq = *(*int32)(unsafe.Add(a, uint32(F+G)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if H != ar {
		l = H
		goto o
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(au+l<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av != 622 {
		J = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	J = I
q:
	K = J
r:
	if K == 0 {
		goto c
	}
	L = Fn219(m, l0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != ax {
		n = N
		goto s
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = az
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aA+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB != 11 {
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
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aC + -4
	S = p
w:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(T+-4) < 3 {
		goto x
	}
	if T != 0 {
		g = r
		goto i
	}
x:
	U = S + -1
	if 0 < U {
		q = q + -4
		S = U
		goto w
	}
	g = r
i:
	if g == 0 {
		e = j
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if L != 0 {
		i = L
		goto j
	}
	s = 0
	V = l0 + 20
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn3730(m, s, aF)
	a = m.M
	if W == s {
		c = s
		goto b
	}
	t = 0
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	X = Fn3730(m, t, aG)
	a = m.M
	if X == t {
		c = t
		goto b
	}
	u = 0
	Y = l0 + 20
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Fn3727(m, u, aH)
	a = m.M
	if Z == u {
		c = u
		goto b
	}
	v = 0
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn3730(m, v, aI)
	a = m.M
	if aa == v {
		c = v
		goto b
	}
	w = 0
	ab = l0 + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = Fn3727(m, w, aJ)
	a = m.M
	if ac == w {
		c = w
		goto b
	}
	ad = 0
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	aL = Fn3801(m, W, X, ad, aa, ac, ad, Z, aK)
	a = m.M
	c = aL
b:
	if c != 0 {
		i = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 0 {
		goto y
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aO, 16939819)
	a = m.M
	d = aN
d:
	if d == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		e = d
		goto a
	}
z:
	ae = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if af == ae {
		ag = ae
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aT
A:
	if ag == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		e = j
		goto a
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = 0
	goto v
y:
	if o == 0 {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aQ, 16939783)
		a = m.M
		d = aP
		goto d
	}
	b = Fn5197(m, aM, 36)
	a = m.M
	if b == 0 {
		d = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	d = b
	goto d
}
func Fn358(m *base.Module, l0 int32) {
	a := m.M
	var t, u, d, e, v, w, at, x, y, z, A, au, av, B, f, aw int32
	var ax, ay, k, az, C, aA, D, E, F, aB, aC, aD, l, aE, b, aF int32
	var aG, G, H, aH, aI, I, aJ, aK, aL, aM, J, g, K, aN, aO, aP int32
	var n, aQ, L, aR, N, h, O, aS, aT, P, aU, Q, R, aV, o, S int32
	var T, aW, U, aX, V, aY, W, aZ, X, a0, a1, a2, p, a3, Y, a4 int32
	var Z, aa, ab, a5, a6, a7, q, a8, c, a9, ba, ac, ad, bb, bc, ae int32
	var bd, be, bf, bg, af, i, ag, bh, bi, bj, r, bk, ah, bl, ai, j int32
	var aj, bm, bn, ak, bo, al, am, bp, s, an, ao, bq, ap, br, aq, bs int32
	var ar, as, bt int32
	_, _ = aW, bq
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto j
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if av != 0 {
		goto a
	}
	B = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != aw {
		k = f
		goto k
	}
	ax = Fn64(m, l0)
	a = m.M
	if ax < 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(az+k<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA != 16 {
		D = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	D = C
m:
	E = D
n:
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != aB {
		l = F
		goto o
	}
	aC = Fn64(m, l0)
	a = m.M
	if aC < 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aD
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(aE+l<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != 1 {
		J = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = Fn793(m, aG)
	a = m.M
	if G != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
d:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != aN {
		n = K
		goto r
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aP
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aQ+n<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if aR != 11 {
		N = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	N = L
t:
	h = N
u:
	if h == 0 {
		goto b
	}
	O = Fn165(m, l0)
	a = m.M
	if O == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	P = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if aU == 28 {
		goto v
	}
	Q = 16901484
w:
	R = 0
	aV = m.G0
	o = aV - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	S = -5
	if P == S {
		goto x
	}
	T = P + 1
y:
	aW = Fn89(m, l0, aS, aT, T, -5, -5, Q, R)
	a = m.M
	m.G0 = o + 16
	U = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if V == U {
		W = U
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aY
z:
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	as = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bt + -1
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, au, 16891482)
	a = m.M
	goto g
j:
	e = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(d+788)))
	w = 8192
	if uint32(v+w) < uint32(e) {
		A = 0
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if at != 0 {
		y = 1
		z = v
		goto B
	}
	Fn4007(m, d)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d+788)))
	y = base.B2i32(uint32(e) <= uint32(x+w))
	z = x
B:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(e))
A:
	m.G0 = e
	if A == 0 {
		goto g
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != a0 {
		p = X
		goto C
	}
	a1 = Fn64(m, l0)
	a = m.M
	if a1 < 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(a3+p<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a4 != 35 {
		Z = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	Z = Y
E:
	aa = Z
F:
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != a5 {
		q = ab
		goto G
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = a7
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(a8+q<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9 != 1 {
		af = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = Fn793(m, ba)
	a = m.M
	if ac != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
e:
	if i == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bh {
		r = ag
		goto J
	}
	bi = Fn64(m, l0)
	a = m.M
	if bi < 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bj
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bk+r<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bl != 11 {
		ai = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ai = ah
L:
	j = ai
M:
	if j == 0 {
		goto c
	}
	aj = Fn165(m, l0)
	a = m.M
	if aj == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bo == 28 {
		goto N
	}
	al = 16936961
O:
	am = 0
	bp = m.G0
	s = bp - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	an = -5
	if ak == an {
		goto P
	}
	ao = ak + 1
Q:
	bq = Fn89(m, l0, bm, bn, ao, -5, -5, al, am)
	a = m.M
	m.G0 = s + 16
	ap = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if aq == ap {
		ar = ap
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bs
R:
	if ar == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = 0
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto d
h:
	g = J
	goto d
q:
	H = Fn75(m, l0, G)
	a = m.M
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = 20
	aJ = *(*int32)(unsafe.Add(a, uint32(b+I)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	aM = Fn3795(m, H, 1, aH, aI, aJ, aK, aL)
	a = m.M
	J = aM
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto u
v:
	Q = 16901443
	goto w
x:
	T = S
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto e
i:
	i = af
	goto e
I:
	ad = Fn75(m, l0, ac)
	a = m.M
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		i = 0
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = 20
	bd = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	be = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	bg = Fn3795(m, ad, 1, bb, bc, bd, be, bf)
	a = m.M
	af = bg
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto M
N:
	al = 16936923
	goto O
P:
	ao = an
	goto Q
}
func Fn394(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, c, j, z, A, aB, B, C, D, E, aC, F, aD, G, n int32
	var H, I, J, aE, aF, aG, K, L, aH, o, aI, aJ, N, aK, O, p int32
	var aL, aM, aN, aO, d, aP, P, aQ, aR, aS, aT, aU, aV, Q, aW, e int32
	var aX, R, S, aY, T, U, aZ, a0, a1, q, a2, V, a3, W, X, Y int32
	var a4, a5, a6, r, a7, Z, a8, aa, ab, a9, s, ba, k, ac, f, bb int32
	var ad, bc, ae, bd, af, be, ag, ah, ai, bf, bg, bh, aj, ak, bi, t int32
	var bj, bk, al, bl, am, u, bm, bn, bo, bp, g, bq, an, br, bs, bt int32
	var bu, bv, bw, ao, bx, h, by, ap, aq, ar, bz, as, bA, bB, bC, v int32
	var bD, at, bE, au, av, bF, bG, w, bH, l, aw, i, bI, ax, bJ, ay int32
	var bK, az, b, aA, bL int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		b = F
		goto a
	}
	G = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	H = Fn395(m, l0)
	a = m.M
	if H == 0 {
		goto j
	}
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto q
	}
	aE = Fn5331(m)
	a = m.M
	aF = Fn4006(m, aE, 1)
	a = m.M
	if aF == 0 {
		goto r
	}
q:
	Fn95(m, l0)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		e = 0
		goto b
	}
	K = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aH = Fn70(m, l0, 22)
	a = m.M
	if aH == 0 {
		goto k
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		e = o
		goto b
	}
	aJ = Fn4469(m)
	a = m.M
	if aJ == 0 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
s:
	e = 0
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	R = e
	S = aX
t:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = S + -1
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto l
	}
	T = 12
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	if U != aZ {
		q = U
		goto u
	}
	a0 = Fn64(m, l0)
	a = m.M
	if a0 < 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = a1
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(a2+q<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a3 != T {
		W = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	W = V
w:
	X = W
x:
	if X == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Y != a4 {
		r = Y
		goto y
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = a6
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(a7+r<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a8 != 57 {
		aa = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	aa = Z
A:
	ab = aa
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		goto l
	}
	s = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, ba, 8)
	a = m.M
	if k == s {
		f = s
		goto m
	}
	ac = Fn118(m, l0, H, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac == 0 {
		f = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = R
	f = k
m:
	if f == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb == 0 {
		b = f
		goto a
	}
C:
	ad = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if ae == ad {
		af = ad
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bd
D:
	if af == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	b = 0
a:
	aA = l0 + 88
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bL + -1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aC, 16891482)
	a = m.M
	goto i
p:
	j = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = 8192
	if uint32(z+A) < uint32(j) {
		E = 0
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aB != 0 {
		C = 1
		D = z
		goto F
	}
	Fn4007(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = base.B2i32(uint32(j) <= uint32(B+A))
	D = B
F:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(j))
E:
	m.G0 = j
	if E == 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		b = F
		goto a
	}
	ag = Fn395(m, l0)
	a = m.M
	if ag == 0 {
		goto c
	}
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto G
	}
	bf = Fn5331(m)
	a = m.M
	bg = Fn4006(m, bf, 1)
	a = m.M
	if bg == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh != 0 {
		h = 0
		goto d
	}
	aj = l0 + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bi = Fn70(m, l0, 22)
	a = m.M
	if bi == 0 {
		goto n
	}
	t = Fn165(m, l0)
	a = m.M
	if t == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj == 0 {
		h = t
		goto d
	}
	bk = Fn4469(m)
	a = m.M
	if bk == 0 {
		h = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
I:
	h = 0
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ap = h
	aq = by
J:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aq + -1
	ar = l0 + 60
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bz != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != bA {
		v = as
		goto K
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bC
K:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bD+v<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	if bE != 57 {
		au = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	au = at
M:
	av = au
N:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bF != 0 {
		goto c
	}
	bG = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if bG == 0 {
		goto c
	}
	w = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, bH, 8)
	a = m.M
	if l == w {
		i = w
		goto o
	}
	aw = Fn118(m, l0, ag, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw == 0 {
		i = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = ap
	i = l
o:
	if i == 0 {
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI == 0 {
		b = i
		goto a
	}
O:
	ax = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ+88)))
	if ay == ax {
		az = ax
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bK
P:
	if az == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aK == N {
		e = N
		goto b
	}
	O = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		R = 0
		S = p
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
	if p == 4000 {
		goto Q
	}
	aM = Fn5331(m)
	a = m.M
	aN = Fn4006(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto R
	}
Q:
	Fn95(m, l0)
	a = m.M
R:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto e
	}
	d = Fn70(m, l0, 22)
	a = m.M
	if d == 0 {
		goto e
	}
	aP = Fn66(m, 1, 31, l0)
	a = m.M
	if aP == 0 {
		goto e
	}
	P = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn198(m, l0, aQ, aR, aS, aT, aU, 16862577, P)
	a = m.M
	aV = Fn4469(m)
	a = m.M
	if aV == P {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	Q = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + -1
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	X = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ab = 0
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bl == al {
		h = al
		goto d
	}
	am = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm != 0 {
		ap = 0
		aq = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = u + 1
	if u == 4000 {
		goto S
	}
	bn = Fn5331(m)
	a = m.M
	bo = Fn4006(m, bn, 1)
	a = m.M
	if bo == 0 {
		goto T
	}
S:
	Fn95(m, l0)
	a = m.M
T:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != 0 {
		goto f
	}
	g = Fn70(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bq = Fn66(m, 1, 31, l0)
	a = m.M
	if bq == 0 {
		goto f
	}
	an = 0
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn198(m, l0, br, bs, bt, bu, bv, 16862577, an)
	a = m.M
	bw = Fn4469(m)
	a = m.M
	if bw == an {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak
	ao = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + -1
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto N
}
func Fn396(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, c, j, B, C, aA, D, E, F, G, aB, H, aC, I, n int32
	var J, K, L, aD, aE, aF, N, O, aG, o, aH, aI, P, aJ, Q, p int32
	var aK, aL, aM, aN, d, aO, R, aP, aQ, aR, aS, aT, aU, S, aV, e int32
	var aW, q, T, U, V, aX, aY, aZ, r, a0, W, a1, X, Y, Z, a2 int32
	var a3, a4, s, a5, aa, a6, ab, ac, a7, t, a8, k, ad, f, a9, ae int32
	var ba, af, bb, ag, bc, ah, ai, aj, bd, be, bf, ak, al, bg, u, bh int32
	var bi, am, bj, an, v, bk, bl, bm, bn, g, bo, ao, bp, bq, br, bs int32
	var bt, bu, ap, bv, h, bw, w, aq, ar, bx, by, bz, x, bA, as, bB int32
	var at, au, bC, bD, y, bE, l, av, i, bF, aw, bG, ax, bH, ay, b int32
	var az, bI int32
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		b = H
		goto a
	}
	I = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	J = Fn395(m, l0)
	a = m.M
	if J == 0 {
		goto g
	}
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto p
	}
	aD = Fn5331(m)
	a = m.M
	aE = Fn4006(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		e = 0
		goto b
	}
	N = l0 + 8
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = Fn70(m, l0, 22)
	a = m.M
	if aG == 0 {
		goto k
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH == 0 {
		e = o
		goto b
	}
	aI = Fn4469(m)
	a = m.M
	if aI == 0 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
r:
	e = 0
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	q = e
	T = aW
s:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = T + -1
	if q == 0 {
		goto g
	}
	U = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	if V != aX {
		r = V
		goto t
	}
	aY = Fn64(m, l0)
	a = m.M
	if aY < 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aZ
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(a0+r<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a1 != U {
		X = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	X = W
v:
	Y = X
w:
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != a2 {
		s = Z
		goto x
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = a4
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(a5+s<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 != 57 {
		ab = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ab = aa
z:
	ac = ab
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
h:
	b = 0
a:
	az = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bI + -1
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aB, 16891482)
	a = m.M
	goto j
o:
	j = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = 8192
	if uint32(B+C) < uint32(j) {
		G = 0
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aA != 0 {
		E = 1
		F = B
		goto D
	}
	Fn4007(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c+788)))
	E = base.B2i32(uint32(j) <= uint32(D+C))
	F = D
D:
	G = E & base.B2i32(uint32(F+-16384) <= uint32(j))
C:
	m.G0 = j
	if G == 0 {
		goto j
	}
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		b = H
		goto a
	}
	ah = Fn395(m, l0)
	a = m.M
	if ah == 0 {
		goto c
	}
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	if aj == 4000 {
		goto E
	}
	bd = Fn5331(m)
	a = m.M
	be = Fn4006(m, bd, 1)
	a = m.M
	if be == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		h = 0
		goto d
	}
	ak = l0 + 8
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bg = Fn70(m, l0, 22)
	a = m.M
	if bg == 0 {
		goto l
	}
	u = Fn165(m, l0)
	a = m.M
	if u == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh == 0 {
		h = u
		goto d
	}
	bi = Fn4469(m)
	a = m.M
	if bi == 0 {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
G:
	h = 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	w = h
	aq = bw
H:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aq + -1
	if w == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != bx {
		x = ar
		goto I
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bz
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bA+x<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != 57 {
		at = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	at = as
K:
	au = at
L:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		goto c
	}
	bD = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if bD == 0 {
		goto c
	}
	y = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, bE, 8)
	a = m.M
	if l == y {
		i = y
		goto m
	}
	av = Fn118(m, l0, ah, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av == 0 {
		i = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = w
	i = l
m:
	if i == 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF == 0 {
		b = i
		goto a
	}
M:
	aw = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(bG+88)))
	if ax == aw {
		ay = aw
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = bH
N:
	if ay == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aJ == P {
		e = P
		goto b
	}
	Q = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		q = 0
		T = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = p + 1
	if p == 4000 {
		goto O
	}
	aL = Fn5331(m)
	a = m.M
	aM = Fn4006(m, aL, 1)
	a = m.M
	if aM == 0 {
		goto P
	}
O:
	Fn95(m, l0)
	a = m.M
P:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto e
	}
	d = Fn70(m, l0, 22)
	a = m.M
	if d == 0 {
		goto e
	}
	aO = Fn66(m, 1, 31, l0)
	a = m.M
	if aO == 0 {
		goto e
	}
	R = 0
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn198(m, l0, aP, aQ, aR, aS, aT, 16862577, R)
	a = m.M
	aU = Fn4469(m)
	a = m.M
	if aU == R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
	S = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + -1
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Y = 0
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto A
B:
	t = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, a8, 8)
	a = m.M
	if k == t {
		f = t
		goto n
	}
	ad = Fn118(m, l0, J, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad == 0 {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = q
	f = k
n:
	if f == 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		b = f
		goto a
	}
Q:
	ae = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if af == ae {
		ag = ae
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = bb
R:
	if ag == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bj == am {
		h = am
		goto d
	}
	an = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(an)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bk != 0 {
		w = 0
		aq = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = v + 1
	if v == 4000 {
		goto S
	}
	bl = Fn5331(m)
	a = m.M
	bm = Fn4006(m, bl, 1)
	a = m.M
	if bm == 0 {
		goto T
	}
S:
	Fn95(m, l0)
	a = m.M
T:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto f
	}
	g = Fn70(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bo = Fn66(m, 1, 31, l0)
	a = m.M
	if bo == 0 {
		goto f
	}
	ao = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	br = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn198(m, l0, bp, bq, br, bs, bt, 16862577, ao)
	a = m.M
	bu = Fn4469(m)
	a = m.M
	if bu == ao {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al
	ap = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bv + -1
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto L
}
func Fn461(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, c, j, k, d, l, n, e, o, p, f, q, r int32
	var v, w, s, t, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if g == 0 {
		goto g
	}
	Fn2582(m, g)
	a = m.M
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0+2716)))
	if b == 0 {
		goto a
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
	Fn2323(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+2720)))
	if c == 0 {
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
	Fn2323(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if d == 0 {
		goto c
	}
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if w == 0 {
		goto f
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto f
	}
	Fn2582(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+2736)))
	if t == 0 {
		goto i
	}
	Fn2582(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u == 0 {
		goto j
	}
	Fn2582(m, u)
	a = m.M
j:
	Fn2582(m, l0)
	a = m.M
	return
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		goto e
	}
	if l1 == 0 {
		goto e
	}
	if l2 != 0 {
		goto i
	}
e:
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
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == H {
		goto b
	}
	Fn4458(m, k, I, e)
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
	Fn2323(m, e)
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
		J = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		a = m.M
		d = J
		goto a
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(i+52)))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if t == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if K == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	L = m.G0
	h = L - 16
	m.G0 = h
	c = Fn509(m, l1)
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
	V = Fn513(m, l0, g, l2)
	a = m.M
	d = V
	goto a
f:
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn4454(m, ae, 16789876, b)
	a = m.M
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if Z == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4454(m, ab, 17023924, b+16)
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
	Y = Fn513(m, l0, -1, l2)
	a = m.M
	d = Y
	goto a
l:
	v = Fn1792(m, c)
	a = m.M
	if v != -1 {
		f = v
		goto h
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
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn4470(m, x, P)
	a = m.M
	if Q == O {
		goto c
	}
	Fn4460(m, j)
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
h:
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
	Fn2323(m, c)
	a = m.M
	g = f
	goto d
c:
	f = -1
	goto h
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	U = Fn4459(m, j, u, 16846570, h)
	a = m.M
	goto c
p:
	y = -2147483648
	goto q
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, I, J, b, K, L, N, d, O, r, s, t, u, P, k, l int32
	var v, Q, e, w, x, R, y, c, z, A, n, S, B, T, C, D int32
	var E, o, U, V, f, p, F, g, h, W, X, Y, Z, aa, ab, q int32
	var ac, G, H, ad, i int32
	if uint32(l2) < 2 {
		goto h
	}
	j = 0
	I = Fn4626(m, 16849342, l2, j, 1)
	a = m.M
	if I == j {
		i = j
		goto a
	}
h:
	if l2 < 1 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn509(m, J)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	y = -1
l:
	c = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if c != -1 {
		goto m
	}
j:
	n = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if B == n {
		C = n
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = T
n:
	if C != 0 {
		i = n
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D == 0 {
		goto b
	}
	f = D
	p = -1
g:
	F = f + p
	if F < 0 {
		goto o
	}
	g = f
	h = F
p:
	if h < g {
		goto q
	}
o:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, X, 16906253)
	a = m.M
	return W
a:
	return i
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Y < 1 {
		goto r
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aa, 16923658)
	a = m.M
	return Z
s:
	if -1 < c {
		g = o
		h = c
		goto p
	}
	f = o
	p = c
	goto g
b:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, V, 16780886)
	a = m.M
	return U
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 0 {
		goto s
	}
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E == 0 {
		goto b
	}
	f = E
	p = -1
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&1 == 0 {
		N = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, N, 16928100)
		a = m.M
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		O = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = O * (1 - d&3)
		goto e
	}
	r = 3
	s = int32(uint32(d) >> (uint(r) % 32))
	t = d & r
	u = s<<2 + b
	P = *(*int32)(unsafe.Add(a, uint32(u+8)))
	k = P
	l = u + 4
	v = s + -1
t:
	if 3 < uint32(k) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	e = Q | k<<30
	w = v + -1
	if 0 < w {
		k = e
		l = l + -4
		v = w
		goto t
	}
	if e < 0 {
		goto u
	}
	c = e * (1 - t)
	goto e
c:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, R, 16800745)
	a = m.M
	goto d
u:
	if uint32(t) < 2 {
		goto c
	}
	x = -2147483648
	if e == x {
		y = x
		goto l
	}
	goto c
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = ab + h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = g - h
	if G == 0 {
		goto v
	}
	base.MemoryCopy(m, q, q+1, G)
v:
	H = 0
	ad = Fn674(m, l0, g+-1)
	a = m.M
	if ad < H {
		i = H
		goto a
	}
	i = ac<<4 + 19674560
	goto a
}
func Fn883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ag, ah, ai, s, aj, E, F, G, H, ak, x, y, I, al, t int32
	var J, K, am, L, u, N, O, z, an, P, ao, Q, A, b, ap, R int32
	var v, aq, ar, as, at, au, d, S, av, T, l, B, j, n, o, aw int32
	var ax, U, p, k, ay, az, aA, aB, e, V, aC, W, X, Y, f, Z int32
	var aa, w, aD, aE, aF, aG, aH, g, ab, aI, ac, q, C, h, i, ad int32
	var ae, af, aJ, D, r int32
	_ = aw
	c = Fn509(m, l1)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	L = -1
o:
	u = L
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if u != -1 {
		A = u
		goto p
	}
m:
	z = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if P == z {
		Q = z
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ao
q:
	if Q != 0 {
		r = z
		goto c
	}
	A = -1
p:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b < A {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ap != 19575216 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		D = l0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	D = l0
l:
	r = D
c:
	return r
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&1 == 0 {
		ai = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ai, 16928100)
		a = m.M
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(s)) {
		aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
		u = aj * (1 - s&3)
		goto j
	}
	E = 3
	F = int32(uint32(s) >> (uint(E) % 32))
	G = s & E
	H = F<<2 + c
	ak = *(*int32)(unsafe.Add(a, uint32(H+8)))
	x = ak
	y = H + 4
	I = F + -1
t:
	if 3 < uint32(x) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	t = al | x<<30
	J = I + -1
	if 0 < J {
		x = t
		y = y + -4
		I = J
		goto t
	}
	if t < 0 {
		goto u
	}
	u = t * (1 - G)
	goto j
e:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, am, 16800745)
	a = m.M
	goto i
u:
	if uint32(G) < 2 {
		goto e
	}
	K = -2147483648
	if t == K {
		L = K
		goto o
	}
	goto e
r:
	n = 0
	o = A - b
	aw = base.B2i32(n < o)
	if n < o {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ax != 19575216 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		i = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	i = l0
d:
	ad = i + 16
	ae = ad + o
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch af + -43 {
	case 0, 2:
		goto x
	default:
		r = i
		goto c
	}
s:
	v = l0 + 16
	if -1 < b {
		goto y
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ar, 16883995)
	a = m.M
	j = aq
a:
	return j
y:
	if v == 0 {
		goto z
	}
	if b == 1 {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		j = as*24 + 19690980
		goto a
	}
z:
	if b == 0 {
		j = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, au, 16905618)
		a = m.M
		j = at
		goto a
	}
	d = Fn2589(m, b+17)
	a = m.M
	if d == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = S + 1
B:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(av)
	l = d
C:
	if v == 0 {
		B = l
		goto f
	}
	if b == 0 {
		B = l
		goto f
	}
	base.MemoryCopy(m, l+16, v, b)
	j = l
	goto a
f:
	j = B
	goto a
A:
	T = Fn4493(m)
	a = m.M
	if T != 0 {
		l = T
		goto C
	}
	B = 0
	goto f
w:
	w = l0 + 16
	if -1 < b {
		goto D
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aE, 16883995)
	a = m.M
	h = aD
b:
	if h == 0 {
		r = n
		goto c
	}
	i = h
	goto d
v:
	if n < o {
		goto E
	}
	p = 0
F:
	k = p + b
	if -1 < k {
		goto G
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, az, 16883995)
	a = m.M
	f = ay
g:
	if f == 0 {
		r = n
		goto c
	}
	Z = f + 16
	if p == 0 {
		goto H
	}
	base.MemoryFill(m, Z, int32(48), p)
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aa != 0 {
		goto I
	}
	i = f
	goto d
E:
	p = o
	goto F
G:
	if k == 0 {
		f = 19690960
		goto g
	}
	if !(uint32(k) < 2147483631) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aB, 16905618)
		a = m.M
		f = aA
		goto g
	}
	e = Fn2589(m, k+17)
	a = m.M
	if e == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = V + 1
K:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = k
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k+16))) = uint8(aC)
	X = e
L:
	Y = X
M:
	f = Y
	goto g
J:
	W = Fn4493(m)
	a = m.M
	if W != 0 {
		X = W
		goto L
	}
	Y = 0
	goto M
I:
	base.MemoryCopy(m, Z+p, l0+16, aa)
	i = f
	goto d
D:
	if w == 0 {
		goto N
	}
	if b == 1 {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		h = aF*24 + 19690980
		goto b
	}
N:
	if b == 0 {
		h = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aH, 16905618)
		a = m.M
		h = aG
		goto b
	}
	g = Fn2589(m, b+17)
	a = m.M
	if g == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ab + 1
P:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(aI)
	q = g
Q:
	if w == 0 {
		C = q
		goto h
	}
	if b == 0 {
		C = q
		goto h
	}
	base.MemoryCopy(m, q+16, w, b)
	h = q
	goto b
h:
	h = C
	goto b
O:
	ac = Fn4493(m)
	a = m.M
	if ac != 0 {
		q = ac
		goto Q
	}
	C = 0
	goto h
x:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(af)
	aJ = 48
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aJ)
	D = i
	goto l
}
func Fn1015(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, b, aF, f, R, S, T, aG, aH, aI, p, aJ, q, r, aK, U int32
	var V, c, g, k, s, aL, aM, W, X, aN, aO, aP, aQ, Y, aR, aS int32
	var t, aT, aU, aV, u, Z, aW, aa, aX, h, v, l, w, aY, aZ, ab int32
	var ac, a0, a1, a2, a3, ad, a4, a5, x, a6, a7, a8, y, ae, a9, af int32
	var ag, ah, ai, z, A, ba, aj, bb, bc, bd, ak, be, bf, B, bg, bh int32
	var bi, C, al, D, bj, am, bk, an, d, i, n, E, bl, bm, ao, ap int32
	var bn, bo, bp, bq, aq, br, bs, F, bt, bu, bv, G, ar, bw, as, bx int32
	var j, H, o, I, by, bz, at, au, bA, bB, bC, bD, av, bE, bF, J int32
	var bG, bH, bI, K, aw, bJ, ax, ay, bK, bL, L, N, bM, az, bN, bO int32
	var bP, aA, bQ, bR, O, bS, bT, bU, P, aB, Q, bV, aC, bW, aD, e int32
	aE = m.G0
	b = aE - 16
	m.G0 = b
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+24))))
	if aF&928 != 0 {
		e = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = l0 + 12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 4
	aG = *(*int32)(unsafe.Add(a, uint32(S+T)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&T != 0 {
		goto k
	}
	Fn4503(m, 16937735, 96)
	a = m.M
	p = -1
l:
	if p < 1 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	q = aJ + 16
	r = 0
n:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if aK == 19619644 {
		goto o
	}
	U = r + 1
	if p != U {
		q = q + 4
		r = U
		goto n
	}
	V = 1
	if V <= f {
		goto c
	}
	e = V
a:
	m.G0 = b + 16
	return e
b:
	e = 1
	goto a
c:
	d = 0
p:
	i = b + 14
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	E = n & 255
	if 232 < uint32(E) {
		goto q
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bl)
d:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if bx != 33 {
		goto r
	}
	j = b + 12
	H = d + -1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0+H<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(o)
	I = o & 255
	if 232 < uint32(I) {
		goto s
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(by)
e:
	ay = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bK != 80 {
		e = ay
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if bL&255 != 7 {
		e = ay
		goto a
	}
r:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d<<1+128))))
	N = L & 255
	if uint32(N) < 233 {
		Q = N
		goto f
	}
	switch L&255 + -253 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		O = N
	}
v:
	if O != 237 {
		P = O
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+76)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+d))))
	P = bU
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[11]))))
	if aB != 0 {
		aC = aB
		goto x
	}
	Q = P
f:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))))
	aC = bV
x:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aC&255)+uint32(_consts[12]))))
	aD = bW + 1 + d
	if aD < f {
		d = aD
		goto p
	}
	goto b
m:
	if f < 1 {
		goto b
	}
	goto c
k:
	aI = *(*int32)(unsafe.Add(a, uint32(S+8)))
	p = aI
	goto l
o:
	if f < 1 {
		goto b
	}
	c = 0
y:
	g = b + 14
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(k)
	s = k & 255
	if 232 < uint32(s) {
		goto z
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aL)
g:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if aX != 33 {
		goto h
	}
	h = b + 12
	v = c + -1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+v<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
	w = l & 255
	if 232 < uint32(w) {
		goto A
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ah != 80 {
		goto B
	}
	if ag == 7 {
		goto h
	}
B:
	ai = 0
	if ah != 81 {
		e = ai
		goto a
	}
	if ag != r {
		e = ai
		goto a
	}
h:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c<<1+128))))
	A = z & 255
	if uint32(A) < 233 {
		D = A
		goto j
	}
	switch z&255 + -253 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		B = A
	}
E:
	if B != 237 {
		C = B
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+76)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+c))))
	C = bi
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[11]))))
	if al != 0 {
		am = al
		goto G
	}
	D = C
j:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))))
	am = bj
G:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(am&255)+uint32(_consts[12]))))
	an = bk + 1 + c
	if an < f {
		c = an
		goto y
	}
	goto b
z:
	switch k&255 + -253 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		t = s
	}
J:
	if t != 237 {
		u = t
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+76)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+c))))
	u = aV
K:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))))
	if Z != 0 {
		aa = Z
		goto L
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))))
	aa = aW
L:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	goto g
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ+68)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+c*aR+1))))
	t = aS
	goto J
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>(uint(W)%32))<<2+W)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X+17))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aP)
	goto g
A:
	switch l&255 + -253 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		x = w
	}
O:
	if x != 237 {
		y = x
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+76)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+v))))
	y = a8
P:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[11]))))
	if ae != 0 {
		af = ae
		goto Q
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))))
	af = a9
Q:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	goto i
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ad = *(*int32)(unsafe.Add(a, uint32(a3+68)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v*a4+1))))
	x = a5
	goto O
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ab = 8
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+int32(uint32(l)>>(uint(ab)%32))<<2+ab)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+17))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a2)
	goto i
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ak = *(*int32)(unsafe.Add(a, uint32(bd+68)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak+c*be+1))))
	B = bf
	goto E
D:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aj = 8
	bb = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(z)>>(uint(aj)%32))<<2+aj)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	D = bc
	goto j
q:
	switch n&255 + -253 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		F = E
	}
T:
	if F != 237 {
		G = F
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+76)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+d))))
	G = bv
U:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	if ar != 0 {
		as = ar
		goto V
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))))
	as = bw
V:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(as)
	goto d
R:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aq = *(*int32)(unsafe.Add(a, uint32(bq+68)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq+d*br+1))))
	F = bs
	goto T
S:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ao = 8
	ap = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(n)>>(uint(ao)%32))<<2+ao)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap+17))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bp)
	goto d
s:
	switch o&255 + -253 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		J = I
	}
Y:
	if J != 237 {
		K = J
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+76)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+H))))
	K = bI
Z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[11]))))
	if aw != 0 {
		ax = aw
		goto aa
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))))
	ax = bJ
aa:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ax)
	goto e
W:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	av = *(*int32)(unsafe.Add(a, uint32(bD+68)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(av+H*bE+1))))
	J = bF
	goto Y
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	at = 8
	au = *(*int32)(unsafe.Add(a, uint32(bz+int32(uint32(o)>>(uint(at)%32))<<2+at)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au+17))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bC)
	goto e
t:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aA = *(*int32)(unsafe.Add(a, uint32(bP+68)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA+d*bQ+1))))
	O = bR
	goto v
u:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	az = 8
	bN = *(*int32)(unsafe.Add(a, uint32(bM+int32(uint32(L)>>(uint(az)%32))<<2+az)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+16))))
	Q = bO
	goto f
}
func Fn1050(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var b, d, c, e, i, j, k, l, n, o, f, g, h, p, q, r float64
	var s float64
	var t, u int64
	var v, w int32
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(b, float64(0)) != 0 {
		goto d
	}
	d = b
e:
	c = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_lt(c, float64(0)) != 0 {
		goto f
	}
	e = c
g:
	if base.F64_ge(d, e) == 0 {
		goto h
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto i
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, _consts[13])) = 18
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	return
a:
	return
b:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto a
	}
	if base.F64_eq(h, h) != 0 {
		goto a
	}
	p = math.Float64frombits(uint64(0x7ff0000000000000))
	v = base.F64_eq(base.F64_abs(c), p)
	w = base.F64_eq(base.F64_abs(b), p)
	if w != 0 {
		goto j
	}
	if v == 0 {
		goto a
	}
j:
	if v != 0 {
		goto k
	}
	q = float64(0)
l:
	r = float64(0)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(base.F64_mul(base.F64_copysign(q, c), base.F64_neg(l1)), r)
	if w != 0 {
		goto m
	}
	s = r
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_mul(l1, base.F64_copysign(s, b)), float64(0))
	goto a
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = f
	if base.F64_eq(g, g) != 0 {
		goto a
	}
	h = f
	goto b
i:
	l = base.F64_div(c, b)
	n = base.F64_add(base.F64_mul(c, l), b)
	o = base.F64_div(l1, n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	f = base.F64_div(base.F64_mul(l, base.F64_neg(l1)), n)
	g = o
	goto c
h:
	if base.F64_ge(e, d) == 0 {
		goto o
	}
	i = base.F64_div(b, c)
	j = base.F64_add(base.F64_mul(b, i), c)
	k = base.F64_div(base.F64_mul(l1, i), j)
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	f = base.F64_div(base.F64_neg(l1), j)
	g = k
	goto c
d:
	d = base.F64_neg(b)
	goto e
f:
	e = base.F64_neg(c)
	goto g
o:
	u = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
k:
	q = float64(1)
	goto l
m:
	s = float64(1)
	goto n
}
func Fn1096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, f, z, h, A, B, C, D, c, k, d, b, E, l, n, o int32
	var p, i, q, F, r, G, s, t, H, I, g, u, J, K, L, v int32
	var j, w, x, e int32
	_ = D
	y = m.G0
	f = y - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = z & 655
	switch h + -1 {
	case 0:
		c = 287
		goto a
	case 1, 4, 5, 6:
		goto c
	case 2:
		goto f
	case 3:
		goto g
	case 7:
		goto h
	default:
	}
	switch h + -128 {
	case 0:
		goto i
	case 1:
		goto c
	case 2:
		goto j
	default:
	}
	if h == 642 {
		goto k
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = Fn4454(m, C, 16815080, f)
	a = m.M
	e = B
b:
	m.G0 = f + 16
	return e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	b = Fn2863(m, 19579712, d)
	a = m.M
	if b == d {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if E&64 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = *(*int32)(unsafe.Add(a, uint32(l+3836)))
	o = n + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	q = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p | F&3
	r = l + 3824
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = i
d:
	if b == 0 {
		e = d
		goto b
	}
	if l0 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	t = Fn9540(m, k)
	a = m.M
	if -1 < t {
		goto l
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, I, 16876201)
	a = m.M
	j = H
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	if j != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = d
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = d
		goto b
	}
	Fn2323(m, b)
	a = m.M
	e = d
	goto b
k:
	c = 293
	goto a
f:
	c = 292
	goto a
h:
	c = 291
	goto a
g:
	c = 290
	goto a
j:
	c = 289
	goto a
i:
	c = 288
	goto a
l:
	g = 0
	u = Fn3308(m, k, t, 1, g, g)
	a = m.M
	if u == g {
		v = g
		goto o
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = Fn3312(m, K, u, J)
	a = m.M
	v = L
o:
	j = v
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto b
}
func Fn1126(m *base.Module, l0 int32) {
	a := m.M
	var h, i, g, z, j, k, l, n, A, B, o, C, D, b, p, q int32
	var c, r, s, d, t, u, e, v, w, f, x, y, E, F int32
	h = 0
	i = -4
	g = l0 + i
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	j = z & i
	k = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	n = l + 4
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A&3 | j
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	o = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == h {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+160)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ai, b, g, aj, ak, v, w, c, x, y, al, am, an, h, ao int32
	var z, A, B, C, ap, q, r, D, aq, i, E, F, ar, G, j, H int32
	var as, I, at, J, K, au, L, k, N, O, P, Q, R, S, T, U int32
	var l, av, n, o, aw, ax, V, W, X, s, Y, Z, e, ay, az, aA int32
	var aB, aa, ab, ac, ad, t, ae, aC, af, aD, p, u, ag, ah, f int32
	d = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if b == d {
		f = d
		goto a
	}
	if l2 == 0 {
		goto l
	}
	g = Fn509(m, l2)
	a = m.M
	if g != 0 {
		goto m
	}
	c = 0
f:
	if c != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		f = d
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		f = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return f
b:
	S = Fn591(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = S
	if S != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		f = d
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		f = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
l:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = R
	*(*int32)(unsafe.Add(a, uint32(b+8))) = R
	goto b
n:
	if c != 0 {
		goto p
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	G = -1
q:
	j = G
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if j != -1 {
		goto i
	}
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if I == H {
		J = H
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = at
r:
	if J == 0 {
		goto i
	}
	K = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	L = au + 88
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if k == K {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 2147483647
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aj == 19610276 {
		c = g
		goto f
	}
	ak = Fn1783(m, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	c = ak
	goto f
p:
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, an, 16928100)
		a = m.M
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(h)) {
		ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
		j = ao * (1 - h&3)
		goto h
	}
	z = 3
	A = int32(uint32(h) >> (uint(z) % 32))
	B = h & z
	C = A<<2 + c
	ap = *(*int32)(unsafe.Add(a, uint32(C+8)))
	q = ap
	r = C + 4
	D = A + -1
s:
	if 3 < uint32(q) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	i = aq | q<<30
	E = D + -1
	if 0 < E {
		q = i
		r = r + -4
		D = E
		goto s
	}
	if i < 0 {
		goto t
	}
	j = i * (1 - B)
	goto h
e:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ar, 16800745)
	a = m.M
	goto g
t:
	if uint32(B) < 2 {
		goto e
	}
	F = -2147483648
	if i == F {
		G = F
		goto q
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
o:
	l = 19619644
	av = 0
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	if o == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = ax + -1
	Fn2386(m, o)
	a = m.M
	e = o
v:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+85))))
	if az&64 != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	if aB&64 == 0 {
		p = e
		goto c
	}
w:
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	ae = e + -4
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aC&3
	af = aa + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = t
	u = e
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	if u != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		f = d
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		f = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
c:
	u = p
	goto x
u:
	V = Fn4590(m, 19637168, 2)
	a = m.M
	if V != 0 {
		e = V
		goto v
	}
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = X
	if X != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	s = 0
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < Y {
		p = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Z
	if Z != 0 {
		p = s
		goto c
	}
	Fn2323(m, l)
	a = m.M
	p = s
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19674576
	f = b
	goto a
}
func Fn1195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, o, p, q, r, s, t, u, i, v, f, g, h, w int32
	var x, y, z, A, j, b, c, B, k, C, D, d int32
	_, _ = A, D
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if o&64 != 0 {
		goto f
	}
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, q, 16912869)
	a = m.M
	d = p
a:
	m.G0 = e + 16
	return d
f:
	if l1 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&2 != 0 {
		goto h
	}
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, u, 16821211)
	a = m.M
	d = t
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i < 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	f = v
	g = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto j
	}
	if h == 19619644 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if x&1073741824 != 0 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4454(m, z, 16853835, e)
	a = m.M
	d = y
	goto a
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	if c == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	B = Fn1192(m, l0, l1)
	a = m.M
	d = B
	goto a
d:
	j = g + 1
	if i != j {
		f = f + 4
		g = j
		goto i
	}
	goto c
k:
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = Fn4454(m, C, 16854598, k)
	a = m.M
	d = k
	goto a
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, P, b, o, Q, R, S, T, j, u, U, V, W, X, Y, k int32
	var v, e, Z, w, aa, p, x, ab, ac, ad, ae, h, af, l, y, z int32
	var f, g, ag, ah, A, ai, aj, ak, al, am, an, B, C, q, D, E int32
	var F, r, s, ao, ap, G, H, i, aq, ar, as, at, I, J, K, L int32
	var au, av, n, t, N, O, c int32
	_ = Y
	d = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(o+148)))
	if Q == 381 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+156)))
	if R != 382 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(o+12)))
	T = m.G0
	j = T - 16
	m.G0 = j
	u = 1
	if l2 == 0 {
		k = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if U == 19611248 {
		goto e
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto d
	}
	c = -1
a:
	m.G0 = b + 48
	return c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 3 < uint32(Z+-2) {
		I = e
		J = e
		K = e
		L = e
		goto g
	}
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	aa = m.G0
	p = aa - w
	m.G0 = p
	x = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&x != 0 {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ae, 16900653)
	a = m.M
	i = ad
b:
	m.G0 = p + 16
	if i == 0 {
		n = l1
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = ar
	J = aq
	K = as
	L = at
g:
	au = Fn1289(m, l0, b+40, L, K, I, J)
	a = m.M
	if au == 0 {
		c = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = av
i:
	t = -1
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		c = t
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		c = t
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = t
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if V == 0 {
		k = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = Fn4454(m, X, 16804505, j)
	a = m.M
	k = W
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	af = Fn4626(m, 16839745, h, 2, 5)
	a = m.M
	if af == 0 {
		i = 0
		goto b
	}
	l = 1
	if h < l {
		i = l
		goto b
	}
	y = h & 3
	if uint32(h) < 4 {
		D = 0
		E = b
		goto j
	}
	z = 0
	f = l1 + 28
	g = b
k:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	A = 4
	ai = *(*int32)(unsafe.Add(a, uint32(g+A)))
	aj = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	al = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	B = 16
	C = g + B
	q = z + A
	if h&2147483644 != q {
		z = q
		f = f + B
		g = C
		goto k
	}
	if y == 0 {
		i = l
		goto b
	}
	D = q
	E = C
j:
	F = y
	r = D<<2 + l1 + 16
	s = E
l:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		r = r + G
		s = s + G
		goto l
	}
	i = l
	goto b
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, e, f, s, t, u, g, v, V, w, h, i, x, y, j int32
	var z, k, l, A, B, C, n, D, W, E, o, p, F, G, X, Y int32
	var q, H, Z, aa, I, J, ab, ac, K, c, L, N, O, P, Q, ad int32
	var ae, R, S, af, ag, T, U, ah, ai, aj, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d != 19600108 {
		goto i
	}
	x = 0
j:
	y = 19620436
	if uint32(l2+-4) < 4294967294 {
		b = y
		goto a
	}
	if x != 0 {
		b = y
		goto a
	}
	if l2 != 3 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19600108 {
		goto e
	}
	z = 19600108
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto l
	}
	l = j
m:
	if l != z {
		goto n
	}
	p = 1
f:
	if p != 0 {
		goto e
	}
	c = 19620436
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	O = 19571608
	if c == O {
		goto o
	}
	P = O
p:
	return P
i:
	r = 19600108
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto q
	}
	f = d
r:
	if f != r {
		goto s
	}
	i = 1
h:
	x = base.B2i32(i == 0)
	goto j
c:
	i = h
	goto h
q:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if u < 1 {
		h = t
		goto c
	}
	g = e + 16
	v = u
t:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == r {
		goto u
	}
	w = v + -1
	if w == 0 {
		h = t
		goto c
	}
	g = g + 4
	v = w
	goto t
v:
	h = 0
	goto c
s:
	s = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if s != 0 {
		f = s
		goto r
	}
	goto v
u:
	i = 1
	goto h
a:
	return b
k:
	Q = 24
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	if ad != ae {
		b = 19571624
		goto a
	}
	R = 0
	S = 8
	af = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	T = Fn2344(m, af, ag, 2)
	a = m.M
	if T < R {
		b = R
		goto a
	}
	if T == 0 {
		b = 19571624
		goto a
	}
	U = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	aj = Fn2341(m, ah, ai, 2)
	a = m.M
	b = aj
	goto a
e:
	F = 19571624
	G = 24
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+G))))
	if X != Y {
		c = F
		goto b
	}
	q = 0
	H = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	I = Fn2344(m, Z, aa, 2)
	a = m.M
	if I < q {
		b = q
		goto a
	}
	if I == 0 {
		c = F
		goto b
	}
	J = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = Fn2341(m, ab, ac, 2)
	a = m.M
	if K == 0 {
		b = q
		goto a
	}
	c = K
	goto b
d:
	p = o
	goto f
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if C < 1 {
		o = B
		goto d
	}
	n = k + 16
	D = C
w:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W == z {
		goto x
	}
	E = D + -1
	if E == 0 {
		o = B
		goto d
	}
	n = n + 4
	D = E
	goto w
y:
	o = 0
	goto d
n:
	A = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if A != 0 {
		l = A
		goto m
	}
	goto y
x:
	p = 1
	goto f
o:
	P = 19571624
	goto p
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16797050)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16970978
		A = m.G0
		k = 16
		i = A - k
		m.G0 = i
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
		Fn4472(m, 16850923, b, 0)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	if n == 255 {
		goto g
	}
	B = n + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = uint8(B)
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
	Fn2323(m, f)
	a = m.M
	c = e
	goto a
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, X, d, b, n, Y, e, o, Z, aa, ab, x, y, f, ac, z int32
	var A, ad, B, ae, C, D, af, E, F, G, ag, g, H, I, J, i int32
	var j, p, q, K, L, r, N, O, h, s, P, Q, t, ah, ai, aj int32
	var R, S, ak, u, k, T, v, w, U, V, W, al, c int32
	_ = af
	l = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	b = Fn2060(m, l1, l)
	a = m.M
	if b == l {
		c = l
		goto a
	}
	n = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if o == 19614240 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2866(m, o, 19614240)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
g:
	m.G0 = e + 16
	if -1 < p {
		goto k
	}
	q = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		c = q
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		c = q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = r
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		goto c
	}
	c = r
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 19646544 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if x != -1 {
		G = x
		goto h
	}
m:
	y = Fn2347(m, l2)
	a = m.M
	if y != -1 {
		G = y
		goto h
	}
	f = Fn4477(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if ac == z {
		goto n
	}
	Fn4456(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto g
h:
	ag = Fn1934(m, b, l2, G, e+12)
	a = m.M
	if ag != -3 {
		goto o
	}
	i = 0
	j = -1
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	p = j
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A != 19614240 {
		goto p
	}
	C = 17017318
	D = z
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4454(m, D, C, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
	goto d
p:
	ad = Fn2866(m, A, 19614240)
	a = m.M
	if ad != 0 {
		goto r
	}
	B = 17017359
s:
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = ae
	goto q
r:
	B = 17017318
	goto s
o:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		H = 0
		i = H
		j = H
		goto e
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		i = g
		j = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	i = g
	j = I
	goto e
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = al
	goto a
c:
	Fn2323(m, b)
	a = m.M
	goto f
l:
	h = Fn2349(m, l0, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if h != 0 {
		goto t
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = s
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = s
	goto a
t:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if ah&32 != 0 {
		goto u
	}
	if t == 19614240 {
		goto v
	}
	ai = Fn2866(m, t, 19614240)
	a = m.M
	if ai == 0 {
		goto w
	}
v:
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aj, 16789825)
	a = m.M
	u = -1
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < u {
		goto x
	}
	if 1073741823 < k {
		goto j
	}
	T = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		c = v
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	if V != 0 {
		c = v
		goto a
	}
	Fn2323(m, w)
	a = m.M
	c = v
	goto a
u:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
y:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
z:
	ak = Fn1946(m, b, l2, h)
	a = m.M
	u = ak
	goto i
w:
	Fn4503(m, 16937485, 2799)
	a = m.M
	u = -1
	goto i
x:
	if 1073741823 < k {
		goto f
	}
	W = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn1679(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, h, d, aB, n, J, K, aC, c, aD, v, aE, aF, aG, aH, aI int32
	var L, aJ, N, aK, aL, O, aM, aN, i, aO, j, g, aP, P, Q, aQ int32
	var aR, B, R, r, aS, C, S, T, D, U, aT, aU, aV, V, W, aW int32
	var E, s, X, aX, b, aY, aZ, o, Y, a0, a1, w, Z, aa, F, ab int32
	var a2, a3, a4, ac, x, k, ad, ae, af, G, ag, H, ah, ai, a5, aj int32
	var ak, al, am, l, f, an, t, y, a6, I, a7, a8, ao, u, z, a9 int32
	var ap, aq, ar, as, at, p, au, av, ba, aw, ax, ay, bb, az, bc, A int32
	var q, e int32
	_, _ = aI, aM
	aA = m.G0
	h = aA - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aB != 19608144 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(J) <= uint32(h) {
		i = d
		goto e
	}
	if uint32(h) < uint32(J+-16384) {
		i = d
		goto e
	}
	K = 16786071
	aC = m.G0
	c = aC - 112
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(c) < uint32(aD) {
		goto k
	}
	v = n + 44
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if aE != 0 {
		N = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	aG = base.I32_div_s(aF-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	aI = Fn4459(m, n, aH, 16832682, c+16)
	a = m.M
	L = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + L
	N = L
l:
	m.G0 = c + 112
	if N != 0 {
		e = 0
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = aN
e:
	aO = m.G0
	j = aO - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aP != 19608144 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+788)))
	if uint32(Q) <= uint32(j) {
		B = g
		goto f
	}
	if uint32(j) < uint32(Q+-16384) {
		B = g
		goto f
	}
	aQ = Fn4010(m, P, 16786071)
	a = m.M
	if aQ != 0 {
		b = 0
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	B = aR
f:
	R = 0
	r = Fn1679(m, B)
	a = m.M
	if r == R {
		b = R
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	C = Fn3330(m, 16946424, j)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		b = C
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		b = C
		goto b
	}
	Fn2323(m, r)
	a = m.M
	b = C
b:
	m.G0 = j + 16
	if b == 0 {
		e = 0
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aZ = m.G0
	o = aZ - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	Y = o + 12
	Fn3245(m, Y)
	a = m.M
	a0 = Fn3325(m, Y, 16946424, h)
	a = m.M
	if -1 < a0 {
		goto n
	}
	Fn3249(m, o+12)
	a = m.M
	w = 0
o:
	m.G0 = o + 48
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		e = w
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		e = w
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = w
a:
	m.G0 = h + 16
	return e
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F == 0 {
		goto g
	}
	ab = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(F+ab)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&ab == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if a4 < 1 {
		goto g
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac <= 1073741823 {
		goto q
	}
	e = d
	goto a
k:
	aK = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	aL = base.I32_div_s(aK-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	O = c + 32
	aM = Fn9512(m, O, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if D == 0 {
		goto h
	}
	U = 4
	aT = *(*int32)(unsafe.Add(a, uint32(D+U)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&U == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aV < 1 {
		goto h
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V <= 1073741823 {
		goto s
	}
	b = g
	goto b
h:
	W = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	E = Fn3433(m, g, 46, W, aW, 1)
	a = m.M
	if E == -2 {
		b = W
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if -1 < E {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		b = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
	b = s
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	b = g
	goto b
t:
	aX = Fn3456(m, s, 0, E)
	a = m.M
	b = aX
	goto b
n:
	a1 = Fn3264(m, o+12)
	a = m.M
	w = a1
	goto o
g:
	x = 0
	k = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if k < k {
		G = k
		goto i
	}
	if k <= -1 {
		goto u
	}
	G = k
i:
	ag = G - x
	if 1 <= ag {
		goto v
	}
	l = -1
w:
	if l == -2 {
		e = x
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < l {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
	e = f
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	e = d
	goto a
u:
	ad = k + k
	ae = 0
	if ae < ad {
		goto y
	}
	af = ae
z:
	G = af
	goto i
y:
	af = ad
	goto z
v:
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = int32(uint32(H)>>2) & 7
	if H&32 == 0 {
		goto A
	}
	if H&64 != 0 {
		goto B
	}
	ai = 28
C:
	aj = d + ai
D:
	ak = -1
	al = Fn3378(m, aj+ah*x, ah, ag, 46, 1)
	a = m.M
	if al == ak {
		goto E
	}
	am = al + x
F:
	l = am
	goto w
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aj = a5
	goto D
B:
	ai = 20
	goto C
E:
	am = ak
	goto F
x:
	t = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if l < y {
		goto G
	}
	a6 = Fn3457(m, f)
	a = m.M
	q = a6
c:
	e = q
	goto a
G:
	if l < y {
		goto H
	}
	I = y
I:
	if !(-1 < I) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, a8, 16906276)
		a = m.M
		q = a7
		goto c
	}
	ao = 19697544
	if l < t {
		A = ao
		goto d
	}
	if y <= t {
		A = ao
		goto d
	}
	u = I - t
	z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if z&64 == 0 {
		goto J
	}
	if z&32 == 0 {
		goto K
	}
	ap = f + 20
L:
	aq = ap + t
	if u != 1 {
		goto M
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	as = ar & 255
	if ar < 0 {
		goto N
	}
	at = as*24 + 19724404
O:
	q = at
	goto c
H:
	I = l
	goto I
d:
	q = A
	goto c
J:
	ax = f + 28
	ay = int32(uint32(z)>>2) & 7
	if z&32 != 0 {
		az = ax
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = bb
P:
	bc = Fn3316(m, ay, az+ay*t, u)
	a = m.M
	A = bc
	goto d
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ap = a9
	goto L
M:
	p = Fn3297(m, u, 127)
	a = m.M
	if p != 0 {
		goto Q
	}
	q = 0
	goto c
N:
	at = as<<5 + 19723380
	goto O
Q:
	au = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if au&32 == 0 {
		goto R
	}
	if au&64 != 0 {
		goto S
	}
	av = 28
T:
	aw = p + av
U:
	if u == 0 {
		A = p
		goto d
	}
	base.MemoryCopy(m, aw, aq, u)
	q = p
	goto c
R:
	ba = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aw = ba
	goto U
S:
	av = 20
	goto T
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, U, p, b, d, V, W, X, Y, h, i, Z, aa, A, f, ab int32
	var B, q, c, ac, ad, ae, af, j, k, ag, ah, C, g, ai, D, r int32
	var e, E, F, G, H, s, I, t, J, u, K, L, l, v, aj, N int32
	var O, w, P, x, Q, R, n, y, ak, S, T, o int32
	_, _, _, _ = X, ab, ae, ai
	z = -1
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = int32(uint32(U) >> 3)
	if uint32(p) < uint32(l1) {
		goto h
	}
	b = l1
i:
	d = p - b
	if d < 536870909 {
		goto j
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, W, 16845704)
	a = m.M
	c = V
b:
	if c == 0 {
		o = z
		goto a
	}
	if b < 536870909 {
		goto k
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ad, 16845704)
	a = m.M
	e = ac
c:
	if e != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = z
		goto a
	}
	F = -1
	G = E + F
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = F
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return -1
a:
	return o
h:
	b = p
	goto i
j:
	X = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto d
	}
	Y = 0
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if i == Y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = aa + -1
	Fn2386(m, i)
	a = m.M
	q = i
m:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = d<<3 | base.B2i32(d == 0)
	c = q
	goto b
d:
	if 1 < uint32(d) {
		goto n
	}
	A = 1
o:
	f = Fn2589(m, A<<2+12)
	a = m.M
	if f == 0 {
		ab = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = B + 1
p:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	q = f
	goto m
n:
	A = d
	goto o
l:
	H = l0 + 12
	s = b << 2
	if s == 0 {
		goto q
	}
	base.MemoryCopy(m, e+12, H, s)
q:
	I = d << 2
	if I == 0 {
		goto r
	}
	base.MemoryCopy(m, c+12, H+s, I)
r:
	t = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(uint32(J) >> 3)
	if u == 0 {
		goto e
	}
	K = 3
	L = u << 2
	l = 0
	v = u<<(uint(K)%32) | J&K
s:
	aj = *(*int32)(unsafe.Add(a, uint32(t+L+l)))
	if aj != 0 {
		goto t
	}
	N = l + -4
	if L+N != 0 {
		l = N
		v = v + -8
		goto s
	}
	O = 1
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = O
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	w = e + 8
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(P) >> 3)
	if x == 0 {
		goto f
	}
	Q = 3
	R = x << 2
	n = 0
	y = x<<(uint(Q)%32) | P&Q
v:
	ak = *(*int32)(unsafe.Add(a, uint32(w+R+n)))
	if ak != 0 {
		goto w
	}
	S = n + -4
	if R+S != 0 {
		n = S
		y = y + -8
		goto v
	}
	T = 1
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	o = 0
	goto a
k:
	ae = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto g
	}
	af = 0
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if k == af {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = ah + -1
	Fn2386(m, k)
	a = m.M
	r = k
y:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = b<<3 | base.B2i32(b == 0)
	e = r
	goto c
g:
	if 1 < uint32(b) {
		goto z
	}
	C = 1
A:
	g = Fn2589(m, C<<2+12)
	a = m.M
	if g == 0 {
		ai = Fn4493(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	D = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = D + 1
B:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	r = g
	goto y
z:
	C = b
	goto A
t:
	if l == 0 {
		goto e
	}
	O = v
	goto u
w:
	if n == 0 {
		goto f
	}
	T = y
	goto x
}
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, L, o, p, N, O, q, b, P, r, Q, R, s, e, t int32
	var u, f, v, g, h, w, x, y, i, z, S, A, j, k, B, T int32
	var C, D, U, E, F, G, H, I, l, J, n, V, W, X, d int32
	_ = U
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L != 19646544 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o != -1 {
		n = o
		goto d
	}
g:
	p = Fn2347(m, l1)
	a = m.M
	if p != -1 {
		n = p
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	q = O + 88
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if P == r {
		goto h
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	s = R + 88
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	if e == Q {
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
	Fn2323(m, e)
	a = m.M
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, l1)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		d = -1
		goto b
	}
	l = -1
	J = I + l
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if J != 0 {
		d = l
		goto b
	}
	Fn2323(m, l2)
	a = m.M
	d = l
b:
	m.G0 = c + 16
	return d
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if V != 19614452 {
		goto i
	}
	W = Fn1961(m, l0, l1, n, l2)
	a = m.M
	d = W
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19614240 {
		goto j
	}
	C = 17017318
	D = r
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	U = Fn4454(m, D, C, c)
	a = m.M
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
j:
	v = 19614240
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto l
	}
	h = f
m:
	if h != v {
		goto n
	}
	k = 1
f:
	if k != 0 {
		goto o
	}
	B = 17017359
p:
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = T
	goto k
c:
	k = j
	goto f
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if y < 1 {
		j = x
		goto c
	}
	i = g + 16
	z = y
q:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == v {
		goto r
	}
	A = z + -1
	if A == 0 {
		j = x
		goto c
	}
	i = i + 4
	z = A
	goto q
s:
	j = 0
	goto c
n:
	w = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if w != 0 {
		h = w
		goto m
	}
	goto s
r:
	k = 1
	goto f
o:
	B = 17017318
	goto p
i:
	X = Fn1962(m, l0, l1, n, l2)
	a = m.M
	d = X
	goto b
}
func Fn1959(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, j, W, x, k, l, y, z, A, n, B, X, C, o, p int32
	var Y, Z, D, f, aa, ab, ac, ad, E, g, F, c, ae, G, H, d int32
	var I, af, ag, J, ah, K, ai, aj, ak, h, L, q, r, N, s, t int32
	var O, P, Q, u, R, al, S, v, w, am, e, T, an, U, b int32
	_, _ = Y, ac
	V = m.G0
	i = V - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19614240 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if W&536870912 != 0 {
		goto b
	}
	x = 19614240
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto i
	}
	l = j
j:
	if l != x {
		goto k
	}
	p = 1
e:
	if p != 0 {
		goto b
	}
	Y = 0
	Z = m.G0
	D = 16
	f = Z - D
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2698
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = Fn4459(m, aa, ab, 16855515, f)
	a = m.M
	m.G0 = f + D
	b = 0
a:
	m.G0 = i + 16
	return b
b:
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	E = Fn1934(m, l0, 19699392, ad, i+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < 1073741824 {
		goto m
	}
	c = g | 1
n:
	if E != -3 {
		goto o
	}
	b = 0
	goto a
c:
	p = o
	goto e
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A < 1 {
		o = z
		goto c
	}
	n = k + 16
	B = A
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X == x {
		goto q
	}
	C = B + -1
	if C == 0 {
		o = z
		goto c
	}
	n = n + 4
	B = C
	goto p
r:
	o = 0
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if y != 0 {
		l = y
		goto j
	}
	goto r
q:
	p = 1
	goto e
s:
	q = c & -2
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 19619052 {
		goto t
	}
	N = 19619052
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto u
	}
	t = r
v:
	if t != N {
		goto w
	}
	w = 1
f:
	if w == 0 {
		e = q
		goto x
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(q+8)))
	e = am
x:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	if c&1 != 0 {
		b = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	U = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		b = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = e
	goto a
g:
	ae = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	if H == ae {
		goto z
	}
	d = H
A:
	I = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < I {
		goto B
	}
	if I == 1 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	J = ag & -2
	ah = *(*int32)(unsafe.Add(a, uint32(J+120)))
	if uint32(J+ah<<1+128) <= uint32(af) {
		goto h
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if K != 0 {
		d = K
		goto A
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(G+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3844)))
	h = aj
C:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	b = h
	goto a
o:
	if c != 1 {
		goto s
	}
	goto g
l:
	if E != -3 {
		goto g
	}
	b = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	c = g
	goto n
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d+16)))
	h = ak
	goto C
d:
	w = v
	goto f
u:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if Q < 1 {
		v = P
		goto d
	}
	u = s + 16
	R = Q
D:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if al == N {
		goto E
	}
	S = R + -1
	if S == 0 {
		v = P
		goto d
	}
	u = u + 4
	R = S
	goto D
F:
	v = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if O != 0 {
		t = O
		goto v
	}
	goto F
E:
	w = 1
	goto f
}
func Fn2019(m *base.Module, l0 int32) {
	a := m.M
	var t, u, v, w, x, aa, o, y, b, c, z, p, A, q, ab, B int32
	var C, ac, ad, ae, D, af, ag, ah, E, r, F, d, G, H, I, s int32
	var ai, J, e, aj, f, K, g, L, N, h, O, P, Q, i, R, j int32
	var S, T, k, U, V, W, ak, al, l, X, am, Y, n, Z, an, ao int32
	var ap int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		v = t
		goto l
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = u
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if w == 0 {
		o = v
		goto m
	}
	x = 0
	Fn1942(m, w, 5, l0, x, x)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aa
m:
	if 1073741823 < o {
		goto a
	}
	y = o + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	z = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	if p == 0 {
		goto n
	}
	A = -4
	q = l0 + A
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	B = ab & A
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	C = p + 4
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac&3 | B
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	D = ae + 3824
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = af + -1
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ag & 1
n:
	if c == 0 {
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if ah != 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		goto p
	}
	r = c + 4
	F = E
q:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	I = F + -1
	if I != 0 {
		r = r + 4
		F = I
		goto q
	}
p:
	Fn2582(m, c)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + -1
	if s != 1 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	J = int32(1) << (uint(ai) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if aj == 0 {
		goto r
	}
	if e < 1 {
		goto d
	}
	f = int32(int64(J)+int64(b)) + 24
	K = e
s:
	g = *(*int32)(unsafe.Add(a, uint32(f+-4)))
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
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	Q = K + -1
	if Q != 0 {
		f = f + 8
		K = Q
		goto s
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if ak != 3 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if al != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if 79 < uint32(X) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Y != 19611248 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	if 79 < uint32(Z) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = l0
	return
a:
	return
o:
	if b == 0 {
		goto k
	}
	goto j
c:
	goto k
r:
	if e < 1 {
		goto d
	}
	i = int32(int64(J)+int64(b)) + 28
	R = e
v:
	j = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if j == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	W = R + -1
	if W != 0 {
		i = i + 12
		R = W
		goto v
	}
	goto d
g:
	Fn2582(m, b)
	a = m.M
	goto c
t:
	ap = *(*int32)(unsafe.Add(a, uint32(Y+160)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, _consts[31]))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, S, r, s, T, U, V, t, W, bb, X, u, v, Y, Z, aa int32
	var w, x, ab, ac, ad, y, ae, bc, af, z, A, B, ag, C, D, ah int32
	var ai, aj, E, ak, bd, al, F, G, H, am, I, J, an, ao, ap, K int32
	var aq, be, ar, L, N, as, b, at, c, d, au, i, O, av, aw, ax int32
	var ay, bf, az, aA, aB, aC, aD, j, e, aE, k, P, aF, aG, aH, aI int32
	var bg, aJ, aK, aL, aM, aN, f, aO, l, Q, aP, aQ, aR, aS, bh, aT int32
	var aU, aV, aW, aX, g, aY, n, R, aZ, a0, a1, a2, bi, a3, a4, a5 int32
	var a6, a7, h, a8, a9, o, ba, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19634640 {
		goto a
	}
	if q == 19635216 {
		goto a
	}
	S = 19634640
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto w
	}
	s = q
x:
	if s != S {
		goto y
	}
	v = 1
i:
	if v != 0 {
		goto a
	}
	Y = l1 + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = 19635216
	w = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if w != 0 {
		goto z
	}
	x = Z
A:
	if x != aa {
		goto B
	}
	A = 1
j:
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(Y)))
	if B == 19613064 {
		goto a
	}
	ag = 19613064
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto C
	}
	D = B
D:
	if D != ag {
		goto E
	}
	G = 1
k:
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 19613376 {
		goto a
	}
	am = 19613376
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto F
	}
	J = H
G:
	if J != am {
		goto H
	}
	N = 1
l:
	if N == 0 {
		return 19620436
	}
a:
	as = 0
	b = Fn501(m, l0)
	a = m.M
	if b < as {
		p = as
		goto d
	}
	at = 0
	c = Fn501(m, l1)
	a = m.M
	if c < at {
		p = at
		goto d
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2, 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	default:
	}
b:
	o = 19571624
N:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + 1
	p = o
d:
	return p
e:
	v = u
	goto i
w:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if V < 1 {
		u = U
		goto e
	}
	t = r + 16
	W = V
O:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if bb == S {
		goto P
	}
	X = W + -1
	if X == 0 {
		u = U
		goto e
	}
	t = t + 4
	W = X
	goto O
Q:
	u = 0
	goto e
y:
	T = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if T != 0 {
		s = T
		goto x
	}
	goto Q
P:
	v = 1
	goto i
f:
	A = z
	goto j
z:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ad < 1 {
		z = ac
		goto f
	}
	y = w + 16
	ae = ad
R:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if bc == aa {
		goto S
	}
	af = ae + -1
	if af == 0 {
		z = ac
		goto f
	}
	y = y + 4
	ae = af
	goto R
T:
	z = 0
	goto f
B:
	ab = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ab != 0 {
		x = ab
		goto A
	}
	goto T
S:
	A = 1
	goto j
g:
	G = F
	goto k
C:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aj < 1 {
		F = ai
		goto g
	}
	E = C + 16
	ak = aj
U:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if bd == ag {
		goto V
	}
	al = ak + -1
	if al == 0 {
		F = ai
		goto g
	}
	E = E + 4
	ak = al
	goto U
W:
	F = 0
	goto g
E:
	ah = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ah != 0 {
		D = ah
		goto D
	}
	goto W
V:
	G = 1
	goto k
h:
	N = L
	goto l
F:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ap < 1 {
		L = ao
		goto h
	}
	K = I + 16
	aq = ap
X:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if be == am {
		goto Y
	}
	ar = aq + -1
	if ar == 0 {
		L = ao
		goto h
	}
	K = K + 4
	aq = ar
	goto X
Z:
	L = 0
	goto h
H:
	an = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if an != 0 {
		J = an
		goto G
	}
	goto Z
Y:
	N = 1
	goto l
m:
	if a9 != 0 {
		o = 19571608
		goto N
	}
	goto b
c:
	a8 = 0
	if h < a8 {
		p = a8
		goto d
	}
	a9 = h
	goto m
n:
	g = Fn591(m, l1)
	a = m.M
	if g != 0 {
		goto aa
	}
	a7 = -1
ab:
	h = a7
	goto c
M:
	if uint32(b) < uint32(c) {
		goto b
	}
	goto n
L:
	if uint32(c) < uint32(b) {
		goto n
	}
	goto b
J:
	if uint32(c) < uint32(b) {
		goto b
	}
	f = Fn591(m, l0)
	a = m.M
	if f != 0 {
		goto ac
	}
	aX = -1
ad:
	h = aX
	goto c
I:
	if uint32(c) <= uint32(b) {
		goto b
	}
	e = Fn591(m, l0)
	a = m.M
	if e != 0 {
		goto ae
	}
	aN = -1
af:
	h = aN
	goto c
K:
	if b != c {
		j = 0
		goto ag
	}
	d = Fn591(m, l0)
	a = m.M
	if d != 0 {
		goto ah
	}
	aD = -1
ai:
	j = aD
ag:
	if l2 != 3 {
		h = j
		goto c
	}
	if j < 0 {
		h = j
		goto c
	}
	a9 = base.B2i32(j == 0)
	goto m
ah:
	au = Fn592(m, d)
	a = m.M
	if au != 0 {
		goto aj
	}
	ay = 1
ak:
	bf = Fn4469(m)
	a = m.M
	if bf != 0 {
		goto al
	}
	az = ay
am:
	aA = az
an:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	aD = aA
	goto ai
aj:
	i = au
ao:
	O = Fn597(m, l1, i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto p
	}
	Fn2323(m, i)
	a = m.M
p:
	if O <= 0 {
		aA = O
		goto an
	}
	ax = Fn592(m, d)
	a = m.M
	if ax != 0 {
		i = ax
		goto ao
	}
	ay = O
	goto ak
al:
	az = -1
	goto am
ae:
	aE = Fn592(m, e)
	a = m.M
	if aE != 0 {
		goto ap
	}
	aI = 1
aq:
	bg = Fn4469(m)
	a = m.M
	if bg != 0 {
		goto ar
	}
	aJ = aI
as:
	aK = aJ
at:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
q:
	aN = aK
	goto af
ap:
	k = aE
au:
	P = Fn597(m, l1, k)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto r
	}
	Fn2323(m, k)
	a = m.M
r:
	if P <= 0 {
		aK = P
		goto at
	}
	aH = Fn592(m, e)
	a = m.M
	if aH != 0 {
		k = aH
		goto au
	}
	aI = P
	goto aq
ar:
	aJ = -1
	goto as
ac:
	aO = Fn592(m, f)
	a = m.M
	if aO != 0 {
		goto av
	}
	aS = 1
aw:
	bh = Fn4469(m)
	a = m.M
	if bh != 0 {
		goto ax
	}
	aT = aS
ay:
	aU = aT
az:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
s:
	aX = aU
	goto ad
av:
	l = aO
aA:
	Q = Fn597(m, l1, l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2323(m, l)
	a = m.M
t:
	if Q <= 0 {
		aU = Q
		goto az
	}
	aR = Fn592(m, f)
	a = m.M
	if aR != 0 {
		l = aR
		goto aA
	}
	aS = Q
	goto aw
ax:
	aT = -1
	goto ay
aa:
	aY = Fn592(m, g)
	a = m.M
	if aY != 0 {
		goto aB
	}
	a2 = 1
aC:
	bi = Fn4469(m)
	a = m.M
	if bi != 0 {
		goto aD
	}
	a3 = a2
aE:
	a4 = a3
aF:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto u
	}
	Fn2323(m, g)
	a = m.M
u:
	a7 = a4
	goto ab
aB:
	n = aY
aG:
	R = Fn597(m, l0, n)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto v
	}
	Fn2323(m, n)
	a = m.M
v:
	if R <= 0 {
		a4 = R
		goto aF
	}
	a1 = Fn592(m, g)
	a = m.M
	if a1 != 0 {
		n = a1
		goto aG
	}
	a2 = R
	goto aC
aD:
	a3 = -1
	goto aE
}
func Fn2053(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, ar, as, A, at, B, i, C, D, o, au, av, p, E, F, aw int32
	var j, q, ax, ay, az, G, H, I, J, aA, r, aB, aC, K, L, aD int32
	var aE, aF, e, N, aG, aH, O, P, s, t, Q, f, aI, g, R, aJ int32
	var S, T, u, k, c, h, aK, U, V, W, X, Y, v, aL, Z, aa int32
	var aM, ab, ac, ad, ae, w, aN, af, ag, x, aO, ah, ai, aj, ak, y int32
	var aP, al, am, l, aQ, an, ao, aR, ap, aS, z, aT, n, aq int32
	var d int64
	_, _ = as, aC
	b = Fn2579(m, 420)
	a = m.M
	if b != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn1228(m, ar)
	a = m.M
	A = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	B = at + 88
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if i == A {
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if p == 0 {
		goto a
	}
	E = 19703716
	F = 17019958
	aw = m.G0
	j = aw - 16
	m.G0 = j
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 19614240 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ax&536870912 != 0 {
		goto c
	}
	ay = Fn2866(m, q, 19614240)
	a = m.M
	if ay != 0 {
		goto c
	}
	e = 0
e:
	m.G0 = j + 16
	if e == 0 {
		goto a
	}
	N = 4
	aG = *(*int32)(unsafe.Add(a, uint32(e+N)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&N == 0 {
		goto a
	}
	O = e + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 1 {
		goto a
	}
	s = e + 16
	t = P
	Q = 0
k:
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aI != 19646544 {
		n = t
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if g == -1 {
		n = t
		goto f
	}
	R = Fn1930(m, b, f, g)
	a = m.M
	if R != -1 {
		z = R
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aJ < 1 {
		z = -1
		goto g
	}
	S = 8
	*(*int32)(unsafe.Add(a, uint32(b+S))) = 0
	T = -1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	k = int32(int64(T<<(uint(u)%32)) ^ int64(T))
	c = g & k
	if uint32(u) < uint32(S) {
		goto l
	}
	h = b + 20
	if 15 < uint32(u) {
		goto m
	}
	aK = int32(*(*int16)(unsafe.Add(a, uint32(h+c<<1))))
	if aK < 0 {
		Z = c
		goto n
	}
	U = g
	V = c
o:
	W = 5
	X = int32(uint32(U) >> (uint(W) % 32))
	Y = 1
	v = (X + V*W + Y) & k
	aL = int32(*(*int16)(unsafe.Add(a, uint32(h+v<<(uint(Y)%32)))))
	if 0 <= aL {
		U = X
		V = v
		goto o
	}
	Z = v
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(h+Z<<1))) = uint16(aa)
	l = aa
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
p:
	*(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(aQ)%32)))+l<<3+20))) = f
	ao = b + 12
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + -1
	ap = b + 16
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
	z = l
g:
	if z == -1 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	n = aT
f:
	aq = Q + 1
	if aq < n {
		s = s + 4
		t = n
		Q = aq
		goto k
	}
a:
	return b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	au = 1542
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(au)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	*(*int64)(unsafe.Add(a, uint32(b+28))) = d
	*(*int64)(unsafe.Add(a, uint32(b+36))) = d
	*(*int64)(unsafe.Add(a, uint32(b+44))) = d
	*(*int64)(unsafe.Add(a, uint32(b+52))) = d
	*(*int64)(unsafe.Add(a, uint32(b+60))) = d
	*(*int64)(unsafe.Add(a, uint32(b+68))) = d
	*(*int64)(unsafe.Add(a, uint32(b+76))) = d
	base.MemoryFill(m, b+84, o, int32(336))
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 30
	goto b
c:
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	if az != 19646544 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	if G != -1 {
		J = G
		goto i
	}
q:
	H = Fn2347(m, E)
	a = m.M
	if H != -1 {
		J = H
		goto i
	}
	I = 0
	Fn4471(m, F, I)
	a = m.M
	e = I
	goto e
i:
	aA = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = Fn4461(m, r)
	a = m.M
	aC = Fn1934(m, p, E, J, j+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if K == aA {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if L == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	aE = Fn4470(m, L, aD)
	a = m.M
	if aE != 0 {
		goto d
	}
	Fn4471(m, F, 0)
	a = m.M
d:
	Fn4451(m, r, aB)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = aF
	goto e
l:
	x = b + 20
	aO = int32(*(*int8)(unsafe.Add(a, uint32(x+c))))
	if aO < 0 {
		al = c
		goto r
	}
	ah = g
	ai = c
s:
	aj = 5
	ak = int32(uint32(ah) >> (uint(aj) % 32))
	y = (ak + ai*aj + 1) & k
	aP = int32(*(*int8)(unsafe.Add(a, uint32(x+y))))
	if 0 <= aP {
		ah = ak
		ai = y
		goto s
	}
	al = y
r:
	am = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(x+al))) = uint8(am)
	l = am
	goto h
m:
	aM = *(*int32)(unsafe.Add(a, uint32(h+c<<2)))
	if aM < 0 {
		af = c
		goto t
	}
	ab = g
	ac = c
u:
	ad = 5
	ae = int32(uint32(ab) >> (uint(ad) % 32))
	w = (ae + ac*ad + 1) & k
	aN = *(*int32)(unsafe.Add(a, uint32(h+w<<2)))
	if 0 <= aN {
		ab = ae
		ac = w
		goto u
	}
	af = w
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(h+af<<2))) = ag
	l = ag
	goto h
}
func Fn2084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, h, q, r, R, S, s, t, b, u, T, v, w, i, U, V int32
	var W, j, d, X, e, f, Y, Z, x, y, z, k, A, B, c, aa int32
	var ab, ac, ad, C, D, E, F, l, G, ae, H, af, g, n, I, J int32
	var K, L, N, O, o, P, ag, Q, ah int32
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if h&4 == p {
		t = q
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	R = *(*int32)(unsafe.Add(a, uint32(r+16)))
	S = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = R + S
	t = q + s<<2 + (s+3)&-4 + 4
g:
	b = Fn4589(m, t, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != p))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
h:
	Fn2386(m, b)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if T&4 == 0 {
		goto b
	}
	Fn2054(m, b, l1)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
i:
	w = 8
	*(*int32)(unsafe.Add(a, uint32(b+w))) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	if l1 == 19612368 {
		goto c
	}
	if l1 == 19612156 {
		goto c
	}
	if l1 != 19612580 {
		j = 0
		goto d
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if U == 0 {
		goto j
	}
	j = i + -1
d:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	if l1 == 19611944 {
		goto k
	}
	if l1 != 19612368 {
		goto l
	}
k:
	d = 19619644
	X = 0
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if f == X {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = Z + -1
	Fn2386(m, f)
	a = m.M
	c = f
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85))))
	if ab&64 != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if ad&64 == 0 {
		g = c
		goto a
	}
o:
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	G = c + -4
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ae&3
	H = C + 3824
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	n = c
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = n
	if n != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto q
	}
	return 0
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	W = *(*int32)(unsafe.Add(a, uint32(V+16)))
	j = W + -1
	goto d
e:
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	P = b + -4
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ag&3
	Q = K + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	return b
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	goto e
a:
	n = g
	goto p
m:
	x = Fn4590(m, 19637168, 2)
	a = m.M
	if x != 0 {
		c = x
		goto n
	}
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = z
	if z != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < A {
		g = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = B
	if B != 0 {
		g = k
		goto a
	}
	Fn2323(m, d)
	a = m.M
	g = k
	goto a
q:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn2132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, h, i, j, k, ai, aj, w, x, y, p, z, A, c, ak, al int32
	var am, an, B, C, D, E, q, F, ao, G, ap, l, d, H, I, r int32
	var J, K, aq, ar, L, N, e, O, as, P, Q, n, R, s, S, T int32
	var at, au, U, V, f, W, av, X, b, Y, Z, o, aa, t, aw, ax int32
	var ab, ac, ad, ae, af, u, ag, ay, ah, az, g int32
	v = 6
	if l1&v != v {
		goto g
	}
	h = 0
	i = 19619644
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if k == h {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = aj + -1
	Fn2386(m, k)
	a = m.M
	c = k
i:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+85))))
	if al&64 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+85))))
	if an&64 == 0 {
		l = c
		goto a
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	F = c + -4
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ao&3
	G = B + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	d = c
k:
	if d == 0 {
		g = h
		goto b
	}
	H = 19615168
	I = 0
	r = *(*int32)(unsafe.Add(a, _consts[35]))
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if r&4 == I {
		N = J
		goto l
	}
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	aq = *(*int32)(unsafe.Add(a, uint32(K+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = aq + ar
	N = J + L<<2 + (L+3)&-4 + 4
l:
	e = Fn4589(m, N, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != I))<<3)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = H
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = O + 1
m:
	Fn2386(m, e)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if as&4 == 0 {
		goto c
	}
	Fn2054(m, e, H)
	a = m.M
c:
	if e == 0 {
		goto n
	}
	X = d
	b = e
o:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = X
	if l1&1 != 0 {
		goto p
	}
	Y = 32
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	if Z != 0 {
		goto r
	}
	t = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ax
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ab {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + 1
s:
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = b + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	ag = b + -4
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | ay&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	ah = ac + 3824
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = u
	g = b
b:
	return g
g:
	n = 0
	R = 19615168
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	if s&4 == n {
		V = S
		goto t
	}
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	at = *(*int32)(unsafe.Add(a, uint32(T+16)))
	au = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = at + au
	V = S + U<<2 + (U+3)&-4 + 4
t:
	f = Fn4589(m, V, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != n))<<3)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = R
	W = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < W {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = W + 1
u:
	Fn2386(m, f)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if av&4 == 0 {
		goto e
	}
	Fn2054(m, f, R)
	a = m.M
e:
	if f == 0 {
		g = n
		goto b
	}
	X = n
	b = f
	goto o
a:
	d = l
	goto k
h:
	w = Fn4590(m, 19637168, 2)
	a = m.M
	if w != 0 {
		c = w
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	p = 0
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < z {
		l = p
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = A
	if A != 0 {
		l = p
		goto a
	}
	Fn2323(m, i)
	a = m.M
	l = p
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		g = h
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		g = h
		goto b
	}
	Fn2323(m, d)
	a = m.M
	return 0
r:
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		t = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	t = o
	goto d
p:
	Y = 36
	goto q
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, o, ab, p, i, v, q, w, ac, f, b, ad, ae, g, r, af int32
	var ag, ah, x, y, k, h, ai, z, A, aj, B, ak, C, D, al, E int32
	var F, G, am, an, c, l, ao, H, ap, I, j, J, K, s, aq, ar int32
	var L, N, as, at, O, P, Q, e, R, S, au, av, aw, t, T, ax int32
	var ay, n, u, U, V, W, X, az, Y, aA, Z, d int32
	_, _, _, _ = al, am, au, aw
	aa = m.G0
	o = aa - 16
	m.G0 = o
	if l3 == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	p = ab + l2
g:
	i = 0
	v = Fn4625(m, l1, l2, i, l3, 19616256, 1, 2, i, i, o+8)
	a = m.M
	if v == i {
		d = i
		goto a
	}
	q = v
	w = p
l:
	if w == 1 {
		f = 19619644
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ac
m:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ad != 19614920 {
		goto n
	}
	ae = m.G0
	g = ae - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 19614240 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if af&536870912 != 0 {
		goto d
	}
	ag = Fn2866(m, r, 19614240)
	a = m.M
	if ag != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	c = 0
b:
	m.G0 = g + 16
	if c != 0 {
		goto o
	}
	l = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if H == l {
		I = l
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ap
p:
	if I != 0 {
		d = l
		goto a
	}
	j = Fn2347(m, b)
	a = m.M
	if j == -1 {
		d = l
		goto a
	}
	J = Fn1965(m, l0, b, f, j)
	a = m.M
	if J != 0 {
		n = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
q:
	s = Fn2125(m, l0, b, j)
	a = m.M
	if -1 < s {
		goto r
	}
	aq = Fn4469(m)
	a = m.M
	if aq != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4462(m, ar, b)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	av = Fn4477(m)
	a = m.M
	aw = Fn1971(m, l0, b, j)
	a = m.M
	Fn4487(m, av)
	a = m.M
	u = -1
h:
	if u < 0 {
		d = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
f:
	d = f
a:
	m.G0 = o + 16
	return d
k:
	if l1 == 0 {
		p = l2
		goto g
	}
	if 2 <= uint32(l2+-1) {
		p = l2
		goto g
	}
	q = l1
	w = l2
	goto l
n:
	W = 0
	X = Fn597(m, l0, b)
	a = m.M
	if X < W {
		d = W
		goto a
	}
	if X == 0 {
		goto t
	}
	az = Fn506(m, l0, b)
	a = m.M
	d = az
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	d = c
	goto a
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ah != 19646544 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x != -1 {
		G = x
		goto i
	}
u:
	y = Fn2347(m, b)
	a = m.M
	if y != -1 {
		G = y
		goto i
	}
	k = 0
	h = Fn4477(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai == z {
		goto v
	}
	Fn4456(m, h)
	a = m.M
	c = k
	goto b
i:
	am = Fn1934(m, l0, b, G, g+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = an
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 19614240 {
		goto w
	}
	C = 17017318
	D = z
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	al = Fn4454(m, D, C, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		c = k
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		c = k
		goto b
	}
	Fn2323(m, h)
	a = m.M
	c = k
	goto b
w:
	aj = Fn2866(m, A, 19614240)
	a = m.M
	if aj != 0 {
		goto y
	}
	B = 17017359
z:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = ak
	goto x
y:
	B = 17017318
	goto z
c:
	u = n
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e+4))) = j
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = t
	if t != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = e
C:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = e
	T = l0 + 52
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(ay+s<<2))) = e
	n = 0
	goto c
r:
	as = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	at = *(*int32)(unsafe.Add(a, uint32(as+s<<2)))
	if at == 0 {
		goto D
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		n = O
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		n = O
		goto c
	}
	Fn2323(m, b)
	a = m.M
	u = 0
	goto h
D:
	e = Fn2579(m, 16)
	a = m.M
	if e != 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	au = Fn4493(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = e
	goto C
t:
	Y = 0
	aA = Fn512(m, l0, b, f)
	a = m.M
	if aA < Y {
		d = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	goto f
}
func Fn2169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, f, A, B, i, j, d, k, l, b, n, C, o, p, q int32
	var r, g, s, D, t, h, u, E, c, F, G, H, I, J, v, w int32
	var K, x, y, L int32
	z = 19617476
	e = l2 * 3
	if -1 < e {
		f = 0
		A = *(*int32)(unsafe.Add(a, _consts[39]))
		B = *(*int32)(unsafe.Add(a, _consts[40]))
		i = 3
		j = *(*int32)(unsafe.Add(a, _consts[41]))
		d = Fn4589(m, (A+B*e+i)&-4, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != f))<<(uint(i)%32))
		a = m.M
		if d == f {
			l = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(d+4))) = z
			k = *(*int32)(unsafe.Add(a, _consts[42]))
			if 1073741823 < k {
			} else {
				*(*int32)(unsafe.Add(a, _consts[42])) = k + 1
			}
			Fn2386(m, d)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(d+8))) = e
			l = d
		}
		b = l
	} else {
		Fn4503(m, 16938269, 2056)
		a = m.M
		b = 0
	}
	if b == 0 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		n = b + 12
		*(*int64)(unsafe.Add(a, uint32(n))) = -4294967296
		C = 0
		o = *(*int32)(unsafe.Add(a, _consts[15]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = g
		s = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(s)))
		t = 3
		*(*int32)(unsafe.Add(a, uint32(s))) = r | D&t
		*(*int32)(unsafe.Add(a, uint32(b+72))) = C
		h = b + 76
		*(*int32)(unsafe.Add(a, uint32(b+56))) = h
		*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
		*(*int32)(unsafe.Add(a, uint32(b+64))) = h + l2<<(uint(t)%32)
		*(*int32)(unsafe.Add(a, uint32(b+60))) = h + l2<<2
		u = o + 3824
		E = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = g
		if l1 != 0 {
			c = l1
		} else {
			c = l0 + 16
		}
		F = *(*int32)(unsafe.Add(a, uint32(c+4)))
		*(*int32)(unsafe.Add(a, uint32(b+32))) = F
		G = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b+28))) = G
		H = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(b+36))) = H
		I = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(b+40))) = I
		J = *(*int32)(unsafe.Add(a, uint32(c+16)))
		*(*int32)(unsafe.Add(a, uint32(b+44))) = J
		v = *(*int32)(unsafe.Add(a, uint32(c+24)))
		if v != 0 {
			w = v
		} else {
			w = 16974846
		}
		*(*int32)(unsafe.Add(a, uint32(b+52))) = w
		K = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(b+68))) = K
		x = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < x {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
		}
		*(*int32)(unsafe.Add(a, uint32(n))) = l0
		y = l0 + 12
		L = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
	}
	return b
}
func Fn2219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, b, n, P, o, f, p, v, w, x, y, z, q, A, B int32
	var r, C, D, E, s, Q, c, F, G, R, j, k, S, T, h, U int32
	var H, l, I, J, g, V, K, L, t, u, N, i, e int32
	_, _ = U, V
	O = m.G0
	d = O - 16
	m.G0 = d
	b = Fn591(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	e = 0
a:
	m.G0 = d + 16
	return e
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	P = Fn626(m, b, d+12)
	a = m.M
	if P == n {
		c = n
		goto d
	}
	o = 0
j:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto k
	}
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		e = p
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		E = p
		goto e
	}
	e = p
	goto a
d:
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
	if 1029 < uint32(c+5) {
		goto l
	}
	i = c<<4 + 19674560
b:
	e = i
	goto a
m:
	c = s
	goto d
g:
	Q = Fn626(m, b, d+12)
	a = m.M
	if Q != 0 {
		o = s
		goto j
	}
	goto m
c:
	s = o + 1
	goto g
e:
	Fn2323(m, b)
	a = m.M
	e = E
	goto a
k:
	if f != l1 {
		goto n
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
	Fn2323(m, f)
	a = m.M
	goto c
n:
	z = Fn2344(m, f, l1, 2)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
h:
	if 1 <= z {
		goto c
	}
	if -1 < z {
		s = o
		goto g
	}
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		e = r
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		e = r
		goto a
	}
	E = r
	goto e
l:
	if 2147483646 < uint32(c+1073741823) {
		goto o
	}
	R = 0
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if k == R {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = T + -1
	Fn2386(m, k)
	a = m.M
	l = k
q:
	I = c >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c ^ I - I
	J = 8
	*(*int32)(unsafe.Add(a, uint32(l+J))) = int32(uint32(c)>>30)&2 | J
	i = l
	goto b
o:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto r
	}
	V = Fn4493(m)
	a = m.M
	i = 0
	goto b
p:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		U = Fn4493(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = H + 1
s:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto q
r:
	K = c >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = L + 1
t:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(c)>>30)&2 | 16
	t = g + 12
	u = c ^ K - K
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = u & 1073741823
	N = int32(uint32(u) >> 30)
	if N != 0 {
		t = t + 4
		u = N
		goto u
	}
	i = g
	goto b
}
func Fn2276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, d, p, e, f, q, r, s, g, t, K, u, h, i, L int32
	var N, v, w, x, O, j, P, Q, y, z, A, k, B, C, R, S int32
	var l, T, D, U, V, E, W, F, X, n, G, Y, Z, aa, ab, ac int32
	var H, o, ad, ae, c int32
	var I int64
	_, _, _, _ = N, Q, Z, aa
	J = m.G0
	b = J - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto e
	}
	p = 19619052
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto g
	}
	f = d
h:
	if f != p {
		goto i
	}
	i = 1
f:
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = Fn4454(m, L, 16954623, b+32)
	a = m.M
b:
	c = -1
a:
	m.G0 = b + 128
	return c
e:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if w < v {
		goto c
	}
	x = l0 + 12
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O != 0 {
		goto c
	}
	j = Fn2579(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn1228(m, P)
	a = m.M
	goto b
d:
	i = h
	goto f
g:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if s < 1 {
		h = r
		goto d
	}
	g = e + 16
	t = s
k:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == p {
		goto l
	}
	u = t + -1
	if u == 0 {
		h = r
		goto d
	}
	g = g + 4
	t = u
	goto k
m:
	h = 0
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if q != 0 {
		f = q
		goto h
	}
	goto m
l:
	i = 1
	goto f
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if z == 0 {
		c = v
		goto a
	}
	A = 1
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+108))) = k
	*(*int32)(unsafe.Add(a, uint32(b+100))) = A
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	B = b + 44
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	*(*int32)(unsafe.Add(a, uint32(b+40))) = B
	*(*uint8)(unsafe.Add(a, uint32(b+104))) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(b+112))) = uint16(k)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = I
	*(*int64)(unsafe.Add(a, uint32(b+92))) = I
	C = b + 105
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	S = R&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(S)
	l = 0
	T = Fn5516(m, b+40)
	a = m.M
	if T == l {
		c = l
		goto a
	}
n:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if D == 85 {
		goto o
	}
	if D == 65535 {
		goto b
	}
p:
	ae = Fn5516(m, b+40)
	a = m.M
	if ae != 0 {
		goto n
	}
	c = l
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y == 0 {
		goto c
	}
	base.MemoryFill(m, j, int32(0), y)
	goto c
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if F == E {
		n = E
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(F+4)))
	n = X
q:
	if V == 0 {
		goto r
	}
	G = -1
	if n != 0 {
		c = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = Fn4454(m, Y, 16854055, b+16)
	a = m.M
	c = G
	goto a
r:
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = m.G0
	H = 16
	o = ac - H
	m.G0 = o
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	Fn4490(m, ad, ab, 16854547, b)
	a = m.M
	m.G0 = o + H
	goto b
	goto b
}
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, k, u, l, v, e, n, o, f, g, w, h, x, y, z int32
	var T, A, p, B, C, D, q, E, r, b, F, G, U, V, W, H int32
	var X, I, J, K, i, j, L, N, O, P, d, Q, R, s int32
	var S int64
	t = int32(uint32(l3) >> 5)
	c = l3 & 31
	if 32 < uint32(c+l2) {
		k = l0 + t<<2
		u = *(*int32)(unsafe.Add(a, uint32(k)))
		l = -1
		v = 32 - c
		if c != 0 {
			e = int32(int64(l<<(uint(v)%32))^int64(l)) << (uint(c) % 32)
		} else {
			e = l
		}
		*(*int32)(unsafe.Add(a, uint32(k))) = u & (e ^ -1)
		n = base.B2i32(u&e == e)
		o = k + 4
		f = l2 - v
		g = int32(uint32(f) >> 5)
		if g == 0 {
			i = o
			j = n
		} else {
			w = g & 3
			if w == 0 {
				q = o
				E = g
				r = n
			} else {
				h = o
				x = g
				y = n
				z = w
				for {
					T = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = 0
					A = h + 4
					p = -1
					B = x + p
					C = base.B2i32(T == p) & y
					D = z + p
					if D != 0 {
						h = A
						x = B
						y = C
						z = D
						continue
					}
					break
					break
				}
				q = A
				E = B
				r = C
			}
			if uint32(f) < 128 {
				i = q
				j = r
			} else {
				b = q
				F = E
				G = r
				for {
					U = *(*int32)(unsafe.Add(a, uint32(b+4)))
					V = *(*int32)(unsafe.Add(a, uint32(b)))
					S = 0
					*(*int64)(unsafe.Add(a, uint32(b))) = S
					W = *(*int32)(unsafe.Add(a, uint32(b+12)))
					H = b + 8
					X = *(*int32)(unsafe.Add(a, uint32(H)))
					*(*int64)(unsafe.Add(a, uint32(H))) = S
					I = base.B2i32(V&(U&(W&X)) == -1) & G
					J = b + 16
					K = F + -4
					if K != 0 {
						b = J
						F = K
						G = I
						continue
					}
					break
					break
				}
				i = J
				j = I
			}
		}
		if f&31 == 0 {
			s = j
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(i)))
			N = -1
			O = N << (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(i))) = L & O
			s = base.B2i32(int32(int64(L)|int64(O)) == N) & j
		}
	} else {
		if 31 < uint32(l2) {
			d = -1
		} else {
			if l2 != 0 {
				P = -1
				d = int32(int64(P<<(uint(l2)%32))^int64(P)) << (uint(c) % 32)
			} else {
				d = 0
			}
		}
		Q = l0 + t<<2
		R = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(Q))) = R & (d ^ -1)
		s = base.B2i32(R&d == d)
	}
	return s & 1
}
func Fn2483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, bh, b, bi, k, I, g, h, l, n, J, i, bj, o, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, K, L int32
	var N, O, P, Q, R, S, p, q, r, s, T, U, V, W, X, Y int32
	var c, Z, aa, d, ab, ac, ad, ae, af, ag, ah, e, ai, aj, f, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, t, u, v, aC, aD, aE, aF, aG, aH, aI, aJ, w, x, y, aK int32
	var aL, aM, aN, aO, aP, aQ, z, A, B, aR, aS, aT, aU, aV, aW, C int32
	var D, E, aX, aY, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var aZ, a0, a1, a2, a3, a4, bM, a5, a6, a7, a8, a9, ba, bN, bb, bO int32
	var F, bc, G, H, bd, be, bf, bP, bg, bQ, bR int32
	_ = bP
	j = 0
	bh = m.G0
	b = bh - 32
	m.G0 = b
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bi)
	k = *(*int32)(unsafe.Add(a, uint32(l1+452)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	if l0 == j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == 0 {
		goto f
	}
	if l < 1 {
		goto g
	}
	n = l + -1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	G = n + 1
	H = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bd = Fn2449(m, b+8)
	a = m.M
	if bd == 0 {
		goto i
	}
	be = bd
j:
	bf = 0
	bP = Fn2520(m, be, l0, bf, bf, l1)
	a = m.M
	bg = Fn2449(m, b+8)
	a = m.M
	if bg != 0 {
		be = bg
		goto j
	}
i:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if bQ != 1 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = 0
k:
	m.G0 = b + 32
	return
a:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	G = bc
	H = g
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = F + h
	H = g
	goto b
f:
	if uint32(I) <= uint32(g) {
		goto a
	}
	if h == 0 {
		goto a
	}
	J = l0 + 28
	i = l0 + 156
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	o = bj
l:
	if 0 < o {
		a7 = o
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bk
	L = bl
	N = bm
	O = bn
	P = bo
	Q = bp
	R = bq
	S = br
	p = bs
	q = bt
	r = bu
	s = bv
	T = bw
	U = bx
	V = by
	W = bz
	X = -2
n:
	Y = T + p
	c = 16
	Z = base.I32_rotl(K^Y, c)
	aa = Z + P
	d = 12
	ab = base.I32_rotl(aa^p, d)
	ac = ab + Y
	ad = W + s
	ae = base.I32_rotl(O^ad, c)
	af = ae + S
	ag = base.I32_rotl(af^s, d)
	ah = ag + ad
	e = 8
	ai = base.I32_rotl(ah^ae, e)
	aj = ai + af
	f = 7
	ak = base.I32_rotl(aj^ag, f)
	al = ac + ak
	am = U + q
	an = base.I32_rotl(L^am, c)
	ao = an + Q
	ap = base.I32_rotl(ao^q, d)
	aq = ap + am
	ar = base.I32_rotl(aq^an, e)
	as = base.I32_rotl(al^ar, c)
	at = V + r
	au = base.I32_rotl(N^at, c)
	av = au + R
	aw = base.I32_rotl(av^r, d)
	ax = aw + at
	ay = base.I32_rotl(ax^au, e)
	az = ay + av
	aA = as + az
	aB = base.I32_rotl(aA^ak, d)
	t = aB + al
	u = base.I32_rotl(t^as, e)
	v = u + aA
	aC = base.I32_rotl(v^aB, f)
	aD = base.I32_rotl(ac^Z, e)
	aE = aD + aa
	aF = base.I32_rotl(aE^ab, f)
	aG = aF + aq
	aH = base.I32_rotl(aG^ay, c)
	aI = aH + aj
	aJ = base.I32_rotl(aI^aF, d)
	w = aJ + aG
	x = base.I32_rotl(w^aH, e)
	y = x + aI
	aK = base.I32_rotl(y^aJ, f)
	aL = ar + ao
	aM = base.I32_rotl(aL^ap, f)
	aN = aM + ax
	aO = base.I32_rotl(aN^ai, c)
	aP = aE + aO
	aQ = base.I32_rotl(aP^aM, d)
	z = aQ + aN
	A = base.I32_rotl(z^aO, e)
	B = A + aP
	aR = base.I32_rotl(B^aQ, f)
	aS = base.I32_rotl(az^aw, f)
	aT = aS + ah
	aU = base.I32_rotl(aD^aT, c)
	aV = aU + aL
	aW = base.I32_rotl(aV^aS, d)
	C = aW + aT
	D = base.I32_rotl(C^aU, e)
	E = D + aV
	aX = base.I32_rotl(E^aW, f)
	aY = X + 2
	if uint32(aY) < 18 {
		K = D
		L = u
		N = x
		O = A
		P = B
		Q = E
		R = v
		S = y
		p = aK
		q = aR
		r = aX
		s = aC
		T = t
		U = w
		V = z
		W = C
		X = aY
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = bA + C
	bB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = bB + z
	bC = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bC + w
	bD = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = bD + t
	bE = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = bE + aC
	bF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = bF + aX
	bG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = bG + aR
	bH = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = bH + aK
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = bI + y
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = bJ + v
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
	bK = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = bK + E
	bL = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = bL + B
	aZ = l0 + 76
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = a0 + A
	a2 = l0 + 80
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = a3 + x
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = a4 + u
	bM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = bM + D
	if a1 != 0 {
		goto d
	}
	a5 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a5
	if a5 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = a4 + 1
d:
	a6 = 16
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	a7 = a6
m:
	a8 = l0 + 92 + (16-a7)<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if a9 == ba {
		o = bb
		goto l
	}
	bO = base.I32_rem_u_s(a9, h)
	F = bO
	goto c
e:
	if uint32(I) <= uint32(g) {
		goto a
	}
	if h != 0 {
		F = j
		goto c
	}
	goto a
g:
	n = 132
	goto h
}
func Fn2492(m *base.Module) {
	a := m.M
	var d7, d8, d9, o, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, aq, ar, as, at, au, av, aw, ax, p, q, r int32
	var s, ay, az, aA, aB, aC, aD, b, aE, aF, c, aG, aH, aI, aJ, aK int32
	var aL, aM, d, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, t, u, v, a7, a8, a9, ba, bb int32
	var bc, bd, be, w, x, y, bf, bg, bh, bi, bj, bk, bl, z, A, B int32
	var bm, bn, bo, bp, bq, br, C, D, E, bs, bt, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, bu, bv, eE, bw, bx, eF, by, bz int32
	var bA, bB, bC, bD, eG, F, G, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var H, I, J, K, bM, bN, bO, bP, bQ, bR, f, bS, bT, g, bU, bV int32
	var bW, bX, bY, bZ, b0, h, b1, b2, i, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, L, N, O, cl, cm int32
	var cn, co, cp, cq, cr, cs, P, Q, R, ct, cu, cv, cw, cx, cy, cz int32
	var S, T, U, cA, cB, cC, cD, cE, cF, V, W, X, cG, cH, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, cI, cJ, fb, cK, cL int32
	var fc, cM, cN, cO, cP, cQ, cR, fd, Y, Z, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, aa, ab, ac, ad, c0, c1, c2, c3, c4, c5, j, c6, c7 int32
	var k, c8, c9, da, db, dc, dd, de, l, df, dg, n, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, ae, af int32
	var ag, dz, dA, dB, dC, dD, dE, dF, dG, ah, ai, aj, dH, dI, dJ, dK int32
	var dL, dM, dN, ak, al, am, dO, dP, dQ, dR, dS, dT, an, ao, ap, dU int32
	var dV, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, dW, dX int32
	var fI, dY, dZ, fJ, d0, d1, d2, d3, d4, d5, fK, d6, fL int32
	_, _, _, _, _, _, _, _, _, _, _ = d8, ea, eD, eE, eH, fa, fb, fe, fH, fI, fL
	d7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if d7 != 0 {
	} else {
		d8 = 0
		*(*int32)(unsafe.Add(a, _consts[44])) = 1
		*(*int32)(unsafe.Add(a, _consts[45])) = 19624704
		Fn2496(m, 19624796)
		a = m.M
		d9 = *(*int32)(unsafe.Add(a, _consts[46]))
		o = d9
		for {
			if 0 < o {
				bA = o
			} else {
				ea = 19624796
				eb = *(*int32)(unsafe.Add(a, _consts[47]))
				ec = *(*int32)(unsafe.Add(a, _consts[48]))
				ed = *(*int32)(unsafe.Add(a, _consts[49]))
				ee = *(*int32)(unsafe.Add(a, _consts[50]))
				ef = *(*int32)(unsafe.Add(a, _consts[51]))
				eg = *(*int32)(unsafe.Add(a, _consts[52]))
				eh = *(*int32)(unsafe.Add(a, _consts[53]))
				ei = *(*int32)(unsafe.Add(a, _consts[54]))
				ej = *(*int32)(unsafe.Add(a, _consts[55]))
				ek = *(*int32)(unsafe.Add(a, _consts[56]))
				el = *(*int32)(unsafe.Add(a, _consts[57]))
				em = *(*int32)(unsafe.Add(a, _consts[58]))
				en = *(*int32)(unsafe.Add(a, _consts[59]))
				eo = *(*int32)(unsafe.Add(a, _consts[60]))
				ep = *(*int32)(unsafe.Add(a, _consts[61]))
				eq = *(*int32)(unsafe.Add(a, _consts[62]))
				aq = eb
				ar = ec
				as = ed
				at = ee
				au = ef
				av = eg
				aw = eh
				ax = ei
				p = ej
				q = ek
				r = el
				s = em
				ay = en
				az = eo
				aA = ep
				aB = eq
				aC = -2
				for {
					aD = ay + p
					b = 16
					aE = base.I32_rotl(aq^aD, b)
					aF = aE + au
					c = 12
					aG = base.I32_rotl(aF^p, c)
					aH = aG + aD
					aI = aB + s
					aJ = base.I32_rotl(at^aI, b)
					aK = aJ + ax
					aL = base.I32_rotl(aK^s, c)
					aM = aL + aI
					d = 8
					aN = base.I32_rotl(aM^aJ, d)
					aO = aN + aK
					e = 7
					aP = base.I32_rotl(aO^aL, e)
					aQ = aH + aP
					aR = az + q
					aS = base.I32_rotl(ar^aR, b)
					aT = aS + av
					aU = base.I32_rotl(aT^q, c)
					aV = aU + aR
					aW = base.I32_rotl(aV^aS, d)
					aX = base.I32_rotl(aQ^aW, b)
					aY = aA + r
					aZ = base.I32_rotl(as^aY, b)
					a0 = aZ + aw
					a1 = base.I32_rotl(a0^r, c)
					a2 = a1 + aY
					a3 = base.I32_rotl(a2^aZ, d)
					a4 = a3 + a0
					a5 = aX + a4
					a6 = base.I32_rotl(a5^aP, c)
					t = a6 + aQ
					u = base.I32_rotl(t^aX, d)
					v = u + a5
					a7 = base.I32_rotl(v^a6, e)
					a8 = base.I32_rotl(aH^aE, d)
					a9 = a8 + aF
					ba = base.I32_rotl(a9^aG, e)
					bb = ba + aV
					bc = base.I32_rotl(bb^a3, b)
					bd = bc + aO
					be = base.I32_rotl(bd^ba, c)
					w = be + bb
					x = base.I32_rotl(w^bc, d)
					y = x + bd
					bf = base.I32_rotl(y^be, e)
					bg = aW + aT
					bh = base.I32_rotl(bg^aU, e)
					bi = bh + a2
					bj = base.I32_rotl(bi^aN, b)
					bk = a9 + bj
					bl = base.I32_rotl(bk^bh, c)
					z = bl + bi
					A = base.I32_rotl(z^bj, d)
					B = A + bk
					bm = base.I32_rotl(B^bl, e)
					bn = base.I32_rotl(a4^a1, e)
					bo = bn + aM
					bp = base.I32_rotl(a8^bo, b)
					bq = bp + bg
					br = base.I32_rotl(bq^bn, c)
					C = br + bo
					D = base.I32_rotl(C^bp, d)
					E = D + bq
					bs = base.I32_rotl(E^br, e)
					bt = aC + 2
					if uint32(bt) < 18 {
						aq = D
						ar = u
						as = x
						at = A
						au = B
						av = E
						aw = v
						ax = y
						p = bf
						q = bm
						r = bs
						s = a7
						ay = t
						az = w
						aA = z
						aB = C
						aC = bt
						continue
					}
					break
					break
				}
				er = *(*int32)(unsafe.Add(a, _consts[62]))
				*(*int32)(unsafe.Add(a, _consts[63])) = er + C
				es = *(*int32)(unsafe.Add(a, _consts[61]))
				*(*int32)(unsafe.Add(a, _consts[64])) = es + z
				et = *(*int32)(unsafe.Add(a, _consts[60]))
				*(*int32)(unsafe.Add(a, _consts[65])) = et + w
				eu = *(*int32)(unsafe.Add(a, _consts[59]))
				*(*int32)(unsafe.Add(a, _consts[66])) = eu + t
				ev = *(*int32)(unsafe.Add(a, _consts[58]))
				*(*int32)(unsafe.Add(a, _consts[67])) = ev + a7
				ew = *(*int32)(unsafe.Add(a, _consts[57]))
				*(*int32)(unsafe.Add(a, _consts[68])) = ew + bs
				ex = *(*int32)(unsafe.Add(a, _consts[56]))
				*(*int32)(unsafe.Add(a, _consts[69])) = ex + bm
				ey = *(*int32)(unsafe.Add(a, _consts[55]))
				*(*int32)(unsafe.Add(a, _consts[70])) = ey + bf
				ez = *(*int32)(unsafe.Add(a, _consts[54]))
				*(*int32)(unsafe.Add(a, _consts[71])) = ez + y
				eA = *(*int32)(unsafe.Add(a, _consts[53]))
				*(*int32)(unsafe.Add(a, _consts[72])) = eA + v
				*(*int32)(unsafe.Add(a, _consts[46])) = 16
				eB = *(*int32)(unsafe.Add(a, _consts[52]))
				*(*int32)(unsafe.Add(a, _consts[73])) = eB + E
				eC = *(*int32)(unsafe.Add(a, _consts[51]))
				*(*int32)(unsafe.Add(a, _consts[74])) = eC + B
				eD = 19624844
				bu = *(*int32)(unsafe.Add(a, _consts[50]))
				bv = bu + 1
				*(*int32)(unsafe.Add(a, _consts[50])) = bv
				*(*int32)(unsafe.Add(a, _consts[75])) = bu + A
				eE = 19624848
				bw = *(*int32)(unsafe.Add(a, _consts[49]))
				*(*int32)(unsafe.Add(a, _consts[76])) = bw + x
				bx = *(*int32)(unsafe.Add(a, _consts[48]))
				*(*int32)(unsafe.Add(a, _consts[77])) = bx + u
				eF = *(*int32)(unsafe.Add(a, _consts[47]))
				*(*int32)(unsafe.Add(a, _consts[78])) = eF + D
				if bv != 0 {
				} else {
					by = bw + 1
					*(*int32)(unsafe.Add(a, _consts[49])) = by
					if by != 0 {
					} else {
						*(*int32)(unsafe.Add(a, _consts[48])) = bx + 1
					}
				}
				bz = 16
				*(*int32)(unsafe.Add(a, _consts[46])) = bz
				bA = bz
			}
			bB = (16 - bA) << 2
			bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[63])))
			bD = 0
			*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[63]))) = bD
			eG = *(*int32)(unsafe.Add(a, _consts[46]))
			F = eG + -1
			*(*int32)(unsafe.Add(a, _consts[46])) = F
			if bC == bD {
				o = F
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[44])) = bC
		G = F
		for {
			if 0 < G {
				cO = G
			} else {
				eH = 19624796
				eI = *(*int32)(unsafe.Add(a, _consts[47]))
				eJ = *(*int32)(unsafe.Add(a, _consts[48]))
				eK = *(*int32)(unsafe.Add(a, _consts[49]))
				eL = *(*int32)(unsafe.Add(a, _consts[50]))
				eM = *(*int32)(unsafe.Add(a, _consts[51]))
				eN = *(*int32)(unsafe.Add(a, _consts[52]))
				eO = *(*int32)(unsafe.Add(a, _consts[53]))
				eP = *(*int32)(unsafe.Add(a, _consts[54]))
				eQ = *(*int32)(unsafe.Add(a, _consts[55]))
				eR = *(*int32)(unsafe.Add(a, _consts[56]))
				eS = *(*int32)(unsafe.Add(a, _consts[57]))
				eT = *(*int32)(unsafe.Add(a, _consts[58]))
				eU = *(*int32)(unsafe.Add(a, _consts[59]))
				eV = *(*int32)(unsafe.Add(a, _consts[60]))
				eW = *(*int32)(unsafe.Add(a, _consts[61]))
				eX = *(*int32)(unsafe.Add(a, _consts[62]))
				bE = eI
				bF = eJ
				bG = eK
				bH = eL
				bI = eM
				bJ = eN
				bK = eO
				bL = eP
				H = eQ
				I = eR
				J = eS
				K = eT
				bM = eU
				bN = eV
				bO = eW
				bP = eX
				bQ = -2
				for {
					bR = bM + H
					f = 16
					bS = base.I32_rotl(bE^bR, f)
					bT = bS + bI
					g = 12
					bU = base.I32_rotl(bT^H, g)
					bV = bU + bR
					bW = bP + K
					bX = base.I32_rotl(bH^bW, f)
					bY = bX + bL
					bZ = base.I32_rotl(bY^K, g)
					b0 = bZ + bW
					h = 8
					b1 = base.I32_rotl(b0^bX, h)
					b2 = b1 + bY
					i = 7
					b3 = base.I32_rotl(b2^bZ, i)
					b4 = bV + b3
					b5 = bN + I
					b6 = base.I32_rotl(bF^b5, f)
					b7 = b6 + bJ
					b8 = base.I32_rotl(b7^I, g)
					b9 = b8 + b5
					ca = base.I32_rotl(b9^b6, h)
					cb = base.I32_rotl(b4^ca, f)
					cc = bO + J
					cd = base.I32_rotl(bG^cc, f)
					ce = cd + bK
					cf = base.I32_rotl(ce^J, g)
					cg = cf + cc
					ch = base.I32_rotl(cg^cd, h)
					ci = ch + ce
					cj = cb + ci
					ck = base.I32_rotl(cj^b3, g)
					L = ck + b4
					N = base.I32_rotl(L^cb, h)
					O = N + cj
					cl = base.I32_rotl(O^ck, i)
					cm = base.I32_rotl(bV^bS, h)
					cn = cm + bT
					co = base.I32_rotl(cn^bU, i)
					cp = co + b9
					cq = base.I32_rotl(cp^ch, f)
					cr = cq + b2
					cs = base.I32_rotl(cr^co, g)
					P = cs + cp
					Q = base.I32_rotl(P^cq, h)
					R = Q + cr
					ct = base.I32_rotl(R^cs, i)
					cu = ca + b7
					cv = base.I32_rotl(cu^b8, i)
					cw = cv + cg
					cx = base.I32_rotl(cw^b1, f)
					cy = cn + cx
					cz = base.I32_rotl(cy^cv, g)
					S = cz + cw
					T = base.I32_rotl(S^cx, h)
					U = T + cy
					cA = base.I32_rotl(U^cz, i)
					cB = base.I32_rotl(ci^cf, i)
					cC = cB + b0
					cD = base.I32_rotl(cm^cC, f)
					cE = cD + cu
					cF = base.I32_rotl(cE^cB, g)
					V = cF + cC
					W = base.I32_rotl(V^cD, h)
					X = W + cE
					cG = base.I32_rotl(X^cF, i)
					cH = bQ + 2
					if uint32(cH) < 18 {
						bE = W
						bF = N
						bG = Q
						bH = T
						bI = U
						bJ = X
						bK = O
						bL = R
						H = ct
						I = cA
						J = cG
						K = cl
						bM = L
						bN = P
						bO = S
						bP = V
						bQ = cH
						continue
					}
					break
					break
				}
				eY = *(*int32)(unsafe.Add(a, _consts[62]))
				*(*int32)(unsafe.Add(a, _consts[63])) = eY + V
				eZ = *(*int32)(unsafe.Add(a, _consts[61]))
				*(*int32)(unsafe.Add(a, _consts[64])) = eZ + S
				e0 = *(*int32)(unsafe.Add(a, _consts[60]))
				*(*int32)(unsafe.Add(a, _consts[65])) = e0 + P
				e1 = *(*int32)(unsafe.Add(a, _consts[59]))
				*(*int32)(unsafe.Add(a, _consts[66])) = e1 + L
				e2 = *(*int32)(unsafe.Add(a, _consts[58]))
				*(*int32)(unsafe.Add(a, _consts[67])) = e2 + cl
				e3 = *(*int32)(unsafe.Add(a, _consts[57]))
				*(*int32)(unsafe.Add(a, _consts[68])) = e3 + cG
				e4 = *(*int32)(unsafe.Add(a, _consts[56]))
				*(*int32)(unsafe.Add(a, _consts[69])) = e4 + cA
				e5 = *(*int32)(unsafe.Add(a, _consts[55]))
				*(*int32)(unsafe.Add(a, _consts[70])) = e5 + ct
				e6 = *(*int32)(unsafe.Add(a, _consts[54]))
				*(*int32)(unsafe.Add(a, _consts[71])) = e6 + R
				e7 = *(*int32)(unsafe.Add(a, _consts[53]))
				*(*int32)(unsafe.Add(a, _consts[72])) = e7 + O
				*(*int32)(unsafe.Add(a, _consts[46])) = 16
				e8 = *(*int32)(unsafe.Add(a, _consts[52]))
				*(*int32)(unsafe.Add(a, _consts[73])) = e8 + X
				e9 = *(*int32)(unsafe.Add(a, _consts[51]))
				*(*int32)(unsafe.Add(a, _consts[74])) = e9 + U
				fa = 19624844
				cI = *(*int32)(unsafe.Add(a, _consts[50]))
				cJ = cI + 1
				*(*int32)(unsafe.Add(a, _consts[50])) = cJ
				*(*int32)(unsafe.Add(a, _consts[75])) = cI + T
				fb = 19624848
				cK = *(*int32)(unsafe.Add(a, _consts[49]))
				*(*int32)(unsafe.Add(a, _consts[76])) = cK + Q
				cL = *(*int32)(unsafe.Add(a, _consts[48]))
				*(*int32)(unsafe.Add(a, _consts[77])) = cL + N
				fc = *(*int32)(unsafe.Add(a, _consts[47]))
				*(*int32)(unsafe.Add(a, _consts[78])) = fc + W
				if cJ != 0 {
				} else {
					cM = cK + 1
					*(*int32)(unsafe.Add(a, _consts[49])) = cM
					if cM != 0 {
					} else {
						*(*int32)(unsafe.Add(a, _consts[48])) = cL + 1
					}
				}
				cN = 16
				*(*int32)(unsafe.Add(a, _consts[46])) = cN
				cO = cN
			}
			cP = (16 - cO) << 2
			cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[63])))
			cR = 0
			*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[63]))) = cR
			fd = *(*int32)(unsafe.Add(a, _consts[46]))
			Y = fd + -1
			*(*int32)(unsafe.Add(a, _consts[46])) = Y
			if cQ == cR {
				G = Y
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[79])) = cQ
		Z = Y
		for {
			if 0 < Z {
				d2 = Z
			} else {
				fe = 19624796
				ff = *(*int32)(unsafe.Add(a, _consts[47]))
				fg = *(*int32)(unsafe.Add(a, _consts[48]))
				fh = *(*int32)(unsafe.Add(a, _consts[49]))
				fi = *(*int32)(unsafe.Add(a, _consts[50]))
				fj = *(*int32)(unsafe.Add(a, _consts[51]))
				fk = *(*int32)(unsafe.Add(a, _consts[52]))
				fl = *(*int32)(unsafe.Add(a, _consts[53]))
				fm = *(*int32)(unsafe.Add(a, _consts[54]))
				fn = *(*int32)(unsafe.Add(a, _consts[55]))
				fo = *(*int32)(unsafe.Add(a, _consts[56]))
				fp = *(*int32)(unsafe.Add(a, _consts[57]))
				fq = *(*int32)(unsafe.Add(a, _consts[58]))
				fr = *(*int32)(unsafe.Add(a, _consts[59]))
				fs = *(*int32)(unsafe.Add(a, _consts[60]))
				ft = *(*int32)(unsafe.Add(a, _consts[61]))
				fu = *(*int32)(unsafe.Add(a, _consts[62]))
				cS = ff
				cT = fg
				cU = fh
				cV = fi
				cW = fj
				cX = fk
				cY = fl
				cZ = fm
				aa = fn
				ab = fo
				ac = fp
				ad = fq
				c0 = fr
				c1 = fs
				c2 = ft
				c3 = fu
				c4 = -2
				for {
					c5 = c0 + aa
					j = 16
					c6 = base.I32_rotl(cS^c5, j)
					c7 = c6 + cW
					k = 12
					c8 = base.I32_rotl(c7^aa, k)
					c9 = c8 + c5
					da = c3 + ad
					db = base.I32_rotl(cV^da, j)
					dc = db + cZ
					dd = base.I32_rotl(dc^ad, k)
					de = dd + da
					l = 8
					df = base.I32_rotl(de^db, l)
					dg = df + dc
					n = 7
					dh = base.I32_rotl(dg^dd, n)
					di = c9 + dh
					dj = c1 + ab
					dk = base.I32_rotl(cT^dj, j)
					dl = dk + cX
					dm = base.I32_rotl(dl^ab, k)
					dn = dm + dj
					do = base.I32_rotl(dn^dk, l)
					dp = base.I32_rotl(di^do, j)
					dq = c2 + ac
					dr = base.I32_rotl(cU^dq, j)
					ds = dr + cY
					dt = base.I32_rotl(ds^ac, k)
					du = dt + dq
					dv = base.I32_rotl(du^dr, l)
					dw = dv + ds
					dx = dp + dw
					dy = base.I32_rotl(dx^dh, k)
					ae = dy + di
					af = base.I32_rotl(ae^dp, l)
					ag = af + dx
					dz = base.I32_rotl(ag^dy, n)
					dA = base.I32_rotl(c9^c6, l)
					dB = dA + c7
					dC = base.I32_rotl(dB^c8, n)
					dD = dC + dn
					dE = base.I32_rotl(dD^dv, j)
					dF = dE + dg
					dG = base.I32_rotl(dF^dC, k)
					ah = dG + dD
					ai = base.I32_rotl(ah^dE, l)
					aj = ai + dF
					dH = base.I32_rotl(aj^dG, n)
					dI = do + dl
					dJ = base.I32_rotl(dI^dm, n)
					dK = dJ + du
					dL = base.I32_rotl(dK^df, j)
					dM = dB + dL
					dN = base.I32_rotl(dM^dJ, k)
					ak = dN + dK
					al = base.I32_rotl(ak^dL, l)
					am = al + dM
					dO = base.I32_rotl(am^dN, n)
					dP = base.I32_rotl(dw^dt, n)
					dQ = dP + de
					dR = base.I32_rotl(dA^dQ, j)
					dS = dR + dI
					dT = base.I32_rotl(dS^dP, k)
					an = dT + dQ
					ao = base.I32_rotl(an^dR, l)
					ap = ao + dS
					dU = base.I32_rotl(ap^dT, n)
					dV = c4 + 2
					if uint32(dV) < 18 {
						cS = ao
						cT = af
						cU = ai
						cV = al
						cW = am
						cX = ap
						cY = ag
						cZ = aj
						aa = dH
						ab = dO
						ac = dU
						ad = dz
						c0 = ae
						c1 = ah
						c2 = ak
						c3 = an
						c4 = dV
						continue
					}
					break
					break
				}
				fv = *(*int32)(unsafe.Add(a, _consts[62]))
				*(*int32)(unsafe.Add(a, _consts[63])) = fv + an
				fw = *(*int32)(unsafe.Add(a, _consts[61]))
				*(*int32)(unsafe.Add(a, _consts[64])) = fw + ak
				fx = *(*int32)(unsafe.Add(a, _consts[60]))
				*(*int32)(unsafe.Add(a, _consts[65])) = fx + ah
				fy = *(*int32)(unsafe.Add(a, _consts[59]))
				*(*int32)(unsafe.Add(a, _consts[66])) = fy + ae
				fz = *(*int32)(unsafe.Add(a, _consts[58]))
				*(*int32)(unsafe.Add(a, _consts[67])) = fz + dz
				fA = *(*int32)(unsafe.Add(a, _consts[57]))
				*(*int32)(unsafe.Add(a, _consts[68])) = fA + dU
				fB = *(*int32)(unsafe.Add(a, _consts[56]))
				*(*int32)(unsafe.Add(a, _consts[69])) = fB + dO
				fC = *(*int32)(unsafe.Add(a, _consts[55]))
				*(*int32)(unsafe.Add(a, _consts[70])) = fC + dH
				fD = *(*int32)(unsafe.Add(a, _consts[54]))
				*(*int32)(unsafe.Add(a, _consts[71])) = fD + aj
				fE = *(*int32)(unsafe.Add(a, _consts[53]))
				*(*int32)(unsafe.Add(a, _consts[72])) = fE + ag
				*(*int32)(unsafe.Add(a, _consts[46])) = 16
				fF = *(*int32)(unsafe.Add(a, _consts[52]))
				*(*int32)(unsafe.Add(a, _consts[73])) = fF + ap
				fG = *(*int32)(unsafe.Add(a, _consts[51]))
				*(*int32)(unsafe.Add(a, _consts[74])) = fG + am
				fH = 19624844
				dW = *(*int32)(unsafe.Add(a, _consts[50]))
				dX = dW + 1
				*(*int32)(unsafe.Add(a, _consts[50])) = dX
				*(*int32)(unsafe.Add(a, _consts[75])) = dW + al
				fI = 19624848
				dY = *(*int32)(unsafe.Add(a, _consts[49]))
				*(*int32)(unsafe.Add(a, _consts[76])) = dY + ai
				dZ = *(*int32)(unsafe.Add(a, _consts[48]))
				*(*int32)(unsafe.Add(a, _consts[77])) = dZ + af
				fJ = *(*int32)(unsafe.Add(a, _consts[47]))
				*(*int32)(unsafe.Add(a, _consts[78])) = fJ + ao
				if dX != 0 {
				} else {
					d0 = dY + 1
					*(*int32)(unsafe.Add(a, _consts[49])) = d0
					if d0 != 0 {
					} else {
						*(*int32)(unsafe.Add(a, _consts[48])) = dZ + 1
					}
				}
				d1 = 16
				*(*int32)(unsafe.Add(a, _consts[46])) = d1
				d2 = d1
			}
			d3 = (16 - d2) << 2
			d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[63])))
			d5 = 0
			*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[63]))) = d5
			fK = *(*int32)(unsafe.Add(a, _consts[46]))
			d6 = fK + -1
			*(*int32)(unsafe.Add(a, _consts[46])) = d6
			if d4 == d5 {
				Z = d6
				continue
			}
			break
			break
		}
		fL = 0
		*(*int64)(unsafe.Add(a, _consts[80])) = 0
		*(*int32)(unsafe.Add(a, _consts[81])) = d4
	}
	return
}
func Fn2521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, V, y, z, W, A, B, f, b, C, X, Y, q, Z, g, j int32
	var D, h, r, E, F, k, s, t, G, c, l, u, aa, H, ab, ac int32
	var ad, I, J, ae, K, af, ag, L, i, N, O, v, ah, P, Q, ai int32
	var R, aj, ak, al, am, an, d, e, ao, S, T int32
	var ap, w, aq, n, o, U, ar, x, as int64
	p = l0 + 124
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	y = 60
	z = p + V*y
	W = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	A = p + W*y
	if uint32(A) <= uint32(z) {
		T = 0
		goto g
	}
	B = l0 + 80
	f = 0
	b = z
h:
	C = b + 32
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(Y) < 4 {
		goto a
	}
	q = b + 40
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	g = Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	if j == g {
		goto k
	}
	D = j
l:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if j != g {
		g = j
		goto j
	}
	h = g & -4
	if h == 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		goto m
	}
	c = E
	l = h
c:
	if uint32(c) <= uint32(r) {
		goto n
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if I == 0 {
		goto e
	}
	J = b + 16
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if ae == 0 {
		goto o
	}
e:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if L != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	N = i + 120
	if uint32(N) < 19620544 {
		goto f
	}
	if 19624704 <= uint32(N) {
		goto f
	}
	O = i + 136
	ap = *(*int64)(unsafe.Add(a, uint32(O)))
	w = ap + -1
	*(*int64)(unsafe.Add(a, uint32(O))) = w
	v = i + 128
	aq = *(*int64)(unsafe.Add(a, uint32(v)))
	n = aq
q:
	if w <= n {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(v)))
	ah = base.B2i32(o == n)
	if o == n {
		goto r
	}
	U = o
s:
	*(*int64)(unsafe.Add(a, uint32(v))) = U
	if ah == 0 {
		n = o
		goto q
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + -1
	R = Fn2486(m, b, l3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	d = base.B2i32(uint32(l1) <= uint32(aj)) | f
	e = R
b:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	S = e + ao*60
	if uint32(S) < uint32(A) {
		f = d
		b = S
		goto h
	}
	T = d
g:
	return T & 1
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.B2i32(uint32(l1) <= uint32(an)) | f
	e = b
	goto b
k:
	D = g & 3
	goto l
m:
	if r == 0 {
		c = E
		l = h
		goto c
	}
	k = F
	s = 1
t:
	t = s + 1
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		c = t
		l = k
		goto c
	}
	if uint32(s) < uint32(r) {
		k = G
		s = t
		goto t
	}
	c = t
	l = k
	goto c
n:
	u = b + 24
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if !(uint32(c) <= uint32(aa)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto a
	}
	H = b + 20
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	ad = ac - c
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ad)
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	K = b + 15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ag = af & 254
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ag)
	goto e
p:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if ak != l2 {
		d = f
		e = b
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if uint32(al) <= uint32(L) {
		goto u
	}
	d = 1
	e = b
	goto b
f:
	P = i + 136
	ar = *(*int64)(unsafe.Add(a, uint32(P)))
	x = ar + -1
	*(*int64)(unsafe.Add(a, uint32(P))) = x
	Q = i + 128
	as = *(*int64)(unsafe.Add(a, uint32(Q)))
	if x <= as {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = x
	goto d
r:
	U = w
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(b+40)))
	d = base.B2i32(3 < uint32(am)) | f
	e = b
	goto b
}
func Fn2530(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var bi, h, bj, bk, b, G, Z, aa, bl, bm, bn, bo, ab, bp, ac, bq int32
	var br, ad, ae, bs, bt, bu, c, H, af, ag, bv, bw, bx, by, ah, bz int32
	var ai, bA, bB, aj, ak, bC, al, bD, bE, d, I, am, an, bF, bG, bH int32
	var bI, ao, bJ, ap, bK, bL, aq, ar, bM, bN, as, at, au, av, bO, bP int32
	var e, J, aw, ax, bQ, bR, bS, bT, ay, bU, az, bV, bW, aA, aB, bX int32
	var bY, bZ, f, K, aC, aD, b0, b1, b2, b3, aE, b4, aF, b5, b6, aG int32
	var aH, b7, b8, b9, g, L, aI, aJ, ca, cb, cc, cd, aK, ce, aL, cf int32
	var cg, aM, aN, ch int32
	var i, aO, j, N, u, O, v, aP, aQ, aR, aS, q, aT, k, P, w int64
	var Q, x, aU, aV, aW, aX, r, aY, l, R, y, S, z, aZ, a0, a1 int64
	var a2, ci, a3, n, T, A, U, B, a4, a5, a6, a7, s, a8, o, V int64
	var C, W, D, a9, ba, bb, bc, t, bd, p, X, E, Y, F, be, bf int64
	var bg, bh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bn, bo, bp, bq, bs, bv, bx, by, bz, bA, bC, bF, bH, bI, bJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bM, bQ, bS, bT, bU, bV, bX, b0, b2, b3, b4, b5, b7, ca, cc
	_, _, _, _ = cd, ce, cf, ch
	bi = m.G0
	h = bi - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = l1
	Fn2509(m, 993, l3, 16980158, h+48)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if l2 == 0 {
		bO = 0
		bP = m.G0
		e = bP - 128
		m.G0 = e
		*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(bO)
		J = 17032561
		a3 = i >> 63
		n = i ^ a3 - a3
		T = 1000
		if T <= n {
			*(*int32)(unsafe.Add(a, uint32(e)+72)) = J
			*(*int32)(unsafe.Add(a, uint32(e)+68)) = 17038680
			A = 1000000
			bT = base.B2i32(uint64(n) < uint64(A))
			if uint64(n) < uint64(A) {
				ay = 16966958
			} else {
				ay = 16964981
			}
			if uint64(n) < uint64(A) {
				U = T
			} else {
				U = A
			}
			B = U * T
			bU = base.B2i32(uint64(n) < uint64(B))
			if uint64(n) < uint64(B) {
				az = ay
			} else {
				az = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(e)+64)) = az
			bV = Fn2507(m, e+88, 8, 16832087, e+64)
			a = m.M
			if uint64(n) < uint64(B) {
				a4 = U
			} else {
				a4 = B
			}
			bW = base.I32_div_u_s(base.I32_wrap_i64(a4), int32(10))
			a5 = base.I64_div_s(i, base.I64_extend_i32_u(bW))
			a6 = 10
			a7 = base.I64_div_s(a5, a6)
			*(*uint32)(unsafe.Add(a, uint32(e)+48)) = uint32(a7)
			aA = base.I32_wrap_i64(a5 - a7*a6)
			aB = aA >> 31
			*(*int32)(unsafe.Add(a, uint32(e)+52)) = aA ^ aB - aB
			*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 88
			bX = Fn2507(m, e+96, 32, 16823252, e+48)
			a = m.M
		} else {
			if i == 1 {
				bR = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
				if bR == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
					*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
					bS = Fn2507(m, e+96, 32, 16823265, e+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
				if i == 0 {
					aw = 17038680
				} else {
					aw = J
				}
				*(*int32)(unsafe.Add(a, uint32(e)+40)) = aw
				ax = 32
				bQ = Fn2507(m, e+96, ax, 16823265, e+ax)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = e + 96
		Fn2509(m, 993, l3, 16823293, e)
		a = m.M
		m.G0 = e + 128
		s = *(*int64)(unsafe.Add(a, uint32(l0)))
		bY = 0
		bZ = m.G0
		f = bZ - 128
		m.G0 = f
		*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(bY)
		K = 17032561
		a8 = s >> 63
		o = s ^ a8 - a8
		V = 1000
		if V <= o {
			*(*int32)(unsafe.Add(a, uint32(f)+72)) = K
			*(*int32)(unsafe.Add(a, uint32(f)+68)) = 17038680
			C = 1000000
			b3 = base.B2i32(uint64(o) < uint64(C))
			if uint64(o) < uint64(C) {
				aE = 16966958
			} else {
				aE = 16964981
			}
			if uint64(o) < uint64(C) {
				W = V
			} else {
				W = C
			}
			D = W * V
			b4 = base.B2i32(uint64(o) < uint64(D))
			if uint64(o) < uint64(D) {
				aF = aE
			} else {
				aF = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(f)+64)) = aF
			b5 = Fn2507(m, f+88, 8, 16832087, f+64)
			a = m.M
			if uint64(o) < uint64(D) {
				a9 = W
			} else {
				a9 = D
			}
			b6 = base.I32_div_u_s(base.I32_wrap_i64(a9), int32(10))
			ba = base.I64_div_s(s, base.I64_extend_i32_u(b6))
			bb = 10
			bc = base.I64_div_s(ba, bb)
			*(*uint32)(unsafe.Add(a, uint32(f)+48)) = uint32(bc)
			aG = base.I32_wrap_i64(ba - bc*bb)
			aH = aG >> 31
			*(*int32)(unsafe.Add(a, uint32(f)+52)) = aG ^ aH - aH
			*(*int32)(unsafe.Add(a, uint32(f)+56)) = f + 88
			b7 = Fn2507(m, f+96, 32, 16823252, f+48)
			a = m.M
		} else {
			if s == 1 {
				b1 = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
				if b1 == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
					*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
					b2 = Fn2507(m, f+96, 32, 16823265, f+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(f)+32)) = s
				if s == 0 {
					aC = 17038680
				} else {
					aC = K
				}
				*(*int32)(unsafe.Add(a, uint32(f)+40)) = aC
				aD = 32
				b0 = Fn2507(m, f+96, aD, 16823265, f+aD)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(f))) = f + 96
		Fn2509(m, 993, l3, 16823293, f)
		a = m.M
		m.G0 = f + 128
		t = *(*int64)(unsafe.Add(a, uint32(l0+16)))
		b8 = 0
		b9 = m.G0
		g = b9 - 128
		m.G0 = g
		*(*uint8)(unsafe.Add(a, uint32(g)+96)) = uint8(b8)
		L = 17032561
		bd = t >> 63
		p = t ^ bd - bd
		X = 1000
		if X <= p {
			*(*int32)(unsafe.Add(a, uint32(g)+72)) = L
			*(*int32)(unsafe.Add(a, uint32(g)+68)) = 17038680
			E = 1000000
			cd = base.B2i32(uint64(p) < uint64(E))
			if uint64(p) < uint64(E) {
				aK = 16966958
			} else {
				aK = 16964981
			}
			if uint64(p) < uint64(E) {
				Y = X
			} else {
				Y = E
			}
			F = Y * X
			ce = base.B2i32(uint64(p) < uint64(F))
			if uint64(p) < uint64(F) {
				aL = aK
			} else {
				aL = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(g)+64)) = aL
			cf = Fn2507(m, g+88, 8, 16832087, g+64)
			a = m.M
			if uint64(p) < uint64(F) {
				be = Y
			} else {
				be = F
			}
			cg = base.I32_div_u_s(base.I32_wrap_i64(be), int32(10))
			bf = base.I64_div_s(t, base.I64_extend_i32_u(cg))
			bg = 10
			bh = base.I64_div_s(bf, bg)
			*(*uint32)(unsafe.Add(a, uint32(g)+48)) = uint32(bh)
			aM = base.I32_wrap_i64(bf - bh*bg)
			aN = aM >> 31
			*(*int32)(unsafe.Add(a, uint32(g)+52)) = aM ^ aN - aN
			*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 88
			ch = Fn2507(m, g+96, 32, 16823252, g+48)
			a = m.M
		} else {
			if t == 1 {
				cb = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
				if cb == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
					*(*int64)(unsafe.Add(a, uint32(g)+16)) = 1
					cc = Fn2507(m, g+96, 32, 16823265, g+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
				if t == 0 {
					aI = 17038680
				} else {
					aI = L
				}
				*(*int32)(unsafe.Add(a, uint32(g)+40)) = aI
				aJ = 32
				ca = Fn2507(m, g+96, aJ, 16823265, g+aJ)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = g + 96
		Fn2509(m, 993, l3, 16823293, g)
		a = m.M
		m.G0 = g + 128
		Fn2509(m, 993, l3, 17038673, 0)
		a = m.M
	} else {
		bj = 0
		bk = m.G0
		b = bk - 128
		m.G0 = b
		*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bj)
		G = 16974846
		aO = i >> 63
		j = i ^ aO - aO
		N = 1024
		if N <= j {
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = 16874214
			u = 1048576
			bo = base.B2i32(uint64(j) < uint64(u))
			if uint64(j) < uint64(u) {
				ab = 16966958
			} else {
				ab = 16964981
			}
			if uint64(j) < uint64(u) {
				O = N
			} else {
				O = u
			}
			v = O * N
			bp = base.B2i32(uint64(j) < uint64(v))
			if uint64(j) < uint64(v) {
				ac = ab
			} else {
				ac = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
			bq = Fn2507(m, b+88, 8, 16832087, b+64)
			a = m.M
			if uint64(j) < uint64(v) {
				aP = O
			} else {
				aP = v
			}
			br = base.I32_div_u_s(base.I32_wrap_i64(aP), int32(10))
			aQ = base.I64_div_s(i, base.I64_extend_i32_u(br))
			aR = 10
			aS = base.I64_div_s(aQ, aR)
			*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aS)
			ad = base.I32_wrap_i64(aQ - aS*aR)
			ae = ad >> 31
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad ^ ae - ae
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
			bs = Fn2507(m, b+96, 32, 16823252, b+48)
			a = m.M
		} else {
			if i == 1 {
				bm = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
				if bm == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
					bn = Fn2507(m, b+96, 32, 16823265, b+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
				if i == 0 {
					Z = 17038680
				} else {
					Z = G
				}
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
				aa = 32
				bl = Fn2507(m, b+96, aa, 16823265, b+aa)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
		Fn2509(m, 993, l3, 16823293, b)
		a = m.M
		m.G0 = b + 128
		q = *(*int64)(unsafe.Add(a, uint32(l0)))
		bt = 0
		bu = m.G0
		c = bu - 128
		m.G0 = c
		*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bt)
		H = 16974846
		aT = q >> 63
		k = q ^ aT - aT
		P = 1024
		if P <= k {
			*(*int32)(unsafe.Add(a, uint32(c)+72)) = H
			*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16874214
			w = 1048576
			by = base.B2i32(uint64(k) < uint64(w))
			if uint64(k) < uint64(w) {
				ah = 16966958
			} else {
				ah = 16964981
			}
			if uint64(k) < uint64(w) {
				Q = P
			} else {
				Q = w
			}
			x = Q * P
			bz = base.B2i32(uint64(k) < uint64(x))
			if uint64(k) < uint64(x) {
				ai = ah
			} else {
				ai = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
			bA = Fn2507(m, c+88, 8, 16832087, c+64)
			a = m.M
			if uint64(k) < uint64(x) {
				aU = Q
			} else {
				aU = x
			}
			bB = base.I32_div_u_s(base.I32_wrap_i64(aU), int32(10))
			aV = base.I64_div_s(q, base.I64_extend_i32_u(bB))
			aW = 10
			aX = base.I64_div_s(aV, aW)
			*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(aX)
			aj = base.I32_wrap_i64(aV - aX*aW)
			ak = aj >> 31
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj ^ ak - ak
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 88
			bC = Fn2507(m, c+96, 32, 16823252, c+48)
			a = m.M
		} else {
			if q == 1 {
				bw = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
				if bw == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
					bx = Fn2507(m, c+96, 32, 16823265, c+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
				if q == 0 {
					af = 17038680
				} else {
					af = H
				}
				*(*int32)(unsafe.Add(a, uint32(c)+40)) = af
				ag = 32
				bv = Fn2507(m, c+96, ag, 16823265, c+ag)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = c + 96
		Fn2509(m, 993, l3, 16823293, c)
		a = m.M
		m.G0 = c + 128
		al = l0 + 16
		r = *(*int64)(unsafe.Add(a, uint32(al)))
		bD = 0
		bE = m.G0
		d = bE - 128
		m.G0 = d
		*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(bD)
		I = 16974846
		aY = r >> 63
		l = r ^ aY - aY
		R = 1024
		if R <= l {
			*(*int32)(unsafe.Add(a, uint32(d)+72)) = I
			*(*int32)(unsafe.Add(a, uint32(d)+68)) = 16874214
			y = 1048576
			bI = base.B2i32(uint64(l) < uint64(y))
			if uint64(l) < uint64(y) {
				ao = 16966958
			} else {
				ao = 16964981
			}
			if uint64(l) < uint64(y) {
				S = R
			} else {
				S = y
			}
			z = S * R
			bJ = base.B2i32(uint64(l) < uint64(z))
			if uint64(l) < uint64(z) {
				ap = ao
			} else {
				ap = 16968537
			}
			*(*int32)(unsafe.Add(a, uint32(d)+64)) = ap
			bK = Fn2507(m, d+88, 8, 16832087, d+64)
			a = m.M
			if uint64(l) < uint64(z) {
				aZ = S
			} else {
				aZ = z
			}
			bL = base.I32_div_u_s(base.I32_wrap_i64(aZ), int32(10))
			a0 = base.I64_div_s(r, base.I64_extend_i32_u(bL))
			a1 = 10
			a2 = base.I64_div_s(a0, a1)
			*(*uint32)(unsafe.Add(a, uint32(d)+48)) = uint32(a2)
			aq = base.I32_wrap_i64(a0 - a2*a1)
			ar = aq >> 31
			*(*int32)(unsafe.Add(a, uint32(d)+52)) = aq ^ ar - ar
			*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 88
			bM = Fn2507(m, d+96, 32, 16823252, d+48)
			a = m.M
		} else {
			if r == 1 {
				bG = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
				if bG == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
					*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
					bH = Fn2507(m, d+96, 32, 16823265, d+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
				if r == 0 {
					am = 17038680
				} else {
					am = I
				}
				*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
				an = 32
				bF = Fn2507(m, d+96, an, 16823265, d+an)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = d + 96
		Fn2509(m, 993, l3, 16823293, d)
		a = m.M
		m.G0 = d + 128
		bN = 0
		*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(bN)
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = h + 64
		as = 993
		at = 16823293
		Fn2509(m, as, l3, at, h+32)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 17032561
		Fn2509(m, as, l3, at, h+16)
		a = m.M
		ci = *(*int64)(unsafe.Add(a, uint32(al)))
		if ci == 0 {
			Fn2509(m, 993, l3, 17034442, 0)
			a = m.M
		} else {
			Fn2509(m, 993, l3, 17032553, 0)
			a = m.M
			if l4 != 0 {
				au = l4
			} else {
				au = 16931012
			}
			*(*int32)(unsafe.Add(a, uint32(h))) = au
			av = 993
			Fn2509(m, av, l3, 16835002, h)
			a = m.M
			Fn2509(m, av, l3, 17038673, 0)
			a = m.M
		}
	}
	m.G0 = h + 96
	return
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, z, T, i, U, V, W, X, j, Y, Z, aa, A, ab, ac int32
	var d, ad, k, ae, l, af, n, ag, r, e, B, C, D, E, s, F int32
	var G, H, t, I, J, ah, f, u, K, v, ai, w, aj, ak, L, x int32
	var al, y, am, an, ao, g, h, N, O, ap, P, o, p, aq, c, q int32
	var Q, R, ar, as int32
	_, _, _, _, _, _ = V, Z, ac, ak, an, as
	S = m.G0
	b = S - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	z = 16
	T = m.G0
	i = T - z
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + z
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = Fn9516(m, b+160, 128, 16875633, U)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b+287))) = uint8(W)
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 160
	X = m.G0
	j = X - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = Fn9516(m, b+32, 128, 17031480, Y)
	a = m.M
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b+159))) = uint8(aa)
	m.G0 = j + 16
	A = b + 32
	ab = Fn9540(m, A)
	a = m.M
	ac = Fn9501(m, A, 1, ab, l0)
	a = m.M
	d = b + 32
	if d&3 == 0 {
		e = d
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 0 {
		goto g
	}
	u = d - d
h:
	if 34 < u {
		goto i
	}
	K = u + -35
j:
	v = 32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if v == ai {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == aj {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
k:
	L = K + 1
	if L != 0 {
		K = L
		goto j
	}
i:
	x = 61
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if x == al {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == am {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
l:
	ao = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+309)) = uint16(ao)
	g = 20
	h = l3 * l2
	N = 3
m:
	O = base.I32_div_u_s(h, int32(10))
	ap = O*246 + h + 48
	*(*uint8)(unsafe.Add(a, uint32(b+288+g))) = uint8(ap)
	P = -1
	o = N + P
	p = g + P
	if g != 0 {
		goto n
	}
	c = p
	q = o
c:
	if uint32(h) < 10 {
		goto o
	}
	if -1 < c {
		g = c
		h = O
		N = q
		goto m
	}
o:
	if c < 0 {
		goto f
	}
	Q = c + 1
	if Q == 0 {
		goto f
	}
	base.MemoryFill(m, b+288, int32(32), Q)
f:
	R = b + 288
	ar = Fn9540(m, R)
	a = m.M
	as = Fn9501(m, R, 1, ar, l0)
	a = m.M
	m.G0 = b + 400
	return
b:
	u = f - d
	goto h
a:
	B = e + -5
	C = e + -4
p:
	D = 4
	E = B + D
	s = C + D
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = s
		goto p
	}
	H = E
	t = s
q:
	I = 1
	J = H + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah != 0 {
		H = J
		t = t + I
		goto q
	}
	f = J
	goto b
g:
	k = b + 33
	if k&3 == 0 {
		e = k
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		f = k
		goto b
	}
	l = b + 34
	if l&3 == 0 {
		e = l
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		f = l
		goto b
	}
	n = b + 35
	if n&3 == 0 {
		e = n
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		f = n
		goto b
	}
	r = b + 36
	if r&3 != 0 {
		f = r
		goto b
	}
	e = r
	goto a
d:
	ak = Fn9491(m, l0, v)
	a = m.M
	goto k
e:
	an = Fn9491(m, l0, x)
	a = m.M
	goto l
n:
	if o != 0 {
		c = p
		q = o
		goto c
	}
	if !(10 <= uint32(h)) {
		c = p
		q = o
		goto c
	}
	aq = 44
	*(*uint8)(unsafe.Add(a, uint32(b+288+p))) = uint8(aq)
	c = g + -2
	q = 3
	goto c
}
func Fn2619(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, d, e, K, L, p, c, q, r, s, t, h, u, N, v, O int32
	var b, w, i, x, P, y, z, j, A, k, B, C, Q, D, E, F int32
	var l, G, f, n, g, R, o, H, I int32
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	if e == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = L + -1
	Fn2386(m, e)
	a = m.M
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = c + -4
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | N&3
	v = q + 3824
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	b = c
g:
	if b == 0 {
		return -1
	}
	w = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn2372(m, P)
	a = m.M
	switch y + 1 {
	case 0:
		o = y
		goto b
	default:
	case 2:
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
j:
	C = 20
	*(*int32)(unsafe.Add(a, uint32(b+C))) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	D = Fn2344(m, Q, 19674576, 2)
	a = m.M
	switch D + 1 {
	case 0:
		o = D
		goto b
	default:
	case 2:
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		g = l
		goto a
	}
	f = l
	n = G
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	g = f
a:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	R = Fn2347(m, b)
	a = m.M
	o = R
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return o
l:
	b = 0
	goto g
e:
	p = Fn4590(m, 19637168, 3)
	a = m.M
	if p != 0 {
		c = p
		goto f
	}
	goto l
i:
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = z + 1
m:
	j = 19619644
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	if A < 1073741824 {
		f = j
		n = A
		goto c
	}
	g = j
	goto a
k:
	E = 19619644
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	if F < 1073741824 {
		f = E
		n = F
		goto c
	}
	g = E
	goto a
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, p, A, B, C, q, D, af, E, r, s, F, c, i int32
	var t, G, H, I, J, ag, ah, K, L, ai, aj, N, u, v, ak, d int32
	var al, O, j, am, an, b, h, w, ao, P, ap, aq, ar, Q, as, at int32
	var au, k, x, R, e, y, av, S, aw, ax, ay, T, az, aA, aB, l int32
	var U, V, W, X, Y, Z, aa, z, ab, aC, ac, aD, ad, ae, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19634640 {
		c = f
		goto g
	}
	if f == 19635216 {
		c = f
		goto g
	}
	n = 19634640
	o = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if o != 0 {
		goto k
	}
	p = f
l:
	if p != n {
		goto m
	}
	s = 1
h:
	if s != 0 {
		goto n
	}
	F = 19635216
o:
	c = F
g:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(c+84)))
	G = 1
	H = int32(uint32(t)>>14)&G + base.B2i32(t&24 != i)
	I = 3
	J = H << (uint(I) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = (ag + ah*G + I) & -4
	if t&4 == i {
		u = K
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+444)))
	ai = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(L+12)))
	N = ai + aj
	u = K + N<<2 + (N+3)&-4 + 4
p:
	v = Fn2589(m, u+J)
	a = m.M
	if v != 0 {
		goto q
	}
	ak = Fn4493(m)
	a = m.M
	b = ak
r:
	if b == 0 {
		g = i
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = h
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 19634640 {
		goto b
	}
	if w == 19635216 {
		goto b
	}
	ao = Fn2866(m, w, 19634640)
	a = m.M
	if ao != 0 {
		goto b
	}
	P = l0 + 4
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	aq = Fn2866(m, ap, 19635216)
	a = m.M
	if aq == 0 {
		goto s
	}
b:
	ar = Fn2697(m, b, l0)
	a = m.M
	k = ar
c:
	if k != 0 {
		goto t
	}
	if l2 < 1 {
		goto i
	}
	x = l1
	R = l2
u:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if l0 == e {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if y == 19634640 {
		goto d
	}
	if y == 19635216 {
		goto d
	}
	av = Fn2866(m, y, 19634640)
	a = m.M
	if av != 0 {
		goto d
	}
	S = e + 4
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	ax = Fn2866(m, aw, 19635216)
	a = m.M
	if ax == 0 {
		goto v
	}
d:
	ay = Fn2697(m, b, e)
	a = m.M
	l = ay
e:
	if l == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		g = h
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		g = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
f:
	s = r
	goto h
k:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if C < 1 {
		r = B
		goto f
	}
	q = o + 16
	D = C
w:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == n {
		goto x
	}
	E = D + -1
	if E == 0 {
		r = B
		goto f
	}
	q = q + 4
	D = E
	goto w
y:
	r = 0
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if A != 0 {
		p = A
		goto l
	}
	goto y
x:
	s = 1
	goto h
n:
	F = n
	goto o
a:
	return g
q:
	if H == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
z:
	d = v + J
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if al&64 == 0 {
		goto A
	}
	Fn4586(m, d)
	a = m.M
A:
	O = u + -8
	if O == 0 {
		goto B
	}
	base.MemoryFill(m, d+8, int32(0), O)
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if am != 0 {
		goto C
	}
	if 1073741823 < j {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
D:
	Fn2386(m, d)
	a = m.M
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if an&4 == 0 {
		goto F
	}
	Fn2054(m, d, c)
	a = m.M
F:
	b = d
	goto r
C:
	if 1073741823 < j {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
G:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	goto E
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		g = h
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		g = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 19611248 {
		as = Fn2698(m, b, l0)
		a = m.M
		k = as
		goto c
	}
	if Q == 19614240 {
		at = Fn2698(m, b, l0)
		a = m.M
		k = at
		goto c
	}
	au = Fn2699(m, b, l0)
	a = m.M
	k = au
	goto c
i:
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = b + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	ab = b + -4
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aC&3
	ac = X + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	g = b
	goto a
j:
	W = R + -1
	if W != 0 {
		x = x + 4
		R = W
		goto u
	}
	goto i
v:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 19611248 {
		az = Fn2698(m, b, e)
		a = m.M
		l = az
		goto e
	}
	if T == 19614240 {
		aA = Fn2698(m, b, e)
		a = m.M
		l = aA
		goto e
	}
	aB = Fn2699(m, b, e)
	a = m.M
	l = aB
	goto e
}
func Fn2841(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, N, d, s, g, h, O, P, t, e, u, v, w, x, j, y int32
	var Q, z, R, b, S, T, U, A, k, B, C, V, D, E, l, n int32
	var W, X, c, o, Y, Z, F, aa, G, p, ab, ac, q, H, I, J int32
	var ad, r, K, L, f int32
	i = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	if h == s {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = P + -1
	Fn2386(m, h)
	a = m.M
	e = h
g:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	j = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	y = e + -4
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | Q&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = i
	*(*int32)(unsafe.Add(a, uint32(e+8))) = i
	z = u + 3824
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	b = e
h:
	if b == 0 {
		f = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if S&2 == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	U = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	A = U + -1
	k = T + A*28
	B = k + 91548
	if 10 < uint32(A) {
		goto j
	}
	C = k + 97240
k:
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	if V == l0 {
		goto l
	}
	D = C
m:
	E = D + 20
n:
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	if l != 0 {
		goto o
	}
	f = b
a:
	m.G0 = d + 16
	return f
p:
	b = s
	goto h
f:
	t = Fn4588(m, 19608672)
	a = m.M
	if t == 0 {
		goto p
	}
	e = t
	goto g
i:
	E = l0 + 180
	goto n
j:
	C = B
	goto k
l:
	D = B
	goto m
o:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	W = Fn1938(m, l, d+12, n, d+8, n)
	a = m.M
	if W == 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if c == 19619644 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < 1 {
		goto b
	}
	if 1073741823 < uint32(o) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
s:
	if c == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&33554432 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	G = b + 8
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa <= p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+p<<2))) = c
	q = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if q < 0 {
		goto v
	}
b:
	J = 0
	ad = Fn1938(m, l, d+12, J, d+8, J)
	a = m.M
	if ad != 0 {
		goto r
	}
q:
	f = b
	goto a
v:
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		f = r
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		f = r
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = r
	goto a
c:
	Fn4503(m, 16937432, 569)
	a = m.M
	q = -1
	goto d
u:
	ac = Fn1700(m, b, c)
	a = m.M
	q = ac
	goto d
}
func Fn2868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, L, N, e, t, l, O, P, Q, R, S, u, T, v int32
	var w, n, x, U, V, y, W, z, g, X, o, p, A, B, C, h int32
	var Y, D, E, F, q, G, r, i, H, Z, aa, ab, d, ac, j, ad int32
	var ae, af, s, I, J, K, k int32
	_ = X
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	b = f + (c^int32(uint32(l1)>>3))&4095*12
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if L != c {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if N != l1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	if e != 0 {
		goto i
	}
	l = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	return O
d:
	if c != 0 {
		d = c
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(P) {
		d = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 19646544 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < R {
		d = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if u&4096 == 0 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(T) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if w < 1 {
		z = u
		goto j
	}
	n = v + 16
	x = w
k:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = Fn2851(m, f, U)
	a = m.M
	if V == 0 {
		goto a
	}
	y = x + -1
	if y != 0 {
		n = n + 4
		x = y
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	z = W
j:
	if z&256 == 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[92]))
	if 131070 < uint32(g) {
		goto a
	}
	X = 5888
	o = g + 1
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p == g {
		goto n
	}
	A = p
o:
	*(*int32)(unsafe.Add(a, _consts[92])) = A
	if p != g {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if C != 0 {
		F = C
		q = B
		G = o
		goto f
	}
	r = B
	i = o
g:
	*(*int32)(unsafe.Add(a, uint32(l0+192))) = i
	H = l0 + 206
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aa = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(r+i&4095<<2)+uint32(_consts[93]))) = l0
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	d = ab
b:
	ac = Fn2871(m, l0, l1, l2)
	a = m.M
	if -1 < ac {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(t < 1073741824) {
		l = e | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	l = e
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(q+F&4095<<2)+uint32(_consts[93]))) = 0
	r = q
	i = G
	goto g
l:
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = h + 1
	Y = 0
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	E = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if E == Y {
		r = D
		i = h
		goto g
	}
	F = E
	q = D
	G = h
	goto f
n:
	A = o
	goto o
p:
	j = 0
	if d == j {
		k = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad != 19646544 {
		k = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < ae {
		k = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = af & -2
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	k = d
c:
	return k
}
func Fn2977(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, c, d, i, b, j, v, w, k, l, x, n, y, g, o, e int32
	var p, z, q, A, B, f, r, s, t, C, h int32
	_ = B
	u = m.G0
	c = u - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if d != 0 {
		goto g
	}
	b = 19619644
b:
	j = 4
	v = *(*int32)(unsafe.Add(a, uint32(b+j)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, x, 16963236)
	a = m.M
	h = -1
d:
	m.G0 = c + 16
	return h
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	b = d
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n < 2 {
		f = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = b + 20
	o = n + -1
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	p = base.B2i32(e == 0)
	if e == 0 {
		f = p
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if z&1 == 0 {
		goto e
	}
	q = o + -1
	if q == 0 {
		f = p
		goto a
	}
	g = g + 4
	o = q
	goto i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if f != 0 {
		h = -1
		goto d
	}
	t = l0 + 84
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = C | 256
	Fn2854(m, l0)
	a = m.M
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn4454(m, A, 16964634, c)
	a = m.M
	f = 1
	goto a
	goto e
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, h, i, j, k, u, l, f, v, w, d, n, x, e int32
	var o, p, g, q, r, b int32
	s = m.G0
	c = s - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	if l1 == 19619644 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t == 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto d
	}
	b = l0
a:
	m.G0 = c + 16
	return b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19641952 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	u = m.G0
	l = 16
	f = u - l
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	w = Fn922(m, v, k, j, c)
	a = m.M
	m.G0 = f + l
	b = w
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
e:
	d = Fn2981(m, i, l1)
	a = m.M
	if d == 0 {
		b = 0
		goto a
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[95]))
	e = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 19641952, n, n)
	a = m.M
	if e != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o <= 1073741823 {
		goto g
	}
	b = 0
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
i:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l1
	b = e
	goto a
g:
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = 0
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = 0
	goto a
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, p, h, q, R, i, S, T int32
	var U, V, W, X, r, j, s, t, Y, u, v, c, k, Z, e, l int32
	var aa, ab, ac, ad, ae, w, x, d, af, y, z, ag, A, ah, B, C int32
	var ai, D, E, F, aj, f, ak, n, al, am, an, G, H, ao, o, g int32
	_, _, _ = L, Q, ai
	I = m.G0
	b = I - 48
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16943095
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = Fn4454(m, K, 17026985, b)
	a = m.M
	g = -1
a:
	m.G0 = b + 48
	return g
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if N&1 != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16943095
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Q = Fn4454(m, P, 17027074, b+32)
		a = m.M
		g = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16943095
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = -1
	h = 16
	q = b + h
	R = m.G0
	i = R - h
	m.G0 = i
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	T = Fn5582(m, S, 16941618, 16963158, q)
	a = m.M
	m.G0 = i + h
	if T < 0 {
		g = p
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if U == 0 {
		goto g
	}
	Fn2854(m, l0)
	a = m.M
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if V&2 == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	X = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	r = X + -1
	j = W + r*28
	s = j + 91548
	if 10 < uint32(r) {
		goto i
	}
	t = j + 97240
j:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if Y == l0 {
		goto k
	}
	u = t
l:
	v = u + 16
m:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	k = 19700312
	Z = m.G0
	e = Z - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if aa&32 != 0 {
		goto n
	}
	if l == 19614240 {
		goto o
	}
	ab = Fn2866(m, l, 19614240)
	a = m.M
	if ab == 0 {
		goto p
	}
o:
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ac, 16855102)
	a = m.M
	f = -1
b:
	m.G0 = e + 16
	if f < 0 {
		g = p
		goto a
	}
	ak = 19702064
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if al&32 != 0 {
		goto q
	}
	if n == 19614240 {
		goto r
	}
	am = Fn2866(m, n, 19614240)
	a = m.M
	if am == 0 {
		goto s
	}
r:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, an, 16789825)
	a = m.M
	o = -1
d:
	g = o
	goto a
h:
	v = l0 + 132
	goto m
i:
	t = s
	goto j
k:
	u = s
	goto l
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad != 0 {
		goto t
	}
	f = 0
	goto b
p:
	Fn4503(m, 16937485, 3288)
	a = m.M
	f = -1
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, _consts[96]))
	if ae != 19646544 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	if w != -1 {
		F = w
		goto e
	}
u:
	x = Fn2347(m, k)
	a = m.M
	if x != -1 {
		F = x
		goto e
	}
	d = Fn4477(m)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if af == y {
		goto v
	}
	Fn4456(m, d)
	a = m.M
c:
	f = -1
	goto b
e:
	aj = Fn1978(m, c, k, F, 0)
	a = m.M
	f = aj
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 19614240 {
		goto w
	}
	B = 17017318
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	ai = Fn4454(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
w:
	ag = Fn2866(m, z, 19614240)
	a = m.M
	if ag != 0 {
		goto y
	}
	A = 17017359
z:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	B = A
	C = ah
	goto x
y:
	A = 17017318
	goto z
q:
	G = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = G + 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
B:
	ao = Fn1946(m, c, ak, l1)
	a = m.M
	o = ao
	goto d
s:
	Fn4503(m, 16937485, 2799)
	a = m.M
	o = -1
	goto d
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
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
	if d == 19619644 {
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
	n = 19642872
	o = 0
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	p = *(*int32)(unsafe.Add(a, _consts[100]))
	if j&4 == o {
		s = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	I = *(*int32)(unsafe.Add(a, uint32(q+16)))
	J = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = I + J
	s = p + r<<2 + (r+3)&-4 + 4
e:
	b = Fn4589(m, s, (int32(uint32(j)>>14)&1+base.B2i32(j&h != o))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = t + 1
f:
	Fn2386(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if K&4 == 0 {
		goto b
	}
	Fn2054(m, b, n)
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
	y = *(*int32)(unsafe.Add(a, _consts[15]))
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
func Fn3188(m *base.Module, l0 int32) {
	a := m.M
	var h, i, f, A, j, k, l, n, o, B, C, p, D, E, g, b int32
	var q, r, c, s, t, d, u, v, e, w, x, F, G, y, z int32
	h = 0
	i = -4
	f = l0 + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	j = A & i
	k = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	n = 4
	o = l + n
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B&3 | j
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	p = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == h {
	} else {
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
	Fn2068(m, l0)
	a = m.M
	Fn3649(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
	} else {
		z = y + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		if z != 0 {
		} else {
			Fn2323(m, g)
			a = m.M
		}
	}
	return
}
func Fn3198(m *base.Module, l0 int32) {
	a := m.M
	var h, i, f, A, j, k, l, n, o, B, C, p, D, E, g, b int32
	var q, r, c, s, t, d, u, v, e, w, x, F, G, y, z int32
	h = 0
	i = -4
	f = l0 + i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	j = A & i
	k = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	n = 4
	o = l + n
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B&3 | j
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	p = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == h {
	} else {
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
	Fn2068(m, l0)
	a = m.M
	Fn3649(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
	} else {
		z = y + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		if z != 0 {
		} else {
			Fn2323(m, g)
			a = m.M
		}
	}
	return
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bG, i, bH, bI, bJ, bK, bL, bM, ao, A, bN, bO, bP, ap, bQ, O int32
	var bR, aq, bS, ar, b, bT, bU, bV, bW, bX, bY, bZ, as, c, l, H int32
	var at, b0, n, au, j, k, o, I, av, b1, B, P, C, D, aw, b2 int32
	var Q, ax, b3, ay, b4, az, b5, aA, aB, b6, R, aC, E, aD, aE, p int32
	var q, b7, aF, b8, aG, b9, ca, aH, S, T, r, aI, aJ, U, V, aK int32
	var cb, aL, aM, aN, aO, aP, e, f, cc, aQ, cd, aR, ce, aS, cf, aT int32
	var cg, ch, ci, cj, aU, aV, ck, aW, aX, cl, W, aY, F, aZ, a0, s int32
	var t, cm, a1, cn, co, cp, a2, X, Y, u, a3, a4, Z, aa, a5, cq int32
	var a6, a7, a8, a9, ba, g, h, cr, bb, cs, bc, ct, cu, cv, cw, cx int32
	var cy, bd, be, cz, bf, bg, cA, bh, bi, ab, G, bj, bk, v, w, cB int32
	var bl, cC, bm, cD, cE, bn, ac, bo, ad, ae, af, cF, bp, bq, br, bs int32
	var bt, bu, ag, ah, ai, bv, aj, ak, al, cG, cH, cI, x, bw, bx, by int32
	var bz, d, J, cJ, K, bA, bB, bC, am, y, L, bD, bE, bF, an, z int32
	var cK, N int32
	_, _, _, _, _ = bL, bP, bU, b4, cK
	bG = m.G0
	i = bG - 32
	m.G0 = i
	bH = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if bI&16 == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+87))))
	if bK&16 != 0 {
		goto q
	}
p:
	bL = 0
	bM = m.G0
	ao = 16
	A = bM - ao
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = 16937790
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1543
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	bP = Fn4459(m, bN, bO, 16855515, A)
	a = m.M
	m.G0 = A + ao
b:
	N = -1
g:
	m.G0 = i + 32
	return N
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if !(uint32(l3) <= uint32(ap)) {
		bQ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bQ, 16906276)
		a = m.M
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(uint32(l1) <= uint32(O)) {
		bR = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bR, 16906276)
		a = m.M
		goto b
	}
	aq = -1
	if !(aq < l4) {
		bS = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bS, 16884822)
		a = m.M
		N = aq
		goto g
	}
	ar = ap - l3
	if ar < l4 {
		goto r
	}
	b = l4
s:
	if !(b+l1 <= O) {
		*(*int32)(unsafe.Add(a, uint32(i))) = b
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
		bT = *(*int32)(unsafe.Add(a, _consts[4]))
		bU = Fn4454(m, bT, 16808496, i)
		a = m.M
		goto b
	}
	if b != 0 {
		goto t
	}
	N = 0
	goto g
r:
	b = ar
	goto s
t:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bV != 19646544 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW != 1 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bX != -1 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if bY&3 != 0 {
		goto e
	}
	as = 0
u:
	if as != 0 {
		goto b
	}
	c = 0
	if b == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	H = l & 32
	if H == 0 {
		goto v
	}
	if l&64 != 0 {
		goto w
	}
	at = 28
x:
	n = l2 + at
y:
	au = 7
	j = int32(uint32(l)>>2) & au
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = int32(uint32(k)>>2) & au
	I = k & 32
	if I == 0 {
		goto z
	}
	if k&64 != 0 {
		goto A
	}
	av = 28
B:
	B = l0 + av
C:
	if j != o {
		goto D
	}
	if l&64 != 0 {
		goto f
	}
	if k&64 == 0 {
		goto f
	}
	P = n + b
	C = n
E:
	if uint32(P) <= uint32(C) {
		goto f
	}
	if C&3 == 0 {
		goto F
	}
	Q = C
G:
	ax = -1
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if ax < b3 {
		C = Q + 1
		goto E
	}
	d = ax
a:
	J = d
h:
	if J == 0 {
		N = b
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bA = int32(uint32(K)>>2) & 7
	if K&32 != 0 {
		goto H
	}
	switch bA + -1 {
	case 0:
		goto I
	case 1:
		am = 16982418
		goto i
	default:
	case 3:
		goto J
	}
	y = 16979240
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bD = int32(uint32(L)>>2) & 7
	if L&32 != 0 {
		goto K
	}
	switch bD + -1 {
	case 0:
		goto L
	case 1:
		an = 16982418
		goto j
	default:
	case 3:
		goto M
	}
	z = 16979240
d:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	cK = Fn4454(m, cJ, 16808209, i+16)
	a = m.M
	goto b
e:
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bZ, 16927319)
	a = m.M
	as = -1
	goto u
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	n = b0
	goto y
w:
	at = 20
	goto x
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	B = b1
	goto C
A:
	av = 20
	goto B
D:
	b4 = base.B2i32(j != 1)
	if j != 1 {
		goto k
	}
	if o != 2 {
		goto k
	}
	if I == 0 {
		goto N
	}
	if k&64 != 0 {
		goto O
	}
	az = 28
P:
	aA = l0 + az
Q:
	if H == 0 {
		goto R
	}
	if l&64 != 0 {
		goto S
	}
	aB = 28
T:
	R = l2 + aB
U:
	aC = aA + l1<<1
	E = R + l3
	aD = E + b
	aE = E + b&-4
	if uint32(aE) <= uint32(E) {
		T = aC
		r = E
		goto V
	}
	p = aC
	q = E
W:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(b7)
	aF = 2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*uint16)(unsafe.Add(a, uint32(p+aF))) = uint16(b8)
	aG = 4
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+aF))))
	*(*uint16)(unsafe.Add(a, uint32(p+aG))) = uint16(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*uint16)(unsafe.Add(a, uint32(p+6))) = uint16(ca)
	aH = p + 8
	S = q + aG
	if uint32(S) < uint32(aE) {
		p = aH
		q = S
		goto W
	}
	T = aH
	r = S
V:
	if uint32(aD) <= uint32(r) {
		d = c
		goto a
	}
	aI = b + l3 + R
	aJ = (aI - r) & 7
	if aJ != 0 {
		goto X
	}
	aO = r
	aP = T
Y:
	if 4294967288 < uint32(r-aI) {
		d = c
		goto a
	}
	e = aO
	f = aP
Z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cc)
	aQ = 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+aQ))) = uint16(cd)
	aR = 4
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e+aQ))))
	*(*uint16)(unsafe.Add(a, uint32(f+aR))) = uint16(ce)
	aS = 6
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+aS))) = uint16(cf)
	aT = 8
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+aR))))
	*(*uint16)(unsafe.Add(a, uint32(f+aT))) = uint16(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e+aS))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(cj)
	aU = e + aT
	if uint32(aU) < uint32(aD) {
		e = aU
		f = f + 16
		goto Z
	}
	d = c
	goto a
f:
	ay = j * b
	if ay == 0 {
		goto aa
	}
	base.MemoryCopy(m, B+j*l1, n+j*l3, ay)
aa:
	J = 0
	goto h
F:
	D = C
ab:
	aw = D + 4
	if uint32(P) < uint32(aw) {
		goto ac
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b2&-2139062144 == 0 {
		D = aw
		goto ab
	}
	J = -1
	goto h
ac:
	if D == P {
		goto f
	}
	Q = D
	goto G
k:
	if j != 1 {
		goto l
	}
	if o != 4 {
		goto l
	}
	if I == 0 {
		goto ad
	}
	if k&64 != 0 {
		goto ae
	}
	aV = 28
af:
	aW = l0 + aV
ag:
	if H == 0 {
		goto ah
	}
	if l&64 != 0 {
		goto ai
	}
	aX = 28
aj:
	W = l2 + aX
ak:
	aY = aW + l1<<2
	F = W + l3
	aZ = F + b
	a0 = F + b&-4
	if uint32(a0) <= uint32(F) {
		Y = aY
		u = F
		goto al
	}
	s = aY
	t = F
am:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	a1 = 4
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*int32)(unsafe.Add(a, uint32(s+a1))) = cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = cp
	a2 = s + 16
	X = t + a1
	if uint32(X) < uint32(a0) {
		s = a2
		t = X
		goto am
	}
	Y = a2
	u = X
al:
	if uint32(aZ) <= uint32(u) {
		d = c
		goto a
	}
	a3 = b + l3 + W
	a4 = (a3 - u) & 7
	if a4 != 0 {
		goto an
	}
	a9 = u
	ba = Y
ao:
	if 4294967288 < uint32(u-a3) {
		d = c
		goto a
	}
	g = a9
	h = ba
ap:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	bb = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*int32)(unsafe.Add(a, uint32(h+bb))) = cs
	bc = 8
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(h+bc))) = ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g+bb))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cv
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = cx
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = cy
	bd = g + bc
	if uint32(bd) < uint32(aZ) {
		g = bd
		h = h + 32
		goto ap
	}
	d = c
	goto a
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aA = b5
	goto Q
O:
	az = 20
	goto P
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	R = b6
	goto U
S:
	aB = 20
	goto T
X:
	U = r
	V = T
	aK = aJ
aq:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(cb)
	aL = V + 2
	aM = U + 1
	aN = aK + -1
	if aN != 0 {
		U = aM
		V = aL
		aK = aN
		goto aq
	}
	aO = aM
	aP = aL
	goto Y
l:
	if j != 2 {
		goto m
	}
	if o != 4 {
		goto m
	}
	if I == 0 {
		goto ar
	}
	if k&64 != 0 {
		goto as
	}
	be = 28
at:
	bf = l0 + be
au:
	if H == 0 {
		goto av
	}
	if l&64 != 0 {
		goto aw
	}
	bg = 28
ax:
	bh = l2 + bg
ay:
	bi = bf + l1<<2
	ab = 1
	G = bh + l3<<(uint(ab)%32)
	bj = G + b<<(uint(ab)%32)
	bk = G + b&2147483644<<(uint(ab)%32)
	if uint32(bk) <= uint32(G) {
		bo = bi
		ad = G
		goto az
	}
	v = bi
	w = G
aA:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = cB
	bl = 4
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+bl))) = cC
	bm = 8
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(w+bl))))
	*(*int32)(unsafe.Add(a, uint32(v+bm))) = cD
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = cE
	bn = v + 16
	ac = w + bm
	if uint32(ac) < uint32(bk) {
		v = bn
		w = ac
		goto aA
	}
	bo = bn
	ad = ac
az:
	if uint32(bj) <= uint32(ad) {
		d = c
		goto a
	}
	ae = bo
	af = ad
aB:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	bp = af + 2
	if uint32(bp) < uint32(bj) {
		ae = ae + 4
		af = bp
		goto aB
	}
	d = c
	goto a
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aW = ck
	goto ag
ae:
	aV = 20
	goto af
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	W = cl
	goto ak
ai:
	aX = 20
	goto aj
an:
	Z = u
	aa = Y
	a5 = a4
aC:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	a6 = aa + 4
	a7 = Z + 1
	a8 = a5 + -1
	if a8 != 0 {
		Z = a7
		aa = a6
		a5 = a8
		goto aC
	}
	a9 = a7
	ba = a6
	goto ao
m:
	if b < 1 {
		d = c
		goto a
	}
	if o == 2 {
		goto aD
	}
	bq = 1114111
aE:
	if o == 1 {
		goto aF
	}
	br = bq
aG:
	if k&64 != 0 {
		goto aH
	}
	bs = br
aI:
	bt = 1
	bu = 2
	ag = n + l3
	ah = B + l1<<(uint(bu)%32)
	ai = B + l1<<(uint(bt)%32)
	bv = b
	aj = n + l3<<(uint(bu)%32)
	ak = n + l3<<(uint(bt)%32)
	al = B + l1
aJ:
	switch j + -1 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	x = cI
n:
	if uint32(x) <= uint32(bs) {
		goto aM
	}
	J = -1
	goto h
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bf = cz
	goto au
as:
	be = 20
	goto at
av:
	cA = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bh = cA
	goto ay
aw:
	bg = 20
	goto ax
aD:
	bq = 65535
	goto aE
aF:
	br = 255
	goto aG
aH:
	bs = 127
	goto aI
aN:
	d = c
	goto a
aL:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	x = cH
	goto n
aK:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	x = cG
	goto n
aM:
	switch o + -1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
o:
	bw = 2
	bx = 1
	by = 4
	bz = bv + -1
	if bz != 0 {
		ag = ag + bx
		ah = ah + by
		ai = ai + bw
		bv = bz
		aj = aj + by
		ak = ak + bw
		al = al + bx
		goto aJ
	}
	goto aN
aP:
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(x)
	goto o
aO:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(x)
	goto o
i:
	y = am
	goto c
H:
	switch bA + -1 {
	case 0:
		goto aQ
	case 1:
		am = 16982425
		goto i
	default:
	case 3:
		goto aR
	}
	am = 16979217
	goto i
J:
	y = 16981579
	goto c
I:
	if K&64 != 0 {
		goto aS
	}
	bB = 16983003
aT:
	y = bB
	goto c
aS:
	bB = 16873662
	goto aT
aR:
	y = 16981586
	goto c
aQ:
	if K&64 != 0 {
		goto aU
	}
	bC = 16983010
aV:
	y = bC
	goto c
aU:
	bC = 16873669
	goto aV
j:
	z = an
	goto d
K:
	switch bD + -1 {
	case 0:
		goto aW
	case 1:
		an = 16982425
		goto j
	default:
	case 3:
		goto aX
	}
	an = 16979217
	goto j
M:
	z = 16981579
	goto d
L:
	if L&64 != 0 {
		goto aY
	}
	bE = 16983003
aZ:
	z = bE
	goto d
aY:
	bE = 16873662
	goto aZ
aX:
	z = 16981586
	goto d
aW:
	if L&64 != 0 {
		goto a0
	}
	bF = 16983010
a1:
	z = bF
	goto d
a0:
	bF = 16873669
	goto a1
}
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, H, s, t, u, l, f, v, g, w, I, n, J, d, x, o int32
	var y, z, A, p, h, i, j, k, e, K, L, N, b, O, B, C int32
	var P, Q, q, R, S, T, U, c, D, E, V, F, W, X, Y, Z int32
	var r int32
	if !(-1 < l2) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, H, 16884468)
		a = m.M
		return G
	}
	switch l0 + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, Z, 16921526)
	a = m.M
	r = Y
c:
	return r
g:
	X = Fn3318(m, l1, l2)
	a = m.M
	return X
f:
	W = Fn3317(m, l1, l2)
	a = m.M
	return W
e:
	switch l2 {
	case 0:
		r = 19697544
		goto c
	case 1:
		goto h
	default:
	}
	l = l1 + l2
	f = l1
i:
	v = 127
	if uint32(l) <= uint32(f) {
		d = v
		goto d
	}
	if f&3 == 0 {
		goto j
	}
	n = f
k:
	J = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < J {
		f = n + 1
		goto i
	}
l:
	d = 255
d:
	if l2 != 0 {
		goto m
	}
	c = 19697544
a:
	if c != 0 {
		goto n
	}
	return 0
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	t = s & 255
	if s < 0 {
		goto o
	}
	u = t*24 + 19724404
p:
	return u
o:
	u = t<<5 + 19723380
	goto p
j:
	g = f
q:
	w = g + 4
	if uint32(l) < uint32(w) {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I&-2139062144 == 0 {
		g = w
		goto q
	}
	goto l
r:
	if g == l {
		d = v
		goto d
	}
	n = g
	goto k
n:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if D&32 == 0 {
		goto s
	}
	if D&64 != 0 {
		goto t
	}
	E = 28
u:
	F = c + E
v:
	if l2 == 0 {
		r = c
		goto c
	}
	base.MemoryCopy(m, F, l1, l2)
	return c
m:
	if 128 <= uint32(d) {
		goto w
	}
	x = 1
	h = 20
	i = x
	j = 0
	k = 64
	e = x
b:
	if -1 < l2 {
		goto x
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, L, 16782917)
	a = m.M
	c = K
	goto a
y:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, U, 16782867)
	a = m.M
	c = T
	goto a
w:
	o = 28
	if !(256 <= uint32(d)) {
		y = 1
		z = 0
		h = o
		i = y
		j = z
		k = z
		e = y
		goto b
	}
	if !(65536 <= uint32(d)) {
		A = 0
		h = o
		i = A
		j = 1
		k = A
		e = 2
		goto b
	}
	if 1114112 <= uint32(d) {
		goto y
	}
	p = 0
	h = o
	i = p
	j = p
	k = p
	e = 4
	goto b
x:
	if !(uint32(l2) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(e))%32)))) {
		N = Fn4493(m)
		a = m.M
		c = N
		goto a
	}
	b = Fn2589(m, h+e*(l2+1))
	a = m.M
	if b == 0 {
		O = Fn4493(m)
		a = m.M
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = B + 1
z:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l2
	C = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = P&-256 | e<<2 | k | 32
	if !(127 < uint32(d)) {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+l2))) = uint8(Q)
		c = b
		goto a
	}
	q = b + 28
	if i != 0 {
		R = 0
		*(*uint8)(unsafe.Add(a, uint32(q+l2))) = uint8(R)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		S = 0
		*(*uint16)(unsafe.Add(a, uint32(q+l2<<1))) = uint16(S)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+l2<<2))) = 0
	c = b
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(c+28)))
	F = V
	goto v
t:
	E = 20
	goto u
}
func Fn3376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, z, A, d, X, Y, Z, g, aa, ab, ac, ad, B, ae, af, f int32
	var C, ag, ah, ai, aj, ak, al, am, D, u, h, an, b, k, ao, ap int32
	var aq, ar, as, at, E, l, au, n, av, F, G, aw, ax, ay, az, aA int32
	var aB, e, p, H, I, c, aC, i, aD, q, aE, r, aF, s, aG, v int32
	var j, J, K, L, N, w, O, P, Q, x, R, S, aH, o, T, U int32
	var aI, V, W, y int32
	_, _ = av, ay
	if l0 != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	if A != 0 {
		goto g
	}
	Fn2323(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
j:
	d = Fn7427(m, l0)
	a = m.M
	if d == 0 {
		return 0
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&8 == 0 {
		goto k
	}
	c = d
l:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = c + 16
	if i&3 == 0 {
		j = i
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aD != 0 {
		goto m
	}
	T = i - i
n:
	if aC == T {
		goto o
	}
	U = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aI, 16888779)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		y = U
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		y = U
		goto e
	}
	Fn2323(m, c)
	a = m.M
	return 0
k:
	Z = 0
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	if aa == Z {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	ad = Fn3356(m, d, ab, ac)
	a = m.M
	p = ad
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if p != 0 {
		c = p
		goto l
	}
	return 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	if B != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
		af = Fn3357(m, d, B, ae)
		a = m.M
		p = af
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	C = 1
	if f == 0 {
		u = C
		goto f
	}
	ag = Fn9553(m, f, 17219112)
	a = m.M
	if ag == 0 {
		u = C
		goto f
	}
	ah = Fn9553(m, f, 17219140)
	a = m.M
	if ah != 0 {
		goto q
	}
	h = 2
c:
	an = m.G0
	b = an - 48
	m.G0 = b
	k = Fn3334(m, d, b+44)
	a = m.M
	if k != 0 {
		goto r
	}
	e = 0
a:
	m.G0 = b + 48
	p = e
	goto h
f:
	h = u
	goto c
q:
	ai = Fn9553(m, f, 17219204)
	a = m.M
	if ai == 0 {
		h = 3
		goto c
	}
	aj = Fn9553(m, f, 17219236)
	a = m.M
	if aj == 0 {
		h = 4
		goto c
	}
	ak = Fn9553(m, f, 17219264)
	a = m.M
	if ak == 0 {
		h = 5
		goto c
	}
	al = Fn9553(m, f, 17219332)
	a = m.M
	if al == 0 {
		h = 6
		goto c
	}
	am = Fn9553(m, f, 17219388)
	a = m.M
	if am != 0 {
		goto s
	}
	D = 7
t:
	u = D
	goto f
s:
	D = 8
	goto t
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = Fn9555(m, k)
	a = m.M
	if ao != ap {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ar, 16842662)
		a = m.M
		Fn2582(m, k)
		a = m.M
		e = aq
		goto a
	}
	as = Fn5826(m, k, b+40, b+36, b+32, 0, h)
	a = m.M
	Fn2582(m, k)
	a = m.M
	switch as + 3 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 3:
		goto w
	}
	ay = Fn4493(m)
	a = m.M
	e = 0
	goto a
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aA = Fn772(m, az)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2578(m, aB)
	a = m.M
	e = aA
	goto a
u:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ax, 16844067)
	a = m.M
	e = aw
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 1
	l = 0
	au = *(*int32)(unsafe.Add(a, _consts[109]))
	n = Fn909(m, au, 16811062, b)
	a = m.M
	if n == l {
		e = l
		goto a
	}
	av = Fn4126(m, n)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		e = l
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		e = l
		goto a
	}
	Fn2323(m, n)
	a = m.M
	e = l
	goto a
e:
	return y
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	y = 131072
	goto e
d:
	T = o - i
	goto n
b:
	J = j + -5
	K = j + -4
x:
	L = 4
	N = J + L
	w = K + L
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = w
		goto x
	}
	Q = N
	x = w
y:
	R = 1
	S = Q + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aH != 0 {
		Q = S
		x = x + R
		goto y
	}
	o = S
	goto d
m:
	q = c + 17
	if q&3 == 0 {
		j = q
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aE == 0 {
		o = q
		goto d
	}
	r = c + 18
	if r&3 == 0 {
		j = r
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aF == 0 {
		o = r
		goto d
	}
	s = c + 19
	if s&3 == 0 {
		j = s
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG == 0 {
		o = s
		goto d
	}
	v = c + 20
	if v&3 != 0 {
		o = v
		goto d
	}
	j = v
	goto b
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, L, N, O, P, Q, R, S, b, n, o, p, q, T, r, s int32
	var d, t, u, e, v, w, U, x, y, V, z, A, f, g, h, B int32
	var C, D, E, F, i, j, G, c, H, I, J, K, W, k int32
	l = 19620436
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 == 0 {
		k = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&16 == 0 {
		k = l
		goto a
	}
	if l0 != l1 {
		goto e
	}
	if uint32(l2) < 6 {
		goto f
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn3310(m, 16861263)
	a = m.M
	if b == Q {
		goto b
	}
	Fn4458(m, S, R, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return 0
a:
	return k
f:
	W = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[110])))
	k = W
	goto a
e:
	if l2&-2 != 2 {
		goto g
	}
	p = 0
	q = 8
	T = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if T != r {
		j = p
		goto c
	}
	s = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = 2
	u = 7
	e = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	v = int32(uint32(e)>>(uint(t)%32)) & u
	if int32(uint32(d)>>(uint(t)%32))&u != v {
		j = p
		goto c
	}
	if e&32 == 0 {
		goto h
	}
	if e&64 != 0 {
		goto i
	}
	w = 28
j:
	x = l0 + w
k:
	if d&32 == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	y = 28
n:
	z = l1 + y
o:
	A = v * r
	f = 0
	if A == f {
		i = f
		goto d
	}
	g = x
	h = z
	B = A
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != D {
		goto q
	}
	E = 1
	F = B + -1
	if F != 0 {
		g = g + E
		h = h + E
		B = F
		goto p
	}
	i = f
d:
	j = base.B2i32(i == 0)
c:
	if j^base.B2i32(l2 == 3) != 0 {
		goto r
	}
	G = 19571624
s:
	return G
g:
	c = Fn3443(m, l0, l1)
	a = m.M
	switch l2 {
	default:
	case 1:
		goto t
	case 2, 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	}
	if c < 0 {
		goto x
	}
	H = 19571624
y:
	return H
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = U
	goto k
i:
	w = 20
	goto j
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	z = V
	goto o
m:
	y = 20
	goto n
q:
	i = C - D
	goto d
r:
	G = 19571608
	goto s
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if -1 < c {
		goto z
	}
	K = 19571624
A:
	return K
t:
	if c < 1 {
		goto B
	}
	J = 19571624
C:
	return J
v:
	if 0 < c {
		goto D
	}
	I = 19571624
E:
	return I
x:
	H = 19571608
	goto y
D:
	I = 19571608
	goto E
B:
	J = 19571608
	goto C
z:
	K = 19571608
	goto A
}
func Fn3472(m *base.Module, l0 int32) {
	a := m.M
	var ak, w, d, x, al, y, j, z, k, am, A, B, an, ao, ap, C int32
	var aq, ar, as, at, au, h, b, av, g, l, aw, ax, ay, az, n, aA int32
	var D, E, e, aB, F, G, aC, H, aD, I, J, aE, K, L, N, O int32
	var aF, c, aG, P, o, aH, Q, p, R, q, aI, S, T, aJ, aK, aL int32
	var U, aM, aN, aO, V, aP, aQ, W, r, X, s, aR, Y, Z, aS, aT int32
	var aU, aa, aV, aW, aX, aY, f, ab, t, ac, aZ, ad, a0, i, ae, a1 int32
	var a2, a3, af, u, ag, v, a4, ah, ai, a5, a6, a7, aj, a8, a9, ba int32
	_ = aE
	ak = m.G0
	w = 16
	d = ak - w
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x&128 == 0 {
		goto l
	}
	al = Fn4585(m, l0)
	a = m.M
	if al == 0 {
		goto f
	}
	y = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == 0 {
		goto f
	}
	z = -4
	k = l0 + z
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	A = am & z
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	B = j + 4
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an&3 | A
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	C = ap + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aq + -1
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar & 1
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
b:
	m.G0 = d + 16
	return
l:
	switch x & 3 {
	case 0:
		goto c
	case 1:
		goto m
	default:
	}
	a3 = Fn4585(m, l0)
	a = m.M
	if a3 == 0 {
		goto g
	}
	af = l0 + -8
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	if u == 0 {
		goto g
	}
	ag = -4
	v = l0 + ag
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = a4 & ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	ai = u + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5&3 | ah
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = a7 + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + -1
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 & 1
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ba {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
n:
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ab = 96
	if f&ab == ab {
		i = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t == 0 {
		i = f
		goto d
	}
	if f&32 == 0 {
		goto o
	}
	if f&64 != 0 {
		goto p
	}
	ac = 28
q:
	ad = l0 + ac
r:
	if t == ad {
		i = f
		goto d
	}
	Fn2582(m, t)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = a0
d:
	if i&32 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ae == 0 {
		goto h
	}
	Fn2582(m, ae)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+160)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < at {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
s:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	h = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	b = d + 12
	av = m.G0
	g = av - 16
	m.G0 = g
	l = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if aw&32 != 0 {
		goto t
	}
	if b == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
u:
	if l == 19614240 {
		goto v
	}
	ax = Fn2866(m, l, 19614240)
	a = m.M
	if ax == 0 {
		goto w
	}
v:
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ay, 16855102)
	a = m.M
	c = -1
a:
	m.G0 = g + 16
	switch c + 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aY {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
y:
	aQ = Fn4585(m, l0)
	a = m.M
	if aQ == 0 {
		goto i
	}
	W = l0 + -8
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto i
	}
	X = -4
	s = l0 + X
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = aR & X
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	Z = r + 4
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS&3 | Y
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = aU + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aV + -1
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aW & 1
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
z:
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	aG = m.G0
	P = 16
	o = aG - P
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	Fn4472(m, 16961093, d, 0)
	a = m.M
	m.G0 = o + P
	aH = Fn4585(m, l0)
	a = m.M
	if aH == 0 {
		goto j
	}
	Q = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	if p == 0 {
		goto j
	}
	R = -4
	q = l0 + R
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	S = aI & R
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	T = p + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ&3 | S
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	U = aL + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + -1
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aN & 1
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aO {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
A:
	V = l0 + 16
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aP&-4 | 2
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az != 0 {
		goto B
	}
	n = 0
	if b == n {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = n
	goto a
w:
	Fn4503(m, 16937485, 3288)
	a = m.M
	c = -1
	goto a
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aA != 19646544 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != -1 {
		O = D
		goto k
	}
C:
	E = Fn2347(m, l0)
	a = m.M
	if E != -1 {
		O = E
		goto k
	}
	e = Fn4477(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if aB == F {
		goto D
	}
	Fn4456(m, e)
	a = m.M
e:
	N = -1
	if b == 0 {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = N
	goto a
k:
	aF = Fn1978(m, h, l0, O, b)
	a = m.M
	c = aF
	goto a
D:
	G = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if G != 19614240 {
		goto E
	}
	I = 17017318
	J = F
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	aE = Fn4454(m, J, I, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
	goto e
E:
	aC = Fn2866(m, G, 19614240)
	a = m.M
	if aC != 0 {
		goto G
	}
	H = 17017359
H:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	I = H
	J = aD
	goto F
G:
	H = 17017318
	goto H
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = aZ
	goto r
p:
	ac = 20
	goto q
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, I, f, r, s, J, K, L, o, t, N, i, O int32
	var P, Q, d, j, u, v, w, p, x, y, z, q, g, k, l, n int32
	var e, R, b, S, A, B, T, U, V, W, X, Y, c, h, C, Z int32
	var D, aa int32
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&16 != 0 {
		goto d
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn3310(m, 16861263)
	a = m.M
	if f == G {
		goto b
	}
	Fn4458(m, I, H, f)
	a = m.M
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
	return 0
d:
	if l1 < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < J {
		goto f
	}
e:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, L, 16906276)
	a = m.M
	return K
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o&32 == 0 {
		goto g
	}
	if o&64 != 0 {
		goto h
	}
	t = 28
i:
	i = l0 + t
j:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
	d = Q
m:
	if 255 < uint32(d) {
		goto n
	}
	j = d
o:
	if uint32(j) < 128 {
		goto p
	}
	u = j<<5 + 19723380
q:
	return u
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = N
	goto j
h:
	t = 20
	goto i
n:
	v = 1
	if 128 <= uint32(d) {
		goto r
	}
	w = 1
	g = 20
	k = w
	l = 0
	n = 64
	e = w
c:
	if uint32(v) < uint32(int32(uint32(g^2147483647)>>(uint(base.I32_ctz(e))%32))) {
		goto s
	}
	R = Fn4493(m)
	a = m.M
	c = R
a:
	if c != 0 {
		goto t
	}
	return 0
l:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1<<1))))
	d = P
	goto m
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+l1))))
	j = O
	goto o
p:
	u = j*24 + 19724404
	goto q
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
	C = 28
x:
	*(*uint16)(unsafe.Add(a, uint32(c+C))) = uint16(d)
	return c
y:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, Y, 16782867)
	a = m.M
	c = X
	goto a
r:
	p = 28
	if !(256 <= uint32(d)) {
		x = 1
		y = 0
		g = p
		k = x
		l = y
		n = y
		e = x
		goto c
	}
	if !(65536 <= uint32(d)) {
		z = 0
		g = p
		k = z
		l = 1
		n = z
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
		S = Fn4493(m)
		a = m.M
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = A + 1
z:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = v
	B = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T&-256 | e<<2 | n | 32
	if !(127 < uint32(d)) {
		U = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(U)
		c = b
		goto a
	}
	if k != 0 {
		V = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(V)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if l != 0 {
		W = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(W)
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
	D = 28
C:
	*(*int32)(unsafe.Add(a, uint32(c+D))) = d
	return c
v:
	Z = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(d)
	return c
w:
	C = 20
	goto x
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	return c
B:
	D = 20
	goto C
}
func Fn3528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4625(m, l1, l2, c, l3, 19647736, c, 2, c, c, d+8)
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
	W = Fn3465(m, l0, 0, H)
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
	Y = Fn3465(m, l0, i, s)
	a = m.M
	e = Y
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n != 0 {
		goto m
	}
	o = 19619644
n:
	L = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b = Fn509(m, L)
	a = m.M
	if b == 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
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
	if i != 19619644 {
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
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, P, 16928100)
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
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, T, 16800745)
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
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4454(m, ab, 16831044, d)
	a = m.M
	e = aa
	goto a
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4625(m, l1, l2, c, l3, 19647812, c, 2, c, c, d+8)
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
	W = Fn3469(m, l0, 0, H)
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
	Y = Fn3469(m, l0, i, s)
	a = m.M
	e = Y
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n != 0 {
		goto m
	}
	o = 19619644
n:
	L = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b = Fn509(m, L)
	a = m.M
	if b == 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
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
	if i != 19619644 {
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
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, P, 16928100)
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
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, T, 16800745)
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
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4454(m, ab, 16831044, d)
	a = m.M
	e = aa
	goto a
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aj, d, D, e, b, ak, al, am, h, E, F, r, s, G, an, H int32
	var t, I, J, ao, K, u, L, N, ap, O, i, aq, f, j, P, ar int32
	var Q, v, w, R, as, S, x, y, T, at, U, k, l, V, au, c int32
	var av, g, W, n, o, X, Y, z, Z, aa, A, ab, ac, p, ad, B int32
	var ae, af, C, ag, q, ah, ai int32
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if 1 <= l2 {
		goto h
	}
	ai = 0
i:
	m.G0 = d + 16
	return ai
h:
	D = 0
	e = D
	b = D
j:
	switch l0 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	h = am
f:
	E = d + 4
	if h != 931 {
		goto m
	}
	F = -1
	r = b + F
	switch l0 + F {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if r < 0 {
		goto a
	}
	u = b<<2 + l1 + -4
	L = b
p:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = Fn3288(m, N)
	a = m.M
	if ap == 0 {
		i = N
		goto d
	}
	O = L + -1
	if O < 1 {
		goto a
	}
	u = u + -4
	L = O
	goto p
q:
	ai = q
	goto i
l:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))))
	h = al
	goto f
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	h = ak
	goto f
e:
	ah = b + 1
	if ah != l2 {
		e = q
		b = ah
		goto j
	}
	goto q
g:
	if g < 1 {
		q = e
		goto e
	}
	if g == 1 {
		B = e
		ae = 0
		goto r
	}
	W = 0
	n = l3 + e<<2
	o = d + 4
	X = W
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(z) < uint32(Y) {
		goto t
	}
	Z = z
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(A) < uint32(aa) {
		goto v
	}
	ab = A
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(n+4))) = A
	ac = 8
	p = X + -2
	if W-g&2147483646 != p {
		n = n + ac
		o = o + ac
		X = p
		goto s
	}
	ad = e - p
	if g&1 == 0 {
		q = ad
		goto e
	}
	B = ad
	ae = 0 - p
r:
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	C = *(*int32)(unsafe.Add(a, uint32(d+4+ae<<2)))
	if uint32(C) < uint32(af) {
		goto x
	}
	ag = C
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	*(*int32)(unsafe.Add(a, uint32(l3+B<<2))) = C
	q = B + 1
	goto e
m:
	av = Fn3283(m, h, E)
	a = m.M
	g = av
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	g = 1
	goto g
a:
	c = 963
	goto b
d:
	aq = Fn3287(m, i)
	a = m.M
	if aq == 0 {
		goto a
	}
	f = b + 1
	if l2 <= f {
		k = i
		l = f
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	x = b<<2 + l1 + 4
	y = f
B:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	at = Fn3288(m, T)
	a = m.M
	if at == 0 {
		k = T
		l = y
		goto c
	}
	U = y + 1
	if l2 == U {
		c = 962
		goto b
	}
	x = x + 4
	y = U
	goto B
C:
	t = b<<1 + l1 + -2
	I = b
D:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ao = Fn3288(m, J)
	a = m.M
	if ao == 0 {
		i = J
		goto d
	}
	K = I + -1
	if K < 1 {
		goto a
	}
	t = t + -2
	I = K
	goto D
E:
	s = b
F:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+s))))
	an = Fn3288(m, G)
	a = m.M
	if an == 0 {
		i = G
		goto d
	}
	H = s + -1
	if H < 1 {
		goto a
	}
	s = H
	goto F
n:
	if r < 0 {
		goto a
	}
	goto E
o:
	if r < 0 {
		goto a
	}
	goto C
c:
	V = 962
	if l == l2 {
		c = V
		goto b
	}
	au = Fn3287(m, k)
	a = m.M
	if au == 0 {
		c = V
		goto b
	}
	goto a
A:
	v = b<<1 + l1 + 2
	w = f
G:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	as = Fn3288(m, R)
	a = m.M
	if as == 0 {
		k = R
		l = w
		goto c
	}
	S = w + 1
	if l2 != S {
		v = v + 2
		w = S
		goto G
	}
	c = 962
	goto b
z:
	j = f
H:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	ar = Fn3288(m, P)
	a = m.M
	if ar == 0 {
		k = P
		l = j
		goto c
	}
	Q = j + 1
	if l2 != Q {
		j = Q
		goto H
	}
	c = 962
	goto b
t:
	Z = Y
	goto u
v:
	ab = aa
	goto w
x:
	ag = af
	goto y
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var T, U, r, s, g, V, W, X, Y, x, Z, aa, ab, ac, ad, ae int32
	var e, y, af, ag, z, ah, t, h, n, ai, k, A, aj, ak, i, al int32
	var u, B, d, am, an, v, C, ao, D, o, b, E, F, p, ap, G int32
	var H, l, j, aq, I, J, K, w, L, N, c, O, P, f, Q, R int32
	var q int32
	var S, ar, as, at int64
	_, _, _ = ao, ap, aq
	T = 0
	U = m.G0
	r = U - 16
	m.G0 = r
	s = Fn9540(m, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	if V == T {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	Y = Fn3308(m, l1, s, W, X, 0)
	a = m.M
	e = Y
e:
	if e != 0 {
		goto i
	}
	q = -1
d:
	m.G0 = r + 16
	return q
i:
	if l3 != 0 {
		goto j
	}
	h = 0
k:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l6
	n = -1
	ai = m.G0
	k = ai - 48
	m.G0 = k
	A = k + 12
	Fn3245(m, A)
	a = m.M
	aj = Fn3325(m, A, l5, l6)
	a = m.M
	if n < aj {
		goto l
	}
	Fn3249(m, k+12)
	a = m.M
	i = 0
m:
	m.G0 = k + 48
	if i == 0 {
		c = n
		goto a
	}
	al = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == al {
		goto n
	}
	B = u + 8
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != 0 {
		goto o
	}
n:
	am = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4467(m, am, 16841522)
	a = m.M
	c = n
a:
	if h == 0 {
		f = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		f = c
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		f = c
		goto b
	}
	Fn2323(m, h)
	a = m.M
	f = c
b:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		q = f
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		q = f
		goto d
	}
	Fn2323(m, e)
	a = m.M
	q = f
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	if x != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
		aa = Fn3339(m, l1, s, x, Z)
		a = m.M
		e = aa
		goto e
	}
	ab = Fn5310(m, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab+76)))
	ad = Fn3358(m, ac)
	a = m.M
	ae = Fn3371(m, l1, s, ad, 0)
	a = m.M
	e = ae
	goto e
j:
	y = Fn9540(m, l3)
	a = m.M
	if -1 < y {
		goto p
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ag, 16876201)
	a = m.M
	t = af
q:
	if t != 0 {
		h = t
		goto k
	}
	f = -1
	goto b
p:
	z = 0
	ah = Fn3308(m, l3, y, 1, z, z)
	a = m.M
	t = ah
	goto q
l:
	ak = Fn3264(m, k+12)
	a = m.M
	i = ak
	goto m
o:
	S = Fn5697(m)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	if S != ar {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = an + 1
s:
	D = 0
	o = Fn3704(m, u, l0, i, e, l2, h, l4, D, D)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(B)))
	E = b + 5576
	as = Fn5697(m)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if as != at {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = F + -1
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	if o == 0 {
		c = n
		goto a
	}
	w = 0
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		c = w
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		c = w
		goto a
	}
	Fn2323(m, o)
	a = m.M
	c = w
	goto a
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))))
	if v != 0 {
		goto u
	}
	C = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = uint8(C)
	if v == 0 {
		goto w
	}
	ao = Fn5057(m, d+5576, -1, 1)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))) = S
	goto s
u:
	C = v
	goto v
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))))
	ap = base.B2i32(p == 1)
	if p == 1 {
		goto x
	}
	G = p
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = uint8(G)
	if p == 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))))
	if H&1 == 0 {
		goto g
	}
	l = H
z:
	if l&2 == 0 {
		goto A
	}
	Fn5157(m, E, 1905, E)
	a = m.M
	goto c
x:
	G = 0
	goto y
g:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto g
A:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))))
	aq = base.B2i32(j == l&255)
	if j == l&255 {
		goto C
	}
	I = j
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = uint8(I)
	if j == l&255 {
		goto c
	}
	if j&1 != 0 {
		l = j
		goto z
	}
	goto B
C:
	I = 0
	goto D
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, B, b, e, l, C, g, n, D, E, F, G, H, i, I int32
	var J, o, K, L, N, p, d, O, f, P, Q, q, r, s, c, t int32
	var R, S, u, v, w, h, x, y, z, A int32
	_, _ = G, K
	if l1 == 0 {
		return 19619644
	}
	j = 16855291
	k = 0
	B = m.G0
	b = B - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(l) <= uint32(b) {
		i = k
		goto b
	}
	if uint32(b) < uint32(l+-16384) {
		i = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(C) {
		goto h
	}
	g = e + 44
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	E = base.I32_div_s(D-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[22]))
	G = Fn4459(m, e, F, 16832682, b+16)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H + -1
i:
	i = base.B2i32(n == 0)
b:
	m.G0 = b + 112
	if i != 0 {
		return 0
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != 1 {
		w = 0
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	p = 0
	d = Fn2865(m, N, p, p)
	a = m.M
	if d != 0 {
		goto j
	}
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	J = base.I32_div_s(I-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	o = b + 32
	K = Fn9512(m, o, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto a
c:
	return w
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn1784(m, O)
	a = m.M
	if f == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	Q = Fn2355(m, d, P, f)
	a = m.M
	if Q == -1 {
		h = f
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s != 0 {
		goto k
	}
	c = 19619644
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+936)))
	S = Fn2355(m, d, R, c)
	a = m.M
	if S == -1 {
		h = c
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	w = d
	goto c
k:
	c = s
	goto l
}
func Fn3901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, d, f, aa, ab, ac, g, D, h, i, E, c, j, F, ad, G int32
	var ae, H, af, k, l, n, I, ag, J, ah, K, ai, o, p, q, L int32
	var aj, N, ak, O, al, r, s, am, an, ao, b, t, u, P, ap, Q int32
	var aq, R, ar, v, w, x, S, as, T, at, U, au, y, z, A, V int32
	var av, W, aw, X, ax, B, C, ay, az, aA, Y, e int32
	_, _, _ = ac, ao, aA
	Z = m.G0
	d = Z - 48
	m.G0 = d
	if l0 == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16820234
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn4454(m, ab, 16834182, d)
	a = m.M
	e = aa
a:
	m.G0 = d + 48
	return e
l:
	g = 1
	if f < g {
		e = g
		goto a
	}
	D = f
	h = l0 + 8
m:
	i = 16896318
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if F&64 == j {
		k = j
		goto b
	}
	ad = Fn9540(m, i)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad != G {
		k = j
		goto b
	}
	if F&32 == 0 {
		goto n
	}
	H = c + 20
o:
	af = Fn9530(m, H, i, G)
	a = m.M
	k = base.B2i32(af == 0)
b:
	if k != 0 {
		s = i
		goto c
	}
	l = 16885565
	n = 0
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I&64 == n {
		o = n
		goto d
	}
	ag = Fn9540(m, l)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ag != J {
		o = n
		goto d
	}
	if I&32 == 0 {
		goto p
	}
	K = c + 20
q:
	ai = Fn9530(m, K, l, J)
	a = m.M
	o = base.B2i32(ai == 0)
d:
	if o != 0 {
		s = l
		goto c
	}
	p = 16891682
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if L&64 == q {
		r = q
		goto e
	}
	aj = Fn9540(m, p)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aj != N {
		r = q
		goto e
	}
	if L&32 == 0 {
		goto r
	}
	O = c + 20
s:
	al = Fn9530(m, O, p, N)
	a = m.M
	r = base.B2i32(al == 0)
e:
	if r == 0 {
		goto t
	}
	s = p
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Fn4454(m, an, 16791590, d+32)
	a = m.M
	e = am
	goto a
u:
	e = g
	goto a
t:
	b = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if b == 0 {
		goto f
	}
	t = 16896318
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if P&64 == u {
		v = u
		goto g
	}
	ap = Fn9540(m, t)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ap != Q {
		v = u
		goto g
	}
	if P&32 == 0 {
		goto v
	}
	R = b + 20
w:
	ar = Fn9530(m, R, t, Q)
	a = m.M
	v = base.B2i32(ar == 0)
g:
	if v != 0 {
		C = t
		goto h
	}
	w = 16885565
	x = 0
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if S&64 == x {
		y = x
		goto i
	}
	as = Fn9540(m, w)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if as != T {
		y = x
		goto i
	}
	if S&32 == 0 {
		goto x
	}
	U = b + 20
y:
	au = Fn9530(m, U, w, T)
	a = m.M
	y = base.B2i32(au == 0)
i:
	if y != 0 {
		C = w
		goto h
	}
	z = 16891682
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if V&64 == A {
		B = A
		goto j
	}
	av = Fn9540(m, z)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if av != W {
		B = A
		goto j
	}
	if V&32 == 0 {
		goto z
	}
	X = b + 20
A:
	ax = Fn9530(m, X, z, W)
	a = m.M
	B = base.B2i32(ax == 0)
j:
	if B == 0 {
		goto f
	}
	C = z
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn4454(m, az, 16791590, d+16)
	a = m.M
	e = ay
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c+28)))
	H = ae
	goto o
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = ah
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = ak
	goto s
f:
	Y = D + -1
	if Y != 0 {
		D = Y
		h = h + 4
		goto m
	}
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = aq
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(b+28)))
	U = at
	goto y
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	X = aw
	goto A
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ao, l, v, w, ap, x, y, aq, ar, e, n, as, at, z, au int32
	var A, av, B, aw, C, i, D, E, ax, F, G, H, I, J, K, o int32
	var L, ay, az, N, c, aA, p, O, P, aB, Q, R, aC, aD, f, aE int32
	var aF, aG, aH, S, T, U, q, V, aI, aJ, r, W, aK, aL, X, aM int32
	var Y, Z, aN, aa, aO, aP, ab, aQ, d, j, ac, aR, ad, s, aS, t int32
	var aT, aU, h, ae, aV, af, ag, ah, aW, ai, aX, aY, aZ, a0, a1, aj int32
	var g, a2, a3, a4, a5, ak, al, am, k, an, b int32
	_ = a1
	u = 1
	if l2 != 0 {
		b = u
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ao + -3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		b = u
	}
a:
	return b
h:
	o = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(o) < uint32(L+-1) {
		b = o
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 22 {
		b = o
		goto a
	}
	N = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aA + -3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = 1
	}
b:
	j = d
c:
	if j == 0 {
		b = 0
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aR != 22 {
		b = 1
		goto a
	}
	ad = 4
	s = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(aS+ad)))
	if L != 1 {
		goto l
	}
	aT = Fn547(m, s, t)
	a = m.M
	g = aT
m:
	if g != 0 {
		goto n
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[116]))
	a4 = Fn4474(m, a3)
	a = m.M
	if a4 != 0 {
		k = a2
		goto d
	}
	Fn4479(m)
	a = m.M
o:
	k = 1
d:
	an = k
p:
	b = an
	goto a
i:
	l = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(l) < uint32(v+-3) {
		b = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap != 22 {
		b = l
		goto a
	}
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(w+x)))
	if v != x {
		goto q
	}
	aq = Fn571(m, y)
	a = m.M
	e = aq
r:
	if e != 0 {
		goto s
	}
	n = 0
	as = *(*int32)(unsafe.Add(a, _consts[116]))
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if z == n {
		A = n
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = au
t:
	av = Fn4470(m, A, as)
	a = m.M
	if av != 0 {
		b = n
		goto a
	}
	B = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aw + 88
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if i == B {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	return 1
q:
	ar = Fn572(m, y)
	a = m.M
	e = ar
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = Fn1701(m, ax, e)
	a = m.M
	if F < 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	if -1 < F {
		goto u
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		b = I
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		b = I
		goto a
	}
	Fn2323(m, e)
	a = m.M
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = e
	return 1
j:
	q = 1
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(q) < uint32(V+-1) {
		d = q
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 22 {
		d = q
		goto b
	}
	r = 0
	W = c + 4
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = Fn3924(m, aK, l1, r)
	a = m.M
	if aL == r {
		d = r
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if aM != 22 {
		d = 1
		goto b
	}
	Y = 4
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(aN+Y)))
	if V != 1 {
		goto v
	}
	aO = Fn547(m, Z, aa)
	a = m.M
	ab = aO
w:
	aQ = Fn3923(m, c, ab, l1)
	a = m.M
	d = aQ
	goto b
k:
	p = 1
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(p) < uint32(O+-3) {
		d = p
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if aB != 22 {
		d = p
		goto b
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	if O != Q {
		goto x
	}
	aC = Fn571(m, R)
	a = m.M
	f = aC
y:
	if f != 0 {
		goto z
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[116]))
	aG = Fn4474(m, aF)
	a = m.M
	if aG != 0 {
		d = aE
		goto b
	}
	Fn4479(m)
	a = m.M
	j = 1
	goto c
x:
	aD = Fn572(m, R)
	a = m.M
	f = aD
	goto y
z:
	aH = Fn5198(m, l1, f)
	a = m.M
	if -1 < aH {
		goto A
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		d = S
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		d = S
		goto b
	}
	Fn2323(m, f)
	a = m.M
	j = 0
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	j = 1
	goto c
v:
	aP = Fn545(m, Z, aa)
	a = m.M
	ab = aP
	goto w
l:
	aU = m.G0
	h = aU - 16
	m.G0 = h
	ae = Fn540(m, s, t, 4)
	a = m.M
	if ae != 19620436 {
		aj = ae
		goto B
	}
	aV = 0
	af = *(*int32)(unsafe.Add(a, _consts[117]))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, _consts[117])) = ag
	if ag != 0 {
		goto g
	}
	Fn2323(m, 19620436)
	a = m.M
g:
	ah = 4
	aW = *(*int32)(unsafe.Add(a, uint32(t+ah)))
	ai = 12
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ai)))
	aY = *(*int32)(unsafe.Add(a, uint32(s+ah)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aX
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn4454(m, a0, 17025835, h)
	a = m.M
	aj = aV
B:
	m.G0 = h + 16
	g = aj
	goto m
n:
	a5 = Fn5198(m, l1, g)
	a = m.M
	if -1 < a5 {
		goto C
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		k = ak
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		k = ak
		goto d
	}
	Fn2323(m, g)
	a = m.M
	an = 0
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = g
	goto o
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, n, o, G, H, p, c, q, r, s, d, t, e, f, I int32
	var g, j, J, u, K, v, L, k, w, h, x, N, y, i, z, A int32
	var B, O, P, Q, C, D, E, l int32
	_ = H
	F = m.G0
	b = F - 48
	m.G0 = b
	if l2 < 11 {
		goto c
	}
	n = Fn2579(m, l2<<2+4)
	a = m.M
	if n == 0 {
		goto d
	}
	o = n + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	c = o
e:
	q = 3
	r = l2 & q
	if uint32(l2+-1) < uint32(q) {
		w = 0
		goto f
	}
	s = 0
	d = s
	t = s
g:
	e = c + d
	f = l1 + d
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = I & g
	j = 4
	J = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = J & g
	u = 8
	K = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = K & g
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L & g
	k = t + j
	if l2&-4 != k {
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
	N = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = N & -2
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto h
	}
	i = c
a:
	z = l0 & -2
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(z+A)))
	O = *(*int32)(unsafe.Add(a, uint32(B+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B+A))))
	if P&32 != 0 {
		C = 0
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z+12)))
	C = Q
i:
	D = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, C, i, l2)
	a = m.M
	E = i + -4
	if E == b {
		l = D
		goto b
	}
	Fn2582(m, E)
	a = m.M
	l = D
b:
	m.G0 = b + 48
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	p = b | 4
	if l2 < 1 {
		i = p
		goto a
	}
	c = p
	goto e
d:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn1228(m, G)
	a = m.M
	l = 0
	goto b
}
func Fn4024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, n, o, G, H, p, c, q, r, s, d, t, e, f, I int32
	var g, j, J, u, K, v, L, k, w, h, x, N, y, i, z, A int32
	var B, O, P, Q, C, D, E, l int32
	_ = H
	F = m.G0
	b = F - 48
	m.G0 = b
	if l2 < 11 {
		goto c
	}
	n = Fn2579(m, l2<<2+4)
	a = m.M
	if n == 0 {
		goto d
	}
	o = n + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	c = o
e:
	q = 3
	r = l2 & q
	if uint32(l2+-1) < uint32(q) {
		w = 0
		goto f
	}
	s = 0
	d = s
	t = s
g:
	e = c + d
	f = l1 + d
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = I & g
	j = 4
	J = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = J & g
	u = 8
	K = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = K & g
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L & g
	k = t + j
	if l2&-4 != k {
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
	N = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = N & -2
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto h
	}
	i = c
a:
	z = l0 & -2
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(z+A)))
	O = *(*int32)(unsafe.Add(a, uint32(B+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B+A))))
	if P&32 != 0 {
		C = 0
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z+12)))
	C = Q
i:
	D = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, i, l2, 0)
	a = m.M
	E = i + -4
	if E == b {
		l = D
		goto b
	}
	Fn2582(m, E)
	a = m.M
	l = D
b:
	m.G0 = b + 48
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	p = b | 4
	if l2 < 1 {
		i = p
		goto a
	}
	c = p
	goto e
d:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn1228(m, G)
	a = m.M
	l = 0
	goto b
}
func Fn4044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, d, q, Y, r, s, Z, n, t, h, u, v, f, w, x int32
	var y, z, A, aa, ab, ac, ad, B, C, ae, af, ag, D, E, c, ah int32
	var i, ai, j, F, G, H, aj, ak, o, I, k, J, K, g, L, N int32
	var O, P, Q, al, am, an, ao, R, e, ap, p, S, l, T, U, V int32
	var W int32
	_, _ = ab, am
	X = m.G0
	b = X - 32
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	d = Fn2339(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16855972
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	q = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	r = 16
	s = b + r
	Z = m.G0
	n = Z - r
	m.G0 = n
	t = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	if h == q {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	f = Fn3324(m, 17030224, s)
	a = m.M
	if f == 0 {
		goto d
	}
	Fn4458(m, l0, Y, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	m.G0 = n + 16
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
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	if A == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[120]))
	ab = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, aa)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if C != 0 {
		goto k
	}
	ae = Fn4470(m, 0, B)
	a = m.M
	D = ae
l:
	if D == 0 {
		goto a
	}
	E = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ah = m.G0
	i = ah - 16
	m.G0 = i
	ai = Fn2340(m, l2, 19715004, i+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	m.G0 = i + 16
	if ai != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	H = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = m.G0
	o = ak - 16
	m.G0 = o
	I = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	if k == H {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	g = Fn3324(m, 16952871, b)
	a = m.M
	if g == 0 {
		goto g
	}
	Fn4458(m, l0, aj, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	m.G0 = o + 16
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[119]))
	if Q == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, _consts[120]))
	am = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, al)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+24)))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ag = Fn4470(m, af, B)
	a = m.M
	D = ag
	goto l
m:
	if c == 0 {
		goto b
	}
	R = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	if e != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c
h:
	goto a
b:
	goto h
o:
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap == 0 {
		goto p
	}
	p = l0 + 88
	S = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	Fn1187(m, e, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if l == S {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = c
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
	goto b
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var as, b, I, at, au, av, aw, ax, ay, o, J, az, K, d, L, p int32
	var q, aA, aB, N, aC, O, P, h, r, aD, s, Q, aE, R, e, S int32
	var t, u, aF, aG, T, aH, U, V, i, v, aI, w, W, X, x, Y int32
	var aJ, f, Z, y, z, aK, aL, aa, aM, ab, ac, j, A, aN, B, C int32
	var aO, ad, g, ae, D, E, aP, aQ, af, aR, ag, ah, k, F, aS, aT int32
	var aU, l, ai, c, G, aV, aj, ak, aW, H, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, al, am, an, n int32
	var ao, a5, a6, a7, a8, ap, a9, ba, bb, bc, aq, bd, be, bf, bg, ar int64
	var bh, bi, bj, bk int64
	as = m.G0
	b = as - 80
	m.G0 = b
	I = -1
	at = Fn4237(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	if at == I {
		n = I
		goto c
	}
	au = Fn4233(m, l0)
	a = m.M
	if au < 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+52))))
	if ax&3 == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	ao = -1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	J = b + 48
	az = m.G0
	K = 16
	d = az - K
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	L = o + 8
	a6 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	p = -1
	q = o + K
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = Fn4148(m, d, aA+1)
	a = m.M
	if aB == p {
		r = p
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = aC
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P == 0 {
		r = p
		goto e
	}
	h = N + O*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 32
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	a7 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = a8
	r = 0
e:
	m.G0 = d + 16
	if r < 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	s = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	ap = -1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	Q = b + 32
	aE = m.G0
	R = 16
	e = aE - R
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	S = s + 8
	ba = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ba
	t = -1
	u = s + R
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = Fn4148(m, e, aF+1)
	a = m.M
	if aG == t {
		v = t
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aH
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V == 0 {
		v = t
		goto f
	}
	i = T + U*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 29
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = bc
	v = 0
f:
	m.G0 = e + 16
	if v < 0 {
		goto a
	}
j:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	if l2 != 0 {
		goto k
	}
	W = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	X = 0
	x = 16
	Y = b + x
	aJ = m.G0
	f = aJ - x
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	Z = w + 8
	be = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f))) = be
	y = -1
	z = w + x
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = Fn4148(m, f, aK+1)
	a = m.M
	if aL == y {
		A = y
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = aM
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	if ac == 0 {
		A = y
		goto g
	}
	j = aa + ab*44
	*(*int32)(unsafe.Add(a, uint32(j))) = 128
	*(*int32)(unsafe.Add(a, uint32(j+4))) = X
	bf = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = bg
	A = 0
g:
	m.G0 = f + 16
	if A < 0 {
		goto a
	}
	if l2 != 0 {
		n = X
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aO = m.G0
	ad = 16
	g = aO - ad
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	ae = B + 8
	bi = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bi
	D = -1
	E = B + ad
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = Fn4148(m, g, aP+1)
	a = m.M
	if aQ == D {
		F = D
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aR
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	if ah == 0 {
		F = D
		goto h
	}
	k = af + ag*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 256
	*(*int32)(unsafe.Add(a, uint32(k+4))) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = bk
	F = 0
h:
	m.G0 = g + 16
	if -1 < F {
		n = C
		goto c
	}
a:
	aS = Fn4477(m)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aT != 1 {
		c = 0
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	c = l
i:
	G = l0 + 48
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn4239(m, aV)
	a = m.M
	aj = l0 + 52
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	aW = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	H = aW + -1
	if H < 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+H<<2)))
	aZ = Fn928(m, aY, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a1 = Fn515(m, a0, H)
	a = m.M
	if -1 < a1 {
		goto n
	}
	Fn4471(m, 16867495, 0)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	a4 = Fn5008(m, a3, c)
	a = m.M
	if -1 < a4 {
		goto d
	}
	Fn4471(m, 16912141, 0)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	Fn4456(m, aS)
	a = m.M
	n = -1
c:
	m.G0 = b + 80
	return n
k:
	W = l4
	goto l
m:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if c == al {
		goto b
	}
	goto d
	goto d
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[121])))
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
	aQ = Fn4148(m, h, aP+1)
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
	aK = Fn4148(m, f, aJ+ad)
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
	aF = Fn4148(m, e, aE+1)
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
	aA = Fn4148(m, d, az+Q)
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
	av = Fn4148(m, c, au+1)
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
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, aK, d, K, aL, v, aM, aN, aO, aP, L, N, O, P, aQ int32
	var aR, aS, c, aT, w, aU, e, x, aV, aW, aX, Q, R, p, k, aY int32
	var S, T, aZ, U, a0, V, W, a1, X, Y, Z, a2, a3, f, a4, y int32
	var a5, g, z, a6, a7, a8, aa, ab, q, l, a9, ac, ad, ba, ae, bb int32
	var af, ag, bc, ah, ai, aj, bd, be, h, ak, bf, r, al, bg, bh, A int32
	var am, bi, an, bj, ao, ap, o, B, s, aq, bk, n, ar, as, at, au int32
	var C, D, E, t, bl, bm, bn, F, av, bo, aw, G, ax, ay, az, H int32
	var aA, I, bp, i, aB, bq, aC, u, aD, aE, br, bs, bt, bu, bv, bw int32
	var bx, aF, by, bz, bA, bB, aG, J, aH, j int32
	var bC, bD, aI int64
	_, _, _, _, _, _, _, _ = aS, a1, a2, bc, bd, bp, bw, bB
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	aK = m.G0
	d = aK - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aL = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aL != 1 {
		L = K
		goto n
	}
	v = 5
	aM = Fn3447(m, l2, 16941146)
	a = m.M
	if aM != 0 {
		c = v
		goto d
	}
	aN = Fn3447(m, l2, 16940798)
	a = m.M
	if aN != 0 {
		c = v
		goto d
	}
	aO = Fn3447(m, l2, 16941230)
	a = m.M
	if aO != 0 {
		c = v
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = aP
n:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = Fn5557(m, N, l2)
	a = m.M
	if O != 0 {
		c = O
		goto d
	}
	bC = *(*int64)(unsafe.Add(a, uint32(N+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aQ = *(*int32)(unsafe.Add(a, uint32(P+720)))
	bD = *(*int64)(unsafe.Add(a, uint32(P+732)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_rotl(bD, int64(32))
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = Fn4454(m, aR, 16961773, d)
	a = m.M
	c = -1
d:
	m.G0 = d + 32
	switch c + 1 {
	case 0:
		j = c
		goto a
	default:
	case 6:
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(a4+744)))
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z == 19614240 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if a6&536870912 != 0 {
		goto e
	}
	a7 = Fn2866(m, z, 19614240)
	a = m.M
	if a7 != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	h = 0
b:
	m.G0 = g + 16
	if h == 0 {
		goto h
	}
	ak = h
p:
	bf = m.G0
	r = bf - 16
	m.G0 = r
	al = Fn1789(m, ak, r+12)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bg == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bh, 16876685)
	a = m.M
q:
	m.G0 = r + 16
	if al != -1 {
		j = al
		goto a
	}
h:
	A = -1
	am = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if an == am {
		ao = am
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = bj
r:
	if ao != 0 {
		j = A
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	if ap != 0 {
		B = ap
		goto s
	}
	o = Fn2579(m, 16)
	a = m.M
	if o == 0 {
		goto t
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(o))) = aI
	*(*int32)(unsafe.Add(a, uint32(l1+104))) = o
	B = o
s:
	s = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if s == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq < 1073741824 {
		H = s
		aA = aq
		goto i
	}
	I = s
j:
	i = I
k:
	if i != 0 {
		goto v
	}
	aB = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bq + 88
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if u == aB {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	br = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+720)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bu
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = Fn4454(m, bv, 16962221, b)
	a = m.M
	j = A
a:
	m.G0 = b + 64
	return j
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(aT+740)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 19614240 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aV&536870912 != 0 {
		goto g
	}
	aW = Fn2866(m, x, 19614240)
	a = m.M
	if aW != 0 {
		goto g
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	f = 0
c:
	m.G0 = e + 16
	if f != 0 {
		ak = f
		goto p
	}
	goto h
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aX != 19646544 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if Q != -1 {
		Z = Q
		goto l
	}
w:
	R = Fn2347(m, l2)
	a = m.M
	if R != -1 {
		Z = R
		goto l
	}
	p = 0
	k = Fn4477(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == S {
		goto x
	}
	Fn4456(m, k)
	a = m.M
	f = p
	goto c
l:
	a2 = Fn1934(m, w, l2, Z, e+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = a3
	goto c
x:
	T = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if T != 19614240 {
		goto y
	}
	V = 17017318
	W = S
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	a1 = Fn4454(m, W, V, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		f = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		f = p
		goto c
	}
	Fn2323(m, k)
	a = m.M
	f = p
	goto c
y:
	aZ = Fn2866(m, T, 19614240)
	a = m.M
	if aZ != 0 {
		goto A
	}
	U = 17017359
B:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	V = U
	W = a0
	goto z
A:
	U = 17017318
	goto B
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a8 != 19646544 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if aa != -1 {
		aj = aa
		goto m
	}
C:
	ab = Fn2347(m, l2)
	a = m.M
	if ab != -1 {
		aj = ab
		goto m
	}
	q = 0
	l = Fn4477(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if a9 == ac {
		goto D
	}
	Fn4456(m, l)
	a = m.M
	h = q
	goto b
m:
	bd = Fn1934(m, y, l2, aj, g+12)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = be
	goto b
D:
	ad = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ad != 19614240 {
		goto E
	}
	af = 17017318
	ag = ac
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	bc = Fn4454(m, ag, af, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		h = q
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		h = q
		goto b
	}
	Fn2323(m, l)
	a = m.M
	h = q
	goto b
E:
	ba = Fn2866(m, ad, 19614240)
	a = m.M
	if ba != 0 {
		goto G
	}
	ae = 17017359
H:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	af = ae
	ag = bb
	goto F
G:
	ae = 17017318
	goto H
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	aF = 48
	by = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+720)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = Fn4454(m, bA, 16962221, b+32)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		j = A
		goto a
	}
	J = -1
	aH = aG + J
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		j = J
		goto a
	}
	Fn2323(m, i)
	a = m.M
	j = J
	goto a
t:
	bp = Fn4493(m)
	a = m.M
	i = 0
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(H))) = aA + 1
	I = H
	goto j
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	n = Fn2792(m, bk)
	a = m.M
	if n == 0 {
		i = 0
		goto k
	}
	ar = l1 + 48
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as < 1 {
		goto I
	}
	at = 16
	au = 0
	C = at
	D = au
	E = as
	t = au
J:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(bl+D+16))))
	if -1 < bm {
		G = E
		ax = t
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	F = *(*int32)(unsafe.Add(a, uint32(bn+C)))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		aw = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	aw = bo
L:
	*(*int32)(unsafe.Add(a, uint32(n+at+t<<2))) = F
	G = aw
	ax = t + 1
K:
	ay = D + 1
	if ay < G {
		C = C + 4
		D = ay
		E = G
		t = ax
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = n
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		I = n
		goto j
	}
	H = n
	aA = az
	goto i
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ax, f, b, ay, az, aA, g, h, aB, aC, A, d, B, C, D, E int32
	var F, s, G, aD, H, aE, t, I, J, i, j, aF, aG, K, e, L int32
	var N, O, P, u, Q, aH, R, aI, v, S, T, aJ, U, V, W, k int32
	var aK, aL, w, X, aM, aN, x, l, aO, c, Y, aP, aQ, Z, aR, aS int32
	var n, aa, y, ab, ac, ad, aT, aU, z, ae, af, aV, aW, ag, ah, ai int32
	var aj, aX, ak, aY, al, aZ, am, o, an, ao, p, ap, aq, q, ar, as int32
	var r, at, au, av int32
	var a0, aw int64
	_ = az
	ax = m.G0
	f = ax - 16
	m.G0 = f
	b = Fn2580(m, 1, 68)
	a = m.M
	if b != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn1228(m, ay)
	a = m.M
k:
	av = 0
l:
	m.G0 = f + 16
	return av
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 64424509440
	aA = 0
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if h == aA {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = aC + -1
	Fn2386(m, h)
	a = m.M
	d = h
n:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	G = d + -4
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | aD&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = B
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = B
	H = C + 3824
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	t = d
o:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = t
	if t == 0 {
		goto a
	}
	I = 0
	J = 0
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	if j == J {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = aG + -1
	Fn2386(m, j)
	a = m.M
	e = j
q:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	Q = e + -4
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aH&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = I
	*(*int32)(unsafe.Add(a, uint32(e+8))) = I
	R = L + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	v = e
r:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = v
	if v == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	T = b + 8
	aJ = Fn4559(m, l0, l1, T)
	a = m.M
	if aJ == 0 {
		goto a
	}
	if l5 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < U {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = U + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l5
	V = 8
	W = b + V
	if l2 != 0 {
		goto t
	}
	k = f + V
u:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	w = aK | aL
	*(*int32)(unsafe.Add(a, uint32(W))) = w
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = a0
	if l3 != -1 {
		x = l3
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if X != 0 {
		goto v
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = Fn4588(m, 19611248)
	a = m.M
	if A != 0 {
		d = A
		goto n
	}
	Fn1928(m, 19614452)
	a = m.M
	t = 0
	goto o
a:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am == 0 {
		goto w
	}
	Fn5525(m, am)
	a = m.M
w:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if p == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if q == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if r == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	Fn2582(m, b)
	a = m.M
	goto k
x:
	v = J
	goto r
p:
	K = Fn4588(m, 19608672)
	a = m.M
	if K == 0 {
		goto x
	}
	e = K
	goto q
t:
	k = l2
	goto u
i:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+56))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = x
	aO = m.G0
	c = aO - 48
	m.G0 = c
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	Y = c + 28
	aP = Fn4146(m, Y, 3, 20)
	a = m.M
	if l <= aP {
		goto y
	}
	ah = -1
z:
	m.G0 = c + 48
	if ah == 0 {
		goto a
	}
	ai = Fn5524(m, l0, l1, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ai
	if ai != 0 {
		av = b
		goto l
	}
	aj = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ak == aj {
		al = aj
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = aY
A:
	if al != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aZ, 16903467)
	a = m.M
	goto a
B:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[122])))
	x = aN
	goto i
v:
	aM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	goto B
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aQ + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
b:
	ag = 1
F:
	Fn4147(m, Y)
	a = m.M
	ah = ag
	goto z
c:
	ag = 0
	goto F
E:
	af = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	aW = Fn3915(m, aV, l4, c+af)
	a = m.M
	if aW != 0 {
		goto b
	}
	goto c
D:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa < 1 {
		goto b
	}
	y = n + 8
	ab = aa
	ac = 0
G:
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad == 0 {
		z = ab
		goto H
	}
	aT = Fn3914(m, ad, l4, c+4)
	a = m.M
	if aT == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aU
H:
	ae = ac + 1
	if ae < z {
		y = y + 4
		ab = z
		ac = ae
		goto G
	}
	goto b
C:
	Z = 4
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	aS = Fn3913(m, aR, l4, c+Z)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, e, f, d, g, h, I, J, i, j, b, k, K int32
	var l, n, o, p, q, r, s, t, u, v, w, L, N, O, P, Q int32
	var R, c, S, x, y, z, A, B, T, C, U int32
	var D int64
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&16 == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, H, 16835437)
		a = m.M
		return G
	}
	e = 19655544
	f = 0
	d = *(*int32)(unsafe.Add(a, _consts[123]))
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	if d&4 == f {
		j = g
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[125]))
	I = *(*int32)(unsafe.Add(a, uint32(h+16)))
	J = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = I + J
	j = g + i<<2 + (i+3)&-4 + 4
e:
	b = Fn4589(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = k + 1
f:
	Fn2386(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if K&4 == 0 {
		goto c
	}
	Fn2054(m, b, e)
	a = m.M
c:
	if b == 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	if l1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = D
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	*(*int64)(unsafe.Add(a, uint32(b+32))) = D
	o = Fn2347(m, l0)
	a = m.M
	if o != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 1073741824 {
		goto i
	}
	return 0
h:
	r = base.I32_rotl(b, int32(28))
	s = -2
	if uint32(r) < uint32(s) {
		goto j
	}
	t = s
k:
	u = t ^ o
	v = -2
	if uint32(u) < uint32(v) {
		goto l
	}
	w = v
m:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = w
	L = Fn4585(m, l0)
	a = m.M
	if L == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 19637168 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if O != 0 {
		goto b
	}
n:
	if l1 == 0 {
		goto a
	}
	P = Fn4585(m, l1)
	a = m.M
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 19637168 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+-8)))
	if R == 0 {
		goto a
	}
b:
	c = b + -8
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto o
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
j:
	t = r
	goto k
l:
	w = u
	goto m
a:
	return b
o:
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	B = b + -4
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | T&3
	C = x + 3824
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	goto a
}
func Fn4301(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ac == 19655544 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ad, 16926775)
	a = m.M
	d = -1
a:
	m.G0 = c + 48
	return d
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 19655884 {
		af = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, af, 16926814)
		a = m.M
		d = -1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ag != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
		ah = *(*int32)(unsafe.Add(a, _consts[112]))
		ai = Fn4454(m, ah, 16911892, c+32)
		a = m.M
		d = -1
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if l0 != aj {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		al = Fn4454(m, ak, 16848315, c+16)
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
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	if i == p {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = an + -1
	Fn2386(m, i)
	a = m.M
	b = i
m:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+8))) = aa
	C = Fn4679(m)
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
	Fn2323(m, b)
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
	as = Fn4454(m, ar, 16784015, c)
	a = m.M
	d = -1
	goto a
c:
	k = j
	goto o
l:
	B = Fn4588(m, 19655200)
	a = m.M
	if B == 0 {
		j = p
		goto c
	}
	b = B
	goto m
n:
	G = *(*int32)(unsafe.Add(a, _consts[15]))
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
	t = Fn4287(m)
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
	w = Fn4287(m)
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
	e = Fn4673(m, P, l0)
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
	Fn2323(m, e)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn4462(m, au, l0)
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
	Fn2323(m, l)
	a = m.M
	g = f
	goto b
h:
	x = W + 12
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	X = Fn4670(m, aw, l0, s)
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
	Fn2323(m, o)
	a = m.M
d:
	y = 0
	goto i
}
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		B = Fn5057(m, k, -1, 1)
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
	if n == 19619644 {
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
	Fn5157(m, c, 1905, c)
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
	Fn2323(m, g)
	a = m.M
g:
	Fn2578(m, b)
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
	Fn5245(m, 16871547, 16930547)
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
func Fn4371(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, X, Y, b, h, f, w, x, y, z, n, g, A, Z, B int32
	var C, o, aa, i, j, ab, ac, D, d, E, F, G, H, I, p, J int32
	var ad, K, ae, q, L, N, r, O, c, af, P, Q, R, S, s, t int32
	var T, U, V, W, k, l, e int32
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(v+4)))
	b = Fn5098(m, X, Y)
	a = m.M
	if b != 0 {
		goto c
	}
	h = Fn4461(m, u)
	a = m.M
	f = Fn3310(m, 16929044)
	a = m.M
	if f == 0 {
		goto d
	}
	Fn4368(m, u, h, 0, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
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
	if b == 0 {
		return 0
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn4086(m, n)
	a = m.M
	if g != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if A == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if Z == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B <= 1073741823 {
		goto j
	}
	return 0
a:
	return e
b:
	Fn2323(m, k)
	a = m.M
	e = l
	goto a
e:
	af = Fn4087(m, n, c, 0)
	a = m.M
	if -1 < af {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto l
	}
	return 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	c = g
	goto e
f:
	aa = 0
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == aa {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = ac + -1
	Fn2386(m, j)
	a = m.M
	d = j
n:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	J = d + -4
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ad&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = E
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = E
	K = F + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	q = d
o:
	if q != 0 {
		c = q
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto p
	}
	return 0
j:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	o = 0
	if C == o {
		k = b
		l = o
		goto b
	}
	e = o
	goto a
m:
	D = Fn4588(m, 19611248)
	a = m.M
	if D != 0 {
		d = D
		goto n
	}
	Fn1928(m, 19614452)
	a = m.M
	q = 0
	goto o
p:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	r = 0
	if N == r {
		k = b
		l = r
		goto b
	}
	e = r
	goto a
k:
	t = Fn1565(m, b, c, 0)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		e = t
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		e = t
		goto a
	}
	k = c
	l = t
	goto b
l:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	s = 0
	if S == s {
		k = c
		l = s
		goto b
	}
	e = s
	goto a
}
func Fn4437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, p, q, r, z, A, s int32
	var B, C, t, D, g, u, v, e, w, f, x, y int32
	h = l0 + 28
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	k = l0 + 32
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
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	o = l0 + 24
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		r = l0 + 20
		z = *(*int32)(unsafe.Add(a, uint32(r)))
		if z == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(r))) = 0
			A = Fn5336(m)
			a = m.M
			Fn2930(m, l1, 19656540, 1, base.B2i32(l1 == A))
			a = m.M
		}
		s = l0 + 16
		B = *(*int32)(unsafe.Add(a, uint32(s)))
		if B == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(s))) = 0
			C = Fn5336(m)
			a = m.M
			Fn2930(m, l1, 19656328, 1, base.B2i32(l1 == C))
			a = m.M
		}
	}
	t = l0 + 4
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if D == 0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(t))) = g
		u = l0 + 12
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = g
		if v == g {
		} else {
			e = v
			for {
				w = *(*int32)(unsafe.Add(a, uint32(e+4)))
				f = *(*int32)(unsafe.Add(a, uint32(e+12)))
				if f == 0 {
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
				Fn2578(m, e)
				a = m.M
				if w != 0 {
					e = w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn4507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, K, l, L, r, b, N, e, s, O, P, d, Q, g, t, R int32
	var S, T, U, h, n, u, v, f, w, x, V, W, y, i, z, A int32
	var o, B, c, X, p, C, D, j, E, F, k, G, H, I, J int32
	_ = U
	q = 0
	K = m.G0
	l = K - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	r = L + 88
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if b == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	N = m.G0
	e = N - 48
	m.G0 = e
	s = e + 12
	Fn3245(m, s)
	a = m.M
	O = Fn3325(m, s, l0, l1)
	a = m.M
	if -1 < O {
		goto f
	}
	Fn3249(m, e+12)
	a = m.M
	d = 0
g:
	m.G0 = e + 48
	if d == 0 {
		goto d
	}
	Q = m.G0
	g = Q - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if R&64 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4454(m, T, 17026190, g)
	a = m.M
	f = -1
b:
	m.G0 = g + 16
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	if f < 0 {
		goto d
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W + 88
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	if i == V {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
a:
	m.G0 = l + 16
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	B = o + 88
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	goto a
f:
	P = Fn3264(m, e+12)
	a = m.M
	d = P
	goto g
h:
	h = Fn1242(m, b, d)
	a = m.M
	if h == 0 {
		f = -1
		goto b
	}
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		f = n
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		f = n
		goto b
	}
	Fn2323(m, h)
	a = m.M
	f = n
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == 0 {
		goto j
	}
	p = o + 88
	C = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	D = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b
	if j == C {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto a
	}
	Fn2323(m, k)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(o+88))) = b
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
}
func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, e, u, q, Y, v, w, Z, g, aa, j, x, y, ab, ac int32
	var ad, ae, o, z, af, k, ag, ah, A, c, ai, aj, ak, B, C, D int32
	var al, am, b, E, F, G, an, h, ao, r, ap, aq, s, H, I, J int32
	var K, ar, as, at, au, t, L, N, O, P, l, f, Q, av, aw, R int32
	var ax, S, ay, T, az, U, p, V, W, i int32
	var X int64
	_ = ac
	n = 0
	if l1+-1 < n {
		i = n
		goto c
	}
	d = l0 + l1<<5
	e = d + -32
	u = l1
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 25 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[130])))
	if Y&2 != 0 {
		goto i
	}
	switch q + -80 {
	case 0, 13:
		goto i
	default:
		i = n
	}
c:
	return i
i:
	w = -1
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aa = m.G0
	j = aa - 16
	m.G0 = j
	switch Z + -80 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 13:
		goto p
	}
q:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ah, 16791540)
	a = m.M
	c = ag
b:
	m.G0 = j + 16
	if c == 0 {
		i = w
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ai + -38 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto t
	case 13:
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aj != 19571784 {
		goto v
	}
	b = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if b == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 25
	G = 16
	X = -1
	*(*int64)(unsafe.Add(a, uint32(e+G))) = X
	*(*int64)(unsafe.Add(a, uint32(e+8))) = X
	an = m.G0
	h = an - G
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ao != 19610276 {
		goto e
	}
	r = Fn1789(m, b, h+8)
	a = m.M
	if r == -1 {
		goto x
	}
	if 255 < uint32(r) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 93
	*(*int32)(unsafe.Add(a, uint32(d+4))) = r
k:
	f = 0
a:
	m.G0 = h + 16
	return f
m:
	v = u + -1
	if v != 0 {
		e = e + -32
		u = v
		goto l
	}
	i = n
	goto c
y:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	c = k
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	k = *(*int32)(unsafe.Add(a, uint32(af+g<<2)))
	if k != 0 {
		goto y
	}
	goto q
n:
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	o = *(*int32)(unsafe.Add(a, uint32(ae+g<<2)+uint32(_consts[131])))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	c = o
	goto b
p:
	ad = Fn1784(m, g)
	a = m.M
	c = ad
	goto b
o:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if g < x {
		goto A
	}
	if g < y {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn4454(m, ab, 17013586, j)
	a = m.M
	c = x
	goto b
r:
	am = Fn571(m, c)
	a = m.M
	b = am
	goto d
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = Fn572(m, c)
	a = m.M
	b = al
	goto d
s:
	B = 0
	C = Fn2345(m, c)
	a = m.M
	if C < B {
		b = B
		goto d
	}
	if C == 0 {
		goto B
	}
	D = 19571624
C:
	b = D
	goto d
v:
	ak = Fn573(m, c)
	a = m.M
	b = ak
	goto d
B:
	D = 19571608
	goto C
w:
	Q = 0
	av = *(*int32)(unsafe.Add(a, _consts[116]))
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if R == Q {
		S = Q
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = ax
D:
	ay = Fn4470(m, S, av)
	a = m.M
	if ay != 0 {
		i = w
		goto c
	}
	T = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	U = az + 88
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if p == T {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	i = 0
	goto c
e:
	if b != 19619644 {
		goto E
	}
	l = 7
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l
	goto k
x:
	aq = Fn4469(m)
	a = m.M
	if aq == 0 {
		goto e
	}
	s = -1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		f = s
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		f = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = s
	goto a
E:
	if b == 19571608 {
		l = 9
		goto f
	}
	if b == 19571624 {
		l = 10
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J != 19646544 {
		goto F
	}
	K = 8
	ar = *(*int32)(unsafe.Add(a, uint32(b+K)))
	if ar == 0 {
		l = K
		goto f
	}
h:
	O = -1
	P = Fn4534(m, b, l2, l3, l4)
	a = m.M
	if P == O {
		f = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	*(*int32)(unsafe.Add(a, uint32(d+4))) = P
	goto k
F:
	if J != 19610276 {
		goto h
	}
	as = Fn1789(m, b, h+12)
	a = m.M
	if as != -1 {
		goto h
	}
	at = Fn4469(m)
	a = m.M
	if at != 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if au != 0 {
		goto h
	}
	l = 11
	goto f
G:
	t = -1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		f = t
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		f = t
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = t
	goto a
}
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, h, i, V, W, z, f, A, B, C, D, o, E, X, F int32
	var Y, b, p, G, j, c, Z, aa, ab, ac, ad, H, ae, I, q, af int32
	var ag, r, J, s, K, k, d, ah, ai, aj, ak, al, L, am, N, t int32
	var an, ao, u, O, v, P, l, e, ap, aq, ar, as, at, Q, au, R int32
	var w, av, aw, x, S, T, U, n int32
	g = 0
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	if i == y {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = W + -1
	Fn2386(m, i)
	a = m.M
	f = i
m:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	o = f + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	E = f + -4
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | X&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	F = A + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	b = f
n:
	if b == 0 {
		n = g
		goto a
	}
	p = l0 + 3740
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if p == G {
		goto o
	}
	j = G
p:
	c = j + 8
	if c == l1 {
		goto b
	}
	if c == b {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+92)))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, 1780, l1)
	a = m.M
	if ab == 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if ad&33554432 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae <= q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = q + 1
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(af+q<<2))) = c
	r = 0
g:
	if r < 0 {
		goto c
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != J {
		j = J
		goto p
	}
o:
	s = l0 + 3756
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if s == K {
		goto s
	}
	k = K
t:
	d = k + 8
	if d == l1 {
		goto d
	}
	if d == b {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+92)))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, 1780, l1)
	a = m.M
	if aj == 0 {
		goto d
	}
	if d == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if al&33554432 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	am = *(*int32)(unsafe.Add(a, uint32(b+16)))
	N = b + 8
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if am <= t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = t + 1
	an = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(an+t<<2))) = d
	u = 0
i:
	if u < 0 {
		goto c
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != O {
		k = O
		goto t
	}
s:
	v = l0 + 3772
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if v == P {
		goto w
	}
	l = P
x:
	e = l + 8
	if e == l1 {
		goto e
	}
	if e == b {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+92)))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, e, 1780, l1)
	a = m.M
	if ar == 0 {
		goto e
	}
	if e == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if at&33554432 == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
y:
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if au <= w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = w + 1
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(av+w<<2))) = e
	x = 0
k:
	if x < 0 {
		goto c
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != S {
		l = S
		goto x
	}
w:
	n = b
a:
	return n
A:
	b = y
	goto n
l:
	z = Fn4588(m, 19608672)
	a = m.M
	if z == 0 {
		goto A
	}
	f = z
	goto m
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		n = g
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		n = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	r = -1
	goto g
r:
	ag = Fn1700(m, b, c)
	a = m.M
	r = ag
	goto g
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	u = -1
	goto i
v:
	ao = Fn1700(m, b, d)
	a = m.M
	u = ao
	goto i
j:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto k
z:
	aw = Fn1700(m, b, e)
	a = m.M
	x = aw
	goto k
}
func Fn4568(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, B, l, n, C, o, D, p, q, E, c, h, i int32
	var F, r, s, G, t, H, u, v, I, d, j, k, J, w, x, K int32
	var y, L, z, A, N int32
	e = l0 + 3788
	b = l0 + 3740
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == b {
	} else {
		g = l0 + 3792
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		l = -4
		n = B & l
		*(*int32)(unsafe.Add(a, uint32(n))) = f
		C = *(*int32)(unsafe.Add(a, uint32(l0+3744)))
		o = f + 4
		D = *(*int32)(unsafe.Add(a, uint32(o)))
		p = 3
		*(*int32)(unsafe.Add(a, uint32(o))) = D&p | n
		q = C & l
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = E&p | q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3752))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+3744))) = b
	c = l0 + 3756
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == c {
	} else {
		i = l0 + 3792
		F = *(*int32)(unsafe.Add(a, uint32(i)))
		r = -4
		s = F & r
		*(*int32)(unsafe.Add(a, uint32(s))) = h
		G = *(*int32)(unsafe.Add(a, uint32(l0+3760)))
		t = h + 4
		H = *(*int32)(unsafe.Add(a, uint32(t)))
		u = 3
		*(*int32)(unsafe.Add(a, uint32(t))) = H&u | s
		v = G & r
		*(*int32)(unsafe.Add(a, uint32(v))) = e
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = I&u | v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3768))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+3760))) = c
	d = l0 + 3772
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == d {
	} else {
		k = l0 + 3792
		J = *(*int32)(unsafe.Add(a, uint32(k)))
		w = -4
		x = J & w
		*(*int32)(unsafe.Add(a, uint32(x))) = j
		K = *(*int32)(unsafe.Add(a, uint32(l0+3776)))
		y = j + 4
		L = *(*int32)(unsafe.Add(a, uint32(y)))
		z = 3
		*(*int32)(unsafe.Add(a, uint32(y))) = L&z | x
		A = K & w
		*(*int32)(unsafe.Add(a, uint32(A))) = e
		N = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = N&z | A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3784))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+3776))) = d
	return
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, aZ, c, a0, Y, a1, Z, a2, q, a3, a4, a5, f, a6, r, a7 int32
	var s, a8, t, a9, J, g, aa, ab, ac, ad, K, ae, af, ag, L, ah int32
	var ai, ba, l, aj, b, ak, e, bb, u, bc, bd, be, bf, v, bg, w int32
	var bh, al, x, bi, N, h, am, an, ao, ap, O, aq, ar, as, P, at int32
	var au, bj, n, av, Q, d, aw, ax, y, ay, bk, z, bl, bm, bn, bo int32
	var A, bp, B, bq, az, C, br, R, i, aA, aB, aC, aD, S, aE, aF int32
	var aG, T, aH, aI, bs, o, aJ, aK, aL, bt, D, bu, bv, bw, bx, E int32
	var by, F, bz, aM, G, bA, U, j, aN, aO, aP, aQ, V, aR, aS, aT int32
	var W, aU, aV, bB, p, aW, k, H, bC, I, bD, bE, bF, aX, bG, aY int32
	var bH int32
	_, _, _, _, _ = a4, bd, bm, bv, bE
	X = 0
	aZ = m.G0
	c = aZ - 576
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if Y == X {
		Z = X
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a1
j:
	if Z != 0 {
		goto k
	}
	if l4 != 0 {
		aX = l4
		goto l
	}
	if l3 != 0 {
		goto m
	}
	b = c + 64
n:
	ak = c + 576
	e = ak - b
	if l0 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	bb = m.G0
	u = bb - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c + 32
	if 2147483646 < uint32(e) {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bd = Fn9516(m, b, e, 16914678, bc)
	a = m.M
	if e == 0 {
		goto q
	}
p:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e+-1))) = uint8(be)
q:
	m.G0 = u + 16
	if b&3 == 0 {
		h = b
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf != 0 {
		goto r
	}
	av = b - b
s:
	Q = 0
	d = b + av
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+Q)))
	if aw < 1 {
		k = d
		goto i
	}
	ax = d - (c + 64)
	if 219 < ax {
		k = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + -1
	y = 512 - ax
	ay = 16
	bk = m.G0
	z = bk - ay
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c + ay
	if 2147483646 < uint32(y) {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bm = Fn9516(m, d, y, 16933700, bl)
	a = m.M
	if y == 0 {
		goto v
	}
u:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(d+y+-1))) = uint8(bn)
v:
	m.G0 = z + 16
	if d&3 == 0 {
		i = d
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bo != 0 {
		goto w
	}
	aJ = d - d
x:
	aK = d + aJ
	aL = Q + 4
	if aL != 128 {
		Q = aL
		d = aK
		goto t
	}
	k = aK
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	H = ak - k
	bC = m.G0
	I = bC - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	if 2147483646 < uint32(H) {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bE = Fn9516(m, k, H, 16823234, bD)
	a = m.M
	if H == 0 {
		goto z
	}
y:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(k+H+-1))) = uint8(bF)
z:
	m.G0 = I + 16
	aX = c + 64
l:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bG == 40 {
		goto A
	}
	aY = 19583208
B:
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn4467(m, bH, aX)
	a = m.M
k:
	m.G0 = c + 576
	return
m:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a4 = Fn9516(m, c+64, 512, 17032480, a3)
	a = m.M
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+575))) = uint8(a5)
	m.G0 = q + 16
	f = c + 64
	if f&3 == 0 {
		g = f
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a6 != 0 {
		goto C
	}
	aj = f - f
D:
	b = f + aj
	goto n
d:
	aj = l - f
	goto D
c:
	aa = g + -5
	ab = g + -4
E:
	ac = 4
	ad = aa + ac
	K = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = K
		goto E
	}
	ag = ad
	L = K
F:
	ah = 1
	ai = ag + ah
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ba != 0 {
		ag = ai
		L = L + ah
		goto F
	}
	l = ai
	goto d
C:
	r = c + 65
	if r&3 == 0 {
		g = r
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a7 == 0 {
		l = r
		goto d
	}
	s = c + 66
	if s&3 == 0 {
		g = s
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a8 == 0 {
		l = s
		goto d
	}
	t = c + 67
	if t&3 == 0 {
		g = t
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a9 == 0 {
		l = t
		goto d
	}
	J = c + 68
	if J&3 != 0 {
		l = J
		goto d
	}
	g = J
	goto c
o:
	bt = m.G0
	D = bt - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	if 2147483646 < uint32(e) {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = Fn9516(m, b, e, 16789738, bu)
	a = m.M
	if e == 0 {
		goto H
	}
G:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e+-1))) = uint8(bw)
H:
	m.G0 = D + 16
	if b&3 == 0 {
		j = b
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bx != 0 {
		goto I
	}
	aW = b - b
J:
	k = b + aW
	goto i
f:
	av = n - b
	goto s
a:
	am = h + -5
	an = h + -4
K:
	ao = 4
	ap = am + ao
	O = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = O
		goto K
	}
	as = ap
	P = O
L:
	at = 1
	au = as + at
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bj != 0 {
		as = au
		P = P + at
		goto L
	}
	n = au
	goto f
r:
	v = b + 1
	if v&3 == 0 {
		h = v
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bg == 0 {
		n = v
		goto f
	}
	w = b + 2
	if w&3 == 0 {
		h = w
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh == 0 {
		n = w
		goto f
	}
	al = 3
	x = b + al
	if x&al == 0 {
		h = x
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bi == 0 {
		n = x
		goto f
	}
	N = b + 4
	if N&3 != 0 {
		n = N
		goto f
	}
	h = N
	goto a
g:
	aJ = o - d
	goto x
b:
	aA = i + -5
	aB = i + -4
M:
	aC = 4
	aD = aA + aC
	S = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = S
		goto M
	}
	aG = aD
	T = S
N:
	aH = 1
	aI = aG + aH
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bs != 0 {
		aG = aI
		T = T + aH
		goto N
	}
	o = aI
	goto g
w:
	A = d + 1
	if A&3 == 0 {
		i = A
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp == 0 {
		o = A
		goto g
	}
	B = d + 2
	if B&3 == 0 {
		i = B
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bq == 0 {
		o = B
		goto g
	}
	az = 3
	C = d + az
	if C&az == 0 {
		i = C
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if br == 0 {
		o = C
		goto g
	}
	R = d + 4
	if R&3 != 0 {
		o = R
		goto g
	}
	i = R
	goto b
h:
	aW = p - b
	goto J
e:
	aN = j + -5
	aO = j + -4
O:
	aP = 4
	aQ = aN + aP
	V = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = V
		goto O
	}
	aT = aQ
	W = V
P:
	aU = 1
	aV = aT + aU
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bB != 0 {
		aT = aV
		W = W + aU
		goto P
	}
	p = aV
	goto h
I:
	E = b + 1
	if E&3 == 0 {
		j = E
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if by == 0 {
		p = E
		goto h
	}
	F = b + 2
	if F&3 == 0 {
		j = F
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		p = F
		goto h
	}
	aM = 3
	G = b + aM
	if G&aM == 0 {
		j = G
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bA == 0 {
		p = G
		goto h
	}
	U = b + 4
	if U&3 != 0 {
		p = U
		goto h
	}
	j = U
	goto e
A:
	aY = 19583628
	goto B
}
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var n, a, d, e, f, j, o, p, k, g, h, i, l, q, r, c int32
	_, _, _, _ = o, p, q, r
	n = m.G0
	a = n - 96
	m.G0 = a
	if l2 <= l1 {
		k = 1
		if l1 == 0 {
			c = k
		} else {
			if l1 <= l3 {
				c = k
			} else {
				if l3 == 1 {
					g = 17038680
				} else {
					g = 16835006
				}
				if l2 == l3 {
					h = 17038680
				} else {
					h = 17031440
				}
				i = 0
				l = *(*int32)(unsafe.Add(b, _consts[6]))
				if l0 == i {
					*(*int32)(unsafe.Add(b, uint32(a)+60)) = l1
					*(*int32)(unsafe.Add(b, uint32(a)+56)) = g
					*(*int32)(unsafe.Add(b, uint32(a)+52)) = l3
					*(*int32)(unsafe.Add(b, uint32(a)+48)) = h
					r = Fn4454(m, l, 16914782, a+48)
					b = m.M
					c = i
				} else {
					*(*int32)(unsafe.Add(b, uint32(a+80))) = l1
					*(*int32)(unsafe.Add(b, uint32(a)+76)) = g
					*(*int32)(unsafe.Add(b, uint32(a)+72)) = l3
					*(*int32)(unsafe.Add(b, uint32(a)+68)) = h
					*(*int32)(unsafe.Add(b, uint32(a)+64)) = l0
					q = Fn4454(m, l, 16914525, a+64)
					b = m.M
					c = i
				}
			}
		}
	} else {
		if l2 == 1 {
			d = 17038680
		} else {
			d = 16835006
		}
		if l2 == l3 {
			e = 17038680
		} else {
			e = 17031449
		}
		f = 0
		j = *(*int32)(unsafe.Add(b, _consts[6]))
		if l0 == f {
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
			*(*int32)(unsafe.Add(b, uint32(a))) = e
			p = Fn4454(m, j, 16914782, a)
			b = m.M
			c = f
		} else {
			*(*int32)(unsafe.Add(b, uint32(a+32))) = l1
			*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
			*(*int32)(unsafe.Add(b, uint32(a)+20)) = e
			*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
			o = Fn4454(m, j, 16914525, a+16)
			b = m.M
			c = f
		}
	}
	m.G0 = a + 96
	return c
}
func Fn4772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, h, l, A, i, n, B, e, C, f, D, o int32
	var p, q, d, c, E, r, s, F, G, H, t, u, I, J, K, L int32
	var v, N, O, P, j, Q, R, k, S, g int32
	_, _, _, _, _, _ = z, A, C, D, E, L
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	z = 1924
	h = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if h != 0 {
		goto e
	}
	l = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(l)
	if h != 0 {
		A = Fn5057(m, 19667092, -1, 1)
		a = m.M
	}
	i = 0
	n = Fn4761(m, y, x, i)
	a = m.M
	if n == i {
		e = i
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = B
g:
	C = 1924
	f = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	D = base.B2i32(f == 1)
	if f == 1 {
		goto h
	}
	o = f
i:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	if f == 1 {
		goto b
	}
	p = 19667092
	q = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if q&1 == 0 {
		goto c
	}
	d = q
j:
	if d&2 == 0 {
		goto k
	}
	Fn5157(m, p, 1905, p)
	a = m.M
b:
	if e != 0 {
		goto l
	}
	g = 0
a:
	m.G0 = b + 32
	return g
e:
	l = h
	goto f
h:
	o = 0
	goto i
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
k:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	E = base.B2i32(c == d&255)
	if c == d&255 {
		goto n
	}
	r = c
o:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
	if c == d&255 {
		goto b
	}
	if c&1 != 0 {
		d = c
		goto j
	}
	goto m
n:
	r = 0
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn3380(m, F, s)
	a = m.M
	H = 0
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3864)))
	if u < H {
		goto d
	}
	if u != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	if base.B2i32(I&256 != 0) == 0 {
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[134]))
	L = Fn4454(m, K, 16807907, b+16)
	a = m.M
	g = J
	goto a
d:
	v = Fn4829(m, l0, e, l1)
	a = m.M
	if v == 0 {
		g = s
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		j = 16
		Q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
		*(*int32)(unsafe.Add(a, uint32(b))) = P
		R = m.G0
		k = R - j
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
		S = *(*int32)(unsafe.Add(a, _consts[136]))
		Fn5620(m, 19721924, S, 17038389, b)
		a = m.M
		m.G0 = k + j
	}
	g = v
	goto a
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, N, ad, ae, O, s, af, c, ag, ah, ai, t, j, u int32
	var v, w, k, P, l, n, Q, R, aj, S, x, e, T, ak, y, al int32
	var am, U, z, V, A, B, C, W, d, X, D, o, E, F, G, p int32
	var Y, f, g, H, q, I, J, K, r, Z, h, i, an, L int32
	var ao, ap, aa int64
	ab = m.G0
	b = ab - 32
	m.G0 = b
	Fn8663(m, b, l1, l2)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ap
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
a:
	m.G0 = b + 32
	return
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = 0
	if ae == O {
		c = O
		goto f
	}
	s = Fn9306(m, 16956468)
	a = m.M
	if s == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if af != 0 {
		c = s
		goto f
	}
j:
	c = 0
f:
	if c == 0 {
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ag != 111 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ah != 110 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ai != 0 {
		goto b
	}
	Q = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l1+184))) = Q
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	if R < 1 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	S = R
	x = aj
n:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	T = Fn9552(m, e, 61)
	a = m.M
	if T == 0 {
		goto o
	}
	y = (T - e) >> 2
p:
	al = Fn9556(m, e, 17259052, y)
	a = m.M
	if al != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[137])))
	if am == 0 {
		z = e
		goto r
	}
q:
	U = S + -1
	if U != 0 {
		S = U
		x = x + 4
		goto n
	}
m:
	z = 0
r:
	if z == 0 {
		goto g
	}
	V = z + -4
s:
	A = V + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto t
	}
	if B != 61 {
		V = A
		goto s
	}
t:
	if B != 0 {
		goto u
	}
	C = 0
v:
	if C != 0 {
		goto w
	}
	d = 17258608
x:
	X = 1
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		f = D
		g = o
		goto c
	}
	if o != D {
		f = D
		g = o
		goto c
	}
	E = d + 4
	F = 17259116
y:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p == 0 {
		f = G
		g = p
		goto c
	}
	Y = 4
	if p == G {
		E = E + Y
		F = F + Y
		goto y
	}
	f = G
	g = p
c:
	if base.B2i32(f < g)-base.B2i32(g < f) == 0 {
		L = X
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[139]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		h = H
		i = q
		goto d
	}
	if q != H {
		h = H
		i = q
		goto d
	}
	I = d + 4
	J = 17259128
z:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	if r == 0 {
		h = K
		i = r
		goto d
	}
	Z = 4
	if r == K {
		I = I + Z
		J = J + Z
		goto z
	}
	h = K
	i = r
d:
	if base.B2i32(h < i)-base.B2i32(i < h) != 0 {
		goto A
	}
	L = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1+184))) = L
g:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17021825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 0 {
		l = t
		n = j
		goto e
	}
	if j != t&255 {
		l = t
		n = j
		goto e
	}
	u = c + 1
	v = 16882212
C:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if k == 0 {
		l = w
		n = k
		goto e
	}
	P = 1
	if k == w&255 {
		u = u + P
		v = v + P
		goto C
	}
	l = w
	n = k
e:
	if n-l&255 != 0 {
		goto B
	}
	Q = 0
	goto l
o:
	ak = Fn9555(m, e)
	a = m.M
	y = ak
	goto p
w:
	W = C + 4
	if W == 0 {
		goto g
	}
	d = W
	goto x
u:
	C = A
	goto v
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		L = X
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17021761
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn4988(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, d, w, x, y, c, b, z, e, A, B, f, C, g, D, h int32
	var E, i, F, j, G, k, H, l, I, n, J, o, K, p, L, q int32
	var N, r, O, s, P, t, u int32
	_ = x
	v = m.G0
	d = v - 16
	m.G0 = d
	if uint32(l0) < 6 {
		y = 0
		c = int32(1) << (uint(l0) % 32)
		b = *(*int32)(unsafe.Add(a, _consts[15]))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))))
		if c&z != 0 {
			e = 2
		} else {
			e = y
		}
		A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))))
		if c&B != 0 {
			f = 4
		} else {
			f = 0
		}
		C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))))
		if c&C != 0 {
			g = 8
		} else {
			g = 0
		}
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
		if c&D != 0 {
			h = 16
		} else {
			h = 0
		}
		E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))))
		if c&E != 0 {
			i = 32
		} else {
			i = 0
		}
		F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))))
		if c&F != 0 {
			j = 64
		} else {
			j = 0
		}
		G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))))
		if c&G != 0 {
			k = 128
		} else {
			k = 0
		}
		H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))))
		if c&H != 0 {
			l = 256
		} else {
			l = 0
		}
		I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))))
		if c&I != 0 {
			n = 512
		} else {
			n = 0
		}
		J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))))
		if c&J != 0 {
			o = 1024
		} else {
			o = 0
		}
		K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))))
		if c&K != 0 {
			p = 2048
		} else {
			p = 0
		}
		L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))))
		if c&L != 0 {
			q = 4096
		} else {
			q = 0
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))))
		if c&N != 0 {
			r = 8192
		} else {
			r = 0
		}
		O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))))
		if c&O != 0 {
			s = 16384
		} else {
			s = 0
		}
		P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))))
		if c&P != 0 {
			t = 32768
		} else {
			t = 0
		}
		u = e | int32(uint32(A)>>(uint(l0)%32))&1 | f | g | h | i | j | k | l | n | o | p | q | r | s | t
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = l0
		w = *(*int32)(unsafe.Add(a, _consts[2]))
		x = Fn4454(m, w, 17018688, d)
		a = m.M
		u = -1
	}
	m.G0 = d + 16
	return u
}
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, v, b, w, x, o, V, e, p, y, z, A, W, B, X, f int32
	var C, q, D, Y, g, Z, E, h, F, i, j, aa, k, G, ab, r int32
	var H, I, s, J, ac, c, K, d, ad, L, ae, N, l, O, P, af int32
	var Q, n, R, S, ag, t, T, u int32
	var ah, ai, aj, ak, al, am, an, ao int64
	_, _, _ = X, Z, aa
	U = m.G0
	v = 16
	b = U - v
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
	w = l0 + 8
	ah = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	x = -1
	o = l0 + v
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	e = V + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e < y {
		goto e
	}
	z = e
f:
	A = z + y
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = Fn2580(m, A, W)
	a = m.M
	if B != 0 {
		i = B
		j = A
		goto a
	}
	X = Fn4493(m)
	a = m.M
	k = -1
b:
	if k == -1 {
		u = x
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = ab
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	H = r + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H == 0 {
		u = x
		goto c
	}
	I = r + -1
	if I < l1 {
		N = G
		goto g
	}
	s = r * 44
	J = I
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = ac + s
	K = -44
	d = c + K
	ad = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	ai = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	L = J + -1
	if l1 <= L {
		s = s + K
		J = L
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = ae
g:
	l = N + l1*44
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = ao
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l3
	O = l0 + 28
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 1 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	Q = P
	n = af
	R = 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S < l1 {
		t = Q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	t = ag
k:
	T = R + 1
	if T < t {
		Q = t
		n = n + 4
		R = T
		goto j
	}
i:
	u = 0
c:
	m.G0 = b + 16
	return u
l:
	aa = Fn4493(m)
	a = m.M
	k = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	k = 0
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if e < f {
		i = p
		j = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = C * f
	D = f << 1
	if e < D {
		g = D
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = Y + e
m:
	if -1 < q {
		goto n
	}
	Z = Fn4493(m)
	a = m.M
	k = -1
	goto b
e:
	z = 0
	goto f
n:
	E = g * C
	h = Fn2581(m, p, E)
	a = m.M
	if h == 0 {
		goto l
	}
	F = E - q
	if F == 0 {
		i = h
		j = g
		goto a
	}
	base.MemoryFill(m, h+q, int32(0), F)
	i = h
	j = g
	goto a
}
func Fn5024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, aS, f, aT, R, F, G, aU, t, aV, S, aW, j, T, U, k int32
	var u, V, W, X, H, Y, aX, aY, Z, aa, aZ, l, a0, a1, a2, a3 int32
	var a4, d, v, a5, ab, ac, ad, I, g, a6, ae, J, K, a7, w, a8 int32
	var af, a9, n, ag, ah, o, x, ai, aj, ak, L, al, ba, bb, am, an int32
	var bc, p, bd, be, bf, bg, bh, e, y, b, bi, z, bj, A, bk, ao int32
	var B, bl, N, i, ap, aq, ar, as, O, at, au, av, P, aw, ax, bm int32
	var q, r, ay, az, aA, s, aB, aC, bn, aD, c, aE, bo, h, aF, aG int32
	var aH, bp, aI, C, aJ, aK, aL, aM, D, aN, aO, aP, aQ, aR, Q int32
	E = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	f = *(*int32)(unsafe.Add(a, _consts[157]))
	if l1 == E {
		d = E
		goto a
	}
	if f == 0 {
		d = E
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if R&67108864 == 0 {
		goto q
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn4006(m, G, 2)
	a = m.M
	if aU == F {
		goto r
	}
	t = G + 88
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	j = Fn3310(m, 16900528)
	a = m.M
	if j == S {
		goto g
	}
	Fn4458(m, G, aW, j)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	k = 0
	Fn4471(m, 16900479, k)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if u == k {
		d = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		d = k
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		d = k
		goto a
	}
	Fn2323(m, u)
	a = m.M
	v = 0
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	ab = *(*int32)(unsafe.Add(a, uint32(a5&-2+24)))
	ac = ab & 512
	if v == 0 {
		goto s
	}
	if ac == 0 {
		goto t
	}
	b = 16861064
n:
	if b&3 == 0 {
		i = b
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi != 0 {
		goto u
	}
	r = b - b
v:
	if r != 1 {
		goto w
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	az = ay & 255
	if ay < 0 {
		goto x
	}
	aA = az*24 + 19724404
y:
	c = aA
o:
	if c != 0 {
		goto z
	}
	return 0
a:
	v = d
	goto h
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if aZ&64 != 0 {
		goto A
	}
	l = l1
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+84)))
	if -1 < a1 {
		goto e
	}
	if -1 < R {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if a2&1073741824 == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if a3&64 == 0 {
		goto e
	}
	a4 = Fn2866(m, l, f)
	a = m.M
	v = a4
	goto h
r:
	X = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if X < 1 {
		d = F
		goto a
	}
	H = f + 16
	Y = X
C:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = Fn4470(m, l1, aX)
	a = m.M
	if aY != 0 {
		goto D
	}
	Z = Y + -1
	if Z == 0 {
		d = F
		goto a
	}
	H = H + 4
	Y = Z
	goto C
D:
	v = 1
	goto h
e:
	d = base.B2i32(l == f)
	goto a
A:
	l = aa
	goto B
i:
	return Q
p:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aR {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR + 1
E:
	Q = l1
	goto i
s:
	if ac == 0 {
		goto p
	}
	I = 0
	g = *(*int32)(unsafe.Add(a, _consts[158]))
	if l1 == I {
		e = I
		goto b
	}
	if g == 0 {
		e = I
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+84)))
	if ae&67108864 == 0 {
		goto F
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn4006(m, K, 2)
	a = m.M
	if a7 == J {
		goto G
	}
	w = K + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	n = Fn3310(m, 16900528)
	a = m.M
	if n == af {
		goto j
	}
	Fn4458(m, K, a9, n)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, n)
	a = m.M
j:
	o = 0
	Fn4471(m, 16900479, o)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if x == o {
		e = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		e = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		e = o
		goto b
	}
	Fn2323(m, x)
	a = m.M
	y = 0
k:
	if y == 0 {
		goto p
	}
	b = 16861132
	goto n
t:
	if ab&128 != 0 {
		goto H
	}
	ad = 16861070
I:
	b = ad
	goto n
H:
	ad = 16861101
	goto I
b:
	y = e
	goto k
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if bc&64 != 0 {
		goto J
	}
	p = l1
K:
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+84)))
	if -1 < be {
		goto f
	}
	if -1 < ae {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if bf&1073741824 == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if bg&64 == 0 {
		goto f
	}
	bh = Fn2866(m, p, g)
	a = m.M
	y = bh
	goto k
G:
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ak < 1 {
		e = J
		goto b
	}
	L = g + 16
	al = ak
L:
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = Fn4470(m, l1, ba)
	a = m.M
	if bb != 0 {
		goto M
	}
	am = al + -1
	if am == 0 {
		e = J
		goto b
	}
	L = L + 4
	al = am
	goto L
M:
	y = 1
	goto k
f:
	e = base.B2i32(p == g)
	goto b
J:
	p = an
	goto K
z:
	aE = 0
	bo = *(*int32)(unsafe.Add(a, _consts[112]))
	h = Fn903(m, bo, c)
	a = m.M
	if h != 0 {
		goto N
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		Q = aE
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		Q = aE
		goto i
	}
	Fn2323(m, c)
	a = m.M
	return 0
d:
	r = q - b
	goto v
c:
	ap = i + -5
	aq = i + -4
O:
	ar = 4
	as = ap + ar
	O = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = O
		goto O
	}
	av = as
	P = O
P:
	aw = 1
	ax = av + aw
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bm != 0 {
		av = ax
		P = P + aw
		goto P
	}
	q = ax
	goto d
u:
	z = b + 1
	if z&3 == 0 {
		i = z
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bj == 0 {
		q = z
		goto d
	}
	A = b + 2
	if A&3 == 0 {
		i = A
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 0 {
		q = A
		goto d
	}
	ao = 3
	B = b + ao
	if B&ao == 0 {
		i = B
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bl == 0 {
		q = B
		goto d
	}
	N = b + 4
	if N&3 != 0 {
		q = N
		goto d
	}
	i = N
	goto c
w:
	s = Fn3297(m, r, 127)
	a = m.M
	if s != 0 {
		goto Q
	}
	c = 0
	goto o
x:
	aA = az<<5 + 19723380
	goto y
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if aB&32 == 0 {
		goto R
	}
	if aB&64 != 0 {
		goto S
	}
	aC = 28
T:
	aD = s + aC
U:
	if r == 0 {
		goto V
	}
	base.MemoryCopy(m, aD, b, r)
V:
	c = s
	goto o
R:
	bn = *(*int32)(unsafe.Add(a, uint32(s+28)))
	aD = bn
	goto U
S:
	aC = 20
	goto T
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH + 1
W:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(h+32))) = uint8(bp)
	aI = h + 28
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l1
	if C == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto l
	}
	Fn2323(m, C)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + 1
X:
	aM = h + 24
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = l1
	if D == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto m
	}
	Fn2323(m, D)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aP <= 1073741823) {
		return h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		return h
	}
	Fn2323(m, c)
	a = m.M
	return h
}
func Fn5056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, f, h, T, i, U, j, e, k, V, W, l, X, n, o, p int32
	var d, Y, Z, aa, ab, ac, q, r, ad, s, b, t, u, c, ae, v int32
	var af, ag, w, ah, x, ai, y, aj, z, ak, A, al, B, am, C, an int32
	var D, ao, E, ap, F, aq, G, ar, H, as, I, at, J, K, L, N int32
	var au, O, av, aw, ax, ay, P, Q, R, g int32
	S = m.G0
	f = S - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(h+76)))
	if T != 0 {
		goto f
	}
	g = 19619644
a:
	m.G0 = f + 16
	return g
f:
	i = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(U+56)))
	if j == i {
		d = i
		goto b
	}
	e = j
g:
	k = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < k {
		goto h
	}
	if k == 1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+28)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	l = W & -2
	X = *(*int32)(unsafe.Add(a, uint32(l+120)))
	if uint32(l+X<<1+128) <= uint32(V) {
		goto d
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n != 0 {
		e = n
		goto g
	}
	d = i
b:
	if d == 0 {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, Z, 16990632)
		a = m.M
		g = Y
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	q = ac & -2
	r = f + 12
	ad = m.G0
	s = ad - 16
	m.G0 = s
	b = *(*int32)(unsafe.Add(a, uint32(q+112)))
	if b != 0 {
		goto i
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	K = t
j:
	m.G0 = s + 16
	if -1 < K {
		goto k
	}
	g = 0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if o != 0 {
		d = o
		goto b
	}
	p = Fn4552(m, e)
	a = m.M
	if p != 0 {
		d = p
		goto b
	}
	Fn4479(m)
	a = m.M
	d = 0
	goto b
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
l:
	av = *(*int32)(unsafe.Add(a, uint32(h+84)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+76)))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, d, aw, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	if ay != 0 {
		goto m
	}
	R = 19619644
n:
	g = R
	goto a
k:
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L&64 == 0 {
		goto o
	}
	goto c
i:
	u = 0
	c = 128
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&ae != 0 {
		goto p
	}
	v = u
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&ag != 0 {
		goto r
	}
	w = 0
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&ah != 0 {
		goto t
	}
	x = 0
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&ai != 0 {
		goto v
	}
	y = 0
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&aj != 0 {
		goto x
	}
	z = 0
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&ak != 0 {
		goto z
	}
	A = 0
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&al != 0 {
		goto B
	}
	B = 0
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&am != 0 {
		goto D
	}
	C = 0
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&an != 0 {
		goto F
	}
	D = 0
G:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&ao != 0 {
		goto H
	}
	E = 0
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&ap != 0 {
		goto J
	}
	F = 0
K:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&aq != 0 {
		goto L
	}
	G = 0
M:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&ar != 0 {
		goto N
	}
	H = 0
O:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&as != 0 {
		goto P
	}
	I = 0
Q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&at != 0 {
		goto R
	}
	J = 0
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = v | int32(uint32(af)>>7)&1 | w | x | y | z | A | B | C | D | E | F | G | H | I | J
	K = u
	goto j
p:
	v = 2
	goto q
r:
	w = 4
	goto s
t:
	x = 8
	goto u
v:
	y = 16
	goto w
x:
	z = 32
	goto y
z:
	A = 64
	goto A
B:
	B = 128
	goto C
D:
	C = 256
	goto E
F:
	D = 512
	goto G
H:
	E = 1024
	goto I
J:
	F = 2048
	goto K
L:
	G = 4096
	goto M
N:
	H = 8192
	goto O
P:
	I = 16384
	goto Q
R:
	J = 32768
	goto S
o:
	N = L | 64
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	au = Fn4953(m, q, 7, N)
	a = m.M
	if au == 0 {
		goto c
	}
	g = 0
	goto a
m:
	R = 0
	goto n
}
func Fn5096(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, b, an, ao, ap, E, k, F, aq, G, g, H, ar, h, I, l int32
	var n, as, at, J, c, K, L, N, O, u, P, au, Q, av, v, aw int32
	var i, ax, ay, az, aA, w, R, S, aB, aC, aD, o, aE, T, aF, aG int32
	var aH, d, x, U, V, W, y, p, X, q, r, aI, aJ, Y, e, Z int32
	var aa, ab, ac, z, ad, aK, ae, aL, A, aM, j, aN, aO, aP, aQ, B int32
	var af, ag, aR, aS, aT, s, aU, ah, aV, aW, aX, f, C, ai, aj, ak int32
	var t int32
	var aY, D, al int64
	_, _ = aA, aQ
	am = m.G0
	b = am - 144
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < an {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = ao
e:
	if -1 < k {
		F = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8
	F = -1
n:
	aq = Fn9173(m, F, b)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if aq != 0 {
		goto o
	}
	D = aY
p:
	if 262143 < uint64(D+-1) {
		goto f
	}
	G = base.I32_wrap_i64(D)
	g = Fn2579(m, G)
	a = m.M
	if g == 0 {
		goto f
	}
	H = 1
	ar = Fn9494(m, g, H, G, l0)
	a = m.M
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + ar
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	if n == I {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))) = at + -1
	Fn2386(m, n)
	a = m.M
	c = n
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = c + -4
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | au&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	Q = K + 3824
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	v = c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		y = h
		goto g
	}
	aw = m.G0
	i = aw - 16
	m.G0 = i
	ax = Fn4469(m)
	a = m.M
	if ax == 0 {
		goto t
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[136]))
	aA = Fn9501(m, 17033078, 41, 1, az)
	a = m.M
	d = ay
a:
	m.G0 = i + 16
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	if V != 0 {
		goto h
	}
	Fn2323(m, x)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		y = d
		goto g
	}
	Fn2582(m, W)
	a = m.M
	y = d
g:
	Fn2582(m, g)
	a = m.M
	t = y
c:
	m.G0 = b + 144
	return t
m:
	ap = Fn9469(m, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ap == 0 {
		k = E
		goto e
	}
	Fn9470(m, l0)
	a = m.M
	k = E
	goto e
f:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = al
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	X = 0
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	if r == X {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87]))) = aJ + -1
	Fn2386(m, r)
	a = m.M
	e = r
v:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	ad = e + -4
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aK&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = p
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	ae = Z + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	A = e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if A == 0 {
		t = p
		goto c
	}
	aM = m.G0
	j = aM - 16
	m.G0 = j
	aN = Fn4469(m)
	a = m.M
	if aN == 0 {
		goto x
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[136]))
	aQ = Fn9501(m, 17033078, 41, 1, aP)
	a = m.M
	f = aO
b:
	m.G0 = j + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if aj != 0 {
		goto i
	}
	Fn2323(m, C)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ak == 0 {
		t = f
		goto c
	}
	Fn2582(m, ak)
	a = m.M
	t = f
	goto c
o:
	D = -1
	goto p
y:
	v = I
	goto s
q:
	J = Fn4588(m, 19608672)
	a = m.M
	if J == 0 {
		goto y
	}
	c = J
	goto r
t:
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if R == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R - w
	S = 0
	aB = Fn5583(m, 16821989, 17031088, i)
	a = m.M
	if !(S <= aB) {
		d = S
		goto a
	}
k:
	T = Fn5100(m, b)
	a = m.M
	if T != 0 {
		d = T
		goto a
	}
	aF = Fn4469(m)
	a = m.M
	if aF != 0 {
		d = 0
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aH, 16796485)
	a = m.M
	d = aG
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aD == 0 {
		goto k
	}
z:
	o = 0
	aE = Fn5583(m, 16931719, o, o)
	a = m.M
	if aE < o {
		d = o
		goto a
	}
	goto k
A:
	A = X
	goto w
u:
	Y = Fn4588(m, 19608672)
	a = m.M
	if Y == 0 {
		goto A
	}
	e = Y
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if B == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af - B
	ag = 0
	aR = Fn5583(m, 16821989, 17031088, j)
	a = m.M
	if !(ag <= aR) {
		f = ag
		goto b
	}
d:
	ah = Fn5100(m, b)
	a = m.M
	if ah != 0 {
		f = ah
		goto b
	}
	aV = Fn4469(m)
	a = m.M
	if aV != 0 {
		f = 0
		goto b
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aX, 16796485)
	a = m.M
	f = aW
	goto b
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aT == 0 {
		goto d
	}
B:
	s = 0
	aU = Fn5583(m, 16931719, s, s)
	a = m.M
	if aU < s {
		f = s
		goto b
	}
	goto d
	goto d
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, k, C, l, D, n, d, o, E, F, g, c, G, e, p int32
	var H, f, h, I, q, i, r, J, K, s, L, N, O, t, P, Q int32
	var u, v, R, S, w, j, x, y, T, U, z, V, W, X, Y int32
	var Z, A int64
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 0 {
		goto e
	}
	l = Fn2575(m, k<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < 1 {
		goto b
	}
	n = 0
	d = n
	o = n
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = *(*int32)(unsafe.Add(a, uint32(E+d)))
	g = b + 4
	c = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	p = Fn5822(m, F, e+12, g, c, c, 2)
	a = m.M
	if p == c {
		goto h
	}
	if g == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	f = c
c:
	m.G0 = e + 16
	if f != 0 {
		goto i
	}
	h = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I < 1 {
		goto j
	}
	q = 0
	i = q
	r = q
k:
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	Fn2578(m, K)
	a = m.M
	s = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if s < L {
		i = i + 4
		r = s
		goto k
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn2578(m, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == -2 {
		goto l
	}
	t = 16929571
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
a:
	m.G0 = b + 16
	return
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	X = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = Fn4871(m, l2, b+8, 0)
	a = m.M
	if -1 < Y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S < 1 {
		goto n
	}
	w = 0
	j = w
	x = w
o:
	y = 4
	T = *(*int32)(unsafe.Add(a, uint32(l2+y)))
	U = *(*int32)(unsafe.Add(a, uint32(T+j)))
	Fn2578(m, U)
	a = m.M
	z = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < V {
		j = j + y
		x = z
		goto o
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	Fn2578(m, W)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Z
	goto d
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(P+d))) = f
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + u
	v = o + u
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < R {
		d = d + 4
		o = v
		goto g
	}
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = H
	goto c
l:
	t = 16804358
	goto m
}
func Fn5341(m *base.Module) int32 {
	a := m.M
	var v, w, x, aj, G, y, ak, al, l, n, am, an, H, d, I, J int32
	var K, L, N, z, O, ao, P, ap, c, aq, ar, A, Q, as, R, o int32
	var at, h, au, S, i, av, p, q, aw, ax, j, ay, T, r, U, e int32
	var az, V, B, C, W, b, X, s, D, aA, aB, aC, Y, Z, aD, E int32
	var aa, ab, ac, F, ad, ae, f, aE, t, aF, af, ag, ah, k, g, aG int32
	var ai, u, aH, aI int32
	_, _, _, _, _, _, _ = ar, as, ay, az, aE, aF, aG
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w == v {
		goto h
	}
	x = 0
	aj = m.G0
	G = 16
	y = aj - G
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	ak = Fn5582(m, w, 16810269, x, x)
	a = m.M
	m.G0 = y + G
	if ak < 0 {
		u = v
		goto c
	}
	al = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if n == al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))) = an + -1
	Fn2386(m, n)
	a = m.M
	d = n
j:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	O = d + -4
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ao&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = I
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = I
	P = J + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	c = d
k:
	if c == 0 {
		u = v
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ar = 920
	A = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if A != 0 {
		goto l
	}
	Q = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(Q)
	if A == 0 {
		goto n
	}
	as = Fn5057(m, 19666088, -1, 0)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(aq+3696)))
	if R != 0 {
		goto o
	}
	f = c
a:
	aE = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	aF = base.B2i32(t == 1)
	if t == 1 {
		goto p
	}
	af = t
q:
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(af)
	if t == 1 {
		u = f
		goto c
	}
	ag = 19666088
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if ah&1 == 0 {
		goto d
	}
	k = ah
r:
	if k&2 == 0 {
		goto s
	}
	Fn5157(m, ag, 1905, ag)
	a = m.M
t:
	u = f
c:
	return u
h:
	aH = *(*int32)(unsafe.Add(a, _consts[136]))
	aI = Fn9480(m, aH)
	a = m.M
	Fn5228(m, aI, 1, 16810440, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = Fn4588(m, 19611248)
	a = m.M
	if H != 0 {
		d = H
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto k
l:
	Q = A
	goto m
o:
	o = R
u:
	at = *(*int32)(unsafe.Add(a, uint32(o+92)))
	h = at
v:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if S != 0 {
		h = S
		goto v
	}
w:
	if h == 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(o+108)))
	if 1024 < uint32(i) {
		goto y
	}
	b = i<<4 + 19674560
b:
	if b == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X != 0 {
		goto z
	}
	s = 19619644
A:
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aA&32 != 0 {
		goto B
	}
	if D == 19614240 {
		goto C
	}
	aB = Fn2866(m, D, 19614240)
	a = m.M
	if aB == 0 {
		goto D
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aC, 16789825)
	a = m.M
	E = -1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if E < 0 {
		goto e
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ac != 0 {
		o = ac
		goto u
	}
	f = c
	goto a
e:
	F = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		f = F
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		f = F
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = F
	goto a
y:
	if 1073741823 < uint32(i) {
		goto E
	}
	av = 0
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	if q == av {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24]))) = ax + -1
	Fn2386(m, q)
	a = m.M
	r = q
G:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = i
	U = 8
	*(*int32)(unsafe.Add(a, uint32(r+U))) = U
	b = r
	goto b
E:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto H
	}
	az = Fn4493(m)
	a = m.M
	b = 0
	goto b
F:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		ay = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = T + 1
I:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	r = j
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = V + 1
J:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 16
	B = i
	C = e + 12
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = B & 1073741823
	W = int32(uint32(B) >> 30)
	if W != 0 {
		B = W
		C = C + 4
		goto K
	}
	b = e
	goto b
z:
	s = X
	goto A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
M:
	aD = Fn1946(m, c, b, s)
	a = m.M
	E = aD
	goto f
D:
	Fn4503(m, 16937485, 2799)
	a = m.M
	E = -1
	goto f
p:
	af = 0
	goto q
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	goto d
s:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	aG = base.B2i32(g == k&255)
	if g == k&255 {
		goto O
	}
	ai = g
P:
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(ai)
	if g == k&255 {
		goto t
	}
	if g&1 != 0 {
		k = g
		goto r
	}
	goto N
O:
	ai = 0
	goto P
}
func Fn5449(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[160]))
	n = Fn9195(m, H, 1, c+8)
	a = m.M
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = n
	p = -1
f:
	m.G0 = c + 16
	if p == 0 {
		goto g
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, _consts[161]))
	J = Fn4495(m, I, q, q)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17018355
	*(*int64)(unsafe.Add(a, uint32(l1+4))) = 4294967296
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[160]))
	r = Fn9194(m, L, d+8)
	a = m.M
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = r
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
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, O, 16800950)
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
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, h, i, u, d, j, v, w, k, x, l, y, z, c int32
	var A, n, o, p, B, e, q, C, D, r, E, s, F, G, H, I int32
	var J, K, t, L, N int32
	b = l0 & -2
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 19605664 {
		goto d
	}
	g = 24
	h = *(*int32)(unsafe.Add(a, uint32(b+g)))
	i = *(*int32)(unsafe.Add(a, uint32(h+g)))
	if i&12 != 0 {
		d = 0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if u != 0 {
		d = 0
		goto b
	}
	d = base.B2i32(i&1 == 0)
b:
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	if v != 0 {
		goto e
	}
	k = 1
f:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if d|base.B2i32(x != 627) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if !(uint32(l) < 2) {
		y = 156
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(y)
		z = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(z)
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = l
		return
	}
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(K)
	t = l1 + 2
	L = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L&7<<1)+uint32(_consts[162]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(N)
	return
d:
	if f != 19577000 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if A != 19605664 {
		goto a
	}
	n = 24
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	p = *(*int32)(unsafe.Add(a, uint32(o+n)))
	if p&12 != 0 {
		e = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+36)))
	if B != 0 {
		e = 0
		goto c
	}
	e = base.B2i32(p&1 == 0)
c:
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	if C != 0 {
		goto h
	}
	r = 1
i:
	if r == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if e|base.B2i32(E != 627) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if uint32(s) < 2 {
		goto a
	}
	F = 154
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	G = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = s
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	k = base.B2i32(w != 0)
	goto f
g:
	H = 155
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	I = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(I)
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	r = base.B2i32(D != 0)
	goto i
}
func Fn5599(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, z, b, ad, ae, af, ag, ah, i, ai, aj, k, q, r, ak, e int32
	var s, al, am, an, A, B, f, ao, C, D, ap, E, aq, F, G, ar int32
	var H, I, J, as, j, K, L, N, l, n, t, g, at, au, O, P int32
	var av, o, p, aw, ax, Q, c, R, S, T, U, V, u, W, ay, X int32
	var az, h, aA, v, aB, aC, w, aD, aE, aF, Y, Z, aG, x, aH, y int32
	var aa, ab, d int32
	_, _ = ah, ar
	ac = m.G0
	z = 16
	b = ac - z
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, _consts[165]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&z != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19705912
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn4454(m, ag, 17030080, b)
	a = m.M
	d = af
a:
	m.G0 = b + 16
	return d
i:
	i = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	k = *(*int32)(unsafe.Add(a, uint32(aj+3840)))
	if k != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	av = 0
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	if p == av {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29]))) = ax + -1
	Fn2386(m, p)
	a = m.M
	c = p
l:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	W = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ay&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = R
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	X = S + 3824
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	h = c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		d = i
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, uint32(aA+3840)))
	if v != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4467(m, aB, 16899179)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		d = i
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	if ab != 0 {
		d = i
		goto a
	}
	Fn2323(m, y)
	a = m.M
	d = i
	goto a
j:
	q = 19705912
	r = b + 12
	ak = m.G0
	e = ak - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if s == 19614240 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if al&536870912 != 0 {
		goto c
	}
	am = Fn2866(m, s, 19614240)
	a = m.M
	if am != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
f:
	m.G0 = e + 16
	if t < 0 {
		d = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&32 == 0 {
		goto p
	}
	d = g
	goto a
c:
	an = *(*int32)(unsafe.Add(a, _consts[165]))
	if an != 19646544 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != -1 {
		J = A
		goto g
	}
q:
	B = Fn2347(m, q)
	a = m.M
	if B != -1 {
		J = B
		goto g
	}
	f = Fn4477(m)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if ao == C {
		goto r
	}
	Fn4456(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
	goto f
g:
	as = Fn1934(m, k, q, J, e+12)
	a = m.M
	if as != -3 {
		goto s
	}
	l = 0
	n = -1
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	t = n
	goto f
r:
	D = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if D != 19614240 {
		goto t
	}
	F = 17017318
	G = C
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ar = Fn4454(m, G, F, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
	goto d
t:
	ap = Fn2866(m, D, 19614240)
	a = m.M
	if ap != 0 {
		goto v
	}
	E = 17017359
w:
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	F = E
	G = aq
	goto u
v:
	E = 17017318
	goto w
s:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		K = 0
		l = K
		n = K
		goto e
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		l = j
		n = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	l = j
	n = L
	goto e
p:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
k:
	Q = Fn4588(m, 19611248)
	a = m.M
	if Q != 0 {
		c = Q
		goto l
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto m
n:
	aC = 19705912
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if aD&32 != 0 {
		goto x
	}
	if w == 19614240 {
		goto y
	}
	aE = Fn2866(m, w, 19614240)
	a = m.M
	if aE == 0 {
		goto z
	}
y:
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aF, 16789825)
	a = m.M
	x = -1
h:
	if x != 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = aH
	goto a
x:
	Y = *(*int32)(unsafe.Add(a, _consts[167]))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = Y + 1
A:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
B:
	aG = Fn1946(m, v, aC, h)
	a = m.M
	x = aG
	goto h
z:
	Fn4503(m, 16937485, 2799)
	a = m.M
	x = -1
	goto h
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, c, N, h, l, d, t, u, v, w, O, P, i, Q, R, S int32
	var n, o, T, x, U, y, j, V, W, z, p, X, Y, q, Z, aa int32
	var A, e, f, B, ab, ac, C, ad, r, D, E, F, ae, af, s, G int32
	var ag, H, k, I, J, g, K, b int32
	L = m.G0
	c = L - 16
	m.G0 = c
	if l3 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = N
c:
	d = 0
	t = Fn4625(m, l1, l2, d, l3, 19850120, d, 1, d, d, c+12)
	a = m.M
	if t == d {
		b = d
		goto a
	}
	u = t
	v = l
g:
	w = 0
	if l2 == w-v {
		j = w
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = Fn1789(m, O, i+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == 0 {
		n = Q
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, S, 16788227)
	a = m.M
	n = -1
h:
	m.G0 = i + 16
	if n != -1 {
		j = n
		goto d
	}
	o = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if x == o {
		y = o
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = U
i:
	if y != 0 {
		b = o
		goto a
	}
	j = -1
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	V = 0
	W = m.G0
	z = 16
	p = W - z
	m.G0 = p
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	Y = Fn5582(m, X, 16897939, 16874214, c)
	a = m.M
	m.G0 = p + z
	if Y < 0 {
		b = V
		goto a
	}
	q = 19619644
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	if A == Z {
		b = q
		goto a
	}
	e = A
	f = j
j:
	B = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < B {
		r = f
		goto e
	}
	if B == 1 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ac & -2
	ad = *(*int32)(unsafe.Add(a, uint32(C+120)))
	if uint32(ab) < uint32(C+ad<<1+128) {
		r = f
		goto e
	}
k:
	if f < 1 {
		goto l
	}
	r = f + -1
e:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if D != 0 {
		e = D
		f = r
		goto j
	}
	b = q
a:
	m.G0 = c + 16
	return b
f:
	h = 0
	if l1 == h {
		l = h
		goto c
	}
	if uint32(l2) < 2 {
		u = l1
		v = h
		goto g
	}
	l = h
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if E == 1 {
		b = q
		goto a
	}
	F = E & -2
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ae == 19605664 {
		goto m
	}
	Fn4503(m, 16937876, 405)
	a = m.M
	s = 0
n:
	if s != 0 {
		g = s
		goto o
	}
	G = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ag + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if k == G {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	g = 19619644
o:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	b = g
	goto a
m:
	af = *(*int32)(unsafe.Add(a, uint32(F+52)))
	s = af
	goto n
}
func Fn5731(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, W, o, d, b, p, q, X, Y, Z, aa, ab, ac, r, g, ad int32
	var ae, af, s, t, k, u, v, ag, ah, w, x, c, y, ai, z, A int32
	var h, aj, B, C, D, E, F, ak, G, al, e, H, I, l, J, f int32
	var am, n, K, i, L, N, O, P, an, Q, R, ao, ap, S, j, T int32
	var U int32
	_, _, _ = ab, af, an
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	o = W + 88
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	b = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if b == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z != 19851308 {
		goto k
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aa == 19605132 {
		goto l
	}
k:
	ab = 0
	ac = m.G0
	r = 16
	g = ac - r
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16938136
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 86
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = Fn4459(m, ad, ae, 16855515, g)
	a = m.M
	m.G0 = g + r
	e = 0
e:
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if e != 0 {
		goto m
	}
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	J = l + 88
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	if f != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d
f:
	return -1
l:
	s = 19851308
	t = 0
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	u = *(*int32)(unsafe.Add(a, _consts[169]))
	if k&4 == t {
		x = u
		goto o
	}
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	ag = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(v+12)))
	w = ag + ah
	x = u + w<<2 + (w+3)&-4 + 4
o:
	c = Fn4589(m, x, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != t))<<3)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
	y = *(*int32)(unsafe.Add(a, _consts[171]))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = y + 1
p:
	Fn2386(m, c)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if ai&4 == 0 {
		goto g
	}
	Fn2054(m, c, s)
	a = m.M
g:
	if c == 0 {
		e = 0
		goto e
	}
	if b == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Y - X&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l0
	h = c + -8
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj == 0 {
		goto r
	}
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = c
	goto e
r:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = c + -4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ak&3
	G = B + 3824
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	goto s
m:
	an = Fn1183(m, d, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	S = ap + 88
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	if j == ao {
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
	Fn2323(m, j)
	a = m.M
c:
	return 0
a:
	goto f
n:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am == 0 {
		goto t
	}
	n = l + 88
	K = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	Fn1187(m, f, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	if i == K {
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
	Fn2323(m, i)
	a = m.M
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l+88))) = d
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
}
func Fn5766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, g, h, r, s, t, i, l, e, u, v, j, f, w, x int32
	var y, z, c, n, A, o, k, p, B, C, D, b int32
	var E int64
	q = m.G0
	d = q - 16
	m.G0 = d
	g = -1
	h = Fn5767(m)
	a = m.M
	if h == 0 {
		b = g
		goto a
	}
	if l0 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[173]))
	i = r
d:
	if i != 0 {
		j = i
		goto b
	}
	l = 0
	E = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	e = Fn4726(m, 1777, 1778, l, 2019, d+8)
	a = m.M
	if e == l {
		b = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[172]))
	v = Fn4723(m, u, l0, e)
	a = m.M
	if -1 < v {
		j = e
		goto b
	}
	Fn4730(m, e)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	return b
c:
	s = *(*int32)(unsafe.Add(a, _consts[172]))
	t = Fn4724(m, s, l0)
	a = m.M
	i = t
	goto d
b:
	f = Fn4724(m, j, l1)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = h
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	x = *(*int32)(unsafe.Add(a, _consts[177]))
	o = x - w
f:
	k = o + l2
	*(*int32)(unsafe.Add(a, _consts[177])) = k
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[178]))
	if uint32(k) <= uint32(B) {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = k
	b = p
	goto a
g:
	C = *(*int32)(unsafe.Add(a, _consts[174]))
	D = *(*int32)(unsafe.Add(a, _consts[176]))
	m.T0[D].(func(*base.Module, int32, int32))(m, C, c)
	a = m.M
	b = n
	goto a
e:
	y = *(*int32)(unsafe.Add(a, _consts[174]))
	z = *(*int32)(unsafe.Add(a, _consts[175]))
	c = m.T0[z].(func(*base.Module, int32, int32) int32)(m, y, 8)
	a = m.M
	if c == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	n = Fn4723(m, j, l1, c)
	a = m.M
	if n != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[177]))
	o = A
	goto f
}
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, aw, l, d, ax, t, u, ay, az, O, e, P, Q, R, S, E int32
	var T, aA, U, aB, b, aC, v, w, aD, aE, n, aF, V, x, W, f int32
	var aG, X, F, G, Y, g, Z, aa, o, aH, y, z, aI, aJ, p, aK int32
	var ab, A, ac, h, aL, ad, H, I, ae, i, af, ag, ah, aM, ai, aj int32
	var ak, aN, q, aO, B, C, aP, aQ, r, aR, al, D, am, j, aS, an int32
	var J, K, ao, k, ap, aq, s, aT, aU, ar, aV, as, L, aW, aX, N int32
	var at, au, c int32
	_, _, _, _, _, _ = aF, aG, aK, aL, aR, aS
	av = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	d = 1
	ax = 0
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	if u == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181]))) = az + -1
	Fn2386(m, u)
	a = m.M
	e = u
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	base.MemoryFill(m, e+16, int32(0), int32(16))
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	E = e + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = E
	T = e + -4
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aA&3
	U = P + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = E
	b = e
j:
	if b == 0 {
		c = d
		goto a
	}
	if 1024 < uint32(l) {
		goto k
	}
	g = l<<4 + 19674560
b:
	if g != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = d
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 1
a:
	return c
m:
	b = 0
	goto j
h:
	O = Fn4590(m, 19637168, 4)
	a = m.M
	if O != 0 {
		e = O
		goto i
	}
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1024 < uint32(o) {
		goto n
	}
	i = o<<4 + 19674560
c:
	if i != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = d
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 1
k:
	if 1073741823 < uint32(l) {
		goto p
	}
	aC = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if w == aC {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = aE + -1
	Fn2386(m, w)
	a = m.M
	x = w
r:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = l
	W = 8
	*(*int32)(unsafe.Add(a, uint32(x+W))) = W
	g = x
	goto b
p:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto s
	}
	aG = Fn4493(m)
	a = m.M
	g = 0
	goto b
q:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		aF = Fn4493(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = V + 1
t:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	x = n
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	X = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < X {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = X + 1
u:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	F = l
	G = f + 12
v:
	*(*int32)(unsafe.Add(a, uint32(G))) = F & 1073741823
	Y = int32(uint32(F) >> 30)
	if Y != 0 {
		F = Y
		G = G + 4
		goto v
	}
	g = f
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	ah = l2 + 4
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = Fn5774(m, aM, aw, av)
	a = m.M
	if ai != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		c = d
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 1
n:
	if 1073741823 < uint32(o) {
		goto x
	}
	aH = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	if z == aH {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))) = aJ + -1
	Fn2386(m, z)
	a = m.M
	A = z
z:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = o
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(A+ac))) = ac
	i = A
	goto c
x:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto A
	}
	aL = Fn4493(m)
	a = m.M
	i = 0
	goto c
y:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		aK = Fn4493(m)
		a = m.M
		i = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ab + 1
B:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	A = p
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ad + 1
C:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	H = o
	I = h + 12
D:
	*(*int32)(unsafe.Add(a, uint32(I))) = H & 1073741823
	ae = int32(uint32(H) >> 30)
	if ae != 0 {
		H = ae
		I = I + 4
		goto D
	}
	i = h
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ai
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(aN+6))))
	if 1024 < uint32(q) {
		goto E
	}
	k = q<<4 + 19674560
d:
	if k != 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		c = d
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	s = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if b == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if aU&33554432 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 1
G:
	aV = *(*int32)(unsafe.Add(a, uint32(s+16)))
	as = s + 8
	L = *(*int32)(unsafe.Add(a, uint32(as)))
	if aV <= L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = L + 1
	aW = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(aW+L<<2))) = b
	N = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	c = int32(uint32(N) >> 31)
	goto a
E:
	if 1073741823 < uint32(q) {
		goto I
	}
	aO = 0
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	if C == aO {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))) = aQ + -1
	Fn2386(m, C)
	a = m.M
	D = C
K:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = q
	am = 8
	*(*int32)(unsafe.Add(a, uint32(D+am))) = am
	k = D
	goto d
I:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto L
	}
	aS = Fn4493(m)
	a = m.M
	k = 0
	goto d
J:
	r = Fn2589(m, 16)
	a = m.M
	if r == 0 {
		aR = Fn4493(m)
		a = m.M
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = al + 1
M:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	D = r
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = an + 1
N:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	J = q
	K = j + 12
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = J & 1073741823
	ao = int32(uint32(J) >> 30)
	if ao != 0 {
		J = ao
		K = K + 4
		goto O
	}
	k = j
	goto d
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	N = -1
	goto f
H:
	aX = Fn1700(m, s, b)
	a = m.M
	N = aX
	goto f
}
func Fn5840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, al, b, t, F, am, u, an, ao, v, w, G, H, e, ap, aq int32
	var ar, i, as, at, au, av, I, aw, ax, ay, az, aA, aB, p, J, K int32
	var g, aC, aD, L, aE, N, O, x, l, aF, y, aG, aH, aI, P, aJ int32
	var z, Q, aK, A, c, aL, R, S, T, aM, n, B, U, aN, aO, aP int32
	var aQ, aR, aS, C, aT, aU, V, W, D, X, Y, Z, aV, aW, aX, aY int32
	var aZ, aa, q, o, a0, a1, j, ab, r, a2, ac, d, ad, a3, k, ae int32
	var s, a4, af, f, ag, a5, a6, a7, h int32
	var ah, ai, aj, ak int64
	_, _, _, _ = aK, aW, a6, a7
	E = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	t = 16
	F = b + t
	am = m.G0
	u = am - t
	m.G0 = u
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	ao = Fn5582(m, an, 16865454, 16873410, F)
	a = m.M
	m.G0 = u + t
	if ao < 0 {
		h = E
		goto c
	}
	v = b + 28
	if l0 != 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	if H != 0 {
		goto h
	}
	Fn2323(m, w)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	l = 1
d:
	if l != 0 {
		goto t
	}
	h = 0
c:
	m.G0 = b + 32
	return h
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
u:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, y)
	a = m.M
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aH = Fn9529(m, 16938844, aG, 4)
	a = m.M
	if aH != 0 {
		goto v
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
	c = aI
w:
	if y != 0 {
		goto x
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = Fn7427(m, l0)
	a = m.M
	if e == 0 {
		l = 0
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&8 == 0 {
		goto y
	}
	g = e
z:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aD = Fn9540(m, g+16)
	a = m.M
	if aC == aD {
		goto A
	}
	L = 0
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aE, 16888779)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		x = L
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		x = L
		goto e
	}
	Fn2323(m, g)
	a = m.M
	l = 0
	goto d
y:
	ar = 0
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	if as == ar {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	av = Fn3356(m, e, at, au)
	a = m.M
	p = av
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	if p != 0 {
		g = p
		goto z
	}
	l = 0
	goto d
B:
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	if I != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
		ax = Fn3357(m, e, I, aw)
		a = m.M
		p = ax
		goto i
	}
	ay = Fn5310(m, i)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay+76)))
	aA = Fn3358(m, az)
	a = m.M
	aB = Fn3354(m, e, aA, 0)
	a = m.M
	p = aB
	goto i
e:
	l = x
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	x = 131072
	goto e
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	if Y != 0 {
		goto l
	}
	Fn2323(m, D)
	a = m.M
l:
	if T != 0 {
		goto C
	}
	h = 0
	goto c
D:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	V = aT
	W = aU
	goto k
v:
	P = 0
	aJ = Fn9482(m, l1)
	a = m.M
	z = Fn9274(m, aF+16, aJ)
	a = m.M
	if z < P {
		A = P
		goto m
	}
	Q = Fn9462(m, z, l1)
	a = m.M
	if Q != 0 {
		A = Q
		goto m
	}
	aK = Fn9191(m, z)
	a = m.M
	A = 0
m:
	c = A
	goto w
E:
	aL = 0
	R = base.B2i32(c != aL)
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = R | base.B2i32(S != 27)
	if T != 0 {
		V = R
		W = S
		goto k
	}
	aM = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	B = n + 12
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U&16 == aM {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aN & -17
	Fn4587(m, n)
	a = m.M
F:
	if U&8 == 0 {
		goto n
	}
	aO = Fn4669(m, n)
	a = m.M
	if 0 <= aO {
		goto n
	}
	C = -1
o:
	if C == 0 {
		goto u
	}
	goto D
x:
	Fn5299(m, y)
	a = m.M
	goto E
n:
	aP = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aQ = Fn5362(m)
	a = m.M
	if aQ == 0 {
		goto p
	}
	aR = Fn5336(m)
	a = m.M
	if aP != aR {
		goto p
	}
	aS = Fn7546(m, n)
	a = m.M
	if !(0 <= aS) {
		C = -1
		goto o
	}
p:
	C = 0
	goto o
C:
	if V == 0 {
		Z = 0
		*(*int32)(unsafe.Add(a, _consts[13])) = W
		aV = *(*int32)(unsafe.Add(a, _consts[161]))
		aW = Fn4495(m, aV, l0, Z)
		a = m.M
		h = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if -1 < aX {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	q = aY
q:
	if -1 < q {
		o = q
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8
	o = -1
H:
	a0 = 0
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	switch a0 {
	case 0:
		d = 1
		goto a
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
	case 6, 7, 8:
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
f:
	d = -1
a:
	m.G0 = j + 32
	if d < 0 {
		goto r
	}
	ad = d | 1
	if ad != d {
		goto M
	}
	h = c
	goto c
r:
	ag = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[161]))
	a6 = Fn4495(m, a5, ag, ag)
	a = m.M
	a7 = Fn9472(m, c)
	a = m.M
	h = 0
	goto c
G:
	aZ = Fn9469(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aZ == 0 {
		q = aa
		goto q
	}
	Fn9470(m, c)
	a = m.M
	q = aa
	goto q
L:
	*(*int32)(unsafe.Add(a, _consts[13])) = 58
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	a2 = *(*int32)(unsafe.Add(a, 0))
	ac = Fn9200(m, o, a2&4095)
	a = m.M
	if ac != 0 {
		goto N
	}
	d = 0
	goto a
J:
	ab = Fn9199(m, o, j+8)
	a = m.M
	if ab == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ab
	goto f
I:
	d = 0
	goto a
O:
	ah = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ai = ah & 64
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	if ah&16386 == 0 {
		goto P
	}
	if ai == 0 {
		goto Q
	}
	d = r | 335544320
	goto a
P:
	if ai == 0 {
		goto R
	}
	d = r | 268435456
	goto a
Q:
	d = r | 67108864
	goto a
R:
	d = r | 134217728
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[13])) = ac
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	a3 = m.G0
	k = a3 - 32
	m.G0 = k
	switch int32(1) {
	case 0:
		f = 2
		goto b
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
	case 6, 7, 8:
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
g:
	f = -1
b:
	m.G0 = k + 32
	if f <= -1 {
		goto r
	}
	h = c
	goto c
V:
	*(*int32)(unsafe.Add(a, _consts[13])) = 58
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = Fn9200(m, o, a4&4095)
	a = m.M
	if af != 0 {
		goto W
	}
	f = 0
	goto b
T:
	ae = Fn9199(m, o, k+8)
	a = m.M
	if ae == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ae
	goto g
S:
	f = 0
	goto b
X:
	aj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	ak = aj & 64
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	if aj&16386 == 0 {
		goto Y
	}
	if ak == 0 {
		goto Z
	}
	f = s | 335544320
	goto b
Y:
	if ak == 0 {
		goto aa
	}
	f = s | 268435456
	goto b
Z:
	f = s | 67108864
	goto b
aa:
	f = s | 134217728
	goto b
W:
	*(*int32)(unsafe.Add(a, _consts[13])) = af
	goto g
}
func Fn5899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, g, ak, al, h, i, am, an, z, A, p, f, B, C, j, D int32
	var E, k, ao, ap, q, F, G, H, I, J, K, r, L, aq, N, ar int32
	var O, b, as, at, P, s, au, av, t, Q, l, n, aw, ax, R, d int32
	var S, T, U, V, u, W, ay, X, az, e, Y, aA, v, Z, w, aa int32
	var x, aB, ab, aC, aD, ac, ad, aE, ae, aF, y, af, ag, c, ah, ai int32
	var o int32
	aj = m.G0
	g = aj - 16
	m.G0 = g
	if l2 != 0 {
		goto i
	}
	b = 19731580
d:
	if b != 0 {
		goto j
	}
	o = 0
b:
	m.G0 = g + 16
	return o
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	as = 0
	at = m.G0
	P = 16
	s = at - P
	m.G0 = s
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	av = Fn5582(m, au, 16802957, 17018037, g)
	a = m.M
	m.G0 = s + P
	if av < 0 {
		c = as
		goto a
	}
	t = 0
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	if n == Q {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))) = ax + -1
	Fn2386(m, n)
	a = m.M
	d = n
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = d + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	W = d + -4
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ay&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = t
	*(*int32)(unsafe.Add(a, uint32(d+8))) = t
	X = S + 3824
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	e = d
m:
	if e == 0 {
		c = t
		goto a
	}
	Y = b + 8
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aA < 1 {
		goto n
	}
	v = b + 16
	Z = 0
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = w + 4
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if aB&64 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x+164)))
	if ab == 0 {
		ac = x
		goto p
	}
	aC = m.T0[ab].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aC == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = aD
p:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+92)))
	if ad == 0 {
		goto c
	}
	aE = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, w, 2109, e)
	a = m.M
	if aE != 0 {
		goto q
	}
c:
	ae = Z + 1
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ae < aF {
		v = v + 4
		Z = ae
		goto o
	}
n:
	c = e
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		o = c
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		o = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	o = c
	goto b
i:
	if -1 < l2 {
		goto r
	}
	Fn4503(m, 16937735, 40)
	a = m.M
e:
	O = 0
s:
	b = O
	goto d
f:
	B = 0
	C = l2
	j = B
	D = B
t:
	E = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	if D&E != 0 {
		q = E
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+85))))
	q = int32(uint32(ap&64) >> 6)
u:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(f+j+16))) = k
	G = C + -1
	if G != 0 {
		C = G
		j = j + 4
		D = q
		goto t
	}
	if q == 0 {
		O = f
		goto s
	}
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = f + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	L = f + -4
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aq&3
	N = H + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	b = f
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	f = p
	goto f
r:
	if 20 < uint32(l2) {
		goto w
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	h = al + l2<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if i == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = an + -1
	Fn2386(m, i)
	a = m.M
	p = i
	goto g
x:
	A = Fn4493(m)
	a = m.M
	if A != 0 {
		f = A
		goto f
	}
	goto e
h:
	z = Fn4590(m, 19637168, l2)
	a = m.M
	if z != 0 {
		p = z
		goto g
	}
	goto e
w:
	if 536870907 < uint32(l2) {
		goto x
	}
	goto h
y:
	e = Q
	goto m
k:
	R = Fn4588(m, 19608672)
	a = m.M
	if R == 0 {
		goto y
	}
	d = R
	goto l
q:
	y = 0
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		c = y
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		c = y
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = y
	goto a
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, f, G, aI, H, aJ, I, aK, J, i, x, aL, K, L, p, N int32
	var O, q, P, Q, R, S, T, aM, U, aN, V, j, y, aO, W, X int32
	var r, Y, Z, s, aa, ab, ac, c, aP, aQ, aR, d, aS, aT, aU, ad int32
	var aV, ae, af, aW, k, aX, aY, ag, ah, e, ai, aZ, aj, z, a0, ak int32
	var al, am, an, a1, ao, a2, ap, a3, aq, ar, as, at, a4, au, av, A int32
	var aw, ax, ay, B, t, az, C, D, a5, aA, a6, aB, g, a7, u, v int32
	var a8, a9, l, ba, aC, w, aD, h, bb, aE, E, F, aF, n, b int32
	var bc, aG, o, bd int64
	_, _, _ = aV, ba, bb
	aH = m.G0
	f = aH - 16
	m.G0 = f
	if l2 == 3 {
		goto f
	}
	G = 3
	aI = Fn4626(m, 16896958, l2, G, G)
	a = m.M
	if aI != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = f + 16
	return b
f:
	H = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = Fn1806(m, aJ, f+12, 4, 23)
	a = m.M
	if I < H {
		b = H
		goto a
	}
	if uint32(I) < 5 {
		goto l
	}
	aK = 0
	J = *(*int32)(unsafe.Add(a, _consts[182]))
	i = Fn3310(m, 16906712)
	a = m.M
	if i != 0 {
		goto m
	}
	R = -1
n:
	if R < 0 {
		b = aK
		goto a
	}
l:
	S = 0
	T = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	U = Fn1806(m, aM, f+8, T, 23)
	a = m.M
	if U < S {
		b = S
		goto a
	}
	if uint32(U) < 5 {
		goto o
	}
	aN = 0
	V = *(*int32)(unsafe.Add(a, _consts[182]))
	j = Fn3310(m, 16906712)
	a = m.M
	if j != 0 {
		goto p
	}
	ac = -1
q:
	if ac < 0 {
		b = aN
		goto a
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&1 != 0 {
		goto r
	}
	aR = m.G0
	d = aR - 16
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	if c != 19619644 {
		goto s
	}
	ad = 16896318
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16788313
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982293
	*(*int32)(unsafe.Add(a, uint32(d))) = 16896958
	aV = Fn4454(m, aS, 16823403, d)
	a = m.M
	m.G0 = d + 16
	b = 0
	goto a
m:
	x = 0
	aL = *(*int32)(unsafe.Add(a, _consts[183]))
	if J != 0 {
		goto u
	}
	K = aL
v:
	L = 0
	p = Fn3700(m, i, K, 1, L, L)
	a = m.M
	if p != 0 {
		goto w
	}
	q = -1
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	R = q
	goto n
w:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		q = x
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		q = x
		goto c
	}
	Fn2323(m, p)
	a = m.M
	q = x
	goto c
u:
	K = J
	goto v
p:
	y = 0
	aO = *(*int32)(unsafe.Add(a, _consts[183]))
	if V != 0 {
		goto x
	}
	W = aO
y:
	X = 0
	r = Fn3700(m, j, W, 1, X, X)
	a = m.M
	if r != 0 {
		goto z
	}
	s = -1
d:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	ac = s
	goto q
z:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		s = y
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		s = y
		goto d
	}
	Fn2323(m, r)
	a = m.M
	s = y
	goto d
x:
	W = V
	goto y
r:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = m.G0
	k = aW - 16
	m.G0 = k
	if c != 0 {
		goto A
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	o = -1
i:
	m.G0 = k + 16
	if -1 < o {
		goto B
	}
	an = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ao == an {
		ap = an
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a2
C:
	if ap != 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a3, 16884796)
	a = m.M
j:
	D = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if aA == D {
		aB = D
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = a6
D:
	if aB != 0 {
		b = D
		goto a
	}
	g = -1
E:
	if 1024 < uint32(g) {
		goto F
	}
	n = g<<4 + 19674560
b:
	b = n
	goto a
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	ad = aU
	goto t
B:
	if 0 <= o {
		goto G
	}
	C = -1
H:
	if C != -1 {
		g = C
		goto E
	}
	goto j
A:
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+84)))
	ag = aY & 16777216
	if ag != 0 {
		e = c
		goto k
	}
	ah = Fn509(m, c)
	a = m.M
	if ah != 0 {
		e = ah
		goto k
	}
	o = -1
	goto i
k:
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(ai) {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_s(aZ * (1 - ai&3))
	ak = 0
J:
	if ag != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	bc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if ak != 0 {
		goto K
	}
	aG = bc
L:
	o = aG
	goto i
I:
	aj = 8
	z = 1
	a0 = Fn1805(m, e, k+aj, aj, z, z, z)
	a = m.M
	ak = int32(uint32(a0) >> 31)
	goto J
K:
	aG = -1
	goto L
G:
	aq = 16
	bd = base.I64_rem_u_s(o, int64(65521))
	ar = base.I32_wrap_i64(bd)
	as = af & 65535
	at = 65521
	a4 = base.I32_rem_u_s(as*ar, at)
	au = int32(uint32(af)>>(uint(aq)%32)) + int32(uint32(ae)>>(uint(aq)%32)) - ar + a4
	av = au + at
	if 131041 < uint32(av) {
		goto M
	}
	A = av
N:
	aw = A << 16
	if 65520 < uint32(A) {
		goto O
	}
	ax = aw
P:
	ay = as + ae&65535
	B = 65520
	if uint32(B) < uint32(ay+B) {
		goto Q
	}
	t = B
R:
	if 65520 < uint32(t) {
		goto S
	}
	az = t
T:
	C = ax | az
	goto H
M:
	A = au + -65521
	goto N
O:
	ax = aw + 983040
	goto P
Q:
	t = ay + -1
	goto R
S:
	az = t + -65521
	goto T
F:
	if 1073741823 < uint32(g) {
		goto U
	}
	a7 = 0
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if v == a7 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = a9 + -1
	Fn2386(m, v)
	a = m.M
	w = v
W:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = g
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(w+aD))) = aD
	n = w
	goto b
U:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto X
	}
	bb = Fn4493(m)
	a = m.M
	n = 0
	goto b
V:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		ba = Fn4493(m)
		a = m.M
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aC + 1
Y:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	w = l
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	aE = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aE + 1
Z:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	E = g
	F = h + 12
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = E & 1073741823
	aF = int32(uint32(E) >> 30)
	if aF != 0 {
		E = aF
		F = F + 4
		goto aa
	}
	n = h
	goto b
}
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, f, O, aR, P, aS, Q, aT, R, i, A, aU, S, T, p, U int32
	var V, q, W, X, Y, Z, aa, aV, ab, aW, ac, j, B, aX, ad, ae int32
	var r, af, ag, s, ah, ai, aj, c, aY, aZ, a0, d, a1, a2, a3, ak int32
	var a4, a5, a6, a7, k, a8, a9, al, am, e, an, ba, ao, C, bb, ap int32
	var aq, ar, as, bc, at, bd, au, be, av, D, E, aw, F, t, u, ax int32
	var ay, az, aA, aB, G, H, v, w, I, aC, aD, aE, aF, aG, aH, J int32
	var bf, aI, bg, aJ, g, bh, x, y, bi, bj, l, bk, aK, z, aL, h int32
	var bl, aM, K, L, aN, n, b int32
	var bm, aO, o, N, aP int64
	_, _, _ = a4, bk, bl
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	if l2 == 3 {
		goto f
	}
	O = 3
	aR = Fn4626(m, 16896974, l2, O, O)
	a = m.M
	if aR != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = f + 16
	return b
f:
	P = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn1806(m, aS, f+12, 4, 23)
	a = m.M
	if Q < P {
		b = P
		goto a
	}
	if uint32(Q) < 5 {
		goto n
	}
	aT = 0
	R = *(*int32)(unsafe.Add(a, _consts[182]))
	i = Fn3310(m, 16906712)
	a = m.M
	if i != 0 {
		goto o
	}
	Y = -1
p:
	if Y < 0 {
		b = aT
		goto a
	}
n:
	Z = 0
	aa = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ab = Fn1806(m, aV, f+8, aa, 23)
	a = m.M
	if ab < Z {
		b = Z
		goto a
	}
	if uint32(ab) < 5 {
		goto q
	}
	aW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[182]))
	j = Fn3310(m, 16906712)
	a = m.M
	if j != 0 {
		goto r
	}
	aj = -1
s:
	if aj < 0 {
		b = aW
		goto a
	}
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 != 0 {
		goto t
	}
	a0 = m.G0
	d = a0 - 16
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c != 19619644 {
		goto u
	}
	ak = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16788313
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982293
	*(*int32)(unsafe.Add(a, uint32(d))) = 16896974
	a4 = Fn4454(m, a1, 16823403, d)
	a = m.M
	m.G0 = d + 16
	b = 0
	goto a
o:
	A = 0
	aU = *(*int32)(unsafe.Add(a, _consts[183]))
	if R != 0 {
		goto w
	}
	S = aU
x:
	T = 0
	p = Fn3700(m, i, S, 1, T, T)
	a = m.M
	if p != 0 {
		goto y
	}
	q = -1
c:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	Y = q
	goto p
y:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		q = A
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		q = A
		goto c
	}
	Fn2323(m, p)
	a = m.M
	q = A
	goto c
w:
	S = R
	goto x
r:
	B = 0
	aX = *(*int32)(unsafe.Add(a, _consts[183]))
	if ac != 0 {
		goto z
	}
	ad = aX
A:
	ae = 0
	r = Fn3700(m, j, ad, 1, ae, ae)
	a = m.M
	if r != 0 {
		goto B
	}
	s = -1
d:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	aj = s
	goto s
B:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		s = B
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		s = B
		goto d
	}
	Fn2323(m, r)
	a = m.M
	s = B
	goto d
z:
	ad = ac
	goto A
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	if c != 0 {
		goto C
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	o = -1
i:
	m.G0 = k + 16
	if -1 < o {
		goto D
	}
	as = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if at == as {
		au = as
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bd
E:
	if au != 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, be, 16884796)
	a = m.M
j:
	J = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if aI == J {
		aJ = J
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = bg
F:
	if aJ != 0 {
		b = J
		goto a
	}
	g = -1
G:
	if 1024 < uint32(g) {
		goto H
	}
	n = g<<4 + 19674560
b:
	b = n
	goto a
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	ak = a3
	goto v
D:
	av = -2147483648
	if o == 0 {
		H = av
		goto k
	}
	N = o
	D = -2147483648
	E = 3
I:
	if N&1 == 0 {
		G = D
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(E&31<<2)+uint32(_consts[184])))
	F = 0
	t = -2147483648
	u = D
J:
	if t&aw == 0 {
		ay = F
		goto K
	}
	ax = F ^ u
	if (t+-1)&aw == 0 {
		G = ax
		goto l
	}
	ay = ax
K:
	az = 1
	aA = int32(uint32(u) >> (uint(az) % 32))
	if u&az != 0 {
		goto L
	}
	aB = aA
M:
	F = ay
	t = int32(uint32(t) >> 1)
	u = aB
	goto J
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+84)))
	al = a9 & 16777216
	if al != 0 {
		e = c
		goto m
	}
	am = Fn509(m, c)
	a = m.M
	if am != 0 {
		e = am
		goto m
	}
	o = -1
	goto i
m:
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(an) {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_s(ba * (1 - an&3))
	ap = 0
O:
	if al != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	bm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if ap != 0 {
		goto P
	}
	aO = bm
Q:
	o = aO
	goto i
N:
	ao = 8
	C = 1
	bb = Fn1805(m, e, k+ao, ao, C, C, C)
	a = m.M
	ap = int32(uint32(bb) >> 31)
	goto O
P:
	aO = -1
	goto Q
R:
	if aH != -1 {
		g = aH
		goto G
	}
	goto j
k:
	v = a6
	w = av
	I = 0
S:
	if w&H == 0 {
		aD = I
		goto T
	}
	aC = I ^ v
	if (w+-1)&H == 0 {
		goto U
	}
	aD = aC
T:
	aE = 1
	aF = int32(uint32(v) >> (uint(aE) % 32))
	if v&aE != 0 {
		goto V
	}
	aG = aF
W:
	v = aG
	w = int32(uint32(w) >> 1)
	I = aD
	goto S
X:
	H = G
	goto k
l:
	aP = N >> 1
	if aP != 0 {
		N = aP
		D = G
		E = E + 1
		goto I
	}
	goto X
L:
	aB = aA ^ -306674912
	goto M
U:
	aH = aC ^ a5
	goto R
V:
	aG = aF ^ -306674912
	goto W
H:
	if 1073741823 < uint32(g) {
		goto Y
	}
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	if y == bh {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bj + -1
	Fn2386(m, y)
	a = m.M
	z = y
aa:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = g
	aL = 8
	*(*int32)(unsafe.Add(a, uint32(z+aL))) = aL
	n = z
	goto b
Y:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto ab
	}
	bl = Fn4493(m)
	a = m.M
	n = 0
	goto b
Z:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		bk = Fn4493(m)
		a = m.M
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	aK = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aK + 1
ac:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	z = l
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aM + 1
ad:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	K = g
	L = h + 12
ae:
	*(*int32)(unsafe.Add(a, uint32(L))) = K & 1073741823
	aN = int32(uint32(K) >> 30)
	if aN != 0 {
		K = aN
		L = L + 4
		goto ae
	}
	n = h
	goto b
}
func Fn5966(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, D, E, p, F, d, q, r, s, i, G, t, u, k int32
	var e, v, H, I, J, l, w, x, f, y, b, K, g, L, z, N int32
	var j, A, B, C, h int32
	var O, P, Q, R, S, T int64
	_, _ = I, N
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 16808106
	o = Fn9540(m, n)
	a = m.M
	if -1 < o {
		goto h
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, E, 16876201)
	a = m.M
	d = D
i:
	if d == 0 {
		goto j
	}
	q = Fn4741(m, d)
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
	if q != 0 {
		e = q
		goto c
	}
j:
	i = Fn3310(m, 16808106)
	a = m.M
	if i != 0 {
		goto k
	}
	k = 0
l:
	if k != 0 {
		e = k
		goto c
	}
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if v == 19619052 {
		goto d
	}
	H = Fn2866(m, v, 19619052)
	a = m.M
	if H != 0 {
		goto d
	}
	I = Fn4492(m)
	a = m.M
	l = 0
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	f = 0
	if l == f {
		h = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if y == 0 {
		h = f
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2575(m, 44)
	a = m.M
	if b == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	g = Fn2589(m, 24)
	a = m.M
	if g != 0 {
		goto o
	}
	Fn2578(m, b)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn1228(m, L)
	a = m.M
	if z != 0 {
		j = z
		goto f
	}
	h = f
a:
	return h
h:
	p = 0
	F = Fn3308(m, n, o, 1, p, p)
	a = m.M
	d = F
	goto i
k:
	G = Fn4799(m, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	k = G
	goto l
d:
	J = *(*int32)(unsafe.Add(a, uint32(e+12)))
	l = J
	goto m
f:
	A = Fn2167(m, j, 284)
	a = m.M
	if A != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		h = f
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		h = f
		goto a
	}
	Fn2323(m, j)
	a = m.M
	return 0
o:
	N = Fn2326(m, g, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	j = g
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 1
	h = A
	goto a
}
func Fn5995(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, ae, af, k, l, ag, ah, g, ai, B, n, r, C, D, s, o int32
	var t, b, E, F, aj, ak, G, al, e, H, I, J, h, am, K, L int32
	var u, N, O, v, f, P, an, ao, ap, w, Q, i, aq, R, S, j int32
	var T, U, ar, p, V, W, X, Y, x, y, Z, aa, z, c int32
	var d, ab, ac, A, ad int64
	_, _ = ai, ao
	q = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int64)(unsafe.Add(a, uint32(ae)))
	if 1029 < uint64(d+5) {
		goto l
	}
	b = base.I32_wrap_i64(d)<<4 + 19674560
b:
	if b == 0 {
		c = q
		goto a
	}
	E = 16816345
	F = Fn9540(m, E)
	a = m.M
	if -1 < F {
		goto m
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ak, 16876201)
	a = m.M
	e = aj
n:
	if e == 0 {
		goto o
	}
	H = Fn4741(m, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if H != 0 {
		f = H
		goto e
	}
o:
	h = Fn3310(m, 16816345)
	a = m.M
	if h != 0 {
		goto p
	}
	u = 0
q:
	if u != 0 {
		f = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = q
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	v = 0
	if O == v {
		z = v
		goto c
	}
	c = v
a:
	return c
l:
	if 2147483646 < uint64(d+1073741823) {
		goto r
	}
	af = 0
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if l == af {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))) = ah + -1
	Fn2386(m, l)
	a = m.M
	n = l
t:
	r = base.I32_wrap_i64(d)
	C = r >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = r ^ C - C
	D = 8
	*(*int32)(unsafe.Add(a, uint32(n+D))) = int32(uint32(r)>>30)&2 | D
	b = n
	goto b
r:
	ab = d >> 63
	ac = d ^ ab - ab
	if uint64(ac) < 1152921504606846976 {
		goto u
	}
	s = 3
v:
	o = Fn1781(m, s)
	a = m.M
	if o != 0 {
		goto w
	}
	b = 0
	goto b
s:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		ai = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = B + 1
x:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = s<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	t = o + 12
	A = ac
y:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(A) & 1073741823
	ad = int64(uint64(A) >> 30)
	if ad != 0 {
		t = t + 4
		A = ad
		goto y
	}
	b = o
	goto b
u:
	s = 2
	goto v
c:
	Fn2323(m, b)
	a = m.M
	c = z
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if P == 19619052 {
		goto f
	}
	an = Fn2866(m, P, 19619052)
	a = m.M
	if an != 0 {
		goto f
	}
	ao = Fn4492(m)
	a = m.M
	w = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q != 0 {
		p = Q
		goto g
	}
	i = Fn3310(m, 16816359)
	a = m.M
	if i != 0 {
		goto A
	}
	j = 0
B:
	if j != 0 {
		goto C
	}
	p = 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	if p != 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = q
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	x = 0
	if Y == x {
		z = x
		goto c
	}
	c = x
	goto a
m:
	G = 0
	al = Fn3308(m, E, F, 1, G, G)
	a = m.M
	e = al
	goto n
p:
	am = Fn4799(m, h)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	u = am
	goto q
f:
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	w = ap
	goto z
C:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	p = ar
	goto g
A:
	aq = Fn4799(m, i)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	j = aq
	goto B
D:
	y = Fn903(m, p, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = y
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = y
		goto a
	}
	z = y
	goto c
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, h, s, t, u, v, e, w, x, c, g int32
	var i, y, z, A, j, B, C, D, k, E, l, F, d, f int32
	_, _, _ = r, u, x
	n = m.G0
	b = n - 32
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
c:
	f = 0
b:
	m.G0 = b + 32
	return f
d:
	if l2 == 19619644 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = -1
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		q = *(*int32)(unsafe.Add(a, _consts[6]))
		r = Fn4454(m, q, 16953272, b)
		a = m.M
		f = -1
		goto b
	}
	h = -1
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&16 != 0 {
		goto e
	}
	u = Fn4492(m)
	a = m.M
	e = -1
f:
	if e < 0 {
		f = h
		goto b
	}
	if e == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4454(m, w, 16918864, b+16)
	a = m.M
	f = h
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = v
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	g = c & 32
	switch int32(uint32(c)>>2)&7 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if g == 0 {
		goto j
	}
	if c&64 != 0 {
		goto k
	}
	k = 28
l:
	l = l2 + k
m:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	d = F
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
i:
	if g == 0 {
		goto n
	}
	if c&64 != 0 {
		goto o
	}
	j = 28
p:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	d = B
	goto a
h:
	if g == 0 {
		goto q
	}
	if c&64 != 0 {
		goto r
	}
	i = 28
s:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	d = y
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	d = A
	goto a
r:
	i = 20
	goto s
n:
	C = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	d = D
	goto a
o:
	j = 20
	goto p
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	l = E
	goto m
k:
	k = 20
	goto l
}
func Fn6146(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, b, c, j, k, l, d, n, o, p, e, q, r int32
	var s, f, t, u, v, g, w, x, y, h, z, A int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19619052 {
		goto g
	}
	B = Fn2866(m, i, 19619052)
	a = m.M
	if B != 0 {
		goto g
	}
	C = Fn4492(m)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
	a = m.M
f:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = D
	goto h
}
func Fn6247(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, n, F, G, o, H, b, I, J, p, q, h, d, i, r int32
	var s, K, t, u, j, v, w, x, y, z, A, B, C, D, k, E int32
	var e, f, c int32
	g = -1
	l = 16845576
	n = Fn9540(m, l)
	a = m.M
	if g < n {
		goto f
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, G, 16876201)
	a = m.M
	b = F
g:
	if b == 0 {
		c = g
		goto a
	}
	I = Fn2354(m, l0, 16943086, b)
	a = m.M
	if I < 0 {
		goto h
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[185]))
	if p == J {
		goto c
	}
	q = p
	h = 19861840
i:
	d = Fn2348(m, l0, q)
	a = m.M
	if d != 0 {
		goto j
	}
	i = -1
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = i
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		e = i
		f = b
		goto b
	}
	c = i
a:
	return c
f:
	o = 0
	H = Fn3308(m, l, n, 1, o, o)
	a = m.M
	b = H
	goto g
b:
	Fn2323(m, f)
	a = m.M
	c = e
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = g
		goto a
	}
	k = -1
	E = D + k
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		c = k
		goto a
	}
	e = k
	f = b
	goto b
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto k
	}
	return 0
j:
	K = Fn2354(m, d, 16943095, b)
	a = m.M
	if -1 < K {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	j = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = j
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		e = j
		f = d
		goto b
	}
	c = j
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z != 0 {
		q = z
		h = h + 16
		goto i
	}
	goto c
k:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = 0
	if B != 0 {
		c = C
		goto a
	}
	e = C
	f = b
	goto b
}
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, b, ba, bb, bc, bd, s, be, n, bf, V, t, bg, W, bh, u int32
	var v, w, X, Y, bi, Z, aa, bj, f, ab, ac, ad, ae, af, g, ag int32
	var ah, bk, o, ai, bl, bm, bn, x, y, aj, ak, z, al, am, bo, an int32
	var ao, ap, bp, bq, A, B, C, aq, ar, br, as, at, p, bs, D, k int32
	var au, av, aw, E, F, G, ax, ay, bt, az, aA, H, I, aB, J, K int32
	var aC, bu, aD, aE, c, e, bv, aF, l, aG, aH, aI, d, aJ, bw, bx int32
	var h, aK, aL, aM, by, bz, L, bA, i, aN, bB, aO, bC, bD, N, bE int32
	var q, bF, aP, bG, aQ, aR, O, aS, aT, bH, bI, bJ, aU, bK, bL, aV int32
	var P, aW, aX, bM, bN, bO, bP, aY, bQ, Q, bR, bS, r, bT, aZ, bU int32
	var a0, a1, R, a2, a3, bV, bW, bX, a4, bY, bZ, a5, S, a6, a7, b0 int32
	var b1, b2, b3, a8, b4, T, j, U int32
	_, _ = bI, bW
	a9 = m.G0
	b = a9 - 48
	m.G0 = b
	ba = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 4 < ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4467(m, bb, 16981507)
	a = m.M
	U = -1
d:
	m.G0 = b + 48
	return U
n:
	bc = Fn524(m, l2, b+4, 284)
	a = m.M
	if bc != 0 {
		U = -1
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd != 0 {
		goto o
	}
	s = 0
	be = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if be != 0 {
		c = s
		goto a
	}
	switch int32(0) {
	case 0:
		goto p
	default:
		c = s
	case 2:
		goto q
	case 5:
		goto r
	}
a:
	e = c
b:
	if e != 0 {
		goto s
	}
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4467(m, bv, 16846790)
	a = m.M
e:
	j = -1
c:
	Fn519(m, b+4)
	a = m.M
	U = j
	goto d
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if aF == 0 {
		goto t
	}
	l = Fn903(m, aF, l2)
	a = m.M
	if l == 0 {
		goto e
	}
	aG = Fn2345(m, l)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	switch aG + 1 {
	case 0:
		j = aG
		goto c
	case 1:
		goto u
	default:
	}
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bw == 0 {
		goto v
	}
	bx = m.G0
	h = bx - 16
	m.G0 = h
	aK = -1
	if d < 0 {
		L = aK
		goto g
	}
	if 255 < uint32(d) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(d)
	aL = 2
	aM = 67
x:
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(aM)
	by = Fn6284(m, l1, h+7, aL, aJ, d, l2)
	a = m.M
	if by < 0 {
		L = aK
		goto g
	}
	bz = Fn6285(m, l1, l2)
	a = m.M
	L = bz
g:
	m.G0 = h + 16
	j = L
	goto c
p:
	p = 1
	bs = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bs == 0 {
		c = p
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if D == 0 {
		c = p
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if k+-1 < 0 {
		c = p
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+32)))
	av = k<<2 + -4
	aw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	E = aw
	F = au + av
	G = D + av
	ax = k
y:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if ay < 2 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if bt != E {
		goto A
	}
z:
	az = -4
	aA = ax + -1
	if 0 < aA {
		E = ay * E
		F = F + az
		G = G + az
		ax = aA
		goto y
	}
	c = p
	goto a
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bj != 0 {
		goto B
	}
	e = 1
	goto b
q:
	n = 1
	bf = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bf == 0 {
		c = n
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if V == 0 {
		c = n
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if t+-1 < 0 {
		c = n
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = t<<2 + -4
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	u = bh
	v = bg + W
	w = V + W
	X = t
C:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y < 2 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if bi != u {
		e = 0
		goto b
	}
D:
	Z = -4
	aa = X + -1
	if 0 < aa {
		u = Y * u
		v = v + Z
		w = w + Z
		X = aa
		goto C
	}
	c = n
	goto a
B:
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ab != 0 {
		goto E
	}
	if f < 2 {
		c = 1
		goto a
	}
	ac = f & 3
	ad = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ae = 0
	if uint32(f) < 4 {
		aj = ae
		ak = ae
		goto F
	}
	af = 0
	g = ad
	ag = af
	ah = af
G:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 1
	ai = 4
	bl = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(g+12)))
	x = ag + base.B2i32(o < bk) + base.B2i32(o < bl) + base.B2i32(o < bm) + base.B2i32(o < bn)
	y = ah + ai
	if f&2147483644 != y {
		g = g + 16
		ag = x
		ah = y
		goto G
	}
	if ac == 0 {
		ap = x
		goto H
	}
	aj = x
	ak = y
F:
	z = ad + ak<<2
	al = ac
	am = aj
I:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	an = am + base.B2i32(1 < bo)
	ao = al + -1
	if ao != 0 {
		z = z + 4
		al = ao
		am = an
		goto I
	}
	ap = an
H:
	e = base.B2i32(ap < 2)
	goto b
E:
	if !(1 <= f) {
		e = 1
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = bq
	B = bp
	C = ab
	aq = f
J:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if ar < 2 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if br != A {
		c = s
		goto a
	}
K:
	as = 4
	at = aq + -1
	if at != 0 {
		A = ar * A
		B = B + as
		C = C + as
		aq = at
		goto J
	}
	e = 1
	goto b
A:
	H = 1
	if k < H {
		c = H
		goto a
	}
	I = D
	aB = k
	J = au
	K = aw
L:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if aC < 2 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if bu == K {
		goto h
	}
	e = 0
	goto b
M:
	c = H
	goto a
h:
	aD = 4
	aE = aB + -1
	if aE != 0 {
		I = I + aD
		aB = aE
		J = J + aD
		K = aC * K
		goto L
	}
	goto M
u:
	bE = 151
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bE)
	q = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bF != 0 {
		goto N
	}
	aR = 0
	O = q
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aT = aS + O
	bH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aT <= bH {
		goto i
	}
	if aS < 1073741823-O {
		goto P
	}
	bI = Fn4493(m)
	a = m.M
	Q = -1
j:
	if Q <= -1 {
		j = -1
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bR == 0 {
		goto Q
	}
	bS = 152
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bS)
	r = 1
	bT = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bT != 0 {
		goto R
	}
	a1 = 0
	R = r
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a3 = a2 + R
	bV = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if a3 <= bV {
		goto k
	}
	if a2 < 1073741823-R {
		goto T
	}
	bW = Fn4493(m)
	a = m.M
	T = -1
l:
	if T < 0 {
		goto e
	}
Q:
	j = 0
	goto c
v:
	bA = m.G0
	i = bA - 16
	m.G0 = i
	aN = -1
	if d < 0 {
		N = aN
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	bB = 150
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bB)
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aO
	bC = Fn6284(m, l1, i+7, 9, aJ, d, l2)
	a = m.M
	if bC < aO {
		N = aN
		goto m
	}
	bD = Fn6285(m, l1, l2)
	a = m.M
	N = bD
m:
	m.G0 = i + 16
	j = N
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	aL = 5
	aM = 66
	goto x
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bG = base.B2i32(aP == -1)
	if aP == -1 {
		goto U
	}
	aQ = q
V:
	aR = bG
	O = aQ
	goto O
U:
	aQ = 10
	goto V
i:
	bL = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aV = bL + 16
	if aR == 0 {
		goto W
	}
	P = l1 + 36
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aW
	aX = aV + aW
	bM = -2
	*(*uint8)(unsafe.Add(a, uint32(aX)+8)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(aX))) = -72340172838076674
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bN + 9
W:
	bO = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(aV+bO))) = uint8(bP)
	aY = l1 + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + q
	Q = q
	goto j
P:
	bJ = base.I32_div_s(aT, int32(2))
	aU = bJ * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aU
	bK = Fn817(m, l1+32, aU)
	a = m.M
	if 0 <= bK {
		goto i
	}
	Q = -1
	goto j
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bU = base.B2i32(aZ == -1)
	if aZ == -1 {
		goto X
	}
	a0 = r
Y:
	a1 = bU
	R = a0
	goto S
X:
	a0 = 10
	goto Y
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a5 = bZ + 16
	if a1 == 0 {
		goto Z
	}
	S = l1 + 36
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = a6
	a7 = a5 + a6
	b0 = -2
	*(*uint8)(unsafe.Add(a, uint32(a7)+8)) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(a7))) = -72340172838076674
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b1 + 9
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	*(*uint8)(unsafe.Add(a, uint32(a5+b2))) = uint8(b3)
	a8 = l1 + 36
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = b4 + r
	T = r
	goto l
T:
	bX = base.I32_div_s(a3, int32(2))
	a4 = bX * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = a4
	bY = Fn817(m, l1+32, a4)
	a = m.M
	if 0 <= bY {
		goto k
	}
	T = -1
	goto l
}
func Fn6323(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, g, i, j, Y, Z, v, e, w, x, y, z, A, l, B int32
	var aa, C, ab, f, n, ac, D, E, F, o, G, H, ad, I, p, ae int32
	var c, J, q, af, b, k, ag, ah, ai, d, K, L, r, aj, ak, al int32
	var N, O, am, s, P, Q, R, S, an, t, T, u, U, V, h int32
	W = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == W {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = Z + -1
	Fn2386(m, j)
	a = m.M
	e = j
j:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	B = e + -4
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | aa&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = w
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = w
	C = x + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	f = e
k:
	if f != 0 {
		goto l
	}
	h = 0
a:
	m.G0 = g + 16
	return h
l:
	n = 8
	ac = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	E = D + n
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto d
	}
	o = 4
	G = F
	H = 0
m:
	ad = *(*int32)(unsafe.Add(a, uint32(D+12)))
	I = ad + o
	p = *(*int32)(unsafe.Add(a, uint32(I+-4)))
	if p == 0 {
		t = G
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	c = Fn1785(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	J = 16963162
	q = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	k = Fn5126(m, J, q)
	a = m.M
	if k < q {
		d = q
		goto c
	}
	if k != 0 {
		goto n
	}
	d = 19619644
c:
	m.G0 = b + 16
	if d != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		h = u
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		h = u
		goto a
	}
	Fn2323(m, f)
	a = m.M
	h = u
	goto a
i:
	v = Fn4588(m, 19611248)
	a = m.M
	if v != 0 {
		e = v
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	f = 0
	goto k
d:
	h = f
	goto a
e:
	T = H + 1
	if uint32(T) < uint32(t) {
		o = o + 8
		G = t
		H = T
		goto m
	}
	goto d
o:
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aj&32 != 0 {
		goto p
	}
	if r == 19614240 {
		goto q
	}
	ak = Fn2866(m, r, 19614240)
	a = m.M
	if ak == 0 {
		goto r
	}
q:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, al, 16789825)
	a = m.M
	s = -1
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if s < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	t = an
	goto e
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if k == 1 {
		ah = Fn5127(m, b+8, b+4)
		a = m.M
		d = ah
		goto c
	}
	ai = Fn5128(m, b+8, b+4, 0, k)
	a = m.M
	d = ai
	goto c
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	am = Fn1946(m, f, c, d)
	a = m.M
	s = am
	goto f
r:
	Fn4503(m, 16937485, 2799)
	a = m.M
	s = -1
	goto f
}
func Fn6394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, q, d, e, r, N, f, O, h, P, s, t, i, u, v, Q int32
	var j, R, w, S, T, U, V, k, W, X, Y, l, Z, x, aa, ab int32
	var n, y, b, ac, z, A, B, C, o, D, ad, E, ae, g, af, F int32
	var G, ag, H, ah, ai, aj, p, I, J, K, c int32
	_, _, _ = V, ab, aj
	L = m.G0
	q = 16
	d = L - q
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = 19864640
	N = m.G0
	f = N - q
	m.G0 = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if O&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if P == r {
		k = h
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+172)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if t < 2 {
		goto b
	}
	i = s + 20
	u = t + -1
g:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if Q&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(v+448)))
	if j == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if R == r {
		k = j
		goto c
	}
d:
	w = u + -1
	if w != 0 {
		i = i + 4
		u = w
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4454(m, U, 16899538, f)
	a = m.M
	k = T
c:
	m.G0 = f + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if W != 0 {
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4467(m, Y, 16923935)
	a = m.M
	c = X
a:
	m.G0 = d + 16
	return c
h:
	l = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		x = 0
		aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
		ab = Fn4454(m, aa, 16984288, x)
		a = m.M
		c = x
		goto a
	}
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	b = Fn2863(m, y, n)
	a = m.M
	if b == n {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y+85))))
	if ac&64 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	D = b + -4
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ad&3
	E = z + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = o
e:
	if b == 0 {
		c = n
		goto a
	}
	g = 0
	af = Fn524(m, l1, b+12, g)
	a = m.M
	if -1 < af {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = g
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = base.I32_rem_s(ag, H)
	if ah == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	aj = Fn4454(m, ai, 16817167, d)
	a = m.M
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = p
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		c = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = p
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < K {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	c = b
	goto a
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, X, b, Y, Z, aa, ab, x, ac, ad, y, ae, e, af, ag, ah int32
	var z, ai, aj, d, ak, al, am, n, an, A, B, C, D, ao, r, s int32
	var E, ap, o, F, G, aq, H, p, I, J, K, ar, L, as, N, f int32
	var g, O, at, c, au, av, aw, ax, ay, P, i, Q, az, aA, R, aB int32
	var aC, t, aD, aE, u, S, j, q, v, aF, aG, aH, aI, T, aJ, aK int32
	var h, aL, k, U, V, W, aM int32
	var l int64
	_, _, _, _, _ = ai, aA, aE, aG, aK
	w = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	if 2 < l2 {
		goto h
	}
	Y = Fn4626(m, 16851064, l2, 3, 2147483647)
	a = m.M
	if Y == 0 {
		goto b
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = Fn6392(m, Z, aa, b+44)
	a = m.M
	if ab == 0 {
		goto b
	}
	x = l1 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = Fn524(m, ac, b, 1)
	a = m.M
	if -1 < ad {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	if y != 19619644 {
		goto j
	}
	z = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16798012
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16851064
	ai = Fn4454(m, af, 16823403, e)
	a = m.M
	m.G0 = e + 16
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = aL
	U = 0
l:
	if k == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aM == 0 {
		goto m
	}
	Fn519(m, b)
	a = m.M
m:
	m.G0 = b + 48
	return U
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = Fn509(m, aj)
	a = m.M
	if d == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	H = -1
p:
	p = H
f:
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
	if p != -1 {
		f = p
		goto q
	}
n:
	K = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if L == K {
		N = K
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = as
r:
	if N != 0 {
		goto b
	}
	f = -1
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = l2 + -3
	at = m.G0
	c = at - 64
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	av = Fn2907(m, au, 19864640)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aw != 0 {
		goto s
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn4467(m, ay, 16923935)
	a = m.M
	h = ax
a:
	m.G0 = c + 64
	k = g
	U = h
	goto l
j:
	ag = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	z = ah
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&1 == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, am, 16928100)
		a = m.M
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(n)) {
		an = *(*int32)(unsafe.Add(a, uint32(d+12)))
		p = an * (1 - n&3)
		goto f
	}
	A = 3
	B = int32(uint32(n) >> (uint(A) % 32))
	C = n & A
	D = B<<2 + d
	ao = *(*int32)(unsafe.Add(a, uint32(D+8)))
	r = ao
	s = D + 4
	E = B + -1
t:
	if 3 < uint32(r) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	o = ap | r<<30
	F = E + -1
	if 0 < F {
		r = o
		s = s + -4
		E = F
		goto t
	}
	if o < 0 {
		goto u
	}
	p = o * (1 - C)
	goto f
d:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aq, 16800745)
	a = m.M
	goto e
u:
	if uint32(C) < 2 {
		goto d
	}
	G = -2147483648
	if o == G {
		H = G
		goto p
	}
	goto d
s:
	P = 12
	i = *(*int32)(unsafe.Add(a, uint32(av+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g+P)))
	if O != Q {
		az = *(*int32)(unsafe.Add(a, uint32(i+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
		aA = Fn4454(m, az, 17013864, c+48)
		a = m.M
		h = 0
		goto a
	}
	if f < 0 {
		goto v
	}
	R = 8
	aB = *(*int32)(unsafe.Add(a, uint32(g+R)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+R)))
	j = f
	q = aB
	v = aC
w:
	if q <= v-j {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q + j
	aG = Fn4454(m, aF, 17014391, c+32)
	a = m.M
	h = 0
	goto a
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aK = Fn4454(m, aJ, 16846893, c+16)
	a = m.M
	h = 0
	goto a
v:
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(t+f < 1) {
		aD = *(*int32)(unsafe.Add(a, uint32(i+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(c))) = t
		aE = Fn4454(m, aD, 16914741, c)
		a = m.M
		h = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	S = u + f
	if S <= -1 {
		goto y
	}
	j = S
	q = t
	v = u
	goto w
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = Fn6403(m, g, l1+12, aH+j, i)
	a = m.M
	if aI != 0 {
		goto z
	}
	T = 19619644
A:
	h = T
	goto a
z:
	T = 0
	goto A
}
func Fn6505(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var k, s, b, z, A, d, B, C, e, D, E, c, l, n, o, F int32
	var G, f, g, h, i, j, t, p, H, I, J, u, q, K, r, v int32
	var w, x, y int32
	var L, N, O int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	s = k << 2
	b = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	if uint32(k) < 3 {
		d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
		if k != 2 {
			e = d
		} else {
			if l1&3 != 0 {
				e = d
			} else {
				B = base.I32_rem_u_s(l1, int32(100))
				if B == 0 {
					C = base.I32_rem_u_s(l1, int32(400))
					if C != 0 {
						e = d
					} else {
						e = d + 1
					}
				} else {
					e = d + 1
				}
			}
		}
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
		f = b
		g = b
		h = e
		i = D
		j = E
	} else {
		if l1&3 != 0 {
			c = b
		} else {
			z = base.I32_rem_u_s(l1, int32(100))
			if z == 0 {
				A = base.I32_rem_u_s(l1, int32(400))
				if A != 0 {
					c = b
				} else {
					c = b + 1
				}
			} else {
				c = b + 1
			}
		}
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[187]))))
		if l1&3 != 0 {
			f = c
			g = b
			h = o
			i = l
			j = n
		} else {
			F = base.I32_rem_u_s(l1, int32(100))
			if F == 0 {
				G = base.I32_rem_u_s(l1, int32(400))
				if G != 0 {
					f = c
					g = b
					h = o
					i = l
					j = n
				} else {
					f = c
					g = b + 1
					h = o
					i = l
					j = n
				}
			} else {
				f = c
				g = b + 1
				h = o
				i = l
				j = n
			}
		}
	}
	t = -1
	p = l1 + t
	H = base.I32_div_s(p, int32(4))
	I = base.I32_div_s(p, int32(-100))
	J = base.I32_div_s(p, int32(400))
	u = p*365 + H + I + J
	q = 7
	K = base.I32_rem_s(u+f+q, q)
	r = base.I32_rem_s(base.I32_extend16_s(base.I32_extend8_s(j)+(K^t)), q)
	if r < 0 {
		v = r + q
	} else {
		v = r
	}
	w = v + i*7
	x = w + -6
	if h&255 < base.I32_extend8_s(x) {
		y = w + -13
	} else {
		y = x
	}
	L = int64(*(*int16)(unsafe.Add(a, uint32(l0+8))))
	N = int64(*(*int8)(unsafe.Add(a, uint32(l0+10))))
	O = int64(*(*int8)(unsafe.Add(a, uint32(l0+11))))
	return base.I64_extend_i32_s(u+base.I32_extend8_s(y)+g+-719163)*86400 + L*3600 + N*60 + O
}
func Fn6551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, v, w, j, x, k, y, l, z, n, A, o, B, p, C, q int32
	var r, D, E, F, G, H, I, e, h, J, K, f, L, s, b, t int32
	var N, O int32
	var c, d, g, u float64
	_ = E
	if l1 == 2 {
		goto e
	}
	i = 2
	v = Fn4626(m, l3, l1, i, i)
	a = m.M
	if v == 0 {
		return 0
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn1450(m, w)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto f
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if k == j {
		l = j
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = y
g:
	if l != 0 {
		return 0
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = Fn1450(m, z)
	a = m.M
	if base.F64_ne(d, float64(-1)) != 0 {
		goto h
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == n {
		p = n
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
i:
	if p != 0 {
		return 0
	}
h:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = C
	g = m.T0[l2].(func(*base.Module, float64, float64) float64)(m, c, d)
	a = m.M
	if base.F64_eq(g, g) != 0 {
		goto j
	}
	if base.F64_ne(c, c)|base.F64_ne(d, d) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 18
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, O, 16838176)
	a = m.M
	return N
b:
	I = 0
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	if h == I {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = K + -1
	b = h
c:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = g
	t = b
m:
	return t
d:
	if base.F64_lt(u, float64(1.5)) != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, H, 16838435)
	a = m.M
	return G
a:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = F
	goto b
j:
	u = base.F64_abs(g)
	if base.F64_ne(u, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 68
	goto d
n:
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	switch q {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto o
	case 18:
		goto k
	default:
	}
	if q == 68 {
		goto d
	}
o:
	r = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn4495(m, D, r, r)
	a = m.M
	return 0
l:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		L = Fn4493(m)
		a = m.M
		t = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19603868
	s = *(*int32)(unsafe.Add(a, _consts[189]))
	if 1073741823 < s {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = s + 1
	b = f
	goto c
}
func Fn6732(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, b, c, j, k, l, d, n, o, p, e, q, r int32
	var s, f, t, u, v, g, w, x, y, h, z, A int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19619052 {
		goto g
	}
	B = Fn2866(m, i, 19619052)
	a = m.M
	if B != 0 {
		goto g
	}
	C = Fn4492(m)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
	a = m.M
f:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = D
	goto h
}
func Fn6941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, q, V, r, s, W, X, Y, t, u, i, v, w, Z, x int32
	var aa, y, ab, ac, z, ad, A, j, ae, af, k, l, B, e, f, ag int32
	var ah, C, b, D, E, F, ai, G, H, I, J, K, n, L, aj, N int32
	var ak, g, o, O, P, Q, R, al, S, p, T, U, h int32
	c = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto h
	}
	q = 19619644
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if V == q {
		h = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
a:
	h = 19619644
c:
	return h
h:
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if s != 19575216 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W != 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X != 19575216 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Y != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = Fn816(m, c, t+1)
	a = m.M
	if -1 < u {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	if u < 0 {
		h = 0
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	*(*uint8)(unsafe.Add(a, uint32(Z+t+x))) = uint8(aa)
	goto a
b:
	l = 2
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	if f == B {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = ah + -1
	Fn2386(m, f)
	a = m.M
	b = f
l:
	D = Fn2580(m, l, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if D != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	ai = Fn4493(m)
	a = m.M
	G = ai
n:
	g = G
o:
	if g != 0 {
		goto p
	}
	return 0
j:
	if s != 19608672 {
		goto b
	}
	y = 0
	if l1 == y {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if ac&33554432 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = d + 8
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad <= j {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = j + 1
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ae+j<<2))) = l1
	k = 0
g:
	if 0 <= k {
		goto a
	}
	h = y
	goto c
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	k = -1
	goto g
r:
	af = Fn1700(m, d, l1)
	a = m.M
	k = af
	goto g
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
s:
	P = g + 12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		S = Q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	S = al
t:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
	goto a
m:
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	n = b + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	L = b + -4
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aj&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	N = H + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	g = b
	goto o
k:
	C = Fn4588(m, 19608672)
	a = m.M
	if C == 0 {
		G = B
		goto n
	}
	b = C
	goto l
}
func Fn7008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, f, at, x, au, y, av, z, c, A, n, aw, d, o, ax, ay int32
	var az, B, C, j, g, aA, D, E, aB, F, aC, G, H, aD, I, J int32
	var K, aE, aF, b, p, q, aG, aH, e, h, L, aI, N, O, aJ, aK int32
	var aL, P, Q, aM, aN, R, aO, S, aP, r, s, T, U, V, W, aQ int32
	var X, t, Y, Z, k, aa, ab, aR, i, ac, ad, ae, aS, af, aT, ag int32
	var ah, u, aU, ai, v, aj, l, ak, al, am, an, w, aV, ao, aW, ap int32
	var aX, aY, aZ, a0, a1, a2, a3, aq, ar int32
	_, _ = aD, aE
	as = m.G0
	f = as - 128
	m.G0 = f
	if l2 < 2 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if at != 38 {
		goto a
	}
	x = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if y == x {
		z = x
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = av
j:
	if z != 0 {
		goto a
	}
	c = Fn3308(m, l1+1, l2+-2, 0, 16795051, 0)
	a = m.M
	if c == 0 {
		goto a
	}
	A = 16
	n = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	aw = m.G0
	d = aw - A
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 19614240 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if ax&536870912 != 0 {
		goto f
	}
	ay = Fn2866(m, o, 19614240)
	a = m.M
	if ay != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	b = 0
c:
	m.G0 = d + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(p+60)))
	if aG != aH {
		goto l
	}
	e = q + 24
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h != 0 {
		goto m
	}
	L = 19619644
	aI = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aI == L {
		k = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
d:
	k = 19619644
g:
	aa = k
o:
	i = aa
p:
	if i == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	m.G0 = f + 128
	return
f:
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 19646544 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B != -1 {
		K = B
		goto h
	}
q:
	C = Fn2347(m, c)
	a = m.M
	if C != -1 {
		K = C
		goto h
	}
	j = 0
	g = Fn4477(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	if aA == D {
		goto r
	}
	Fn4456(m, g)
	a = m.M
	b = j
	goto c
h:
	aE = Fn1934(m, n, c, K, d+12)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = aF
	goto c
r:
	E = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if E != 19614240 {
		goto s
	}
	G = 17017318
	H = D
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	aD = Fn4454(m, H, G, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		b = j
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		b = j
		goto c
	}
	Fn2323(m, g)
	a = m.M
	b = j
	goto c
s:
	aB = Fn2866(m, E, 19614240)
	a = m.M
	if aB != 0 {
		goto u
	}
	F = 17017359
v:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	G = F
	H = aC
	goto t
u:
	F = 17017318
	goto v
k:
	ae = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if af == ae {
		ag = ae
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aT
w:
	if ag != 0 {
		goto b
	}
	base.MemoryCopy(m, f, int32(17581440), int32(128))
	ah = 100
	if uint32(l2) < uint32(ah) {
		goto x
	}
	u = ah
y:
	aU = Fn9540(m, f)
	a = m.M
	ai = f + aU
	if u == 0 {
		w = ai
		goto i
	}
	v = l1
	aj = u
	l = ai
z:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak == 0 {
		w = l
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ak)
	al = 1
	am = l + al
	an = aj + -1
	if an != 0 {
		v = v + al
		aj = an
		l = am
		goto z
	}
	w = am
i:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aV)
	ao = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = p + 72
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	Fn7017(m, p, 11, aZ, a3, f)
	a = m.M
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if ab == 0 {
		goto b
	}
	aR = Fn903(m, ab, b)
	a = m.M
	i = aR
	goto p
m:
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if O != 19575216 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ != 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK != 19575216 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aL != 1 {
		goto e
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aM = Fn817(m, e, Q+1)
	a = m.M
	if aM < P {
		k = P
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	R = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	*(*uint8)(unsafe.Add(a, uint32(aN+Q+R))) = uint8(aO)
	goto d
e:
	r = Fn1692(m, 2)
	a = m.M
	if r != 0 {
		goto B
	}
	aa = 0
	goto o
A:
	if O != 19608672 {
		goto e
	}
	S = 0
	aP = Fn1701(m, h, b)
	a = m.M
	if S <= aP {
		goto d
	}
	k = S
	goto g
B:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
C:
	U = r + 12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		X = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	X = aQ
D:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = b
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto d
	}
	Fn2323(m, t)
	a = m.M
	goto d
x:
	u = l2
	goto y
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, j, k, c, h, v, Q, R, i, S, T, w, U, V, d, l int32
	var W, X, n, x, y, Y, z, Z, A, B, aa, ab, ac, C, ad, ae int32
	var e, o, af, ag, p, D, q, E, r, s, F, ah, G, f, ai, aj int32
	var H, ak, al, g, t, am, an, u, I, J, K, ao, L, N, O, b int32
	if !(1 <= l3) {
		return 0
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l3
	k = P
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c != 126 {
		goto m
	}
	if j != 1 {
		goto n
	}
	return -2
a:
	return b
o:
	b = N
	goto a
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = ao + K
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	N = 0
	O = j + J
	if N < O {
		j = O
		k = L
		goto l
	}
	goto o
b:
	J = -2
	K = 2
	goto d
c:
	b = -4
	goto a
m:
	B = 1
	if base.I32_extend8_s(c) < 0 {
		b = B
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ab) < uint32(c) {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ac-C {
		e = C
		goto e
	}
q:
	ad = Fn3247(m, l4, 1, c)
	a = m.M
	if 0 <= ad {
		goto r
	}
	D = -1
s:
	if D < 0 {
		goto c
	}
	J = -1
	K = 1
	goto d
n:
	h = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+h))))
	switch v + -123 {
	case 0:
		goto t
	case 1:
		b = h
		goto a
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	if v != 10 {
		b = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q == 0 {
		goto b
	}
	b = h
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	goto b
u:
	z = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != z {
		b = z
		goto a
	}
	A = 0
	goto f
t:
	y = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y == 0 {
		A = y
		goto f
	}
	b = y
	goto a
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if R != 0 {
		b = h
		goto a
	}
	i = 126
	S = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(S) < uint32(i) {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	w = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < T-w {
		d = w
		goto g
	}
w:
	U = Fn3247(m, l4, 1, i)
	a = m.M
	if 0 <= U {
		goto x
	}
	x = -1
y:
	if x < 0 {
		goto c
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	W = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch W + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l+d<<2))) = i
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = n + 1
	x = 0
	goto y
x:
	V = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	d = V
	goto g
A:
	*(*uint16)(unsafe.Add(a, uint32(l+d<<1))) = uint16(i)
	n = d
	goto h
z:
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(i)
	X = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = X
	goto h
p:
	if j != 1 {
		goto B
	}
	return -2
e:
	o = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	af = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch af + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = c
	p = e
i:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = p + 1
	D = 0
	goto s
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = ae
	goto e
D:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(c)
	p = e
	goto i
C:
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	ag = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = ag
	goto i
B:
	q = c << 3
	E = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	if E == 0 {
		b = B
		goto a
	}
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+r))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[192]))))
	if uint32(s) < uint32(F) {
		b = r
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[193]))))
	if uint32(ah) < uint32(s) {
		b = r
		goto a
	}
	G = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(E+(s-F)<<(uint(G)%32)))))
	if f == 65534 {
		b = G
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ai) < uint32(f) {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aj-H {
		g = H
		goto j
	}
E:
	ak = Fn3247(m, l4, 1, f)
	a = m.M
	if 0 <= ak {
		goto F
	}
	I = -1
G:
	if 0 <= I {
		goto b
	}
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	am = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch am + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = f
	u = g
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = u + 1
	I = 0
	goto G
F:
	al = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = al
	goto j
I:
	*(*uint16)(unsafe.Add(a, uint32(t+g<<1))) = uint16(f)
	u = g
	goto k
H:
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(f)
	an = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = an
	goto k
}
func Fn7078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, D, d, E, o, e, p, f, q, F, r, G, g, s, h, t int32
	var H, u, I, v, i, w, j, x, J, y, k, K, L, l, z, n int32
	var A, N, B, C, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 33 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if D == 64 {
		b = 65340
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	E = *(*int32)(unsafe.Add(a, uint32(d+28)))
	o = c << 3
	e = E + o
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(f) < uint32(q) {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if uint32(F) < uint32(f) {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p+(f-q)<<1))))
	if r != 65534 {
		b = r
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(d+40)))
	g = G + o
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if uint32(h) < uint32(t) {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if uint32(H) < uint32(h) {
		goto d
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s+(h-t)<<1))))
	if u != 65534 {
		b = u
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(d+52)))
	v = c << 3
	i = I + v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if uint32(j) < uint32(x) {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if uint32(J) < uint32(j) {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w+(j-x)<<1))))
	if y == 65534 {
		goto b
	}
	return y | 131072
a:
	return b
b:
	k = 65535
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[194]))
	l = L + v
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == K {
		b = k
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if uint32(n) < uint32(A) {
		b = k
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if uint32(N) < uint32(n) {
		b = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(z+(n-A)<<2)))
	if B == 65534 {
		goto f
	}
	C = B
g:
	b = C
	goto a
f:
	C = 65535
	goto g
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, e, f, w, x, y, b, z, g, c, n, h, o, A, p, q int32
	var i, r, B, s, t, j, C, D, E, u, v, F, k, G, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= l {
		goto c
	}
	e = l7
	f = l
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3+f<<2)))
	b = y
d:
	if 127 < uint32(b) {
		goto i
	}
	if 1 <= e {
		goto j
	}
	return -1
a:
	return d
c:
	d = 0
	goto a
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))))
	b = x
	goto d
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f))))
	b = w
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = F + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	G = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G + v
	if k < l5 {
		e = e + u
		f = k
		goto f
	}
	goto c
i:
	g = 1
	if 65535 < uint32(b) {
		d = g
		goto a
	}
	if 2 <= e {
		goto k
	}
	return -1
j:
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b)
	u = -1
	v = 1
	goto e
k:
	c = int32(uint32(b)>>8) << 3
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	if n == 0 {
		goto b
	}
	h = b & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))))
	if uint32(h) < uint32(o) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))))
	if uint32(A) < uint32(h) {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n+(h-o)<<1))))
	if p != 65535 {
		j = p
		goto l
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	if q == 0 {
		d = g
		goto a
	}
	i = b & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))))
	if uint32(i) < uint32(r) {
		d = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))))
	if uint32(B) < uint32(i) {
		d = g
		goto a
	}
	s = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(q+(i-r)<<(uint(s)%32)))))
	if t == 65535 {
		d = s
		goto a
	}
	j = t
l:
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	D = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(j)
	u = -2
	v = 2
	goto e
}
func Fn7129(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, b, j, c, k, l, d, n, o, p, e, q, r int32
	var s, f, t, u, v, g, w, x, y, h, z, A int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19619052 {
		goto g
	}
	B = Fn2866(m, i, 19619052)
	a = m.M
	if B != 0 {
		goto g
	}
	C = Fn4492(m)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
	a = m.M
f:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = D
	goto h
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, d, B, C, D, j, k, h, E, F, b, e, l, n, G, f int32
	var H, o, p, I, J, K, L, N, q, O, g, r, P, Q, R, S int32
	var T, s, U, V, t, W, u, v, i, w, x, y, z, c int32
	_, _ = L, S
	A = m.G0
	d = A - 16
	m.G0 = d
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if B == 0 {
		goto c
	}
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16803404)
	a = m.M
	c = C
a:
	m.G0 = d + 16
	return c
c:
	j = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		c = 19619644
		goto a
	}
	h = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn7137(m, E, l0+12, k, h, F, 3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	if b == 0 {
		c = h
		goto a
	}
	G = m.G0
	f = G - 16
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if H&2 != 0 {
		goto g
	}
	p = 16893528
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = Fn4454(m, K, p, f)
	a = m.M
	q = J
i:
	m.G0 = f + 16
	O = m.G0
	g = O - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if P&8 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4454(m, R, 16920993, g)
	a = m.M
	s = -1
k:
	m.G0 = g + 16
	if s < 1 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q+20)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	t = 0
	W = Fn920(m, U, d+8, -2147483646, t)
	a = m.M
	if W != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = t
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = 0
	if v == i {
		z = i
		goto e
	}
	c = i
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(o+12)))
	q = N
	goto i
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if o != 0 {
		goto l
	}
	p = 16899772
	goto h
e:
	Fn2323(m, b)
	a = m.M
	c = z
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = 19619644
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = 19619644
	if x != 0 {
		c = y
		goto a
	}
	z = y
	goto e
j:
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = T
	goto k
}
func Fn7182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, h, e, w, x, y, b, z, A, B, i, C, j, D, E, F int32
	var d, f, k, G, H, I, l, J, K, L, n, N, o, p, c, O int32
	var P, q, Q, r, s, R, S, t, T, u, g int32
	_, _ = C, F
	v = m.G0
	h = 16
	e = v - h
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&h != 0 {
		goto c
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 19619644 {
		goto d
	}
	i = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16873225
	C = Fn4454(m, z, 16823403, b)
	a = m.M
	m.G0 = b + 16
	g = 0
b:
	m.G0 = e + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn4454(m, E, 16917842, e)
	a = m.M
	g = D
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	i = B
	goto e
f:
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
	n = 28
k:
	o = l1 + n
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1114111 < uint32(p) {
		q = 0
		goto m
	}
	c = p
a:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[201]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|c&127<<1)+uint32(_consts[202]))))
	q = P
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q*9)+uint32(_consts[203]))))
	r = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[204])))
	s = Fn9540(m, r)
	a = m.M
	if -1 < s {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, S, 16876201)
	a = m.M
	u = R
o:
	g = u
	goto b
h:
	if f == 0 {
		goto p
	}
	if d&64 != 0 {
		goto q
	}
	l = 28
r:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
	c = J
	goto a
g:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	k = 28
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	c = G
	goto a
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c = I
	goto a
t:
	k = 20
	goto u
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	c = L
	goto a
q:
	l = 20
	goto r
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = N
	goto l
j:
	n = 20
	goto k
n:
	t = 0
	T = Fn3308(m, r, s, 1, t, t)
	a = m.M
	u = T
	goto o
}
func Fn7183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, h, e, w, x, y, b, z, A, B, i, C, j, D, E, F int32
	var d, f, k, G, H, I, l, J, K, L, n, N, o, p, c, O int32
	var P, q, Q, r, s, R, S, t, T, u, g int32
	_, _ = C, F
	v = m.G0
	h = 16
	e = v - h
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&h != 0 {
		goto c
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 19619644 {
		goto d
	}
	i = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16873204
	C = Fn4454(m, z, 16823403, b)
	a = m.M
	m.G0 = b + 16
	g = 0
b:
	m.G0 = e + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn4454(m, E, 16917753, e)
	a = m.M
	g = D
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	i = B
	goto e
f:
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
	n = 28
k:
	o = l1 + n
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1114111 < uint32(p) {
		q = 0
		goto m
	}
	c = p
a:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[201]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|c&127<<1)+uint32(_consts[202]))))
	q = P
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q*9)+uint32(_consts[205]))))
	r = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[206])))
	s = Fn9540(m, r)
	a = m.M
	if -1 < s {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, S, 16876201)
	a = m.M
	u = R
o:
	g = u
	goto b
h:
	if f == 0 {
		goto p
	}
	if d&64 != 0 {
		goto q
	}
	l = 28
r:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
	c = J
	goto a
g:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	k = 28
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	c = G
	goto a
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c = I
	goto a
t:
	k = 20
	goto u
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	c = L
	goto a
q:
	l = 20
	goto r
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = N
	goto l
j:
	n = 20
	goto k
n:
	t = 0
	T = Fn3308(m, r, s, 1, t, t)
	a = m.M
	u = T
	goto o
}
func Fn7184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, e, t, u, v, b, w, x, y, i, z, j, A, B, C int32
	var d, f, k, D, E, F, l, G, H, I, n, J, o, p, c, K int32
	var L, q, N, r, g int32
	_, _ = z, C
	s = m.G0
	h = 16
	e = s - h
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&h != 0 {
		goto c
	}
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 19619644 {
		goto d
	}
	i = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16936617
	z = Fn4454(m, w, 16823403, b)
	a = m.M
	m.G0 = b + 16
	g = 0
b:
	m.G0 = e + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = Fn4454(m, B, 16918255, e)
	a = m.M
	g = A
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	i = y
	goto e
f:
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
	n = 28
k:
	o = l1 + n
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1114111 < uint32(p) {
		q = 0
		goto m
	}
	c = p
a:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[201]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<8|c&127<<1)+uint32(_consts[202]))))
	q = L
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q*9)+uint32(_consts[207]))))
	if N != 0 {
		goto n
	}
	r = 19571624
o:
	g = r
	goto b
h:
	if f == 0 {
		goto p
	}
	if d&64 != 0 {
		goto q
	}
	l = 28
r:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
	c = G
	goto a
g:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	k = 28
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	c = D
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	c = F
	goto a
t:
	k = 20
	goto u
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	c = I
	goto a
q:
	l = 20
	goto r
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = J
	goto l
j:
	n = 20
	goto k
n:
	r = 19571608
	goto o
}
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, Y, b, Z, D, p, aa, E, ab, ac, q, ad, ae, af, ag, r int32
	var F, s, t, G, H, I, u, J, ah, K, v, w, L, ai, aj, ak int32
	var j, x, k, e, al, am, N, O, P, y, l, Q, n, R, an, z int32
	var ao, A, h, S, T, ap, U, aq, ar, as, at, B, f, au, c, av int32
	var aw, V, d, o, W, ax, X, ay, g, i int32
	_, _ = ag, ak
	C = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 52
	Z = m.G0
	D = 16
	p = Z - D
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 32
	aa = Fn4600(m, l1, C, C, 16849201, p+12, 1)
	a = m.M
	m.G0 = p + D
	if aa != 0 {
		goto i
	}
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(E < 257) {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[34]))
		Fn4467(m, ac, 16876515)
		a = m.M
		i = ab
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = Fn7200(m, q, E, b+60)
	a = m.M
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[34]))
		ag = Fn4454(m, af, 17027244, b)
		a = m.M
		i = ae
		goto c
	}
	if l0 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 19619052 {
		goto d
	}
	F = 19619052
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto j
	}
	t = r
k:
	if t != F {
		goto l
	}
	w = 1
f:
	if w != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(L+-983040) < 481 {
		goto m
	}
	if 460 < uint32(L+-983552) {
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
	ak = Fn4454(m, aj, 17027244, b+16)
	a = m.M
	i = ai
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 460 < uint32(j+-983552) {
		goto n
	}
	x = j * 12
	k = x + 6885540
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208])))
	if -1 < e {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, am, 16884468)
	a = m.M
	f = al
a:
	i = f
	goto c
e:
	w = v
	goto f
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if I < 1 {
		v = H
		goto e
	}
	u = s + 16
	J = I
p:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == F {
		goto q
	}
	K = J + -1
	if K == 0 {
		v = H
		goto e
	}
	u = u + 4
	J = K
	goto p
r:
	v = 0
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if G != 0 {
		t = G
		goto k
	}
	goto r
q:
	w = 1
	goto f
n:
	if 480 < uint32(j+-983040) {
		c = j
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[209])))
	c = au
s:
	if uint32(c) < 1114112 {
		goto t
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aw, 17019090)
	a = m.M
	g = av
b:
	i = g
	goto c
o:
	switch int32(1) {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 3:
		goto w
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, at, 16921526)
	a = m.M
	B = as
g:
	f = B
	goto a
w:
	ar = Fn3318(m, k, e)
	a = m.M
	f = ar
	goto a
v:
	aq = Fn3317(m, k, e)
	a = m.M
	f = aq
	goto a
u:
	switch e {
	case 0:
		B = 19697544
		goto g
	case 1:
		goto x
	default:
	}
	y = k + e
	l = k
y:
	Q = 127
	if uint32(y) <= uint32(l) {
		A = Q
		goto h
	}
	if l&3 == 0 {
		goto z
	}
	z = l
A:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -1 < ao {
		l = z + 1
		goto y
	}
B:
	A = 255
h:
	h = Fn3297(m, e, A)
	a = m.M
	if h != 0 {
		goto C
	}
	f = 0
	goto a
x:
	N = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[210]))))
	O = N & 255
	if N < 0 {
		goto D
	}
	P = O*24 + 19724404
E:
	f = P
	goto a
D:
	P = O<<5 + 19723380
	goto E
z:
	n = l
F:
	R = n + 4
	if uint32(y) < uint32(R) {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&-2139062144 == 0 {
		n = R
		goto F
	}
	goto B
G:
	if n == y {
		A = Q
		goto h
	}
	z = n
	goto A
C:
	S = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if S&32 == 0 {
		goto H
	}
	if S&64 != 0 {
		goto I
	}
	T = 28
J:
	U = h + T
K:
	if e == 0 {
		B = h
		goto g
	}
	base.MemoryCopy(m, U, k, e)
	f = h
	goto a
H:
	ap = *(*int32)(unsafe.Add(a, uint32(h+28)))
	U = ap
	goto K
I:
	T = 20
	goto J
t:
	if 255 < uint32(c) {
		goto L
	}
	if uint32(c) < 128 {
		goto M
	}
	V = c<<5 + 19723380
N:
	g = V
	goto b
L:
	d = Fn3297(m, 1, c)
	a = m.M
	if d != 0 {
		goto O
	}
	g = 0
	goto b
M:
	V = c*24 + 19724404
	goto N
O:
	o = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if o&28 != 8 {
		goto P
	}
	if o&32 == 0 {
		goto Q
	}
	if o&64 != 0 {
		goto R
	}
	W = 28
S:
	*(*uint16)(unsafe.Add(a, uint32(d+W))) = uint16(c)
	g = d
	goto b
P:
	if o&32 == 0 {
		goto T
	}
	if o&64 != 0 {
		goto U
	}
	X = 28
V:
	*(*int32)(unsafe.Add(a, uint32(d+X))) = c
	g = d
	goto b
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(c)
	g = d
	goto b
R:
	W = 20
	goto S
T:
	ay = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	g = d
	goto b
U:
	X = 20
	goto V
}
func Fn7226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, ac, o, ad, z, A, p, q, B, ae, r, af, C, s, ag, e int32
	var D, h, i, ah, ai, E, c, F, G, H, aj, I, J, K, L, N int32
	var t, O, ak, P, al, b, am, g, an, Q, f, u, j, ao, R, ap int32
	var v, aq, S, d, ar, as, T, U, at, V, W, au, av, X, k, Y int32
	var Z, w, x, aw, y, aa, ab, l int32
	n = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ac < n {
		e = n
		goto f
	}
	o = l0 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = o + ad<<2
	if uint32(z) <= uint32(o) {
		e = 0
		goto f
	}
	A = 0
	p = A
	q = A
k:
	B = l1 + q*12
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	r = o
l:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af == ae {
		goto m
	}
	C = r + 4
	if uint32(C) < uint32(z) {
		r = C
		goto l
	}
	s = p
n:
	ag = *(*int32)(unsafe.Add(a, uint32(B+20)))
	if -1 < ag {
		p = s
		q = q + 1
		goto k
	}
	e = s
f:
	if -1 < e {
		goto o
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	b = 0
g:
	if b == 0 {
		l = n
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 0 <= am {
		goto p
	}
	return b
m:
	s = p + 1
	goto n
a:
	return l
o:
	D = 0
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	if i == D {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = ai + -1
	Fn2386(m, i)
	a = m.M
	c = i
r:
	if e != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
t:
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	t = c + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	O = c + -4
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ak&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	P = J + 3824
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	b = c
	goto g
h:
	b = I
	goto g
q:
	E = Fn4588(m, 19608672)
	a = m.M
	if E == 0 {
		I = D
		goto h
	}
	c = E
	goto r
s:
	F = Fn2580(m, e, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = F
	if F != 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	aj = Fn4493(m)
	a = m.M
	I = aj
	goto h
p:
	g = l0 + 4
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(uint32(g) < uint32(g+an<<2)) {
		return b
	}
	Q = 0
	f = Q
	u = Q
u:
	j = l1 + u*12
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = g + ao<<2
	if uint32(R) <= uint32(g) {
		x = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	v = g
v:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq == ap {
		goto w
	}
	S = v + 4
	if uint32(R) <= uint32(S) {
		x = f
		goto b
	}
	v = S
	goto v
x:
	y = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		l = y
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		l = y
		goto a
	}
	Fn2323(m, b)
	a = m.M
	l = y
	goto a
y:
	return b
b:
	aw = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if -1 < aw {
		f = x
		u = u + 1
		goto u
	}
	goto y
w:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&2 != 0 {
		goto z
	}
	if d == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	Fn4503(m, 16937432, 480)
	a = m.M
	w = -1
j:
	if w < 0 {
		goto x
	}
	x = f + 1
	goto b
z:
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(f) < uint32(at) {
		goto A
	}
	if d == 0 {
		goto d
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
	Fn2323(m, d)
	a = m.M
d:
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, au, 16906114)
	a = m.M
	w = -1
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = av + f<<2
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	if k == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	w = 0
	goto j
}
func Fn7316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, r, c, g, s, W, h, X, k, Y, t, u, l, v, w, Z int32
	var n, aa, x, ab, ac, ad, ae, o, af, y, d, z, p, A, B, ag int32
	var ah, C, D, b, E, ai, F, G, i, aj, H, I, J, K, L, ak int32
	var N, al, O, P, Q, am, an, ao, f, q, R, S, e, T, U, j int32
	_ = ae
	V = m.G0
	r = 16
	c = V - r
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = 19886096
	W = m.G0
	h = W - r
	m.G0 = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if X&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if k == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if Y == s {
		o = k
		goto d
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(g+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto c
	}
	l = t + 20
	v = u + -1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if Z&2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if n == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if aa == s {
		o = n
		goto d
	}
e:
	x = v + -1
	if x != 0 {
		l = l + 4
		v = x
		goto i
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4454(m, ad, 16899538, h)
	a = m.M
	o = ac
d:
	m.G0 = h + 16
	af = *(*int32)(unsafe.Add(a, uint32(o+12)))
	y = 4
	d = *(*int32)(unsafe.Add(a, uint32(af+y)))
	z = 0
	p = *(*int32)(unsafe.Add(a, uint32(d+84)))
	A = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if p&y == z {
		D = A
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+444)))
	ag = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = ag + ah
	D = A + C<<2 + (C+3)&-4 + 4
j:
	b = Fn4589(m, D, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != z))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
k:
	Fn2386(m, b)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ai&4 == 0 {
		goto f
	}
	Fn2054(m, b, d)
	a = m.M
f:
	if b != 0 {
		goto l
	}
	j = -1
a:
	m.G0 = c + 16
	return j
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	if l2 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	i = b + -8
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 0 {
		goto n
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	if P != 0 {
		goto p
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	am = Fn920(m, 19707864, c, -2147483645, Q)
	a = m.M
	f = am
q:
	if f != 0 {
		goto r
	}
	e = -1
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		j = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		j = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	j = e
	goto a
n:
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	L = b + -4
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ak&3
	N = H + 3824
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	an = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = Fn920(m, 19707864, c, -2147483646, an)
	a = m.M
	f = ao
	goto q
r:
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = q
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		e = q
		goto b
	}
	Fn2323(m, f)
	a = m.M
	e = q
	goto b
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, w, x, y, g, h, i, j, e, z, A int32
	var f, B, C, D, b, k, E, F, l, c, G, H, n, o, p, d int32
	if l3 != 0 {
		goto d
	}
	if l4 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if q == 0 {
		goto b
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, s, 16803578)
	a = m.M
	return r
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		v = *(*int32)(unsafe.Add(a, uint32(u+12)))
		w = *(*int32)(unsafe.Add(a, uint32(v+48)))
		Fn4467(m, w, 16997917)
		a = m.M
		return 0
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	switch x + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	C = *(*int32)(unsafe.Add(a, uint32(B+12)))
	D = *(*int32)(unsafe.Add(a, uint32(C+48)))
	Fn4467(m, D, 16986009)
	a = m.M
	return 0
a:
	return d
c:
	G = *(*int32)(unsafe.Add(a, uint32(g+44)))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, H, G, c)
	a = m.M
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		d = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		d = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b != 0 {
		goto g
	}
	return 19619644
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	g = *(*int32)(unsafe.Add(a, uint32(y+12)))
	h = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		c = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+44)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if e == 0 {
		goto h
	}
	if e != 19619644 {
		goto i
	}
h:
	z = Fn888(m, j)
	a = m.M
	f = z
j:
	if f != 0 {
		c = f
		goto c
	}
	return 0
i:
	A = Fn903(m, j, e)
	a = m.M
	f = A
	goto j
g:
	k = l0 + 58
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = E & 254
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(F)
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
	d = b
	goto a
}
func Fn7352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, ac, f, ad, s, ae, t, u, k, v, w, af, x, ag, y int32
	var ah, ai, aj, ak, al, am, an, z, A, B, ao, d, C, g, h, ap int32
	var aq, D, b, E, F, G, ar, H, I, J, K, L, l, N, as, O int32
	var at, c, i, n, P, Q, R, S, T, U, au, V, o, av, W, X int32
	var j, Y, aw, p, Z, ax, aa, ab, ay, q int32
	_ = aj
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = 19886096
	ac = m.G0
	f = ac - 16
	m.G0 = f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if ad&2 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if s == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if ae == r {
		goto b
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(e+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto a
	}
	k = t + 20
	v = u + -1
j:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if af&2 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if x == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if ag == r {
		goto b
	}
c:
	y = v + -1
	if y != 0 {
		k = k + 4
		v = y
		goto j
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn4454(m, ai, 16899538, f)
	a = m.M
b:
	m.G0 = f + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak == 0 {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[112]))
		Fn4467(m, am, 16997917)
		a = m.M
		return al
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = 0
	A = base.B2i32(an != z)
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if B == z {
		d = A
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B+8)))
	d = ao + A
k:
	if d == 0 {
		return 19619644
	}
	if -1 < d {
		goto l
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
d:
	if c == 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != 0 {
		goto m
	}
	V = 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if av < 1 {
		goto e
	}
	W = 0
	X = W
	j = W
	Y = o
o:
	aw = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	p = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ax+V<<2+j))) = p
	aa = X + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if aa < ay {
		X = aa
		j = j + 4
		Y = ab
		goto o
	}
e:
	q = c
f:
	return q
l:
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	if h == C {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = aq + -1
	Fn2386(m, h)
	a = m.M
	b = h
r:
	if d != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
t:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = b + -4
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | as&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	O = I + 3824
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	c = b
	goto d
g:
	c = H
	goto d
q:
	D = Fn4588(m, 19608672)
	a = m.M
	if D == 0 {
		H = C
		goto g
	}
	b = D
	goto r
s:
	E = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E
	if E != 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	ar = Fn4493(m)
	a = m.M
	H = ar
	goto g
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
u:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
v:
	R = Fn2800(m, i, n)
	a = m.M
	if R != 0 {
		goto w
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		q = S
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		q = S
		goto f
	}
	Fn2323(m, c)
	a = m.M
	return 0
w:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(au))) = R
	V = 1
	goto n
}
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Z, 17010589)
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
		ad = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ad, 16904237)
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
	Fn4503(m, 16937735, 557)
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
	z = 19619644
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	A = 3
	ah = m.G0
	h = ah - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ai = 0
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	if j == ai {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))) = ak + -1
	Fn2386(m, j)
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
	I = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn2323(m, g)
	a = m.M
c:
	if b == 0 {
		c = o
		goto a
	}
	l = 0
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[211])))
	aq = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&2 != 0 {
		goto r
	}
	Fn4503(m, 16937432, 534)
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
	Fn2323(m, b)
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
	ag = Fn2802(m, l1+20, y-p)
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
	B = Fn4590(m, 19637168, A)
	a = m.M
	if B != 0 {
		d = B
		goto n
	}
	goto y
r:
	as = Fn1699(m, R, l, b)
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
	Fn2323(m, b)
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
func Fn7393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, o, K, c, i, L, p, q, f, N, b, r, O, s, t, u int32
	var v, P, j, Q, k, d, l, R, w, S, T, U, g, x, y, z int32
	var V, h, A, B, C, n, D, E, F, G, H, I, e int32
	J = 0
	o = 19619644
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	c = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211])))
	i = c + 8
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	p = L + -1
	if p < J {
		e = o
		goto a
	}
	q = c + 12
	f = p
h:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	b = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = Fn2344(m, l1, O, 2)
	a = m.M
	if -1 < s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = t
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		goto d
	}
	e = t
a:
	return e
d:
	Fn2323(m, b)
	a = m.M
	return 0
k:
	e = o
	goto a
j:
	if s != 1 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	j = P + -1
	if j < 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(j) < uint32(f) {
		goto l
	}
	k = f
m:
	d = k
	l = Q + k<<2
n:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R != b {
		goto o
	}
	w = d + 1
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&2 != 0 {
		goto p
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	h = -1
b:
	if -1 < h {
		n = d
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		e = A
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		e = A
		goto a
	}
	goto d
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if n < F {
		goto q
	}
	G = F
r:
	H = -1
	I = G + H
	if H < I {
		f = I
		goto h
	}
	goto k
c:
	n = f
	goto e
l:
	k = j
	goto m
o:
	if 0 < d {
		d = d + -1
		l = l + -4
		goto n
	}
	goto c
p:
	if c != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = Fn1703(m, c, 0, U)
	a = m.M
	if g != 0 {
		goto t
	}
	h = -1
	goto b
g:
	h = x
	goto b
s:
	V = Fn1708(m, c, d, w, 0)
	a = m.M
	h = V
	goto b
t:
	x = Fn1708(m, c, d, w, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
	h = x
	goto b
q:
	G = n
	goto r
}
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, d, p, q, I, J, f, g, r, K, L, N, e, O, P, Q int32
	var R, S, T, U, h, s, t, b, i, u, j, k, v, w, x, l int32
	var y, V, z, n, o, A, W, X, B, Y, Z, C, D, aa, ab, E int32
	var ac, ad, F, G, c int32
	_, _, _ = T, Z, ad
	H = m.G0
	d = H - 48
	m.G0 = d
	p = 19619644
	if l0 == p {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	q = d + 32
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == I {
		goto h
	}
	if l1 != 0 {
		goto i
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if r == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if K == 0 {
		goto d
	}
	b = 0
b:
	m.G0 = f + 16
	if b != 19619644 {
		goto j
	}
	c = b
a:
	m.G0 = d + 48
	return c
j:
	if b != 0 {
		goto k
	}
	c = b
	goto a
i:
	e = Fn2348(m, l0, l1)
	a = m.M
	if e != 0 {
		goto l
	}
	b = 0
	goto b
d:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, g, N, 16896653)
	a = m.M
	b = L
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	O = Fn2373(m, e)
	a = m.M
	if O != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = Fn4459(m, g, S, 16904163, f)
	a = m.M
	h = R
n:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		b = h
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		b = h
		goto b
	}
	Fn2323(m, e)
	a = m.M
	b = h
	goto b
m:
	U = Fn910(m, g, e, 16963679, q)
	a = m.M
	h = U
	goto n
k:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if i == 19897088 {
		goto o
	}
	u = 19897088
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto p
	}
	k = i
q:
	if k != u {
		goto r
	}
	o = 1
e:
	if o == 0 {
		goto s
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A != -1 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if W == 0 {
		goto u
	}
	c = b
	goto a
f:
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	E = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = Fn4454(m, ac, 17024634, d+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = E
		goto a
	}
	goto f
c:
	o = n
	goto e
p:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if x < 1 {
		n = w
		goto c
	}
	l = j + 16
	y = x
v:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V == u {
		goto w
	}
	z = y + -1
	if z == 0 {
		n = w
		goto c
	}
	l = l + 4
	y = z
	goto v
x:
	n = 0
	goto c
r:
	v = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if v != 0 {
		k = v
		goto q
	}
	goto x
w:
	o = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	B = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn4454(m, Y, 16958723, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		goto f
	}
	c = B
	goto a
t:
	if uint32(A+-1) <= 4294967293 {
		goto g
	}
	c = b
	goto a
u:
	X = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if X < 1 {
		goto g
	}
	c = b
	goto a
}
func Fn7601(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, p, h, q, r, s, t, u, v, w, x, y, i, j, k int32
	var l, g, z, A, o, B, P, c, C, Q, R, D, E, F, S, d int32
	var G, T, U, H, I, V, e, J, W, X, K, Y, f, L, Z, aa int32
	var N, n int32
	O = m.G0
	b = O - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = 60
	q = base.I32_div_s(p, h)
	r = -60
	s = q*r + p
	t = 31
	u = s >> (uint(t) % 32)
	v = u + q
	w = base.I32_div_s(v, h)
	x = w*r + v
	y = x >> (uint(t) % 32)
	i = y&h + x
	j = u&h + s
	k = y + w
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		if l == 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			Y = m.G0
			f = Y - 48
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
			L = f + 12
			Fn3245(m, L)
			a = m.M
			Z = Fn3325(m, L, 16933178, b)
			a = m.M
			if -1 < Z {
				aa = Fn3264(m, f+12)
				a = m.M
				N = aa
			} else {
				Fn3249(m, f+12)
				a = m.M
				N = 0
			}
			m.G0 = f + 48
			n = N
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
			I = b + 16
			V = m.G0
			e = V - 48
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
			J = e + 12
			Fn3245(m, J)
			a = m.M
			W = Fn3325(m, J, 16932926, I)
			a = m.M
			if -1 < W {
				X = Fn3264(m, e+12)
				a = m.M
				K = X
			} else {
				Fn3249(m, e+12)
				a = m.M
				K = 0
			}
			m.G0 = e + 48
			n = K
		}
	} else {
		z = 17038680
		if g == -1 {
			A = z
		} else {
			A = 16835006
		}
		if g == 1 {
			o = z
		} else {
			o = A
		}
		if l == 0 {
			E = 48
			*(*int32)(unsafe.Add(a, uint32(b+E))) = j
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
			F = b + 32
			S = m.G0
			d = S - E
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
			G = d + 12
			Fn3245(m, G)
			a = m.M
			T = Fn3325(m, G, 16933168, F)
			a = m.M
			if -1 < T {
				U = Fn3264(m, d+12)
				a = m.M
				H = U
			} else {
				Fn3249(m, d+12)
				a = m.M
				H = 0
			}
			m.G0 = d + 48
			n = H
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+84))) = l
			*(*int32)(unsafe.Add(a, uint32(b+80))) = j
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
			B = b + 64
			P = m.G0
			c = P - 48
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
			C = c + 12
			Fn3245(m, C)
			a = m.M
			Q = Fn3325(m, C, 16932916, B)
			a = m.M
			if -1 < Q {
				R = Fn3264(m, c+12)
				a = m.M
				D = R
			} else {
				Fn3249(m, c+12)
				a = m.M
				D = 0
			}
			m.G0 = c + 48
			n = D
		}
	}
	m.G0 = b + 96
	return n
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, G, b, e, g, t, u, n, h, o, v, w, f, x, y, z int32
	var A, B, c, d, H, C, I, J, j, p, K, L, N, O, D, P int32
	var Q, i, q, R, r, S, s, E, F, k int32
	_ = H
	l = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	e = Fn3310(m, 16897411)
	a = m.M
	if e == l {
		c = l
		goto a
	}
	g = Fn3310(m, 16897287)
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
	d = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[212])))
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
	s = Fn910(m, S, c, 17019326, b)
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
	Fn2323(m, c)
	a = m.M
	k = s
	goto c
f:
	Fn2323(m, e)
	a = m.M
	c = B
	goto a
i:
	h = Fn4799(m, e)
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
	Fn2323(m, g)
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
	o = Fn2349(m, h, g)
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
	Fn2323(m, h)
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
func Fn7717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, t, aN, aO, J, K, L, N, aP, b, O, P, aQ, z, aR, A int32
	var Q, R, aS, aT, S, T, B, U, V, W, X, Y, j, aU, Z, aa int32
	var C, k, D, ab, aV, l, ac, ad, aW, u, h, aX, aY, ae, af, n int32
	var ag, ah, ai, E, aZ, F, aj, ak, al, am, an, g, ao, ap, a0, a1 int32
	var o, aq, ar, a2, a3, a4, a5, as, a6, p, at, a7, a8, q, au, a9 int32
	var ba, r, G, av, bb, bc, bd, be, bf, bg, bh, v, H, bi, bj, w int32
	var bk, aw, s, ax, d int32
	var ay, c, az, aA, aB, aC, e, x, aD, aE, aF, aG, aH, aI, i, y int64
	var I, aJ, aK, aL, f int64
	_, _ = a8, bd
	aM = m.G0
	t = aM - 16
	m.G0 = t
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aN == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aO == 19619644 {
		goto h
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	if K != 0 {
		goto p
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	return d
h:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	o = a0<<8 | a1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	ar = 16
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ar))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	a6 = m.G0
	p = a6 - ar
	m.G0 = p
	at = -10000
	if uint32(at) < uint32(o+at) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = Fn4454(m, a7, 16933465, p)
	a = m.M
	c = -1
r:
	az = -1
	aA = Fn7729(m, c)
	a = m.M
	if aA == az {
		f = az
		goto b
	}
	aB = -1
	aC = aA - c
	e = c - aC
	x = Fn7729(m, e)
	a = m.M
	if x == aB {
		f = aB
		goto b
	}
	if x != c {
		goto s
	}
	if as != 0 {
		goto t
	}
	aD = -86400
u:
	aE = e + aD
	aF = Fn7729(m, aE)
	a = m.M
	if aF == -1 {
		f = -1
		goto b
	}
	aG = aF - aE
	if aC != aG {
		aH = aG
		goto i
	}
	f = e
b:
	m.G0 = p + 16
	if f != -1 {
		goto v
	}
	d = 0
	goto a
p:
	L = t + 12
	N = 0
	aP = m.G0
	b = aP - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	O = Fn5292(m, K)
	a = m.M
	if O == N {
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aQ = Fn1954(m, O, 19707652, b+8)
	a = m.M
	if aQ < P {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto c
	}
	if z == 19619644 {
		goto c
	}
	aR = Fn3647(m, z, b+12)
	a = m.M
	if -1 < aR {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, A)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	X = -1
x:
	m.G0 = b + 16
	if X < 0 {
		d = J
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y != 0 {
		k = Y
		goto y
	}
	j = Fn3310(m, 16897147)
	a = m.M
	if j != 0 {
		goto z
	}
	C = 0
A:
	if C == 0 {
		d = J
		goto a
	}
	k = C
y:
	D = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ab == D {
		d = D
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	l = Fn7696(m, l0, aV)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if l == 0 {
		d = D
		goto a
	}
	aW = m.G0
	u = aW - 16
	m.G0 = u
	h = Fn7609(m, l)
	a = m.M
	if h != 0 {
		goto B
	}
	g = 0
d:
	m.G0 = u + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		d = g
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		d = g
		goto a
	}
	Fn2323(m, l)
	a = m.M
	d = g
	goto a
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	X = base.B2i32(W != 0)
	goto x
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aS != 19619644 {
		goto g
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = T
	if T != 0 {
		goto g
	}
	Fn2323(m, 19619644)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	if V != 0 {
		goto c
	}
	Fn2323(m, B)
	a = m.M
	goto c
z:
	aU = Fn4799(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	C = aU
	goto A
B:
	aX = Fn5303(m)
	a = m.M
	aY = Fn7604(m, aX, u+12)
	a = m.M
	if aY < 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae != 0 {
		n = ae
		goto C
	}
	af = Fn4798(m, 16897147)
	a = m.M
	if af == 0 {
		goto l
	}
	n = af
C:
	ag = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ag != 0 {
		goto D
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah <= 1073741823 {
		goto E
	}
	g = 0
	goto d
m:
	Fn2323(m, h)
	a = m.M
	g = an
	goto d
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	F = Fn551(m, h, aZ)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto n
	}
	Fn2323(m, n)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		g = F
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		g = F
		goto d
	}
	an = F
	goto m
E:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	E = 0
	if ai == E {
		an = E
		goto m
	}
	g = E
	goto d
v:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	bh = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	H = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188])))
	if H == bh {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[188]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190]))) = bj + -1
	s = H
o:
	Fn2386(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = base.F64_add(base.F64_div(base.F64_convert_i32_u(be<<8|bf<<16|bg), float64(1e+06)), base.F64_convert_i64_s(f+-62135683200))
	ax = s
G:
	d = ax
	goto a
q:
	q = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[212])))
	if uint32(aq) < 3 {
		r = q
		goto f
	}
	if o&3 != 0 {
		r = q
		goto f
	}
	au = o & 65535
	a9 = base.I32_rem_u_s(au, int32(100))
	if a9 == 0 {
		goto H
	}
	r = q + 1
f:
	G = o + -1
	av = G & 65535
	bb = base.I32_div_u_s(av, int32(100))
	bc = base.I32_div_u_s(av, int32(400))
	ay = 60
	c = ((base.I64_extend_i32_s(a2+G*365+int32(uint32(G)>>2)-bb+bc+r)*24+base.I64_extend_i32_u(a3))*ay+base.I64_extend_i32_u(a4))*ay + base.I64_extend_i32_u(a5)
	goto r
H:
	ba = base.I32_rem_u_s(au, int32(400))
	if ba != 0 {
		r = q
		goto f
	}
	r = q + 1
	goto f
i:
	aI = -1
	i = c - aH
	y = Fn7729(m, i)
	a = m.M
	if y == aI {
		f = aI
		goto b
	}
	bd = base.B2i32(y == c)
	if y == c {
		goto I
	}
	I = e
J:
	if x == c {
		f = I
		goto b
	}
	if y == c {
		f = I
		goto b
	}
	if e < i {
		goto K
	}
	aJ = i
L:
	if i < e {
		goto M
	}
	aK = i
N:
	if as != 0 {
		goto O
	}
	aL = aK
P:
	f = aL
	goto b
s:
	aH = x - e
	goto i
t:
	aD = 86400
	goto u
I:
	I = i
	goto J
K:
	aJ = e
	goto L
M:
	aK = e
	goto N
O:
	aL = aJ
	goto P
F:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		bk = Fn4493(m)
		a = m.M
		ax = bk
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19603868
	aw = *(*int32)(unsafe.Add(a, _consts[189]))
	if 1073741823 < aw {
		s = w
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = aw + 1
	s = w
	goto o
}
func Fn7719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, p, q, x, y, z, V, f, A, b, B, W, C, X, Y, D int32
	var Z, aa, E, F, ab, ac, G, ad, ae, H, I, c, J, K, r, L int32
	var s, N, O, af, d, i, ag, ah, h, ai, aj, ak, t, j, P, al int32
	var e, k, g, am, Q, an, ao, n, u, ap, aq, ar, as, R, at, au int32
	var l, v, S, T, o, w int32
	_, _, _ = aa, ae, am
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if U == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p != 19619644 {
		goto n
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		d = l0
		i = q
		goto b
	}
	x = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	d = l0
	i = x
b:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	h = ag<<8 | ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+19))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if 1073741823 < i {
		goto f
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	al = m.G0
	e = al - 48
	m.G0 = e
	k = Fn4821(m, 16897411, 16897287)
	a = m.M
	if k != 0 {
		goto o
	}
	o = 0
d:
	m.G0 = e + 48
	w = o
g:
	return w
n:
	y = 0
	z = 16793667
	V = m.G0
	f = V - 48
	m.G0 = f
	A = 19619644
	if p == A {
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l0
	b = Fn913(m, p, z, 16963679, f+32)
	a = m.M
	if b != 19619644 {
		goto p
	}
	c = b
a:
	m.G0 = f + 48
	if c == 0 {
		w = y
		goto g
	}
	if c != 19619644 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, 19619644)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		d = l0
		i = r
		goto b
	}
	L = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	d = l0
	i = L
	goto b
p:
	if b == 0 {
		c = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B == 19897088 {
		goto r
	}
	W = Fn2866(m, B, 19897088)
	a = m.M
	if W == 0 {
		goto s
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C != -1 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if X == 0 {
		goto u
	}
	c = b
	goto a
i:
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	G = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4454(m, ad, 17024634, f+16)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		c = G
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		c = G
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	D = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = Fn4454(m, Z, 16958723, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = D
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		goto i
	}
	c = D
	goto a
t:
	if uint32(C+-1) <= 4294967293 {
		goto j
	}
	c = b
	goto a
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if Y < 1 {
		goto j
	}
	c = b
	goto a
q:
	s = Fn7591(m, l0, c, -1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if s == 0 {
		w = y
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	d = s
	i = af
	goto b
o:
	g = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[212])))
	am = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		n = g
		goto e
	}
	if h&3 != 0 {
		goto l
	}
	Q = h & 65535
	an = base.I32_rem_u_s(Q, int32(100))
	if an == 0 {
		goto v
	}
	n = g + 1
e:
	u = h + -1
	ap = base.I32_div_s(u, int32(4))
	aq = base.I32_div_s(u, int32(-100))
	ar = base.I32_div_s(u, int32(400))
	as = base.I32_rem_s(h*365+ap+aq+ar+t+n+-359, int32(7))
	if uint32(j) < 3 {
		l = g
		goto c
	}
	if h&3 != 0 {
		l = g
		goto c
	}
	R = h & 65535
	at = base.I32_rem_u_s(R, int32(100))
	if at == 0 {
		goto w
	}
	l = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = as
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l + t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	v = Fn909(m, k, 17019326, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		o = v
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		o = v
		goto d
	}
	Fn2323(m, k)
	a = m.M
	o = v
	goto d
l:
	n = g
	goto e
v:
	ao = base.I32_rem_u_s(Q, int32(400))
	if ao != 0 {
		goto l
	}
	n = g + 1
	goto e
w:
	au = base.I32_rem_u_s(R, int32(400))
	if au != 0 {
		l = g
		goto c
	}
	l = g + 1
	goto c
}
func Fn7776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn4626(m, 16910923, l2, 1, 3)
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 19619644 {
		goto j
	}
	B = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910923
	ad = Fn4454(m, aa, 16823403, e)
	a = m.M
	m.G0 = e + 16
a:
	A = 0
f:
	m.G0 = d + 16
	return A
d:
	T = Fn3361(m, h, q, r)
	a = m.M
	if T == 0 {
		A = u
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	U = 16866112
	z = 0
	aA = m.G0
	c = aA - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	s = Fn5126(m, U, z)
	a = m.M
	if s < z {
		t = z
		goto e
	}
	if s != 0 {
		goto l
	}
	t = 19619644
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
	if i == 19619644 {
		o = C
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		goto m
	}
	b = Fn3380(m, i, d+12)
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
	Fn4467(m, am, 16842662)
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
	au = Fn1789(m, as, p+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if av == 0 {
		y = au
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aw, 16788227)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 19619644 {
		goto r
	}
	P = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910923
	ar = Fn4454(m, ao, 16823403, f)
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
		aC = Fn5127(m, c+8, c+4)
		a = m.M
		t = aC
		goto e
	}
	aD = Fn5128(m, c+8, c+4, 0, s)
	a = m.M
	t = aD
	goto e
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn4626(m, 16910937, l2, 1, 3)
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 19619644 {
		goto j
	}
	B = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910937
	ad = Fn4454(m, aa, 16823403, e)
	a = m.M
	m.G0 = e + 16
a:
	A = 0
f:
	m.G0 = d + 16
	return A
d:
	T = Fn3362(m, h, q, r)
	a = m.M
	if T == 0 {
		A = u
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	U = 16866112
	z = 0
	aA = m.G0
	c = aA - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	s = Fn5126(m, U, z)
	a = m.M
	if s < z {
		t = z
		goto e
	}
	if s != 0 {
		goto l
	}
	t = 19619644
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
	if i == 19619644 {
		o = C
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		goto m
	}
	b = Fn3380(m, i, d+12)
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
	Fn4467(m, am, 16842662)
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
	au = Fn1789(m, as, p+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if av == 0 {
		y = au
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aw, 16788227)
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 19619644 {
		goto r
	}
	P = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910937
	ar = Fn4454(m, ao, 16823403, f)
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
		aC = Fn5127(m, c+8, c+4)
		a = m.M
		t = aC
		goto e
	}
	aD = Fn5128(m, c+8, c+4, 0, s)
	a = m.M
	t = aD
	goto e
}
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, q, d, N, j, r, s, k, x, t, u, l, f, c, O, P int32
	var Q, n, R, y, z, A, B, S, v, w, C, T, o, D, E, U int32
	var F, g, G, V, H, W, I, X, e, h, Y, Z, i, p, J, K int32
	var b int32
	_ = Z
	L = m.G0
	q = L - 16
	m.G0 = q
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	r = l1 + 16
	s = N + d
d:
	k = 0
	x = Fn4625(m, r, d, l2, k, 19903544, k, 2, k, k, q+8)
	a = m.M
	if x != 0 {
		t = x
		u = s
		goto e
	}
	b = -1
a:
	m.G0 = q + 16
	return b
e:
	l = -1
	if u != 0 {
		goto i
	}
	e = 0
	h = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y < 1 {
		goto j
	}
	Z = Fn7813(m, l0)
	a = m.M
j:
	i = 0
	if e == i {
		b = i
		goto a
	}
	p = Fn7819(m, l0, e)
	a = m.M
	if p != 0 {
		goto k
	}
	b = -1
	goto a
h:
	j = l1 + 16
	if j == 0 {
		r = j
		s = d
		goto d
	}
	if 3 <= uint32(d) {
		r = j
		s = d
		goto d
	}
	t = j
	u = d
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 1 {
		goto l
	}
	if f != 0 {
		e = f
		h = l
		goto b
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if c == 0 {
		e = f
		h = l
		goto b
	}
	if c == 19619644 {
		e = f
		h = l
		goto b
	}
	if c != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	F = -1
n:
	g = F
g:
	if g != -1 {
		goto o
	}
	G = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if H == G {
		I = G
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = W
p:
	if I != 0 {
		b = -1
		goto a
	}
q:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, X, 16884734)
	a = m.M
	b = -1
	goto a
o:
	if -1 < g {
		e = f
		h = g
		goto b
	}
	goto q
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		R = *(*int32)(unsafe.Add(a, uint32(c+12)))
		g = R * (1 - n&3)
		goto g
	}
	y = 3
	z = int32(uint32(n) >> (uint(y) % 32))
	A = n & y
	B = z<<2 + c
	S = *(*int32)(unsafe.Add(a, uint32(B+8)))
	v = S
	w = B + 4
	C = z + -1
r:
	if 3 < uint32(v) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	o = T | v<<30
	D = C + -1
	if 0 < D {
		v = o
		w = w + -4
		C = D
		goto r
	}
	if o < 0 {
		goto s
	}
	g = o * (1 - A)
	goto g
c:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, U, 16800745)
	a = m.M
	goto f
s:
	if uint32(A) < 2 {
		goto c
	}
	E = -2147483648
	if o == E {
		F = E
		goto n
	}
	goto c
k:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		b = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	if K != 0 {
		b = i
		goto a
	}
	Fn2323(m, p)
	a = m.M
	b = i
	goto a
}
func Fn7827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, Z, aa, q, r, ab, ac, s, t, u, v, w, x, ad, e, i int32
	var ae, y, j, c, k, z, A, f, B, l, d, C, n, D, E, F int32
	var G, H, I, J, K, o, L, N, O, b, af, ag, ah, ai, aj, ak int32
	var al, P, Q, R, S, T, U, g, V, p, W, X, Y int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(l1) < uint32(h) {
		if l2 != 0 {
			B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			l = B + l1
			d = int32(uint32(l) >> 6)
			C = 1
			if (h+C)>>(uint(C)%32) < l1 {
				R = l0 + 16
				S = int32(uint32(h+B+-1)>>6) - d + 1
				for {
					T = *(*int32)(unsafe.Add(a, uint32(R)))
					U = S + -1
					if 0 < U {
						R = T
						S = U
						continue
					}
					break
					break
				}
				g = T
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				if d == 0 {
					g = n
				} else {
					D = d & 7
					if D == 0 {
						o = n
						L = d
					} else {
						E = n
						F = D
						G = d
						for {
							H = -1
							I = G + H
							J = *(*int32)(unsafe.Add(a, uint32(E+260)))
							K = F + H
							if K != 0 {
								E = J
								F = K
								G = I
								continue
							}
							break
							break
						}
						o = J
						L = I
					}
					if uint32(l) < 512 {
						g = o
					} else {
						N = o
						O = L + 8
						for {
							b = 260
							af = *(*int32)(unsafe.Add(a, uint32(N+b)))
							ag = *(*int32)(unsafe.Add(a, uint32(af+b)))
							ah = *(*int32)(unsafe.Add(a, uint32(ag+b)))
							ai = *(*int32)(unsafe.Add(a, uint32(ah+b)))
							aj = *(*int32)(unsafe.Add(a, uint32(ai+b)))
							ak = *(*int32)(unsafe.Add(a, uint32(aj+b)))
							al = *(*int32)(unsafe.Add(a, uint32(ak+b)))
							P = *(*int32)(unsafe.Add(a, uint32(al+b)))
							Q = O + -8
							if 8 < Q {
								N = P
								O = Q
								continue
							}
							break
							break
						}
						g = P
					}
				}
			}
			V = g + l&63<<2 + 4
			p = *(*int32)(unsafe.Add(a, uint32(V)))
			W = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < W {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
			}
			*(*int32)(unsafe.Add(a, uint32(V))) = l2
			X = *(*int32)(unsafe.Add(a, uint32(p)))
			if 1073741823 < X {
			} else {
				Y = X + -1
				*(*int32)(unsafe.Add(a, uint32(p))) = Y
				if Y != 0 {
				} else {
					Fn2323(m, p)
					a = m.M
				}
			}
			return 0
		}
		aa = Fn7847(m, l0, 0-l1)
		a = m.M
		if aa != 0 {
			f = -1
		} else {
			q = l0 + 8
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			if r != 0 {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(q))) = s
				t = l0 + 20
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = 1
				w = u + v
				*(*int32)(unsafe.Add(a, uint32(t))) = w
				x = l0 + 28
				ad = *(*int32)(unsafe.Add(a, uint32(x)))
				*(*int32)(unsafe.Add(a, uint32(x))) = ad + v
				e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				i = *(*int32)(unsafe.Add(a, uint32(e+u<<2+4)))
				if w != 64 {
					c = i
				} else {
					if s == 0 {
						*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
						c = i
					} else {
						ae = *(*int32)(unsafe.Add(a, uint32(e+260)))
						y = l0 + 36
						j = *(*int32)(unsafe.Add(a, uint32(y)))
						if 15 < j {
							Fn2582(m, e)
							a = m.M
						} else {
							*(*int32)(unsafe.Add(a, uint32(y))) = j + 1
							*(*int32)(unsafe.Add(a, uint32(l0+j<<2+40))) = e
						}
						*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
						*(*int32)(unsafe.Add(a, uint32(l0+12))) = ae
						c = i
					}
				}
			} else {
				ab = 0
				ac = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4467(m, ac, 16885588)
				a = m.M
				c = ab
			}
			k = Fn7847(m, l0, l1)
			a = m.M
			z = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < z {
				f = k
			} else {
				A = z + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = A
				if A != 0 {
					f = k
				} else {
					Fn2323(m, c)
					a = m.M
					f = k
				}
			}
		}
		return f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, Z, 16906302)
	a = m.M
	return -1
}
func Fn7844(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, q, T, 16896653)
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
	b = Fn591(m, l1)
	a = m.M
	if b == h {
		c = h
		goto a
	}
	if y != 0 {
		goto k
	}
	U = Fn7833(m, b)
	a = m.M
	return U
j:
	k = Fn7844(m, l0, d)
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
	Fn2323(m, d)
	a = m.M
	return k
b:
	d = g
	goto e
h:
	f = 0
	e = Fn1692(m, f)
	a = m.M
	if e == f {
		g = f
		goto b
	}
	i = Fn1709(m, e, l1)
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
	Fn2323(m, e)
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
	Fn2323(m, i)
	a = m.M
f:
	g = e
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 266287972415
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+112)))
n:
	z = m.T0[X].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if z == 0 {
		goto o
	}
	Y = Fn7838(m, l0, z, y)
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
	Fn2323(m, b)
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
	ab = *(*int32)(unsafe.Add(a, _consts[157]))
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if F == l {
		G = l
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ad
q:
	ae = Fn4470(m, G, ab)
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
	Fn2323(m, j)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(L <= 1073741823) {
		return 19619644
	}
	P = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = 19619644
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
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, d, e, q, r, l, J, g, s, t, K, L, N, u, O, P int32
	var Q, R, S, h, T, f, U, V, W, X, Y, Z, aa, ab, ac, b int32
	var n, ad, ae, v, w, af, x, y, ag, ah, o, z, ai, aj, ak, A int32
	var p, B, al, i, C, D, j, am, an, E, ao, F, k, G, H, ap int32
	var c int32
	_, _ = S, ak
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	if l2 == 0 {
		goto e
	}
	if 1 < uint32(l3) {
		goto e
	}
	if l4 == 0 {
		r = l2
		goto l
	}
e:
	e = 0
	q = Fn4625(m, l2, l3, e, l4, 19906004, e, 1, e, e, d+12)
	a = m.M
	if q == e {
		c = e
		goto a
	}
	r = q
l:
	if l3 < 1 {
		f = -1
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	J = m.G0
	g = J - 16
	m.G0 = g
	if l == 19619644 {
		h = 1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if t == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if K == 0 {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn507(m, l, N)
	a = m.M
	if u != -1 {
		goto m
	}
	O = Fn4469(m)
	a = m.M
	if O != 0 {
		h = L
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = u
	h = 1
b:
	m.G0 = g + 16
	if h != 0 {
		goto n
	}
	c = 0
a:
	m.G0 = d + 16
	return c
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < U {
		goto o
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, W, 16902160)
	a = m.M
	c = V
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = T
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4454(m, R, 17024217, g)
	a = m.M
	h = Q
	goto b
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if X&2 == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
		aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
		*(*int32)(unsafe.Add(a, uint32(d))) = 16881004
		ab = Fn4454(m, aa, 16834061, d)
		a = m.M
		c = ab
		goto a
	}
	if !(-1 < f) {
		ac = Fn7939(m, l0, l1)
		a = m.M
		c = ac
		goto a
	}
	b = Fn774(m, f, 0)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if n == 0 {
		v = b
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if ad == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n+20)))
	w = ae
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 2147483647
	if uint32(f) < uint32(x) {
		goto r
	}
	y = x
i:
	ag = Fn4657(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ah
	o = Fn9186(m, af, w, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4658(m, ag)
	a = m.M
	if -1 < o {
		goto j
	}
	if z != 27 {
		goto j
	}
	ai = Fn7545(m)
	a = m.M
	if ai == 0 {
		goto i
	}
	A = 27
s:
	*(*int32)(unsafe.Add(a, _consts[13])) = A
	p = -1
t:
	if p != -1 {
		goto u
	}
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	if b == B {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	if am != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214]))) = b
w:
	if al != 6 {
		c = B
		goto a
	}
	E = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ao + 88
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if k == E {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	c = 19619644
	goto a
h:
	w = v
	goto q
p:
	v = n + 16
	goto h
u:
	ap = Fn776(m, b, p)
	a = m.M
	c = ap
	goto a
r:
	y = f
	goto i
j:
	if -1 < o {
		p = o
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, _consts[161]))
	ak = Fn4497(m, aj)
	a = m.M
	A = z
	goto s
k:
	goto w
v:
	Fn2582(m, b)
	a = m.M
	goto k
}
func Fn7941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, P, b, k, u, v, q, Q, R, w, S, d, T, U, V, x int32
	var W, y, X, Y, Z, aa, ab, ac, ad, ae, z, A, B, af, ag, r int32
	var C, ah, ai, aj, D, c, ak, al, E, am, F, l, G, H, an, n int32
	var o, ao, ap, g, aq, I, p, J, K, f, ar, L, N, s, t, O int32
	var h, e, as int32
	var i int64
	_, _, _, _ = W, aj, aq, ar
	j = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	if l2 == j {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		q = l2
		goto g
	}
d:
	k = 0
	u = 1
	v = Fn4625(m, l2, l3, k, l4, 19906048, u, u, k, k, b+60)
	a = m.M
	if v == k {
		e = j
		goto a
	}
	q = v
g:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = Fn524(m, Q, b+16, 1)
	a = m.M
	if -1 < R {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 19619644 {
		goto i
	}
	x = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16798012
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16851006
	W = Fn4454(m, T, 16823403, d)
	a = m.M
	m.G0 = d + 16
	e = j
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as == 0 {
		goto k
	}
	Fn519(m, b+16)
	a = m.M
k:
	m.G0 = b + 64
	return e
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < y {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Y, 16902160)
	a = m.M
	e = X
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(w+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	x = V
	goto j
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z&2 == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
		ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16881004
		ad = Fn4454(m, ac, 16834061, b)
		a = m.M
		e = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto m
	}
	B = A
e:
	af = Fn4657(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ag
	r = Fn9186(m, y, ae, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4658(m, af)
	a = m.M
	if -1 < r {
		goto f
	}
	if C != 27 {
		goto f
	}
	ah = Fn7545(m)
	a = m.M
	if ah == 0 {
		goto e
	}
	D = 27
n:
	*(*int32)(unsafe.Add(a, _consts[13])) = D
	c = -1
o:
	if c != -1 {
		goto p
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	if al != 6 {
		e = ak
		goto a
	}
	E = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	F = am + 88
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if l == E {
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
	e = 19619644
	goto a
p:
	if 1029 < uint32(c+5) {
		goto q
	}
	h = c<<4 + 19674560
b:
	e = h
	goto a
m:
	B = z
	goto e
f:
	if -1 < r {
		c = r
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, _consts[161]))
	aj = Fn4497(m, ai)
	a = m.M
	D = C
	goto n
q:
	if 2147483646 < uint32(c+1073741823) {
		goto r
	}
	an = 0
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	if o == an {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = ap + -1
	Fn2386(m, o)
	a = m.M
	p = o
t:
	J = c >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(p+K))) = int32(uint32(c)>>30)&2 | K
	h = p
	goto b
r:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto u
	}
	ar = Fn4493(m)
	a = m.M
	h = 0
	goto b
s:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		aq = Fn4493(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = I + 1
v:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto t
u:
	L = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = N + 1
w:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(c)>>30)&2 | 16
	s = f + 12
	t = c ^ L - L
x:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	O = int32(uint32(t) >> 30)
	if O != 0 {
		s = s + 4
		t = O
		goto x
	}
	h = f
	goto b
}
func Fn7963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, d, R, h, S, T, U, e, V, b, W, s, t, u, i, v int32
	var w, f, X, x, j, k, y, z, Y, l, A, B, Z, aa, g, ab int32
	var C, D, n, o, E, F, ac, p, G, H, I, J, q, K, r, L int32
	var ad, ae, N, O, af, ag, c, P int32
	Q = m.G0
	d = Q - 48
	m.G0 = d
	R = Fn524(m, l1, d+4, 8)
	a = m.M
	if 0 <= R {
		goto h
	}
	P = -1
i:
	m.G0 = d + 48
	return P
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, S, 16996673)
	a = m.M
	c = -1
a:
	Fn519(m, d+4)
	a = m.M
	P = c
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(T < 1) {
		U = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, U, 16923658)
		a = m.M
		c = -1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		c = 0
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = V + e
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(b) <= uint32(W) {
		goto k
	}
	if b < 0 {
		goto l
	}
	s = 8
	t = l0 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	i = *(*int32)(unsafe.Add(a, uint32(u+s)))
	if uint32(int32(uint32(i)>>1)) <= uint32(b) {
		goto m
	}
	f = b + 1
e:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X == 1 {
		goto n
	}
	x = 0
	j = Fn770(m, x, f)
	a = m.M
	if j == x {
		goto b
	}
	k = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if y == 0 {
		goto o
	}
	z = 16
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, j+z, Y+z, y)
o:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
	g = 0
d:
	if !(0 <= g) {
		c = -1
		goto a
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if q <= r {
		N = q
		O = J
		goto p
	}
	L = q - r
	if L == 0 {
		goto q
	}
	base.MemoryFill(m, J+r+16, int32(0), L)
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = ad
	O = ae
p:
	if e == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, O+N+16, af, e)
r:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(b) <= uint32(ag) {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	c = e
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab == 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(C) < uint32(b) {
		goto s
	}
	D = C
t:
	n = Fn770(m, 0, D)
	a = m.M
	if n != 0 {
		goto u
	}
	I = -1
v:
	if 0 <= I {
		goto f
	}
	c = -1
	goto a
b:
	g = -1
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aa, 16905793)
	a = m.M
	goto b
m:
	if !(uint32(i) <= uint32(b)) {
		g = 0
		goto d
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(i), float64(1.125)), base.F64_convert_i32_u(b)) != 0 {
		goto w
	}
	v = 3
	if uint32(b) < 9 {
		goto x
	}
	w = 6
y:
	f = int32(uint32(b)>>(uint(v)%32)) + b + w
	goto e
w:
	f = b + 1
	goto e
x:
	w = v
	goto y
c:
	g = 0
	goto d
n:
	Z = Fn816(m, t, f)
	a = m.M
	if Z < 0 {
		goto b
	}
	goto c
s:
	D = b
	goto t
u:
	o = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if E == 0 {
		goto z
	}
	F = 16
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, n+F, ac+F, E)
z:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	I = 0
	goto v
}
func Fn8006(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, I, J, p, K, q, f, r, L, g, N, h, O, s, t int32
	var i, u, v, P, j, Q, w, R, S, T, U, k, x, y, V, W int32
	var l, d, z, X, Y, n, Z, aa, A, B, C, e, ab, o, D, E int32
	var F, G, b int32
	_, _ = U, aa
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < I {
		goto h
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if K == J {
		goto i
	}
	Fn4467(m, p, 16930740)
	a = m.M
	b = 0
a:
	m.G0 = c + 16
	return b
h:
	q = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 19904408
	L = m.G0
	g = L - 16
	m.G0 = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if N&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if h == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if O == r {
		k = h
		goto c
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(f+172)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if t < 2 {
		goto b
	}
	i = s + 20
	u = t + -1
k:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if P&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(v+448)))
	if j == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if Q == r {
		k = j
		goto c
	}
d:
	w = u + -1
	if w != 0 {
		i = i + 4
		u = w
		goto k
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4454(m, T, 16899538, g)
	a = m.M
	k = S
c:
	m.G0 = g + 16
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	V = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if x == V {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if x == W {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	l = 0
	d = Fn920(m, 19719700, c+12, -2147483647, l)
	a = m.M
	if d == l {
		b = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if X&8 != 0 {
		e = d
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	n = 0
	Z = *(*int32)(unsafe.Add(a, _consts[161]))
	aa = Fn4454(m, Z, 17023511, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		b = n
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		F = n
		G = d
		goto g
	}
	b = n
	goto a
i:
	Fn4467(m, p, 16798682)
	a = m.M
	b = 0
	goto a
g:
	Fn2323(m, G)
	a = m.M
	b = F
	goto a
f:
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ab == 0 {
		goto l
	}
	b = e
	goto a
e:
	C = Fn8007(m, l0, -1)
	a = m.M
	if C != 0 {
		e = C
		goto f
	}
	b = 0
	goto a
l:
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		b = o
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		b = o
		goto a
	}
	F = o
	G = e
	goto g
}
func Fn8139(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, B, n, g, b, h, C, D, o, p, d, c, i, E, q, r int32
	var e, s, F, j, G, H, I, t, u, v, k, w, J, x, y, z int32
	var A, f int32
	_ = H
	l = l0 + 24
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == 1 {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	n = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	b = Fn3264(m, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	if C != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216]))) = g
g:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	p = -1
	if b == o {
		f = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = d + 1
	if c < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(i)>>1)) <= uint32(c) {
		goto h
	}
	e = d + 2
c:
	if 1073741823 < uint32(e) {
		goto b
	}
	s = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	j = Fn2581(m, F, e<<2)
	a = m.M
	if j != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn1228(m, G)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		f = p
		goto a
	}
	u = -1
	v = t + u
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		f = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
a:
	return f
f:
	Fn2582(m, g)
	a = m.M
	goto g
d:
	w = 0
	if k == w {
		goto k
	}
	if -1 < d {
		goto l
	}
k:
	Fn4503(m, 16937790, 2558)
	a = m.M
	x = 0
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if x != 0 {
		goto n
	}
	A = -1
o:
	f = A
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e
	k = j
	goto d
b:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, I, 16905793)
	a = m.M
	goto j
h:
	if !(uint32(i) <= uint32(c)) {
		E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		k = E
		goto d
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(i), float64(1.125)), base.F64_convert_i32_u(c)) != 0 {
		goto p
	}
	q = 3
	if uint32(c) < 9 {
		goto q
	}
	r = 6
r:
	e = int32(uint32(c)>>(uint(q)%32)) + c + r
	goto c
p:
	e = d + 2
	goto c
q:
	r = q
	goto r
l:
	J = Fn3322(m, b, k, d, w)
	a = m.M
	x = J
	goto m
n:
	A = 0
	goto o
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, h, F, t, ao, u, ap, o, G, H, aq, ar, as, I, at, au int32
	var av, aw, ax, p, ay, q, J, az, aA, aB, aC, aD, K, L, aE, N int32
	var aF, c, O, P, r, e, v, aG, Q, R, j, S, aH, w, aI, aJ int32
	var T, U, V, W, aK, X, Y, Z, k, aa, ab, x, y, aL, aM, d int32
	var z, ac, A, s, aN, ad, aO, aP, aQ, ae, aR, b, aS, aT, af, ag int32
	var ah, B, l, ai, n, aj, aU, C, aV, D, i, ak, al, aW, am, aX int32
	var aY, aZ, a0, E, f, g int32
	_, _ = ax, aI
	an = m.G0
	h = an - 16
	m.G0 = h
	F = -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	if uint32(l2) < 2 {
		goto m
	}
	t = 0
	ao = Fn4626(m, 16896780, l2, t, 1)
	a = m.M
	if ao == t {
		g = t
		goto a
	}
m:
	if l2 < 1 {
		q = F
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = m.G0
	o = ap - 16
	m.G0 = o
	if u == 19619644 {
		p = 1
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if H == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+132)))
	if aq == 0 {
		goto f
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	I = Fn507(m, u, as)
	a = m.M
	if I != -1 {
		goto n
	}
	at = Fn4469(m)
	a = m.M
	if at != 0 {
		p = ar
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = I
	p = 1
d:
	m.G0 = o + 16
	if p != 0 {
		goto o
	}
	g = 0
a:
	m.G0 = h + 16
	return g
e:
	J = 0
	az = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if J < az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aA, 16798682)
	a = m.M
	g = J
	goto a
o:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = ay
	goto e
f:
	au = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = Fn4454(m, aw, 17024217, o)
	a = m.M
	p = av
	goto d
p:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aB != 0 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aD, 16902160)
		a = m.M
		g = aC
		goto a
	}
	K = 0
	L = l0 + 24
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if aE == 1 {
		k = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	N = l0 + 28
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	c = Fn3265(m, aF)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = -1
	if c == O {
		k = P
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = r + 1
	if e < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(v)>>1)) <= uint32(e) {
		goto q
	}
	j = r + 2
h:
	if 1073741823 < uint32(j) {
		goto g
	}
	S = l0 + 8
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	w = Fn2581(m, aH, j<<2)
	a = m.M
	if w != 0 {
		goto r
	}
	aI = Fn4493(m)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		k = P
		goto c
	}
	U = -1
	V = T + U
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		k = U
		goto c
	}
	Fn2323(m, c)
	a = m.M
	aa = -1
t:
	if aa < 0 {
		g = K
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < ab {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, _consts[217]))
	g = aL
	goto a
c:
	aa = k
	goto t
i:
	aK = Fn3321(m, c, W, r, 0)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if aK != 0 {
		goto v
	}
	Z = -1
w:
	k = Z
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = j
	W = w
	goto i
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aJ, 16905793)
	a = m.M
	goto s
q:
	if !(uint32(v) <= uint32(e)) {
		aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		W = aG
		goto i
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(v), float64(1.125)), base.F64_convert_i32_u(e)) != 0 {
		goto x
	}
	Q = 3
	if uint32(e) < 9 {
		goto y
	}
	R = 6
z:
	j = int32(uint32(e)>>(uint(Q)%32)) + e + R
	goto h
x:
	j = r + 2
	goto h
y:
	R = Q
	goto z
v:
	Z = 0
	goto w
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = aM + y<<2
	z = ab - y
	if q < z {
		goto A
	}
	ac = z
B:
	if q < 0 {
		goto C
	}
	A = ac
D:
	s = d + A<<2
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	aO = int32(*(*int8)(unsafe.Add(a, uint32(l0+35))))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(l0+34))))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ae = Fn8063(m, aO, aP, aQ, 4, d, s, h+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if ae < ad {
		goto E
	}
	b = ae
F:
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + b
	if -1 < b {
		goto G
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aT, 16884468)
	a = m.M
	f = aS
b:
	g = f
	goto a
A:
	ac = q
	goto B
C:
	A = z
	goto D
E:
	b = A
	goto F
G:
	switch int32(3) {
	case 0:
		goto H
	case 1:
		goto I
	default:
	case 3:
		goto J
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, a0, 16921526)
	a = m.M
	E = aZ
k:
	f = E
	goto b
J:
	aY = Fn3318(m, d, b)
	a = m.M
	f = aY
	goto b
I:
	aX = Fn3317(m, d, b)
	a = m.M
	f = aX
	goto b
H:
	switch b {
	case 0:
		E = 19697544
		goto k
	case 1:
		goto K
	default:
	}
	B = d + b
	l = d
L:
	ai = 127
	if uint32(B) <= uint32(l) {
		D = ai
		goto l
	}
	if l&3 == 0 {
		goto M
	}
	C = l
N:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if -1 < aV {
		l = C + 1
		goto L
	}
O:
	D = 255
l:
	i = Fn3297(m, b, D)
	a = m.M
	if i != 0 {
		goto P
	}
	f = 0
	goto b
K:
	af = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ag = af & 255
	if af < 0 {
		goto Q
	}
	ah = ag*24 + 19724404
R:
	f = ah
	goto b
Q:
	ah = ag<<5 + 19723380
	goto R
M:
	n = l
S:
	aj = n + 4
	if uint32(B) < uint32(aj) {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if aU&-2139062144 == 0 {
		n = aj
		goto S
	}
	goto O
T:
	if n == B {
		D = ai
		goto l
	}
	C = n
	goto N
P:
	ak = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ak&32 == 0 {
		goto U
	}
	if ak&64 != 0 {
		goto V
	}
	al = 28
W:
	am = i + al
X:
	if b == 0 {
		E = i
		goto k
	}
	base.MemoryCopy(m, am, d, b)
	f = i
	goto b
U:
	aW = *(*int32)(unsafe.Add(a, uint32(i+28)))
	am = aW
	goto X
V:
	al = 20
	goto W
}
func Fn8156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, am, d, an, ao, ap, aq, ar, as, q, G, at, c, u, H, I int32
	var au, J, K, L, i, v, j, e, av, aw, N, O, P, w, n, Q int32
	var o, R, ax, x, ay, y, k, S, T, az, U, aA, aB, aC, aD, z int32
	var h, f, p, r, V, W, aE, aF, A, s, X, Y, Z, aa, B, ab int32
	var aG, ac, aH, ad, C, ae, af, D, ag, aI, ah, ai, E, aJ, b, t int32
	var aK, aL, aM, l, aj, ak, al, g int32
	F = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if F < an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ao, 16798682)
	a = m.M
	g = F
a:
	m.G0 = d + 16
	return g
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if ap != 0 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ar, 16902160)
		a = m.M
		g = aq
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if as != 2 {
		goto j
	}
	q = 0
	G = l0 + 28
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	c = Fn3265(m, at)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	if c == q {
		i = q
		goto b
	}
	u = Fn3246(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	if u != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		i = q
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		i = q
		goto b
	}
	Fn2323(m, c)
	a = m.M
	v = 0
e:
	f = v
l:
	p = 0
	if f == p {
		g = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if r != 0 {
		goto m
	}
	V = 19619644
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		D = V
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = W + 1
	D = V
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	if ag != 0 {
		goto n
	}
	ah = 19619644
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	ai = 17018041
	E = 0
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	t = Fn5126(m, ai, E)
	a = m.M
	if t < E {
		l = E
		goto d
	}
	if t != 0 {
		goto p
	}
	l = 19619644
d:
	m.G0 = b + 16
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		g = l
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		g = l
		goto a
	}
	al = l
q:
	Fn2323(m, f)
	a = m.M
	g = al
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < e {
		goto r
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aw, 16884468)
	a = m.M
	h = av
c:
	f = h
	goto l
b:
	v = i
	goto e
k:
	au = Fn3255(m, u, c)
	a = m.M
	if au == 0 {
		goto s
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		i = J
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		i = J
		goto b
	}
	Fn2323(m, c)
	a = m.M
	v = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	i = c
	goto b
r:
	switch int32(3) {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 3:
		goto v
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aD, 16921526)
	a = m.M
	z = aC
g:
	h = z
	goto c
v:
	aB = Fn3318(m, j, e)
	a = m.M
	h = aB
	goto c
u:
	aA = Fn3317(m, j, e)
	a = m.M
	h = aA
	goto c
t:
	switch e {
	case 0:
		z = 19697544
		goto g
	case 1:
		goto w
	default:
	}
	w = j + e
	n = j
x:
	Q = 127
	if uint32(w) <= uint32(n) {
		y = Q
		goto h
	}
	if n&3 == 0 {
		goto y
	}
	x = n
z:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -1 < ay {
		n = x + 1
		goto x
	}
A:
	y = 255
h:
	k = Fn3297(m, e, y)
	a = m.M
	if k != 0 {
		goto B
	}
	h = 0
	goto c
w:
	N = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	O = N & 255
	if N < 0 {
		goto C
	}
	P = O*24 + 19724404
D:
	h = P
	goto c
C:
	P = O<<5 + 19723380
	goto D
y:
	o = n
E:
	R = o + 4
	if uint32(w) < uint32(R) {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&-2139062144 == 0 {
		o = R
		goto E
	}
	goto A
F:
	if o == w {
		y = Q
		goto h
	}
	x = o
	goto z
B:
	S = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if S&32 == 0 {
		goto G
	}
	if S&64 != 0 {
		goto H
	}
	T = 28
I:
	U = k + T
J:
	if e == 0 {
		z = k
		goto g
	}
	base.MemoryCopy(m, U, j, e)
	h = k
	goto c
G:
	az = *(*int32)(unsafe.Add(a, uint32(k+28)))
	U = az
	goto J
H:
	T = 20
	goto I
m:
	if r == 0 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&32 != 0 {
		goto L
	}
K:
	Fn4503(m, 16937485, 4552)
	a = m.M
	C = 0
M:
	if C != 0 {
		D = C
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		g = p
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		g = p
		goto a
	}
	al = p
	goto q
L:
	A = 0
	s = Fn2003(m, r, A)
	a = m.M
	if s == A {
		ad = A
		goto N
	}
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = s + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	ab = s + -4
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aG&3
	ac = X + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = B
	ad = s
N:
	C = ad
	goto M
n:
	ah = ag
	goto o
p:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if t == 1 {
		aL = Fn5127(m, b+8, b+4)
		a = m.M
		l = aL
		goto d
	}
	aM = Fn5128(m, b+8, b+4, 0, t)
	a = m.M
	l = aM
	goto d
}
func Fn8179(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, q, r, d, s, e, i, t, u, v, w, x, Q, j int32
	var y, f, k, z, A, B, l, R, S, C, D, T, E, U, F, n int32
	var V, W, G, X, H, Y, I, Z, J, g, K, L, h, N, O, P int32
	var b int32
	o = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	c = l0 + 12
	q = p
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		l = r
		goto e
	}
	d = Fn592(m, q)
	a = m.M
	if d != 0 {
		goto h
	}
	s = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		b = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		B = e
		goto f
	}
	b = i
a:
	return b
b:
	b = 0
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+112)))
	C = m.T0[S].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
	D = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if E == D {
		F = D
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = U
i:
	if F == 0 {
		goto c
	}
	n = 0
	V = *(*int32)(unsafe.Add(a, _consts[157]))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if G == n {
		H = n
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = X
j:
	Y = Fn4470(m, H, V)
	a = m.M
	if Y == 0 {
		b = n
		goto a
	}
	I = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Z + 88
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if g == I {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		q = P
		goto g
	}
	goto b
f:
	Fn2323(m, B)
	a = m.M
	goto b
h:
	v = Fn591(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		j = v
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Q
k:
	if j != 0 {
		l = j
		goto e
	}
	y = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	B = f
	goto f
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, ah, f, ai, l, aj, A, B, n, C, D, ak, o, al, E, am int32
	var an, ao, ap, p, aq, g, F, ar, as, at, h, G, au, av, aw, ax int32
	var ay, i, H, I, az, J, K, q, aA, aB, j, r, s, L, N, O int32
	var t, P, aC, Q, u, v, w, aD, R, aE, aF, aG, aH, d, aI, aJ int32
	var aK, S, aL, e, x, aM, c, T, y, U, V, aN, aO, W, X, b int32
	var Y, aP, Z, aa, k, aQ, ab, ac, ad, ae, af, aR, ag, aS int32
	_, _, _ = ap, ay, aL
	z = 19911964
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn4454(m, ao, 16899538, f)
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
	az = Fn4626(m, 16843242, H, I, I)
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
	if au == 19611248 {
		goto o
	}
	Fn4503(m, 16938006, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16843242
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = Fn4454(m, ax, 16804505, h)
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
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 19619644 {
		goto s
	}
	S = 16896318
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16843242
	aL = Fn4454(m, aI, 16823403, d)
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
	b = Fn4589(m, X, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != T))<<3)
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
	Fn2386(m, b)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aP&4 == 0 {
		goto k
	}
	Fn2054(m, b, c)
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
	u = base.B2i32(j == 19638760)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	return b
C:
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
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
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, B, C, al, D, E, F, am, G, an, ao, ap, H, d, p, aq int32
	var v, ar, as, l, q, at, I, J, K, L, N, g, O, P, au, Q int32
	var R, S, av, T, aw, w, h, x, U, e, b, ax, ay, az, V, r int32
	var c, aA, aB, aC, aD, aE, f, W, aF, X, n, y, i, s, aG, z int32
	var aH, aI, Y, o, t, aJ, Z, aa, ab, ac, ad, j, ae, af, aK, ag int32
	var ah, ai, aL, aj, aM, u, k, aN, aO, ak int32
	A = 19619644
	if l2 == A {
		goto e
	}
	B = l1 << 1
	C = B + -2
	al = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if al <= C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	E = *(*int32)(unsafe.Add(a, uint32(D+C<<2)))
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(D+B<<2+-4)))
	if F != 0 {
		goto l
	}
e:
	if l3 == 0 {
		ak = A
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if am == 0 {
		goto m
	}
	G = 4
	an = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2+G)))
	if ao != 19575216 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ap != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H <= 1073741823 {
		goto n
	}
	return l2
i:
	return ak
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	e = base.I32_div_s(F-x, U)
	b = base.I32_div_s(E-x, U)
	if e < b {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if ax == 0 {
		goto p
	}
	if b != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ay != 19575216 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e != az {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V <= 1073741823 {
		goto q
	}
	return l2
m:
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if d < p {
		goto r
	}
	aq = Fn3457(m, l2)
	a = m.M
	h = aq
a:
	return h
j:
	if an != 0 {
	}
	return 19690960
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
	return l2
r:
	if d < p {
		goto s
	}
	v = p
t:
	if !(-1 < v) {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, as, 16906276)
		a = m.M
		h = ar
		goto a
	}
	if p <= d {
		w = 19697544
		goto g
	}
	l = v - d
	q = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if q&64 == 0 {
		goto u
	}
	if q&32 == 0 {
		goto v
	}
	I = l2 + 20
w:
	J = I + d
	if l != 1 {
		goto x
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	L = K & 255
	if K < 0 {
		goto y
	}
	N = L*24 + 19724404
z:
	h = N
	goto a
s:
	v = d
	goto t
g:
	h = w
	goto a
u:
	R = l2 + 28
	S = int32(uint32(q)>>2) & 7
	if q&32 != 0 {
		T = R
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	T = av
A:
	aw = Fn3316(m, S, T+S*d, l)
	a = m.M
	w = aw
	goto g
v:
	at = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	I = at
	goto w
x:
	g = Fn3297(m, l, 127)
	a = m.M
	if g != 0 {
		goto B
	}
	h = 0
	goto a
y:
	N = L<<5 + 19723380
	goto z
B:
	O = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if O&32 == 0 {
		goto C
	}
	if O&64 != 0 {
		goto D
	}
	P = 28
E:
	Q = g + P
F:
	if l == 0 {
		w = g
		goto g
	}
	base.MemoryCopy(m, Q, J, l)
	h = g
	goto a
C:
	au = *(*int32)(unsafe.Add(a, uint32(g+28)))
	Q = au
	goto F
D:
	P = 20
	goto E
o:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aO, 16996486)
	a = m.M
	ak = aN
	goto i
p:
	s = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if b != 0 {
		goto k
	}
	if e < s {
		goto k
	}
	aG = Fn3457(m, l2)
	a = m.M
	k = aG
b:
	return k
f:
	r = x + b
	c = e - b
	if -1 < c {
		goto G
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aB, 16883995)
	a = m.M
	i = aA
c:
	return i
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
	return l2
G:
	if r == 0 {
		goto H
	}
	if c == 1 {
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		i = aC*24 + 19690980
		goto c
	}
H:
	if c == 0 {
		i = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aE, 16905618)
		a = m.M
		i = aD
		goto c
	}
	f = Fn2589(m, c+17)
	a = m.M
	if f == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = W + 1
J:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(aF)
	n = f
K:
	if r == 0 {
		y = n
		goto h
	}
	if c == 0 {
		y = n
		goto h
	}
	base.MemoryCopy(m, n+16, r, c)
	i = n
	goto c
h:
	i = y
	goto c
I:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		n = X
		goto K
	}
	y = 0
	goto h
k:
	if b < 0 {
		goto L
	}
	if e < s {
		goto M
	}
	z = s
N:
	if -1 < z {
		goto O
	}
L:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aI, 16906276)
	a = m.M
	k = aH
	goto b
O:
	Y = 19697544
	if e < b {
		u = Y
		goto d
	}
	if s <= b {
		u = Y
		goto d
	}
	o = z - b
	t = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if t&64 == 0 {
		goto P
	}
	if t&32 == 0 {
		goto Q
	}
	Z = l2 + 20
R:
	aa = Z + b
	if o != 1 {
		goto S
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ac = ab & 255
	if ab < 0 {
		goto T
	}
	ad = ac*24 + 19724404
U:
	k = ad
	goto b
M:
	z = e
	goto N
d:
	k = u
	goto b
P:
	ah = l2 + 28
	ai = int32(uint32(t)>>2) & 7
	if t&32 != 0 {
		aj = ah
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = aL
V:
	aM = Fn3316(m, ai, aj+ai*b, o)
	a = m.M
	u = aM
	goto d
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	Z = aJ
	goto R
S:
	j = Fn3297(m, o, 127)
	a = m.M
	if j != 0 {
		goto W
	}
	k = 0
	goto b
T:
	ad = ac<<5 + 19723380
	goto U
W:
	ae = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ae&32 == 0 {
		goto X
	}
	if ae&64 != 0 {
		goto Y
	}
	af = 28
Z:
	ag = j + af
aa:
	if o == 0 {
		u = j
		goto d
	}
	base.MemoryCopy(m, ag, aa, o)
	k = j
	goto b
X:
	aK = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ag = aK
	goto aa
Y:
	af = 20
	goto Z
}
func Fn8484(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, d, e, R, S, j, c, k, l, n, T, o, p, q, r int32
	var s, g, t, U, u, V, b, v, W, w, x, X, Y, y, Z, aa int32
	var z, A, ab, ac, B, ad, ae, C, D, af, ag, E, ah, ai, F, G int32
	var aj, ak, H, al, am, I, J, an, ao, K, ap, aq, L, N, ar, as int32
	var O, at, P, Q, h int32
	f = 12
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if e == i {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = S + -1
	Fn2386(m, e)
	a = m.M
	c = e
e:
	k = Fn2580(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	if k != 0 {
		goto f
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
	T = Fn4493(m)
	a = m.M
	o = T
g:
	b = o
h:
	if b == 0 {
		return 0
	}
	v = 0
	W = *(*int32)(unsafe.Add(a, _consts[218]))
	w = Fn3310(m, W)
	a = m.M
	if w == 0 {
		goto a
	}
	x = b + 12
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	Y = *(*int32)(unsafe.Add(a, _consts[219]))
	y = Fn3310(m, Y)
	a = m.M
	if y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = y
	aa = *(*int32)(unsafe.Add(a, _consts[220]))
	z = Fn3310(m, aa)
	a = m.M
	if z == 0 {
		goto a
	}
	A = b + 12
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = z
	ac = *(*int32)(unsafe.Add(a, _consts[221]))
	B = Fn3310(m, ac)
	a = m.M
	if B == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = B
	ae = *(*int32)(unsafe.Add(a, _consts[222]))
	C = Fn3310(m, ae)
	a = m.M
	if C == 0 {
		goto a
	}
	D = b + 12
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(af+16))) = C
	ag = *(*int32)(unsafe.Add(a, _consts[223]))
	E = Fn3310(m, ag)
	a = m.M
	if E == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ah+20))) = E
	ai = *(*int32)(unsafe.Add(a, _consts[224]))
	F = Fn3310(m, ai)
	a = m.M
	if F == 0 {
		goto a
	}
	G = b + 12
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aj+24))) = F
	ak = *(*int32)(unsafe.Add(a, _consts[225]))
	H = Fn3310(m, ak)
	a = m.M
	if H == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(al+28))) = H
	am = *(*int32)(unsafe.Add(a, _consts[226]))
	I = Fn3310(m, am)
	a = m.M
	if I == 0 {
		goto a
	}
	J = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(an+32))) = I
	ao = *(*int32)(unsafe.Add(a, _consts[227]))
	K = Fn3310(m, ao)
	a = m.M
	if K == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ap+36))) = K
	aq = *(*int32)(unsafe.Add(a, _consts[228]))
	L = Fn3310(m, aq)
	a = m.M
	if L == 0 {
		goto a
	}
	N = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(ar+40))) = L
	as = *(*int32)(unsafe.Add(a, _consts[229]))
	O = Fn3310(m, as)
	a = m.M
	if O == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(at+44))) = O
	h = b
c:
	return h
f:
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = c + -4
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | U&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	u = p + 3824
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	b = c
	goto h
d:
	j = Fn4588(m, 19608672)
	a = m.M
	if j == 0 {
		o = i
		goto g
	}
	c = j
	goto e
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		h = v
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		h = v
		goto c
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn8731(m *base.Module, l0 int32) {
	a := m.M
	var x, d, e, h, i, y, j, z, A, k, l, b, f, n, o, B int32
	var p, C, D, q, E, c, g, r, s, F, t, G, H, u, v, I int32
	var J, K, w int32
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[230]))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231])))
	e = int32(int64(x) | int64(int32(2)<<(uint(d)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[230]))) = uint16(e)
	if d < 14 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + i
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231])))
	l = int32(base.Ui32(int32(2)) >> (uint(16-k) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[230]))) = uint16(l)
	b = k + -13
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231]))) = b
	if b < 10 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + o
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n+B))) = uint8(f)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(p+C))) = uint8(D)
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[230]))) = uint16(q)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231])))
	c = E + -9
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231]))) = c
	if c != 16 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + s
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(g)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(t+G))) = uint8(H)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[230]))) = uint16(u)
	w = u
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231]))) = w
g:
	return
a:
	b = d + 3
	f = e
	goto b
c:
	c = b + 7
	g = f
	goto d
e:
	if c < 8 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(v+I))) = uint8(g)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[232]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[230]))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[231])))
	w = K + -8
	goto f
}
func Fn8822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, K, L, N, O, P, Q, R, S, u, T, U, V, W int64
	var X, b, v, Y, Z, d, w, x, e, p, y, z, A, B, aa, f int32
	var j, C, g, ab, k, ac, ad, ae, q, D, r, E, af, ag, F, ah int32
	var h, l, G, i, ai, n, aj, ak, al, s, H, t, I, am, an, J int32
	var ao int32
	c = 0
	X = m.G0
	b = X - 192
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	u = o & 63
	w = base.I32_wrap_i64(u)
	if u == c {
		goto c
	}
	x = w
d:
	if o != 0 {
		goto e
	}
	e = w
f:
	if e == 0 {
		goto g
	}
	p = e & 63
	if p != 0 {
		goto h
	}
	y = 64
i:
	if e != 0 {
		goto j
	}
	z = p
k:
	base.MemoryCopy(m, b+128, Z+e-z, e)
g:
	A = 1
	B = b + 128
	Fn8817(m, b+64, b, A, Y&A, o, B)
	a = m.M
	aa = m.G0
	f = aa - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	j = base.I32_wrap_i64(int64(64))
	if j == 0 {
		goto a
	}
	C = j & 3
	if uint32(j) < 4 {
		D = 0
		goto l
	}
	g = 0
m:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+g))) = uint8(k)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+g+1))) = uint8(k)
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ad+g+2))) = uint8(k)
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(ae+g+3))) = uint8(k)
	q = g + 4
	if j&-4 != q {
		g = q
		goto m
	}
	if C == 0 {
		goto a
	}
	D = q
l:
	r = D
	E = C
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+r))) = uint8(ag)
	F = E + -1
	if F != 0 {
		r = r + 1
		E = F
		goto n
	}
a:
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	if v == 0 {
		goto o
	}
	base.MemoryCopy(m, l1, b+128, v)
o:
	ah = m.G0
	h = ah - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 128
	l = base.I32_wrap_i64(int64(32))
	if l == 0 {
		goto b
	}
	G = l & 3
	if uint32(l) < 4 {
		H = 0
		goto p
	}
	i = 0
q:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+i))) = uint8(n)
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+i+1))) = uint8(n)
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+i+2))) = uint8(n)
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+i+3))) = uint8(n)
	s = i + 4
	if l&-4 != s {
		i = s
		goto q
	}
	if G == 0 {
		goto b
	}
	H = s
p:
	t = H
	I = G
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(am+t))) = uint8(an)
	J = I + -1
	if J != 0 {
		t = t + 1
		I = J
		goto r
	}
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	m.G0 = b + 192
	return ao
c:
	x = 64
	goto d
e:
	e = x
	goto f
h:
	y = p
	goto i
j:
	z = y
	goto k
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, e, v, w, n, o, p, a, j, q, x, y, z, A, r, i int32
	var B, C, k, D, f, s, l, E, t, u, c, d, g int32
	_ = E
	h = -1
	if l2-l1 < 2 {
		g = h
		goto b
	}
	e = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+1))))
	if v != 0 {
		c = l1
		d = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 45 {
		c = l1
		d = e
		goto a
	}
	n = 2
	o = l1 + n
	p = l2 - o
	if p < n {
		g = h
		goto b
	}
	a = o
	j = p
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	switch q + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		c = a
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto g
	default:
	}
	if q != 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+y))))
	switch z {
	case 0, 1, 8:
		c = a
		d = e
		goto a
	default:
	case 6:
		goto h
	case 7:
		goto e
	case 27:
		goto i
	}
d:
	f = a + 2
c:
	s = l2 - f
	if 1 < s {
		a = f
		j = s
		goto f
	}
	g = h
b:
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	g = d
	goto b
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a+4))))
	E = base.B2i32(l == 62)
	if l == 62 {
		goto k
	}
	t = k
l:
	if l == 62 {
		goto m
	}
	u = 0
n:
	c = t
	d = u
	goto a
i:
	r = 2
	i = a + r
	if l2-i < r {
		g = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if B != 0 {
		f = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C != 45 {
		f = i
		goto c
	}
	k = a + 4
	if l2-k < 2 {
		g = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	if D == 0 {
		goto j
	}
	c = k
	d = e
	goto a
e:
	if 4 <= uint32(j) {
		goto o
	}
	return -2
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(x) <= 253 {
		goto d
	}
	c = a
	d = e
	goto a
h:
	if j == 2 {
		return -2
	}
	f = a + 3
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if A&252 != 220 {
		c = a
		d = e
		goto a
	}
	f = a + 4
	goto c
k:
	t = a + 6
	goto l
m:
	u = 13
	goto n
}
func Fn9158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, e, v, w, n, o, p, a, k, q, x, y, z, A, r, i int32
	var B, C, j, D, f, s, l, E, t, u, c, d, g int32
	_ = E
	h = -1
	if l2-l1 < 2 {
		g = h
		goto b
	}
	e = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if v != 0 {
		c = l1
		d = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1+1))))
	if w != 45 {
		c = l1
		d = e
		goto a
	}
	n = 2
	o = l1 + n
	p = l2 - o
	if p < n {
		g = h
		goto b
	}
	a = o
	k = p
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch q + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		c = a
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto g
	default:
	}
	if q != 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+y))))
	switch z {
	case 0, 1, 8:
		c = a
		d = e
		goto a
	default:
	case 6:
		goto h
	case 7:
		goto e
	case 27:
		goto i
	}
d:
	f = a + 2
c:
	s = l2 - f
	if 1 < s {
		a = f
		k = s
		goto f
	}
	g = h
b:
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	g = d
	goto b
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	E = base.B2i32(l == 62)
	if l == 62 {
		goto k
	}
	t = j
l:
	if l == 62 {
		goto m
	}
	u = 0
n:
	c = t
	d = u
	goto a
i:
	r = 2
	i = a + r
	if l2-i < r {
		g = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B != 0 {
		f = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if C != 45 {
		f = i
		goto c
	}
	j = a + 4
	if l2-j < 2 {
		g = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		goto j
	}
	c = j
	d = e
	goto a
e:
	if 4 <= uint32(k) {
		goto o
	}
	return -2
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if uint32(x) <= 253 {
		goto d
	}
	c = a
	d = e
	goto a
h:
	if k == 2 {
		return -2
	}
	f = a + 3
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if A&252 != 220 {
		c = a
		d = e
		goto a
	}
	f = a + 4
	goto c
k:
	t = a + 6
	goto l
m:
	u = 13
	goto n
}
func Fn9170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, e, f, g, h, i, j, k, l, d, n, x, o, p, q int32
	var r, s, y, z, A, t, u, v, c int32
	var B int64
	w = m.G0
	b = w - 176
	m.G0 = b
	e = -1
	switch l1 + e {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
	c = e
a:
	m.G0 = b + 176
	return c
d:
	q = Fn9199(m, l0, b+80)
	a = m.M
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = q
	c = -1
	goto a
c:
	f = b + 80
	g = 0
	base.MemoryFill(m, f, g, int32(96))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(h)
	i = Fn9224(m, f, b+16, 2, b+12)
	a = m.M
	if i != g {
		*(*int32)(unsafe.Add(a, _consts[13])) = i
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	l = k
	d = b + 32
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+-8))))
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = n
	c = -1
	goto a
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	c = p
	goto a
h:
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(B)
	c = 0
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+-6))))
	if x == 1 {
		goto h
	}
	o = l + -1
	if o == 0 {
		goto b
	}
	l = o
	d = d + 32
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	r = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2 + r
	s = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto i
	}
	t = s
j:
	u = y&65531 | t
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(u)
	v = Fn9200(m, l0, u)
	a = m.M
	if v == 0 {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = v
	c = -1
	goto a
i:
	t = r
	goto j
}
func Fn9257(m *base.Module, l0 int32) int32 {
	a := m.M
	var aL, d, aM, aN, aO, h, N, O, aP, P, Q, v, aQ, R, w, n int32
	var aR, S, T, x, aS, y, aT, aU, U, V, z, aV, aW, A, W, aX int32
	var X, aY, B, aZ, a0, C, a1, Y, Z, a2, e, D, aa, E, ab, a3 int32
	var a4, a5, ac, a6, ad, c, a7, o, a8, p, a9, ae, q, ba, F, f int32
	var af, ag, ah, ai, G, aj, ak, al, H, am, an, bb, i, r, b, bc int32
	var bd, ao, ap, aq, ar, be, as, at, bf, s, bg, t, bh, au, u, bi int32
	var I, g, av, aw, ax, ay, J, az, aA, aB, K, aC, aD, bj, j, aE int32
	var aF, aG, L, aH, aI, k, bk, aJ, bl, bm, bn, aK, bo, bp, bq, l int32
	_, _, _, _, _, _, _, _ = aM, aN, aQ, aT, aW, a2, bl, bn
	aL = m.G0
	d = aL - 160
	m.G0 = d
	aM = 19949948
	aN = 19949952
	aO = m.G0
	h = aO - 16
	m.G0 = h
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch N + -46 {
	case 0:
		goto k
	case 1:
		A = l0
		goto f
	default:
	}
	if N != 0 {
		v = l0
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, _consts[233]))
	if Q != 0 {
		A = Q
		goto f
	}
l:
	*(*int32)(unsafe.Add(a, _consts[13])) = 48
	e = -1
g:
	m.G0 = h + 16
	if e == -1 {
		l = -1
		goto e
	}
	D = -1
	aa = 0
	E = *(*int32)(unsafe.Add(a, _consts[235]))
	ab = d + 8
	if e == -2 {
		goto m
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a3 != 47 {
		goto n
	}
m:
	a4 = Fn9288(m, E, ab, aa)
	a = m.M
	ac = a4
o:
	if ac == -1 {
		l = D
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if a6&61440 == 16384 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 54
	l = D
e:
	m.G0 = d + 160
	return l
q:
	aX = *(*int32)(unsafe.Add(a, _consts[234]))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = Fn9540(m, X)
	a = m.M
	B = aY + 1
	if uint32(aX) < uint32(B) {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[235]))
	Y = X
	Z = aZ
s:
	a2 = Fn9536(m, Z, Y)
	a = m.M
	e = W
	goto g
f:
	W = Fn9296(m, A, d+156, h+12)
	a = m.M
	if W != -1 {
		goto q
	}
	e = -1
	goto g
h:
	aQ = 0
	R = *(*int32)(unsafe.Add(a, _consts[236]))
	w = *(*int32)(unsafe.Add(a, _consts[233]))
	n = Fn9540(m, w)
	a = m.M
	aR = Fn9540(m, v)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w+n+-1))))
	T = base.B2i32(S != 47)
	x = n + aR + T + 1
	aS = *(*int32)(unsafe.Add(a, _consts[237]))
	if uint32(x) <= uint32(aS) {
		U = R
		V = w
		goto t
	}
	y = Fn9583(m, R, x)
	a = m.M
	if y == 0 {
		goto l
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[237])) = x
	*(*int32)(unsafe.Add(a, _consts[236])) = y
	aU = *(*int32)(unsafe.Add(a, _consts[233]))
	U = y
	V = aU
t:
	z = Fn9536(m, U, V)
	a = m.M
	if S == 47 {
		goto u
	}
	aV = 47
	*(*uint16)(unsafe.Add(a, uint32(z+n))) = uint16(aV)
u:
	aW = Fn9536(m, z+n+T, v)
	a = m.M
	A = z
	goto f
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if O == 0 {
		goto i
	}
	if O == 47 {
		goto v
	}
	P = 0
w:
	v = l0 + P
	goto h
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aP == 0 {
		goto i
	}
	P = 2
	goto w
r:
	a0 = *(*int32)(unsafe.Add(a, _consts[235]))
	C = Fn9583(m, a0, B)
	a = m.M
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[13])) = 48
		e = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[234])) = B
	*(*int32)(unsafe.Add(a, _consts[235])) = C
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = a1
	Z = C
	goto s
n:
	a5 = Fn9241(m, e, E, ab, aa)
	a = m.M
	ac = a5
	goto o
p:
	ad = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if c&3 == ad {
		f = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a7 != 0 {
		goto x
	}
	r = c - c
y:
	b = *(*int32)(unsafe.Add(a, _consts[235]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 46 {
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bd != 0 {
		goto j
	}
	ao = 1
	ap = 0
	aq = r + ao
	aF = aq
	aG = ao
	L = ap
	aH = aq
	aI = ap
z:
	k = Fn9578(m, aF+aI+1)
	a = m.M
	if k != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 48
	l = D
	goto e
b:
	r = i - c
	goto y
a:
	af = f + -5
	ag = f + -4
B:
	ah = 4
	ai = af + ah
	G = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = G
		goto B
	}
	al = ai
	H = G
C:
	am = 1
	an = al + am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bb != 0 {
		al = an
		H = H + am
		goto C
	}
	i = an
	goto b
x:
	o = c + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a8 == 0 {
		i = o
		goto b
	}
	p = c + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 == 0 {
		i = p
		goto b
	}
	ae = 3
	q = c + ae
	if q&ae == 0 {
		f = q
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ba == 0 {
		i = q
		goto b
	}
	F = c + 4
	if F&3 != 0 {
		i = F
		goto b
	}
	f = F
	goto a
j:
	ar = r + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = 0
	at = base.B2i32(be != as)
	if b&3 == as {
		g = b
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf != 0 {
		goto D
	}
	aE = b - b
E:
	aF = ar + at
	aG = ad
	L = at
	aH = ar
	aI = aE
	goto z
d:
	aE = j - b
	goto E
c:
	av = g + -5
	aw = g + -4
F:
	ax = 4
	ay = av + ax
	J = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = J
		goto F
	}
	aB = ay
	K = J
G:
	aC = 1
	aD = aB + aC
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bj != 0 {
		aB = aD
		K = K + aC
		goto G
	}
	j = aD
	goto d
D:
	s = b + 1
	if s&3 == 0 {
		g = s
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bg == 0 {
		j = s
		goto d
	}
	t = b + 2
	if t&3 == 0 {
		g = t
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh == 0 {
		j = t
		goto d
	}
	au = 3
	u = b + au
	if u&au == 0 {
		g = u
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bi == 0 {
		j = u
		goto d
	}
	I = b + 4
	if I&3 != 0 {
		j = I
		goto d
	}
	g = I
	goto c
A:
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bk)
	aJ = k + 1
	bl = Fn9535(m, aJ, c)
	a = m.M
	if L == 0 {
		goto H
	}
	bm = 47
	*(*uint8)(unsafe.Add(a, uint32(k+aH))) = uint8(bm)
H:
	if aG == 0 {
		bn = Fn9535(m, aJ+r+L, b)
		a = m.M
	}
	aK = 0
	bo = *(*int32)(unsafe.Add(a, _consts[233]))
	*(*int32)(unsafe.Add(a, _consts[233])) = k
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
	if bp != aK {
		Fn9581(m, bo)
		a = m.M
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, _consts[238])) = uint8(bq)
	l = aK
	goto e
}
func Fn9412(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s+-1072693248|D != 0 {
		goto h
	}
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if uint32(h) < 1141899264 {
		goto i
	}
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto c
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
e:
	return v
h:
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) != 0 {
		goto j
	}
	switch p {
	default:
		z = l0
	case 2:
		goto k
	case 3:
		goto l
	}
f:
	return z
c:
	v = u
	goto e
i:
	if 1071382527 < uint32(h) {
		goto m
	}
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto a
	}
	u = l0
	goto c
a:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(h) {
		goto n
	}
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto e
m:
	e = base.F64_abs(l0)
	if 1072889855 < uint32(h) {
		goto o
	}
	if 1072037887 < uint32(h) {
		goto p
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto a
o:
	if 1073971199 < uint32(h) {
		goto q
	}
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto a
p:
	a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
	k = 1
	goto a
q:
	a = base.F64_div(float64(-1), e)
	k = 3
	goto a
n:
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[239])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[240])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto r
	}
	K = J
s:
	u = K
	goto c
r:
	K = base.F64_neg(J)
	goto s
t:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[241])))
	z = V
	goto f
u:
	if l == 2146435072 {
		goto v
	}
	if uint32(l) <= uint32(q+67108864) {
		goto w
	}
v:
	return base.F64_copysign(float64(1.5707963267948966), l0)
l:
	return float64(-3.141592653589793)
k:
	return float64(3.141592653589793)
j:
	q = s & 2147483647
	if q|D == 0 {
		return base.F64_copysign(float64(1.5707963267948966), l0)
	}
	if q != 2146435072 {
		goto u
	}
	if l != 2146435072 {
		goto t
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[242])))
	return S
w:
	if F == 0 {
		goto x
	}
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto y
	}
x:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if uint32(i) < 1141899264 {
		goto z
	}
	if base.F64_ne(f, f) != 0 {
		x = f
		goto d
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
g:
	o = y
y:
	switch p {
	default:
		z = o
		goto f
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
d:
	y = x
	goto g
z:
	if 1071382527 < uint32(i) {
		goto D
	}
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto b
	}
	x = f
	goto d
b:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(i) {
		goto E
	}
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto g
D:
	g = base.F64_abs(f)
	if 1072889855 < uint32(i) {
		goto F
	}
	if 1072037887 < uint32(i) {
		goto G
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto b
F:
	if 1073971199 < uint32(i) {
		goto H
	}
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto b
G:
	c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
	n = 1
	goto b
H:
	c = base.F64_div(float64(-1), g)
	n = 3
	goto b
E:
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[239])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[240])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto I
	}
	P = O
J:
	x = P
	goto d
I:
	P = base.F64_neg(O)
	goto J
C:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
B:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
A:
	return base.F64_neg(o)
}
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, aJ, aK, aL, I, e, J, X, Y, y, Z, aa, h, ab, K int32
	var ac, ad, z, ae, o, af, ag, ah, L, i, ai, aj, aM, ak, A, p int32
	var b, al, f, am, aN, q, an, ao, r, aO, s, ap, aq, t, aP, u int32
	var ar, as, at, v, aQ, au, g, c, d, aR, B, N, aS, av, aw, ax int32
	var O, P, C, j, k, D, ay, aT, az, E, Q, l, aU, F, G, R int32
	var aV, aW, H, aA, aB, aC, aX, S, aD, T, U, aE, w, aY, x, V int32
	var n, aF, aG, W int32
	_ = aL
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if aH < 0 {
		goto l
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[243]))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if aJ == 19951440 {
		goto m
	}
	aL = Fn9334(m, 19951440)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, _consts[244]))
	if aK&-1073741825 == I {
		o = aI
		goto d
	}
	e = l2 + 68
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J != 0 {
		goto n
	}
	X = I
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Y = 1
	if J == 0 {
		o = Y
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = I | 1073741824
	if y != 0 {
		goto p
	}
	aa = Z
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if y == 0 {
		o = Y
		goto d
	}
	h = y
r:
	if h&1073741824 != 0 {
		ad = h
		goto s
	}
	ab = h | 1073741824
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == h {
		goto t
	}
	ac = K
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if K != h {
		goto v
	}
	ad = ab
s:
	Fn9346(m, e, ad, 1)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto w
	}
	ae = Z
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if z != 0 {
		h = z
		goto r
	}
	o = 1
d:
	if l1 < 2 {
		goto y
	}
	ak = base.B2i32(o == 0)
z:
	A = l0
	p = l1 + -1
A:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b == al {
		H = A
		aA = p
		goto h
	}
	f = al - b
	am = 0
	if b&3 == am {
		goto i
	}
	if f == 0 {
		goto i
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN != 10 {
		goto B
	}
	j = b
	k = f
b:
	D = j
	ay = k
C:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aT != 10 {
		goto D
	}
	E = D
E:
	if E != 0 {
		goto F
	}
	Q = f
G:
	if uint32(Q) < uint32(p) {
		goto H
	}
	l = p
I:
	if l == 0 {
		goto J
	}
	base.MemoryCopy(m, A, b, l)
J:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = aU + l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F
	G = A + l
	if E != 0 {
		w = G
		goto c
	}
	R = p - l
	if R == 0 {
		w = G
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == aV {
		H = G
		aA = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	S = G
	aD = R
	T = aW
K:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	U = S + 1
	if T&255 == 10 {
		w = U
		goto c
	}
	aE = aD + -1
	if aE != 0 {
		A = U
		p = aE
		goto A
	}
	w = U
c:
	if l0 != 0 {
		goto L
	}
	x = 0
e:
	if ak != 0 {
		W = x
		goto j
	}
	V = l2 + 68
M:
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	if n == n {
		goto N
	}
	aF = n
O:
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	if n != n {
		goto M
	}
	if n&1073741824 == 0 {
		goto P
	}
	aG = 1
	Fn9345(m, V, aG, aG)
	a = m.M
P:
	W = x
j:
	return W
f:
	if l1 != 1 {
		W = 0
		goto j
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aM)
	return l0
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ah + -1 | ah
	if o == 0 {
		goto f
	}
	L = l2 + 68
Q:
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	if i == i {
		goto R
	}
	ai = i
S:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	if i != i {
		goto Q
	}
	if i&1073741824 == 0 {
		goto T
	}
	aj = 1
	Fn9345(m, L, aj, aj)
	a = m.M
T:
	goto f
l:
	af = 1
	if af < l1 {
		ak = af
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ag + -1 | ag
	goto f
n:
	X = J
	goto o
p:
	aa = y
	goto q
t:
	ac = ab
	goto u
w:
	ae = z
	goto x
R:
	ai = 0
	goto S
h:
	aB = Fn9478(m, l2)
	a = m.M
	if -1 < aB {
		S = H
		aD = aA
		T = aB
		goto K
	}
	aC = 0
	if H == l0 {
		x = aC
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aX&16 == 0 {
		x = aC
		goto e
	}
	w = H
	goto c
g:
	E = 0
	goto E
a:
	if g == 0 {
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aR == 10 {
		P = c
		C = d
		goto k
	}
	if uint32(d) < 4 {
		P = c
		C = d
		goto k
	}
	B = c
	N = d
U:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	av = aS ^ 168430090
	aw = -2139062144
	if (16843008-av|av)&aw != aw {
		j = B
		k = N
		goto b
	}
	ax = B + 4
	O = N + -4
	if 3 < uint32(O) {
		B = ax
		N = O
		goto U
	}
	P = ax
	C = O
k:
	if C == 0 {
		goto g
	}
	j = P
	k = C
	goto b
i:
	g = base.B2i32(f != am)
	c = b
	d = f
	goto a
B:
	q = f + -1
	an = 0
	ao = base.B2i32(q != an)
	r = b + 1
	if r&3 == an {
		g = ao
		c = r
		d = q
		goto a
	}
	if q == 0 {
		g = ao
		c = r
		d = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 10 {
		j = r
		k = q
		goto b
	}
	s = f + -2
	ap = 0
	aq = base.B2i32(s != ap)
	t = b + 2
	if t&3 == ap {
		g = aq
		c = t
		d = s
		goto a
	}
	if s == 0 {
		g = aq
		c = t
		d = s
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aP == 10 {
		j = t
		k = s
		goto b
	}
	u = f + -3
	ar = 0
	as = base.B2i32(u != ar)
	at = 3
	v = b + at
	if v&at == ar {
		g = as
		c = v
		d = u
		goto a
	}
	if u == 0 {
		g = as
		c = v
		d = u
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ == 10 {
		j = v
		k = u
		goto b
	}
	au = f + -4
	g = base.B2i32(au != 0)
	c = b + 4
	d = au
	goto a
D:
	az = ay + -1
	if az != 0 {
		D = D + 1
		ay = az
		goto C
	}
	goto g
F:
	Q = E - b + 1
	goto G
H:
	l = Q
	goto I
L:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aY)
	x = l0
	goto e
N:
	aF = 0
	goto O
}
func Fn9572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, S, b, T, U, V, W, X, Y, k, c, l, w, x, g, y int32
	var z, d, A, n, B, C, h, D, i, E, F, Z, aa, G, ab, o int32
	var H, I, J, p, ac, K, L, ad, q, r, j, ae, af, ag, N, O int32
	var P, s, t, e, Q, R, u int32
	var f int64
	_, _ = Y, af
	v = 0
	S = m.G0
	b = S - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	T = Fn9573(m, v, l1, b+200, b+80, b+160)
	a = m.M
	if v <= T {
		goto c
	}
	u = -1
b:
	m.G0 = b + 208
	return u
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= U {
		goto d
	}
	E = 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F & -33
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	o = aa
g:
	H = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I + H | I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J&8 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J | 32
	K = -1
i:
	if K != 0 {
		q = H
		r = o
		goto j
	}
	L = o
k:
	ad = Fn9573(m, l0, l1, b+200, b+80, b+160)
	a = m.M
	q = ad
	r = L
j:
	if r == 0 {
		O = q
		goto l
	}
	j = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if ag != 0 {
		goto m
	}
	N = -1
n:
	O = N
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | F&32
	if P&32 != 0 {
		goto o
	}
	s = O
p:
	if E != 0 {
		u = s
		goto b
	}
	t = l0 + 68
q:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == e {
		goto r
	}
	Q = e
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if e != e {
		goto q
	}
	if e&1073741824 == 0 {
		goto t
	}
	R = 1
	Fn9345(m, t, R, R)
	a = m.M
t:
	u = s
	goto b
d:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[243]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if W == 19951440 {
		goto u
	}
	Y = Fn9334(m, 19951440)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, _consts[244]))
	if X&-1073741825 == k {
		i = V
		goto a
	}
	c = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto v
	}
	w = k
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if l == 0 {
		i = x
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = k | 1073741824
	if g != 0 {
		goto x
	}
	z = y
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if g == 0 {
		i = x
		goto a
	}
	d = g
z:
	if d&1073741824 != 0 {
		C = d
		goto A
	}
	A = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == d {
		goto B
	}
	B = n
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if n != d {
		goto D
	}
	C = A
A:
	Fn9346(m, c, C, 1)
	a = m.M
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto E
	}
	D = y
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if h != 0 {
		d = h
		goto z
	}
	i = 1
a:
	E = base.B2i32(i == 0)
	goto e
v:
	w = l
	goto w
x:
	z = g
	goto y
B:
	B = A
	goto C
E:
	D = h
	goto F
f:
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		L = G
		goto k
	}
	o = G
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + ac
	K = 0
	goto i
m:
	N = q
	goto n
o:
	s = -1
	goto p
r:
	Q = 0
	goto s
}
func Fn9587(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var P, b, o, p, Q, q, R, r, n, s, S, e, t, u, T, v int32
	var f, w int32
	var x, y, h, i, z, c, A, j, k, B, g, C, D, E, U, V int64
	var W, F, X, Y, Z, G, d, H, I, l, J, K, L, N, O, aa int64
	var ab int64
	_, _ = Q, R
	P = m.G0
	b = P - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if l1|(l2^int64(-9223372036854775807-1)) != 0 {
		goto c
	}
	x = 0
	if l4 == x {
		goto d
	}
	o = base.B2i32(l4 != x)
e:
	if o != 0 {
		goto b
	}
a:
	d = 32
	H = int64(uint64(l1) >> (uint(d) % 64))
	I = int64(uint64(l3) >> (uint(d) % 64))
	l = 4294967295
	J = l1 & l
	K = l3 & l
	L = J * K
	N = int64(uint64(L)>>(uint(d)%64)) + J*I
	O = N&l + H*K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l2*l3 + l4*l1 + H*I + int64(uint64(N)>>(uint(d)%64)) + int64(uint64(O)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = O<<(uint(d)%64) | L&l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 48
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
c:
	if l3|(l4^int64(-9223372036854775807-1)) != 0 {
		goto f
	}
	y = 0
	if l2 == y {
		goto g
	}
	p = base.B2i32(l2 != y)
h:
	if p != 0 {
		goto b
	}
	goto a
d:
	o = base.B2i32(1 < uint64(l3))
	goto e
f:
	h = 0
	Q = base.B2i32(l2 < h)
	if l2 < h {
		goto i
	}
	i = l1
j:
	z = 0
	if l2 < h {
		goto k
	}
	c = l2
l:
	A = 0
	if c == A {
		goto m
	}
	q = base.B2i32(c < A)
n:
	if q != 0 {
		goto a
	}
	j = 0
	R = base.B2i32(l4 < j)
	if l4 < j {
		goto o
	}
	k = l3
p:
	B = 0
	if l4 < j {
		goto q
	}
	g = l4
r:
	C = 0
	if g == C {
		goto s
	}
	r = base.B2i32(g < C)
t:
	if r != 0 {
		goto a
	}
	D = 63
	E = l2>>(uint(D)%64) ^ l4>>(uint(D)%64)
	if E|E != 0 {
		goto u
	}
	n = 16
	s = b + n
	S = m.G0
	e = S - n
	m.G0 = e
	Fn9590(m, e, -1, 9223372036854775807, k, g, 0)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = U
	m.G0 = e + n
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if c == F {
		goto v
	}
	t = base.B2i32(uint64(F) < uint64(c))
w:
	if t != 0 {
		goto b
	}
	goto a
g:
	p = base.B2i32(1 < uint64(l1))
	goto h
i:
	i = h - l1
	goto j
k:
	c = z - (l2 + base.I64_extend_i32_u(base.B2i32(l1 != z)))
	goto l
m:
	q = base.B2i32(uint64(i) < 2)
	goto n
o:
	k = j - l3
	goto p
q:
	g = B - (l4 + base.I64_extend_i32_u(base.B2i32(l3 != B)))
	goto r
s:
	r = base.B2i32(uint64(k) < 2)
	goto t
u:
	u = b + 32
	T = m.G0
	v = 16
	f = T - v
	m.G0 = f
	Fn9590(m, f, 0, int64(-9223372036854775807-1), k, g, 0)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(u))) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = X
	m.G0 = f + v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == G {
		goto x
	}
	w = base.B2i32(uint64(c) <= uint64(G))
y:
	if w != 0 {
		goto a
	}
	goto b
v:
	t = base.B2i32(uint64(W) < uint64(i))
	goto w
x:
	w = base.B2i32(uint64(i) <= uint64(Z))
	goto y
}
