//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p101"
	"math"
	"unsafe"
)

func Fn77(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, f, F, ap, G, aq, ar, u, as, d, at, H, l, I, J, au int32
	var n, K, av, aw, ax, ay, L, az, aA, aB, aC, i, N, O, P, v int32
	var b, w, aD, o, aE, p, aF, Q, q, aG, x, g, R, S, T, U int32
	var y, V, W, X, z, Y, Z, aH, j, aa, ab, A, h, B, k, ac int32
	var ad, ae, af, r, s, ag, ah, aI, ai, aj, ak, aJ, t, al, aK, aL int32
	var aM, aN, aO, C, D, aP, aQ, am, aR, aS, aT, aU, aV, c, E, an int32
	var e int32
	_, _ = ay, aO
	ao = m.G0
	f = ao - 16
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != ap {
		u = F
		goto h
	}
	G = 0
	aq = Fn63(m, l0)
	a = m.M
	if aq < G {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = ar
h:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(as+u<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		e = 0
		goto a
	}
	H = 8
	*(*int32)(unsafe.Add(a, uint32(l0+H))) = u + 1
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	I = f + 12
	J = f + H
	au = m.G0
	n = au - 16
	m.G0 = n
	if I != 0 {
		goto j
	}
	Fn4146(m, 16961866, 1352)
	a = m.M
d:
	m.G0 = n + 16
	i = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == i {
		e = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = O
	w = N + 4
k:
	if b&3 == 0 {
		g = b
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aD != 0 {
		goto l
	}
	aa = b - b
m:
	if aa != v {
		goto f
	}
	if v != 0 {
		goto n
	}
	ai = 0
o:
	if ai != 0 {
		goto f
	}
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(d+aj)))
	aJ = m.G0
	t = aJ - 16
	m.G0 = t
	al = *(*int32)(unsafe.Add(a, uint32(ak+aj)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if aK&8 != 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn4102(m, aN, 16945462, t)
	a = m.M
	C = aM
q:
	m.G0 = t + 16
	if C != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = i
a:
	m.G0 = f + 16
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = G
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(l+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if av&8 == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(K+12)))
		*(*int32)(unsafe.Add(a, uint32(n))) = aw
		ax = *(*int32)(unsafe.Add(a, _consts[0]))
		ay = Fn4102(m, ax, 16945462, n)
		a = m.M
		goto d
	}
	L = l + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	if J != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(l+8)))
		*(*int32)(unsafe.Add(a, uint32(J))) = az
		goto d
	}
	aA = Fn12684(m, L)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aA == aB {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aC, 16913726)
	a = m.M
	goto d
f:
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if an != 0 {
		b = an
		w = w + 4
		goto k
	}
	e = i
	goto a
c:
	aa = j - b
	goto m
b:
	R = g + -5
	S = g + -4
s:
	T = 4
	U = R + T
	y = S + T
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = y
		goto s
	}
	X = U
	z = y
t:
	Y = 1
	Z = X + Y
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aH != 0 {
		X = Z
		z = z + Y
		goto t
	}
	j = Z
	goto c
l:
	o = b + 1
	if o&3 == 0 {
		g = o
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aE == 0 {
		j = o
		goto c
	}
	p = b + 2
	if p&3 == 0 {
		g = p
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aF == 0 {
		j = p
		goto c
	}
	Q = 3
	q = b + Q
	if q&Q == 0 {
		g = q
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aG == 0 {
		j = q
		goto c
	}
	x = b + 4
	if x&3 != 0 {
		j = x
		goto c
	}
	g = x
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab != 0 {
		goto u
	}
	ag = P
	ah = 0
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ai = ah - aI
	goto o
u:
	A = b + 1
	h = P
	B = v + -1
	k = ab
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k&255 != ac {
		r = h
		s = k
		goto e
	}
	if ac == 0 {
		r = h
		s = k
		goto e
	}
	if B == 0 {
		r = h
		s = k
		goto e
	}
	ad = 1
	ae = h + ad
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if af != 0 {
		A = A + ad
		h = ae
		B = B + -1
		k = af
		goto w
	}
	r = ae
	s = 0
e:
	ag = r
	ah = s & 255
	goto v
r:
	D = Fn74(m, l0, C)
	a = m.M
	if D != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = i
	goto a
p:
	C = ak + 16
	goto q
x:
	aP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	am = 20
	aR = *(*int32)(unsafe.Add(a, uint32(d+am)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	if D != 0 {
		goto y
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aV, 16923758)
	a = m.M
	E = aU
g:
	e = E
	goto a
y:
	c = Fn4697(m, aT, 36)
	a = m.M
	if c == 0 {
		E = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 26
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = D
	E = c
	goto g
}
func Fn79(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, bD, e, bE, bF, t, bG, u, bH, ap, v, bI, I, n, aq, ar int32
	var as, at, J, au, av, aw, K, ax, ay, bJ, q, az, aA, bK, b, aB int32
	var L, N, bL, O, aC, aD, aE, d, r, k, aF, aG, P, bM, Q, aH int32
	var R, bN, bO, aI, aJ, aK, bP, bQ, aL, aM, aN, bR, bS, aO, S, aP int32
	var bT, bU, aQ, aR, T, bV, aS, aT, bW, bX, aU, aV, U, bY, aW, aX int32
	var bZ, b0, aY, aZ, V, b1, W, a0, b2, b3, a1, f, c, a2, w, a3 int32
	var a4, a5, b4, X, x, y, z, b5, a6, Y, Z, b6, a7, a8, aa, a9 int32
	var ab, b7, b8, ba, j, g, b9, bb, ca, bc, bd, o, ac, cb, be, bf int32
	var bg, bh, ad, A, B, bi, bj, bk, bl, ae, cc, cd, ce, cf, bm, cg int32
	var ch, bn, bo, af, ci, h, cj, bp, ck, ag, cl, cm, cn, co, cp, cq int32
	var bq, cr, br, cs, bs, bt, ct, C, ah, cu, cv, D, cw, bu, p, bv int32
	var bw, cx, i, cy, bx, cz, ai, cA, cB, cC, cD, cE, by, cF, bz, cG int32
	var bA, cH, E, aj, cI, cJ, F, cK, bB, s, bC, l int32
	var cL, cM, ak, G, H, cN, cO, al, am, an float64
	var cP, cQ, cR, cS int64
	_, _, _, _, _, _ = ck, cn, cp, cz, cC, cE
	ao = 0
	bD = m.G0
	e = bD - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, _consts[2])) = ao
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l0&3 == ao {
		n = l0
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF != 0 {
		goto q
	}
	az = l0 - l0
r:
	aA = l0 + az + -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aA
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bE != 48 {
		goto s
	}
	b = e + 44
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aB != 0 {
		goto t
	}
	d = l0
	r = 0
u:
	switch int32(0) {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 8:
		goto x
	case 16:
		goto y
	}
	ba = 0
	if b == ba {
		j = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 0
c:
	if -1 < g {
		ae = g
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b9 != 0 {
		ae = g
		goto g
	}
	bb = 0
	ca = Fn1685(m, l0, bb, bb)
	a = m.M
	l = ca
d:
	m.G0 = e + 48
	return l
f:
	az = q - l0
	goto r
e:
	aq = n + -5
	ar = n + -4
z:
	as = 4
	at = aq + as
	J = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = J
		goto z
	}
	aw = at
	K = J
A:
	ax = 1
	ay = aw + ax
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bJ != 0 {
		aw = ay
		K = K + ax
		goto A
	}
	q = ay
	goto f
q:
	t = l0 + 1
	if t&3 == 0 {
		n = t
		goto e
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bG == 0 {
		q = t
		goto f
	}
	u = l0 + 2
	if u&3 == 0 {
		n = u
		goto e
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bH == 0 {
		q = u
		goto f
	}
	ap = 3
	v = l0 + ap
	if v&ap == 0 {
		n = v
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bI == 0 {
		q = v
		goto f
	}
	I = l0 + 4
	if I&3 != 0 {
		q = I
		goto f
	}
	n = I
	goto e
g:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd != 0 {
		goto B
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	if cf == ce {
		goto C
	}
	bm = 0
	cg = Fn1685(m, l0, bm, bm)
	a = m.M
	l = cg
	goto d
s:
	bc = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd == bc {
		bf = l0
		goto D
	}
	o = l0 + 1
	ac = bd
E:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ac&255<<2)+uint32(_consts[3]))))
	if cb&8 == 0 {
		goto F
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if be != 0 {
		o = o + 1
		ac = be
		goto E
	}
	bf = o + 0
D:
	ad = bf
	A = 0
i:
	B = Fn4664(m, ad, e+44, bc)
	a = m.M
	if B < 0 {
		goto G
	}
	if A != 0 {
		goto H
	}
	bi = B
I:
	bl = bi
J:
	ae = bl
	goto g
t:
	L = l0
	N = aB
K:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(N&255<<2)+uint32(_consts[3]))))
	if bL&8 == 0 {
		aD = L
		aE = N
		goto L
	}
	O = L + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aC != 0 {
		L = O
		N = aC
		goto K
	}
	aD = O
	aE = 0
L:
	d = aD
	r = base.B2i32(aE&255 == 48)
	goto u
b:
	g = j
	goto c
a:
	a2 = f + -1
M:
	w = a2 + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a3 == 48 {
		a2 = w
		goto M
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	if uint32(c) <= uint32(a4) {
		a8 = w
		aa = 0
		goto N
	}
	a5 = c << 2
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	X = w
	x = b4
	y = 0
	z = a4
O:
	if x < 1 {
		goto P
	}
	Y = z + y*c
Q:
	Z = X + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[4]))))
	if uint32(a7) < uint32(c) {
		X = Z
		x = x + -1
		y = Y
		z = a7
		goto O
	}
	a8 = Z
	aa = Y
N:
	if b == 0 {
		j = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	g = aa
	goto c
w:
	aZ = 2
	if r == 0 {
		f = d
		c = aZ
		goto a
	}
	V = d + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b1|32 == 98 {
		goto R
	}
	f = V
	c = aZ
	goto a
x:
	aV = 8
	if r == 0 {
		f = d
		c = aV
		goto a
	}
	U = d + 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bY|32 == 111 {
		goto S
	}
	f = U
	c = aV
	goto a
y:
	aR = 16
	if r == 0 {
		f = d
		c = aR
		goto a
	}
	T = d + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bV|32 == 120 {
		goto T
	}
	f = T
	c = aR
	goto a
v:
	if r == 0 {
		f = d
		c = 10
		goto a
	}
	k = d + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch aF + -66 {
	case 0, 32:
		goto U
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		Q = k
		goto j
	case 13, 45:
		goto V
	case 22, 54:
		goto W
	default:
	}
	if aF != 48 {
		Q = k
		goto j
	}
	aG = k
X:
	P = aG + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bM == 48 {
		aG = P
		goto X
	}
	Q = P
j:
	aH = Q + -1
Y:
	R = aH + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[3]))))
	if bO&8 != 0 {
		aH = R
		goto Y
	}
	aI = 0
	if b == aI {
		j = aI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	g = 0
	goto c
U:
	S = 2
	aP = d + S
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[4]))))
	if uint32(bU) < uint32(S) {
		f = aP
		c = S
		goto a
	}
	aQ = 0
	if b == aQ {
		j = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = 0
	goto c
V:
	aM = 8
	aN = d + 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[4]))))
	if uint32(bS) < uint32(aM) {
		f = aN
		c = aM
		goto a
	}
	aO = 0
	if b == aO {
		j = aO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = 0
	goto c
W:
	aJ = 16
	aK = d + 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[4]))))
	if uint32(bQ) < uint32(aJ) {
		f = aK
		c = aJ
		goto a
	}
	aL = 0
	if b == aL {
		j = aL
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = 0
	goto c
T:
	aS = 16
	aT = d + 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[4]))))
	if uint32(bX) < uint32(aS) {
		f = aT
		c = aS
		goto a
	}
	aU = 0
	if b == aU {
		j = aU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	g = 0
	goto c
S:
	aW = 8
	aX = d + 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4]))))
	if uint32(b0) < uint32(aW) {
		f = aX
		c = aW
		goto a
	}
	aY = 0
	if b == aY {
		j = aY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	g = 0
	goto c
R:
	W = 2
	a0 = d + W
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[4]))))
	if uint32(b3) < uint32(W) {
		f = a0
		c = W
		goto a
	}
	a1 = 0
	if b == a1 {
		j = a1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	g = 0
	goto c
h:
	if b == 0 {
		goto Z
	}
	a9 = X + -1
aa:
	ab = a9 + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[4]))))
	if uint32(b8) < uint32(c) {
		a9 = ab
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
Z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 68
	j = -1
	goto b
P:
	if x < 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[6])))
	if uint32(b5) < uint32(y) {
		goto h
	}
	a6 = z + y*c
	if uint32(a6) < uint32(z) {
		goto h
	}
	Y = a6
	goto Q
F:
	bg = ac & 255
	bh = base.B2i32(bg == 45)
	switch bg + -43 {
	case 0, 2:
		ad = o
		A = bh
		goto i
	default:
	}
	ad = o + -1
	A = bh
	goto i
G:
	bj = -2147483648
	if A&base.B2i32(B == bj) != 0 {
		bk = bj
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 68
	bk = 2147483647
ab:
	bl = bk
	goto J
H:
	bi = 0 - B
	goto I
B:
	if bK|32 != 106 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	bn = 0
	bo = 44
	af = e + bo
	ci = m.G0
	h = ci - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, _consts[2])) = bn
	cL = Fn5201(m, l0, h+bo)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if cj != l0 {
		ak = cL
		goto ad
	}
	cM = Fn5193(m, l0, h+44)
	a = m.M
	ak = cM
ad:
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	if bp != 48 {
		goto ae
	}
	ck = Fn4136(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = l0
af:
	G = float64(-1)
k:
	if af == 0 {
		H = G
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	H = G
l:
	m.G0 = h + 48
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = H
	if base.F64_ne(H, float64(-1)) != 0 {
		goto ag
	}
	bq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, uint32(cr+88)))
	if br == bq {
		bs = bq
		goto ah
	}
	cs = *(*int32)(unsafe.Add(a, uint32(br+4)))
	bs = cs
ah:
	if bs != 0 {
		l = bn
		goto d
	}
ag:
	cP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cQ
	bt = e + 8
	ct = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if ah == ct {
		goto ai
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = cv + -1
	p = ah
m:
	Fn2196(m, p)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = cS
	bv = p
aj:
	l = bv
	goto d
C:
	ch = Fn1647(m, ae)
	a = m.M
	l = ch
	goto d
ac:
	bw = 0
	cx = m.G0
	i = cx - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, _consts[2])) = bw
	cN = Fn5201(m, l0, i+44)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if cy != l0 {
		al = cN
		goto ak
	}
	cO = Fn5193(m, l0, i+44)
	a = m.M
	al = cO
ak:
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	if bx != 48 {
		goto al
	}
	cz = Fn4136(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = l0
am:
	am = float64(-1)
n:
	an = am
an:
	m.G0 = i + 48
	if base.F64_ne(an, float64(-1)) != 0 {
		goto ao
	}
	by = 0
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	bz = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if bz == by {
		bA = by
		goto ap
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	bA = cG
ap:
	if bA != 0 {
		l = bw
		goto d
	}
ao:
	cH = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	if aj == cH {
		goto aq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11]))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12]))) = cJ + -1
	s = aj
o:
	Fn2196(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = an
	bC = s
ar:
	l = bC
	goto d
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if af != 0 {
		goto p
	}
	if ag == l0 {
		goto as
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cl == 0 {
		goto p
	}
as:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = Fn4102(m, cm, 17046299, h)
	a = m.M
	H = float64(-1)
	goto l
p:
	if ag == l0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0
		co = *(*int32)(unsafe.Add(a, _consts[1]))
		cp = Fn4102(m, co, 17046299, h+16)
		a = m.M
		goto af
	}
	if bp != 68 {
		G = ak
		goto k
	}
	G = ak
	goto k
ai:
	D = Fn2371(m, 24)
	a = m.M
	if D == 0 {
		cw = Fn4136(m)
		a = m.M
		bv = cw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20159388
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bu {
		p = D
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bu + 1
	p = D
	goto m
al:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if ai == l0 {
		goto at
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cA == 0 {
		goto au
	}
at:
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = Fn4102(m, cB, 17046299, i)
	a = m.M
	an = float64(-1)
	goto an
au:
	if ai == l0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0
		cD = *(*int32)(unsafe.Add(a, _consts[1]))
		cE = Fn4102(m, cD, 17046299, i+16)
		a = m.M
		goto am
	}
	if bx != 68 {
		am = al
		goto n
	}
	am = al
	goto n
aq:
	F = Fn2371(m, 16)
	a = m.M
	if F == 0 {
		cK = Fn4136(m)
		a = m.M
		bC = cK
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20184012
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bB {
		s = F
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bB + 1
	s = F
	goto o
}
func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, k, l, e, d, f, n, o, g, p, h, i, q, r, s, j int32
	var t, u int32
	var c int64
	b = Fn2361(m, 116)
	a = m.M
	if b == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[7]))
		l = Fn1131(m, k)
		a = m.M
		return l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+2740))) = int32(uint32(l2)>>6) & 1
	e = 4
	d = b + e
	f = Fn2361(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto a
	}
	n = Fn2362(m, 1, 36)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		goto b
	}
	Fn2364(m, g)
	a = m.M
a:
	Fn2364(m, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn1131(m, t)
	a = m.M
	return u
b:
	h = Fn2361(m, 80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+76))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+72))) = h
	if h == 0 {
		i = b + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		Fn2364(m, r)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(i)))
		Fn2364(m, s)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+8))) = c
	*(*int64)(unsafe.Add(a, uint32(b+44))) = c
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l6
	*(*int64)(unsafe.Add(a, uint32(b+52))) = c
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b+60))) = j
	*(*int64)(unsafe.Add(a, uint32(b+100))) = c
	*(*int32)(unsafe.Add(a, uint32(b+92))) = j
	*(*int64)(unsafe.Add(a, uint32(b+84))) = c
	*(*int32)(unsafe.Add(a, uint32(b+68))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int64)(unsafe.Add(a, uint32(b+108))) = c
	return b
}
func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, u, d, J, g, K, h, L, N, l, O, n, e, P, c, i int32
	var v, w, x, y, b, o, f, j, Q, k, R, S, T, U, V, W int32
	var z, X, Y, Z, A, aa, ab, p, B, C, q, r, D, s, E, t int32
	var F, ac, G, ad, ae, H, af, ag int32
	_, _, _, _ = J, N, O, P
	if l1 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = 12
	d = Fn4697(m, I, u)
	a = m.M
	if d != 0 {
		goto d
	}
	J = Fn4136(m)
	a = m.M
	g = 0
e:
	if g == 0 {
		return 0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l2
	return g
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(h) < 1073741825 {
		goto f
	}
	N = Fn4136(m)
	a = m.M
	c = 0
a:
	if c != 0 {
		goto g
	}
	return 0
d:
	base.MemoryFill(m, d, int32(0), u)
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	g = d
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i < 2 {
		goto b
	}
	v = i + -1
	w = 3
	x = v & w
	if uint32(i+-2) < uint32(w) {
		B = 1
		C = 0
		goto h
	}
	y = 0
	b = y
	o = y
i:
	f = 4
	j = c + f
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	k = l1 + f
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(R+b)))
	*(*int32)(unsafe.Add(a, uint32(Q+b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+b+f)))
	*(*int32)(unsafe.Add(a, uint32(T+b+f))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	z = 8
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+b+z)))
	*(*int32)(unsafe.Add(a, uint32(W+b+z))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = 12
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+b+A)))
	*(*int32)(unsafe.Add(a, uint32(Z+b+A))) = ab
	p = o + f
	if v&-4 != p {
		b = b + 16
		o = p
		goto i
	}
	if x == 0 {
		goto b
	}
	B = o + 5
	C = p
h:
	r = B
	s = x
	t = C
	q = r
	D = s
	E = t
j:
	F = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c+F)))
	G = E << 2
	ad = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+G)))
	*(*int32)(unsafe.Add(a, uint32(ac+G))) = ae
	H = D + -1
	if H != 0 {
		r = q + 1
		s = H
		t = q
		q = r
		D = s
		E = t
		goto j
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(af+i<<2+-4))) = l2
	return c
f:
	if h != 0 {
		goto k
	}
	l = 0
l:
	if !(uint32(l) < 4294967284) {
		O = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	n = l + 12
	e = Fn4697(m, L, n)
	a = m.M
	if e != 0 {
		goto m
	}
	P = Fn4136(m)
	a = m.M
	c = 0
	goto a
k:
	l = h<<2 + -4
	goto l
m:
	if n == 0 {
		goto n
	}
	base.MemoryFill(m, e, int32(0), n)
n:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	c = e
	goto a
}
func Fn220(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, e, g, u, v, T, w, x, y, z, U, h, V, i, W int32
	var X, Y, Z, A, aa, ab, j, B, ac, ad, ae, k, af, C, ag, D int32
	var E, l, F, ah, ai, aj, n, ak, G, al, H, I, o, J, p, am int32
	var q, K, r, L, N, f, O, an, ao, ap, aq, ar, as, at, au, av int32
	var b, c, aw, P, ax, Q, ay, R, d, S, az int32
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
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
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V != 0 {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != W {
		goto f
	}
	X = Fn63(m, l0)
	a = m.M
	if -1 < X {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	d = 0
a:
	S = l0 + 88
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = az + -1
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, U, 16916446)
	a = m.M
	goto e
i:
	g = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(e+788)))
	v = 8192
	if uint32(u+v) < uint32(g) {
		z = 0
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if T != 0 {
		x = 1
		y = u
		goto l
	}
	Fn3721(m, e)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e+788)))
	x = base.B2i32(uint32(g) <= uint32(w+v))
	y = w
l:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(g))
k:
	m.G0 = g
	if z == 0 {
		goto e
	}
	goto d
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(Z+i<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(A+12)))
	j = Fn212(m, l0)
	a = m.M
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != ac {
		k = B
		goto m
	}
	ad = Fn63(m, l0)
	a = m.M
	if ad < 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = ae
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(af+k<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if ag != 700 {
		D = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	D = C
o:
	E = D
p:
	if E == 0 {
		goto b
	}
	l = Fn212(m, l0)
	a = m.M
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != ah {
		n = F
		goto q
	}
	ai = Fn63(m, l0)
	a = m.M
	if ai < 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aj
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ak+n<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al != 704 {
		H = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	H = G
s:
	I = H
t:
	if I == 0 {
		goto b
	}
	o = Fn164(m, l0)
	a = m.M
	if o == 0 {
		goto b
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < J {
		f = J
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + am + -4
	K = p
u:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(L+-4) < 3 {
		goto v
	}
	if L != 0 {
		f = r
		goto h
	}
v:
	N = K + -1
	if 0 < N {
		q = q + -4
		K = N
		goto u
	}
	f = r
h:
	if f == 0 {
		d = h
		goto a
	}
	O = 20
	an = *(*int32)(unsafe.Add(a, uint32(f+O)))
	ao = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if l != 0 {
		goto w
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ar, 16874469)
	a = m.M
	c = aq
c:
	if c == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw == 0 {
		d = c
		goto a
	}
x:
	P = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if Q == P {
		R = P
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = ay
y:
	if R == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		d = h
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto t
w:
	if j == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, at, 16874434)
		a = m.M
		c = as
		goto c
	}
	if o == 0 {
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, av, 16874504)
		a = m.M
		c = au
		goto c
	}
	b = Fn4697(m, ap, 36)
	a = m.M
	if b == 0 {
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+28))) = an
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	c = b
	goto c
}
func Fn254(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, d, g, r, s, P, t, u, v, w, Q, h, R, i, S int32
	var T, U, V, x, y, W, z, X, A, Y, Z, aa, j, ab, B, ac int32
	var C, D, k, E, l, ad, n, F, o, G, H, e, I, ae, af, ag int32
	var ah, ai, b, f, aj, J, ak, K, al, L, am, N, c, O, an int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != S {
		goto d
	}
	T = Fn63(m, l0)
	a = m.M
	if -1 < T {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
a:
	O = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = an + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, Q, 16916446)
	a = m.M
	goto c
i:
	g = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = 8192
	if uint32(r+s) < uint32(g) {
		w = 0
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if P != 0 {
		u = 1
		v = r
		goto l
	}
	Fn3721(m, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d+788)))
	u = base.B2i32(uint32(g) <= uint32(t+s))
	v = t
l:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(g))
k:
	m.G0 = g
	if w == 0 {
		goto c
	}
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	y = 16
	W = *(*int32)(unsafe.Add(a, uint32(x+y)))
	z = 12
	X = *(*int32)(unsafe.Add(a, uint32(x+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	if A != Y {
		j = A
		goto m
	}
	Z = Fn63(m, l0)
	a = m.M
	if Z < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = aa
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ab+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac != y {
		C = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
o:
	D = C
p:
	if D == 0 {
		goto f
	}
	k = Fn209(m, l0)
	a = m.M
	if k == 0 {
		goto f
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+-1 < E {
		e = E
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l<<2 + ad + -4
	F = l
q:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(G+-4) < 3 {
		goto r
	}
	if G != 0 {
		e = o
		goto g
	}
r:
	H = F + -1
	if 0 < H {
		n = n + -4
		F = H
		goto q
	}
	e = o
g:
	if e == 0 {
		c = h
		goto a
	}
	I = 20
	ae = *(*int32)(unsafe.Add(a, uint32(e+I)))
	af = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if k != 0 {
		goto s
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ai, 16952185)
	a = m.M
	f = ah
h:
	if f == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aj == 0 {
		c = f
		goto a
	}
t:
	J = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if K == J {
		L = J
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = al
u:
	if L == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		c = h
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am != 0 {
		c = h
		goto a
	}
	N = Fn170(m, l0)
	a = m.M
	if N != 0 {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = 0
	goto p
s:
	b = Fn4697(m, ag, 36)
	a = m.M
	if b == 0 {
		f = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = af
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+24))) = W
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	f = b
	goto h
}
func Fn256(m *base.Module, l0 int32) {
	a := m.M
	var s, t, c, d, u, v, aq, w, x, y, z, ar, as, A, e, at int32
	var au, av, h, aw, B, ax, C, f, D, E, ay, az, i, aA, j, aB int32
	var aC, aD, aE, F, aF, aG, G, aH, H, aI, I, k, J, aJ, aK, aL int32
	var l, aM, aN, b, K, aO, L, aP, aQ, N, O, aR, P, aS, n, Q int32
	var R, S, T, aT, U, aU, V, aV, W, aW, X, aX, aY, aZ, o, a0 int32
	var Y, a1, Z, g, a2, aa, a3, a4, a5, p, a6, ab, a7, ac, ad, q int32
	var ae, a8, a9, af, ag, ba, ah, bb, r, ai, aj, ak, al, bc, am, bd int32
	var an, be, ao, ap, bf int32
	_, _ = aT, bc
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		goto j
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as != 0 {
		goto a
	}
	A = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != at {
		h = e
		goto k
	}
	au = Fn63(m, l0)
	a = m.M
	if au < 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = av
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(aw+h<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax != 16 {
		C = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	C = B
m:
	f = C
n:
	if f == 0 {
		goto g
	}
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto o
	}
	ay = Fn4804(m)
	a = m.M
	az = Fn3720(m, ay, 1)
	a = m.M
	if az == 0 {
		goto p
	}
o:
	Fn94(m, l0)
	a = m.M
p:
	i = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		b = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != aB {
		goto h
	}
	aC = Fn63(m, l0)
	a = m.M
	if -1 < aC {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	b = 0
b:
	K = l0 + 88
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aO + -1
	if b == 0 {
		goto g
	}
	L = 0
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = 16
	O = *(*int32)(unsafe.Add(a, uint32(f+N)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aS = m.G0
	n = aS - N
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	Q = -5
	if O == Q {
		goto r
	}
	R = O + 1
s:
	S = -5
	if P == S {
		goto t
	}
	T = P + 1
u:
	aT = Fn88(m, l0, aP, aQ, R, aR, T, 16995827, L)
	a = m.M
	m.G0 = n + 16
	U = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	V = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if V == U {
		W = U
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aV
v:
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	ap = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + -1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ar, 16916446)
	a = m.M
	goto f
j:
	d = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(c+788)))
	v = 8192
	if uint32(u+v) < uint32(d) {
		z = 0
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aq != 0 {
		x = 1
		y = u
		goto x
	}
	Fn3721(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c+788)))
	x = base.B2i32(uint32(d) <= uint32(w+v))
	y = w
x:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(d))
w:
	m.G0 = d
	if z == 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != aX {
		o = X
		goto y
	}
	aY = Fn63(m, l0)
	a = m.M
	if aY < 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = aZ
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(a0+o<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a1 != 16 {
		Z = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	Z = Y
A:
	g = Z
B:
	if g == 0 {
		goto d
	}
	a2 = Fn164(m, l0)
	a = m.M
	if a2 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != a3 {
		p = aa
		goto C
	}
	a4 = Fn63(m, l0)
	a = m.M
	if a4 < 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = a5
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(a6+p<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a7 != 22 {
		ac = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	ac = ab
E:
	ad = ac
F:
	if ad == 0 {
		goto d
	}
	q = Fn164(m, l0)
	a = m.M
	if q == 0 {
		goto d
	}
	ae = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	af = 16
	ag = *(*int32)(unsafe.Add(a, uint32(g+af)))
	ba = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ah = *(*int32)(unsafe.Add(a, uint32(q+32)))
	bb = m.G0
	r = bb - af
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	ai = -5
	if ag == ai {
		goto G
	}
	aj = ag + 1
H:
	ak = -5
	if ah == ak {
		goto I
	}
	al = ah + 1
J:
	bc = Fn88(m, l0, a8, a9, aj, ba, al, 16905378, ae)
	a = m.M
	m.G0 = r + 16
	am = 0
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	an = *(*int32)(unsafe.Add(a, uint32(bd+88)))
	if an == am {
		ao = am
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = be
K:
	if ao == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto n
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aE+j<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = Fn212(m, l0)
	a = m.M
	if G == 0 {
		goto c
	}
	aH = Fn69(m, l0, 700)
	a = m.M
	if aH == 0 {
		goto c
	}
	H = Fn212(m, l0)
	a = m.M
	if H == 0 {
		goto c
	}
	aI = Fn69(m, l0, 704)
	a = m.M
	if aI == 0 {
		goto c
	}
	I = Fn164(m, l0)
	a = m.M
	if I == 0 {
		goto c
	}
	k = Fn75(m, l0)
	a = m.M
	if k == 0 {
		b = i
		goto b
	}
	J = 20
	aJ = *(*int32)(unsafe.Add(a, uint32(k+J)))
	aK = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	l = Fn3489(m, H, G, I, aG, aF, aJ, aK, aL)
	a = m.M
	if l == 0 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM == 0 {
		b = l
		goto b
	}
L:
	aN = Fn4116(m)
	a = m.M
	if aN == 0 {
		b = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		b = i
		goto b
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j
	goto i
r:
	R = Q
	goto s
t:
	T = S
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = 0
	goto F
G:
	aj = ai
	goto H
I:
	al = ak
	goto J
}
func Fn328(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, e, j, B, C, ag, D, E, F, G, ah, o, ai, p, aj int32
	var ak, al, am, H, an, I, ao, J, ap, aq, ar, q, as, K, at, L int32
	var N, f, O, r, au, s, P, t, Q, R, g, av, aw, ax, c, ay int32
	var h, S, T, k, U, l, V, n, az, i, aA, W, aB, aC, u, aD int32
	var aE, X, aF, aG, v, Y, Z, w, x, aa, aH, y, aI, ab, aJ, b int32
	var aK, ac, aL, ad, aM, ae, d, af, aN int32
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aj {
		goto e
	}
	ak = Fn63(m, l0)
	a = m.M
	if -1 < ak {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	d = 0
a:
	af = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ah, 16916446)
	a = m.M
	goto d
i:
	j = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = 8192
	if uint32(B+C) < uint32(j) {
		G = 0
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ag != 0 {
		E = 1
		F = B
		goto l
	}
	Fn3721(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e+788)))
	E = base.B2i32(uint32(j) <= uint32(D+C))
	F = D
l:
	G = E & base.B2i32(uint32(F+-16384) <= uint32(j))
k:
	m.G0 = j
	if G == 0 {
		goto d
	}
	goto c
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(am+p<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(H+16)))
	I = 12
	ao = *(*int32)(unsafe.Add(a, uint32(H+I)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if J != ap {
		q = J
		goto m
	}
	aq = Fn63(m, l0)
	a = m.M
	if aq < 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = ar
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(as+q<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if at != 530 {
		L = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	L = K
o:
	N = L
p:
	if N == 0 {
		goto g
	}
	f = Fn350(m, l0)
	a = m.M
	if f == 0 {
		goto g
	}
	O = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < O {
		g = O
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + au + -4
	P = r
q:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(Q+-4) < 3 {
		goto r
	}
	if Q != 0 {
		g = t
		goto h
	}
r:
	R = P + -1
	if 0 < R {
		s = s + -4
		P = R
		goto q
	}
	g = t
h:
	if g == 0 {
		d = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if f != 0 {
		goto s
	}
	c = 0
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3603(m, c, ay)
	a = m.M
	if h == 0 {
		goto b
	}
	if c < 1 {
		goto b
	}
	S = c & 3
	if uint32(c) < 4 {
		Y = 0
		goto u
	}
	T = 0
	k = T
	U = T
v:
	l = h + k
	V = 8
	n = f + k
	az = *(*int32)(unsafe.Add(a, uint32(n+V)))
	i = 4
	aA = *(*int32)(unsafe.Add(a, uint32(az+i)))
	*(*int32)(unsafe.Add(a, uint32(l+V))) = aA
	W = 12
	aB = *(*int32)(unsafe.Add(a, uint32(n+W)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+i)))
	*(*int32)(unsafe.Add(a, uint32(l+W))) = aC
	u = 16
	aD = *(*int32)(unsafe.Add(a, uint32(n+u)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+i)))
	*(*int32)(unsafe.Add(a, uint32(l+u))) = aE
	X = 20
	aF = *(*int32)(unsafe.Add(a, uint32(n+X)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+i)))
	*(*int32)(unsafe.Add(a, uint32(l+X))) = aG
	v = U + i
	if c&2147483644 != v {
		k = k + u
		U = v
		goto v
	}
	if S == 0 {
		goto b
	}
	Y = v
u:
	Z = Y<<2 + 8
	w = h + Z
	x = f + Z
	aa = S
w:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH+y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	ab = aa + -1
	if ab != 0 {
		w = w + y
		x = x + y
		aa = ab
		goto w
	}
b:
	if h != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn4697(m, aJ, 48)
	a = m.M
	if b == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+36))) = an
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
y:
	if b == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		d = b
		goto a
	}
z:
	ac = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ad == ac {
		ae = ac
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aM
A:
	if ae == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		d = o
		goto a
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto p
s:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ax
	goto t
}
func Fn329(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, e, j, B, C, ag, D, E, F, G, ah, o, ai, p, aj int32
	var ak, al, am, H, an, I, ao, J, ap, aq, ar, q, as, K, at, L int32
	var N, f, O, r, au, s, P, t, Q, R, g, av, aw, ax, c, ay int32
	var h, S, T, k, U, l, V, n, az, i, aA, W, aB, aC, u, aD int32
	var aE, X, aF, aG, v, Y, Z, w, x, aa, aH, y, aI, ab, aJ, b int32
	var aK, ac, aL, ad, aM, ae, d, af, aN int32
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aj {
		goto e
	}
	ak = Fn63(m, l0)
	a = m.M
	if -1 < ak {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	d = 0
a:
	af = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ah, 16916446)
	a = m.M
	goto d
i:
	j = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = 8192
	if uint32(B+C) < uint32(j) {
		G = 0
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ag != 0 {
		E = 1
		F = B
		goto l
	}
	Fn3721(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e+788)))
	E = base.B2i32(uint32(j) <= uint32(D+C))
	F = D
l:
	G = E & base.B2i32(uint32(F+-16384) <= uint32(j))
k:
	m.G0 = j
	if G == 0 {
		goto d
	}
	goto c
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(am+p<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(H+16)))
	I = 12
	ao = *(*int32)(unsafe.Add(a, uint32(H+I)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if J != ap {
		q = J
		goto m
	}
	aq = Fn63(m, l0)
	a = m.M
	if aq < 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = ar
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(as+q<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if at != 531 {
		L = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	L = K
o:
	N = L
p:
	if N == 0 {
		goto g
	}
	f = Fn350(m, l0)
	a = m.M
	if f == 0 {
		goto g
	}
	O = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < O {
		g = O
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + au + -4
	P = r
q:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(Q+-4) < 3 {
		goto r
	}
	if Q != 0 {
		g = t
		goto h
	}
r:
	R = P + -1
	if 0 < R {
		s = s + -4
		P = R
		goto q
	}
	g = t
h:
	if g == 0 {
		d = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if f != 0 {
		goto s
	}
	c = 0
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3603(m, c, ay)
	a = m.M
	if h == 0 {
		goto b
	}
	if c < 1 {
		goto b
	}
	S = c & 3
	if uint32(c) < 4 {
		Y = 0
		goto u
	}
	T = 0
	k = T
	U = T
v:
	l = h + k
	V = 8
	n = f + k
	az = *(*int32)(unsafe.Add(a, uint32(n+V)))
	i = 4
	aA = *(*int32)(unsafe.Add(a, uint32(az+i)))
	*(*int32)(unsafe.Add(a, uint32(l+V))) = aA
	W = 12
	aB = *(*int32)(unsafe.Add(a, uint32(n+W)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+i)))
	*(*int32)(unsafe.Add(a, uint32(l+W))) = aC
	u = 16
	aD = *(*int32)(unsafe.Add(a, uint32(n+u)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+i)))
	*(*int32)(unsafe.Add(a, uint32(l+u))) = aE
	X = 20
	aF = *(*int32)(unsafe.Add(a, uint32(n+X)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+i)))
	*(*int32)(unsafe.Add(a, uint32(l+X))) = aG
	v = U + i
	if c&2147483644 != v {
		k = k + u
		U = v
		goto v
	}
	if S == 0 {
		goto b
	}
	Y = v
u:
	Z = Y<<2 + 8
	w = h + Z
	x = f + Z
	aa = S
w:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH+y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	ab = aa + -1
	if ab != 0 {
		w = w + y
		x = x + y
		aa = ab
		goto w
	}
b:
	if h != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn4697(m, aJ, 48)
	a = m.M
	if b == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 24
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+36))) = an
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
y:
	if b == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		d = b
		goto a
	}
z:
	ac = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ad == ac {
		ae = ac
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aM
A:
	if ae == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		d = o
		goto a
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto p
s:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ax
	goto t
}
func Fn341(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, e, f, l, n, U, o, p, q, r, V, s, W, t, u int32
	var v, w, x, X, Y, Z, g, aa, y, ab, z, A, B, C, ac, ad int32
	var ae, h, af, D, ag, E, F, ah, c, ai, G, aj, H, ak, I, al int32
	var J, K, L, am, an, ao, i, ap, N, aq, O, P, ar, as, d, at int32
	var Q, au, R, av, S, b, T, aw int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		b = s
		goto a
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn333(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	w = Fn343(m, l0)
	a = m.M
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != X {
		g = x
		goto h
	}
	Y = Fn63(m, l0)
	a = m.M
	if Y < 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab != 17 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	z = y
j:
	A = z
k:
	if A == 0 {
		goto b
	}
	B = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if C != ac {
		h = C
		goto l
	}
	ad = Fn63(m, l0)
	a = m.M
	if ad < 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(af+h<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if ag != B {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	E = D
n:
	F = E
o:
	if F == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn4697(m, ah, 8)
	a = m.M
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
p:
	if c == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai == 0 {
		b = c
		goto a
	}
q:
	G = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if H == G {
		I = G
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ak
r:
	if I == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
a:
	T = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + -1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, V, 16916446)
	a = m.M
	goto e
g:
	f = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(e+788)))
	n = 8192
	if uint32(l+n) < uint32(f) {
		r = 0
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if U != 0 {
		p = 1
		q = l
		goto t
	}
	Fn3721(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e+788)))
	p = base.B2i32(uint32(f) <= uint32(o+n))
	q = o
t:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(f))
s:
	m.G0 = f
	if r == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		b = s
		goto a
	}
	J = Fn333(m, l0)
	a = m.M
	if J == 0 {
		goto c
	}
	K = Fn343(m, l0)
	a = m.M
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != am {
		i = L
		goto u
	}
	an = Fn63(m, l0)
	a = m.M
	if an < 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ao
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ap+i<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq != 17 {
		O = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	O = N
w:
	P = O
x:
	if P == 0 {
		goto c
	}
	ar = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if ar == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn4697(m, as, 8)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d+4))) = K
y:
	if d == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at == 0 {
		b = d
		goto a
	}
z:
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	R = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if R == Q {
		S = Q
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = av
A:
	if S == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto x
}
func Fn370(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, e, o, K, L, aM, N, O, P, Q, aN, p, aO, R, u int32
	var S, T, aP, aQ, f, aR, v, aS, aT, aU, aV, U, aW, aX, V, w int32
	var aY, x, W, aZ, a0, a1, y, a2, a3, c, X, a4, Y, Z, a5, a6 int32
	var a7, aa, ab, a8, z, a9, ba, ac, bb, ad, A, bc, bd, be, bf, g int32
	var bg, ae, bh, bi, bj, bk, bl, bm, af, bn, h, bo, ag, ah, bp, ai int32
	var aj, bq, br, bs, B, bt, ak, bu, al, am, q, bv, r, an, i, bw int32
	var ao, bx, ap, by, aq, bz, ar, as, bA, bB, j, bC, C, bD, bE, bF int32
	var bG, at, bH, bI, au, D, bJ, E, av, bK, bL, bM, F, bN, bO, d int32
	var aw, bP, ax, ay, bQ, bR, bS, az, aA, bT, G, bU, bV, aB, bW, aC int32
	var H, bX, bY, bZ, b0, k, b1, aD, b2, b3, b4, b5, b6, b7, aE, b8 int32
	var l, b9, aF, aG, ca, cb, s, cc, t, aH, n, cd, aI, ce, aJ, cf int32
	var aK, b, aL, cg int32
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto r
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	p = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		b = p
		goto a
	}
	R = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(R)))
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto s
	}
	aP = Fn4804(m)
	a = m.M
	aQ = Fn3720(m, aP, 1)
	a = m.M
	if aQ == 0 {
		goto t
	}
s:
	Fn94(m, l0)
	a = m.M
t:
	f = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != aS {
		goto k
	}
	aT = Fn63(m, l0)
	a = m.M
	if -1 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
b:
	X = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + -1
	if c == 0 {
		goto l
	}
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto v
	}
	a5 = Fn4804(m)
	a = m.M
	a6 = Fn3720(m, a5, 1)
	a = m.M
	if a6 == 0 {
		goto w
	}
v:
	Fn94(m, l0)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		h = 0
		goto d
	}
	aa = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	a8 = Fn69(m, l0, 22)
	a = m.M
	if a8 == 0 {
		goto m
	}
	z = Fn164(m, l0)
	a = m.M
	if z == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		h = z
		goto d
	}
	ba = Fn4116(m)
	a = m.M
	if ba == 0 {
		h = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	h = 0
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ag = h
	ah = bo
y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ah + -1
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	b = p
a:
	aL = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cg + -1
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aN, 16916446)
	a = m.M
	goto j
r:
	o = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(e+788)))
	L = 8192
	if uint32(K+L) < uint32(o) {
		Q = 0
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if aM != 0 {
		O = 1
		P = K
		goto B
	}
	Fn3721(m, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e+788)))
	O = base.B2i32(uint32(o) <= uint32(N+L))
	P = N
B:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(o))
A:
	m.G0 = o
	if Q == 0 {
		goto j
	}
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(R))) = u
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		b = p
		goto a
	}
	ar = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as == 4000 {
		goto C
	}
	bA = Fn4804(m)
	a = m.M
	bB = Fn3720(m, bA, 1)
	a = m.M
	if bB == 0 {
		goto D
	}
C:
	Fn94(m, l0)
	a = m.M
D:
	j = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		d = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != bD {
		goto n
	}
	bE = Fn63(m, l0)
	a = m.M
	if -1 < bE {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = j
c:
	aw = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + -1
	if d == 0 {
		goto h
	}
	ax = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay + 1
	if ay == 4000 {
		goto F
	}
	bQ = Fn4804(m)
	a = m.M
	bR = Fn3720(m, bQ, 1)
	a = m.M
	if bR == 0 {
		goto G
	}
F:
	Fn94(m, l0)
	a = m.M
G:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		l = 0
		goto e
	}
	az = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bT = Fn69(m, l0, 22)
	a = m.M
	if bT == 0 {
		goto o
	}
	G = Fn164(m, l0)
	a = m.M
	if G == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU == 0 {
		l = G
		goto e
	}
	bV = Fn4116(m)
	a = m.M
	if bV == 0 {
		l = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
H:
	l = 0
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aF = l
	aG = b9
I:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aG + -1
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		goto h
	}
	cb = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if cb == 0 {
		goto h
	}
	s = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn4697(m, cc, 8)
	a = m.M
	if t == s {
		n = s
		goto p
	}
	aH = Fn117(m, l0, d, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH == 0 {
		n = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = aF
	n = t
p:
	if n == 0 {
		goto J
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cd == 0 {
		b = n
		goto a
	}
J:
	aI = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, uint32(ce+88)))
	if aJ == aI {
		aK = aI
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cf
K:
	if aK == 0 {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
k:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aV+v<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(U+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(U+12)))
	V = Fn73(m, l0)
	a = m.M
	if V == 0 {
		goto L
	}
	w = Fn75(m, l0)
	a = m.M
	if w == 0 {
		c = f
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = 0
	W = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(w+W)))
	a0 = *(*int32)(unsafe.Add(a, uint32(w+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	y = Fn3516(m, aY, x, x, aX, aW, aZ, a0, a1)
	a = m.M
	if y == x {
		goto M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		c = y
		goto b
	}
M:
	a3 = Fn4116(m)
	a = m.M
	if a3 == 0 {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
u:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		c = f
		goto b
	}
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	c = f
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	ac = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bb == ac {
		h = ac
		goto d
	}
	ad = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		ag = 0
		ah = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = A + 1
	if A == 4000 {
		goto N
	}
	bd = Fn4804(m)
	a = m.M
	be = Fn3720(m, bd, 1)
	a = m.M
	if be == 0 {
		goto O
	}
N:
	Fn94(m, l0)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto f
	}
	g = Fn69(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bg = Fn65(m, 1, 32, l0)
	a = m.M
	if bg == 0 {
		goto f
	}
	ae = 0
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	bi = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bl = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn197(m, l0, bh, bi, bj, bk, bl, 16888209, ae)
	a = m.M
	bm = Fn4116(m)
	a = m.M
	if bm == ae {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab
	af = l0 + 88
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + -1
	goto x
z:
	ai = 12
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	if aj != bq {
		B = aj
		goto P
	}
	br = Fn63(m, l0)
	a = m.M
	if br < 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bs
P:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bt+B<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bu != ai {
		al = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	al = ak
R:
	am = al
S:
	if am == 0 {
		goto l
	}
	q = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn4697(m, bv, 8)
	a = m.M
	if r == q {
		i = q
		goto q
	}
	an = Fn117(m, l0, c, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an == 0 {
		i = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = ag
	i = r
q:
	if i == 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw == 0 {
		b = i
		goto a
	}
T:
	ao = 0
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ap == ao {
		aq = ao
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = by
U:
	if aq == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto S
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	b = p
	goto a
n:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bG+C<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(at+12)))
	au = Fn73(m, l0)
	a = m.M
	if au == 0 {
		goto V
	}
	D = Fn75(m, l0)
	a = m.M
	if D == 0 {
		d = j
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(au+4)))
	E = 0
	av = 20
	bK = *(*int32)(unsafe.Add(a, uint32(D+av)))
	bL = *(*int32)(unsafe.Add(a, uint32(D+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	F = Fn3516(m, bJ, E, E, bI, bH, bK, bL, bM)
	a = m.M
	if F == E {
		goto W
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bN == 0 {
		d = F
		goto c
	}
W:
	bO = Fn4116(m)
	a = m.M
	if bO == 0 {
		d = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto c
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		d = j
		goto c
	}
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	d = j
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	aB = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bW == aB {
		l = aB
		goto e
	}
	aC = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(aC)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		aF = 0
		aG = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = H + 1
	if H == 4000 {
		goto X
	}
	bY = Fn4804(m)
	a = m.M
	bZ = Fn3720(m, bY, 1)
	a = m.M
	if bZ == 0 {
		goto Y
	}
X:
	Fn94(m, l0)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		goto g
	}
	k = Fn69(m, l0, 22)
	a = m.M
	if k == 0 {
		goto g
	}
	b1 = Fn65(m, 1, 32, l0)
	a = m.M
	if b1 == 0 {
		goto g
	}
	aD = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	b3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	Fn197(m, l0, b2, b3, b4, b5, b6, 16888209, aD)
	a = m.M
	b7 = Fn4116(m)
	a = m.M
	if b7 == aD {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aA
	aE = l0 + 88
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 + -1
	goto H
}
func Fn383(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, i, l, z, A, ag, B, C, D, E, ah, F, ai, G, p int32
	var b, H, I, aj, ak, al, q, am, J, an, K, L, N, ao, ap, aq int32
	var r, ar, O, as, P, s, at, au, t, j, av, e, Q, aw, ax, R int32
	var S, ay, az, aA, aB, aC, aD, aE, aF, n, f, aG, T, aH, U, aI int32
	var V, aJ, c, W, aK, aL, aM, u, aN, X, aO, Y, v, aP, aQ, aR int32
	var w, k, aS, g, Z, aT, aU, aa, ab, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, o, h, a3, ac, a4, ad, a5, ae, d, af, a6 int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 0 {
		goto k
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		d = F
		goto a
	}
	G = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	b = Fn394(m, l0)
	a = m.M
	if b == 0 {
		goto j
	}
	H = 12
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if I != aj {
		q = I
		goto l
	}
	ak = Fn63(m, l0)
	a = m.M
	if ak < 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = al
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(am+q<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an != H {
		K = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	K = J
n:
	L = K
o:
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != ao {
		r = N
		goto p
	}
	ap = Fn63(m, l0)
	a = m.M
	if ap < 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aq
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(ar+r<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if as != 57 {
		P = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	P = O
r:
	s = P
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
d:
	d = 0
a:
	af = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + -1
	return d
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ah, 16916446)
	a = m.M
	goto i
k:
	l = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(i+788)))
	A = 8192
	if uint32(z+A) < uint32(l) {
		E = 0
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ag != 0 {
		C = 1
		D = z
		goto v
	}
	Fn3721(m, i)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(i+788)))
	C = base.B2i32(uint32(l) <= uint32(B+A))
	D = B
v:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(l))
u:
	m.G0 = l
	if E == 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		d = F
		goto a
	}
	c = Fn394(m, l0)
	a = m.M
	if c == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != aK {
		u = W
		goto w
	}
	aL = Fn63(m, l0)
	a = m.M
	if aL < 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = aM
w:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aN+u<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if aO != 57 {
		Y = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	Y = X
y:
	v = Y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto e
	}
	aQ = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if aQ == 0 {
		goto e
	}
	if v != 0 {
		goto A
	}
	h = c
f:
	if h == 0 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		d = h
		goto a
	}
B:
	ac = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ad == ac {
		ae = ac
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a5
C:
	if ae == 0 {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	goto s
t:
	if s != 0 {
		goto D
	}
	f = b
g:
	if f == 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG == 0 {
		d = f
		goto a
	}
E:
	T = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	U = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if U == T {
		V = T
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aI
F:
	if V == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
D:
	au = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = Fn758(m, au)
	a = m.M
	if t == 0 {
		f = 0
		goto g
	}
	j = 0
	av = Fn12684(m, t)
	a = m.M
	e = Fn3122(m, t, av, j)
	a = m.M
	if e == j {
		n = j
		goto b
	}
	Q = l0 + 20
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	ax = Fn4698(m, aw, e)
	a = m.M
	if -1 < ax {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		n = j
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		n = j
		goto b
	}
	Fn2143(m, e)
	a = m.M
	f = 0
	goto g
b:
	f = n
	goto g
G:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = Fn3516(m, ay, az, e, aA, aB, aC, aD, aE)
	a = m.M
	n = aF
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto z
A:
	aR = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = Fn758(m, aR)
	a = m.M
	if w == 0 {
		h = 0
		goto f
	}
	k = 0
	aS = Fn12684(m, w)
	a = m.M
	g = Fn3122(m, w, aS, k)
	a = m.M
	if g == k {
		o = k
		goto c
	}
	Z = l0 + 20
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	aU = Fn4698(m, aT, g)
	a = m.M
	if -1 < aU {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		o = k
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		o = k
		goto c
	}
	Fn2143(m, g)
	a = m.M
	h = 0
	goto f
c:
	h = o
	goto f
H:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a2 = Fn3516(m, aV, aW, g, aX, aY, aZ, a0, a1)
	a = m.M
	o = a2
	goto c
}
func Fn388(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, e, f, l, n, U, o, p, q, r, V, s, W, t, u int32
	var v, w, x, X, Y, Z, g, aa, y, ab, z, A, B, C, ac, ad int32
	var ae, h, af, D, ag, E, F, ah, c, ai, G, aj, H, ak, I, al int32
	var J, K, L, am, an, ao, i, ap, N, aq, O, P, ar, as, d, at int32
	var Q, au, R, av, S, b, T, aw int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		b = s
		goto a
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn381(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	w = Fn389(m, l0)
	a = m.M
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != X {
		g = x
		goto h
	}
	Y = Fn63(m, l0)
	a = m.M
	if Y < 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab != 17 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	z = y
j:
	A = z
k:
	if A == 0 {
		goto b
	}
	B = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if C != ac {
		h = C
		goto l
	}
	ad = Fn63(m, l0)
	a = m.M
	if ad < 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(af+h<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if ag != B {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	E = D
n:
	F = E
o:
	if F == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn4697(m, ah, 8)
	a = m.M
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
p:
	if c == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai == 0 {
		b = c
		goto a
	}
q:
	G = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if H == G {
		I = G
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ak
r:
	if I == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
a:
	T = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + -1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, V, 16916446)
	a = m.M
	goto e
g:
	f = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(e+788)))
	n = 8192
	if uint32(l+n) < uint32(f) {
		r = 0
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if U != 0 {
		p = 1
		q = l
		goto t
	}
	Fn3721(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e+788)))
	p = base.B2i32(uint32(f) <= uint32(o+n))
	q = o
t:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(f))
s:
	m.G0 = f
	if r == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		b = s
		goto a
	}
	J = Fn381(m, l0)
	a = m.M
	if J == 0 {
		goto c
	}
	K = Fn389(m, l0)
	a = m.M
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != am {
		i = L
		goto u
	}
	an = Fn63(m, l0)
	a = m.M
	if an < 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ao
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ap+i<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq != 17 {
		O = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	O = N
w:
	P = O
x:
	if P == 0 {
		goto c
	}
	ar = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if ar == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn4697(m, as, 8)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d+4))) = K
y:
	if d == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at == 0 {
		b = d
		goto a
	}
z:
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	R = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if R == Q {
		S = Q
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = av
A:
	if S == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto x
}
func Fn398(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, i, o, H, I, aM, J, K, L, N, aN, O, aO, P, r int32
	var Q, R, aP, aQ, j, aR, s, aS, aT, aU, aV, S, aW, aX, T, U int32
	var V, aY, aZ, a0, a1, W, a2, a3, X, a4, Y, a5, t, a6, Z, aa int32
	var a7, a8, a9, u, ba, bb, b, ab, bc, ac, ad, bd, be, bf, v, bg int32
	var ae, bh, af, ag, ah, bi, bj, bk, w, bl, ai, bm, aj, x, bn, bo int32
	var y, k, bp, e, ak, bq, br, al, am, bs, bt, bu, bv, bw, bx, by int32
	var bz, p, f, bA, an, bB, ao, bC, ap, bD, aq, ar, bE, bF, l, bG int32
	var z, bH, bI, bJ, bK, as, bL, bM, at, au, av, bN, bO, bP, bQ, aw int32
	var bR, bS, ax, bT, ay, bU, A, bV, az, aA, bW, bX, bY, B, bZ, b0 int32
	var c, aB, b1, aC, b2, b3, b4, C, b5, aD, b6, aE, D, b7, b8, b9 int32
	var E, n, ca, g, aF, cb, cc, aG, aH, cd, ce, cf, cg, ch, ci, cj int32
	var ck, q, h, cl, aI, cm, aJ, cn, aK, d, aL, co int32
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 0 {
		goto s
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		d = O
		goto c
	}
	P = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto t
	}
	aP = Fn4804(m)
	a = m.M
	aQ = Fn3720(m, aP, 1)
	a = m.M
	if aQ == 0 {
		goto u
	}
t:
	Fn94(m, l0)
	a = m.M
u:
	j = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s != aS {
		goto n
	}
	aT = Fn63(m, l0)
	a = m.M
	if -1 < aT {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = j
a:
	ab = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + -1
	if b == 0 {
		goto o
	}
	ac = 12
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	if ad != bd {
		v = ad
		goto w
	}
	be = Fn63(m, l0)
	a = m.M
	if be < 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bf
w:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bg+v<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bh != ac {
		af = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	af = ae
y:
	ag = af
z:
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != bi {
		w = ah
		goto A
	}
	bj = Fn63(m, l0)
	a = m.M
	if bj < 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bk
A:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bl+w<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bm != 57 {
		aj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	aj = ai
C:
	x = aj
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
f:
	d = 0
c:
	aL = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + -1
	return d
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aN, 16916446)
	a = m.M
	goto m
s:
	o = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(i+788)))
	I = 8192
	if uint32(H+I) < uint32(o) {
		N = 0
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aM != 0 {
		K = 1
		L = H
		goto G
	}
	Fn3721(m, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i+788)))
	K = base.B2i32(uint32(o) <= uint32(J+I))
	L = J
G:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(o))
F:
	m.G0 = o
	if N == 0 {
		goto m
	}
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	bD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bD != 0 {
		d = O
		goto c
	}
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	if ar == 4000 {
		goto H
	}
	bE = Fn4804(m)
	a = m.M
	bF = Fn3720(m, bE, 1)
	a = m.M
	if bF == 0 {
		goto I
	}
H:
	Fn94(m, l0)
	a = m.M
I:
	l = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG != 0 {
		c = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != bH {
		goto p
	}
	bI = Fn63(m, l0)
	a = m.M
	if -1 < bI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = l
b:
	aB = l0 + 88
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + -1
	if c == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != b2 {
		C = aC
		goto K
	}
	b3 = Fn63(m, l0)
	a = m.M
	if b3 < 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = b4
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(b5+C<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b6 != 57 {
		aE = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	aE = aD
M:
	D = aE
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 != 0 {
		goto g
	}
	b8 = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if b8 == 0 {
		goto g
	}
	if D != 0 {
		goto O
	}
	h = c
h:
	if h == 0 {
		goto P
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl == 0 {
		d = h
		goto c
	}
P:
	aI = 0
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm+88)))
	if aJ == aI {
		aK = aI
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cn
Q:
	if aK == 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
n:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aV+s<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	T = Fn73(m, l0)
	a = m.M
	if T == 0 {
		goto R
	}
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto S
	}
	aY = Fn4804(m)
	a = m.M
	aZ = Fn3720(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto T
	}
S:
	Fn94(m, l0)
	a = m.M
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		goto i
	}
	a1 = Fn69(m, l0, 11)
	a = m.M
	if a1 == 0 {
		goto i
	}
	W = Fn268(m, l0)
	a = m.M
	if W == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto q
	}
	a3 = Fn4116(m)
	a = m.M
	if a3 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	X = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + -1
R:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	b = j
	goto a
v:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		b = j
		goto a
	}
	goto n
q:
	Y = l0 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + -1
	t = Fn75(m, l0)
	a = m.M
	if t == 0 {
		b = j
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	Z = 0
	aa = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(t+aa)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	u = Fn3516(m, a6, W, Z, aX, aW, a7, a8, a9)
	a = m.M
	if u == Z {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		b = u
		goto a
	}
U:
	bb = Fn4116(m)
	a = m.M
	if bb == 0 {
		b = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = 0
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto D
E:
	if x != 0 {
		goto V
	}
	f = b
j:
	if f == 0 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA == 0 {
		d = f
		goto c
	}
W:
	an = 0
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = *(*int32)(unsafe.Add(a, uint32(bB+88)))
	if ao == an {
		ap = an
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = bC
X:
	if ap == 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
V:
	bo = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = Fn758(m, bo)
	a = m.M
	if y == 0 {
		f = 0
		goto j
	}
	k = 0
	bp = Fn12684(m, y)
	a = m.M
	e = Fn3122(m, y, bp, k)
	a = m.M
	if e == k {
		p = k
		goto d
	}
	ak = l0 + 20
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = Fn4698(m, bq, e)
	a = m.M
	if -1 < br {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		p = k
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		p = k
		goto d
	}
	Fn2143(m, e)
	a = m.M
	f = 0
	goto j
d:
	f = p
	goto j
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+24)))
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	bz = Fn3516(m, bs, bt, e, bu, bv, bw, bx, by)
	a = m.M
	p = bz
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
	goto f
p:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bK+z<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(as+12)))
	at = Fn73(m, l0)
	a = m.M
	if at == 0 {
		goto Z
	}
	au = l0 + 88
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av + 1
	if av == 4000 {
		goto aa
	}
	bN = Fn4804(m)
	a = m.M
	bO = Fn3720(m, bN, 1)
	a = m.M
	if bO == 0 {
		goto ab
	}
aa:
	Fn94(m, l0)
	a = m.M
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		goto k
	}
	bQ = Fn69(m, l0, 11)
	a = m.M
	if bQ == 0 {
		goto k
	}
	aw = Fn268(m, l0)
	a = m.M
	if aw == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		goto r
	}
	bS = Fn4116(m)
	a = m.M
	if bS == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	ax = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + -1
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	c = l
	goto b
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		c = l
		goto b
	}
	goto p
r:
	ay = l0 + 88
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + -1
	A = Fn75(m, l0)
	a = m.M
	if A == 0 {
		c = l
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(at+4)))
	az = 0
	aA = 20
	bW = *(*int32)(unsafe.Add(a, uint32(A+aA)))
	bX = *(*int32)(unsafe.Add(a, uint32(A+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	B = Fn3516(m, bV, aw, az, bM, bL, bW, bX, bY)
	a = m.M
	if B == az {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ == 0 {
		c = B
		goto b
	}
ac:
	b0 = Fn4116(m)
	a = m.M
	if b0 == 0 {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = 0
	goto N
O:
	b9 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = Fn758(m, b9)
	a = m.M
	if E == 0 {
		h = 0
		goto h
	}
	n = 0
	ca = Fn12684(m, E)
	a = m.M
	g = Fn3122(m, E, ca, n)
	a = m.M
	if g == n {
		q = n
		goto e
	}
	aF = l0 + 20
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	cc = Fn4698(m, cb, g)
	a = m.M
	if -1 < cc {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		q = n
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		q = n
		goto e
	}
	Fn2143(m, g)
	a = m.M
	h = 0
	goto h
e:
	h = q
	goto h
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ch = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	ck = Fn3516(m, cd, ce, g, cf, cg, ch, ci, cj)
	a = m.M
	q = ck
	goto e
}
func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, f, g, h, v, i, w, b, j, k, l, n, e, o, x int32
	var y, z, p, A, q, B, r, s, t, C, D, E, F, G, c int32
	_ = G
	u = m.G0
	d = u - 16
	m.G0 = d
	if l0 == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
d:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == f {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if v != 0 {
		c = f
		goto b
	}
f:
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	b = Fn3051(m, 16921545)
	a = m.M
	if b == i {
		goto c
	}
	Fn4106(m, g, w, b)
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
	c = i
b:
	m.G0 = d + 16
	return c
e:
	l = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if o == 0 {
		goto g
	}
	x = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = x
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn4102(m, F, 16951403, d)
	a = m.M
	c = E
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if y&32 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if z == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if A&32 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if q == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if B == 0 {
		goto a
	}
	r = Fn523(m, l0, l1, 0)
	a = m.M
	if r != 20200580 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, _consts[18])) = t
	if t != 0 {
		goto a
	}
	Fn2143(m, 20200580)
	a = m.M
	goto a
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, o, p, q, f, r, s, g, t, h, u, i, v, j, w int32
	var x, y, d, z, k, e, l, n int32
	_ = x
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = l4 + (l1 - l2)
	if -1 < b {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if o < 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, p, 16948083)
	a = m.M
	return -1
b:
	if l4 < 1 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	base.MemoryCopy(m, n+l1, l3, l4)
c:
	return l
f:
	if b == 0 {
		e = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j <= 2147483630-b {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn1131(m, w)
	a = m.M
	return -1
g:
	if l1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c - b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn643(m, l0, r+b)
	a = m.M
	if -1 < s {
		i = 0
		goto e
	}
	if l1 != 0 {
		goto j
	}
	g = l0 + 20
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t + b
	return -1
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = q - l2
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, c+l1+l4, c+l2, f)
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = i
	n = v
	goto b
j:
	h = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u + b
	i = -1
	goto e
a:
	l = 0
	n = e
	goto b
h:
	y = Fn643(m, l0, j+b)
	a = m.M
	if !(0 <= y) {
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = z - (l4 + l1)
	if k == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d+l1+l4, d+l2, k)
	e = d
	goto a
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, p, x, ai, aj, b, ak, al, am, g, an, y, z, A, B, ao int32
	var q, r, C, ap, h, D, E, aq, F, i, G, H, I, ar, J, as int32
	var K, j, k, L, at, au, N, O, c, l, av, P, Q, R, S, T int32
	var aw, s, t, U, ax, n, V, W, o, X, Y, d, Z, ay, aa, az int32
	var ab, aA, ac, e, aB, aC, ad, ae, af, u, v, w, ag, f int32
	ah = m.G0
	p = ah - 16
	m.G0 = p
	if l2 == 2 {
		goto f
	}
	x = 2
	ai = Fn4244(m, 16789772, l2, x, x)
	a = m.M
	if ai != 0 {
		goto f
	}
	f = 0
a:
	m.G0 = p + 16
	return f
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn506(m, aj)
	a = m.M
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto o
	}
	Fn4146(m, 16961948, 714)
	a = m.M
g:
	F = -1
p:
	i = F
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto i
	}
	Fn2143(m, b)
	a = m.M
i:
	if i != -1 {
		j = i
		goto j
	}
n:
	I = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if J == I {
		K = I
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = as
q:
	if K == 0 {
		goto r
	}
	f = 0
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = p + 12
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	if k != 0 {
		goto s
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	d = -1
k:
	if d != -1 {
		goto t
	}
	Z = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if aa == Z {
		ab = Z
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = az
u:
	if ab == 0 {
		goto l
	}
v:
	f = 0
	goto a
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&1 == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, am, 16952475)
		a = m.M
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(g)) {
		an = *(*int32)(unsafe.Add(a, uint32(b+12)))
		i = an * (1 - g&3)
		goto h
	}
	y = 3
	z = int32(uint32(g) >> (uint(y) % 32))
	A = g & y
	B = z<<2 + b
	ao = *(*int32)(unsafe.Add(a, uint32(B+8)))
	q = ao
	r = B + 4
	C = z + -1
w:
	if 3 < uint32(q) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	h = ap | q<<30
	D = C + -1
	if 0 < D {
		q = h
		r = r + -4
		C = D
		goto w
	}
	if h < 0 {
		goto x
	}
	i = h * (1 - A)
	goto h
b:
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, aq, 16803312)
	a = m.M
	goto g
x:
	if uint32(A) < 2 {
		goto b
	}
	E = -2147483648
	if h == E {
		F = E
		goto p
	}
	goto b
r:
	j = -1
	goto j
y:
	ac = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = Fn643(m, l0, e+1)
	a = m.M
	if aB < ac {
		f = ac
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ad = e + j
	ae = 0
	if ae < ad {
		goto z
	}
	af = ae
A:
	if j < 0 {
		goto B
	}
	u = j
C:
	if u < e {
		goto D
	}
	v = e
E:
	w = aC + v
	ag = e - v
	if ag == 0 {
		goto F
	}
	base.MemoryCopy(m, w+1, w, ag)
F:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(d)
	f = 20199788
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aA, 17039459)
	a = m.M
	goto v
t:
	if uint32(d) < 256 {
		goto y
	}
	goto l
s:
	at = *(*int32)(unsafe.Add(a, uint32(k+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	N = au & 16777216
	if N != 0 {
		c = k
		goto m
	}
	O = Fn506(m, k)
	a = m.M
	if O != 0 {
		c = O
		goto m
	}
	d = -1
	goto k
m:
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(l) {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = av * (1 - l&3)
c:
	if N != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	d = o
	goto k
G:
	P = 3
	Q = int32(uint32(l) >> (uint(P) % 32))
	R = l & P
	S = 1 - R
	T = Q<<2 + c
	aw = *(*int32)(unsafe.Add(a, uint32(T+8)))
	s = aw
	t = T + 4
	U = Q + -1
H:
	if 4 <= uint32(s) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	n = ax | s<<30
	V = U + -1
	if 0 < V {
		s = n
		t = t + -4
		U = V
		goto H
	}
	if n < 0 {
		goto I
	}
	o = n * S
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = S
	o = -1
	goto c
I:
	if uint32(R) < 2 {
		goto e
	}
	W = -2147483648
	if n == W {
		o = W
		goto c
	}
	goto e
z:
	af = ad
	goto A
B:
	u = af
	goto C
D:
	v = u
	goto E
}
func Fn709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, A, I, av, aw, J, K, g, s, ax, L, N, O, P, Q, ay int32
	var B, C, R, az, t, S, T, u, U, V, i, W, aA, X, aB, Y int32
	var aC, b, c, v, Z, aD, aa, h, ab, aE, l, ac, ad, n, aF, o int32
	var ae, af, p, aG, q, ag, ah, ai, r, aH, aj, f, d, e, aI, w int32
	var D, aJ, ak, al, am, E, F, x, j, k, y, an, aK, ao, G, ap int32
	var H, aL, aM, aN, aO, aP, aq, ar, as, aQ, at, z int32
	au = m.G0
	A = au - 16
	m.G0 = A
	I = A + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if l1 != 0 {
		goto o
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	i = -1
i:
	if i != -1 {
		goto p
	}
	W = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if X == W {
		Y = W
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aB
q:
	if Y == 0 {
		goto j
	}
r:
	z = 0
c:
	m.G0 = A + 16
	return z
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < c {
		goto t
	}
	if uint32(b+c) <= uint32(b) {
		goto d
	}
	v = b
	Z = c
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aD == i&255 {
		ap = v
		goto k
	}
	aa = Z + -1
	if aa != 0 {
		v = v + 1
		Z = aa
		goto u
	}
d:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aM, 16784470)
	a = m.M
	z = aL
	goto c
j:
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aC, 17039459)
	a = m.M
	goto r
p:
	if uint32(i) < 256 {
		goto s
	}
	goto j
o:
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	J = aw & 16777216
	if J != 0 {
		g = l1
		goto l
	}
	K = Fn506(m, l1)
	a = m.M
	if K != 0 {
		g = K
		goto l
	}
	i = -1
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(s) {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	u = ax * (1 - s&3)
e:
	if J != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	i = u
	goto i
v:
	L = 3
	N = int32(uint32(s) >> (uint(L) % 32))
	O = s & L
	P = 1 - O
	Q = N<<2 + g
	ay = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	B = ay
	C = Q + 4
	R = N + -1
w:
	if 4 <= uint32(B) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	t = az | B<<30
	S = R + -1
	if 0 < S {
		B = t
		C = C + -4
		R = S
		goto w
	}
	if t < 0 {
		goto x
	}
	u = t * P
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = P
	u = -1
	goto e
x:
	if uint32(O) < 2 {
		goto g
	}
	T = -2147483648
	if t == T {
		u = T
		goto e
	}
	goto g
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aN < 1 {
		goto z
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, aP, 16948083)
	a = m.M
	z = aO
	goto c
k:
	H = ap - b
	if -1 < H {
		goto y
	}
	goto d
t:
	h = base.I32_extend8_s(i)
	ab = 0
	if b&3 == ab {
		goto m
	}
	if c == 0 {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != h&255 {
		goto A
	}
	j = b
	k = c
b:
	y = j
	an = k
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aK != h&255 {
		goto C
	}
	G = y
D:
	if G == 0 {
		goto d
	}
	ap = G
	goto k
h:
	G = 0
	goto D
a:
	if f == 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI == h&255 {
		F = d
		x = e
		goto n
	}
	if uint32(e) < 4 {
		F = d
		x = e
		goto n
	}
	w = d
	D = e
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = aJ ^ h&255*16843009
	al = -2139062144
	if (16843008-ak|ak)&al != al {
		j = w
		k = D
		goto b
	}
	am = w + 4
	E = D + -4
	if 3 < uint32(E) {
		w = am
		D = E
		goto E
	}
	F = am
	x = E
n:
	if x == 0 {
		goto h
	}
	j = F
	k = x
	goto b
m:
	f = base.B2i32(c != ab)
	d = b
	e = c
	goto a
A:
	l = c + -1
	ac = 0
	ad = base.B2i32(l != ac)
	n = b + 1
	if n&3 == ac {
		f = ad
		d = n
		e = l
		goto a
	}
	if l == 0 {
		f = ad
		d = n
		e = l
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aF == h&255 {
		j = n
		k = l
		goto b
	}
	o = c + -2
	ae = 0
	af = base.B2i32(o != ae)
	p = b + 2
	if p&3 == ae {
		f = af
		d = p
		e = o
		goto a
	}
	if o == 0 {
		f = af
		d = p
		e = o
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aG == h&255 {
		j = p
		k = o
		goto b
	}
	q = c + -3
	ag = 0
	ah = base.B2i32(q != ag)
	ai = 3
	r = b + ai
	if r&ai == ag {
		f = ah
		d = r
		e = q
		goto a
	}
	if q == 0 {
		f = ah
		d = r
		e = q
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aH == h&255 {
		j = r
		k = q
		goto b
	}
	aj = c + -4
	f = base.B2i32(aj != 0)
	d = b + 4
	e = aj
	goto a
C:
	ao = an + -1
	if ao != 0 {
		y = y + 1
		an = ao
		goto B
	}
	goto h
z:
	aq = c - H
	if aq == 0 {
		goto F
	}
	ar = b + H
	base.MemoryCopy(m, ar, ar+1, aq)
F:
	as = 0
	aQ = Fn643(m, l0, c+-1)
	a = m.M
	if aQ < as {
		goto G
	}
	at = 20199788
H:
	z = at
	goto c
G:
	at = as
	goto H
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, b, f, l, y, n, z, d, o, p, q, A, e, B, r int32
	var j, g, C, s, D, t, k, h, E, u, i, F, v, c int32
	w = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if l0 == w {
		goto e
	}
	if l1 != 0 {
		goto f
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if l == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if y != 0 {
		c = 0
		goto a
	}
g:
	n = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	d = Fn3051(m, 16921545)
	a = m.M
	if d == n {
		goto b
	}
	Fn4106(m, f, z, d)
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
	Fn2143(m, d)
	a = m.M
b:
	c = n
a:
	m.G0 = b + 16
	return c
f:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 | q
	A = Fn2178(m, f, b+12, l1, b+8)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < A {
		goto h
	}
	if e&1 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	r = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	j = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g&1 != 0 {
		c = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	s = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		c = j
		goto a
	}
	Fn2143(m, g)
	a = m.M
	c = j
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	t = -2
	k = Fn874(m, f, D&t, e&t, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h&1 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	u = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i&1 != 0 {
		c = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	v = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		c = k
		goto a
	}
	Fn2143(m, i)
	a = m.M
	c = k
	goto a
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, l, d, n, g, e, o, p, q, c, h, I, r, J, i, s int32
	var K, L, N, O, P, t, u, j, v, w, Q, R, x, y, b, z int32
	var S, A, B, C, D, E, k, F, T, G, U, f int32
	_ = P
	H = m.G0
	l = 16
	d = H - l
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = l1 + l
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if n == 1 {
		q = g
		goto e
	}
b:
	e = 0
	o = 1
	p = Fn4243(m, g, n, l2, e, 20162604, o, o, e, e, d+12)
	a = m.M
	if p == e {
		f = e
		goto a
	}
	q = p
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	h = 0
	if c == h {
		i = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if r == 0 {
		i = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+4)))
	i = base.B2i32(J != 0)
c:
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if K&6 == 0 {
		goto g
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn4102(m, O, 16859001, d)
	a = m.M
	f = N
a:
	m.G0 = d + 16
	return f
g:
	t = 20161888
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if j&4 == u {
		y = v
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, uint32(w+16)))
	R = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = Q + R
	y = v + x<<2 + (x+3)&-4 + 4
h:
	b = Fn4220(m, y, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != u))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = z + 1
i:
	Fn2196(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if S&4 == 0 {
		goto d
	}
	Fn1892(m, b, t)
	a = m.M
d:
	if b == 0 {
		f = 0
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
j:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	F = b + -4
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | T&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	G = B + 3824
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	f = b
	goto a
}
func Fn1050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, h, c, i, j, u, v, w, x, b, y, z, A, k, l, n int32
	var o, B, C, d, p, D, E, f, q, r, e, s, g int32
	t = m.G0
	h = 16
	c = t - h
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if i != 0 {
		e = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&16 != 0 {
		goto f
	}
e:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, w, 16800905)
	a = m.M
a:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	g = n
b:
	m.G0 = c + 16
	return g
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	g = e
	goto b
g:
	o = 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	C = m.G0
	d = C - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	p = d + o
	Fn2993(m, p)
	a = m.M
	D = Fn3064(m, p, 16980017, c)
	a = m.M
	if -1 < D {
		goto h
	}
	Fn2997(m, d+12)
	a = m.M
	f = 0
i:
	m.G0 = d + 48
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	if f != 0 {
		e = f
		goto c
	}
	g = 0
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2166(m, x, 20281716)
	a = m.M
	if b == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, A, 16800786)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
h:
	E = Fn3010(m, d+12)
	a = m.M
	f = E
	goto i
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, B, C, c, l, D, E, F, G, H, d, n, e, o, p int32
	var q, r, f, j, s, g, t, u, v, h, w, i, x, y, z, b int32
	_ = H
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	C = m.G0
	c = C - 16
	m.G0 = c
	l = 1
	if l2 == 0 {
		d = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == 20191392 {
		goto e
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	d = 0
b:
	m.G0 = c + 16
	if d == 0 {
		return -1
	}
d:
	n = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	switch k {
	case 0:
		b = k
		goto a
	case 1:
		goto g
	default:
	}
	v = l0 + 36
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	i = 0
	if h == i {
		b = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		b = i
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		b = i
		goto a
	}
	z = h
i:
	Fn2143(m, z)
	a = m.M
	b = 0
a:
	return b
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if E == 0 {
		d = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4102(m, G, 16806929, c)
	a = m.M
	d = F
	goto b
g:
	r = l0 + 36
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	g = 0
	if f == g {
		b = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		b = g
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u == 0 {
		z = f
		goto i
	}
	b = g
	goto a
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	b = 0
a:
	return b
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	b = 0
a:
	return b
}
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, h, c, i, j, k, v, w, l, n, d, o, p, q, r int32
	var e, g, s, t, x, b int32
	if l1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, u, 16950817)
	a = m.M
d:
	b = -1
a:
	return b
c:
	if l1 != 20199788 {
		goto e
	}
	f = 0
	h = l0 + 60
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = i + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 20199788
	if c == 0 {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		b = f
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		b = f
		goto a
	}
	Fn2143(m, c)
	a = m.M
	return 0
e:
	if l1 != 0 {
		goto g
	}
	l = 0
h:
	if l == 0 {
		goto i
	}
	n = l0 + 60
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	r = l0 + 56
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e != 0 {
		goto k
	}
	return 0
i:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, x, 16920702)
	a = m.M
	goto d
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+64)))
	l = base.B2i32(w != 0)
	goto h
k:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		b = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		b = g
		goto a
	}
	Fn2143(m, e)
	a = m.M
	return 0
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, j, d, A, B, C, e, c, b, k, l, n, f, o, D int32
	var p, E, F, q, r, s, t, u, i, g, v, h, G, w, x int32
	_, _, _ = y, C, F
	if l2 == 0 {
		y = 0
		z = m.G0
		j = 16
		d = z - j
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16961758
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 508
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		B = *(*int32)(unsafe.Add(a, _consts[17]))
		C = Fn4107(m, A, B, 16881121, d)
		a = m.M
		m.G0 = d + j
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = c + 1
	if e < b {
		goto a
	}
	if e < 33 {
		goto c
	}
	if b < e>>1 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = c + -1
	s = c + l1
	t = 0
	if t < s {
		goto d
	}
	u = t
e:
	if l1 < 0 {
		goto f
	}
	i = l1
g:
	if i < c {
		goto h
	}
	g = c
i:
	if r < g {
		goto j
	}
	v = r
	h = c<<2 + q + -4
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = G
	w = v + -1
	if g <= w {
		v = w
		h = h + -4
		goto k
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
l:
	*(*int32)(unsafe.Add(a, uint32(q+g<<2))) = l2
	return 0
a:
	k = -4
	l = (c + b>>3 + 7) & k
	if l-b < 1 {
		goto m
	}
	n = l
n:
	if b != 0 {
		goto o
	}
	f = 0
p:
	if 536870911 < uint32(f) {
		goto q
	}
	o = l0 + 12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Fn2363(m, D, f<<2)
	a = m.M
	if p != 0 {
		goto r
	}
q:
	if e <= b {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	goto b
m:
	n = c&k + 4
	goto n
o:
	f = n
	goto p
s:
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = Fn1131(m, E)
	a = m.M
	return -1
d:
	u = s
	goto e
f:
	i = u
	goto g
h:
	g = i
	goto i
}
func Fn1648(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, c, q, r, i, f, j, b, s, t, k, g int32
	var h, l int32
	_, _ = r, t
	if !(1024 < uint32(l0)) {
		return l0<<4 + 20253584
	}
	if 1073741823 < uint32(l0) {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if e == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = p + -1
	Fn2196(m, e)
	a = m.M
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0
	j = 8
	*(*int32)(unsafe.Add(a, uint32(f+j))) = j
	return f
a:
	b = Fn2371(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = Fn1131(m, s)
	a = m.M
	return 0
b:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[7]))
		r = Fn1131(m, q)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = i + 1
e:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20190420
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = k + 1
f:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	g = l0
	h = b + 12
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g & 1073741823
	l = int32(uint32(g) >> 30)
	if l != 0 {
		g = l
		h = h + 4
		goto g
	}
	return b
}
func Fn1650(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, c, q, r, i, f, j, b, s, t, k, g int32
	var h, l int32
	_, _ = r, t
	if !(1024 < uint32(l0)) {
		return l0<<4 + 20253584
	}
	if 1073741823 < uint32(l0) {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if e == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = p + -1
	Fn2196(m, e)
	a = m.M
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0
	j = 8
	*(*int32)(unsafe.Add(a, uint32(f+j))) = j
	return f
a:
	b = Fn2371(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = Fn1131(m, s)
	a = m.M
	return 0
b:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[7]))
		r = Fn1131(m, q)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = i + 1
e:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20190420
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = k + 1
f:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	g = l0
	h = b + 12
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g & 1073741823
	l = int32(uint32(g) >> 30)
	if l != 0 {
		g = l
		h = h + 4
		goto g
	}
	return b
}
func Fn1651(m *base.Module, l0 float64) int32 {
	a := m.M
	var E, h, F, G, H, I, J, f, s, l, K, L, n, i, b, N int32
	var O, P, Q, j, k, R, S, t, g, T, u, o, c, v, w, p int32
	var x, y, z, A, d int32
	var B, e, U, C, q, V, r, W float64
	var D int64
	_, _ = P, T
	E = m.G0
	h = E - 16
	m.G0 = h
	B = base.F64_abs(l0)
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto f
	}
	F = Fn1647(m, base.I32_trunc_sat_f64_s(l0))
	a = m.M
	d = F
a:
	m.G0 = h + 16
	return d
f:
	if base.F64_ne(B, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, H, 16871212)
		a = m.M
		d = G
		goto a
	}
	if base.F64_eq(l0, l0) == 0 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, J, 16871253)
		a = m.M
		d = I
		goto a
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto g
	}
	e = l0
h:
	f = h + 12
	D = base.I64_reinterpret_f64(e)
	s = 2047
	l = base.I32_wrap_i64(int64(uint64(D)>>52)) & s
	if l == s {
		C = e
		goto b
	}
	if l != 0 {
		goto i
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	q = e
c:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = L + -1
	i = base.I32_div_s(n, int32(30))
	b = i + 1
	if b < 536870909 {
		goto k
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, O, 16871289)
	a = m.M
	c = N
d:
	if c != 0 {
		goto l
	}
	d = 0
	goto a
g:
	e = base.F64_neg(l0)
	goto h
b:
	q = C
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + -1022
	C = base.F64_reinterpret_i64(D&-9218868437227405313 | 4602678819172646912)
	goto b
j:
	U = Fn12580(m, base.F64_mul(e, float64(1.8446744073709552e+19)), f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + -64
	q = U
	goto c
l:
	if n < -29 {
		goto m
	}
	v = 2
	V = Fn12595(m, q, n-i*30+1)
	a = m.M
	r = V
	w = i + v
	p = i<<(uint(v)%32) + c + 12
n:
	x = base.I32_trunc_sat_f64_u(r)
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	W = Fn12595(m, base.F64_sub(r, base.F64_convert_i32_u(x)), 30)
	a = m.M
	y = w + -1
	if 1 < y {
		r = W
		w = y
		p = p + -4
		goto n
	}
m:
	if base.F64_lt(l0, float64(0)) == 0 {
		d = c
		goto a
	}
	z = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - A&3 | A&-8
	d = c
	goto a
k:
	P = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto e
	}
	Q = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == Q {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = S + -1
	Fn2196(m, k)
	a = m.M
	o = k
o:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = b<<3 | base.B2i32(b == 0)
	c = o
	goto d
e:
	if 1 < uint32(b) {
		goto p
	}
	t = 1
q:
	g = Fn2371(m, t<<2+12)
	a = m.M
	if g == 0 {
		T = Fn4136(m)
		a = m.M
		c = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
r:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	o = g
	goto o
p:
	t = b
	goto q
}
func Fn1724(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, c, q, r, i, f, j, b, s, t, k, g int32
	var h, l int32
	_, _ = r, t
	if !(1024 < uint32(l0)) {
		return l0<<4 + 20253584
	}
	if 1073741823 < uint32(l0) {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if e == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = p + -1
	Fn2196(m, e)
	a = m.M
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0
	j = 8
	*(*int32)(unsafe.Add(a, uint32(f+j))) = j
	return f
a:
	b = Fn2371(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = Fn1131(m, s)
	a = m.M
	return 0
b:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[7]))
		r = Fn1131(m, q)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = i + 1
e:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20190420
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = k + 1
f:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	g = l0
	h = b + 12
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g & 1073741823
	l = int32(uint32(g) >> 30)
	if l != 0 {
		g = l
		h = h + 4
		goto g
	}
	return b
}
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, g, W, u, i, j, v, w, x, k, y, X, z, l, n int32
	var Y, Z, A, e, aa, ab, ac, ad, B, C, f, ae, D, c, af, E int32
	var ag, ah, F, h, G, H, o, I, p, q, J, K, L, r, N, ai int32
	var O, s, t, P, aj, Q, R, ak, S, T, U, al, am, d int32
	_, _, _, _ = Y, ac, ak, al
	V = m.G0
	b = V - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20194384 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if W&536870912 != 0 {
		goto b
	}
	u = 20194384
	i = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if i != 0 {
		goto i
	}
	j = g
j:
	if j != u {
		goto k
	}
	n = 1
f:
	if n != 0 {
		goto b
	}
	Y = 0
	Z = m.G0
	A = 16
	e = Z - A
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2624
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = Fn4107(m, aa, ab, 16881121, e)
	a = m.M
	m.G0 = e + A
	d = 0
a:
	m.G0 = b + 16
	return d
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad != 20226624 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if B != -1 {
		U = B
		goto g
	}
l:
	C = Fn2164(m, l1)
	a = m.M
	if C != -1 {
		U = C
		goto g
	}
	f = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	D = ae + 88
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if af == E {
		goto m
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	F = ah + 88
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	if h == ag {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	d = f
	goto a
d:
	n = l
	goto f
i:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x < 1 {
		l = w
		goto d
	}
	k = i + 16
	y = x
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == u {
		goto o
	}
	z = y + -1
	if z == 0 {
		l = w
		goto d
	}
	k = k + 4
	y = z
	goto n
p:
	l = 0
	goto d
k:
	v = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if v != 0 {
		j = v
		goto j
	}
	goto p
o:
	n = 1
	goto f
g:
	al = Fn1780(m, l0, l1, U, b+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = am
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 20194384 {
		goto q
	}
	Q = 17038132
	R = E
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ak = Fn4102(m, R, Q, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		d = f
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		d = f
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = f
	goto a
q:
	I = 20194384
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto s
	}
	q = o
t:
	if q != I {
		goto u
	}
	t = 1
h:
	if t != 0 {
		goto v
	}
	P = 17038173
w:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P
	R = aj
	goto r
e:
	t = s
	goto h
s:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if L < 1 {
		s = K
		goto e
	}
	r = p + 16
	N = L
x:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if ai == I {
		goto y
	}
	O = N + -1
	if O == 0 {
		s = K
		goto e
	}
	r = r + 4
	N = O
	goto x
z:
	s = 0
	goto e
u:
	J = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if J != 0 {
		q = J
		goto t
	}
	goto z
y:
	t = 1
	goto h
v:
	P = 17038132
	goto w
}
func Fn1891(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, ar, as, A, at, B, i, C, D, o, au, av, p, E, F, aw int32
	var j, q, ax, ay, az, G, H, I, J, aA, r, aB, aC, K, L, aD int32
	var aE, aF, e, N, aG, aH, O, P, s, t, Q, f, aI, g, R, aJ int32
	var S, T, u, k, c, h, aK, U, V, W, X, Y, v, aL, Z, aa int32
	var aM, ab, ac, ad, ae, w, aN, af, ag, x, aO, ah, ai, aj, ak, y int32
	var aP, al, am, l, aQ, an, ao, aR, ap, aS, z, aT, n, aq int32
	var d int64
	_, _ = as, aC
	b = Fn2361(m, 420)
	a = m.M
	if b != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = Fn1131(m, ar)
	a = m.M
	A = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2143(m, i)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if p == 0 {
		goto a
	}
	E = 20282740
	F = 17040509
	aw = m.G0
	j = aw - 16
	m.G0 = j
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 20194384 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ax&536870912 != 0 {
		goto c
	}
	ay = Fn2626(m, q, 20194384)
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
	if aI != 20226624 {
		n = t
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if g == -1 {
		n = t
		goto f
	}
	R = Fn1777(m, b, f, g)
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
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	if az != 20226624 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	if G != -1 {
		J = G
		goto i
	}
q:
	H = Fn2164(m, E)
	a = m.M
	if H != -1 {
		J = H
		goto i
	}
	I = 0
	Fn4118(m, F, I)
	a = m.M
	e = I
	goto e
i:
	aA = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = Fn4109(m, r)
	a = m.M
	aC = Fn1780(m, p, E, J, j+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if K == aA {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if L == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = Fn4117(m, L, aD)
	a = m.M
	if aE != 0 {
		goto d
	}
	Fn4118(m, F, 0)
	a = m.M
d:
	Fn4099(m, r, aB)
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
func Fn1900(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, Z, e, q, c, aa, ab, u, v, ac, f, g, ad, ae, w, x int32
	var r, y, z, af, ag, A, B, d, C, ah, s, ai, D, h, aj, i int32
	var E, j, F, G, k, H, I, J, l, K, n, L, N, o, O, P int32
	var Q, ak, al, p, R, am, b, an, S, T, U, V, t, W, ao, X int32
	var ap int32
	Y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Y + Z
	q = e << 2
	c = Fn2361(m, q+(e+3)&-4+4)
	a = m.M
	if c == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[7]))
		ab = Fn1131(m, aa)
		a = m.M
		return ab
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
j:
	if e == 0 {
		goto h
	}
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, c+4, int32(0), q)
h:
	ac = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if g == ac {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = ae + -1
	Fn2196(m, g)
	a = m.M
	b = g
l:
	an = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	W = b + -4
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ao&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = an
	X = S + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	return b
k:
	w = 20191392
	x = 0
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	if r&4 == x {
		B = y
		goto m
	}
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	af = *(*int32)(unsafe.Add(a, uint32(z+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = af + ag
	B = y + A<<2 + (A+3)&-4 + 4
m:
	d = Fn4220(m, B, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != x))<<3)
	a = m.M
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = w
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = C + 1
n:
	Fn2196(m, d)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ah&4 == 0 {
		goto i
	}
	Fn1892(m, d, w)
	a = m.M
i:
	if d != 0 {
		b = d
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + -1
	if s != 1 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	D = int32(1) << (uint(ai) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if aj == 0 {
		goto o
	}
	if h < 1 {
		goto b
	}
	i = int32(int64(D)+int64(l0)) + 24
	E = h
p:
	j = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if j == 0 {
		goto c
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
	Fn2143(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto d
	}
	Fn2143(m, k)
	a = m.M
d:
	J = E + -1
	if J != 0 {
		i = i + 8
		E = J
		goto p
	}
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if ak != 3 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if al != 1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if 79 < uint32(R) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))) = l0
q:
	Fn2364(m, c)
	a = m.M
	return 0
a:
	goto q
o:
	if h < 1 {
		goto b
	}
	l = int32(int64(D)+int64(l0)) + 28
	K = h
r:
	n = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto f
	}
	Fn2143(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto g
	}
	Fn2143(m, o)
	a = m.M
g:
	Q = K + -1
	if Q != 0 {
		l = l + 12
		K = Q
		goto r
	}
	goto b
e:
	Fn2364(m, l0)
	a = m.M
	goto a
}
func Fn1975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, e, s, j, f, g, t, u, S, v, w, T, h, U, k int32
	var l, V, W, x, c, y, p, z, A, B, n, X, Y, q, C, D int32
	var E, F, G, H, r, I, Z, J, aa, i, K, L, d, N, O, P int32
	var Q, o int32
	R = m.G0
	b = R - 32
	m.G0 = b
	e = Fn2702(m, l0, 0)
	a = m.M
	if e != 0 {
		goto g
	}
	o = 0
b:
	m.G0 = b + 32
	return o
g:
	s = 20310604
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = 0
	f = Fn872(m, 20293768, b+28, -2147483647, j)
	a = m.M
	if f == j {
		d = j
		goto a
	}
	g = Fn570(m, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	if g == 0 {
		d = j
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b+v))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20199788
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	w = 5
	T = m.G0
	h = T - v
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	if l == U {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = W + -1
	Fn2196(m, l)
	a = m.M
	c = l
i:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	y = w
	p = c + 16
	z = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A + 4
	B = 1
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if z&B != 0 {
		q = B
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	q = int32(uint32(Y&64) >> 6)
k:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	D = y + -1
	if D != 0 {
		y = D
		p = p + 4
		z = q
		goto j
	}
	if q == 0 {
		i = c
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = c + -4
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | Z&3
	J = E + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	i = c
d:
	m.G0 = h + 16
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		d = i
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		d = i
		goto a
	}
	Fn2143(m, g)
	a = m.M
	d = i
a:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < P {
		o = d
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = Q
	if Q != 0 {
		o = d
		goto b
	}
	Fn2143(m, s)
	a = m.M
	o = d
	goto b
f:
	i = 0
	goto d
h:
	x = Fn4221(m, 20217248, w)
	a = m.M
	if x != 0 {
		c = x
		goto i
	}
	goto f
	goto f
}
func Fn2045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, bb, e, bc, Q, q, y, R, S, bd, T, U, be, bf, V, bg int32
	var W, z, A, X, Y, bh, bi, Z, bj, aa, ab, r, ac, j, ad, s int32
	var t, bk, bl, ae, b, af, ag, ah, bm, ai, aj, ak, al, am, B, an int32
	var bn, ao, bo, d, bp, C, k, h, c, ap, aq, u, D, ar, as, bq int32
	var v, br, bs, f, bt, at, au, av, aw, ax, w, E, ay, az, bu, aA int32
	var aB, bv, bw, aC, bx, aD, aE, F, G, aF, aG, by, bz, aH, bA, aI int32
	var aJ, aK, H, l, bB, bC, aL, bD, i, aM, n, I, aN, bE, bF, g int32
	var bG, aO, aP, aQ, aR, aS, x, J, aT, aU, bH, aV, aW, bI, bJ, aX int32
	var bK, aY, aZ, K, L, a0, a1, bL, bM, a2, bN, a3, a4, a5, N, o int32
	var bO, bP, a6, bQ, a7, a8, a9, O, P, ba int32
	if l2 != 1 {
		goto r
	}
	p = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = Fn1557(m, bb)
	a = m.M
	if e == p {
		r = p
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bc < 1 {
		goto d
	}
	if l5 == 0 {
		goto s
	}
	Q = 0
	q = l1
	y = Q
	R = Q
t:
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if S < 0 {
		T = q
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	T = bd + S
u:
	U = Fn2008(m, l0, T, l6)
	a = m.M
	if U == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(be+y))) = U
	bf = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = R + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if V < bg {
		q = q + bf
		y = y + 4
		R = V
		goto t
	}
d:
	r = e
a:
	ac = r
v:
	return ac
r:
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if -1 < j {
		goto w
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	d = 0
f:
	if d != 0 {
		goto x
	}
	return 0
e:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		r = p
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		r = p
		goto a
	}
	Fn2143(m, e)
	a = m.M
	ac = 0
	goto v
s:
	W = 0
	z = l1
	A = W
	X = W
y:
	Y = Fn2008(m, l0, z, l6)
	a = m.M
	if Y == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bh+A))) = Y
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = X + 1
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z < bj {
		z = z + bi
		A = A + 4
		X = Z
		goto y
	}
	goto d
x:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp < 1 {
		goto g
	}
	C = 4
	k = l5 + C
	h = l4 + C
	c = l3 + C
	ap = l2 + -1
	if l5 == 0 {
		goto z
	}
	aq = 0
	u = l1
	D = aq
	ar = aq
A:
	as = *(*int32)(unsafe.Add(a, uint32(l5)))
	if as < 0 {
		v = u
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	v = bq + as
B:
	if ap != 1 {
		goto C
	}
	br = Fn2044(m, l0, v, c, h, k, l6)
	a = m.M
	l = br
b:
	if l == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(bB+D))) = l
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	aL = ar + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aL < bD {
		u = u + bC
		D = D + 4
		ar = aL
		goto A
	}
g:
	O = d
i:
	return O
w:
	ad = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	if t == ad {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44]))) = bl + -1
	Fn2196(m, t)
	a = m.M
	b = t
E:
	if j != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
G:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	B = b + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = b + -4
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | bn&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	ao = aj + 3824
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bo + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	d = b
	goto f
j:
	d = ai
	goto f
D:
	ae = Fn4219(m, 20188816)
	a = m.M
	if ae == 0 {
		ai = ad
		goto j
	}
	b = ae
	goto E
F:
	af = Fn2362(m, j, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = af
	if af != 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto k
	}
	Fn2143(m, b)
	a = m.M
k:
	bm = Fn4136(m)
	a = m.M
	ai = bm
	goto j
h:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		O = a7
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		O = a7
		goto i
	}
	Fn2143(m, d)
	a = m.M
	return 0
z:
	if l5 != 0 {
		goto H
	}
	i = 0
I:
	aM = 0
	n = l1
	I = aM
	aN = aM
J:
	if ap != 1 {
		goto K
	}
	bE = Fn2044(m, l0, n, c, h, i, l6)
	a = m.M
	o = bE
c:
	if o == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(bO+I))) = o
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	a6 = aN + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 < bQ {
		n = n + bP
		I = I + 4
		aN = a6
		goto J
	}
	goto g
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	f = Fn1557(m, bs)
	a = m.M
	if f == 0 {
		l = 0
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt < 1 {
		goto l
	}
	P = 8
	at = l5 + P
	au = l4 + P
	av = l3 + P
	aw = l2 + -2
	if k == 0 {
		goto L
	}
	ax = 0
	w = v
	E = ax
	ay = ax
M:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if az < 0 {
		aA = w
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = bu + az
N:
	aB = Fn2045(m, l0, aA, aw, av, au, at, l6)
	a = m.M
	if aB == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(bv+E))) = aB
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = ay + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC < bx {
		w = w + bw
		E = E + 4
		ay = aC
		goto M
	}
l:
	H = f
n:
	l = H
	goto b
m:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		H = aI
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		H = aI
		goto n
	}
	Fn2143(m, f)
	a = m.M
	l = 0
	goto b
L:
	if k != 0 {
		goto O
	}
	aD = 0
P:
	aE = 0
	F = v
	G = aE
	aF = aE
Q:
	aG = Fn2045(m, l0, F, aw, av, au, aD, l6)
	a = m.M
	if aG == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(by+G))) = aG
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = aF + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH < bA {
		F = F + bz
		G = G + 4
		aF = aH
		goto Q
	}
	goto l
O:
	aD = at
	goto P
H:
	i = k
	goto I
K:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	g = Fn1557(m, bF)
	a = m.M
	if g == 0 {
		o = 0
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG < 1 {
		goto o
	}
	aO = i + 4
	ba = 8
	aP = l4 + ba
	aQ = l3 + ba
	aR = l2 + -2
	if i == 0 {
		goto R
	}
	aS = 0
	x = n
	J = aS
	aT = aS
S:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU < 0 {
		aV = x
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = bH + aU
T:
	aW = Fn2045(m, l0, aV, aR, aQ, aP, aO, l6)
	a = m.M
	if aW == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(bI+J))) = aW
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = aT + 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX < bK {
		x = x + bJ
		J = J + 4
		aT = aX
		goto S
	}
o:
	N = g
q:
	o = N
	goto c
p:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		N = a3
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		N = a3
		goto q
	}
	Fn2143(m, g)
	a = m.M
	o = 0
	goto c
R:
	if i != 0 {
		goto U
	}
	aY = 0
V:
	aZ = 0
	K = n
	L = aZ
	a0 = aZ
W:
	a1 = Fn2045(m, l0, K, aR, aQ, aP, aY, l6)
	a = m.M
	if a1 == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(bL+L))) = a1
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = a0 + 1
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2 < bN {
		K = K + bM
		L = L + 4
		a0 = a2
		goto W
	}
	goto o
U:
	aY = aO
	goto V
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, d, L, f, u, N, O, P, Q, R, g, e, S, b, h, v int32
	var i, j, w, x, y, k, z, T, A, l, n, B, U, V, C, D int32
	var E, o, F, p, W, X, Y, Z, q, G, H, r, s, aa, ab, ac int32
	var ad, t, I, J, c int32
	_, _ = R, V
	K = m.G0
	d = K - 16
	m.G0 = d
	if l1 == 0 {
		goto l
	}
	L = m.G0
	f = L - 16
	m.G0 = f
	u = 1
	if l1 == 0 {
		g = u
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 20217248 {
		goto m
	}
	Fn4146(m, 16962332, 2967)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	if g == 0 {
		goto e
	}
l:
	e = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = Fn848(m, S)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 20199576 {
		goto f
	}
	v = 20199576
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto n
	}
	j = h
o:
	if j != v {
		goto p
	}
	n = 1
g:
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 20199576
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = Fn4102(m, U, 16801746, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		goto c
	}
	c = B
a:
	m.G0 = d + 16
	return c
e:
	c = 0
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if O == 0 {
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16967888
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn4102(m, Q, 16806393, f)
	a = m.M
	g = P
	goto b
c:
	Fn2143(m, b)
	a = m.M
	goto e
f:
	E = 8
	o = *(*int32)(unsafe.Add(a, uint32(b+E)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if o == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if F == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if W&536870912 != 0 {
		goto r
	}
q:
	if p == 20194384 {
		goto s
	}
	X = Fn2626(m, p, 20194384)
	a = m.M
	if X == 0 {
		goto h
	}
s:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, Y, 16792923)
	a = m.M
	q = -1
i:
	if -1 < q {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = e
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H == 0 {
		goto c
	}
	c = e
	goto a
d:
	n = l
	goto g
n:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto d
	}
	k = i + 16
	z = y
u:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T == v {
		goto v
	}
	A = z + -1
	if A == 0 {
		l = x
		goto d
	}
	k = k + 4
	z = A
	goto u
w:
	l = 0
	goto d
p:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto o
	}
	goto w
v:
	n = 1
	goto g
t:
	if l2 != 0 {
		goto x
	}
	c = b
	goto a
r:
	Z = Fn1824(m, o, F, 1, 0)
	a = m.M
	q = Z
	goto i
h:
	Fn4146(m, 16961811, 4369)
	a = m.M
	q = -1
	goto i
x:
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if r == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if l2 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if aa&536870912 != 0 {
		goto z
	}
y:
	if s == 20194384 {
		goto A
	}
	ab = Fn2626(m, s, 20194384)
	a = m.M
	if ab == 0 {
		goto j
	}
A:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ac, 16792923)
	a = m.M
	t = -1
k:
	if !(t <= -1) {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = e
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		c = e
		goto a
	}
	goto c
z:
	ad = Fn1824(m, r, l2, 1, 0)
	a = m.M
	t = ad
	goto k
j:
	Fn4146(m, 16961811, 4369)
	a = m.M
	t = -1
	goto k
}
func Fn2152(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, c, h, n, s, S, T, U, V, W, X, o, t, u, Y int32
	var Z, v, aa, w, x, p, y, ab, ac, g, z, ad, ae, A, af, e int32
	var B, C, ag, b, ah, k, ai, aj, ak, al, am, D, an, E, ao, ap int32
	var F, aq, ar, as, q, f, at, au, i, av, G, H, aw, r, I, l int32
	var J, K, j, L, N, O, P, d int32
	_, _ = am, aq
	Q = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	n = h + 12
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s&16 == Q {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S & -17
	Fn4218(m, h)
	a = m.M
h:
	if s&8 == 0 {
		goto e
	}
	T = Fn4281(m, h)
	a = m.M
	if 0 <= T {
		goto e
	}
	o = -1
f:
	if o == 0 {
		goto i
	}
	d = 0
a:
	m.G0 = c + 32
	return d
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
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, Z, 16901505)
	a = m.M
	w = Y
l:
	d = w
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(h+8)))
	V = Fn4828(m)
	a = m.M
	if V == 0 {
		goto g
	}
	W = Fn4808(m)
	a = m.M
	if U != W {
		goto g
	}
	X = Fn6923(m, h)
	a = m.M
	if !(0 <= X) {
		o = -1
		goto f
	}
g:
	o = 0
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if p != 0 {
		goto m
	}
	y = 12
	ab = *(*int32)(unsafe.Add(a, uint32(x+y)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = m.G0
	g = ac - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	z = g + y
	Fn2993(m, z)
	a = m.M
	ad = Fn3064(m, z, 16998857, c)
	a = m.M
	if -1 < ad {
		goto n
	}
	Fn2997(m, g+12)
	a = m.M
	A = 0
o:
	m.G0 = g + 48
	d = A
	goto a
k:
	v = 0
	aa = Fn3049(m, t, u, 1, v, v)
	a = m.M
	w = aa
	goto l
m:
	af = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(B) <= uint32(c) {
		q = p
		goto b
	}
	if uint32(c) < uint32(B+-16384) {
		q = p
		goto b
	}
	C = 16799908
	ag = m.G0
	b = ag - 112
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(ah) {
		goto p
	}
	k = e + 44
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai != 0 {
		E = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	ak = base.I32_div_s(aj-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[45]))
	am = Fn4107(m, e, al, 16858369, b+16)
	a = m.M
	D = -1
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + D
	E = D
q:
	m.G0 = b + 112
	if E == 0 {
		goto r
	}
	d = 0
	goto a
n:
	ae = Fn3010(m, g+12)
	a = m.M
	A = ae
	goto o
b:
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if f == 0 {
		d = af
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto s
	}
	d = f
	goto a
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	q = as
	goto b
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	ap = base.I32_div_s(ao-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	F = b + 32
	aq = Fn12656(m, F, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	i = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	G = 16
	H = c + G
	aw = m.G0
	r = aw - G
	m.G0 = r
	I = e + 88
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	if l == i {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto c
	}
	Fn2143(m, l)
	a = m.M
c:
	j = Fn3063(m, 16975400, H)
	a = m.M
	if j == 0 {
		goto d
	}
	Fn4106(m, e, av, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	m.G0 = r + 16
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		d = i
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		d = i
		goto a
	}
	Fn2143(m, f)
	a = m.M
	d = i
	goto a
}
func Fn2223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, h, A, c, e, p, d, i, q, r, f, j, k, s, b, g int32
	var l, B, t, C, D, E, n, u, v, o, w, F, x, y, G, H int32
	if l1 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if uint32(z) < 4 {
		goto a
	}
d:
	h = l0 + 40
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	c = A
e:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == c {
		goto f
	}
	p = e
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if e != c {
		c = e
		goto e
	}
	d = c & -4
	if d == 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0+10))))
	q = 1
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto h
	}
	b = q
	g = d
b:
	if uint32(b) <= uint32(i) {
		goto i
	}
	Fn2214(m, 21, 17059599, 0)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n == 0 {
		goto c
	}
	u = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		x = n
		goto j
	}
	if l1 == 0 {
		goto c
	}
	o = n
k:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w != 0 {
		o = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = F
j:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	y = l0 + 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	H = G & 254
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(H)
c:
	return
f:
	p = c & 3
	goto g
h:
	if i == 0 {
		b = q
		g = d
		goto b
	}
	f = r
	j = 1
l:
	k = j + 1
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		b = k
		g = f
		goto b
	}
	if uint32(j) < uint32(i) {
		f = s
		j = k
		goto l
	}
	b = k
	g = f
	goto b
i:
	l = l0 + 24
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if !(uint32(b) <= uint32(B)) {
		Fn2214(m, 21, 17054916, 0)
		a = m.M
		goto a
	}
	t = l0 + 20
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	E = D - b
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(E)
	goto a
}
func Fn2584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, A, B, k, C, D, l, b, c, E, g, n, d, e, o int32
	var p, F, G, q, r, h, s, t, u, v, w, x, y, z, H, I int32
	var J, f int32
	_ = E
	i = 20200580
	j = 4
	A = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&j == 0 {
		f = i
		goto a
	}
	k = 4
	C = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&k == 0 {
		f = i
		goto a
	}
	l = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	E = base.B2i32(b < c)
	if b < c {
		goto c
	}
	g = c
d:
	if g < 1 {
		goto b
	}
	n = 16
	d = l0 + n
	e = l1 + n
	o = g
e:
	p = 2
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = Fn2161(m, F, G, p)
	a = m.M
	if q != 0 {
		goto f
	}
	r = p
g:
	if q < 0 {
		goto h
	}
	h = r
i:
	if h == 0 {
		goto j
	}
	if h != 2 {
		goto k
	}
	switch l2 + -2 {
	case 0:
		f = 20151784
		goto a
	case 1:
		goto l
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn2158(m, H, I, l2)
	a = m.M
	return J
a:
	return f
k:
	f = 0
	goto a
l:
	return 20151768
b:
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
	if b < c {
		goto r
	}
	w = 20151784
s:
	return w
c:
	g = b
	goto d
j:
	s = 4
	t = o + -1
	if t != 0 {
		d = d + s
		e = e + s
		o = t
		goto e
	}
	goto b
f:
	r = 0
	goto g
h:
	h = 1
	goto i
q:
	if b < c {
		goto t
	}
	z = 20151768
u:
	return z
m:
	if c < b {
		goto v
	}
	y = 20151768
w:
	return y
p:
	if c < b {
		goto x
	}
	x = 20151784
y:
	return x
o:
	if b == c {
		goto z
	}
	v = 20151768
A:
	return v
n:
	if b == c {
		goto B
	}
	u = 20151784
C:
	return u
B:
	u = 20151768
	goto C
z:
	v = 20151784
	goto A
r:
	w = 20151768
	goto s
x:
	x = 20151768
	goto y
v:
	y = 20151784
	goto w
t:
	z = 20151784
	goto u
}
func Fn2648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, X, f, Y, u, Z, aa, v, w, ab, x, ac, y, z, h, A int32
	var c, ad, ae, i, b, d, B, j, C, af, ag, ah, D, k, E, F int32
	var ai, G, H, I, g, aj, ak, al, J, l, K, L, am, N, O, P int32
	var Q, n, R, o, p, S, T, U, V, q, r, e, W, s int32
	t = 0
	X = m.G0
	f = X - 16
	m.G0 = f
	Y = Fn2666(m, l0, 1, t)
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
	u = 20219280
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[46]))
	if aa == Z {
		goto d
	}
	v = u
k:
	Fn2695(m, l0, v, f+12, 0)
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
	b = Fn1666(m, l0)
	a = m.M
	if b == 0 {
		e = i
		goto a
	}
	d = Fn3362(m, l0, 0)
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
	Fn2143(m, r)
	a = m.M
	e = q
	goto a
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if af&2 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = *(*int32)(unsafe.Add(a, uint32(c+180)))
	D = ah + -1
	k = ag + D*28
	E = k + 91548
	if 10 < uint32(D) {
		goto o
	}
	F = k + 97240
p:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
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
	g = Fn1775(m)
	a = m.M
	if g == 0 {
		goto t
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aj&2 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	al = *(*int32)(unsafe.Add(a, uint32(c+180)))
	J = al + -1
	l = ak + J*28
	K = l + 91548
	if 10 < uint32(J) {
		goto v
	}
	L = l + 97240
w:
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	if am == c {
		goto x
	}
	N = L
y:
	*(*int32)(unsafe.Add(a, uint32(N+20))) = g
	o = g
g:
	p = Fn1806(m, o, b, d)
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
	Fn2143(m, d)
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
	Fn2143(m, b)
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
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, u, v, i, R, j, w, S, T, U, V, f, W, h, x int32
	var y, d, e, X, Y, z, Z, aa, ab, ac, ad, ae, A, B, k, C int32
	var D, E, l, n, af, ag, F, G, g, c, ah, o, p, q, H, I int32
	var J, ai, K, r, s, L, N, O, aj, ak, al, P, am, an, ao, ap int32
	var t int32
	_ = ap
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	u = 2
	v = 16
	i = b + v
	R = m.G0
	j = R - v
	m.G0 = j
	w = 4
	S = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&w != 0 {
		goto e
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, V, 16925457)
	a = m.M
	g = U
a:
	m.G0 = j + 16
	if g != 0 {
		goto f
	}
	t = 0
c:
	m.G0 = b + 32
	return t
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if -1 < ah {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p+-1 < 0 {
		r = c
		goto d
	}
	q = p<<2 + o + 12
	H = p
g:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I+76)))
	if J == 1180 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if J == ai {
		r = I
		goto d
	}
h:
	K = H + -1
	if 0 < K {
		q = q + -4
		H = K
		goto g
	}
	if c == 0 {
		goto b
	}
	r = c
d:
	s = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(s+76)))
	if L == l2 {
		goto b
	}
	if L != 1180 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if N != 0 {
		s = N
		goto i
	}
b:
	O = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, aj, ak)
	a = m.M
	if al < O {
		goto k
	}
	P = 20199788
l:
	t = P
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = Fn4244(m, 16966345, f, u, u)
	a = m.M
	if W == 0 {
		g = 0
		goto a
	}
	h = 1
	if f < h {
		g = h
		goto a
	}
	x = f & 3
	if uint32(f) < 4 {
		C = 0
		D = i
		goto m
	}
	y = 0
	d = l1 + 28
	e = i
n:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	z = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	A = 16
	B = e + A
	k = y + z
	if f&2147483644 != k {
		y = k
		d = d + A
		e = B
		goto n
	}
	if x == 0 {
		g = h
		goto a
	}
	C = k
	D = B
m:
	E = x
	l = C<<2 + l1 + 16
	n = D
o:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	F = 4
	G = E + -1
	if G != 0 {
		E = G
		l = l + F
		n = n + F
		goto o
	}
	g = h
	goto a
j:
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16966345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn4102(m, ao, 16799407, b)
	a = m.M
	t = an
	goto c
k:
	P = O
	goto l
}
func Fn3075(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, i, n, s, L, d, t, u, v, w, x, e, y, o, z, A int32
	var B, p, h, j, k, l, f, N, O, P, b, Q, C, D, R, S int32
	var q, T, U, V, W, c, E, F, X, G, r, H, Y, I, J, Z int32
	var aa, ab, ac, g int32
	_ = ac
	K = m.G0
	i = K - 16
	m.G0 = i
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n != 20226624 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		g = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	g = l0
b:
	m.G0 = i + 16
	return g
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if L&16 == 0 {
		goto e
	}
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
	c = 20276568
a:
	if c != 0 {
		goto l
	}
	g = 0
	goto b
e:
	Z = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4102(m, ab, 16783295, i)
	a = m.M
	g = aa
	goto b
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&32 == 0 {
		goto q
	}
	if r&64 != 0 {
		goto r
	}
	H = 28
s:
	I = l0 + H
t:
	J = int32(uint32(r)>>2) & 7 * d
	if J != 0 {
		goto u
	}
	g = c
	goto b
k:
	if 128 <= uint32(e) {
		goto v
	}
	y = 1
	h = 20
	j = y
	k = 0
	l = 64
	f = y
c:
	if -1 < d {
		goto w
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, O, 16786371)
	a = m.M
	c = N
	goto a
x:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, W, 16786321)
	a = m.M
	c = V
	goto a
v:
	o = 28
	if !(256 <= uint32(e)) {
		z = 1
		A = 0
		h = o
		j = z
		k = A
		l = A
		f = z
		goto c
	}
	if !(65536 <= uint32(e)) {
		B = 0
		h = o
		j = B
		k = 1
		l = B
		f = 2
		goto c
	}
	if 1114112 <= uint32(e) {
		goto x
	}
	p = 0
	h = o
	j = p
	k = p
	l = p
	f = 4
	goto c
w:
	if !(uint32(d) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(f))%32)))) {
		P = Fn4136(m)
		a = m.M
		c = P
		goto a
	}
	b = Fn2371(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		Q = Fn4136(m)
		a = m.M
		c = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20226624
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = C + 1
y:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	D = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R&-256 | f<<2 | l | 32
	if !(127 < uint32(e)) {
		S = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+d))) = uint8(S)
		c = b
		goto a
	}
	q = b + 28
	if j != 0 {
		T = 0
		*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(T)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if k != 0 {
		U = 0
		*(*uint16)(unsafe.Add(a, uint32(q+d<<1))) = uint16(U)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	c = b
	goto a
m:
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	G = X
	goto p
n:
	F = 20
	goto o
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = Y
	goto t
r:
	H = 20
	goto s
u:
	base.MemoryCopy(m, G, I, J)
	g = c
	goto b
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, f, b, h, p, q, i, x, y, d, z, j, r, s, c, k int32
	var l, t, u, A, B, e, n, v, w, o, C int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g != 0 {
		goto f
	}
	o = l1
c:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(C)
	return 1
f:
	f = l1 + l2 + -1
	if l3 == 0 {
		goto g
	}
	b = l1
	h = l0 + 1
	p = 0
	q = g
h:
	i = q & 255
	if i == 46 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[3])))
	if x&7 != 0 {
		goto d
	}
	j = b
	r = 1
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != 0 {
		b = j
		h = h + 1
		p = r
		q = s
		goto h
	}
	o = j
	goto c
g:
	c = l1
	k = l0 + 1
	l = g
	t = 0
j:
	u = l & 255
	if u == 46 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[3])))
	if A&7 != 0 {
		goto e
	}
	n = c
	v = 1
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 0 {
		c = n
		k = k + 1
		l = w
		t = v
		goto j
	}
	o = n
	goto c
d:
	if p == 0 {
		d = b
		goto a
	}
	if b == l1 {
		d = b
		goto a
	}
	if b != f {
		goto l
	}
	return 0
a:
	if d != f {
		goto m
	}
	return 0
l:
	y = 95
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	d = b + 1
	goto a
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	j = d + 1
	r = 0
	goto i
e:
	if t == 0 {
		e = c
		goto b
	}
	if c == l1 {
		e = c
		goto b
	}
	if c != f {
		goto n
	}
	return 0
b:
	if e != f {
		goto o
	}
	return 0
n:
	B = 95
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	e = c + 1
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	n = e + 1
	v = 0
	goto k
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, f, w, h, x, y, z, A, k, B, p, i, C, D, l int32
	var E, e, q, F, G, r, s, H, I, J, K, n, g, L, N, O int32
	var d, P, t, u, o, j, Q, c int32
	_ = K
	v = m.G0
	b = v - 48
	m.G0 = b
	f = Fn3073(m, l0, b+44)
	a = m.M
	if f != 0 {
		goto d
	}
	c = 0
a:
	m.G0 = b + 48
	return c
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if x != 0 {
		h = h + 4
		goto e
	}
	if w != (h+0)>>2 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, z, 16868217)
		a = m.M
		Fn2364(m, f)
		a = m.M
		c = y
		goto a
	}
	A = Fn5225(m, f, b+40, b+36, b+32, 1, l2, l1)
	a = m.M
	Fn2364(m, f)
	a = m.M
	switch A + 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = Fn1131(m, J)
	a = m.M
	c = 0
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = Fn12684(m, n)
	a = m.M
	if uint32(g) < 2147483631 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, N, 16901611)
	a = m.M
	j = L
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2360(m, Q)
	a = m.M
	c = j
	goto a
f:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, I, 16869622)
	a = m.M
	c = H
	goto a
g:
	k = 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b+k))) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = 16929783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 1
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	D = m.G0
	l = D - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn867(m, E, C, 16836840, b)
	a = m.M
	m.G0 = l + k
	if e == 0 {
		c = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if F&64 == 0 {
		goto j
	}
	Fn4110(m, q, e)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		c = i
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		c = i
		goto a
	}
	Fn2143(m, e)
	a = m.M
	c = i
	goto a
j:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, G, 16937092)
	a = m.M
	goto k
i:
	switch g {
	case 0:
		o = 20269984
		goto c
	case 1:
		goto l
	default:
	}
	d = Fn2371(m, g+17)
	a = m.M
	if d != 0 {
		goto m
	}
	P = Fn4136(m)
	a = m.M
	j = P
	goto b
c:
	j = o
	goto b
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	j = O*24 + 20270004
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = t + 1
n:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	u = g + 1
	if u == 0 {
		o = d
		goto c
	}
	base.MemoryCopy(m, d+16, n, u)
	o = d
	goto c
}
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, o, r, H, i, I, J, K, d, j, s, t, u, p, v, w int32
	var x, q, g, k, l, n, e, L, b, N, y, z, O, P, Q, R int32
	var S, T, c, h, A, U, B, V, C, f, D, E, F int32
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if G <= l2 {
		E = l2
		F = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if o&32 == 0 {
		goto e
	}
	if o&64 != 0 {
		goto f
	}
	r = 28
g:
	i = l1 + r
h:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+l2<<2)))
	d = K
k:
	if 255 < uint32(d) {
		goto l
	}
	j = d
m:
	if uint32(j) < 128 {
		goto n
	}
	s = j<<5 + 20302404
o:
	f = s
b:
	if f != 0 {
		goto p
	}
	D = -1
q:
	E = D
	F = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	i = H
	goto h
f:
	r = 20
	goto g
l:
	t = 1
	if 128 <= uint32(d) {
		goto r
	}
	u = 1
	g = 20
	k = u
	l = 0
	n = 64
	e = u
c:
	if uint32(t) < uint32(int32(uint32(g^2147483647)>>(uint(base.I32_ctz(e))%32))) {
		goto s
	}
	L = Fn4136(m)
	a = m.M
	c = L
a:
	if c != 0 {
		goto t
	}
	f = 0
	goto b
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i+l2<<1))))
	d = J
	goto k
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+l2))))
	j = I
	goto m
n:
	s = j*24 + 20303428
	goto o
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
	A = 28
x:
	*(*uint16)(unsafe.Add(a, uint32(c+A))) = uint16(d)
	f = c
	goto b
y:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, T, 16786321)
	a = m.M
	c = S
	goto a
r:
	p = 28
	if !(256 <= uint32(d)) {
		v = 1
		w = 0
		g = p
		k = v
		l = w
		n = w
		e = v
		goto c
	}
	if !(65536 <= uint32(d)) {
		x = 0
		g = p
		k = x
		l = 1
		n = x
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
	b = Fn2371(m, g+e*2)
	a = m.M
	if b == 0 {
		N = Fn4136(m)
		a = m.M
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20226624
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = y + 1
z:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = t
	z = b + 16
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O&-256 | e<<2 | n | 32
	if !(127 < uint32(d)) {
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(P)
		c = b
		goto a
	}
	if k != 0 {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(Q)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if l != 0 {
		R = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(R)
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
	B = 28
C:
	C = c + B
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	f = c
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(d)
	f = c
	goto b
w:
	A = 20
	goto x
A:
	V = *(*int32)(unsafe.Add(a, uint32(c+28)))
	C = V
	goto D
B:
	B = 20
	goto C
p:
	D = l2 + 1
	goto q
}
func Fn3329(m *base.Module, l0 int32) {
	a := m.M
	var g, h, f, w, i, j, k, l, x, y, n, z, A, B, b, o int32
	var p, c, q, r, d, s, t, e, u, v, C, D int32
	g = 0
	h = -4
	f = l0 + h
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	i = w & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	n = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A & 1
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B == g {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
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
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, b, L, N, f, g, O, P, r, s, j, e, t, u, v, w int32
	var x, k, y, Q, z, R, c, h, A, B, S, T, i, C, U, V int32
	var W, D, l, E, F, n, G, X, Y, Z, aa, ab, o, ac, p, ad int32
	var q, H, I, J, d int32
	K = m.G0
	b = K - 48
	m.G0 = b
	if l4 != 0 {
		goto g
	}
	c = 20310604
b:
	if c != 0 {
		goto h
	}
	d = 0
a:
	m.G0 = b + 48
	return d
h:
	if l4 == 0 {
		goto c
	}
	h = 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(l3+h)))
	B = Fn12684(m, A)
	a = m.M
	if -1 < B {
		goto j
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, T, 16901505)
	a = m.M
	l = S
k:
	if l != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto m
	}
	d = 0
	goto a
g:
	if !(-1 < l4) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(l4) {
		goto n
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	f = N + l4<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == L {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = P + -1
	Fn2196(m, g)
	a = m.M
	j = g
o:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	e = j
p:
	t = l4 << 2
	if t == 0 {
		goto q
	}
	base.MemoryFill(m, e+16, int32(0), t)
q:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	k = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	y = e + -4
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | Q&3
	z = u + 3824
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	c = e
	goto b
e:
	c = 0
	goto b
r:
	s = Fn4136(m)
	a = m.M
	if s != 0 {
		e = s
		goto p
	}
	goto e
d:
	r = Fn4221(m, 20217248, l4)
	a = m.M
	if r != 0 {
		j = r
		goto o
	}
	goto e
n:
	if 536870907 < uint32(l4) {
		goto r
	}
	goto d
f:
	Fn2143(m, c)
	a = m.M
	d = J
	goto a
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0+584)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+572)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+576)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+624)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+568)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	o = 16
	*(*int32)(unsafe.Add(a, uint32(b+o))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	ac = m.G0
	p = ac - o
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	q = Fn867(m, ad, 20218436, 16781174, b)
	a = m.M
	m.G0 = p + o
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		d = q
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		d = q
		goto a
	}
	J = q
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c+h+16))) = l
	G = h + 4
	if l4<<2 != G {
		h = G
		goto i
	}
	goto c
j:
	i = 0
	C = Fn3049(m, A, B, 1, i, i)
	a = m.M
	if C == i {
		D = i
		goto s
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = Fn3052(m, V, C, U)
	a = m.M
	D = W
s:
	l = D
	goto k
m:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	n = 0
	if F == n {
		J = n
		goto f
	}
	d = n
	goto a
}
func Fn3653(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, w, h, i, j, f, b, x, e, k, l, n, o, p, q, r int32
	var c, s, t, u, v, d int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = *(*int32)(unsafe.Add(a, uint32(w+112)))
	i = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j == 20199788)|base.B2i32(j == 20151944) != 0 {
		goto b
	}
	f = 0
g:
	b = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b == 0 {
		d = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	e = Fn861(m, x, b)
	a = m.M
	if e != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
b:
	c = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if c != 0 {
		goto i
	}
	return 0
h:
	n = Fn2162(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	if !(n <= 0) {
		return b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	if -1 < n {
		goto g
	}
	d = f
	goto a
e:
	d = v
	goto a
i:
	s = Fn2162(m, c)
	a = m.M
	if 0 < s {
		d = c
		goto a
	}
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
	v = 0
	if v <= s {
		goto b
	}
	goto e
	goto e
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, G, H, I, J, K, k, c, L, N, f, g, O, P, p, q int32
	var l, d, r, s, t, u, v, n, w, Q, x, R, b, y, h, S int32
	var z, A, B, C, T, e, D, E, o, F, i int32
	j = l2 & 2147483647
	if l3 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if G != 0 {
		H = *(*int32)(unsafe.Add(a, _consts[7]))
		I = Fn849(m, H, l0, l1, j, l3)
		a = m.M
		return I
	}
e:
	if !(1 < uint32(j)) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, K, 17006588)
		a = m.M
		return J
	}
	k = 0
	c = j + -1
	if c != 0 {
		goto f
	}
	b = 20310604
b:
	if b == 0 {
		i = k
		goto a
	}
	y = c
	h = 16
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1+h+-12)))
	z = Fn570(m, S)
	a = m.M
	if z != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		i = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		i = k
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return i
f:
	if !(-1 < c) {
		Fn4146(m, 16962061, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(c) {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	f = N + c<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == L {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = P + -1
	Fn2196(m, g)
	a = m.M
	l = g
j:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	d = l
k:
	r = c << 2
	if r == 0 {
		goto l
	}
	base.MemoryFill(m, d+16, int32(0), r)
l:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	w = d + -4
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | Q&3
	x = s + 3824
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	b = d
	goto b
d:
	b = 0
	goto b
m:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		d = q
		goto k
	}
	goto d
c:
	p = Fn4221(m, 20217248, c)
	a = m.M
	if p != 0 {
		l = p
		goto j
	}
	goto d
i:
	if 536870907 < uint32(c) {
		goto m
	}
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	e = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if e != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D <= 1073741823 {
		goto p
	}
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b+h))) = z
	C = y + -1
	if C != 0 {
		y = C
		h = h + 4
		goto g
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
q:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = o
	i = e
	goto a
p:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		return 0
	}
	Fn2143(m, b)
	a = m.M
	return 0
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, b, l, n, o, y, p, z, A, g, i, q, B, c, r, s int32
	var j, C, D, E, h, F, G, H, k, t, I, J, K, d, e, u int32
	var v, w, L, N, O, P, f int32
	_ = N
	x = m.G0
	b = x - 48
	m.G0 = b
	l = 20280100
	n = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20191392 {
		goto f
	}
	if o != 20194384 {
		goto g
	}
f:
	y = Fn1798(m, l1, l, n)
	a = m.M
	g = y
b:
	if g < 0 {
		f = 0
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto h
	}
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	c = Fn3051(m, 16945047)
	a = m.M
	if c == q {
		goto c
	}
	Fn4106(m, l0, B, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	f = q
a:
	m.G0 = b + 48
	return f
g:
	p = Fn503(m, l1, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	if p != 0 {
		g = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	A = Fn4121(m, z)
	a = m.M
	if A == 0 {
		g = -1
		goto b
	}
	Fn4126(m)
	a = m.M
	g = 0
	goto b
h:
	if l3 != 0 {
		goto i
	}
	j = 20199788
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = *(*int32)(unsafe.Add(a, uint32(C+3872)))
	if base.B2i32(i == D) == 0 {
		goto k
	}
	E = m.G0
	h = E - 16
	m.G0 = h
	F = Fn1652(m, l6, h+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == 0 {
		k = F
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, H, 16791302)
	a = m.M
	k = -1
l:
	m.G0 = h + 16
	if k != -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if t == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if I != 0 {
		d = 0
		goto e
	}
d:
	J = Fn4397(m, l4, l2, j, l5, k)
	a = m.M
	d = J
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		f = d
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		f = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if w == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	N = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, L)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+24)))
	m.T0[P].(func(*base.Module, int32))(m, e)
	a = m.M
	f = d
	goto a
i:
	j = l3
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	K = Fn858(m, i, b+16, 5, 0)
	a = m.M
	d = K
	goto e
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, g, w, ae, h, x, y, z, A, af, B, ag, ah, j, C int32
	var D, k, s, ai, d, t, aj, ak, al, E, F, e, am, G, H, an int32
	var I, ao, J, K, ap, L, N, O, aq, i, P, Q, R, l, n, u int32
	var S, o, T, U, ar, V, as, at, p, W, X, Y, au, q, Z, av int32
	var aw, r, ax, ay, az, aA, aB, v, c, aC, aD, aa, ab, ac, aE, aF int32
	var aG, aH, aI, f int32
	_, _, _, _ = ap, av, aB, aF
	ad = m.G0
	b = ad - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if g != 0 {
		goto n
	}
	w = 0
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	h = Fn3051(m, 16945178)
	a = m.M
	if h == w {
		goto b
	}
	Fn4106(m, l0, ae, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto b
	}
	Fn2143(m, h)
	a = m.M
b:
	f = w
a:
	m.G0 = b + 16
	return f
n:
	z = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if A == 20191392 {
		goto o
	}
	if A != 20194384 {
		goto p
	}
o:
	af = Fn1798(m, g, l2, z)
	a = m.M
	j = af
c:
	if j < 0 {
		f = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		v = g
		c = C
		goto d
	}
	D = 12
	k = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	s = b + D
	ai = m.G0
	d = ai - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if t == 20194384 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aj&536870912 != 0 {
		goto e
	}
	ak = Fn2626(m, t, 20194384)
	a = m.M
	if ak != 0 {
		goto e
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
k:
	m.G0 = d + 16
	if u < 0 {
		f = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 0 {
		v = k
		c = S
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	T = b + 12
	U = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if U == 20191392 {
		goto q
	}
	if U != 20194384 {
		goto r
	}
q:
	ar = Fn1798(m, o, l2, T)
	a = m.M
	p = ar
f:
	if p < 0 {
		f = 0
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W != 0 {
		v = o
		c = W
		goto d
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[55]))
	au = m.G0
	q = au - 16
	m.G0 = q
	if l2 == X {
		goto g
	}
	Z = Fn3114(m, l2)
	a = m.M
	if Z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	av = Fn4107(m, l0, Y, 16953172, q)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[55]))
	if Y != aw {
		goto g
	}
	r = Fn4124(m)
	a = m.M
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[55]))
	az = Fn4117(m, r, ay)
	a = m.M
	if az == ax {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if aA != 0 {
		goto l
	}
	aB = Fn2170(m, r, 20296084, l2)
	a = m.M
l:
	Fn4104(m, r)
	a = m.M
g:
	m.G0 = q + 16
	f = X
	goto a
p:
	B = Fn503(m, g, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	if B != 0 {
		j = 1
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = Fn4121(m, ag)
	a = m.M
	if ah == 0 {
		j = -1
		goto c
	}
	Fn4126(m)
	a = m.M
	j = 0
	goto c
d:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aC != 20188288 {
		goto h
	}
	aD = Fn1549(m, l0, c, l2, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	if ac == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, _consts[54]))
	aF = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, aE)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	m.T0[aH].(func(*base.Module, int32))(m, c)
	a = m.M
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aI
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if al != 20226624 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if E != -1 {
		O = E
		goto m
	}
t:
	F = Fn2164(m, l2)
	a = m.M
	if F != -1 {
		O = F
		goto m
	}
	e = Fn4124(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if am == G {
		goto u
	}
	Fn4104(m, e)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto k
m:
	aq = Fn1780(m, k, l2, O, d+12)
	a = m.M
	if aq != -3 {
		goto v
	}
	l = 0
	n = -1
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	u = n
	goto k
u:
	H = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if H != 20194384 {
		goto w
	}
	J = 17038132
	K = G
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ap = Fn4102(m, K, J, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto i
	}
	Fn2143(m, e)
	a = m.M
	goto i
w:
	an = Fn2626(m, H, 20194384)
	a = m.M
	if an != 0 {
		goto y
	}
	I = 17038173
z:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I
	K = ao
	goto x
y:
	I = 17038132
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		P = 0
		l = P
		n = P
		goto j
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		l = i
		n = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	l = i
	n = Q
	goto j
r:
	V = Fn503(m, o, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	if V != 0 {
		p = 1
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[31]))
	at = Fn4121(m, as)
	a = m.M
	if at == 0 {
		p = -1
		goto f
	}
	Fn4126(m)
	a = m.M
	p = 0
	goto f
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, c, b, s, t, h, i, j, k, f, l, n, o, p, g int32
	var q, u, v, d int32
	_, _ = u, v
	e = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	b = Fn3791(m, l0)
	a = m.M
	if b == e {
		d = e
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b+4)))
		if s != 20217248 {
			t = Fn2157(m, b, 20284228, c+28)
			a = m.M
			if -1 < t {
				j = *(*int32)(unsafe.Add(a, uint32(c)+28))
				if j != 0 {
					k = Fn2162(m, j)
					a = m.M
					f = *(*int32)(unsafe.Add(a, uint32(c)+28))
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
					if k <= 0 {
						o = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < o {
						} else {
							p = o + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = p
							if p != 0 {
							} else {
								Fn2143(m, b)
								a = m.M
							}
						}
						if k != 0 {
							d = 0
						} else {
							g = 0
							q = *(*int32)(unsafe.Add(a, _consts[56]))
							if l1 == g {
								*(*int32)(unsafe.Add(a, uint32(c))) = l0
								v = Fn4102(m, q, 16905900, c)
								a = m.M
								d = g
							} else {
								*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
								*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
								u = Fn4102(m, q, 16848218, c+16)
								a = m.M
								d = g
							}
						}
					} else {
						d = b
					}
				} else {
					d = b
				}
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < h {
					d = e
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = i
					if i != 0 {
						d = e
					} else {
						Fn2143(m, b)
						a = m.M
						d = e
					}
				}
			}
		} else {
			d = b
		}
	}
	m.G0 = c + 32
	return d
}
func Fn3967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, c, h, i, j, u, v, k, l, n, e, f int32
	var g, o, p, d int32
	var w, x, y, z, A, B int64
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 20234568 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, s, 16951150)
	a = m.M
f:
	d = -1
a:
	m.G0 = b + 16
	return d
e:
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if h == t {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	x = *(*int64)(unsafe.Add(a, uint32(c+152)))
	if w != x {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	z = *(*int64)(unsafe.Add(a, uint32(c+144)))
	if y == z {
		f = i
		goto b
	}
c:
	j = 12
	u = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = Fn4293(m, u, l0, b+j)
	a = m.M
	k = v + -1
	if k < 0 {
		goto h
	}
	if k == 1 {
		goto i
	}
g:
	if l1 != 0 {
		f = l1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != 0 {
		f = l
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
d:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	g = f
	goto d
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	A = *(*int64)(unsafe.Add(a, uint32(c+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = A
	B = *(*int64)(unsafe.Add(a, uint32(c+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = B
	if e != 0 {
		g = e
		goto d
	}
	d = 0
	goto a
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, q, f, r, e, s, t, u, v, c, h, w, i, g, j int32
	var k, l, n, o, x, d int32
	_ = v
	p = m.G0
	b = p - 16
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto b
	}
	q = Fn4244(m, 16797906, l2, 1, 2)
	a = m.M
	if q != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 16
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		e = 20199788
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if s != 20234568 {
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		v = Fn4102(m, u, 16982356, b)
		a = m.M
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
f:
	w = Fn4293(m, c, f, b+12)
	a = m.M
	i = w + -1
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	n = 0
	if i < n {
		d = n
		goto a
	}
	if i != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o <= 1073741823 {
		goto h
	}
	d = e
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = x
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	d = e
	goto a
}
func Fn4060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, c, i, Y, h, s, Z, t, u, d, v, aa, ab, b, j int32
	var ac, f, ad, e, ae, af, w, x, ag, y, z, ah, g, k, ai, A int32
	var aj, B, ak, C, D, E, al, F, l, G, H, I, n, am, J, o int32
	var K, an, L, ao, N, ap, p, O, q, P, Q, aq, R, S, T, ar int32
	var U, V, as, W int32
	_ = ab
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if r != 0 {
		goto k
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X < 1 {
		goto d
	}
	c = l0 + 16
	i = 0
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	h = Fn3051(m, Y)
	a = m.M
	if h != 0 {
		goto m
	}
	s = 0
	Fn4118(m, 17040684, s)
	a = m.M
	d = s
n:
	if d == 0 {
		goto o
	}
	v = Fn2358(m, 1, 24)
	a = m.M
	if v != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = Fn1131(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if D != -5524 {
		goto q
	}
	E = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	F = al + 88
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if l == E {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	Fn2143(m, l)
	a = m.M
b:
	n = 0
	am = m.G0
	J = 16
	o = am - J
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	Fn4119(m, 16863897, n, n)
	a = m.M
	m.G0 = o + J
f:
	if i != 0 {
		goto r
	}
	return -1
g:
	return W
d:
	W = 0
	goto g
h:
	S = 8
	T = l0 + S
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + U
	V = i + U
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V < as {
		c = c + S
		i = V
		goto l
	}
	goto d
o:
	A = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if B == A {
		C = A
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = ak
s:
	if C == 0 {
		goto h
	}
	goto e
m:
	Z = Fn1792(m, l1, h, 17040684)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto i
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto i
	}
	Fn2143(m, h)
	a = m.M
i:
	d = Z
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	if b != 0 {
		goto t
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4114(m, b, ah, 16879276)
	a = m.M
w:
	g = -1
a:
	k = g
c:
	if -1 < k {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2360(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
v:
	f = 0
	ad = Fn4033(m, b, d, 1, j)
	a = m.M
	if ad == f {
		g = f
		goto a
	}
	e = Fn4109(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 20185808 {
		goto j
	}
	af = Fn4026(m, b, d, j)
	a = m.M
	if af != 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		g = f
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = f
		goto a
	}
	Fn2143(m, e)
	a = m.M
	k = 0
	goto c
u:
	ac = Fn4033(m, b, d, 0, j)
	a = m.M
	k = ac
	goto c
j:
	ag = Fn4036(m, b, d, j)
	a = m.M
	if ag != 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		g = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		g = f
		goto a
	}
	Fn2143(m, e)
	a = m.M
	k = 0
	goto c
x:
	Fn4108(m, b)
	a = m.M
	goto j
y:
	Fn4099(m, b, e)
	a = m.M
	goto w
z:
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
A:
	ap = Fn4117(m, N, I)
	a = m.M
	if ap == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967287
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	if I != 0 {
		goto z
	}
	goto b
r:
	p = l0 + 12
	O = i
B:
	Fn4070(m, p)
	a = m.M
	q = -1
	P = 8
	Q = l0 + P
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + q
	R = O + q
	if R != 0 {
		p = p + P
		O = R
		goto B
	}
	W = q
	goto g
}
func Fn4064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, k, d, l, b, E, g, n, o, e, p, q, r, F, G, H int32
	var s, h, I, J, t, f, u, v, w, x, y, K, i, L, z, j int32
	var c, A, B, N int32
	var C, O int64
	if l2 != 0 {
		goto g
	}
	d = 0
h:
	l = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if d == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != -4 {
		goto d
	}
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
a:
	if d == 0 {
		goto e
	}
	if c != 0 {
		goto e
	}
	A = 8
	B = l1 + A
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = B
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(B))) = O
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
e:
	return c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == -1 {
		goto i
	}
	k = l2
j:
	d = k
	goto h
i:
	k = 0
	goto j
d:
	e = Fn4049(m, l1+20, b)
	a = m.M
	if e == 0 {
		goto b
	}
	p = l1 + 8
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if r != 0 {
		goto k
	}
	F = Fn4117(m, 0, q)
	a = m.M
	s = F
l:
	if s != 0 {
		goto m
	}
	C = 4294967294
n:
	*(*int64)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = p
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = h
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	t = J + 88
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if f == h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if y == 0 {
		c = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if K == 0 {
		c = e
		goto a
	}
	i = 0
	L = m.G0
	z = 16
	j = L - z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	Fn4119(m, e, i, i)
	a = m.M
	m.G0 = j + z
	c = e
	goto a
c:
	if b != 0 {
		goto d
	}
	c = 0
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	H = Fn4117(m, G, q)
	a = m.M
	s = H
	goto l
m:
	C = 4294967293
	goto n
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, A, e, p, B, C, q, k, D, h, f, E, b, j, F int32
	var l, r, G, H, I, s, t, n, u, J, K, d, v, L, N, O int32
	var P, Q, R, c, w, S, T, o, U, V, x, y, i int32
	_, _, _, _, _ = G, H, J, K, V
	z = m.G0
	g = z - 16
	m.G0 = g
	if l1 == 0 {
		goto e
	}
	if l1 != 20199788 {
		goto f
	}
e:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p+85))))
	if B&8 == A {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if q != 0 {
		goto h
	}
g:
	k = 0
	D = Fn849(m, e, l0, k, k, k)
	a = m.M
	c = D
c:
	if c != 0 {
		goto i
	}
	i = 0
b:
	m.G0 = g + 16
	return i
f:
	v = 4
	L = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&v == 0 {
		goto j
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn859(m, P, l0, l1, O)
	a = m.M
	c = Q
	goto c
h:
	h = 0
	f = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, h, h)
	a = m.M
	E = m.G0
	b = E - 64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if f != 0 {
		goto k
	}
	if j == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if F != 0 {
		d = 0
		goto a
	}
l:
	l = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if l0 == l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	G = Fn4107(m, e, r, 16879879, b+16)
	a = m.M
	d = l
a:
	m.G0 = b + 64
	c = d
	goto c
k:
	if j == 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if I == 0 {
		d = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	n = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	if l0 == n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	J = Fn4132(m, e, u, 16797469, b+48)
	a = m.M
	d = n
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	H = Fn4107(m, e, r, 16879833, b)
	a = m.M
	d = l
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	K = Fn4132(m, e, u, 16797426, b+32)
	a = m.M
	d = n
	goto a
j:
	R = Fn861(m, l0, l1)
	a = m.M
	c = R
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if S&64 != 0 {
		i = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	o = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = Fn4102(m, U, 16858932, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		i = o
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		i = o
		goto b
	}
	Fn2143(m, c)
	a = m.M
	i = o
	goto b
}
func Fn4274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, c, k, x, U, l, V, W, y, z, n, A, X, Y, o int32
	var i, Z, B, C, g, e, aa, D, ab, E, ac, h, b, ad, p, F int32
	var G, ae, H, af, I, ag, J, ah, j, q, ai, K, aj, ak, L, al int32
	var N, am, O, P, r, Q, s, t, u, f, R, S, v, T, an, ao int32
	var ap, aq int32
	_, _, _, _ = U, Z, aa, ak
	w = l3 & 1
	if w != 0 {
		goto g
	}
	d = l0 + 16
h:
	c = d + 4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k != 0 {
		goto i
	}
	x = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	if k != 0 {
		U = Fn4594(m, c, -1, 1)
		a = m.M
	}
	l = d + 8
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if V == W {
		o = -1
		goto k
	}
	y = d + 3624
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	n = d + z*12
	*(*int32)(unsafe.Add(a, uint32(n+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(n+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l1
	A = 1
	X = base.I32_rem_s(z+A, int32(300))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + A
	o = 0
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(i == 1)
	if i == 1 {
		goto l
	}
	B = i
m:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	if i == 1 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C&1 == 0 {
		goto b
	}
	g = C
n:
	if g&2 == 0 {
		goto o
	}
	Fn4673(m, c, 1904, c)
	a = m.M
a:
	if w == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, _consts[58]))
	E = ab + 12
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ac | 4
	return o
g:
	d = 20246132
	goto h
i:
	x = k
	goto j
l:
	B = 0
	goto m
b:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto b
o:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(e == g&255)
	if e == g&255 {
		goto r
	}
	D = e
s:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	if e == g&255 {
		goto a
	}
	if e&1 != 0 {
		g = e
		goto n
	}
	goto q
r:
	D = 0
	goto s
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = h + 64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad&15 != 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != 0 {
		goto u
	}
	F = 10
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = 0
	if p == G {
		H = G
		goto w
	}
t:
	ae = Fn12504(m, b, 0)
	a = m.M
	H = ae
w:
	if H != 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if af == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ag != l0 {
		goto c
	}
	J = I + 12
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah | 4
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	q = j & 128
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = j & 15
	if K != 0 {
		goto y
	}
	s = 0
	t = 0
d:
	u = h + 68
z:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == f {
		goto A
	}
	R = f
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	if f != f {
		goto z
	}
	if K == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 0
e:
	S = 0
	if ai != 0 {
		goto C
	}
	if -1 < f {
		v = S
		goto f
	}
C:
	Fn12490(m, u, 1, q^128)
	a = m.M
	v = S
f:
	T = v
D:
	if T == 0 {
		return o
	}
	ap = *(*int32)(unsafe.Add(a, _consts[59]))
	aq = Fn12624(m, ap)
	a = m.M
	Fn4722(m, aq, 1, 16956749, 16954327, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	an = *(*int32)(unsafe.Add(a, _consts[59]))
	ao = Fn12624(m, an)
	a = m.M
	Fn4722(m, ao, 1, 16956749, 16954295, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	F = p
	goto v
y:
	aj = *(*int32)(unsafe.Add(a, _consts[60]))
	if aj == 20542480 {
		goto E
	}
	ak = Fn12479(m, 20542480)
	a = m.M
E:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, _consts[61]))
	if L&1073741823 != al {
		v = 63
		goto f
	}
	if j&3 != 1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + -1
		T = 0
		goto D
	}
F:
	if q == 0 {
		goto G
	}
	am = 80
	*(*int32)(unsafe.Add(a, _consts[62])) = h + am
G:
	O = L << 1 & (j << 29) >> 31 & 2147483647
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	Q = 20542480
	if r == 20542552 {
		s = O
		t = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r+-4))) = P
	s = O
	t = Q
	goto d
A:
	R = s
	goto B
}
func Fn4518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, g, q, r, s, e, t, u, v, d, w, x, y, h, f int32
	var z, A, B, C, i, D, j, E, F, G, k, l, H, n, I, o int32
	var J, K, L, c int32
	_, _, _ = y, G, L
	p = m.G0
	b = p - 48
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	g = 2
	q = Fn4244(m, 16947666, l2, g, g)
	a = m.M
	if q != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 48
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = m.G0
	e = s - 16
	m.G0 = e
	t = Fn1652(m, r, e+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		d = t
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, v, 16791302)
	a = m.M
	d = -1
c:
	m.G0 = e + 16
	if d == -1 {
		goto d
	}
	if uint32(d) < 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn4102(m, x, 17039502, b+16)
	a = m.M
	c = w
	goto a
d:
	l = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if n == l {
		o = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = I
f:
	if o == 0 {
		goto g
	}
	c = 0
	goto a
e:
	h = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	z = *(*int32)(unsafe.Add(a, uint32(f+h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 == 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, C, 16860952)
		a = m.M
		c = B
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	j = D + d<<2
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	if E != i {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
		F = *(*int32)(unsafe.Add(a, _consts[1]))
		G = Fn4102(m, F, 16916256, b+32)
		a = m.M
		c = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
h:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))) = f
	c = 20199788
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn4102(m, K, 17039502, b)
	a = m.M
	c = J
	goto a
}
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aH, aI, aJ, f, aK, aL, aM, F, G, aN, aO, g, aP, aQ, aR int32
	var H, I, J, K, t, L, aS, N, O, h, u, P, v, Q, R, S int32
	var d, T, i, j, aT, aU, U, aV, aW, w, V, W, X, Y, Z, x int32
	var aa, y, ab, aX, ac, ad, k, aY, l, aZ, ae, af, n, z, ag, A int32
	var ah, ai, aj, e, ak, o, p, a0, a1, al, a2, a3, B, am, an, ao int32
	var ap, aq, C, ar, D, as, a4, at, au, q, a5, av, E, a6, aw, c int32
	var ax, a7, a8, ay, a9, az, aA, aB, b, ba, bb, bc, aC, aD, bd, be int32
	var bf, bg, aE, aF, aG, r int32
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = *(*int32)(unsafe.Add(a, uint32(s+76)))
	if aH == 0 {
		return 20199788
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	aK = Fn1652(m, aI, f+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL == 0 {
		F = aK
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, aM, 16791302)
	a = m.M
	F = -1
g:
	m.G0 = f + 16
	G = 20238104
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = Fn1652(m, aN, g+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aQ == 0 {
		H = aP
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, aR, 16791302)
	a = m.M
	H = -1
h:
	m.G0 = g + 16
	I = 1
	J = int32(uint32(H) >> (uint(I) % 32))
	K = int32(uint32(F) >> (uint(I) % 32))
	if uint32(K) < uint32(J) {
		r = G
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = t + 112
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(aS+68)))
	O = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	u = N + J*h
	P = u + O
	v = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(h) < 3 {
		k = v
		goto c
	}
	Q = h + -2
	R = 3
	S = Q & R
	if uint32((h+-3)&255) < uint32(R) {
		X = P
		Y = v
		Z = O
		goto i
	}
	d = 32
	T = v
	i = 0
j:
	j = u + i
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	U = 4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j+U))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	w = int32(int64(aT<<(uint(d)%32)) | int64(int32(int64(aU<<(uint(d+-8)%32))|int64(int32(int64(aV<<(uint(d+-16)%32))|int64(int32(int64(aW<<(uint(d+-24)%32))|int64(T))))))))
	V = i + U
	if Q&-4 != V {
		d = d + 32
		T = w
		i = V
		goto j
	}
	if S == 0 {
		k = w
		goto c
	}
	W = i + 6
	X = W + u
	Y = w
	Z = W
i:
	x = X + 1
	aa = Y
	y = Z<<3 + -8
	ab = S
k:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ac = int32(int64(aX<<(uint(y)%32)) | int64(aa))
	ad = ab + -1
	if ad != 0 {
		x = x + 1
		aa = ac
		y = y + 8
		ab = ad
		goto k
	}
	k = ac
c:
	if k != 0 {
		goto l
	}
	l = -1
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ+68)))
	af = 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	z = ae + K*n
	ag = z + af
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(n) < 3 {
		q = A
		goto d
	}
	ah = n + -2
	ai = 3
	aj = ah & ai
	if uint32((n+-3)&255) < uint32(ai) {
		ao = ag
		ap = A
		aq = af
		goto n
	}
	e = 32
	ak = A
	o = 0
o:
	p = z + o
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	al = 4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+al))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	B = int32(int64(a0<<(uint(e)%32)) | int64(int32(int64(a1<<(uint(e+-8)%32))|int64(int32(int64(a2<<(uint(e+-16)%32))|int64(int32(int64(a3<<(uint(e+-24)%32))|int64(ak))))))))
	am = o + al
	if ah&-4 != am {
		e = e + 32
		ak = B
		o = am
		goto o
	}
	if aj == 0 {
		q = B
		goto d
	}
	an = o + 6
	ao = an + z
	ap = B
	aq = an
n:
	C = ao + 1
	ar = ap
	D = aq<<3 + -8
	as = aj
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(int64(a4<<(uint(D)%32)) | int64(ar))
	au = as + -1
	if au != 0 {
		C = C + 1
		ar = at
		D = D + 8
		as = au
		goto p
	}
	q = at
d:
	if q != 0 {
		goto q
	}
	av = -1
r:
	if l != av {
		r = G
		goto a
	}
	E = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = *(*int32)(unsafe.Add(a, uint32(a6+56)))
	if aw == E {
		b = E
		goto b
	}
	c = aw
s:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < ax {
		goto t
	}
	if ax == 1 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = a8 & -2
	a9 = *(*int32)(unsafe.Add(a, uint32(ay+120)))
	if uint32(ay+a9<<1+128) <= uint32(a7) {
		goto e
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		c = az
		goto s
	}
	b = E
b:
	if b != 0 {
		goto u
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, bb, 17010605)
	a = m.M
	return ba
a:
	return r
l:
	aY = *(*int32)(unsafe.Add(a, uint32(t+44)))
	l = k + aY + -2
	goto m
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(t+44)))
	av = q + a5 + -2
	goto r
u:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if bc != 0 {
		goto v
	}
	return 20199788
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aA != 0 {
		b = aA
		goto b
	}
	aB = Fn4186(m, c)
	a = m.M
	if aB != 0 {
		b = aB
		goto b
	}
	Fn4126(m)
	a = m.M
	b = 0
	goto b
v:
	if l < 0 {
		r = 20199788
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 1
w:
	aD = b + 20
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	bd = *(*int32)(unsafe.Add(a, uint32(s+84)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(s+76)))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, bd, b, be, 20199788)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	if bg != 0 {
		goto x
	}
	aG = 20199788
y:
	r = aG
	goto a
x:
	aG = 0
	goto y
}
func Fn4643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, t, u, f, v, w, n, x, U, V, y, z, W int32
	var A, B, C, X, i, D, j, k, Y, Z, E, d, F, G, H, I int32
	var o, J, aa, K, ab, p, L, ac, g, ad, ae, af, ag, q, N, O int32
	var ah, ai, aj, l, ak, P, al, am, an, c, r, Q, R, e, ao int32
	var h int64
	_ = ag
	s = 0
	S = m.G0
	b = S - 96
	m.G0 = b
	if l3 == s {
		t = s
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = T
f:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == u {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		n = l1
		goto g
	}
d:
	f = 0
	v = 1
	w = Fn4243(m, l1, l2, f, l3, 20239996, v, v, f, f, b+52)
	a = m.M
	if w == f {
		e = f
		goto a
	}
	n = w
g:
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = Fn515(m, U, b+8, x)
	a = m.M
	if V != 0 {
		e = x
		goto a
	}
	y = 1
	if t+l2 == y {
		B = y
		goto h
	}
	z = 0
	W = *(*int32)(unsafe.Add(a, uint32(n+4)))
	A = Fn2162(m, W)
	a = m.M
	if A < z {
		e = z
		goto a
	}
	B = A
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C + X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	if k == D {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = Z + -1
	Fn2196(m, k)
	a = m.M
	d = k
j:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	J = d + -4
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | aa&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = i
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	K = F + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	p = d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	if p == 0 {
		e = i
		goto a
	}
	L = b + 60
	ac = m.G0
	g = ac - 16
	m.G0 = g
	ad = Fn4116(m)
	a = m.M
	if ad == 0 {
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	ag = Fn12645(m, 17055016, 41, 1, af)
	a = m.M
	c = ae
b:
	m.G0 = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		e = c
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		e = c
		goto a
	}
	Fn2143(m, r)
	a = m.M
	e = c
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao == 0 {
		goto m
	}
	Fn514(m, b+8)
	a = m.M
m:
	m.G0 = b + 96
	return e
n:
	p = D
	goto k
i:
	E = Fn4219(m, 20188816)
	a = m.M
	if E == 0 {
		goto n
	}
	d = E
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if q == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if N == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N - q
	O = 0
	ah = Fn5018(m, 16847736, 17052608, g)
	a = m.M
	if !(O <= ah) {
		c = O
		goto b
	}
c:
	P = Fn4622(m, L)
	a = m.M
	if P != 0 {
		c = P
		goto b
	}
	al = Fn4116(m)
	a = m.M
	if al != 0 {
		c = 0
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, an, 16799496)
	a = m.M
	c = am
	goto b
e:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if ai != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if aj == 0 {
		goto c
	}
o:
	l = 0
	ak = Fn5018(m, 16956199, l, l)
	a = m.M
	if ak < l {
		c = l
		goto b
	}
	goto c
	goto c
}
func Fn4699(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.M
	var G, d, o, p, q, r, c, s, f, H, t, g, u, v, h, i int32
	var w, j, e, I, J, k, x, l, y, z, n int32
	var A int64
	var K, B, a, C, D, E, F float64
	G = m.G0
	d = G - 16
	m.G0 = d
	if uint64(base.I64_reinterpret_f64(l1)<<1) < 18437736874454810624 {
		goto d
	}
	if base.F64_ne(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_gt(l1, float64(0)) != 0 {
		goto f
	}
	o = -314159
g:
	n = o
a:
	m.G0 = d + 16
	return n
d:
	c = d + 12
	A = base.I64_reinterpret_f64(l1)
	s = 2047
	f = base.I32_wrap_i64(int64(uint64(A)>>52)) & s
	if f == s {
		B = l1
		goto b
	}
	if f != 0 {
		goto h
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	a = l1
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if base.F64_ne(a, float64(0)) != 0 {
		goto j
	}
	j = 0
	e = t
k:
	if e < 0 {
		goto l
	}
	I = base.I32_rem_u_s(e, int32(31))
	k = I
m:
	x = j<<(uint(k)%32)&2147483647 | int32(uint32(j)>>(uint(k^31)%32))
	if base.F64_lt(a, float64(0)) != 0 {
		goto n
	}
	l = x
o:
	y = -2
	if uint32(l) < uint32(y) {
		goto p
	}
	z = y
q:
	n = z
	goto a
e:
	p = base.I32_rotl(l0, int32(28))
	q = -2
	if uint32(p) < uint32(q) {
		goto r
	}
	r = q
s:
	n = r
	goto a
f:
	o = 314159
	goto g
r:
	r = p
	goto s
b:
	a = B
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = f + -1022
	B = base.F64_reinterpret_i64(A&-9218868437227405313 | 4602678819172646912)
	goto b
i:
	K = Fn12580(m, base.F64_mul(l1, float64(1.8446744073709552e+19)), c)
	b = m.M
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = H + -64
	a = K
	goto c
j:
	if base.F64_lt(a, float64(0)) != 0 {
		goto t
	}
	C = a
u:
	g = 0
	D = C
	u = t
v:
	E = base.F64_mul(D, float64(2.68435456e+08))
	v = base.I32_trunc_sat_f64_u(E)
	h = g<<28&1879048192 | int32(uint32(g)>>3) + v
	if 2147483646 < uint32(h) {
		goto w
	}
	i = h
x:
	w = u + -28
	F = base.F64_sub(E, base.F64_convert_i32_u(v))
	if base.F64_ne(F, float64(0)) != 0 {
		g = i
		D = F
		u = w
		goto v
	}
	j = i
	e = w
	goto k
t:
	C = base.F64_neg(a)
	goto u
w:
	i = h + -2147483647
	goto x
l:
	J = base.I32_rem_u_s(e^-1, int32(31))
	k = 30 - J
	goto m
n:
	l = 0 - x
	goto o
p:
	z = l
	goto q
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, e, Y, Z, c, b, t, u, v, w, x, y, l, z, aa, d int32
	var A, ab, ac, B, ad, n, C, ae, D, i, E, F, G, j, f, H int32
	var I, g, af, J, K, L, ag, N, O, ah, h, ai, aj, o, k, P int32
	var Q, ak, p, R, S, T, q, U, r, V, W, s int32
	X = m.G0
	e = X - 16
	m.G0 = e
	if uint32(l2+-256) < 3 {
		goto d
	}
	if l2 == 345 {
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, Z, 16791655)
	a = m.M
	s = Y
e:
	m.G0 = e + 16
	return s
d:
	c = Fn2361(m, 12)
	a = m.M
	if c == 0 {
		goto j
	}
	b = Fn2361(m, 8208)
	a = m.M
	if b != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
f:
	Fn2364(m, c)
	a = m.M
j:
	aa = Fn4136(m)
	a = m.M
	d = aa
l:
	if d == 0 {
		s = 0
		goto e
	}
	if l1 != 0 {
		goto m
	}
	G = 20276368
n:
	j = G
	f = 0
o:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	if l3 == H {
		N = 0
		goto p
	}
	I = e + 12
	g = Fn3051(m, 16967806)
	a = m.M
	if g != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	L = -1
r:
	if L < 0 {
		p = 0
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = ag
p:
	O = 0
	ah = m.G0
	h = ah - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	ai = Fn5018(m, 16926522, 16985766, h)
	a = m.M
	if ai < O {
		o = O
		goto s
	}
	aj = Fn84(m, l0, l2, j, l5, d, N)
	a = m.M
	o = aj
s:
	m.G0 = h + 16
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto a
	}
	Fn2143(m, k)
	a = m.M
a:
	if o != 0 {
		goto t
	}
	p = 0
g:
	if f == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		goto u
	}
	q = T
v:
	U = *(*int32)(unsafe.Add(a, uint32(q+8)))
	Fn2364(m, q)
	a = m.M
	if U != 0 {
		q = U
		goto v
	}
u:
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto h
	}
	Fn2143(m, r)
	a = m.M
h:
	Fn2364(m, d)
	a = m.M
	s = p
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	t = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	u = 8
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+u))) = v
	w = 4
	*(*int32)(unsafe.Add(a, uint32(c+w))) = b
	*(*int32)(unsafe.Add(a, uint32(b+w))) = (b+23)&-8 - t
	x = Fn1557(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+u))) = x
	if x != 0 {
		d = c
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto f
	}
	l = y
w:
	z = *(*int32)(unsafe.Add(a, uint32(l+8)))
	Fn2364(m, l)
	a = m.M
	if z != 0 {
		l = z
		goto w
	}
	goto f
m:
	A = Fn12684(m, l0)
	a = m.M
	if -1 < A {
		goto x
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, ac, 16901505)
	a = m.M
	n = ab
y:
	if n != 0 {
		j = l1
		f = n
		goto o
	}
	C = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	D = ae + 88
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if i == C {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto c
	}
	Fn2143(m, i)
	a = m.M
c:
	G = l1
	goto n
x:
	B = 0
	ad = Fn3049(m, l0, A, 1, B, B)
	a = m.M
	n = ad
	goto y
q:
	af = Fn1798(m, l3, g, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto i
	}
	Fn2143(m, g)
	a = m.M
i:
	L = af
	goto r
t:
	ak = Fn4838(m, o, j, l3, l4, l5, d, f, 0)
	a = m.M
	p = ak
	goto g
}
func Fn4861(m *base.Module, l0 int64, l1 int32) int64 {
	o := m.M
	var a, d, p, q, c, e, h, r, i, j, s, k, b, f, l, n int64
	var g int64
	a = *(*int64)(unsafe.Add(o, uint32(l1)))
	d = *(*int64)(unsafe.Add(o, uint32(l1+8)))
	if d != 1 {
		goto d
	}
	if a == 0 {
		goto b
	}
	p = base.I64_div_s(int64(-9223372036854775807-1), a)
	if l0 < p {
		goto e
	}
	q = base.I64_div_s(int64(9223372036854775807), a)
	if l0 <= q {
		goto b
	}
e:
	return l0>>63 ^ 9223372036854775807
d:
	c = base.I64_div_s(l0, d)
	if base.B2i32(a == 0) == 0 {
		goto f
	}
	k = 0
g:
	b = k
	f = c * a
h:
	if b < 1 {
		goto i
	}
	l = 9223372036854775807
	if f <= b^l {
		goto a
	}
	g = l
c:
	return g
b:
	return a * l0
f:
	e = l0 - c*d
	h = base.I64_div_s(int64(-9223372036854775807-1), a)
	if e < h {
		goto j
	}
	r = base.I64_div_s(int64(9223372036854775807), a)
	if e <= r {
		goto k
	}
j:
	i = e>>63 ^ 9223372036854775807
l:
	j = base.I64_div_s(i, d)
	if c < h {
		goto m
	}
	s = base.I64_div_s(int64(9223372036854775807), a)
	if c <= s {
		k = j
		goto g
	}
m:
	b = j
	f = c>>63 ^ 9223372036854775807
	goto h
k:
	i = e * a
	goto l
a:
	g = f + b
	goto c
i:
	if b == 0 {
		goto a
	}
	n = int64(-9223372036854775807 - 1)
	if f < n-b {
		g = n
		goto c
	}
	goto a
	goto a
}
func Fn5035(m *base.Module) int32 {
	a := m.M
	var Z, g, h, aa, ab, u, c, v, w, x, y, z, i, A, ac, B int32
	var ad, b, d, ae, j, af, ag, ah, C, D, ai, k, E, F, G, aj int32
	var l, ak, al, am, H, I, an, n, J, ao, o, ap, aq, ar, K, L int32
	var as, p, at, N, q, au, av, aw, O, P, ax, r, s, Q, R, e int32
	var S, T, t, U, V, W, X, Y, f int32
	Z = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if h == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = ab + -1
	Fn2196(m, h)
	a = m.M
	c = h
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	A = c + -4
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | ac&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = v
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = v
	B = w + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	b = c
k:
	if b == 0 {
		return 0
	}
	d = Fn1647(m, 32)
	a = m.M
	if d != 0 {
		goto l
	}
	e = 0
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	t = 0
	if e == t {
		f = t
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		f = t
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	W = 0
	if V != 0 {
		f = W
		goto a
	}
	X = e
	Y = W
m:
	Fn2143(m, X)
	a = m.M
	f = Y
a:
	return f
i:
	u = Fn4219(m, 20191392)
	a = m.M
	if u != 0 {
		c = u
		goto j
	}
	Fn1776(m, 20194596)
	a = m.M
	b = 0
	goto k
l:
	ae = 20297844
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if af&32 != 0 {
		goto n
	}
	if j == 20194384 {
		goto o
	}
	ag = Fn2626(m, j, 20194384)
	a = m.M
	if ag == 0 {
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ah, 16792923)
	a = m.M
	k = -1
d:
	if k < 0 {
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	G = 20151784
	aj = 20291496
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if ak&32 != 0 {
		goto q
	}
	if l == 20194384 {
		goto r
	}
	al = Fn2626(m, l, 20194384)
	a = m.M
	if al == 0 {
		goto s
	}
r:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, am, 16792923)
	a = m.M
	n = -1
f:
	if n < 0 {
		e = G
		goto b
	}
	J = 20151784
	ao = 20288852
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ap&32 != 0 {
		goto t
	}
	if o == 20194384 {
		goto u
	}
	aq = Fn2626(m, o, 20194384)
	a = m.M
	if aq == 0 {
		goto v
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ar, 16792923)
	a = m.M
	p = -1
g:
	if p < 0 {
		e = J
		goto b
	}
	at = 20286384
	N = 20294724
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if au&32 != 0 {
		goto w
	}
	if q == 20194384 {
		goto x
	}
	av = Fn2626(m, q, 20194384)
	a = m.M
	if av == 0 {
		goto y
	}
x:
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aw, 16792923)
	a = m.M
	r = -1
h:
	if r < 0 {
		e = N
		goto b
	}
	s = Fn2137(m, b)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		f = s
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		f = s
		goto a
	}
	X = b
	Y = s
	goto m
n:
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = C + 1
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
A:
	ai = Fn1791(m, b, ae, d)
	a = m.M
	k = ai
	goto d
p:
	Fn4146(m, 16961811, 2799)
	a = m.M
	k = -1
	goto d
q:
	H = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = H + 1
B:
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = I + 1
C:
	an = Fn1791(m, b, aj, G)
	a = m.M
	n = an
	goto f
s:
	Fn4146(m, 16961811, 2799)
	a = m.M
	n = -1
	goto f
t:
	K = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = L + 1
E:
	as = Fn1791(m, b, ao, J)
	a = m.M
	p = as
	goto g
v:
	Fn4146(m, 16961811, 2799)
	a = m.M
	p = -1
	goto g
w:
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = P + 1
G:
	ax = Fn1791(m, b, at, N)
	a = m.M
	r = ax
	goto h
y:
	Fn4146(m, 16961811, 2799)
	a = m.M
	r = -1
	goto h
}
func Fn5169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, f, t, u, j, v, w, x, y, b, z, g, k, A, B, l int32
	var C, D, E, e, F, h, G, n, o, p, d, c, H, q, i, I int32
	var J, r int32
	_, _, _, _, _, _ = u, z, A, F, H, J
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	f = Fn12480(m, s)
	a = m.M
	if f == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[70]))
		u = Fn12488(m, t, 20151768)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, j, l2, l3)
	a = m.M
	b = w
f:
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	z = 5744
	g = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if g != 0 {
		goto g
	}
	k = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(k)
	if g == 0 {
		goto i
	}
	A = Fn4594(m, 20249936, -1, 0)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	if B != 0 {
		goto j
	}
	e = b
b:
	F = 5744
	h = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	G = base.B2i32(h == 1)
	if h == 1 {
		goto k
	}
	n = h
l:
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(n)
	if G == 0 {
		goto m
	}
	i = e
c:
	I = *(*int32)(unsafe.Add(a, _consts[70]))
	J = Fn12488(m, I, 0)
	a = m.M
	r = i
n:
	return r
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, j, l3*l2)
	a = m.M
	b = y
	goto f
a:
	if f != 0 {
		r = b
		goto n
	}
	i = b
	goto c
g:
	k = g
	goto h
j:
	l = 0
	C = Fn5170(m, l, b, l3*l2)
	a = m.M
	if !(C <= -1) {
		e = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	m.T0[E].(func(*base.Module, int32, int32))(m, D, b)
	a = m.M
	e = l
	goto b
k:
	n = 0
	goto l
m:
	o = 20249936
	p = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if p&1 == 0 {
		goto d
	}
	d = p
o:
	if d&2 == 0 {
		goto p
	}
	Fn4673(m, o, 1904, o)
	a = m.M
q:
	i = e
	goto c
d:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto d
p:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	H = base.B2i32(c == d&255)
	if c == d&255 {
		goto s
	}
	q = c
t:
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(q)
	if c == d&255 {
		goto q
	}
	if c&1 != 0 {
		d = c
		goto o
	}
	goto r
s:
	q = 0
	goto t
}
func Fn5193(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, i, j, c float64
	var h, b, l, n, o, p, q, r, d, s, t, u, v, w, x, y int32
	var z, A, B, k, g, C, D, E, F, e int32
	f = float64(-1)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = l0 + (base.B2i32(h == 45) | base.B2i32(h == 43))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))))
	switch n + -105 {
	case 0:
		goto c
	default:
		e = l0
		c = f
	case 5:
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return c
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[49]))))
	if D != 97 {
		e = l0
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))))
	if F != 110 {
		e = l0
		c = f
		goto a
	}
	if h == 45 {
		goto e
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
f:
	e = b + 3
	c = j
	goto a
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[49]))))
	if p != 110 {
		e = l0
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))))
	if r != 102 {
		e = l0
		c = f
		goto a
	}
	d = b + 3
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[49]))))
	if t != 105 {
		g = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))))
	if v != 110 {
		g = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))))
	if x != 105 {
		g = d
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[49]))))
	if z != 116 {
		g = d
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[49]))))
	if B == 121 {
		goto g
	}
	k = d
h:
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if h == 45 {
		goto i
	}
	i = math.Float64frombits(uint64(0x7ff0000000000000))
j:
	return i
g:
	k = b + 8
	goto h
i:
	i = math.Float64frombits(uint64(0xfff0000000000000))
	goto j
e:
	j = math.Float64frombits(uint64(0xfff8000000000000))
	goto f
}
func Fn5207(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var u, v, g, C, j, h, a, D, k, c, E, l, d, F, n, e int32
	var G, o, p, w, b, x, H, y, z, I, i, q, r, A, J, B int32
	var s, t int32
	_, _, _, _ = D, E, F, G
	u = 0
	v = 16
	g = l0 + 20
	C = *(*int32)(unsafe.Add(f, uint32(l0+v)))
	j = g + C<<2
	h = j + -4
	a = *(*int32)(unsafe.Add(f, uint32(h)))
	D = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = v
	} else {
		k = u
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	E = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	F = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	G = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		w = 32
	} else {
		w = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = w
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if 10 < uint32(b) {
		if uint32(h) <= uint32(g) {
			i = u
			q = h
		} else {
			z = j + -8
			I = *(*int32)(unsafe.Add(f, uint32(z)))
			i = I
			q = z
		}
		r = b + -11
		if r != 0 {
			A = 43 - b
			if uint32(q) <= uint32(g) {
				B = 0
			} else {
				J = *(*int32)(unsafe.Add(f, uint32(q+-4)))
				B = J
			}
			s = int32(int64(int32(uint32(B)>>(uint(A)%32))) | int64(i<<(uint(r)%32)))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(i)>>(uint(A)%32))))
		} else {
			s = i
			t = a
		}
	} else {
		x = 11 - b
		if uint32(h) <= uint32(g) {
			y = 0
		} else {
			H = *(*int32)(unsafe.Add(f, uint32(j+-8)))
			y = H
		}
		s = int32(int64(int32(uint32(y)>>(uint(x)%32))) | int64(a<<(uint(b+21)%32)))
		t = int32(uint32(a) >> (uint(x) % 32))
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(t|1072693248)<<32 | base.I64_extend_i32_u(s))
}
func Fn5215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, j, r, k, n, l, b, d, e, f, g, h, i, o int32
	var p int64
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if j == q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = r
	b = j
c:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 625
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75]))) = b
	d = Fn5204(m, b, b)
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = d
	e = Fn5204(m, d, d)
	a = m.M
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77]))) = e
	f = Fn5204(m, e, e)
	a = m.M
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[78]))) = f
	g = Fn5204(m, f, f)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[79]))) = g
	h = Fn5204(m, g, g)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[80]))) = h
	i = Fn5204(m, h, h)
	a = m.M
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[81]))) = i
	o = Fn5204(m, i, i)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[82]))) = o
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		return
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if 288 < uint32((k-c+-6224)>>3+4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = k + 32
	l = k
f:
	*(*int64)(unsafe.Add(a, uint32(l+4))) = 8589934593
	b = l
	goto c
e:
	n = Fn2361(m, 32)
	a = m.M
	if n == 0 {
		goto d
	}
	l = n
	goto f
}
func Fn5259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a6, j, H, v, f, af, a7, a8, ag, I, w, ah, k, a9, g, ai int32
	var aj, ba, ak, al, J, am, an, K, ao, ap, bb, aq, ar, bc, as, bd int32
	var L, at, x, l, n, au, av, aw, h, ax, ay, o, E, az, be, aA int32
	var bf, N, O, p, q, y, z, aB, A, B, bg, bh, aC, P, Q, R int32
	var S, b, c, r, aD, T, aE, aF, aG, s, t, aH, aI, U, aJ, V int32
	var aK, aL, W, aM, X, aN, F, C, aO, aP, G, aQ, Y, Z, aa, aR int32
	var D, aS, aT, aU, ab, aV, ac, aW, aX, u, ad, aY, aZ, a0, i, a1 int32
	var a2, a3, d, ae, a4, a5, e int32
	a6 = m.G0
	j = a6 - 16
	m.G0 = j
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 749 < H {
		e = 0
		goto a
	}
	v = Fn3113(m, l1, j+12)
	a = m.M
	if v != 0 {
		goto k
	}
	e = 0
a:
	m.G0 = j + 16
	return e
k:
	f = Fn2361(m, 160)
	a = m.M
	if f == 0 {
		goto l
	}
	af = 0
	if !(af < H) {
		Fn2364(m, f)
		a = m.M
		e = af
		goto a
	}
	ag = 0
	I = ag
	w = ag
	ah = H
	k = 2147483647
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(a9+I)))
	if l1 != g {
		goto n
	}
	at = 1
o:
	if at != 0 {
		d = w
		ae = k
		goto d
	}
	x = Fn3113(m, g, j+8)
	a = m.M
	if x == 0 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = 6
	av = base.I32_div_s((n+l)<<1+au, au)
	aw = k + -1
	if av < aw {
		goto q
	}
	h = aw
r:
	if v != x {
		goto s
	}
	i = 0
b:
	if h < i {
		d = w
		ae = k
		goto d
	}
	a1 = base.B2i32(w == 0) | base.B2i32(i < k)
	if a1 != 0 {
		goto t
	}
	a2 = k
u:
	if a1 != 0 {
		goto v
	}
	a3 = w
w:
	d = a3
	ae = a2
d:
	a4 = ah + -1
	if a4 != 0 {
		I = I + 4
		w = d
		ah = a4
		k = ae
		goto m
	}
	Fn2364(m, f)
	a = m.M
	if d != 0 {
		goto x
	}
	e = 0
	goto a
l:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = Fn1131(m, a7)
	a = m.M
	e = a8
	goto a
p:
	Fn2364(m, f)
	a = m.M
	e = 0
	goto a
n:
	ai = 0
	aj = 8
	ba = *(*int32)(unsafe.Add(a, uint32(g+aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+aj)))
	if ba != ak {
		L = ai
		goto e
	}
	al = 16
	J = *(*int32)(unsafe.Add(a, uint32(g+al)))
	am = 2
	an = 7
	K = *(*int32)(unsafe.Add(a, uint32(l1+al)))
	ao = int32(uint32(K)>>(uint(am)%32)) & an
	if int32(uint32(J)>>(uint(am)%32))&an != ao {
		L = ai
		goto e
	}
	if K&32 == 0 {
		goto y
	}
	if K&64 != 0 {
		goto z
	}
	ap = 28
A:
	aq = l1 + ap
B:
	if J&32 == 0 {
		goto C
	}
	if J&64 != 0 {
		goto D
	}
	ar = 28
E:
	as = g + ar
F:
	bd = Fn12674(m, aq, as, ao*ak)
	a = m.M
	L = base.B2i32(bd == 0)
e:
	at = L
	goto o
y:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aq = bb
	goto B
z:
	ap = 20
	goto A
C:
	bc = *(*int32)(unsafe.Add(a, uint32(g+28)))
	as = bc
	goto F
D:
	ar = 20
	goto E
q:
	h = av
	goto r
s:
	if l == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	ax = -1
	ay = 0
	o = ay
	E = ay
G:
	az = v + o
	be = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = x + o
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if be != bf {
		goto H
	}
	N = E + -1
	O = o + 1
	if l+ax == o {
		goto I
	}
	if n+ax != o {
		o = O
		E = N
		goto G
	}
I:
	p = l + N
	q = n + N
	y = v + O
	z = x + O
g:
	if p == 0 {
		R = p
		S = q
		goto c
	}
	if q == 0 {
		R = p
		S = q
		goto c
	}
	aB = -1
	A = p
	B = q
J:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(y+aB+A))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z+aB+B))))
	if bg != bh {
		R = A
		S = B
		goto c
	}
	aC = -1
	P = B + aC
	Q = A + aC
	if A == 1 {
		b = P
		c = Q
		goto h
	}
	if B != 1 {
		A = Q
		B = P
		goto J
	}
	b = P
	c = Q
h:
	if c == 0 {
		goto K
	}
	if b != 0 {
		goto L
	}
K:
	i = (c + b) << 1
	goto b
f:
	p = l
	q = n
	y = v
	z = x
	goto g
H:
	p = l + E
	q = n + E
	y = az
	z = aA
	goto g
c:
	b = S
	c = R
	goto h
L:
	if 40 < uint32(c) {
		goto M
	}
	if uint32(b) < 41 {
		goto N
	}
M:
	i = h + 1
	goto b
N:
	if uint32(b) < uint32(c) {
		goto O
	}
	r = c
	aD = y
	T = b
	aE = z
P:
	if uint32(h) < uint32((T-r)<<1) {
		goto Q
	}
	aF = 3
	aG = r & aF
	if uint32(r+-1) < uint32(aF) {
		aK = 2
		aL = 0
		goto R
	}
	s = f
	t = 2
	aH = 0
S:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s+12))) = t + 6
	aI = 8
	U = 4
	*(*int32)(unsafe.Add(a, uint32(s+aI))) = t + U
	*(*int32)(unsafe.Add(a, uint32(s+U))) = t + 2
	aJ = t + aI
	V = aH + U
	if r&60 != V {
		s = s + 16
		t = aJ
		aH = V
		goto S
	}
	if aG == 0 {
		goto T
	}
	aK = aJ
	aL = V
R:
	W = f + aL<<2
	aM = aG
	X = aK
U:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	aN = aM + -1
	if aN != 0 {
		W = W + 4
		aM = aN
		X = X + 2
		goto U
	}
T:
	F = 0
V:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aE+F))))
	if uint32((C+-65)&255) < 26 {
		goto W
	}
	aO = C
X:
	aP = F << 1
	G = f
	aQ = r
	Y = -1
	Z = aP
	aa = aD
	aR = aP
Y:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if (D^C)&31 == 0 {
		goto Z
	}
	ab = 2
i:
	aV = ab + aR
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(Z) < uint32(ac) {
		goto aa
	}
	aW = ac
ab:
	aX = aW + 2
	if uint32(aX) < uint32(aV) {
		goto ac
	}
	u = aV
ad:
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	if uint32(u) < uint32(Y) {
		goto ae
	}
	ad = Y
af:
	aY = aQ + -1
	if aY != 0 {
		G = G + 4
		aQ = aY
		Y = ad
		Z = u
		aa = aa + 1
		aR = ac
		goto Y
	}
	if uint32(ad) <= uint32(h) {
		goto ag
	}
	i = h + 1
	goto b
O:
	r = b
	aD = z
	T = c
	aE = y
	goto P
j:
	i = a0
	goto b
Q:
	a0 = h + 1
	goto j
W:
	aO = C | 32
	goto X
Z:
	aS = 255
	if C&aS == D&aS {
		ab = 0
		goto i
	}
	if uint32((D+-65)&255) < 26 {
		goto ah
	}
	aT = D
ai:
	if aO&255 == aT&255 {
		goto aj
	}
	aU = 2
ak:
	ab = aU
	goto i
ah:
	aT = D | 32
	goto ai
aj:
	aU = 1
	goto ak
aa:
	aW = Z
	goto ab
ac:
	u = aX
	goto ad
ae:
	ad = u
	goto af
ag:
	aZ = F + 1
	if aZ != T {
		F = aZ
		goto V
	}
	a0 = u
	goto j
t:
	a2 = i
	goto u
v:
	a3 = g
	goto w
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
	e = d
	goto a
}
func Fn5272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, b, s, t, u, v, e, i, w, x, y, z, A, B, j int32
	var C, D, E, f, k, F, G, H, I, J, K, l, L, N, h, O int32
	var n, P, g, o, Q, R, S, T, U, V, p, W, q, X, d int32
	c = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch s + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, u, 16807173)
	a = m.M
	d = t
a:
	m.G0 = b + 64
	return d
b:
	d = 20199788
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	n = 16
	P = m.G0
	g = P - n
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + n
	o = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&o != 0 {
		goto f
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, T, 16925506)
	a = m.M
	p = S
g:
	m.G0 = g + 16
	if p == 0 {
		d = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(q+3764))) = X
	*(*int32)(unsafe.Add(a, uint32(q+3748))) = W
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 60
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 32
	k = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&k != 0 {
		goto h
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, I, 16925506)
	a = m.M
	l = H
i:
	m.G0 = f + 16
	if l == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(h+3780))) = O
	*(*int32)(unsafe.Add(a, uint32(h+3764))) = N
	*(*int32)(unsafe.Add(a, uint32(h+3748))) = L
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	i = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&i != 0 {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, z, 16925506)
	a = m.M
	j = y
k:
	m.G0 = e + 16
	if j == 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(C+3748))) = D
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	B = Fn4229(m, l1, l1+16, A, 16946204, e+12, 0)
	a = m.M
	j = B
	goto k
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4229(m, l1, l1+16, J, 16946202, f+12, 0)
	a = m.M
	l = K
	goto i
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	V = Fn4229(m, l1, l1+16, U, 16946203, g+12, 0)
	a = m.M
	p = V
	goto g
}
func Fn5368(m *base.Module, l0 int64) int32 {
	a := m.M
	var N, O, P, u, Q, d, o, e, v, c, w, x, y, z, p, A int32
	var b, q, f, R, B, g, S, T, C, r, h, U, D, V, W, X int32
	var s, i, Y, E, Z, F, j, G, H, I, J, K, aa, ab, ac, k int32
	var ad, t, l, ae, L int32
	var af, ag, ah, n int64
	_, _, _, _, _, _, _ = P, R, T, U, X, Y, ae
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	P = Fn4594(m, O, -1, 0)
	a = m.M
	u = -14
	Q = 0
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	if d == Q {
		k = u
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(d+8)))
	if af == l0 {
		v = N
		c = d
		goto b
	}
	o = d
c:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		k = u
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(e+8)))
	if ag != l0 {
		o = e
		goto c
	}
	v = o
	c = e
b:
	w = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto d
	}
	k = -23
a:
	ad = 0
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ae = base.B2i32(l == 1)
	if l == 1 {
		goto e
	}
	L = l
f:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(L)
	if l == 1 {
		goto g
	}
	Fn4610(m, t)
	a = m.M
g:
	return k
d:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	if y != 0 {
		k = 0
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if c != d {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = z
i:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ah = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[85])) = ah + -1
	A = c + 20
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	Fn2360(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[83]))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	R = base.B2i32(f == 1)
	if f == 1 {
		goto j
	}
	B = f
k:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(B)
	if f == 1 {
		goto l
	}
	Fn4610(m, q)
	a = m.M
l:
	g = b + 4
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = Fn4594(m, S, -1, 0)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = base.B2i32(h == 1)
	if h == 1 {
		goto m
	}
	D = h
n:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(D)
	if h == 1 {
		goto o
	}
	Fn4610(m, r)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V < 1 {
		goto p
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = Fn4594(m, W, -1, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Y = base.B2i32(i == 1)
	if i == 1 {
		goto r
	}
	E = i
s:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(E)
	if i == 1 {
		goto t
	}
	Fn4610(m, s)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < Z {
		goto q
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if F == 0 {
		goto u
	}
	j = F
v:
	G = j + 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	J = j + 8
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == I {
		goto w
	}
	aa = Fn4124(m)
	a = m.M
	ab = Fn4046(m, K)
	a = m.M
	if -1 < ab {
		goto x
	}
	Fn4126(m)
	a = m.M
x:
	Fn4104(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
w:
	Fn2360(m, j)
	a = m.M
	if H != 0 {
		j = H
		goto v
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5121(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn2360(m, b)
	a = m.M
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	goto i
j:
	B = p
	goto k
m:
	D = C
	goto n
r:
	E = 0
	goto s
e:
	L = ad
	goto f
}
func Fn5448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, i, j, x, ab, k, ac, p, ad, y, z, q, A, B, ae, r int32
	var af, C, ag, ah, ai, aj, s, ak, l, al, am, an, ao, d, D, E int32
	var ap, t, b, F, G, H, I, aq, J, c, K, L, N, O, u, P int32
	var ar, Q, as, R, h, at, au, e, f, v, av, g, S, n, T, U int32
	var V, W, X, w, Y, aw, Z, ax, aa int32
	_ = aj
	o = 0
	if o < l1 {
		goto j
	}
	i = o
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = 20436120
	ab = m.G0
	k = ab - 16
	m.G0 = k
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if ac&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if p == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ad == x {
		s = p
		goto d
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(j+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto c
	}
	q = y + 20
	A = z + -1
m:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if ae&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if r == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if af == x {
		s = r
		goto d
	}
e:
	C = A + -1
	if C != 0 {
		q = q + 4
		A = C
		goto m
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn4102(m, ai, 16924376, k)
	a = m.M
	s = ah
d:
	m.G0 = k + 16
	ak = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == 0 {
		goto f
	}
	al = base.I32_div_s(int32(2147483647), l)
	if i <= al {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = Fn1131(m, am)
	a = m.M
	return an
j:
	i = l1
	goto k
f:
	ao = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = l * i
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if -1 < d {
		goto n
	}
	Fn4146(m, 16962461, 807)
	a = m.M
	c = 0
g:
	if c == 0 {
		aa = o
		goto o
	}
	if d != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = c + -4
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ar&3
	Q = K + 3824
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
q:
	aa = c
o:
	return aa
n:
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ap = base.I32_div_s(int32(2147483647), E)
	if ap < d {
		goto a
	}
	t = 0
	b = Fn2623(m, ao, t)
	a = m.M
	if b == t {
		J = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	c = b
	goto g
h:
	c = J
	goto g
a:
	aq = Fn4136(m)
	a = m.M
	J = aq
	goto h
r:
	F = E * d
	if -1 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
t:
	G = Fn2361(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = G
	if G != 0 {
		goto s
	}
	goto u
p:
	R = 12
	h = *(*int32)(unsafe.Add(a, uint32(c+R)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	e = au * l
	f = e * i
	v = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if f == 0 {
		goto b
	}
	if e != 1 {
		goto v
	}
	if f == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	base.MemoryFill(m, h, av, f)
w:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	w = c + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	Y = c + -4
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aw&3
	Z = U + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = w
	goto q
b:
	goto w
v:
	if v == h {
		goto i
	}
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, h, v, e)
i:
	if f <= e {
		goto b
	}
	g = e
x:
	S = f - g
	if g < S {
		goto y
	}
	n = S
z:
	if n == 0 {
		goto A
	}
	base.MemoryCopy(m, h+g, h, n)
A:
	T = n + g
	if T < f {
		g = T
		goto x
	}
	goto b
y:
	n = g
	goto z
}
func Fn5473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, E, j, c, F, G, e, p, q, r, k, s, f, g, i, H int32
	var I, J, t, K, l, u, v, L, b, N, O, P, Q, R, S, T int32
	var w, U, x, y, z, V, A, n, B, W, C, X, h, D, Y, Z int32
	var aa, d int32
	_ = X
	o = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if E < 1 {
		goto c
	}
	j = 0
	c = j
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = *(*int32)(unsafe.Add(a, uint32(F+8)))
	e = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if e == 0 {
		d = j
		goto a
	}
	p = Fn2161(m, e, l1, 2)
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
	Fn2143(m, e)
	a = m.M
d:
	if p < 1 {
		goto i
	}
	k = 20199788
	s = c + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s < f {
		goto j
	}
	g = f
k:
	if c < f {
		goto l
	}
	i = f
m:
	if g == i {
		d = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if H < 1 {
		goto n
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, J, 16811542)
	a = m.M
	return I
a:
	return d
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aa, 16784619)
	a = m.M
	d = Z
	goto a
i:
	if p != 0 {
		d = j
		goto a
	}
	D = c + 1
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if D < Y {
		c = D
		goto h
	}
	goto c
j:
	g = s
	goto k
l:
	i = c
	goto m
n:
	t = g - i
	if t < 1 {
		d = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = l * (f - g)
	if u == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, v+l*i, v+l*g, u)
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = L - t
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if N < 1 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, P, 16811542)
	a = m.M
	h = -1
b:
	if h != -1 {
		d = k
		goto a
	}
	return 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Q < b {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+16 <= R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		h = 0
		goto b
	}
f:
	if b == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2364(m, T)
		a = m.M
		w = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = w
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		h = w
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(U+x)))
	z = 7
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < V {
		goto p
	}
	A = 3
q:
	n = b>>(uint(x)%32) + b + A
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y)*base.I64_extend_i32_u(n))>>32)) != 0 {
		goto g
	}
	B = n * y
	if B < 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = Fn2363(m, W, B)
	a = m.M
	if C != 0 {
		goto r
	}
g:
	X = Fn4136(m)
	a = m.M
	h = -1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = C
	h = 0
	goto b
p:
	A = z
	goto q
}
func Fn5546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, k, f, g, l, n, o, p, q, r, s, c, t, D, h, u int32
	var E, v, w, x, i, F, y, z, A, e, G, j, B, H, C, a int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d < 2501 {
		goto d
	}
	k = 1
	f = int32(uint32(d) >> (uint(k) % 32))
	g = f + k
	l = 0
e:
	n = 1
	o = l + n
	p = int32(uint32(g) >> (uint(n) % 32))
	if 3 < uint32(g) {
		g = p
		l = o
		goto e
	}
	q = p << (uint(o) % 32)
	r = int32(int64(q) + int64(int32(-2)))
	s = int32(uint32(d) >> 2)
	if r < s {
		goto c
	}
	c = r
f:
	t = 0
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, c)
	b = m.M
	if D != 0 {
		a = t
		goto a
	}
	h = c
g:
	if h&1 == 0 {
		goto h
	}
	u = h >> 1
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, u)
	b = m.M
	if E != 0 {
		a = t
		goto a
	}
	h = u
	goto g
a:
	return a
b:
	a = 0
	goto a
c:
	z = 20199788
	A = int32(int64(q) + int64(int32(-1)))
	if f <= A {
		a = z
		goto a
	}
	e = f + -1
i:
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	if G != 0 {
		goto b
	}
	j = e
j:
	if j&1 == 0 {
		goto k
	}
	B = j >> 1
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, B)
	b = m.M
	if H != 0 {
		goto b
	}
	j = B
	goto j
d:
	v = 20199788
	w = 1
	x = d >> (uint(w) % 32)
	if x < w {
		a = v
		goto a
	}
	i = x + 1
l:
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, i+-2)
	b = m.M
	if F != 0 {
		goto b
	}
	y = i + -1
	if y < 2 {
		a = v
		goto a
	}
	i = y
	goto l
h:
	if s < c {
		c = c + -1
		goto f
	}
	goto c
k:
	C = e + -1
	if C < A {
		a = z
		goto a
	}
	e = C
	goto i
}
func Fn5781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, ag, p, q, ah, ai, D, E, v, k, F, G, H, I, J int32
	var w, K, aj, L, ak, b, N, O, l, r, s, P, al, x, d, Q int32
	var R, y, z, am, an, e, ao, ap, aq, ar, as, g, S, at, T, n int32
	var A, i, au, B, U, V, c, t, av, aw, ax, ay, az, h, W, aA int32
	var X, o, C, j, aB, aC, u, Y, aD, Z, aa, ab, ac, ad, ae int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != 0 {
		goto k
	}
	b = 20310604
c:
	if b == 0 {
		return 0
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		goto l
	}
	return b
k:
	if !(-1 < f) {
		Fn4146(m, 16962061, 40)
		a = m.M
		b = 0
		goto c
	}
	if 20 < uint32(f) {
		goto m
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	p = ag + f<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	if q == af {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28]))) = ai + -1
	Fn2196(m, q)
	a = m.M
	v = q
n:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	k = v
o:
	F = f << 2
	if F == 0 {
		goto p
	}
	base.MemoryFill(m, k+16, int32(0), F)
p:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	w = k + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	K = k + -4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | aj&3
	L = G + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	b = k
	goto c
g:
	b = 0
	goto c
q:
	E = Fn4136(m)
	a = m.M
	if E != 0 {
		k = E
		goto o
	}
	goto g
f:
	D = Fn4221(m, 20217248, f)
	a = m.M
	if D != 0 {
		v = D
		goto n
	}
	goto g
m:
	if 536870907 < uint32(f) {
		goto q
	}
	goto f
l:
	l = N
	r = O
	s = 0
r:
	P = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if P == 0 {
		aa = s
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+4)))
	x = l + 8
	d = l1 + al
	Q = s
	R = P
	y = b + 16 + s<<2
t:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch am + -112 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l2, d, r)
	a = m.M
	u = aC
i:
	if u == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	Y = Q + 1
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = R + -1
	if Z != 0 {
		d = d + aD
		Q = Y
		R = Z
		y = y + 4
		goto t
	}
	aa = Y
s:
	ab = l + 16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		l = ab
		r = ac
		s = aa
		goto r
	}
	return b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto j
	}
	Fn2143(m, b)
	a = m.M
j:
	return 0
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if au != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if B != 0 {
		goto x
	}
	c = 0
y:
	t = d + 1
	if -1 < c {
		goto z
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, aw, 16908936)
	a = m.M
	j = av
a:
	u = j
	goto i
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if an != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < e {
		goto A
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, ap, 16908936)
	a = m.M
	i = ao
b:
	u = i
	goto i
A:
	if d == 0 {
		goto B
	}
	if e == 1 {
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		i = aq*24 + 20270004
		goto b
	}
B:
	if e == 0 {
		i = 20269984
		goto b
	}
	if !(uint32(e) < 2147483631) {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, as, 16930143)
		a = m.M
		i = ar
		goto b
	}
	g = Fn2371(m, e+17)
	a = m.M
	if g == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20155376
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = S + 1
D:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(at)
	n = g
E:
	if d == 0 {
		A = n
		goto d
	}
	if e == 0 {
		A = n
		goto d
	}
	base.MemoryCopy(m, n+16, d, e)
	i = n
	goto b
d:
	i = A
	goto b
C:
	T = Fn4136(m)
	a = m.M
	if T != 0 {
		n = T
		goto E
	}
	A = 0
	goto d
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U < B {
		goto F
	}
	V = B + -1
G:
	c = V
	goto y
F:
	V = U
	goto G
z:
	if t == 0 {
		goto H
	}
	if c == 1 {
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		j = ax*24 + 20270004
		goto a
	}
H:
	if c == 0 {
		j = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, az, 16930143)
		a = m.M
		j = ay
		goto a
	}
	h = Fn2371(m, c+17)
	a = m.M
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20155376
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = W + 1
J:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c+16))) = uint8(aA)
	o = h
K:
	if t == 0 {
		C = o
		goto e
	}
	if c == 0 {
		C = o
		goto e
	}
	base.MemoryCopy(m, o+16, t, c)
	j = o
	goto a
e:
	j = C
	goto a
I:
	X = Fn4136(m)
	a = m.M
	if X != 0 {
		o = X
		goto K
	}
	C = 0
	goto e
}
func Fn6142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, ai, aj, H, x, I, J, ak, al, K, L, b, N, am, O, P int32
	var Q, y, n, R, z, A, B, o, S, p, q, C, T, r, an, U int32
	var V, W, X, Y, ao, Z, ap, f, D, aa, aq, ab, c, ar, as, at int32
	var au, av, s, t, u, i, E, aw, g, h, ax, ay, d, v, e, j int32
	var F, az, aA, G, w, aB, ac, ad, l, k, aC, ae, af, ag int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU int64
	_, _, _, _ = aq, aA, aB, aC
	if l3 != 0 {
		goto k
	}
	if l4 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ah == 0 {
		goto b
	}
k:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aj, 16805622)
	a = m.M
	return ai
b:
	H = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if x&4 == H {
		L = I
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	ak = *(*int32)(unsafe.Add(a, uint32(J+16)))
	al = *(*int32)(unsafe.Add(a, uint32(J+12)))
	K = ak + al
	L = I + K<<2 + (K+3)&-4 + 4
l:
	b = Fn4220(m, L, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != H))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
m:
	Fn2196(m, b)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if am&4 == 0 {
		goto c
	}
	Fn1892(m, b, l1)
	a = m.M
c:
	if b == 0 {
		return 0
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if n == O {
		p = y
		q = n
		goto a
	}
	if n != y&255 {
		p = y
		q = n
		goto a
	}
	R = 1
	z = P + R
	A = Q + R
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if o == 0 {
		p = B
		q = o
		goto a
	}
	S = 1
	if o == B&255 {
		z = z + S
		A = A + S
		goto n
	}
	p = B
	q = o
a:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = C
	T = b + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = base.B2i32(q-p&255 == C)
	r = b + -8
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if an == C {
		goto o
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f = l0 + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D != 0 {
		goto q
	}
	aa = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aa)
	if D != 0 {
		aq = Fn4594(m, f, -1, 1)
		a = m.M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != 1 {
		goto s
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = Fn12726(m, 128, 1)
	a = m.M
	if s == 0 {
		goto t
	}
	base.MemoryCopy(m, s, as, int32(128))
	t = Fn12726(m, 16, 8)
	a = m.M
	if t == 0 {
		goto d
	}
	u = Fn12726(m, 16, 8)
	a = m.M
	if u != 0 {
		goto u
	}
	Fn12724(m, t)
	a = m.M
d:
	Fn12724(m, s)
	a = m.M
t:
	E = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E
	if E == 0 {
		goto e
	}
	G = 0
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aB = base.B2i32(w == 1)
	if w == 1 {
		goto w
	}
	ac = w
x:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ac)
	if w == 1 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ad&1 == 0 {
		goto h
	}
	l = ad
y:
	if l&2 == 0 {
		goto z
	}
	Fn4673(m, f, 1904, f)
	a = m.M
g:
	if G != 0 {
		goto A
	}
	return b
o:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	Y = b + -4
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | ao&3
	Z = U + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	goto p
q:
	aa = D
	goto r
e:
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = Fn1131(m, az)
	a = m.M
	G = 1
	goto f
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = Fn12726(m, 64, 1)
	a = m.M
	if d == 0 {
		goto B
	}
	aF = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	v = Fn12726(m, 16, 4)
	a = m.M
	if v == 0 {
		goto i
	}
	e = Fn12726(m, 16, 4)
	a = m.M
	if e != 0 {
		goto C
	}
	Fn12724(m, v)
	a = m.M
i:
	Fn12724(m, d)
	a = m.M
B:
	F = 0
D:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = F
	if F == 0 {
		goto e
	}
	G = 0
	goto f
u:
	base.MemoryCopy(m, u, at, int32(128))
	i = Fn12721(m, 24)
	a = m.M
	if i != 0 {
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = aD
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
		*(*int32)(unsafe.Add(a, uint32(i))) = ar&1<<16 | au<<8 | av
		E = i
		goto v
	}
	Fn12724(m, t)
	a = m.M
	Fn12724(m, u)
	a = m.M
	goto d
C:
	aN = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aU
	j = Fn12721(m, 24)
	a = m.M
	if j != 0 {
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = aE
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
		*(*int32)(unsafe.Add(a, uint32(j))) = aw&1<<16 | ax<<8 | ay
		F = j
		goto D
	}
	Fn12724(m, v)
	a = m.M
	Fn12724(m, e)
	a = m.M
	goto i
w:
	ac = 0
	goto x
h:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto h
z:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aC = base.B2i32(k == l&255)
	if k == l&255 {
		goto F
	}
	ae = k
G:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	if k == l&255 {
		goto g
	}
	if k&1 != 0 {
		l = k
		goto y
	}
	goto E
F:
	ae = 0
	goto G
A:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto j
	}
	Fn2143(m, b)
	a = m.M
j:
	return 0
}
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, i, j, B, C, k, l, b, n, D, o, p, q, r, d int32
	var E, s, t, u, v, w, F, x, G, H, I, f, y, J, c, K int32
	var L, z, A, g int32
	_ = L
	h = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e&4 == h {
		l = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	B = *(*int32)(unsafe.Add(a, uint32(j+16)))
	C = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = B + C
	l = i + k<<2 + (k+3)&-4 + 4
d:
	b = Fn4220(m, l, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != h))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	Fn2196(m, b)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if D&4 == 0 {
		goto c
	}
	Fn1892(m, b, l0)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 20199788
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = q + 1
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 20199788
	d = b + -8
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == r {
		goto i
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return g
a:
	g = 0
	goto b
j:
	if l2 == 0 {
		g = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if H != 20191392 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if I == 0 {
		g = b
		goto b
	}
k:
	f = Fn2361(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	if f == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		c = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
	J = *(*int32)(unsafe.Add(a, uint32(b+20)))
	c = J
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c + 16
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 17179869184
	return b
i:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	w = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | F&3
	x = s + 3824
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	goto j
l:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn1131(m, K)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn6386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, T, t, U, u, h, V, v, W, X, Y, i, Z, w, x, e int32
	var aa, j, y, z, o, A, B, ab, b, ac, k, ad, l, ae, C, n int32
	var af, p, c, D, E, F, G, q, H, I, J, r, K, L, ag, f int32
	var N, g, ah, O, P, Q, d, R, S int32
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if t == s {
		u = s
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = U
g:
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = 60
	W = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	X = *(*int32)(unsafe.Add(a, uint32(W+v)))
	if V != X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if Y == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+64)))
	if i == 0 {
		goto a
	}
	Z = 20199788
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
i:
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = x + 1
j:
	e = Fn2573(m, i, Z)
	a = m.M
	if e == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h+48)))
	j = Fn861(m, aa, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	if j == 0 {
		goto a
	}
	o = 20199788
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		d = o
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		d = o
		goto d
	}
	Fn2143(m, j)
	a = m.M
	d = o
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	return
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ab == 0 {
		goto a
	}
	if l1 != 0 {
		goto k
	}
	b = 17064835
l:
	if b&3 == 0 {
		c = b
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac != 0 {
		goto m
	}
	N = b - b
n:
	g = Fn3049(m, b, N, 0, 16798100, 0)
	a = m.M
	if g == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	O = Fn861(m, ah, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	if O == 0 {
		goto a
	}
	d = O
	goto d
k:
	b = l1
	goto l
c:
	N = f - b
	goto n
b:
	D = c + -5
	E = c + -4
o:
	F = 4
	G = D + F
	q = E + F
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = q
		goto o
	}
	J = G
	r = q
p:
	K = 1
	L = J + K
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag != 0 {
		J = L
		r = r + K
		goto p
	}
	f = L
	goto c
m:
	k = b + 1
	if k&3 == 0 {
		c = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		f = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		c = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		f = l
		goto c
	}
	C = 3
	n = b + C
	if n&C == 0 {
		c = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		f = n
		goto c
	}
	p = b + 4
	if p&3 != 0 {
		f = p
		goto c
	}
	c = p
	goto b
}
func Fn6588(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, o, h, p, l, q, g, Q, r, s, i, b, R, S, T, U int32
	var t, u, v, w, x, n, y, z, V, W, A, B, c, C, X, j int32
	var Y, D, E, F, G, H, Z, I, aa, J, K, ab, L, N, d, f int32
	var ac, O, P, e int32
	k = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = -1
	p = Fn2641(m, k, 20463460, k, l0, k)
	a = m.M
	if p == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	l = 0
	q = Fn2641(m, l, 20463480, l, l0, l)
	a = m.M
	if q == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = q
	g = Fn3051(m, 17004116)
	a = m.M
	Q = Fn4653(m, l0, 16888669, g)
	a = m.M
	if g == 0 {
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
	Fn2143(m, g)
	a = m.M
b:
	if Q < 0 {
		e = h
		goto a
	}
	i = 0
	b = Fn2641(m, i, 20463500, i, i, i)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	R = Fn2607(m, b)
	a = m.M
	if R != 0 {
		goto e
	}
	S = Fn2677(m, b)
	a = m.M
	if 0 <= S {
		goto e
	}
	t = -1
i:
	if -1 < t {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = -1
		goto a
	}
	v = -1
	w = u + v
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = v
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
a:
	return e
j:
	x = 0
	n = *(*int32)(unsafe.Add(a, uint32(b+84)))
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n&4 == x {
		B = y
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+444)))
	V = *(*int32)(unsafe.Add(a, uint32(z+16)))
	W = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = V + W
	B = y + A<<2 + (A+3)&-4 + 4
k:
	c = Fn4220(m, B, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != x))<<3)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
l:
	Fn2196(m, c)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if X&4 == 0 {
		goto f
	}
	Fn1892(m, c, b)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 3200
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 3201
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 17004076
	j = c + -8
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		goto m
	}
	Fn2140(m, c, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = Fn2618(m, b)
	a = m.M
	U = Fn4653(m, l0, T, b)
	a = m.M
	t = U
	goto i
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	ab = Fn4653(m, l0, 17003799, c)
	a = m.M
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	if 0 <= ab {
		goto n
	}
	return -1
m:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	H = c + -4
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | Z&3
	I = D + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	goto g
n:
	d = Fn4219(m, 20156548)
	a = m.M
	if d != 0 {
		goto o
	}
	f = 0
p:
	ac = Fn4653(m, l0, 16988842, f)
	a = m.M
	if f == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	e = ac >> 31
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 16988830
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 20463768
	f = d
	goto p
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, an, L, g, e, h, N, c, n, i, o, p, O, P, Q, q int32
	var R, ao, S, r, s, d, t, u, v, T, U, V, w, W, ap, X int32
	var x, y, aq, f, j, k, z, A, Y, Z, aa, B, ab, ar, ac, C int32
	var D, E, l, F, G, ad, ae, af, H, ag, as, ah, I, J, b, ai int32
	var aj, at, ak, au, av, al, am int32
	if l2 == 2 {
		goto m
	}
	K = 2
	an = Fn4244(m, 16784320, l2, K, K)
	a = m.M
	if an == 0 {
		return 0
	}
m:
	L = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(e+L)))
	N = 12
	c = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	n = *(*int32)(unsafe.Add(a, uint32(c+N)))
	if h == n {
		f = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == i {
		f = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if o != 0 {
		goto n
	}
	p = h
o:
	if p != i {
		goto p
	}
	s = 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s != 0 {
		f = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if t == d {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto q
	}
	v = t
r:
	if v != d {
		goto s
	}
	y = 1
i:
	if y == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = aq
b:
	j = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if j == f {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == k {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if z != 0 {
		goto t
	}
	A = j
u:
	if A != k {
		goto v
	}
	D = 1
j:
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if E == l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto w
	}
	G = E
x:
	if G != l {
		goto y
	}
	J = 1
k:
	if J == 0 {
		goto a
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if b == 0 {
		goto a
	}
	if b != g {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	am = 20199788
A:
	return am
d:
	s = r
	goto h
n:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if Q < 1 {
		r = P
		goto d
	}
	q = o + 16
	R = Q
B:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao == i {
		goto C
	}
	S = R + -1
	if S == 0 {
		r = P
		goto d
	}
	q = q + 4
	R = S
	goto B
D:
	r = base.B2i32(i == 20218840)
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if O != 0 {
		p = O
		goto o
	}
	goto D
C:
	s = 1
	goto h
e:
	y = x
	goto i
q:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if V < 1 {
		x = U
		goto e
	}
	w = u + 16
	W = V
E:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == d {
		goto F
	}
	X = W + -1
	if X == 0 {
		x = U
		goto e
	}
	w = w + 4
	W = X
	goto E
G:
	x = base.B2i32(d == 20218840)
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if T != 0 {
		v = T
		goto r
	}
	goto G
F:
	y = 1
	goto i
f:
	D = C
	goto j
t:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aa < 1 {
		C = Z
		goto f
	}
	B = z + 16
	ab = aa
H:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if ar == k {
		goto I
	}
	ac = ab + -1
	if ac == 0 {
		C = Z
		goto f
	}
	B = B + 4
	ab = ac
	goto H
J:
	C = base.B2i32(k == 20218840)
	goto f
v:
	Y = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if Y != 0 {
		A = Y
		goto u
	}
	goto J
I:
	D = 1
	goto j
g:
	J = I
	goto k
w:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if af < 1 {
		I = ae
		goto g
	}
	H = F + 16
	ag = af
K:
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as == l {
		goto L
	}
	ah = ag + -1
	if ah == 0 {
		I = ae
		goto g
	}
	H = H + 4
	ag = ah
	goto K
M:
	I = base.B2i32(l == 20218840)
	goto g
y:
	ad = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if ad != 0 {
		G = ad
		goto x
	}
	goto M
L:
	J = 1
	goto k
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+57))))
	if at == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ak == 20214736 {
		goto l
	}
	au = Fn2626(m, ak, 20214736)
	a = m.M
	if au != 0 {
		goto l
	}
	Fn4146(m, 16961785, 3086)
	a = m.M
	al = -1
N:
	if al < 0 {
		am = 0
		goto A
	}
	goto a
l:
	av = Fn2467(m, b, g)
	a = m.M
	al = av
	goto N
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, g, u, d, h, b, i, j, k, v, c, w, x, y, z, A int32
	var l, B, C, n, D, o, p, e, q, r, E, s, f int32
	t = m.G0
	g = t - 16
	m.G0 = g
	if l4 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	h = u
c:
	b = 0
	i = Fn4243(m, l2, l3, b, l4, 20467284, b, 1, b, b, g+12)
	a = m.M
	if i == b {
		f = b
		goto a
	}
	j = i
	k = h
f:
	if l3 == 0-k {
		c = 20199788
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	c = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w != 0 {
		goto h
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4115(m, y, 17017778)
	a = m.M
	f = x
a:
	m.G0 = g + 16
	return f
e:
	d = 0
	if l2 == d {
		h = d
		goto c
	}
	if uint32(l3) < 2 {
		j = l2
		k = d
		goto f
	}
	h = d
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	l = l0 + 58
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = B & 254
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(C)
	n = l0 + 52
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != 0 {
		f = 20151784
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
d:
	p = l0 + 40
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	E = Fn6694(m, A, l0)
	a = m.M
	if E == -1 {
		goto i
	}
	s = 20151768
j:
	f = s
	goto a
i:
	s = 0
	goto j
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, o, I, J, K, aL, aM, t, aN, aO, aP, y, z, c, aQ int32
	var g, L, p, aR, N, aS, u, aT, aU, q, A, O, aV, aW, aX, aY int32
	var aZ, a0, B, C, a1, a2, v, P, a3, e, a4, Q, R, S, T, a5 int32
	var U, a6, V, a7, W, X, a8, a9, ba, bb, bc, bd, be, Y, bf, Z int32
	var aa, ab, ac, ad, D, bg, ae, bh, af, E, d, bi, h, ag, r, bj int32
	var ah, bk, w, bl, bm, s, F, ai, bn, bo, bp, bq, br, bs, G, H int32
	var bt, bu, x, aj, bv, f, bw, ak, al, am, an, bx, ao, by, ap, bz int32
	var aq, ar, bA, bB, bC, bD, bE, bF, bG, as, bH, at, au, av, aw, ax int32
	var i int32
	var j, bI, bJ, bK, bL, ay, l, az, aA, aB, aC, aD, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, k, bW, bX, bY, bZ, aE, n, aF, aG, aH int64
	var aI, aJ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	_, _ = a2, bu
	aK = m.G0
	b = aK - 160
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		K = l1
		goto q
	}
f:
	o = 0
	I = 1
	J = Fn4243(m, l1, l2, o, l3, 20472136, I, I, o, o, b+12)
	a = m.M
	if J == o {
		i = o
		goto c
	}
	K = J
q:
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = m.G0
	t = aM - 16
	m.G0 = t
	aN = Fn1652(m, aL, t+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aO == 0 {
		y = aN
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, aP, 16791302)
	a = m.M
	y = -1
r:
	m.G0 = t + 16
	if y == -1 {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4763(m, z)
	a = m.M
	c = b + 16
	aQ = m.G0
	g = aQ - 64
	m.G0 = g
	L = Fn12347(m, y, g)
	a = m.M
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	u = -1
g:
	m.G0 = g + 64
	if z != 0 {
		goto v
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 160
	return i
s:
	D = 0
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if ae == D {
		af = D
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bh
w:
	if af != 0 {
		i = D
		goto c
	}
x:
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4763(m, E)
	a = m.M
	d = b + 16
	bi = m.G0
	h = bi - 64
	m.G0 = h
	ag = Fn12347(m, -1, h)
	a = m.M
	if ag == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = ag
	w = -1
h:
	m.G0 = h + 64
	if E != 0 {
		goto z
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if u == 0 {
		goto A
	}
	C = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[88]))
	a2 = Fn4138(m, a1, C, C)
	a = m.M
	i = C
	goto c
B:
	i = 0
	goto c
u:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	bI = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	bL = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bL
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	ay = *(*int64)(unsafe.Add(a, uint32(g)+56))
	l = 1000000000
	az = base.I64_div_u_s(ay, l)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+48))
	aB = base.I64_div_u_s(aA, l)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+40))
	aD = base.I64_div_u_s(aC, l)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aD
	bM = aC - aD*l
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(bM)
	bN = aA - aB*l
	*(*uint32)(unsafe.Add(a, uint32(c)+96)) = uint32(bN)
	bO = ay - az*l
	*(*uint32)(unsafe.Add(a, uint32(c)+112)) = uint32(bO)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = j
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	N = (aR + -2) & 255
	if 5 < uint32(N) {
		u = p
		goto g
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[89]))))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aS
	u = p
	goto g
C:
	if u == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	if aT != 27 {
		goto i
	}
	aU = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	A = q + 12
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if O&16 == aU {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aV & -17
	Fn4218(m, q)
	a = m.M
D:
	if O&8 == 0 {
		goto j
	}
	aW = Fn4281(m, q)
	a = m.M
	if 0 <= aW {
		goto j
	}
	B = -1
k:
	if B == 0 {
		goto t
	}
	goto B
v:
	Fn4780(m, z)
	a = m.M
	goto C
j:
	aX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aY = Fn4828(m)
	a = m.M
	if aY == 0 {
		goto l
	}
	aZ = Fn4808(m)
	a = m.M
	if aX != aZ {
		goto l
	}
	a0 = Fn6923(m, q)
	a = m.M
	if !(0 <= a0) {
		B = -1
		goto k
	}
l:
	B = 0
	goto k
A:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(v+P)))
	e = Fn2538(m, a3)
	a = m.M
	if e == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	Q = Fn1647(m, a4)
	a = m.M
	if Q == 0 {
		goto a
	}
	R = 0
	Fn2539(m, e, R, Q)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b+24)))
	S = Fn1649(m, bP)
	a = m.M
	if S == R {
		goto a
	}
	Fn2539(m, e, 1, S)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b+P)))
	T = Fn1649(m, bQ)
	a = m.M
	if T == 0 {
		goto a
	}
	Fn2539(m, e, 2, T)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	U = Fn1647(m, a5)
	a = m.M
	if U == 0 {
		goto a
	}
	Fn2539(m, e, 3, U)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	V = Fn6803(m, a6)
	a = m.M
	if V == 0 {
		goto a
	}
	Fn2539(m, e, 4, V)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	W = Fn6804(m, a7)
	a = m.M
	if W == 0 {
		goto a
	}
	Fn2539(m, e, 5, W)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b+64)))
	X = Fn1668(m, bR)
	a = m.M
	if X == 0 {
		goto a
	}
	Fn2539(m, e, 6, X)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bS = *(*int64)(unsafe.Add(a, uint32(b+88)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bb = Fn6887(m, v, e, 7, 10, 13, bS, ba)
	a = m.M
	if bb < 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b+104)))
	bc = Fn6887(m, v, e, 8, 11, 14, bT, a9)
	a = m.M
	if bc < 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b+120)))
	bd = Fn6887(m, v, e, 9, 12, 15, bU, a8)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+72)))
	Y = Fn1647(m, be)
	a = m.M
	if Y == 0 {
		goto a
	}
	Fn2539(m, e, 16, Y)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b+80)))
	Z = Fn1647(m, bf)
	a = m.M
	if Z == 0 {
		goto a
	}
	Fn2539(m, e, 17, Z)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b+56)))
	aa = Fn1649(m, bV)
	a = m.M
	if aa == 0 {
		goto a
	}
	Fn2539(m, e, 18, aa)
	a = m.M
	ad = e
E:
	i = ad
	goto c
d:
	ad = 0
	goto E
a:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
	goto d
m:
	if w == 0 {
		goto F
	}
	H = 0
	bt = *(*int32)(unsafe.Add(a, _consts[88]))
	bu = Fn4138(m, bt, H, H)
	a = m.M
	i = H
	goto c
G:
	i = 0
	goto c
y:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	bW = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bY
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = k
	bZ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = k
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = r
	aE = *(*int64)(unsafe.Add(a, uint32(h)+56))
	n = 1000000000
	aF = base.I64_div_u_s(aE, n)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(h)+48))
	aH = base.I64_div_u_s(aG, n)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(h)+40))
	aJ = base.I64_div_u_s(aI, n)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aJ
	b0 = aI - aJ*n
	*(*uint32)(unsafe.Add(a, uint32(d)+80)) = uint32(b0)
	b1 = aG - aH*n
	*(*uint32)(unsafe.Add(a, uint32(d)+96)) = uint32(b1)
	b2 = aE - aF*n
	*(*uint32)(unsafe.Add(a, uint32(d)+112)) = uint32(b2)
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = k
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	ah = (bj + -2) & 255
	if 5 < uint32(ah) {
		w = r
		goto h
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[89]))))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bk
	w = r
	goto h
H:
	if w == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	if bl != 27 {
		goto m
	}
	bm = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	F = s + 12
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if ai&16 == bm {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bn & -17
	Fn4218(m, s)
	a = m.M
I:
	if ai&8 == 0 {
		goto n
	}
	bo = Fn4281(m, s)
	a = m.M
	if 0 <= bo {
		goto n
	}
	G = -1
o:
	if G == 0 {
		goto x
	}
	goto G
z:
	Fn4780(m, E)
	a = m.M
	goto H
n:
	bp = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bq = Fn4828(m)
	a = m.M
	if bq == 0 {
		goto p
	}
	br = Fn4808(m)
	a = m.M
	if bp != br {
		goto p
	}
	bs = Fn6923(m, s)
	a = m.M
	if !(0 <= bs) {
		G = -1
		goto o
	}
p:
	G = 0
	goto o
F:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = 16
	bv = *(*int32)(unsafe.Add(a, uint32(x+aj)))
	f = Fn2538(m, bv)
	a = m.M
	if f == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ak = Fn1647(m, bw)
	a = m.M
	if ak == 0 {
		goto b
	}
	al = 0
	Fn2539(m, f, al, ak)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	am = Fn1649(m, b3)
	a = m.M
	if am == al {
		goto b
	}
	Fn2539(m, f, 1, am)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	an = Fn1649(m, b4)
	a = m.M
	if an == 0 {
		goto b
	}
	Fn2539(m, f, 2, an)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ao = Fn1647(m, bx)
	a = m.M
	if ao == 0 {
		goto b
	}
	Fn2539(m, f, 3, ao)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ap = Fn6803(m, by)
	a = m.M
	if ap == 0 {
		goto b
	}
	Fn2539(m, f, 4, ap)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aq = Fn6804(m, bz)
	a = m.M
	if aq == 0 {
		goto b
	}
	Fn2539(m, f, 5, aq)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b+64)))
	ar = Fn1668(m, b5)
	a = m.M
	if ar == 0 {
		goto b
	}
	Fn2539(m, f, 6, ar)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b+128)))
	bB = *(*int32)(unsafe.Add(a, uint32(b+112)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b+88)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bD = Fn6887(m, x, f, 7, 10, 13, b6, bC)
	a = m.M
	if bD < 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b+104)))
	bE = Fn6887(m, x, f, 8, 11, 14, b7, bB)
	a = m.M
	if bE < 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b+120)))
	bF = Fn6887(m, x, f, 9, 12, 15, b8, bA)
	a = m.M
	if bF < 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+72)))
	as = Fn1647(m, bG)
	a = m.M
	if as == 0 {
		goto b
	}
	Fn2539(m, f, 16, as)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b+80)))
	at = Fn1647(m, bH)
	a = m.M
	if at == 0 {
		goto b
	}
	Fn2539(m, f, 17, at)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	au = Fn1649(m, b9)
	a = m.M
	if au == 0 {
		goto b
	}
	Fn2539(m, f, 18, au)
	a = m.M
	ax = f
J:
	i = ax
	goto c
e:
	ax = 0
	goto J
b:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto e
	}
	Fn2143(m, f)
	a = m.M
	goto e
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, am, b, D, an, E, u, v, F, G, c, ao, ap, aq, i, ar int32
	var as, at, au, H, av, aw, ax, ay, az, aA, q, I, J, e, aB, aC int32
	var K, aD, L, N, w, n, O, x, y, P, Q, d, aE, aF, aG, j int32
	var aH, aI, aJ, aK, R, aL, aM, aN, aO, aP, aQ, r, S, T, f, aR int32
	var aS, U, aT, V, W, z, o, X, Y, g, Z, aa, aU, ab, aV, aW int32
	var aX, aY, ac, A, aZ, a0, ad, ae, k, a1, af, p, ag, a2, ah, a3 int32
	var B, C, a4, a5, h, s, ai, aj, t, ak, al int32
	_ = a5
	l = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l2 == 2 {
		goto p
	}
	D = 2
	an = Fn4244(m, 16786445, l2, D, D)
	a = m.M
	if an == 0 {
		h = l
		goto a
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = b + 12
	if E != 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	if G != 0 {
		goto h
	}
	Fn2143(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	n = 1
b:
	if n == 0 {
		h = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = b + 8
	if O != 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	if Q != 0 {
		goto i
	}
	Fn2143(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	o = 1
c:
	if o == 0 {
		h = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Y + 16
	Z = 61
	aa = Fn12677(m, g, Z)
	a = m.M
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aU == Z {
		goto s
	}
	ab = 0
t:
	if ab == 0 {
		goto u
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aW, 16923489)
	a = m.M
	h = aV
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto d
	}
	Fn2143(m, s)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto e
	}
	Fn2143(m, t)
	a = m.M
e:
	m.G0 = b + 16
	return h
q:
	c = Fn6805(m, E)
	a = m.M
	if c == 0 {
		n = 0
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&8 == 0 {
		goto v
	}
	e = c
w:
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aC = Fn12684(m, e+16)
	a = m.M
	if aB == aC {
		goto x
	}
	K = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aD, 16913726)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		w = K
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		w = K
		goto f
	}
	Fn2143(m, e)
	a = m.M
	n = 0
	goto b
v:
	aq = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	if ar == aq {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	au = Fn3091(m, c, as, at)
	a = m.M
	q = au
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	Fn2143(m, c)
	a = m.M
k:
	if q != 0 {
		e = q
		goto w
	}
	n = 0
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	if H != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
		aw = Fn3092(m, c, H, av)
		a = m.M
		q = aw
		goto j
	}
	ax = Fn4788(m, i)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	az = Fn3093(m, ay)
	a = m.M
	aA = Fn3089(m, c, az, 0)
	a = m.M
	q = aA
	goto j
f:
	n = w
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	w = 131072
	goto f
r:
	d = Fn6805(m, O)
	a = m.M
	if d == 0 {
		o = 0
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&8 == 0 {
		goto z
	}
	f = d
A:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aS = Fn12684(m, f+16)
	a = m.M
	if aR == aS {
		goto B
	}
	U = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aT, 16913726)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		z = U
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		z = U
		goto g
	}
	Fn2143(m, f)
	a = m.M
	o = 0
	goto c
z:
	aG = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if aH == aG {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	aK = Fn3091(m, d, aI, aJ)
	a = m.M
	r = aK
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	Fn2143(m, d)
	a = m.M
m:
	if r != 0 {
		f = r
		goto A
	}
	o = 0
	goto c
C:
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if R != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
		aM = Fn3092(m, d, R, aL)
		a = m.M
		r = aM
		goto l
	}
	aN = Fn4788(m, j)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN+76)))
	aP = Fn3093(m, aO)
	a = m.M
	aQ = Fn3089(m, d, aP, 0)
	a = m.M
	r = aQ
	goto l
g:
	o = z
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	z = 131072
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	aX = 0
	aY = m.G0
	ac = 16
	A = aY - ac
	m.G0 = A
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	a0 = Fn5017(m, aZ, 16786442, 16985915, b)
	a = m.M
	m.G0 = A + ac
	if a0 < 0 {
		h = aX
		goto a
	}
	ad = X + 16
	if g == 0 {
		goto n
	}
	ae = Fn12677(m, g, 61)
	a = m.M
	if ae == g {
		goto n
	}
	k = ae - g
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	if a1 == 0 {
		goto D
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	B = -1
o:
	if B != 0 {
		goto E
	}
	h = 20199788
	goto a
s:
	ab = aa
	goto t
E:
	C = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[88]))
	a5 = Fn4138(m, a4, C, C)
	a = m.M
	h = C
	goto a
D:
	af = Fn12684(m, ad)
	a = m.M
	p = Fn12721(m, k+af+2)
	a = m.M
	if p == 0 {
		B = -1
		goto o
	}
	if k == 0 {
		goto F
	}
	base.MemoryCopy(m, p, g, k)
F:
	ag = p + k
	a2 = 61
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(a2)
	ah = af + 1
	if ah == 0 {
		goto G
	}
	base.MemoryCopy(m, ag+1, ad, ah)
G:
	a3 = Fn12453(m, p, k, p)
	a = m.M
	B = a3
	goto o
}
func Fn7008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, c, u, v, w, n, x, o, f, g, y, h int32
	var i, j, z, d, A, k, p, B, l, C, D, E, F, G, e int32
	_, _ = x, G
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&16 != 0 {
		goto c
	}
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20199788 {
		goto d
	}
	n = 16921210
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16802756
	x = Fn4102(m, u, 16849158, c)
	a = m.M
	m.G0 = c + 16
	e = 0
a:
	m.G0 = b + 48
	return e
c:
	o = Fn3113(m, l1, b+44)
	a = m.M
	if o == 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 10 < uint32(g) {
		goto b
	}
	if int32(1)<<(uint(g)%32)&1408 == 0 {
		goto b
	}
	y = Fn7009(m, o, g, b+40, b+36, b+32)
	a = m.M
	if y < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l0 != 20476976 {
		goto f
	}
	z = Fn6952(m, j, i, h, 20476976)
	a = m.M
	e = z
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	n = w
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn4102(m, F, 16984627, b)
	a = m.M
	e = E
	goto a
f:
	if l0 == 20479068 {
		d = 0
		A = Fn6953(m, j, i, h, d, d, d, d, 20199788, d, 20479068)
		a = m.M
		e = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = 16
	p = b + k
	B = m.G0
	l = B - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = Fn867(m, C, l0, 16899128, p)
	a = m.M
	m.G0 = l + k
	e = D
	goto a
}
func Fn7121(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, b, ai, h, aj, ak, C, al, D, q, am, c, r, s, an, d int32
	var t, ao, ap, aq, E, F, e, ar, G, H, as, I, at, J, K, au int32
	var L, N, O, av, g, P, Q, R, i, j, u, f, v, S, aw, T int32
	var ax, ay, k, w, l, n, o, U, V, x, W, X, Y, Z, aa, az int32
	var aA, y, aB, aC, aD, ab, ac, aE, z, A, aF, ad, B, aG, aH, ae int32
	var p, af, ag int32
	_ = au
	ah = m.G0
	b = ah - 16
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn7122(m, ai)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if h != 0 {
		goto q
	}
	Fn4733(m, 16797927, 16867061)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	C = ak + 88
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	if D != 0 {
		c = D
		goto i
	}
	q = Fn1775(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))) = q
	if q != 0 {
		c = q
		goto i
	}
	Fn4126(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	c = am
i:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = 20286676
	s = b + 12
	an = m.G0
	d = an - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t == 20194384 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if ao&536870912 != 0 {
		goto b
	}
	ap = Fn2626(m, t, 20194384)
	a = m.M
	if ap != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
j:
	m.G0 = d + 16
	if u <= -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto c
	}
	if f == 20199788 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	v = b + 8
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn4146(m, 16961975, 983)
	a = m.M
	n = -1
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	Fn2143(m, o)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X != 0 {
		goto l
	}
	Fn2143(m, x)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n < 0 {
		goto s
	}
	if Y == l0 {
		goto c
	}
s:
	if Y == l0 {
		goto t
	}
	Z = 3
u:
	if -1 < n {
		goto v
	}
	aa = 2
w:
	switch aa {
	default:
	case 1:
		goto x
	case 2:
		goto a
	case 3:
		goto m
	}
c:
	az = 20286676
	aA = 20199788
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aB&32 != 0 {
		goto y
	}
	if y == 20194384 {
		goto z
	}
	aC = Fn2626(m, y, 20194384)
	a = m.M
	if aC == 0 {
		goto A
	}
z:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aD, 16792923)
	a = m.M
	z = -1
n:
	if -1 < z {
		goto m
	}
a:
	A = 0
	aF = m.G0
	ad = 16
	B = aF - ad
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	Fn4119(m, 16924501, A, A)
	a = m.M
	m.G0 = B + ad
m:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = aH + 88
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = al
	if p == aG {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	Fn2143(m, p)
	a = m.M
e:
	m.G0 = b + 16
	return 0
x:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = *(*int32)(unsafe.Add(a, _consts[95]))
	if aq != 20226624 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, _consts[96]))
	if E != -1 {
		O = E
		goto o
	}
B:
	F = Fn2164(m, r)
	a = m.M
	if F != -1 {
		O = F
		goto o
	}
	e = Fn4124(m)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if ar == G {
		goto C
	}
	Fn4104(m, e)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto j
o:
	av = Fn1780(m, c, r, O, d+12)
	a = m.M
	if av != -3 {
		goto D
	}
	i = 0
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	u = j
	goto j
C:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if H != 20194384 {
		goto E
	}
	J = 17038132
	K = G
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	au = Fn4102(m, K, J, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto f
	}
	Fn2143(m, e)
	a = m.M
	goto f
E:
	as = Fn2626(m, H, 20194384)
	a = m.M
	if as != 0 {
		goto G
	}
	I = 17038173
H:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I
	K = at
	goto F
G:
	I = 17038132
	goto H
D:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		P = 0
		i = P
		j = P
		goto g
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		i = g
		j = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	i = g
	j = Q
	goto g
r:
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if S == 20229336 {
		goto h
	}
	aw = Fn2626(m, S, 20229336)
	a = m.M
	if aw != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if T == 20229792 {
		goto h
	}
	if T != 20230004 {
		ax = 0
		*(*int32)(unsafe.Add(a, uint32(v))) = ax
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, ay, 16907211)
		a = m.M
		n = -1
		goto k
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if k == 20199788 {
		l = 0
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w < 1 {
		l = 0
		goto p
	}
	if 1073741823 < uint32(w) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
I:
	l = k
p:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	n = base.B2i32(l != 0)
	goto k
t:
	Z = 0
	goto u
v:
	aa = Z
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ac + 1
K:
	aE = Fn1791(m, c, az, aA)
	a = m.M
	z = aE
	goto n
A:
	Fn4146(m, 16961811, 2799)
	a = m.M
	z = -1
	goto n
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, ac, b, ad, F, ae, af, i, ag, ah, c, ai, p, aj, q, ak int32
	var G, r, al, w, f, H, I, J, K, x, L, N, O, y, P, Q int32
	var am, j, R, an, ao, ap, e, aq, ar, as, S, at, s, k, T, U int32
	var V, z, l, W, n, X, au, A, av, B, g, Y, Z, aw, aa, C int32
	var t, ax, ab, D, ay, d, u, az, aA, aB, v, h, aC int32
	var o int64
	_ = at
	E = 0
	ac = m.G0
	b = ac - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	if uint32(l2+-1) < 2 {
		goto i
	}
	ad = Fn4244(m, 16935634, l2, 1, 2)
	a = m.M
	if ad == 0 {
		h = E
		goto a
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn515(m, ae, b+16, F)
	a = m.M
	if af != 0 {
		h = F
		goto a
	}
	if l2 < 2 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 20199788 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&16 == 0 {
		goto j
	}
	c = Fn3113(m, i, b+12)
	a = m.M
	if c == 0 {
		goto k
	}
	if c&3 == 0 {
		f = c
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != 0 {
		goto l
	}
	R = c - c
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == an {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ao, 16868217)
	a = m.M
k:
	h = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 0 {
		goto n
	}
	Fn514(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch k {
	case 0:
		C = 20276568
		goto e
	case 1:
		goto o
	default:
	}
	z = s + k
	l = s
p:
	W = 127
	if uint32(z) <= uint32(l) {
		B = W
		goto g
	}
	if l&3 == 0 {
		goto q
	}
	A = l
r:
	av = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -1 < av {
		l = A + 1
		goto p
	}
s:
	B = 255
g:
	g = Fn3041(m, k, B)
	a = m.M
	if g != 0 {
		goto t
	}
	t = 0
h:
	if t == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ab = 16891808
	D = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	u = Fn4647(m, ab, D)
	a = m.M
	if u < D {
		v = D
		goto f
	}
	if u != 0 {
		goto u
	}
	v = 20199788
f:
	m.G0 = d + 16
	h = v
	goto a
j:
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 20199788 {
		goto v
	}
	S = 16921210
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935634
	at = Fn4102(m, aq, 16849158, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
c:
	R = j - c
	goto m
b:
	H = f + -5
	I = f + -4
x:
	J = 4
	K = H + J
	x = I + J
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = x
		goto x
	}
	O = K
	y = x
y:
	P = 1
	Q = O + P
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if am != 0 {
		O = Q
		y = y + P
		goto y
	}
	j = Q
	goto c
l:
	p = c + 1
	if p&3 == 0 {
		f = p
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj == 0 {
		j = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		f = q
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ak == 0 {
		j = q
		goto c
	}
	G = 3
	r = c + G
	if r&G == 0 {
		f = r
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if al == 0 {
		j = r
		goto c
	}
	w = c + 4
	if w&3 != 0 {
		j = w
		goto c
	}
	f = w
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, uint32(i+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	S = as
	goto w
e:
	t = C
	goto h
o:
	T = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	U = T & 255
	if T < 0 {
		goto z
	}
	V = U*24 + 20303428
A:
	t = V
	goto h
z:
	V = U<<5 + 20302404
	goto A
q:
	n = l
B:
	X = n + 4
	if uint32(z) < uint32(X) {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au&-2139062144 == 0 {
		n = X
		goto B
	}
	goto s
C:
	if n == z {
		B = W
		goto g
	}
	A = n
	goto r
t:
	Y = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Y&32 == 0 {
		goto D
	}
	if Y&64 != 0 {
		goto E
	}
	Z = 28
F:
	aa = g + Z
G:
	if k == 0 {
		C = g
		goto e
	}
	base.MemoryCopy(m, aa, s, k)
	C = g
	goto e
D:
	aw = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aa = aw
	goto G
E:
	Z = 20
	goto F
u:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	if u == 1 {
		aA = Fn4648(m, d+8, d+4)
		a = m.M
		v = aA
		goto f
	}
	aB = Fn4649(m, d+8, d+4, 0, u)
	a = m.M
	v = aB
	goto f
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, N, b, O, w, P, Q, x, h, R, S, c, T, k, U, l int32
	var V, y, n, W, q, f, z, A, B, C, r, D, E, F, s, G int32
	var H, X, i, I, Y, Z, aa, e, ab, ac, ad, J, ae, t, af, ag int32
	var K, ah, L, u, ai, d, o, aj, ak, al, p, g, am int32
	var j int64
	_ = ae
	v = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4244(m, 16935473, l2, 1, 2)
	a = m.M
	if O == 0 {
		g = v
		goto a
	}
f:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn515(m, P, b+16, w)
	a = m.M
	if Q != 0 {
		g = w
		goto a
	}
	x = 0
	if l2 < 2 {
		t = x
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20199788 {
		t = 0
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&16 == 0 {
		goto g
	}
	c = Fn3113(m, h, b+12)
	a = m.M
	if c == 0 {
		goto h
	}
	if c&3 == 0 {
		f = c
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 0 {
		goto i
	}
	I = c - c
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == Y {
		t = c
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, Z, 16868217)
	a = m.M
h:
	g = 0
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto k
	}
	Fn514(m, b+16)
	a = m.M
k:
	m.G0 = b + 64
	return g
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = Fn3081(m, af, ag, t)
	a = m.M
	if K == 0 {
		g = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	L = 16891808
	u = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	o = Fn4647(m, L, u)
	a = m.M
	if o < u {
		p = u
		goto e
	}
	if o != 0 {
		goto l
	}
	p = 20199788
e:
	m.G0 = d + 16
	g = p
	goto a
g:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 20199788 {
		goto m
	}
	J = 16921210
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935473
	ae = Fn4102(m, ab, 16849158, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto a
c:
	I = i - c
	goto j
b:
	z = f + -5
	A = f + -4
o:
	B = 4
	C = z + B
	r = A + B
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = r
		goto o
	}
	F = C
	s = r
p:
	G = 1
	H = F + G
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X != 0 {
		F = H
		s = s + G
		goto p
	}
	i = H
	goto c
i:
	k = c + 1
	if k&3 == 0 {
		f = k
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if V == 0 {
		i = l
		goto c
	}
	y = 3
	n = c + y
	if n&y == 0 {
		f = n
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	f = q
	goto b
m:
	ac = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	J = ad
	goto n
l:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	if o == 1 {
		ak = Fn4648(m, d+8, d+4)
		a = m.M
		p = ak
		goto e
	}
	al = Fn4649(m, d+8, d+4, 0, o)
	a = m.M
	p = al
	goto e
}
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, N, b, i, s, t, u, v, O, P, w, Q, R, S, T, U int32
	var V, W, X, x, y, z, Y, Z, p, A, aa, ab, ac, B, c, ad int32
	var ae, C, af, D, j, E, F, ag, k, l, ah, ai, f, aj, G, n int32
	var H, I, e, ak, J, K, q, r, L, g, d, al int32
	var h int64
	_, _, _ = ac, aj, ak
	o = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	if l2 == o {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		u = l2
		goto g
	}
d:
	i = 0
	s = 1
	t = Fn4243(m, l2, l3, i, l4, 20485116, s, s, i, i, b+60)
	a = m.M
	if t == i {
		d = o
		goto a
	}
	u = t
g:
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = Fn515(m, O, b+16, v)
	a = m.M
	if P != 0 {
		d = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < w {
		goto h
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, R, 16926888)
	a = m.M
	d = Q
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al == 0 {
		goto i
	}
	Fn514(m, b+16)
	a = m.M
i:
	m.G0 = b + 64
	return d
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if S&4 == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		U = *(*int32)(unsafe.Add(a, uint32(T+12)))
		V = *(*int32)(unsafe.Add(a, uint32(U+4)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16902426
		W = Fn4102(m, V, 16859696, b)
		a = m.M
		d = W
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto j
	}
	z = y
e:
	Y = Fn4271(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	p = Fn12335(m, w, X, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4272(m, Y)
	a = m.M
	if -1 < p {
		goto f
	}
	if A != 27 {
		goto f
	}
	aa = Fn6922(m)
	a = m.M
	if aa == 0 {
		goto e
	}
	B = 27
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	c = -1
l:
	if -1 < c {
		goto m
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae != 6 {
		d = ad
		goto a
	}
	C = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	D = af + 88
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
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
	Fn2143(m, j)
	a = m.M
c:
	d = 20199788
	goto a
m:
	if 1029 < uint32(c+5) {
		goto n
	}
	g = c<<4 + 20253584
b:
	d = g
	goto a
j:
	z = x
	goto e
f:
	if -1 < p {
		c = p
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
	ac = Fn4140(m, ab)
	a = m.M
	B = A
	goto k
n:
	if 2147483646 < uint32(c+1073741823) {
		goto o
	}
	ag = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == ag {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = ai + -1
	Fn2196(m, l)
	a = m.M
	n = l
q:
	H = c >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = c ^ H - H
	I = 8
	*(*int32)(unsafe.Add(a, uint32(n+I))) = int32(uint32(c)>>30)&2 | I
	g = n
	goto b
o:
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto r
	}
	ak = Fn4136(m)
	a = m.M
	g = 0
	goto b
p:
	f = Fn2371(m, 16)
	a = m.M
	if f == 0 {
		aj = Fn4136(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = G + 1
s:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	n = f
	goto q
r:
	J = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = K + 1
t:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(c)>>30)&2 | 16
	q = e + 12
	r = c ^ J - J
u:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	L = int32(uint32(r) >> 30)
	if L != 0 {
		q = q + 4
		r = L
		goto u
	}
	g = e
	goto b
}
func Fn7331(m *base.Module, l0 int32) {
	a := m.M
	var w, f, e, x, g, h, i, j, k, y, z, l, A, B, n, b int32
	var C, D, E, F, o, c, p, q, r, d, s, t, G, H, u, v int32
	_ = D
	w = 0
	f = -4
	e = l0 + f
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = x & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = 4
	k = i + j
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	l = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B & n
	b = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if C < n {
	} else {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4115(m, E, 16811716)
		a = m.M
		F = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4835(m, F, 1)
		a = m.M
	}
	o = l0 + 8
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
	r = l0 + 20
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if G == 0 {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
	} else {
		v = u + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = v
		if v != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, o, N, E, ak, F, al, y, O, P, am, an, ao, Q, ap, aq int32
	var ar, as, at, z, au, A, h, av, aw, R, p, G, S, c, q, f int32
	var T, ax, r, U, V, s, ay, t, W, X, u, az, v, Y, Z, w int32
	var aA, aa, g, d, e, aB, B, H, aC, ab, ac, ad, I, J, C, k int32
	var l, D, ae, aD, af, K, b, aE, aF, ag, aG, aH, aI, aJ, aK, i int32
	var ah, aL, ai, x, L, n, j int32
	_ = at
	aj = m.G0
	o = aj - 16
	m.G0 = o
	N = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = N
	if uint32(l2) < 2 {
		goto n
	}
	E = 0
	ak = Fn4244(m, 16921672, l2, E, 1)
	a = m.M
	if ak == E {
		j = E
		goto b
	}
n:
	if l2 < 1 {
		A = N
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = m.G0
	y = al - 16
	m.G0 = y
	if F == 20199788 {
		z = 1
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(F+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if P == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if am == 0 {
		goto k
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = Fn504(m, F, ao)
	a = m.M
	if Q != -1 {
		goto o
	}
	ap = Fn4116(m)
	a = m.M
	if ap != 0 {
		z = an
		goto f
	}
o:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Q
	z = 1
f:
	m.G0 = y + 16
	if z != 0 {
		goto p
	}
	j = 0
b:
	m.G0 = o + 16
	return j
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto q
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aw, 17016575)
	a = m.M
	j = av
	goto b
p:
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	A = au
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn4102(m, as, 17045345, y)
	a = m.M
	z = ar
	goto f
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if R <= p {
		goto g
	}
	G = R - p
	if A < G {
		goto r
	}
	S = G
s:
	if A < 0 {
		goto t
	}
	c = S
u:
	if c == 0 {
		goto g
	}
	q = h + p
	f = q + 16
	T = 0
	if f&3 == T {
		goto l
	}
	if c == 0 {
		goto l
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ax != 10 {
		goto v
	}
	k = f
	l = c
c:
	D = k
	ae = l
w:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD != 10 {
		goto x
	}
	K = D
y:
	if K != 0 {
		goto z
	}
	b = c
A:
	if b < 2 {
		goto B
	}
	if p != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if b != aE {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aF != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
	j = h
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + p
	if -1 < b {
		goto C
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, aH, 16908936)
	a = m.M
	n = aG
d:
	j = n
	goto b
g:
	j = 20269984
	goto b
r:
	S = A
	goto s
t:
	c = G
	goto u
B:
	if b != 0 {
		goto e
	}
	goto g
h:
	K = 0
	goto y
a:
	if g == 0 {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 10 {
		J = d
		C = e
		goto m
	}
	if uint32(e) < 4 {
		J = d
		C = e
		goto m
	}
	B = d
	H = e
D:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = aC ^ 168430090
	ac = -2139062144
	if (16843008-ab|ab)&ac != ac {
		k = B
		l = H
		goto c
	}
	ad = B + 4
	I = H + -4
	if 3 < uint32(I) {
		B = ad
		H = I
		goto D
	}
	J = ad
	C = I
m:
	if C == 0 {
		goto h
	}
	k = J
	l = C
	goto c
l:
	g = base.B2i32(c != T)
	d = f
	e = c
	goto a
v:
	r = c + -1
	U = 0
	V = base.B2i32(r != U)
	s = q + 17
	if s&3 == U {
		g = V
		d = s
		e = r
		goto a
	}
	if r == 0 {
		g = V
		d = s
		e = r
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ay == 10 {
		k = s
		l = r
		goto c
	}
	t = c + -2
	W = 0
	X = base.B2i32(t != W)
	u = q + 18
	if u&3 == W {
		g = X
		d = u
		e = t
		goto a
	}
	if t == 0 {
		g = X
		d = u
		e = t
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if az == 10 {
		k = u
		l = t
		goto c
	}
	v = c + -3
	Y = 0
	Z = base.B2i32(v != Y)
	w = q + 19
	if w&3 == Y {
		g = Z
		d = w
		e = v
		goto a
	}
	if v == 0 {
		g = Z
		d = w
		e = v
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA == 10 {
		k = w
		l = v
		goto c
	}
	aa = c + -4
	g = base.B2i32(aa != 0)
	d = q + 20
	e = aa
	goto a
x:
	af = ae + -1
	if af != 0 {
		D = D + 1
		ae = af
		goto w
	}
	goto h
z:
	b = K - f + 1
	goto A
C:
	if f == 0 {
		goto E
	}
	if b == 1 {
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		n = aI*24 + 20270004
		goto d
	}
E:
	if b == 0 {
		n = 20269984
		goto d
	}
	if !(uint32(b) < 2147483631) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4115(m, aK, 16930143)
		a = m.M
		n = aJ
		goto d
	}
	i = Fn2371(m, b+17)
	a = m.M
	if i == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20155376
	ah = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = ah + 1
G:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(i+b+16))) = uint8(aL)
	x = i
H:
	if f == 0 {
		L = x
		goto i
	}
	if b == 0 {
		L = x
		goto i
	}
	base.MemoryCopy(m, x+16, f, b)
	n = x
	goto d
i:
	n = L
	goto d
F:
	ai = Fn4136(m)
	a = m.M
	if ai != 0 {
		x = ai
		goto H
	}
	L = 0
	goto i
}
func Fn7372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, d, Q, t, u, v, w, R, S, h, k, x, T, U, V, e int32
	var W, X, Y, Z, aa, ab, ac, l, y, z, b, ad, ae, A, B, af int32
	var ag, C, c, D, q, ah, ai, E, F, aj, G, H, ak, n, o, al int32
	var am, i, an, I, p, J, K, f, ao, L, N, r, s, O, j, g int32
	_, _, _, _ = ab, ai, an, ao
	P = m.G0
	d = P - 32
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	if l2 != 0 {
		goto g
	}
	t = 54352
h:
	u = 20244192 + t
	v = 16
	w = d + v
	R = 0
	S = m.G0
	h = S - v
	m.G0 = h
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if l0 == R {
		goto i
	}
	if u != 0 {
		goto j
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if x == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if T == 0 {
		goto d
	}
	b = 0
a:
	m.G0 = h + 16
	if b != 0 {
		goto k
	}
	g = 0
b:
	m.G0 = d + 32
	return g
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ag, 16842345)
	a = m.M
	g = af
	goto b
g:
	t = 54380
	goto h
j:
	e = Fn2166(m, l0, u)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
d:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4114(m, k, V, 16921545)
	a = m.M
	b = U
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	W = Fn2183(m, e)
	a = m.M
	if W != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn4107(m, k, aa, 16928891, h)
	a = m.M
	l = Z
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		b = l
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		b = l
		goto a
	}
	Fn2143(m, e)
	a = m.M
	b = l
	goto a
n:
	ac = Fn867(m, k, e, 16891897, w)
	a = m.M
	l = ac
	goto o
l:
	C = 8
	c = *(*int32)(unsafe.Add(a, uint32(b+C)))
	D = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	if c <= D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	q = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = Fn4102(m, ah, 16953030, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		g = q
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		g = q
		goto b
	}
	Fn2143(m, b)
	a = m.M
	g = q
	goto b
p:
	if c == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aj, b+16, c)
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	if 1029 < uint32(c+5) {
		goto r
	}
	j = c<<4 + 20253584
c:
	g = j
	goto b
r:
	if 2147483646 < uint32(c+1073741823) {
		goto s
	}
	ak = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == ak {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = am + -1
	Fn2196(m, o)
	a = m.M
	p = o
u:
	J = c >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(p+K))) = int32(uint32(c)>>30)&2 | K
	j = p
	goto c
s:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto v
	}
	ao = Fn4136(m)
	a = m.M
	j = 0
	goto c
t:
	i = Fn2371(m, 16)
	a = m.M
	if i == 0 {
		an = Fn4136(m)
		a = m.M
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = I + 1
w:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto u
v:
	L = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = N + 1
x:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(c)>>30)&2 | 16
	r = f + 12
	s = c ^ L - L
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	O = int32(uint32(s) >> 30)
	if O != 0 {
		r = r + 4
		s = O
		goto y
	}
	j = f
	goto c
}
func Fn7520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, k, I, w, aw, x, ax, q, J, K, ay, az, aA, L, aB, aC int32
	var aD, aE, aF, r, aG, s, N, aH, aI, aJ, aK, aL, y, aM, O, t int32
	var z, P, b, aN, u, Q, aO, c, A, R, S, aP, T, U, V, h int32
	var B, aQ, W, aR, X, aS, d, Y, Z, v, e, C, aT, aa, ab, l int32
	var ac, aU, D, aV, aW, ad, ae, af, ag, aX, ah, ai, aj, n, ak, al int32
	var am, aY, i, aZ, a0, an, ao, ap, E, o, aq, p, ar, a1, F, a2 int32
	var G, j, as, at, a3, au, a4, a5, a6, a7, H, f, g int32
	_, _ = aF, aV
	av = m.G0
	k = av - 16
	m.G0 = k
	I = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	if uint32(l2) < 2 {
		goto p
	}
	w = 0
	aw = Fn4244(m, 16957340, l2, w, 1)
	a = m.M
	if aw == w {
		g = w
		goto a
	}
p:
	if l2 < 1 {
		s = I
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = m.G0
	q = ax - 16
	m.G0 = q
	if x == 20199788 {
		r = 1
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+48)))
	if K == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K+132)))
	if ay == 0 {
		goto h
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	L = Fn504(m, x, aA)
	a = m.M
	if L != -1 {
		goto q
	}
	aB = Fn4116(m)
	a = m.M
	if aB != 0 {
		r = az
		goto e
	}
q:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = L
	r = 1
e:
	m.G0 = q + 16
	if r != 0 {
		goto r
	}
	g = 0
a:
	m.G0 = k + 16
	return g
g:
	N = 0
	aH = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if N < aH {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aI, 16801249)
	a = m.M
	g = N
	goto a
r:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = aG
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = Fn4102(m, aE, 17045345, q)
	a = m.M
	r = aD
	goto e
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aJ != 0 {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, aL, 16926888)
		a = m.M
		g = aK
		goto a
	}
	y = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = aM - O
	if y < t {
		goto t
	}
	z = y
u:
	if t < s {
		goto v
	}
	P = s
w:
	if s < 0 {
		goto x
	}
	b = P
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aN != 2 {
		goto f
	}
	if O != 0 {
		goto f
	}
	if b != t {
		goto f
	}
	u = 0
	Q = l0 + 28
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = Fn3011(m, aO)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	if c == u {
		h = u
		goto b
	}
	A = Fn2994(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = A
	if A != 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		h = u
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		h = u
		goto b
	}
	Fn2143(m, c)
	a = m.M
	B = 0
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aQ
	g = B
	goto a
t:
	z = t
	goto u
v:
	P = z
	goto w
x:
	b = z
	goto y
f:
	W = l0 + 24
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if aR == 1 {
		n = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	X = l0 + 28
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	d = Fn3011(m, aS)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = -1
	if d == Y {
		n = Z
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	e = v + 1
	if e < 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(C)>>1)) <= uint32(e) {
		goto A
	}
	l = v + 2
k:
	if 1073741823 < uint32(l) {
		goto j
	}
	ac = l0 + 8
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	D = Fn2363(m, aU, l<<2)
	a = m.M
	if D != 0 {
		goto B
	}
	aV = Fn4136(m)
	a = m.M
C:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		n = Z
		goto d
	}
	ae = -1
	af = ad + ae
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		n = ae
		goto d
	}
	Fn2143(m, d)
	a = m.M
	ak = -1
D:
	if ak < 0 {
		g = y
		goto a
	}
	al = l0 + 12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = aY + am<<2
	if -1 < b {
		goto E
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, a0, 16909409)
	a = m.M
	f = aZ
c:
	g = f
	goto a
b:
	B = h
	goto i
z:
	aP = Fn3003(m, A, c)
	a = m.M
	if aP == 0 {
		goto F
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		h = T
		goto b
	}
	Fn2143(m, c)
	a = m.M
	B = 0
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	h = c
	goto b
d:
	ak = n
	goto D
l:
	aX = Fn3060(m, d, ag, v, 0)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	Fn2143(m, d)
	a = m.M
m:
	if aX != 0 {
		goto G
	}
	aj = -1
H:
	n = aj
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l
	ag = D
	goto l
j:
	aW = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, aW, 16930318)
	a = m.M
	goto C
A:
	if !(uint32(C) <= uint32(e)) {
		aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		ag = aT
		goto l
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(C), float64(1.125)), base.F64_convert_i32_u(e)) != 0 {
		goto I
	}
	aa = 3
	if uint32(e) < 9 {
		goto J
	}
	ab = 6
K:
	l = int32(uint32(e)>>(uint(aa)%32)) + e + ab
	goto k
I:
	l = v + 2
	goto k
J:
	ab = aa
	goto K
G:
	aj = 0
	goto H
E:
	switch int32(3) {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, a7, 16945959)
	a = m.M
	H = a6
n:
	f = H
	goto c
N:
	a5 = Fn3057(m, i, b)
	a = m.M
	f = a5
	goto c
M:
	a4 = Fn3056(m, i, b)
	a = m.M
	f = a4
	goto c
L:
	switch b {
	case 0:
		H = 20276568
		goto n
	case 1:
		goto O
	default:
	}
	E = i + b
	o = i
P:
	aq = 127
	if uint32(E) <= uint32(o) {
		G = aq
		goto o
	}
	if o&3 == 0 {
		goto Q
	}
	F = o
R:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if -1 < a2 {
		o = F + 1
		goto P
	}
S:
	G = 255
o:
	j = Fn3041(m, b, G)
	a = m.M
	if j != 0 {
		goto T
	}
	f = 0
	goto c
O:
	an = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	ao = an & 255
	if an < 0 {
		goto U
	}
	ap = ao*24 + 20303428
V:
	f = ap
	goto c
U:
	ap = ao<<5 + 20302404
	goto V
Q:
	p = o
W:
	ar = p + 4
	if uint32(E) < uint32(ar) {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a1&-2139062144 == 0 {
		p = ar
		goto W
	}
	goto S
X:
	if p == E {
		G = aq
		goto o
	}
	F = p
	goto R
T:
	as = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if as&32 == 0 {
		goto Y
	}
	if as&64 != 0 {
		goto Z
	}
	at = 28
aa:
	au = j + at
ab:
	if b == 0 {
		H = j
		goto n
	}
	base.MemoryCopy(m, au, i, b)
	f = j
	goto c
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	au = a3
	goto ab
Z:
	at = 20
	goto aa
}
func Fn7577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, T, g, U, n, V, t, u, o, v, w, W, p, X, x, Y int32
	var Z, aa, ab, q, ac, y, z, ad, ae, af, h, A, ag, ah, ai, aj int32
	var ak, i, B, C, al, am, b, j, D, k, l, an, ao, E, c, F int32
	var G, H, I, r, J, ap, K, aq, d, L, N, ar, e, O, P, Q int32
	var R, S, f int32
	_, _ = ab, ak
	s = 20490988
	T = m.G0
	g = T - 16
	m.G0 = g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if U&2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if n == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if V == s {
		q = n
		goto e
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto d
	}
	o = t + 20
	v = u + -1
k:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if W&2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if p == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if X == s {
		q = p
		goto e
	}
f:
	x = v + -1
	if x != 0 {
		o = o + 4
		v = x
		goto k
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn4102(m, aa, 16924376, g)
	a = m.M
	q = Z
e:
	m.G0 = g + 16
	ac = *(*int32)(unsafe.Add(a, uint32(q+12)))
	y = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if l0 == y {
		goto l
	}
	if l2 == 0 {
		goto b
	}
	z = 148
	ad = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	ae = *(*int32)(unsafe.Add(a, uint32(y+z)))
	if ad == ae {
		goto g
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if B == 1 {
		goto h
	}
	C = 1
	al = Fn4244(m, 16927367, B, C, C)
	a = m.M
	if al != 0 {
		goto h
	}
	return 0
g:
	af = m.G0
	h = af - 16
	m.G0 = h
	A = 1
	if l2 == 0 {
		i = A
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ag == 20191392 {
		goto m
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	i = 0
c:
	m.G0 = h + 16
	if i != 0 {
		goto b
	}
	return 0
l:
	if l2 == 0 {
		goto b
	}
	goto g
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ah == 0 {
		i = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16927367
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn4102(m, aj, 16806929, h)
	a = m.M
	i = ai
	goto c
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	b = Fn570(m, am)
	a = m.M
	if b == 0 {
		return 0
	}
	j = 0
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	if l == D {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = ao + -1
	Fn2196(m, l)
	a = m.M
	c = l
o:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	r = c + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	J = c + -4
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ap&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	K = F + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	d = c
p:
	if d != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		f = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		f = j
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return f
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	e = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if e != 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto i
	}
	Fn2143(m, b)
	a = m.M
i:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		f = Q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		f = Q
		goto a
	}
	Fn2143(m, d)
	a = m.M
	return 0
s:
	d = D
	goto p
n:
	E = Fn4219(m, 20188816)
	a = m.M
	if E == 0 {
		goto s
	}
	c = E
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	f = e
	goto a
}
func Fn7586(m *base.Module, l0 int32) {
	a := m.M
	var b, j, h, k, i, B, l, n, C, D, E, o, F, G, c, p int32
	var q, d, r, s, e, t, u, f, v, w, g, x, y, H, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
	} else {
		k = -4
		i = l0 + k
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		l = B & k
		*(*int32)(unsafe.Add(a, uint32(l))) = h
		n = h + 4
		C = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = C&3 | l
		D = 0
		*(*int32)(unsafe.Add(a, uint32(j))) = D
		E = *(*int32)(unsafe.Add(a, _consts[8]))
		o = E + 3824
		F = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = F + -1
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = G & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
	} else {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if g == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
	} else {
		A = z + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = A
		if A != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, z, A, b, B, c, d, C, D, E, F, e, f, G, H int32
	var I, g, h, i, J, j, k, l, K, n, o, L, p, q, N, r int32
	var O, s, t, P, Q, u, v, R, w int32
	_ = F
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if x == 0 {
		goto a
	}
b:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, z, 16806009)
	a = m.M
	return y
a:
	A = m.G0
	b = A - 16
	m.G0 = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if B&2 != 0 {
		goto c
	}
	d = 16918435
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4102(m, E, d, b)
	a = m.M
	e = D
e:
	m.G0 = b + 16
	f = l0 + 144
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	if G == 0 {
		goto f
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, I, 16902213)
	a = m.M
	return H
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if c != 0 {
		e = c
		goto e
	}
	d = 16924610
	goto d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
		return 20199788
	}
	h = 12
	i = l0 + h
	J = *(*int32)(unsafe.Add(a, uint32(e+h)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = j
	*(*int64)(unsafe.Add(a, uint32(l0+104))) = -1
	k = l0 + 116
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == j {
		n = g
		goto g
	}
	Fn2364(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = K
g:
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = n
	o = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Fn7669(m, i, L+44)
	a = m.M
	q = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if r == q {
		s = q
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = O
h:
	if s != 0 {
		t = 0
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = t
		return t
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = Fn7665(m, J, P, i, p)
	a = m.M
	u = 0
	if p == u {
		w = u
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = base.B2i32(v == R)
	w = v
i:
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = w
	return Q
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, h, P, Q, R, i, S, T, U, j, t, V, u, W, v, f int32
	var X, Y, b, Z, k, aa, l, ab, w, n, ac, o, e, x, y, z int32
	var A, p, B, C, D, q, E, F, ad, g, G, ae, af, ag, d, ah int32
	var ai, aj, H, ak, r, I, al, am, an, J, ao, ap, aq, ar, K, s int32
	var L, as, at, au, N, av, aw, ax, ay, c int32
	_, _, _ = ak, am, at
	O = m.G0
	h = O - 16
	m.G0 = h
	if uint32(l2+-1) < 2 {
		goto d
	}
	P = Fn4244(m, 16929716, l2, 1, 2)
	a = m.M
	if P != 0 {
		goto d
	}
	c = 0
a:
	m.G0 = h + 16
	return c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = m.G0
	i = R - 16
	m.G0 = i
	S = Fn1652(m, Q, i+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T == 0 {
		j = S
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4115(m, U, 16791302)
	a = m.M
	j = -1
h:
	m.G0 = i + 16
	if j != -1 {
		goto i
	}
	t = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if u == t {
		v = t
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = W
j:
	if v != 0 {
		c = 0
		goto a
	}
i:
	if l2 < 2 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20199788 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 == 0 {
		goto k
	}
	b = Fn3113(m, f, h+12)
	a = m.M
	if b == 0 {
		goto l
	}
	if b&3 == 0 {
		e = b
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z != 0 {
		goto m
	}
	G = b - b
n:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == ae {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, af, 16868217)
	a = m.M
l:
	c = 0
	goto a
e:
	K = 0
	s = Fn12549(m, j, K)
	a = m.M
	if s != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 20199196 {
		goto f
	}
	as = Fn2626(m, L, 20199196)
	a = m.M
	if as != 0 {
		goto f
	}
	at = Fn4135(m)
	a = m.M
	N = 0
q:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn4115(m, av, 16953738)
	a = m.M
	c = K
	goto a
o:
	r = Fn12549(m, j, b)
	a = m.M
	if r != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I == 20199196 {
		goto g
	}
	al = Fn2626(m, I, 20199196)
	a = m.M
	if al != 0 {
		goto g
	}
	am = Fn4135(m)
	a = m.M
	J = 0
s:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn4115(m, ao, 16902286)
	a = m.M
	c = 0
	goto a
k:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 20199788 {
		goto t
	}
	H = 16921210
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(d))) = 16929716
	ak = Fn4102(m, ah, 16849158, d)
	a = m.M
	m.G0 = d + 16
	c = 0
	goto a
c:
	G = g - b
	goto n
b:
	x = e + -5
	y = e + -4
v:
	z = 4
	A = x + z
	p = y + z
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = p
		goto v
	}
	D = A
	q = p
w:
	E = 1
	F = D + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		D = F
		q = q + E
		goto w
	}
	g = F
	goto c
m:
	k = b + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aa == 0 {
		g = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 0 {
		g = l
		goto c
	}
	w = 3
	n = b + w
	if n&w == 0 {
		e = n
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac == 0 {
		g = n
		goto c
	}
	o = b + 4
	if o&3 != 0 {
		g = o
		goto c
	}
	e = o
	goto b
t:
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	H = aj
	goto u
r:
	ap = Fn12684(m, r)
	a = m.M
	aq = Fn3038(m, 0)
	a = m.M
	ar = Fn3104(m, r, ap, aq, 1)
	a = m.M
	c = ar
	goto a
g:
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = an
	goto s
p:
	aw = Fn12684(m, s)
	a = m.M
	ax = Fn3038(m, 0)
	a = m.M
	ay = Fn3104(m, s, aw, ax, 1)
	a = m.M
	c = ay
	goto a
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = au
	goto q
}
func Fn8052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, d, S, i, z, T, U, V, W, X, Y, A, B, Z, q, C int32
	var b, D, E, F, r, aa, c, ab, s, j, G, t, ac, k, ad, ae int32
	var af, g, ag, ah, ai, aj, l, ak, H, u, v, al, am, n, e, f int32
	var an, ao, I, J, ap, w, K, aq, x, ar, L, y, as, N, h, O int32
	var at, au, av, aw, P, o, p, Q int32
	_, _, _, _ = ae, ao, aq, aw
	R = m.G0
	d = R - 16416
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 16412
	S = m.G0
	i = S - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	z = 4
	T = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&z != 0 {
		goto h
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, W, 16925506)
	a = m.M
	A = V
i:
	m.G0 = i + 16
	if A != 0 {
		goto j
	}
	Q = 0
k:
	m.G0 = d + 16416
	return Q
j:
	B = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	q = Fn3073(m, Z, B)
	a = m.M
	if q != 0 {
		goto l
	}
	o = 0
	p = B
b:
	Fn2360(m, p)
	a = m.M
	Q = o
	goto k
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Y = Fn4229(m, l1, l1+16, X, 16972231, i+12, 0)
	a = m.M
	A = Y
	goto i
l:
	C = Fn2365(m, q)
	a = m.M
	Fn2364(m, q)
	a = m.M
	if C == 0 {
		goto c
	}
	b = C
	D = 40
m:
	E = 16
	F = 4097
	r = 0
	aa = m.G0
	c = aa - 4128
	m.G0 = c
	ab = Fn5225(m, b, c+E, r, r, 1, r, 2)
	a = m.M
	if ab != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s != 0 {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	g = -1
a:
	m.G0 = c + 4128
	if g != -1 {
		goto p
	}
	ag = Fn3046(m, b, -1)
	a = m.M
	o = ag
	p = b
	goto b
c:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = Fn1131(m, av)
	a = m.M
	P = 0
	o = P
	p = P
	goto b
e:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn4115(m, au, 16955372)
	a = m.M
	if h != 0 {
		o = at
		p = h
		goto b
	}
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if base.B2i32(ah == 47) == 0 {
		goto q
	}
	Fn2360(m, b)
	a = m.M
	ai = Fn2365(m, d+16)
	a = m.M
	h = ai
r:
	O = D + -1
	if O == 0 {
		goto e
	}
	if h != 0 {
		b = h
		D = O
		goto m
	}
	goto c
o:
	j = Fn12422(m, s, c+16, 4096)
	a = m.M
	Fn2360(m, s)
	a = m.M
	if j == -1 {
		g = j
		goto a
	}
	if j == 4096 {
		*(*int32)(unsafe.Add(a, _consts[2])) = 28
		g = -1
		goto a
	}
	G = c + 16
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(G+j))) = uint8(t)
	ac = Fn5223(m, G, c+4124, c+12, t, t, 2)
	a = m.M
	if ac != 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if k != 0 {
		goto t
	}
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	g = -1
	goto a
t:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint32(ad) < uint32(F)) {
		Fn2360(m, k)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[2])) = 28
		g = -1
		goto a
	}
	ae = Fn12701(m, d+E, k, F)
	a = m.M
	Fn2360(m, k)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = af
	goto a
q:
	aj = Fn12699(m, b)
	a = m.M
	l = b + aj<<2
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if ak == 47 {
		u = l
		goto v
	}
	H = l + -4
	if uint32(b) <= uint32(H) {
		l = H
		goto u
	}
	u = 0
v:
	if u == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
w:
	v = d + 16
	al = Fn12699(m, b)
	a = m.M
	am = Fn12699(m, v)
	a = m.M
	n = al + am + 1
	e = Fn2357(m, n<<2+4)
	a = m.M
	if e == 0 {
		goto f
	}
	f = Fn12699(m, b)
	a = m.M
	an = Fn12699(m, v)
	a = m.M
	if 4096 < uint32(n) {
		goto d
	}
	if uint32(n) <= uint32(f) {
		goto d
	}
	if uint32(n-f) <= uint32(an) {
		goto d
	}
	if f == 0 {
		K = e
		goto x
	}
	if b == e {
		goto y
	}
	ao = Fn12698(m, e, b)
	a = m.M
y:
	I = 1
	if f == I {
		w = I
		goto g
	}
	J = f << 2
	ap = *(*int32)(unsafe.Add(a, uint32(b+J+-4)))
	if ap != 47 {
		goto z
	}
	w = f
g:
	K = e + w<<2
x:
	aq = Fn12698(m, K, v)
	a = m.M
	x = e
A:
	if x != 0 {
		goto B
	}
	N = 0
C:
	Fn2360(m, b)
	a = m.M
	h = N
	goto r
B:
	ar = m.G0
	L = 16
	y = ar - L
	m.G0 = y
	as = Fn5249(m, x, -1, y+12)
	a = m.M
	m.G0 = y + L
	N = as
	goto C
f:
	x = 0
	goto A
d:
	Fn2360(m, e)
	a = m.M
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e+J))) = 47
	w = f + 1
	goto g
	goto e
}
func Fn8078(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, v, f, d, w, e, n, x, y, z, g, h, o, A, B, C int32
	var i, j, p, D, E, F, k, l, q, G, H, I, r, s, J, t int32
	var u, b int32
	c = -2
	if l0 == 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != l0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch e + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		b = c
		goto a
	default:
	}
	if e == 666 {
		goto b
	}
	if e != 42 {
		b = c
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n == 0 {
		g = f
		h = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[f].(func(*base.Module, int32, int32))(m, x, n)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = y
	h = z
c:
	o = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if o == 0 {
		i = g
		j = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[g].(func(*base.Module, int32, int32))(m, A, o)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = B
	j = C
d:
	p = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if p == 0 {
		k = i
		l = j
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[i].(func(*base.Module, int32, int32))(m, D, p)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = E
	l = F
e:
	q = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if q == 0 {
		r = k
		s = l
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[k].(func(*base.Module, int32, int32))(m, G, q)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = I
	s = H
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[r].(func(*base.Module, int32, int32))(m, J, s)
	a = m.M
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	if e == 113 {
		goto g
	}
	u = t
h:
	b = u
a:
	return b
g:
	u = -3
	goto h
}
func Fn8197(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, e, l, n, h, b, o, i, f, p, j, c, q, g int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn12722(m, h)
	a = m.M
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if o&3 == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), h)
a:
	if b == 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	f = Fn12722(m, i)
	a = m.M
	if f == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+-4))))
	if p&3 == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryFill(m, f, int32(0), i)
b:
	if f == 0 {
		goto c
	}
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	c = Fn12722(m, j)
	a = m.M
	if c == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if q&3 == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), j)
d:
	if c != 0 {
		goto f
	}
	Fn12725(m, f)
	a = m.M
c:
	Fn12725(m, b)
	a = m.M
e:
	return 0
f:
	A = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	g = Fn12722(m, 24)
	a = m.M
	if g != 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(g))) = k&1<<16 | l<<8 | n
		return g
	}
	Fn12725(m, f)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, k, l, d, n, e, o, p, q, r, s int32
	var t, f int32
	switch l1 + 4 {
	case 0, 19:
		f = 0
		goto b
	default:
	case 15:
		goto c
	case 17:
		goto d
	case 20:
		goto e
	case 30:
		goto f
	case 32:
		goto g
	}
	if l1 != 28 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t != 0 {
		goto a
	}
	return 59
b:
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	f = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4492
	return 3
g:
	return 60
d:
	return 56
c:
	return 55
e:
	b = l4 + 64
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l4 + 24
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+g<<1, l3, 19570066)
	a = m.M
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4488
		return 11
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+j<<1, l3, 19570073)
	a = m.M
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4489
		return 33
	}
	d = l4 + 64
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l4 + 24
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+n<<1, l3, 19570081)
	a = m.M
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4490
		return 39
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+q<<1, l3, 19570089)
	a = m.M
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4491
	return 17
}
func Fn8496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, t, u, a, d, v, e, o, f, i, j, g, w, p, q, r int32
	var c, k, s, l, x, h int32
	n = l1 + 4
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1+5))))
	if t != 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if u != 120 {
		goto d
	}
	a = 0
	d = l1 + 6
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d+1))))
	if v != 0 {
		i = a
		goto e
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	o = e & 255
	if o == 59 {
		c = a
		goto f
	}
	switch o + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto h
	default:
		i = a
	case 17, 18, 19, 20, 21, 22:
		goto i
	case 49, 50, 51, 52, 53, 54:
		goto j
	}
e:
	a = i
	d = d + 2
	goto g
f:
	k = -1
	s = 8
	l = c >> (uint(s) % 32)
	if uint32(l+-216) < uint32(s) {
		h = k
		goto b
	}
	if l == 255 {
		goto k
	}
	if l != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[100]))))
	if x != 0 {
		goto a
	}
	h = k
b:
	return h
d:
	j = 0
	g = n
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	if w != 0 {
		q = -49
		goto m
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if p == 59 {
		c = j
		goto f
	}
	q = p + -48
m:
	r = q + j*10
	if r < 1114112 {
		j = r
		g = g + 2
		goto l
	}
	return -1
c:
	if f <= 1114111 {
		i = f
		goto e
	}
	return -1
j:
	f = a<<4 + e + -87
	goto c
i:
	f = a<<4 + e + -55
	goto c
h:
	f = e + -48 | a<<4
	goto c
a:
	h = c
	goto b
k:
	if c&-2 == 65534 {
		h = k
		goto b
	}
	goto a
	goto a
}
func Fn8524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, t, u, a, d, v, e, o, f, i, j, g, w, p, q, r int32
	var c, k, s, l, x, h int32
	n = l1 + 4
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if t != 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+5))))
	if u != 120 {
		goto d
	}
	a = 0
	d = l1 + 6
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v != 0 {
		i = a
		goto e
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(d+1))))
	o = e & 255
	if o == 59 {
		c = a
		goto f
	}
	switch o + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto h
	default:
		i = a
	case 17, 18, 19, 20, 21, 22:
		goto i
	case 49, 50, 51, 52, 53, 54:
		goto j
	}
e:
	a = i
	d = d + 2
	goto g
f:
	k = -1
	s = 8
	l = c >> (uint(s) % 32)
	if uint32(l+-216) < uint32(s) {
		h = k
		goto b
	}
	if l == 255 {
		goto k
	}
	if l != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[100]))))
	if x != 0 {
		goto a
	}
	h = k
b:
	return h
d:
	j = 0
	g = n
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if w != 0 {
		q = -49
		goto m
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(g+1))))
	if p == 59 {
		c = j
		goto f
	}
	q = p + -48
m:
	r = q + j*10
	if r < 1114112 {
		j = r
		g = g + 2
		goto l
	}
	return -1
c:
	if f <= 1114111 {
		i = f
		goto e
	}
	return -1
j:
	f = a<<4 + e + -87
	goto c
i:
	f = a<<4 + e + -55
	goto c
h:
	f = e + -48 | a<<4
	goto c
a:
	h = c
	goto b
k:
	if c&-2 == 65534 {
		h = k
		goto b
	}
	goto a
	goto a
}
func Fn8620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, g, F, G, H, I, e, h, p, J, q, r, s, t, u int32
	var v, K, i, j, w, x, y, L, N, O, P, k, z, Q, R, l int32
	var A, S, T, B, f, C, D, U, d, V, W, n, X, Y, Z, o int32
	var aa, c, ab int32
	_, _ = J, X
	E = m.G0
	b = E - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	if g <= -1 {
		goto e
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = g + 1
	G = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if G == F {
		goto f
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if h == 1 {
		goto g
	}
	p = h
h:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(p)
	if h != 1 {
		goto b
	}
	J = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(q)
	if q == r {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	if t == s {
		goto j
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = u
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(u)
	i = s
k:
	j = *(*int32)(unsafe.Add(a, uint32(v+i)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto c
	}
	Fn2143(m, j)
	a = m.M
c:
	y = i + 4
	if t<<2 != y {
		i = y
		goto k
	}
	if K == 0 {
		goto b
	}
	Fn12724(m, v)
	a = m.M
b:
	m.G0 = e + 16
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8621(m, b+8, 19596492, l1, l2, l3, b+4, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[103]))
	if P != 2 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, _consts[104]))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= z {
		n = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	Q = *(*int32)(unsafe.Add(a, _consts[104]))
	n = Q
d:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = Y + -1
	m.G0 = b + 48
	return n
n:
	Fn8668(m, 19632748, 43, 19596092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19760532
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19760612
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G0
	o = Z - 16
	m.G0 = o
	if g != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, o+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = H
	goto h
j:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(L)
	goto b
i:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A != 0 {
		goto q
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	B = T + 88
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	if f == S {
		goto a
	}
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
a:
	n = 0
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(l+4)))
	W = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8562(m, A, V, W)
	a = m.M
	goto a
p:
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16780778, d+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, c, q, T, d, r, U, V, W, u, v, e, X, w, x, Y int32
	var y, Z, z, A, aa, B, C, D, ab, h, E, F, G, i, j, k int32
	var ac, ad, ae, H, l, af, ag, ah, ai, f, I, J, aj, ak, al, am int32
	var n, K, an, L, b, ao, g, o, N, p, O, s, P, Q, t, R int32
	var ap, aq, ar, as, at, au, av, aw int64
	_ = aa
	S = m.G0
	c = S - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = c + 12
	T = m.G0
	d = T - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 20194384 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if U&536870912 != 0 {
		goto a
	}
	V = Fn2626(m, r, 20194384)
	a = m.M
	if V != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = -1
d:
	m.G0 = d + 16
	if k < 0 {
		goto h
	}
	if k == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	t = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 64
	return
j:
	R = 4
	Fn11116(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8565(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
l:
	s = Fn12722(m, 4)
	a = m.M
	if s == 0 {
		goto j
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19599188
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(s))) = l2
	t = Q
	goto e
h:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	H = ae + 88
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	if l == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	if ag == 2 {
		goto n
	}
	ah = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ah
	J = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 63
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
	if aj != 2 {
		goto o
	}
	Fn4272(m, J)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = I
	al = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if al == ak {
		goto f
	}
	Fn8558(m)
	a = m.M
f:
	m.G0 = f + 16
n:
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	if af == am {
		goto k
	}
	n = c + 24
	K = 0
	an = m.G0
	L = 48
	b = an - L
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(K)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ao)
	Fn11410(m, b+36, b+47)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = as
	m.G0 = b + L
p:
	p = c + 24
	at = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	t = 1
	goto e
a:
	W = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if W != 20226624 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if u != -1 {
		D = u
		goto g
	}
q:
	v = Fn2164(m, l2)
	a = m.M
	if v != -1 {
		D = v
		goto g
	}
	e = Fn4124(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if X == w {
		goto r
	}
	Fn4104(m, e)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = -1
	goto d
g:
	ab = Fn1780(m, l1, l2, D, d+12)
	a = m.M
	if ab != -3 {
		goto s
	}
	i = 0
	j = -1
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	k = j
	goto d
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x != 20194384 {
		goto t
	}
	z = 17038132
	A = w
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	aa = Fn4102(m, A, z, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
	goto b
t:
	Y = Fn2626(m, x, 20194384)
	a = m.M
	if Y != 0 {
		goto v
	}
	y = 17038173
w:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y
	A = Z
	goto u
v:
	y = 17038132
	goto w
s:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		E = 0
		i = E
		j = E
		goto c
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		i = h
		j = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	i = h
	j = F
	goto c
m:
	g = c + 24
	o = Fn12721(m, 8)
	a = m.M
	if o != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19766508
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	goto p
}
func Fn8801(m *base.Module, l0 int32) {
	a := m.M
	var p, g, q, h, N, r, s, O, P, Q, t, R, S, i, T, U int32
	var V, W, f, j, u, X, v, w, x, y, z, A, Y, k, l, B int32
	var C, D, Z, aa, ab, b, E, e, F, G, ac, c, H, ad, d, ae int32
	var n, o, I, J, K, L, af, ag int32
	_, _ = X, af
	p = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto f
	}
	q = -4
	h = l0 + q
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = N & q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O&3 | r
	P = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	t = Q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R + -1
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S & 1
f:
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	if i <= -1 {
		goto g
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = i + 1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if U == T {
		goto h
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if j == 1 {
		goto i
	}
	u = j
j:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(u)
	if j != 1 {
		goto a
	}
	X = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(v)
	if v == w {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[106]))
	if y == x {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	Y = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = z
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(z)
	k = x
m:
	l = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto c
	}
	Fn2143(m, l)
	a = m.M
c:
	D = k + 4
	if y<<2 != D {
		k = D
		goto m
	}
	if Y == 0 {
		goto a
	}
	Fn12724(m, A)
	a = m.M
a:
	m.G0 = f + 16
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		Fn12725(m, ab)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto o
	}
	if b == 20218840 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		o = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if G != 0 {
		o = G
		goto b
	}
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = 19766744
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8589(m, 16780778, c+8, 19766764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[o].(func(*base.Module, int32))(m, l0)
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
	Fn2143(m, e)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ag + -1
	return
o:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G0
	n = ae - 16
	m.G0 = n
	if i != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, n+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = V
	goto j
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(Z)
	goto a
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if H != 0 {
		o = H
		goto b
	}
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = 19766780
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16780778, d+8, 19766820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, g, h, e, o, c int32
	var f, p, q, r, s, t, u, i int64
	j = m.G0
	b = j - 80
	m.G0 = b
	Fn9699(m, b+8, l1)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if p != 1 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 80
	return
c:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	i = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(i)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(i)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if !(4294967295 < uint64(f)) {
		*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(f)
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 64
	k = Fn8808(m, b+8, 19643112, 38)
	a = m.M
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	d = Fn12722(m, 12)
	a = m.M
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19767068
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	e = h
	goto a
}
func Fn8950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, s, f, k, p, t, U, u, V, h, W, d, v, w int32
	var X, Y, x, l, y, Z, g, aa, q, z, n, ab, ac, A, ad, e int32
	var ae, B, c, C, af, ag, D, E, r, F, o, ah, ai, G, H, I int32
	var aj, J, i, ak, al, K, L, am, an, j, ao, ap, N, O int32
	var P, aq, Q, R, ar, as int64
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	P = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b+8)
	Fn8586(m, b+52, 16777605, b+16)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f != 0 {
		goto i
	}
	p = 1
g:
	if l4 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < 1073741824 {
		goto j
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Fn9144(m, b+52, U)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741824 <= u {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aq = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	h = b + 16
	W = m.G0
	d = W - 32
	m.G0 = d
	v = Fn8811(m)
	a = m.M
	Fn8791(m, d+4, h)
	a = m.M
	if v == 2 {
		goto l
	}
	Fn4820(m, v)
	a = m.M
l:
	w = -1
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	x = Y + w
	*(*int32)(unsafe.Add(a, _consts[101])) = x
	l = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if l == X {
		goto c
	}
	if 0 < x {
		goto m
	}
	Fn8964(m, 19582480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t + 1
	goto h
n:
	Fn8566(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = Fn12722(m, f)
	a = m.M
	if k == 0 {
		goto n
	}
	if f == 0 {
		p = k
		goto g
	}
	base.MemoryCopy(m, k, s, f)
	p = k
	goto g
o:
	c = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 2 {
		goto d
	}
	if C != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ag
q:
	Fn12724(m, J)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i == 0 {
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	if ak < al {
		goto r
	}
	Fn8596(m, i)
	a = m.M
a:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am < 1 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12724(m, an)
	a = m.M
s:
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j == 0 {
		goto b
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	if ao < ap {
		goto t
	}
	Fn8596(m, j)
	a = m.M
u:
	if T != 0 {
		Fn12725(m, s)
		a = m.M
	}
	m.G0 = b + 64
	return
c:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Z != -1 {
		goto v
	}
	z = w
	R = 0
w:
	n = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if n == 0 {
		goto e
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[101]))
	if ab < ac {
		goto x
	}
	Fn8964(m, 19582480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	goto c
e:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	ar = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	e = Fn12721(m, 32)
	a = m.M
	if e == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	as = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19592260
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	m.G0 = d + 32
	goto o
z:
	Fn8629(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if g != 0 {
		goto A
	}
	Q = 1
B:
	z = g
	R = base.I64_extend_i32_u(g)<<32 | Q
	goto w
A:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	q = Fn12721(m, g)
	a = m.M
	if q == 0 {
		goto z
	}
	if g == 0 {
		goto C
	}
	base.MemoryCopy(m, q, aa, g)
C:
	Q = base.I64_extend_i32_u(q)
	goto B
x:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	goto e
y:
	Fn8566(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		goto D
	}
	r = D
	F = E
E:
	o = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[101]))
	if ah < ai {
		goto F
	}
	Fn8596(m, o)
	a = m.M
f:
	I = F + -1
	if I != 0 {
		r = r + 4
		F = I
		goto E
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj == 0 {
		goto d
	}
	J = D
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		goto f
	}
	Fn2143(m, o)
	a = m.M
	goto f
r:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	Fn2143(m, i)
	a = m.M
	goto a
b:
	goto u
t:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
	goto b
}
func Fn8995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, d, e, f, r, s, t, g, h int32
	var u, c int32
	var v, w, i int64
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	k = Fn8807(m, l1, b+28)
	a = m.M
	if k != 0 {
		u = m.G0
		c = u - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		i = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(i)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(i)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+16, 20091028)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		v = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b)
		Fn8586(m, b+28, 16780778, b+16)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if n == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+4))
			Fn12725(m, o)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
		w = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if q == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			if e == 0 {
				s = 0
				t = *(*int32)(unsafe.Add(a, _consts[101]))
				if s < t {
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
				} else {
					Fn8596(m, d)
					a = m.M
				}
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(d)))
				if f == 0 {
				} else {
					m.T0[f].(func(*base.Module, int32))(m, e)
					a = m.M
				}
				r = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if r == 0 {
				} else {
					Fn12725(m, e)
					a = m.M
				}
			}
		}
		m.G0 = b + 48
		return
	}
}
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, j, u, v, w, c, x, e, k, l, y, d, f int32
	var n, o, z, p, q, g, h, A, B, C, D, E, i, F, G, H int32
	var I, J int32
	var K, L, N, O, P int64
	r = m.G0
	b = r - 80
	m.G0 = b
	Fn9141(m, b+8, l3, l2, l6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 1 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8995(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
f:
	Fn8589(m, 19780656, 81, 19581836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9143(m, b+8, l1, j, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != -1 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w == 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(x-e) {
		i = e
		goto c
	}
	k = 2
	l = 1
	y = m.G0
	d = y - 16
	m.G0 = d
	f = k + e
	if uint32(k) <= uint32(f) {
		goto g
	}
	n = 0
	Fn8629(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 4294967293 < uint32(t+-1) {
		goto a
	}
	Fn12725(m, j)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(J)
	goto d
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 2
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 8250
	*(*uint16)(unsafe.Add(a, uint32(F+i))) = uint16(G)
	Fn8991(m, b+8, l5, l4, c, l6)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == -1 {
		goto h
	}
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = E
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 8
	q = o << 1
	if uint32(f) < uint32(q) {
		goto j
	}
	g = f
k:
	if uint32(g) < uint32(p) {
		goto l
	}
	h = g
m:
	Fn8631(m, d+4, o, z, h, l, l)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A != 1 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, B, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = q
	goto k
l:
	h = p
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.G0 = d + 16
	goto i
}
func Fn9259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9227(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9227(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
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
	r = Fn9272(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9272(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9272(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9272(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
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
	r = Fn9227(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9227(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9311(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9311(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, r, R, d, s, S, T, U, t, u, e, V, v, w, W int32
	var x, X, y, z, Y, A, B, C, Z, h, D, E, F, i, j, k int32
	var l, aa, ab, ac, G, n, ad, ae, af, ag, f, H, I, ah, ai, aj int32
	var ak, o, J, al, K, c, am, g, p, L, an, q, ao, ap, N, O int32
	var P int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	_ = Y
	Q = m.G0
	b = Q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	r = b + 44
	R = m.G0
	d = R - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 20194384 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if S&536870912 != 0 {
		goto b
	}
	T = Fn2626(m, s, 20194384)
	a = m.M
	if T != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8682(m, b, l)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa == 0 {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	N = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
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
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ap)
	N = 0
	goto k
i:
	ao = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
	goto a
h:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	G = ac + 88
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if n == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[109]))
	if ae == 2 {
		goto n
	}
	af = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = af
	I = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 95
	ah = *(*int32)(unsafe.Add(a, _consts[109]))
	if ah != 2 {
		goto o
	}
	Fn4272(m, I)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = H
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aj == ai {
		goto f
	}
	Fn8558(m)
	a = m.M
f:
	m.G0 = f + 16
n:
	ak = *(*int32)(unsafe.Add(a, _consts[110]))
	if ad == ak {
		goto l
	}
	o = b + 56
	J = 0
	al = m.G0
	K = 48
	c = al - K
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(J)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(am)
	Fn11410(m, c+36, c+47)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ax
	m.G0 = c + K
p:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	q = b + 56
	ay = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	goto a
b:
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if U != 20226624 {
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
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if V == v {
		goto r
	}
	Fn4104(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	k = -1
	goto e
g:
	Z = Fn1780(m, l1, l2, C, d+12)
	a = m.M
	if Z != -3 {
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
	Y = Fn4102(m, z, y, d)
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
	W = Fn2626(m, w, 20194384)
	a = m.M
	if W != 0 {
		goto v
	}
	x = 17038173
w:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x
	z = X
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
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, g, d, k, e, f, l, n, o, p, q, c int32
	var r, h, i int64
	j = m.G0
	b = j - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483588 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto c
	}
	f = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
d:
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(h)%64) | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<(uint(h)%64) | base.I64_extend_i32_u(b+8)
	Fn8586(m, l0, 16777217, b+40)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12725(m, p)
		a = m.M
	}
	m.G0 = b + 64
	return
e:
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	i = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(i)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(i)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8566(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	l = Fn9370(m, g, b+40)
	a = m.M
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	r = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	goto d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = Fn12722(m, d)
	a = m.M
	if e == 0 {
		goto f
	}
	if d == 0 {
		f = e
		goto a
	}
	base.MemoryCopy(m, e, k, d)
	f = e
	goto a
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, e, o, d, F, G, p, H, I, J, c, l, K, L, N, q int32
	var r, O, n, P, Q, s, h, R, S, T, U, f, t, u, V, W int32
	var X, Y, i, v, Z, w, b, aa, x, g, j, y, k, z, A, B int32
	var C int32
	var ab, ac, ad, ae, af, ag, ah, ai, D int64
	E = m.G0
	e = E - 48
	m.G0 = e
	o = 0
	d = Fn3049(m, 20090074, 5, 1, o, o)
	a = m.M
	if d == 0 {
		goto f
	}
	if -1 < l3 {
		goto g
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, G, 16908986)
	a = m.M
	c = F
a:
	if c == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if K&32 != 0 {
		goto i
	}
	if l == 20194384 {
		goto j
	}
	L = Fn2626(m, l, 20194384)
	a = m.M
	if L == 0 {
		goto k
	}
j:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, N, 16792923)
	a = m.M
	n = -1
b:
	if -1 < n {
		D = 0
		goto l
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	s = Q + 88
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if h == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if S == 2 {
		goto n
	}
	T = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = T
	u = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	if V != 2 {
		goto o
	}
	Fn4272(m, u)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = t
	X = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if X == W {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = f + 16
n:
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	if R == Y {
		goto p
	}
	i = e + 8
	v = 0
	Z = m.G0
	w = 48
	b = Z - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(v)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aa)
	Fn11410(m, b+36, b+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ae
	m.G0 = b + w
q:
	k = e + 8
	af = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	D = 1
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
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
	m.G0 = e + 48
	return
p:
	Fn8565(m, h)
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
f:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2 != 0 {
		p = 0
		H = Fn3049(m, l2, l3, 1, p, p)
		a = m.M
		c = H
		goto a
	}
	if l3 == 0 {
		c = 20276568
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, J, 16909038)
	a = m.M
	c = I
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
s:
	O = Fn1791(m, l1, d, c)
	a = m.M
	n = O
	goto b
k:
	Fn4146(m, 16961811, 2799)
	a = m.M
	n = -1
	goto b
m:
	x = 8
	g = e + x
	j = Fn12721(m, x)
	a = m.M
	if j != 0 {
		goto t
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11405(m, f+4)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19766508
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	goto q
}
func Fn9543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, ad, ae, af, ag, f, n, x, ah, y, z, A, B, C, D, ai int32
	var o, p, E, F, G, aj, q, H, g, I, J, K, L, r, s, N int32
	var ak, h, i, al, am, O, b, P, Q, R, S, t, T, an, U, ao int32
	var c, u, V, ap, j, k, aq, ar, W, d, X, Y, Z, aa, v, ab int32
	var as, ac, at, e, au, av, aw, w int32
	_, _ = ah, au
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l <= -1 {
		goto e
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = l + 1
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ae == ad {
		goto f
	}
	af = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	n = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if n == 1 {
		goto g
	}
	x = n
h:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(x)
	if n != 1 {
		goto a
	}
	ah = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(y)
	if y == z {
		goto i
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[106]))
	if B == A {
		goto j
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[107]))
	ai = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = C
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(C)
	o = A
k:
	p = *(*int32)(unsafe.Add(a, uint32(D+o)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		goto b
	}
	Fn2143(m, p)
	a = m.M
b:
	G = o + 4
	if B<<2 != G {
		o = G
		goto k
	}
	if ai == 0 {
		goto a
	}
	Fn12724(m, D)
	a = m.M
a:
	m.G0 = f + 16
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I < 1073741824 {
		L = I
		r = g
		goto c
	}
	s = g
d:
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = N + 1
n:
	ak = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	if i == ak {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112]))) = am + -1
	Fn2196(m, i)
	a = m.M
	b = i
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	base.MemoryFill(m, b+16, int32(0), int32(12))
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	T = b + -4
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | an&3
	U = P + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	c = b
q:
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 20151784
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
s:
	ap = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if k == ap {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = ar + -1
	Fn2196(m, k)
	a = m.M
	d = k
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	base.MemoryFill(m, d+16, int32(0), int32(8))
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = v
	ab = d + -4
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | as&3
	ac = X + 3824
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	e = d
v:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[101]))
		*(*int32)(unsafe.Add(a, _consts[101])) = av + -1
		return e
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G0
	w = aw - 16
	m.G0 = w
	if l != -1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, w+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = af
	goto h
j:
	aj = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aj)
	goto a
i:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	s = r
	goto d
m:
	J = 20199788
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < K {
		s = J
		goto d
	}
	L = K
	r = J
	goto c
x:
	c = 0
	goto q
o:
	O = Fn4221(m, 20217248, 3)
	a = m.M
	if O != 0 {
		b = O
		goto p
	}
	goto x
y:
	e = 0
	goto v
t:
	W = Fn4221(m, 20217248, 2)
	a = m.M
	if W != 0 {
		d = W
		goto u
	}
	goto y
w:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, j, u, v, w, c, x, e, k, l, y, d, f int32
	var n, o, z, p, q, g, h, A, B, C, D, E, i, F, G, H int32
	var I, J int32
	var K, L, N, O, P int64
	r = m.G0
	b = r - 80
	m.G0 = b
	Fn9141(m, b+8, l3, l2, l6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 1 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8995(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
f:
	Fn8589(m, 19780656, 81, 19581836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9590(m, b+8, l1, j, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != -1 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if w == 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(x-e) {
		i = e
		goto c
	}
	k = 2
	l = 1
	y = m.G0
	d = y - 16
	m.G0 = d
	f = k + e
	if uint32(k) <= uint32(f) {
		goto g
	}
	n = 0
	Fn8629(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 4294967293 < uint32(t+-1) {
		goto a
	}
	Fn12725(m, j)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(J)
	goto d
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 2
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 8250
	*(*uint16)(unsafe.Add(a, uint32(F+i))) = uint16(G)
	Fn8990(m, b+8, l5, l4, c, l6)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == -1 {
		goto h
	}
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = E
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 8
	q = o << 1
	if uint32(f) < uint32(q) {
		goto j
	}
	g = f
k:
	if uint32(g) < uint32(p) {
		goto l
	}
	h = g
m:
	Fn8631(m, d+4, o, z, h, l, l)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A != 1 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, B, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = q
	goto k
l:
	h = p
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.G0 = d + 16
	goto i
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, e, z, b, A, B, h, f, C, c, i, o, p, D, q, r int32
	var j, k, E, F, G, H, I, l, J, K, L, N, O, s, n, P int32
	var d, t, Q, u, R, v, w, x, S, T, U, V, g int32
	y = m.G0
	e = y - 16
	m.G0 = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if A == 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != h {
		l = h
		goto b
	}
	f = 1
	C = m.G0
	c = C - 16
	m.G0 = c
	i = f + h
	if uint32(f) <= uint32(i) {
		goto e
	}
	o = 0
	Fn8629(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(g+15)
	Fn8589(m, 16780778, g, 19582288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8589(m, 19780656, 81, 19581660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(O)+180))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(P)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Q = Fn8686(m, s, n, e+12)
	a = m.M
	u = Q & 255
	if u != 39 {
		v = u
		goto h
	}
	R = Fn8687(m, s, n)
	a = m.M
	v = R & 255
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9040(m, l0, v, S, b, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = U + 1
	m.G0 = e + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 44
	*(*uint8)(unsafe.Add(a, uint32(J+l))) = uint8(K)
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = I
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 8
	r = p << 1
	if uint32(i) < uint32(r) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(q) {
		goto l
	}
	k = j
m:
	Fn8631(m, c+4, p, D, k, f, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = r
	goto k
l:
	k = q
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	m.G0 = c + 16
	goto i
}
func Fn9609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, e, z, b, A, B, h, f, C, c, i, o, p, D, q, r int32
	var j, k, E, F, G, H, I, l, J, K, L, N, O, s, n, P int32
	var d, t, Q, u, R, v, w, x, S, T, U, V, g int32
	y = m.G0
	e = y - 16
	m.G0 = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if A == 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != h {
		l = h
		goto b
	}
	f = 1
	C = m.G0
	c = C - 16
	m.G0 = c
	i = f + h
	if uint32(f) <= uint32(i) {
		goto e
	}
	o = 0
	Fn8629(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(g+15)
	Fn8589(m, 16780778, g, 19582288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8589(m, 19780656, 81, 19581660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(O)+180))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(P)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Q = Fn8686(m, s, n, e+12)
	a = m.M
	u = Q & 255
	if u != 39 {
		v = u
		goto h
	}
	R = Fn8687(m, s, n)
	a = m.M
	v = R & 255
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9004(m, l0, v, S, b, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = U + 1
	m.G0 = e + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 44
	*(*uint8)(unsafe.Add(a, uint32(J+l))) = uint8(K)
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = I
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 8
	r = p << 1
	if uint32(i) < uint32(r) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(q) {
		goto l
	}
	k = j
m:
	Fn8631(m, c+4, p, D, k, f, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = r
	goto k
l:
	k = q
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	m.G0 = c + 16
	goto i
}
func Fn9616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, f, h, B, q, C, i, j, D, E, g, F, r, k int32
	var s, t, n, o, d, G, H, I, l, J, u, v, w, K, c int32
	var e, p, x, L, N, y int64
	_ = F
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	f = A
b:
	if f == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	B = base.B2i32(h == f)
	if h == f {
		goto d
	}
	q = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = q
	if B == 0 {
		f = h
		goto b
	}
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+240)))
	if 1024 < uint64(e) {
		goto f
	}
	d = base.I32_wrap_i64(e)<<4 + 20253584
a:
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	G = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = G + -1
	w = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 48
	return
g:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(y)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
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
	H = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if H != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	l = Fn12722(m, 12)
	a = m.M
	if l == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l))) = N
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	w = v
	goto h
d:
	q = f + 1
	goto e
f:
	if 1073741823 < uint64(e) {
		goto k
	}
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == C {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = E + -1
	Fn2196(m, j)
	a = m.M
	k = j
m:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = base.I32_wrap_i64(e)
	s = 8
	*(*int32)(unsafe.Add(a, uint32(k+s))) = s
	d = k
	goto a
k:
	if uint64(e) < 1152921504606846976 {
		goto n
	}
	t = 3
o:
	n = Fn1645(m, t)
	a = m.M
	if n != 0 {
		goto p
	}
	d = 0
	goto a
l:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		F = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = r + 1
q:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	k = g
	goto m
p:
	p = e
	o = n + 12
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(p) & 1073741823
	x = int64(uint64(p) >> 30)
	if x != 0 {
		p = x
		o = o + 4
		goto r
	}
	d = n
	goto a
n:
	t = 2
	goto o
}
func Fn9716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, c, l, Z, aa, ab, ac, i, n, y, ad, z, A, B, C, D int32
	var E, ae, o, p, F, G, H, af, ag, ah, h, e, ai, b, j, I int32
	var aj, ak, al, J, K, L, q, N, O, P, r, Q, am, an, s, t int32
	var ao, ap, R, aq, ar, as, f, at, au, u, S, av, aw, T, k, U int32
	var V, ax, g, ay, az, v, aA, aB, aC, w, aD, d, aE int32
	var W, x, X, aF int64
	_, _, _ = ad, aj, aA
	Y = m.G0
	c = Y - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l <= -1 {
		goto g
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = l + 1
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aa == Z {
		goto h
	}
	ab = 0
	ac = m.G0
	i = ac - 16
	m.G0 = i
	n = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if n == 1 {
		goto i
	}
	y = n
j:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(y)
	if n != 1 {
		goto b
	}
	ad = 0
	z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	A = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(z)
	if z == A {
		goto k
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[106]))
	if C == B {
		goto l
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[107]))
	ae = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = D
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(D)
	o = B
m:
	p = *(*int32)(unsafe.Add(a, uint32(E+o)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		goto d
	}
	Fn2143(m, p)
	a = m.M
d:
	H = o + 4
	if C<<2 != H {
		o = H
		goto m
	}
	if ae == 0 {
		goto b
	}
	Fn12724(m, E)
	a = m.M
b:
	m.G0 = i + 16
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn8621(m, c+8, 19596592, l1, l2, l3, c+4, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 0 {
		goto o
	}
	h = c + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = m.G0
	b = ai - 64
	m.G0 = b
	if e != 0 {
		goto p
	}
	j = Fn12721(m, 3)
	a = m.M
	if j == 0 {
		goto q
	}
	I = 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	aj = 0
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ak)
	al = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(al)
r:
	m.G0 = b + 64
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if -1 < t {
		goto s
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, ap, 16908986)
	a = m.M
	f = ao
c:
	if f == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 0 {
		v = f
		goto e
	}
	Fn12725(m, s)
	a = m.M
	v = f
e:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = aB + -1
	m.G0 = c + 48
	return v
t:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aD = m.G0
	d = aD - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19760532
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19760612
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G0
	w = aC - 16
	m.G0 = w
	if l != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, w+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = ab
	goto j
l:
	af = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(af)
	goto b
k:
	Fn10196(m, i+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if au != 1 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if S != 0 {
		goto w
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	T = aw + 88
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	if k == av {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	Fn2143(m, k)
	a = m.M
a:
	v = 0
	goto e
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	aF = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(h))) = aF
	goto r
q:
	Fn8629(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if -1 < e {
		goto x
	}
	J = 20103613
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = base.I32_div_s(e, int32(3600))
	if e < -3599 {
		goto z
	}
	L = K
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	q = 60
	N = base.I32_div_s(e, q)
	O = base.I32_rem_s(N, q)
	P = O >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O ^ P - P
	W = 32
	x = base.I64_extend_i32_u(int32(4663)) << (uint(W) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x | base.I64_extend_i32_u(b+24)
	X = base.I64_extend_i32_u(b + 16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(W)%64) | X
	Fn8586(m, b+4, 19596111, b+32)
	a = m.M
	r = e - N*q
	if r == 0 {
		goto f
	}
	Q = r >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r ^ Q - Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x | X
	am = Fn8793(m, b+4, 19619176, 19596129, b+32)
	a = m.M
	if am == 0 {
		goto f
	}
	Fn8595(m, 19596139, 35, b+63, 19590532, 19596176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	J = 19631328
	goto y
z:
	L = 0 - K
	goto A
s:
	if s != 0 {
		R = 0
		aq = Fn3049(m, s, t, 1, R, R)
		a = m.M
		f = aq
		goto c
	}
	if t == 0 {
		f = 20276568
		goto c
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, as, 16909038)
	a = m.M
	f = ar
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, uint32(u+4)))
	az = *(*int32)(unsafe.Add(a, uint32(u+12)))
	Fn8562(m, S, ay, az)
	a = m.M
	goto a
v:
	ax = m.G0
	g = ax - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8589(m, 16780778, g+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, j, N, g, B, h, O, d, P, k, Q, R, e, C, S int32
	var T, l, n, U, o, D, V, W, p, q, X, r, E, Y, s, Z int32
	var aa, ab, ac, t, F, i, ad, f, G, ae, af, u, v, ag, w, H int32
	var ah, ai, x, y, aj, z, I, ak, A, al, am, an, ao, J, K, ap int32
	var aq, ar, as, at, c int32
	var au int64
	L = m.G0
	b = L - 32
	m.G0 = b
	j = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if N != j {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 20103659, 4)
	a = m.M
	if O != 0 {
		c = j
		goto a
	}
	d = l0 + 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto e
	}
	k = 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19631423, k)
	a = m.M
	if Q != 0 {
		c = k
		goto a
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto f
	}
	if C&67108864 != 0 {
		goto g
	}
	S = Fn9872(m, d, l1)
	a = m.M
	s = S
b:
	m.G0 = e + 16
	if s != 0 {
		c = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	J = Z
	K = ab
h:
	ap = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 19777040, 1)
	a = m.M
	c = ap
a:
	m.G0 = b + 32
	return c
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 20103655, 4)
	a = m.M
	c = at
	goto a
e:
	ac = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19631424, 2)
	a = m.M
	if ac != 0 {
		c = j
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	ad = m.G0
	f = ad - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto i
	}
	if G&67108864 != 0 {
		goto j
	}
	ae = Fn9872(m, d, i)
	a = m.M
	A = ae
c:
	m.G0 = f + 16
	if A != 0 {
		c = t
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 19631421, 2)
	a = m.M
	if ao != 0 {
		c = t
		goto a
	}
	J = g
	K = h
	goto h
g:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	p = 5
	q = W
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(e+12+p+-2))) = uint8(X)
	r = p + -1
	E = int32(uint32(q)>>4) & 4095
	if E != 0 {
		p = r
		q = E
		goto k
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, e+12+r+-1, 5-r)
	a = m.M
	s = Y
	goto b
f:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	l = 5
	n = T
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+l+-2))) = uint8(U)
	o = l + -1
	D = int32(uint32(n)>>4) & 4095
	if D != 0 {
		l = o
		n = D
		goto l
	}
	V = Fn9158(m, l1, 1, 20107708, 2, e+8+o+-1, 5-o)
	a = m.M
	s = V
	goto b
j:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	x = 5
	y = ai
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(f+12+x+-2))) = uint8(aj)
	z = x + -1
	I = int32(uint32(y)>>4) & 4095
	if I != 0 {
		x = z
		y = I
		goto m
	}
	ak = Fn9158(m, i, 1, 20107708, 2, f+12+z+-1, 5-z)
	a = m.M
	A = ak
	goto c
i:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = 5
	v = af
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+u+-2))) = uint8(ag)
	w = u + -1
	H = int32(uint32(v)>>4) & 4095
	if H != 0 {
		u = w
		v = H
		goto n
	}
	ah = Fn9158(m, i, 1, 20107708, 2, f+8+w+-1, 5-w)
	a = m.M
	A = ah
	goto c
}
func Fn9884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9885(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9885(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 2 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9905(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9905(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == -1 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9913(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9913(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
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
	r = Fn9916(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9916(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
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
	r = Fn9918(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9918(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, d, i, e, p, j, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = 1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if o != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	j = l0 + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9928(m, j, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
		c = f
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9928(m, j, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 2 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9916(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9916(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
		goto b
	}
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
	r = Fn9935(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9935(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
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
	r = Fn9944(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9944(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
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
	r = Fn9293(m, b+12, l1)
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
	w = Fn9293(m, b+12, b+32)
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
func Fn9955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == -2 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9956(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn9956(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -2 {
		goto b
	}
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
	r = Fn9956(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9956(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
		goto b
	}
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
	r = Fn9961(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9961(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn9981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -2 {
		goto b
	}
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
	r = Fn9982(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9982(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn10059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c, t, U, d, u, V, W, X, w, x, e, Y, y, z, Z int32
	var A, aa, B, C, ab, D, E, F, ac, h, G, H, I, i, j, k int32
	var l, J, v, n, o, K, L, ad, ae, N, p, af, ag, ah, ai, f int32
	var O, P, aj, ak, al, am, q, Q, an, R, b, ao, g, r, S, s int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	_ = ab
	T = m.G0
	c = T - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	t = c + 44
	U = m.G0
	d = U - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20194384 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if V&536870912 != 0 {
		goto b
	}
	W = Fn2626(m, u, 20194384)
	a = m.M
	if W != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	k = -1
e:
	m.G0 = d + 16
	if k < 0 {
		goto h
	}
	if k == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn9484(m, c, l)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if J != 0 {
		goto j
	}
	v = 4
k:
	n = l0 + v
	o = c + v
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = as
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto a
	}
	Fn2143(m, l)
	a = m.M
a:
	m.G0 = c + 96
	return
l:
	Fn8565(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	goto a
h:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	N = ae + 88
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad
	if p == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	if ag == 2 {
		goto n
	}
	ah = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ah
	P = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 95
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
	if aj != 2 {
		goto o
	}
	Fn4272(m, P)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = O
	al = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if al == ak {
		goto f
	}
	Fn8558(m)
	a = m.M
f:
	m.G0 = f + 16
n:
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	if af == am {
		goto l
	}
	q = c + 56
	Q = 0
	an = m.G0
	R = 48
	b = an - R
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Q)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ao)
	Fn11410(m, b+36, b+47)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aw
	m.G0 = b + R
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = c + 56
	ax = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if X != 20226624 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if w != -1 {
		F = w
		goto g
	}
q:
	x = Fn2164(m, l2)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	e = Fn4124(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if Y == y {
		goto r
	}
	Fn4104(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	k = -1
	goto e
g:
	ac = Fn1780(m, l1, l2, F, d+12)
	a = m.M
	if ac != -3 {
		goto s
	}
	i = 0
	j = -1
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	k = j
	goto e
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20194384 {
		goto t
	}
	B = 17038132
	C = y
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ab = Fn4102(m, C, B, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
	goto c
t:
	Z = Fn2626(m, z, 20194384)
	a = m.M
	if Z != 0 {
		goto v
	}
	A = 17038173
w:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A
	C = aa
	goto u
v:
	A = 17038132
	goto w
s:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		G = 0
		i = G
		j = G
		goto d
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = h
		j = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = h
	j = H
	goto d
j:
	v = 8
	goto k
m:
	g = c + 56
	r = Fn12721(m, 8)
	a = m.M
	if r != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19766508
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(S)
	goto p
}
func Fn10250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, ad, ae, af, ag, f, n, x, ah, y, z, A, B, C, D, ai int32
	var o, p, E, F, G, aj, q, H, g, I, J, K, L, r, s, N int32
	var ak, h, i, al, am, O, b, P, Q, R, S, t, T, an, U, ao int32
	var c, u, V, ap, j, k, aq, ar, W, d, X, Y, Z, aa, v, ab int32
	var as, ac, at, e, au, av, aw, w int32
	_, _ = ah, au
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l <= -1 {
		goto e
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = l + 1
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ae == ad {
		goto f
	}
	af = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	n = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if n == 1 {
		goto g
	}
	x = n
h:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(x)
	if n != 1 {
		goto a
	}
	ah = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(y)
	if y == z {
		goto i
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[106]))
	if B == A {
		goto j
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[107]))
	ai = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[106])) = C
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(C)
	o = A
k:
	p = *(*int32)(unsafe.Add(a, uint32(D+o)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		goto b
	}
	Fn2143(m, p)
	a = m.M
b:
	G = o + 4
	if B<<2 != G {
		o = G
		goto k
	}
	if ai == 0 {
		goto a
	}
	Fn12724(m, D)
	a = m.M
a:
	m.G0 = f + 16
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I < 1073741824 {
		L = I
		r = g
		goto c
	}
	s = g
d:
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = N + 1
n:
	ak = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	if i == ak {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112]))) = am + -1
	Fn2196(m, i)
	a = m.M
	b = i
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	base.MemoryFill(m, b+16, int32(0), int32(12))
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	T = b + -4
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | an&3
	U = P + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	c = b
q:
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 20151784
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
s:
	ap = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if k == ap {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = ar + -1
	Fn2196(m, k)
	a = m.M
	d = k
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	base.MemoryFill(m, d+16, int32(0), int32(8))
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = v
	ab = d + -4
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | as&3
	ac = X + 3824
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	e = d
v:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[101]))
		*(*int32)(unsafe.Add(a, _consts[101])) = av + -1
		return e
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G0
	w = aw - 16
	m.G0 = w
	if l != -1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, w+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = af
	goto h
j:
	aj = 0
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(aj)
	goto a
i:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	s = r
	goto d
m:
	J = 20199788
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < K {
		s = J
		goto d
	}
	L = K
	r = J
	goto c
x:
	c = 0
	goto q
o:
	O = Fn4221(m, 20217248, 3)
	a = m.M
	if O != 0 {
		b = O
		goto p
	}
	goto x
y:
	e = 0
	goto v
t:
	W = Fn4221(m, 20217248, 2)
	a = m.M
	if W != 0 {
		d = W
		goto u
	}
	goto y
w:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, i, l, n, j, A, B, o, C, D, E, c, F, p, q int32
	var r, G, d, H, I, J, g, h, K, L, s, e, t, u, v, w int32
	var k, x, N, y, O, f int32
	var P, Q, R, S, T, U, V, W int64
	z = m.G0
	b = z - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < j {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, B, 16908986)
	a = m.M
	c = A
a:
	if c == 0 {
		goto f
	}
	Fn8736(m, b+40, l1+8, 19582380)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != 1 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4657))<<32 | base.I64_extend_i32_u(b+40)
	r = 32
	G = m.G0
	d = G - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16780147
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19608644
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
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
f:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if n != 0 {
		o = 0
		C = Fn3049(m, n, j, 1, o, o)
		a = m.M
		c = C
		goto a
	}
	if j == 0 {
		c = 20276568
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, E, 16909038)
	a = m.M
	c = D
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	if h == J {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))) = L + -1
	Fn2196(m, h)
	a = m.M
	e = h
j:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	base.MemoryFill(m, e+16, int32(0), int32(8))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	k = e + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	x = e + -4
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | N&3
	y = t + 3824
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	f = e
k:
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 80
	return
c:
	f = 0
	goto k
i:
	s = Fn4221(m, 20217248, 2)
	a = m.M
	if s != 0 {
		e = s
		goto j
	}
	goto c
	goto c
}
func Fn10430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, H, c, d, I, e, s, J, t, K, u, v, L, w, h, N int32
	var O, P, i, o, x, Q, p, y, R, S, z, T, A, U, V, B int32
	var j, W, X, Y, Z, f, C, D, aa, ab, ac, ad, k, E, ae, F int32
	var b, af, g, l, G, n, q int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	_ = K
	r = 0
	H = m.G0
	c = H - 96
	m.G0 = c
	d = c + 8
	I = m.G0
	e = I - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[120]))
	if s == r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	o = r
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.G0 = e + 48
	x = 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != x {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	q = x
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = c + 96
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	if J != 0 {
		goto c
	}
	t = Fn881(m, 16988856, 1)
	a = m.M
	if t == 0 {
		goto c
	}
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if u != 0 {
		goto g
	}
	v = t
h:
	*(*int32)(unsafe.Add(a, _consts[120])) = v
c:
	L = 0
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	if w == L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	o = 0
	goto a
g:
	v = u
	goto h
i:
	h = Fn4124(m)
	a = m.M
	if h == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	if O == 2 {
		goto k
	}
	Fn8559(m, e+47)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, _consts[110]))
	if N == P {
		goto l
	}
	Fn8560(m, e+8, h)
	a = m.M
m:
	i = e + 8
	ag = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	o = 1
	goto a
l:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8561(m, e+8)
	a = m.M
	goto m
n:
	Fn8565(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = 255
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if l5 != 0 {
		goto o
	}
	z = 20199788
p:
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1&p, l2&p, l3&p, l4, z, T)
	a = m.M
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	q = 0
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	z = S
	goto p
q:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	B = V + 88
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	if j == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, _consts[109]))
	if X == 2 {
		goto s
	}
	Y = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = Y
	D = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 95
	aa = *(*int32)(unsafe.Add(a, _consts[109]))
	if aa != 2 {
		goto t
	}
	Fn4272(m, D)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = C
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ac == ab {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = f + 16
s:
	ad = *(*int32)(unsafe.Add(a, _consts[110]))
	if W == ad {
		goto n
	}
	k = c + 56
	E = 0
	ae = m.G0
	F = 48
	b = ae - F
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(E)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(af)
	Fn11410(m, b+36, b+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ar
	m.G0 = b + F
u:
	n = c + 56
	as = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	q = 1
	goto b
r:
	g = c + 56
	l = Fn12721(m, 8)
	a = m.M
	if l != 0 {
		goto v
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11405(m, f+4)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19766508
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	goto u
}
func Fn10612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, h, r, s int32
	var t, u, v, w, x, c int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 2 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	g = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if o != 0 {
		c = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4765))<<32 | base.I64_extend_i32_u(l0+164)
	p = Fn8793(m, d, f, 16780778, b+8)
	a = m.M
	if p == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20103655, 4)
	a = m.M
	c = x
	goto a
b:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777040, 1)
	a = m.M
	c = t
	goto a
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4765))<<32 | base.I64_extend_i32_u(l0+164)
	r = Fn8793(m, b+8, 19631696, 16780778, b+24)
	a = m.M
	if r != 0 {
		c = h
		goto a
	}
	s = Fn9209(m, b+8, 19631421, 2)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn10614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, f, h, B, q, C, i, j, D, E, g, F, r, k int32
	var s, t, n, o, d, G, H, I, l, J, u, v, w, K, c int32
	var e, p, x, L, N, y int64
	_ = F
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	f = A
b:
	if f == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	B = base.B2i32(h == f)
	if h == f {
		goto d
	}
	q = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = q
	if B == 0 {
		f = h
		goto b
	}
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+232)))
	if 1024 < uint64(e) {
		goto f
	}
	d = base.I32_wrap_i64(e)<<4 + 20253584
a:
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	G = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = G + -1
	w = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 48
	return
g:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	y = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(y)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(y)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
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
	H = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if H != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	l = Fn12722(m, 12)
	a = m.M
	if l == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l))) = N
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	w = v
	goto h
d:
	q = f + 1
	goto e
f:
	if 1073741823 < uint64(e) {
		goto k
	}
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == C {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = E + -1
	Fn2196(m, j)
	a = m.M
	k = j
m:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = base.I32_wrap_i64(e)
	s = 8
	*(*int32)(unsafe.Add(a, uint32(k+s))) = s
	d = k
	goto a
k:
	if uint64(e) < 1152921504606846976 {
		goto n
	}
	t = 3
o:
	n = Fn1645(m, t)
	a = m.M
	if n != 0 {
		goto p
	}
	d = 0
	goto a
l:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		F = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = r + 1
q:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	k = g
	goto m
p:
	p = e
	o = n + 12
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(p) & 1073741823
	x = int64(uint64(p) >> 30)
	if x != 0 {
		p = x
		o = o + 4
		goto r
	}
	d = n
	goto a
n:
	t = 2
	goto o
}
func Fn10640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, g, i, q, r, s, f, t, j, k int32
	var u, c int32
	var v, w, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	if p == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = q + -1
f:
	m.G0 = b + 48
	return
g:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = m.G0
	c = u - 32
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
	r = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if r != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto f
c:
	h = d + 1
	goto d
}
func Fn10740(m *base.Module, l0 int32) {
	a := m.M
	var ai, b, l, h, r, v, c, s, w, x, y, d, z, aj, ak, n int32
	var al, am, A, B, C, an, ao, D, i, t, u, E, F, G, e, H int32
	var ap, aq, o, ar, as, I, J, K, at, L, j, N, O, P, f, Q int32
	var au, av, p, aw, ax, R, S, T, ay, U, V, W, k, X, Y, Z int32
	var aa, g, ab, az, aA, q, aB, aC, ac, ad, ae, aD, af int32
	var ag, aE, aF, ah, aG, aH int64
	ai = m.G0
	b = ai - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if h == r {
		goto a
	}
	if 4 < uint32(l) {
		goto g
	}
	v = h
	c = h*24 + l0 + 4
h:
	s = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	aE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	if base.I32_wrap_i64(ag) == -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto i
	}
	y = x
	d = w
j:
	Fn9350(m, d+16)
	a = m.M
	z = d + 56
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if aj == -1 {
		goto k
	}
	Fn9351(m, z)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak != -1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	if al < am {
		goto m
	}
	Fn8596(m, n)
	a = m.M
b:
	C = y + -1
	if C != 0 {
		y = C
		d = d + 72
		goto j
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 0 {
		goto n
	}
	Fn12724(m, w)
	a = m.M
n:
	if r != s {
		v = s
		c = c + 24
		goto h
	}
a:
	if 4 < uint32(l) {
		goto o
	}
	if l == 0 {
		goto f
	}
	L = l
	j = l0 + 4
p:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if O == 0 {
		goto q
	}
	P = O
	f = N
r:
	Fn9350(m, f+16)
	a = m.M
	Q = f + 56
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au == -1 {
		goto s
	}
	Fn9351(m, Q)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av != -1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[101]))
	if aw < ax {
		goto u
	}
	Fn8596(m, p)
	a = m.M
c:
	T = P + -1
	if T != 0 {
		P = T
		f = f + 72
		goto r
	}
q:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay == 0 {
		goto v
	}
	Fn12724(m, N)
	a = m.M
v:
	U = L + -1
	if U != 0 {
		L = U
		j = j + 24
		goto p
	}
f:
	m.G0 = b + 32
	return
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = h
	i = ao + h*24
w:
	t = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	aG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	if base.I32_wrap_i64(ah) == -1 {
		goto a
	}
	u = b + 8
	E = *(*int32)(unsafe.Add(a, uint32(u)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F == 0 {
		goto x
	}
	G = F
	e = E
y:
	Fn9350(m, e+16)
	a = m.M
	H = e + 56
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if ap == -1 {
		goto z
	}
	Fn9351(m, H)
	a = m.M
z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != -1 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[101]))
	if ar < as {
		goto B
	}
	Fn8596(m, o)
	a = m.M
d:
	K = G + -1
	if K != 0 {
		G = K
		e = e + 72
		goto y
	}
x:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if at == 0 {
		goto C
	}
	Fn12724(m, E)
	a = m.M
C:
	if r != t {
		D = t
		i = i + 24
		goto w
	}
	goto a
l:
	Fn9638(m, d)
	a = m.M
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto b
	}
	Fn2143(m, n)
	a = m.M
	goto b
A:
	Fn9638(m, e)
	a = m.M
	goto d
B:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto d
	}
	Fn2143(m, o)
	a = m.M
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if W == 0 {
		goto D
	}
	k = V
	X = W
E:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Z == 0 {
		goto F
	}
	aa = Z
	g = Y
G:
	Fn9350(m, g+16)
	a = m.M
	ab = g + 56
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if az == -1 {
		goto H
	}
	Fn9351(m, ab)
	a = m.M
H:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA != -1 {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[101]))
	if aB < aC {
		goto J
	}
	Fn8596(m, q)
	a = m.M
e:
	ae = aa + -1
	if ae != 0 {
		aa = ae
		g = g + 72
		goto G
	}
F:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if aD == 0 {
		goto K
	}
	Fn12724(m, Y)
	a = m.M
K:
	af = X + -1
	if af != 0 {
		k = k + 24
		X = af
		goto E
	}
D:
	Fn12725(m, V)
	a = m.M
	goto f
t:
	Fn9638(m, f)
	a = m.M
	goto c
u:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	Fn2143(m, p)
	a = m.M
	goto c
I:
	Fn9638(m, g)
	a = m.M
	goto e
J:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto e
	}
	Fn2143(m, q)
	a = m.M
	goto e
}
func Fn10789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, g, h, i, j, k, f, s, t, u, d, v, c, w int32
	var x, y, z, A, B, l, n, e, C, o, p int32
	var D, E int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if r == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	h = 19831980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	f = h
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if (s^11822|(t^46))&65535 != 0 {
		goto b
	}
	l = 19619288
	n = 9
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+16)
	Fn8586(m, b+36, 16778371, b+24)
	a = m.M
	e = Fn12722(m, 12)
	a = m.M
	if e == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	E = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 48
	return
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = B
	n = A
	goto e
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if u == 3 {
		goto a
	}
	d = l1 + 20
	v = m.G0
	c = v - 32
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch w + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+36)
	Fn8586(m, c+12, 16969124, c+24)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	D = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	z = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(z)
h:
	m.G0 = c + 32
	goto a
c:
	i = 8
	Fn9798(m, b+i, g+i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if j != 3 {
		goto b
	}
	f = k
	goto d
g:
	Fn8589(m, 19764202, 113, 19765716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, g, h, i, j, k, f, s, t, u, d, v, c, w int32
	var x, y, z, A, B, l, n, e, C, o, p int32
	var D, E int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if r == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	h = 19831980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	f = h
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if (s^11822|(t^46))&65535 != 0 {
		goto b
	}
	l = 19619316
	n = 10
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+16)
	Fn8586(m, b+36, 16778371, b+24)
	a = m.M
	e = Fn12722(m, 12)
	a = m.M
	if e == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	E = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 48
	return
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = B
	n = A
	goto e
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if u == 3 {
		goto a
	}
	d = l1 + 20
	v = m.G0
	c = v - 32
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch w + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+36)
	Fn8586(m, c+12, 16969239, c+24)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	D = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	z = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(z)
h:
	m.G0 = c + 32
	goto a
c:
	i = 8
	Fn9798(m, b+i, g+i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if j != 3 {
		goto b
	}
	f = k
	goto d
g:
	Fn8589(m, 19764202, 113, 19765716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, g, i, q, r, s, f, t, j, k int32
	var u, c int32
	var v, w, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	if p == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = q + -1
f:
	m.G0 = b + 48
	return
g:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = m.G0
	c = u - 32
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
	r = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if r != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto f
c:
	h = d + 1
	goto d
}
func Fn11249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, n, C, o, p, D, q, k, E, F, r, g, G, H, I int32
	var J, d, s, t, K, L, N, O, h, u, P, v, b, Q, w, e int32
	var i, x, j, R, f, l, y, S, T, U, z, A int32
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	B = m.G0
	c = B - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if -1 < l2 {
		o = l2
		goto c
	}
	C = Fn12684(m, l1)
	a = m.M
	o = C
c:
	p = n + 20
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 0
	k = Fn3123(m, n, l1, o, 1, q, q)
	a = m.M
	if -1 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D
d:
	if -1 < k {
		goto e
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	r = F + 88
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	if g == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	if H == 2 {
		goto g
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = I
	t = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	if K != 2 {
		goto h
	}
	Fn4272(m, t)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = s
	N = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if N == L {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = d + 16
g:
	O = *(*int32)(unsafe.Add(a, _consts[110]))
	if G == O {
		goto i
	}
	h = c + 8
	u = 0
	P = m.G0
	v = 48
	b = P - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Q)
	Fn11410(m, b+36, b+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	m.G0 = b + v
j:
	j = c + 8
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == 0 {
		goto l
	}
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != 0 {
		Fn12725(m, l)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	aa = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
e:
	m.G0 = c + 48
	return int32(uint32(k) >> 31)
i:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = 8
	e = c + w
	i = Fn12721(m, w)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11405(m, d+4)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(x)
	goto j
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[101]))
	if !(T < U) {
		Fn8596(m, f)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
}
func Fn11250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, e, c, E, F, G, s, H, I, f, p, J, K, q, j int32
	var L, N, t, k, O, P, Q, R, g, u, v, S, T, U, V, l int32
	var w, W, x, b, X, y, h, n, z, o, Y, i, r, A, Z, aa int32
	var ab, B, C int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak int64
	d = l1
	D = m.G0
	e = D - 48
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(d) < 1114112 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, E, 17039937)
	a = m.M
	j = -1
b:
	if -1 < j {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	t = N + 88
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	if k == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = *(*int32)(unsafe.Add(a, _consts[109]))
	if P == 2 {
		goto i
	}
	Q = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = Q
	v = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 47
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if S != 2 {
		goto j
	}
	Fn4272(m, v)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = u
	U = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if U == T {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = g + 16
i:
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	if O == V {
		goto k
	}
	l = e + 8
	w = 0
	W = m.G0
	x = 48
	b = W - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(X)
	Fn11410(m, b+36, b+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = af
	m.G0 = b + x
l:
	o = e + 8
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto n
	}
	m.T0[A].(func(*base.Module, int32))(m, r)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z != 0 {
		Fn12725(m, r)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	ah = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
g:
	m.G0 = e + 48
	return int32(uint32(j) >> 31)
k:
	Fn8565(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(F) < uint32(d) {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < G-s {
		f = s
		goto d
	}
o:
	H = Fn2995(m, c, 1, d)
	a = m.M
	if 0 <= H {
		goto p
	}
	j = -1
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch J + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+f<<2))) = d
	q = f
e:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = q + 1
	j = 0
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(c+20)))
	f = I
	goto d
r:
	*(*uint16)(unsafe.Add(a, uint32(p+f<<1))) = uint16(d)
	q = f
	goto e
q:
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(d)
	K = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = K
	goto e
h:
	y = 8
	h = e + y
	n = Fn12721(m, y)
	a = m.M
	if n != 0 {
		goto s
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11405(m, g+4)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19766508
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	goto l
m:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	if !(aa < ab) {
		Fn8596(m, i)
		a = m.M
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	Fn2143(m, i)
	a = m.M
	goto a
}
func Fn11296(m *base.Module, l0 int32) {
	a := m.M
	var y, c, l, z, d, n, A, e, o, B, f, p, C, g, q, D int32
	var h, r, E, i, s, F, j, t, u, k, b, G, H, v, w, x int32
	_, _, _, _, _, _, _, _ = y, z, A, B, C, D, E, F
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	if c != 0 {
		l = c
	} else {
		l = l0
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = l
	if c == 0 {
	} else {
		z = 0
		d = *(*int32)(unsafe.Add(a, _consts[122]))
		if d != 0 {
			n = d
		} else {
			n = l0
		}
		*(*int32)(unsafe.Add(a, _consts[122])) = n
		if d == 0 {
		} else {
			A = 0
			e = *(*int32)(unsafe.Add(a, _consts[123]))
			if e != 0 {
				o = e
			} else {
				o = l0
			}
			*(*int32)(unsafe.Add(a, _consts[123])) = o
			if e == 0 {
			} else {
				B = 0
				f = *(*int32)(unsafe.Add(a, _consts[124]))
				if f != 0 {
					p = f
				} else {
					p = l0
				}
				*(*int32)(unsafe.Add(a, _consts[124])) = p
				if f == 0 {
				} else {
					C = 0
					g = *(*int32)(unsafe.Add(a, _consts[125]))
					if g != 0 {
						q = g
					} else {
						q = l0
					}
					*(*int32)(unsafe.Add(a, _consts[125])) = q
					if g == 0 {
					} else {
						D = 0
						h = *(*int32)(unsafe.Add(a, _consts[126]))
						if h != 0 {
							r = h
						} else {
							r = l0
						}
						*(*int32)(unsafe.Add(a, _consts[126])) = r
						if h == 0 {
						} else {
							E = 0
							i = *(*int32)(unsafe.Add(a, _consts[127]))
							if i != 0 {
								s = i
							} else {
								s = l0
							}
							*(*int32)(unsafe.Add(a, _consts[127])) = s
							if i == 0 {
							} else {
								F = 0
								j = *(*int32)(unsafe.Add(a, _consts[128]))
								if j != 0 {
									t = j
								} else {
									t = l0
								}
								*(*int32)(unsafe.Add(a, _consts[128])) = t
								if j == 0 {
								} else {
									u = *(*int32)(unsafe.Add(a, uint32(l0+32)))
									k = 8
									for {
										b = *(*int32)(unsafe.Add(a, uint32(u+k)))
										if b == 0 {
										} else {
											G = 0
											H = *(*int32)(unsafe.Add(a, _consts[101]))
											if G < H {
												v = *(*int32)(unsafe.Add(a, uint32(b)))
												if 1073741823 < v {
												} else {
													w = v + -1
													*(*int32)(unsafe.Add(a, uint32(b))) = w
													if w != 0 {
													} else {
														Fn2143(m, b)
														a = m.M
													}
												}
											} else {
												Fn8596(m, b)
												a = m.M
											}
										}
										x = k + 16
										if x != 262152 {
											k = x
											continue
										}
										break
										break
									}
									Fn12725(m, u)
									a = m.M
									Fn12725(m, l0)
									a = m.M
								}
							}
						}
					}
				}
			}
		}
	}
	return
}
func Fn11466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, n, C, o, p, D, q, k, E, F, r, g, G, H, I int32
	var J, d, s, t, K, L, N, O, h, u, P, v, b, Q, w, e int32
	var i, x, j, R, f, l, y, S, T, U, z, A int32
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	B = m.G0
	c = B - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if -1 < l2 {
		o = l2
		goto c
	}
	C = Fn12684(m, l1)
	a = m.M
	o = C
c:
	p = n + 20
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 0
	k = Fn3123(m, n, l1, o, 1, q, q)
	a = m.M
	if -1 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D
d:
	if -1 < k {
		goto e
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	r = F + 88
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	if g == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	if H == 2 {
		goto g
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = I
	t = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	if K != 2 {
		goto h
	}
	Fn4272(m, t)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = s
	N = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if N == L {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = d + 16
g:
	O = *(*int32)(unsafe.Add(a, _consts[110]))
	if G == O {
		goto i
	}
	h = c + 8
	u = 0
	P = m.G0
	v = 48
	b = P - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Q)
	Fn11410(m, b+36, b+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	m.G0 = b + v
j:
	j = c + 8
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == 0 {
		goto l
	}
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != 0 {
		Fn12725(m, l)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	aa = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
e:
	m.G0 = c + 48
	return int32(uint32(k) >> 31)
i:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = 8
	e = c + w
	i = Fn12721(m, w)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11405(m, d+4)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(x)
	goto j
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[101]))
	if !(T < U) {
		Fn8596(m, f)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
}
func Fn11467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, e, c, E, F, G, s, H, I, f, p, J, K, q, j int32
	var L, N, t, k, O, P, Q, R, g, u, v, S, T, U, V, l int32
	var w, W, x, b, X, y, h, n, z, o, Y, i, r, A, Z, aa int32
	var ab, B, C int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak int64
	d = l1
	D = m.G0
	e = D - 48
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(d) < 1114112 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, E, 17039937)
	a = m.M
	j = -1
b:
	if -1 < j {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	t = N + 88
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	if k == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = *(*int32)(unsafe.Add(a, _consts[109]))
	if P == 2 {
		goto i
	}
	Q = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = Q
	v = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 47
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if S != 2 {
		goto j
	}
	Fn4272(m, v)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = u
	U = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if U == T {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = g + 16
i:
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	if O == V {
		goto k
	}
	l = e + 8
	w = 0
	W = m.G0
	x = 48
	b = W - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(X)
	Fn11410(m, b+36, b+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = af
	m.G0 = b + x
l:
	o = e + 8
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto n
	}
	m.T0[A].(func(*base.Module, int32))(m, r)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z != 0 {
		Fn12725(m, r)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	ah = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
g:
	m.G0 = e + 48
	return int32(uint32(j) >> 31)
k:
	Fn8565(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(F) < uint32(d) {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < G-s {
		f = s
		goto d
	}
o:
	H = Fn2995(m, c, 1, d)
	a = m.M
	if 0 <= H {
		goto p
	}
	j = -1
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch J + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+f<<2))) = d
	q = f
e:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = q + 1
	j = 0
	goto b
p:
	I = *(*int32)(unsafe.Add(a, uint32(c+20)))
	f = I
	goto d
r:
	*(*uint16)(unsafe.Add(a, uint32(p+f<<1))) = uint16(d)
	q = f
	goto e
q:
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(d)
	K = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = K
	goto e
h:
	y = 8
	h = e + y
	n = Fn12721(m, y)
	a = m.M
	if n != 0 {
		goto s
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11405(m, g+4)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19766508
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	goto l
m:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	if !(aa < ab) {
		Fn8596(m, i)
		a = m.M
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	Fn2143(m, i)
	a = m.M
	goto a
}
func Fn11601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, n, Q, b, D, E, R, d, i, F, t, e, o, p, q, G int32
	var S, T, u, U, v, H, I, V, r, w, J, W, x, X, y, Y int32
	var z, j, s, Z, K, k, aa, f, l, ab, ac, g, L, A, N int32
	var h, c, B, C, O int64
	P = m.G0
	n = P - 16
	m.G0 = n
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Q) <= uint32(b) {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto j
	}
	Fn12725(m, D)
	a = m.M
k:
	g = Fn12722(m, 52)
	a = m.M
	if g == 0 {
		goto l
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = C
	L = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	O = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = C
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = A
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	N = g
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	m.G0 = n + 16
	return
l:
	Fn11116(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = n + 4
	if b == 0 {
		goto g
	}
	F = b + -7
	if uint32(b) < uint32(F) {
		goto n
	}
	t = F
o:
	e = 0
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto q
	}
	if ((d+3)&-4-d-e)&3 != 0 {
		goto r
	}
	if uint32(t) <= uint32(e) {
		j = e
		goto h
	}
	q = e
s:
	G = d + q
	S = *(*int32)(unsafe.Add(a, uint32(G+4)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if (S|T)&-2139062144 != 0 {
		j = q
		goto h
	}
	u = q + 8
	if uint32(u) < uint32(t) {
		q = u
		goto s
	}
	j = u
h:
	if uint32(b) <= uint32(j) {
		k = j
		goto b
	}
	s = j
t:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d+s))))
	if Z < 0 {
		k = s
		goto b
	}
	K = s + 1
	if b != K {
		s = K
		goto t
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
u:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = Fn12722(m, 52)
	a = m.M
	if f == 0 {
		goto v
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = B
	l = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	ab = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+49)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	ac = aa ^ l
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ac)
	N = f
	goto m
i:
	if b == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = R
	goto f
j:
	E = Fn12727(m, D, b)
	a = m.M
	if E != 0 {
		d = E
		goto f
	}
	Fn8566(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	t = 0
	goto o
b:
	if uint32(k) < uint32(b) {
		e = k
		goto p
	}
	goto g
r:
	k = e + 1
	goto b
q:
	h = 1103806595072
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))))
	switch U + -2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto u
d:
	k = z + 1
	goto b
c:
	y = e + 2
	if uint32(b) <= uint32(y) {
		c = 0
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+y))))
	if Y <= -65 {
		z = y
		goto d
	}
	c = 2203318222848
	goto a
z:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d+I))))
	switch o + -240 {
	case 0:
		goto A
	default:
	case 4:
		goto B
	}
	if 2 < uint32((p+15)&255) {
		c = h
		goto a
	}
	if w < -64 {
		goto e
	}
	c = h
	goto a
C:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d+H))))
	switch o + -224 {
	case 0:
		goto D
	default:
	case 13:
		goto E
	}
	if uint32((p+31)&255) < 12 {
		goto F
	}
	if p&-2 != -18 {
		c = h
		goto a
	}
	if r < -64 {
		goto c
	}
	c = h
	goto a
G:
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+v))))
	if -65 < V {
		c = h
		goto a
	}
	z = v
	goto d
y:
	I = e + 1
	if uint32(I) < uint32(b) {
		goto z
	}
	c = 0
	goto a
x:
	H = e + 1
	if uint32(H) < uint32(b) {
		goto C
	}
	c = 0
	goto a
w:
	v = e + 1
	if uint32(v) < uint32(b) {
		goto G
	}
	c = 0
	goto a
E:
	if -97 < r {
		c = h
		goto a
	}
	goto c
D:
	if r&-32 == -96 {
		goto c
	}
	c = h
	goto a
F:
	if r < -64 {
		goto c
	}
	c = h
	goto a
e:
	J = e + 2
	if uint32(J) < uint32(b) {
		goto H
	}
	c = 0
	goto a
B:
	if -113 < w {
		c = h
		goto a
	}
	goto e
A:
	if uint32((w+112)&255) < 48 {
		goto e
	}
	c = h
	goto a
H:
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+J))))
	if !(W <= -65) {
		c = 2203318222848
		goto a
	}
	x = e + 3
	if uint32(b) <= uint32(x) {
		c = 0
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+x))))
	if X < -64 {
		z = x
		goto d
	}
	c = 3302829850624
	goto a
v:
	Fn11116(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11624(m *base.Module, l0 int32) {
	a := m.M
	var W, g, X, h, C, i, Y, b, l, D, n, E, Z, F, o, p int32
	var aa, ab, ac, ad, ae, j, G, af, q, r, ag, ah, c, s, H, ai int32
	var I, t, aj, ak, al, am, J, K, an, ao, ap, d, u, L, aq, N int32
	var v, ar, as, at, au, O, k, P, av, aw, e, w, Q, ax, R, x int32
	var ay, az, aA, aB, aC, y, S, aD, aE, aF, f, z, T, aG, U, A int32
	var aH, aI, aJ, aK, aL, B, V int32
	var aM, aN int64
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) <= uint32(X-h) {
		goto i
	}
	C = 12
	i = l0 + C
	Y = m.G0
	b = Y - 16
	m.G0 = b
	l = g + h
	if uint32(g) <= uint32(l) {
		goto j
	}
	D = 0
	Fn8629(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = q + g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	if r != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto b
	}
	ah = m.G0
	c = ah - 16
	m.G0 = c
	s = 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = H << 1
	if uint32(s) < uint32(I) {
		goto l
	}
	t = s
m:
	Fn11528(m, c+s, H, ai, t, 4, 12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj != 1 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = g * 12
	if G == 0 {
		q = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, af+j*12, W, G)
	q = j
	goto a
i:
	if g == 0 {
		q = h
		goto a
	}
	j = h
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = ae
	goto c
j:
	n = 4
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = E << 1
	if uint32(l) < uint32(F) {
		goto p
	}
	o = l
q:
	if uint32(o) < uint32(n) {
		goto r
	}
	p = o
s:
	Fn11528(m, b+n, E, Z, p, 4, C)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 1 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, ab, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = F
	goto q
r:
	p = n
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
	m.G0 = b + 16
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 1 {
		y = k
		goto e
	}
	aw = m.G0
	e = aw - 16
	m.G0 = e
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Q << 1
	if uint32(w) < uint32(R) {
		goto v
	}
	x = w
w:
	Fn11528(m, e+w, Q, ax, x, 4, 12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay != 1 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	K = r + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int64)(unsafe.Add(a, uint32(an+K*12)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto f
	}
	ap = m.G0
	d = ap - 16
	m.G0 = d
	u = 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = L << 1
	if uint32(u) < uint32(N) {
		goto y
	}
	v = u
z:
	Fn11528(m, d+u, L, aq, v, 4, 12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar != 1 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(J))) = 17179869184
	k = J
	goto d
l:
	t = I
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	m.G0 = c + 16
	goto b
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(O))) = aM
	k = O
	goto d
y:
	v = N
	goto z
A:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	m.G0 = d + 16
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 0
	return
u:
	S = P + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int64)(unsafe.Add(a, uint32(aD+S*12)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 1 {
		B = k
		goto h
	}
	aF = m.G0
	f = aF - 16
	m.G0 = f
	z = 4
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = T << 1
	if uint32(z) < uint32(U) {
		goto B
	}
	A = z
C:
	Fn11528(m, f+z, T, aG, A, 4, 12)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aH != 1 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 17179869184
	V = y
	goto g
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = aC
	goto e
v:
	x = R
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	m.G0 = e + 16
	goto E
h:
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = aN
	V = B
	goto g
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = aL
	goto h
B:
	A = U
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	m.G0 = f + 16
	goto F
}
func Fn11679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, z, X, Y, A, B, Z, C, aa, u, ab, ac, e, D, v int32
	var ad, E, F, G, h, ae, H, af, ag, ah, ai, aj, j, ak, I, al int32
	var k, am, J, K, L, i, an, N, ao, f, ap, aq, ar, g, as, d int32
	var at, O, P, Q, R, au, w, x, l, n, av, aw, ax, S, T, ay int32
	var o, p, q, r, s, az, aA, aB, aC, aD, c, aE, aF, aG int32
	var y, U, aH, aI, V, aJ, aK, W, aL, aM, aN, aO, aP int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if X != 1 {
		u = t
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if Y != 0 {
		u = t
		goto e
	}
	A = 0
	B = base.B2i32(t != A)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z ^ C | base.B2i32(aa != A)
	u = B
e:
	switch u {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	g = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(as)+24))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 1 {
		P = g
		Q = g
		goto j
	}
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	V = aH * aI
	if base.I32_wrap_i64(int64(uint64(V)>>32)) != 0 {
		goto k
	}
	O = base.I32_wrap_i64(V)
l:
	P = 1
	Q = O
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R != 0 {
		goto m
	}
	w = g
	x = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if av == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = l
	q = n
	r = aw
	s = ax
d:
	az = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = Fn12721(m, 52)
	a = m.M
	if c != 0 {
		goto o
	}
	Fn8566(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	Fn12725(m, b)
	a = m.M
	return
q:
	Fn11116(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq != 1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ar == 1 {
		goto p
	}
	goto c
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac != 0 {
		goto c
	}
	e = Fn12722(m, 52)
	a = m.M
	if e == 0 {
		goto q
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = y
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	U = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = y
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	Fn11598(m, b)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ad {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12725(m, ap)
	a = m.M
	Fn12725(m, b)
	a = m.M
	return
a:
	Fn12724(m, f)
	a = m.M
	goto b
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto x
	}
	L = K
	i = J
y:
	Fn11598(m, i)
	a = m.M
	Fn11599(m, i)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i+24)))
	Fn12724(m, an)
	a = m.M
	N = L + -1
	if N != 0 {
		L = N
		i = i + 28
		goto y
	}
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao == 0 {
		goto b
	}
	f = J
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		goto g
	}
	Fn12724(m, I)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11598(m, k)
	a = m.M
	Fn11599(m, k)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(k)+24))
	Fn12724(m, am)
	a = m.M
	f = k
	goto a
t:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11598(m, j)
	a = m.M
	Fn11599(m, j)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)+24))
	Fn12724(m, ak)
	a = m.M
	f = j
	goto a
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aj
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = ah
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto z
	}
	G = F
	h = E
A:
	Fn11598(m, h)
	a = m.M
	Fn11599(m, h)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h+24)))
	Fn12724(m, ae)
	a = m.M
	H = G + -1
	if H != 0 {
		G = H
		h = h + 28
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if af == 0 {
		goto b
	}
	f = E
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aM
	return
k:
	O = -1
	goto l
m:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if au != 1 {
		w = g
		x = g
		goto f
	}
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	W = aJ * aK
	w = base.B2i32(base.I32_wrap_i64(int64(uint64(W)>>32)) == 0)
	x = base.I32_wrap_i64(W)
	goto f
n:
	S = 0
	if n == 0 {
		p = l
		q = n
		r = S
		s = 0
		goto d
	}
	T = 0
	if l == T {
		p = l
		q = n
		r = S
		s = T
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = 0
	p = o
	q = R & base.B2i32(ay == o)
	r = o
	s = o
	goto d
o:
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+49)) = uint16(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto B
}
func Fn11734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, B, C, D, E, c int32
	var F, G, H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if F^2|G == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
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
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11735(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
d:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20103655, 4)
	a = m.M
	c = E
	goto a
c:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11735(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19631421, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn11749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n == 255 {
		goto b
	}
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
	r = Fn11750(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn11750(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn11750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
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
	r = Fn11751(m, b+12, l1)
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
	w = Fn11751(m, b+12, b+32)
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
func Fn11752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, h, d, i, e, t, u, j, v, k, l, n, o, w int32
	var x, f, p, q, r, y, z, A, B, C, D, E, c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 2 {
		goto c
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto d
	}
	j = 1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, j)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	k = 1
	l = g & k
	if l != 0 {
		goto e
	}
	n = 19776374
f:
	if l != 0 {
		goto g
	}
	o = 3
h:
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n, o)
	a = m.M
	if w == 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 16
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20103655, 4)
	a = m.M
	c = E
	goto a
b:
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777040, 1)
	a = m.M
	c = A
	goto a
d:
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	p = g & f
	if p != 0 {
		goto i
	}
	q = 19776374
j:
	if p != 0 {
		goto k
	}
	r = 3
l:
	y = Fn9209(m, b, q, r)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = Fn9209(m, b, 19631421, 2)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	goto b
e:
	n = 19776377
	goto f
g:
	o = 13
	goto h
i:
	q = 19776377
	goto j
k:
	r = 13
	goto l
}
func Fn11765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, B, C, D, E, c int32
	var F, G, H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if F^2|G == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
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
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11766(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
d:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 20103655, 4)
	a = m.M
	c = E
	goto a
c:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11766(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19631421, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn11779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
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
	r = Fn11780(m, l0, l1)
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
	m.G0 = b + 32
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
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn11780(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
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
func Fn11788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, i, d, j, e, p, q, g, r, s, t, u, v int32
	var w, h, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if o == 255 {
		goto b
	}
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
	g = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn11750(m, f, l1)
	a = m.M
	if s != 0 {
		c = g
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
	m.G0 = b + 32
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
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	x = Fn11750(m, f, b+16)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn11792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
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
	r = Fn11751(m, b+12, l1)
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
	w = Fn11751(m, b+12, b+32)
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
func Fn11879(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, w, c, x, o, p, q, r, y, l, n, e, f, z, A, B int32
	var s, t, C, g, h, i, j, k, D, E, F, G, H, b, I int32
	var J, K, u, L, N, v int64
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 1 {
		p = d
		q = d
	} else {
		J = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
		K = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		u = J * K
		if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
			o = -1
		} else {
			o = base.I32_wrap_i64(u)
		}
		p = 1
		q = o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if y != 1 {
			l = d
			n = d
		} else {
			L = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
			N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
			v = L * N
			l = base.B2i32(base.I32_wrap_i64(int64(uint64(v)>>32)) == 0)
			n = base.I32_wrap_i64(v)
		}
	} else {
		l = d
		n = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		s = 0
		if f != 0 {
			t = 0
			if e == t {
				h = e
				i = f
				j = s
				k = t
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = 0
				h = g
				i = r & base.B2i32(C == g)
				j = g
				k = g
			}
		} else {
			h = e
			i = f
			j = s
			k = 0
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+32))
		B = *(*int32)(unsafe.Add(a, uint32(c)+28))
		h = e
		i = f
		j = A
		k = B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = Fn12722(m, 52)
	a = m.M
	if b != 0 {
		I = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+49)) = uint16(I)
		*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		return b
	}
	Fn11116(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, l, J, ak, g, K, j, al, f, am, n, an, ao, c, L int32
	var h, N, O, P, ap, o, p, Q, aq, q, R, ar, as, r, s, S int32
	var at, t, T, au, av, u, v, U, aw, w, V, ax, x, ay, az, aA int32
	var aB, y, W, k, aC, d, X, i, Y, Z, aa, aD, z, A, ab, aE int32
	var B, ac, aF, aG, C, D, ad, aH, E, ae, aI, aJ, F, G, af, aK int32
	var H, ag, aL, I, aM, aN, aO, aP, ah, ai, aQ, aR, aS, aT, aU, e int32
	var aV int64
	aj = m.G0
	b = aj - 32
	m.G0 = b
	l = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ak != l {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+12))
	al = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 20103659, 4)
	a = m.M
	if al != 0 {
		e = l
		goto a
	}
	f = J + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto e
	}
	n = 1
	an = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19631423, n)
	a = m.M
	if an != 0 {
		e = n
		goto a
	}
	ao = m.G0
	c = ao - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto f
	}
	if L&67108864 != 0 {
		goto g
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(h) < 10 {
		o = 3
		p = h
		goto h
	}
	N = 1
	O = 100
	P = base.I32_div_u_s(h, O)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((h-P*O)&255<<(uint(N)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ap)
	o = N
	p = P
h:
	if h == 0 {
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
		e = n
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
	m.G0 = b + 32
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
	aB = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, g, 19631424, 2)
	a = m.M
	if aB != 0 {
		e = l
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	W = 16
	k = b + W
	aC = m.G0
	d = aC - W
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if X&33554432 != 0 {
		goto l
	}
	if X&67108864 != 0 {
		goto m
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(i) < 10 {
		z = 3
		A = i
		goto n
	}
	Y = 1
	Z = 100
	aa = base.I32_div_u_s(i, Z)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32((i-aa*Z)&255<<(uint(Y)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aD)
	z = Y
	A = aa
n:
	if i == 0 {
		goto o
	}
	if A == 0 {
		B = z
		goto p
	}
o:
	ab = z + -1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ab))) = uint8(aE)
	B = ab
p:
	ac = 1
	aF = Fn9158(m, k, ac, ac, 0, d+11+B, B^3)
	a = m.M
	I = aF
c:
	m.G0 = d + 16
	if I != 0 {
		e = y
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 19631421, 2)
	a = m.M
	if aP != 0 {
		e = y
		goto a
	}
	ah = g
	ai = j
	goto k
g:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = 3
	v = av
q:
	U = 15
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v&U)+uint32(_consts[118]))))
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = 3
	s = as
r:
	S = 15
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s&S)+uint32(_consts[117]))))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = 3
	G = aJ
s:
	af = 15
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G&af)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+F+-2))) = uint8(aK)
	H = F + -1
	ag = int32(uint32(G)>>4) & af
	if ag != 0 {
		F = H
		G = ag
		goto s
	}
	aL = Fn9158(m, k, 1, 20107708, 2, d+14+H+-1, 3-H)
	a = m.M
	I = aL
	goto c
l:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = 3
	D = aG
t:
	ad = 15
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(D&ad)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+C+-2))) = uint8(aH)
	E = C + -1
	ae = int32(uint32(D)>>4) & ad
	if ae != 0 {
		C = E
		D = ae
		goto t
	}
	aI = Fn9158(m, k, 1, 20107708, 2, d+9+E+-1, 3-E)
	a = m.M
	I = aI
	goto c
}
func Fn12110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, j, N, g, B, h, O, d, P, k, Q, R, e, C, S int32
	var T, l, n, U, o, D, V, W, p, q, X, r, E, Y, s, Z int32
	var aa, ab, ac, t, F, i, ad, f, G, ae, af, u, v, ag, w, H int32
	var ah, ai, x, y, aj, z, I, ak, A, al, am, an, ao, J, K, ap int32
	var aq, ar, as, at, c int32
	var au int64
	L = m.G0
	b = L - 32
	m.G0 = b
	j = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != j {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 20103659, 4)
	a = m.M
	if O != 0 {
		c = j
		goto a
	}
	d = l0 + 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto e
	}
	k = 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19631423, k)
	a = m.M
	if Q != 0 {
		c = k
		goto a
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto f
	}
	if C&67108864 != 0 {
		goto g
	}
	S = Fn8893(m, d, l1)
	a = m.M
	s = S
b:
	m.G0 = e + 16
	if s != 0 {
		c = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	J = Z
	K = ab
h:
	ap = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 19777040, 1)
	a = m.M
	c = ap
a:
	m.G0 = b + 32
	return c
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 20103655, 4)
	a = m.M
	c = at
	goto a
e:
	ac = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19631424, 2)
	a = m.M
	if ac != 0 {
		c = j
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	ad = m.G0
	f = ad - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto i
	}
	if G&67108864 != 0 {
		goto j
	}
	ae = Fn8893(m, d, i)
	a = m.M
	A = ae
c:
	m.G0 = f + 16
	if A != 0 {
		c = t
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 19631421, 2)
	a = m.M
	if ao != 0 {
		c = t
		goto a
	}
	J = g
	K = h
	goto h
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 9
	q = W
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+p+-2))) = uint8(X)
	r = p + -1
	E = int32(uint32(q) >> 4)
	if E != 0 {
		p = r
		q = E
		goto k
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, e+8+r+-1, 9-r)
	a = m.M
	s = Y
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 9
	n = T
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+l+-2))) = uint8(U)
	o = l + -1
	D = int32(uint32(n) >> 4)
	if D != 0 {
		l = o
		n = D
		goto l
	}
	V = Fn9158(m, l1, 1, 20107708, 2, e+8+o+-1, 9-o)
	a = m.M
	s = V
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 9
	y = ai
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+x+-2))) = uint8(aj)
	z = x + -1
	I = int32(uint32(y) >> 4)
	if I != 0 {
		x = z
		y = I
		goto m
	}
	ak = Fn9158(m, i, 1, 20107708, 2, f+8+z+-1, 9-z)
	a = m.M
	A = ak
	goto c
i:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 9
	v = af
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+u+-2))) = uint8(ag)
	w = u + -1
	H = int32(uint32(v) >> 4)
	if H != 0 {
		u = w
		v = H
		goto n
	}
	ah = Fn9158(m, i, 1, 20107708, 2, f+8+w+-1, 9-w)
	a = m.M
	A = ah
	goto c
}
func Fn12292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, h, c, e, J, g, p, b, q, l, r, s, j, t, n, o int32
	var u, v, K, w, f, x, y, z, L, A, N, B, C, i, D, O int32
	var E, F, G, P, k, Q, d, R, H, S, T, U int32
	I = m.G0
	h = I - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(l2) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == 0 {
		goto g
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e+l2))))
	if J <= -65 {
		goto h
	}
g:
	g = e + l2
	p = c - l2
	b = p
i:
	q = h + 8
	l = (g+3)&-4 - g
	if uint32(b) < uint32(l) {
		j = b
		t = b
		goto j
	}
	r = (b - l) & 7
	s = b - r
	if uint32(b) < uint32(r) {
		goto k
	}
	j = s
	t = l
j:
	n = b - j
	o = b + g + -1
l:
	if n == 0 {
		goto m
	}
	u = -1
	v = n + u
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 47 {
		n = v
		o = o + u
		goto l
	}
	E = v + j
n:
	F = E
	G = 1
o:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	if Q == 47 {
		goto p
	}
	if uint32(p) < uint32(k) {
		goto c
	}
	b = k
	goto i
a:
	m.G0 = h + 16
	return
b:
	if uint32(c) < uint32(d) {
		goto a
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if -65 < U {
		goto d
	}
	Fn8589(m, 20106516, 97, 20107424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11154(m, e, c, d, c, 20107408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8668(m, 19632748, 43, 20107392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11154(m, e, c, l2, c, 20107376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = l2 + k + 1
	if l1&255 != 0 {
		goto b
	}
	if uint32(d) < uint32(c) {
		goto q
	}
	if c == d {
		goto f
	}
	goto e
r:
	Fn8613(m, 0, f, b, 19633052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8613(m, s, b, b, 19633068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = 791621423
	f = j
s:
	if uint32(f) <= uint32(t) {
		goto t
	}
	x = -8
	y = 16843008
	z = g + f
	L = *(*int32)(unsafe.Add(a, uint32(z+x)))
	A = L ^ w
	N = *(*int32)(unsafe.Add(a, uint32(z+-4)))
	B = N ^ w
	C = -2139062144
	if (y-A|A)&(y-B|B)&C == C {
		f = f + x
		goto s
	}
t:
	if uint32(b) < uint32(f) {
		goto r
	}
	i = f
u:
	if i == 0 {
		F = i
		G = 0
		goto o
	}
	D = i + -1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1+i))))
	if O == 47 {
		E = D
		goto n
	}
	i = D
	goto u
f:
	if c-d != 2 {
		goto b
	}
	H = e + d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 25 < uint32((S&223+-65)&255) {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if T != 58 {
		goto b
	}
	goto a
q:
	R = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if R < -64 {
		goto e
	}
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto a
}
func Fn12581(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, n, o, b, c, i, p, q, r, s, g, j, t float64
	var h, k, u float64
	var y int32
	var l, v, w, x int64
	_ = y
	d = base.F64_abs(l0)
	e = base.F64_abs(l1)
	y = base.B2i32(uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)))
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto c
	}
	f = e
d:
	l = base.I64_reinterpret_f64(f)
	v = int64(uint64(l) >> 52)
	if v == 2047 {
		u = f
		goto a
	}
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto e
	}
	a = d
f:
	if base.B2i32(l == 0) == 0 {
		goto g
	}
	return a
a:
	return u
c:
	f = d
	goto d
e:
	a = e
	goto f
g:
	w = base.I64_reinterpret_f64(a)
	x = int64(uint64(w) >> 52)
	if x == 2047 {
		return a
	}
	if !(base.I32_wrap_i64(x)-base.I32_wrap_i64(v) < 65) {
		return base.F64_add(d, e)
	}
	if uint64(w) < 6908521828386340864 {
		goto h
	}
	n = float64(1.90109156629516e-211)
	b = base.F64_mul(f, n)
	c = base.F64_mul(a, n)
	i = float64(5.260135901548374e+210)
b:
	p = base.F64_mul(c, c)
	q = base.F64_mul(b, b)
	r = float64(1.34217729e+08)
	s = base.F64_mul(b, r)
	g = base.F64_add(s, base.F64_sub(b, s))
	j = base.F64_sub(b, g)
	t = base.F64_mul(c, r)
	h = base.F64_add(t, base.F64_sub(c, t))
	k = base.F64_sub(c, h)
	u = base.F64_mul(i, base.F64_sqrt(base.F64_add(p, base.F64_add(q, base.F64_add(base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(base.F64_add(g, g), j), base.F64_sub(base.F64_mul(g, g), q))), base.F64_add(base.F64_mul(k, k), base.F64_add(base.F64_mul(base.F64_add(h, h), k), base.F64_sub(base.F64_mul(h, h), p))))))))
	goto a
h:
	if 2580562586483294207 < uint64(l) {
		b = f
		c = a
		i = float64(1)
		goto b
	}
	o = float64(5.260135901548374e+210)
	b = base.F64_mul(f, o)
	c = base.F64_mul(a, o)
	i = float64(1.90109156629516e-211)
	goto b
}
func Fn12607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, Y, f, Z, aa, ab, ac, ad, ae, af, j, k, l, u, ag int32
	var v, w, ah, b, o, x, y, ai, z, aj, p, q, A, B, ak, C int32
	var D, al, g, E, am, F, an, ao, e, G, n, ap, H, c, aq, h int32
	var I, ar, J, K, L, as, i, N, O, at, au, r, av, P, Q, s int32
	var t int32
	var R, S, T, U, V, W int64
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = 16963121
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if Z != f&255 {
		goto i
	}
	j = Y
	k = 4
d:
	l = j
	u = k
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag != f&255 {
		goto k
	}
	w = l
l:
	if w != 0 {
		goto m
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	t = ah
g:
	m.G0 = d + 32
	return t
m:
	b = Fn12722(m, 1160)
	a = m.M
	if b != 0 {
		goto n
	}
	t = 0
	goto g
o:
	w = 0
	goto l
p:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if af != f&255 {
	}
	j = ae
	k = 1
	goto d
i:
	aa = 16963122
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if ab == f&255 {
		j = aa
		k = 3
		goto d
	}
	ac = 16963123
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if ad == f&255 {
		j = ac
		k = 2
		goto d
	}
	ae = 16963124
	goto p
k:
	v = u + -1
	if v != 0 {
		l = l + 1
		u = v
		goto j
	}
	goto o
n:
	o = 0
	base.MemoryFill(m, b, o, int32(128))
	x = 43
	y = Fn12677(m, l1, x)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ai == x {
		goto q
	}
	z = o
r:
	if z != 0 {
		q = o
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj == 114 {
		goto t
	}
	p = 4
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = p
s:
	A = 101
	B = Fn12677(m, l1, A)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ak == A {
		goto v
	}
	C = 0
w:
	if C == 0 {
		goto x
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	al = m.G0
	g = al - 32
	m.G0 = g
	switch D {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto y
	case 3:
		goto z
	default:
	case 6, 7, 8:
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
a:
	m.G0 = g + 32
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an != 97 {
		L = q
		goto B
	}
	ao = m.G0
	e = ao - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	case 6, 7, 8:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
e:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	aq = m.G0
	h = aq - 32
	m.G0 = h
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto H
	case 3:
		goto I
	default:
	case 6, 7, 8:
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
b:
	m.G0 = h + 32
G:
	K = q | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = K
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
	if L&8 != 0 {
		goto h
	}
	as = m.G0
	i = as - 32
	m.G0 = i
	N = Fn12345(m, l0, i+8)
	a = m.M
	if N != 0 {
		r = N
		goto f
	}
	O = 59
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if at != 2 {
		r = O
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if au&36 != 0 {
		r = O
		goto f
	}
	P = 1
K:
	m.G0 = i + 32
	if P == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5761
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5763
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5764
	Q = Fn12648(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	if s == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = b
L:
	*(*int32)(unsafe.Add(a, uint32(Q))) = b
	Fn12649(m)
	a = m.M
	t = b
	goto g
q:
	z = y
	goto r
t:
	p = 8
	goto u
v:
	C = B
	goto w
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 58
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 20
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	F = Fn12346(m, l0, am&4095)
	a = m.M
	if F != 0 {
		goto M
	}
	goto a
y:
	E = Fn12345(m, l0, g+8)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = E
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	S = R & 64
	if R&16386 == 0 {
		goto N
	}
	if S == 0 {
		goto a
	}
	goto a
N:
	if S == 0 {
		goto a
	}
	goto a
M:
	*(*int32)(unsafe.Add(a, _consts[2])) = F
	goto a
F:
	*(*int32)(unsafe.Add(a, _consts[2])) = 58
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ap = *(*int32)(unsafe.Add(a, 0))
	H = Fn12346(m, l0, ap&4095)
	a = m.M
	if H != 0 {
		goto O
	}
	c = 0
	goto c
D:
	G = Fn12345(m, l0, e+8)
	a = m.M
	if G == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = G
	goto e
C:
	c = 0
	goto c
P:
	T = *(*int64)(unsafe.Add(a, uint32(e)+16))
	U = T & 64
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if T&16386 == 0 {
		goto Q
	}
	if U == 0 {
		goto R
	}
	c = n | 335544320
	goto c
Q:
	if U == 0 {
		goto S
	}
	c = n | 268435456
	goto c
R:
	c = n | 67108864
	goto c
S:
	c = n | 134217728
	goto c
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = H
	goto e
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 58
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 4
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	J = Fn12346(m, l0, ar&4095)
	a = m.M
	if J != 0 {
		goto T
	}
	goto b
H:
	I = Fn12345(m, l0, h+8)
	a = m.M
	if I != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = I
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(h)+16))
	W = V & 64
	if V&16386 == 0 {
		goto U
	}
	if W == 0 {
		goto b
	}
	goto b
U:
	if W == 0 {
		goto b
	}
	goto b
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = J
	goto b
f:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	P = av
	goto K
}
func Fn12619(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, ak, al, am, p, an, ao, ap, aq, q, F, b, r, ar, as, at int32
	var au, av, s, c, t, G, H, i, I, J, e, K, u, L, N, j int32
	var O, k, P, aw, ax, ay, v, w, f, Q, R, S, T, az, aA, aB int32
	var aC, aD, x, d, y, U, V, l, W, X, g, Y, z, Z, aa, n int32
	var ab, o, A, aE, aF, ac, aG, aH, aI, ad, ae, af, aJ, B, ag, C int32
	var h, ah, ai, D int32
	var aK, aj int64
	_, _, _, _ = av, aD, aH, aK
	if l0 != 0 {
		goto g
	}
	E = 0
	ak = *(*int32)(unsafe.Add(a, _consts[136]))
	if ak == E {
		p = E
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[136]))
	am = Fn12619(m, al)
	a = m.M
	p = am
h:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[137]))
	if ao == an {
		q = p
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, _consts[137]))
	aq = Fn12619(m, ap)
	a = m.M
	q = aq | p
i:
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	if F == 0 {
		T = q
		goto j
	}
	b = F
	r = q
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 <= ar {
		goto l
	}
	P = 1
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aw == ax {
		v = r
		goto n
	}
	ay = Fn12619(m, b)
	a = m.M
	v = ay | r
n:
	if P != 0 {
		goto c
	}
	w = b + 68
o:
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == f {
		goto p
	}
	Q = f
q:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if f != f {
		goto o
	}
	if f&1073741824 == 0 {
		goto c
	}
	R = 1
	Fn12490(m, w, R, R)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S != 0 {
		b = S
		r = v
		goto k
	}
	T = v
j:
	return T
g:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= az {
		goto r
	}
	A = 1
s:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE == aF {
		goto d
	}
	ac = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l0, ac, ac)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aI != 0 {
		goto d
	}
	ad = -1
	if A == 0 {
		ag = ad
		goto e
	}
	D = ad
f:
	return D
l:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 20542480 {
		goto t
	}
	av = Fn12479(m, 20542480)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	if au&-1073741825 == s {
		k = as
		goto a
	}
	c = b + 68
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto u
	}
	G = s
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = 1
	if t == 0 {
		k = H
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	I = s | 1073741824
	if i != 0 {
		goto w
	}
	J = I
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if i == 0 {
		k = H
		goto a
	}
	e = i
y:
	if e&1073741824 != 0 {
		N = e
		goto z
	}
	K = e | 1073741824
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == e {
		goto A
	}
	L = u
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if u != e {
		goto C
	}
	N = K
z:
	Fn12491(m, c, N, 1)
	a = m.M
C:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto D
	}
	O = I
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if j != 0 {
		e = j
		goto y
	}
	k = 1
a:
	P = base.B2i32(k == 0)
	goto m
u:
	G = t
	goto v
w:
	J = i
	goto x
A:
	L = K
	goto B
D:
	O = j
	goto E
p:
	Q = 0
	goto q
r:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aB == 20542480 {
		goto F
	}
	aD = Fn12479(m, 20542480)
	a = m.M
F:
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	if aC&-1073741825 == x {
		o = aA
		goto b
	}
	d = l0 + 68
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 0 {
		goto G
	}
	U = x
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	V = 1
	if y == 0 {
		o = V
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	W = x | 1073741824
	if l != 0 {
		goto I
	}
	X = W
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if l == 0 {
		o = V
		goto b
	}
	g = l
K:
	if g&1073741824 != 0 {
		aa = g
		goto L
	}
	Y = g | 1073741824
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == g {
		goto M
	}
	Z = z
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if z != g {
		goto O
	}
	aa = Y
L:
	Fn12491(m, d, aa, 1)
	a = m.M
O:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		goto P
	}
	ab = W
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if n != 0 {
		g = n
		goto K
	}
	o = 1
b:
	A = base.B2i32(o == 0)
	goto s
G:
	U = y
	goto H
I:
	X = l
	goto J
M:
	Z = Y
	goto N
P:
	ab = n
	goto Q
e:
	C = l0 + 68
R:
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == h {
		goto S
	}
	ah = h
T:
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if h != h {
		goto R
	}
	if h&1073741824 == 0 {
		goto U
	}
	ai = 1
	Fn12490(m, C, ai, ai)
	a = m.M
U:
	D = ag
	goto f
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae == af {
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = m.T0[aJ].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(ae-af), 1)
	a = m.M
V:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aj
	if A != 0 {
		D = B
		goto f
	}
	ag = B
	goto e
S:
	ah = 0
	goto T
}
func Fn12673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var t, H, g, u, v, h, I, i, w, x, j, J, k, y, z, A int32
	var l, K, B, c, a, b, L, n, q, N, C, D, E, r, s, o int32
	var e, f, p, F, O, G int32
	t = 0
	if l0&3 == t {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if H != l1&255 {
		goto f
	}
	e = l0
	f = l2
b:
	p = e
	F = f
g:
	O = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if O != l1&255 {
		goto h
	}
	return p
c:
	return 0
a:
	if c == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if L == l1&255 {
		s = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		s = a
		o = b
		goto e
	}
	n = a
	q = b
i:
	N = *(*int32)(unsafe.Add(d, uint32(n)))
	C = N ^ l1&255*16843009
	D = -2139062144
	if (16843008-C|C)&D != D {
		e = n
		f = q
		goto b
	}
	E = n + 4
	r = q + -4
	if 3 < uint32(r) {
		n = E
		q = r
		goto i
	}
	s = E
	o = r
e:
	if o == 0 {
		goto c
	}
	e = s
	f = o
	goto b
d:
	c = base.B2i32(l2 != t)
	a = l0
	b = l2
	goto a
f:
	g = l2 + -1
	u = 0
	v = base.B2i32(g != u)
	h = l0 + 1
	if h&3 == u {
		c = v
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = v
		a = h
		b = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if I == l1&255 {
		e = h
		f = g
		goto b
	}
	i = l2 + -2
	w = 0
	x = base.B2i32(i != w)
	j = l0 + 2
	if j&3 == w {
		c = x
		a = j
		b = i
		goto a
	}
	if i == 0 {
		c = x
		a = j
		b = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if J == l1&255 {
		e = j
		f = i
		goto b
	}
	k = l2 + -3
	y = 0
	z = base.B2i32(k != y)
	A = 3
	l = l0 + A
	if l&A == y {
		c = z
		a = l
		b = k
		goto a
	}
	if k == 0 {
		c = z
		a = l
		b = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if K == l1&255 {
		e = l
		f = k
		goto b
	}
	B = l2 + -4
	c = base.B2i32(B != 0)
	a = l0 + 4
	b = B
	goto a
h:
	G = F + -1
	if G != 0 {
		p = p + 1
		F = G
		goto g
	}
	goto c
	goto c
}
func Fn12679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, v, w, i, j, x, y, k, l, z, n, o, p, A, B, c int32
	var b, e, C, q, D, E, F, G, r, f, H, d, s, g, t, I int32
	var J, u, K, h int32
	if (l1^l0)&3 == 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = l0
	s = l1
	g = L
c:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	if g&255 != 0 {
		goto e
	}
	return d
b:
	return h
d:
	if l1&3 == 0 {
		c = l0
		b = l1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if v != 0 {
		goto f
	}
	return l0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	C = -2139062144
	if (16843008-e|e)&C != C {
		d = c
		s = b
		g = e
		goto c
	}
	q = c
	D = b
	E = e
g:
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	F = 4
	G = q + F
	r = D + F
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	H = -2139062144
	if (16843008-f|f)&H == H {
		q = G
		D = r
		E = f
		goto g
	}
	d = G
	s = r
	g = f
	goto c
f:
	w = 1
	i = l0 + w
	j = l1 + w
	if j&3 == 0 {
		c = i
		b = j
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	if x == 0 {
		h = i
		goto b
	}
	y = 2
	k = l0 + y
	l = l1 + y
	if l&3 == 0 {
		c = k
		b = l
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(z)
	if z == 0 {
		h = k
		goto b
	}
	n = 3
	o = l0 + n
	p = l1 + n
	if p&n == 0 {
		c = o
		b = p
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(A)
	if A == 0 {
		h = o
		goto b
	}
	B = 4
	c = l0 + B
	b = l1 + B
	goto a
e:
	t = s + 1
	I = d
h:
	J = 1
	u = I + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(K)
	if K != 0 {
		t = t + J
		I = u
		goto h
	}
	h = u
	goto b
}
