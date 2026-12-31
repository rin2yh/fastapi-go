//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p47"
	"math"
	"unsafe"
)

func Fn78(m *base.Module, l0 int32) int32 {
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
	aq = Fn64(m, l0)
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
	Fn4503(m, 16937540, 1352)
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
	aO = Fn4454(m, aN, 16920993, t)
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
		ay = Fn4454(m, ax, 16920993, n)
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
	aA = Fn9540(m, L)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aA == aB {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aC, 16888779)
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
	D = Fn75(m, l0, C)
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
	Fn4467(m, aV, 16898901)
	a = m.M
	E = aU
g:
	e = E
	goto a
y:
	c = Fn5197(m, aT, 36)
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
func Fn80(m *base.Module, l0 int32) int32 {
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
	ca = Fn1831(m, l0, bb, bb)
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
	cg = Fn1831(m, l0, bm, bm)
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
	B = Fn5148(m, ad, e+44, bc)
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
	cL = Fn5800(m, l0, h+bo)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if cj != l0 {
		ak = cL
		goto ad
	}
	cM = Fn5792(m, l0, h+44)
	a = m.M
	ak = cM
ad:
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	if bp != 48 {
		goto ae
	}
	ck = Fn4493(m)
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
	Fn2386(m, p)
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
	ch = Fn1784(m, ae)
	a = m.M
	l = ch
	goto d
ac:
	bw = 0
	cx = m.G0
	i = cx - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, _consts[2])) = bw
	cN = Fn5800(m, l0, i+44)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if cy != l0 {
		al = cN
		goto ak
	}
	cO = Fn5792(m, l0, i+44)
	a = m.M
	al = cO
ak:
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	if bx != 48 {
		goto al
	}
	cz = Fn4493(m)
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
	Fn2386(m, s)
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
	cn = Fn4454(m, cm, 17025171, h)
	a = m.M
	H = float64(-1)
	goto l
p:
	if ag == l0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0
		co = *(*int32)(unsafe.Add(a, _consts[1]))
		cp = Fn4454(m, co, 17025171, h+16)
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
	D = Fn2589(m, 24)
	a = m.M
	if D == 0 {
		cw = Fn4493(m)
		a = m.M
		bv = cw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19579228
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
	cC = Fn4454(m, cB, 17025171, i)
	a = m.M
	an = float64(-1)
	goto an
au:
	if ai == l0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0
		cD = *(*int32)(unsafe.Add(a, _consts[1]))
		cE = Fn4454(m, cD, 17025171, i+16)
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
	F = Fn2589(m, 16)
	a = m.M
	if F == 0 {
		cK = Fn4493(m)
		a = m.M
		bC = cK
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19603868
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bB {
		s = F
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bB + 1
	s = F
	goto o
}
func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, k, l, e, d, f, n, o, g, p, h, i, q, r, s, j int32
	var t, u int32
	var c int64
	b = Fn2579(m, 116)
	a = m.M
	if b == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[7]))
		l = Fn1228(m, k)
		a = m.M
		return l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+2740))) = int32(uint32(l2)>>6) & 1
	e = 4
	d = b + e
	f = Fn2579(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto a
	}
	n = Fn2580(m, 1, 36)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		goto b
	}
	Fn2582(m, g)
	a = m.M
a:
	Fn2582(m, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn1228(m, t)
	a = m.M
	return u
b:
	h = Fn2579(m, 80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+76))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+72))) = h
	if h == 0 {
		i = b + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		Fn2582(m, r)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(i)))
		Fn2582(m, s)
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
func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn5197(m, I, u)
	a = m.M
	if d != 0 {
		goto d
	}
	J = Fn4493(m)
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
	N = Fn4493(m)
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
		O = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	n = l + 12
	e = Fn5197(m, L, n)
	a = m.M
	if e != 0 {
		goto m
	}
	P = Fn4493(m)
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
func Fn221(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	X = Fn64(m, l0)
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
	Fn4467(m, U, 16891482)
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
	Fn4007(m, e)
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
	j = Fn213(m, l0)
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
	ad = Fn64(m, l0)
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
	l = Fn213(m, l0)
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
	ai = Fn64(m, l0)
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
	o = Fn165(m, l0)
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
	Fn4467(m, ar, 16848752)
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
		Fn4467(m, at, 16848717)
		a = m.M
		c = as
		goto c
	}
	if o == 0 {
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, av, 16848787)
		a = m.M
		c = au
		goto c
	}
	b = Fn5197(m, ap, 36)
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
func Fn235(m *base.Module, l0 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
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
	S = Fn64(m, l0)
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
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, P, 16891482)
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
	Fn4007(m, e)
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
	j = Fn236(m, l0)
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
	Y = Fn64(m, l0)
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
	l = Fn233(m, l0)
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
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ah, 16850579)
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
	al = *(*int32)(unsafe.Add(a, _consts[7]))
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
	L = Fn236(m, l0)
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
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aj, 16850543)
		a = m.M
		d = ai
		goto c
	}
	b = Fn5197(m, af, 36)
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
func Fn257(m *base.Module, l0 int32) {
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
	Fn5245(m, 16794901, 17018182)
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
	au = Fn64(m, l0)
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
	ay = Fn5331(m)
	a = m.M
	az = Fn4006(m, ay, 1)
	a = m.M
	if az == 0 {
		goto p
	}
o:
	Fn95(m, l0)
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
	aC = Fn64(m, l0)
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
	aT = Fn89(m, l0, aP, aQ, R, aR, T, 16975521, L)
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
	Fn4467(m, ar, 16891482)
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
	Fn4007(m, c)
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
	aY = Fn64(m, l0)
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
	a2 = Fn165(m, l0)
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
	a4 = Fn64(m, l0)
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
	q = Fn165(m, l0)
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
	bc = Fn89(m, l0, a8, a9, aj, ba, al, 16880050, ae)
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
	G = Fn213(m, l0)
	a = m.M
	if G == 0 {
		goto c
	}
	aH = Fn70(m, l0, 700)
	a = m.M
	if aH == 0 {
		goto c
	}
	H = Fn213(m, l0)
	a = m.M
	if H == 0 {
		goto c
	}
	aI = Fn70(m, l0, 704)
	a = m.M
	if aI == 0 {
		goto c
	}
	I = Fn165(m, l0)
	a = m.M
	if I == 0 {
		goto c
	}
	k = Fn76(m, l0)
	a = m.M
	if k == 0 {
		b = i
		goto b
	}
	J = 20
	aJ = *(*int32)(unsafe.Add(a, uint32(k+J)))
	aK = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	l = Fn3775(m, H, G, I, aG, aF, aJ, aK, aL)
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
	aN = Fn4469(m)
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
func Fn276(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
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
	ac = Fn5331(m)
	a = m.M
	ad = Fn4006(m, ac, 1)
	a = m.M
	if ad == 0 {
		goto n
	}
m:
	Fn95(m, l0)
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
	ag = Fn64(m, l0)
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
	Fn257(m, l0)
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
	an = Fn70(m, l0, 16)
	a = m.M
	if an == 0 {
		goto g
	}
	D = Fn165(m, l0)
	a = m.M
	if D == 0 {
		goto g
	}
	k = Fn76(m, l0)
	a = m.M
	if k == 0 {
		b = g
		goto a
	}
	E = 20
	ao = *(*int32)(unsafe.Add(a, uint32(k+E)))
	ap = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	l = Fn3794(m, D, 1, ak, aj, ao, ap, aq)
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
	as = Fn4469(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto s
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, aa, 16891482)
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
	Fn4007(m, c)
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
	F = Fn258(m, l0)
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
	Q = Fn209(m, l0)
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
	R = Fn165(m, l0)
	a = m.M
	if R == 0 {
		goto c
	}
	S = 0
	aC = Fn68(m, S, 5, l0, 53)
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
	aE = Fn68(m, V, 5, l0, 22)
	a = m.M
	if aE == V {
		goto k
	}
	i = T
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, ay, 16891482)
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
	Fn4007(m, e)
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
func Fn371(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	aP = Fn5331(m)
	a = m.M
	aQ = Fn4006(m, aP, 1)
	a = m.M
	if aQ == 0 {
		goto t
	}
s:
	Fn95(m, l0)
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
	aT = Fn64(m, l0)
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
	a5 = Fn5331(m)
	a = m.M
	a6 = Fn4006(m, a5, 1)
	a = m.M
	if a6 == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		h = 0
		goto d
	}
	aa = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	a8 = Fn70(m, l0, 22)
	a = m.M
	if a8 == 0 {
		goto m
	}
	z = Fn165(m, l0)
	a = m.M
	if z == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		h = z
		goto d
	}
	ba = Fn4469(m)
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
	Fn4467(m, aN, 16891482)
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
	Fn4007(m, e)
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
	bA = Fn5331(m)
	a = m.M
	bB = Fn4006(m, bA, 1)
	a = m.M
	if bB == 0 {
		goto D
	}
C:
	Fn95(m, l0)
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
	bE = Fn64(m, l0)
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
	bQ = Fn5331(m)
	a = m.M
	bR = Fn4006(m, bQ, 1)
	a = m.M
	if bR == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		l = 0
		goto e
	}
	az = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bT = Fn70(m, l0, 22)
	a = m.M
	if bT == 0 {
		goto o
	}
	G = Fn165(m, l0)
	a = m.M
	if G == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU == 0 {
		l = G
		goto e
	}
	bV = Fn4469(m)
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
	cb = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if cb == 0 {
		goto h
	}
	s = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn5197(m, cc, 8)
	a = m.M
	if t == s {
		n = s
		goto p
	}
	aH = Fn118(m, l0, d, s)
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
	V = Fn74(m, l0)
	a = m.M
	if V == 0 {
		goto L
	}
	w = Fn76(m, l0)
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
	y = Fn3802(m, aY, x, x, aX, aW, aZ, a0, a1)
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
	a3 = Fn4469(m)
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
	bd = Fn5331(m)
	a = m.M
	be = Fn4006(m, bd, 1)
	a = m.M
	if be == 0 {
		goto O
	}
N:
	Fn95(m, l0)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto f
	}
	g = Fn70(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bg = Fn66(m, 1, 31, l0)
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
	Fn198(m, l0, bh, bi, bj, bk, bl, 16862577, ae)
	a = m.M
	bm = Fn4469(m)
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
	br = Fn64(m, l0)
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
	r = Fn5197(m, bv, 8)
	a = m.M
	if r == q {
		i = q
		goto q
	}
	an = Fn118(m, l0, c, q)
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
	au = Fn74(m, l0)
	a = m.M
	if au == 0 {
		goto V
	}
	D = Fn76(m, l0)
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
	F = Fn3802(m, bJ, E, E, bI, bH, bK, bL, bM)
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
	bO = Fn4469(m)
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
	bY = Fn5331(m)
	a = m.M
	bZ = Fn4006(m, bY, 1)
	a = m.M
	if bZ == 0 {
		goto Y
	}
X:
	Fn95(m, l0)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		goto g
	}
	k = Fn70(m, l0, 22)
	a = m.M
	if k == 0 {
		goto g
	}
	b1 = Fn66(m, 1, 31, l0)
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
	Fn198(m, l0, b2, b3, b4, b5, b6, 16862577, aD)
	a = m.M
	b7 = Fn4469(m)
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
func Fn384(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	b = Fn395(m, l0)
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
	ak = Fn64(m, l0)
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
	ap = Fn64(m, l0)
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
	Fn4467(m, ah, 16891482)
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
	Fn4007(m, i)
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
	c = Fn395(m, l0)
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
	aL = Fn64(m, l0)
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
	aQ = Fn68(m, 1, 5, l0, 8)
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
	t = Fn793(m, au)
	a = m.M
	if t == 0 {
		f = 0
		goto g
	}
	j = 0
	av = Fn9540(m, t)
	a = m.M
	e = Fn3391(m, t, av, j)
	a = m.M
	if e == j {
		n = j
		goto b
	}
	Q = l0 + 20
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	ax = Fn5198(m, aw, e)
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
	Fn2323(m, e)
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
	aF = Fn3802(m, ay, az, e, aA, aB, aC, aD, aE)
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
	w = Fn793(m, aR)
	a = m.M
	if w == 0 {
		h = 0
		goto f
	}
	k = 0
	aS = Fn9540(m, w)
	a = m.M
	g = Fn3391(m, w, aS, k)
	a = m.M
	if g == k {
		o = k
		goto c
	}
	Z = l0 + 20
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	aU = Fn5198(m, aT, g)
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
	Fn2323(m, g)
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
	a2 = Fn3802(m, aV, aW, g, aX, aY, aZ, a0, a1)
	a = m.M
	o = a2
	goto c
}
func Fn399(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	aP = Fn5331(m)
	a = m.M
	aQ = Fn4006(m, aP, 1)
	a = m.M
	if aQ == 0 {
		goto u
	}
t:
	Fn95(m, l0)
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
	aT = Fn64(m, l0)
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
	be = Fn64(m, l0)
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
	bj = Fn64(m, l0)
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
	Fn4467(m, aN, 16891482)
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
	Fn4007(m, i)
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
	bE = Fn5331(m)
	a = m.M
	bF = Fn4006(m, bE, 1)
	a = m.M
	if bF == 0 {
		goto I
	}
H:
	Fn95(m, l0)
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
	bI = Fn64(m, l0)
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
	b3 = Fn64(m, l0)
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
	b8 = Fn68(m, 1, 5, l0, 8)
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
	T = Fn74(m, l0)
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
	aY = Fn5331(m)
	a = m.M
	aZ = Fn4006(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto T
	}
S:
	Fn95(m, l0)
	a = m.M
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		goto i
	}
	a1 = Fn70(m, l0, 11)
	a = m.M
	if a1 == 0 {
		goto i
	}
	W = Fn269(m, l0)
	a = m.M
	if W == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto q
	}
	a3 = Fn4469(m)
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
	t = Fn76(m, l0)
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
	u = Fn3802(m, a6, W, Z, aX, aW, a7, a8, a9)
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
	bb = Fn4469(m)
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
	y = Fn793(m, bo)
	a = m.M
	if y == 0 {
		f = 0
		goto j
	}
	k = 0
	bp = Fn9540(m, y)
	a = m.M
	e = Fn3391(m, y, bp, k)
	a = m.M
	if e == k {
		p = k
		goto d
	}
	ak = l0 + 20
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = Fn5198(m, bq, e)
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
	Fn2323(m, e)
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
	bz = Fn3802(m, bs, bt, e, bu, bv, bw, bx, by)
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
	at = Fn74(m, l0)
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
	bN = Fn5331(m)
	a = m.M
	bO = Fn4006(m, bN, 1)
	a = m.M
	if bO == 0 {
		goto ab
	}
aa:
	Fn95(m, l0)
	a = m.M
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		goto k
	}
	bQ = Fn70(m, l0, 11)
	a = m.M
	if bQ == 0 {
		goto k
	}
	aw = Fn269(m, l0)
	a = m.M
	if aw == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		goto r
	}
	bS = Fn4469(m)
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
	A = Fn76(m, l0)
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
	B = Fn3802(m, bV, aw, az, bM, bL, bW, bX, bY)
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
	b0 = Fn4469(m)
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
	E = Fn793(m, b9)
	a = m.M
	if E == 0 {
		h = 0
		goto h
	}
	n = 0
	ca = Fn9540(m, E)
	a = m.M
	g = Fn3391(m, E, ca, n)
	a = m.M
	if g == n {
		q = n
		goto e
	}
	aF = l0 + 20
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	cc = Fn5198(m, cb, g)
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
	Fn2323(m, g)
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
	ck = Fn3802(m, cd, ce, g, cf, cg, ch, ci, cj)
	a = m.M
	q = ck
	goto e
}
func Fn460(m *base.Module) int32 {
	b := m.M
	var a, f, g, d, e int32
	var c int64
	_ = g
	a = Fn2580(m, 1, 12376)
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
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = d
		*(*int32)(unsafe.Add(b, uint32(a+2752))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = d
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
	f = *(*int32)(unsafe.Add(b, _consts[7]))
	g = Fn1228(m, f)
	b = m.M
	return a
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, ad, p, ae, af, q, ag, r, z, ah, ai, aj, ak, al, am, A int32
	var i, B, an, e, C, D, ao, ap, s, aq, E, ar, as, at, F, j int32
	var G, au, f, H, I, av, aw, t, ax, J, ay, az, aA, aB, aC, b int32
	var K, k, aD, L, aE, N, O, g, c, aF, P, aG, l, aH, n, aI int32
	var Q, o, aJ, u, d, R, S, T, U, v, V, W, X, w, Y, Z int32
	var aK, h, aa, x, y, aL, aM, ab int32
	_, _, _, _, _, _, _ = ac, ag, ah, ai, aD, aF, aM
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if ad == p {
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4467(m, af, 16896765)
		a = m.M
		return ae
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5281(m, q)
	a = m.M
	ag = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if r != 0 {
		goto k
	}
	z = 1
l:
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(z)
	if r != 0 {
		ah = Fn5057(m, 19926568, -1, 1)
		a = m.M
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = p
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	if aj != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 47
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	B = -1
o:
	an = m.G0
	e = an - 32
	m.G0 = e
	C = Fn9199(m, B, e+8)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8
	G = -1
r:
	au = m.G0
	f = au - 32
	m.G0 = f
	H = Fn9199(m, G, f+8)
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
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	if ay == az {
		goto t
	}
f:
	aA = Fn498(m, l0, l1, l2)
	a = m.M
	b = aA
u:
	K = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aD = base.B2i32(k == 1)
	if k == 1 {
		goto v
	}
	L = k
w:
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(L)
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = aE
	if k == 1 {
		goto h
	}
	N = 19926568
	O = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if O&1 == 0 {
		goto i
	}
	g = O
x:
	if g&2 == 0 {
		goto y
	}
	Fn5157(m, N, 1905, N)
	a = m.M
h:
	if q != 0 {
		goto z
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = r
	goto l
t:
	aB = *(*int32)(unsafe.Add(a, _consts[23]))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = aC
	goto u
n:
	am = Fn9469(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if am == 0 {
		i = A
		goto e
	}
	Fn9470(m, l0)
	a = m.M
	i = A
	goto e
c:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	E = aq
	goto p
q:
	at = Fn9469(m, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if at == 0 {
		j = F
		goto g
	}
	Fn9470(m, l1)
	a = m.M
	j = F
	goto g
d:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	J = ax
	goto s
v:
	L = K
	goto w
i:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto i
y:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aF = base.B2i32(c == g&255)
	if c == g&255 {
		goto B
	}
	P = c
C:
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(P)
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
	y = Fn2579(m, x)
	a = m.M
	if y == 0 {
		goto H
	}
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, y, b, x)
j:
	Fn2578(m, b)
	a = m.M
	ab = y
E:
	return ab
z:
	Fn5299(m, q)
	a = m.M
	goto D
H:
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = Fn1228(m, aL)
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
func Fn514(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[7]))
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
	I = *(*int32)(unsafe.Add(a, _consts[25]))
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
	u = *(*int32)(unsafe.Add(a, _consts[26]))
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
	V = Fn515(m, l0, g)
	a = m.M
	d = V
	goto a
e:
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn4454(m, ae, 16855151, b)
	a = m.M
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4454(m, ab, 17023924, b+16)
	a = m.M
	goto b
m:
	B = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Y = Fn515(m, l0, -1)
	a = m.M
	d = Y
	goto a
l:
	v = Fn1792(m, c)
	a = m.M
	if v != -1 {
		f = v
		goto g
	}
	N = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if w == N {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 0 {
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn2323(m, c)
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
	U = Fn4459(m, j, u, 16846570, h)
	a = m.M
	goto c
p:
	y = -2147483648
	goto q
}
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, h, i, v, w, x, e, j, k, l, n, o, y, z int32
	var A, g, B, C, D, d, E, p, q, f, r, s, c int32
	_ = A
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
c:
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i == u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 0 {
		goto d
	}
	c = -1
a:
	m.G0 = b + 48
	return c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+80)))
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto h
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn4454(m, z, 17025456, b)
	a = m.M
	c = -1
	goto a
d:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == w {
		goto b
	}
	Fn4458(m, h, x, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	c = -1
	goto a
h:
	g = 0
	B = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+4, g)
	a = m.M
	if B != g {
		c = -1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		c = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, uint32(E+80)))
	if p == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto e
	}
	m.T0[q].(func(*base.Module, int32, int32))(m, d, b+4)
	a = m.M
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		c = f
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		c = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = f
	goto a
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, n, d, b, o, p, q, r, e, f, g, h, c, i, j int32
	_, _ = l, q
	if l0 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4467(m, k, 16890042)
		a = m.M
		return -1
	}
	if l5 == 0 {
		goto a
	}
	if l5 == 512 {
		goto c
	}
	if l5 != 256 {
		goto d
	}
c:
	l = 0
	n = m.G0
	d = 16
	b = n - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 785
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	q = Fn4459(m, o, p, 16855515, b)
	a = m.M
	m.G0 = b + d
	return -1
a:
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l4
	f = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	g = l0 + 12
	h = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = h
	c = 24
	*(*int32)(unsafe.Add(a, uint32(l0+c))) = l5 << 29 >> 31 & 16974846
	if l5&c == c {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = i
	j = 28
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = l5 << (uint(j) % 32) >> 31 & f
	return 0
d:
	if l4 != 1 {
		goto a
	}
	if l5&1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, r, 16996769)
	a = m.M
	return -1
e:
	i = g
	goto f
}
func Fn567(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g != 19620436 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, _consts[29])) = i
	if i != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
a:
	j = Fn540(m, l0, l1, 0)
	a = m.M
	if j != 19620436 {
		c = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(u+52)))
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[29])) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, 19620436)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16980133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Fn4454(m, B, 17025835, b)
	a = m.M
	c = A
	goto b
}
func Fn584(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[7]))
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
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == r {
		goto d
	}
	Fn4458(m, p, K, e)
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
	Fn2323(m, e)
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn4454(m, X, 16927075, g)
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
	b = l1<<4 + 19674560
c:
	if b == 0 {
		d = 0
		goto b
	}
	D = Fn540(m, l0, b, 8)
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
	Fn2323(m, b)
	a = m.M
e:
	if D != 19620436 {
		d = D
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, _consts[29])) = H
	if H != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
	goto a
i:
	if 2147483646 < uint32(l1+1073741823) {
		goto j
	}
	P = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if i == P {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = R + -1
	Fn2386(m, i)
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
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto m
	}
	T = Fn4493(m)
	a = m.M
	b = 0
	goto c
k:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		S = Fn4493(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = x + 1
n:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	j = f
	goto l
m:
	A = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = B + 1
o:
	Fn2386(m, c)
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
func Fn594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, U, V, W, f, s, t, u, v, g, X, w, x, y int32
	var Y, Z, aa, z, ab, ac, h, A, B, j, C, k, l, ad, ae, D int32
	var d, E, F, G, H, n, I, af, J, ag, b, K, ah, i, L, N int32
	var o, O, P, Q, R, c, S, T, e int32
	if l0 != 0 {
		goto f
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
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
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == V {
		goto c
	}
	Fn4458(m, q, W, f)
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
	Fn2323(m, f)
	a = m.M
c:
	return 0
a:
	return e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 19608672 {
		goto h
	}
	if u != 19637168 {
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
	g = Fn591(m, l0)
	a = m.M
	if g != 0 {
		goto j
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if y != 0 {
		goto k
	}
	Y = Fn4470(m, 0, x)
	a = m.M
	z = Y
l:
	if z == 0 {
		e = X
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn3310(m, l1)
	a = m.M
	if h == ab {
		goto d
	}
	Fn4458(m, w, ac, h)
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
	Fn2323(m, h)
	a = m.M
d:
	return 0
j:
	j = 0
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if l == C {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = ae + -1
	Fn2386(m, l)
	a = m.M
	d = l
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ah = Fn1710(m, b, g)
	a = m.M
	if ah < K {
		goto p
	}
	i = 19619644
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
	Fn2323(m, g)
	a = m.M
	e = c
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aa = Fn4470(m, Z, x)
	a = m.M
	z = aa
	goto l
s:
	b = C
	goto o
m:
	D = Fn4588(m, 19608672)
	a = m.M
	if D == 0 {
		goto s
	}
	d = D
	goto n
e:
	Fn2323(m, R)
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
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, p, 16923658)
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
	x = Fn1228(m, w)
	a = m.M
	return -1
g:
	if l1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c - b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn674(m, l0, r+b)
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
	y = Fn674(m, l0, j+b)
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
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = Fn4626(m, 16786608, l2, x, x)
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
	b = Fn509(m, aj)
	a = m.M
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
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
	Fn4503(m, 16937622, 604)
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
		Fn4467(m, am, 16928100)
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
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aq, 16800745)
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
	aB = Fn674(m, l0, e+1)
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
	f = 19619644
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aA, 17018645)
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
	O = Fn509(m, k)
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
	Fn2323(m, c)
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
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	H = Fn889(m, l0, l1, l2, i, l4)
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
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	if l1 == o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	N = Fn4459(m, l0, A, 16854222, b+16)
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
	g = Fn891(m, l0, l2, i, l4, f+12)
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
	Fn2323(m, n)
	a = m.M
d:
	w = t + -1
	if w != 0 {
		t = w
		l = l + 4
		goto o
	}
n:
	Fn2582(m, g+-4)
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
	Fn2323(m, e)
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
	Fn2323(m, c)
	a = m.M
e:
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[25]))
	if l1 == p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Q = Fn4489(m, l0, D, 16794399, b+48)
	a = m.M
	d = p
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	O = Fn4459(m, l0, A, 16854176, b)
	a = m.M
	d = o
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	R = Fn4489(m, l0, D, 16794356, b+32)
	a = m.M
	d = p
	goto a
}
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	d = Fn3310(m, 16896653)
	a = m.M
	if d == n {
		goto b
	}
	Fn4458(m, f, z, d)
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
	c = n
a:
	m.G0 = b + 16
	return c
f:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 | q
	A = Fn2368(m, f, b+12, l1, b+8)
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
	Fn2323(m, e)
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
	Fn2323(m, g)
	a = m.M
	c = j
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	t = -2
	k = Fn922(m, f, D&t, e&t, l2)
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
	Fn2323(m, h)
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
	Fn2323(m, i)
	a = m.M
	c = k
	goto a
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, z, d, e, ay, az, aA, q, aB, H, b, V, l, n, o, f float64
	var W, X, g, h, I, Y, Z, aa, ab, r, J, ac, s, K, ad, t float64
	var ae, aC, A, aD, aE, aF, af, ag, ah, aG, aH, u, L, aI, aJ, aK float64
	var aL, aM, ai, aN, aj, i, N, c, aO, B, C, aP, aQ, aR, aS, j float64
	var ak, aT, D, E, aU, aV, aW, aX, k, al float64
	var am, an, O, P, ao, ap, aq, Q, R, aY, ar int64
	var S, as, at, F, v, G, aZ, w, au, a0, av, a1, x, T, a2, a3 int32
	var y, U, a4, aw, ax int32
	_, _ = aZ, a0
	p = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(z, float64(0)) != 0 {
		goto k
	}
	if base.F64_ne(p, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		return
	}
k:
	d = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(e, float64(0)) != 0 {
		goto f
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(z, float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 18
m:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	return
f:
	if base.F64_eq(e, e)&base.F64_eq(d, d) != 0 {
		goto n
	}
	b = base.F64_add(d, e)
a:
	V = base.F64_mul(z, b)
	l = base.F64_abs(e)
	n = base.F64_abs(d)
	aZ = base.B2i32(uint64(base.I64_reinterpret_f64(l)) < uint64(base.I64_reinterpret_f64(n)))
	if uint64(base.I64_reinterpret_f64(l)) < uint64(base.I64_reinterpret_f64(n)) {
		goto o
	}
	o = n
p:
	P = base.I64_reinterpret_f64(o)
	ao = int64(uint64(P) >> 52)
	if ao == 2047 {
		ad = o
		goto g
	}
	if uint64(base.I64_reinterpret_f64(l)) < uint64(base.I64_reinterpret_f64(n)) {
		goto q
	}
	f = l
r:
	if base.B2i32(P == 0) == 0 {
		goto s
	}
	t = f
e:
	ae = Fn9446(m, t, z)
	a = m.M
	if base.F64_eq(p, float64(0)) != 0 {
		N = ae
		c = V
		goto t
	}
	aC = Fn9440(m, t)
	a = m.M
	A = base.F64_mul(p, base.F64_neg(b))
	Q = base.I64_reinterpret_f64(A)
	w = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if 63 <= uint32(w+-969) {
		goto u
	}
	au = w
v:
	a0 = 0
	aF = *(*float64)(unsafe.Add(a, _consts[35]))
	af = *(*float64)(unsafe.Add(a, _consts[36]))
	ag = base.F64_add(base.F64_mul(A, aF), af)
	ah = base.F64_sub(ag, af)
	aG = *(*float64)(unsafe.Add(a, _consts[37]))
	aH = *(*float64)(unsafe.Add(a, _consts[38]))
	u = base.F64_add(base.F64_mul(ah, aG), base.F64_add(base.F64_mul(ah, aH), A))
	L = base.F64_mul(u, u)
	aI = *(*float64)(unsafe.Add(a, _consts[39]))
	aJ = *(*float64)(unsafe.Add(a, _consts[40]))
	aK = *(*float64)(unsafe.Add(a, _consts[41]))
	aL = *(*float64)(unsafe.Add(a, _consts[42]))
	R = base.I64_reinterpret_f64(ag)
	av = base.I32_wrap_i64(R) << 4 & 2032
	aM = *(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	ai = base.F64_add(base.F64_mul(base.F64_mul(L, L), base.F64_add(base.F64_mul(u, aI), aJ)), base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(u, aK), aL)), base.F64_add(aM, u)))
	aY = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	ar = aY + R<<45
	if au != 0 {
		goto w
	}
	aN = Fn9429(m, ai, ar, R)
	a = m.M
	i = aN
b:
	N = base.F64_mul(i, ae)
	c = base.F64_add(base.F64_mul(p, aC), V)
t:
	a1 = m.G0
	x = a1 - 16
	m.G0 = x
	T = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < uint32(T) {
		goto x
	}
	if uint32(T) < 1045430272 {
		j = c
		goto c
	}
	aO = Fn9418(m, c, float64(0), 0)
	a = m.M
	j = aO
c:
	m.G0 = x + 16
	ak = base.F64_mul(N, j)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ak
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	U = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < uint32(U) {
		goto y
	}
	if uint32(U) < 1044816030 {
		k = float64(1)
		goto d
	}
	aT = Fn9415(m, c, float64(0))
	a = m.M
	k = aT
d:
	m.G0 = y + 16
	al = base.F64_mul(N, k)
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	if base.F64_eq(base.F64_abs(al), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto z
	}
	if base.F64_ne(base.F64_abs(ak), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
z:
	if aw != 0 {
		goto h
	}
	ax = 68
B:
	*(*int32)(unsafe.Add(a, _consts[2])) = ax
h:
	return
n:
	an = base.I64_reinterpret_f64(e)
	S = base.I32_wrap_i64(int64(uint64(an) >> 32))
	as = base.I32_wrap_i64(an)
	if S+-1072693248|as == 0 {
		ay = Fn9411(m, d)
		a = m.M
		b = ay
		goto a
	}
	at = int32(uint32(S)>>30) & 2
	O = base.I64_reinterpret_f64(d)
	F = at | base.I32_wrap_i64(int64(uint64(O)>>63))
	v = base.I32_wrap_i64(int64(uint64(O)>>32)) & 2147483647
	if v|base.I32_wrap_i64(O) != 0 {
		goto C
	}
	switch F {
	default:
		H = d
	case 2:
		goto D
	case 3:
		goto E
	}
i:
	b = H
	goto a
F:
	aB = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[45])))
	H = aB
	goto i
G:
	if v == 2146435072 {
		goto H
	}
	if uint32(v) <= uint32(G+67108864) {
		goto I
	}
H:
	b = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
E:
	b = float64(-3.141592653589793)
	goto a
D:
	b = float64(3.141592653589793)
	goto a
C:
	G = S & 2147483647
	if G|as == 0 {
		b = base.F64_copysign(float64(1.5707963267948966), d)
		goto a
	}
	if G != 2146435072 {
		goto G
	}
	if v != 2146435072 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[46])))
	b = az
	goto a
I:
	if at == 0 {
		goto J
	}
	if uint32(v+67108864) < uint32(G) {
		q = float64(0)
		goto K
	}
J:
	aA = Fn9411(m, base.F64_abs(base.F64_div(d, e)))
	a = m.M
	q = aA
K:
	switch F {
	default:
		H = q
		goto i
	case 1:
		goto L
	case 2:
		goto M
	case 3:
	}
	b = base.F64_add(base.F64_add(q, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
M:
	b = base.F64_sub(float64(3.141592653589793), base.F64_add(q, float64(-1.2246467991473532e-16)))
	goto a
L:
	b = base.F64_neg(q)
	goto a
g:
	t = ad
	goto e
o:
	o = l
	goto p
q:
	f = n
	goto r
s:
	ap = base.I64_reinterpret_f64(f)
	aq = int64(uint64(ap) >> 52)
	if aq == 2047 {
		t = f
		goto e
	}
	if !(base.I32_wrap_i64(aq)-base.I32_wrap_i64(ao) < 65) {
		t = base.F64_add(l, n)
		goto e
	}
	if uint64(ap) < 6908521828386340864 {
		goto N
	}
	W = float64(1.90109156629516e-211)
	g = base.F64_mul(o, W)
	h = base.F64_mul(f, W)
	I = float64(5.260135901548374e+210)
j:
	Y = base.F64_mul(h, h)
	Z = base.F64_mul(g, g)
	aa = float64(1.34217729e+08)
	ab = base.F64_mul(g, aa)
	r = base.F64_add(ab, base.F64_sub(g, ab))
	J = base.F64_sub(g, r)
	ac = base.F64_mul(h, aa)
	s = base.F64_add(ac, base.F64_sub(h, ac))
	K = base.F64_sub(h, s)
	ad = base.F64_mul(I, base.F64_sqrt(base.F64_add(Y, base.F64_add(Z, base.F64_add(base.F64_add(base.F64_mul(J, J), base.F64_add(base.F64_mul(base.F64_add(r, r), J), base.F64_sub(base.F64_mul(r, r), Z))), base.F64_add(base.F64_mul(K, K), base.F64_add(base.F64_mul(base.F64_add(s, s), K), base.F64_sub(base.F64_mul(s, s), Y))))))))
	goto g
N:
	if 2580562586483294207 < uint64(P) {
		g = o
		h = f
		I = float64(1)
		goto j
	}
	X = float64(5.260135901548374e+210)
	g = base.F64_mul(o, X)
	h = base.F64_mul(f, X)
	I = float64(1.90109156629516e-211)
	goto j
u:
	if !(969 <= uint32(w)) {
		i = float64(1)
		goto b
	}
	if uint32(w) < 1033 {
		au = 0
		goto v
	}
	if Q == -4503599627370496 {
		i = float64(0)
		goto b
	}
	if w == 2047 {
		i = base.F64_add(A, float64(1))
		goto b
	}
	if !(-1 < Q) {
		aD = Fn9426(m, 0)
		a = m.M
		i = aD
		goto b
	}
	aE = Fn9427(m, 0)
	a = m.M
	i = aE
	goto b
w:
	aj = base.F64_reinterpret_i64(ar)
	i = base.F64_add(base.F64_mul(aj, ai), aj)
	goto b
x:
	if !(uint32(T) < 2146435072) {
		j = base.F64_sub(c, c)
		goto c
	}
	a2 = Fn9417(m, c, x)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(x)+8))
	C = *(*float64)(unsafe.Add(a, uint32(x)))
	switch a2 & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	aP = Fn9418(m, C, B, 1)
	a = m.M
	j = aP
	goto c
Q:
	aS = Fn9415(m, C, B)
	a = m.M
	j = base.F64_neg(aS)
	goto c
P:
	aR = Fn9418(m, C, B, 1)
	a = m.M
	j = base.F64_neg(aR)
	goto c
O:
	aQ = Fn9415(m, C, B)
	a = m.M
	j = aQ
	goto c
y:
	if !(uint32(U) < 2146435072) {
		k = base.F64_sub(c, c)
		goto d
	}
	a4 = Fn9417(m, c, y)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(y)+8))
	E = *(*float64)(unsafe.Add(a, uint32(y)))
	switch a4 & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	aU = Fn9415(m, E, D)
	a = m.M
	k = aU
	goto d
T:
	aX = Fn9418(m, E, D, 1)
	a = m.M
	k = aX
	goto d
S:
	aW = Fn9415(m, E, D)
	a = m.M
	k = base.F64_neg(aW)
	goto d
R:
	aV = Fn9418(m, E, D, 1)
	a = m.M
	k = base.F64_neg(aV)
	goto d
A:
	if aw != 68 {
		goto h
	}
	ax = 0
	goto B
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	I = Fn4454(m, B, 16798936, b+16)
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
	h = base.B2i32(c == 19638760)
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
	L = *(*int32)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	R = Fn4454(m, L, 16903479, b)
	a = m.M
	goto h
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l1 != 19619644 {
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
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	if b == z {
		goto e
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	A = Fn4454(m, i, 16840846, d)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
	a = m.M
	e = f
	goto a
h:
	C = Fn903(m, k, l1)
	a = m.M
	e = C
	goto a
d:
	c = r
	goto j
i:
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	p = Fn9547(m, o, 46)
	a = m.M
	if p != 0 {
		goto l
	}
	q = o
m:
	y = Fn3310(m, q)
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
	B = Fn4454(m, i, 16840810, d+16)
	a = m.M
o:
	if b == 0 {
		goto b
	}
	goto k
n:
	Fn4467(m, i, 16840787)
	a = m.M
	goto o
}
func Fn1200(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	x = l0 + 24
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
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, r, s, t, i, u, D, v, j, k, E int32
	var F, c, G, H, I, J, K, L, l, w, x, y, z, n, o, A int32
	var N, p, q, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16793923, b)
	a = m.M
	d = -1
	goto a
b:
	k = j
	goto d
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto b
	}
	i = g + 16
	u = t
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == e {
		goto j
	}
	v = u + -1
	if v == 0 {
		j = s
		goto b
	}
	i = i + 4
	u = v
	goto i
k:
	j = base.B2i32(e == 19638760)
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto f
	}
	goto k
j:
	k = 1
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = Fn4454(m, K, 16834694, b+16)
		a = m.M
		d = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		x = l
		goto l
	}
	w = l + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = w
l:
	if l1 == 0 {
		p = x
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	z = 0
	if z < y {
		goto n
	}
	n = z
o:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n < o {
		goto p
	}
	A = o - base.B2i32(o != 0)
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	p = N
m:
	q = 0
	if 1073741823 < p {
		d = q
		goto a
	}
	B = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = q
	goto a
n:
	n = y
	goto o
p:
	A = n
	goto q
}
func Fn1209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, r, s, t, i, u, D, v, j, k, E int32
	var F, c, G, H, I, J, K, L, l, w, x, y, z, n, o, A int32
	var N, p, q, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16793923, b)
	a = m.M
	d = -1
	goto a
b:
	k = j
	goto d
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto b
	}
	i = g + 16
	u = t
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == e {
		goto j
	}
	v = u + -1
	if v == 0 {
		j = s
		goto b
	}
	i = i + 4
	u = v
	goto i
k:
	j = base.B2i32(e == 19638760)
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16817289
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = Fn4454(m, K, 16834694, b+16)
		a = m.M
		d = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		x = l
		goto l
	}
	w = l + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = w
l:
	if l1 == 0 {
		p = x
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	z = 0
	if z < y {
		goto n
	}
	n = z
o:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n < o {
		goto p
	}
	A = o - base.B2i32(o != 0)
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	p = N
m:
	q = 0
	if 1073741823 < p {
		d = q
		goto a
	}
	B = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = q
	goto a
n:
	n = y
	goto o
p:
	A = n
	goto q
}
func Fn1210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, r, s, t, i, u, D, v, j, k, E int32
	var F, c, G, H, I, J, K, L, l, w, x, y, z, n, o, A int32
	var N, p, q, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16793923, b)
	a = m.M
	d = -1
	goto a
b:
	k = j
	goto d
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto b
	}
	i = g + 16
	u = t
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == e {
		goto j
	}
	v = u + -1
	if v == 0 {
		j = s
		goto b
	}
	i = i + 4
	u = v
	goto i
k:
	j = base.B2i32(e == 19638760)
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto f
	}
	goto k
j:
	k = 1
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = Fn4454(m, K, 16834694, b+16)
		a = m.M
		d = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		x = l
		goto l
	}
	w = l + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = w
l:
	if l1 == 0 {
		p = x
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	z = 0
	if z < y {
		goto n
	}
	n = z
o:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n < o {
		goto p
	}
	A = o - base.B2i32(o != 0)
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	p = N
m:
	q = 0
	if 1073741823 < p {
		d = q
		goto a
	}
	B = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = q
	goto a
n:
	n = y
	goto o
p:
	A = n
	goto q
}
func Fn1214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, q, r, s, i, t, D, u, j, k, E int32
	var F, c, G, H, I, J, K, L, l, v, w, x, y, n, z, A int32
	var N, o, p, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
	if J&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = Fn4454(m, K, 16834694, b+16)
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
	Fn2323(m, c)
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
func Fn1215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, q, r, s, i, t, D, u, j, k, E int32
	var F, c, G, H, I, J, K, L, l, v, w, x, y, n, z, A int32
	var N, o, p, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16817289
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = Fn4454(m, K, 16834694, b+16)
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
	Fn2323(m, c)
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
func Fn1216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, q, r, s, i, t, D, u, j, k, E int32
	var F, c, G, H, I, J, K, L, l, v, w, x, y, n, z, A int32
	var N, o, p, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
	if J&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		L = Fn4454(m, K, 16834694, b+16)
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
	Fn2323(m, c)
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
func Fn1275(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn1194(m, l0, d, l1, g, c+8)
	a = m.M
	if E < g {
		e = g
		goto b
	}
	r = 19619644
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
	Fn2323(m, b)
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
	if j != 19637168 {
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, D, 17005392)
	a = m.M
	e = C
	goto b
j:
	h = b
	goto k
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2323(m, d)
	a = m.M
b:
	p = 19731580
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	B = m.G0
	e = B - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, _consts[49]))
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
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = Fn4610(m, 19731596, G, l2, 0, 16839333, 19591996, e+12)
	a = m.M
	q = H
i:
	m.G0 = e + 16
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	if q != 0 {
		goto j
	}
	if 1073741823 < f {
		c = -1
		goto a
	}
	i = -1
	r = f + i
	*(*int32)(unsafe.Add(a, _consts[51])) = r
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
	Fn4503(m, 16938006, 1435)
	a = m.M
	q = 0
	goto i
d:
	Fn2323(m, y)
	a = m.M
	c = z
	goto a
j:
	if 1073741823 < f {
		goto e
	}
	s = f + -1
	*(*int32)(unsafe.Add(a, _consts[51])) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, p)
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
func Fn1590(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2323(m, j)
	a = m.M
b:
	d = Fn3324(m, 16959994, t)
	a = m.M
	if d == 0 {
		goto c
	}
	Fn4458(m, l0, S, d)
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
	Fn2323(m, d)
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
	W = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2323(m, l)
	a = m.M
d:
	e = Fn3324(m, 16959970, b)
	a = m.M
	if e == 0 {
		goto e
	}
	Fn4458(m, l0, W, e)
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
	Fn2323(m, e)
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
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn3310(m, 16924740)
	a = m.M
	if f == Z {
		goto f
	}
	Fn4458(m, l0, aa, f)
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
	Fn2323(m, f)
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
	if q == 19614240 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ab&536870912 != 0 {
		goto g
	}
	ac = Fn2866(m, q, 19614240)
	a = m.M
	if ac != 0 {
		goto g
	}
o:
	Fn4503(m, 16937485, 4611)
	a = m.M
	I = -1
p:
	if I < 1 {
		goto m
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn3310(m, 16924732)
	a = m.M
	if g == ae {
		goto h
	}
	Fn4458(m, l0, af, g)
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
	Fn2323(m, g)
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
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn3310(m, 16925058)
	a = m.M
	if h == ah {
		goto i
	}
	Fn4458(m, l0, ai, h)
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
	Fn2323(m, h)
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
	ak = Fn1013(m, l0, aj, 0, i, k)
	a = m.M
	c = ak >> 31
	goto a
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, h, c, i, j, k, v, w, l, n, d, o, p, q, r int32
	var e, g, s, t, x, b int32
	if l1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, u, 16926442)
	a = m.M
d:
	b = -1
a:
	return b
c:
	if l1 != 19619644 {
		goto e
	}
	f = 0
	h = l0 + 60
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = i + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 19619644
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn4467(m, x, 16895810)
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
	Fn2323(m, e)
	a = m.M
	return 0
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(d))) = 16937432
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 508
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		B = *(*int32)(unsafe.Add(a, _consts[25]))
		C = Fn4459(m, A, B, 16855515, d)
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
	p = Fn2581(m, D, f<<2)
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
	F = Fn1228(m, E)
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
func Fn1811(m *base.Module, l0 int64) int32 {
	a := m.M
	var x, f, g, y, z, d, A, B, p, h, k, q, r, b, C, D int32
	var E, F, i, j, G, H, s, e, I, t, l, c, n int32
	var u, v, o, w int64
	_, _, _ = B, E, I
	if !(1029 < uint64(l0+5)) {
		return base.I32_wrap_i64(l0)<<4 + 19674560
	}
	if 2147483646 < uint64(l0+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = z + -1
	Fn2386(m, g)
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
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, D, 16845704)
	a = m.M
	c = C
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		B = Fn1228(m, A)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p + 1
j:
	Fn2386(m, d)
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = H + -1
	Fn2386(m, j)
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
	e = Fn2589(m, s<<2+12)
	a = m.M
	if e == 0 {
		I = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = t + 1
o:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto l
m:
	s = b
	goto n
}
func Fn1835(m *base.Module, l0 int64) int32 {
	a := m.M
	var x, f, g, y, z, d, A, B, p, h, k, q, r, b, C, D int32
	var E, F, i, j, G, H, s, e, I, t, l, c, n int32
	var u, v, o, w int64
	_, _, _ = B, E, I
	if !(1029 < uint64(l0+5)) {
		return base.I32_wrap_i64(l0)<<4 + 19674560
	}
	if uint64(l0+-1073741824) < 18446744071562067969 {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = z + -1
	Fn2386(m, g)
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
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, D, 16845704)
	a = m.M
	c = C
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		B = Fn1228(m, A)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p + 1
j:
	Fn2386(m, d)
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = H + -1
	Fn2386(m, j)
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
	e = Fn2589(m, s<<2+12)
	a = m.M
	if e == 0 {
		I = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = t + 1
o:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto l
m:
	s = b
	goto n
}
func Fn1873(m *base.Module, l0 int64) int32 {
	a := m.M
	var x, f, g, y, z, d, A, B, p, h, k, q, r, b, C, D int32
	var E, F, i, j, G, H, s, e, I, t, l, c, n int32
	var u, v, o, w int64
	_, _, _ = B, E, I
	if !(1029 < uint64(l0+5)) {
		return base.I32_wrap_i64(l0)<<4 + 19674560
	}
	if 2147483646 < uint64(l0+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = z + -1
	Fn2386(m, g)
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
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, D, 16845704)
	a = m.M
	c = C
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		B = Fn1228(m, A)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = p + 1
j:
	Fn2386(m, d)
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = H + -1
	Fn2386(m, j)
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
	e = Fn2589(m, s<<2+12)
	a = m.M
	if e == 0 {
		I = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = t + 1
o:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto l
m:
	s = b
	goto n
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, o, p, O, P, q, c, Q, r, R, S, s, e, t int32
	var u, h, v, i, j, w, x, y, k, z, T, A, l, n, B, U int32
	var C, D, V, E, F, G, W, d, H, I, J, f, g, K int32
	_ = V
	L = m.G0
	b = L - 16
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 19646544 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o != -1 {
		G = o
		goto d
	}
f:
	p = Fn2347(m, l1)
	a = m.M
	if p != -1 {
		G = p
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	q = P + 88
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == r {
		goto g
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2323(m, e)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	K = -1
h:
	m.G0 = b + 16
	return K
d:
	W = Fn1934(m, l0, l1, G, b+12)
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
	if h != 19614240 {
		goto j
	}
	C = 17017318
	D = r
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = Fn4454(m, D, C, b)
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
	Fn2323(m, c)
	a = m.M
	goto a
j:
	v = 19614240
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
	B = 17017359
p:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = 17017318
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
func Fn1956(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g == 19614240 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if W&536870912 != 0 {
		goto b
	}
	u = 19614240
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2624
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = Fn4459(m, aa, ab, 16855515, e)
	a = m.M
	m.G0 = e + A
	d = 0
a:
	m.G0 = b + 16
	return d
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad != 19646544 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if B != -1 {
		U = B
		goto g
	}
l:
	C = Fn2347(m, l1)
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
	Fn2323(m, h)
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
	al = Fn1934(m, l0, l1, U, b+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = am
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 19614240 {
		goto q
	}
	Q = 17017318
	R = E
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ak = Fn4454(m, R, Q, b)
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
	Fn2323(m, c)
	a = m.M
	d = f
	goto a
q:
	I = 19614240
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
	P = 17017359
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
	P = 17017318
	goto w
}
func Fn2079(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(Q) <= uint32(b) {
		goto f
	}
	if uint32(b) < uint32(Q+-16384) {
		goto f
	}
	R = 16795246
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
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	aR = Fn4459(m, h, aQ, 16832682, c+16)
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
	if t == 19614240 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aW&536870912 != 0 {
		goto d
	}
	aX = Fn2866(m, t, 19614240)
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
	al = Fn2347(m, a8)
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
	if D == 19614240 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if a9&536870912 != 0 {
		goto e
	}
	ba = Fn2866(m, D, 19614240)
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
	aV = Fn9512(m, U, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, U)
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
func Fn2177(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[8]))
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
				Fn519(m, b+16)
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
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if X == 0 {
	} else {
		Fn3649(m, l0)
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
		ac = *(*int32)(unsafe.Add(a, _consts[8]))
		L = ac + 3824
		ad = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = ad + -1
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	N = ae + 3752
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = O + -1
	}
	Fn2592(m, l0+(G<<17>>31-base.B2i32(G&24 != 0))<<3)
	a = m.M
	return
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	e = Fn1692(m, bb)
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
	U = Fn2176(m, l0, T, l6)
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
	Fn4503(m, 16937432, 265)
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
	Fn2323(m, e)
	a = m.M
	ac = 0
	goto v
s:
	W = 0
	z = l1
	A = W
	X = W
y:
	Y = Fn2176(m, l0, z, l6)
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
	br = Fn2212(m, l0, v, c, h, k, l6)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if t == ad {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = bl + -1
	Fn2386(m, t)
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
	ae = Fn4588(m, 19608672)
	a = m.M
	if ae == 0 {
		ai = ad
		goto j
	}
	b = ae
	goto E
F:
	af = Fn2580(m, j, 4)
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
	Fn2323(m, b)
	a = m.M
k:
	bm = Fn4493(m)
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
	Fn2323(m, d)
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
	bE = Fn2212(m, l0, n, c, h, i, l6)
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
	f = Fn1692(m, bs)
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
	aB = Fn2213(m, l0, aA, aw, av, au, at, l6)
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
	Fn2323(m, f)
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
	aG = Fn2213(m, l0, F, aw, av, au, aD, l6)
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
	g = Fn1692(m, bF)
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
	aW = Fn2213(m, l0, aV, aR, aQ, aP, aO, l6)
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
	Fn2323(m, g)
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
	a1 = Fn2213(m, l0, K, aR, aQ, aP, aY, l6)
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
func Fn2275(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, d, n, e, f, o, p, q, g, r, E, s, h, i, F int32
	var G, t, u, H, j, I, J, v, w, K, x, L, y, N, k, z int32
	var O, P, Q, R, S, A, l, T, B, U, C, V, c int32
	_, _, _, _ = G, J, P, Q
	D = m.G0
	b = D - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto d
	}
	n = 19619052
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
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn4454(m, F, 16954623, b+32)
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
	j = Fn2579(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	if j != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = Fn1228(m, I)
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
	L = *(*int32)(unsafe.Add(a, _consts[7]))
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
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	P = Fn4454(m, O, 16854055, b+16)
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
	V = Fn2276(m, l0, C)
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
	R = *(*int32)(unsafe.Add(a, _consts[25]))
	S = m.G0
	A = 16
	l = S - A
	m.G0 = l
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	Fn4490(m, T, R, 16854547, b)
	a = m.M
	m.G0 = l + A
	c = -1
	goto a
}
func Fn2333(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	l = g + 12
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s&r == L {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O & -17
	Fn4587(m, g)
	a = m.M
h:
	if s&8 == 0 {
		goto e
	}
	P = Fn4669(m, g)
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
	t = 16979853
	u = Fn9540(m, t)
	a = m.M
	if -1 < u {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, V, 16876201)
	a = m.M
	w = U
l:
	c = w
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(g+8)))
	R = Fn5362(m)
	a = m.M
	if R == 0 {
		goto g
	}
	S = Fn5336(m)
	a = m.M
	if Q != S {
		goto g
	}
	T = Fn7546(m, g)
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
	if x != 19646544 {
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
	W = Fn3308(m, t, u, 1, v, v)
	a = m.M
	w = W
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(x+68)))
	if o != 0 {
		goto o
	}
	X = Fn2334(m, l0)
	a = m.M
	c = X
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	c = l0
	goto a
o:
	Y = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(z) <= uint32(d) {
		p = o
		goto b
	}
	if uint32(d) < uint32(z+-16384) {
		p = o
		goto b
	}
	A = 16796861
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
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	af = Fn4459(m, e, ae, 16832682, b+16)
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
	aj = Fn9512(m, D, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	h = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2323(m, k)
	a = m.M
c:
	i = Fn3324(m, 16951523, d)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4458(m, e, ao, i)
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
	Fn2323(m, i)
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
	Fn2323(m, f)
	a = m.M
	c = h
	goto a
}
func Fn2436(m *base.Module, l0 int32, l1 int32) {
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
	Fn2427(m, 21, 17037722, 0)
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
		Fn2427(m, 21, 17032978, 0)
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
func Fn2501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, x, y, b, e, z, A, B, C, c, k, g, D, h int32
	var l, n, o, i, E, p, d, F, q, r, G, f, s, t, j, H int32
	_, _, _, _ = x, D, F, G
	if l0 == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, _consts[54]))
		w = Fn9540(m, l0)
		a = m.M
		x = Fn9501(m, l0, 1, w, v)
		a = m.M
	}
	y = *(*int32)(unsafe.Add(a, _consts[55]))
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
	h = *(*int32)(unsafe.Add(a, _consts[56]))
	if h != 0 {
		goto j
	}
	l = 1
k:
	*(*int32)(unsafe.Add(a, _consts[56])) = l
	if h == 0 {
		goto l
	}
	n = g + -1
	if uint32(g) < 2 {
		goto m
	}
	o = Fn9226(m)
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
	Fn2427(m, 21, 17037361, 0)
	a = m.M
l:
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	s = f + c
	*(*int32)(unsafe.Add(a, _consts[55])) = s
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
	base.MemoryCopy(m, f+19930080, l0, j)
d:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = H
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
	F = Fn9178(m, 19551288, i, d, i)
	a = m.M
	m.G0 = d + p
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	goto c
o:
	q = n
	goto p
q:
	j = f ^ t
	goto r
}
func Fn2667(m *base.Module, l0 int32) int32 {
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
	if g == 19635428 {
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
	Fn2323(m, g)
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
	Fn2582(m, i)
	a = m.M
f:
	m.G0 = c + 64
	return 0
}
func Fn2686(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g == 19635428 {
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
	Fn2323(m, g)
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
	Fn2582(m, i)
	a = m.M
f:
	m.G0 = c + 64
	return 19619644
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, A, B, k, C, D, l, b, c, E, g, n, d, e, o int32
	var p, F, G, q, r, h, s, t, u, v, w, x, y, z, H, I int32
	var J, f int32
	_ = E
	i = 19620436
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
	q = Fn2344(m, F, G, p)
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
		f = 19571624
		goto a
	case 1:
		goto l
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn2341(m, H, I, l2)
	a = m.M
	return J
a:
	return f
k:
	f = 0
	goto a
l:
	return 19571608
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
	w = 19571624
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
	z = 19571608
u:
	return z
m:
	if c < b {
		goto v
	}
	y = 19571608
w:
	return y
p:
	if c < b {
		goto x
	}
	x = 19571624
y:
	return x
o:
	if b == c {
		goto z
	}
	v = 19571608
A:
	return v
n:
	if b == c {
		goto B
	}
	u = 19571624
C:
	return u
B:
	u = 19571608
	goto C
z:
	v = 19571624
	goto A
r:
	w = 19571608
	goto s
x:
	x = 19571608
	goto y
v:
	y = 19571624
	goto w
t:
	z = 19571624
	goto u
}
func Fn2851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, e, x, ad, y, z, n, A, b, ae, f, B, af, C, D, o int32
	var E, ag, ah, F, ai, G, g, aj, p, q, H, I, J, h, ak, K int32
	var L, N, r, O, s, i, P, Q, al, am, c, R, an, S, j, ao int32
	var t, u, T, U, V, k, ap, W, X, Y, v, Z, w, l, aa, ab int32
	var aq, ar, d int32
	_, _ = aj, ao
	ac = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if ac != 0 {
		d = 1
		goto a
	}
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if x&4096 == e {
		d = e
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1+206))))
	if 999 < uint32(ad) {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 1 {
		S = x
		goto g
	}
	n = y + 16
	A = z
h:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if ae != 0 {
		c = 1
		goto b
	}
	f = 0
	B = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if B&4096 == f {
		c = f
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b+206))))
	if 999 < uint32(af) {
		c = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+168)))
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if D < 1 {
		G = B
		goto i
	}
	o = C + 16
	E = D
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = Fn2851(m, l0, ag)
	a = m.M
	if ah == 0 {
		c = f
		goto b
	}
	F = E + -1
	if F != 0 {
		o = o + 4
		E = F
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+84)))
	G = ai
i:
	if G&256 == 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	if 131070 < uint32(g) {
		c = f
		goto b
	}
	aj = 5888
	p = g + 1
	q = *(*int32)(unsafe.Add(a, _consts[57]))
	if q == g {
		goto m
	}
	H = q
n:
	*(*int32)(unsafe.Add(a, _consts[57])) = H
	if q != g {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if J != 0 {
		N = J
		r = I
		O = p
		goto c
	}
	s = I
	i = p
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = i
	P = 1
	Q = b + 206
	al = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	am = al + P
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(s+i&4095<<2)+uint32(_consts[58]))) = b
	c = P
b:
	if c == 0 {
		d = e
		goto a
	}
	R = A + -1
	if R != 0 {
		n = n + 4
		A = R
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	S = an
g:
	if S&256 == 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	if 131070 < uint32(j) {
		d = e
		goto a
	}
	ao = 5888
	t = j + 1
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	if u == j {
		goto q
	}
	T = u
r:
	*(*int32)(unsafe.Add(a, _consts[57])) = T
	if u != j {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if V != 0 {
		Y = V
		v = U
		Z = t
		goto e
	}
	w = U
	l = t
f:
	*(*int32)(unsafe.Add(a, uint32(l1+192))) = l
	aa = 1
	ab = l1 + 206
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ar = aq + aa
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(w+l&4095<<2)+uint32(_consts[58]))) = l1
	d = aa
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(r+N&4095<<2)+uint32(_consts[58]))) = 0
	s = r
	i = O
	goto d
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if h == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = h + 1
	ak = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if L == ak {
		s = K
		i = h
		goto d
	}
	N = L
	r = K
	O = h
	goto c
m:
	H = p
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(v+Y&4095<<2)+uint32(_consts[58]))) = 0
	w = v
	l = Z
	goto f
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if k == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = k + 1
	ap = 0
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if X == ap {
		w = W
		l = k
		goto f
	}
	Y = X
	v = W
	Z = k
	goto e
q:
	T = t
	goto r
}
func Fn2858(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn9540(m, s)
	a = m.M
	if -1 < t {
		goto j
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ap, 16876201)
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
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	y = at + -1
	i = as + y*28
	z = i + 91548
	if 10 < uint32(y) {
		goto o
	}
	A = i + 97240
p:
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	if au == l0 {
		goto q
	}
	B = A
r:
	C = B + 16
s:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = Fn1954(m, av, 19702064, e+12)
	a = m.M
	if aw != 0 {
		goto b
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[47]))
	az = Fn4454(m, ay, 16943095, ax)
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
	aq = Fn3308(m, s, t, 1, u, u)
	a = m.M
	v = aq
	goto k
d:
	Fn2323(m, c)
	a = m.M
	g = al
	goto a
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&16 == 0 {
		goto c
	}
	H = 19707264
	if b != H {
		goto u
	}
	S = 1
v:
	if S != 0 {
		goto c
	}
	T = 19701904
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
	Fn3245(m, ae)
	a = m.M
	aM = Fn3325(m, ae, 16946405, d)
	a = m.M
	if -1 < aM {
		goto y
	}
	Fn3249(m, f+12)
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
	Fn2323(m, b)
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
	D = Fn9547(m, j, 46)
	a = m.M
	if D == 0 {
		goto A
	}
	E = Fn3307(m, j, D-j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	if E == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3486(m, aA, e+12)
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
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19707264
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
	aD = *(*int32)(unsafe.Add(a, _consts[61]))
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aD != J {
		o = I
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[62]))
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
	aG = Fn9530(m, P, R, N*J)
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
	aF = *(*int32)(unsafe.Add(a, _consts[63]))
	R = aF
	goto I
G:
	Q = 20
	goto H
w:
	U = 0
	aH = *(*int32)(unsafe.Add(a, _consts[64]))
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aH != V {
		r = U
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[65]))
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
	aK = Fn9530(m, aa, ac, Y*V)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[66]))
	ac = aJ
	goto Q
O:
	ab = 20
	goto P
y:
	aN = Fn3264(m, f+12)
	a = m.M
	af = aN
	goto z
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	B = Fn4454(m, A, 16965215, z)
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
		E = *(*int32)(unsafe.Add(a, _consts[0]))
		F = Fn4454(m, E, 16799225, e)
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
	q = Fn2909(m, N, l1)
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
func Fn2953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, j, k, r, s, l, t, F, u, v, w, G, H, x, I int32
	var J, K, e, L, N, y, n, O, h, f, P, c, i, Q, o, z int32
	var R, S, T, A, B, p, C, U, V, d, q, D, E int32
	_, _, _, _ = R, S, U, V
	b = Fn2349(m, l0, 19700784)
	a = m.M
	if b == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 19618264 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if j != 0 {
		goto g
	}
	k = g
h:
	if k == 19618264 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if r != 0 {
		k = r
		goto h
	}
b:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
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
	O = Fn889(m, e, b, n, n, n)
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
	Fn2323(m, b)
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
	if I != 1174 {
		goto b
	}
	J = Fn2955(m, l0, l1)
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
	if F == 19618264 {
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
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	if b == o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	R = Fn4459(m, e, z, 16854222, c+16)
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
	Fn2323(m, f)
	a = m.M
f:
	p = 0
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	if b == p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	U = Fn4489(m, e, C, 16794399, c+48)
	a = m.M
	d = p
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	S = Fn4459(m, e, z, 16854176, c)
	a = m.M
	d = o
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	V = Fn4489(m, e, C, 16794356, c+32)
	a = m.M
	d = p
	goto a
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16943370
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn4454(m, u, 17026985, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if w&1 != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16943370
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		z = Fn4454(m, y, 17027074, b+32)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16943370
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	d = 16
	i = b + d
	A = m.G0
	e = A - d
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	C = Fn5582(m, B, 16941618, 16963158, i)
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
	Fn2854(m, l0)
	a = m.M
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if E&2 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	j = G + -1
	f = F + j*28
	k = f + 91548
	if 10 < uint32(j) {
		goto f
	}
	l = f + 97240
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if H == l0 {
		goto h
	}
	n = l
i:
	o = n + 16
j:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	I = 19700160
	g = *(*int32)(unsafe.Add(a, uint32(p+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if J&32 != 0 {
		goto k
	}
	if g == 19614240 {
		goto l
	}
	K = Fn2866(m, g, 19614240)
	a = m.M
	if K == 0 {
		goto m
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, L, 16789825)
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
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = q + 1
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
o:
	N = Fn1946(m, p, I, l1)
	a = m.M
	h = N
	goto b
m:
	Fn4503(m, 16937485, 2799)
	a = m.M
	h = -1
	goto b
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16941367
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn4454(m, v, 17026985, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if x&1 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16941367
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
		z = *(*int32)(unsafe.Add(a, _consts[0]))
		A = Fn4454(m, z, 17027074, b+32)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16941367
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	e = 16
	j = b + e
	B = m.G0
	f = B - e
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	D = Fn5582(m, C, 16941618, 16963158, j)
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
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	k = G + -1
	g = F + k*28
	l = g + 91548
	if 10 < uint32(k) {
		goto e
	}
	n = g + 97240
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if H == l0 {
		goto g
	}
	o = n
h:
	p = o + 16
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	I = 19703960
	h = *(*int32)(unsafe.Add(a, uint32(q+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if J&32 != 0 {
		goto j
	}
	if h == 19614240 {
		goto k
	}
	K = Fn2866(m, h, 19614240)
	a = m.M
	if K == 0 {
		goto l
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, L, 16789825)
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
	Fn2854(m, l0)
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
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = r + 1
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
n:
	N = Fn1946(m, q, I, l1)
	a = m.M
	d = N
	goto b
l:
	Fn4503(m, 16937485, 2799)
	a = m.M
	d = -1
	goto b
}
func Fn3051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, V, 16900653)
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
	if J == 1181 {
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
	if L != 1181 {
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
	P = 19619644
l:
	t = P
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = Fn4626(m, 16941625, f, u, u)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16941625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn4454(m, ao, 16796396, b)
	a = m.M
	t = an
	goto c
k:
	P = O
	goto l
}
func Fn3143(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 19725508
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
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, U, 17019090)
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
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 17038679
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
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ap, 17019090)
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 19725508
	L = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 17111357
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 17038677
	goto d
h:
	Y = 19554004
	x = 1
	y = *(*int32)(unsafe.Add(a, _consts[70]))
	Z = Fn9540(m, y)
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
	B = *(*int32)(unsafe.Add(a, _consts[71]))
	ab = Fn9540(m, B)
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
	D = Fn9404(m, C, C)
	a = m.M
	if D != 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4467(m, ad, 16905209)
	a = m.M
	q = -1
f:
	if q < 0 {
		h = -1
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[73]))
	r = Fn2585(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = r
	if r != 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = Fn1228(m, al)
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
	t = b<<5 + 19723380
z:
	f = t
	goto b
x:
	d = Fn3297(m, 1, b)
	a = m.M
	if d != 0 {
		goto A
	}
	f = 0
	goto b
y:
	t = b*24 + 19724404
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
	ah = *(*int32)(unsafe.Add(a, _consts[70]))
	G = Fn3372(m, ah, 0)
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
	aj = Fn9404(m, 0, k)
	a = m.M
K:
	Fn2582(m, k)
	a = m.M
	q = K
	goto f
v:
	j = Fn2585(m, D)
	a = m.M
	if j == 0 {
		ae = Fn4493(m)
		a = m.M
		q = -1
		goto f
	}
	o = 1
	E = 0
	p = Fn9404(m, o, E)
	a = m.M
	if p == E {
		k = j
		n = o
		goto e
	}
	af = Fn9534(m, p, j)
	a = m.M
	if af == 0 {
		k = j
		n = o
		goto e
	}
	F = 0
	ag = Fn9404(m, F, p)
	a = m.M
	k = j
	n = F
	goto e
I:
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	H = 0
	I = Fn3372(m, ai, H)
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
	at = *(*int32)(unsafe.Add(a, _consts[69]))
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
	P = c<<5 + 19723380
P:
	g = P
	goto c
N:
	e = Fn3297(m, 1, c)
	a = m.M
	if e != 0 {
		goto Q
	}
	g = 0
	goto c
O:
	P = c*24 + 19724404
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
	if as != 17111357 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 17038679
	return 0
}
func Fn3336(m *base.Module, l0 int32) int32 {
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
	if n != 19646544 {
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
	c = 19697544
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
	ac = Fn4454(m, ab, 16779759, i)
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
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, O, 16782917)
	a = m.M
	c = N
	goto a
x:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, W, 16782867)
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
		P = Fn4493(m)
		a = m.M
		c = P
		goto a
	}
	b = Fn2589(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		Q = Fn4493(m)
		a = m.M
		c = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = C + 1
y:
	Fn2386(m, b)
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
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, f, w, h, x, y, z, A, k, B, p, i, C, D, l int32
	var E, e, q, F, G, r, s, H, I, J, K, n, g, L, N, O int32
	var d, P, t, u, o, j, Q, c int32
	_ = K
	v = m.G0
	b = v - 48
	m.G0 = b
	f = Fn3334(m, l0, b+44)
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
		Fn4467(m, z, 16842662)
		a = m.M
		Fn2582(m, f)
		a = m.M
		c = y
		goto a
	}
	A = Fn5825(m, f, b+40, b+36, b+32, 1, l2, l1)
	a = m.M
	Fn2582(m, f)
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
	K = Fn1228(m, J)
	a = m.M
	c = 0
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = Fn9540(m, n)
	a = m.M
	if uint32(g) < 2147483631 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, N, 16876307)
	a = m.M
	j = L
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2578(m, Q)
	a = m.M
	c = j
	goto a
f:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, I, 16844067)
	a = m.M
	c = H
	goto a
g:
	k = 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b+k))) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 1
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	D = m.G0
	l = D - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn910(m, E, C, 16811062, b)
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
	Fn4462(m, q, e)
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
	Fn2323(m, e)
	a = m.M
	c = i
	goto a
j:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, G, 16912834)
	a = m.M
	goto k
i:
	switch g {
	case 0:
		o = 19690960
		goto c
	case 1:
		goto l
	default:
	}
	d = Fn2589(m, g+17)
	a = m.M
	if d != 0 {
		goto m
	}
	P = Fn4493(m)
	a = m.M
	j = P
	goto b
c:
	j = o
	goto b
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	j = O*24 + 19690980
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = t + 1
n:
	Fn2386(m, d)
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
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if v != 19646544 {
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
	am = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4467(m, am, 16906276)
	a = m.M
	return al
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if ai&16 != 0 {
		goto n
	}
	Fn4503(m, 16937790, 2441)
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
	h = Fn3297(m, x, D)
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
	K = 19697544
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
	Q = P*24 + 19724404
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
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ax, 16884468)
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
	c = 19697544
d:
	if c != 0 {
		goto M
	}
	return 0
H:
	Q = P<<5 + 19723380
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
		ap = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4467(m, ap, 16782917)
		a = m.M
		c = ao
		goto d
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(R))%32)))) {
		aq = Fn4493(m)
		a = m.M
		c = aq
		goto d
	}
	d = Fn2589(m, 20+R*(b+1))
	a = m.M
	if d == 0 {
		ar = Fn4493(m)
		a = m.M
		c = ar
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19646544
	S = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = S + 1
R:
	Fn2386(m, d)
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
	aE = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, aE, 16921526)
	a = m.M
	u = aD
f:
	e = u
	goto a
U:
	aC = Fn3318(m, f, b)
	a = m.M
	e = aC
	goto a
T:
	aB = Fn3317(m, f, b)
	a = m.M
	e = aB
	goto a
S:
	switch b {
	case 0:
		u = 19697544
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
	g = Fn3297(m, b, t)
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
	ac = ab*24 + 19724404
ac:
	e = ac
	goto a
ab:
	ac = ab<<5 + 19723380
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
func Fn3497(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, d, v, j, k, w, x, e, y, z, l, f, b, n, o int32
	var g, p, q, r, A, B, s, h, t, C, c int32
	_, _, _ = x, z, B
	i = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	k = Fn3396(m, v, d+12, i, i, j, j)
	a = m.M
	if k != -2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16880458
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = Fn4454(m, w, 16834625, d)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	return c
d:
	e = -1
	if !(e < k) {
		y = *(*int32)(unsafe.Add(a, _consts[7]))
		z = Fn1228(m, y)
		a = m.M
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Fn4105(m, l)
	a = m.M
	Fn2578(m, l)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	b = Fn2348(m, f, 16898845)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	if b == 0 {
		c = e
		goto a
	}
	g = Fn3334(m, b, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	if g == 0 {
		goto e
	}
	r = Fn2583(m, g)
	a = m.M
	if r != 0 {
		goto f
	}
	Fn2582(m, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn1228(m, A)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		c = e
		goto a
	}
	h = -1
	t = s + h
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		c = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = h
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2578(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	Fn2582(m, g)
	a = m.M
	c = 0
	goto a
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4625(m, l1, l2, e, l3, 19647660, 2, 3, e, e, n+4)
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
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 19619644 {
		goto k
	}
	v = 16896318
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(c))) = 16913575
	T = Fn4454(m, Q, 16823403, c)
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 19619644 {
		goto n
	}
	x = 16896318
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(d))) = 16913575
	aa = Fn4454(m, X, 16823403, d)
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
	b = Fn509(m, ab)
	a = m.M
	if b == 0 {
		goto p
	}
	if b != 0 {
		goto q
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
	a = m.M
g:
	if l != -1 {
		s = l
		goto d
	}
p:
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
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
	al = Fn3460(m, l0, h, i, s)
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
		ae = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ae, 16928100)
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
	ai = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ai, 16800745)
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
func Fn3579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Z, aa, ab, i, ac, u, v, w, x, ad, n, o, y, ae, j int32
	var z, A, af, B, k, C, D, p, ag, E, ah, F, q, G, H, I int32
	var ai, J, K, L, N, O, P, Q, g, R, S, aj, T, r, U, ak int32
	var V, W, h, s, d, e, t, X, Y, al, b, am, an, ao, f, ap int32
	var aq, l int32
	c = Fn509(m, l1)
	a = m.M
	if c == 0 {
		goto i
	}
	if c != 0 {
		goto j
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
	a = m.M
f:
	if k != -1 {
		q = k
		goto l
	}
i:
	p = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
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
	if H != 19646544 {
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
		ab = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ab, 16928100)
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
	af = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, af, 16800745)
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
	e = Fn3540(m, l0, d, s, 48)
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
	Fn4503(m, 16937790, 2441)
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
	g = Fn3297(m, J, Q)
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
func Fn3610(m *base.Module, l0 int32) {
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
		Fn3649(m, l0)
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
				Fn2323(m, e)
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
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = 19731580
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
	B = Fn9540(m, A)
	a = m.M
	if -1 < B {
		goto j
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, T, 16876201)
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
		Fn4503(m, 16937735, 40)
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
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if g == L {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = P + -1
	Fn2386(m, g)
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
	s = Fn4493(m)
	a = m.M
	if s != 0 {
		e = s
		goto p
	}
	goto e
d:
	r = Fn4590(m, 19637168, l4)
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
	Fn2323(m, c)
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
	q = Fn910(m, ad, 19638356, 16777610, b)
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
	C = Fn3308(m, A, B, 1, i, i)
	a = m.M
	if C == i {
		D = i
		goto s
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = Fn3312(m, V, C, U)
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
func Fn4027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, n, o, D, E, p, c, q, r, s, d, t, e, f, F int32
	var g, j, G, u, H, v, I, k, w, h, x, J, y, i, z, K int32
	var A, B, l int32
	_ = E
	C = m.G0
	b = C - 48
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
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = F & g
	j = 4
	G = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = G & g
	u = 8
	H = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = H & g
	v = 12
	I = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = I & g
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
	J = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = J & -2
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto h
	}
	i = c
a:
	z = l0 & -2
	K = *(*int32)(unsafe.Add(a, uint32(z+200)))
	A = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, i, l2|-2147483648, 0)
	a = m.M
	B = i + -4
	if B == b {
		l = A
		goto b
	}
	Fn2582(m, B)
	a = m.M
	l = A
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
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = Fn1228(m, D)
	a = m.M
	l = 0
	goto b
}
func Fn4050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, b, l, n, o, y, p, z, A, g, i, q, B, c, r, s int32
	var j, C, D, E, h, F, G, H, k, t, I, J, K, d, e, u int32
	var v, w, L, N, O, P, f int32
	_ = N
	x = m.G0
	b = x - 48
	m.G0 = b
	l = 19701076
	n = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19611248 {
		goto f
	}
	if o != 19614240 {
		goto g
	}
f:
	y = Fn1954(m, l1, l, n)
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
	B = *(*int32)(unsafe.Add(a, _consts[78]))
	c = Fn3310(m, 16920578)
	a = m.M
	if c == q {
		goto c
	}
	Fn4458(m, l0, B, c)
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
	Fn2323(m, c)
	a = m.M
c:
	f = q
a:
	m.G0 = b + 48
	return f
g:
	p = Fn506(m, l1, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	if p != 0 {
		g = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = Fn4474(m, z)
	a = m.M
	if A == 0 {
		g = -1
		goto b
	}
	Fn4479(m)
	a = m.M
	g = 0
	goto b
h:
	if l3 != 0 {
		goto i
	}
	j = 19619644
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = *(*int32)(unsafe.Add(a, uint32(C+3872)))
	if base.B2i32(i == D) == 0 {
		goto k
	}
	E = m.G0
	h = E - 16
	m.G0 = h
	F = Fn1789(m, l6, h+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == 0 {
		k = F
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, H, 16788227)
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
	J = Fn4802(m, l4, l2, j, l5, k)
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
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	if w == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[80]))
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
	K = Fn899(m, i, b+16, 5, 0)
	a = m.M
	d = K
	goto e
}
func Fn4054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	h = Fn3310(m, 16920709)
	a = m.M
	if h == w {
		goto b
	}
	Fn4458(m, l0, ae, h)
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
	Fn2323(m, h)
	a = m.M
b:
	f = w
a:
	m.G0 = b + 16
	return f
n:
	z = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if A == 19611248 {
		goto o
	}
	if A != 19614240 {
		goto p
	}
o:
	af = Fn1954(m, g, l2, z)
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
	if t == 19614240 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aj&536870912 != 0 {
		goto e
	}
	ak = Fn2866(m, t, 19614240)
	a = m.M
	if ak != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2568)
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
	if U == 19611248 {
		goto q
	}
	if U != 19614240 {
		goto r
	}
q:
	ar = Fn1954(m, o, l2, T)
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
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	au = m.G0
	q = au - 16
	m.G0 = q
	if l2 == X {
		goto g
	}
	Z = Fn3381(m, l2)
	a = m.M
	if Z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	av = Fn4459(m, l0, Y, 16928797, q)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[81]))
	if Y != aw {
		goto g
	}
	r = Fn4477(m)
	a = m.M
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[81]))
	az = Fn4470(m, r, ay)
	a = m.M
	if az == ax {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if aA != 0 {
		goto l
	}
	aB = Fn2355(m, r, 19717060, l2)
	a = m.M
l:
	Fn4456(m, r)
	a = m.M
g:
	m.G0 = q + 16
	f = X
	goto a
p:
	B = Fn506(m, g, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	if B != 0 {
		j = 1
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	ah = Fn4474(m, ag)
	a = m.M
	if ah == 0 {
		j = -1
		goto c
	}
	Fn4479(m)
	a = m.M
	j = 0
	goto c
d:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aC != 19608144 {
		goto h
	}
	aD = Fn1684(m, l0, c, l2, v)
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
	ac = *(*int32)(unsafe.Add(a, _consts[79]))
	if ac == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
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
	if al != 19646544 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if E != -1 {
		O = E
		goto m
	}
t:
	F = Fn2347(m, l2)
	a = m.M
	if F != -1 {
		O = F
		goto m
	}
	e = Fn4477(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if am == G {
		goto u
	}
	Fn4456(m, e)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto k
m:
	aq = Fn1934(m, k, l2, O, d+12)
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
	if H != 19614240 {
		goto w
	}
	J = 17017318
	K = G
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ap = Fn4454(m, K, J, d)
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
	Fn2323(m, e)
	a = m.M
	goto i
w:
	an = Fn2866(m, H, 19614240)
	a = m.M
	if an != 0 {
		goto y
	}
	I = 17017359
z:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I
	K = ao
	goto x
y:
	I = 17017318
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
	V = Fn506(m, o, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	if V != 0 {
		p = 1
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[77]))
	at = Fn4474(m, as)
	a = m.M
	if at == 0 {
		p = -1
		goto f
	}
	Fn4479(m)
	a = m.M
	p = 0
	goto f
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, c, b, s, t, h, i, j, k, f, l, n, o, p, g int32
	var q, u, v, d int32
	_, _ = u, v
	e = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	b = Fn4105(m, l0)
	a = m.M
	if b == e {
		d = e
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b+4)))
		if s != 19637168 {
			t = Fn2340(m, b, 19705204, c+28)
			a = m.M
			if -1 < t {
				j = *(*int32)(unsafe.Add(a, uint32(c)+28))
				if j != 0 {
					k = Fn2345(m, j)
					a = m.M
					f = *(*int32)(unsafe.Add(a, uint32(c)+28))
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
					if k <= 0 {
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
						if k != 0 {
							d = 0
						} else {
							g = 0
							q = *(*int32)(unsafe.Add(a, _consts[82]))
							if l1 == g {
								*(*int32)(unsafe.Add(a, uint32(c))) = l0
								v = Fn4454(m, q, 16880572, c)
								a = m.M
								d = g
							} else {
								*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
								*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
								u = Fn4454(m, q, 16822567, c+16)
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
						Fn2323(m, b)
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
func Fn4288(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, F, b, i, j, e, f, G, H, k, l, g, n, o, I int32
	var J, p, q, d, r, K, c, s, t, u, v, w, h, x, L, y int32
	var N, z, A, B int32
	var C int64
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D != 19655200 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, F, 16926739)
		a = m.M
		return E
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
c:
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	if f == j {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = H + -1
	Fn2386(m, f)
	a = m.M
	c = f
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = C
	*(*int64)(unsafe.Add(a, uint32(c+8))) = C
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
f:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	x = c + -4
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | L&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	y = t + 3824
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	z = c
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return z
d:
	k = 19655200
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[84]))
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	if g&4 == l {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[86]))
	I = *(*int32)(unsafe.Add(a, uint32(o+16)))
	J = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = I + J
	q = n + p<<2 + (p+3)&-4 + 4
h:
	d = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = r + 1
i:
	Fn2386(m, d)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if K&4 == 0 {
		goto b
	}
	Fn2054(m, d, k)
	a = m.M
b:
	if d == 0 {
		z = j
		goto g
	}
	c = d
	goto e
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn4626(m, 16794836, l2, 1, 2)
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
		e = 19619644
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if s != 19655544 {
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		v = Fn4454(m, u, 16959637, b)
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
	w = Fn4681(m, c, f, b+12)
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
	Fn2323(m, c)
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
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	h = Fn3310(m, Y)
	a = m.M
	if h != 0 {
		goto m
	}
	s = 0
	Fn4471(m, 17020586, s)
	a = m.M
	d = s
n:
	if d == 0 {
		goto o
	}
	v = Fn2576(m, 1, 24)
	a = m.M
	if v != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = Fn1228(m, aa)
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
	Fn2323(m, l)
	a = m.M
b:
	n = 0
	am = m.G0
	J = 16
	o = am - J
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	Fn4472(m, 16838379, n, n)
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
	Z = Fn1948(m, l1, h, 17020586)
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
	Fn2323(m, h)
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
	Fn5245(m, 16794901, 17018182)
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
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4466(m, b, ah, 16853582)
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
	Fn2578(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
v:
	f = 0
	ad = Fn4382(m, b, d, 1, j)
	a = m.M
	if ad == f {
		g = f
		goto a
	}
	e = Fn4461(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 19605664 {
		goto j
	}
	af = Fn4372(m, b, d, j)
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
	Fn2323(m, e)
	a = m.M
	k = 0
	goto c
u:
	ac = Fn4382(m, b, d, 0, j)
	a = m.M
	k = ac
	goto c
j:
	ag = Fn4385(m, b, d, j)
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
	Fn2323(m, e)
	a = m.M
	k = 0
	goto c
x:
	Fn4460(m, b)
	a = m.M
	goto j
y:
	Fn4451(m, b, e)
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
	ap = Fn4470(m, N, I)
	a = m.M
	if ap == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967287
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	if I != 0 {
		goto z
	}
	goto b
r:
	p = l0 + 12
	O = i
B:
	Fn4422(m, p)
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
func Fn4581(m *base.Module, l0 int32) {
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
	ag = *(*int32)(unsafe.Add(a, _consts[90]))
	E = 16936688
	if A&4 != 0 {
		goto h
	}
	F = 16867599
i:
	G = 16
	H = d + G
	ah = m.G0
	n = ah - G
	m.G0 = n
	i = Fn3373(m, E)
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
		Fn4472(m, 16852281, r, r)
		a = m.M
		m.G0 = s + V
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3736))))
	if an&4 == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+3816)))
	b = Fn2334(m, ao)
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
	Fn4472(m, 16907269, t, t)
	a = m.M
	m.G0 = u + W
a:
	m.G0 = d + 32
	return
h:
	F = 16852108
	goto i
j:
	g = Fn3310(m, E)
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
	Fn2323(m, i)
	a = m.M
	l = e
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	o = -1
	j = Fn3324(m, F, H)
	a = m.M
	if j == 0 {
		c = o
		goto b
	}
	ai = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p == ai {
		goto m
	}
	I = p + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto n
	}
m:
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, aj, 16841522)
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
	Fn2323(m, g)
	a = m.M
	e = c
	goto c
n:
	K = 5576
	Fn5068(m, J+K)
	a = m.M
	L = 0
	k = Fn3704(m, p, ag, j, i, D, g, D, L, L)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	al = Fn5071(m, ak+K)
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
	Fn2323(m, j)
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
	Fn2323(m, k)
	a = m.M
	c = q
	goto b
k:
	aq = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	if ar == aq {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	au = Fn3356(m, b, as, at)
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
	Fn4472(m, 16907269, v, v)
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
	Fn2323(m, b)
	a = m.M
	goto a
p:
	x = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = f + x
	aC = m.G0
	y = aC - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	aD = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn5580(m, 19721924, aD, 17033852, d)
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
	Fn2323(m, b)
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
	Fn2323(m, f)
	a = m.M
	goto a
o:
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	if X != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
		aw = Fn3357(m, b, X, av)
		a = m.M
		f = aw
		goto f
	}
	ax = Fn5310(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	az = Fn3358(m, ay)
	a = m.M
	aA = Fn3354(m, b, az, 0)
	a = m.M
	f = aA
	goto f
}
func Fn4660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		U = Fn5057(m, c, -1, 1)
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
	Fn5157(m, c, 1905, c)
	a = m.M
a:
	if w == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, _consts[95]))
	E = ab + 12
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ac | 4
	return o
g:
	d = 19667108
	goto h
i:
	x = k
	goto j
l:
	B = 0
	goto m
b:
	Fn5245(m, 16871547, 16930547)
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
	ae = Fn9359(m, b, 0)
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
	Fn9345(m, u, 1, q^128)
	a = m.M
	v = S
f:
	T = v
D:
	if T == 0 {
		return o
	}
	ap = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = Fn9480(m, ap)
	a = m.M
	Fn5228(m, aq, 1, 16932189, 16929899, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	an = *(*int32)(unsafe.Add(a, _consts[54]))
	ao = Fn9480(m, an)
	a = m.M
	Fn5228(m, ao, 1, 16932189, 16929867, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	F = p
	goto v
y:
	aj = *(*int32)(unsafe.Add(a, _consts[96]))
	if aj == 19951440 {
		goto E
	}
	ak = Fn9334(m, 19951440)
	a = m.M
E:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, _consts[97]))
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
	*(*int32)(unsafe.Add(a, _consts[98])) = h + am
G:
	O = L << 1 & (j << 29) >> 31 & 2147483647
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	Q = 19951440
	if r == 19951512 {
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
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = Fn3357(m, l1, 16873669, F)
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
	X = Fn3380(m, bd, 0)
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
	Fn2323(m, o)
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
	Fn2323(m, p)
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
	Fn2323(m, q)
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
	Fn2323(m, r)
	a = m.M
i:
	S = F
r:
	m.G0 = b + 48
	return S
B:
	bW = *(*int32)(unsafe.Add(a, _consts[54]))
	bX = Fn9480(m, bW)
	a = m.M
	Fn5228(m, bX, 1, 16795274, 16779219, -1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 17255992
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if G != 0 {
		goto D
	}
	al = 1
E:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(al)
	if G == 0 {
		goto F
	}
	Fn5082(m, 19667092)
	a = m.M
F:
	H = 0
	am = Fn4761(m, bg, bf, H)
	a = m.M
	if am == H {
		s = H
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am+12)))
	s = bi
G:
	bj = 1924
	t = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	bk = base.B2i32(t == 1)
	if t == 1 {
		goto H
	}
	an = t
I:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(an)
	if t == 1 {
		goto J
	}
	Fn5083(m, 19667092)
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if I != 0 {
		goto M
	}
	at = 1
N:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(at)
	if I == 0 {
		goto O
	}
	Fn5082(m, 19667092)
	a = m.M
O:
	bB = *(*int32)(unsafe.Add(a, _consts[100]))
	if bB == 0 {
		goto k
	}
	au = 0
	av = Fn4761(m, by, bz, au)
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
	Fn2323(m, u)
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
	Fn2323(m, v)
	a = m.M
m:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bD+16))) = 0
	Fn2578(m, f)
	a = m.M
k:
	bE = 1924
	w = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	bF = base.B2i32(w == 1)
	if w == 1 {
		goto Q
	}
	aD = w
R:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(aD)
	if w == 1 {
		goto t
	}
	Fn5083(m, 19667092)
	a = m.M
t:
	if l3 != 0 {
		aZ = l3
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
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
	bG = Fn9540(m, J)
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
	bI = Fn9530(m, aI, J, aH)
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
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if l1 != 0 {
		goto X
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn3310(m, 16789175)
	a = m.M
	if h == bK {
		goto a
	}
	Fn4458(m, N, bL, h)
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
	Fn2323(m, B)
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
	Fn2323(m, C)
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
	Fn2323(m, D)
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
	Fn2323(m, E)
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
	bm = Fn3381(m, bl)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3864)))
	if aq < ao {
		goto x
	}
	if aq != 0 {
		goto Y
	}
	bn = Fn5357(m, ap, 256)
	a = m.M
	if bn == 0 {
		goto x
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[78]))
	bq = Fn4454(m, bp, 16807907, d+16)
	a = m.M
	g = bo
	goto j
x:
	ar = Fn4829(m, l0, s, b+16)
	a = m.M
	if ar == 0 {
		g = ao
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bs = Fn5310(m, br)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(bs+152)))
	if bt == 0 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	Fn5621(m, 17038389, d)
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
	bV = Fn4773(m, l0, aZ, b+16, l2)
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
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4466(m, l0, bP, 16820272)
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
	Fn2323(m, aS)
	a = m.M
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(z))) = l1
	i = Fn3330(m, 16920511, z)
	a = m.M
	if i == 0 {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[102]))
	j = Fn4499(m, N, aN, i, l1, aM, aM)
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
	Fn2323(m, i)
	a = m.M
y:
	if j == 0 {
		goto a
	}
	Fn4458(m, N, aN, j)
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
	bQ = Fn510(m, P, O, e+12)
	a = m.M
	if bQ < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aU == 19619052 {
		l = Q
		goto c
	}
	bR = Fn2866(m, aU, 19619052)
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
	Fn2323(m, k)
	a = m.M
e:
	R = Fn2262(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	if R == 0 {
		goto d
	}
	bS = Fn512(m, P, O, R)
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
	Fn2323(m, A)
	a = m.M
d:
	l = 0
	goto c
}
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, d, g, f, e, u, v, h, w, x, b, y, z, A, B int32
	var C, D, E, F, i, G, H, I, j, k, l, n, o, J, K, p int32
	var L, N int32
	var q, O, P, r, s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	Fn4878(m, l1)
	a = m.M
	d = 17256052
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
	Fn2578(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto a
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = Fn4871(m, e, f, 0)
	a = m.M
	if -1 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16779548
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if y == w {
		goto j
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
k:
	C = *(*int32)(unsafe.Add(a, _consts[104]))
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
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(A)
	Fn5269(m, b+64, 19665168)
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
	Fn5188(m, b+24, l1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if D == 0 {
		Fn5217(m, c, b+24, 0)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	Fn5217(m, c, b+24, b+8)
	a = m.M
	goto b
m:
	if h == 0 {
		p = 0
		goto d
	}
	j = Fn2583(m, h)
	a = m.M
	if j != 0 {
		p = j
		goto d
	}
	k = 0
	l = 16929571
	n = 16878784
	o = 1
	goto n
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, e, f, u, g, v, J, w, x, K, L, N, O, P, Q, R int32
	var S, T, U, V, b, W, y, h, X, n, o, z, A, i, j, Y int32
	var Z, p, aa, k, B, C, D, l, ab, q, r, E, c, s, t, F int32
	var ac, G, H, ad, d int32
	I = m.G0
	e = I - 16
	m.G0 = e
	f = -1
	u = e + 12
	g = 17256016
	v = 16783275
f:
	J = Fn9534(m, l1, v)
	a = m.M
	if J == 0 {
		goto g
	}
	w = g + 36
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto f
	}
	K = Fn9534(m, l1, 16837874)
	a = m.M
	if K != 0 {
		goto h
	}
	b = 17258656
a:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l0 + W
	h = b
e:
	if h == 0 {
		d = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if X == 12 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16784962
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	d = f
b:
	m.G0 = e + 16
	return d
j:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = y
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16898316
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	h = y
	goto e
h:
	N = Fn9534(m, l1, 16905193)
	a = m.M
	if N != 0 {
		goto k
	}
	b = 17258692
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l0 + L + 40
	h = g
	goto e
k:
	O = Fn9534(m, l1, 16853105)
	a = m.M
	if O == 0 {
		b = 17258728
		goto a
	}
	P = Fn9534(m, l1, 16905176)
	a = m.M
	if P == 0 {
		b = 17258764
		goto a
	}
	Q = Fn9534(m, l1, 16910525)
	a = m.M
	if Q == 0 {
		b = 17258800
		goto a
	}
	R = Fn9534(m, l1, 16792407)
	a = m.M
	if R == 0 {
		b = 17258836
		goto a
	}
	S = Fn9534(m, l1, 16910460)
	a = m.M
	if S == 0 {
		b = 17258872
		goto a
	}
	T = Fn9534(m, l1, 16927066)
	a = m.M
	if T == 0 {
		b = 17258908
		goto a
	}
	U = Fn9534(m, l1, 16783197)
	a = m.M
	if U == 0 {
		b = 17258944
		goto a
	}
	V = Fn9534(m, l1, 16789747)
	a = m.M
	if V != 0 {
		goto j
	}
	b = 17258980
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	z = Fn9578(m, o<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	if z == 0 {
		goto l
	}
	if o < 1 {
		goto c
	}
	A = 0
	i = A
	j = A
m:
	Y = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	p = 0
	aa = m.G0
	k = aa - 16
	m.G0 = k
	B = 1
	C = Fn3396(m, Z, k+12, p, p, B, B)
	a = m.M
	if C != -2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16838304
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	c = p
d:
	m.G0 = k + 16
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(s+i))) = c
	if c != 0 {
		goto o
	}
	if j == 0 {
		goto p
	}
	t = s
	F = j
q:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn9581(m, ac)
	a = m.M
	G = F + -1
	if G != 0 {
		t = t + 4
		F = G
		goto q
	}
p:
	Fn9581(m, s)
	a = m.M
	d = f
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16785382
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	d = f
	goto b
c:
	d = 0
	goto b
n:
	if !(-1 < C) {
		D = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = D
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16980295
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		c = D
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = Fn9540(m, l)
	a = m.M
	q = ab + 1
	r = Fn9577(m, q)
	a = m.M
	if r == 0 {
		Fn2578(m, l)
		a = m.M
		E = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = E
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16980295
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		c = E
		goto d
	}
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, r, l, q)
r:
	Fn2578(m, l)
	a = m.M
	c = r
	goto d
o:
	H = j + 1
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if H < ad {
		i = i + 4
		j = H
		goto m
	}
	goto c
	goto c
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		return 19619644
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	aK = Fn1789(m, aI, f+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL == 0 {
		F = aK
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aM, 16788227)
	a = m.M
	F = -1
g:
	m.G0 = f + 16
	G = 19659080
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aO = m.G0
	g = aO - 16
	m.G0 = g
	aP = Fn1789(m, aN, g+12)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aQ == 0 {
		H = aP
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aR, 16788227)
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
	bb = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, bb, 16990632)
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
	return 19619644
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aA != 0 {
		b = aA
		goto b
	}
	aB = Fn4552(m, c)
	a = m.M
	if aB != 0 {
		b = aB
		goto b
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto b
v:
	if l < 0 {
		r = 19619644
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
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, bd, b, be, 19619644)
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
	Fn2323(m, b)
	a = m.M
f:
	if bg != 0 {
		goto x
	}
	aG = 19619644
y:
	r = aG
	goto a
x:
	aG = 0
	goto y
}
func Fn5106(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = Fn9501(m, n, o, b-n, j)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = Fn9501(m, l0, o, l1, C)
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
	r = Fn816(m, d, q)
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
	Fn2323(m, h)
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
func Fn5118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4625(m, l1, l2, d, l3, 19660756, 2, 3, d, d, c)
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
	f = Fn5102(m, B, j, v)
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
	E = Fn1789(m, C, g+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == 0 {
		h = E
		goto k
	}
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, G, 16788227)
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
	H = *(*int32)(unsafe.Add(a, _consts[7]))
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
	u = Fn2345(m, J)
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
	k = Fn920(m, 19724252, c+24, -2147483646, 0)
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
	Fn2323(m, f)
	a = m.M
	b = k
	goto a
}
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn4625(m, l1, l2, f, l3, 19660972, v, v, f, f, b+52)
	a = m.M
	if w == f {
		e = f
		goto a
	}
	n = w
g:
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = Fn524(m, U, b+8, x)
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
	A = Fn2345(m, W)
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if k == D {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = Z + -1
	Fn2386(m, k)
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
	ad = Fn4469(m)
	a = m.M
	if ad == 0 {
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	ag = Fn9501(m, 17033078, 41, 1, af)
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
	Fn2323(m, r)
	a = m.M
	e = c
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao == 0 {
		goto m
	}
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 96
	return e
n:
	p = D
	goto k
i:
	E = Fn4588(m, 19608672)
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
	ah = Fn5583(m, 16821989, 17031088, g)
	a = m.M
	if !(O <= ah) {
		c = O
		goto b
	}
c:
	P = Fn5100(m, L)
	a = m.M
	if P != 0 {
		c = P
		goto b
	}
	al = Fn4469(m)
	a = m.M
	if al != 0 {
		c = 0
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, an, 16796485)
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
	ak = Fn5583(m, 16931719, l, l)
	a = m.M
	if ak < l {
		c = l
		goto b
	}
	goto c
	goto c
}
func Fn5371(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, h, e, I, k, J, K, c, L, l, N, O, P, Q, n, R int32
	var o, p, S, q, r, T, U, s, V, W, b, X, i, Y, Z, aa int32
	var j, ab, ac, t, f, ad, ae, af, ag, d, ah, u, ai, g, aj, ak int32
	var al, am, v, an, w, x, ao, y, z, ap, aq, A, ar, as, at, au int32
	var B, av, C, D, aw, E, F, ax, ay, G, az, aA int32
	_, _, _, _ = Q, ab, am, au
	H = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if I == h {
		k = e + 724
		J = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
		return e
	}
c:
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[105]))
	if c == K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if L != h {
		goto a
	}
	l = c + 724
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if c == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if O != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if P != 0 {
		goto f
	}
	Fn4007(m, c)
	a = m.M
f:
	Fn4653(m, c)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	n = 8
	R = *(*int32)(unsafe.Add(a, uint32(c+n)))
	*(*int32)(unsafe.Add(a, _consts[8])) = R
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	o = c + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p&n != 0 {
		s = p
		goto g
	}
	S = 0
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	if q == S {
		goto h
	}
	r = q + 16
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T & -9
h:
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = U | 8
g:
	*(*int32)(unsafe.Add(a, uint32(o))) = s | 16
	V = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if V == 0 {
		goto i
	}
	Fn4342(m, c)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, _consts[109]))
	return W
a:
	b = Fn5298(m, h, 4)
	a = m.M
	if b != 0 {
		goto j
	}
	return 0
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
j:
	X = m.G0
	i = X - 16
	m.G0 = i
	Y = *(*int32)(unsafe.Add(a, _consts[106]))
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 1
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if Z != 0 {
		goto k
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(aa)
k:
	j = 19666336
	ab = Fn9331(m, j)
	a = m.M
	ac = Fn9332(m, j, 19551284)
	a = m.M
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = j
b:
	t = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	m.G0 = i + 16
	f = b + 16
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = t
	ae = *(*int32)(unsafe.Add(a, _consts[105]))
	if ae != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af | 8
l:
	*(*int64)(unsafe.Add(a, uint32(b+724))) = 4294967297
	if e == 0 {
		goto m
	}
	ag = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == ag {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if ah != 0 {
	}
	u = d + 16
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ai & -17
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = g
	*(*int32)(unsafe.Add(a, _consts[8])) = g
	*(*int32)(unsafe.Add(a, _consts[7])) = g
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4651(m, aj, d, g)
	a = m.M
n:
	if b == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	if ak != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if al != 0 {
		goto q
	}
	Fn4007(m, b)
	a = m.M
q:
	Fn4653(m, b)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	v = 8
	an = *(*int32)(unsafe.Add(a, uint32(b+v)))
	*(*int32)(unsafe.Add(a, _consts[8])) = an
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	w = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x&v != 0 {
		A = x
		goto r
	}
	ao = 0
	y = *(*int32)(unsafe.Add(a, _consts[105]))
	if y == ao {
		goto s
	}
	z = y + 16
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap & -9
s:
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	aq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = aq | 8
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = A | 16
	ar = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if ar == 0 {
		goto t
	}
	Fn4342(m, b)
	a = m.M
t:
	return d
m:
	if b == 0 {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	if as != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if at != 0 {
		goto w
	}
	Fn4007(m, b)
	a = m.M
w:
	Fn4653(m, b)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	B = 8
	av = *(*int32)(unsafe.Add(a, uint32(b+B)))
	*(*int32)(unsafe.Add(a, _consts[8])) = av
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	C = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D&B != 0 {
		G = D
		goto x
	}
	aw = 0
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	if E == aw {
		goto y
	}
	F = E + 16
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ax & -9
y:
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	G = ay | 8
x:
	*(*int32)(unsafe.Add(a, uint32(C))) = G | 16
	az = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if az == 0 {
		goto z
	}
	Fn4342(m, b)
	a = m.M
z:
	aA = *(*int32)(unsafe.Add(a, _consts[109]))
	return aA
p:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn4467(m, Z, 16788629)
	a = m.M
	s = Y
e:
	m.G0 = e + 16
	return s
d:
	c = Fn2579(m, 12)
	a = m.M
	if c == 0 {
		goto j
	}
	b = Fn2579(m, 8208)
	a = m.M
	if b != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
f:
	Fn2582(m, c)
	a = m.M
j:
	aa = Fn4493(m)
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
	G = 19697344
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
	g = Fn3310(m, 16943086)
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
	ai = Fn5583(m, 16901738, 16963141, h)
	a = m.M
	if ai < O {
		o = O
		goto s
	}
	aj = Fn85(m, l0, l2, j, l5, d, N)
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
	Fn2323(m, k)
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
	Fn2323(m, f)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		goto u
	}
	q = T
v:
	U = *(*int32)(unsafe.Add(a, uint32(q+8)))
	Fn2582(m, q)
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
	Fn2323(m, r)
	a = m.M
h:
	Fn2582(m, d)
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
	x = Fn1692(m, v)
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
	Fn2582(m, l)
	a = m.M
	if z != 0 {
		l = z
		goto w
	}
	goto f
m:
	A = Fn9540(m, l0)
	a = m.M
	if -1 < A {
		goto x
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ac, 16876201)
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
	Fn2323(m, i)
	a = m.M
c:
	G = l1
	goto n
x:
	B = 0
	ad = Fn3308(m, l0, A, 1, B, B)
	a = m.M
	n = ad
	goto y
q:
	af = Fn1954(m, l3, g, I)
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
	Fn2323(m, g)
	a = m.M
i:
	L = af
	goto r
t:
	ak = Fn5381(m, o, j, l3, l4, l5, d, f, 0)
	a = m.M
	p = ak
	goto g
}
func Fn5425(m *base.Module, l0 int64, l1 int32) int64 {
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
func Fn5453(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	n = Fn9195(m, H, 1, c+8)
	a = m.M
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	p = -1
g:
	m.G0 = c + 16
	if p == 0 {
		goto h
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	J = Fn4495(m, I, q, q)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17018385
	*(*int64)(unsafe.Add(a, uint32(l1+4))) = 1
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	r = Fn9194(m, L, d+8)
	a = m.M
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = r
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
	P = *(*int32)(unsafe.Add(a, _consts[111]))
	Q = Fn4495(m, P, u, u)
	a = m.M
	goto a
e:
	O = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, O, 16800950)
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
func Fn5613(m *base.Module) int32 {
	a := m.M
	var Z, g, h, aa, ab, u, c, v, w, x, y, z, i, A, ac, B int32
	var ad, b, d, ae, j, af, ag, ah, C, D, ai, k, E, F, G, aj int32
	var l, ak, al, am, H, I, an, n, J, ao, o, ap, aq, ar, K, L int32
	var as, p, at, N, q, au, av, aw, O, P, ax, r, s, Q, R, e int32
	var S, T, t, U, V, W, X, Y, f int32
	Z = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	if h == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))) = ab + -1
	Fn2386(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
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
	d = Fn1784(m, 32)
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
	Fn2323(m, b)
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
	Fn2323(m, X)
	a = m.M
	f = Y
a:
	return f
i:
	u = Fn4588(m, 19611248)
	a = m.M
	if u != 0 {
		c = u
		goto j
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto k
l:
	ae = 19718820
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if af&32 != 0 {
		goto n
	}
	if j == 19614240 {
		goto o
	}
	ag = Fn2866(m, j, 19614240)
	a = m.M
	if ag == 0 {
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ah, 16789825)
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
	Fn2323(m, d)
	a = m.M
e:
	G = 19571624
	aj = 19712472
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if ak&32 != 0 {
		goto q
	}
	if l == 19614240 {
		goto r
	}
	al = Fn2866(m, l, 19614240)
	a = m.M
	if al == 0 {
		goto s
	}
r:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, am, 16789825)
	a = m.M
	n = -1
f:
	if n < 0 {
		e = G
		goto b
	}
	J = 19571624
	ao = 19709828
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ap&32 != 0 {
		goto t
	}
	if o == 19614240 {
		goto u
	}
	aq = Fn2866(m, o, 19614240)
	a = m.M
	if aq == 0 {
		goto v
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ar, 16789825)
	a = m.M
	p = -1
g:
	if p < 0 {
		e = J
		goto b
	}
	at = 19707360
	N = 19715700
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if au&32 != 0 {
		goto w
	}
	if q == 19614240 {
		goto x
	}
	av = Fn2866(m, q, 19614240)
	a = m.M
	if av == 0 {
		goto y
	}
x:
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aw, 16789825)
	a = m.M
	r = -1
h:
	if r < 0 {
		e = N
		goto b
	}
	s = Fn2315(m, b)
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
	C = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = C + 1
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
A:
	ai = Fn1946(m, b, ae, d)
	a = m.M
	k = ai
	goto d
p:
	Fn4503(m, 16937485, 2799)
	a = m.M
	k = -1
	goto d
q:
	H = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = H + 1
B:
	I = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = I + 1
C:
	an = Fn1946(m, b, aj, G)
	a = m.M
	n = an
	goto f
s:
	Fn4503(m, 16937485, 2799)
	a = m.M
	n = -1
	goto f
t:
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = L + 1
E:
	as = Fn1946(m, b, ao, J)
	a = m.M
	p = as
	goto g
v:
	Fn4503(m, 16937485, 2799)
	a = m.M
	p = -1
	goto g
w:
	O = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = P + 1
G:
	ax = Fn1946(m, b, at, N)
	a = m.M
	r = ax
	goto h
y:
	Fn4503(m, 16937485, 2799)
	a = m.M
	r = -1
	goto h
}
func Fn5615(m *base.Module, l0 int32) {
	a := m.M
	var y, j, k, l, z, A, B, C, n, o, p, d, D, f, g, Z int32
	var aa, E, c, F, G, H, ab, I, J, K, L, N, q, O, ac, P int32
	var ad, b, e, r, Q, s, t, u, h, ae, i, R, S, T, af, ag int32
	var U, ah, v, ai, aj, w, ak, al, am, V, W, an, x, X, Y, ao int32
	var ap, aq, ar int32
	y = l0 + -4
g:
	j = y + 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	if k != 58 {
		y = j
		goto g
	}
h:
	if k != 0 {
		goto i
	}
	l = 0
j:
	if l != 0 {
		goto k
	}
	d = 1
l:
	if -1 < d {
		goto m
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	b = 0
b:
	if b == 0 {
		goto a
	}
	e = l0
	r = 0
n:
	Q = e + -4
o:
	s = Q + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto p
	}
	if t != 58 {
		Q = s
		goto o
	}
p:
	if t != 0 {
		goto q
	}
	u = 0
r:
	if u != 0 {
		i = u
		goto s
	}
	h = 0
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e+h)))
	if ae != 0 {
		h = h + 4
		goto t
	}
	i = e + (h+0)>>2<<2
s:
	R = Fn3305(m, e, (i-e)>>2)
	a = m.M
	if R != 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	aq = *(*int32)(unsafe.Add(a, _consts[54]))
	ar = Fn9480(m, aq)
	a = m.M
	Fn5228(m, ar, 1, 16875242, 16875100, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = l
	A = 1
v:
	B = A + 1
	C = z + 0
w:
	n = C + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto x
	}
	if o != 58 {
		C = n
		goto w
	}
x:
	if o != 0 {
		goto y
	}
	p = 0
z:
	if p != 0 {
		z = p
		A = B
		goto v
	}
	d = B
	goto l
i:
	l = j
	goto j
y:
	p = n
	goto z
m:
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if g == D {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = aa + -1
	Fn2386(m, g)
	a = m.M
	c = g
B:
	if d != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
D:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	O = c + -4
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ac&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	P = J + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	b = c
	goto b
c:
	b = I
	goto b
A:
	E = Fn4588(m, 19608672)
	a = m.M
	if E == 0 {
		I = D
		goto c
	}
	c = E
	goto B
C:
	F = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = F
	if F != 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	ab = Fn4493(m)
	a = m.M
	I = ab
	goto c
E:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(ah+3840)))
	if v != 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, ai, 16899179)
	a = m.M
G:
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	ap = Fn9480(m, ao)
	a = m.M
	Fn5228(m, ap, 1, 16875242, 16875078, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	u = s
	goto r
u:
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(af+r))) = R
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 0 {
		goto E
	}
	U = 4
	e = i + U
	r = r + U
	goto n
F:
	aj = 19718580
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if ak&32 != 0 {
		goto H
	}
	if w == 19614240 {
		goto I
	}
	al = Fn2866(m, w, 19614240)
	a = m.M
	if al == 0 {
		goto J
	}
I:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, am, 16789825)
	a = m.M
	x = -1
e:
	if x != 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	return
H:
	V = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
L:
	an = Fn1946(m, v, aj, b)
	a = m.M
	x = an
	goto e
J:
	Fn4503(m, 16937485, 2799)
	a = m.M
	x = -1
	goto e
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = Fn4626(m, 16793192, l2, 1, 2147483647)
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
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 19619644 {
		goto l
	}
	E = 16896318
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16793192
	at = Fn4454(m, aq, 16823403, e)
	a = m.M
	m.G0 = e + 16
	c = j
a:
	m.G0 = d + 16
	return c
n:
	aQ = *(*int32)(unsafe.Add(a, _consts[54]))
	aR = Fn9480(m, aQ)
	a = m.M
	Fn5228(m, aR, 1, 16868145, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b = Fn3380(m, n, d+12)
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
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aB, 16842662)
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
	g = 19731580
d:
	if g == 0 {
		c = j
		goto a
	}
	aK = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if B == aK {
		goto n
	}
	ag = 19619644
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if C == 0 {
		l = ag
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C+3720)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[121])))
	if aM != 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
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
	aP = Fn5582(m, B, b, 16963679, d)
	a = m.M
	m.G0 = D + ah
	if aP < 0 {
		goto t
	}
	ai = 19619644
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
	Fn2323(m, g)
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
	Fn4503(m, 16937735, 40)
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
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	r = aD + f<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	if s == aC {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = aF + -1
	Fn2386(m, s)
	a = m.M
	y = s
	goto h
D:
	S = Fn4493(m)
	a = m.M
	if S != 0 {
		i = S
		goto g
	}
	goto f
i:
	R = Fn4590(m, 19637168, f)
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
func Fn5723(m *base.Module) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = Fn2765(m, F, 19949216, 19851104, l)
	a = m.M
	if l <= G {
		goto e
	}
	d = 0
a:
	m.G0 = n + 256
	return d
e:
	g = 19949216
	H = m.G0
	c = H - 32
	m.G0 = c
	I = Fn2836(m, g)
	a = m.M
	o = Fn1956(m, I, 19716948)
	a = m.M
	if o != 0 {
		goto f
	}
	J = Fn4469(m)
	a = m.M
	if J != 0 {
		b = 0
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(c))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Fn4454(m, N, 16834592, c)
	a = m.M
	b = L
b:
	m.G0 = c + 32
	if b == 0 {
		d = 0
		goto a
	}
	s = 16932085
	t = Fn9540(m, s)
	a = m.M
	if -1 < t {
		goto g
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, W, 16876201)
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
	f = Fn1792(m, o)
	a = m.M
	if f < h {
		b = h
		goto b
	}
	P = Fn2836(m, g)
	a = m.M
	p = Fn1956(m, P, 19716980)
	a = m.M
	if p != 0 {
		goto k
	}
	Q = Fn4469(m)
	a = m.M
	if Q != 0 {
		b = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn4454(m, T, 16834592, c+16)
	a = m.M
	b = S
	goto b
k:
	i = 0
	q = Fn1792(m, p)
	a = m.M
	if q < i {
		b = i
		goto b
	}
	e = Fn4590(m, g, f)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	m.G0 = C + 16
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = D + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19619644
	d = b
	goto a
d:
	Fn2323(m, b)
	a = m.M
	d = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	x = 16781681
	y = Fn9540(m, x)
	a = m.M
	if -1 < y {
		goto n
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, Z, 16876201)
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
	X = Fn3308(m, s, t, 1, u, u)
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
	aa = Fn3308(m, x, y, 1, z, z)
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
func Fn5792(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, i, j, c float64
	var h, b, l, n, o, p, q, r, d, s, t, u, v, w, x, y int32
	var z, A, B, k, g, C, D, E, F, e int32
	f = float64(-1)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = l0 + (base.B2i32(h == 45) | base.B2i32(h == 43))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))))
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[124]))))
	if D != 97 {
		e = l0
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[124]))))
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[124]))))
	if p != 110 {
		e = l0
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))))
	if r != 102 {
		e = l0
		c = f
		goto a
	}
	d = b + 3
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[124]))))
	if t != 105 {
		g = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[124]))))
	if v != 110 {
		g = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[124]))))
	if x != 105 {
		g = d
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[124]))))
	if z != 116 {
		g = d
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[124]))))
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
func Fn5814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, j, r, k, n, l, b, d, e, f, g, h, i, o int32
	var p int64
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	if j == q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = r
	b = j
c:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 625
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[127]))) = b
	d = Fn5803(m, b, b)
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[128]))) = d
	e = Fn5803(m, d, d)
	a = m.M
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[129]))) = e
	f = Fn5803(m, e, e)
	a = m.M
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[130]))) = f
	g = Fn5803(m, f, f)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[131]))) = g
	h = Fn5803(m, g, g)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132]))) = h
	i = Fn5803(m, h, h)
	a = m.M
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[133]))) = i
	o = Fn5803(m, i, i)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[134]))) = o
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		return
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	if 288 < uint32((k-c+-6224)>>3+4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = k + 32
	l = k
f:
	*(*int64)(unsafe.Add(a, uint32(l+4))) = 8589934593
	b = l
	goto c
e:
	n = Fn2579(m, 32)
	a = m.M
	if n == 0 {
		goto d
	}
	l = n
	goto f
}
func Fn5863(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn3380(m, l1, j+12)
	a = m.M
	if v != 0 {
		goto k
	}
	e = 0
a:
	m.G0 = j + 16
	return e
k:
	f = Fn2579(m, 160)
	a = m.M
	if f == 0 {
		goto l
	}
	af = 0
	if !(af < H) {
		Fn2582(m, f)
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
	x = Fn3380(m, g, j+8)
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
	Fn2582(m, f)
	a = m.M
	if d != 0 {
		goto x
	}
	e = 0
	goto a
l:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = Fn1228(m, a7)
	a = m.M
	e = a8
	goto a
p:
	Fn2582(m, f)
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
	bd = Fn9530(m, aq, as, ao*ak)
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
func Fn5987(m *base.Module, l0 int64) int32 {
	a := m.M
	var N, O, P, u, Q, d, o, e, v, c, w, x, y, z, p, A int32
	var b, q, f, R, B, g, S, T, C, r, h, U, D, V, W, X int32
	var s, i, Y, E, Z, F, j, G, H, I, J, K, aa, ab, ac, k int32
	var ad, t, l, ae, L int32
	var af, ag, ah, n int64
	_, _, _, _, _, _, _ = P, R, T, U, X, Y, ae
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[135]))
	P = Fn5057(m, O, -1, 0)
	a = m.M
	u = -14
	Q = 0
	d = *(*int32)(unsafe.Add(a, _consts[136]))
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
	t = *(*int32)(unsafe.Add(a, _consts[135]))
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
	Fn5083(m, t)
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
	*(*int32)(unsafe.Add(a, _consts[136])) = z
i:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ah = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, _consts[137])) = ah + -1
	A = c + 20
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	Fn2578(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[135]))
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
	Fn5083(m, q)
	a = m.M
l:
	g = b + 4
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = Fn5057(m, S, -1, 0)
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
	Fn5083(m, r)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V < 1 {
		goto p
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = Fn5057(m, W, -1, 0)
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
	Fn5083(m, s)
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
	aa = Fn4477(m)
	a = m.M
	ab = Fn4396(m, K)
	a = m.M
	if -1 < ab {
		goto x
	}
	Fn4479(m)
	a = m.M
x:
	Fn4456(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
w:
	Fn2578(m, j)
	a = m.M
	if H != 0 {
		j = H
		goto v
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5712(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn2578(m, b)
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
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4503(m, 16937622, 763)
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
	V = *(*int32)(unsafe.Add(a, _consts[7]))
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
	q = Fn509(m, l2)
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
	Fn2323(m, l2)
	a = m.M
f:
	if q != 0 {
		b = q
		goto i
	}
	return -1
c:
	Fn2323(m, b)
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
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4467(m, Y, 16906078)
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
		Q = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, Q, 16928100)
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
		S = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn4467(m, S, 16788142)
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
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, U, 16876634)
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
func Fn6036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4503(m, 16937622, 763)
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
	V = *(*int32)(unsafe.Add(a, _consts[7]))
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
	q = Fn509(m, l2)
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
	Fn2323(m, l2)
	a = m.M
f:
	if q != 0 {
		b = q
		goto i
	}
	return -1
c:
	Fn2323(m, b)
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
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4467(m, Y, 16906078)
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
		Q = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, Q, 16928100)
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
		S = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn4467(m, S, 16788142)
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
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, U, 16876634)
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
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4503(m, 16937622, 1635)
	a = m.M
	d = -1
b:
	m.G0 = f + 16
	if d != -1 {
		goto d
	}
	u = 0
	R = *(*int32)(unsafe.Add(a, _consts[7]))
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
	l = Fn509(m, l2)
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
	Fn2323(m, l2)
	a = m.M
e:
	if l != 0 {
		b = l
		goto h
	}
	return -1
c:
	Fn2323(m, b)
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
	U = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4467(m, U, 16906078)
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
		O = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, O, 16928100)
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
	Q = Fn1805(m, b, f+r, r, s, t, s)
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
func Fn6055(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn524(m, l1, b, g)
	a = m.M
	if w != 0 {
		d = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 1 {
		goto g
	}
	Fn519(m, b)
	a = m.M
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, z, 16928068)
	a = m.M
	d = y
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto h
	}
	Fn519(m, b)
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
		Fn519(m, b)
		a = m.M
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, C, 16883683)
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
	Fn519(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = Fn1228(m, E)
	a = m.M
	d = F
	goto a
c:
	Fn519(m, b)
	a = m.M
	d = 19619644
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
	I = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, I, 16809213)
	a = m.M
	e = -1
b:
	if e == -1 {
		Fn519(m, b)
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
		Fn2582(m, N)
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
	u = Fn2581(m, Q, t)
	a = m.M
	if u != 0 {
		goto m
	}
f:
	R = Fn4493(m)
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
func Fn6056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, c, d, N, O, P, n, e, Q, R, S, T, U, V int32
	var W, o, X, p, q, r, Y, s, g, t, Z, u, aa, f, v, w int32
	var h, x, y, ab, ac, ad, z, A, B, C, D, E, F, G, H, I int32
	var i, ae, J, af, K, L, j int32
	_ = aa
	b = Fn591(m, l1)
	a = m.M
	if b == 0 {
		return -1
	}
	k = Fn592(m, b)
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
	S = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, S, 16809213)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
g:
	i = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2323(m, c)
	a = m.M
h:
	G = Fn592(m, b)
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
		Fn2582(m, W)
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
	u = Fn2581(m, Z, t)
	a = m.M
	if u != 0 {
		goto x
	}
j:
	aa = Fn4493(m)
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
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn4626(m, 16786608, l2, u, u)
	a = m.M
	if Y == 0 {
		return 0
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn509(m, Z)
	a = m.M
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
	a = m.M
e:
	if j != -1 {
		k = j
		goto f
	}
m:
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938161
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 867
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	an = Fn4459(m, al, am, 16855515, e)
	a = m.M
	m.G0 = e + I
	return 0
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ac, 16928100)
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
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ag, 16800745)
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
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, at, 16809213)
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
	X = 19619644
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
		Fn2582(m, ax)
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
	R = Fn2581(m, aA, Q)
	a = m.M
	if R != 0 {
		goto E
	}
k:
	aB = Fn4493(m)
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
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, y, d, b, j, e, k, c, l, n, o, p, q, r int32
	var s, z, f, t, A, u, v, w, x, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < g {
		goto c
	}
	w = 16906358
	x = 19583584
d:
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn4467(m, B, w)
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
	o = Fn2344(m, b, c, 0)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
	a = m.M
b:
	if o < 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == z {
		goto i
	}
	w = 16857018
	x = 19583328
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
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, y, d, b, j, e, k, c, l, n, o, p, q, r int32
	var s, z, f, t, A, u, v, w, x, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < g {
		goto c
	}
	w = 16906358
	x = 19583584
d:
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn4467(m, B, w)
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
	o = Fn2344(m, c, b, 0)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
	a = m.M
b:
	if o < 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == z {
		goto i
	}
	w = 16857018
	x = 19583328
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
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, E, 16895087)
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
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn4626(m, 16877253, l2, 2, 3)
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
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 19619644 {
		goto l
	}
	D = 16896318
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(h))) = 16877253
	ay = Fn4454(m, av, 16823403, h)
	a = m.M
	m.G0 = h + 16
	f = 0
	goto a
k:
	az = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn509(m, az)
	a = m.M
	if c == 0 {
		goto n
	}
	if c != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
	a = m.M
h:
	if q != -1 {
		S = q
		goto i
	}
n:
	P = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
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
	U = Fn2345(m, aJ)
	a = m.M
	if U < T {
		f = T
		goto a
	}
	V = U
s:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	k = 0
	d = Fn6182(m, n, S, V, j+12)
	a = m.M
	if d == k {
		f = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1029 < uint32(e+5) {
		goto t
	}
	b = e<<4 + 19674560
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
	Fn2323(m, d)
	a = m.M
	f = k
	goto a
o:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&1 == 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aC, 16928100)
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
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aG, 16800745)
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
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	if v == aP {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139]))) = aR + -1
	Fn2386(m, v)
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
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	if s == aK {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = aM + -1
	Fn2386(m, s)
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
	i = Fn2589(m, 20)
	a = m.M
	if i != 0 {
		goto E
	}
	aO = Fn4493(m)
	a = m.M
	b = 0
	goto b
C:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		aN = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = W + 1
F:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	t = l
	goto D
E:
	Z = e >> 31
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	aa = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = aa + 1
G:
	Fn2386(m, i)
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
	ae = Fn4590(m, 19637168, 2)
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
	Fn2323(m, d)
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
	Fn2323(m, b)
	a = m.M
	w = B
	goto c
}
func Fn6186(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6197(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6254(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, H, I, o, c, J, K, g, p, L, q, r, h, e, s, k int32
	var t, u, N, O, v, w, b, x, P, y, z, A, l, j, Q, B int32
	var C, D, E, F, R, G, S, n int32
	var f, i int64
	_, _ = I, K
	d = Fn2579(m, 16)
	a = m.M
	if d == 0 {
		H = *(*int32)(unsafe.Add(a, _consts[7]))
		I = Fn1228(m, H)
		a = m.M
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 7
	o = 8
	*(*int32)(unsafe.Add(a, uint32(d+o))) = o
	c = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	if c == 0 {
		Fn2582(m, d)
		a = m.M
		J = *(*int32)(unsafe.Add(a, _consts[7]))
		K = Fn1228(m, J)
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
	g = Fn2589(m, 4113)
	a = m.M
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = p + 1
d:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 4096
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))) = uint8(L)
	r = g
e:
	h = r
f:
	if h == 0 {
		Fn2582(m, d)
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
	b = Fn4589(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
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
	Fn2386(m, b)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if P&4 == 0 {
		goto b
	}
	Fn2054(m, b, e)
	a = m.M
b:
	if b != 0 {
		goto i
	}
	Fn2582(m, d)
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
	Fn2323(m, h)
	a = m.M
	return 0
c:
	q = Fn4493(m)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = b
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn6268(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4458(m, am, al, l1)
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
	as = Fn9516(m, J, 29, 17035074, ar)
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
	aH = Fn4493(m)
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
	aJ = Fn817(m, l0+32, ab)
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
func Fn6308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = 16782541
e:
	Fn4467(m, B, j)
	a = m.M
	return -1
c:
	if (c-l2)&1 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, D, 16955962)
	a = m.M
	return -1
d:
	j = 16921148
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
	K = Fn512(m, F, I, J)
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
	Fn2323(m, e)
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
func Fn6381(m *base.Module, l0 int32) int32 {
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
			A = *(*int32)(unsafe.Add(a, uint32(d&n<<2)+uint32(_consts[141])))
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
			D = *(*int32)(unsafe.Add(a, uint32(g&q<<2)+uint32(_consts[141])))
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
		F = *(*int32)(unsafe.Add(a, uint32(t&u<<2)+uint32(_consts[141])))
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
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, e, q, z, f, A, i, B, r, s, j, t, u, C, k int32
	var D, v, E, F, G, H, l, I, J, K, g, w, L, N, n, O int32
	var P, o, x, c, h, p, Q, R, S, T, U, V, d int32
	_, _, _, _ = H, P, R, V
	y = m.G0
	b = y - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 19864640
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
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn4454(m, G, 16899538, f)
	a = m.M
	l = F
c:
	m.G0 = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I != 0 {
		goto g
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, K, 16923935)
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
	R = Fn4454(m, Q, 17014273, b+32)
	a = m.M
	d = 0
	goto a
k:
	U = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	V = Fn4454(m, U, 16846893, b+16)
	a = m.M
	d = 0
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(n+l2 < 1) {
		O = *(*int32)(unsafe.Add(a, uint32(g+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		P = Fn4454(m, O, 16914691, b)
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
	T = Fn6400(m, l0, S+c, g)
	a = m.M
	d = T
	goto a
}
func Fn6523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn4625(m, l2, l3, c, l4, 19867192, 1, 2, c, c, f+8)
	a = m.M
	if j == c {
		i = c
		goto d
	}
	h = j
	k = g
f:
	if k == 1 {
		e = 19619644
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
	d = Fn2334(m, l)
	a = m.M
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	z = Fn6524(m, y, b, l)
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
	Fn2323(m, d)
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
	Fn2323(m, b)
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
func Fn6534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn2579(m, l2<<3)
	a = m.M
	if t != 0 {
		c = t
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = Fn1228(m, O)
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
	Fn2582(m, c)
	a = m.M
	k = I
	goto b
c:
	aa = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if o == aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = ac + -1
	g = o
g:
	Fn2386(m, g)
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
	if w != 19603868 {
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
	K = Fn6560(m, l2, c, r, E)
	a = m.M
	if c == f {
		s = K
		goto c
	}
	Fn2582(m, c)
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
	if w != 19610276 {
		goto o
	}
	Q = m.G0
	h = Q - 16
	m.G0 = h
	if b != 0 {
		goto p
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	d = float64(-1)
a:
	m.G0 = h + 16
	if base.F64_ne(d, float64(-1)) != 0 {
		e = d
		goto d
	}
	y = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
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
	J = Fn1450(m, b)
	a = m.M
	if base.F64_ne(J, float64(-1)) != 0 {
		e = J
		goto d
	}
	B = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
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
		T = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, T, 16928100)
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
	af = Fn1840(m, b, h+8)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if !(L < 1025) {
		V = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn4467(m, V, 16799542)
		a = m.M
		d = float64(-1)
		goto a
	}
	ag = Fn9437(m, af, base.I32_wrap_i64(L))
	a = m.M
	d = ag
	goto a
m:
	r = q
	goto n
i:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		ad = Fn4493(m)
		a = m.M
		H = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19603868
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < G {
		g = j
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = G + 1
	g = j
	goto g
}
func Fn6667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	aO = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[147]))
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
	L = Fn4625(m, l1, l2, f, l3, 19870580, K, K, f, f, b+104)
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
	Fn519(m, w)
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
	Fn519(m, b+56)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto n
	}
	Fn519(m, b+8)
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
	aB = Fn524(m, aA, b+8, Q)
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
	o = Fn777(m, int32(uint32(n)>>1))
	a = m.M
	if o == x {
		G = x
		goto e
	}
	y = Fn788(m, o)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))))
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
	aF = Fn9529(m, aD, q, aE)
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
	ah = Fn2287(m, l0)
	a = m.M
	if ah == 0 {
		goto h
	}
	ai = ah
	aj = 16805636
u:
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn4467(m, aK, aj)
	a = m.M
h:
	Fn779(m, o)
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
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, as, 16808561)
	a = m.M
	g = ar
	goto a
v:
	P = 0
	av = Fn524(m, c, w, P)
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
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn4454(m, ay, 17025393, l)
	a = m.M
	g = P
	goto a
f:
	aL = Fn780(m, o, ak)
	a = m.M
	G = aL
	goto e
g:
	ae = Fn2287(m, l0)
	a = m.M
	if ae == 0 {
		goto h
	}
	ai = ae
	aj = 16920681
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))))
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
func Fn6669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = Fn4625(m, l1, l2, d, l3, 19870660, 1, 3, d, d, b+52)
	a = m.M
	if u == d {
		n = d
		goto b
	}
	f = u
i:
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = Fn524(m, N, b+8, v)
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
	ab = Fn5797(m, Z, aa, k, l, 1)
	a = m.M
	n = ab
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto k
	}
	Fn519(m, b+8)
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
	c = Fn509(m, P)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
	a = m.M
g:
	if j != -1 {
		k = g
		l = j
		goto c
	}
m:
	q = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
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
		S = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, S, 16928100)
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
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, W, 16800745)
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
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = Fn4625(m, l1, l2, d, l3, 19870740, 1, 3, d, d, b+52)
	a = m.M
	if u == d {
		n = d
		goto b
	}
	f = u
i:
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = Fn524(m, N, b+8, v)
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
	ab = Fn5797(m, Z, aa, k, l, 1)
	a = m.M
	n = ab
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto k
	}
	Fn519(m, b+8)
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
	c = Fn509(m, P)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
	a = m.M
g:
	if j != -1 {
		k = g
		l = j
		goto c
	}
m:
	q = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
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
		S = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, S, 16928100)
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
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, W, 16800745)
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
func Fn6671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	aO = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[147]))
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
	L = Fn4625(m, l1, l2, f, l3, 19870812, K, K, f, f, b+104)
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
	Fn519(m, w)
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
	Fn519(m, b+56)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto n
	}
	Fn519(m, b+8)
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
	aB = Fn524(m, aA, b+8, Q)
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
	o = Fn777(m, int32(uint32(n)>>1))
	a = m.M
	if o == x {
		G = x
		goto e
	}
	y = Fn788(m, o)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))))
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
	aF = Fn9529(m, aD, q, aE)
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
	ah = Fn2287(m, l0)
	a = m.M
	if ah == 0 {
		goto h
	}
	ai = ah
	aj = 16805636
u:
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn4467(m, aK, aj)
	a = m.M
h:
	Fn779(m, o)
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
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, as, 16808561)
	a = m.M
	g = ar
	goto a
v:
	P = 0
	av = Fn524(m, c, w, P)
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
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn4454(m, ay, 17025393, l)
	a = m.M
	g = P
	goto a
f:
	aL = Fn780(m, o, ak)
	a = m.M
	G = aL
	goto e
g:
	ae = Fn2287(m, l0)
	a = m.M
	if ae == 0 {
		goto h
	}
	ai = ae
	aj = 16920681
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))))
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
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn4467(m, aj, 16803316)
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
	b = Fn4589(m, L, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != H))<<3)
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
	Fn2386(m, b)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if am&4 == 0 {
		goto c
	}
	Fn2054(m, b, l1)
	a = m.M
c:
	if b == 0 {
		return 0
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	Q = *(*int32)(unsafe.Add(a, _consts[148]))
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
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
		aq = Fn5057(m, f, -1, 1)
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
	s = Fn9582(m, 128, 1)
	a = m.M
	if s == 0 {
		goto t
	}
	base.MemoryCopy(m, s, as, int32(128))
	t = Fn9582(m, 16, 8)
	a = m.M
	if t == 0 {
		goto d
	}
	u = Fn9582(m, 16, 8)
	a = m.M
	if u != 0 {
		goto u
	}
	Fn9580(m, t)
	a = m.M
d:
	Fn9580(m, s)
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
	Fn5157(m, f, 1905, f)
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
	aA = Fn1228(m, az)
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
	d = Fn9582(m, 64, 1)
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
	v = Fn9582(m, 16, 4)
	a = m.M
	if v == 0 {
		goto i
	}
	e = Fn9582(m, 16, 4)
	a = m.M
	if e != 0 {
		goto C
	}
	Fn9580(m, v)
	a = m.M
i:
	Fn9580(m, d)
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
	i = Fn9577(m, 24)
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
	Fn9580(m, t)
	a = m.M
	Fn9580(m, u)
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
	j = Fn9577(m, 24)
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
	Fn9580(m, v)
	a = m.M
	Fn9580(m, e)
	a = m.M
	goto i
w:
	ac = 0
	goto x
h:
	Fn5245(m, 16871547, 16930547)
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
	Fn2323(m, b)
	a = m.M
j:
	return 0
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, A, B, b, e, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, c int32
	_ = A
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	z = Fn2866(m, d, 19619052)
	a = m.M
	if z != 0 {
		goto b
	}
	A = Fn4492(m)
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
func Fn6924(m *base.Module, l0 int32) int32 {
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
	g = Fn3310(m, 16938492)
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
	if l == 19614240 {
		e = k
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if an&536870912 != 0 {
		e = k
		goto c
	}
	G = 19614240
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
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn4454(m, ap, 16950497, b)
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
	r = Fn1979(m, l0, g, q)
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
	Fn2323(m, g)
	a = m.M
	j = r
	goto b
g:
	Fn2323(m, al)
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
	if B == 19614240 {
		goto r
	}
	aB = Fn2866(m, B, 19614240)
	a = m.M
	if aB == 0 {
		goto h
	}
r:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aC, 16789825)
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
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	if o == av {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113]))) = ax + -1
	Fn2386(m, o)
	a = m.M
	c = o
u:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = c + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | ay&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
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
	if R == 19614240 {
		goto w
	}
	ar = Fn2866(m, R, 19614240)
	a = m.M
w:
	S = 0
	h = Fn2003(m, e, S)
	a = m.M
	if h == S {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn2323(m, e)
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
	ab = Fn4588(m, 19611248)
	a = m.M
	if ab != 0 {
		c = ab
		goto u
	}
	Fn1928(m, 19614452)
	a = m.M
	A = 0
	goto v
q:
	aD = Fn1983(m, f, l0, 1, 0)
	a = m.M
	C = aD
	goto i
h:
	Fn4503(m, 16937485, 4369)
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
func Fn6925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn4589(m, l, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != h))<<3)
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
	Fn2386(m, b)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if D&4 == 0 {
		goto c
	}
	Fn2054(m, b, l0)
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
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 19619644
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = q + 1
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 19619644
	d = b + -8
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == r {
		goto i
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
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
	if H != 19611248 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if I == 0 {
		g = b
		goto b
	}
k:
	f = Fn2579(m, 32)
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
	L = Fn1228(m, K)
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
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn7159(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19610276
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
			R = Fn4600(m, l1, l1+16, Q, 16789012, i+12, 0)
			a = m.M
			r = R
		} else {
			O = 0
			P = *(*int32)(unsafe.Add(a, _consts[25]))
			Fn4467(m, P, 16900702)
			a = m.M
			r = O
		}
		m.G0 = i + 16
		if r != 0 {
			g = 0
			S = *(*int32)(unsafe.Add(a, uint32(b)+24))
			s = 1
			T = Fn1805(m, S, b+16, 8, s, g, s)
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
					X = *(*int32)(unsafe.Add(a, _consts[0]))
					Y = Fn4454(m, X, 16920993, j)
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
							al = *(*int32)(unsafe.Add(a, _consts[0]))
							am = Fn4454(m, al, 16920993, k)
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
							c = 19619644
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
						*(*int32)(unsafe.Add(a, uint32(d+20))) = 16905725
						*(*int32)(unsafe.Add(a, uint32(d))) = ab
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac + w
						*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
						ae = *(*int32)(unsafe.Add(a, _consts[149]))
						h = Fn909(m, ae, 16811068, d)
						a = m.M
						m.G0 = d + x
						if h == 0 {
							c = v
						} else {
							l = 0
							af = *(*int32)(unsafe.Add(a, _consts[149]))
							ag = *(*int32)(unsafe.Add(a, _consts[7]))
							Fn4458(m, ag, af, h)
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
									Fn2323(m, h)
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
		G = *(*int32)(unsafe.Add(a, _consts[0]))
		if l1 != 19619644 {
			H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			I = *(*int32)(unsafe.Add(a, uint32(H+12)))
			p = I
		} else {
			p = 16896318
		}
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16901327
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16789738
		*(*int32)(unsafe.Add(a, uint32(f))) = 16890200
		J = Fn4454(m, G, 16823403, f)
		a = m.M
		m.G0 = f + 16
		c = 0
	}
	m.G0 = b + 32
	return c
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn4610(m, l1+16, J, l2, 0, 16851015, 19885888, i+12)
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
	Fn519(m, b+16)
	a = m.M
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, N, 16851031)
	a = m.M
	g = L
a:
	m.G0 = b + 80
	return g
c:
	Fn4503(m, 16938006, 1435)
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
	T = Fn7265(m, l0, 0, 3254, b+64, Z)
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
	Fn519(m, b+16)
	a = m.M
	g = 0
	goto a
d:
	Fn519(m, b+16)
	a = m.M
	if 1029 < uint32(c+5) {
		goto l
	}
	f = c<<4 + 19674560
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
	Fn519(m, b+16)
	a = m.M
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, R, 16817258)
	a = m.M
	g = Q
	goto a
l:
	if 2147483646 < uint32(c+1073741823) {
		goto n
	}
	U = 0
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if n == U {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = W + -1
	Fn2386(m, n)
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
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto q
	}
	Y = Fn4493(m)
	a = m.M
	f = 0
	goto b
o:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		X = Fn4493(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = x + 1
r:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	o = e
	goto p
q:
	A = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = B + 1
s:
	Fn2386(m, d)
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
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn4625(m, l2, l3, b, l4, 19888260, b, 1, b, b, g+12)
	a = m.M
	if i == b {
		f = b
		goto a
	}
	j = i
	k = h
f:
	if l3 == 0-k {
		c = 19619644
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
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, y, 16997917)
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
		f = 19571624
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
	Fn2323(m, e)
	a = m.M
b:
	E = Fn7313(m, A, l0)
	a = m.M
	if E == -1 {
		goto i
	}
	s = 19571608
j:
	f = s
	goto a
i:
	s = 0
	goto j
}
func Fn7425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, b, ah, ai, aj, v, w, x, ak, y, al, am, z, A, c int32
	var h, an, B, C, D, E, F, ao, k, l, G, ap, i, H, I, j int32
	var J, K, e, L, N, O, aq, P, ar, Q, as, at, au, R, f, av int32
	var aw, n, S, o, T, p, ax, U, V, ay, q, r, W, az, X, aA int32
	var Y, Z, aB, aC, aa, aD, ab, aE, s, aF, t, ac, ad, u, ae, af int32
	var g int32
	_ = ak
	ag = m.G0
	d = ag - 16
	m.G0 = d
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto n
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	w = Fn9547(m, v, 46)
	a = m.M
	if w != 0 {
		goto o
	}
	x = v
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	ak = Fn4454(m, ai, 16825439, d)
	a = m.M
	g = ah
a:
	m.G0 = d + 16
	return g
n:
	y = d + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if b != 0 {
		goto q
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	e = -1
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		goto r
	}
	N = -1
	if e != N {
		goto s
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	P = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if P == O {
		Q = O
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ar
t:
	if Q != 0 {
		goto b
	}
	u = N
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	g = 1
	goto a
o:
	x = w + 1
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+84)))
	z = am & 16777216
	if z != 0 {
		c = b
		goto l
	}
	A = Fn509(m, b)
	a = m.M
	if A != 0 {
		c = A
		goto l
	}
	e = -1
	goto i
l:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(h) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = an * (1 - h&3)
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
	Fn2323(m, c)
	a = m.M
d:
	e = j
	goto i
u:
	B = 3
	C = int32(uint32(h) >> (uint(B) % 32))
	D = h & B
	E = 1 - D
	F = C<<2 + c
	ao = *(*int32)(unsafe.Add(a, uint32(F+8)))
	k = ao
	l = F + 4
	G = C + -1
v:
	if 4 <= uint32(k) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	i = ap | k<<30
	H = G + -1
	if 0 < H {
		k = i
		l = l + -4
		G = H
		goto v
	}
	if i < 0 {
		goto w
	}
	j = i * E
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = E
	j = -1
	goto c
w:
	if uint32(D) < 2 {
		goto e
	}
	I = -2147483648
	if i == I {
		j = I
		goto c
	}
	goto e
b:
	t = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		g = t
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		g = t
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = t
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aF, s)
	a = m.M
	goto b
r:
	if 0 <= L {
		goto x
	}
	s = 16866687
	goto f
s:
	if 0 <= e {
		u = e
		goto j
	}
	s = 16866687
	goto f
x:
	if b != 0 {
		goto y
	}
	Fn4503(m, 16937622, 763)
	a = m.M
g:
	q = -1
m:
	r = q
z:
	W = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if X == W {
		Y = W
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aA
A:
	if Y == 0 {
		goto B
	}
	Z = 0
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if aa == Z {
		ab = Z
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aD
C:
	aE = Fn4470(m, ab, aB)
	a = m.M
	if aE != 0 {
		goto h
	}
	goto b
y:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&1 == 0 {
		au = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, au, 16928100)
		a = m.M
		goto g
	}
	R = 8
	f = *(*int32)(unsafe.Add(a, uint32(b+R)))
	if !(uint32(R) < uint32(f&-5)) {
		av = *(*int32)(unsafe.Add(a, uint32(b+12)))
		r = av * (1 - f&3)
		goto z
	}
	if f&3 == 2 {
		aw = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn4467(m, aw, 16788142)
		a = m.M
		goto g
	}
	n = int32(uint32(f) >> 3)
	S = *(*int32)(unsafe.Add(a, uint32(b+n<<2+8)))
	if uint32(f) < 16 {
		q = S
		goto m
	}
	o = n<<2 + b + 4
	T = n + -1
	p = S
D:
	if 3 < uint32(p) {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	U = ax | p<<30
	V = T + -1
	if 0 < V {
		o = o + -4
		T = V
		p = U
		goto D
	}
	q = U
	goto m
E:
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ay, 16876634)
	a = m.M
	goto g
h:
	s = 16866450
	goto f
B:
	if r != -1 {
		u = r
		goto j
	}
	goto h
	goto h
}
func Fn7426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, b, ah, ai, aj, v, w, x, ak, y, al, am, z, A, c int32
	var h, an, B, C, D, E, F, ao, k, l, G, ap, i, H, I, j int32
	var J, K, e, L, N, O, aq, P, ar, Q, as, at, au, R, f, av int32
	var aw, n, S, o, T, p, ax, U, V, ay, q, r, W, az, X, aA int32
	var Y, Z, aB, aC, aa, aD, ab, aE, s, aF, t, ac, ad, u, ae, af int32
	var g int32
	_ = ak
	ag = m.G0
	d = ag - 16
	m.G0 = d
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto n
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	w = Fn9547(m, v, 46)
	a = m.M
	if w != 0 {
		goto o
	}
	x = v
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	ak = Fn4454(m, ai, 16825473, d)
	a = m.M
	g = ah
a:
	m.G0 = d + 16
	return g
n:
	y = d + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if b != 0 {
		goto q
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	e = -1
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		goto r
	}
	N = -1
	if e != N {
		goto s
	}
	O = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	P = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if P == O {
		Q = O
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ar
t:
	if Q != 0 {
		goto b
	}
	u = N
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	g = 1
	goto a
o:
	x = w + 1
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+84)))
	z = am & 16777216
	if z != 0 {
		c = b
		goto l
	}
	A = Fn509(m, b)
	a = m.M
	if A != 0 {
		c = A
		goto l
	}
	e = -1
	goto i
l:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(h) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = an * (1 - h&3)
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
	Fn2323(m, c)
	a = m.M
d:
	e = j
	goto i
u:
	B = 3
	C = int32(uint32(h) >> (uint(B) % 32))
	D = h & B
	E = 1 - D
	F = C<<2 + c
	ao = *(*int32)(unsafe.Add(a, uint32(F+8)))
	k = ao
	l = F + 4
	G = C + -1
v:
	if 4 <= uint32(k) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	i = ap | k<<30
	H = G + -1
	if 0 < H {
		k = i
		l = l + -4
		G = H
		goto v
	}
	if i < 0 {
		goto w
	}
	j = i * E
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = E
	j = -1
	goto c
w:
	if uint32(D) < 2 {
		goto e
	}
	I = -2147483648
	if i == I {
		j = I
		goto c
	}
	goto e
b:
	t = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		g = t
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		g = t
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = t
	goto a
f:
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aF, s)
	a = m.M
	goto b
r:
	if 0 <= L {
		goto x
	}
	s = 16866712
	goto f
s:
	if 0 <= e {
		u = e
		goto j
	}
	s = 16866712
	goto f
x:
	if b != 0 {
		goto y
	}
	Fn4503(m, 16937622, 763)
	a = m.M
g:
	q = -1
m:
	r = q
z:
	W = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if X == W {
		Y = W
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aA
A:
	if Y == 0 {
		goto B
	}
	Z = 0
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if aa == Z {
		ab = Z
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aD
C:
	aE = Fn4470(m, ab, aB)
	a = m.M
	if aE != 0 {
		goto h
	}
	goto b
y:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&1 == 0 {
		au = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, au, 16928100)
		a = m.M
		goto g
	}
	R = 8
	f = *(*int32)(unsafe.Add(a, uint32(b+R)))
	if !(uint32(R) < uint32(f&-5)) {
		av = *(*int32)(unsafe.Add(a, uint32(b+12)))
		r = av * (1 - f&3)
		goto z
	}
	if f&3 == 2 {
		aw = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn4467(m, aw, 16788142)
		a = m.M
		goto g
	}
	n = int32(uint32(f) >> 3)
	S = *(*int32)(unsafe.Add(a, uint32(b+n<<2+8)))
	if uint32(f) < 16 {
		q = S
		goto m
	}
	o = n<<2 + b + 4
	T = n + -1
	p = S
D:
	if 3 < uint32(p) {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	U = ax | p<<30
	V = T + -1
	if 0 < V {
		o = o + -4
		T = V
		p = U
		goto D
	}
	q = U
	goto m
E:
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ay, 16876634)
	a = m.M
	goto g
h:
	s = 16866478
	goto f
B:
	if r != -1 {
		u = r
		goto j
	}
	goto h
	goto h
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ap = Fn4626(m, 16932079, l2, E, E)
	a = m.M
	if ap == 0 {
		return 0
	}
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = m.G0
	i = ar - 16
	m.G0 = i
	as = Fn1789(m, aq, i+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if at == 0 {
		j = as
		goto u
	}
	au = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, au, 16788227)
	a = m.M
	j = -1
u:
	m.G0 = i + 16
	if j != -1 {
		goto v
	}
	F = 0
	av = *(*int32)(unsafe.Add(a, _consts[7]))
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
	c = Fn509(m, ax)
	a = m.M
	if c == 0 {
		goto x
	}
	if c != 0 {
		goto y
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
	a = m.M
g:
	if n != -1 {
		o = n
		goto h
	}
x:
	T = 0
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4503(m, 16937622, 1591)
	a = m.M
	s = -1
i:
	m.G0 = f + 16
	ae = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	aO = *(*int32)(unsafe.Add(a, _consts[111]))
	aP = Fn4495(m, aO, w, w)
	a = m.M
	return w
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&1 == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aA, 16928100)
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
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aE, 16800745)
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
	Y = Fn509(m, p)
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
	Fn2323(m, e)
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
	aL = Fn1805(m, e, f+aa, aa, v, v, v)
	a = m.M
	ab = int32(uint32(aL) >> 31)
	goto I
J:
	ao = -1
	goto K
a:
	return D
E:
	b = Fn774(m, o, 0)
	a = m.M
	if b == 0 {
		D = W
		goto a
	}
L:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5281(m, x)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	g = -1
l:
	m.G0 = d + 48
	if x != 0 {
		goto P
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a8 = Fn776(m, b, g)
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
	Fn2323(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	if a6 != 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150]))) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151]))) = b
S:
	return 0
o:
	if -1 < g {
		goto Q
	}
	al = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[111]))
	a5 = Fn4495(m, a4, al, al)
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
	z = Fn9204(m, j, d+40, 1, s, d+36)
	a = m.M
	if z == 0 {
		goto T
	}
	if z != 76 {
		A = z
		goto p
	}
	aT = Fn9199(m, j, d+8)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = A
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
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	if aW != 27 {
		goto o
	}
	aX = 0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	B = h + 12
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if ak&16 == aX {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aY & -17
	Fn4587(m, h)
	a = m.M
X:
	if ak&8 == 0 {
		goto q
	}
	aZ = Fn4669(m, h)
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
	Fn5299(m, x)
	a = m.M
	goto W
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	a1 = Fn5362(m)
	a = m.M
	if a1 == 0 {
		goto s
	}
	a2 = Fn5336(m)
	a = m.M
	if a0 != a2 {
		goto s
	}
	a3 = Fn7546(m, h)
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
	Fn2582(m, b)
	a = m.M
	goto n
}
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = Fn4625(m, l1, l2, o, l3, 19893112, I, I, o, o, b+12)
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
	aN = Fn1789(m, aL, t+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aO == 0 {
		y = aN
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aP, 16788227)
	a = m.M
	y = -1
r:
	m.G0 = t + 16
	if y == -1 {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5281(m, z)
	a = m.M
	c = b + 16
	aQ = m.G0
	g = aQ - 64
	m.G0 = g
	L = Fn9201(m, y, g)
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
	Fn5245(m, 16932635, 17018182)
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
	Fn5281(m, E)
	a = m.M
	d = b + 16
	bi = m.G0
	h = bi - 64
	m.G0 = h
	ag = Fn9201(m, -1, h)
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
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if u == 0 {
		goto A
	}
	C = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[111]))
	a2 = Fn4495(m, a1, C, C)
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
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[152]))))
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
	Fn4587(m, q)
	a = m.M
D:
	if O&8 == 0 {
		goto j
	}
	aW = Fn4669(m, q)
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
	Fn5299(m, z)
	a = m.M
	goto C
j:
	aX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aY = Fn5362(m)
	a = m.M
	if aY == 0 {
		goto l
	}
	aZ = Fn5336(m)
	a = m.M
	if aX != aZ {
		goto l
	}
	a0 = Fn7546(m, q)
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
	e = Fn2762(m, a3)
	a = m.M
	if e == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	Q = Fn1784(m, a4)
	a = m.M
	if Q == 0 {
		goto a
	}
	R = 0
	Fn2763(m, e, R, Q)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b+24)))
	S = Fn1786(m, bP)
	a = m.M
	if S == R {
		goto a
	}
	Fn2763(m, e, 1, S)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b+P)))
	T = Fn1786(m, bQ)
	a = m.M
	if T == 0 {
		goto a
	}
	Fn2763(m, e, 2, T)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	U = Fn1784(m, a5)
	a = m.M
	if U == 0 {
		goto a
	}
	Fn2763(m, e, 3, U)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	V = Fn7423(m, a6)
	a = m.M
	if V == 0 {
		goto a
	}
	Fn2763(m, e, 4, V)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	W = Fn7424(m, a7)
	a = m.M
	if W == 0 {
		goto a
	}
	Fn2763(m, e, 5, W)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b+64)))
	X = Fn1811(m, bR)
	a = m.M
	if X == 0 {
		goto a
	}
	Fn2763(m, e, 6, X)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bS = *(*int64)(unsafe.Add(a, uint32(b+88)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bb = Fn7509(m, v, e, 7, 10, 13, bS, ba)
	a = m.M
	if bb < 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b+104)))
	bc = Fn7509(m, v, e, 8, 11, 14, bT, a9)
	a = m.M
	if bc < 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b+120)))
	bd = Fn7509(m, v, e, 9, 12, 15, bU, a8)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+72)))
	Y = Fn1784(m, be)
	a = m.M
	if Y == 0 {
		goto a
	}
	Fn2763(m, e, 16, Y)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b+80)))
	Z = Fn1784(m, bf)
	a = m.M
	if Z == 0 {
		goto a
	}
	Fn2763(m, e, 17, Z)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b+56)))
	aa = Fn1786(m, bV)
	a = m.M
	if aa == 0 {
		goto a
	}
	Fn2763(m, e, 18, aa)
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
	Fn2323(m, e)
	a = m.M
	goto d
m:
	if w == 0 {
		goto F
	}
	H = 0
	bt = *(*int32)(unsafe.Add(a, _consts[111]))
	bu = Fn4495(m, bt, H, H)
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
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[152]))))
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
	Fn4587(m, s)
	a = m.M
I:
	if ai&8 == 0 {
		goto n
	}
	bo = Fn4669(m, s)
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
	Fn5299(m, E)
	a = m.M
	goto H
n:
	bp = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bq = Fn5362(m)
	a = m.M
	if bq == 0 {
		goto p
	}
	br = Fn5336(m)
	a = m.M
	if bp != br {
		goto p
	}
	bs = Fn7546(m, s)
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
	f = Fn2762(m, bv)
	a = m.M
	if f == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ak = Fn1784(m, bw)
	a = m.M
	if ak == 0 {
		goto b
	}
	al = 0
	Fn2763(m, f, al, ak)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	am = Fn1786(m, b3)
	a = m.M
	if am == al {
		goto b
	}
	Fn2763(m, f, 1, am)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	an = Fn1786(m, b4)
	a = m.M
	if an == 0 {
		goto b
	}
	Fn2763(m, f, 2, an)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ao = Fn1784(m, bx)
	a = m.M
	if ao == 0 {
		goto b
	}
	Fn2763(m, f, 3, ao)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ap = Fn7423(m, by)
	a = m.M
	if ap == 0 {
		goto b
	}
	Fn2763(m, f, 4, ap)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aq = Fn7424(m, bz)
	a = m.M
	if aq == 0 {
		goto b
	}
	Fn2763(m, f, 5, aq)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b+64)))
	ar = Fn1811(m, b5)
	a = m.M
	if ar == 0 {
		goto b
	}
	Fn2763(m, f, 6, ar)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b+128)))
	bB = *(*int32)(unsafe.Add(a, uint32(b+112)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b+88)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bD = Fn7509(m, x, f, 7, 10, 13, b6, bC)
	a = m.M
	if bD < 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b+104)))
	bE = Fn7509(m, x, f, 8, 11, 14, b7, bB)
	a = m.M
	if bE < 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b+120)))
	bF = Fn7509(m, x, f, 9, 12, 15, b8, bA)
	a = m.M
	if bF < 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+72)))
	as = Fn1784(m, bG)
	a = m.M
	if as == 0 {
		goto b
	}
	Fn2763(m, f, 16, as)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b+80)))
	at = Fn1784(m, bH)
	a = m.M
	if at == 0 {
		goto b
	}
	Fn2763(m, f, 17, at)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	au = Fn1786(m, b9)
	a = m.M
	if au == 0 {
		goto b
	}
	Fn2763(m, f, 18, au)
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
	Fn2323(m, f)
	a = m.M
	goto e
}
func Fn7482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ao = Fn4626(m, 16891707, l2, F, F)
	a = m.M
	if ao == 0 {
		return 0
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = m.G0
	k = aq - 16
	m.G0 = k
	ar = Fn1789(m, ap, k+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		l = ar
		goto p
	}
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, at, 16788227)
	a = m.M
	l = -1
p:
	m.G0 = k + 16
	if l != -1 {
		goto q
	}
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4503(m, 16937622, 1591)
	a = m.M
	e = -1
d:
	m.G0 = g + 16
	R = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4503(m, 16937622, 1591)
	a = m.M
	f = -1
e:
	m.G0 = h + 16
	ab = 0
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aM = Fn1789(m, aK, p+ae)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aN == 0 {
		v = aM
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aO, 16788227)
	a = m.M
	v = -1
w:
	m.G0 = p + 16
	if v == -1 {
		goto x
	}
y:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5281(m, w)
	a = m.M
	if 0 <= f|e {
		goto z
	}
	x = 28
A:
	if w != 0 {
		goto B
	}
	Fn5245(m, 16932635, 17018182)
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
	K = Fn509(m, n)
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
	Fn2323(m, b)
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
	aA = Fn1805(m, b, g+N, N, t, t, t)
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
	V = Fn509(m, o)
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
	Fn2323(m, c)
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
	aH = Fn1805(m, c, h+X, X, u, u, u)
	a = m.M
	Y = int32(uint32(aH) >> 31)
	goto H
I:
	an = -1
	goto J
h:
	E = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[111]))
	a8 = Fn4495(m, a7, E, E)
	a = m.M
	d = E
	goto a
x:
	ah = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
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
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5281(m, A)
	a = m.M
	if 0 <= f|e {
		goto M
	}
	B = 28
N:
	if A != 0 {
		goto O
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	goto h
z:
	aP = Fn9196(m, l, e, f, v&255)
	a = m.M
	x = aP
	goto A
Q:
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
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
	return 19619644
B:
	Fn5299(m, w)
	a = m.M
	goto Q
T:
	af = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	y = i + 12
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if ag&16 == af {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aR & -17
	Fn4587(m, i)
	a = m.M
U:
	if ag&8 == 0 {
		goto i
	}
	aS = Fn4669(m, i)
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
	aU = Fn5362(m)
	a = m.M
	if aU == 0 {
		goto k
	}
	aV = Fn5336(m)
	a = m.M
	if aT != aV {
		goto k
	}
	aW = Fn7546(m, i)
	a = m.M
	if !(0 <= aW) {
		z = -1
		goto j
	}
k:
	z = 0
	goto j
V:
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	goto h
M:
	aZ = Fn9196(m, l, e, f, 255)
	a = m.M
	B = aZ
	goto N
W:
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	return 19619644
O:
	Fn5299(m, A)
	a = m.M
	goto W
Z:
	ak = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	C = j + 12
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if al&16 == ak {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 & -17
	Fn4587(m, j)
	a = m.M
aa:
	if al&8 == 0 {
		goto l
	}
	a2 = Fn4669(m, j)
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
	a4 = Fn5362(m)
	a = m.M
	if a4 == 0 {
		goto n
	}
	a5 = Fn5336(m)
	a = m.M
	if a3 != a5 {
		goto n
	}
	a6 = Fn7546(m, j)
	a = m.M
	if !(0 <= a6) {
		D = -1
		goto m
	}
n:
	D = 0
	goto m
}
func Fn7483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = Fn4626(m, 16782991, l2, D, D)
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
	Fn2323(m, v)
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
	Fn2323(m, y)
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
	aa = Fn9533(m, g, Z)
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
	Fn4467(m, aW, 16898614)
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
	Fn2323(m, s)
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
	Fn2323(m, t)
	a = m.M
e:
	m.G0 = b + 16
	return h
q:
	c = Fn7427(m, E)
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
	aC = Fn9540(m, e+16)
	a = m.M
	if aB == aC {
		goto x
	}
	K = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aD, 16888779)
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
	Fn2323(m, e)
	a = m.M
	n = 0
	goto b
v:
	aq = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	if ar == aq {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	au = Fn3356(m, c, as, at)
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
	Fn2323(m, c)
	a = m.M
k:
	if q != 0 {
		e = q
		goto w
	}
	n = 0
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	if H != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
		aw = Fn3357(m, c, H, av)
		a = m.M
		q = aw
		goto j
	}
	ax = Fn5310(m, i)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	az = Fn3358(m, ay)
	a = m.M
	aA = Fn3354(m, c, az, 0)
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
	d = Fn7427(m, O)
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
	aS = Fn9540(m, f+16)
	a = m.M
	if aR == aS {
		goto B
	}
	U = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aT, 16888779)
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
	Fn2323(m, f)
	a = m.M
	o = 0
	goto c
z:
	aG = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if aH == aG {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	aK = Fn3356(m, d, aI, aJ)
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
	Fn2323(m, d)
	a = m.M
m:
	if r != 0 {
		f = r
		goto A
	}
	o = 0
	goto c
C:
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	if R != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
		aM = Fn3357(m, d, R, aL)
		a = m.M
		r = aM
		goto l
	}
	aN = Fn5310(m, j)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN+76)))
	aP = Fn3358(m, aO)
	a = m.M
	aQ = Fn3354(m, d, aP, 0)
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
	a0 = Fn5582(m, aZ, 16782988, 16963338, b)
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
	ae = Fn9533(m, g, 61)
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
	h = 19619644
	goto a
s:
	ab = aa
	goto t
E:
	C = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[111]))
	a5 = Fn4495(m, a4, C, C)
	a = m.M
	h = C
	goto a
D:
	af = Fn9540(m, ad)
	a = m.M
	p = Fn9577(m, k+af+2)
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
	a3 = Fn9307(m, p, k, p)
	a = m.M
	B = a3
	goto o
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	a := m.M
	var J, K, af, o, x, ag, ah, p, ai, L, g, y, aj, q, r, ak int32
	var al, h, am, N, s, z, O, P, A, t, B, i, e, an, u, v int32
	var ao, ap, j, aq, Q, w, R, f, ar, S, C, D, T, b, as, E int32
	var U, at, k, F, G, V, W, l, n, X, Y, Z, aa, c, ab, H int32
	var d, ac, ad, I, ae int64
	_, _, _ = am, aq, ar
	J = -1
	K = Fn1811(m, l5)
	a = m.M
	if K == 0 {
		H = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2+16))) = K
	af = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if x == af {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = ah + -1
	g = x
f:
	Fn2386(m, g)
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
	i = base.I32_wrap_i64(d)<<4 + 19674560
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
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		ai = Fn4493(m)
		a = m.M
		y = ai
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19603868
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < L {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = L + 1
	g = p
	goto f
l:
	e = Fn1811(m, l5)
	a = m.M
	if 1024 < uint32(l6) {
		goto p
	}
	b = l6<<4 + 19674560
c:
	if e == 0 {
		goto g
	}
	if b == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn548(m, e, as)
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
	Fn2323(m, e)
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
	Fn2323(m, b)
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
	Fn2323(m, n)
	a = m.M
	c = l
	goto b
m:
	if 2147483646 < uint64(d+1073741823) {
		goto s
	}
	aj = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	if r == aj {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = al + -1
	Fn2386(m, r)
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
	t = Fn1781(m, A)
	a = m.M
	if t != 0 {
		goto x
	}
	i = 0
	goto a
t:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		am = Fn4493(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = N + 1
y:
	Fn2386(m, h)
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
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	if v == an {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31]))) = ap + -1
	Fn2386(m, v)
	a = m.M
	w = v
C:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = l6
	R = 8
	*(*int32)(unsafe.Add(a, uint32(w+R))) = R
	b = w
	goto c
A:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto D
	}
	ar = Fn4493(m)
	a = m.M
	b = 0
	goto c
B:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aq = Fn4493(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = Q + 1
E:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	w = j
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = S + 1
F:
	Fn2386(m, f)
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
	at = Fn547(m, E, b)
	a = m.M
	F = E
	G = at
	goto h
n:
	ab = 0
	goto o
}
func Fn7544(m *base.Module) {
	a := m.M
	var c, f, b, g, q, r, h, s, t, u, i, j, k, d, l, n int32
	var e, o, p int32
	_ = u
	c = 19666356
	f = 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if b == 0 {
		goto e
	}
	if b == 19619644 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	if g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if q != 19610276 {
		goto f
	}
	r = Fn2344(m, b, g, 2)
	a = m.M
	if r == 1 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	if h == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s != 19610276 {
		goto g
	}
	t = Fn2344(m, b, h, 2)
	a = m.M
	if t == 1 {
		goto a
	}
g:
	u = Fn8689(m, f, 0)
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
	Fn2323(m, b)
	a = m.M
b:
	k = f + 1
	if k != 65 {
		c = c + 8
		f = k
		goto h
	}
	d = *(*int32)(unsafe.Add(a, _consts[153]))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = 0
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
	return
e:
	if b == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn4454(m, r, 16933465, b)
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
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		v = Fn4454(m, u, 16933496, b+16)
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
	y = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[155])))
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
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn4454(m, A, 16874031, b+32)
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
func Fn7614(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	A = Fn4454(m, z, 16935353, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if B == 19897088 {
		f = 19897396
		goto a
	}
g:
	j = 0
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	b = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 19897088, j)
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
func Fn7635(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l1 != 19619644 {
		goto d
	}
	n = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(c))) = 16800189
	x = Fn4454(m, u, 16823403, c)
	a = m.M
	m.G0 = c + 16
	e = 0
a:
	m.G0 = b + 48
	return e
c:
	o = Fn3380(m, l1, b+44)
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
	y = Fn7636(m, o, g, b+40, b+36, b+32)
	a = m.M
	if y < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l0 != 19897952 {
		goto f
	}
	z = Fn7579(m, j, i, h, 19897952)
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
	G = Fn4454(m, F, 16961908, b)
	a = m.M
	e = E
	goto a
f:
	if l0 == 19900044 {
		d = 0
		A = Fn7580(m, j, i, h, d, d, d, d, 19619644, d, 19900044)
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
	D = Fn910(m, C, l0, 16873617, p)
	a = m.M
	m.G0 = l + k
	e = D
	goto a
}
func Fn7638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if l0 != 19897952 {
		goto i
	}
	R = Fn7579(m, l, k, j, 19897952)
	a = m.M
	c = R
a:
	m.G0 = b + 64
	return c
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = Fn4454(m, P, 17016945, b+48)
	a = m.M
	c = O
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn4454(m, K, 16935484, b+32)
	a = m.M
	c = J
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42945377992705
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn4454(m, H, 16933465, b+16)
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
	Fn7598(m, l2*h+l3+(t-u+v)+-8, b+60, b+52, b+56)
	a = m.M
	f = 0
	goto c
l:
	v = 8
	goto m
i:
	if l0 == 19900044 {
		d = 0
		S = Fn7580(m, l, k, j, d, d, d, d, 19619644, d, 19900044)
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
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn910(m, U, l0, 16873617, b)
	a = m.M
	m.G0 = n + w
	c = V
	goto a
}
func Fn7724(m *base.Module, l0 int64) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[2])) = j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = l0
	B = Fn9377(m, h+8, e)
	a = m.M
	if B != 0 {
		q = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
d:
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	E = Fn4497(m, D)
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
	F = *(*int32)(unsafe.Add(a, _consts[157]))
	if F == 19897088 {
		d = 19897396
		goto h
	}
g:
	o = 0
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 19897088, o)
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
	H = Fn7684(m, d, 0)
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
	Fn2323(m, d)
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
	I = Fn9540(m, k)
	a = m.M
	J = Fn3293(m, 16895008)
	a = m.M
	f = Fn3371(m, k, I, J, 1)
	a = m.M
	if f == 0 {
		b = 0
		goto b
	}
	p = Fn7684(m, d, f)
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
	Fn2323(m, f)
	a = m.M
	b = p
	goto b
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = Fn4626(m, 16911295, l2, 1, 2)
	a = m.M
	if ad == 0 {
		h = E
		goto a
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn524(m, ae, b+16, F)
	a = m.M
	if af != 0 {
		h = F
		goto a
	}
	if l2 < 2 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 19619644 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&16 == 0 {
		goto j
	}
	c = Fn3380(m, i, b+12)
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
	Fn4467(m, ao, 16842662)
	a = m.M
k:
	h = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 0 {
		goto n
	}
	Fn519(m, b+16)
	a = m.M
n:
	m.G0 = b + 64
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch k {
	case 0:
		C = 19697544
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
	g = Fn3297(m, k, B)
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
	ab = 16866112
	D = 0
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	u = Fn5126(m, ab, D)
	a = m.M
	if u < D {
		v = D
		goto f
	}
	if u != 0 {
		goto u
	}
	v = 19619644
f:
	m.G0 = d + 16
	h = v
	goto a
j:
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 19619644 {
		goto v
	}
	S = 16896318
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911295
	at = Fn4454(m, aq, 16823403, e)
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
	V = U*24 + 19724404
A:
	t = V
	goto h
z:
	V = U<<5 + 19723380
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
		aA = Fn5127(m, d+8, d+4)
		a = m.M
		v = aA
		goto f
	}
	aB = Fn5128(m, d+8, d+4, 0, u)
	a = m.M
	v = aB
	goto f
}
func Fn7797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4626(m, 16911134, l2, 1, 2)
	a = m.M
	if O == 0 {
		g = v
		goto a
	}
f:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn524(m, P, b+16, w)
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
	if h == 19619644 {
		t = 0
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&16 == 0 {
		goto g
	}
	c = Fn3380(m, h, b+12)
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
	Fn4467(m, Z, 16842662)
	a = m.M
h:
	g = 0
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto k
	}
	Fn519(m, b+16)
	a = m.M
k:
	m.G0 = b + 64
	return g
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = Fn3342(m, af, ag, t)
	a = m.M
	if K == 0 {
		g = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	L = 16866112
	u = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	o = Fn5126(m, L, u)
	a = m.M
	if o < u {
		p = u
		goto e
	}
	if o != 0 {
		goto l
	}
	p = 19619644
e:
	m.G0 = d + 16
	g = p
	goto a
g:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 19619644 {
		goto m
	}
	J = 16896318
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911134
	ae = Fn4454(m, ab, 16823403, e)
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
		ak = Fn5127(m, d+8, d+4)
		a = m.M
		p = ak
		goto e
	}
	al = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = al
	goto e
}
func Fn7798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = Fn4626(m, 16910775, l2, 1, 3)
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
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 19619644 {
		goto j
	}
	y = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910775
	Z = Fn4454(m, W, 16823403, e)
	a = m.M
	m.G0 = e + 16
c:
	x = 0
f:
	m.G0 = d + 16
	return x
d:
	if o == 19619644 {
		goto l
	}
	O = o
m:
	P = Fn3415(m, h, O, v)
	a = m.M
	if P == 0 {
		x = z
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = 16866112
	w = 0
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	p = Fn5126(m, Q, w)
	a = m.M
	if p < w {
		q = w
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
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
		o = 19619644
		goto d
	}
	A = 19619644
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
	b = Fn3380(m, i, d+12)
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
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ai, 16842662)
	a = m.M
	goto c
p:
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 19619644 {
		goto s
	}
	N = 16896318
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910775
	an = Fn4454(m, ak, 16823403, f)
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
		as = Fn5127(m, c+8, c+4)
		a = m.M
		q = as
		goto e
	}
	at = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = at
	goto e
}
func Fn7819(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[7]))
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
	T = *(*int32)(unsafe.Add(a, _consts[25]))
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
	k = Fn7819(m, l0, d)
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
	Y = Fn7834(m, l0, z, y)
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
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[158]))
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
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
	af = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn7826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, I, J, l, n, h, f, c, i, o, p, q, r, s, t, u int32
	var v, j, w, x, y, b, K, L, N, O, P, Q, R, z, A, B int32
	var C, D, E, F, G, S, T, d, e, k, H int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(uint32(l1) < uint32(g)) {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[26]))
		Fn4467(m, J, 16906302)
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
func Fn7858(m *base.Module, l0 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[159]))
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
	z = 16896318
	A = Fn9540(m, z)
	a = m.M
	if -1 < A {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, ae, 16876201)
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
	Fn2323(m, b)
	a = m.M
	c = y
	goto a
g:
	o = Fn5319(m)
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
	af = Fn3308(m, z, A, 1, B, B)
	a = m.M
	C = af
	goto i
m:
	O = l0 + 32
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = Fn2334(m, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = Fn4477(m)
	a = m.M
	P = Fn5319(m)
	a = m.M
	if P == 0 {
		goto b
	}
	h = Fn1956(m, P, 19698520)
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
	D = Fn1956(m, o, 19698520)
	a = m.M
	if D != 0 {
		j = D
		goto q
	}
	p = -1
	ag = Fn4469(m)
	a = m.M
	if ag != 0 {
		g = p
		goto c
	}
	E = 0
	q = Fn1692(m, E)
	a = m.M
	if q == E {
		g = p
		goto c
	}
	ah = Fn1960(m, o, 19698520, q)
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
	ak = Fn1701(m, j, n)
	a = m.M
	g = ak >> 31
c:
	t = g
	goto l
n:
	J = 17000612
	K = Fn9540(m, J)
	a = m.M
	if -1 < K {
		goto t
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, am, 16876201)
	a = m.M
	N = al
u:
	e = N
	goto e
t:
	L = 0
	an = Fn3308(m, J, K, 1, L, L)
	a = m.M
	N = an
	goto u
v:
	e = ap
	goto e
b:
	Fn4456(m, ar)
	a = m.M
	goto v
p:
	aw = Fn1707(m, h, k+-1, k, 0)
	a = m.M
	goto b
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	U = Fn9547(m, T, 46)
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
	Fn3245(m, W)
	a = m.M
	az = Fn3325(m, W, 17017181, d)
	a = m.M
	if -1 < az {
		goto y
	}
	Fn3249(m, f+12)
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
	Fn2323(m, e)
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
	aA = Fn3264(m, f+12)
	a = m.M
	l = aA
	goto z
}
func Fn7942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = Fn4625(m, l2, l3, i, l4, 19906092, s, s, i, i, b+60)
	a = m.M
	if t == i {
		d = o
		goto a
	}
	u = t
g:
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = Fn524(m, O, b+16, v)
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
	Fn4467(m, R, 16902160)
	a = m.M
	d = Q
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if al == 0 {
		goto i
	}
	Fn519(m, b+16)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16877087
		W = Fn4454(m, V, 16834061, b)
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
	Y = Fn4657(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	p = Fn9189(m, w, X, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4658(m, Y)
	a = m.M
	if -1 < p {
		goto f
	}
	if A != 27 {
		goto f
	}
	aa = Fn7545(m)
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
	Fn2323(m, j)
	a = m.M
c:
	d = 19619644
	goto a
m:
	if 1029 < uint32(c+5) {
		goto n
	}
	g = c<<4 + 19674560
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
	ab = *(*int32)(unsafe.Add(a, _consts[111]))
	ac = Fn4497(m, ab)
	a = m.M
	B = A
	goto k
n:
	if 2147483646 < uint32(c+1073741823) {
		goto o
	}
	ag = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	if l == ag {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = ai + -1
	Fn2386(m, l)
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
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto r
	}
	ak = Fn4493(m)
	a = m.M
	g = 0
	goto b
p:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		aj = Fn4493(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = G + 1
s:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	n = f
	goto q
r:
	J = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = K + 1
t:
	Fn2386(m, e)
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
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = Fn4626(m, 16896780, l2, E, 1)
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
	if F == 19619644 {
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
	ao = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = Fn507(m, F, ao)
	a = m.M
	if Q != -1 {
		goto o
	}
	ap = Fn4469(m)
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
	Fn4467(m, aw, 16996673)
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
	at = Fn4454(m, as, 17024217, y)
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
	aH = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, aH, 16883995)
	a = m.M
	n = aG
d:
	j = n
	goto b
g:
	j = 19690960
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
		n = aI*24 + 19690980
		goto d
	}
E:
	if b == 0 {
		n = 19690960
		goto d
	}
	if !(uint32(b) < 2147483631) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[27]))
		Fn4467(m, aK, 16905618)
		a = m.M
		n = aJ
		goto d
	}
	i = Fn2589(m, b+17)
	a = m.M
	if i == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19575216
	ah = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = ah + 1
G:
	Fn2386(m, i)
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
	ai = Fn4493(m)
	a = m.M
	if ai != 0 {
		x = ai
		goto H
	}
	L = 0
	goto i
}
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = 19665168 + t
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
	Fn2323(m, b)
	a = m.M
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ag, 16816633)
	a = m.M
	g = af
	goto b
g:
	t = 54380
	goto h
j:
	e = Fn2349(m, l0, u)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
d:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4466(m, k, V, 16896653)
	a = m.M
	b = U
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	W = Fn2373(m, e)
	a = m.M
	if W != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn4459(m, k, aa, 16904163, h)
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
	Fn2323(m, e)
	a = m.M
	b = l
	goto a
n:
	ac = Fn910(m, k, e, 16866201, w)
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
	ai = Fn4454(m, ah, 16928655, d)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
f:
	if 1029 < uint32(c+5) {
		goto r
	}
	j = c<<4 + 19674560
c:
	g = j
	goto b
r:
	if 2147483646 < uint32(c+1073741823) {
		goto s
	}
	ak = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	if o == ak {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = am + -1
	Fn2386(m, o)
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
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto v
	}
	ao = Fn4493(m)
	a = m.M
	j = 0
	goto c
t:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		an = Fn4493(m)
		a = m.M
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = I + 1
w:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto u
v:
	L = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = N + 1
x:
	Fn2386(m, f)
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
func Fn8014(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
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
	c = base.I32_wrap_i64(l1)<<4 + 19674560
c:
	if c == 0 {
		f = l
		goto a
	}
	j = Fn1784(m, l2)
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
	Fn2323(m, c)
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
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	if p == ao {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31]))) = aq + -1
	Fn2386(m, p)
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
	r = Fn1781(m, y)
	a = m.M
	if r != 0 {
		goto s
	}
	c = 0
	goto c
o:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		ar = Fn4493(m)
		a = m.M
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = E + 1
t:
	Fn2386(m, i)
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
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if J == K {
		goto v
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J | P
	aw = Fn2368(m, s, d+12, 19720692, d+8)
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
	Fn2323(m, k)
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
	Fn2323(m, t)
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
	Fn2323(m, c)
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
	Fn2323(m, j)
	a = m.M
h:
	if b == 0 {
		f = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = m.G0
	w = aC - 16
	m.G0 = w
	h = Fn509(m, b)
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
	Fn2323(m, b)
	a = m.M
i:
	D = -1
	if D < g {
		goto y
	}
	af = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aM = *(*int32)(unsafe.Add(a, _consts[111]))
	aN = Fn4454(m, aM, 16922022, e)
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
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4466(m, s, av, 16896653)
	a = m.M
	b = au
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	S = -2
	B = Fn922(m, s, az&S, k&S, N)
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
	Fn2323(m, u)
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
	Fn2323(m, v)
	a = m.M
	b = B
	goto b
x:
	al = Fn1813(m, h)
	a = m.M
	if al != -1 {
		n = al
		goto k
	}
	aa = Fn4469(m)
	a = m.M
	if aa == 0 {
		goto e
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	aF = Fn4470(m, aa, aE)
	a = m.M
	if aF == aD {
		goto e
	}
	Fn4479(m)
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
	Fn2323(m, h)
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
	aJ = Fn4454(m, Z, 16846618, w)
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
func Fn8044(m *base.Module, l0 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	o = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if F == g {
	} else {
		Fn3649(m, l0)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn4626(m, 16891252, l2, i, 1)
	a = m.M
	if v == i {
		b = i
		goto a
	}
c:
	if 1 <= l2 {
		goto d
	}
	l = 19619644
e:
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n < x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, y, 16798682)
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
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, B, 16930704)
		a = m.M
		b = A
		goto a
	}
	e = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	g = Fn920(m, 19712252, f+12, -2147483647, e)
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j < D {
		goto i
	}
	Fn4467(m, q, 16798682)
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
	Fn2323(m, g)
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
	k = Fn920(m, 19723316, d+8, -2147483646, 0)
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
	Fn2323(m, c)
	a = m.M
	b = k
	goto a
i:
	Fn4467(m, q, 16930704)
	a = m.M
	b = j
	goto a
}
func Fn8147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = Fn4626(m, 16932780, l2, w, 1)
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
	if x == 19619644 {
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
	aA = *(*int32)(unsafe.Add(a, _consts[27]))
	L = Fn507(m, x, aA)
	a = m.M
	if L != -1 {
		goto q
	}
	aB = Fn4469(m)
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
	Fn4467(m, aI, 16798682)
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
	aF = Fn4454(m, aE, 17024217, q)
	a = m.M
	r = aD
	goto e
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aJ != 0 {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aL, 16902160)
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
	c = Fn3265(m, aO)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	if c == u {
		h = u
		goto b
	}
	A = Fn3246(m, 0)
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
	Fn2323(m, c)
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
	d = Fn3265(m, aS)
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
	D = Fn2581(m, aU, l<<2)
	a = m.M
	if D != 0 {
		goto B
	}
	aV = Fn4493(m)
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
	Fn2323(m, d)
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
	Fn4467(m, a0, 16884468)
	a = m.M
	f = aZ
c:
	g = f
	goto a
b:
	B = h
	goto i
z:
	aP = Fn3255(m, A, c)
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
	Fn2323(m, c)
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
	aX = Fn3321(m, d, ag, v, 0)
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
	Fn2323(m, d)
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
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, aW, 16905793)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, a7, 16921526)
	a = m.M
	H = a6
n:
	f = H
	goto c
N:
	a5 = Fn3318(m, i, b)
	a = m.M
	f = a5
	goto c
M:
	a4 = Fn3317(m, i, b)
	a = m.M
	f = a4
	goto c
L:
	switch b {
	case 0:
		H = 19697544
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
	j = Fn3297(m, b, G)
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
	ap = ao*24 + 19724404
V:
	f = ap
	goto c
U:
	ap = ao<<5 + 19723380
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
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, T, g, U, n, V, t, u, o, v, w, W, p, X, x, Y int32
	var Z, aa, ab, q, ac, y, z, ad, ae, af, h, A, ag, ah, ai, aj int32
	var ak, i, B, C, al, am, b, j, D, k, l, an, ao, E, c, F int32
	var G, H, I, r, J, ap, K, aq, d, L, N, ar, e, O, P, Q int32
	var R, S, f int32
	_, _ = ab, ak
	s = 19911964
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
	ab = Fn4454(m, aa, 16899538, g)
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
	al = Fn4626(m, 16902639, B, C, C)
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
	if ag == 19611248 {
		goto m
	}
	Fn4503(m, 16938006, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16902639
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn4454(m, aj, 16804505, h)
	a = m.M
	i = ai
	goto c
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	b = Fn591(m, am)
	a = m.M
	if b == 0 {
		return 0
	}
	j = 0
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if l == D {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = ao + -1
	Fn2386(m, l)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
	a = m.M
	return 0
s:
	d = D
	goto p
n:
	E = Fn4588(m, 19608672)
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
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn4625(m, j, c, l2, e, 19914040, 1, 2, e, e, i+8)
	a = m.M
	if t == e {
		d = e
		goto a
	}
	l = t
	u = k
g:
	if u == 1 {
		g = 19619644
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
	w = Fn591(m, I)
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
	Fn2323(m, b)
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
	z = 19911964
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
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4454(m, S, 16899538, h)
	a = m.M
	s = R
d:
	m.G0 = h + 16
	U = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = U
	d = b
	goto a
}
func Fn8343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn4467(m, z, 16803703)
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
	d = 16893528
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, d, b)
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
	Fn4467(m, I, 16876874)
	a = m.M
	return H
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if c != 0 {
		e = c
		goto e
	}
	d = 16899772
	goto d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = 0
		return 19619644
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
	Fn2582(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = K
g:
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = n
	o = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Fn8296(m, i, L+44)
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
	Q = Fn8292(m, J, P, i, p)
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
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = Fn4626(m, 16905166, l2, 1, 2)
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
	S = Fn1789(m, Q, i+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T == 0 {
		j = S
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, U, 16788227)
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
	if f == 19619644 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 == 0 {
		goto k
	}
	b = Fn3380(m, f, h+12)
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
	Fn4467(m, af, 16842662)
	a = m.M
l:
	c = 0
	goto a
e:
	K = 0
	s = Fn9404(m, j, K)
	a = m.M
	if s != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 19619052 {
		goto f
	}
	as = Fn2866(m, L, 19619052)
	a = m.M
	if as != 0 {
		goto f
	}
	at = Fn4492(m)
	a = m.M
	N = 0
q:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn4467(m, av, 16929310)
	a = m.M
	c = K
	goto a
o:
	r = Fn9404(m, j, b)
	a = m.M
	if r != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I == 19619052 {
		goto g
	}
	al = Fn2866(m, I, 19619052)
	a = m.M
	if al != 0 {
		goto g
	}
	am = Fn4492(m)
	a = m.M
	J = 0
s:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn4467(m, ao, 16876947)
	a = m.M
	c = 0
	goto a
k:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 19619644 {
		goto t
	}
	H = 16896318
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(d))) = 16905166
	ak = Fn4454(m, ah, 16823403, d)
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
	ap = Fn9540(m, r)
	a = m.M
	aq = Fn3293(m, 0)
	a = m.M
	ar = Fn3371(m, r, ap, aq, 1)
	a = m.M
	c = ar
	goto a
g:
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = an
	goto s
p:
	aw = Fn9540(m, s)
	a = m.M
	ax = Fn3293(m, 0)
	a = m.M
	ay = Fn3371(m, s, aw, ax, 1)
	a = m.M
	c = ay
	goto a
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = au
	goto q
}
func Fn8680(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, W, 16900702)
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
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	q = Fn3334(m, Z, B)
	a = m.M
	if q != 0 {
		goto l
	}
	o = 0
	p = B
b:
	Fn2578(m, p)
	a = m.M
	Q = o
	goto k
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Y = Fn4600(m, l1, l1+16, X, 16947242, i+12, 0)
	a = m.M
	A = Y
	goto i
l:
	C = Fn2583(m, q)
	a = m.M
	Fn2582(m, q)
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
	ab = Fn5825(m, b, c+E, r, r, 1, r, 2)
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
	ag = Fn3305(m, b, -1)
	a = m.M
	o = ag
	p = b
	goto b
c:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = Fn1228(m, av)
	a = m.M
	P = 0
	o = P
	p = P
	goto b
e:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn4467(m, au, 16930868)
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
	Fn2578(m, b)
	a = m.M
	ai = Fn2583(m, d+16)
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
	j = Fn9276(m, s, c+16, 4096)
	a = m.M
	Fn2578(m, s)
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
	ac = Fn5822(m, G, c+4124, c+12, t, t, 2)
	a = m.M
	if ac != 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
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
		Fn2578(m, k)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[2])) = 28
		g = -1
		goto a
	}
	ae = Fn9557(m, d+E, k, F)
	a = m.M
	Fn2578(m, k)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = af
	goto a
q:
	aj = Fn9555(m, b)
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
	al = Fn9555(m, b)
	a = m.M
	am = Fn9555(m, v)
	a = m.M
	n = al + am + 1
	e = Fn2575(m, n<<2+4)
	a = m.M
	if e == 0 {
		goto f
	}
	f = Fn9555(m, b)
	a = m.M
	an = Fn9555(m, v)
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
	ao = Fn9554(m, e, b)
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
	aq = Fn9554(m, K, v)
	a = m.M
	x = e
A:
	if x != 0 {
		goto B
	}
	N = 0
C:
	Fn2578(m, b)
	a = m.M
	h = N
	goto r
B:
	ar = m.G0
	L = 16
	y = ar - L
	m.G0 = y
	as = Fn5853(m, x, -1, y+12)
	a = m.M
	m.G0 = y + L
	N = as
	goto C
f:
	x = 0
	goto A
d:
	Fn2578(m, e)
	a = m.M
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e+J))) = 47
	w = f + 1
	goto g
	goto e
}
func Fn8706(m *base.Module, l0 int32) int32 {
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
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	f = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4494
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
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+g<<1, l3, 19544786)
	a = m.M
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4490
		return 11
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+j<<1, l3, 19544793)
	a = m.M
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4491
		return 33
	}
	d = l4 + 64
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l4 + 24
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+n<<1, l3, 19544801)
	a = m.M
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4492
		return 39
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+q<<1, l3, 19544809)
	a = m.M
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4493
	return 17
}
func Fn9424(m *base.Module, l0 float64) float64 {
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
	f = Fn9423(m, b, l0)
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
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 19951728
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 25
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
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	if l != 0 {
		o = l
		goto n
	}
	n = 19950300
	*(*int32)(unsafe.Add(a, _consts[162])) = n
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
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[163])))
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
func Fn9462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, d, w, l, x, ai, i, n, aj, y, z, A, o, B, p, C int32
	var D, j, E, ak, F, G, al, b, q, H, I, am, J, an, r, s int32
	var K, L, ao, N, O, ap, f, P, aq, Q, ar, as, e, R, k, at int32
	var S, c, au, g, T, av, U, V, W, aw, h, X, Y, ax, ay, t int32
	var az, Z, aa, u, v int32
	var ab, ac, ad, ae, af, ag int64
	ah = m.G0
	d = ah - 32
	m.G0 = d
	w = 16938844
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	x = 4
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if ai == l&255 {
		B = w
		p = x
		goto i
	}
	i = w
	n = x
j:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	y = aj ^ l&255*16843009
	z = -2139062144
	if (16843008-y|y)&z != z {
		C = i
		D = n
		goto k
	}
	A = i + 4
	o = n + -4
	if 3 < uint32(o) {
		i = A
		n = o
		goto j
	}
	B = A
	p = o
i:
	if p == 0 {
		goto f
	}
	C = B
	D = p
k:
	j = C
	E = D
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak != l&255 {
		goto m
	}
	G = j
n:
	if G != 0 {
		goto o
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	v = al
g:
	m.G0 = d + 32
	return v
o:
	b = Fn9578(m, 1160)
	a = m.M
	if b != 0 {
		goto p
	}
	v = 0
	goto g
f:
	G = 0
	goto n
m:
	F = E + -1
	if F != 0 {
		j = j + 1
		E = F
		goto l
	}
	goto f
p:
	q = 0
	base.MemoryFill(m, b, q, int32(128))
	H = 43
	I = Fn9533(m, l1, H)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == H {
		goto q
	}
	J = q
r:
	if J != 0 {
		s = q
		goto s
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an == 114 {
		goto t
	}
	r = 4
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
s:
	K = 101
	L = Fn9533(m, l1, K)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ao == K {
		goto v
	}
	N = 0
w:
	if N == 0 {
		goto x
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	ap = m.G0
	f = ap - 32
	m.G0 = f
	switch O {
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
	m.G0 = f + 32
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ar != 97 {
		W = s
		goto B
	}
	as = m.G0
	e = as - 32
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
d:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	au = m.G0
	g = au - 32
	m.G0 = g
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
	m.G0 = g + 32
G:
	V = s | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = V
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
	if W&8 != 0 {
		goto h
	}
	aw = m.G0
	h = aw - 32
	m.G0 = h
	X = Fn9199(m, l0, h+8)
	a = m.M
	if X != 0 {
		t = X
		goto e
	}
	Y = 59
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 2 {
		t = Y
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ay&36 != 0 {
		t = Y
		goto e
	}
	Z = 1
K:
	m.G0 = h + 32
	if Z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4602
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4604
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4605
	aa = Fn9504(m)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	if u == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = b
L:
	*(*int32)(unsafe.Add(a, uint32(aa))) = b
	Fn9505(m)
	a = m.M
	v = b
	goto g
q:
	J = I
	goto r
t:
	r = 8
	goto u
v:
	N = L
	goto w
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 58
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	aq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = Fn9200(m, l0, aq&4095)
	a = m.M
	if Q != 0 {
		goto M
	}
	goto a
y:
	P = Fn9199(m, l0, f+8)
	a = m.M
	if P != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = P
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ac = ab & 64
	if ab&16386 == 0 {
		goto N
	}
	if ac == 0 {
		goto a
	}
	goto a
N:
	if ac == 0 {
		goto a
	}
	goto a
M:
	*(*int32)(unsafe.Add(a, _consts[2])) = Q
	goto a
F:
	*(*int32)(unsafe.Add(a, _consts[2])) = 58
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	at = *(*int32)(unsafe.Add(a, 0))
	S = Fn9200(m, l0, at&4095)
	a = m.M
	if S != 0 {
		goto O
	}
	c = 0
	goto c
D:
	R = Fn9199(m, l0, e+8)
	a = m.M
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	goto d
C:
	c = 0
	goto c
P:
	ad = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ae = ad & 64
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ad&16386 == 0 {
		goto Q
	}
	if ae == 0 {
		goto R
	}
	c = k | 335544320
	goto c
Q:
	if ae == 0 {
		goto S
	}
	c = k | 268435456
	goto c
R:
	c = k | 67108864
	goto c
S:
	c = k | 134217728
	goto c
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = S
	goto d
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 58
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 4
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	U = Fn9200(m, l0, av&4095)
	a = m.M
	if U != 0 {
		goto T
	}
	goto b
H:
	T = Fn9199(m, l0, g+8)
	a = m.M
	if T != 0 {
		*(*int32)(unsafe.Add(a, _consts[2])) = T
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ag = af & 64
	if af&16386 == 0 {
		goto U
	}
	if ag == 0 {
		goto b
	}
	goto b
U:
	if ag == 0 {
		goto b
	}
	goto b
T:
	*(*int32)(unsafe.Add(a, _consts[2])) = U
	goto b
e:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	Z = az
	goto K
}
func Fn9475(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[165]))
	if ak == E {
		p = E
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[165]))
	am = Fn9475(m, al)
	a = m.M
	p = am
h:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[166]))
	if ao == an {
		q = p
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, _consts[166]))
	aq = Fn9475(m, ap)
	a = m.M
	q = aq | p
i:
	F = *(*int32)(unsafe.Add(a, _consts[167]))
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
	ay = Fn9475(m, b)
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
	Fn9345(m, w, R, R)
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
	at = *(*int32)(unsafe.Add(a, _consts[96]))
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 19951440 {
		goto t
	}
	av = Fn9334(m, 19951440)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn9346(m, c, N, 1)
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
	aB = *(*int32)(unsafe.Add(a, _consts[96]))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aB == 19951440 {
		goto F
	}
	aD = Fn9334(m, 19951440)
	a = m.M
F:
	x = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn9346(m, d, aa, 1)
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
	Fn9345(m, C, ai, ai)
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
func Fn9535(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, d, N, k, O, av, P, Q, R, aw, l, C, ax, ay, n, D int32
	var az, S, T, U, V, W, o, X, aA, Y, aB, p, E, aC, aD, q int32
	var F, aE int32
	var c, b, aF, aG, aH, Z, aa, ab, aI, aJ, r, G, aK, aL, aM, aN float64
	var aO, ac, aP, ad, f, aQ, t, u, aR, aS, aT, aU, g, aV, v, w float64
	var aW, aX, aY, aZ, h, ae, a0, af, a1, ag, ah, ai, a2, a3, a4, a5 float64
	var a6, a7, aj, ak, al, a8, a9, s, H, ba, bb, bc, bd, be, am, bf float64
	var an, e, bg, x, y, bh, bi, bj, bk, i, bl, z, A, bm, bn, bo float64
	var bp, j float64
	var ao, I, J, bq, ap, B, aq, ar, as, K, L, br, at int64
	_, _ = av, aA
	au = m.G0
	d = au - 48
	m.G0 = d
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ao = base.I64_reinterpret_f64(b)
	N = base.I32_wrap_i64(int64(uint64(ao)>>32)) & 2147483647
	if N|base.I32_wrap_i64(ao) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = b
	I = base.I64_reinterpret_f64(c)
	k = base.I32_wrap_i64(int64(uint64(I)>>52)) & 2047
	if 63 <= uint32(k+-969) {
		goto i
	}
	O = k
j:
	av = 0
	aH = *(*float64)(unsafe.Add(a, _consts[35]))
	Z = *(*float64)(unsafe.Add(a, _consts[36]))
	aa = base.F64_add(base.F64_mul(c, aH), Z)
	ab = base.F64_sub(aa, Z)
	aI = *(*float64)(unsafe.Add(a, _consts[37]))
	aJ = *(*float64)(unsafe.Add(a, _consts[38]))
	r = base.F64_add(base.F64_mul(ab, aI), base.F64_add(base.F64_mul(ab, aJ), c))
	G = base.F64_mul(r, r)
	aK = *(*float64)(unsafe.Add(a, _consts[39]))
	aL = *(*float64)(unsafe.Add(a, _consts[40]))
	aM = *(*float64)(unsafe.Add(a, _consts[41]))
	aN = *(*float64)(unsafe.Add(a, _consts[42]))
	J = base.I64_reinterpret_f64(aa)
	P = base.I32_wrap_i64(J) << 4 & 2032
	aO = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	ac = base.F64_add(base.F64_mul(base.F64_mul(G, G), base.F64_add(base.F64_mul(r, aK), aL)), base.F64_add(base.F64_mul(G, base.F64_add(base.F64_mul(r, aM), aN)), base.F64_add(aO, r)))
	bq = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	ap = bq + J<<45
	if O != 0 {
		goto k
	}
	aP = Fn9429(m, ac, ap, J)
	a = m.M
	f = aP
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
b:
	m.G0 = d + 48
	return
h:
	B = base.I64_reinterpret_f64(c)
	Q = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	R = base.I32_wrap_i64(B)
	if Q|R != 0 {
		goto l
	}
	aw = m.G0
	l = aw - 16
	m.G0 = l
	C = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(C) {
		goto m
	}
	if uint32(C) < 1045430272 {
		g = b
		goto c
	}
	aQ = Fn9418(m, b, float64(0), 0)
	a = m.M
	g = aQ
c:
	m.G0 = l + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = g
	ay = m.G0
	n = ay - 16
	m.G0 = n
	D = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(D) {
		goto n
	}
	if uint32(D) < 1044816030 {
		h = float64(1)
		goto d
	}
	aV = Fn9415(m, b, float64(0))
	a = m.M
	h = aV
d:
	m.G0 = n + 16
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	goto b
i:
	if !(969 <= uint32(k)) {
		f = float64(1)
		goto a
	}
	if uint32(k) < 1033 {
		O = 0
		goto j
	}
	if I == -4503599627370496 {
		f = float64(0)
		goto a
	}
	if k == 2047 {
		f = base.F64_add(c, float64(1))
		goto a
	}
	if !(-1 < I) {
		aF = Fn9426(m, 0)
		a = m.M
		f = aF
		goto a
	}
	aG = Fn9427(m, 0)
	a = m.M
	f = aG
	goto a
k:
	ad = base.F64_reinterpret_i64(ap)
	f = base.F64_add(base.F64_mul(ad, ac), ad)
	goto a
l:
	if uint32(N) < 2146435072 {
		goto o
	}
	if R != 0 {
		goto p
	}
	if Q == 2146435072 {
		goto q
	}
p:
	ae = base.F64_sub(b, b)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
	goto b
m:
	if !(uint32(C) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	ax = Fn9417(m, b, l)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(l)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	switch ax & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	aR = Fn9418(m, u, t, 1)
	a = m.M
	g = aR
	goto c
t:
	aU = Fn9415(m, u, t)
	a = m.M
	g = base.F64_neg(aU)
	goto c
s:
	aT = Fn9418(m, u, t, 1)
	a = m.M
	g = base.F64_neg(aT)
	goto c
r:
	aS = Fn9415(m, u, t)
	a = m.M
	g = aS
	goto c
n:
	if !(uint32(D) < 2146435072) {
		h = base.F64_sub(b, b)
		goto d
	}
	az = Fn9417(m, b, n)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(n)+8))
	w = *(*float64)(unsafe.Add(a, uint32(n)))
	switch az & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aW = Fn9415(m, w, v)
	a = m.M
	h = aW
	goto d
w:
	aZ = Fn9418(m, w, v, 1)
	a = m.M
	h = aZ
	goto d
v:
	aY = Fn9415(m, w, v)
	a = m.M
	h = base.F64_neg(aY)
	goto d
u:
	aX = Fn9418(m, w, v, 1)
	a = m.M
	h = base.F64_neg(aX)
	goto d
o:
	if 4656032311672831 < uint64(B+-4649454526309335040) {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = b
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(d))) = c
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = b
	S = d + 32
	a0 = Fn9428(m, base.F64_add(c, float64(-1246.9717778273416)))
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a1 = Fn9451(m, af)
	a = m.M
	ar = base.I64_reinterpret_f64(a0)
	ag = base.F64_reinterpret_i64(ar&4503599627370495 | 9214364837600034816)
	T = base.I32_wrap_i64(int64(uint64(ar)>>52)) + -247
	U = base.I32_div_s(T, int32(2))
	V = 20
	W = 1072693248
	as = 32
	ah = base.F64_reinterpret_i64(base.I64_extend_i32_u(U<<(uint(V)%32)+W) << (uint(as) % 64))
	ai = base.F64_reinterpret_i64(base.I64_extend_i32_u((T-U)<<(uint(V)%32)+W) << (uint(as) % 64))
	*(*float64)(unsafe.Add(a, uint32(S)+8)) = base.F64_mul(base.F64_mul(base.F64_mul(a1, ag), ah), ai)
	a2 = Fn9419(m, af)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_mul(base.F64_mul(base.F64_mul(a2, ag), ah), ai)
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*float64)(unsafe.Add(a, uint32(l0))) = a3
	goto b
q:
	if !(-1 < B) {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
		*(*int64)(unsafe.Add(a, uint32(l0))) = aq
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_sub(b, b)
	goto b
x:
	K = base.I64_reinterpret_f64(c)
	o = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if 63 <= uint32(o+-969) {
		goto y
	}
	X = o
z:
	aA = 0
	a7 = *(*float64)(unsafe.Add(a, _consts[35]))
	aj = *(*float64)(unsafe.Add(a, _consts[36]))
	ak = base.F64_add(base.F64_mul(c, a7), aj)
	al = base.F64_sub(ak, aj)
	a8 = *(*float64)(unsafe.Add(a, _consts[37]))
	a9 = *(*float64)(unsafe.Add(a, _consts[38]))
	s = base.F64_add(base.F64_mul(al, a8), base.F64_add(base.F64_mul(al, a9), c))
	H = base.F64_mul(s, s)
	ba = *(*float64)(unsafe.Add(a, _consts[39]))
	bb = *(*float64)(unsafe.Add(a, _consts[40]))
	bc = *(*float64)(unsafe.Add(a, _consts[41]))
	bd = *(*float64)(unsafe.Add(a, _consts[42]))
	L = base.I64_reinterpret_f64(ak)
	Y = base.I32_wrap_i64(L) << 4 & 2032
	be = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	am = base.F64_add(base.F64_mul(base.F64_mul(H, H), base.F64_add(base.F64_mul(s, ba), bb)), base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(s, bc), bd)), base.F64_add(be, s)))
	br = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	at = br + L<<45
	if X != 0 {
		goto A
	}
	bf = Fn9429(m, am, at, L)
	a = m.M
	e = bf
e:
	aB = m.G0
	p = aB - 16
	m.G0 = p
	E = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(E) {
		goto B
	}
	if uint32(E) < 1045430272 {
		i = b
		goto f
	}
	bg = Fn9418(m, b, float64(0), 0)
	a = m.M
	i = bg
f:
	m.G0 = p + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(e, i)
	aD = m.G0
	q = aD - 16
	m.G0 = q
	F = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(F) {
		goto C
	}
	if uint32(F) < 1044816030 {
		j = float64(1)
		goto g
	}
	bl = Fn9415(m, b, float64(0))
	a = m.M
	j = bl
g:
	m.G0 = q + 16
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(e, j)
	goto b
y:
	if !(969 <= uint32(o)) {
		e = float64(1)
		goto e
	}
	if uint32(o) < 1033 {
		X = 0
		goto z
	}
	if K == -4503599627370496 {
		e = float64(0)
		goto e
	}
	if o == 2047 {
		e = base.F64_add(c, float64(1))
		goto e
	}
	if !(-1 < K) {
		a5 = Fn9426(m, 0)
		a = m.M
		e = a5
		goto e
	}
	a6 = Fn9427(m, 0)
	a = m.M
	e = a6
	goto e
A:
	an = base.F64_reinterpret_i64(at)
	e = base.F64_add(base.F64_mul(an, am), an)
	goto e
B:
	if !(uint32(E) < 2146435072) {
		i = base.F64_sub(b, b)
		goto f
	}
	aC = Fn9417(m, b, p)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(p)+8))
	y = *(*float64)(unsafe.Add(a, uint32(p)))
	switch aC & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	bh = Fn9418(m, y, x, 1)
	a = m.M
	i = bh
	goto f
F:
	bk = Fn9415(m, y, x)
	a = m.M
	i = base.F64_neg(bk)
	goto f
E:
	bj = Fn9418(m, y, x, 1)
	a = m.M
	i = base.F64_neg(bj)
	goto f
D:
	bi = Fn9415(m, y, x)
	a = m.M
	i = bi
	goto f
C:
	if !(uint32(F) < 2146435072) {
		j = base.F64_sub(b, b)
		goto g
	}
	aE = Fn9417(m, b, q)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(q)+8))
	A = *(*float64)(unsafe.Add(a, uint32(q)))
	switch aE & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	bm = Fn9415(m, A, z)
	a = m.M
	j = bm
	goto g
I:
	bp = Fn9418(m, A, z, 1)
	a = m.M
	j = bp
	goto g
H:
	bo = Fn9415(m, A, z)
	a = m.M
	j = base.F64_neg(bo)
	goto g
G:
	bn = Fn9418(m, A, z, 1)
	a = m.M
	j = base.F64_neg(bn)
	goto g
}
