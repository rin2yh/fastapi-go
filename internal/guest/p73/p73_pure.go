//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72"
	"math"
	"unsafe"
)

func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aR, e, q, o, D, E, F, G, H, h, I, J, aS, aT, K, aU int32
	var aV, L, aW, aX, N, aY, aZ, O, r, s, P, Q, t, R, S, a0 int32
	var a1, T, U, V, d, u, a2, a3, W, v, X, a4, a5, a6, a7, a8 int32
	var Y, a9, ba, bb, w, l, Z, aa, bc, bd, ab, be, bf, ac, ad, ae int32
	var i, af, ag, bg, bh, ah, bi, bj, ai, bk, bl, aj, bm, bn, ak, x int32
	var y, al, am, z, an, ao, bo, bp, ap, aq, ar, j, f, bq, br, as int32
	var bs, k, at, bt, bu, g, au, av, aw, bv, ax, bw, bx, by, ay, bz int32
	var bA, az, bB, bC, aA, bD, aB, aC, bE, aD, bF, aE, p, aF, aG, A int32
	var aH, aI, aJ, c, aK, b, B, bG, bH, aL, bI, aM, bJ, C, aN, aO int32
	var aP, aQ, bK, n int32
	_, _ = br, bK
	aR = m.G0
	e = aR - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if l1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < 1 {
		goto d
	}
	D = o & 3
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	G = 0
	if uint32(o) < uint32(E) {
		P = G
		Q = G
		goto h
	}
	H = 0
	h = F
	I = H
	J = H
i:
	aS = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 52 {
		goto j
	}
	K = 1
k:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 52 {
		goto l
	}
	L = 1
m:
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 52 {
		goto n
	}
	N = 1
o:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 52 {
		goto p
	}
	O = 1
q:
	r = K + (L + (N + (O + I)))
	s = J + 4
	if o&2147483644 != s {
		h = h + 16
		I = r
		J = s
		goto i
	}
	if D == 0 {
		d = r
		goto r
	}
	P = r
	Q = s
h:
	t = F + Q<<2
	R = D
	S = P
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 52 {
		goto t
	}
	T = 1
u:
	U = T + S
	V = R + -1
	if V != 0 {
		t = t + 4
		R = V
		S = U
		goto s
	}
	d = U
r:
	if d != 0 {
		goto v
	}
d:
	u = 0
	a2 = Fn3169(m, q, 16966529)
	a = m.M
	if a2 != 0 {
		c = u
		goto a
	}
	if l4 != 0 {
		goto w
	}
	if l3 == 0 {
		c = u
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a3 < 1 {
		c = u
		goto a
	}
	W = l0 + 64
	v = l3 + 8
	X = 0
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn3169(m, a5, 16986831)
	a = m.M
	if a6 != 0 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1]))) = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 | 32
y:
	Y = X + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y < a9 {
		v = v + 4
		X = Y
		goto x
	}
	c = 0
a:
	aK = 0
	b = Fn4698(m, l9, 48)
	a = m.M
	if b == aK {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+16))) = base.B2i32(l4 != aK)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
z:
	n = b
b:
	m.G0 = e + 16
	return n
w:
	B = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aL = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	bI = *(*int32)(unsafe.Add(a, uint32(l4+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	bJ = m.G0
	C = bJ - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	aN = -5
	if aL == aN {
		goto A
	}
	aO = aL + 1
B:
	aP = -5
	if aM == aP {
		goto C
	}
	aQ = aM + 1
D:
	bK = Fn89(m, l0, bG, bH, aO, bI, aQ, 16947356, B)
	a = m.M
	m.G0 = C + 16
	n = B
	goto b
v:
	if l4 != 0 {
		c = d
		goto a
	}
	if d < 1 {
		c = d
		goto a
	}
	ba = Fn3169(m, q, 16781332)
	a = m.M
	if ba != 0 {
		c = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bb != 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(w+l<<2+-4)))
	aa = 20
	bc = *(*int32)(unsafe.Add(a, uint32(Z+aa)))
	bd = *(*int32)(unsafe.Add(a, uint32(l2+aa)))
	if bc != bd {
		goto E
	}
	ab = 24
	be = *(*int32)(unsafe.Add(a, uint32(Z+ab)))
	bf = *(*int32)(unsafe.Add(a, uint32(l2+ab)))
	if be == bf {
		c = d
		goto a
	}
E:
	if 1 <= l {
		goto F
	}
	j = 0
e:
	f = Fn2358(m, j+1)
	a = m.M
	if f != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = Fn1132(m, bq)
	a = m.M
	n = 0
	goto b
j:
	K = 3
	goto k
l:
	L = 3
	goto m
n:
	N = 3
	goto o
p:
	O = 3
	goto q
t:
	T = 3
	goto u
F:
	ac = l & 3
	ad = 0
	if uint32(l) < 4 {
		al = ad
		am = ad
		goto H
	}
	ae = 0
	i = w
	af = ae
	ag = ae
I:
	bg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 52 {
		goto J
	}
	ah = 1
K:
	bi = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 52 {
		goto L
	}
	ai = 1
M:
	bk = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 52 {
		goto N
	}
	aj = 1
O:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn == 52 {
		goto P
	}
	ak = 1
Q:
	x = ah + (ai + (aj + (ak + af)))
	y = ag + 4
	if l&2147483644 != y {
		i = i + 16
		af = x
		ag = y
		goto I
	}
	if ac == 0 {
		j = x
		goto e
	}
	al = x
	am = y
H:
	z = w + am<<2
	an = al
	ao = ac
R:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 52 {
		goto S
	}
	ap = 1
T:
	aq = ap + an
	ar = ao + -1
	if ar != 0 {
		z = z + 4
		an = aq
		ao = ar
		goto R
	}
	j = aq
	goto e
J:
	ah = 3
	goto K
L:
	ai = 3
	goto M
N:
	aj = 3
	goto O
P:
	ak = 3
	goto Q
S:
	ap = 3
	goto T
G:
	if j == 0 {
		goto U
	}
	base.MemoryFill(m, f, int32(46), j)
U:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	bs = m.G0
	k = bs - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	at = k + 12
	Fn2994(m, at)
	a = m.M
	bt = Fn3065(m, at, 16995496, e)
	a = m.M
	if -1 < bt {
		goto V
	}
	Fn2998(m, k+12)
	a = m.M
	g = 0
W:
	m.G0 = k + 48
	Fn2361(m, f)
	a = m.M
	if g == 0 {
		n = as
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au+2284)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bv = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ax = 1
	bw = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bx = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	by = *(*int32)(unsafe.Add(a, uint32(au+2288)))
	ay = 0
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = Fn3419(m, bz, g, av, aw, by, ay)
	a = m.M
	if -1 < bA {
		A = ay
		goto f
	}
	az = 0
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aA == az {
		aB = az
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bD
X:
	aC = -1
	bE = Fn4118(m, aB, bB)
	a = m.M
	if bE == 0 {
		A = aC
		goto f
	}
	aD = 0
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = bF + 88
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	if p == aD {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	Fn4161(m, g, av, aw, bv+ax, bw, bx+ax)
	a = m.M
	A = aC
f:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	aJ = 0
	if A < aJ {
		n = aJ
		goto b
	}
	c = d
	goto a
V:
	bu = Fn3011(m, k+12)
	a = m.M
	g = bu
	goto W
A:
	aO = aN
	goto B
C:
	aQ = aP
	goto D
}
func Fn233(m *base.Module, l0 int32) int32 {
	a := m.M
	var bk, c, Q, R, j, p, S, T, bl, U, V, W, X, bm, bn, Y int32
	var bo, Z, aa, bp, bq, br, ab, bs, bt, ac, k, bu, ad, bv, bw, ae int32
	var v, af, bx, h, by, bz, ag, bA, bB, ah, bC, bD, ai, w, aj, x int32
	var ak, bE, bF, bG, y, bH, al, bI, am, an, z, ao, A, bJ, B, ap int32
	var C, aq, ar, l, as, bK, at, bL, bM, bN, bO, bP, d, au, q, bQ int32
	var av, bR, aw, bS, ax, ay, bT, bU, az, bV, aA, bW, bX, bY, D, bZ int32
	var aB, b0, aC, aD, E, aE, F, b1, G, aF, H, aG, aH, n, aI, b2 int32
	var aJ, b3, b4, b5, b6, b7, e, aK, r, b8, aL, b9, aM, ca, aN, aO int32
	var cb, cc, aP, cd, aQ, ce, cf, cg, I, ch, aR, ci, aS, aT, J, aU int32
	var K, cj, L, aV, N, aW, aX, o, aY, ck, aZ, cl, cm, cn, co, cp int32
	var f, a0, s, cq, a1, cr, a2, cs, a3, a4, ct, cu, a5, cv, a6, a7 int32
	var cw, cx, t, cy, u, cz, cA, cB, cC, a8, cD, cE, a9, cF, ba, O int32
	var bb, cG, cH, cI, P, cJ, cK, cL, bc, g, bd, cM, be, cN, cO, i int32
	var bf, cP, bg, cQ, bh, cR, bi, cS, cT, bj, cU, cV, b int32
	bk = m.G0
	c = bk - 16
	m.G0 = c
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if j != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn == 0 {
		goto v
	}
	Y = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo + -1
	b = 0
a:
	m.G0 = c + 16
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bm, 16915269)
	a = m.M
	goto f
u:
	p = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(j+788)))
	T = 8192
	if uint32(S+T) < uint32(p) {
		X = 0
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if bl != 0 {
		V = 1
		W = S
		goto x
	}
	Fn3722(m, j)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j+788)))
	V = base.B2i32(uint32(p) <= uint32(U+T))
	W = U
x:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(p))
w:
	m.G0 = p
	if X == 0 {
		goto f
	}
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Z = 12
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	if aa != bp {
		ab = aa
		goto y
	}
	bq = Fn64(m, l0)
	a = m.M
	if bq < 0 {
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = br
y:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+ab<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if ac == 0 {
		goto g
	}
	k = ac
A:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if bu != 1141 {
		goto B
	}
	ad = 8
	bv = *(*int32)(unsafe.Add(a, uint32(k+ad)))
	*(*int32)(unsafe.Add(a, uint32(l0+ad))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(c+Z))) = bw
	v = 1
h:
	if v == 0 {
		goto C
	}
	af = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + -1
D:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = cV
	goto a
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != by {
		goto i
	}
	bz = Fn64(m, l0)
	a = m.M
	if -1 < bz {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = l0 + 88
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + -1
	b = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = -1
	goto h
g:
	v = 0
	goto h
B:
	ae = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ae != 0 {
		k = ae
		goto A
	}
	goto g
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB != 0 {
		ah = l0 + 88
		bC = *(*int32)(unsafe.Add(a, uint32(ah)))
		*(*int32)(unsafe.Add(a, uint32(ah))) = bC + -1
		b = 0
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bD+h<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	aj = 12
	x = *(*int32)(unsafe.Add(a, uint32(ai+aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bE {
		y = ak
		goto E
	}
	bF = Fn64(m, l0)
	a = m.M
	if bF < 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bG
E:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bH+y<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	if bI != 14 {
		am = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	am = al
G:
	an = am
H:
	if an == 0 {
		goto j
	}
	z = Fn233(m, l0)
	a = m.M
	if z == 0 {
		goto j
	}
	ao = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A+-1 < ao {
		l = ao
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = A<<2 + bJ + -4
	ap = A
I:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aq+-4) < 3 {
		goto J
	}
	if aq != 0 {
		l = C
		goto k
	}
J:
	ar = ap + -1
	if 0 < ar {
		B = B + -4
		ap = ar
		goto I
	}
	l = C
k:
	if l != 0 {
		goto K
	}
	as = l0 + 88
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + -1
	b = 0
	goto a
b:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, cO, 16)
	a = m.M
	if i != 0 {
		goto L
	}
M:
	bj = l0 + 88
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cU + -1
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU == 0 {
		goto N
	}
	az = l0 + 88
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + -1
	b = 0
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = 0
	goto H
K:
	at = 20
	bL = *(*int32)(unsafe.Add(a, uint32(l+at)))
	bM = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if z != 0 {
		goto O
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bP, 16874915)
	a = m.M
	q = bO
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	if q == 0 {
		goto P
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ == 0 {
		goto b
	}
P:
	av = 0
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(bR+88)))
	if aw == av {
		ax = av
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bS
Q:
	if ax == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT + -1
	b = 0
	goto a
O:
	d = Fn4698(m, bN, 36)
	a = m.M
	if d == 0 {
		q = 0
		goto l
	}
	au = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	*(*int32)(unsafe.Add(a, uint32(d+32))) = bM
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bL
	*(*int32)(unsafe.Add(a, uint32(d+24))) = w
	*(*int32)(unsafe.Add(a, uint32(d+20))) = x
	*(*int32)(unsafe.Add(a, uint32(d+8))) = z
	*(*int32)(unsafe.Add(a, uint32(d+au))) = 3
	q = d
	goto l
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bW {
		D = aA
		goto R
	}
	bX = Fn64(m, l0)
	a = m.M
	if bX < 0 {
		goto S
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bY
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ+D<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b0 != 15 {
		aC = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aC = aB
T:
	aD = aC
U:
	if aD == 0 {
		goto m
	}
	E = Fn233(m, l0)
	a = m.M
	if E == 0 {
		goto m
	}
	aE = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if F+-1 < aE {
		n = aE
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = F<<2 + b1 + -4
	aF = F
V:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(aG+-4) < 3 {
		goto W
	}
	if aG != 0 {
		n = H
		goto n
	}
W:
	aH = aF + -1
	if 0 < aH {
		G = G + -4
		aF = aH
		goto V
	}
	n = H
n:
	if n != 0 {
		goto X
	}
	aI = l0 + 88
	b2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b2 + -1
	b = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	cc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cc == 0 {
		goto Y
	}
	aP = l0 + 88
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cd + -1
	b = 0
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto U
X:
	aJ = 20
	b3 = *(*int32)(unsafe.Add(a, uint32(n+aJ)))
	b4 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if E != 0 {
		goto Z
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b7, 16874915)
	a = m.M
	r = b6
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if r == 0 {
		goto aa
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		goto b
	}
aa:
	aL = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aM == aL {
		aN = aL
		goto ab
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = ca
ab:
	if aN == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = l0 + 88
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + -1
	b = 0
	goto a
Z:
	e = Fn4698(m, b5, 36)
	a = m.M
	if e == 0 {
		r = 0
		goto o
	}
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	*(*int32)(unsafe.Add(a, uint32(e+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(e+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(e+24))) = w
	*(*int32)(unsafe.Add(a, uint32(e+20))) = x
	*(*int32)(unsafe.Add(a, uint32(e+8))) = E
	*(*int32)(unsafe.Add(a, uint32(e+aK))) = 4
	r = e
	goto o
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aQ != ce {
		I = aQ
		goto ac
	}
	cf = Fn64(m, l0)
	a = m.M
	if cf < 0 {
		goto ad
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = cg
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(ch+I<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ci != 31 {
		aS = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	aS = aR
ae:
	aT = aS
af:
	if aT == 0 {
		goto p
	}
	J = Fn233(m, l0)
	a = m.M
	if J == 0 {
		goto p
	}
	aU = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K+-1 < aU {
		o = aU
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = K<<2 + cj + -4
	aV = K
ag:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(aW+-4) < 3 {
		goto ah
	}
	if aW != 0 {
		o = N
		goto q
	}
ah:
	aX = aV + -1
	if 0 < aX {
		L = L + -4
		aV = aX
		goto ag
	}
	o = N
q:
	if o != 0 {
		goto ai
	}
	aY = l0 + 88
	ck = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ck + -1
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu == 0 {
		goto aj
	}
	a5 = l0 + 88
	cv = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cv + -1
	b = 0
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = 0
	goto af
ai:
	aZ = 20
	cl = *(*int32)(unsafe.Add(a, uint32(o+aZ)))
	cm = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	if J != 0 {
		goto ak
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cp, 16874915)
	a = m.M
	s = co
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if s == 0 {
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq == 0 {
		goto b
	}
al:
	a1 = 0
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr+88)))
	if a2 == a1 {
		a3 = a1
		goto am
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = cs
am:
	if a3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a4 = l0 + 88
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + -1
	b = 0
	goto a
ak:
	f = Fn4698(m, cn, 36)
	a = m.M
	if f == 0 {
		s = 0
		goto r
	}
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = cm
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cl
	*(*int32)(unsafe.Add(a, uint32(f+24))) = w
	*(*int32)(unsafe.Add(a, uint32(f+20))) = x
	*(*int32)(unsafe.Add(a, uint32(f+8))) = J
	*(*int32)(unsafe.Add(a, uint32(f+a0))) = 1
	s = f
	goto r
aj:
	a6 = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + 1
	if a7 == 4000 {
		goto an
	}
	cw = Fn4805(m)
	a = m.M
	cx = Fn3721(m, cw, 1)
	a = m.M
	if cx == 0 {
		goto ao
	}
an:
	Fn95(m, l0)
	a = m.M
ao:
	t = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cy != 0 {
		g = t
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != cz {
		goto s
	}
	cA = Fn64(m, l0)
	a = m.M
	if -1 < cA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
t:
	g = 0
c:
	bd = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM + -1
	if g != 0 {
		be = g
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	be = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	goto b
s:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cC+u<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	a9 = Fn236(m, l0)
	a = m.M
	if a9 == 0 {
		goto d
	}
	cF = Fn70(m, l0, 35)
	a = m.M
	if cF == 0 {
		goto d
	}
	ba = Fn233(m, l0)
	a = m.M
	if ba == 0 {
		goto d
	}
	O = Fn76(m, l0)
	a = m.M
	if O == 0 {
		g = t
		goto c
	}
	bb = 20
	cG = *(*int32)(unsafe.Add(a, uint32(O+bb)))
	cH = *(*int32)(unsafe.Add(a, uint32(O+24)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+bb)))
	P = Fn3487(m, a9, 7, ba, cE, cD, cG, cH, cI)
	a = m.M
	if P == 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ == 0 {
		g = P
		goto c
	}
ar:
	cK = Fn4117(m)
	a = m.M
	if cK == 0 {
		g = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto t
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cB != 0 {
		g = t
		goto c
	}
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	cL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cL != 0 {
		g = t
		goto c
	}
	bc = Fn236(m, l0)
	a = m.M
	if bc != 0 {
		g = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	goto t
L:
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(i+bf))) = cN
	cP = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	bg = cP + h<<2
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = 28
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+bh)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cR
	*(*int32)(unsafe.Add(a, uint32(i))) = 1141
	bi = 8
	cS = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	*(*int32)(unsafe.Add(a, uint32(i+bi))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(cT+bh))) = i
	goto M
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aI, b, w, d, x, N, O, aJ, aK, P, aL, i, p, aM, y, aN int32
	var Q, aO, z, R, q, S, T, l, U, V, aP, W, X, aQ, aR, Y int32
	var aS, Z, A, r, aT, aa, B, ab, aU, aV, ac, aW, j, s, aX, C int32
	var aY, aZ, D, ad, t, ae, af, n, ag, ah, a0, ai, aj, a1, a2, E int32
	var ak, a3, F, G, al, e, am, an, a4, a5, ao, a6, k, u, a7, H int32
	var a8, ap, a9, I, aq, v, ar, as, o, at, au, ba, av, aw, bb, bc int32
	var ax, bd, ay, J, f, be, bf, bg, bh, g, h, az, bi, bj, bk, aA int32
	var aB, aC, aD, K, aE, bl, aF, bm, aG, aH, L, c int32
	aI = m.G0
	b = aI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	w = l4 & 2147483647
	if -1 < l4 {
		goto n
	}
	d = l3 + -4
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	N = w + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+85))))
	if aJ&8 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(O+28)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+aK)))
	if P != 0 {
		goto p
	}
o:
	aL = Fn850(m, l0, l1, d, N&2147483647, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	c = aL
a:
	m.G0 = b + 128
	return c
n:
	if l5 != 0 {
		goto q
	}
	aa = 0
r:
	B = aa + w
	if B != 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab+85))))
	if aU&8 == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+aV)))
	if ac != 0 {
		goto u
	}
t:
	aW = Fn850(m, l0, l1, b+124, 1, 0)
	a = m.M
	c = aW
	goto a
p:
	i = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, N, l5)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if i != 0 {
		goto v
	}
	if p == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aM != 0 {
		r = 0
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	y = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = b + 64
	aO = m.G0
	z = aO - 16
	m.G0 = z
	R = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Q
	if q == y {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	l = Fn3064(m, 16878702, Q)
	a = m.M
	if l == 0 {
		goto e
	}
	Fn4107(m, l0, aN, l)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	m.G0 = z + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	c = y
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	c = r
	goto a
v:
	if p == 0 {
		r = i
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aP == 0 {
		r = i
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = b + 80
	aS = m.G0
	Z = 16
	A = aS - Z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	Fn4134(m, l0, aR, 16797469, Y)
	a = m.M
	m.G0 = A + Z
	r = aQ
	goto c
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	aa = aT
	goto r
s:
	G = B << 2
	if B < 5 {
		e = b + 96
		goto x
	}
	al = Fn2362(m, G+4)
	a = m.M
	if al == 0 {
		goto y
	}
	e = al
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if G == 0 {
		goto z
	}
	base.MemoryCopy(m, e+4, l3, G)
z:
	am = w + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(an+85))))
	if a4&8 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(an+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+a5)))
	if ao != 0 {
		goto B
	}
A:
	a6 = Fn850(m, l0, l1, e, am&2147483647, l5)
	a = m.M
	f = a6
b:
	if e == b+96 {
		c = f
		goto a
	}
	Fn2365(m, e)
	a = m.M
	c = f
	goto a
u:
	j = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b+124, 1, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if j != 0 {
		goto C
	}
	if s == 0 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aX != 0 {
		c = 0
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	C = 0
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = m.G0
	D = aZ - 16
	m.G0 = D
	ad = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	if t == C {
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
	Fn2144(m, t)
	a = m.M
f:
	n = Fn3064(m, 16878702, b)
	a = m.M
	if n == 0 {
		goto g
	}
	Fn4107(m, l0, aY, n)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	m.G0 = D + 16
	c = C
	goto a
C:
	if s == 0 {
		c = j
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if a0 == 0 {
		c = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	E = 16
	ak = b + E
	a3 = m.G0
	F = a3 - E
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ak
	Fn4134(m, l0, a2, 16797469, ak)
	a = m.M
	m.G0 = F + E
	c = a1
	goto a
y:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if bg == be {
		goto E
	}
	bh = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == bh {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 20309452
	az = h + 8
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = bi
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = bk + -1
	Fn2197(m, h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	K = h + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	aE = h + -4
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | bl&3
	aF = aA + 3824
	bm = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	L = h
l:
	Fn4100(m, l0, L)
	a = m.M
	c = 0
	goto a
B:
	k = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, e, am, l5)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if k != 0 {
		goto G
	}
	if u == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a7 != 0 {
		f = 0
		goto b
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	H = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = b + 32
	a9 = m.G0
	I = a9 - 16
	m.G0 = I
	aq = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ap
	if v == H {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	o = Fn3064(m, 16878702, ap)
	a = m.M
	if o == 0 {
		goto i
	}
	Fn4107(m, l0, a8, o)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	m.G0 = I + 16
	f = H
	goto b
G:
	if u == 0 {
		f = k
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ba == 0 {
		f = k
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto m
	}
	Fn2144(m, k)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = b + 48
	bd = m.G0
	ay = 16
	J = bd - ay
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ax
	Fn4134(m, l0, bc, 16797469, ax)
	a = m.M
	m.G0 = J + ay
	f = bb
	goto b
E:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aG = g + 114812
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if 1073741823 < aH {
		L = aG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = aH + 1
	L = aG
	goto l
}
func Fn1695(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aP, b, q, d, G, r, aQ, H, aR, I, J, i, K, j, L, N int32
	var s, O, P, Q, g, c, R, t, S, T, U, k, V, W, l, X int32
	var u, Y, Z, aa, ab, ac, ad, ae, af, ag, aS, v, ah, aT, ai, aU int32
	var e, aj, w, aV, n, aW, ak, x, al, am, an, ao, aX, ap, y, h int32
	var aq, aY, aZ, ar, a0, a1, as, at int32
	var f, au, av, z, aw, a2, ax, ay, a3, az, aA, A, aB, a4, aC, aD int64
	var B, aE, o, aF, a5, aG, a6, a7, aH, a8, a9, aI, ba int64
	var C, aJ, aK, D, aL, p, aM, E, aN, F, aO float64
	aP = m.G0
	b = aP - 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = int32(uint32(q) >> 3)
	if d == 0 {
		*(*int64)(unsafe.Add(a, uint32(l1))) = 0
		return float64(0)
	}
	G = d + -1
	r = l0 + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(r+G<<2)))
	f = base.I64_extend_i32_u(G)*30 + base.I64_extend_i32_u(32-base.I32_clz(aQ))
	if 55 < uint64(f) {
		goto c
	}
	au = 25
	if uint64(au) < uint64(f) {
		goto d
	}
	av = au
e:
	z = av - f
	H = 0
	aR = base.B2i32(uint64(f) < 26)
	if uint64(f) < 26 {
		goto f
	}
	I = H
g:
	J = b | I
	if d == 1 {
		O = H
		aB = 0
		goto h
	}
	i = l0 + 16
	K = 0
	aw = 0
	j = J
i:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(i+-4))))
	ax = 4294967295
	ay = a2<<(uint(z)%64) | aw&ax
	L = 1073741823
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(ay) & L
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	az = 30
	aA = a3<<(uint(z)%64) | int64(uint64(ay)>>(uint(az)%64))&ax
	*(*int32)(unsafe.Add(a, uint32(j+4))) = base.I32_wrap_i64(aA) & L
	A = int64(uint64(aA) >> (uint(az) % 64))
	N = 8
	s = K + 2
	if d&536870910 != s {
		i = i + N
		K = s
		aw = A
		j = j + N
		goto i
	}
	if q&8 == 0 {
		aD = A
		goto j
	}
	O = s
	aB = A
h:
	P = O << 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(r+P))))
	aC = a4<<(uint(z)%64) | aB&4294967295
	*(*int32)(unsafe.Add(a, uint32(J+P))) = base.I32_wrap_i64(aC) & 1073741823
	aD = int64(uint64(aC) >> 30)
j:
	Q = d + aR
	*(*uint32)(unsafe.Add(a, uint32(b+Q<<2))) = uint32(aD)
	e = Q + 1
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 2
	aV = *(*int32)(unsafe.Add(a, uint32(aj&7<<(uint(w)%32))+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + aj
	n = e + -1
	aW = *(*int32)(unsafe.Add(a, uint32(b+n<<(uint(w)%32))))
	C = base.F64_convert_i32_u(aW)
	if e < w {
		E = C
		goto b
	}
	ak = n & 3
	if ak == 0 {
		y = n
		D = C
		goto k
	}
	x = e<<2 + b + -8
	al = ak
	am = n
	aJ = C
l:
	an = -1
	ao = am + an
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = base.F64_add(base.F64_mul(aJ, float64(1.073741824e+09)), base.F64_convert_i32_u(aX))
	ap = al + an
	if ap != 0 {
		x = x + -4
		al = ap
		am = ao
		aJ = aK
		goto l
	}
	y = ao
	D = aK
k:
	if uint32(e+-2) < 3 {
		E = D
		goto b
	}
	h = y<<2 + b + -16
	aq = y + 4
	aL = D
m:
	p = float64(1.073741824e+09)
	aY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ar = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aL, p), base.F64_convert_i32_u(aY)), p), base.F64_convert_i32_u(aZ)), p), base.F64_convert_i32_u(a0)), p), base.F64_convert_i32_u(a1))
	as = aq + -4
	if ar < as {
		h = h + -16
		aq = as
		aL = aM
		goto m
	}
	E = aM
b:
	aN = base.F64_mul(E, float64(2.7755575615628914e-17))
	at = base.F64_eq(aN, float64(1))
	*(*int64)(unsafe.Add(a, uint32(l1))) = f + base.I64_extend_i32_u(at)
	if at != 0 {
		goto n
	}
	F = aN
o:
	if q&3 == 2 {
		goto p
	}
	aO = F
q:
	return aO
c:
	B = f + -55
	aE = base.I64_div_u_s(B, int64(30))
	g = base.I32_wrap_i64(aE)
	c = d - g
	if c < 1 {
		goto r
	}
	R = -1
	o = B - aE*30
	t = int32(int64(R<<(uint(base.I32_wrap_i64(o))%32)) ^ int64(R))
	if d == g+1 {
		ac = 0
		ad = c
		goto s
	}
	S = 2
	T = d << (uint(S) % 32)
	U = c & 2147483646
	k = T - g<<(uint(S)%32) + b + -8
	V = 0
	W = c
	l = T + l0 + 4
t:
	X = 4
	aF = 30
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l+X))))
	aG = base.I64_extend_i32_u(V)<<(uint(aF)%64) | a5
	a6 = int64(uint64(aG) >> (uint(o) % 64))
	*(*uint32)(unsafe.Add(a, uint32(k+X))) = uint32(a6)
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aH = base.I64_extend_i32_u(base.I32_wrap_i64(aG)&t)<<(uint(aF)%64) | a7
	a8 = int64(uint64(aH) >> (uint(o) % 64))
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(a8)
	u = base.I32_wrap_i64(aH) & t
	Y = -8
	Z = -2
	aa = W + Z
	ab = U + Z
	if ab != 0 {
		U = ab
		k = k + Y
		V = u
		W = aa
		l = l + Y
		goto t
	}
	if c&1 == 0 {
		ag = u
		goto u
	}
	ac = u
	ad = aa
s:
	ae = 2
	af = ad<<(uint(ae)%32) + -4
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(r+g<<(uint(ae)%32)+af))))
	aI = base.I64_extend_i32_u(ac)<<30 | a9
	ba = int64(uint64(aI) >> (uint(o) % 64))
	*(*uint32)(unsafe.Add(a, uint32(b+af))) = uint32(ba)
	ag = base.I32_wrap_i64(aI) & t
u:
	if ag != 0 {
		goto v
	}
r:
	if uint64(B) < 30 {
		e = c
		goto a
	}
	v = g<<2 + l0 + 8
	ah = g + 1
w:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if aT != 0 {
		goto x
	}
	ai = ah + -1
	if ai < 2 {
		e = c
		goto a
	}
	v = v + -4
	ah = ai
	goto w
d:
	av = 55
	goto e
f:
	I = 4
	goto g
v:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS | 1
	e = c
	goto a
x:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU | 1
	e = c
	goto a
n:
	F = float64(0.5)
	goto o
p:
	aO = base.F64_neg(F)
	goto q
}
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bm, i, p, bn, U, z, A, V, W, X, B, Y, bo, Z, C, D int32
	var bp, bq, br, aa, l, bs, bt, bu, ab, bv, ac, ad, bw, bx, ae, j int32
	var by, af, bz, bA, ag, q, ah, ai, E, aj, F, G, ak, al, am, H int32
	var an, bB, ao, I, J, ap, bC, aq, ar, bD, as, at, au, f, b, av int32
	var aw, K, bE, ax, ay, bF, bG, az, bH, aA, aB, L, r, g, k, bI int32
	var aC, aD, aE, aF, aG, N, bJ, aH, aI, bK, aJ, aK, aL, aM, O, bL int32
	var aN, aO, P, bM, aP, aQ, aR, aS, Q, bN, aT, aU, s, bO, aV, aW int32
	var bP, aX, bQ, h, bR, R, t, bS, u, aY, S, aZ, a0, bT, T, a1 int32
	var a2, bU, a3, bV, a4, bW, a5, a6, n, a7, v, a8, bX, a9, ba, bb int32
	var bY, bc, bd, be, bf, bg, bh, bZ, bi, bj, w, bk, bl, x, o, y int32
	var c, d, e int32
	_, _, _ = bq, bu, bD
	bm = m.G0
	i = bm - 16
	m.G0 = i
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if bn&32 != 0 {
		goto q
	}
	if p == 20193232 {
		goto r
	}
	U = 20193232
	z = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if z != 0 {
		goto s
	}
	A = p
t:
	if A != U {
		goto u
	}
	D = 1
g:
	if D == 0 {
		goto v
	}
r:
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bp, 16792923)
	a = m.M
w:
	ab = -1
	if l3 == 0 {
		e = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	e = ab
b:
	m.G0 = i + 16
	return e
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bv != 20225472 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ac != -1 {
		f = ac
		goto h
	}
x:
	ad = Fn2165(m, l1)
	a = m.M
	if ad != -1 {
		f = ad
		goto h
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = bx + 88
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bw
	by = *(*int32)(unsafe.Add(a, uint32(j+4)))
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	if by == af {
		goto y
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = bA + 88
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	if q == bz {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	au = -1
	if l3 == 0 {
		e = au
		goto b
	}
	c = 0
	d = au
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	e = d
	goto b
v:
	bq = 0
	br = m.G0
	aa = 16
	l = br - aa
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4780
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = Fn4108(m, bs, bt, 16879944, l)
	a = m.M
	m.G0 = l + aa
	goto w
e:
	D = C
	goto g
s:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if X < 1 {
		C = W
		goto e
	}
	B = z + 16
	Y = X
z:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo == U {
		goto A
	}
	Z = Y + -1
	if Z == 0 {
		C = W
		goto e
	}
	B = B + 4
	Y = Z
	goto z
B:
	C = 0
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if V != 0 {
		A = V
		goto t
	}
	goto B
A:
	D = 1
	goto g
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b != 20193444 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = av + 1
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw + 1
E:
	K = -1
	bE = Fn1805(m, l0, l1, f, l2)
	a = m.M
	if K < bE {
		goto F
	}
	if l3 == 0 {
		e = K
		goto b
	}
	c = 0
	d = K
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E != 20193232 {
		goto G
	}
	aq = 17036955
	ar = af
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	bD = Fn4103(m, ar, aq, i)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
	goto c
G:
	aj = 20193232
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto I
	}
	G = E
J:
	if G != aj {
		goto K
	}
	J = 1
i:
	if J != 0 {
		goto L
	}
	ap = 17036996
M:
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = ap
	ar = bC
	goto H
f:
	J = I
	goto i
I:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if am < 1 {
		I = al
		goto f
	}
	H = F + 16
	an = am
N:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB == aj {
		goto O
	}
	ao = an + -1
	if ao == 0 {
		I = al
		goto f
	}
	H = H + 4
	an = ao
	goto N
P:
	I = 0
	goto f
K:
	ak = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if ak != 0 {
		G = ak
		goto J
	}
	goto P
O:
	J = 1
	goto i
L:
	ap = 17036955
	goto M
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	c = o
	d = y
	goto a
C:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bF == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bG != 20225472 {
		goto j
	}
	az = Fn1778(m, b, l1, f)
	a = m.M
	if az != -1 {
		h = az
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bH < 1 {
		h = -1
		goto k
	}
	aA = 8
	*(*int32)(unsafe.Add(a, uint32(b+aA))) = 0
	aB = -1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	r = int32(int64(aB<<(uint(L)%32)) ^ int64(aB))
	g = f & r
	if uint32(L) < uint32(aA) {
		goto Q
	}
	k = b + 20
	if 15 < uint32(L) {
		goto R
	}
	bI = int32(*(*int16)(unsafe.Add(a, uint32(k+g<<1))))
	if bI < 0 {
		aH = g
		goto S
	}
	aC = f
	aD = g
T:
	aE = 5
	aF = int32(uint32(aC) >> (uint(aE) % 32))
	aG = 1
	N = (aF + aD*aE + aG) & r
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(k+N<<(uint(aG)%32)))))
	if 0 <= bJ {
		aC = aF
		aD = N
		goto T
	}
	aH = N
S:
	aI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(k+aH<<1))) = uint16(aI)
	s = aI
l:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aV {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV + 1
U:
	*(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(bO)%32)))+s<<3+20))) = l1
	aW = b + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + -1
	aX = b + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bQ + 1
	h = s
k:
	if h == -1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	R = *(*int32)(unsafe.Add(a, uint32(bR+h<<2+4)))
	if R != 0 {
		n = R
		goto V
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	u = *(*int32)(unsafe.Add(a, uint32(bS+h<<2+4)))
	if u != 0 {
		goto W
	}
	if t == 0 {
		goto X
	}
	Fn1789(m, t, 0, l0, l1, l2)
	a = m.M
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aY {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY + 1
Y:
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aZ = S + 4
	a0 = 2
	*(*int32)(unsafe.Add(a, uint32(aZ+h<<(uint(a0)%32)))) = l2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = 1
	a1 = S + T
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+bT<<(uint(a0)%32)+a2))) = uint8(h)
	bU = a2 + T
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(bU)
	a3 = l0 + 8
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + T
Z:
	n = l2
V:
	a7 = 0
	v = base.B2i32(R != a7)
	if l3 == a7 {
		e = v
		goto b
	}
	if l4 != 0 {
		goto aa
	}
	c = n
	d = v
	goto a
F:
	if l3 == 0 {
		e = 0
		goto b
	}
	if l4 == 0 {
		c = l2
		d = 0
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay < 1073741824 {
		x = ay
		o = l2
		y = ax
		goto d
	}
	c = l2
	d = ax
	goto a
ab:
	if l3 != 0 {
		goto ac
	}
	e = 1
	goto b
m:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ba {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba + 1
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb + 1
ae:
	bY = Fn1810(m, l0, f, l1, l2)
	a = m.M
	if -1 < bY {
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd
	if bd != 0 {
		goto n
	}
	Fn2144(m, l1)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf
	if bf != 0 {
		goto o
	}
	Fn2144(m, l2)
	a = m.M
o:
	bg = -1
	if l3 == 0 {
		e = bg
		goto b
	}
	c = 0
	d = bg
	goto a
j:
	bX = Fn1781(m, l0, l1, f, i+12)
	a = m.M
	switch bX + 3 {
	case 0:
		goto ag
	default:
		goto ab
	case 2:
		goto m
	}
Q:
	P = b + 20
	bM = int32(*(*int8)(unsafe.Add(a, uint32(P+g))))
	if bM < 0 {
		aT = g
		goto ah
	}
	aP = f
	aQ = g
ai:
	aR = 5
	aS = int32(uint32(aP) >> (uint(aR) % 32))
	Q = (aS + aQ*aR + 1) & r
	bN = int32(*(*int8)(unsafe.Add(a, uint32(P+Q))))
	if 0 <= bN {
		aP = aS
		aQ = Q
		goto ai
	}
	aT = Q
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(P+aT))) = uint8(aU)
	s = aU
	goto l
R:
	bK = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	if bK < 0 {
		aN = g
		goto aj
	}
	aJ = f
	aK = g
ak:
	aL = 5
	aM = int32(uint32(aJ) >> (uint(aL) % 32))
	O = (aM + aK*aL + 1) & r
	bL = *(*int32)(unsafe.Add(a, uint32(k+O<<2)))
	if 0 <= bL {
		aJ = aM
		aK = O
		goto ak
	}
	aN = O
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(k+aN<<2))) = aO
	s = aO
	goto l
W:
	if t == 0 {
		goto al
	}
	Fn1789(m, t, 1, l0, l1, l2)
	a = m.M
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
am:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(bW+h<<2+4))) = l2
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto p
	}
	Fn2144(m, u)
	a = m.M
p:
	goto Z
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 < 1073741824 {
		x = a8
		o = n
		y = v
		goto d
	}
	c = n
	d = v
	goto a
ag:
	a9 = -1
	if l3 == 0 {
		e = a9
		goto b
	}
	c = 0
	d = a9
	goto a
af:
	bh = l0 + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
	if l3 == 0 {
		e = 0
		goto b
	}
	if l4 == 0 {
		c = l2
		d = 0
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bj < 1073741824 {
		x = bj
		o = l2
		y = bi
		goto d
	}
	c = l2
	d = bi
	goto a
ac:
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l4 == 0 {
		c = w
		d = 1
		goto a
	}
	bk = 1
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		c = w
		d = bk
		goto a
	}
	x = bl
	o = w
	y = bk
	goto d
}
func Fn1844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, as, N, O, at, au, P, av, bW, aw, ax, u, ay, Q, az, aA int32
	var aB, aC, bX, bY, aD, aE, bZ, b0, aF, R, S, b1, g, b2, aG, v int32
	var b3, b4, l, w, aH, T, aI, aJ, aK, aL, b5, b6, aM, aN, b7, b8 int32
	var aO, U, V, b9, h, ca, aP, x, cb, cc, n, aQ, i, W, aR, d int32
	var aS, aT, aU, cd, aV, X, t, aW, y, z, aX, A, ce, aY, cf, aZ int32
	var cg, Y, ch, a0, a1, a2, Z, aa, a3, ci, a4, a5, f, a6, ab, a7 int32
	var a8, cj, ck, a9, ba, b, bb, cl, bc, bd, ac, ad, ae, be, cm, B int32
	var bf, bg, cn, bh, af, bi, co, cp, cq, cr, cs, bj, bk, ct, ag, ah int32
	var cu, cv, cw, cx, bl, ai, c, cy, cz, bm, bn, cA, aj, bo, cB, ak int32
	var bp, bq, br, C, bs, al, bt, bu, bv, bw, q, cC, D, E, cD, cE int32
	var bx, r, by, bz, F, bA, cF, G, bB, am, bC, bD, bE, bF, cG, cH int32
	var bG, bH, cI, cJ, bI, an, ao, cK, j, cL, bJ, H, cM, cN, o, I int32
	var bK, ap, bL, bM, bN, bO, cO, cP, bP, bQ, cQ, cR, bR, aq, ar, cS int32
	var k, cT, bS, J, cU, cV, p, bT, s, K, cW, bU, bV, e, cX, cY int32
	_, _ = ct, cy
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 20193232 {
		goto b
	}
	as = 20193232
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if N != 0 {
		goto i
	}
	O = L
j:
	if O != as {
		goto k
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ax != 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	u = 0
	ay = 20193232
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	az = 1
	aA = int32(uint32(Q)>>14)&az + base.B2i32(Q&24 != u)
	aB = 3
	aC = aA << (uint(aB) % 32)
	bX = *(*int32)(unsafe.Add(a, _consts[14]))
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	aD = (bX + bY*az + aB) & -4
	if Q&4 == u {
		R = aD
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aF = bZ + b0
	R = aD + aF<<2 + (aF+3)&-4 + 4
n:
	S = Fn2372(m, R+aC)
	a = m.M
	if S != 0 {
		goto o
	}
	b1 = Fn4137(m)
	a = m.M
	l = b1
p:
	if l == 0 {
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(l+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 0
	return l
c:
	goto b
i:
	au = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if au < 1 {
		goto c
	}
	P = N + 16
	av = au
q:
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if bW == as {
		goto b
	}
	aw = av + -1
	if aw == 0 {
		goto c
	}
	P = P + 4
	av = aw
	goto q
k:
	at = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if at != 0 {
		O = at
		goto j
	}
	goto c
r:
	Fn2365(m, d)
	a = m.M
	return 0
s:
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	cY = Fn1132(m, cX)
	a = m.M
	return cY
a:
	return e
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if i == 0 {
		goto t
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aR = W << 2
	d = Fn2362(m, aR+(W+3)&508+4)
	a = m.M
	if d == 0 {
		goto s
	}
	aS = 1
	aT = d + aS
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(W)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+aS))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cd)
	aV = d + 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if X == aU {
		goto u
	}
	base.MemoryCopy(m, aV+aR, i+X<<2+4, X)
u:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == 0 {
		goto d
	}
	aW = t & 3
	if uint32(t) < 4 {
		a1 = 0
		goto v
	}
	y = 0
w:
	z = d + y
	aX = 4
	A = i + y
	ce = *(*int32)(unsafe.Add(a, uint32(A+aX)))
	*(*int32)(unsafe.Add(a, uint32(z+aX))) = ce
	aY = 8
	cf = *(*int32)(unsafe.Add(a, uint32(A+aY)))
	*(*int32)(unsafe.Add(a, uint32(z+aY))) = cf
	aZ = 12
	cg = *(*int32)(unsafe.Add(a, uint32(A+aZ)))
	*(*int32)(unsafe.Add(a, uint32(z+aZ))) = cg
	Y = 16
	ch = *(*int32)(unsafe.Add(a, uint32(A+Y)))
	*(*int32)(unsafe.Add(a, uint32(z+Y))) = ch
	a0 = y + Y
	if t<<2&1008 != a0 {
		y = a0
		goto w
	}
	if aW == 0 {
		goto d
	}
	a1 = t & 252
v:
	a2 = a1<<2 + 4
	Z = i + a2
	aa = d + a2
	a3 = aW
x:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	a4 = 4
	a5 = a3 + -1
	if a5 != 0 {
		Z = Z + a4
		aa = aa + a4
		a3 = a5
		goto x
	}
d:
	if l1 != 0 {
		goto y
	}
	f = 20190240
z:
	a6 = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f+84)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ab&4 == a6 {
		ba = a7
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f+444)))
	cj = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	a9 = cj + ck
	ba = a7 + a9<<2 + (a9+3)&-4 + 4
A:
	b = Fn4221(m, ba, (int32(uint32(ab)>>14)&1+base.B2i32(ab&24 != a6))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
B:
	Fn2197(m, b)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if cl&4 == 0 {
		goto e
	}
	Fn1893(m, b, f)
	a = m.M
e:
	if b == 0 {
		goto r
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc == 0 {
		goto C
	}
	bd = 0
	ac = bc
	ad = aV
D:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		B = ac
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		B = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = cm
f:
	bf = bd + 1
	if uint32(bf) < uint32(B&255) {
		bd = bf
		ac = B
		ad = ad + 4
		goto D
	}
C:
	bg = 8
	cn = *(*int32)(unsafe.Add(a, uint32(l0+bg)))
	*(*int32)(unsafe.Add(a, uint32(b+bg))) = cn
	*(*int32)(unsafe.Add(a, uint32(b+28))) = d
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	bh = 24
	af = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	*(*int32)(unsafe.Add(a, uint32(b+bh))) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	if bi < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bi + 1
E:
	if l1 == 0 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = -1
	return b
m:
	w = 0
	aH = 20190240
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	aI = 1
	aJ = int32(uint32(T)>>14)&aI + base.B2i32(T&24 != w)
	aK = 3
	aL = aJ << (uint(aK) % 32)
	b5 = *(*int32)(unsafe.Add(a, _consts[18]))
	b6 = *(*int32)(unsafe.Add(a, _consts[19]))
	aM = (b5 + b6*aI + aK) & -4
	if T&4 == w {
		U = aM
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aO = b7 + b8
	U = aM + aO<<2 + (aO+3)&-4 + 4
F:
	V = Fn2372(m, U+aL)
	a = m.M
	if V != 0 {
		goto G
	}
	b9 = Fn4137(m)
	a = m.M
	n = b9
H:
	if n == 0 {
		e = w
		goto a
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(n+28))) = aQ
	*(*int32)(unsafe.Add(a, uint32(n+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(n+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aQ
	return n
o:
	if aA == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
I:
	g = S + aC
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if b2&64 == 0 {
		goto J
	}
	Fn4218(m, g)
	a = m.M
J:
	aG = R + -8
	if aG == 0 {
		goto K
	}
	base.MemoryFill(m, g+8, int32(0), aG)
K:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ay
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b3 != 0 {
		goto L
	}
	if 1073741823 < v {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = v + 1
M:
	Fn2197(m, g)
	a = m.M
N:
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if b4&4 == 0 {
		goto O
	}
	Fn1893(m, g, ay)
	a = m.M
O:
	l = g
	goto p
L:
	if 1073741823 < v {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = v + 1
P:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = u
	goto N
G:
	if aJ == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
Q:
	h = V + aL
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if ca&64 == 0 {
		goto R
	}
	Fn4218(m, h)
	a = m.M
R:
	aP = U + -8
	if aP == 0 {
		goto S
	}
	base.MemoryFill(m, h+8, int32(0), aP)
S:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aH
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	cb = *(*int32)(unsafe.Add(a, _consts[19]))
	if cb != 0 {
		goto T
	}
	if 1073741823 < x {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = x + 1
U:
	Fn2197(m, h)
	a = m.M
V:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if cc&4 == 0 {
		goto W
	}
	Fn1893(m, h, aH)
	a = m.M
W:
	n = h
	goto H
T:
	if 1073741823 < x {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = x + 1
X:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = w
	goto V
t:
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+108)))
	if cp != 796 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	cs = base.I32_div_s(cr<<1, int32(3))
	if ax < cs {
		goto g
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bk == 20193232 {
		goto Y
	}
	ct = Fn2627(m, bk, 20193232)
	a = m.M
Y:
	ag = l0 + 24
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ah+5))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+4))))
	cw = base.I32_div_u_s(int32(2)<<(uint(cv)%32), int32(3))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ah+6))))
	if cx != 0 {
		goto Z
	}
	bl = 12
aa:
	ai = int32(int64(int32(1)<<(uint(cu)%32))+int64(cw*bl)) + 20
	c = Fn2362(m, ai)
	a = m.M
	if c != 0 {
		goto ab
	}
	cy = Fn4137(m)
	a = m.M
ac:
	if c == 0 {
		e = bj
		goto a
	}
	if l1 == 0 {
		goto ad
	}
	q = Fn4220(m, 20193232)
	a = m.M
	if q != 0 {
		goto ae
	}
	Fn1777(m, c)
	a = m.M
af:
	F = q
ag:
	if F == 0 {
		e = bj
		goto a
	}
	bA = 8
	cF = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	*(*int32)(unsafe.Add(a, uint32(F+bA))) = cF
	return F
y:
	f = 20193232
	goto z
g:
	if l1 == 0 {
		goto ah
	}
	G = 0
	bB = 20193232
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	bC = 1
	bD = int32(uint32(am)>>14)&bC + base.B2i32(am&24 != G)
	bE = 3
	bF = bD << (uint(bE) % 32)
	cG = *(*int32)(unsafe.Add(a, _consts[14]))
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	bG = (cG + cH*bC + bE) & -4
	if am&4 == G {
		an = bG
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	cI = *(*int32)(unsafe.Add(a, uint32(bH+16)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	bI = cI + cJ
	an = bG + bI<<2 + (bI+3)&-4 + 4
ai:
	ao = Fn2372(m, an+bF)
	a = m.M
	if ao != 0 {
		goto aj
	}
	cK = Fn4137(m)
	a = m.M
	o = cK
ak:
	if o == 0 {
		e = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	s = o
al:
	K = 0
	cW = Fn1825(m, s, l0, 1, K)
	a = m.M
	if cW <= -1 {
		goto am
	}
	return s
ab:
	if ai == 0 {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag)))
	base.MemoryCopy(m, c, cz, ai)
an:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bn < 1 {
		goto ao
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aj = int32(int64(c) + int64(int32(1)<<(uint(cA)%32)))
	bo = aj + 24
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(cB+6))))
	if ak != 0 {
		goto ap
	}
	bp = aj + 28
aq:
	if ak != 0 {
		goto ar
	}
	bq = bo
as:
	if ak != 0 {
		goto at
	}
	br = 3
au:
	C = bm
	bs = bn
av:
	al = *(*int32)(unsafe.Add(a, uint32(bp+C)))
	if al == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + 1
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(bq+C)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv + 1
h:
	bw = bs + -1
	if bw != 0 {
		C = C + br<<2
		bs = bw
		goto av
	}
ao:
	goto ac
Z:
	bl = 8
	goto aa
ap:
	bp = bo
	goto aq
ar:
	bq = aj + 20
	goto as
at:
	br = 2
	goto au
ad:
	cC = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	if E == cC {
		goto ax
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))) = cE + -1
	Fn2197(m, E)
	a = m.M
	r = E
ay:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(r+28))) = by
	*(*int32)(unsafe.Add(a, uint32(r+24))) = c
	*(*int64)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+8))) = by
	bz = r
az:
	F = bz
	goto ag
ae:
	*(*int32)(unsafe.Add(a, uint32(q+24))) = c
	*(*int64)(unsafe.Add(a, uint32(q+28))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	goto af
ax:
	bx = Fn4220(m, 20190240)
	a = m.M
	if bx != 0 {
		r = bx
		goto ay
	}
	Fn1777(m, c)
	a = m.M
	bz = 0
	goto az
ah:
	I = 0
	bK = 20190240
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	bL = 1
	bM = int32(uint32(ap)>>14)&bL + base.B2i32(ap&24 != I)
	bN = 3
	bO = bM << (uint(bN) % 32)
	cO = *(*int32)(unsafe.Add(a, _consts[18]))
	cP = *(*int32)(unsafe.Add(a, _consts[19]))
	bP = (cO + cP*bL + bN) & -4
	if ap&4 == I {
		aq = bP
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	cR = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	bR = cQ + cR
	aq = bP + bR<<2 + (bR+3)&-4 + 4
aA:
	ar = Fn2372(m, aq+bO)
	a = m.M
	if ar != 0 {
		goto aB
	}
	cS = Fn4137(m)
	a = m.M
	p = cS
aC:
	if p == 0 {
		e = I
		goto a
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = bT
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bT
	s = p
	goto al
aj:
	if bD == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
aD:
	j = ao + bF
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cL&64 == 0 {
		goto aE
	}
	Fn4218(m, j)
	a = m.M
aE:
	bJ = an + -8
	if bJ == 0 {
		goto aF
	}
	base.MemoryFill(m, j+8, int32(0), bJ)
aF:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bB
	H = *(*int32)(unsafe.Add(a, _consts[22]))
	cM = *(*int32)(unsafe.Add(a, _consts[15]))
	if cM != 0 {
		goto aG
	}
	if 1073741823 < H {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = H + 1
aH:
	Fn2197(m, j)
	a = m.M
aI:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if cN&4 == 0 {
		goto aJ
	}
	Fn1893(m, j, bB)
	a = m.M
aJ:
	o = j
	goto ak
aG:
	if 1073741823 < H {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = H + 1
aK:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = G
	goto aI
aB:
	if bM == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
aL:
	k = ar + bO
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if cT&64 == 0 {
		goto aM
	}
	Fn4218(m, k)
	a = m.M
aM:
	bS = aq + -8
	if bS == 0 {
		goto aN
	}
	base.MemoryFill(m, k+8, int32(0), bS)
aN:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bK
	J = *(*int32)(unsafe.Add(a, _consts[24]))
	cU = *(*int32)(unsafe.Add(a, _consts[19]))
	if cU != 0 {
		goto aO
	}
	if 1073741823 < J {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = J + 1
aP:
	Fn2197(m, k)
	a = m.M
aQ:
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if cV&4 == 0 {
		goto aR
	}
	Fn1893(m, k, bK)
	a = m.M
aR:
	p = k
	goto aC
aO:
	if 1073741823 < J {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = J + 1
aS:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = I
	goto aQ
am:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		e = K
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		e = K
		goto a
	}
	Fn2144(m, s)
	a = m.M
	e = K
	goto a
}
func Fn1963(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, bn, h, d, H, bo, bp, X, bq, br, bs, bt, bu, bv, Y, bw int32
	var i, bx, q, Z, by, aa, ab, I, r, k, bz, ac, ad, ae, af, l int32
	var bA, bB, bC, J, bD, K, ag, ah, bE, ai, aj, L, bF, n, bG, ak int32
	var al, bH, am, bI, an, bJ, bK, bL, bM, ao, s, t, ap, aq, ar, b int32
	var as, at, au, u, av, N, bN, aw, bO, ax, v, w, ay, az, aA, O int32
	var P, bP, g, Q, bQ, bR, bS, aB, aC, j, bT, aD, aE, bU, aF, bV int32
	var aG, aH, bW, aI, aJ, aK, bX, o, aL, aM, aN, x, y, R, aO, bY int32
	var aP, bZ, aQ, b0, b1, b2, aR, aS, b3, aT, aU, b4, e, b5, S, aV int32
	var aW, T, aX, aY, z, b6, aZ, a0, a1, a2, a3, b7, a4, b8, b9, p int32
	var ca, A, B, cb, cc, a5, a6, a7, U, a8, a9, f, cd, ce, cf, cg int32
	var ba, bb, bc, bd, V, be, ch, bf, ci, C, W, bg, D, bh, bi, bj int32
	var bk, E, F, bl, bm, c int32
	_, _, _, _ = bz, bJ, bW, b0
	G = 0
	bn = m.G0
	h = bn - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == G {
		c = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if H == 0 {
		v = d
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+52)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bo != bp {
		goto t
	}
	X = l0 + 16
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bq == br {
		goto u
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4116(m, bt, 16881620)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = -1
	c = bs
a:
	m.G0 = h + 16
	return c
v:
	aA = 12
	O = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	P = h + aA
	bP = m.G0
	g = bP - 16
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if Q == 20193232 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if bQ&536870912 != 0 {
		goto c
	}
	bR = Fn2627(m, Q, 20193232)
	a = m.M
	if bR != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
k:
	m.G0 = g + 16
	if R == 1 {
		goto w
	}
	aO = 0
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(bY+88)))
	if aP == aO {
		aQ = aO
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = bZ
x:
	if aQ == 0 {
		b0 = 0
		b1 = *(*int32)(unsafe.Add(a, _consts[28]))
		b2 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4107(m, b2, b1, b)
		a = m.M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	bg = l0 + 24
	D = *(*int32)(unsafe.Add(a, uint32(bg)))
	if D == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto e
	}
	Fn2144(m, D)
	a = m.M
e:
	bj = 0
	bk = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	if E == bj {
		c = bj
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = F
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		c = F
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		c = F
		goto a
	}
	Fn2144(m, E)
	a = m.M
	c = F
	goto a
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		c = w
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		c = w
		goto a
	}
	Fn2144(m, v)
	a = m.M
	c = w
	goto a
t:
	aw = 0
	bO = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4116(m, bO, 16885410)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax == aw {
		c = aw
		goto a
	}
	v = ax
	goto j
u:
	bu = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bu == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = Fn2165(m, H)
	a = m.M
	if Y == -1 {
		goto f
	}
	bw = m.G0
	i = bw - 16
	m.G0 = i
	bx = *(*int32)(unsafe.Add(a, uint32(d+48)))
	q = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bx == q {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	I = Z
	r = int32(1) << (uint(Z) % 32)
z:
	if 28 < uint32(I) {
		goto A
	}
	k = Fn2362(m, int32(4)<<(uint(I)%32))
	a = m.M
	if k != 0 {
		goto B
	}
A:
	bz = Fn4137(m)
	a = m.M
	n = -1
g:
	m.G0 = i + 16
	if n < 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ak = *(*int32)(unsafe.Add(a, uint32(bG+n<<2)))
	if ak != 0 {
		goto C
	}
f:
	al = 0
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if am == al {
		an = al
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bI
D:
	if an == 0 {
		bJ = 0
		bK = *(*int32)(unsafe.Add(a, _consts[28]))
		bL = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		bM = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4107(m, bM, bK, bL)
		a = m.M
	}
	ao = l0 + 24
	s = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s == 0 {
		c = G
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = t
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		c = t
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		c = t
		goto a
	}
	Fn2144(m, s)
	a = m.M
	c = t
	goto a
C:
	ar = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 0
	if bv&1 != 0 {
		goto E
	}
	at = 8
F:
	au = *(*int32)(unsafe.Add(a, uint32(ak+at)))
	if au == 0 {
		N = as
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		N = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
	N = u
l:
	*(*int32)(unsafe.Add(a, uint32(ar))) = N
	if b == 0 {
		c = as
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if bN&4 != 0 {
		goto v
	}
	c = b
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	L = Fn1781(m, d, H, Y, i+12)
	a = m.M
	if L != -1 {
		goto G
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	n = bF
	goto g
y:
	by = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	ab = int32(1) << (uint(aa) % 32)
	if by == ab {
		aj = q
		goto m
	}
	I = aa
	r = ab
	goto z
B:
	ac = 1
	if ac < r {
		goto H
	}
	ad = ac
I:
	ae = ad << 2
	if ae == 0 {
		goto J
	}
	base.MemoryFill(m, k, int32(0), ae)
J:
	af = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if af == 0 {
		goto n
	}
	l = af
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	J = Fn1781(m, d, bB, bA, i+8)
	a = m.M
	if J != -1 {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	K = bD
M:
	if -1 < K {
		goto N
	}
	Fn2365(m, k)
	a = m.M
	n = -1
	goto g
H:
	ad = r
	goto I
n:
	ah = d + 40
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn2365(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = r
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	ai = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(d+48))) = ai
	aj = ai
	goto m
L:
	K = J | J>>31
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(k+K<<2))) = l
	ag = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ag != 0 {
		l = ag
		goto K
	}
	goto n
G:
	n = L | L>>31
	goto g
E:
	at = 12
	goto F
w:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if b3&2 != 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = b4
	goto a
c:
	bS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bS != 20225472 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aB != -1 {
		aK = aB
		goto p
	}
P:
	aC = Fn2165(m, b)
	a = m.M
	if aC != -1 {
		aK = aC
		goto p
	}
	j = Fn4125(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	if bT == aD {
		goto Q
	}
	Fn4105(m, j)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
	goto k
p:
	bX = Fn1781(m, O, b, aK, g+12)
	a = m.M
	if bX != -3 {
		goto R
	}
	x = 0
	y = -1
i:
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	R = y
	goto k
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if aE != 20193232 {
		goto S
	}
	aG = 17036955
	aH = aD
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	bW = Fn4103(m, aH, aG, g)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
	goto h
S:
	bU = Fn2627(m, aE, 20193232)
	a = m.M
	if bU != 0 {
		goto U
	}
	aF = 17036996
V:
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = aF
	aH = bV
	goto T
U:
	aF = 17036955
	goto V
R:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		aL = 0
		x = aL
		y = aL
		goto i
	}
	aM = 1
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		x = o
		y = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
	x = o
	y = aM
	goto i
O:
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5 != 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	S = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	if aW != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aY
	if aY != 0 {
		goto r
	}
	Fn2144(m, T)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	z = e + -8
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b6 != 0 {
		goto X
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = z
	a3 = e + -4
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | b7&3
	a4 = aZ + 3824
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = z
X:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = b
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = b9
	c = e
	goto a
W:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ca = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29])))
	if B == ca {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30]))) = cc + -1
	Fn2197(m, B)
	a = m.M
	f = B
Z:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = p
	*(*int32)(unsafe.Add(a, uint32(f+16))) = b
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	cd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+85))))
	if ce&64 != 0 {
		goto aa
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+85))))
	if cg&64 == 0 {
		C = f
		goto b
	}
aa:
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	V = f + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = f + -4
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | ch&3
	bf = ba + 3824
	ci = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ci + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = V
	W = f
ab:
	if W != 0 {
		c = W
		goto a
	}
	goto d
b:
	W = C
	goto ab
Y:
	a5 = Fn4222(m, 20216096, 2)
	a = m.M
	if a5 != 0 {
		f = a5
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	if a7 != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	U = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		C = U
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		C = U
		goto b
	}
	Fn2144(m, p)
	a = m.M
	C = U
	goto b
}
func Fn2275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, d, ak, p, al, D, b, E, am, an, e, ao, F, G, H, q int32
	var r, I, h, J, s, ap, K, aq, ar, t, L, as, at, N, u, au int32
	var i, j, O, c, f, P, Q, av, R, S, v, T, U, V, w, W int32
	var aw, X, Y, Z, g, aa, ax, x, ab, ay, ac, az, y, ad, aA, ae int32
	var aB, aC, af, aD, aE, aF, aG, aH, aI, aJ, ag int32
	var aK, z, aL, k, l, ah, aM, aN, A, aO, aP, aQ, B, aR, n, o int64
	var ai, aS, C, aT, aU, aV int64
	aj = m.G0
	d = aj - 32
	m.G0 = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if ak != 0 {
		goto e
	}
	p = l0 + 124
	al = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	D = p + al*60
	if uint32(D) <= uint32(p) {
		goto f
	}
	b = p
g:
	E = b + 32
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if am == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	t = an
c:
	L = b + t*60
	if uint32(L) < uint32(D) {
		b = L
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if as == 6 {
		goto b
	}
	if l0 == -1 {
		goto b
	}
	at = 0
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N == at {
		goto b
	}
	u = N + int32(uint32(l0)>>25)&124 + 20
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	i = au
i:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j == i {
		goto j
	}
	O = j
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	if j != i {
		i = j
		goto i
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	f = c + 352
	P = base.B2i32(20199488 <= uint32(f)) & base.B2i32(uint32(f) < 20203648)
	Q = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	R = Q - av<<15
	if R < Q {
		goto l
	}
	if P == 0 {
		goto m
	}
	S = c + 368
	aK = *(*int64)(unsafe.Add(a, uint32(S)))
	z = aK + 1
	*(*int64)(unsafe.Add(a, uint32(S))) = z
	v = c + 360
	aL = *(*int64)(unsafe.Add(a, uint32(v)))
	k = aL
n:
	if z <= k {
		goto o
	}
	l = *(*int64)(unsafe.Add(a, uint32(v)))
	if l == k {
		goto p
	}
	ah = l
q:
	*(*int64)(unsafe.Add(a, uint32(v))) = ah
	if l != k {
		k = l
		goto n
	}
o:
	aM = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aM + 1
	g = 1
a:
	aa = l1 + 432
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	x = ax + g
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	ab = l1 + 436
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(x) <= uint32(ay) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = x
r:
	ac = l1 + 440
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = az + R
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	ad = l1 + 444
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(y) <= uint32(aA) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
s:
	ae = l0 + 76
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aB != 1 {
		goto t
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aC)
	af = l1 + 448
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aD + -1
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aV
	ag = aE << 15
	Fn2256(m, l0, ag, (base.I32_popcnt(aH)+base.I32_popcnt(aI)+base.I32_popcnt(aG)+base.I32_popcnt(aF))*int32(uint32(ag)>>7), d+8)
	a = m.M
e:
	m.G0 = d + 32
	return
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if ao == 1 {
		t = e
		goto c
	}
	if uint32(e) < 2 {
		q = e
		goto d
	}
	F = e + -1
	G = base.I32_clz(F)
	H = G ^ 31
	if uint32(H) < 3 {
		q = e
		goto d
	}
	q = int32(uint32(F)>>(uint(29-G)%32)) | -4 + H<<2
d:
	r = l1 + q*12
	I = b + 48
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = b + 52
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	if s == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s+48))) = h
u:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if b != ap {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = h
v:
	if h == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h+52))) = s
w:
	K = r + 4
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if b != aq {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
x:
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	t = e
	goto c
j:
	O = i & base.I32_rotl(int32(-2), int32(uint32(l0)>>22))
	goto k
l:
	if P == 0 {
		goto y
	}
	V = c + 368
	aQ = *(*int64)(unsafe.Add(a, uint32(V)))
	B = aQ + -1
	*(*int64)(unsafe.Add(a, uint32(V))) = B
	w = c + 360
	aR = *(*int64)(unsafe.Add(a, uint32(w)))
	n = aR
z:
	W = -1
	if B <= n {
		g = W
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(w)))
	aw = base.B2i32(o == n)
	if o == n {
		goto A
	}
	ai = o
B:
	*(*int64)(unsafe.Add(a, uint32(w))) = ai
	if aw == 0 {
		n = o
		goto z
	}
	g = W
	goto a
m:
	T = c + 368
	aN = *(*int64)(unsafe.Add(a, uint32(T)))
	A = aN + 1
	*(*int64)(unsafe.Add(a, uint32(T))) = A
	U = c + 360
	aO = *(*int64)(unsafe.Add(a, uint32(U)))
	if A <= aO {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = A
C:
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aP + 1
	g = 1
	goto a
p:
	ah = z
	goto q
y:
	X = c + 368
	aS = *(*int64)(unsafe.Add(a, uint32(X)))
	C = aS + -1
	*(*int64)(unsafe.Add(a, uint32(X))) = C
	Y = -1
	Z = c + 360
	aT = *(*int64)(unsafe.Add(a, uint32(Z)))
	if C <= aT {
		g = Y
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(Z))) = C
	g = Y
	goto a
A:
	ai = B
	goto B
}
func Fn2415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, b, A, G, aD, g, aE, aF, H, I, d, B, aG, aH, J, K int32
	var c, L, aI, aJ, N, C, O, P, Q, R, aK, aL, S, aM, aN, o int32
	var aO, D, T, U, h, V, W, X, i, s, Y, Z, t, aP, aQ, aR int32
	var aS, l, u, aa, ab, ac, ad, aT, aU, p, aV, E, ae, af, f, v int32
	var ag, ah, ai, aj, aW, aX, q, aY, F, ak, al, n, w, am, an, aZ int32
	var ao, a0, a1, a2, a3, ap, j, k, x, aq, ar, y, as, at, z, au int32
	var av, aw, ax, ay, az, r, aA, aB, e int32
	_ = a3
	aC = m.G0
	b = aC - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if G == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G+132)))
	if aD == 0 {
		goto p
	}
	g = Fn507(m, l1)
	a = m.M
	if g != 0 {
		goto u
	}
	d = 0
q:
	if d != 0 {
		goto v
	}
	e = 0
a:
	m.G0 = b + 16
	return e
p:
	if A != 20214992 {
		goto w
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = Fn2529(m, l1, aP, b+12, b+8, b+4)
	a = m.M
	if aQ == -1 {
		e = t
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = Fn532(m, aR, aS)
	a = m.M
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ad != 20252448 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = Fn531(m, aT, ac)
	a = m.M
	f = aU
f:
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aj != 20252448 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = Fn531(m, aW, ai)
	a = m.M
	n = aX
h:
	if n != 0 {
		goto z
	}
	j = f
	k = 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto j
	}
	Fn2144(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
l:
	if j == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	r = 0
	if l == r {
		e = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		e = r
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		e = r
		goto a
	}
	Fn2144(m, l)
	a = m.M
	e = r
	goto a
v:
	B = 0
	aG = Fn2162(m, d, 20252432, B)
	a = m.M
	switch aG + 1 {
	case 0:
		i = B
		goto b
	default:
	case 2:
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		c = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	c = d
r:
	L = Fn2162(m, c, 20252432, 0)
	a = m.M
	if L != 0 {
		N = L
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aJ = Fn2162(m, c, aI, 5)
	a = m.M
	N = aJ
B:
	switch N + 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if S != 20252448 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = Fn531(m, aM, c)
	a = m.M
	h = aN
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		i = h
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		i = h
		goto b
	}
	X = h
F:
	Fn2144(m, c)
	a = m.M
	i = X
b:
	s = i
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		e = s
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		e = s
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = s
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE == 20189268 {
		d = g
		goto q
	}
	aF = Fn1647(m, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto s
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto s
	}
	Fn2144(m, g)
	a = m.M
s:
	d = aF
	goto q
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = Fn531(m, aH, d)
	a = m.M
	if J != 0 {
		c = J
		goto r
	}
	i = B
	goto b
D:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto t
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4116(m, aL, 16929394)
	a = m.M
	s = aK
	goto G
C:
	C = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		i = C
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		X = C
		goto F
	}
	i = C
	goto b
E:
	o = Fn532(m, c, S)
	a = m.M
	if o == 0 {
		h = 0
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = Fn531(m, aO, o)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		h = D
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		h = D
		goto c
	}
	Fn2144(m, o)
	a = m.M
	h = D
	goto c
d:
	ap = 0
	j = ap
	k = ap
	goto i
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	a3 = Fn4103(m, a2, 16849834, b)
	a = m.M
	e = a1
	goto a
x:
	p = Fn532(m, ac, ad)
	a = m.M
	if p == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = Fn531(m, aV, p)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		f = E
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		f = E
		goto f
	}
	Fn2144(m, p)
	a = m.M
	f = E
	goto f
y:
	q = Fn532(m, ai, aj)
	a = m.M
	if q == 0 {
		j = f
		k = 0
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn531(m, aY, q)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		n = F
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		n = F
		goto h
	}
	Fn2144(m, q)
	a = m.M
	n = F
	goto h
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto o
	}
	Fn2144(m, w)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = Fn2416(m, aZ, f, n, l)
	a = m.M
	if ao != 0 {
		e = ao
		goto a
	}
	j = f
	k = n
	goto i
}
func Fn2768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, c, Q, bb, bc, bd, be, bf, bg, R, x, S, T, bh, U, V int32
	var b, W, y, z, bi, g, A, bj, bk, bl, X, Y, i, bm, Z, aa int32
	var bn, ab, bo, ac, ad, bp, ae, af, ag, bq, l, ah, ai, aj, o, p int32
	var B, C, ak, al, am, D, E, br, h, F, bs, bt, bu, an, ao, j int32
	var bv, ap, aq, bw, ar, bx, as, at, by, au, av, aw, bz, n, ax, ay int32
	var az, q, r, G, H, aA, aB, aC, k, bA, aD, bB, aE, aF, e, I int32
	var aG, aH, bC, bD, aI, s, aJ, aK, J, aL, aM, bE, bF, bG, bH, K int32
	var aN, aO, aP, aQ, L, aR, aS, bI, t, u, bJ, bK, aT, f, aU, aV int32
	var aW, aX, aY, N, aZ, bL, a0, bM, a1, a2, a3, v, bN, O, bO, bP int32
	var bQ, a4, a5, bR, P, w, a6, a7, bS, a8, a9, bT, d int32
	_, _, _, _ = be, bp, by, bH
	ba = m.G0
	c = ba - 32
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if Q&512 != 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[36]))
	be = Fn4103(m, bd, 17049191, c)
	a = m.M
	d = bc
a:
	m.G0 = c + 32
	return d
v:
	if Q&2 == 0 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	R = bg + -1
	x = bf + R*28
	S = x + 91548
	if 10 < uint32(R) {
		goto x
	}
	T = x + 97240
y:
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	if bh == l0 {
		goto z
	}
	U = T
A:
	V = U + 16
B:
	b = *(*int32)(unsafe.Add(a, uint32(V)))
	if b == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
i:
	y = 20276988
	z = c + 28
	bi = m.G0
	g = bi - 16
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A == 20193232 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if bj&536870912 != 0 {
		goto c
	}
	bk = Fn2627(m, A, 20193232)
	a = m.M
	if bk != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
j:
	m.G0 = g + 16
	if -1 < B {
		goto C
	}
	C = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		d = C
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		d = C
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = C
	goto a
w:
	V = l0 + 132
	goto B
x:
	T = S
	goto y
z:
	U = S
	goto A
C:
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am != 0 {
		k = am
		goto k
	}
	D = 20277024
	E = c + 28
	br = m.G0
	h = br - 16
	m.G0 = h
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 20193232 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if bs&536870912 != 0 {
		goto d
	}
	bt = Fn2627(m, F, 20193232)
	a = m.M
	if bt != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	G = -1
l:
	m.G0 = h + 16
	if -1 < G {
		goto D
	}
	H = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		d = H
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		d = H
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = H
	goto a
c:
	bl = *(*int32)(unsafe.Add(a, _consts[34]))
	if bl != 20225472 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	if X != -1 {
		ag = X
		goto m
	}
E:
	Y = Fn2165(m, y)
	a = m.M
	if Y != -1 {
		ag = Y
		goto m
	}
	i = Fn4125(m)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	if bm == Z {
		goto F
	}
	Fn4105(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
	goto j
m:
	bq = Fn1781(m, b, y, ag, g+12)
	a = m.M
	if bq != -3 {
		goto G
	}
	o = 0
	p = -1
f:
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	B = p
	goto j
F:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aa != 20193232 {
		goto H
	}
	ac = 17036955
	ad = Z
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	bp = Fn4103(m, ad, ac, g)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
H:
	bn = Fn2627(m, aa, 20193232)
	a = m.M
	if bn != 0 {
		goto J
	}
	ab = 17036996
K:
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = ab
	ad = bo
	goto I
J:
	ab = 17036955
	goto K
G:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l == 0 {
		ah = 0
		o = ah
		p = ah
		goto f
	}
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		o = l
		p = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
	o = l
	p = ai
	goto f
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if a9 != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = bT
	goto a
L:
	e = Fn2166(m, l0, 16966497)
	a = m.M
	if e != 0 {
		goto M
	}
	I = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		d = I
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		d = I
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = I
	goto a
k:
	bA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(bA+136)))
	if aD == 0 {
		goto b
	}
	bB = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, k, 0, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bB
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC == 0 {
		goto L
	}
	k = aC
	goto k
d:
	bu = *(*int32)(unsafe.Add(a, _consts[37]))
	if bu != 20225472 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	if an != -1 {
		aw = an
		goto o
	}
N:
	ao = Fn2165(m, D)
	a = m.M
	if ao != -1 {
		aw = ao
		goto o
	}
	j = Fn4125(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	if bv == ap {
		goto O
	}
	Fn4105(m, j)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	G = -1
	goto l
o:
	bz = Fn1781(m, b, D, aw, h+12)
	a = m.M
	if bz != -3 {
		goto P
	}
	q = 0
	r = -1
h:
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	G = r
	goto l
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aq != 20193232 {
		goto Q
	}
	as = 17036955
	at = ap
R:
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	by = Fn4103(m, at, as, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
	goto g
Q:
	bw = Fn2627(m, aq, 20193232)
	a = m.M
	if bw != 0 {
		goto S
	}
	ar = 17036996
T:
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	as = ar
	at = bx
	goto R
S:
	ar = 17036955
	goto T
P:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n == 0 {
		ax = 0
		q = ax
		r = ax
		goto h
	}
	ay = 1
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		q = n
		r = ay
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
	q = n
	r = ay
	goto h
M:
	if e != 0 {
		goto U
	}
	aI = 0
V:
	if aI == 0 {
		goto W
	}
	s = Fn862(m, e, 20252448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	if s != 0 {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	J = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		d = J
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		d = J
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = J
	goto a
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == 0 {
		goto b
	}
	bN = 20277024
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if bO&32 != 0 {
		goto Y
	}
	if O == 20193232 {
		goto Z
	}
	bP = Fn2627(m, O, 20193232)
	a = m.M
	if bP == 0 {
		goto aa
	}
Z:
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bQ, 16792923)
	a = m.M
	P = -1
s:
	if P == 0 {
		goto ab
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
	goto b
W:
	bI = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	if u == bI {
		goto ac
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))) = bK + -1
	Fn2197(m, u)
	a = m.M
	f = u
ad:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+3836)))
	aX = aW + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = f + -8
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = f + -4
	bL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY | bL&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aU
	a0 = aV + 3824
	bM = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bM + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = N
	a1 = f
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	goto q
U:
	bC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+64)))
	aI = base.B2i32(bD != 0)
	goto V
X:
	bE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if bF&32 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	bH = Fn4103(m, bG, 16973496, c+16)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, K)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	Fn2144(m, e)
	a = m.M
u:
	L = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		d = L
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		d = L
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = L
	goto a
ac:
	aT = Fn4220(m, 20190240)
	a = m.M
	if aT != 0 {
		f = aT
		goto ad
	}
	Fn1777(m, 20193444)
	a = m.M
	a1 = 0
	goto ae
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if bS == 0 {
		goto b
	}
	Fn2618(m, l0)
	a = m.M
	goto b
Y:
	a4 = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < a4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = a4 + 1
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5 + 1
ag:
	bR = Fn1792(m, b, bN, v)
	a = m.M
	P = bR
	goto s
aa:
	Fn4147(m, 16960634, 2799)
	a = m.M
	P = -1
	goto s
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, C, q, aV, D, W, E, j, X, f, d, aW, aX, F, aY, aZ int32
	var r, Y, Z, G, aa, H, k, I, ab, s, J, ac, ad, K, ae, t int32
	var af, ag, ah, L, ai, aj, a0, ak, u, N, a1, a2, v, al, am, an int32
	var a3, a4, ao, ap, aq, w, x, y, z, O, l, P, n, Q, o, R int32
	var ar, S, a5, as, at, au, a6, a7, p, av, a8, aw, A, ax, ay, az int32
	var g, aA, a9, e, T, aB, aC, ba, bb, aD, aE, b, aF, bc, aG, aH int32
	var aI, B, aJ, aK, aL, aM, U, aN, bd, aO, be, bf, aP, aQ, h, aR int32
	var aS, V, bg, i, bh, bi, bj, aT, bk, c int32
	_ = bk
	aU = m.G0
	C = aU - 32
	m.G0 = C
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l1 + 16
	E = aV + q
k:
	j = 0
	X = 1
	f = Fn4244(m, W, q, l2, j, 20223892, X, X, j, j, C)
	a = m.M
	if f == j {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 != 0 {
		goto l
	}
	V = d
m:
	bg = m.G0
	i = bg - 16
	m.G0 = i
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	if V != 20198636 {
		goto n
	}
	aT = 16920033
o:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17048390
	*(*int32)(unsafe.Add(a, uint32(i))) = 16959911
	bk = Fn4103(m, bh, 16847981, i)
	a = m.M
	m.G0 = i + 16
	c = 0
a:
	m.G0 = C + 32
	return c
d:
	ar = 0
	S = 20198636
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(a5+56)))
	if as == ar {
		g = S
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if at == 1 {
		g = S
		goto e
	}
	au = at & -2
	a6 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if a6 == 20184656 {
		goto p
	}
	Fn4147(m, 16961025, 405)
	a = m.M
	p = 0
q:
	if p != 0 {
		goto r
	}
	av = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = a8 + 88
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	if A == av {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto f
	}
	Fn2144(m, A)
	a = m.M
f:
	g = S
e:
	aA = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	T = *(*int32)(unsafe.Add(a, uint32(e+84)))
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if T&4 == aA {
		aE = aB
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+444)))
	ba = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = ba + bb
	aE = aB + aD<<2 + (aD+3)&-4 + 4
s:
	b = Fn4221(m, aE, (int32(uint32(T)>>14)&1+base.B2i32(T&24 != aA))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
t:
	Fn2197(m, b)
	a = m.M
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bc&4 == 0 {
		goto g
	}
	Fn1893(m, b, e)
	a = m.M
g:
	if b == 0 {
		h = ar
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
v:
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI + 1
w:
	B = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	U = b + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	aN = b + -4
	bd = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bd&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	aO = aJ + 3824
	be = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = be + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = U
	bf = Fn2170(m, b, 16966638, g)
	a = m.M
	if bf <= -1 {
		goto x
	}
	h = b
b:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		c = h
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		c = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = h
	goto a
c:
	O = 0
	l = w
	P = O
	n = y
	Q = base.B2i32(x != O)
	o = z
	R = O
	goto d
h:
	w = ao
	x = ap
	y = aq
	z = 20198636
	goto c
l:
	r = 0
	Y = 20221412
	Z = E + -1
	if Z == r {
		ao = d
		ap = r
		aq = Y
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if G != 0 {
		goto y
	}
	H = Z
	k = 20198636
z:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != 0 {
		goto A
	}
	s = 20221412
	J = H
B:
	ac = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ac != 0 {
		goto C
	}
	t = 0
	af = J
D:
	ag = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ag == 0 {
		ai = 0
		goto E
	}
	ah = 0
	L = Fn2163(m, ag)
	a = m.M
	if L < ah {
		c = ah
		goto a
	}
	if uint32(af) < 2 {
		u = L
		N = 0
		goto F
	}
	ai = L
E:
	aj = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ak = Fn2163(m, a0)
	a = m.M
	if ak < aj {
		c = aj
		goto a
	}
	u = ai
	N = ak
F:
	if t == 0 {
		goto i
	}
	if u == 0 {
		goto i
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a2, 17016869)
	a = m.M
	c = a1
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	aY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&16 == 0 {
		V = F
		goto m
	}
	ao = F
	ap = 0
	aq = 20221412
	goto h
j:
	D = l1 + 16
	if D == 0 {
		goto H
	}
	if q == 1 {
		goto G
	}
H:
	W = D
	E = q
	goto k
y:
	aa = E + -2
	if aa == 0 {
		w = d
		x = r
		y = Y
		z = G
		goto c
	}
	H = aa
	k = G
	goto z
A:
	ab = H + -1
	if ab == 0 {
		w = d
		x = r
		y = I
		z = k
		goto c
	}
	s = I
	J = ab
	goto B
C:
	ad = 0
	K = Fn2163(m, ac)
	a = m.M
	if K < ad {
		c = ad
		goto a
	}
	ae = J + -1
	if ae == 0 {
		w = d
		x = K
		y = s
		z = k
		goto c
	}
	t = K
	af = ae
	goto D
i:
	v = 0
	al = base.B2i32(u != v)
	am = base.B2i32(t != v)
	an = base.B2i32(N != v)
	if u|t == v {
		l = d
		P = an
		n = s
		Q = am
		o = k
		R = al
		goto d
	}
	if N == 0 {
		l = d
		P = an
		n = s
		Q = am
		o = k
		R = al
		goto d
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a4, 17016245)
	a = m.M
	c = a3
	goto a
r:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = az + 1
I:
	g = p
	goto e
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(au+52)))
	p = a7
	goto q
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aP {
		h = B
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	if aQ != 0 {
		h = B
		goto b
	}
	Fn2144(m, b)
	a = m.M
	h = B
	goto b
n:
	bi = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	aT = bj
	goto o
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, b, w, bl, bm, x, af, bn, ag, bo, ah, ai, J, j, bp, y int32
	var aj, bq, ak, al, am, K, L, an, d, br, z, bs, A, bt, ao, B int32
	var bu, N, k, ap, aq, ar, as, O, at, au, av, P, aw, ax, bv, s int32
	var C, bw, c, bx, by, bz, bA, bB, bC, ay, az, aA, t, aB, aC, bD int32
	var aD, e, u, Q, aE, bE, bF, bG, aF, bH, bI, bJ, aG, bK, aH, bL int32
	var l, g, aI, R, aJ, bM, f, S, D, bN, bO, aK, T, U, bP, bQ int32
	var aL, V, W, bR, bS, aM, n, bT, bU, bV, X, aN, aO, h, E, bW int32
	var bX, aP, Y, Z, bY, bZ, aQ, aa, ab, b0, b1, aR, o, b2, b3, p int32
	var aS, b4, aT, aU, aV, aW, b5, aX, b6, b7, ac, b8, b9, aY, aZ, ca int32
	var a0, a1, a2, a3, cb, cc, i, F, a4, a5, cd, ce, cf, v, a6, cg int32
	var ch, ci, a7, cj, ad, ck, cl, q, a8, a9, r, G, ba, bb, H, bc int32
	var bd, I, be, bf, cm, bg, bh int32
	var bi int64
	var ae, bj float64
	_, _, _ = bp, bq, b8
	bk = m.G0
	b = bk - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 127
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		goto w
	}
	af = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if ag == af {
		ah = af
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = bo
x:
	if ah != 0 {
		r = -1
		goto b
	}
w:
	ai = -1
	if w != 0 {
		goto y
	}
	J = 114
z:
	if J == 110 {
		goto A
	}
	j = J
B:
	bp = base.B2i32(j == 37)
	if j == 37 {
		goto C
	}
	bj = ae
D:
	if j == 37 {
		goto E
	}
	y = j
F:
	if y != 114 {
		goto G
	}
	aj = 103
H:
	bq = base.B2i32(x < 0)
	if x < 0 {
		goto I
	}
	ak = aj
J:
	if w != 0 {
		goto K
	}
	al = 0
L:
	if x < 0 {
		goto M
	}
	am = x
N:
	if bl != 0 {
		goto O
	}
	K = 0
P:
	if bm != 0 {
		goto Q
	}
	L = K
R:
	if w != 0 {
		goto S
	}
	an = L | 2
T:
	d = Fn5197(m, bj, base.I32_extend8_s(ak), am, an, b+24)
	a = m.M
	if d == 0 {
		r = ai
		goto b
	}
	if d&3 == 0 {
		k = d
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if br != 0 {
		goto U
	}
	C = d - d
V:
	if j != 37 {
		c = C
		goto W
	}
	bw = 37
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(bw)
	c = C + 1
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	switch bx + -32 {
	case 0, 11:
		goto d
	default:
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if by != -1 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if bz == 110 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bA != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if bB != 0 {
		goto d
	}
	bC = Fn3006(m, l2, d, c)
	a = m.M
	bg = bC
	bh = d
X:
	Fn2365(m, bh)
	a = m.M
	m.G0 = b + 96
	return bg
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto i
	}
	Fn2144(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto j
	}
	Fn2144(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto k
	}
	Fn2144(m, I)
	a = m.M
k:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = r
	bh = cm
	goto X
y:
	J = w
	goto z
A:
	j = 103
	goto B
C:
	bj = base.F64_mul(ae, float64(100))
	goto D
E:
	y = 102
	goto F
G:
	aj = y
	goto H
I:
	ak = y
	goto J
K:
	al = 6
	goto L
M:
	am = al
	goto N
O:
	K = 4
	goto P
Q:
	L = K | 8
	goto R
S:
	an = L
	goto T
e:
	C = s - d
	goto V
c:
	ap = k + -5
	aq = k + -4
Y:
	ar = 4
	as = ap + ar
	O = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = O
		goto Y
	}
	av = as
	P = O
Z:
	aw = 1
	ax = av + aw
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bv != 0 {
		av = ax
		P = P + aw
		goto Z
	}
	s = ax
	goto e
U:
	z = d + 1
	if z&3 == 0 {
		k = z
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bs == 0 {
		s = z
		goto e
	}
	A = d + 2
	if A&3 == 0 {
		k = A
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bt == 0 {
		s = A
		goto e
	}
	ao = 3
	B = d + ao
	if B&ao == 0 {
		k = B
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bu == 0 {
		s = B
		goto e
	}
	N = d + 4
	if N&3 != 0 {
		s = N
		goto e
	}
	k = N
	goto c
d:
	if c != 1 {
		goto aa
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	az = ay & 255
	if ay < 0 {
		goto ab
	}
	aA = az*24 + 20302276
ac:
	e = aA
r:
	Fn2365(m, d)
	a = m.M
	if e == 0 {
		r = ai
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Q = u & 32
	switch int32(uint32(u)>>2)&7 + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	if Q == 0 {
		goto af
	}
	if u&64 != 0 {
		goto ag
	}
	aG = 28
ah:
	aH = e + aG
ai:
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = bL
f:
	g = base.B2i32(l == 45)
	aI = b + 84
	R = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if R&32 == 0 {
		goto aj
	}
	if R&64 != 0 {
		goto ak
	}
	aJ = 28
al:
	f = e + aJ
am:
	S = int32(uint32(R)>>2) & 7
	if c <= g {
		aO = g
		goto s
	}
	switch S + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	V = f + g<<2
	W = g
ap:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[41]))))
	if bS&4 == 0 {
		n = W
		goto l
	}
	aM = W + 1
	if c == aM {
		goto m
	}
	V = V + 4
	W = aM
	goto ap
aa:
	t = Fn3042(m, c, 127)
	a = m.M
	if t != 0 {
		goto aq
	}
	e = 0
	goto r
ab:
	aA = az<<5 + 20301252
	goto ac
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if aB&32 == 0 {
		goto ar
	}
	if aB&64 != 0 {
		goto as
	}
	aC = 28
at:
	aD = t + aC
au:
	if c == 0 {
		goto av
	}
	base.MemoryCopy(m, aD, d, c)
av:
	e = t
	goto r
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(t+28)))
	aD = bD
	goto au
as:
	aC = 20
	goto at
ae:
	if Q == 0 {
		goto aw
	}
	if u&64 != 0 {
		goto ax
	}
	aF = 28
ay:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(e+aF))))
	l = bH
	goto f
ad:
	if Q == 0 {
		goto az
	}
	if u&64 != 0 {
		goto aA
	}
	aE = 28
aB:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+aE))))
	l = bE
	goto f
az:
	bF = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	l = bG
	goto f
aA:
	aE = 20
	goto aB
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	l = bJ
	goto f
ax:
	aF = 20
	goto ay
af:
	bK = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aH = bK
	goto ai
ag:
	aG = 20
	goto ah
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if b2 == 110 {
		p = 97
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	p = b3
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	switch p + -95 {
	case 0, 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	if p == 0 {
		goto aG
	}
	if p != 44 {
		goto g
	}
aE:
	b4 = Fn3075(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	aT = 44
	if p == aT {
		goto aH
	}
	aU = 95
aI:
	aV = Fn3075(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aV
	aW = -1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b5 == 0 {
		i = aW
		goto a
	}
	if aV == 0 {
		i = aW
		goto a
	}
	if p == 96 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 17063711
g:
	if aS == 0 {
		goto aK
	}
	a0 = 44
	if aS == a0 {
		goto aL
	}
	a1 = 95
aM:
	a2 = Fn3075(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a2
	if a2 != 0 {
		goto aN
	}
	F = -1
n:
	if F == -1 {
		q = -1
		goto o
	}
	a4 = 0
	if l == 45 {
		goto aO
	}
	a5 = a4
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	v = Fn2985(m, b+32, a4, a5, g, c, cd, ce, cf, b, l1, b+28)
	a = m.M
	if v == -1 {
		q = -1
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if uint32(cg) < uint32(a6) {
		goto aQ
	}
	if v == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if ch-ci < v {
		goto q
	}
p:
	ad = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = Fn2986(m, l2, b+32, e, g, ad, ad, ck, b, ad)
	a = m.M
	q = cl
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		r = q
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		r = q
		goto b
	}
	Fn2144(m, e)
	a = m.M
	r = q
	goto b
aj:
	bM = *(*int32)(unsafe.Add(a, uint32(e+28)))
	f = bM
	goto am
ak:
	aJ = 20
	goto al
t:
	if c <= h {
		o = h
		goto h
	}
	switch S + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	aa = h
	ab = f + h<<2
aT:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[41]))))
	if b1&4 == 0 {
		o = aa
		goto h
	}
	aR = aa + 1
	if c != aR {
		aa = aR
		ab = ab + 4
		goto aT
	}
u:
	o = c
h:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = o - h
	*(*int32)(unsafe.Add(a, uint32(b+92))) = c - o
	goto aC
s:
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	h = aO
	goto t
m:
	aO = c
	goto s
l:
	switch S + -1 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	X = bV
v:
	aN = base.B2i32(X == 46)
	*(*int32)(unsafe.Add(a, uint32(aI))) = aN
	h = n + aN
	goto t
ao:
	T = f + g<<1
	U = g
aW:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[41]))))
	if bQ&4 == 0 {
		n = U
		goto l
	}
	aL = U + 1
	if c != aL {
		T = T + 2
		U = aL
		goto aW
	}
	goto m
an:
	D = g
aX:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[41]))))
	if bO&4 == 0 {
		n = D
		goto l
	}
	aK = D + 1
	if c != aK {
		D = aK
		goto aX
	}
	goto m
aV:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(f+n<<1))))
	X = bU
	goto v
aU:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	X = bT
	goto v
aS:
	Y = h
	Z = f + h<<1
aY:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[41]))))
	if bZ&4 == 0 {
		o = Y
		goto h
	}
	aQ = Y + 1
	if c != aQ {
		Y = aQ
		Z = Z + 2
		goto aY
	}
	goto u
aR:
	E = h
aZ:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[41]))))
	if bX&4 == 0 {
		o = E
		goto h
	}
	aP = E + 1
	if c != aP {
		E = aP
		goto aZ
	}
	goto u
a:
	F = i
	goto n
aG:
	b9 = Fn3075(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	aY = Fn2208(m, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aY
	aZ = -1
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca == 0 {
		i = aZ
		goto a
	}
	if aY == 0 {
		i = aZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 17136061
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 17063709
	goto g
aF:
	aX = Fn12546(m)
	a = m.M
	b6 = Fn5255(m, aX, b, b+4)
	a = m.M
	if b6 < 0 {
		i = -1
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ac = Fn2368(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ac
	if ac != 0 {
		goto a0
	}
	b8 = Fn4137(m)
	a = m.M
	F = -1
	goto n
aH:
	aU = aT
	goto aI
a0:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	goto g
aK:
	cc = Fn2208(m, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cc
	i = 0
	goto a
aL:
	a1 = a0
	goto aM
aN:
	a3 = b + 12
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cb != 17136061 {
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 17063711
	F = 0
	goto n
aO:
	a5 = 45
	goto aP
q:
	a7 = -1
	cj = Fn2996(m, l2, v, a6)
	a = m.M
	if cj == a7 {
		q = a7
		goto o
	}
	goto p
aQ:
	if v == 0 {
		goto p
	}
	goto q
	goto q
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, E, au, a1, p, F, av, aw, h, b, ax, G, a2, H, a3, I int32
	var a4, J, a5, K, a6, L, a7, N, a8, O, a9, P, ba, Q, bb, R int32
	var bc, t, n, ay, bd, u, az, aA, v, be, w, aB, aC, x, bf, y int32
	var aD, aE, z, bg, aF, o, k, l, bh, A, S, bi, aG, aH, aI, T int32
	var U, B, r, s, C, aJ, bj, aK, V, c, aL, aM, aN, i, d, aO int32
	var W, bk, X, bl, Y, bm, Z, bn, aa, bo, ab, bp, ac, bq, ad, br int32
	var ae, bs, af, bt, ag, bu, ah, aP, aQ, aR, e, aS, aT, aU, j, f int32
	var aV, ai, bv, aj, bw, ak, bx, al, by, am, bz, an, bA, ao, bB, ap int32
	var bC, aq, bD, ar, bE, as, bF, aW, aX, D, aY, bG, aZ, at, g, a0 int32
	q = l3
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if E&32 == 0 {
		goto k
	}
	if E&64 != 0 {
		goto l
	}
	au = 28
m:
	p = l0 + au
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch int32(uint32(E)>>2)&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	aT = p + l1<<2
	*(*int32)(unsafe.Add(a, uint32(aT))) = q
	aU = l4 + -1
	if aU == 0 {
		goto a
	}
	j = p + F<<2
	f = aT
	aV = aU
q:
	ai = f + 4
	if ai == j {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bv == l2 {
		g = ai
		goto b
	}
	aj = f + 8
	if aj == j {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bw == l2 {
		g = aj
		goto b
	}
	ak = f + 12
	if ak == j {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bx == l2 {
		g = ak
		goto b
	}
	al = f + 16
	if al == j {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if by == l2 {
		g = al
		goto b
	}
	am = f + 20
	if am == j {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if bz == l2 {
		g = am
		goto b
	}
	an = f + 24
	if an == j {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if bA == l2 {
		g = an
		goto b
	}
	ao = f + 28
	if ao == j {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bB == l2 {
		g = ao
		goto b
	}
	ap = f + 32
	if ap == j {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bC == l2 {
		g = ap
		goto b
	}
	aq = f + 36
	if aq == j {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bD == l2 {
		g = aq
		goto b
	}
	ar = f + 40
	if ar == j {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bE == l2 {
		g = ar
		goto b
	}
	as = f + 44
	if as == j {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	if bF == l2 {
		g = as
		goto b
	}
	aW = f + 48
	aX = (j - aW) >> 2
	if aX == 0 {
		goto g
	}
	D = aW
	aY = aX
r:
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if bG != l2 {
		goto s
	}
	at = D
t:
	if at == 0 {
		goto a
	}
	g = at
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	a0 = aV + -1
	if a0 != 0 {
		f = g
		aV = a0
		goto q
	}
a:
	return
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = a1
	goto n
l:
	au = 20
	goto m
p:
	aM = p + l1<<1
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(q)
	aN = l4 + -1
	if aN == 0 {
		goto a
	}
	i = p + F<<1
	d = aM
	aO = aN
u:
	W = d + 2
	if W == i {
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if l2 == bk {
		e = W
		goto c
	}
	X = d + 4
	if X == i {
		goto a
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if l2 == bl {
		e = X
		goto c
	}
	Y = d + 6
	if Y == i {
		goto a
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if l2 == bm {
		e = Y
		goto c
	}
	Z = d + 8
	if Z == i {
		goto a
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if l2 == bn {
		e = Z
		goto c
	}
	aa = d + 10
	if aa == i {
		goto a
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if l2 == bo {
		e = aa
		goto c
	}
	ab = d + 12
	if ab == i {
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if l2 == bp {
		e = ab
		goto c
	}
	ac = d + 14
	if ac == i {
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if l2 == bq {
		e = ac
		goto c
	}
	ad = d + 16
	if ad == i {
		goto a
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if l2 == br {
		e = ad
		goto c
	}
	ae = d + 18
	if ae == i {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if l2 == bs {
		e = ae
		goto c
	}
	af = d + 20
	if af == i {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if l2 == bt {
		e = af
		goto c
	}
	ag = d + 22
	if ag == i {
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if l2 == bu {
		e = ag
		goto c
	}
	ah = d + 24
	aP = 1
	aQ = (i - ah) >> (uint(aP) % 32)
	if aQ < aP {
		goto a
	}
	aR = Fn3113(m, ah, aQ, l2&65535)
	a = m.M
	if aR < 0 {
		goto a
	}
	e = ah + aR<<1
c:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	aS = aO + -1
	if aS != 0 {
		d = e
		aO = aS
		goto u
	}
	goto a
o:
	av = p + l1
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(q)
	aw = l4 + -1
	if aw == 0 {
		goto a
	}
	h = p + F
	b = av
	ax = aw
v:
	G = b + 1
	if G == h {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if l2 == a2 {
		c = G
		goto d
	}
	H = b + 2
	if H == h {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l2 == a3 {
		c = H
		goto d
	}
	I = b + 3
	if I == h {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l2 == a4 {
		c = I
		goto d
	}
	J = b + 4
	if J == h {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if l2 == a5 {
		c = J
		goto d
	}
	K = b + 5
	if K == h {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if l2 == a6 {
		c = K
		goto d
	}
	L = b + 6
	if L == h {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if l2 == a7 {
		c = L
		goto d
	}
	N = b + 7
	if N == h {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l2 == a8 {
		c = N
		goto d
	}
	O = b + 8
	if O == h {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if l2 == a9 {
		c = O
		goto d
	}
	P = b + 9
	if P == h {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if l2 == ba {
		c = P
		goto d
	}
	Q = b + 10
	if Q == h {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if l2 == bb {
		c = Q
		goto d
	}
	R = b + 11
	if R == h {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if l2 == bc {
		c = R
		goto d
	}
	t = b + 12
	n = h - t
	ay = 0
	if t&3 == ay {
		goto i
	}
	if n == 0 {
		goto i
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bd != l2&255 {
		goto w
	}
	r = t
	s = n
f:
	C = r
	aJ = s
x:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bj != l2&255 {
		goto y
	}
	V = C
z:
	if V == 0 {
		goto a
	}
	c = V
d:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	aL = ax + -1
	if aL != 0 {
		b = c
		ax = aL
		goto v
	}
	goto a
h:
	V = 0
	goto z
e:
	if o == 0 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bh == l2&255 {
		U = k
		B = l
		goto j
	}
	if uint32(l) < 4 {
		U = k
		B = l
		goto j
	}
	A = k
	S = l
A:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = bi ^ l2&255*16843009
	aH = -2139062144
	if (16843008-aG|aG)&aH != aH {
		r = A
		s = S
		goto f
	}
	aI = A + 4
	T = S + -4
	if 3 < uint32(T) {
		A = aI
		S = T
		goto A
	}
	U = aI
	B = T
j:
	if B == 0 {
		goto h
	}
	r = U
	s = B
	goto f
i:
	o = base.B2i32(n != ay)
	k = t
	l = n
	goto e
w:
	u = n + -1
	az = 0
	aA = base.B2i32(u != az)
	v = b + 13
	if v&3 == az {
		o = aA
		k = v
		l = u
		goto e
	}
	if u == 0 {
		o = aA
		k = v
		l = u
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if be == l2&255 {
		r = v
		s = u
		goto f
	}
	w = n + -2
	aB = 0
	aC = base.B2i32(w != aB)
	x = b + 14
	if x&3 == aB {
		o = aC
		k = x
		l = w
		goto e
	}
	if w == 0 {
		o = aC
		k = x
		l = w
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == l2&255 {
		r = x
		s = w
		goto f
	}
	y = n + -3
	aD = 0
	aE = base.B2i32(y != aD)
	z = b + 15
	if z&3 == aD {
		o = aE
		k = z
		l = y
		goto e
	}
	if y == 0 {
		o = aE
		k = z
		l = y
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bg == l2&255 {
		r = z
		s = y
		goto f
	}
	aF = n + -4
	o = base.B2i32(aF != 0)
	k = b + 16
	l = aF
	goto e
y:
	aK = aJ + -1
	if aK != 0 {
		C = C + 1
		aJ = aK
		goto x
	}
	goto h
g:
	at = 0
	goto t
s:
	aZ = aY + -1
	if aZ != 0 {
		D = D + 4
		aY = aZ
		goto r
	}
	goto g
	goto g
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, b, ab, z, k, ac, d, g, o, l, aN, A, ad, n, ae int32
	var B, af, C, h, aO, ag, D, E, ah, p, q, F, f, aP, r, ai int32
	var G, H, I, J, aQ, aR, K, aj, ak, al, am, s, aS, aT, an, L int32
	var aU, t, ao, ap, aq, N, ar, O, P, as, at, au, u, aV, av, i int32
	var aw, ax, Q, R, v, S, aW, aX, ay, az, aA, T, U, aB, aY, aZ int32
	var aC, aD, V, W, a0, aE, X, Y, aF, w, a1, aG, x, aH, aI, Z int32
	var aa, aJ, a2, a3, aK, aL, aM, e, y int32
	_ = aP
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ab = j + b
	if c < ab {
		goto j
	}
	z = ab
k:
	k = l2 + 24
	ac = 1
	d = l0 + l1<<(uint(ac)%32)
	g = l0 + c<<(uint(ac)%32) + -2
	o = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aN == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = -1
		goto a
	}
	A = c - o
	if A < b {
		goto m
	}
	ad = A
n:
	n = 1
	ae = ad - b + n
	B = o << (uint(n) % 32)
	af = 2
	C = -1
	h = g
c:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k+aO&63))))
	D = ag << 1
	E = h + D
	if ag != 0 {
		goto o
	}
	ah = 5
p:
	switch ah {
	case 0:
		h = E
		goto c
	default:
		e = C
	case 5:
		goto q
	}
a:
	return e
j:
	z = c
	goto k
b:
	return (y - l0) >> 1
l:
	ar = -1
	if uint32(d) <= uint32(g) {
		e = ar
		goto a
	}
	if o < j {
		goto r
	}
	O = o
s:
	P = 0 - c
	if c <= b {
		goto t
	}
	as = 1
	at = b << (uint(as) % 32)
	au = -1
	u = g
d:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV&63))))
	i = u + av<<1
	if av != 0 {
		goto u
	}
	aw = 17
v:
	switch aw {
	case 0:
		u = i
		goto d
	default:
		e = au
		goto a
	case 17:
		goto w
	}
m:
	ad = b
	goto n
q:
	p = E
	q = h + (af - c<<(uint(n)%32)) + D
	F = h + (af - b<<(uint(n)%32)) + D
	f = 0
x:
	aP = base.B2i32(f < b)
	if f < b {
		goto y
	}
	r = f
z:
	if c <= r {
		goto e
	}
	ai = r << 1
	G = q
	H = l
	I = r
	J = F
A:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(H+ai))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(G+ai))))
	if aQ != aR {
		goto B
	}
	K = 2
	aj = I + 1
	if c == aj {
		goto e
	}
	G = G + K
	H = H + K
	I = aj
	J = J + K
	goto A
o:
	ah = base.B2i32(uint32(d) <= uint32(E))
	goto p
f:
	if uint32(N) < uint32(d) {
		h = N
		goto c
	}
	e = C
	goto a
C:
	return (p + (0-c)<<(uint(n)%32) + 2 - l0) >> 1
e:
	if b <= f {
		goto g
	}
	am = b - f
	s = f << 1
D:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l+s))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(q+s))))
	if aS != aT {
		goto E
	}
	an = am + -1
	if an == 0 {
		goto g
	}
	am = an
	s = s + 2
	goto D
y:
	r = b
	goto z
B:
	if f < b {
		goto F
	}
	ak = f
G:
	if I < z {
		goto H
	}
	al = J + ak<<1
I:
	N = al
	goto f
F:
	ak = b
	goto G
H:
	al = p + j<<1
	goto I
g:
	goto C
E:
	L = p + B
	if uint32(d) <= uint32(L) {
		e = C
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k+aU&63))))
	if t < ae {
		goto J
	}
	ao = t
K:
	if t != 0 {
		goto L
	}
	ap = 0
M:
	aq = L + ap<<1
	if t == 0 {
		p = aq
		q = q + B
		F = F + B
		f = A
		goto x
	}
	N = aq
	goto f
J:
	ao = ae
	goto K
L:
	ap = ao
	goto M
r:
	O = j
	goto s
t:
	if 0 < b {
		goto N
	}
	W = g
O:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k+a0&63))))
	X = W + aE<<1
	if aE != 0 {
		goto P
	}
	Y = 17
Q:
	if Y == 0 {
		W = X
		goto O
	}
	if Y != 17 {
		e = ar
		goto a
	}
	y = X + P<<1 + 2
	goto b
w:
	ax = 2
	Q = i + P<<1 + ax
	R = l + at
	v = i + ax
	S = b
R:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(v+(at-c<<(uint(as)%32))))))
	if aW == aX {
		goto S
	}
	if S < z {
		goto T
	}
	ay = v
U:
	V = ay
V:
	if uint32(V) < uint32(d) {
		u = V
		goto d
	}
	e = au
	goto a
u:
	aw = base.B2i32(uint32(d) <= uint32(i))
	goto v
W:
	if b < 1 {
		y = Q
		goto b
	}
	T = Q
	U = l
	aB = b
X:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aY != aZ {
		goto Y
	}
	aC = 2
	aD = aB + -1
	if aD == 0 {
		y = Q
		goto b
	}
	T = T + aC
	U = U + aC
	aB = aD
	goto X
S:
	az = 2
	aA = S + 1
	if c != aA {
		R = R + az
		v = v + az
		S = aA
		goto R
	}
	goto W
T:
	ay = i + j<<1
	goto U
Y:
	V = i + O<<1
	goto V
N:
	aF = -1
	w = g
h:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+a1&63))))
	x = w + aG<<1
	if aG != 0 {
		goto Z
	}
	aH = 17
aa:
	switch aH {
	case 0:
		w = x
		goto h
	default:
		e = aF
		goto a
	case 17:
		goto ab
	}
P:
	Y = base.B2i32(uint32(d) <= uint32(X))
	goto Q
i:
	e = aF
	goto a
ab:
	aI = x + P<<1 + 2
	Z = aI
	aa = l
	aJ = b
ac:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if a2 != a3 {
		goto ad
	}
	aK = 2
	aL = aJ + -1
	if aL == 0 {
		y = aI
		goto b
	}
	Z = Z + aK
	aa = aa + aK
	aJ = aL
	goto ac
Z:
	aH = base.B2i32(uint32(d) <= uint32(x))
	goto aa
ad:
	aM = x + O<<1
	if uint32(aM) < uint32(d) {
		w = aM
		goto h
	}
	goto i
	goto i
}
func Fn3240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, b, ab, z, k, ac, d, g, n, l, aN, A, ad, ae, o int32
	var B, af, C, h, aO, ag, D, E, ah, p, q, F, f, aP, r, ai int32
	var G, H, I, J, aQ, aR, K, aj, ak, al, am, s, aS, aT, an, L int32
	var aU, t, ao, ap, aq, N, ar, O, P, as, at, au, u, aV, av, i int32
	var aw, ax, Q, R, v, S, aW, aX, ay, az, aA, T, U, aB, aY, aZ int32
	var aC, aD, V, W, a0, aE, X, Y, aF, w, a1, aG, x, aH, aI, Z int32
	var aa, aJ, a2, a3, aK, aL, aM, e, y int32
	_ = aP
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ab = j + b
	if c < ab {
		goto j
	}
	z = ab
k:
	k = l2 + 24
	ac = 2
	d = l0 + l1<<(uint(ac)%32)
	g = l0 + c<<(uint(ac)%32) + -4
	n = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aN == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = -1
		goto a
	}
	A = c - n
	if A < b {
		goto m
	}
	ad = A
n:
	ae = ad - b + 1
	o = 2
	B = n << (uint(o) % 32)
	af = 4
	C = -1
	h = g
c:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k+aO&63))))
	D = ag << 2
	E = h + D
	if ag != 0 {
		goto o
	}
	ah = 5
p:
	switch ah {
	case 0:
		h = E
		goto c
	default:
		e = C
	case 5:
		goto q
	}
a:
	return e
j:
	z = c
	goto k
b:
	return (y - l0) >> 2
l:
	ar = -1
	if uint32(d) <= uint32(g) {
		e = ar
		goto a
	}
	if n < j {
		goto r
	}
	O = n
s:
	P = 0 - c
	if c <= b {
		goto t
	}
	as = 2
	at = b << (uint(as) % 32)
	au = -1
	u = g
d:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV&63))))
	i = u + av<<2
	if av != 0 {
		goto u
	}
	aw = 17
v:
	switch aw {
	case 0:
		u = i
		goto d
	default:
		e = au
		goto a
	case 17:
		goto w
	}
m:
	ad = b
	goto n
q:
	p = E
	q = h + (af - c<<(uint(o)%32)) + D
	F = h + (af - b<<(uint(o)%32)) + D
	f = 0
x:
	aP = base.B2i32(f < b)
	if f < b {
		goto y
	}
	r = f
z:
	if c <= r {
		goto e
	}
	ai = r << 2
	G = q
	H = l
	I = r
	J = F
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(H+ai)))
	aR = *(*int32)(unsafe.Add(a, uint32(G+ai)))
	if aQ != aR {
		goto B
	}
	K = 4
	aj = I + 1
	if c == aj {
		goto e
	}
	G = G + K
	H = H + K
	I = aj
	J = J + K
	goto A
o:
	ah = base.B2i32(uint32(d) <= uint32(E))
	goto p
f:
	if uint32(N) < uint32(d) {
		h = N
		goto c
	}
	e = C
	goto a
C:
	return (p + (0-c)<<(uint(o)%32) + 4 - l0) >> 2
e:
	if b <= f {
		goto g
	}
	am = b - f
	s = f << 2
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l+s)))
	aT = *(*int32)(unsafe.Add(a, uint32(q+s)))
	if aS != aT {
		goto E
	}
	an = am + -1
	if an == 0 {
		goto g
	}
	am = an
	s = s + 4
	goto D
y:
	r = b
	goto z
B:
	if f < b {
		goto F
	}
	ak = f
G:
	if I < z {
		goto H
	}
	al = J + ak<<2
I:
	N = al
	goto f
F:
	ak = b
	goto G
H:
	al = p + j<<2
	goto I
g:
	goto C
E:
	L = p + B
	if uint32(d) <= uint32(L) {
		e = C
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k+aU&63))))
	if t < ae {
		goto J
	}
	ao = t
K:
	if t != 0 {
		goto L
	}
	ap = 0
M:
	aq = L + ap<<2
	if t == 0 {
		p = aq
		q = q + B
		F = F + B
		f = A
		goto x
	}
	N = aq
	goto f
J:
	ao = ae
	goto K
L:
	ap = ao
	goto M
r:
	O = j
	goto s
t:
	if 0 < b {
		goto N
	}
	W = g
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k+a0&63))))
	X = W + aE<<2
	if aE != 0 {
		goto P
	}
	Y = 17
Q:
	if Y == 0 {
		W = X
		goto O
	}
	if Y != 17 {
		e = ar
		goto a
	}
	y = X + P<<2 + 4
	goto b
w:
	ax = 4
	Q = i + P<<2 + ax
	R = l + at
	v = i + ax
	S = b
R:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = *(*int32)(unsafe.Add(a, uint32(v+(at-c<<(uint(as)%32)))))
	if aW == aX {
		goto S
	}
	if S < z {
		goto T
	}
	ay = v
U:
	V = ay
V:
	if uint32(V) < uint32(d) {
		u = V
		goto d
	}
	e = au
	goto a
u:
	aw = base.B2i32(uint32(d) <= uint32(i))
	goto v
W:
	if b < 1 {
		y = Q
		goto b
	}
	T = Q
	U = l
	aB = b
X:
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aY != aZ {
		goto Y
	}
	aC = 4
	aD = aB + -1
	if aD == 0 {
		y = Q
		goto b
	}
	T = T + aC
	U = U + aC
	aB = aD
	goto X
S:
	az = 4
	aA = S + 1
	if c != aA {
		R = R + az
		v = v + az
		S = aA
		goto R
	}
	goto W
T:
	ay = i + j<<2
	goto U
Y:
	V = i + O<<2
	goto V
N:
	aF = -1
	w = g
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+a1&63))))
	x = w + aG<<2
	if aG != 0 {
		goto Z
	}
	aH = 17
aa:
	switch aH {
	case 0:
		w = x
		goto h
	default:
		e = aF
		goto a
	case 17:
		goto ab
	}
P:
	Y = base.B2i32(uint32(d) <= uint32(X))
	goto Q
i:
	e = aF
	goto a
ab:
	aI = x + P<<2 + 4
	Z = aI
	aa = l
	aJ = b
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a2 != a3 {
		goto ad
	}
	aK = 4
	aL = aJ + -1
	if aL == 0 {
		y = aI
		goto b
	}
	Z = Z + aK
	aa = aa + aK
	aJ = aL
	goto ac
Z:
	aH = base.B2i32(uint32(d) <= uint32(x))
	goto aa
ad:
	aM = x + O<<2
	if uint32(aM) < uint32(d) {
		w = aM
		goto h
	}
	goto i
	goto i
}
func Fn3326(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, av, aw, r, C, D, s, E, F, k, l, G, H, ax, e, I int32
	var ay, n, J, K, t, L, N, o, O, P, az, aA, aB, aC, aD, f int32
	var aE, g, h, aF, aG, aH, aI, aJ, u, v, Q, R, w, S, T, aK int32
	var aL, U, V, b, W, aM, x, X, Y, y, Z, aa, p, ab, ac, ad int32
	var ae, af, ag, z, ah, aN, ai, aO, i, aj, ak, al, am, an, ao, A int32
	var ap, aq, B, ar, as, j, q, at, au, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch av {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if d == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&2 != 0 {
		goto t
	}
s:
	Fn4147(m, 16960581, 3284)
	a = m.M
	f = 0
u:
	if f == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = Fn2461(m, aE)
	a = m.M
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto v
	}
	v = 0
w:
	Q = 20227892
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	if w&4 == R {
		V = S
		goto x
	}
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	aK = *(*int32)(unsafe.Add(a, uint32(T+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = aK + aL
	V = S + U<<2 + (U+3)&-4 + 4
x:
	b = Fn4221(m, V, (int32(uint32(w)>>14)&1+base.B2i32(w&24 != R))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = Q
	W = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = W + 1
y:
	Fn2197(m, b)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aM&4 == 0 {
		goto f
	}
	Fn1893(m, b, Q)
	a = m.M
f:
	if b == 0 {
		i = v
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	if aa != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = b + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = b + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aN&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	ai = ad + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	return b
a:
	return c
r:
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		n = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = ay
z:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = N
	if N != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		c = e
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		c = e
		goto a
	}
	Fn2144(m, o)
	a = m.M
	return e
q:
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aw, 17007087)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto m
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	if F != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == k {
		c = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		c = k
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		c = k
		goto a
	}
	Fn2144(m, l)
	a = m.M
	return 0
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto n
	}
	Fn2144(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto o
	}
	Fn2144(m, B)
	a = m.M
o:
	j = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q == j {
		c = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		c = j
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		c = j
		goto a
	}
	Fn2144(m, q)
	a = m.M
	c = j
	goto a
t:
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aD = Fn2575(m, aB, aC)
	a = m.M
	f = aD
	goto u
g:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	if g == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	if i == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
e:
	i = 0
	goto g
v:
	if h == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if aG&2 != 0 {
		goto B
	}
A:
	Fn4147(m, 16960581, 3284)
	a = m.M
	u = 0
C:
	if u != 0 {
		v = u
		goto w
	}
	goto e
B:
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = Fn2575(m, aH, aI)
	a = m.M
	u = aJ
	goto C
}
func Fn3666(m *base.Module, l0 int32) int32 {
	a := m.M
	var aw, cJ, fy, fz, b, fA, fB, e, cK, fC, a5, fD, fE, fF, a6, cL int32
	var cM, fG, O, a7, cN, cO, ax, fH, fI, f, cP, fJ, a8, fK, fL, fM int32
	var a9, cQ, cR, fN, P, ba, cS, cT, ay, fO, fP, g, cU, fQ, bb, fR int32
	var fS, fT, bc, cV, cW, fU, Q, bd, cX, cY, az, fV, fW, h, cZ, fX int32
	var be, fY, fZ, f0, bf, c0, c1, f1, R, bg, c2, c3, aA, f2, f3, i int32
	var c4, f4, bh, f5, f6, f7, bi, c5, c6, f8, S, bj, c7, c8, aB, f9 int32
	var ga, j, c9, gb, bk, gc, gd, ge, bl, da, db, gf, T, bm, dc, dd int32
	var aC, gg, gh, k, de, gi, bn, gj, gk, gl, bo, df, dg, gm, U, bp int32
	var dh, di, aD, gn, gp, l, dj, gq, bq, gr, gs, gt, br, dk, dl, gu int32
	var V, bs, dm, dn, aE, gv, gw, n, do, gx, bt, gy, gz, gA, bu, dp int32
	var dq, gB, W, bv, dr, ds, aF, gC, gD, o, dt, gE, bw, gF, gG, gH int32
	var bx, du, dv, gI, X, by, dw, dx, aG, gJ, gK, p, dy, gL, bz, gM int32
	var gN, gO, bA, dz, dA, gP, Y, bB, dB, dC, aH, gQ, gR, q, dD, gS int32
	var bC, gT, gU, gV, bD, dE, dF, gW, Z, bE, dG, dH, aI, gX, gY, r int32
	var dI, gZ, bF, g0, g1, g2, bG, dJ, dK, g3, aa, bH, dL, dM, aJ, g4 int32
	var g5, s, dN, g6, bI, g7, g8, g9, bJ, dO, dP, ha, ab, bK, dQ, dR int32
	var aK, hb, hc, t, dS, hd, bL, he, hf, hg, bM, dT, dU, hh, ac, bN int32
	var dV, dW, aL, hi, hj, u, dX, hk, bO, hl, hm, hn, bP, dY, dZ, ho int32
	var ad, bQ, d0, d1, aM, hp, hq, v, d2, hr, bR, hs, ht, hu, bS, d3 int32
	var d4, hv, ae, bT, d5, d6, aN, hw, hx, w, d7, hy, bU, hz, hA, hB int32
	var bV, d8, d9, hC, af, bW, ea, eb, aO, hD, hE, x, ec, hF, bX, hG int32
	var hH, hI, bY, ed, ee, hJ, ag, bZ, ef, eg, aP, hK, hL, y, eh, hM int32
	var b0, hN, hO, hP, b1, ei, ej, hQ, ah, b2, ek, el, aQ, hR, hS, z int32
	var em, hT, b3, hU, hV, hW, b4, en, eo, hX, ai, b5, ep, eq, aR, hY int32
	var hZ, A, er, h0, b6, h1, h2, h3, b7, es, et, h4, aj, b8, eu, ev int32
	var aS, h5, h6, B, ew, h7, b9, h8, h9, ia, ca, ex, ey, ib, ak, cb int32
	var ez, eA, aT, ic, id, C, eB, ie, cc, ig, ih, ii, cd, eC, eD, ij int32
	var al, ce, eE, eF, aU, ik, il, D, eG, im, cf, in, io, ip, cg, eH int32
	var eI, iq, am, ch, eJ, eK, aV, ir, is, E, eL, it, ci, iu, iv, iw int32
	var cj, eM, eN, ix, an, ck, eO, eP, aW, iy, iz, F, eQ, iA, cl, iB int32
	var iC, iD, cm, eR, eS, iE, ao, cn, eT, eU, aX, iF, iG, G, eV, iH int32
	var co, iI, iJ, iK, cp, eW, eX, iL, ap, cq, eY, eZ, aY, iM, iN, H int32
	var e0, iO, cr, iP, iQ, iR, cs, e1, e2, iS, aq, ct, e3, e4, aZ, iT int32
	var iU, I, e5, iV, cu, iW, iX, iY, cv, e6, e7, iZ, ar, cw, e8, e9 int32
	var a0, i0, i1, J, fa, i2, cx, i3, i4, i5, cy, fb, fc, i6, as, cz int32
	var fd, fe, a1, i7, i8, K, ff, i9, cA, ja, jb, jc, cB, fg, fh, jd int32
	var at, cC, fi, fj, a2, je, jf, L, fk, jg, cD, jh, ji, jj, cE, fl int32
	var fm, jk, au, cF, fn, fo, a3, jl, d, jm, N, fp, jn, cG, jo, jp int32
	var jq, cH, fq, fr, jr, av, cI, fs, ft, a4, fu, fv, fw, fx, c int32
	aw = Fn2096(m, 20231076, 1013)
	a = m.M
	if aw == 0 {
		return 0
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if cJ == 20198044 {
		goto J
	}
	fy = Fn2627(m, cJ, 20198044)
	a = m.M
	if fy != 0 {
		goto J
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	b = 0
at:
	fA = 20198636
	fB = m.G0
	e = fB - 16
	m.G0 = e
	cK = Fn3052(m, 16920033)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cK
	if cK != 0 {
		goto au
	}
	ax = -1
b:
	m.G0 = e + 16
	if ax < 0 {
		c = 0
		goto a
	}
	fH = 20214836
	fI = m.G0
	f = fI - 16
	m.G0 = f
	cP = Fn3052(m, 16838192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cP
	if cP != 0 {
		goto av
	}
	ay = -1
c:
	m.G0 = f + 16
	if ay < 0 {
		c = 0
		goto a
	}
	fO = 20199428
	fP = m.G0
	g = fP - 16
	m.G0 = g
	cU = Fn3052(m, 16949008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cU
	if cU != 0 {
		goto aw
	}
	az = -1
d:
	m.G0 = g + 16
	if az < 0 {
		c = 0
		goto a
	}
	fV = 20150632
	fW = m.G0
	h = fW - 16
	m.G0 = h
	cZ = Fn3052(m, 16915469)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cZ
	if cZ != 0 {
		goto ax
	}
	aA = -1
e:
	m.G0 = h + 16
	if aA < 0 {
		c = 0
		goto a
	}
	f2 = 20150616
	f3 = m.G0
	i = f3 - 16
	m.G0 = i
	c4 = Fn3052(m, 16909273)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c4
	if c4 != 0 {
		goto ay
	}
	aB = -1
f:
	m.G0 = i + 16
	if aB < 0 {
		c = 0
		goto a
	}
	f9 = 20150792
	ga = m.G0
	j = ga - 16
	m.G0 = j
	c9 = Fn3052(m, 16892693)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c9
	if c9 != 0 {
		goto az
	}
	aC = -1
g:
	m.G0 = j + 16
	if aC < 0 {
		c = 0
		goto a
	}
	gg = 20196468
	gh = m.G0
	k = gh - 16
	m.G0 = k
	de = Fn3052(m, 16786210)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = de
	if de != 0 {
		goto aA
	}
	aD = -1
h:
	m.G0 = k + 16
	if aD < 0 {
		c = 0
		goto a
	}
	gn = 20152128
	gp = m.G0
	l = gp - 16
	m.G0 = l
	dj = Fn3052(m, 16784489)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dj
	if dj != 0 {
		goto aB
	}
	aE = -1
i:
	m.G0 = l + 16
	if aE < 0 {
		c = 0
		goto a
	}
	gv = 20154224
	gw = m.G0
	n = gw - 16
	m.G0 = n
	do = Fn3052(m, 16841824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = do
	if do != 0 {
		goto aC
	}
	aF = -1
j:
	m.G0 = n + 16
	if aF < 0 {
		c = 0
		goto a
	}
	gC = 20185076
	gD = m.G0
	o = gD - 16
	m.G0 = o
	dt = Fn3052(m, 16943141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dt
	if dt != 0 {
		goto aD
	}
	aG = -1
k:
	m.G0 = o + 16
	if aG < 0 {
		c = 0
		goto a
	}
	gJ = 20158236
	gK = m.G0
	p = gK - 16
	m.G0 = p
	dy = Fn3052(m, 16785236)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dy
	if dy != 0 {
		goto aE
	}
	aH = -1
l:
	m.G0 = p + 16
	if aH < 0 {
		c = 0
		goto a
	}
	gQ = 20190240
	gR = m.G0
	q = gR - 16
	m.G0 = q
	dD = Fn3052(m, 16798665)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dD
	if dD != 0 {
		goto aF
	}
	aI = -1
m:
	m.G0 = q + 16
	if aI < 0 {
		c = 0
		goto a
	}
	gX = 20161632
	gY = m.G0
	r = gY - 16
	m.G0 = r
	dI = Fn3052(m, 16914600)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dI
	if dI != 0 {
		goto aG
	}
	aJ = -1
n:
	m.G0 = r + 16
	if aJ < 0 {
		c = 0
		goto a
	}
	g4 = 20230320
	g5 = m.G0
	s = g5 - 16
	m.G0 = s
	dN = Fn3052(m, 16865429)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dN
	if dN != 0 {
		goto aH
	}
	aK = -1
o:
	m.G0 = s + 16
	if aK < 0 {
		c = 0
		goto a
	}
	hb = 20182860
	hc = m.G0
	t = hc - 16
	m.G0 = t
	dS = Fn3052(m, 16802750)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = dS
	if dS != 0 {
		goto aI
	}
	aL = -1
p:
	m.G0 = t + 16
	if aL < 0 {
		c = 0
		goto a
	}
	hi = 20193232
	hj = m.G0
	u = hj - 16
	m.G0 = u
	dX = Fn3052(m, 16798312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dX
	if dX != 0 {
		goto aJ
	}
	aM = -1
q:
	m.G0 = u + 16
	if aM < 0 {
		c = 0
		goto a
	}
	hp = 20214160
	hq = m.G0
	v = hq - 16
	m.G0 = v
	d2 = Fn3052(m, 16796765)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d2
	if d2 != 0 {
		goto aK
	}
	aN = -1
r:
	m.G0 = v + 16
	if aN < 0 {
		c = 0
		goto a
	}
	hw = 20161212
	hx = m.G0
	w = hx - 16
	m.G0 = w
	d7 = Fn3052(m, 16781529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d7
	if d7 != 0 {
		goto aL
	}
	aO = -1
s:
	m.G0 = w + 16
	if aO < 0 {
		c = 0
		goto a
	}
	hD = 20189268
	hE = m.G0
	x = hE - 16
	m.G0 = x
	ec = Fn3052(m, 16791339)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ec
	if ec != 0 {
		goto aM
	}
	aP = -1
t:
	m.G0 = x + 16
	if aP < 0 {
		c = 0
		goto a
	}
	hK = 20187664
	hL = m.G0
	y = hL - 16
	m.G0 = y
	eh = Fn3052(m, 16788568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = eh
	if eh != 0 {
		goto aN
	}
	aQ = -1
u:
	m.G0 = y + 16
	if aQ < 0 {
		c = 0
		goto a
	}
	hR = 20230592
	hS = m.G0
	z = hS - 16
	m.G0 = z
	em = Fn3052(m, 16874861)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = em
	if em != 0 {
		goto aO
	}
	aR = -1
v:
	m.G0 = z + 16
	if aR < 0 {
		c = 0
		goto a
	}
	hY = 20217688
	hZ = m.G0
	A = hZ - 16
	m.G0 = A
	er = Fn3052(m, 16801820)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = er
	if er != 0 {
		goto aP
	}
	aS = -1
w:
	m.G0 = A + 16
	if aS < 0 {
		c = 0
		goto a
	}
	h5 = 20211424
	h6 = m.G0
	B = h6 - 16
	m.G0 = B
	ew = Fn3052(m, 16930080)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ew
	if ew != 0 {
		goto aQ
	}
	aT = -1
x:
	m.G0 = B + 16
	if aT < 0 {
		c = 0
		goto a
	}
	ic = 20161920
	id = m.G0
	C = id - 16
	m.G0 = C
	eB = Fn3052(m, 16950717)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = eB
	if eB != 0 {
		goto aR
	}
	aU = -1
y:
	m.G0 = C + 16
	if aU < 0 {
		c = 0
		goto a
	}
	ik = 20212492
	il = m.G0
	D = il - 16
	m.G0 = D
	eG = Fn3052(m, 16893927)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eG
	if eG != 0 {
		goto aS
	}
	aV = -1
z:
	m.G0 = D + 16
	if aV < 0 {
		c = 0
		goto a
	}
	ir = 20213584
	is = m.G0
	E = is - 16
	m.G0 = E
	eL = Fn3052(m, 16797689)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eL
	if eL != 0 {
		goto aT
	}
	aW = -1
A:
	m.G0 = E + 16
	if aW < 0 {
		c = 0
		goto a
	}
	iy = 20214992
	iz = m.G0
	F = iz - 16
	m.G0 = F
	eQ = Fn3052(m, 16936584)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eQ
	if eQ != 0 {
		goto aU
	}
	aX = -1
B:
	m.G0 = F + 16
	if aX < 0 {
		c = 0
		goto a
	}
	iF = 20185492
	iG = m.G0
	G = iG - 16
	m.G0 = G
	eV = Fn3052(m, 16943168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eV
	if eV != 0 {
		goto aV
	}
	aY = -1
C:
	m.G0 = G + 16
	if aY < 0 {
		c = 0
		goto a
	}
	iM = 20225472
	iN = m.G0
	H = iN - 16
	m.G0 = H
	e0 = Fn3052(m, 16859831)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = e0
	if e0 != 0 {
		goto aW
	}
	aZ = -1
D:
	m.G0 = H + 16
	if aZ < 0 {
		c = 0
		goto a
	}
	iT = 20220880
	iU = m.G0
	I = iU - 16
	m.G0 = I
	e5 = Fn3052(m, 16867604)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = e5
	if e5 != 0 {
		goto aX
	}
	a0 = -1
E:
	m.G0 = I + 16
	if a0 < 0 {
		c = 0
		goto a
	}
	i0 = 20216096
	i1 = m.G0
	J = i1 - 16
	m.G0 = J
	fa = Fn3052(m, 16924954)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = fa
	if fa != 0 {
		goto aY
	}
	a1 = -1
F:
	m.G0 = J + 16
	if a1 < 0 {
		c = 0
		goto a
	}
	i7 = 20217284
	i8 = m.G0
	K = i8 - 16
	m.G0 = K
	ff = Fn3052(m, 16917849)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ff
	if ff != 0 {
		goto aZ
	}
	a2 = -1
G:
	m.G0 = K + 16
	if a2 < 0 {
		c = 0
		goto a
	}
	je = 20230864
	jf = m.G0
	L = jf - 16
	m.G0 = L
	fk = Fn3052(m, 16874645)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fk
	if fk != 0 {
		goto a0
	}
	a3 = -1
H:
	m.G0 = L + 16
	if a3 < 0 {
		c = 0
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	if jl == 0 {
		goto a1
	}
	d = 20150632
a2:
	jm = m.G0
	N = jm - 16
	m.G0 = N
	fp = Fn3052(m, 16966298)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fp
	if fp != 0 {
		goto a3
	}
	a4 = -1
I:
	m.G0 = N + 16
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto K
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto K
	}
	Fn2144(m, d)
	a = m.M
K:
	fw = 0
	if a4 < fw {
		goto a4
	}
	fx = aw
a5:
	c = fx
a:
	return c
J:
	fz = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	b = fz
	goto at
au:
	fC = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, fC, e+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if fD&32 != 0 {
		goto a6
	}
	if a5 == 20193232 {
		goto a7
	}
	fE = Fn2627(m, a5, 20193232)
	a = m.M
	if fE == 0 {
		goto a8
	}
a7:
	fF = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, fF, 16792923)
	a = m.M
	O = -1
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cN {
		ax = O
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cO
	if cO != 0 {
		ax = O
		goto b
	}
	Fn2144(m, a7)
	a = m.M
	ax = O
	goto b
a6:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cL {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cL + 1
a9:
	cM = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < cM {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = cM + 1
ba:
	fG = Fn1792(m, b, a6, fA)
	a = m.M
	O = fG
	goto L
a8:
	Fn4147(m, 16960634, 2799)
	a = m.M
	O = -1
	goto L
av:
	fJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, fJ, f+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if fK&32 != 0 {
		goto bb
	}
	if a8 == 20193232 {
		goto bc
	}
	fL = Fn2627(m, a8, 20193232)
	a = m.M
	if fL == 0 {
		goto bd
	}
bc:
	fM = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, fM, 16792923)
	a = m.M
	P = -1
M:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cS {
		ay = P
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cT
	if cT != 0 {
		ay = P
		goto c
	}
	Fn2144(m, ba)
	a = m.M
	ay = P
	goto c
bb:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cQ + 1
be:
	cR = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < cR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = cR + 1
bf:
	fN = Fn1792(m, b, a9, fH)
	a = m.M
	P = fN
	goto M
bd:
	Fn4147(m, 16960634, 2799)
	a = m.M
	P = -1
	goto M
aw:
	fQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, fQ, g+12)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if fR&32 != 0 {
		goto bg
	}
	if bb == 20193232 {
		goto bh
	}
	fS = Fn2627(m, bb, 20193232)
	a = m.M
	if fS == 0 {
		goto bi
	}
bh:
	fT = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, fT, 16792923)
	a = m.M
	Q = -1
N:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cX {
		az = Q
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cY
	if cY != 0 {
		az = Q
		goto d
	}
	Fn2144(m, bd)
	a = m.M
	az = Q
	goto d
bg:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cV {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cV + 1
bj:
	cW = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < cW {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = cW + 1
bk:
	fU = Fn1792(m, b, bc, fO)
	a = m.M
	Q = fU
	goto N
bi:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Q = -1
	goto N
ax:
	fX = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, fX, h+12)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if fY&32 != 0 {
		goto bl
	}
	if be == 20193232 {
		goto bm
	}
	fZ = Fn2627(m, be, 20193232)
	a = m.M
	if fZ == 0 {
		goto bn
	}
bm:
	f0 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, f0, 16792923)
	a = m.M
	R = -1
O:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		aA = R
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = c3
	if c3 != 0 {
		aA = R
		goto e
	}
	Fn2144(m, bg)
	a = m.M
	aA = R
	goto e
bl:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c0 + 1
bo:
	c1 = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < c1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = c1 + 1
bp:
	f1 = Fn1792(m, b, bf, fV)
	a = m.M
	R = f1
	goto O
bn:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto O
ay:
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, f4, i+12)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if f5&32 != 0 {
		goto bq
	}
	if bh == 20193232 {
		goto br
	}
	f6 = Fn2627(m, bh, 20193232)
	a = m.M
	if f6 == 0 {
		goto bs
	}
br:
	f7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, f7, 16792923)
	a = m.M
	S = -1
P:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < c7 {
		aB = S
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = c8
	if c8 != 0 {
		aB = S
		goto f
	}
	Fn2144(m, bj)
	a = m.M
	aB = S
	goto f
bq:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c5 + 1
bt:
	c6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = c6 + 1
bu:
	f8 = Fn1792(m, b, bi, f2)
	a = m.M
	S = f8
	goto P
bs:
	Fn4147(m, 16960634, 2799)
	a = m.M
	S = -1
	goto P
az:
	gb = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gb, j+12)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if gc&32 != 0 {
		goto bv
	}
	if bk == 20193232 {
		goto bw
	}
	gd = Fn2627(m, bk, 20193232)
	a = m.M
	if gd == 0 {
		goto bx
	}
bw:
	ge = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ge, 16792923)
	a = m.M
	T = -1
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dc {
		aC = T
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd
	if dd != 0 {
		aC = T
		goto g
	}
	Fn2144(m, bm)
	a = m.M
	aC = T
	goto g
bv:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < da {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = da + 1
by:
	db = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < db {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = db + 1
bz:
	gf = Fn1792(m, b, bl, f9)
	a = m.M
	T = gf
	goto Q
bx:
	Fn4147(m, 16960634, 2799)
	a = m.M
	T = -1
	goto Q
aA:
	gi = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gi, k+12)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if gj&32 != 0 {
		goto bA
	}
	if bn == 20193232 {
		goto bB
	}
	gk = Fn2627(m, bn, 20193232)
	a = m.M
	if gk == 0 {
		goto bC
	}
bB:
	gl = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gl, 16792923)
	a = m.M
	U = -1
R:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		aD = U
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = di
	if di != 0 {
		aD = U
		goto h
	}
	Fn2144(m, bp)
	a = m.M
	aD = U
	goto h
bA:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < df {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = df + 1
bD:
	dg = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < dg {
		goto bE
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = dg + 1
bE:
	gm = Fn1792(m, b, bo, gg)
	a = m.M
	U = gm
	goto R
bC:
	Fn4147(m, 16960634, 2799)
	a = m.M
	U = -1
	goto R
aB:
	gq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gq, l+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if gr&32 != 0 {
		goto bF
	}
	if bq == 20193232 {
		goto bG
	}
	gs = Fn2627(m, bq, 20193232)
	a = m.M
	if gs == 0 {
		goto bH
	}
bG:
	gt = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gt, 16792923)
	a = m.M
	V = -1
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dm {
		aE = V
		goto i
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dn
	if dn != 0 {
		aE = V
		goto i
	}
	Fn2144(m, bs)
	a = m.M
	aE = V
	goto i
bF:
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dk {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dk + 1
bI:
	dl = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < dl {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = dl + 1
bJ:
	gu = Fn1792(m, b, br, gn)
	a = m.M
	V = gu
	goto S
bH:
	Fn4147(m, 16960634, 2799)
	a = m.M
	V = -1
	goto S
aC:
	gx = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gx, n+12)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bt+87))))
	if gy&32 != 0 {
		goto bK
	}
	if bt == 20193232 {
		goto bL
	}
	gz = Fn2627(m, bt, 20193232)
	a = m.M
	if gz == 0 {
		goto bM
	}
bL:
	gA = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gA, 16792923)
	a = m.M
	W = -1
T:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dr {
		aF = W
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ds
	if ds != 0 {
		aF = W
		goto j
	}
	Fn2144(m, bv)
	a = m.M
	aF = W
	goto j
bK:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dp {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dp + 1
bN:
	dq = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = dq + 1
bO:
	gB = Fn1792(m, b, bu, gv)
	a = m.M
	W = gB
	goto T
bM:
	Fn4147(m, 16960634, 2799)
	a = m.M
	W = -1
	goto T
aD:
	gE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gE, o+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bw+87))))
	if gF&32 != 0 {
		goto bP
	}
	if bw == 20193232 {
		goto bQ
	}
	gG = Fn2627(m, bw, 20193232)
	a = m.M
	if gG == 0 {
		goto bR
	}
bQ:
	gH = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gH, 16792923)
	a = m.M
	X = -1
U:
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dw {
		aG = X
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dx
	if dx != 0 {
		aG = X
		goto k
	}
	Fn2144(m, by)
	a = m.M
	aG = X
	goto k
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < du {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = du + 1
bS:
	dv = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < dv {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = dv + 1
bT:
	gI = Fn1792(m, b, bx, gC)
	a = m.M
	X = gI
	goto U
bR:
	Fn4147(m, 16960634, 2799)
	a = m.M
	X = -1
	goto U
aE:
	gL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gL, p+12)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bz+87))))
	if gM&32 != 0 {
		goto bU
	}
	if bz == 20193232 {
		goto bV
	}
	gN = Fn2627(m, bz, 20193232)
	a = m.M
	if gN == 0 {
		goto bW
	}
bV:
	gO = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gO, 16792923)
	a = m.M
	Y = -1
V:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		aH = Y
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dC
	if dC != 0 {
		aH = Y
		goto l
	}
	Fn2144(m, bB)
	a = m.M
	aH = Y
	goto l
bU:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dz {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dz + 1
bX:
	dA = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < dA {
		goto bY
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = dA + 1
bY:
	gP = Fn1792(m, b, bA, gJ)
	a = m.M
	Y = gP
	goto V
bW:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Y = -1
	goto V
aF:
	gS = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gS, q+12)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bC+87))))
	if gT&32 != 0 {
		goto bZ
	}
	if bC == 20193232 {
		goto b0
	}
	gU = Fn2627(m, bC, 20193232)
	a = m.M
	if gU == 0 {
		goto b1
	}
b0:
	gV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, gV, 16792923)
	a = m.M
	Z = -1
W:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dG {
		aI = Z
		goto m
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH
	if dH != 0 {
		aI = Z
		goto m
	}
	Fn2144(m, bE)
	a = m.M
	aI = Z
	goto m
bZ:
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dE + 1
b2:
	dF = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < dF {
		goto b3
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = dF + 1
b3:
	gW = Fn1792(m, b, bD, gQ)
	a = m.M
	Z = gW
	goto W
b1:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Z = -1
	goto W
aG:
	gZ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, gZ, r+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if g0&32 != 0 {
		goto b4
	}
	if bF == 20193232 {
		goto b5
	}
	g1 = Fn2627(m, bF, 20193232)
	a = m.M
	if g1 == 0 {
		goto b6
	}
b5:
	g2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, g2, 16792923)
	a = m.M
	aa = -1
X:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dL {
		aJ = aa
		goto n
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dM
	if dM != 0 {
		aJ = aa
		goto n
	}
	Fn2144(m, bH)
	a = m.M
	aJ = aa
	goto n
b4:
	bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dJ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dJ + 1
b7:
	dK = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dK {
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dK + 1
b8:
	g3 = Fn1792(m, b, bG, gX)
	a = m.M
	aa = g3
	goto X
b6:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aa = -1
	goto X
aH:
	g6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, g6, s+12)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if g7&32 != 0 {
		goto b9
	}
	if bI == 20193232 {
		goto ca
	}
	g8 = Fn2627(m, bI, 20193232)
	a = m.M
	if g8 == 0 {
		goto cb
	}
ca:
	g9 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, g9, 16792923)
	a = m.M
	ab = -1
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dQ {
		aK = ab
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = dR
	if dR != 0 {
		aK = ab
		goto o
	}
	Fn2144(m, bK)
	a = m.M
	aK = ab
	goto o
b9:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dO + 1
cc:
	dP = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < dP {
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = dP + 1
cd:
	ha = Fn1792(m, b, bJ, g4)
	a = m.M
	ab = ha
	goto Y
cb:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ab = -1
	goto Y
aI:
	hd = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hd, t+12)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bL+87))))
	if he&32 != 0 {
		goto ce
	}
	if bL == 20193232 {
		goto cf
	}
	hf = Fn2627(m, bL, 20193232)
	a = m.M
	if hf == 0 {
		goto cg
	}
cf:
	hg = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hg, 16792923)
	a = m.M
	ac = -1
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dV {
		aL = ac
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = dW
	if dW != 0 {
		aL = ac
		goto p
	}
	Fn2144(m, bN)
	a = m.M
	aL = ac
	goto p
ce:
	bM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dT {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dT + 1
ch:
	dU = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < dU {
		goto ci
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = dU + 1
ci:
	hh = Fn1792(m, b, bM, hb)
	a = m.M
	ac = hh
	goto Z
cg:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ac = -1
	goto Z
aJ:
	hk = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hk, u+12)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if hl&32 != 0 {
		goto cj
	}
	if bO == 20193232 {
		goto ck
	}
	hm = Fn2627(m, bO, 20193232)
	a = m.M
	if hm == 0 {
		goto cl
	}
ck:
	hn = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hn, 16792923)
	a = m.M
	ad = -1
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d0 {
		aM = ad
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d1
	if d1 != 0 {
		aM = ad
		goto q
	}
	Fn2144(m, bQ)
	a = m.M
	aM = ad
	goto q
cj:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dY + 1
cm:
	dZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < dZ {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = dZ + 1
cn:
	ho = Fn1792(m, b, bP, hi)
	a = m.M
	ad = ho
	goto aa
cl:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ad = -1
	goto aa
aK:
	hr = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hr, v+12)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if hs&32 != 0 {
		goto co
	}
	if bR == 20193232 {
		goto cp
	}
	ht = Fn2627(m, bR, 20193232)
	a = m.M
	if ht == 0 {
		goto cq
	}
cp:
	hu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hu, 16792923)
	a = m.M
	ae = -1
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d5 {
		aN = ae
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = d6
	if d6 != 0 {
		aN = ae
		goto r
	}
	Fn2144(m, bT)
	a = m.M
	aN = ae
	goto r
co:
	bS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d3 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d3 + 1
cr:
	d4 = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < d4 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = d4 + 1
cs:
	hv = Fn1792(m, b, bS, hp)
	a = m.M
	ae = hv
	goto ab
cq:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ae = -1
	goto ab
aL:
	hy = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hy, w+12)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bU+87))))
	if hz&32 != 0 {
		goto ct
	}
	if bU == 20193232 {
		goto cu
	}
	hA = Fn2627(m, bU, 20193232)
	a = m.M
	if hA == 0 {
		goto cv
	}
cu:
	hB = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hB, 16792923)
	a = m.M
	af = -1
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ea {
		aO = af
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eb
	if eb != 0 {
		aO = af
		goto s
	}
	Fn2144(m, bW)
	a = m.M
	aO = af
	goto s
ct:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d8 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d8 + 1
cw:
	d9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < d9 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = d9 + 1
cx:
	hC = Fn1792(m, b, bV, hw)
	a = m.M
	af = hC
	goto ac
cv:
	Fn4147(m, 16960634, 2799)
	a = m.M
	af = -1
	goto ac
aM:
	hF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hF, x+12)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if hG&32 != 0 {
		goto cy
	}
	if bX == 20193232 {
		goto cz
	}
	hH = Fn2627(m, bX, 20193232)
	a = m.M
	if hH == 0 {
		goto cA
	}
cz:
	hI = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hI, 16792923)
	a = m.M
	ag = -1
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ef {
		aP = ag
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eg
	if eg != 0 {
		aP = ag
		goto t
	}
	Fn2144(m, bZ)
	a = m.M
	aP = ag
	goto t
cy:
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ed {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ed + 1
cB:
	ee = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < ee {
		goto cC
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ee + 1
cC:
	hJ = Fn1792(m, b, bY, hD)
	a = m.M
	ag = hJ
	goto ad
cA:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ag = -1
	goto ad
aN:
	hM = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hM, y+12)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if hN&32 != 0 {
		goto cD
	}
	if b0 == 20193232 {
		goto cE
	}
	hO = Fn2627(m, b0, 20193232)
	a = m.M
	if hO == 0 {
		goto cF
	}
cE:
	hP = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hP, 16792923)
	a = m.M
	ah = -1
ae:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ek {
		aQ = ah
		goto u
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = el
	if el != 0 {
		aQ = ah
		goto u
	}
	Fn2144(m, b2)
	a = m.M
	aQ = ah
	goto u
cD:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ei {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ei + 1
cG:
	ej = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < ej {
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = ej + 1
cH:
	hQ = Fn1792(m, b, b1, hK)
	a = m.M
	ah = hQ
	goto ae
cF:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ah = -1
	goto ae
aO:
	hT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, hT, z+12)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(b3+87))))
	if hU&32 != 0 {
		goto cI
	}
	if b3 == 20193232 {
		goto cJ
	}
	hV = Fn2627(m, b3, 20193232)
	a = m.M
	if hV == 0 {
		goto cK
	}
cJ:
	hW = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, hW, 16792923)
	a = m.M
	ai = -1
af:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ep {
		aR = ai
		goto v
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = eq
	if eq != 0 {
		aR = ai
		goto v
	}
	Fn2144(m, b5)
	a = m.M
	aR = ai
	goto v
cI:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < en {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = en + 1
cL:
	eo = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < eo {
		goto cM
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = eo + 1
cM:
	hX = Fn1792(m, b, b4, hR)
	a = m.M
	ai = hX
	goto af
cK:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ai = -1
	goto af
aP:
	h0 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, h0, A+12)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if h1&32 != 0 {
		goto cN
	}
	if b6 == 20193232 {
		goto cO
	}
	h2 = Fn2627(m, b6, 20193232)
	a = m.M
	if h2 == 0 {
		goto cP
	}
cO:
	h3 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, h3, 16792923)
	a = m.M
	aj = -1
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eu {
		aS = aj
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ev
	if ev != 0 {
		aS = aj
		goto w
	}
	Fn2144(m, b8)
	a = m.M
	aS = aj
	goto w
cN:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	es = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < es {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = es + 1
cQ:
	et = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1073741823 < et {
		goto cR
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = et + 1
cR:
	h4 = Fn1792(m, b, b7, hY)
	a = m.M
	aj = h4
	goto ag
cP:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aj = -1
	goto ag
aQ:
	h7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, h7, B+12)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+87))))
	if h8&32 != 0 {
		goto cS
	}
	if b9 == 20193232 {
		goto cT
	}
	h9 = Fn2627(m, b9, 20193232)
	a = m.M
	if h9 == 0 {
		goto cU
	}
cT:
	ia = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ia, 16792923)
	a = m.M
	ak = -1
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ez {
		aT = ak
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eA
	if eA != 0 {
		aT = ak
		goto x
	}
	Fn2144(m, cb)
	a = m.M
	aT = ak
	goto x
cS:
	ca = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ex {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex + 1
cV:
	ey = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < ey {
		goto cW
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = ey + 1
cW:
	ib = Fn1792(m, b, ca, h5)
	a = m.M
	ak = ib
	goto ah
cU:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ak = -1
	goto ah
aR:
	ie = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, ie, C+12)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(cc+87))))
	if ig&32 != 0 {
		goto cX
	}
	if cc == 20193232 {
		goto cY
	}
	ih = Fn2627(m, cc, 20193232)
	a = m.M
	if ih == 0 {
		goto cZ
	}
cY:
	ii = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ii, 16792923)
	a = m.M
	al = -1
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eE {
		aU = al
		goto y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eF
	if eF != 0 {
		aU = al
		goto y
	}
	Fn2144(m, ce)
	a = m.M
	aU = al
	goto y
cX:
	cd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eC {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eC + 1
c0:
	eD = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < eD {
		goto c1
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = eD + 1
c1:
	ij = Fn1792(m, b, cd, ic)
	a = m.M
	al = ij
	goto ai
cZ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	al = -1
	goto ai
aS:
	im = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, im, D+12)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(cf+87))))
	if in&32 != 0 {
		goto c2
	}
	if cf == 20193232 {
		goto c3
	}
	io = Fn2627(m, cf, 20193232)
	a = m.M
	if io == 0 {
		goto c4
	}
c3:
	ip = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ip, 16792923)
	a = m.M
	am = -1
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eJ {
		aV = am
		goto z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eK
	if eK != 0 {
		aV = am
		goto z
	}
	Fn2144(m, ch)
	a = m.M
	aV = am
	goto z
c2:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eH {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eH + 1
c5:
	eI = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < eI {
		goto c6
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = eI + 1
c6:
	iq = Fn1792(m, b, cg, ik)
	a = m.M
	am = iq
	goto aj
c4:
	Fn4147(m, 16960634, 2799)
	a = m.M
	am = -1
	goto aj
aT:
	it = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, it, E+12)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if iu&32 != 0 {
		goto c7
	}
	if ci == 20193232 {
		goto c8
	}
	iv = Fn2627(m, ci, 20193232)
	a = m.M
	if iv == 0 {
		goto c9
	}
c8:
	iw = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, iw, 16792923)
	a = m.M
	an = -1
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eO {
		aW = an
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eP
	if eP != 0 {
		aW = an
		goto A
	}
	Fn2144(m, ck)
	a = m.M
	aW = an
	goto A
c7:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eM + 1
da:
	eN = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < eN {
		goto db
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = eN + 1
db:
	ix = Fn1792(m, b, cj, ir)
	a = m.M
	an = ix
	goto ak
c9:
	Fn4147(m, 16960634, 2799)
	a = m.M
	an = -1
	goto ak
aU:
	iA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, iA, F+12)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(cl+87))))
	if iB&32 != 0 {
		goto dc
	}
	if cl == 20193232 {
		goto dd
	}
	iC = Fn2627(m, cl, 20193232)
	a = m.M
	if iC == 0 {
		goto de
	}
dd:
	iD = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, iD, 16792923)
	a = m.M
	ao = -1
al:
	cn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eT {
		aX = ao
		goto B
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eU
	if eU != 0 {
		aX = ao
		goto B
	}
	Fn2144(m, cn)
	a = m.M
	aX = ao
	goto B
dc:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eR {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eR + 1
df:
	eS = *(*int32)(unsafe.Add(a, _consts[71]))
	if 1073741823 < eS {
		goto dg
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = eS + 1
dg:
	iE = Fn1792(m, b, cm, iy)
	a = m.M
	ao = iE
	goto al
de:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ao = -1
	goto al
aV:
	iH = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, iH, G+12)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(co+87))))
	if iI&32 != 0 {
		goto dh
	}
	if co == 20193232 {
		goto di
	}
	iJ = Fn2627(m, co, 20193232)
	a = m.M
	if iJ == 0 {
		goto dj
	}
di:
	iK = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, iK, 16792923)
	a = m.M
	ap = -1
am:
	cq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eY {
		aY = ap
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = eZ
	if eZ != 0 {
		aY = ap
		goto C
	}
	Fn2144(m, cq)
	a = m.M
	aY = ap
	goto C
dh:
	cp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eW {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eW + 1
dk:
	eX = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < eX {
		goto dl
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = eX + 1
dl:
	iL = Fn1792(m, b, cp, iF)
	a = m.M
	ap = iL
	goto am
dj:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ap = -1
	goto am
aW:
	iO = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, iO, H+12)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cr+87))))
	if iP&32 != 0 {
		goto dm
	}
	if cr == 20193232 {
		goto dn
	}
	iQ = Fn2627(m, cr, 20193232)
	a = m.M
	if iQ == 0 {
		goto do
	}
dn:
	iR = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, iR, 16792923)
	a = m.M
	aq = -1
an:
	ct = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < e3 {
		aZ = aq
		goto D
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = e4
	if e4 != 0 {
		aZ = aq
		goto D
	}
	Fn2144(m, ct)
	a = m.M
	aZ = aq
	goto D
dm:
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < e1 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = e1 + 1
dp:
	e2 = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < e2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = e2 + 1
dq:
	iS = Fn1792(m, b, cs, iM)
	a = m.M
	aq = iS
	goto an
do:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aq = -1
	goto an
aX:
	iV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, iV, I+12)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if iW&32 != 0 {
		goto dr
	}
	if cu == 20193232 {
		goto ds
	}
	iX = Fn2627(m, cu, 20193232)
	a = m.M
	if iX == 0 {
		goto dt
	}
ds:
	iY = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, iY, 16792923)
	a = m.M
	ar = -1
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e8 {
		a0 = ar
		goto E
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = e9
	if e9 != 0 {
		a0 = ar
		goto E
	}
	Fn2144(m, cw)
	a = m.M
	a0 = ar
	goto E
dr:
	cv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e6 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e6 + 1
du:
	e7 = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < e7 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = e7 + 1
dv:
	iZ = Fn1792(m, b, cv, iT)
	a = m.M
	ar = iZ
	goto ao
dt:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ar = -1
	goto ao
aY:
	i2 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, i2, J+12)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx+87))))
	if i3&32 != 0 {
		goto dw
	}
	if cx == 20193232 {
		goto dx
	}
	i4 = Fn2627(m, cx, 20193232)
	a = m.M
	if i4 == 0 {
		goto dy
	}
dx:
	i5 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, i5, 16792923)
	a = m.M
	as = -1
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fd {
		a1 = as
		goto F
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fe
	if fe != 0 {
		a1 = as
		goto F
	}
	Fn2144(m, cz)
	a = m.M
	a1 = as
	goto F
dw:
	cy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fb {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fb + 1
dz:
	fc = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < fc {
		goto dA
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = fc + 1
dA:
	i6 = Fn1792(m, b, cy, i0)
	a = m.M
	as = i6
	goto ap
dy:
	Fn4147(m, 16960634, 2799)
	a = m.M
	as = -1
	goto ap
aZ:
	i9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, i9, K+12)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if ja&32 != 0 {
		goto dB
	}
	if cA == 20193232 {
		goto dC
	}
	jb = Fn2627(m, cA, 20193232)
	a = m.M
	if jb == 0 {
		goto dD
	}
dC:
	jc = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, jc, 16792923)
	a = m.M
	at = -1
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fi {
		a2 = at
		goto G
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fj
	if fj != 0 {
		a2 = at
		goto G
	}
	Fn2144(m, cC)
	a = m.M
	a2 = at
	goto G
dB:
	cB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fg {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fg + 1
dE:
	fh = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < fh {
		goto dF
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = fh + 1
dF:
	jd = Fn1792(m, b, cB, i7)
	a = m.M
	at = jd
	goto aq
dD:
	Fn4147(m, 16960634, 2799)
	a = m.M
	at = -1
	goto aq
a0:
	jg = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, jg, L+12)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cD+87))))
	if jh&32 != 0 {
		goto dG
	}
	if cD == 20193232 {
		goto dH
	}
	ji = Fn2627(m, cD, 20193232)
	a = m.M
	if ji == 0 {
		goto dI
	}
dH:
	jj = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, jj, 16792923)
	a = m.M
	au = -1
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fn {
		a3 = au
		goto H
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fo
	if fo != 0 {
		a3 = au
		goto H
	}
	Fn2144(m, cF)
	a = m.M
	a3 = au
	goto H
dG:
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fl {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fl + 1
dJ:
	fm = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < fm {
		goto dK
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = fm + 1
dK:
	jk = Fn1792(m, b, cE, je)
	a = m.M
	au = jk
	goto ar
dI:
	Fn4147(m, 16960634, 2799)
	a = m.M
	au = -1
	goto ar
a1:
	d = 20150616
	goto a2
a3:
	jn = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, jn, N+12)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cG+87))))
	if jo&32 != 0 {
		goto dL
	}
	if cG == 20193232 {
		goto dM
	}
	jp = Fn2627(m, cG, 20193232)
	a = m.M
	if jp == 0 {
		goto dN
	}
dM:
	jq = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, jq, 16792923)
	a = m.M
	av = -1
as:
	cI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fs {
		a4 = av
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft
	if ft != 0 {
		a4 = av
		goto I
	}
	Fn2144(m, cI)
	a = m.M
	a4 = av
	goto I
dL:
	cH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fq {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fq + 1
dO:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fr + 1
dP:
	jr = Fn1792(m, b, cH, d)
	a = m.M
	av = jr
	goto as
dN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	av = -1
	goto as
a4:
	fx = fw
	goto a5
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, c, bf, v, L, p, ao, w, N, d, ap, O, aq, bg, P, bh int32
	var ar, x, Q, bi, as, bj, R, bk, bl, g, q, y, r, z, bm, at int32
	var S, T, au, av, aw, U, ax, bn, ay, V, W, A, bo, bp, az, bq int32
	var X, aA, aB, Y, br, bs, aC, l, aD, bt, bu, aE, bv, aF, Z, B int32
	var bw, aG, n, aH, bx, by, aI, bz, aJ, bA, o, aK, C, aL, bB, bC int32
	var bD, aM, aa, ab, D, ac, aN, E, j, ad, ae, aO, s, aP, af, aQ int32
	var aR, aS, aT, ag, h, k, ah, bE, bF, bG, bH, aU, ai, bI, bJ, bK int32
	var bL, bM, bN, aV, t, aj, bO, b, ak, aW, bP, aX, bQ, aY, bR, aZ int32
	var bS, al, bT, bU, bV, bW, am, a0, F, u, bX, a1, bY, G, H, a2 int32
	var a3, bZ, b0, i, I, a4, a5, b1, b2, a6, an, b3, b4, b5, a7, J int32
	var K, a8, a9, e, ba, bb, bc, bd, f int32
	_ = b0
	be = m.G0
	c = be - 32
	m.G0 = c
	if l3 == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	L = l2 + bf + -1
k:
	p = 0
	ao = Fn4244(m, l1, l2, p, l3, 20232196, 1, 3, p, p, c+4)
	a = m.M
	if ao == p {
		f = p
		goto a
	}
	w = ao
	N = L
A:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = 20198636
	if N == 0 {
		aq = ap
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if O == 0 {
		P = 20198636
		goto l
	}
	if N != 1 {
		P = O
		goto l
	}
	aq = O
B:
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	g = aq
	q = bg
	y = 1
	r = ap
m:
	if g == 20198636 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if z == 20193232 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if bm&536870912 != 0 {
		goto e
	}
	at = 20193232
	S = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if S != 0 {
		goto D
	}
	T = z
E:
	if T != at {
		goto F
	}
	W = 1
n:
	if W != 0 {
		goto e
	}
	A = 0
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	if g == A {
		X = A
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g+4)))
	az = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	if az == 0 {
		X = A
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	X = base.B2i32(bq != 0)
o:
	if X != 0 {
		goto G
	}
	aA = 16798256
H:
	Fn4116(m, bo, aA)
	a = m.M
	f = A
a:
	m.G0 = c + 32
	return f
z:
	v = l2 + -1
	if l1 == 0 {
		L = v
		goto k
	}
	if uint32(v) < 3 {
		w = l1
		N = v
		goto A
	}
	L = v
	goto k
l:
	bh = 0
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x == 20198636 {
		g = P
		q = ar
		y = 1
		r = 20198636
		goto m
	}
	Q = 0
	if x == Q {
		R = Q
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bi+56)))
	if as == 0 {
		R = Q
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	R = base.B2i32(bj != 0)
p:
	if R != 0 {
		g = P
		q = ar
		y = bh
		r = x
		goto m
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bl, 16903529)
	a = m.M
	f = bk
	goto a
d:
	ah = 0
	bE = Fn3781(m, q, h, ah)
	a = m.M
	if bE < ah {
		e = ah
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bF != 20157512 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	bG = 0
	bH = m.G0
	aU = 16
	ai = bH - aU
	m.G0 = ai
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	bJ = Fn5018(m, bI, 16959899, 16985065, c)
	a = m.M
	m.G0 = ai + aU
	if bJ < 0 {
		e = bG
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+64)))
	if bK < 1 {
		goto J
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bM, 16845152)
	a = m.M
	e = bL
b:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto q
	}
	Fn2144(m, h)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		f = e
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		f = e
		goto a
	}
	Fn2144(m, k)
	a = m.M
	f = e
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
	h = aT
	k = ag
	goto d
K:
	if 1073741823 < E {
		h = j
		k = j
		goto d
	}
	aS = E
	aT = j
	ag = j
	goto r
s:
	aP = Fn3778(m)
	a = m.M
	if aP != 0 {
		h = s
		k = aP
		goto d
	}
	af = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		f = af
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		f = af
		goto a
	}
	Fn2144(m, s)
	a = m.M
	f = af
	goto a
L:
	if ad != 0 {
		goto K
	}
	s = j
	goto s
t:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if aO < 1073741824 {
		aS = aO
		aT = ae
		ag = r
		goto r
	}
	h = ae
	k = r
	goto d
f:
	if y != 0 {
		goto L
	}
	ae = j
	goto t
g:
	aN = ab + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	E = aN
	j = D
	ad = ac
	goto f
C:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(bs+56)))
	if aC == br {
		goto u
	}
	l = aC
M:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l+38))))
	if 2 < aD {
		goto v
	}
	if aD != 1 {
		goto N
	}
	Z = l
w:
	if Z == 0 {
		goto O
	}
	B = 0
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(bw+56)))
	if aG == B {
		o = B
		goto x
	}
	n = aG
P:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(n+38))))
	if 2 < aH {
		goto Q
	}
	if aH == 1 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n+28)))
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = by & -2
	bz = *(*int32)(unsafe.Add(a, uint32(aI+120)))
	if uint32(aI+bz<<1+128) <= uint32(bx) {
		goto y
	}
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aJ != 0 {
		n = aJ
		goto P
	}
	o = B
x:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK < 1073741824 {
		ab = aK
		D = o
		ac = B
		goto g
	}
	if y == 0 {
		ae = o
		goto t
	}
	s = o
	goto s
e:
	aB = 1
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y < 1073741824 {
		ab = Y
		D = g
		ac = aB
		goto g
	}
	E = Y
	j = g
	ad = aB
	goto f
h:
	W = V
	goto n
D:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if aw < 1 {
		V = av
		goto h
	}
	U = S + 16
	ax = aw
R:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if bn == at {
		goto S
	}
	ay = ax + -1
	if ay == 0 {
		V = av
		goto h
	}
	U = U + 4
	ax = ay
	goto R
T:
	V = 0
	goto h
F:
	au = *(*int32)(unsafe.Add(a, uint32(T+128)))
	if au != 0 {
		T = au
		goto E
	}
	goto T
S:
	W = 1
	goto n
G:
	aA = 17030611
	goto H
O:
	C = Fn3780(m, q)
	a = m.M
	if C != 0 {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if aL == 0 {
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if bB != 0 {
		f = 0
		goto a
	}
V:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bD, 16921405)
	a = m.M
	f = bC
	goto a
u:
	Z = 0
	goto w
v:
	aF = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aF != 0 {
		l = aF
		goto M
	}
	goto u
N:
	bt = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = bu & -2
	bv = *(*int32)(unsafe.Add(a, uint32(aE+120)))
	if uint32(bt) < uint32(aE+bv<<1+128) {
		goto v
	}
	Z = l
	goto w
y:
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = bA
	goto x
U:
	aM = 1
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		E = aa
		j = C
		ad = aM
		goto f
	}
	ab = aa
	D = C
	ac = aM
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509696
	aV = c + 16
	t = c + 28
	aj = 0
	bO = m.G0
	b = bO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if aW&268435456 == aj {
		goto W
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP | 2048
	aX = Fn3114(m, d, b+60)
	a = m.M
	if aX == 0 {
		i = aj
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = bQ
	u = aX
i:
	bX = Fn12685(m, u)
	a = m.M
	if bX == F {
		i = u
		goto c
	}
	a1 = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bY, 16841304)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G == a1 {
		i = a1
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		i = H
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		i = H
		goto c
	}
	Fn2144(m, G)
	a = m.M
	i = H
c:
	m.G0 = b + 64
	if i != 0 {
		goto X
	}
	e = 0
	goto b
J:
	bN = Fn3726(m, d, h, k)
	a = m.M
	e = bN
	goto b
X:
	I = i
Y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a4 == 32 {
		goto Z
	}
	if a4 != 9 {
		goto aa
	}
Z:
	I = I + 1
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894246
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16934547
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	b0 = Fn4103(m, bZ, 16799440, b)
	a = m.M
	i = al
	goto c
W:
	if aW&134217728 != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(d+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
		F = aY
		u = d + 16
		goto i
	}
	if ak == 20152128 {
		goto ac
	}
	bR = Fn2627(m, ak, 20152128)
	a = m.M
	if bR == 0 {
		goto ad
	}
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	bS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	F = aZ
	u = bS
	goto i
ad:
	al = 0
	bT = Fn516(m, d, b+16, al)
	a = m.M
	if bT != 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = Fn740(m, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	Fn515(m, b+16)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		i = al
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	F = a0
	u = am + 16
	goto i
aa:
	a5 = c + 16
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(a6+56)))
	if an == b1 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a6+60)))
	if an == b3 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4&-2+24)))
	a7 = b5 & 33423360
	if a7 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 | b2
j:
	J = Fn4843(m, I, 0, 258, h, k, c+16)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K == 0 {
		e = J
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a8 {
		e = J
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 != 0 {
		e = J
		goto b
	}
	Fn2144(m, K)
	a = m.M
	e = J
	goto b
}
func Fn3792(m *base.Module, l0 int32) int32 {
	a := m.M
	var a6, b, a7, a8, a9, k, V, W, X, h, ba, q, bb, r, bc, Y int32
	var s, bd, z, i, Z, aa, ab, ac, A, ad, ae, af, B, ag, ah, be int32
	var l, c, bf, e, t, ai, aj, ak, bg, al, am, an, bh, ao, C, D int32
	var ap, bi, aq, bj, ar, bk, bl, as, bm, at, bn, bo, E, au, bp, bq int32
	var F, G, n, H, br, f, I, bs, bt, bu, av, aw, j, bv, ax, ay int32
	var bw, az, bx, aA, aB, by, aC, aD, aE, bz, o, aF, aG, aH, u, v int32
	var J, bA, K, aI, aJ, bB, aK, bC, bD, bE, w, x, L, bF, bG, bH int32
	var bI, bJ, bK, y, aL, bL, bM, aM, g, bN, aN, aO, aP, bO, p, bP int32
	var aQ, aR, aS, aT, bQ, bR, bS, bT, N, aU, aV, bU, bV, bW, bX, aW int32
	var bY, bZ, aX, O, P, Q, b0, b1, b2, aY, aZ, b3, R, S, a0, a1 int32
	var T, a2, a3, b4, U, a4, a5, d int32
	_, _ = by, bX
	a6 = m.G0
	b = a6 - 16
	m.G0 = b
	if l0 != 0 {
		goto r
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	k = Fn3052(m, 16885718)
	a = m.M
	if k == a7 {
		goto e
	}
	Fn4107(m, a9, a8, k)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	d = 0
b:
	m.G0 = b + 16
	return d
r:
	X = 0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if l0&3 == X {
		i = l0
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ba != 0 {
		goto s
	}
	c = l0 - l0
t:
	if !(-1 < c) {
		bf = *(*int32)(unsafe.Add(a, _consts[78]))
		Fn4116(m, bf, 16928971)
		a = m.M
		d = X
		goto b
	}
	e = Fn2362(m, c+1)
	a = m.M
	if e == 0 {
		goto u
	}
	if c == 0 {
		goto i
	}
	if c == 1 {
		D = 0
		goto v
	}
	t = 0
w:
	ai = 45
	aj = l0 + t
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 32 {
		al = ai
		goto x
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[79]))))
	al = bg
x:
	am = e + t
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(al)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if an == 32 {
		ao = ai
		goto y
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[79]))))
	ao = bh
y:
	*(*uint8)(unsafe.Add(a, uint32(am+1))) = uint8(ao)
	C = t + 2
	if c&2147483646 != C {
		t = C
		goto w
	}
	if c&1 == 0 {
		goto i
	}
	D = C
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D))))
	if ap == 32 {
		aq = 45
		goto z
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[79]))))
	aq = bi
z:
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(aq)
i:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(bj)
	ar = Fn12685(m, e)
	a = m.M
	if -1 < ar {
		goto A
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn4116(m, bl, 16900328)
	a = m.M
	at = bk
B:
	Fn2365(m, e)
	a = m.M
	E = at
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if E != 0 {
		goto D
	}
	d = 0
	goto b
d:
	c = l - l0
	goto t
c:
	Z = i + -5
	aa = i + -4
E:
	ab = 4
	ac = Z + ab
	A = aa + ab
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = -2139062144
	if (16843008-ad|ad)&ae == ae {
		Z = ac
		aa = A
		goto E
	}
	af = ac
	B = A
F:
	ag = 1
	ah = af + ag
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be != 0 {
		af = ah
		B = B + ag
		goto F
	}
	l = ah
	goto d
s:
	q = l0 + 1
	if q&3 == 0 {
		i = q
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bb == 0 {
		l = q
		goto d
	}
	r = l0 + 2
	if r&3 == 0 {
		i = r
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bc == 0 {
		l = r
		goto d
	}
	Y = 3
	s = l0 + Y
	if s&Y == 0 {
		i = s
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bd == 0 {
		l = s
		goto d
	}
	z = l0 + 4
	if z&3 != 0 {
		l = z
		goto d
	}
	i = z
	goto c
u:
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = Fn1132(m, bn)
	a = m.M
	E = bo
	goto C
A:
	as = 0
	bm = Fn3050(m, e, ar, 1, as, as)
	a = m.M
	at = bm
	goto B
D:
	au = b + 12
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	bq = Fn3053(m, h, bp, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = bq
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = b + 8
	br = m.G0
	f = br - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if I == 20193232 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if bs&536870912 != 0 {
		goto f
	}
	bt = Fn2627(m, I, 20193232)
	a = m.M
	if bt != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
j:
	m.G0 = f + 16
	if J < 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bA == 0 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto k
	}
	Fn2144(m, K)
	a = m.M
k:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = bB
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a4 {
		d = F
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	if a5 != 0 {
		d = F
		goto b
	}
	Fn2144(m, U)
	a = m.M
	d = F
	goto b
f:
	bu = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bu != 20225472 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if av != -1 {
		aE = av
		goto l
	}
H:
	aw = Fn2165(m, n)
	a = m.M
	if aw != -1 {
		aE = aw
		goto l
	}
	j = Fn4125(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	if bv == ax {
		goto I
	}
	Fn4105(m, j)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
	goto j
l:
	bz = Fn1781(m, G, n, aE, f+12)
	a = m.M
	if bz != -3 {
		goto J
	}
	u = 0
	v = -1
h:
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	J = v
	goto j
I:
	ay = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ay != 20193232 {
		goto K
	}
	aA = 17036955
	aB = ax
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	by = Fn4103(m, aB, aA, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
	goto g
K:
	bw = Fn2627(m, ay, 20193232)
	a = m.M
	if bw != 0 {
		goto M
	}
	az = 17036996
N:
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = az
	aB = bx
	goto L
M:
	az = 17036955
	goto N
J:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		aF = 0
		u = aF
		v = aF
		goto h
	}
	aG = 1
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		u = o
		v = aG
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	u = o
	v = aG
	goto h
G:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bC = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+87))))
	if bD&2 != 0 {
		goto O
	}
	Fn4147(m, 16960581, 333)
	a = m.M
	w = -1
P:
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto Q
	}
	x = 0
R:
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	bF = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if bG&2 != 0 {
		goto S
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bI, 16788557)
	a = m.M
	g = bH
m:
	if g == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = Fn862(m, g, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		p = aN
		goto T
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto U
	}
	Fn2144(m, g)
	a = m.M
U:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = bO
T:
	if p == 0 {
		goto a
	}
	if p != 20198636 {
		goto V
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	aQ = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = aR
	if aR != 0 {
		goto n
	}
	Fn2144(m, 20198636)
	a = m.M
n:
	aS = x + 1
	if w != aS {
		x = aS
		goto R
	}
W:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bV != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bW = *(*int32)(unsafe.Add(a, _consts[82]))
	bX = Fn4103(m, bW, 16859284, b)
	a = m.M
	goto a
O:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	w = bE
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4116(m, bU, 16904960)
	a = m.M
	goto a
V:
	aT = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(p+aT)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&aT == 0 {
		goto Y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bS == 4 {
		goto W
	}
Y:
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bT, 16844900)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aV
	if aV != 0 {
		goto a
	}
	Fn2144(m, N)
	a = m.M
	goto a
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if uint32(bJ) <= uint32(x) {
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L+12)))
	y = *(*int32)(unsafe.Add(a, uint32(bK+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		aM = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	g = y
	goto m
o:
	g = aM
	goto m
Z:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4111(m, bM, 20275600)
	a = m.M
	aM = bL
	goto o
X:
	aW = b + 12
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	bZ = Fn3053(m, h, bY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if b0&32 != 0 {
		goto aa
	}
	if Q == 20193232 {
		goto ab
	}
	b1 = Fn2627(m, Q, 20193232)
	a = m.M
	if b1 == 0 {
		goto ac
	}
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b2, 16792923)
	a = m.M
	R = -1
p:
	if -1 < R {
		goto ad
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2144(m, S)
	a = m.M
	goto a
ad:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a3
	if a3 != 0 {
		goto q
	}
	Fn2144(m, T)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = b4
	goto b
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
af:
	b3 = Fn1792(m, aX, O, P)
	a = m.M
	R = b3
	goto p
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto p
}
func Fn4371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, c, x, ad, g, ae, af, ag, ah, ai, e, aj, q, y, ak, al int32
	var z, am, an, j, A, b, ao, ap, r, k, aq, B, ar, as, s, l int32
	var C, D, E, F, t, G, at, H, au, I, u, av, aw, d, ax, ay int32
	var J, az, K, v, L, aA, aB, aC, aD, aE, N, n, O, P, aF, o int32
	var Q, R, S, aG, T, U, h, aH, p, aI, V, W, X, i, f, aJ int32
	var Y, Z, w int32
	var aK, aL, aM, aN, aO, aa, aP, ab, aQ, aR int64
	_, _, _, _, _, _, _, _ = aj, ak, an, ap, aE, aH, aI, aJ
	ac = m.G0
	c = ac - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x != 0 {
		g = 0
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	g = ad
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	if ae == af {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	if ag != -1 {
		w = 0
		goto e
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = 1924
	q = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if q != 0 {
		goto l
	}
	y = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	if q != 0 {
		ak = Fn4595(m, 20244964, -1, 1)
		a = m.M
	}
	al = *(*int32)(unsafe.Add(a, _consts[85]))
	if al != 0 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM
	z = Fn4339(m, 1818, 1819, 1820, 1821, c+24)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[85])) = z
	if z != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Fn1132(m, am)
	a = m.M
n:
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e
	h = 0
a:
	aH = 1924
	p = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	aI = base.B2i32(p == 1)
	if p == 1 {
		goto o
	}
	V = p
p:
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(V)
	if p == 1 {
		goto g
	}
	W = 20244964
	X = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if X&1 == 0 {
		goto h
	}
	i = X
q:
	if i&2 == 0 {
		goto r
	}
	Fn4674(m, W, 1904, W)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z == 0 {
		w = h
		goto e
	}
	Fn2361(m, Z)
	a = m.M
	w = h
e:
	m.G0 = c + 32
	return w
l:
	y = q
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	k = b + 12
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+20))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	if g == r {
		d = l3
		goto t
	}
	aq = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == aq {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&32 != 0 {
		goto v
	}
u:
	Fn4147(m, 16960634, 4552)
	a = m.M
	u = 0
w:
	if u == 0 {
		goto x
	}
	if B != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4116(m, av, 16954805)
	a = m.M
	ab = -1
z:
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = b + 16
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	d = aw
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1342177280
A:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if J == az {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = J
B:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = v
C:
	if j != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = Fn4336(m, aA, aB, b)
	a = m.M
	if -1 < aC {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = Fn1132(m, aD)
	a = m.M
x:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aR
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N == 0 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	if o == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	S = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = S
	Fn2361(m, b)
	a = m.M
	h = S
	goto a
f:
	j = Fn4367(m, l1, l2, c+20)
	a = m.M
	if j == 0 {
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if A != 0 {
		h = A
		goto a
	}
H:
	b = Fn2358(m, 40)
	a = m.M
	if b != 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = Fn1132(m, ao)
	a = m.M
	goto n
i:
	if e == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	h = b
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b
	goto i
v:
	s = 0
	l = Fn1844(m, g, s)
	a = m.M
	if l == s {
		I = s
		goto I
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	t = l + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	G = l + -4
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | at&3
	H = C + 3824
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	I = l
I:
	u = I
	goto w
y:
	aP = *(*int64)(unsafe.Add(a, uint32(B+3648)))
	ab = aP
	goto z
o:
	V = 0
	goto p
h:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto h
r:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	aJ = base.B2i32(f == i&255)
	if f == i&255 {
		goto K
	}
	Y = f
L:
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(Y)
	if f == i&255 {
		goto g
	}
	if f&1 != 0 {
		i = f
		goto q
	}
	goto J
K:
	Y = 0
	goto L
}
func Fn4488(m *base.Module, l0 int32) int32 {
	a := m.M
	var bt, L, N, bu, bv, at, c, au, av, aw, ax, ay, V, az, bw, aA int32
	var bx, b, by, e, aB, bz, f, aC, bA, W, bB, bC, bD, X, aD, aE int32
	var bE, s, Y, aF, aG, O, bF, t, u, Z, aH, bG, g, aI, bH, h int32
	var aJ, bI, aa, bJ, bK, bL, ab, aK, aL, bM, v, ac, aM, aN, P, bN int32
	var w, x, aO, bO, i, aP, bP, j, aQ, bQ, ad, bR, bS, bT, ae, aR int32
	var aS, bU, y, af, aT, aU, Q, bV, z, A, aV, bW, k, aW, bX, l int32
	var aX, bY, ag, bZ, b0, b1, ah, aY, aZ, b2, B, ai, a0, a1, R, b3 int32
	var C, D, a2, b4, n, a3, b5, o, a4, b6, aj, b7, b8, b9, ak, a5 int32
	var a6, ca, E, al, a7, a8, S, cb, F, G, a9, cc, p, ba, cd, q int32
	var bb, ce, am, cf, cg, ch, an, bc, bd, ci, H, ao, be, bf, T, cj int32
	var I, J, bg, ck, bh, bi, cl, cm, bj, cn, d, co, r, bk, cp, ap int32
	var cq, cr, cs, aq, bl, bm, ct, K, ar, bn, bo, U, bp, bq, br, bs int32
	var as int32
	bt = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[25])))
	if N == bt {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[25]))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26]))) = bv + -1
	Fn2197(m, N)
	a = m.M
	c = N
y:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	V = c + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = V
	az = c + -4
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | bw&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = au
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = au
	aA = av + 3824
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	b = c
z:
	if b == 0 {
		return 0
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if by != 0 {
		goto A
	}
	e = 20150632
B:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB + 1
C:
	bz = m.G0
	f = bz - 16
	m.G0 = f
	aC = Fn3052(m, 16958800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	if aC != 0 {
		goto D
	}
	O = -1
b:
	m.G0 = f + 16
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bF != 0 {
		goto E
	}
	t = 20150632
F:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
c:
	Z = 0
	if O < Z {
		goto a
	}
	aH = l0 + 4
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bG != 0 {
		goto G
	}
	g = 20150632
H:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
I:
	bH = m.G0
	h = bH - 16
	m.G0 = h
	aJ = Fn3052(m, 16895482)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	if aJ != 0 {
		goto J
	}
	P = -1
d:
	m.G0 = h + 16
	bN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bN != 0 {
		goto K
	}
	w = 20150632
L:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	if P < 0 {
		goto a
	}
	aO = l0 + 8
	bO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bO != 0 {
		goto M
	}
	i = 20150632
N:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
O:
	bP = m.G0
	j = bP - 16
	m.G0 = j
	aQ = Fn3052(m, 16959845)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aQ
	if aQ != 0 {
		goto P
	}
	Q = -1
f:
	m.G0 = j + 16
	bV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bV != 0 {
		goto Q
	}
	z = 20150632
R:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto g
	}
	Fn2144(m, z)
	a = m.M
g:
	if Q < 0 {
		goto a
	}
	aV = l0 + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bW != 0 {
		goto S
	}
	k = 20150632
T:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
U:
	bX = m.G0
	l = bX - 16
	m.G0 = l
	aX = Fn3052(m, 16846638)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aX
	if aX != 0 {
		goto V
	}
	R = -1
h:
	m.G0 = l + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if b3 != 0 {
		goto W
	}
	C = 20150632
X:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto i
	}
	Fn2144(m, C)
	a = m.M
i:
	if R < 0 {
		goto a
	}
	a2 = l0 + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if b4 != 0 {
		goto Y
	}
	n = 20150632
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a3 + 1
aa:
	b5 = m.G0
	o = b5 - 16
	m.G0 = o
	a4 = Fn3052(m, 16846652)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a4
	if a4 != 0 {
		goto ab
	}
	S = -1
j:
	m.G0 = o + 16
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cb != 0 {
		goto ac
	}
	F = 20150632
ad:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto k
	}
	Fn2144(m, F)
	a = m.M
k:
	if S < 0 {
		goto a
	}
	a9 = l0 + 20
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cc != 0 {
		goto ae
	}
	p = 20150632
af:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ba + 1
ag:
	cd = m.G0
	q = cd - 16
	m.G0 = q
	bb = Fn3052(m, 16835486)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bb
	if bb != 0 {
		goto ah
	}
	T = -1
l:
	m.G0 = q + 16
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cj != 0 {
		goto ai
	}
	I = 20150632
aj:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto m
	}
	Fn2144(m, I)
	a = m.M
m:
	if T < 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if uint32(bg) < 3 {
		goto ak
	}
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ck, 16912087)
	a = m.M
a:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < br {
		as = Z
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	if bs != 0 {
		as = Z
		goto n
	}
	Fn2144(m, b)
	a = m.M
	return 0
x:
	at = Fn4220(m, 20190240)
	a = m.M
	if at != 0 {
		c = at
		goto y
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto z
A:
	e = 20150616
	goto B
D:
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bA, f+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if bB&32 != 0 {
		goto al
	}
	if W == 20193232 {
		goto am
	}
	bC = Fn2627(m, W, 20193232)
	a = m.M
	if bC == 0 {
		goto an
	}
am:
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bD, 16792923)
	a = m.M
	s = -1
p:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		O = s
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	if aG != 0 {
		O = s
		goto b
	}
	Fn2144(m, Y)
	a = m.M
	O = s
	goto b
al:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ap:
	bE = Fn1792(m, b, X, e)
	a = m.M
	s = bE
	goto p
an:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto p
E:
	t = 20150616
	goto F
n:
	return as
G:
	g = 20150616
	goto H
J:
	bI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bI, h+12)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if bJ&32 != 0 {
		goto aq
	}
	if aa == 20193232 {
		goto ar
	}
	bK = Fn2627(m, aa, 20193232)
	a = m.M
	if bK == 0 {
		goto as
	}
ar:
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bL, 16792923)
	a = m.M
	v = -1
q:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		P = v
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN
	if aN != 0 {
		P = v
		goto d
	}
	Fn2144(m, ac)
	a = m.M
	P = v
	goto d
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
at:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
au:
	bM = Fn1792(m, b, ab, g)
	a = m.M
	v = bM
	goto q
as:
	Fn4147(m, 16960634, 2799)
	a = m.M
	v = -1
	goto q
K:
	w = 20150616
	goto L
M:
	i = 20150616
	goto N
P:
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bQ, j+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if bR&32 != 0 {
		goto av
	}
	if ad == 20193232 {
		goto aw
	}
	bS = Fn2627(m, ad, 20193232)
	a = m.M
	if bS == 0 {
		goto ax
	}
aw:
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bT, 16792923)
	a = m.M
	y = -1
r:
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aT {
		Q = y
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aU
	if aU != 0 {
		Q = y
		goto f
	}
	Fn2144(m, af)
	a = m.M
	Q = y
	goto f
av:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
az:
	bU = Fn1792(m, b, ae, i)
	a = m.M
	y = bU
	goto r
ax:
	Fn4147(m, 16960634, 2799)
	a = m.M
	y = -1
	goto r
Q:
	z = 20150616
	goto R
S:
	k = 20150616
	goto T
V:
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bY, l+12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if bZ&32 != 0 {
		goto aA
	}
	if ag == 20193232 {
		goto aB
	}
	b0 = Fn2627(m, ag, 20193232)
	a = m.M
	if b0 == 0 {
		goto aC
	}
aB:
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b1, 16792923)
	a = m.M
	B = -1
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a0 {
		R = B
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1
	if a1 != 0 {
		R = B
		goto h
	}
	Fn2144(m, ai)
	a = m.M
	R = B
	goto h
aA:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
aE:
	b2 = Fn1792(m, b, ah, k)
	a = m.M
	B = b2
	goto s
aC:
	Fn4147(m, 16960634, 2799)
	a = m.M
	B = -1
	goto s
W:
	C = 20150616
	goto X
Y:
	n = 20150616
	goto Z
ab:
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, b6, o+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if b7&32 != 0 {
		goto aF
	}
	if aj == 20193232 {
		goto aG
	}
	b8 = Fn2627(m, aj, 20193232)
	a = m.M
	if b8 == 0 {
		goto aH
	}
aG:
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b9, 16792923)
	a = m.M
	E = -1
t:
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		S = E
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a8
	if a8 != 0 {
		S = E
		goto j
	}
	Fn2144(m, al)
	a = m.M
	S = E
	goto j
aF:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
aJ:
	ca = Fn1792(m, b, ak, n)
	a = m.M
	E = ca
	goto t
aH:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto t
ac:
	F = 20150616
	goto ad
ae:
	p = 20150616
	goto af
ah:
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, ce, q+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if cf&32 != 0 {
		goto aK
	}
	if am == 20193232 {
		goto aL
	}
	cg = Fn2627(m, am, 20193232)
	a = m.M
	if cg == 0 {
		goto aM
	}
aL:
	ch = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ch, 16792923)
	a = m.M
	H = -1
u:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		T = H
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf
	if bf != 0 {
		T = H
		goto l
	}
	Fn2144(m, ao)
	a = m.M
	T = H
	goto l
aK:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bd + 1
aO:
	ci = Fn1792(m, b, an, p)
	a = m.M
	H = ci
	goto u
aM:
	Fn4147(m, 16960634, 2799)
	a = m.M
	H = -1
	goto u
ai:
	I = 20150616
	goto aj
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[87])))
	bi = Fn12685(m, bh)
	a = m.M
	if -1 < bi {
		goto aP
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn4116(m, cm, 16900328)
	a = m.M
	d = cl
aQ:
	if d == 0 {
		goto a
	}
	co = m.G0
	r = co - 16
	m.G0 = r
	bk = Fn3052(m, 16893534)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bk
	if bk != 0 {
		goto aR
	}
	U = -1
o:
	m.G0 = r + 16
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto v
	}
	Fn2144(m, d)
	a = m.M
v:
	if U <= -1 {
		goto a
	}
	as = b
	goto n
aP:
	bj = 0
	cn = Fn3050(m, bh, bi, 1, bj, bj)
	a = m.M
	d = cn
	goto aQ
aR:
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, cp, r+12)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if cq&32 != 0 {
		goto aS
	}
	if ap == 20193232 {
		goto aT
	}
	cr = Fn2627(m, ap, 20193232)
	a = m.M
	if cr == 0 {
		goto aU
	}
aT:
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cs, 16792923)
	a = m.M
	K = -1
w:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		U = K
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	if bo != 0 {
		U = K
		goto o
	}
	Fn2144(m, ar)
	a = m.M
	U = K
	goto o
aS:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bl + 1
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
aW:
	ct = Fn1792(m, b, aq, d)
	a = m.M
	K = ct
	goto w
aU:
	Fn4147(m, 16960634, 2799)
	a = m.M
	K = -1
	goto w
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, y, Q, R, H, I, S, J, T, aA, U, aB, aC, aD, V, W int32
	var aE, c, r, X, aF, z, Y, aG, aH, aI, aJ, aK, K, aL, aM, Z int32
	var aN, aa, aO, ab, n, o, f, v, g, aP, A, ac, ad, h, i, j int32
	var p, B, ae, af, b, aQ, k, ag, ah, ai, aj, ak, al, am, an, L int32
	var C, ao, ap, aq, aR, N, ar, as, D, E, w, F, aS, s, t, d int32
	var u, q, l, at, au, G, O, av, aw, x, ax, P, ay, e int32
	_, _, _ = aD, aJ, aN
	az = m.G0
	y = az - 16
	m.G0 = y
	Q = -1
	if l3 != Q {
		H = l3
		goto o
	}
	R = Fn565(m, l0)
	a = m.M
	if R < 0 {
		e = Q
		goto a
	}
	H = R
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if S == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if J != 0 {
		goto q
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if T == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aA != 0 {
		U = 16935381
		goto s
	}
r:
	U = 16900919
s:
	aB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = Fn4103(m, aC, U, y)
	a = m.M
	e = -1
a:
	m.G0 = y + 16
	return e
q:
	V = 16796467
	W = 0
	aE = m.G0
	c = aE - 112
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(r+788)))
	if uint32(X) <= uint32(c) {
		K = W
		goto f
	}
	if uint32(c) < uint32(X+-16384) {
		K = W
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if uint32(c) < uint32(aF) {
		goto t
	}
	z = r + 44
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	aG = *(*int32)(unsafe.Add(a, uint32(r+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aH = base.I32_div_s(aG-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	aJ = Fn4108(m, r, aI, 16857192, c+16)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + -1
u:
	K = base.B2i32(Y == 0)
f:
	m.G0 = c + 112
	if K != 0 {
		e = -1
		goto a
	}
	if l2 < H {
		goto v
	}
	e = l2
	goto a
t:
	aL = *(*int32)(unsafe.Add(a, uint32(r+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	aM = base.I32_div_s(aL-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	Z = c + 32
	aN = Fn12657(m, Z, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa+100)))
	ab = base.B2i32(l4 == 20198636)
	n = H
	o = l2
	f = aO
w:
	if f != 0 {
		goto x
	}
	v = int32(uint32(o+n) >> 1)
	g = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	if g == 0 {
		goto g
	}
	if ab == 0 {
		goto y
	}
	aP = Fn2162(m, l1, g, 0)
	a = m.M
	s = n
	t = o
	d = g
	u = f
	q = v
	l = aP
b:
	if l < 0 {
		aw = d
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if l != 0 {
		goto z
	}
	G = q + 1
A:
	if l != 0 {
		goto B
	}
	O = s
C:
	if G < O {
		n = O
		o = G
		f = u
		goto w
	}
	av = G
D:
	e = av
	goto a
d:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if ax <= 1073741823 {
		goto E
	}
	e = -1
	goto a
h:
	x = aw
	goto d
c:
	aS = Fn2162(m, l1, w, 0)
	a = m.M
	s = D
	t = E
	d = w
	u = f
	q = F
	l = aS
	goto b
g:
	e = -1
	goto a
x:
	h = n
	i = o
F:
	j = int32(uint32(i+h) >> 1)
	p = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	if p == 0 {
		goto g
	}
	if ab == 0 {
		goto G
	}
	b = p
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aQ != aa {
		D = h
		E = i
		w = b
		F = j
		goto c
	}
	k = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, b, 0)
	a = m.M
	if k != 20150616 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, _consts[51])) = ah
	if ah != 0 {
		goto j
	}
	Fn2144(m, 20150616)
	a = m.M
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
	L = j
	C = i
I:
	if C < L {
		h = L
		i = C
		goto F
	}
	av = C
	goto D
y:
	A = Fn862(m, l4, g)
	a = m.M
	if A == 0 {
		x = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		D = n
		E = o
		w = A
		F = v
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		D = n
		E = o
		w = A
		F = v
		goto c
	}
	Fn2144(m, g)
	a = m.M
	D = n
	E = o
	w = A
	F = v
	goto c
J:
	if k == 0 {
		aw = b
		goto h
	}
	if k != 20199428 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, _consts[49])) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, 20199428)
	a = m.M
l:
	aq = 0
	aR = Fn2162(m, l1, b, aq)
	a = m.M
	s = h
	t = i
	d = b
	u = aq
	q = j
	l = aR
	goto b
G:
	B = Fn862(m, l4, p)
	a = m.M
	if B == 0 {
		x = p
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		b = B
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		b = B
		goto e
	}
	Fn2144(m, p)
	a = m.M
	b = B
	goto e
H:
	if k != 20150632 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, _consts[50])) = al
	if al != 0 {
		goto m
	}
	Fn2144(m, 20150632)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	L = h
	C = j + 1
	goto I
K:
	N = Fn2163(m, k)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		s = h
		t = i
		d = b
		u = f
		q = j
		l = N
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		s = h
		t = i
		d = b
		u = f
		q = j
		l = N
		goto b
	}
	Fn2144(m, k)
	a = m.M
	s = h
	t = i
	d = b
	u = f
	q = j
	l = N
	goto b
z:
	G = t
	goto A
B:
	O = q
	goto C
E:
	P = -1
	ay = ax + P
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		e = P
		goto a
	}
	Fn2144(m, x)
	a = m.M
	e = P
	goto a
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, y, Q, R, H, I, S, J, T, aA, U, aB, aC, aD, V, W int32
	var aE, c, r, X, aF, z, Y, aG, aH, aI, aJ, aK, K, aL, aM, Z int32
	var aN, aa, aO, ab, n, o, f, v, g, aP, A, ac, ad, h, i, j int32
	var p, B, ae, af, b, aQ, k, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, aR, L, ar, as, N, C, D, E, w, F, aS, s, t, d int32
	var u, q, l, at, au, G, O, av, aw, x, ax, P, ay, e int32
	_, _, _ = aD, aJ, aN
	az = m.G0
	y = az - 16
	m.G0 = y
	Q = -1
	if l3 != Q {
		H = l3
		goto o
	}
	R = Fn565(m, l0)
	a = m.M
	if R < 0 {
		e = Q
		goto a
	}
	H = R
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if S == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if J != 0 {
		goto q
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if T == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aA != 0 {
		U = 16935381
		goto s
	}
r:
	U = 16900919
s:
	aB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = Fn4103(m, aC, U, y)
	a = m.M
	e = -1
a:
	m.G0 = y + 16
	return e
q:
	V = 16796644
	W = 0
	aE = m.G0
	c = aE - 112
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(r+788)))
	if uint32(X) <= uint32(c) {
		K = W
		goto f
	}
	if uint32(c) < uint32(X+-16384) {
		K = W
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if uint32(c) < uint32(aF) {
		goto t
	}
	z = r + 44
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	aG = *(*int32)(unsafe.Add(a, uint32(r+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aH = base.I32_div_s(aG-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	aJ = Fn4108(m, r, aI, 16857192, c+16)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + -1
u:
	K = base.B2i32(Y == 0)
f:
	m.G0 = c + 112
	if K != 0 {
		e = -1
		goto a
	}
	if l2 < H {
		goto v
	}
	e = l2
	goto a
t:
	aL = *(*int32)(unsafe.Add(a, uint32(r+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	aM = base.I32_div_s(aL-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	Z = c + 32
	aN = Fn12657(m, Z, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa+100)))
	ab = base.B2i32(l4 == 20198636)
	n = H
	o = l2
	f = aO
w:
	if f != 0 {
		goto x
	}
	v = int32(uint32(o+n) >> 1)
	g = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	if g == 0 {
		goto g
	}
	if ab == 0 {
		goto y
	}
	aP = Fn2162(m, g, l1, 0)
	a = m.M
	s = n
	t = o
	d = g
	u = f
	q = v
	l = aP
b:
	if l < 0 {
		aw = d
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if l != 0 {
		goto z
	}
	G = t
A:
	if l != 0 {
		goto B
	}
	O = q
C:
	if G < O {
		n = O
		o = G
		f = u
		goto w
	}
	av = G
D:
	e = av
	goto a
d:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if ax <= 1073741823 {
		goto E
	}
	e = -1
	goto a
h:
	x = aw
	goto d
c:
	aS = Fn2162(m, w, l1, 0)
	a = m.M
	s = D
	t = E
	d = w
	u = f
	q = F
	l = aS
	goto b
g:
	e = -1
	goto a
x:
	h = n
	i = o
F:
	j = int32(uint32(i+h) >> 1)
	p = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	if p == 0 {
		goto g
	}
	if ab == 0 {
		goto G
	}
	b = p
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aQ != aa {
		D = h
		E = i
		w = b
		F = j
		goto c
	}
	k = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, 0)
	a = m.M
	if k != 20150616 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, _consts[51])) = ah
	if ah != 0 {
		goto j
	}
	Fn2144(m, 20150616)
	a = m.M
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
	N = h
	C = j + 1
I:
	if C < N {
		h = N
		i = C
		goto F
	}
	av = C
	goto D
y:
	A = Fn862(m, l4, g)
	a = m.M
	if A == 0 {
		x = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		D = n
		E = o
		w = A
		F = v
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		D = n
		E = o
		w = A
		F = v
		goto c
	}
	Fn2144(m, g)
	a = m.M
	D = n
	E = o
	w = A
	F = v
	goto c
G:
	B = Fn862(m, l4, p)
	a = m.M
	if B == 0 {
		x = p
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		b = B
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		b = B
		goto e
	}
	Fn2144(m, p)
	a = m.M
	b = B
	goto e
H:
	if k != 20150632 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, _consts[50])) = al
	if al != 0 {
		goto l
	}
	Fn2144(m, 20150632)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	N = j
	C = i
	goto I
J:
	if k == 0 {
		aw = b
		goto h
	}
	if k != 20199428 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, _consts[49])) = ap
	if ap != 0 {
		goto n
	}
	Fn2144(m, 20199428)
	a = m.M
n:
	aq = 0
	aR = Fn2162(m, b, l1, aq)
	a = m.M
	s = h
	t = i
	d = b
	u = aq
	q = j
	l = aR
	goto b
K:
	L = Fn2163(m, k)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		s = h
		t = i
		d = b
		u = f
		q = j
		l = L
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		s = h
		t = i
		d = b
		u = f
		q = j
		l = L
		goto b
	}
	Fn2144(m, k)
	a = m.M
	s = h
	t = i
	d = b
	u = f
	q = j
	l = L
	goto b
z:
	G = q + 1
	goto A
B:
	O = s
	goto C
E:
	P = -1
	ay = ax + P
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		e = P
		goto a
	}
	Fn2144(m, x)
	a = m.M
	e = P
	goto a
}
func Fn5621(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.M
	var A, aa, aB, aC, bN, B, C, bO, bP, n, bQ, aD, D, aE, aF, ab int32
	var ac, o, bR, E, F, bS, bT, p, bU, aG, G, aH, aI, ad, ae, q int32
	var bV, H, I, bW, bX, r, bY, aJ, J, aK, aL, af, ag, s, aM, aN int32
	var aO, bZ, K, L, b0, b1, t, b2, aP, N, aQ, aR, ah, ai, u, O int32
	var f, v, b, aS, aT, aU, aV, g, P, aW, aX, b3, h, aY, b4, aZ int32
	var a0, a1, b5, a2, b6, b7, b8, b9, ca, Q, a3, a4, a5, a6, i, cb int32
	var R, S, cc, cd, w, ce, a7, T, a8, a9, aj, ak, x, cf, U, V int32
	var cg, ch, y, ci, ba, W, bb, bc, al, am, z int32
	var cj, ck, cl, cm, cn, co, cp, j, an, bd, cq, ao, be, bf, bg, bh int64
	var bi, k, bj, ap, X, bk, bl, bm, bn, cr, cs, ct, aq, Y, cu, ar int64
	var bo, bp, bq, br, cv, cw, cx, cy, l, as, bs, bt, bu, at, c, bv int64
	var au, av, Z, bw, bx, aw, by, bz, bA, bB, bC, d, ax, bD, bE, bF int64
	var bG, ay, az, bH, bI, bJ, bK, bL, e, aA, bM int64
	_, _, _, _, _, _, _ = bQ, bU, bY, b2, ca, ce, ci
	if l2 == 0 {
		goto r
	}
	if 34 < uint64(l1) {
		goto b
	}
	A = base.I32_wrap_i64(l1)
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[89]))))
	if uint64(cj) < uint64(l0) {
		goto s
	}
	aa = 3
	ck = *(*int64)(unsafe.Add(a, uint32(A<<(uint(aa)%32))+uint32(_consts[90])))
	aB = base.I32_wrap_i64(l0)
	cl = *(*int64)(unsafe.Add(a, uint32(aB<<(uint(aa)%32))+uint32(_consts[91])))
	aC = base.I32_wrap_i64(l0 - l1)
	cm = *(*int64)(unsafe.Add(a, uint32(aC<<(uint(aa)%32))+uint32(_consts[90])))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[92]))))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[92]))))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[92]))))
	j = ck * cl * cm << (uint((cn-(co+cp))&4294967295) % 64)
	if 1024 < uint64(j) {
		goto t
	}
	o = base.I32_wrap_i64(j)<<4 + 20252432
c:
	return o
i:
	if 1024 < uint64(e) {
		goto u
	}
	z = base.I32_wrap_i64(e)<<4 + 20252432
d:
	return z
j:
	ay = bE + -1
	az = bF + 1
	bH = bG
	bI = bh
v:
	bJ = base.I64_div_u_s(ay*bH, az)
	bK = -1
	bL = bI + bK
	if bL != 0 {
		ay = ay + bK
		az = az + 1
		bH = bJ
		bI = bL
		goto v
	}
	e = bJ
	goto i
w:
	if bh == 0 {
		e = aq
		goto i
	}
	bE = l0 + Y
	bF = 1 - Y
	bG = aq
	goto j
k:
	if 1024 < uint64(d) {
		goto x
	}
	x = base.I32_wrap_i64(d)<<4 + 20252432
e:
	return x
l:
	aw = bw + -1
	by = bx
	bz = br
y:
	bA = aw * by
	bB = -1
	bC = bz + bB
	if bC != 0 {
		aw = aw + bB
		by = bA
		bz = bC
		goto y
	}
	d = bA
	goto k
z:
	if br == 0 {
		d = au
		goto k
	}
	bw = l0 + av
	bx = au
	goto l
b:
	O = 0
	Z = int64(uint64(l1) >> 1)
	f = Fn5621(m, l0, Z, l2)
	a = m.M
	if f == O {
		i = O
		goto a
	}
	v = Fn5621(m, l0-Z, l1-Z, l2)
	a = m.M
	if v == 0 {
		P = f
		goto m
	}
	b = Fn532(m, f, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto o
	}
	Fn2144(m, v)
	a = m.M
o:
	if l2 != 0 {
		goto A
	}
	return b
r:
	if 20 < uint64(l1) {
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(l1)<<3)+uint32(_consts[93])))
	if uint64(cu) < uint64(l0) {
		goto b
	}
	if uint64(l0) < 128 {
		goto B
	}
	if 2 <= uint64(l1) {
		goto C
	}
	if 1024 < uint64(l0) {
		goto D
	}
	s = base.I32_wrap_i64(l0)<<4 + 20252432
f:
	return s
s:
	if 13 < uint64(l1) {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[94])))
	if uint64(cq) < uint64(l0) {
		goto b
	}
	if 2 <= uint64(l1) {
		goto E
	}
	if 1024 < uint64(l0) {
		goto F
	}
	q = base.I32_wrap_i64(l0)<<4 + 20252432
g:
	return q
t:
	if 1073741823 < uint64(j) {
		goto G
	}
	bN = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	if C == bN {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96]))) = bP + -1
	Fn2197(m, C)
	a = m.M
	D = C
I:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = base.I32_wrap_i64(j)
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(D+aE))) = aE
	o = D
	goto c
G:
	if uint64(j) < 1152921504606846976 {
		goto J
	}
	aF = 3
K:
	ab = Fn1646(m, aF)
	a = m.M
	if ab != 0 {
		goto L
	}
	o = 0
	goto c
H:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		bQ = Fn4137(m)
		a = m.M
		o = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	aD = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < aD {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aD + 1
M:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	D = n
	goto I
L:
	an = j
	ac = ab + 12
N:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(an) & 1073741823
	bd = int64(uint64(an) >> 30)
	if bd != 0 {
		an = bd
		ac = ac + 4
		goto N
	}
	o = ab
	goto c
J:
	aF = 2
	goto K
E:
	bf = l1 + -1
	bg = 3
	bh = bf & bg
	if uint64(bg) <= uint64(l1+-2) {
		goto O
	}
	bE = l0
	bF = 1
	bG = l0
	goto j
F:
	if 1073741823 < uint64(l0) {
		goto P
	}
	bR = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	if F == bR {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96]))) = bT + -1
	Fn2197(m, F)
	a = m.M
	G = F
R:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = base.I32_wrap_i64(l0)
	aH = 8
	*(*int32)(unsafe.Add(a, uint32(G+aH))) = aH
	q = G
	goto g
P:
	if uint64(l0) < 1152921504606846976 {
		goto S
	}
	aI = 3
T:
	ad = Fn1646(m, aI)
	a = m.M
	if ad != 0 {
		goto U
	}
	q = 0
	goto g
Q:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		bU = Fn4137(m)
		a = m.M
		q = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aG + 1
V:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	G = p
	goto R
U:
	ao = l0
	ae = ad + 12
W:
	*(*int32)(unsafe.Add(a, uint32(ae))) = base.I32_wrap_i64(ao) & 1073741823
	be = int64(uint64(ao) >> 30)
	if be != 0 {
		ao = be
		ae = ae + 4
		goto W
	}
	q = ad
	goto g
S:
	aI = 2
	goto T
O:
	bi = 0
	k = 5
	bj = l0
	ap = bi
X:
	X = l0 + ap
	bk = -4
	bl = -3
	bm = -2
	bn = -1
	cr = base.I64_div_u_s((X+bn)*bj, k+bl)
	cs = base.I64_div_u_s((X+bm)*cr, k+bm)
	ct = base.I64_div_u_s((X+bl)*cs, k+bn)
	aq = base.I64_div_u_s((X+bk)*ct, k)
	Y = ap + bk
	if bi-bf&-4 != Y {
		k = k + 4
		bj = aq
		ap = Y
		goto X
	}
	goto w
Y:
	bt = 0
	bu = l0
	at = bt
Z:
	c = l0 + at
	bv = -8
	au = (c + bv) * ((c + -7) * ((c + -6) * ((c + -5) * ((c + -4) * ((c + -3) * ((c + -2) * ((c + -1) * bu)))))))
	av = at + bv
	if bt-bp&-8 != av {
		bu = au
		at = av
		goto Z
	}
	goto z
B:
	aM = base.I32_wrap_i64(l0 - l1)
	aN = 3
	cv = *(*int64)(unsafe.Add(a, uint32(aM<<(uint(aN)%32))+uint32(_consts[90])))
	aO = base.I32_wrap_i64(l0)
	cw = *(*int64)(unsafe.Add(a, uint32(aO<<(uint(aN)%32))+uint32(_consts[91])))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[92]))))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[92]))))
	l = cv * cw << (uint((cx-cy)&4294967295) % 64)
	if 1024 < uint64(l) {
		goto aa
	}
	u = base.I32_wrap_i64(l)<<4 + 20252432
h:
	return u
C:
	bp = l1 + -1
	bq = 7
	br = bp & bq
	if uint64(bq) <= uint64(l1+-2) {
		goto Y
	}
	bw = l0
	bx = l0
	goto l
D:
	if 1073741823 < uint64(l0) {
		goto ab
	}
	bV = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	if I == bV {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96]))) = bX + -1
	Fn2197(m, I)
	a = m.M
	J = I
ad:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = base.I32_wrap_i64(l0)
	aK = 8
	*(*int32)(unsafe.Add(a, uint32(J+aK))) = aK
	s = J
	goto f
ab:
	if uint64(l0) < 1152921504606846976 {
		goto ae
	}
	aL = 3
af:
	af = Fn1646(m, aL)
	a = m.M
	if af != 0 {
		goto ag
	}
	s = 0
	goto f
ac:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		bY = Fn4137(m)
		a = m.M
		s = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	aJ = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aJ + 1
ah:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	J = r
	goto ad
ag:
	ar = l0
	ag = af + 12
ai:
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_wrap_i64(ar) & 1073741823
	bo = int64(uint64(ar) >> 30)
	if bo != 0 {
		ar = bo
		ag = ag + 4
		goto ai
	}
	s = af
	goto f
ae:
	aL = 2
	goto af
aa:
	if 1073741823 < uint64(l) {
		goto aj
	}
	bZ = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	if L == bZ {
		goto ak
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95]))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96]))) = b1 + -1
	Fn2197(m, L)
	a = m.M
	N = L
al:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = base.I32_wrap_i64(l)
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(N+aQ))) = aQ
	u = N
	goto h
aj:
	if uint64(l) < 1152921504606846976 {
		goto am
	}
	aR = 3
an:
	ah = Fn1646(m, aR)
	a = m.M
	if ah != 0 {
		goto ao
	}
	u = 0
	goto h
ak:
	t = Fn2372(m, 16)
	a = m.M
	if t == 0 {
		b2 = Fn4137(m)
		a = m.M
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20189268
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aP + 1
ap:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 1
	N = t
	goto al
ao:
	as = l
	ai = ah + 12
aq:
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.I32_wrap_i64(as) & 1073741823
	bs = int64(uint64(as) >> 30)
	if bs != 0 {
		as = bs
		ai = ai + 4
		goto aq
	}
	u = ah
	goto h
am:
	aR = 2
	goto an
a:
	return i
ar:
	b3 = m.G0
	h = b3 - 16
	m.G0 = h
	aY = Fn524(m, b, g, 116)
	a = m.M
	if aY != 20199428 {
		Q = aY
		goto as
	}
	b4 = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, _consts[49])) = a0
	if a0 != 0 {
		goto p
	}
	Fn2144(m, 20199428)
	a = m.M
p:
	a1 = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a2 = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+a2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b6
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	ca = Fn4103(m, b9, 17045799, h)
	a = m.M
	Q = b4
as:
	m.G0 = h + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	if a4 != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		i = Q
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		i = Q
		goto a
	}
	Fn2144(m, g)
	a = m.M
	i = Q
	goto a
m:
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		i = O
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		i = O
		goto a
	}
	Fn2144(m, P)
	a = m.M
	return 0
A:
	if b == 0 {
		return b
	}
	g = Fn5621(m, l1, Z, 1)
	a = m.M
	if g != 0 {
		goto ar
	}
	P = b
	goto m
x:
	if 1073741823 < uint64(d) {
		goto at
	}
	cb = 0
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	if S == cb {
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96]))) = cd + -1
	Fn2197(m, S)
	a = m.M
	T = S
av:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = base.I32_wrap_i64(d)
	a8 = 8
	*(*int32)(unsafe.Add(a, uint32(T+a8))) = a8
	x = T
	goto e
at:
	if uint64(d) < 1152921504606846976 {
		goto aw
	}
	a9 = 3
ax:
	aj = Fn1646(m, a9)
	a = m.M
	if aj != 0 {
		goto ay
	}
	x = 0
	goto e
au:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		ce = Fn4137(m)
		a = m.M
		x = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20189268
	a7 = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < a7 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = a7 + 1
az:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 1
	T = w
	goto av
ay:
	ax = d
	ak = aj + 12
aA:
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.I32_wrap_i64(ax) & 1073741823
	bD = int64(uint64(ax) >> 30)
	if bD != 0 {
		ax = bD
		ak = ak + 4
		goto aA
	}
	x = aj
	goto e
aw:
	a9 = 2
	goto ax
u:
	if 1073741823 < uint64(e) {
		goto aB
	}
	cf = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	if V == cf {
		goto aC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96]))) = ch + -1
	Fn2197(m, V)
	a = m.M
	W = V
aD:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = base.I32_wrap_i64(e)
	bb = 8
	*(*int32)(unsafe.Add(a, uint32(W+bb))) = bb
	z = W
	goto d
aB:
	if uint64(e) < 1152921504606846976 {
		goto aE
	}
	bc = 3
aF:
	al = Fn1646(m, bc)
	a = m.M
	if al != 0 {
		goto aG
	}
	z = 0
	goto d
aC:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		ci = Fn4137(m)
		a = m.M
		z = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20189268
	ba = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ba + 1
aH:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	W = y
	goto aD
aG:
	aA = e
	am = al + 12
aI:
	*(*int32)(unsafe.Add(a, uint32(am))) = base.I32_wrap_i64(aA) & 1073741823
	bM = int64(uint64(aA) >> 30)
	if bM != 0 {
		aA = bM
		am = am + 4
		goto aI
	}
	z = al
	goto d
aE:
	bc = 2
	goto aF
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bn, e, bo, X, D, bp, E, s, bq, Y, br, Z, bs, bt, bu, aa int32
	var bv, bw, i, bx, t, ab, by, ac, bz, ad, bA, j, bB, k, b, F int32
	var bC, l, G, bD, bE, bF, ae, af, x, o, bG, ag, ah, bH, ai, bI int32
	var aj, ak, bJ, al, am, an, bK, bL, h, ao, ap, aq, ar, p, as, at int32
	var u, bM, au, H, I, bN, J, av, bO, bP, aw, bQ, ax, bR, ay, az int32
	var K, aA, L, bS, n, N, bT, bU, bV, aB, aC, y, q, bW, aD, aE int32
	var bX, aF, bY, aG, aH, bZ, aI, aJ, aK, b0, b1, g, aL, aM, aN, b2 int32
	var aO, b3, aP, b4, b5, aQ, b6, b7, aR, b8, b9, ca, aS, aT, aU, cb int32
	var cc, aV, cd, ce, aW, aX, cf, f, z, aY, cg, ch, ci, aZ, cj, v int32
	var ck, a0, O, A, cl, a1, cm, a2, P, B, cn, a3, C, co, a4, d int32
	var a5, Q, a6, a7, R, cp, cq, cr, a8, a9, cs, S, ba, bb, bc, bd int32
	var T, be, bf, r, bg, bh, w, ct, bi, U, V, cu, cv, bj, W, bk int32
	var bl, bm, cw, cx, c int32
	_, _, _, _, _, _, _, _ = bJ, bK, bP, bZ, b0, b5, cu, cx
	bn = m.G0
	e = bn - 48
	m.G0 = e
	bo = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	X = l1 + 92
	D = *(*int32)(unsafe.Add(a, uint32(X)))
	if bo-D < l2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = D + l2
	bp = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	t = bp + D
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if l2 == 1 {
		j = ab
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	ac = by<<8 | ab
	if l2 == 2 {
		j = ac
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	ad = bz<<16 | ac
	if l2 == 3 {
		j = ad
		goto g
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	j = bA<<24 | ad
g:
	if 0 < j {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, bB, 17003537)
	a = m.M
	c = -1
a:
	m.G0 = e + 48
	return c
w:
	E = e + 44
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if s <= l2^2147483647 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, bq, 17032977)
	a = m.M
	i = -1
c:
	if !(0 <= i) {
		c = -1
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+44))
	t = bx
	goto x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if Y < 0 {
		goto k
	}
	if Y <= s {
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, br, 16921336)
	a = m.M
	i = -1
	goto c
k:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if bt != 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, bu, 16950429)
	a = m.M
	i = -1
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = Z
	if Z-s < l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = s + l2
	bs = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + s
	i = l2
	goto c
B:
	aa = Fn5693(m, l0, l1, l2)
	a = m.M
	if !(0 <= aa) {
		i = -1
		goto c
	}
	if !(uint32(l2) <= uint32(aa)) {
		bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, bv, 16950429)
		a = m.M
		i = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	bw = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	i = l2
	goto c
y:
	k = -1
	b = Fn1648(m, j)
	a = m.M
	if b == 0 {
		c = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bC = m.G0
	l = bC - 16
	m.G0 = l
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G == 20193232 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if bD&536870912 != 0 {
		goto h
	}
	bE = Fn2627(m, G, 20193232)
	a = m.M
	if bE != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	h = 0
d:
	m.G0 = l + 16
	if h == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
D:
	ar = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+ar)))
	as = *(*int32)(unsafe.Add(a, uint32(p+12)))
	at = p + ar
	u = *(*int32)(unsafe.Add(a, uint32(at)))
	bM = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if u != bM {
		J = u
		av = as
		goto E
	}
	au = int32(uint32(u)>>3) + 6
	if uint32(u^2147483647) < uint32(au) {
		goto i
	}
	H = au + u
	if 536870911 < uint32(H) {
		goto i
	}
	I = Fn2364(m, as, H<<2)
	a = m.M
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p+24))) = H
	*(*int32)(unsafe.Add(a, uint32(p+12))) = I
	bN = *(*int32)(unsafe.Add(a, uint32(p+8)))
	J = bN
	av = I
E:
	*(*int32)(unsafe.Add(a, uint32(at))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(av+J<<2))) = h
	c = 0
	goto a
C:
	aw = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(bQ+88)))
	if ax == aw {
		ay = aw
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = bR
F:
	if ay == 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		c = k
		goto a
	}
	K = -1
	aA = az + K
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		c = K
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = K
	goto a
h:
	bF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bF != 20225472 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ae != -1 {
		an = ae
		goto m
	}
H:
	af = Fn2165(m, b)
	a = m.M
	if af != -1 {
		an = af
		goto m
	}
	x = 0
	o = Fn4125(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	if bG == ag {
		goto I
	}
	Fn4105(m, o)
	a = m.M
	h = x
	goto d
m:
	bK = Fn1781(m, F, b, an, l+12)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = bL
	goto d
I:
	ah = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ah != 20193232 {
		goto J
	}
	aj = 17036955
	ak = ag
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	bJ = Fn4103(m, ak, aj, l)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		h = x
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		h = x
		goto d
	}
	Fn2144(m, o)
	a = m.M
	h = x
	goto d
J:
	bH = Fn2627(m, ah, 20193232)
	a = m.M
	if bH != 0 {
		goto L
	}
	ai = 17036996
M:
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = ai
	ak = bI
	goto K
L:
	ai = 17036955
	goto M
i:
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	bP = Fn1132(m, bO)
	a = m.M
	c = k
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bS = m.G0
	n = bS - 16
	m.G0 = n
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if N == 20193232 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bT&536870912 != 0 {
		goto j
	}
	bU = Fn2627(m, N, 20193232)
	a = m.M
	if bU != 0 {
		goto j
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	g = 0
e:
	m.G0 = n + 16
	if g != 0 {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	aN = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aO == aN {
		aP = aN
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = b3
O:
	if aP != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = Fn4103(m, b4, 16945749, e)
	a = m.M
	c = k
	goto a
N:
	aQ = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(g+aQ)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&aQ == 0 {
		goto f
	}
	aR = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(g+aR)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+87))))
	if b9&aR != 0 {
		goto P
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	aS = -1
Q:
	if aS != 2 {
		goto f
	}
	aT = 16
	aU = *(*int32)(unsafe.Add(a, uint32(g+aT)))
	cb = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if cc&aT == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cd = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&16 == 0 {
		goto f
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	aX = e + 32
	cf = m.G0
	f = cf - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 == aW {
		goto R
	}
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1 | aZ
	cj = Fn2179(m, z, f+12, 20290032, f+8)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if -1 < cj {
		goto S
	}
	if v&1 != 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto o
	}
	Fn2144(m, v)
	a = m.M
o:
	O = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A&1 != 0 {
		d = O
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = cl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		d = O
		goto b
	}
	Fn2144(m, A)
	a = m.M
	d = O
b:
	m.G0 = f + 16
	if d != 0 {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		c = k
		goto a
	}
	Q = -1
	a6 = a5 + Q
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		c = Q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = Q
	goto a
j:
	bV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bV != 20225472 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aB != -1 {
		aK = aB
		goto p
	}
U:
	aC = Fn2165(m, b)
	a = m.M
	if aC != -1 {
		aK = aC
		goto p
	}
	y = 0
	q = Fn4125(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	if bW == aD {
		goto V
	}
	Fn4105(m, q)
	a = m.M
	g = y
	goto e
p:
	b0 = Fn1781(m, L, b, aK, n+12)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = b1
	goto e
V:
	aE = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aE != 20193232 {
		goto W
	}
	aG = 17036955
	aH = aD
X:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	bZ = Fn4103(m, aH, aG, n)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		g = y
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		g = y
		goto e
	}
	Fn2144(m, q)
	a = m.M
	g = y
	goto e
W:
	bX = Fn2627(m, aE, 20193232)
	a = m.M
	if bX != 0 {
		goto Y
	}
	aF = 17036996
Z:
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = aF
	aH = bY
	goto X
Y:
	aF = 17036955
	goto Z
f:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	if bm != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = Fn4103(m, cw, 16839206, e+16)
	a = m.M
	c = k
	goto a
P:
	ca = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aS = ca
	goto Q
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	R = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if cp&32 != 0 {
		goto aa
	}
	if R == 20193232 {
		goto ab
	}
	cq = Fn2627(m, R, 20193232)
	a = m.M
	if cq == 0 {
		goto ac
	}
ab:
	cr = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cr, 16792923)
	a = m.M
	S = -1
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	bc = -1
	if bc < S {
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		c = bc
		goto a
	}
	T = -1
	be = bd + T
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		c = T
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = T
	goto a
R:
	aY = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if aY == 0 {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cg != 0 {
		d = 0
		goto b
	}
ae:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, z, ci, 16920368)
	a = m.M
	d = ch
	goto b
S:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aX
	a2 = -2
	P = Fn875(m, z, cm&a2, v&a2, aX)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B&1 != 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	a3 = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto t
	}
	Fn2144(m, B)
	a = m.M
t:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C&1 != 0 {
		d = P
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	a4 = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		d = P
		goto b
	}
	Fn2144(m, C)
	a = m.M
	d = P
	goto b
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 1
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
ag:
	cs = Fn1792(m, a7, b, d)
	a = m.M
	S = cs
	goto r
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	S = -1
	goto r
ad:
	bf = 8
	r = *(*int32)(unsafe.Add(a, uint32(l1+bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bh = r + bf
	w = *(*int32)(unsafe.Add(a, uint32(bh)))
	ct = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if w != ct {
		bj = bg
		W = w
		goto u
	}
	bi = int32(uint32(w)>>3) + 6
	if uint32(w^2147483647) < uint32(bi) {
		goto v
	}
	U = bi + w
	if 536870911 < uint32(U) {
		goto v
	}
	V = Fn2364(m, bg, U<<2)
	a = m.M
	if V != 0 {
		goto ah
	}
v:
	cu = Fn4137(m)
	a = m.M
	bk = -1
ai:
	c = bk
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(bh))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bj+W<<2))) = d
	bk = 0
	goto ai
ah:
	*(*int32)(unsafe.Add(a, uint32(r+24))) = U
	*(*int32)(unsafe.Add(a, uint32(r+12))) = V
	cv = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bj = V
	W = cv
	goto u
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bz, j, A, bA, R, am, an, S, g, T, k, o, u, U, ao, ap int32
	var aq, V, ar, bB, B, W, v, bC, bD, bE, l, bF, bG, bH, as, bI int32
	var c, bJ, C, bK, D, bL, at, E, bM, X, p, au, av, aw, ax, Y int32
	var ay, az, aA, Z, aB, aC, bN, w, aD, bO, bP, aE, aa, aF, x, bQ int32
	var bR, bS, n, bT, bU, bV, aG, bW, d, bX, F, bY, G, bZ, aH, H int32
	var b0, ab, q, aI, aJ, aK, aL, ac, aM, aN, aO, ad, aP, aQ, b1, y int32
	var aR, b2, b3, aS, b4, r, s, t, h, f, aT, b5, b6, b7, b8, ae int32
	var b9, ca, aU, cb, aV, cc, cd, ce, cf, aW, I, aX, aY, aZ, J, a0 int32
	var a1, a2, K, a3, a4, a5, L, a6, af, a7, z, a8, cg, a9, ch, ci int32
	var cj, ba, N, bb, ck, O, cl, ag, cm, bc, bd, ah, be, bf, cn, ai int32
	var co, bg, cp, cq, cr, cs, aj, ct, i, bh, ak, bi, bj, cu, cv, bk int32
	var bl, b, bm, cw, bn, bo, bp, P, cx, bq, br, bs, bt, bu, cy, bv int32
	var cz, bw, bx, cA, by, al, cB, cC, Q, e int32
	_, _, _, _, _, _ = bI, bW, b8, cj, cs, cC
	bz = m.G0
	j = bz - 48
	m.G0 = j
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	an = l1 + 16
	S = bA + A
t:
	g = -1
	T = 1
	k = 0
	o = Fn4244(m, an, A, l2, k, 20441564, T, T, k, k, j+16)
	a = m.M
	if o == k {
		e = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	U = 16798100
	ao = 16987762
	ap = S + -1
	if ap == 0 {
		r = ao
		s = U
		t = T
		h = k
		f = u
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aq != 0 {
		goto u
	}
	B = 1
	W = ap
v:
	v = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if v != 0 {
		goto w
	}
	aa = 16987762
	aF = W
x:
	x = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if x != 0 {
		goto y
	}
	aS = 16798100
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	r = aa
	s = aS
	t = B
	h = b4
	f = u
b:
	aT = l0 + 156
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b5 == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4116(m, b6, 16950555)
	a = m.M
B:
	e = -1
a:
	m.G0 = j + 48
	return e
C:
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	r = 16987762
	s = 16798100
	t = am
	h = 0
	f = bB
	goto b
s:
	R = l1 + 16
	if R == 0 {
		goto D
	}
	am = 1
	if A == am {
		goto C
	}
D:
	an = R
	S = A
	goto t
u:
	V = Fn2163(m, aq)
	a = m.M
	if V < 0 {
		e = g
		goto a
	}
	ar = S + -2
	if ar != 0 {
		B = V
		W = ar
		goto v
	}
	r = ao
	s = U
	t = V
	h = 0
	f = u
	goto b
w:
	bC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+87))))
	if bD&16 != 0 {
		goto E
	}
	bE = m.G0
	l = bE - 16
	m.G0 = l
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	if v != 20198636 {
		goto F
	}
	as = 16920033
G:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(l))) = 16868104
	bI = Fn4103(m, bF, 16847981, l)
	a = m.M
	m.G0 = l + 16
	e = g
	goto a
E:
	c = Fn3114(m, v, j+12)
	a = m.M
	if c == 0 {
		e = g
		goto a
	}
	if c&3 == 0 {
		p = c
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bJ != 0 {
		goto H
	}
	aD = c - c
I:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aD == bO {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bP, 16867040)
	a = m.M
	e = g
	goto a
F:
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	as = bH
	goto G
J:
	aE = W + -1
	if aE == 0 {
		r = c
		s = U
		t = B
		h = k
		f = u
		goto b
	}
	aa = c
	aF = aE
	goto x
d:
	aD = w - c
	goto I
c:
	au = p + -5
	av = p + -4
K:
	aw = 4
	ax = au + aw
	Y = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = Y
		goto K
	}
	aA = ax
	Z = Y
L:
	aB = 1
	aC = aA + aB
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN != 0 {
		aA = aC
		Z = Z + aB
		goto L
	}
	w = aC
	goto d
H:
	C = c + 1
	if C&3 == 0 {
		p = C
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bK == 0 {
		w = C
		goto d
	}
	D = c + 2
	if D&3 == 0 {
		p = D
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bL == 0 {
		w = D
		goto d
	}
	at = 3
	E = c + at
	if E&at == 0 {
		p = E
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM == 0 {
		w = E
		goto d
	}
	X = c + 4
	if X&3 != 0 {
		w = X
		goto d
	}
	p = X
	goto c
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&16 != 0 {
		goto M
	}
	bS = m.G0
	n = bS - 16
	m.G0 = n
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	if x != 20198636 {
		goto N
	}
	aG = 16920033
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(n))) = 16868104
	bW = Fn4103(m, bT, 16847981, n)
	a = m.M
	m.G0 = n + 16
	e = g
	goto a
M:
	d = Fn3114(m, x, j+12)
	a = m.M
	if d == 0 {
		e = g
		goto a
	}
	if d&3 == 0 {
		q = d
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bX != 0 {
		goto P
	}
	aR = d - d
Q:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aR == b2 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b3, 16867040)
	a = m.M
	e = g
	goto a
N:
	bU = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	aG = bV
	goto O
R:
	if aF == 1 {
		r = aa
		s = d
		t = B
		h = k
		f = u
		goto b
	}
	aS = d
	goto z
f:
	aR = y - d
	goto Q
e:
	aI = q + -5
	aJ = q + -4
S:
	aK = 4
	aL = aI + aK
	ac = aJ + aK
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	aN = -2139062144
	if (16843008-aM|aM)&aN == aN {
		aI = aL
		aJ = ac
		goto S
	}
	aO = aL
	ad = ac
T:
	aP = 1
	aQ = aO + aP
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if b1 != 0 {
		aO = aQ
		ad = ad + aP
		goto T
	}
	y = aQ
	goto f
P:
	F = d + 1
	if F&3 == 0 {
		q = F
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bY == 0 {
		y = F
		goto f
	}
	G = d + 2
	if G&3 == 0 {
		q = G
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bZ == 0 {
		y = G
		goto f
	}
	aH = 3
	H = d + aH
	if H&aH == 0 {
		q = H
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if b0 == 0 {
		y = H
		goto f
	}
	ab = d + 4
	if ab&3 != 0 {
		y = ab
		goto f
	}
	q = ab
	goto e
U:
	Q = 0
	base.MemoryFill(m, al, Q, int32(128))
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = al
	e = Q
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if b7 == 0 {
		goto V
	}
	b8 = Fn5725(m, l0)
	a = m.M
V:
	ae = l0 + 120
	b9 = Fn2158(m, f, 20296508, ae)
	a = m.M
	if b9 < 0 {
		goto h
	}
	ca = Fn2158(m, f, 20297508, l0+112)
	a = m.M
	if ca < 0 {
		goto h
	}
	aU = l0 + 108
	cb = Fn2158(m, f, 20297392, aU)
	a = m.M
	if cb < 0 {
		goto h
	}
	aV = l0 + 116
	cc = Fn2158(m, f, 20297572, aV)
	a = m.M
	if cc < 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cd == 0 {
		goto W
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ce != 0 {
		z = 0
		goto i
	}
W:
	cf = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cf, 16842029)
	a = m.M
h:
	aW = l0 + 108
	I = *(*int32)(unsafe.Add(a, uint32(aW)))
	if I == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto j
	}
	Fn2144(m, I)
	a = m.M
j:
	aZ = l0 + 112
	J = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if J == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	if a1 != 0 {
		goto k
	}
	Fn2144(m, J)
	a = m.M
k:
	a2 = l0 + 116
	K = *(*int32)(unsafe.Add(a, uint32(a2)))
	if K == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto l
	}
	Fn2144(m, K)
	a = m.M
l:
	a5 = -1
	L = *(*int32)(unsafe.Add(a, uint32(ae)))
	if L == 0 {
		z = a5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		z = a5
		goto i
	}
	af = -1
	a7 = a6 + af
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		z = af
		goto i
	}
	Fn2144(m, L)
	a = m.M
	z = af
i:
	if z < 0 {
		goto g
	}
	a8 = l0 + 128
	cg = Fn2368(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg
	a9 = Fn2368(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = a9
	ch = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ch == 0 {
		goto X
	}
	if a9 != 0 {
		goto Y
	}
X:
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = Fn1132(m, ci)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 0
	goto B
Y:
	if h == 0 {
		goto Z
	}
	if h != 20198636 {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = t
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = 20439860
	ck = m.G0
	O = ck - 16
	m.G0 = O
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	if cl&2 == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(N+448)))
	if ag == 0 {
		goto ac
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if cm == bb {
		aj = ag
		goto n
	}
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(N+172)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if bd < 2 {
		goto m
	}
	ah = bc + 20
	be = bd + -1
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bf+85))))
	if cn&2 == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bf+448)))
	if ai == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	if co == bb {
		aj = ai
		goto n
	}
o:
	bg = be + -1
	if bg != 0 {
		ah = ah + 4
		be = bg
		goto ad
	}
m:
	cp = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[12]))
	cs = Fn4103(m, cr, 16923199, O)
	a = m.M
	aj = cq
n:
	m.G0 = O + 16
	ct = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	i = *(*int32)(unsafe.Add(a, uint32(ct+64)))
	bh = 0
	ak = *(*int32)(unsafe.Add(a, uint32(i+84)))
	bi = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ak&4 == bh {
		bl = bi
		goto ae
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+444)))
	cu = *(*int32)(unsafe.Add(a, uint32(bj+16)))
	cv = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bk = cu + cv
	bl = bi + bk<<2 + (bk+3)&-4 + 4
ae:
	b = Fn4221(m, bl, (int32(uint32(ak)>>14)&1+base.B2i32(ak&24 != bh))<<3)
	a = m.M
	if b == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bm + 1
af:
	Fn2197(m, b)
	a = m.M
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i+84))))
	if cw&4 == 0 {
		goto p
	}
	Fn1893(m, b, i)
	a = m.M
p:
	if b != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	goto g
aa:
	ba = Fn571(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = ba
	if ba == 0 {
		goto g
	}
	goto ab
ag:
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bn
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b+bn))) = bo
	bp = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bp
	if bp == bo {
		goto ah
	}
	P = b + -8
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if cx == 0 {
		goto ai
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 32
	al = Fn2362(m, 128)
	a = m.M
	if al != 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = Fn1132(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	goto g
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		goto r
	}
	Fn2144(m, b)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	by = Fn1132(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = by
	if by == 0 {
		goto g
	}
	goto q
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto q
ai:
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+3836)))
	bs = br + 4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = P
	bu = b + -4
	cy = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt | cy&3
	bv = bq + 3824
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cz + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	*(*int32)(unsafe.Add(a, uint32(bs))) = P
	goto aj
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a8, c, b, a9, ba, R, bb, S, bc, T, U, V, W, J, bd, be int32
	var t, bf, X, g, Y, bg, bh, bi, Z, aa, bj, u, bk, v, bl, ab int32
	var h, ac, bm, bn, bo, ad, ae, bp, w, bq, x, br, af, i, ag, bs int32
	var bt, bu, ah, ai, bv, y, aj, ak, al, K, bw, d, z, bx, by, bz int32
	var e, am, an, bA, bB, A, L, bC, ao, B, ap, aq, bD, bE, bF, ar int32
	var k, as, at, au, bG, bH, l, av, aw, ax, bI, N, ay, j, r, az int32
	var aA, n, aB, aC, aD, aE, bJ, aF, aG, o, bK, aH, aI, aJ, bL, bM int32
	var bN, C, O, bO, aK, D, aL, aM, bP, bQ, bR, aN, bS, E, aO, bT int32
	var bU, aP, aQ, aR, bV, aS, bW, aT, bX, bY, aU, P, bZ, p, aV, b0 int32
	var b1, q, b2, F, aW, b3, b4, b5, b6, G, Q, aX, aY, s, aZ, a0 int32
	var a1, b7, a2, H, a3, a4, b8, b9, a5, I, a6, a7, f int32
	_, _ = bJ, b6
	a8 = m.G0
	c = a8 - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	if ba != 0 {
		goto z
	}
	f = 0
a:
	m.G0 = c + 48
	return f
z:
	R = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if S == R {
		T = R
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = bc
A:
	if T != 0 {
		f = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if U == 0 {
		goto m
	}
	V = b + 40
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto m
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = J
	bd = Fn6206(m, b, U, W)
	a = m.M
	if bd < J {
		f = J
		goto a
	}
m:
	be = m.G0
	t = be - 16
	m.G0 = t
	if l2 != 0 {
		goto B
	}
	g = 20198636
C:
	Y = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if Y == 0 {
		u = g
		goto f
	}
	bg = Fn1799(m, Y, g, t+12)
	a = m.M
	if bg != 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bi = Fn1807(m, bh, g, g)
	a = m.M
	if bi == 0 {
		u = g
		goto f
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bj
f:
	m.G0 = t + 16
	bk = m.G0
	v = bk - 16
	m.G0 = v
	if l3 != 0 {
		goto E
	}
	h = 20198636
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ac == 0 {
		w = h
		goto g
	}
	bm = Fn1799(m, ac, h, v+12)
	a = m.M
	if bm != 0 {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bo = Fn1807(m, bn, h, h)
	a = m.M
	if bo == 0 {
		w = h
		goto g
	}
G:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bp
g:
	m.G0 = v + 16
	bq = m.G0
	x = bq - 16
	m.G0 = x
	if l4 != 0 {
		goto H
	}
	i = 20198636
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ag == 0 {
		y = i
		goto h
	}
	bs = Fn1799(m, ag, i, x+12)
	a = m.M
	if bs != 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bu = Fn1807(m, bt, i, i)
	a = m.M
	if bu == 0 {
		y = i
		goto h
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bv
h:
	m.G0 = x + 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2865
	aj = 17037730
	ak = 16
	al = c + ak
	K = 0
	bw = m.G0
	d = bw - ak
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	z = Fn4648(m, aj, K)
	a = m.M
	if z < K {
		e = K
		goto i
	}
	if z != 0 {
		goto K
	}
	e = 20198636
i:
	m.G0 = d + 16
	am = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if e != 0 {
		goto L
	}
	an = 0
	if am == an {
		goto q
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[97]))
	if bB == bA {
		goto q
	}
	A = 20453936
	L = 0
M:
	bC = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ao = bC + L
	B = *(*int32)(unsafe.Add(a, uint32(ao)))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	if aq != 0 {
		goto j
	}
	Fn2144(m, B)
	a = m.M
j:
	bD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(A+-28)))
	m.T0[bE].(func(*base.Module, int32, int32))(m, bD, 0)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if bF != 0 {
		A = A + 32
		L = L + 4
		goto M
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ar == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar+132))) = 2863
N:
	f = an
	goto a
B:
	bf = Fn12685(m, l2)
	a = m.M
	X = Fn3123(m, l2, bf, 16798100)
	a = m.M
	if X != 0 {
		g = X
		goto C
	}
	u = 0
	goto f
E:
	bl = Fn12685(m, l3)
	a = m.M
	ab = Fn3123(m, l3, bl, 16798100)
	a = m.M
	if ab != 0 {
		h = ab
		goto F
	}
	w = 0
	goto g
H:
	br = Fn12685(m, l4)
	a = m.M
	af = Fn3123(m, l4, br, 16798100)
	a = m.M
	if af != 0 {
		i = af
		goto I
	}
	y = 0
	goto h
K:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bx
	if z == 1 {
		by = Fn4649(m, d+8, d+4)
		a = m.M
		e = by
		goto i
	}
	bz = Fn4650(m, d+8, d+4, 0, z)
	a = m.M
	e = bz
	goto i
L:
	k = *(*int32)(unsafe.Add(a, uint32(am+56)))
	if k != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto P
	}
	f = 0
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
Q:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn860(m, bH, k, e, bG)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	if l != 0 {
		goto b
	}
	ax = 825
	bI = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = Fn4110(m, N)
	a = m.M
	j = Fn1776(m)
	a = m.M
	if j == bI {
		goto c
	}
	r = Fn925(m, 16961100, 16906139, ax)
	a = m.M
	if r != 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	Fn4131(m, ay)
	a = m.M
S:
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o+520)))
	switch bK {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto s
	}
	Fn2144(m, e)
	a = m.M
s:
	if l != 0 {
		goto X
	}
	aJ = 0
	bL = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if bL == aJ {
		goto t
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[97]))
	if bN == bM {
		goto t
	}
	C = 20453936
	O = 0
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(b+52)))
	aK = bO + O
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if D == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto k
	}
	Fn2144(m, D)
	a = m.M
k:
	bP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(C+-28)))
	m.T0[bQ].(func(*base.Module, int32, int32))(m, bP, 0)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if bR != 0 {
		C = C + 32
		O = O + 4
		goto Y
	}
t:
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aN == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aN+132))) = 2863
Z:
	f = aJ
	goto a
P:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = 0
		goto a
	}
	Fn2144(m, e)
	a = m.M
	f = 0
	goto a
R:
	n = Fn1402(m, N, r, j, 0)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	Fn2144(m, j)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	Fn2144(m, r)
	a = m.M
v:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+20))) = ax
	Fn4100(m, N, ay)
	a = m.M
	bJ = Fn5136(m, n)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto w
	}
	Fn2144(m, n)
	a = m.M
w:
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(o+520))) = 2
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(o+304))) = 36
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(o+520))) = 2
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(o+304))) = 44
	goto b
X:
	bS = m.G0
	E = bS - 16
	m.G0 = E
	aO = Fn1653(m, l, E+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bT == 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn4116(m, bU, 16900847)
	a = m.M
aa:
	m.G0 = E + 16
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto x
	}
	Fn2144(m, l)
	a = m.M
x:
	aR = 0
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if aS == aR {
		aT = aR
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = bW
ab:
	if aT == 0 {
		f = aO
		goto a
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = bY + 88
	P = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX
	*(*int32)(unsafe.Add(a, uint32(c))) = 16906139
	bZ = m.G0
	p = bZ - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	aV = p + 12
	Fn2994(m, aV)
	a = m.M
	b0 = Fn3065(m, aV, 16911619, c)
	a = m.M
	if -1 < b0 {
		goto ac
	}
	Fn2998(m, p+12)
	a = m.M
	q = 0
ad:
	m.G0 = p + 48
	if q == 0 {
		goto ae
	}
	b2 = m.G0
	F = b2 - 16
	m.G0 = F
	aW = *(*int32)(unsafe.Add(a, uint32(P+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if b3&64 != 0 {
		goto af
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[12]))
	b6 = Fn4103(m, b5, 17046154, F)
	a = m.M
	s = -1
d:
	m.G0 = F + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto y
	}
	Fn2144(m, q)
	a = m.M
y:
	if -1 < s {
		goto e
	}
ae:
	a1 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = b7 + 88
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	if H == a1 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto e
	}
	Fn2144(m, H)
	a = m.M
e:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = b9 + 88
	I = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = P
	if I == b8 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto l
	}
	Fn2144(m, I)
	a = m.M
l:
	f = aO
	goto a
ac:
	b1 = Fn3011(m, p+12)
	a = m.M
	q = b1
	goto ad
af:
	G = Fn1146(m, P, q)
	a = m.M
	if G == 0 {
		s = -1
		goto d
	}
	Q = 0
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		s = Q
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		s = Q
		goto d
	}
	Fn2144(m, G)
	a = m.M
	s = Q
	goto d
}
func Fn6245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bh, b, bi, bj, T, bk, U, bl, V, W, X, Y, Z, bm, bn, t int32
	var bo, aa, e, ab, bp, bq, br, ac, ad, bs, u, bt, ae, bu, v, bv int32
	var af, f, ag, bw, bx, by, ah, ai, bz, w, bA, x, bB, aj, g, ak int32
	var bC, bD, bE, al, am, bF, y, bG, z, bH, an, h, ao, bI, bJ, bK int32
	var ap, aq, bL, A, bM, B, bN, ar, i, as, bO, bP, bQ, at, au, bR int32
	var C, av, aw, ax, N, bS, c, D, bT, bU, bV, d, ay, bW, bX, E int32
	var O, bY, az, F, aA, aB, bZ, b0, b1, aC, k, aD, aE, aF, b2, b3 int32
	var q, aG, aH, aI, b4, P, aJ, j, r, aK, aL, l, aM, aN, aO, aP int32
	var b5, aQ, aR, n, b6, aS, aT, b7, b8, b9, G, Q, ca, aU, H, aV int32
	var aW, cb, cc, cd, aX, aY, aZ, a0, ce, a1, cf, a2, cg, ch, a3, R int32
	var ci, o, a4, cj, ck, p, cl, I, a5, cm, cn, co, cp, J, S, a6 int32
	var a7, s, a8, a9, ba, cq, bb, K, bc, bd, cr, cs, be, L, bf, bg int32
	_, _ = b5, cp
	bh = m.G0
	b = bh - 48
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+68)))
	if bj == 0 {
		goto a
	}
	T = 0
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(bk+88)))
	if U == T {
		V = T
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = bl
D:
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if W == 0 {
		goto o
	}
	X = l0 + 40
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto o
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	bm = Fn6206(m, l0, W, Y)
	a = m.M
	if bm < Z {
		goto a
	}
o:
	bn = m.G0
	t = bn - 16
	m.G0 = t
	if l1 != 0 {
		goto E
	}
	e = 20198636
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ab == 0 {
		u = e
		goto f
	}
	bp = Fn1799(m, ab, e, t+12)
	a = m.M
	if bp != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	br = Fn1807(m, bq, e, e)
	a = m.M
	if br == 0 {
		u = e
		goto f
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bs
f:
	m.G0 = t + 16
	if l3 != 0 {
		goto H
	}
	ae = 20198636
I:
	bu = m.G0
	v = bu - 16
	m.G0 = v
	if l5 != 0 {
		goto J
	}
	f = 20198636
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ag == 0 {
		w = f
		goto g
	}
	bw = Fn1799(m, ag, f, v+12)
	a = m.M
	if bw != 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	by = Fn1807(m, bx, f, f)
	a = m.M
	if by == 0 {
		w = f
		goto g
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bz
g:
	m.G0 = v + 16
	bA = m.G0
	x = bA - 16
	m.G0 = x
	if l6 != 0 {
		goto M
	}
	g = 20198636
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		y = g
		goto h
	}
	bC = Fn1799(m, ak, g, x+12)
	a = m.M
	if bC != 0 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bE = Fn1807(m, bD, g, g)
	a = m.M
	if bE == 0 {
		y = g
		goto h
	}
O:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bF
h:
	m.G0 = x + 16
	bG = m.G0
	z = bG - 16
	m.G0 = z
	if l7 != 0 {
		goto P
	}
	h = 20198636
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ao == 0 {
		A = h
		goto i
	}
	bI = Fn1799(m, ao, h, z+12)
	a = m.M
	if bI != 0 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bK = Fn1807(m, bJ, h, h)
	a = m.M
	if bK == 0 {
		A = h
		goto i
	}
R:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	bL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bL
i:
	m.G0 = z + 16
	bM = m.G0
	B = bM - 16
	m.G0 = B
	if l8 != 0 {
		goto S
	}
	i = 20198636
T:
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if as == 0 {
		C = i
		goto j
	}
	bO = Fn1799(m, as, i, B+12)
	a = m.M
	if bO != 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bQ = Fn1807(m, bP, i, i)
	a = m.M
	if bQ == 0 {
		C = i
		goto j
	}
U:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto t
	}
	Fn2144(m, i)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bR
j:
	m.G0 = B + 16
	*(*int32)(unsafe.Add(a, uint32(b+40))) = C
	*(*int32)(unsafe.Add(a, uint32(b+36))) = A
	*(*int32)(unsafe.Add(a, uint32(b+32))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	av = 16985570
	aw = 16
	ax = b + aw
	N = 0
	bS = m.G0
	c = bS - aw
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	D = Fn4648(m, av, N)
	a = m.M
	if D < N {
		d = N
		goto k
	}
	if D != 0 {
		goto V
	}
	d = 20198636
k:
	m.G0 = c + 16
	ay = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d != 0 {
		goto W
	}
	if ay == 0 {
		goto u
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[97]))
	if bX == bW {
		goto u
	}
	E = 20453936
	O = 0
X:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	az = bY + O
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aB
	if aB != 0 {
		goto l
	}
	Fn2144(m, F)
	a = m.M
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(E+-28)))
	m.T0[b0].(func(*base.Module, int32, int32))(m, bZ, 0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b1 != 0 {
		E = E + 32
		O = O + 4
		goto X
	}
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC+132))) = 2863
a:
	m.G0 = b + 48
	return
E:
	bo = Fn12685(m, l1)
	a = m.M
	aa = Fn3123(m, l1, bo, 16798100)
	a = m.M
	if aa != 0 {
		e = aa
		goto F
	}
	u = 0
	goto f
H:
	bt = Fn3050(m, l3, l4, 0, 16798100, 0)
	a = m.M
	ae = bt
	goto I
J:
	bv = Fn12685(m, l5)
	a = m.M
	af = Fn3123(m, l5, bv, 16798100)
	a = m.M
	if af != 0 {
		f = af
		goto K
	}
	w = 0
	goto g
M:
	bB = Fn12685(m, l6)
	a = m.M
	aj = Fn3123(m, l6, bB, 16798100)
	a = m.M
	if aj != 0 {
		g = aj
		goto N
	}
	y = 0
	goto h
P:
	bH = Fn12685(m, l7)
	a = m.M
	an = Fn3123(m, l7, bH, 16798100)
	a = m.M
	if an != 0 {
		h = an
		goto Q
	}
	A = 0
	goto i
S:
	bN = Fn12685(m, l8)
	a = m.M
	ar = Fn3123(m, l8, bN, 16798100)
	a = m.M
	if ar != 0 {
		i = ar
		goto T
	}
	C = 0
	goto j
V:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bT
	if D == 1 {
		bU = Fn4649(m, c+8, c+4)
		a = m.M
		d = bU
		goto k
	}
	bV = Fn4650(m, c+8, c+4, 0, D)
	a = m.M
	d = bV
	goto k
W:
	k = *(*int32)(unsafe.Add(a, uint32(ay+68)))
	if k != 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aF + 1
Z:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn860(m, b3, k, d, b2)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto v
	}
	Fn2144(m, k)
	a = m.M
v:
	if q != 0 {
		goto b
	}
	aI = 648
	b4 = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = Fn4110(m, P)
	a = m.M
	j = Fn1776(m)
	a = m.M
	if j == b4 {
		goto c
	}
	r = Fn925(m, 16961100, 16894086, aI)
	a = m.M
	if r != 0 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	Fn4131(m, aJ)
	a = m.M
ab:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n+520)))
	switch b6 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	Fn2144(m, d)
	a = m.M
w:
	if q != 0 {
		goto ag
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if b7 == 0 {
		goto x
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[97]))
	if b9 == b8 {
		goto x
	}
	G = 20453936
	Q = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aU = ca + Q
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto m
	}
	Fn2144(m, H)
	a = m.M
m:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(G+-28)))
	m.T0[cc].(func(*base.Module, int32, int32))(m, cb, 0)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if cd != 0 {
		G = G + 32
		Q = Q + 4
		goto ah
	}
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aX == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aX+132))) = 2863
ai:
	goto a
aa:
	l = Fn1402(m, P, r, j, 0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto z
	}
	Fn2144(m, r)
	a = m.M
z:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+20))) = aI
	Fn4100(m, P, aJ)
	a = m.M
	b5 = Fn5136(m, l)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto A
	}
	Fn2144(m, l)
	a = m.M
A:
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(n+520))) = 2
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(n+304))) = 36
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(n+520))) = 2
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(n+304))) = 44
	goto b
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto B
	}
	Fn2144(m, q)
	a = m.M
B:
	a0 = 0
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce+88)))
	if a1 == a0 {
		a2 = a0
		goto aj
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = cf
aj:
	if a2 == 0 {
		goto a
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = ch + 88
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cg
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894086
	ci = m.G0
	o = ci - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	a4 = o + 12
	Fn2994(m, a4)
	a = m.M
	cj = Fn3065(m, a4, 16911619, b)
	a = m.M
	if -1 < cj {
		goto ak
	}
	Fn2998(m, o+12)
	a = m.M
	p = 0
al:
	m.G0 = o + 48
	if p == 0 {
		goto am
	}
	cl = m.G0
	I = cl - 16
	m.G0 = I
	a5 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if cm&64 != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	cp = Fn4103(m, co, 17046154, I)
	a = m.M
	s = -1
d:
	m.G0 = I + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto C
	}
	Fn2144(m, p)
	a = m.M
C:
	if -1 < s {
		goto e
	}
am:
	ba = 0
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = cq + 88
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	if K == ba {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto e
	}
	Fn2144(m, K)
	a = m.M
e:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	be = cs + 88
	L = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = R
	if L == cr {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto n
	}
	Fn2144(m, L)
	a = m.M
n:
	goto a
ak:
	ck = Fn3011(m, o+12)
	a = m.M
	p = ck
	goto al
an:
	J = Fn1146(m, R, p)
	a = m.M
	if J == 0 {
		s = -1
		goto d
	}
	S = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		s = S
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		s = S
		goto d
	}
	Fn2144(m, J)
	a = m.M
	s = S
	goto d
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, i, aK, aL, G, aM, H, aN, I, J, K, L, N, aO, aP, d int32
	var O, P, aQ, Q, R, aR, j, aS, S, y, T, z, aT, U, A, V int32
	var W, X, aU, aV, aW, c, aX, aY, aZ, B, p, a0, Y, q, Z, aa int32
	var a1, a2, a3, ab, a4, r, a5, ac, e, ad, a6, a7, a8, ae, af, a9 int32
	var n, ag, ah, ba, bb, bc, C, s, bd, ai, t, aj, ak, be, bf, bg int32
	var al, am, D, bh, b, u, bi, bj, bk, f, an, bl, bm, E, v, bn int32
	var ao, w, ap, aq, bo, bp, bq, ar, h, as, br, bs, x, at, au, av int32
	var bt, F, aw, g, o, ax, ay, k, az, aA, aB, aC, bu, aD, aE, l int32
	var bv, aF, aG, aH, aI, bw int32
	var bx int64
	_ = bu
	aJ = m.G0
	i = aJ - 16
	m.G0 = i
	aK = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+76)))
	if aL == 0 {
		goto a
	}
	G = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if H == G {
		I = G
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aN
w:
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto k
	}
	K = l0 + 40
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto k
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aO = Fn6206(m, l0, J, L)
	a = m.M
	if aO < N {
		goto a
	}
k:
	aP = m.G0
	d = aP - 32
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(O+788)))
	if uint32(P) <= uint32(d) {
		goto l
	}
	if uint32(d) < uint32(P+-16384) {
		goto l
	}
	aQ = Fn3723(m, O, 16893950)
	a = m.M
	if aQ != 0 {
		c = 0
		goto b
	}
l:
	Q = 0
	R = l2 + 12
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	j = Fn2567(m, aR)
	a = m.M
	if j == Q {
		c = Q
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	if aS < 1 {
		goto m
	}
	S = 0
	y = S
	T = S
	z = j + 16
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	U = Fn6250(m, aT+y)
	a = m.M
	if U != 0 {
		goto y
	}
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		c = A
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		c = A
		goto b
	}
	Fn2144(m, j)
	a = m.M
	c = A
b:
	m.G0 = d + 32
	if c != 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aX == 0 {
		goto n
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[97]))
	if aZ == aY {
		goto n
	}
	B = 0
	p = 20453936
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Y = a0 + B
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p+-28)))
	m.T0[a2].(func(*base.Module, int32, int32))(m, a1, 0)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3 != 0 {
		B = B + 4
		p = p + 32
		goto A
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ab == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab+132))) = 2863
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn8313(m, bw, l2)
	a = m.M
	m.G0 = i + 16
	return
z:
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	if l1 != 0 {
		goto B
	}
	e = 20198636
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ad == 0 {
		n = e
		goto g
	}
	a6 = Fn1799(m, ad, e, r+12)
	a = m.M
	if a6 != 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a8 = Fn1807(m, a7, e, e)
	a = m.M
	if a8 == 0 {
		n = e
		goto g
	}
D:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	n = a9
g:
	m.G0 = r + 16
	if n != 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if ba == 0 {
		goto q
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[97]))
	if bc == bb {
		goto q
	}
	C = 0
	s = 20453936
F:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ai = bd + C
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[bf].(func(*base.Module, int32, int32))(m, be, 0)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if bg != 0 {
		C = C + 4
		s = s + 32
		goto F
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2863
G:
	goto a
m:
	aV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(d))) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2865
	aW = Fn4647(m, 17037773, d)
	a = m.M
	c = aW
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	X = T + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if X < aU {
		y = y + 20
		T = X
		z = z + 4
		goto x
	}
	goto m
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	am = 16985590
	D = 0
	bh = m.G0
	b = bh - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	u = Fn4648(m, am, D)
	a = m.M
	if u < D {
		f = D
		goto i
	}
	if u != 0 {
		goto H
	}
	f = 20198636
i:
	m.G0 = b + 16
	an = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if f != 0 {
		goto I
	}
	if an == 0 {
		goto r
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[97]))
	if bm == bl {
		goto r
	}
	E = 0
	v = 20453936
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ao = bn + E
	w = *(*int32)(unsafe.Add(a, uint32(ao)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto j
	}
	Fn2144(m, w)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(v+-28)))
	m.T0[bp].(func(*base.Module, int32, int32))(m, bo, 0)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq != 0 {
		E = E + 4
		v = v + 32
		goto J
	}
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar+132))) = 2863
K:
	goto a
B:
	a5 = Fn12685(m, l1)
	a = m.M
	ac = Fn3123(m, l1, a5, 16798100)
	a = m.M
	if ac != 0 {
		e = ac
		goto C
	}
	n = 0
	goto g
H:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if u == 1 {
		bj = Fn4649(m, b+8, b+4)
		a = m.M
		f = bj
		goto i
	}
	bk = Fn4650(m, b+8, b+4, 0, u)
	a = m.M
	f = bk
	goto i
I:
	h = *(*int32)(unsafe.Add(a, uint32(an+76)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
L:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	x = Fn860(m, bs, h, f, br)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	if x != 0 {
		goto M
	}
	av = 729
	bt = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = Fn4110(m, F)
	a = m.M
	g = Fn1776(m)
	a = m.M
	if g == bt {
		goto e
	}
	o = Fn925(m, 16961100, 16894109, av)
	a = m.M
	if o != 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	Fn4131(m, aw)
	a = m.M
O:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l+520)))
	switch bv {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	Fn6209(m, l0)
	a = m.M
d:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
	goto d
N:
	k = Fn1402(m, F, o, g, 0)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	Fn2144(m, g)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto u
	}
	Fn2144(m, o)
	a = m.M
u:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+20))) = av
	Fn4100(m, F, aw)
	a = m.M
	bu = Fn5136(m, k)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto v
	}
	Fn2144(m, k)
	a = m.M
v:
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l+520))) = 2
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(l+304))) = 36
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(l+520))) = 2
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(l+304))) = 44
	goto c
}
func Fn7125(m *base.Module, l0 int32) int32 {
	a := m.M
	var b1, o, b, K, aq, ar, b2, c, as, at, b3, L, b4, N, au, av int32
	var b5, b6, aw, ax, O, ay, az, aA, aB, aC, aD, aE, b7, x, aF, b8 int32
	var b9, aG, ca, cb, cc, cd, P, aH, aI, aJ, ce, y, aK, cf, cg, aL int32
	var ch, ci, cj, ck, Q, aM, aN, aO, cl, z, aP, cm, cn, aQ, co, cp int32
	var cq, cr, R, aR, aS, aT, cs, A, aU, ct, cu, aV, cv, cw, cx, cy int32
	var S, aW, aX, aY, cz, B, aZ, cA, cB, a0, cC, cD, cE, cF, T, a1 int32
	var a2, a3, cG, C, a4, cH, cI, a5, cJ, cK, cL, cM, U, V, a6, W int32
	var d, X, a7, Y, a8, Z, a9, aa, ba, ab, bb, ac, bc, ad, bd, ae int32
	var be, bf, bg, bh, bi, bj, cN, D, cO, cP, cQ, cR, cS, cT, af, E int32
	var p, bk, bl, ag, bm, bn, bo, bp, h, cU, F, cV, cW, cX, cY, cZ int32
	var c0, ah, G, q, bq, br, ai, bs, bt, bu, bv, i, c1, H, c2, c3 int32
	var c4, c5, c6, c7, aj, I, r, bw, bx, ak, by, bz, bA, bB, j, bC int32
	var l, bD, s, c8, bE, bF, t, c9, bG, bH, da, J, bI, db, dc, bJ int32
	var dd, de, df, dg, al, k, n, dh, bK, bL, bM, bN, bO, bP, u, am int32
	var bQ, bR, v, di, w, bS, bT, bU int32
	var e, bV, bW, dj, dk, an, dl, f, bX, bY, dm, dn, ao, do, g, bZ float64
	var b0, dp, dq, ap, dr float64
	_, _, _, _, _, _, _ = cc, cj, cq, cx, cE, cL, df
	b1 = m.G0
	o = b1 - 16
	m.G0 = o
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K != 0 {
		goto B
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if w == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		goto h
	}
	Fn2144(m, w)
	a = m.M
h:
	m.G0 = o + 16
	return bS
a:
	Fn7123(m, b)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = di
	bS = -1
	goto m
B:
	aq = o + 12
	ar = 0
	b2 = m.G0
	c = b2 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	as = Fn4775(m, K)
	a = m.M
	if as == ar {
		goto f
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	b3 = Fn1799(m, as, 20285524, c+8)
	a = m.M
	if b3 < at {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto b
	}
	if L == 20198636 {
		goto b
	}
	b4 = Fn3366(m, L, c+12)
	a = m.M
	if -1 < b4 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	if av != 0 {
		goto f
	}
	Fn2144(m, N)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	aB = -1
D:
	m.G0 = c + 16
	if aB < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[98]))
	aD = Fn12692(m, aC, 46)
	a = m.M
	if aD != 0 {
		goto E
	}
	aE = aC
F:
	b7 = m.G0
	x = b7 - 16
	m.G0 = x
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 20198044 {
		goto n
	}
	b8 = Fn2627(m, aF, 20198044)
	a = m.M
	if b8 != 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b9, 16923486)
	a = m.M
	P = -1
o:
	m.G0 = x + 16
	if P < 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[99]))
	aI = Fn12692(m, aH, 46)
	a = m.M
	if aI != 0 {
		goto G
	}
	aJ = aH
H:
	ce = m.G0
	y = ce - 16
	m.G0 = y
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aK == 20198044 {
		goto p
	}
	cf = Fn2627(m, aK, 20198044)
	a = m.M
	if cf != 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cg, 16923486)
	a = m.M
	Q = -1
q:
	m.G0 = y + 16
	if Q < 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[100]))
	aN = Fn12692(m, aM, 46)
	a = m.M
	if aN != 0 {
		goto I
	}
	aO = aM
J:
	cl = m.G0
	z = cl - 16
	m.G0 = z
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aP == 20198044 {
		goto r
	}
	cm = Fn2627(m, aP, 20198044)
	a = m.M
	if cm != 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cn, 16923486)
	a = m.M
	R = -1
s:
	m.G0 = z + 16
	if R < 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[101]))
	aS = Fn12692(m, aR, 46)
	a = m.M
	if aS != 0 {
		goto K
	}
	aT = aR
L:
	cs = m.G0
	A = cs - 16
	m.G0 = A
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aU == 20198044 {
		goto t
	}
	ct = Fn2627(m, aU, 20198044)
	a = m.M
	if ct != 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cu, 16923486)
	a = m.M
	S = -1
u:
	m.G0 = A + 16
	if S < 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[102]))
	aX = Fn12692(m, aW, 46)
	a = m.M
	if aX != 0 {
		goto M
	}
	aY = aW
N:
	cz = m.G0
	B = cz - 16
	m.G0 = B
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aZ == 20198044 {
		goto v
	}
	cA = Fn2627(m, aZ, 20198044)
	a = m.M
	if cA != 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cB, 16923486)
	a = m.M
	T = -1
w:
	m.G0 = B + 16
	if T < 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[103]))
	a2 = Fn12692(m, a1, 46)
	a = m.M
	if a2 != 0 {
		goto O
	}
	a3 = a1
P:
	cG = m.G0
	C = cG - 16
	m.G0 = C
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a4 == 20198044 {
		goto x
	}
	cH = Fn2627(m, a4, 20198044)
	a = m.M
	if cH != 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cI, 16923486)
	a = m.M
	U = -1
y:
	m.G0 = C + 16
	if U < 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = 0
	W = Fn2642(m, a6, 20479156, a6, l0, 20216096)
	a = m.M
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if V == 0 {
		goto Q
	}
	d = *(*int32)(unsafe.Add(a, uint32(V+12)))
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
R:
	Y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a8 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8 + 1
S:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
T:
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
U:
	ab = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
V:
	ac = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bc {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc + 1
W:
	ad = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
X:
	ae = *(*int32)(unsafe.Add(a, uint32(d+32)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = W
Z:
	s = Fn1648(m, 1)
	a = m.M
	c8 = Fn4654(m, l0, 16979713, s)
	a = m.M
	if s == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto i
	}
	Fn2144(m, s)
	a = m.M
i:
	if c8 < 0 {
		goto a
	}
	t = Fn1648(m, 9999)
	a = m.M
	c9 = Fn4654(m, l0, 16979705, t)
	a = m.M
	if t == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto j
	}
	Fn2144(m, t)
	a = m.M
j:
	if c9 < 0 {
		goto a
	}
	da = m.G0
	J = da - 16
	m.G0 = J
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bI == 20198044 {
		goto z
	}
	db = Fn2627(m, bI, 20198044)
	a = m.M
	if db != 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, dc, 16923486)
	a = m.M
	al = -1
A:
	m.G0 = J + 16
	if al < 0 {
		goto a
	}
	k = Fn4220(m, 20155396)
	a = m.M
	if k != 0 {
		goto aa
	}
	n = 0
ab:
	dh = Fn4654(m, l0, 16987688, n)
	a = m.M
	if n == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	if dh < 0 {
		goto a
	}
	bM = 0
	bN = -1
	bO = Fn4775(m, K)
	a = m.M
	if bO == bM {
		v = bN
		goto g
	}
	bP = 0
	u = Fn3363(m, l0, bP)
	a = m.M
	if u == bP {
		v = bN
		goto g
	}
	am = Fn1807(m, bO, 20285524, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		v = am
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		v = am
		goto g
	}
	Fn2144(m, u)
	a = m.M
	v = am
g:
	if -1 < v {
		w = V
		bS = bM
		goto m
	}
	goto a
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aA
	aB = base.B2i32(aA != 0)
	goto D
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b5 != 20198636 {
		goto l
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	aw = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = ax
	if ax != 0 {
		goto l
	}
	Fn2144(m, 20198636)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	if az != 0 {
		goto b
	}
	Fn2144(m, O)
	a = m.M
	goto b
E:
	aE = aD + 1
	goto F
n:
	aG = Fn2105(m, l0)
	a = m.M
	if aG == 0 {
		ca = *(*int32)(unsafe.Add(a, _consts[6]))
		cb = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = cb
		cc = Fn4103(m, ca, 16964383, x)
		a = m.M
		P = -1
		goto o
	}
	cd = Fn1870(m, aG, aE, 20475824)
	a = m.M
	P = cd
	goto o
G:
	aJ = aI + 1
	goto H
p:
	aL = Fn2105(m, l0)
	a = m.M
	if aL == 0 {
		ch = *(*int32)(unsafe.Add(a, _consts[6]))
		ci = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(y))) = ci
		cj = Fn4103(m, ch, 16964383, y)
		a = m.M
		Q = -1
		goto q
	}
	ck = Fn1870(m, aL, aJ, 20477916)
	a = m.M
	Q = ck
	goto q
I:
	aO = aN + 1
	goto J
r:
	aQ = Fn2105(m, l0)
	a = m.M
	if aQ == 0 {
		co = *(*int32)(unsafe.Add(a, _consts[6]))
		cp = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(z))) = cp
		cq = Fn4103(m, co, 16964383, z)
		a = m.M
		R = -1
		goto s
	}
	cr = Fn1870(m, aQ, aO, 20476700)
	a = m.M
	R = cr
	goto s
K:
	aT = aS + 1
	goto L
t:
	aV = Fn2105(m, l0)
	a = m.M
	if aV == 0 {
		cv = *(*int32)(unsafe.Add(a, _consts[6]))
		cw = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(A))) = cw
		cx = Fn4103(m, cv, 16964383, A)
		a = m.M
		S = -1
		goto u
	}
	cy = Fn1870(m, aV, aT, 20474960)
	a = m.M
	S = cy
	goto u
M:
	aY = aX + 1
	goto N
v:
	a0 = Fn2105(m, l0)
	a = m.M
	if a0 == 0 {
		cC = *(*int32)(unsafe.Add(a, _consts[6]))
		cD = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = cD
		cE = Fn4103(m, cC, 16964383, B)
		a = m.M
		T = -1
		goto w
	}
	cF = Fn1870(m, a0, aY, 20474464)
	a = m.M
	T = cF
	goto w
O:
	a3 = a2 + 1
	goto P
x:
	a5 = Fn2105(m, l0)
	a = m.M
	if a5 == 0 {
		cJ = *(*int32)(unsafe.Add(a, _consts[6]))
		cK = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(C))) = cK
		cL = Fn4103(m, cJ, 16964383, C)
		a = m.M
		U = -1
		goto y
	}
	cM = Fn1870(m, a5, a3, 20478816)
	a = m.M
	U = cM
	goto y
Q:
	bf = Fn1648(m, 1000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = bf
	if bf == 0 {
		goto a
	}
	bg = Fn1648(m, 1000000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bg
	if bg == 0 {
		goto a
	}
	bh = Fn1648(m, 60000000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bh
	if bh == 0 {
		goto a
	}
	bi = Fn1648(m, 86400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bi
	if bi == 0 {
		goto a
	}
	bj = 16
	e = float64(3.6e+09)
	cN = m.G0
	D = cN - bj
	m.G0 = D
	bV = base.F64_abs(e)
	if base.F64_lt(bV, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	cO = Fn1648(m, base.I32_trunc_sat_f64_s(e))
	a = m.M
	h = cO
c:
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(b+bj))) = h
	if h == 0 {
		goto a
	}
	f = float64(8.64e+10)
	cU = m.G0
	F = cU - 16
	m.G0 = F
	bX = base.F64_abs(f)
	if base.F64_lt(bX, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	cV = Fn1648(m, base.I32_trunc_sat_f64_s(f))
	a = m.M
	i = cV
d:
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	if i == 0 {
		goto a
	}
	g = float64(6.048e+11)
	c1 = m.G0
	H = c1 - 16
	m.G0 = H
	bZ = base.F64_abs(g)
	if base.F64_lt(bZ, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	c2 = Fn1648(m, base.I32_trunc_sat_f64_s(g))
	a = m.M
	j = c2
e:
	m.G0 = H + 16
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	if j == 0 {
		goto a
	}
	bC = 1
	l = 0
	bD = Fn6954(m, 1970, bC, bC, l, l, l, l, 20474300, l, 20477916)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bD
	if bD == l {
		goto a
	}
	goto Z
ac:
	if base.F64_ne(bV, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[78]))
		Fn4116(m, cQ, 16870035)
		a = m.M
		h = cP
		goto c
	}
	if base.F64_eq(e, e) == 0 {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, cS, 16870076)
		a = m.M
		h = cR
		goto c
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto af
	}
	bW = e
ag:
	dj = Fn12581(m, bW, D+12)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = cT + -1
	E = base.I32_div_s(af, int32(30))
	p = Fn1646(m, E+1)
	a = m.M
	if p != 0 {
		goto ah
	}
	h = 0
	goto c
af:
	bW = base.F64_neg(e)
	goto ag
ah:
	if af < -29 {
		goto ai
	}
	bk = 2
	dk = Fn12583(m, dj, af-E*30+1)
	a = m.M
	an = dk
	bl = E + bk
	ag = E<<(uint(bk)%32) + p + 12
aj:
	bm = base.I32_trunc_sat_f64_u(an)
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm
	dl = Fn12583(m, base.F64_sub(an, base.F64_convert_i32_u(bm)), 30)
	a = m.M
	bn = bl + -1
	if 1 < bn {
		an = dl
		bl = bn
		ag = ag + -4
		goto aj
	}
ai:
	if base.F64_lt(e, float64(0)) == 0 {
		h = p
		goto c
	}
	bo = p + 8
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 2 - bp&3 | bp&-8
	h = p
	goto c
ad:
	if base.F64_ne(bX, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		cW = 0
		cX = *(*int32)(unsafe.Add(a, _consts[78]))
		Fn4116(m, cX, 16870035)
		a = m.M
		i = cW
		goto d
	}
	if base.F64_eq(f, f) == 0 {
		cY = 0
		cZ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, cZ, 16870076)
		a = m.M
		i = cY
		goto d
	}
	if base.F64_lt(f, float64(0)) != 0 {
		goto ak
	}
	bY = f
al:
	dm = Fn12581(m, bY, F+12)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ah = c0 + -1
	G = base.I32_div_s(ah, int32(30))
	q = Fn1646(m, G+1)
	a = m.M
	if q != 0 {
		goto am
	}
	i = 0
	goto d
ak:
	bY = base.F64_neg(f)
	goto al
am:
	if ah < -29 {
		goto an
	}
	bq = 2
	dn = Fn12583(m, dm, ah-G*30+1)
	a = m.M
	ao = dn
	br = G + bq
	ai = G<<(uint(bq)%32) + q + 12
ao:
	bs = base.I32_trunc_sat_f64_u(ao)
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs
	do = Fn12583(m, base.F64_sub(ao, base.F64_convert_i32_u(bs)), 30)
	a = m.M
	bt = br + -1
	if 1 < bt {
		ao = do
		br = bt
		ai = ai + -4
		goto ao
	}
an:
	if base.F64_lt(f, float64(0)) == 0 {
		i = q
		goto d
	}
	bu = q + 8
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 2 - bv&3 | bv&-8
	i = q
	goto d
ae:
	if base.F64_ne(bZ, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		c3 = 0
		c4 = *(*int32)(unsafe.Add(a, _consts[78]))
		Fn4116(m, c4, 16870035)
		a = m.M
		j = c3
		goto e
	}
	if base.F64_eq(g, g) == 0 {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, c6, 16870076)
		a = m.M
		j = c5
		goto e
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto ap
	}
	b0 = g
aq:
	dp = Fn12581(m, b0, H+12)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = c7 + -1
	I = base.I32_div_s(aj, int32(30))
	r = Fn1646(m, I+1)
	a = m.M
	if r != 0 {
		goto ar
	}
	j = 0
	goto e
ap:
	b0 = base.F64_neg(g)
	goto aq
ar:
	if aj < -29 {
		goto as
	}
	bw = 2
	dq = Fn12583(m, dp, aj-I*30+1)
	a = m.M
	ap = dq
	bx = I + bw
	ak = I<<(uint(bw)%32) + r + 12
at:
	by = base.I32_trunc_sat_f64_u(ap)
	*(*int32)(unsafe.Add(a, uint32(ak))) = by
	dr = Fn12583(m, base.F64_sub(ap, base.F64_convert_i32_u(by)), 30)
	a = m.M
	bz = bx + -1
	if 1 < bz {
		ap = dr
		bx = bz
		ak = ak + -4
		goto at
	}
as:
	if base.F64_lt(g, float64(0)) == 0 {
		j = r
		goto e
	}
	bA = r + 8
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 2 - bB&3 | bB&-8
	j = r
	goto e
z:
	bJ = Fn2105(m, l0)
	a = m.M
	if bJ == 0 {
		dd = *(*int32)(unsafe.Add(a, _consts[6]))
		de = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J))) = de
		df = Fn4103(m, dd, 16964383, J)
		a = m.M
		al = -1
		goto A
	}
	dg = Fn1870(m, bJ, 16993091, 20474300)
	a = m.M
	al = dg
	goto A
aa:
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 16987679
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 20479440
	n = k
	goto ab
}
func Fn7401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, bn, bo, e, bp, bq, br, w, bs, ac, ad, ae, af, bt, I, J int32
	var ag, bu, x, ah, ai, bv, aj, o, ak, al, am, bw, an, bx, ao, by int32
	var bz, bA, bB, k, bC, ap, bD, bE, p, K, aq, ar, q, as, bF, bG int32
	var bH, bI, bJ, L, bK, y, b, bL, bM, bN, bO, bP, i, at, bQ, au int32
	var r, N, j, av, bR, bS, bT, l, bU, bV, bW, bX, bY, bZ, b0, aw int32
	var ax, ay, b1, b2, az, aA, b3, aB, O, b4, P, b5, b6, b7, Q, b8 int32
	var b9, aC, ca, cb, n, cc, aD, aE, R, cd, aF, S, ce, cf, s, T int32
	var cg, aG, aH, aI, ch, c, aJ, aK, ci, cj, ck, f, g, t, aL, aM int32
	var cl, u, aN, aO, aP, aQ, cm, aR, aS, cn, co, cp, aT, aU, d, aV int32
	var U, z, cq, aW, V, cr, cs, aX, aY, W, aZ, X, A, ct, a0, B int32
	var a1, a2, C, cu, cv, a3, cw, D, a4, Y, E, cx, a5, cy, a6, cz int32
	var a7, cA, a8, a9, cB, cC, ba, bb, bc, bd, be, bf, Z, bg, cD, cE int64
	var bh, aa, cF, bi, cG, bj, cH, bk, bl, cI, F, v, G, ab, h, bm int64
	_, _, _, _, _, _, _ = bY, b1, b8, cp, cq, ct, cx
	if uint32(l2) < 2 {
		goto E
	}
	H = 0
	bn = Fn4245(m, 17002051, l2, H, 1)
	a = m.M
	if bn == H {
		D = H
		goto d
	}
E:
	if l2 < 1 {
		goto F
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn507(m, bo)
	a = m.M
	if e == 0 {
		goto G
	}
	if e != 0 {
		goto H
	}
	Fn4147(m, 16960771, 714)
	a = m.M
o:
	aj = -1
I:
	o = aj
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	if o != -1 {
		goto J
	}
G:
	am = 0
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if an == am {
		ao = am
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = bx
K:
	if ao == 0 {
		goto L
	}
	return 0
f:
	cy = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cz == cy {
		goto M
	}
	Fn4116(m, a6, 16954067)
	a = m.M
	return 0
r:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = a4
	Y = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cx = base.B2i32(E == 1)
	if E == 1 {
		goto N
	}
	a5 = E
O:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	if E == 1 {
		goto P
	}
	Fn4611(m, Y)
	a = m.M
P:
	return 0
d:
	return D
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bC == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bD == 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	q = int32(uint32(bE) >> 31)
g:
	as = 0
	if q < as {
		D = as
		goto d
	}
	if q == 0 {
		goto t
	}
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bF == 0 {
		goto u
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if a7 == -1 {
		goto u
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(a7-cA) != 0 {
		goto t
	}
u:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bH, 16925873)
	a = m.M
	return bG
h:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	k = bB
	goto s
J:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bA < 1 {
		goto f
	}
	if -1 < o {
		k = o
		goto s
	}
	goto h
F:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < bz {
		goto h
	}
	goto f
H:
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+87))))
	if bq&1 == 0 {
		br = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, br, 16951298)
		a = m.M
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(w)) {
		bs = *(*int32)(unsafe.Add(a, uint32(e+12)))
		o = bs * (1 - w&3)
		goto p
	}
	ac = 3
	ad = int32(uint32(w) >> (uint(ac) % 32))
	ae = w & ac
	af = ad<<2 + e
	bt = *(*int32)(unsafe.Add(a, uint32(af+8)))
	I = bt
	J = af + 4
	ag = ad + -1
S:
	if 3 < uint32(I) {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	x = bu | I<<30
	ah = ag + -1
	if 0 < ah {
		I = x
		J = J + -4
		ag = ah
		goto S
	}
	if x < 0 {
		goto T
	}
	o = x * (1 - ae)
	goto p
i:
	bv = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn4116(m, bv, 16803312)
	a = m.M
	goto o
T:
	if uint32(ae) < 2 {
		goto i
	}
	ai = -2147483648
	if x == ai {
		aj = ai
		goto I
	}
	goto i
L:
	by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if by < 1 {
		goto f
	}
	goto h
t:
	if k != 0 {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, _consts[104]))
	return bI
R:
	p = Fn2167(m, ap, 20286236)
	a = m.M
	if p == 0 {
		return 0
	}
	K = Fn2163(m, p)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		q = K
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		q = K
		goto g
	}
	Fn2144(m, p)
	a = m.M
	q = K
	goto g
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bJ == 0 {
		goto j
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if a8 == -1 {
		goto j
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	L = base.I32_wrap_i64(a8 - a9)
	if L < 1 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = bK + base.I32_wrap_i64(a9)
	if L < k {
		goto V
	}
	b = k
W:
	if -1 < b {
		goto X
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bM, 16907759)
	a = m.M
	j = bL
c:
	if j != 0 {
		goto Y
	}
	return 0
j:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	cC = Fn4870(m, 0)
	a = m.M
	bS = Fn4595(m, bR, cC, 0)
	a = m.M
	if bS != 0 {
		goto Z
	}
	bT = m.G0
	l = bT - 32
	m.G0 = l
	bU = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bV = Fn5115(m)
	a = m.M
	if bU != bV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[27]))
	bY = Fn4103(m, bX, 16983070, l)
	a = m.M
	O = bW
v:
	m.G0 = l + 32
	if O == 0 {
		D = 0
		goto d
	}
Z:
	b4 = m.G0
	P = b4 - 16
	m.G0 = P
	b5 = *(*int32)(unsafe.Add(a, _consts[105]))
	if b5 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if b6 != 0 {
		goto ab
	}
	b7 = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(b7)
ab:
	Q = 20244208
	b8 = Fn12477(m, Q)
	a = m.M
	b9 = Fn12478(m, Q, 20130272)
	a = m.M
	if b9 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = Q
w:
	aC = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aC
	m.G0 = P + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aC
	ca = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ca == 0 {
		goto k
	}
	cb = m.G0
	n = cb - 16
	m.G0 = n
	cc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cc == 0 {
		goto e
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ba == -1 {
		goto e
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if bb == ba {
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	bd = 0
	aD = l0 + 64
	be = *(*int64)(unsafe.Add(a, uint32(aD)))
	if be < bd {
		goto ac
	}
	bf = be - bc
ad:
	Z = bc - bb + bf
	if Z == 0 {
		goto x
	}
	bg = 0
	cD = Fn7388(m, l0, bg-Z, 1)
	a = m.M
	if bg <= cD {
		goto ae
	}
	c = 0
a:
	m.G0 = n + 16
	if c == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto y
	}
	Fn2144(m, c)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ci == 0 {
		goto af
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cG != -1 {
		goto ag
	}
	bj = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cj == 0 {
		F = bj
		goto l
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if cH == -1 {
		F = bj
		goto l
	}
ag:
	bk = 0
	bl = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if bl < bk {
		F = bk
		goto l
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	F = cI - bl
l:
	ck = m.G0
	f = ck - 32
	m.G0 = f
	v = -1
	g = Fn1669(m, F)
	a = m.M
	if g == 0 {
		h = v
		goto b
	}
	t = Fn1648(m, 1)
	a = m.M
	if t != 0 {
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		h = v
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		h = v
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = v
b:
	m.G0 = f + 32
	bm = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = bm
	if h == bm {
		goto r
	}
af:
	aT = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = aU
	if aU != 0 {
		goto k
	}
	Fn2144(m, 20198636)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	d = Fn743(m, k, 0)
	a = m.M
	if d != 0 {
		goto ai
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aV
	U = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cq = base.B2i32(z == 1)
	if z == 1 {
		goto aj
	}
	aW = z
ak:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aW)
	if z == 1 {
		goto al
	}
	Fn4611(m, U)
	a = m.M
al:
	return 0
Y:
	av = l0 + 56
	cB = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av))) = cB + base.I64_extend_i32_s(b)
	return j
V:
	b = L
	goto W
X:
	if y == 0 {
		goto am
	}
	if b == 1 {
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		j = bN*24 + 20268852
		goto c
	}
am:
	if b == 0 {
		j = 20268832
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bO = 0
		bP = *(*int32)(unsafe.Add(a, _consts[78]))
		Fn4116(m, bP, 16928966)
		a = m.M
		j = bO
		goto c
	}
	i = Fn2372(m, b+17)
	a = m.M
	if i == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20154224
	at = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = at + 1
ao:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i+b+16))) = uint8(bQ)
	r = i
ap:
	if y == 0 {
		N = r
		goto m
	}
	if b == 0 {
		N = r
		goto m
	}
	base.MemoryCopy(m, r+16, y, b)
	j = r
	goto c
m:
	j = N
	goto c
an:
	au = Fn4137(m)
	a = m.M
	if au != 0 {
		r = au
		goto ap
	}
	N = 0
	goto m
aa:
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = Fn4735(m, bZ)
	a = m.M
	aw = Fn4272(m)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if b0 == 0 {
		ay = 1
		b1 = Fn5125(m, ax, ay)
		a = m.M
		Fn4273(m, aw)
		a = m.M
		O = ay
		goto v
	}
	b2 = Fn5123(m, ax, 1000000, 0)
	a = m.M
	Fn4273(m, aw)
	a = m.M
	az = 1
	if b2 == az {
		O = az
		goto v
	}
	aA = Fn2154(m, l0)
	a = m.M
	if aA == 0 {
		aB = 16998440
		goto aq
	}
	b3 = Fn3115(m, aA)
	a = m.M
	aB = b3
aq:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB
	Fn4738(m, 16782082, 16846685, l+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	c = 20198636
	goto a
x:
	R = l0 + 80
ar:
	bh = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	aa = *(*int64)(unsafe.Add(a, uint32(R)))
	if bh <= aa {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aF = Fn7389(m, l0, cd+base.I32_wrap_i64(aa), base.I32_wrap_i64(bh-aa))
	a = m.M
	switch aF + 2 {
	case 0:
		goto as
	case 1:
		c = 0
		goto a
	default:
	}
	cF = *(*int64)(unsafe.Add(a, uint32(R)))
	bi = cF + base.I64_extend_i32_u(aF)
	*(*int64)(unsafe.Add(a, uint32(aD))) = bi
	*(*int64)(unsafe.Add(a, uint32(R))) = bi
	aI = 0
	ch = Fn6923(m)
	a = m.M
	if aI <= ch {
		goto ar
	}
	c = aI
	goto a
ac:
	bf = bd
	goto ad
ae:
	aE = l0 + 64
	cE = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = cE - Z
	goto x
as:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16904159
	S = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	ce = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	cf = *(*int32)(unsafe.Add(a, _consts[109]))
	s = Fn867(m, cf, 16876901, n)
	a = m.M
	if s == S {
		c = S
		goto a
	}
	T = 0
	cg = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn4111(m, cg, s)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		c = T
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		c = T
		goto a
	}
	Fn2144(m, s)
	a = m.M
	c = T
	goto a
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	u = Fn874(m, cl, 20298564, f+16)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto z
	}
	Fn2144(m, g)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto A
	}
	Fn2144(m, t)
	a = m.M
A:
	if u == 0 {
		h = v
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn7260(m, u, cm)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto B
	}
	Fn2144(m, u)
	a = m.M
B:
	ab = -1
	if ab < G {
		goto at
	}
	cn = Fn4117(m)
	a = m.M
	if cn != 0 {
		h = ab
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	co = *(*int32)(unsafe.Add(a, _consts[110]))
	cp = Fn4103(m, co, 16945270, f)
	a = m.M
	h = ab
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = G
	h = G
	goto b
ai:
	V = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if V == 0 {
		aX = d
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if cr == 0 {
		goto au
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aY = cs
av:
	W = Fn7386(m, l0, aY, k)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aZ
	X = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ct = base.B2i32(A == 1)
	if A == 1 {
		goto aw
	}
	a0 = A
ax:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(a0)
	if A == 1 {
		goto ay
	}
	Fn4611(m, X)
	a = m.M
ay:
	if W != -1 {
		goto az
	}
	if d == 0 {
		goto D
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if B == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto n
	}
	Fn2144(m, B)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	if cu != 0 {
		goto aA
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111]))) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112]))) = d
aB:
	return 0
aj:
	aW = aV
	goto ak
C:
	aY = aX
	goto av
au:
	aX = V + 16
	goto C
aw:
	a0 = aZ
	goto ax
az:
	if W == -2 {
		goto aC
	}
	a3 = W
aD:
	cw = Fn744(m, d, a3)
	a = m.M
	D = cw
	goto d
D:
	goto aB
aA:
	Fn2365(m, d)
	a = m.M
	goto D
aC:
	a3 = 0
	goto aD
N:
	a5 = a4
	goto O
M:
	Fn4116(m, a6, 16801249)
	a = m.M
	return 0
}
func Fn7558(m *base.Module, l0 int32) int32 {
	a := m.M
	var a1, b, h, z, c, a2, a3, o, p, a4, a5, W, X, A, l, Y int32
	var Z, aa, ab, ac, B, ad, a6, ae, a7, d, C, af, q, ag, ah, a8 int32
	var D, ai, aj, a9, E, ak, F, al, am, an, ba, G, ao, bb, bc, bd int32
	var be, r, s, bf, bg, ap, aq, H, i, ar, as, t, at, au, u, bh int32
	var bi, I, av, aw, ax, ay, az, aA, J, aB, bj, aC, bk, aD, g, aE int32
	var aF, v, bl, aG, aH, aI, aJ, aK, bm, aL, bn, j, aM, n, K, e int32
	var L, aN, aO, aP, N, O, aQ, P, Q, aR, w, R, aS, k, S, x int32
	var T, aT, aU, y, bo, U, aV, aW, V, aX, aY, aZ, f, a0 int32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a1 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	d = 20309452
c:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = d
	if b < 1 {
		f = d
		goto b
	}
	C = z + 16
	if b == 1 {
		al = 0
		goto q
	}
	af = 0
	q = af
	ag = af
r:
	ah = h + q
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	D = *(*int32)(unsafe.Add(a, uint32(C+a8<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
s:
	aj = d + q
	*(*int32)(unsafe.Add(a, uint32(aj+16))) = D
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	E = *(*int32)(unsafe.Add(a, uint32(C+a9<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
t:
	*(*int32)(unsafe.Add(a, uint32(aj+20))) = E
	F = ag + 2
	if b&2147483646 != F {
		q = q + 8
		ag = F
		goto r
	}
	if b&1 == 0 {
		f = d
		goto b
	}
	al = F
q:
	am = 2
	an = al << (uint(am) % 32)
	ba = *(*int32)(unsafe.Add(a, uint32(h+an)))
	G = *(*int32)(unsafe.Add(a, uint32(C+ba<<(uint(am)%32))))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d+16+an))) = G
	f = d
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a0 <= 1073741823 {
		goto v
	}
	return f
e:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	goto e
o:
	bb = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc == 1 {
		goto w
	}
	if b != 0 {
		goto x
	}
	g = 20309452
f:
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		j = g
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		j = g
		goto d
	}
	Fn2144(m, c)
	a = m.M
	j = g
d:
	aM = 0
	if b+-1 < aM {
		goto a
	}
	n = b << 2
	K = aM
	e = 0
y:
	L = h + n
	aN = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	if bb+-1+e != aN {
		goto z
	}
	aO = 1
	aP = e + -1
	if b+aP < aO {
		goto a
	}
	n = n + -4
	K = K + aO
	e = aP
	goto y
p:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto c
	}
	if 20 < uint32(b) {
		goto A
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	o = a3 + b<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	if p == a2 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96]))) = a5 + -1
	Fn2197(m, p)
	a = m.M
	A = p
B:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	l = A
C:
	Y = b << 2
	if Y == 0 {
		goto D
	}
	base.MemoryFill(m, l+16, int32(0), Y)
D:
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = l + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ad = l + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | a6&3
	ae = Z + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	d = l
	goto c
h:
	d = 0
	goto c
E:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		l = X
		goto C
	}
	goto h
g:
	W = Fn4222(m, 20216096, b)
	a = m.M
	if W != 0 {
		A = W
		goto B
	}
	goto h
A:
	if 536870907 < uint32(b) {
		goto E
	}
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	v = c + -8
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if bl != 0 {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = v
	aK = c + -4
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | bm&3
	aL = aG + 3824
	bn = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bn + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = v
F:
	j = c
	goto d
x:
	if -1 < b {
		goto G
	}
	Fn4147(m, 16960884, 40)
	a = m.M
i:
	aD = 0
H:
	g = aD
	goto f
j:
	ar = 0
	as = b
	t = ar
	at = ar
I:
	au = 1
	u = *(*int32)(unsafe.Add(a, uint32(c+16+t)))
	if at&au != 0 {
		I = au
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+85))))
	I = int32(uint32(bi&64) >> 6)
J:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
K:
	*(*int32)(unsafe.Add(a, uint32(i+t+16))) = u
	aw = as + -1
	if aw != 0 {
		as = aw
		t = t + 4
		at = I
		goto I
	}
	if I == 0 {
		aD = i
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+3836)))
	az = ay + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	J = i + -8
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	aB = i + -4
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA | bj&3
	aC = ax + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	g = i
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	i = H
	goto j
G:
	if 20 < uint32(b) {
		goto L
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	r = be + b<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	if s == bd {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96]))) = bg + -1
	Fn2197(m, s)
	a = m.M
	H = s
	goto k
M:
	aq = Fn4137(m)
	a = m.M
	if aq != 0 {
		i = aq
		goto j
	}
	goto i
l:
	ap = Fn4222(m, 20216096, b)
	a = m.M
	if ap != 0 {
		H = ap
		goto k
	}
	goto i
L:
	if 536870907 < uint32(b) {
		goto M
	}
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(L+-4))) = aN + 1
	N = b + e
	if b <= N {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+n+-4)))
	aQ = 0
	if (aQ-e)&3 == aQ {
		R = N
		aS = O
		goto N
	}
	P = 0
	Q = L
O:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = O + P + aR
	w = P + aR
	if K&3 != w {
		P = w
		Q = Q + 4
		goto O
	}
	R = b + e + w
	aS = O + w
N:
	if uint32(e^-1) < 3 {
		goto m
	}
	k = h + R<<2
	S = 0
P:
	x = aS + S
	T = 4
	*(*int32)(unsafe.Add(a, uint32(k+12))) = x + T
	*(*int32)(unsafe.Add(a, uint32(k+8))) = x + 3
	*(*int32)(unsafe.Add(a, uint32(k+T))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	aT = S + T
	if b-R != aT {
		k = k + 16
		S = aT
		goto P
	}
m:
	if b <= N+-1 {
		f = j
		goto b
	}
	aU = 1 - e
	y = n
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(h+-4+y)))
	U = *(*int32)(unsafe.Add(a, uint32(z+16+bo<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aV {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aV + 1
R:
	aW = j + y + 12
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	if aY != 0 {
		goto n
	}
	Fn2144(m, V)
	a = m.M
n:
	aZ = aU + -1
	if aZ != 0 {
		aU = aZ
		y = y + 4
		goto Q
	}
	f = j
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
	return f
}
func Fn7910(m *base.Module, l0 int32) int32 {
	b := m.M
	var q, r, s, t, u, a, v, w, x, y, c, z, A, k, B, I int32
	var C, D, J, K, d, L, N, E, f, l, g, F, n, o, p, h int32
	var G, i, j, e, O, P, Q, H, R, S, T, U, V, W, X int32
	_, _, _ = N, R, V
	if 131071 < l0 {
		goto e
	}
	switch l0 + -65536 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if l0 != 14 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[113]))
	if q != 0 {
		s = q
		goto h
	}
	r = 20540192
	*(*int32)(unsafe.Add(b, _consts[113])) = r
	s = r
h:
	t = Fn12544(m, l0, s)
	b = m.M
	if t != 0 {
		goto i
	}
	u = 17063712
j:
	e = u
c:
	O = Fn12685(m, e)
	b = m.M
	P = Fn3039(m, 0)
	b = m.M
	Q = Fn3105(m, e, O, P, 1)
	b = m.M
	return Q
b:
	W = 0
	X = *(*int32)(unsafe.Add(b, _consts[5]))
	Fn4116(m, X, 16794568)
	b = m.M
	return W
k:
	H = 0
	R = Fn12550(m, H, f)
	b = m.M
	S = Fn12685(m, c)
	b = m.M
	T = Fn3039(m, H)
	b = m.M
	U = Fn3105(m, c, S, T, 1)
	b = m.M
	V = Fn12550(m, 0, d)
	b = m.M
	Fn2365(m, d)
	b = m.M
	return U
a:
	v = *(*int32)(unsafe.Add(b, _consts[113]))
	if v != 0 {
		x = v
		goto l
	}
	w = 20540192
	*(*int32)(unsafe.Add(b, _consts[113])) = w
	x = w
l:
	y = Fn12544(m, l0, x)
	b = m.M
	if y != 0 {
		goto m
	}
	c = 17063712
n:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if z == 0 {
		e = c
		goto c
	}
	A = z
	k = c + 1
o:
	if base.I32_extend8_s(A) <= -1 {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B == 0 {
		e = c
		goto c
	}
	A = B
	k = k + 1
	goto o
q:
	a = 19062744
	goto a
r:
	a = 19062732
	goto a
s:
	a = 19062720
	goto a
t:
	a = 19062708
	goto a
u:
	a = 19062696
	goto a
v:
	a = 19062684
	goto a
w:
	a = 19062672
	goto a
x:
	a = 19062660
	goto a
y:
	a = 19062636
	goto a
z:
	a = 19062624
	goto a
A:
	a = 19062612
	goto a
B:
	a = 19062600
	goto a
C:
	a = 19062588
	goto a
D:
	a = 19062576
	goto a
g:
	a = 19062564
	goto a
f:
	a = 19062552
	goto a
E:
	a = 19062540
	goto a
F:
	a = 19062528
	goto a
G:
	a = 19062516
	goto a
H:
	a = 19062504
	goto a
I:
	a = 19062492
	goto a
J:
	a = 19062480
	goto a
K:
	a = 19062468
	goto a
L:
	a = 19062456
	goto a
M:
	a = 19062444
	goto a
N:
	a = 19062432
	goto a
O:
	a = 19062420
	goto a
P:
	a = 19062408
	goto a
Q:
	a = 19062396
	goto a
R:
	a = 19062384
	goto a
S:
	a = 19062372
	goto a
T:
	a = 19062360
	goto a
U:
	a = 19062348
	goto a
V:
	a = 19062336
	goto a
W:
	a = 19062324
	goto a
X:
	a = 19062312
	goto a
Y:
	a = 19062300
	goto a
Z:
	a = 19062288
	goto a
aa:
	a = 19062276
	goto a
ab:
	a = 19062264
	goto a
ac:
	a = 19062252
	goto a
ad:
	a = 19062240
	goto a
ae:
	a = 19062228
	goto a
af:
	a = 19062216
	goto a
ag:
	a = 19062204
	goto a
ah:
	a = 19062192
	goto a
ai:
	a = 19062180
	goto a
aj:
	a = 19062168
	goto a
ak:
	a = 19062156
	goto a
al:
	a = 19062144
	goto a
am:
	a = 19062132
	goto a
an:
	a = 19062120
	goto a
ao:
	a = 19062108
	goto a
e:
	switch l0 + -131072 {
	case 0:
		goto ai
	case 1:
		goto ah
	case 2:
		goto ag
	case 3:
		goto af
	case 4:
		goto ae
	case 5:
		goto ad
	case 6:
		goto ac
	case 7:
		a = 19062096
		goto a
	case 8:
		goto ao
	case 9:
		goto an
	case 10:
		goto am
	case 11:
		goto al
	case 12:
		goto ak
	case 13:
		goto aj
	case 14:
		goto P
	case 15:
		goto O
	case 16:
		goto N
	case 17:
		goto M
	case 18:
		goto L
	case 19:
		goto K
	case 20:
		goto J
	case 21:
		goto I
	case 22:
		goto H
	case 23:
		goto G
	case 24:
		goto F
	case 25:
		goto E
	case 26:
		goto ab
	case 27:
		goto aa
	case 28:
		goto Z
	case 29:
		goto Y
	case 30:
		goto X
	case 31:
		goto W
	case 32:
		goto V
	case 33:
		goto U
	case 34:
		goto T
	case 35:
		goto S
	case 36:
		goto R
	case 37:
		goto Q
	case 38:
		goto z
	case 39:
		goto y
	case 40:
		goto C
	case 41:
		goto B
	case 42:
		goto A
	case 43:
		goto x
	case 44:
		goto w
	case 45:
		goto b
	case 46:
		goto v
	case 47:
		goto s
	case 48:
		goto u
	case 49:
		goto t
	default:
	}
	switch l0 + -327680 {
	case 0:
		goto r
	case 1:
		goto q
	default:
	}
	if l0 == 262159 {
		goto D
	}
	goto b
i:
	u = t
	goto j
m:
	c = y
	goto n
p:
	I = *(*int32)(unsafe.Add(b, uint32(a+8)))
	C = 0
	D = Fn12550(m, C, C)
	b = m.M
	if D == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(b, _consts[27]))
		Fn4116(m, K, 16928557)
		b = m.M
		return J
	}
	d = Fn2368(m, D)
	b = m.M
	if d == 0 {
		L = *(*int32)(unsafe.Add(b, _consts[2]))
		N = Fn1132(m, L)
		b = m.M
		return 0
	}
	E = 0
	f = Fn12550(m, I, E)
	b = m.M
	if f == E {
		goto ap
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if g == 0 {
		i = l
		j = g
		goto d
	}
	if g != l&255 {
		i = l
		j = g
		goto d
	}
	F = 1
	n = f + F
	o = d + F
aq:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if h == 0 {
		i = p
		j = h
		goto d
	}
	G = 1
	if h == p&255 {
		n = n + G
		o = o + G
		goto aq
	}
	i = p
	j = h
d:
	if j-i&255 != 0 {
		goto k
	}
ap:
	Fn2365(m, d)
	b = m.M
	e = c
	goto c
}
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, H, I, j, k, J, K, l, ba, bb, bc, L, N, bd, be int32
	var bf, O, P, bg, bh, bi, Q, R, bj, bk, bl, S, n, o, T, U int32
	var p, bm, bn, bo, V, W, bp, bq, br, X, Y, bs, bt, bu, Z, aa int32
	var bv, bw, bx, ab, ac, ad, u, e, ae, by, f, af, ag, v, ah, w int32
	var x, ai, aj, ak, q, al, am, y, an, g, z, ao, bz, ap, h, aq int32
	var bA, c, ar, as, A, at, au, B, C, D, bB, i, av, bC, d int32
	var aw, ax, ay, az, aA, aB, aC, aD, r, aE, aF, bD, s, bE, aG, aH int64
	var E, aI, aJ, aK, bF, aL, aM, F, aN, aO, aP, aQ, aR, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, aS, aT, aU, aV, aW, aX, aY, aZ, t, bP int64
	var a0, a1, G, a2, a3, a4, a5, a6, a7, a8, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	a9 = m.G0
	b = a9 - 1120
	m.G0 = b
	H = 128
	base.MemoryFill(m, b+992, int32(0), H)
	if uint32(H) < uint32(l2) {
		I = 0
		Fn8212(m, b+992, 64, l1, l2, I, I)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+992, l1, l2)
		}
	}
	base.MemoryFill(m, b+864, int32(54), int32(128))
	j = -128
	for {
		k = b + 864 + j
		J = 128
		K = k + J
		l = b + 992 + j
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(l+J))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		bc = ba ^ bb
		*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bc)
		L = 129
		N = k + L
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(l+L))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		bf = bd ^ be
		*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bf)
		O = 130
		P = k + O
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+O))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		bi = bg ^ bh
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bi)
		Q = 131
		R = k + Q
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(l+Q))))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		bl = bj ^ bk
		*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bl)
		S = j + 4
		if S != 0 {
			j = S
			continue
		}
		break
		break
	}
	base.MemoryFill(m, b+736, int32(92), int32(128))
	n = -128
	for {
		o = b + 736 + n
		T = 128
		U = o + T
		p = b + 992 + n
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(p+T))))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
		bo = bm ^ bn
		*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bo)
		V = 129
		W = o + V
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(p+V))))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
		br = bp ^ bq
		*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(br)
		X = 130
		Y = o + X
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(p+X))))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
		bu = bs ^ bt
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bu)
		Z = 131
		aa = o + Z
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(p+Z))))
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		bx = bv ^ bw
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bx)
		ab = n + 4
		if ab != 0 {
			n = ab
			continue
		}
		break
		break
	}
	ac = b + 608
	base.MemoryFill(m, ac, int32(0), int32(128))
	aw = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b+728))) = aw
	ax = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b+720))) = ax
	ay = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b+712))) = ay
	az = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b+704))) = az
	aA = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b+696))) = aA
	aB = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b+688))) = aB
	aC = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b+680))) = aC
	aD = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b+672))) = aD
	*(*int64)(unsafe.Add(a, uint32(b+664))) = aw
	*(*int64)(unsafe.Add(a, uint32(b+656))) = ax
	*(*int64)(unsafe.Add(a, uint32(b+648))) = ay
	*(*int64)(unsafe.Add(a, uint32(b+640))) = az
	*(*int64)(unsafe.Add(a, uint32(b+632))) = aA
	*(*int64)(unsafe.Add(a, uint32(b+624))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+616))) = aC
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(int32(16842816)) ^ aD
	if l4 != 0 {
		af = b + 480
		base.MemoryFill(m, af, int32(0), int32(128))
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
		ag = b + 96
		bE = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		aG = *(*int64)(unsafe.Add(a, uint32(ag)))
		v = b + 864
		aH = 0
		for {
			ah = 0
			E = aH + 128
			aI = aG + E&4294967168
			Fn8203(m, af, b+608, ah, ah, aI, int64(uint64(aG&(aI^-1))>>63)+bE, v)
			a = m.M
			if base.I64_extend_i32_u(int32(1))<<7 != E {
				v = v + 128
				aH = E
				continue
			}
			break
			break
		}
		w = 0
		base.MemoryFill(m, b+320, w, int32(128))
		aJ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
		aK = 128
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
		x = int32(uint32(l4) >> 7)
		ai = x + -1
		aj = l4 & 127
		ak = base.B2i32(x != w) & base.B2i32(aj == w)
		if ak != 0 {
			q = ai
		} else {
			q = x
		}
		al = q << 7
		am = b + 80
		if q == 0 {
		} else {
			bF = *(*int64)(unsafe.Add(a, uint32(am)+8))
			aL = *(*int64)(unsafe.Add(a, uint32(am)))
			y = l3
			aM = 0
			for {
				an = 0
				F = aM + 128
				aN = aL + F&4294967168
				Fn8203(m, b+320, b+608, an, an, aN, int64(uint64(aL&(aN^-1))>>63)+bF, y)
				a = m.M
				if base.I64_extend_i32_u(q)<<7 != F {
					y = y + 128
					aM = F
					continue
				}
				break
				break
			}
		}
		base.MemoryFill(m, b+176, int32(0), int32(128))
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
		aP = base.I64_extend_i32_u(al) + 128
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
		if ak != 0 {
			g = l4 - ai<<7
		} else {
			g = aj
		}
		z = 0
		ao = b + 64
		bz = m.G0
		ap = 128
		h = bz - ap
		m.G0 = h
		base.MemoryFill(m, h, z, ap)
		if g == z {
		} else {
			base.MemoryCopy(m, h, l3+al+g-g, g)
		}
		aQ = *(*int64)(unsafe.Add(a, uint32(ao)))
		aR = aQ + base.I64_extend_i32_u(g)
		bG = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		Fn8203(m, b+176, b+608, 1, z, aR, int64(uint64(aQ&(aR^-1))>>63)+bG, h)
		a = m.M
		Fn8214(m, h, 128)
		a = m.M
		m.G0 = h + 128
	} else {
		ad = b + 480
		u = 0
		e = 128
		base.MemoryFill(m, ad, u, e)
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
		ae = b + 48
		by = m.G0
		f = by - e
		m.G0 = f
		base.MemoryFill(m, f, u, e)
		base.MemoryCopy(m, f, b+992-e, e)
		aE = *(*int64)(unsafe.Add(a, uint32(ae)))
		aF = aE + base.I64_extend_i32_u(e)
		bD = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		Fn8203(m, ad, b+608, 1, u, aF, int64(uint64(aE&(aF^-1))>>63)+bD, f)
		a = m.M
		Fn8214(m, f, 128)
		a = m.M
		m.G0 = f + 128
	}
	aq = 64
	bA = m.G0
	c = bA - aq
	m.G0 = c
	bH = *(*int64)(unsafe.Add(a, uint32(b+608)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b+616)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b+624)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b+632)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b+640)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bO
	base.MemoryCopy(m, b+864, c, aq)
	Fn8214(m, c, 64)
	a = m.M
	m.G0 = c + 64
	aS = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b+728))) = aS
	aT = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b+720))) = aT
	aU = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b+712))) = aU
	aV = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b+704))) = aV
	aW = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b+696))) = aW
	aX = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b+688))) = aX
	aY = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b+680))) = aY
	aZ = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b+672))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b+664))) = aS
	*(*int64)(unsafe.Add(a, uint32(b+656))) = aT
	*(*int64)(unsafe.Add(a, uint32(b+648))) = aU
	*(*int64)(unsafe.Add(a, uint32(b+640))) = aV
	*(*int64)(unsafe.Add(a, uint32(b+632))) = aW
	*(*int64)(unsafe.Add(a, uint32(b+624))) = aX
	*(*int64)(unsafe.Add(a, uint32(b+616))) = aY
	*(*int64)(unsafe.Add(a, uint32(b+608))) = base.I64_extend_i32_u(int32(16842816)) ^ aZ
	ar = b + 480
	base.MemoryFill(m, ar, int32(0), int32(128))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	as = b + 32
	bP = *(*int64)(unsafe.Add(a, uint32(as)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(as)))
	A = b + 736
	a1 = 0
	for {
		at = 0
		G = a1 + 128
		a2 = a0 + G&4294967168
		Fn8203(m, ar, b+608, at, at, a2, int64(uint64(a0&(a2^-1))>>63)+bP, A)
		a = m.M
		if base.I64_extend_i32_u(int32(1))<<7 != G {
			A = A + 128
			a1 = G
			continue
		}
		break
		break
	}
	base.MemoryFill(m, b+320, int32(0), int32(128))
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = 128
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	au = b + 176
	B = 0
	C = 128
	base.MemoryFill(m, au, B, C)
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = 128
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	D = 64
	bB = m.G0
	i = bB - C
	m.G0 = i
	base.MemoryFill(m, i, B, C)
	base.MemoryCopy(m, i, b+928-D, D)
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	a8 = a7 + base.I64_extend_i32_u(D)
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Fn8203(m, au, b+608, 1, B, a8, int64(uint64(a7&(a8^-1))>>63)+bQ, i)
	a = m.M
	Fn8214(m, i, 128)
	a = m.M
	m.G0 = i + 128
	av = 64
	bC = m.G0
	d = bC - av
	m.G0 = d
	bR = *(*int64)(unsafe.Add(a, uint32(b+608)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b+616)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b+624)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b+632)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b+640)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bY
	base.MemoryCopy(m, l0, d, av)
	Fn8214(m, d, 64)
	a = m.M
	m.G0 = d + 64
	m.G0 = b + 1120
	return
}
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var i, Q, b, t, u, e, R, j, v, S, T, U, n, d, w, f int32
	var x, V, W, y, X, z, o, Y, A, Z, aa, ab, ac, B, ad, C int32
	var ae, p, q, D, af, ag, g, ah, E, F, ai, aj, ak, G, al, am int32
	var an, H, ao, I, k, ap, aq, r, s, J, ar, K, as, at, au, av int32
	var aw, L, h, ax, N, ay, az, aA, O, P, aB, aC, c, l int32
	_, _, _ = Z, ai, ay
	i = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	u = l3 + t*5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	e = l4 - t<<1
	R = Fn8435(m, l2, u, e, b+8, b+4, b+12, b+16)
	a = m.M
	if R == i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, j, v, 19573132)
	a = m.M
	if T != 0 {
		goto h
	}
	if l1 != 0 {
		p = v
		q = j
		goto d
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	l = 0
c:
	m.G0 = b + 32
	return l
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aC
	goto a
e:
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, k, I, 19573149)
	a = m.M
	if l1 != 0 {
		c = k
		goto a
	}
	if aq == 0 {
		c = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = l2 + 64
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	K = l2 + 24
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, r, s-ar, 19573160)
	a = m.M
	if at == 0 {
		goto i
	}
	if l10 == 0 {
		goto f
	}
	L = 1
j:
	*(*int32)(unsafe.Add(a, uint32(l10))) = L
f:
	h = s
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	N = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+28, e, b+20, b+28)
	a = m.M
	az = int32(*(*int8)(unsafe.Add(a, uint32(b)+27)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aA == N {
		goto l
	}
	O = az
m:
	P = O + -9
	if 23 < uint32(P) {
		goto g
	}
	if int32(1)<<(uint(P)%32)&8388627 == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	h = h + aB
	goto k
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = ao
	k = H
	goto e
o:
	if l1 != 0 {
		goto b
	}
	l = 1
	goto c
d:
	D = l2 + 24
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, q, p, 19573140)
	a = m.M
	if ag == 0 {
		I = p
		k = q
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	E = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = b + 28
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, F, e, b+20, F)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == E {
		c = g
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b)+27)))
	if 25 < uint32(ak&-33+-65) {
		c = g
		goto a
	}
	if l8 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = g
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l9 == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	am = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, l2, g, G-al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9))) = am
q:
	an = Fn8435(m, l2, G, e, b+8, b+4, b+12, b+16)
	a = m.M
	if an == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 0 {
		goto n
	}
	l = 1
	goto c
h:
	if l6 == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l6))) = U
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l7 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = n
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	f = n - w
	if d == f {
		c = d
		goto a
	}
	x = w << 1
	if f-d < x {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, d, d+x, 19573167)
	a = m.M
	if W == 0 {
		c = d
		goto a
	}
	y = l2 + 64
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	z = d + X<<1
	if z == f {
		c = d
		goto a
	}
	o = z
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l2+56)))
	A = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, b+28, f, b+20, b+28)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == A {
		c = d
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+27)))
	if 9 < uint32(ab+-48) {
		c = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	B = o + ac
	if B != f {
		o = B
		goto t
	}
	ad = Fn8435(m, l2, n, e, b+8, b+4, b+12, b+16)
	a = m.M
	if ad == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = ae
	q = C
	goto d
i:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, r, s-au, 19573164)
	a = m.M
	if aw == 0 {
		c = r
		goto a
	}
	if l10 == 0 {
		goto f
	}
	L = 0
	goto j
g:
	if h != e {
		c = h
		goto a
	}
	l = 1
	goto c
l:
	O = -1
	goto m
}
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, F, aw, r, I, ax, ay, G, az, aA, aB, q, aC, aD, J int32
	var K, aE, aF, aG, h, aH, aI, L, s, aJ, aK, aL, aM, j, N, O int32
	var aN, aO, aP, aQ, t, P, aR, Q, c, aS, k, u, R, v, g, aT int32
	var aU, S, w, aV, aW, aX, aY, l, T, U, aZ, a0, a1, a2, H, x int32
	var V, a3, d, a4, n, y, W, z, X, Y, a5, a6, a7, Z, a8, a9 int32
	var i, aa, ab, ba, bb, bc, bd, ac, be, f, bf, bg, ad, A, bh, bi int32
	var bj, bk, o, ae, af, bl, bm, bn, bo, B, ag, bp, ah, e, bq, p int32
	var C, ai, D, br, bs, aj, ak, E, al, am, an, ao, ap, aq, ar, as int32
	var at, au int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	_, _ = ay, a5
	av = m.G0
	b = av - 128
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = m.G0
	r = aw - 16
	m.G0 = r
	I = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if I == 20198044 {
		goto d
	}
	ax = Fn2627(m, I, 20198044)
	a = m.M
	if ax != 0 {
		goto d
	}
	ay = Fn4136(m)
	a = m.M
	h = 0
c:
	m.G0 = r + 16
	if h != 0 {
		goto q
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	L = aI + 88
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aH
	if s == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[114]))
	if aK == 2 {
		goto s
	}
	aL = 0
	aM = m.G0
	j = aM - 16
	m.G0 = j
	N = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aL
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 127
	aN = *(*int32)(unsafe.Add(a, _consts[114]))
	if aN != 2 {
		goto t
	}
	Fn4273(m, O)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = N
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if aP == aO {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = j + 16
s:
	aQ = *(*int32)(unsafe.Add(a, _consts[117]))
	if aJ == aQ {
		goto u
	}
	t = b + 88
	P = 0
	aR = m.G0
	Q = 48
	c = aR - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aS)
	Fn11411(m, c+36, c+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bw
	m.G0 = c + Q
v:
	v = b + 88
	bx = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
w:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 0
	bN = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bN
	a6 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	if a6 == 2 {
		ac = 20515156
		goto y
	}
	a7 = 20515152
	Z = b + 40
	a8 = 0
	a9 = m.G0
	i = a9 - 32
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = a8
	ab = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aa
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ba
	bO = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bO
	bb = *(*int32)(unsafe.Add(a, _consts[119]))
	if bb != 2 {
		goto z
	}
	Fn4273(m, ab)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = aa
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bd == bc {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	ac = 20515156
y:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = Fn2167(m, g, be)
	a = m.M
	if f != 0 {
		goto A
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = bg + 88
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf
	if A == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bi = *(*int32)(unsafe.Add(a, _consts[114]))
	if bi == 2 {
		goto C
	}
	bj = 0
	bk = m.G0
	o = bk - 16
	m.G0 = o
	ae = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bj
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 127
	bl = *(*int32)(unsafe.Add(a, _consts[114]))
	if bl != 2 {
		goto D
	}
	Fn4273(m, af)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ae
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bn == bm {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = o + 16
C:
	bo = *(*int32)(unsafe.Add(a, _consts[117]))
	if bh == bo {
		goto x
	}
	B = b + 88
	ag = 0
	bp = m.G0
	ah = 48
	e = bp - ah
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ag)
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bq)
	Fn11411(m, e+36, e+47)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = bS
	m.G0 = e + ah
E:
	D = b + 88
	bT = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap == 0 {
		au = g
		goto j
	}
	goto a
k:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
	if g == 0 {
		goto f
	}
	goto g
u:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = Fn2068(m, l1, F, h, 0)
	a = m.M
	if g != 0 {
		goto k
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	S = aU + 88
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	if w == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[114]))
	if aW == 2 {
		goto H
	}
	aX = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aX
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	aZ = *(*int32)(unsafe.Add(a, _consts[114]))
	if aZ != 2 {
		goto I
	}
	Fn4273(m, U)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = T
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if a1 == a0 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = l + 16
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[117]))
	if aV != a2 {
		goto J
	}
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if G == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&32 == 0 {
		goto b
	}
	aB = Fn1799(m, G, 20280032, r+12)
	a = m.M
	if aB < 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&16 != 0 {
		h = q
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
b:
	aE = Fn4117(m)
	a = m.M
	if aE != 0 {
		h = 0
		goto c
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aG, 16922882)
	a = m.M
	h = aF
	goto c
r:
	k = b + 88
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, j+4)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	goto v
n:
	z = b + 48
	bF = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	goto k
G:
	n = b + 48
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto L
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11406(m, l+4)
	a = m.M
	goto m
J:
	H = 48
	x = b + H
	V = 0
	a3 = m.G0
	d = a3 - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(V)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a4)
	Fn11411(m, d+36, d+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bE
	m.G0 = d + H
	goto n
L:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(W)
	goto n
l:
	if g != 0 {
		goto g
	}
	goto f
z:
	Fn11419(m, a7, i+8)
	a = m.M
	goto h
j:
	Fn2144(m, au)
	a = m.M
	goto a
M:
	Fn8543(m, l0, l2, f, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto a
	}
	au = f
	goto j
A:
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&16 != 0 {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741824 <= aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = aj + 1
N:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
O:
	E = Fn12723(m, 8)
	a = m.M
	if E == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(an)
	goto F
B:
	p = b + 88
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11406(m, o+4)
	a = m.M
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ai)
	goto E
}
func Fn8750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, ad, b, g, h, ae, af, s, e, t, u, v, w, x, o, y int32
	var ag, z, ah, f, ai, aj, ak, al, i, am, an, ao, ap, p, aq, ar int32
	var as, c, A, d, B, at, q, C, D, au, av, E, aw, F, ax, G int32
	var j, k, H, I, J, K, L, N, O, P, r, Q, R, S, T, l int32
	var n, U, V, W, X, Y, Z, aa, ab int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	_ = an
	ac = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if h == ac {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = af + -1
	Fn2197(m, h)
	a = m.M
	e = h
n:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	o = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	y = e + -4
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | ag&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = t
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t
	z = u + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	f = e
o:
	if f == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if ai == 3 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	switch aj {
	default:
	case 2:
		goto q
	case 3:
		goto g
	}
	ak = 0
	al = 2
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(al)
	i = Fn12722(m, 112)
	a = m.M
	if i == ak {
		goto r
	}
	am = 32
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	an = 0
	ao = 3
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(ao)
	*(*int32)(unsafe.Add(a, _consts[121])) = i
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
c:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = Fn1785(m, aq, b+16|4, b+76, b+32, p)
	a = m.M
	if ar == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	Fn8830(m, b+32, b+28, l2)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if at != 1 {
		goto v
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
b:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto j
	}
	Fn2144(m, r)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	m.G0 = b + 80
	return
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = Fn4220(m, 20190240)
	a = m.M
	if s != 0 {
		e = s
		goto n
	}
	Fn1777(m, 20193444)
	a = m.M
	f = 0
	goto o
q:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
w:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = E
	n = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = F
	if n == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	if l == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au != 1 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aw
	F = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = av
	ax = *(*int32)(unsafe.Add(a, _consts[121]))
	G = ax + 8
	Fn8832(m, b+32, b+12, b+28, G, b+76, G, l2)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aD != 1 {
		goto w
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = F
	k = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = E
	if j == 0 {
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
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if D != 0 {
		goto l
	}
	Fn2144(m, q)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto d
}
func Fn8944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, be, d, g, X, Y, Z, bf, ax, bg, bh, A, aa, h, bi int32
	var ay, J, K, r, i, bj, bk, az, aA, bl, bm, bn, aB, aC, bo, aD int32
	var bp, bq, s, aE, aF, br, bs, bt, B, C, bu, bv, bw, aG, ab, ac int32
	var bx, aH, by, bz, D, ad, j, bA, aI, L, N, t, k, bB, bC, aJ int32
	var aK, bD, bE, bF, aL, aM, bG, aN, bH, bI, u, aO, aP, bJ, bK, bL int32
	var E, F, c, bM, O, G, ae, bN, bO, bP, bQ, bR, aQ, bS, bT, bU int32
	var bV, aR, l, aS, aT, bW, H, I, aU, af, n, v, w, bX, e, x int32
	var bY, bZ, y, ag, P, aV, b0, o, ah, aW, aX, b1, aY, aZ, ai, aj int32
	var b2, b3, b4, b5, b6, b7, b8, Q, R, ak, al, am, S, T, U, V int32
	var b9, p, an, a0, a1, ca, a2, a3, ao, ap, cb, cc, cd, ce, cf, aq int32
	var cg, ar, a4, ch, as, f, z, ci, W, a5, cj, q, at, a6, a7, ck int32
	var a8, a9, au, av, cl, cm, cn, co, cp, ba, aw, bb, bc, cq int32
	var cr int64
	bd = m.G0
	b = bd - 48
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if be == -1 {
		goto z
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(g) < uint32(X) {
		goto A
	}
	if g != X {
		goto l
	}
k:
	aG = 1
	ab = 24
	ac = 20
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if bx != aG {
		E = ab
		F = ac
		goto b
	}
	aH = b + 16
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if by != 1 {
		goto B
	}
	aI = l1 + 4
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(t) < uint32(k) {
		goto c
	}
	if uint32(L) < uint32(t) {
		goto c
	}
	if k == L {
		goto m
	}
	if k == 0 {
		goto D
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(N+k))))
	if bB <= -65 {
		goto c
	}
D:
	if t == L {
		goto m
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(N+t))))
	if bC <= -65 {
		goto c
	}
m:
	aJ = t - k
	aK = N + k
E:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aH))) = aK
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bD != 1 {
		E = ab
		F = ac
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if bF != 47 {
		E = ab
		F = ac
		goto b
	}
	aL = 80
	aM = 76
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bG == 3 {
		E = aL
		F = aM
		goto b
	}
	aN = l1 + 72
	bH = 0
	bI = m.G0
	u = bI - 16
	m.G0 = u
	aO = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bH
	aP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+12)))
	if bJ == 3 {
		goto F
	}
	Fn9157(m, aN, u+4)
	a = m.M
n:
	m.G0 = u + 16
	E = aL
	F = aM
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	if c == 0 {
		G = aG
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	O = Fn12723(m, c)
	a = m.M
	if O == 0 {
		goto G
	}
	if c == 0 {
		G = O
		goto o
	}
	base.MemoryCopy(m, O, bM, c)
	G = O
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	switch g + -2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
		aR = ae
	}
L:
	l = aR
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if aS != 0 {
		goto M
	}
	as = 1
	f = ae
N:
	z = g + 3
	if z == 0 {
		goto p
	}
	if uint32(z) < uint32(c) {
		goto O
	}
	if c != z {
		goto q
	}
p:
	if f == 0 {
		ba = G
		goto r
	}
	W = b + 24
	a5 = 1
	cj = m.G0
	q = cj - 16
	m.G0 = q
	at = f + c
	if uint32(f) <= uint32(at) {
		goto P
	}
	a6 = 0
	Fn8633(m, a6, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 48
	return
l:
	Fn11158(m, d, X, 0, g, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(d+g))))
	if -65 < bw {
		goto k
	}
	goto l
z:
	Y = 24
	Z = 20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if bf != 1 {
		B = Y
		C = Z
		goto d
	}
	ax = b + 8
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg != 1 {
		goto Q
	}
	ay = l1 + 4
R:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(r) < uint32(i) {
		goto e
	}
	if uint32(J) < uint32(r) {
		goto e
	}
	if i == J {
		goto s
	}
	if i == 0 {
		goto S
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(K+i))))
	if bj <= -65 {
		goto e
	}
S:
	if r == J {
		goto s
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(K+r))))
	if bk <= -65 {
		goto e
	}
s:
	az = r - i
	aA = K + i
T:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ax))) = aA
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bl != 1 {
		B = Y
		C = Z
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bn != 47 {
		B = Y
		C = Z
		goto d
	}
	aB = 80
	aC = 76
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if bo == 3 {
		B = aB
		C = aC
		goto d
	}
	aD = l1 + 72
	bp = 0
	bq = m.G0
	s = bq - 16
	m.G0 = s
	aE = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bp
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+12)))
	if br == 3 {
		goto U
	}
	Fn9157(m, aD, s+4)
	a = m.M
t:
	m.G0 = s + 16
	B = aB
	C = aC
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bu = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	goto g
e:
	Fn8634(m, K, J, i, r, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh != 0 {
		ay = l1 + 12
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if h == 0 {
		goto h
	}
	if uint32(h) < uint32(A) {
		goto V
	}
	if A == h {
		goto h
	}
W:
	Fn8634(m, aa, A, h, A, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = A - h
	aA = aa + h
	goto T
V:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(aa+h))))
	if bi < -64 {
		goto W
	}
	goto h
U:
	Fn4273(m, aF)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = aE
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bt == bs {
		goto t
	}
	Fn8563(m)
	a = m.M
	goto t
c:
	Fn8634(m, N, L, k, t, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz != 0 {
		aI = l1 + 12
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if j == 0 {
		goto i
	}
	if uint32(j) < uint32(D) {
		goto X
	}
	if D == j {
		goto i
	}
Y:
	Fn8634(m, ad, D, j, D, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = D - j
	aK = ad + j
	goto E
X:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(ad+j))))
	if bA < -64 {
		goto Y
	}
	goto i
F:
	Fn4273(m, aP)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = aO
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bL == bK {
		goto n
	}
	Fn8563(m)
	a = m.M
	goto n
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = ch
	f = ar
	goto N
G:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = base.B2i32(bV == 1701603686)
	goto L
I:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aQ = d + 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if (bR^29559|(bS^115))&65535 != 0 {
		goto ab
	}
	l = 1
	goto a
H:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	l = base.B2i32(bQ == 29559)
	goto a
K:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	l = base.B2i32(bO^1886680168|(bP^115) == 0)
	goto a
J:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN != 1886680168 {
		goto aa
	}
	l = 1
	goto a
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	l = base.B2i32((bT^29798|(bU^112))&65535 == 0)
	goto a
M:
	aT = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	H = bW + 32
	I = aT
	aU = aS * 72
	af = 1
ac:
	n = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	v = *(*int32)(unsafe.Add(a, uint32(H+-12)))
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if w == 0 {
		goto u
	}
	if uint32(w) < uint32(n) {
		goto ad
	}
	if w != n {
		goto v
	}
u:
	e = w + 3
	x = n + (aT - l)
	if uint32(n) < uint32(x) {
		goto f
	}
	if uint32(x) < uint32(e) {
		goto f
	}
	if e == n {
		goto w
	}
	if e == 0 {
		goto ae
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(v+e))))
	if bY <= -65 {
		goto f
	}
ae:
	if l == 0 {
		goto w
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(v+x))))
	if bZ <= -65 {
		goto f
	}
w:
	y = x - e
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(y) <= uint32(ag-I) {
		goto af
	}
	P = b + 36
	aV = 1
	b0 = m.G0
	o = b0 - 16
	m.G0 = o
	ah = y + I
	if uint32(y) <= uint32(ah) {
		goto ag
	}
	aW = 0
	Fn8633(m, aW, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11158(m, v, n, 0, w, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(v+w))))
	if -65 < bX {
		goto u
	}
	goto v
j:
	T = al + y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	if S != T {
		aq = am
		goto x
	}
	U = b + 36
	V = 1
	b9 = m.G0
	p = b9 - 16
	m.G0 = p
	an = V + S
	if uint32(V) <= uint32(an) {
		goto ah
	}
	a0 = 0
	Fn8633(m, a0, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if y == 0 {
		al = Q
		am = R
		S = ak
		goto j
	}
	base.MemoryCopy(m, R+Q, v+e, y)
	al = Q
	am = R
	S = ak
	goto j
af:
	if x == e {
		al = I
		am = af
		S = ag
		goto j
	}
	Q = I
	R = af
	ak = ag
	goto y
f:
	Fn11158(m, v, n, e, x, 19596752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = b8
	R = b7
	ak = b6
	goto y
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aY = 8
	aZ = aX << 1
	if uint32(ah) < uint32(aZ) {
		goto aj
	}
	ai = ah
ak:
	if uint32(ai) < uint32(aY) {
		goto al
	}
	aj = ai
am:
	Fn8635(m, o+4, aX, b1, aj, aV, aV)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b2 != 1 {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, b3, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ai = aZ
	goto ak
al:
	aj = aY
	goto am
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b5
	m.G0 = o + 16
	goto ai
x:
	cg = 44
	*(*uint8)(unsafe.Add(a, uint32(aq+T))) = uint8(cg)
	ar = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	a4 = aU + -72
	if a4 == 0 {
		goto Z
	}
	H = H + 72
	I = ar
	aU = a4
	af = aq
	goto ac
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = cf
	goto x
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	ca = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a2 = 8
	a3 = a1 << 1
	if uint32(an) < uint32(a3) {
		goto ap
	}
	ao = an
aq:
	if uint32(ao) < uint32(a2) {
		goto ar
	}
	ap = ao
as:
	Fn8635(m, p+4, a1, ca, ap, V, V)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cb != 1 {
		goto at
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cc, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ao = a3
	goto aq
ar:
	ap = a2
	goto as
at:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ce
	m.G0 = p + 16
	goto ao
q:
	Fn8594(m, 20105360, 89, 19596768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(G+z))))
	if -65 < ci {
		goto p
	}
	goto q
r:
	aw = ba + z
	bb = c - z
	if bb == 0 {
		goto au
	}
	base.MemoryCopy(m, aw+f, aw, bb)
au:
	if f == 0 {
		goto av
	}
	base.MemoryCopy(m, aw, as, f)
av:
	bc = f + c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
	cr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	cq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cq == 0 {
		goto g
	}
	Fn12726(m, as)
	a = m.M
	goto g
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ba = cp
	goto r
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a8 = 8
	a9 = a7 << 1
	if uint32(at) < uint32(a9) {
		goto ax
	}
	au = at
ay:
	if uint32(au) < uint32(a8) {
		goto az
	}
	av = au
aA:
	Fn8635(m, q+4, a7, ck, av, a5, a5)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cl != 1 {
		goto aB
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, cm, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	au = a9
	goto ay
az:
	av = a8
	goto aA
aB:
	co = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = av
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = co
	m.G0 = q + 16
	goto aw
}
func Fn8984(m *base.Module, l0 int32) int32 {
	a := m.M
	var ax, b, o, E, F, ay, G, az, aA, aB, aC, q, x, H, aD, I int32
	var J, K, L, N, O, aE, y, z, P, Q, R, aF, S, A, aG, aH int32
	var T, aI, aJ, aK, g, e, aL, aM, U, r, aN, aO, aP, aQ, i, V int32
	var W, aR, aS, aT, aU, s, X, aV, Y, c, aW, j, t, Z, aa, ab int32
	var ac, B, aX, aY, ad, aZ, a0, a1, h, C, a2, a3, ae, u, a4, a5 int32
	var a6, a7, k, af, ag, a8, a9, ba, bb, v, ah, bc, ai, d, bd, l int32
	var w, aj, ak, al, am, an, f, be, n, D, ao, bf, ap, aq, ar, bg int32
	var p, bh, bi, bj, bk, as, at, au, av, bl, aw int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	_ = aD
	ax = m.G0
	b = ax - 144
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	G = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if G != 0 {
		goto o
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ay
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if aA == az {
		goto q
	}
	aB = 0
	aC = m.G0
	q = aC - 16
	m.G0 = q
	x = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if x == 1 {
		goto r
	}
	H = x
s:
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(H)
	if x != 1 {
		goto c
	}
	aD = 0
	I = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(I)
	if I == J {
		goto t
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	if L == K {
		goto u
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[124]))
	aE = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = N
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(N)
	y = K
v:
	z = *(*int32)(unsafe.Add(a, uint32(O+y)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, z)
	a = m.M
g:
	R = y + 4
	if L<<2 != R {
		y = R
		goto v
	}
	if aE == 0 {
		goto c
	}
	Fn12725(m, O)
	a = m.M
c:
	m.G0 = q + 16
q:
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	A = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if -1 < A {
		goto w
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aH, 16907809)
	a = m.M
	g = aG
d:
	if g == 0 {
		goto x
	}
	e = Fn4396(m, g)
	a = m.M
	if e != 0 {
		goto h
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	U = aM + 88
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	if r == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[114]))
	if aO == 2 {
		goto z
	}
	aP = 0
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aP
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 143
	aR = *(*int32)(unsafe.Add(a, _consts[114]))
	if aR != 2 {
		goto A
	}
	Fn4273(m, W)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = V
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if aT == aS {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = i + 16
z:
	aU = *(*int32)(unsafe.Add(a, _consts[117]))
	if aN == aU {
		goto B
	}
	s = b + 104
	X = 0
	aV = m.G0
	Y = 48
	c = aV - Y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(X)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aW)
	Fn11411(m, c+36, c+47)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bp
	m.G0 = c + Y
	bq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
h:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	if e != 0 {
		goto C
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(f)))
	if bK == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if be == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+32))
	D = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if D == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao == 0 {
		goto E
	}
	m.T0[ao].(func(*base.Module, int32))(m, D)
	a = m.M
E:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bf != 0 {
		Fn12726(m, D)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	bL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bO
	aw = 0
F:
	m.G0 = b + 144
	return aw
o:
	Fn4781(m, G)
	a = m.M
	goto p
r:
	H = aB
	goto s
u:
	aF = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(aF)
	goto c
t:
	Fn10203(m, q+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	j = b + 32
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if S != 0 {
		T = 0
		aI = Fn3050(m, S, A, 1, T, T)
		a = m.M
		g = aI
		goto d
	}
	if A == 0 {
		g = 20275416
		goto d
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aK, 16907861)
	a = m.M
	g = aJ
	goto d
A:
	Fn11406(m, i+4)
	a = m.M
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	goto h
b:
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = C
	aw = 1
	goto F
H:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
D:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[115]))
	if bj < bk {
		goto I
	}
	Fn8601(m, n)
	a = m.M
	goto a
J:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	if p == 0 {
		goto b
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[115]))
	if bh < bi {
		goto H
	}
	Fn8601(m, p)
	a = m.M
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	B = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if -1 < B {
		goto K
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aY, 16907809)
	a = m.M
	h = aX
f:
	if h == 0 {
		goto L
	}
	C = Fn2167(m, e, h)
	a = m.M
	if C != 0 {
		goto l
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = a3 + 88
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2
	if u == 0 {
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[114]))
	if a5 == 2 {
		goto N
	}
	a6 = 0
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	af = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = a6
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 143
	a8 = *(*int32)(unsafe.Add(a, _consts[114]))
	if a8 != 2 {
		goto O
	}
	Fn4273(m, ag)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = af
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if ba == a9 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = k + 16
N:
	bb = *(*int32)(unsafe.Add(a, _consts[117]))
	if a4 == bb {
		goto P
	}
	v = b + 104
	ah = 0
	bc = m.G0
	ai = 48
	d = bc - ai
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ah)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bd)
	Fn11411(m, d+36, d+47)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bB
	m.G0 = d + ai
	bC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
l:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	if C != 0 {
		goto J
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
P:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	l = b + 64
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ac != 0 {
		ad = 0
		aZ = Fn3050(m, ac, B, 1, ad, ad)
		a = m.M
		h = aZ
		goto f
	}
	if B == 0 {
		h = 20275416
		goto f
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a1, 16907861)
	a = m.M
	h = a0
	goto f
O:
	Fn11406(m, k+4)
	a = m.M
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aj)
	goto l
I:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
}
func Fn9480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, aW, b, aX, aY, R, aZ, a0, f, S, T, a1, a2, a3, a4, U int32
	var a5, a6, a7, e, a8, a9, ba, V, bb, bc, g, W, X, bd, be, bf int32
	var bg, Y, r, K, bh, h, L, bi, bj, bk, Z, aa, k, bl, ab, ac int32
	var bm, ad, bn, ae, af, bo, ag, ah, ai, bp, s, aj, ak, al, w, x int32
	var y, bq, am, br, bs, bt, an, z, bu, bv, bw, bx, l, ao, ap, by int32
	var bz, bA, bB, N, A, aq, bC, c, bD, n, B, ar, C, t, bE, bF int32
	var bG, as, bH, bI, i, at, au, bJ, bK, bL, bM, av, u, O, bN, j int32
	var P, bO, bP, bQ, aw, ax, o, bR, ay, az, bS, aA, bT, aB, aC, bU int32
	var aD, aE, aF, bV, v, aG, aH, aI, D, E, F, bW, aJ, bX, bY, bZ int32
	var aK, G, b0, b1, b2, b3, p, aL, aM, b4, b5, b6, b7, H, aN, b8 int32
	var aO, d, b9, q, I, aP, J, ca, aQ, aR, Q, aS, cb, aT, aU int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ int64
	_, _, _, _, _ = aV, a8, bo, bE, bU
	aV = 0
	aW = m.G0
	b = aW - 144
	m.G0 = b
	cc = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	aX = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if aX == 2 {
		U = 20506020
		goto t
	}
	aY = 20506016
	R = b + 84
	aZ = 0
	a0 = m.G0
	f = a0 - 32
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aZ
	T = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a1
	cd = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cd
	a2 = *(*int32)(unsafe.Add(a, _consts[127]))
	if a2 != 2 {
		goto u
	}
	Fn4273(m, T)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = S
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if a4 == a3 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = f + 32
	U = 20506020
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9338(m, b, a5, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a7 != 1 {
		goto v
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 144
	return
u:
	Fn8670(m, aY, f+8)
	a = m.M
	goto i
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto w
	}
	a8 = 0
	ci = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	a9 = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if a9 == 2 {
		Y = 20506052
		goto x
	}
	ba = 20506048
	V = b + 84
	bb = 0
	bc = m.G0
	g = bc - 32
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bb
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	bd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bd
	cj = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cj
	be = *(*int32)(unsafe.Add(a, _consts[129]))
	if be != 2 {
		goto y
	}
	Fn4273(m, X)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = W
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bg == bf {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 32
	Y = 20506052
x:
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	K = b + 84
	bh = m.G0
	h = bh - 16
	m.G0 = h
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L == 20193232 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if bi&536870912 != 0 {
		goto b
	}
	bj = Fn2627(m, L, 20193232)
	a = m.M
	if bj != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	y = -1
k:
	m.G0 = h + 16
	if y < 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y != 0 {
		goto A
	}
	am = 0
B:
	Fn9516(m, b, am)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if br == 0 {
		goto C
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto a
	}
D:
	Fn2144(m, e)
	a = m.M
	goto a
l:
	if t == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if Q == 0 {
		goto E
	}
	aS = Q << 2 & -8
	if aS+Q != -17 {
		cb = *(*int32)(unsafe.Add(a, uint32(t)))
		Fn12726(m, cb-aS+-8)
		a = m.M
	}
E:
	Fn12726(m, t)
	a = m.M
	goto c
F:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = 0
	cw = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	bF = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if bF == 2 {
		av = 20506036
		goto H
	}
	bG = 20506032
	as = b + 84
	bH = 0
	bI = m.G0
	i = bI - 32
	m.G0 = i
	at = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bH
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = at
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bJ
	cx = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cx
	bK = *(*int32)(unsafe.Add(a, _consts[131]))
	if bK != 2 {
		goto I
	}
	Fn4273(m, au)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = at
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bM == bL {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = i + 32
	av = 20506036
H:
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	O = b + 84
	bN = m.G0
	j = bN - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if P == 20193232 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if bO&536870912 != 0 {
		goto d
	}
	bP = Fn2627(m, P, 20193232)
	a = m.M
	if bP != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	F = -1
n:
	m.G0 = j + 16
	if F < 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F != 0 {
		goto K
	}
	aJ = 0
L:
	Fn9516(m, b, aJ)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if bX == 0 {
		goto M
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	C = b + 48
	cs = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	goto c
N:
	n = b + 48
	B = Fn12722(m, 8)
	a = m.M
	if B != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
y:
	Fn8670(m, ba, g+8)
	a = m.M
	goto j
z:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	an = bt + 88
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bs
	if z == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[114]))
	if bv == 2 {
		goto P
	}
	bw = 0
	bx = m.G0
	l = bx - 16
	m.G0 = l
	ao = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bw
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 143
	by = *(*int32)(unsafe.Add(a, _consts[114]))
	if by != 2 {
		goto Q
	}
	Fn4273(m, ap)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ao
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bA == bz {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = l + 16
P:
	bB = *(*int32)(unsafe.Add(a, _consts[117]))
	if bu == bB {
		goto G
	}
	N = 48
	A = b + N
	aq = 0
	bC = m.G0
	c = bC - N
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aq)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bD)
	Fn11411(m, c+36, c+47)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = cr
	m.G0 = c + N
	goto o
b:
	bk = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bk != 20225472 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if Z != -1 {
		ai = Z
		goto q
	}
R:
	aa = Fn2165(m, r)
	a = m.M
	if aa != -1 {
		ai = aa
		goto q
	}
	k = Fn4125(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	if bl == ab {
		goto S
	}
	Fn4105(m, k)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	y = -1
	goto k
q:
	bp = Fn1781(m, e, r, ai, h+12)
	a = m.M
	if bp != -3 {
		goto T
	}
	w = 0
	x = -1
f:
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	y = x
	goto k
S:
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 20193232 {
		goto U
	}
	ae = 17036955
	af = ab
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	bo = Fn4103(m, af, ae, h)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
	goto e
U:
	bm = Fn2627(m, ac, 20193232)
	a = m.M
	if bm != 0 {
		goto W
	}
	ad = 17036996
X:
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = ad
	af = bn
	goto V
W:
	ad = 17036955
	goto X
T:
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		aj = 0
		w = aj
		x = aj
		goto f
	}
	ak = 1
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		w = s
		x = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	w = s
	x = ak
	goto f
A:
	am = bq
	goto B
Q:
	Fn11406(m, l+4)
	a = m.M
	goto p
O:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(B))) = 19765396
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ar)
	goto o
I:
	Fn8670(m, bG, i+8)
	a = m.M
	goto m
M:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto a
	}
	goto D
J:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = bZ + 88
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY
	if G == 0 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b1 = *(*int32)(unsafe.Add(a, _consts[114]))
	if b1 == 2 {
		goto Z
	}
	b2 = 0
	b3 = m.G0
	p = b3 - 16
	m.G0 = p
	aL = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = b2
	aM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 143
	b4 = *(*int32)(unsafe.Add(a, _consts[114]))
	if b4 != 2 {
		goto aa
	}
	Fn4273(m, aM)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = aL
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if b6 == b5 {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = p + 16
Z:
	b7 = *(*int32)(unsafe.Add(a, _consts[117]))
	if b0 == b7 {
		goto F
	}
	H = b + 104
	aN = 0
	b8 = m.G0
	aO = 48
	d = b8 - aO
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aN)
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b9)
	Fn11411(m, d+36, d+47)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = cF
	m.G0 = d + aO
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = b + 104
	cG = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	goto l
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bQ != 20225472 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if aw != -1 {
		aF = aw
		goto s
	}
ac:
	ax = Fn2165(m, u)
	a = m.M
	if ax != -1 {
		aF = ax
		goto s
	}
	o = Fn4125(m)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if bR == ay {
		goto ad
	}
	Fn4105(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	F = -1
	goto n
s:
	bV = Fn1781(m, e, u, aF, j+12)
	a = m.M
	if bV != -3 {
		goto ae
	}
	D = 0
	E = -1
h:
	*(*int32)(unsafe.Add(a, uint32(O))) = D
	F = E
	goto n
ad:
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if az != 20193232 {
		goto af
	}
	aB = 17036955
	aC = ay
ag:
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	bU = Fn4103(m, aC, aB, j)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
	goto g
af:
	bS = Fn2627(m, az, 20193232)
	a = m.M
	if bS != 0 {
		goto ah
	}
	aA = 17036996
ai:
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	aB = aA
	aC = bT
	goto ag
ah:
	aA = 17036955
	goto ai
ae:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v == 0 {
		aG = 0
		D = aG
		E = aG
		goto h
	}
	aH = 1
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		D = v
		E = aH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aI + 1
	D = v
	E = aH
	goto h
K:
	aJ = bW
	goto L
Y:
	q = b + 104
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto aj
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn11406(m, p+4)
	a = m.M
	goto r
aj:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aP)
	goto ab
}
func Fn9624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, A, b, c, d, e, f, g, h, B, l, j, n, i, k int64
	var o, C, D, x, E, q, F, y, W int64
	var X, Y, t, p, G, u, H, I, z, J, K, Z, aa, v, L, N int32
	var ab, O, w, P, Q, ac, R, ad, S, T, U, V int32
	_ = Y
	r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = r ^ base.I64_extend_i32_u(l1)
	A = 3278503208170049880
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	B = -6364136223846793006
	l = (s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))) * B
	j = s*A ^ base.I64_extend_i32_u(l2) ^ (l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64)))))
	n = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * B
	i = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64)))) ^ j*A
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	C = base.I64_rotl(o<<(uint(b)%64)|o&c<<(uint(d)%64)|(o&e<<(uint(f)%64)|o&g<<(uint(h)%64))|(int64(uint64(o)>>(uint(h)%64))&g|int64(uint64(o)>>(uint(f)%64))&e|(int64(uint64(o)>>(uint(d)%64))&c|int64(uint64(o)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 0 {
		goto c
	}
	Y = Fn9625(m, l0, l0+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = int64(uint64(C) >> 25)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 0
	u = t & base.I32_wrap_i64(C)
	H = G
	I = G
	z = 0
d:
	x = *(*int64)(unsafe.Add(a, uint32(p+u)))
	E = x ^ D&127*72340172838076673
	q = (E ^ -1) & (E + -72340172838076673) & -9187201950435737472
a:
	if q == 0 {
		goto e
	}
	F = (q + -1) & q
	J = 3
	K = p - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(q)))>>(uint(J)%32))+u)&t<<(uint(J)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(K+-8)))
	if l1 != Z {
		q = F
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(K+-4)))
	if l2 != aa {
		q = F
		goto a
	}
f:
	return base.B2i32(q != 0)
b:
	V = I + 8
	u = (V + u) & t
	H = T
	I = V
	z = U
	goto d
g:
	T = 0
	U = z
	goto b
e:
	y = x & -9187201950435737472
	if H == 1 {
		v = z
		goto h
	}
	if y == 0 {
		goto g
	}
	v = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(y)))>>3) + u) & t
h:
	if y&(x<<1) == 0 {
		T = 1
		U = v
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(p+v))))
	if L < 0 {
		O = L
		w = v
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(p)))
	N = int32(uint32(base.I32_wrap_i64(base.I64_ctz(W&-9187201950435737472))) >> 3)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p+N))))
	O = ab
	w = N
i:
	P = base.I32_wrap_i64(D) & 127
	*(*uint8)(unsafe.Add(a, uint32(p+w))) = uint8(P)
	Q = -8
	*(*uint8)(unsafe.Add(a, uint32(p+(w+Q)&t+8))) = uint8(P)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac - O&R
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + R
	S = p - w<<3
	*(*int32)(unsafe.Add(a, uint32(S+Q))) = l1
	*(*int32)(unsafe.Add(a, uint32(S+-4))) = l2
	goto f
}
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, af, b, ag, ah, A, ai, aj, d, B, C, ak, al, am, an, D int32
	var ao, ap, i, E, F, G, aq, u, l, ar, as, at, au, av, H, I int32
	var e, n, v, f, g, aw, J, o, ax, k, K, c, p, w, L, x int32
	var y, N, O, P, Q, ay, q, R, S, T, az, U, aA, r, aB, z int32
	var s, aC, j, t, aD, V, W, X, Y, aE, h, Z, aa int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, ab, aP, ac, ad, aQ int64
	_ = ae
	ae = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	aF = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	ag = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if ag == 2 {
		D = 20511868
		goto d
	}
	ah = 20511864
	A = b + 48
	ai = 0
	aj = m.G0
	d = aj - 32
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ai
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	al = *(*int32)(unsafe.Add(a, _consts[133]))
	if al != 2 {
		goto e
	}
	Fn4273(m, C)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = B
	an = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if an == am {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 32
	D = 20511868
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9344(m, b+8, ao, D)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != 1 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
e:
	Fn8670(m, ah, d+8)
	a = m.M
	goto b
g:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19623988, 41, 19595284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	E = Fn3114(m, i, b+48)
	a = m.M
	if E != 0 {
		goto n
	}
	F = 16
	G = b + F
	aq = m.G0
	u = aq - F
	m.G0 = u
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, _consts[114]))
	if as == 2 {
		goto p
	}
	Fn8564(m, u+15)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, _consts[117]))
	if ar == at {
		goto q
	}
	Fn8565(m, G, l)
	a = m.M
r:
	m.G0 = u + 16
	aL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aN
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto a
	}
s:
	Fn2144(m, i)
	a = m.M
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e != 0 {
		goto t
	}
	v = 1
c:
	f = Fn12723(m, 20)
	a = m.M
	if f == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967298
	Fn9499(m, b+8, l2, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn12723(m, 16)
	a = m.M
	if o == 0 {
		goto k
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	k = Fn12723(m, 28)
	a = m.M
	if k == 0 {
		goto j
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = p & J
	aO = *(*int64)(unsafe.Add(a, uint32(c+w)))
	ab = aO & -9187201950435737472
	if ab != 0 {
		N = w
		ad = ab
		goto v
	}
	L = w
	x = 8
w:
	y = (L + x) & p
	aP = *(*int64)(unsafe.Add(a, uint32(c+y)))
	ac = aP & -9187201950435737472
	if ac == 0 {
		L = y
		x = x + 8
		goto w
	}
	N = y
	ad = ac
v:
	O = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ad)))>>3) + N) & p
	P = int32(*(*int8)(unsafe.Add(a, uint32(c+O))))
	if P < 0 {
		q = O
		R = P
		goto x
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aQ&-9187201950435737472))) >> 3)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+Q))))
	q = Q
	R = ay
x:
	S = int32(uint32(J) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(S)
	T = -8
	*(*uint8)(unsafe.Add(a, uint32(c+(q+T)&p+8))) = uint8(S)
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = az - R&U
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA + U
	r = c + (0-q)*12
	*(*int32)(unsafe.Add(a, uint32(r+-4))) = k
	*(*int32)(unsafe.Add(a, uint32(r+T))) = o
	*(*int32)(unsafe.Add(a, uint32(r+-12))) = aw
	z = r
y:
	s = *(*int32)(unsafe.Add(a, uint32(z+-8)))
z:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = aC
A:
	if j == -1 {
		goto z
	}
	if j < 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = base.B2i32(t == j)
	if t == j {
		goto B
	}
	V = t
C:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	if aD == 0 {
		j = t
		goto A
	}
	W = z + -4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y <= -1 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	h = Fn12723(m, 112)
	a = m.M
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 64
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	goto s
q:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8566(m, G)
	a = m.M
	goto r
t:
	n = Fn12723(m, e)
	a = m.M
	if n == 0 {
		goto m
	}
	if e == 0 {
		v = n
		goto c
	}
	base.MemoryCopy(m, n, E, e)
	v = n
	goto c
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = aB
	goto y
B:
	V = j + 1
	goto C
}
func Fn10108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, bl, b, au, av, G, bm, bn, aw, bo, H, p, bp, bq, br, bs int32
	var bt, bu, ax, ay, az, aA, aB, aC, aD, c, aE, l, I, J, bv, aF int32
	var aG, bw, K, q, bx, by, bz, d, aH, r, aI, bA, e, L, aJ, aK int32
	var bB, aL, aM, N, O, bC, bD, bE, bF, bG, bH, bI, s, P, t, Q int32
	var u, R, S, aN, T, v, aO, aP, w, aQ, aR, bJ, f, U, aS, aT int32
	var bK, aU, aV, V, W, bL, bM, bN, bO, bP, bQ, X, Y, bR, n, bS int32
	var aW, aX, bT, Z, x, bU, bV, bW, g, aa, y, aY, bX, h, ab, aZ int32
	var a0, bY, a1, a2, ac, ad, bZ, b0, b1, b2, b3, b4, z, ae, af, ag int32
	var A, ah, ai, a3, B, a4, aj, C, a5, b5, i, ak, a6, a7, b6, a8 int32
	var a9, al, am, b7, b8, b9, ca, cb, an, ba, bb, o, bc, cc, bd, be int32
	var cd, ao, D, ce, cf, cg, ch, j, ci, E, bf, cj, k, ap, bg, bh int32
	var ck, bi, bj, aq, ar, cl, cm, cn, co, cp, cq, F, bk, as, cr, cs int32
	var ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	at = 0
	bl = m.G0
	b = bl - 64
	m.G0 = b
	if l2 == at {
		az = at
		goto d
	}
	au = 0
	av = l2 << 2
	G = l1
m:
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	bn = Fn3114(m, bm, b+4)
	a = m.M
	if bn != 0 {
		goto n
	}
	aw = b + 24
	bo = m.G0
	H = bo - 16
	m.G0 = H
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, _consts[114]))
	if bq == 2 {
		goto p
	}
	Fn8564(m, H+15)
	a = m.M
p:
	br = *(*int32)(unsafe.Add(a, _consts[117]))
	if bp == br {
		goto q
	}
	Fn8565(m, aw, p)
	a = m.M
r:
	m.G0 = H + 16
	cv = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cx
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
a:
	m.G0 = b + 64
	return
d:
	aA = l2 + -2
	if uint32(l2) < uint32(aA) {
		goto s
	}
	aB = aA
t:
	aC = 1
	if uint32(aC) < uint32(l2) {
		goto u
	}
	aD = 0
v:
	c = aB<<(uint(aC)%32) + aD + az
	if c <= -1 {
		goto w
	}
	if c == 0 {
		l = 1
		goto x
	}
	aE = Fn12723(m, c)
	a = m.M
	if aE == 0 {
		goto y
	}
	l = aE
x:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l2 == I {
		goto z
	}
	J = l2 + -1
	if J == 0 {
		o = I
		bc = l
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aF = Fn3114(m, bv, b+60)
	a = m.M
	if aF != 0 {
		goto A
	}
	aG = b + 24
	bw = m.G0
	K = bw - 16
	m.G0 = K
	q = Fn4125(m)
	a = m.M
	if q == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	by = *(*int32)(unsafe.Add(a, _consts[114]))
	if by == 2 {
		goto C
	}
	Fn8564(m, K+15)
	a = m.M
C:
	bz = *(*int32)(unsafe.Add(a, _consts[117]))
	if bx == bz {
		goto D
	}
	Fn8565(m, aG, q)
	a = m.M
E:
	m.G0 = K + 16
F:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cE
	cr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
G:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ct == 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, cu)
	a = m.M
	goto a
H:
	az = ax
	goto d
n:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = bu + au
	ay = av + -4
	if ay != 0 {
		au = ax
		av = ay
		G = G + 4
		goto m
	}
	goto H
q:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8566(m, aw)
	a = m.M
	goto r
z:
	Fn8672(m, 19631636, 43, 19598592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aB = 0
	goto t
u:
	aD = 4
	goto v
e:
	cc = *(*int32)(unsafe.Add(a, uint32(l1+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bd = Fn3114(m, cc, b+60)
	a = m.M
	if bd != 0 {
		goto I
	}
	be = b + 24
	cd = m.G0
	ao = cd - 16
	m.G0 = ao
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cf = *(*int32)(unsafe.Add(a, _consts[114]))
	if cf == 2 {
		goto K
	}
	Fn8564(m, ao+15)
	a = m.M
K:
	cg = *(*int32)(unsafe.Add(a, _consts[117]))
	if ce == cg {
		goto L
	}
	Fn8565(m, be, D)
	a = m.M
M:
	m.G0 = ao + 16
	cy = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cA
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ch
	goto G
A:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(c) < uint32(d) {
		goto N
	}
	aH = 0
	if d != 0 {
		s = aH
		P = c
		t = l
		goto f
	}
	Q = aH
	u = c
	R = l
g:
	S = Q + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	if J == 1 {
		B = S
		a4 = u
		goto h
	}
	aN = l2<<2 + -8
	T = l1 + 4
	v = S
	aO = u
	aP = R
O:
	if 1 < uint32(aO-v) {
		X = v
		Y = aP
		goto i
	}
	w = b + 4
	aQ = 2
	aR = 1
	bJ = m.G0
	f = bJ - 16
	m.G0 = f
	U = aQ + v
	if uint32(aQ) <= uint32(U) {
		goto P
	}
	aS = 0
	Fn8633(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8566(m, aG)
	a = m.M
	goto E
f:
	if d == 0 {
		Q = s
		u = P
		R = t
		goto g
	}
	base.MemoryCopy(m, t+s, aF, d)
	Q = s
	u = P
	R = t
	goto g
N:
	r = b + 4
	aI = 1
	bA = m.G0
	e = bA - 16
	m.G0 = e
	L = d + 0
	if uint32(d) <= uint32(L) {
		goto Q
	}
	aJ = 0
	Fn8633(m, aJ, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = bI
	P = bG
	t = bH
	goto f
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aL = 8
	aM = aK << 1
	if uint32(L) < uint32(aM) {
		goto S
	}
	N = L
T:
	if uint32(N) < uint32(aL) {
		goto U
	}
	O = N
V:
	Fn8635(m, e+4, aK, bB, O, aI, aI)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bC != 1 {
		goto W
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, bD, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	N = aM
	goto T
U:
	O = aL
	goto V
W:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bF
	m.G0 = e + 16
	goto R
h:
	if 3 < uint32(a4-B) {
		an = B
		goto j
	}
	aj = 4
	C = b + aj
	a5 = 1
	b5 = m.G0
	i = b5 - 16
	m.G0 = i
	ak = aj + B
	if uint32(aj) <= uint32(ak) {
		goto X
	}
	a6 = 0
	Fn8633(m, a6, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	B = ai
	a4 = A
	goto h
i:
	bR = 8236
	*(*uint16)(unsafe.Add(a, uint32(Y+X))) = uint16(bR)
	n = X + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aW = Fn3114(m, bS, b+60)
	a = m.M
	if aW != 0 {
		goto Z
	}
	aX = b + 24
	bT = m.G0
	Z = bT - 16
	m.G0 = Z
	x = Fn4125(m)
	a = m.M
	if x == 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = *(*int32)(unsafe.Add(a, _consts[114]))
	if bV == 2 {
		goto ab
	}
	Fn8564(m, Z+15)
	a = m.M
ab:
	bW = *(*int32)(unsafe.Add(a, _consts[117]))
	if bU == bW {
		goto ac
	}
	Fn8565(m, aX, x)
	a = m.M
ad:
	m.G0 = Z + 16
	goto F
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = bQ
	Y = bP
	goto i
P:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aU = 8
	aV = aT << 1
	if uint32(U) < uint32(aV) {
		goto af
	}
	V = U
ag:
	if uint32(V) < uint32(aU) {
		goto ah
	}
	W = V
ai:
	Fn8635(m, f+4, aT, bK, W, aR, aR)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bL != 1 {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, bM, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	V = aV
	goto ag
ah:
	W = aU
	goto ai
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bO
	m.G0 = f + 16
	goto ae
Z:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(g) <= uint32(aa-n) {
		goto ak
	}
	y = b + 4
	aY = 1
	bX = m.G0
	h = bX - 16
	m.G0 = h
	ab = g + n
	if uint32(g) <= uint32(ab) {
		goto al
	}
	aZ = 0
	Fn8633(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8566(m, aX)
	a = m.M
	goto ad
b:
	ai = ag + g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	a3 = aN + -4
	if a3 != 0 {
		aN = a3
		T = T + 4
		v = ai
		aO = A
		aP = ah
		goto O
	}
	goto Y
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		ag = z
		A = ae
		ah = af
		goto b
	}
	base.MemoryCopy(m, af+z, aW, g)
	ag = z
	A = ae
	ah = af
	goto b
ak:
	if g == 0 {
		ag = n
		A = aa
		ah = Y
		goto b
	}
	z = n
	ae = aa
	goto k
am:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = b4
	ae = b3
	goto k
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(ab) < uint32(a2) {
		goto an
	}
	ac = ab
ao:
	if uint32(ac) < uint32(a1) {
		goto ap
	}
	ad = ac
aq:
	Fn8635(m, h+4, a0, bY, ad, aY, aY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bZ != 1 {
		goto ar
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, b0, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ac = a2
	goto ao
ap:
	ad = a1
	goto aq
ar:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b2
	m.G0 = h + 16
	goto am
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ba+an))) = 544370464
	bb = an + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	o = bb
	bc = ba
	goto e
as:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = cb
	goto j
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = 8
	a9 = a7 << 1
	if uint32(ak) < uint32(a9) {
		goto at
	}
	al = ak
au:
	if uint32(al) < uint32(a8) {
		goto av
	}
	am = al
aw:
	Fn8635(m, i+4, a7, b6, am, a5, a5)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b7 != 1 {
		goto ax
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, b8, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	al = a9
	goto au
av:
	am = a8
	goto aw
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ca
	m.G0 = i + 16
	goto as
I:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(j) <= uint32(ci-o) {
		goto ay
	}
	E = b + 4
	bf = 1
	cj = m.G0
	k = cj - 16
	m.G0 = k
	ap = j + o
	if uint32(j) <= uint32(ap) {
		goto az
	}
	bg = 0
	Fn8633(m, bg, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, be)
	a = m.M
	goto M
c:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as + j
	goto a
l:
	if j == 0 {
		as = F
		goto c
	}
	base.MemoryCopy(m, bk+F, bd, j)
	as = F
	goto c
ay:
	if j == 0 {
		as = o
		goto c
	}
	F = o
	bk = bc
	goto l
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = cq
	bk = cp
	goto l
az:
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = 8
	bj = bh << 1
	if uint32(ap) < uint32(bj) {
		goto aB
	}
	aq = ap
aC:
	if uint32(aq) < uint32(bi) {
		goto aD
	}
	ar = aq
aE:
	Fn8635(m, k+4, bh, ck, ar, bf, bf)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cl != 1 {
		goto aF
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, cm, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aq = bj
	goto aC
aD:
	ar = bi
	goto aE
aF:
	co = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = co
	m.G0 = k + 16
	goto aA
}
func Fn10324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, aE, b, i, aF, aG, t, aH, P, Q, aI, aJ, aK, aL, aM, R int32
	var j, aN, S, e, T, aO, aP, f, o, U, aQ, aR, aS, u, k, aT int32
	var c, v, p, V, W, w, x, y, z, A, X, Y, Z, aa, aU, B int32
	var ab, ac, ad, g, ae, C, aV, aW, aX, aY, aZ, a0, D, a1, af, a2 int32
	var ag, a3, a4, a5, a6, E, l, a7, d, F, q, ah, ai, G, H, I int32
	var J, K, aj, ak, al, am, a8, L, an, ao, ap, h, aq, N, a9, ba int32
	var bb, bc, bd, r, be, bf, bg, bh, ar, n, O, as, at, au, bi, bj int32
	var bk, av, aw, ax, ay, az, aA int32
	var bl, bm, bn, bo, aB, bp, bq, br, bs, bt, bu, bv, aC, bw, bx, by int64
	var bz, bA, bB, bC, aD, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	s = 0
	aE = m.G0
	b = aE - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9636(m, b+152, i, s, s)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch aF + 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	aB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	P = base.I32_wrap_i64(aB)
	if P == -1 {
		goto f
	}
	Q = P
n:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+25)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aJ)
	bp = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bq
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
	br = *(*int64)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
a:
	m.G0 = b + 208
	return
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch aN {
	default:
	case 1:
		goto o
	case 2:
		S = R
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == -2 {
		goto p
	}
	T = 0
q:
	if j == -2 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = aO
s:
	o = e + T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if U == 0 {
		goto t
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn10247(m, b+48, o, f, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	u = b + 72
	k = b + 152
	aT = m.G0
	c = aT - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(v) < uint32(f) {
		goto v
	}
	p = f
w:
	V = 1
	W = 0
	w = o
	x = f
	y = W
	z = W
	A = V
x:
	if x != 0 {
		goto y
	}
	X = p - z
	if uint32(p) < uint32(X) {
		goto z
	}
	Y = X
A:
	ac = Y
	ad = A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aC = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4743))<<(uint(aC)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(4744))<<(uint(aC)%64) | base.I64_extend_i32_u(k)
	Fn8591(m, c+12, 16778238, c+32)
	a = m.M
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	C = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	bw = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bw
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	switch aW + C {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
c:
	m.G0 = c + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	D = b + 72 | 4
	bx = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = by
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a1
	af = b + 96
	bz = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
G:
	if j == -2 {
		goto H
	}
	if 4294967293 < uint32(j+-1) {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
l:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bt
	goto f
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	t = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t + aG*72
	Fn10246(m, b+8|4, b+192)
	a = m.M
	Q = s
	goto n
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	goto h
o:
	if R&255 != 0 {
		goto h
	}
	S = 0
	goto g
p:
	T = 16
	goto q
r:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = aP
	goto s
d:
	Fn2144(m, e)
	a = m.M
	goto a
i:
	if j == -2 {
		goto I
	}
	if 4294967293 < uint32(j+-1) {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
u:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+13)) = uint8(bf)
	bK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+16)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	ar = 8
	Fn10249(m, l0, U+ar, b+ar, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bg | bh<<16
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bJ
	n = b + 56
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O < 0 {
		goto J
	}
	as = 3
K:
	switch as {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto b
	}
	Fn9646(m, b+60)
	a = m.M
b:
	goto i
t:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(a2)
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(ag)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(a4)
	Fn9638(m, b+8, b+192, o, f)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 == -1 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	bB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	E = b + 112
	l = b + 152
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(F) < uint32(f) {
		goto P
	}
	q = f
Q:
	ah = 1
	ai = 0
	G = o
	H = f
	I = ai
	J = ai
	K = ah
R:
	if H != 0 {
		goto S
	}
	aj = q - J
	if uint32(q) < uint32(aj) {
		goto T
	}
	ak = aj
U:
	ao = ak
	ap = K
V:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	aD = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(4743))<<(uint(aD)%64) | base.I64_extend_i32_u(d+24)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(4744))<<(uint(aD)%64) | base.I64_extend_i32_u(l)
	Fn8591(m, d+12, 16778238, d+32)
	a = m.M
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	N = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	bD = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = bD
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967296
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	switch ba + N {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
e:
	m.G0 = d + 48
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	r = b + 120
	bF = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	goto G
v:
	p = v
	goto w
aa:
	ac = p + V - B
	ad = ab
	goto B
y:
	Z = y + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aU = base.B2i32(aa == 10)
	if aa == 10 {
		goto ab
	}
	B = z
ac:
	ab = A + aU
	if y != v {
		w = w + 1
		x = x + -1
		y = Z
		z = B
		A = ab
		goto x
	}
	goto aa
z:
	Y = 0
	goto A
ab:
	B = Z
	goto ac
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn12725(m, aZ)
	a = m.M
	goto c
C:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aY != 0 {
		goto j
	}
	goto c
E:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aX == 0 {
		goto c
	}
	goto j
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	goto i
P:
	q = F
	goto Q
ad:
	ao = q + ah - L
	ap = an
	goto V
S:
	al = I + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a8 = base.B2i32(am == 10)
	if am == 10 {
		goto ae
	}
	L = J
af:
	an = K + a8
	if I != F {
		G = G + 1
		H = H + -1
		I = al
		J = L
		K = an
		goto R
	}
	goto ad
T:
	ak = 0
	goto U
ae:
	L = al
	goto af
k:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn12725(m, bd)
	a = m.M
	goto e
W:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bc != 0 {
		goto k
	}
	goto e
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bb == 0 {
		goto e
	}
	goto k
N:
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto b
	}
	Fn9647(m, b+60)
	a = m.M
	goto b
M:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bj < 1 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn12725(m, bk)
	a = m.M
	goto b
L:
	if O == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn12725(m, bi)
	a = m.M
	goto b
J:
	as = O ^ -2147483648
	goto K
I:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay == 0 {
		goto d
	}
	goto a
H:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, J, K, ar, as, at, au, v, L, N, w, O, P, Q int32
	var e, av, l, x, y, R, S, aw, ax, n, ay, o, p, z, T, f int32
	var U, az, A, B, C, D, V, E, W, X, aA, aB, aC, q, r, aD int32
	var F, s, aE, aF, aG, aH, h, t, Y, aI, Z, aa, c, i, ab, aJ int32
	var aK, aL, aM, ac, aN, j, ad, aO, ae, af, ag, ah, aP, G, aQ, g int32
	var u, H, k, aR, d, I, ai, aj int32
	var aS, ak, al, am, an, aT, aU, aV, aW, ao, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo int64
	var bp float64
	ap = m.G0
	b = ap - 144
	m.G0 = b
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if J == 2 {
		goto o
	}
	K = J
p:
	if K&1 == 0 {
		goto q
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if ar&255 == 0 {
		goto r
	}
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((as+-1)&255) {
		goto s
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(at)
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10595(m, b+40, au, l2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != -1 {
		goto t
	}
	if L == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= O {
		Q = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P == 0 {
		goto c
	}
	Q = P
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
b:
	m.G0 = b + 144
	return
d:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	if r != 0 {
		goto v
	}
	c = b + 8
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aJ == 3 {
		goto x
	}
	aK = Fn8991(m, c)
	a = m.M
	ac = aK
y:
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
z:
	aO = Fn4118(m, j, i)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	if aO != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bf
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	goto b
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto d
B:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	goto h
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	aX = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto b
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10563(m, b+40, l2)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 1 {
		goto E
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = an
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = am
	aU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = al
	aV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ak
	aW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aW
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
	goto b
r:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto F
	}
	x = 1
i:
	y = Fn12723(m, 72)
	a = m.M
	if y == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R < 0 {
		goto G
	}
	S = 3
H:
	switch S {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	X = b + 40
	Fn10560(m, X, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -2147483564
	base.MemoryCopy(m, y, X, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	K = aq
	goto p
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = Fn12723(m, e)
	a = m.M
	if l == 0 {
		goto D
	}
	if e == 0 {
		x = l
		goto i
	}
	base.MemoryCopy(m, l, av, e)
	x = l
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	goto a
j:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8633(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	if W < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	goto a
N:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
	if 0 <= V {
		goto P
	}
	goto j
M:
	T = -1
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if az != T {
		goto S
	}
	B = U
	C = T
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	bp = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = bp
	goto a
K:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 0 {
		goto T
	}
	z = 4
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aw)
	goto a
G:
	S = R ^ -2147483648
	goto H
T:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = n << 2
	p = Fn12722(m, o)
	a = m.M
	if p == 0 {
		goto R
	}
	if o == 0 {
		z = p
		goto l
	}
	base.MemoryCopy(m, p, ay, o)
	z = p
	goto l
S:
	if f == 0 {
		B = 1
		C = 0
		goto k
	}
	A = Fn12722(m, f)
	a = m.M
	if A == 0 {
		goto Q
	}
	if f == 0 {
		goto U
	}
	base.MemoryCopy(m, A, U, f)
U:
	B = A
	C = f
	goto k
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = Fn862(m, aC, q)
	a = m.M
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		goto d
	}
	aD = m.G0
	F = aD - 16
	m.G0 = F
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		ao = 0
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[114]))
	if aF == 2 {
		goto W
	}
	Fn8564(m, F+15)
	a = m.M
W:
	aG = *(*int32)(unsafe.Add(a, _consts[117]))
	if aE == aG {
		goto X
	}
	Fn8565(m, b+48, s)
	a = m.M
	ao = 1
V:
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ao
	m.G0 = F + 16
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH != 0 {
		goto B
	}
	h = b + 112
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto Y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Y)
	goto Z
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto b
A:
	bg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	G = b + 40 | 4
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto aa
	}
	H = 1
m:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = b + 40
	aR = m.G0
	d = aR - 96
	m.G0 = d
	I = Fn12722(m, 72)
	a = m.M
	if I != 0 {
		goto ab
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aL != 1 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aM != 0 {
		goto n
	}
	ac = b + 32
	goto y
ac:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	u = Fn12722(m, g)
	a = m.M
	if u == 0 {
		goto ac
	}
	if g == 0 {
		H = u
		goto m
	}
	base.MemoryCopy(m, u, aQ, g)
	H = u
	goto m
ad:
	Fn9035(m, b+112)
	a = m.M
	goto b
ab:
	ai = d + 80
	Fn10559(m, ai, l2)
	a = m.M
	aj = d + 8
	Fn10560(m, aj, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	bk = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bo
	base.MemoryCopy(m, I, aj, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = d + 96
	goto ad
}
func Fn10552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, aO, b, f, aP, c, aQ, aR, aS, aT, aU, aV, r, Q, R, aW int32
	var s, S, T, aX, aY, t, aZ, U, V, a0, a1, a2, a3, a4, W, i int32
	var a5, X, g, Y, a6, a7, h, n, Z, a8, a9, ba, u, j, bb, d int32
	var v, o, aa, ab, w, x, y, z, A, ac, ad, ae, af, bc, B, ag int32
	var ah, ai, C, aj, ak, bd, al, be, bf, bg, bh, bi, D, bj, am, bk int32
	var an, bl, bm, bn, bo, ao, E, k, bp, e, F, p, ap, aq, G, H int32
	var I, J, K, ar, as, at, au, bq, L, av, aw, ax, N, ay, az, br int32
	var aA, bs, bt, bu, bv, q, bw, bx, by, bz, aB, l, O, aC, aD, aE int32
	var bA, bB, bC, aF, aG, aH, aI, aJ, aK int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aL int64
	var bS, bT, bU, bV, bW, bX, bY, aM, bZ, b0, b1, b2, b3, b4, b5, aN int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	_ = aW
	P = 0
	aO = m.G0
	b = aO - 208
	m.G0 = b
	f = b + 152
	aP = m.G0
	c = aP - 128
	m.G0 = c
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ != -2147483643 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9642(m, c, P, aR, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != -1 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aU
	bD = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bD
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
f:
	m.G0 = c + 128
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch aX + 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	aL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	U = base.I32_wrap_i64(aL)
	if U == -1 {
		goto g
	}
	V = U
q:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+25)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a1)
	bS = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bT
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
	bU = *(*int64)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
a:
	m.G0 = b + 208
	return
r:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	s = Fn12722(m, 72)
	a = m.M
	if s == 0 {
		goto r
	}
	S = c + 112
	Fn10559(m, S, l2)
	a = m.M
	T = c + 40
	Fn10560(m, T, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	bJ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bN
	base.MemoryCopy(m, s, T, int32(72))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	goto f
m:
	r = Fn12722(m, 72)
	a = m.M
	if r == 0 {
		goto s
	}
	Q = c + 112
	Fn10559(m, Q, l2)
	a = m.M
	R = c + 40
	Fn10560(m, R, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	aW = 0
	bE = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bI
	base.MemoryCopy(m, r, R, int32(72))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	goto f
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch a5 {
	default:
	case 1:
		goto t
	case 2:
		X = W
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i == -2 {
		goto u
	}
	Y = 0
v:
	if i == -2 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = a6
x:
	n = g + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z == 0 {
		goto y
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn10247(m, b+48, n, h, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 == 0 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	bX = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	u = b + 72
	j = b + 152
	bb = m.G0
	d = bb - 112
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(v) < uint32(h) {
		goto A
	}
	o = h
B:
	aa = 1
	ab = 0
	w = n
	x = h
	y = ab
	z = ab
	A = aa
C:
	if x != 0 {
		goto D
	}
	ac = o - z
	if uint32(o) < uint32(ac) {
		goto E
	}
	ad = ac
F:
	ah = ad
	ai = A
G:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ai
	aM = 32
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(4743))<<(uint(aM)%64) | base.I64_extend_i32_u(d+96)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4744))<<(uint(aM)%64) | base.I64_extend_i32_u(j)
	Fn8591(m, d+12, 16778238, d+24)
	a = m.M
	C = Fn12722(m, 72)
	a = m.M
	if C == 0 {
		goto H
	}
	aj = d + 96
	Fn10559(m, aj, l2)
	a = m.M
	ak = d + 24
	Fn10560(m, ak, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bZ
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bd
	al = -1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = al
	base.MemoryCopy(m, C, ak, int32(72))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	switch be + al {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
c:
	m.G0 = d + 112
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi
	D = b + 72 | 4
	b0 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b1
	bj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bj
	am = b + 96
	b2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
K:
	if i == -2 {
		goto L
	}
	if 4294967293 < uint32(i+-1) {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	goto a
o:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bW
	goto g
p:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	t = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t + aY*72
	Fn10246(m, b+8|4, b+192)
	a = m.M
	V = P
	goto q
h:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(X)
	goto i
t:
	if W&255 != 0 {
		goto i
	}
	X = 0
	goto h
u:
	Y = 16
	goto v
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = a7
	goto x
d:
	Fn2144(m, g)
	a = m.M
	goto a
j:
	if i == -2 {
		goto M
	}
	if 4294967293 < uint32(i+-1) {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	goto a
z:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+13)) = uint8(bx)
	cd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+16)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	aB = 8
	Fn10249(m, l0, Z+aB, b+aB, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = by | bz<<16
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cc
	l = b + 56
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O < 0 {
		goto N
	}
	aC = 3
O:
	switch aC {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + -1
	if aE != 1 {
		goto b
	}
	Fn9646(m, b+60)
	a = m.M
b:
	goto j
y:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(bk)
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(an)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(bm)
	Fn9638(m, b+8, b+192, n, h)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bn == -1 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	ao = 112
	E = b + ao
	k = b + 152
	bp = m.G0
	e = bp - ao
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(F) < uint32(h) {
		goto T
	}
	p = h
U:
	ap = 1
	aq = 0
	G = n
	H = h
	I = aq
	J = aq
	K = ap
V:
	if H != 0 {
		goto W
	}
	ar = p - J
	if uint32(p) < uint32(ar) {
		goto X
	}
	as = ar
Y:
	aw = as
	ax = K
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ax
	aN = 32
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_u(int32(4743))<<(uint(aN)%64) | base.I64_extend_i32_u(e+96)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4744))<<(uint(aN)%64) | base.I64_extend_i32_u(k)
	Fn8591(m, e+12, 16778238, e+24)
	a = m.M
	N = Fn12722(m, 72)
	a = m.M
	if N == 0 {
		goto aa
	}
	ay = e + 96
	Fn10559(m, ay, l2)
	a = m.M
	az = e + 24
	Fn10560(m, az, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = b6
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = br
	aA = -1
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aA
	base.MemoryCopy(m, N, az, int32(72))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967296
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	switch bs + aA {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
e:
	m.G0 = e + 112
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	q = b + 120
	b8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cb
	goto K
A:
	o = v
	goto B
ad:
	ah = o + aa - B
	ai = ag
	goto G
D:
	ae = y + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bc = base.B2i32(af == 10)
	if af == 10 {
		goto ae
	}
	B = z
af:
	ag = A + bc
	if y != v {
		w = w + 1
		x = x + -1
		y = ae
		z = B
		A = ag
		goto C
	}
	goto ad
E:
	ad = 0
	goto F
ae:
	B = ae
	goto af
k:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn12725(m, bh)
	a = m.M
	goto c
H:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bg != 0 {
		goto k
	}
	goto c
I:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf == 0 {
		goto c
	}
	goto k
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	goto j
T:
	p = F
	goto U
ag:
	aw = p + ap - L
	ax = av
	goto Z
W:
	at = I + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bq = base.B2i32(au == 10)
	if au == 10 {
		goto ah
	}
	L = J
ai:
	av = K + bq
	if I != F {
		G = G + 1
		H = H + -1
		I = at
		J = L
		K = av
		goto V
	}
	goto ag
X:
	as = 0
	goto Y
ah:
	L = at
	goto ai
l:
	bv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn12725(m, bv)
	a = m.M
	goto e
aa:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bu != 0 {
		goto l
	}
	goto e
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bt == 0 {
		goto e
	}
	goto l
R:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + -1
	if aG != 1 {
		goto b
	}
	Fn9647(m, b+60)
	a = m.M
	goto b
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bB < 1 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn12725(m, bC)
	a = m.M
	goto b
P:
	if O == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn12725(m, bA)
	a = m.M
	goto b
N:
	aC = O ^ -2147483648
	goto O
M:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI == 0 {
		goto d
	}
	goto a
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bn, b, at, au, bo, av, v, aw, ax, bp, I, ay, az, s, J, aA int32
	var K, g, k, t, bq, aB, L, br, aC, bs, e, f, n, aD, bt, bu int32
	var aE, h, i, j, q, aF, aG, N, aH, aI, aJ, aK, aL, aM, aN, bv int32
	var aO, aP, aQ, aR, O, l, aS, bw, bx, w, u, by, bz, bA, P, Q int32
	var bB, bC, bD, R, c, aT, aU, bE, bF, x, bG, y, z, S, aV, o int32
	var aW, bH, T, U, V, W, aX, X, aY, aZ, bI, a0, bJ, bK, a1, a2 int32
	var A, a3, Y, bL, Z, d, a4, a5, bM, bN, B, bO, C, D, aa, a6 int32
	var p, a7, bP, ab, ac, ad, ae, a8, af, a9, ba, bQ int32
	var bR, bb, ag, bc, ah, ai, E, aj, bd, F, r, bS, ak, bT, G, bU int64
	var bV, bW, bX, bY, bZ, be, bf, H, al, bg, b0, b1, b2, b3, b4, b5 int64
	var bh, b6, am, b7, bi, b8, bj, an, ao, ap, bk, aq, ar, bl, as, bm float64
	var b9 float64
	_, _ = bI, bQ
	bn = m.G0
	b = bn - 112
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at < 0 {
		goto t
	}
	au = 3
u:
	switch au + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
	}
l:
	Z = Fn12723(m, 72)
	a = m.M
	if Z == 0 {
		goto A
	}
	d = b + 96
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a4 < 0 {
		goto B
	}
	a5 = 3
C:
	switch a5 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
a:
	ba = b + 24
	Fn10560(m, ba, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	bQ = 0
	b1 = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	base.MemoryCopy(m, Z, ba, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = b + 112
	return
A:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bj = float64(2)
	bg = base.I64_clz(H) + al + -64
	A = base.I32_wrap_i64(bg)
	if A&a2 != 0 {
		goto K
	}
	an = float64(1)
L:
	if uint32(A+1) < 3 {
		ar = an
		goto M
	}
	ao = bj
	ap = an
	a3 = A
N:
	bk = base.F64_mul(ao, ao)
	Y = base.I32_div_s(a3, int32(2))
	if Y&1 != 0 {
		goto O
	}
	aq = ap
P:
	if 2 < uint32(Y+1) {
		ao = bk
		ap = aq
		a3 = Y
		goto N
	}
	ar = aq
M:
	if A < 0 {
		goto Q
	}
	bl = ar
R:
	if 1024 < uint64(bg) {
		goto S
	}
	as = base.F64_mul(bl, base.F64_convert_i64_u(H))
T:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bL != 0 {
		goto U
	}
	bm = base.F64_neg(as)
V:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bm
	goto e
m:
	H = be
	al = base.I64_extend_i32_u(v)<<5 - bf
	goto h
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	be = base.I64_extend_i32_u(a1)
	bf = base.I64_extend_i32_u(base.I32_clz(a1))
	goto m
y:
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = b8
	goto e
X:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bJ != 0 {
		goto Y
	}
	bi = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bi
	goto e
z:
	if l2 != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 0
	K = s + J
	if J != 0 {
		goto aa
	}
	h = s
	i = aA
	j = 0
b:
	if h == K {
		w = i
		u = j
		goto i
	}
	q = K
ab:
	aF = -1
	aG = q + aF
	N = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if aF < N {
		O = aG
		l = N
		goto ac
	}
	aH = q + -2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aJ = base.I32_extend8_s(aI)
	if aJ < -64 {
		goto ad
	}
	aQ = aH
	aR = aI & 31
ae:
	O = aQ
	l = aR<<6 | N&63
ac:
	if uint32(l+-9) < 5 {
		goto f
	}
	if l == 32 {
		goto f
	}
	if uint32(l) < 133 {
		goto c
	}
	aS = int32(uint32(l) >> 8)
	switch aS + -22 {
	case 0:
		goto af
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto ag
	case 26:
		goto ah
	default:
	}
	if aS != 0 {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l&255)+uint32(_consts[144]))))
	if bx&1 == 0 {
		goto c
	}
f:
	if h != O {
		q = O
		goto ab
	}
	w = i
	u = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w - u
	*(*int32)(unsafe.Add(a, uint32(b))) = s + u
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10633(m, b+8, by, bz)
	a = m.M
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bA != 1 {
		goto ai
	}
	Fn10201(m, b+96, s, J)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == -1 {
		goto aj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10633(m, b+24, Q, bB)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bC == 0 {
		goto ak
	}
	if P != 0 {
		Fn12726(m, Q)
		a = m.M
	}
aj:
	R = Fn12723(m, 72)
	a = m.M
	if R != 0 {
		goto al
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch v {
	case 0:
		H = bb
		al = bb
		goto h
	case 1:
		goto W
	default:
	}
	ag = 0
	aw = av + -4
	ax = v << 2
	bp = *(*int32)(unsafe.Add(a, uint32(aw+ax)))
	bc = base.I64_extend_i32_u(base.I32_clz(bp))
	I = ax
	ah = ag
	ai = ag - bc
	E = ag
am:
	aj = 64 - E
	bd = (ai + -1) & 31
	F = bd + 1
	if uint64(aj) < uint64(F) {
		goto an
	}
	r = F
ao:
	ay = aw + I
	if E == 64 {
		ak = ah
		goto ap
	}
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	ak = int64(uint64(bS)>>(uint(F-r)%64)) | ah<<(uint(r)%64)
ap:
	if uint64(bd) < uint64(aj) {
		G = ak
		goto aq
	}
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	G = ak | base.I64_extend_i32_u(base.B2i32(bT<<(uint(r-F)%64) != 0))
aq:
	az = I + -4
	if az != 0 {
		I = az
		ah = G
		ai = ai - r
		E = r + E
		goto am
	}
	if v != 0 {
		be = G
		bf = bc
		goto m
	}
	H = G
	al = 0
	goto h
w:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_convert_i64_s(bR)
	goto e
v:
	if l2 == 0 {
		goto X
	}
	goto l
t:
	au = at ^ -2147483648
	goto u
an:
	r = aj
	goto ao
aa:
	g = s
	k = aA
ar:
	t = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if t <= -1 {
		goto as
	}
	e = g + 1
	f = t & 255
j:
	n = e - g + k
	if uint32(f+-9) < 5 {
		goto g
	}
	if f == 32 {
		goto g
	}
	if uint32(f) < 133 {
		h = e
		i = n
		j = k
		goto b
	}
	aD = int32(uint32(f) >> 8)
	switch aD + -22 {
	case 0:
		goto at
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		h = e
		i = n
		j = k
		goto b
	case 10:
		goto au
	case 26:
		goto av
	default:
	}
	if aD != 0 {
		h = e
		i = n
		j = k
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[144]))))
	if bt&1 == 0 {
		h = e
		i = n
		j = k
		goto b
	}
g:
	if e != K {
		g = e
		k = n
		goto ar
	}
	aE = 0
	w = aE
	u = aE
	goto i
as:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aB = bq & 63
	L = t & 31
	if !(4294967263 < uint32(t)) {
		e = g + 2
		f = L<<6 | aB
		goto j
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aC = aB<<6 | br&63
	if !(4294967280 <= uint32(t)) {
		e = g + 3
		f = aC | L<<12
		goto j
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	e = g + 4
	f = aC<<6 | bs&63 | L<<18&1835008
	goto j
au:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[144]))))
	if bu&2 == 0 {
		h = e
		i = n
		j = k
		goto b
	}
	goto g
av:
	if f != 12288 {
		h = e
		i = n
		j = k
		goto b
	}
	goto g
at:
	if f != 5760 {
		h = e
		i = n
		j = k
		goto b
	}
	goto g
aw:
	w = i - h + q
	u = j
	goto i
ad:
	aK = q + -3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aM = base.I32_extend8_s(aL)
	if aM < -64 {
		goto ax
	}
	aO = aK
	aP = aL & 15
ay:
	aQ = aO
	aR = aP<<6 | aJ&63
	goto ae
ax:
	aN = q + -4
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = aN
	aP = bv&7<<6 | aM&63
	goto ay
c:
	goto aw
ag:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l&255)+uint32(_consts[144]))))
	if bw&2 != 0 {
		goto f
	}
	goto c
ah:
	if l == 12288 {
		goto f
	}
	goto c
af:
	if l == 5760 {
		goto f
	}
	goto c
k:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
ai:
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	am = b6
	goto k
ak:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		am = bh
		goto k
	}
	Fn12726(m, Q)
	a = m.M
	am = bh
	goto k
al:
	c = b + 96
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aT < 0 {
		goto az
	}
	aU = 3
aA:
	switch aU {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	aZ = b + 24
	Fn10560(m, aZ, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	bI = 0
	bV = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	base.MemoryCopy(m, R, aZ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
aI:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	goto d
n:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn8633(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY + 1
	if aY < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	goto d
aG:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
	if 0 <= aX {
		goto aI
	}
	goto n
aF:
	aV = -1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bH != aV {
		goto aL
	}
	U = aW
	V = aV
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = b7
	goto d
aD:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 0 {
		goto aM
	}
	S = 4
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bU
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bE)
	goto d
az:
	aU = aT ^ -2147483648
	goto aA
aM:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = x << 2
	z = Fn12722(m, y)
	a = m.M
	if z == 0 {
		goto aK
	}
	if y == 0 {
		S = z
		goto p
	}
	base.MemoryCopy(m, z, bG, y)
	S = z
	goto p
aL:
	if o == 0 {
		U = 1
		V = 0
		goto o
	}
	T = Fn12722(m, o)
	a = m.M
	if T == 0 {
		goto aJ
	}
	if o == 0 {
		goto aN
	}
	base.MemoryCopy(m, T, aW, o)
aN:
	U = T
	V = o
	goto o
Y:
	bi = float64(1)
	goto Z
K:
	an = bj
	goto L
O:
	aq = base.F64_mul(bk, ap)
	goto P
Q:
	bl = base.F64_div(float64(1), ar)
	goto R
S:
	as = math.Float64frombits(uint64(0x7ff0000000000000))
	goto T
U:
	bm = as
	goto V
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8633(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8633(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a9 + 1
	if a9 < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	goto a
I:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a8 + 1
	if 0 <= a8 {
		goto aO
	}
	goto q
H:
	a6 = -1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bP != a6 {
		goto aR
	}
	ac = a7
	ad = a6
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = b9
	goto a
F:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 0 {
		goto aS
	}
	aa = 4
s:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b0
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bM)
	goto a
B:
	a5 = a4 ^ -2147483648
	goto C
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = B << 2
	D = Fn12722(m, C)
	a = m.M
	if D == 0 {
		goto aQ
	}
	if C == 0 {
		aa = D
		goto s
	}
	base.MemoryCopy(m, D, bO, C)
	aa = D
	goto s
aR:
	if p == 0 {
		ac = 1
		ad = 0
		goto r
	}
	ab = Fn12722(m, p)
	a = m.M
	if ab == 0 {
		goto aP
	}
	if p == 0 {
		goto aT
	}
	base.MemoryCopy(m, ab, a7, p)
aT:
	ac = ab
	ad = p
	goto r
}
func Fn10662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, j, C, n, o, D, E, g, F, p, G, q, r, H, I int32
	var e, s, d, J, h, k, c, i, l, K, L, N, O, P, Q, R int32
	var t, u, S, T, f, U, v, w int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, x, y, z int64
	var A, ai, aj, ak, al, am, an, ao, ap, aq int64
	B = m.G0
	b = B - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10592(m, b+40, C+8, l2, l3, l4)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == -1 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = j
a:
	m.G0 = b + 80
	return
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if q == 2 {
		goto g
	}
	r = q
h:
	if r&1 == 0 {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if H&255 == 0 {
		goto j
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10592(m, b+40, I+8, l2, l3, l4)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == -1 {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn10722(m, b+40, D, E, g, n, l2, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != -1 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto b
m:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if K != 2 {
		goto p
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(L)
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn10370(m, b+40, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 1 {
		goto q
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = al
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	if Q < R {
		goto r
	}
	Fn8601(m, e)
	a = m.M
	goto a
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto s
	}
	k = 1
c:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto n
	}
	if l3 == 0 {
		l = 1
		goto d
	}
	i = Fn12723(m, l3)
	a = m.M
	if i == 0 {
		goto m
	}
	if l3 == 0 {
		l = i
		goto d
	}
	base.MemoryCopy(m, i, l2, l3)
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483633
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	r = G
	goto h
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = Fn12723(m, d)
	a = m.M
	if h == 0 {
		goto o
	}
	if d == 0 {
		k = h
		goto c
	}
	base.MemoryCopy(m, h, J, d)
	k = h
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10722(m, b+40, S, T, f, e, l2, l3)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == -1 {
		goto t
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
}
func Fn10821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, F int64
	var bz, b, O, P, d, G, H, c, Q, I, bA, i, J, bB, bC, bD int32
	var R, S, k, bE, T, U, bF, V, bG, W, X, bH, Y, Z, aa, bI int32
	var u, ab, ac, ad, y, z, v, bJ, ae, bK, bL, af, l, bM, bN, bO int32
	var bP, n, ag, ah, bQ, bR, bS, bT, ai, bU, aj, e, bV, o, A, ak int32
	var h, al, am, an, bW, w, bX, ao, ap, p, bY, aq, ar, bZ, as, b0 int32
	var at, au, b1, av, K, aw, ax, b2, j, b3, b4, b5, ay, B, b6, b7 int32
	var b8, b9, q, az, aA, ca, cb, cc, cd, aB, ce, aC, f, cf, r, C int32
	var aD, aE, aF, aG, aH, aI, L, cg, ch, ci, aJ, aK, cj, x, ck, cl int32
	var cm, aL, D, cn, co, cp, cq, s, aM, aN, cr, cs, ct, cu, aO, cv int32
	var aP, g, cw, t, E, aQ, aR, aS, aT, aU int32
	_, _, _, _ = bH, b1, b3, ck
	N = 0
	bz = m.G0
	b = bz - 192
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O == P {
		F = N
		goto f
	}
	d = b + 152
	G = O
v:
	H = G + 76
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	c = *(*int32)(unsafe.Add(a, uint32(G+56)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	I = b + 44
	bA = m.G0
	i = bA - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if J == 20193232 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if bB&536870912 != 0 {
		goto c
	}
	bC = Fn2627(m, J, 20193232)
	a = m.M
	if bC != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	v = -1
g:
	m.G0 = i + 16
	if v < 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != 0 {
		goto y
	}
	ae = 0
z:
	h = ae
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if -1 < v {
		goto A
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
a:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	F = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 192
	return
B:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = N
	goto f
x:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	af = bL + 88
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bK
	if l == 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[114]))
	if bN == 2 {
		goto F
	}
	bO = 0
	bP = m.G0
	n = bP - 16
	m.G0 = n
	ag = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bO
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 191
	bQ = *(*int32)(unsafe.Add(a, _consts[114]))
	if bQ != 2 {
		goto G
	}
	Fn4273(m, ah)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ag
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bS == bR {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = n + 16
F:
	bT = *(*int32)(unsafe.Add(a, _consts[117]))
	if bM == bT {
		goto H
	}
	ai = 0
	bU = m.G0
	aj = 48
	e = bU - aj
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ai)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bV)
	Fn11411(m, e+36, e+47)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = aY
	m.G0 = e + aj
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	h = l
	goto h
c:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bD != 20225472 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if R != -1 {
		aa = R
		goto k
	}
I:
	S = Fn2165(m, c)
	a = m.M
	if S != -1 {
		aa = S
		goto k
	}
	k = Fn4125(m)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(k+4)))
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	if bE == T {
		goto J
	}
	Fn4105(m, k)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	v = -1
	goto g
k:
	bI = Fn1781(m, l2, c, aa, i+12)
	a = m.M
	if bI != -3 {
		goto K
	}
	y = 0
	z = -1
e:
	*(*int32)(unsafe.Add(a, uint32(I))) = y
	v = z
	goto g
J:
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if U != 20193232 {
		goto L
	}
	W = 17036955
	X = T
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	bH = Fn4103(m, X, W, i)
	a = m.M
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
L:
	bF = Fn2627(m, U, 20193232)
	a = m.M
	if bF != 0 {
		goto N
	}
	V = 17036996
O:
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	W = V
	X = bG
	goto M
N:
	V = 17036955
	goto O
K:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u == 0 {
		ab = 0
		y = ab
		z = ab
		goto e
	}
	ac = 1
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		y = u
		z = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	y = u
	z = ac
	goto e
y:
	ae = bJ
	goto z
H:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	o = b + 48
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11406(m, n+4)
	a = m.M
	goto j
Q:
	h = l
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ak)
	goto Q
l:
	if H != P {
		G = H
		goto v
	}
	goto D
A:
	if h == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
R:
	bW = m.G0
	w = bW - 16
	m.G0 = w
	bX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bX != 20225472 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ao != -1 {
		ax = ao
		goto m
	}
S:
	ap = Fn2165(m, c)
	a = m.M
	if ap != -1 {
		ax = ap
		goto m
	}
	p = Fn4125(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	if bY == aq {
		goto T
	}
	Fn4105(m, p)
	a = m.M
	j = -1
b:
	m.G0 = w + 16
	b3 = base.B2i32(-1 < j)
	if -1 < j {
		goto n
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = b5 + 88
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = b4
	if B == 0 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b7 = *(*int32)(unsafe.Add(a, _consts[114]))
	if b7 == 2 {
		goto V
	}
	b8 = 0
	b9 = m.G0
	q = b9 - 16
	m.G0 = q
	az = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = b8
	aA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 191
	ca = *(*int32)(unsafe.Add(a, _consts[114]))
	if ca != 2 {
		goto W
	}
	Fn4273(m, aA)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = az
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if cc == cb {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 16
V:
	cd = *(*int32)(unsafe.Add(a, _consts[117]))
	if b6 == cd {
		goto C
	}
	aB = 0
	ce = m.G0
	aC = 48
	f = ce - aC
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aB)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cf)
	Fn11411(m, f+36, f+47)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	m.G0 = f + aC
	bb = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	if -1 < j {
		goto X
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
m:
	b2 = Fn1813(m, l2, c, ax)
	a = m.M
	j = b2
	goto b
T:
	ar = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ar != 20193232 {
		goto Y
	}
	at = 17036955
	au = aq
Z:
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	b1 = Fn4103(m, au, at, w)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		j = -1
		goto b
	}
	K = -1
	aw = av + K
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		j = K
		goto b
	}
	Fn2144(m, p)
	a = m.M
	j = K
	goto b
Y:
	bZ = Fn2627(m, ar, 20193232)
	a = m.M
	if bZ != 0 {
		goto aa
	}
	as = 17036996
ab:
	b0 = *(*int32)(unsafe.Add(a, _consts[12]))
	at = as
	au = b0
	goto Z
aa:
	as = 17036955
	goto ab
U:
	r = b + 80
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto ac
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn11406(m, q+4)
	a = m.M
	goto o
ac:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aD)
	goto n
X:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ad:
	L = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if cg&32 != 0 {
		goto ae
	}
	if L == 20193232 {
		goto af
	}
	ch = Fn2627(m, L, 20193232)
	a = m.M
	if ch == 0 {
		goto ag
	}
af:
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ci, 16792923)
	a = m.M
	x = -1
q:
	ck = base.B2i32(-1 < x)
	if -1 < x {
		goto r
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = cm + 88
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl
	if D == 0 {
		goto ah
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	co = *(*int32)(unsafe.Add(a, _consts[114]))
	if co == 2 {
		goto ai
	}
	cp = 0
	cq = m.G0
	s = cq - 16
	m.G0 = s
	aM = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = cp
	aN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 191
	cr = *(*int32)(unsafe.Add(a, _consts[114]))
	if cr != 2 {
		goto aj
	}
	Fn4273(m, aN)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = aM
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if ct == cs {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = s + 16
ai:
	cu = *(*int32)(unsafe.Add(a, _consts[117]))
	if cn == cu {
		goto B
	}
	aO = 0
	cv = m.G0
	aP = 48
	g = cv - aP
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aO)
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cw)
	Fn11411(m, g+36, g+47)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bm
	m.G0 = g + aP
	bn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
r:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto t
	}
	Fn2144(m, h)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	if -1 < x {
		goto l
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	goto a
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
al:
	cj = Fn1792(m, l3, c, h)
	a = m.M
	x = cj
	goto q
ag:
	Fn4147(m, 16960634, 2799)
	a = m.M
	x = -1
	goto q
ah:
	t = b + 112
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11406(m, s+4)
	a = m.M
	goto s
am:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aQ)
	goto r
}
func Fn10889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, aC, b, aD, aE, r, aF, O, P, aG, aH, aI, aJ, aK, Q, i int32
	var aL, R, e, S, aM, aN, f, n, aO, aP, aQ, s, j, aR, c, t int32
	var o, T, U, u, v, w, x, y, V, W, X, Y, aS, z, Z, aa int32
	var ab, g, ac, A, aT, aU, aV, aW, aX, aY, B, aZ, ad, a0, ae, a1 int32
	var a2, a3, a4, C, k, a5, d, D, p, af, ag, E, F, G, H, I int32
	var ah, ai, aj, ak, a6, J, al, am, an, h, ao, K, a7, a8, a9, ba int32
	var bb, q, bc, bd, be, bf, ap, l, L, aq, ar, as, bg, bh, bi, at int32
	var au, av, aw, ax, ay int32
	var bj, bk, bl, bm, az, bn, bo, bp, bq, br, bs, bt, aA, bu, bv, bw int64
	var bx, by, bz, bA, aB, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	N = 0
	aC = m.G0
	b = aC - 208
	m.G0 = b
	Fn10910(m, b+152, l2, l3, N)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch aD + 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	az = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	O = base.I32_wrap_i64(az)
	if O == -1 {
		goto f
	}
	P = O
n:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+25)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aH)
	bn = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	bp = *(*int64)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
a:
	m.G0 = b + 208
	return
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aL {
	default:
	case 1:
		goto o
	case 2:
		R = Q
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i == -2 {
		goto p
	}
	S = 0
q:
	if i == -2 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = aM
s:
	n = e + S
	if l1 == 0 {
		goto t
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	Fn10247(m, b+48, n, f, aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	bs = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	s = b + 72
	j = b + 152
	aR = m.G0
	c = aR - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(t) < uint32(f) {
		goto v
	}
	o = f
w:
	T = 1
	U = 0
	u = n
	v = f
	w = U
	x = U
	y = T
x:
	if v != 0 {
		goto y
	}
	V = o - x
	if uint32(o) < uint32(V) {
		goto z
	}
	W = V
A:
	aa = W
	ab = y
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	aA = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4743))<<(uint(aA)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(4744))<<(uint(aA)%64) | base.I64_extend_i32_u(j)
	Fn8591(m, c+12, 16778238, c+32)
	a = m.M
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	A = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	bu = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bu
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967296
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	switch aU + A {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
c:
	m.G0 = c + 48
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	B = b + 72 | 4
	bv = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bw
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aZ
	ad = b + 96
	bx = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
G:
	if i == -2 {
		goto H
	}
	if 4294967293 < uint32(i+-1) {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
l:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = br
	goto f
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r + aE*72
	Fn10246(m, b+8|4, b+192)
	a = m.M
	P = N
	goto n
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(R)
	goto h
o:
	if Q&255 != 0 {
		goto h
	}
	R = 0
	goto g
p:
	S = 16
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = aN
	goto s
d:
	Fn2144(m, e)
	a = m.M
	goto a
i:
	if i == -2 {
		goto I
	}
	if 4294967293 < uint32(i+-1) {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
u:
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(bd)
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+16)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	ap = 8
	Fn10249(m, l0, l1+ap, b+ap, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = be | bf<<16
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bH
	l = b + 56
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L < 0 {
		goto J
	}
	aq = 3
K:
	switch aq {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + -1
	if as != 1 {
		goto b
	}
	Fn9646(m, b+60)
	a = m.M
b:
	goto i
t:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(a0)
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(ae)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+195)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(a2)
	Fn9638(m, b+8, b+192, n, f)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 == -1 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a4
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	C = b + 112
	k = b + 152
	a5 = m.G0
	d = a5 - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(D) < uint32(f) {
		goto P
	}
	p = f
Q:
	af = 1
	ag = 0
	E = n
	F = f
	G = ag
	H = ag
	I = af
R:
	if F != 0 {
		goto S
	}
	ah = p - H
	if uint32(p) < uint32(ah) {
		goto T
	}
	ai = ah
U:
	am = ai
	an = I
V:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	aB = 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(4743))<<(uint(aB)%64) | base.I64_extend_i32_u(d+24)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_u(int32(4744))<<(uint(aB)%64) | base.I64_extend_i32_u(k)
	Fn8591(m, d+12, 16778238, d+32)
	a = m.M
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	K = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	bB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = bB
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967296
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	switch a8 + K {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
e:
	m.G0 = d + 48
	bC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	q = b + 120
	bD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bG
	goto G
v:
	o = t
	goto w
aa:
	aa = o + T - z
	ab = Z
	goto B
y:
	X = w + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aS = base.B2i32(Y == 10)
	if Y == 10 {
		goto ab
	}
	z = x
ac:
	Z = y + aS
	if w != t {
		u = u + 1
		v = v + -1
		w = X
		x = z
		y = Z
		goto x
	}
	goto aa
z:
	W = 0
	goto A
ab:
	z = X
	goto ac
j:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn12725(m, aX)
	a = m.M
	goto c
C:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aW != 0 {
		goto j
	}
	goto c
E:
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV == 0 {
		goto c
	}
	goto j
O:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	goto i
P:
	p = D
	goto Q
ad:
	am = p + af - J
	an = al
	goto V
S:
	aj = G + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a6 = base.B2i32(ak == 10)
	if ak == 10 {
		goto ae
	}
	J = H
af:
	al = I + a6
	if G != D {
		E = E + 1
		F = F + -1
		G = aj
		H = J
		I = al
		goto R
	}
	goto ad
T:
	ai = 0
	goto U
ae:
	J = aj
	goto af
k:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn12725(m, bb)
	a = m.M
	goto e
W:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ba != 0 {
		goto k
	}
	goto e
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9 == 0 {
		goto e
	}
	goto k
N:
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto b
	}
	Fn9647(m, b+60)
	a = m.M
	goto b
M:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bh < 1 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn12725(m, bi)
	a = m.M
	goto b
L:
	if L == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn12725(m, bg)
	a = m.M
	goto b
J:
	aq = L ^ -2147483648
	goto K
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		goto d
	}
	goto a
H:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, x, aM, V, G, W, aN, X, Y, Z, aO, aa, H, e, I, J int32
	var ab, aP, aQ, ac, ad, ae, K, y, z, A, af, aR, aS, ag, ah, ai int32
	var aj, aT, aU, ak, L, aV, al, aW, am, w, an, c, ao, b, N, ap int32
	var B, t, aX, aY, aq, q, ar, aZ, a0, a1, f, as, O, a2, a3, a4 int32
	var g, P, Q, R, at, au, av, aw, a5, h, a6, i, a7, j, a8, k int32
	var ax, u, d, S, v, a9, ba, ay, T, C, U, bb, bc, bd, l, be int32
	var n, az, aA, bf, o, bg, p, aB, D, E, r, s int32
	var bh, bi, aC, aD, aE, aF, aG, aH, bj, bk, aI, aJ, aK, aL int64
	F = 0
	if uint32(l4) < 16 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aM == 0 {
		goto l
	}
	if l6 != 0 {
		goto m
	}
n:
	r = 0
	s = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	return
b:
	r = E
	s = 0
	goto a
m:
	if uint32(l4) < uint32(l6) {
		E = F
		goto b
	}
	ax = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 0
o:
	S = l6 + ax + d
	if uint32(l4) <= uint32(S) {
		goto p
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(l3+S))))
	if int64(uint64(bj)>>(uint(bk)%64))&1 == 0 {
		aB = l6
		goto c
	}
	if uint32(l6) <= uint32(u) {
		goto q
	}
	v = u
r:
	if uint32(l4) <= uint32(d+v) {
		goto s
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+v))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d+v))))
	if a9 != ba {
		goto t
	}
	ay = v + 1
	if l6 != ay {
		v = ay
		goto r
	}
q:
	T = u
u:
	if T != 0 {
		goto v
	}
	r = d
	s = 1
	goto a
l:
	if l6 == 0 {
		goto n
	}
	if uint32(l4) < uint32(l6) {
		E = F
		goto b
	}
	am = l6 - x
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	an = 0
	c = an
	ao = l6
	b = an
w:
	N = l6 + -1 + b
	if uint32(l4) <= uint32(N) {
		goto x
	}
	ap = 0
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(l3+N))))
	if int64(uint64(bh)>>(uint(bi)%64))&1 == 0 {
		R = ao
		at = ap
		goto y
	}
	if uint32(c) < uint32(w) {
		goto z
	}
	B = c
A:
	if uint32(l6) <= uint32(B) {
		goto B
	}
	t = B
C:
	if uint32(l4) <= uint32(b+t) {
		goto D
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l5+t))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b+t))))
	if aX != aY {
		goto E
	}
	aq = t + 1
	if l6 != aq {
		t = aq
		goto C
	}
B:
	if uint32(w) <= uint32(c) {
		goto d
	}
	q = w
F:
	if uint32(l6) <= uint32(q) {
		goto G
	}
	ar = b + q
	if uint32(l4) <= uint32(ar) {
		goto H
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5+q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b+q))))
	if aZ == a0 {
		goto I
	}
	P = x
	Q = am
e:
	R = P + b
	at = Q
y:
	au = R + l6
	if uint32(au) <= uint32(l4) {
		c = at
		ao = au
		b = R
		goto w
	}
	r = b
	s = ap
	goto a
k:
	if uint32(l4) < uint32(l6) {
		E = F
		goto b
	}
	if l6 != 0 {
		goto J
	}
	Z = 0
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	H = Z
	e = l3
L:
	if aa != H {
		goto f
	}
	if uint32(l6) < 4 {
		y = e
		z = l5
		A = l6
		goto g
	}
	I = e
	J = l5
	ab = l6
M:
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if aP == aQ {
		goto N
	}
	L = 0
h:
	if L == 0 {
		goto f
	}
	r = e - l3
	s = 1
	goto a
J:
	V = 0
	G = l3
O:
	W = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	X = V<<(uint(W)%32) + aN
	Y = G + W
	if uint32(Y) < uint32(l3+l6) {
		V = X
		G = Y
		goto O
	}
	Z = X
	goto K
f:
	if uint32(l3+l4-l6) <= uint32(e) {
		E = aa
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+l6))))
	H = (H-aO*aV)<<(uint(al)%32) + aW
	e = e + al
	goto L
g:
	af = 1
	if uint32(A) <= uint32(af) {
		ah = y
		ai = z
		aj = A
		goto i
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aR == aS {
		goto P
	}
	L = 0
	goto h
Q:
	y = ae
	z = ad
	A = K
	goto g
N:
	ac = 4
	ad = J + ac
	ae = I + ac
	K = ab + -4
	if 3 < uint32(K) {
		I = ae
		J = ad
		ab = K
		goto M
	}
	goto Q
i:
	if aj == 0 {
		ak = af
		goto R
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = base.B2i32(aT == aU)
R:
	L = ak
	goto h
P:
	ag = 2
	ah = y + ag
	ai = z + ag
	aj = A + -2
	goto i
x:
	a8 = m.G0
	k = a8 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	aH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aH | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aH | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19761360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a7 = m.G0
	j = a7 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	aG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aG | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aG | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19761424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a6 = m.G0
	i = a6 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	aF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aF | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aF | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19761392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	av = b + B
	if uint32(av) < uint32(l4) {
		goto U
	}
	aw = av
V:
	a5 = m.G0
	h = a5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	aE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aE | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19761376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto T
E:
	P = t + (1 - w)
	Q = 0
	goto e
z:
	B = w
	goto A
d:
	if uint32(l6) <= uint32(c) {
		goto S
	}
	O = b + c
	if uint32(l4) <= uint32(O) {
		goto W
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+c))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+O))))
	if a2 != a3 {
		P = x
		Q = am
		goto e
	}
	r = b
	s = 1
	goto a
I:
	as = q + -1
	if uint32(c) < uint32(as) {
		q = as
		goto F
	}
	goto d
H:
	a1 = m.G0
	f = a1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	aC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aC | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19761408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a4 = m.G0
	g = a4 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	aD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aD | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aD | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19761440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aw = l4
	goto V
j:
	if uint32(D+l6) <= uint32(l4) {
		d = D
		goto o
	}
	r = D
	s = 0
	goto a
c:
	D = aB + d
	goto j
X:
	bg = m.G0
	p = bg - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	aL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aL | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aL | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19761312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	D = d + (1 - u) + v
	goto j
s:
	az = u + d
	if uint32(az) < uint32(l4) {
		goto Y
	}
	aA = az
Z:
	bf = m.G0
	o = bf - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aA
	aK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aK | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aK | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19761296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	be = m.G0
	n = be - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	aJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aJ | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aJ | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19761280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bd = m.G0
	l = bd - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	aI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aI | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aI | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19761328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aB = x
	goto c
v:
	C = T + -1
	if uint32(l6) <= uint32(u+ax) {
		goto X
	}
	U = C + d
	if uint32(l4) <= uint32(U) {
		goto aa
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l5+C))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l3+U))))
	if bb == bc {
		T = C
		goto u
	}
	goto ab
Y:
	aA = l4
	goto Z
}
func Fn11195(m *base.Module, l0 int32, l1 int64) {
	f := m.M
	var a, l, b, d, n, c, o, p, q, r, s, t, g, e, u, v int64
	var w, x, y, z, A, B, h, C, D, E, F, G, H, I, J, i int64
	var K, L, N, O, P, Q, R, S, j, T, U, V, W, X, Y, Z int64
	var aa, k, ab, ac, ad, ae, af, ag, ah, ai int64
	a = 32
	l = int64(uint64(l1) >> (uint(a) % 64))
	b = 3193202383
	d = 4294967295
	n = l1 & d
	c = 887688300
	o = l*b ^ n*c ^ base.I64_rotl(l*c^n*b, a)
	p = int64(uint64(o) >> (uint(a) % 64))
	q = o & d
	r = p*b ^ q*c ^ base.I64_rotl(p*c^q*b, a)
	s = int64(uint64(r) >> (uint(a) % 64))
	t = r & d
	g = s*b ^ t*c ^ base.I64_rotl(s*c^t*b, a)
	e = -9223372034707292159
	*(*int64)(unsafe.Add(f, uint32(l0))) = g | e
	u = int64(uint64(g) >> (uint(a) % 64))
	v = g & d
	w = u*b ^ v*c ^ base.I64_rotl(u*c^v*b, a)
	x = int64(uint64(w) >> (uint(a) % 64))
	y = w & d
	z = x*b ^ y*c ^ base.I64_rotl(x*c^y*b, a)
	A = int64(uint64(z) >> (uint(a) % 64))
	B = z & d
	h = A*b ^ B*c ^ base.I64_rotl(A*c^B*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+8)) = h | e
	C = int64(uint64(h) >> (uint(a) % 64))
	D = h & d
	E = C*b ^ D*c ^ base.I64_rotl(C*c^D*b, a)
	F = int64(uint64(E) >> (uint(a) % 64))
	G = E & d
	H = F*b ^ G*c ^ base.I64_rotl(F*c^G*b, a)
	I = int64(uint64(H) >> (uint(a) % 64))
	J = H & d
	i = I*b ^ J*c ^ base.I64_rotl(I*c^J*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+16)) = i | e
	K = int64(uint64(i) >> (uint(a) % 64))
	L = i & d
	N = K*b ^ L*c ^ base.I64_rotl(K*c^L*b, a)
	O = int64(uint64(N) >> (uint(a) % 64))
	P = N & d
	Q = O*b ^ P*c ^ base.I64_rotl(O*c^P*b, a)
	R = int64(uint64(Q) >> (uint(a) % 64))
	S = Q & d
	j = R*b ^ S*c ^ base.I64_rotl(R*c^S*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+24)) = j | e
	T = int64(uint64(j) >> (uint(a) % 64))
	U = j & d
	V = T*b ^ U*c ^ base.I64_rotl(T*c^U*b, a)
	W = int64(uint64(V) >> (uint(a) % 64))
	X = V & d
	Y = W*b ^ X*c ^ base.I64_rotl(W*c^X*b, a)
	Z = int64(uint64(Y) >> (uint(a) % 64))
	aa = Y & d
	k = Z*b ^ aa*c ^ base.I64_rotl(Z*c^aa*b, a)
	*(*int64)(unsafe.Add(f, uint32(l0)+32)) = k | e
	ab = int64(uint64(k) >> (uint(a) % 64))
	ac = k & d
	ad = ab*b ^ ac*c ^ base.I64_rotl(ab*c^ac*b, a)
	ae = int64(uint64(ad) >> (uint(a) % 64))
	af = ad & d
	ag = ae*b ^ af*c ^ base.I64_rotl(ae*c^af*b, a)
	ah = int64(uint64(ag) >> (uint(a) % 64))
	ai = ag & d
	*(*int64)(unsafe.Add(f, uint32(l0)+40)) = ah*b ^ ai*c ^ base.I64_rotl(ah*c^ai*b, a) | e
	return
}
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, f, n, o, ar, p, q, D, r, s, d, c, X, i, E int32
	var F, Y, Z, aa, g, ab, j, as, e, t, G, u, v, H, ac, ad int32
	var at, w, x, I, J, K, L, ae, af, k, y, N, au, ag, ah, ai int32
	var aj, ak, al, h, av, l, aw, ax, am, ay, z, az, an, ao, aA, aB int32
	var O, P, Q, R, ap, S, T, U, V, A, aC, B, C, W, aD int32
	var aE, aF, aG, aH, aI int64
	_ = at
	aq = m.G0
	b = aq - 48
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if n != 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto l
	}
	D = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
a:
	m.G0 = b + 48
	return
k:
	switch f {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	if n == 0 {
		goto e
	}
o:
	Z = b + 12
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = m.G0
	e = as - 16
	m.G0 = e
	if uint32(j) <= uint32(g) {
		goto p
	}
	t = j << 2
	G = Fn12722(m, t)
	a = m.M
	if G == 0 {
		goto q
	}
	if t == 0 {
		goto r
	}
	base.MemoryCopy(m, G, ab, t)
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	Fn11378(m, Z, e+4, aa, g)
	a = m.M
s:
	m.G0 = e + 16
	aE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ad)
	goto a
v:
	Fn8571(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o << 2
	q = Fn12723(m, p)
	a = m.M
	if q == 0 {
		goto v
	}
	if p == 0 {
		D = q
		goto d
	}
	base.MemoryCopy(m, q, ar, p)
	D = q
	goto d
m:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		goto w
	}
	W = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	aD = 2 - n
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aD)
	goto a
x:
	Fn8571(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(T)
	goto a
z:
	if uint32(L) < 4 {
		S = L
		T = J
		U = K
		V = 0
		goto b
	}
	Fn12726(m, K)
	a = m.M
	ap = 0
	S = ap
	T = J
	U = 4
	V = ap
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Q)
	goto a
g:
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
B:
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aI = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	Fn11379(m, b+24, s, d)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if an != 0 {
		goto C
	}
	ao = 1
D:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = aA
	P = an
	Q = ao
	R = aB
	goto c
E:
	al = 0
	goto g
F:
	k = b + 36
	if c != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 17179869184
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	aH = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn11379(m, b+24, s, d)
	a = m.M
	ag = 4
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ag) <= uint32(aj) {
		goto I
	}
	O = ah
	P = 0
	Q = ai
	R = aj
	goto c
J:
	if d != 0 {
		goto K
	}
	I = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn11379(m, b+36, r, c)
	a = m.M
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == J {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae != 0 {
		goto L
	}
	af = 1
M:
	S = L
	T = af
	U = K
	V = ae
	goto b
i:
	at = 0
	aF = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto a
N:
	switch f {
	default:
		al = 2
		goto g
	case 1:
		goto F
	case 2:
		goto E
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == c {
		goto O
	}
	Y = base.B2i32(uint32(c) < uint32(d)) - base.B2i32(uint32(d) < uint32(c))
P:
	switch Y & 255 {
	case 0:
		goto i
	case 1:
		goto J
	default:
		goto N
	}
n:
	if n == 0 {
		goto o
	}
	goto e
O:
	X = -4
	i = d << 2
Q:
	if i == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+X+i)))
	F = *(*int32)(unsafe.Add(a, uint32(r+X+i)))
	if E == F {
		i = i + -4
		goto Q
	}
	Y = base.B2i32(uint32(F) < uint32(E)) - base.B2i32(uint32(E) < uint32(F))
	goto P
R:
	Fn8633(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8633(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if g != 0 {
		goto S
	}
	H = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	Fn11378(m, Z, e+4, ab, j)
	a = m.M
	goto s
S:
	u = g << 2
	v = Fn12722(m, u)
	a = m.M
	if v == 0 {
		goto R
	}
	if u == 0 {
		H = v
		goto j
	}
	base.MemoryCopy(m, v, aa, u)
	H = v
	goto j
t:
	ad = f
	goto u
K:
	w = d << 2
	x = Fn12723(m, w)
	a = m.M
	if x == 0 {
		goto y
	}
	if w == 0 {
		I = x
		goto h
	}
	base.MemoryCopy(m, x, s, w)
	I = x
	goto h
L:
	af = f
	goto M
G:
	y = c << 2
	N = Fn12722(m, y)
	a = m.M
	if N == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	if y == 0 {
		goto U
	}
	base.MemoryCopy(m, N, r, y)
U:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	goto H
T:
	Fn8633(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn12726(m, ah)
	a = m.M
	ak = 0
	O = ag
	P = ak
	Q = ai
	R = ak
	goto c
A:
	h = c << 2
	av = m.G0
	l = av - 16
	m.G0 = l
	if 4 <= uint32(h) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aw = Fn12730(m, l+12, 4, h)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aw != 0 {
		goto W
	}
	am = ax
X:
	z = am
Y:
	m.G0 = l + 16
	if z == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if h == 0 {
		goto Z
	}
	base.MemoryCopy(m, z, r, h)
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	goto B
V:
	ay = Fn12722(m, h)
	a = m.M
	z = ay
	goto Y
W:
	am = 0
	goto X
C:
	ao = al
	goto D
aa:
	Fn8571(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = A << 2
	C = Fn12723(m, B)
	a = m.M
	if C == 0 {
		goto aa
	}
	if B == 0 {
		W = C
		goto f
	}
	base.MemoryCopy(m, C, aC, B)
	W = C
	goto f
}
func Fn11644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, an, b, ao, G, r, H, I, J, K, s, L, ap, N, O, P int32
	var d, e, Q, t, f, c, aq, u, R, v, S, T, w, h, U, V int32
	var x, W, y, X, z, Y, j, A, Z, aa, B, C, ab, ac, D, ad int32
	var k, ar, l, ae, as, at, af, ag, E, i, n, ah, g, au, o, F int32
	var p, av, ai, aj, q, ak, aw, ax, al int32
	var ay, az, aA, aB, aC, aD int64
	am = 0
	an = m.G0
	b = an - 464
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1073741824100
	*(*int64)(unsafe.Add(a, uint32(b))) = 42949672970
	Fn11605(m, b+20, b, l1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = 4
	I = G << (uint(H) % 32)
	J = I + -16
	K = (int32(uint32(J)>>(uint(H)%32)) + 1) & 7
	if K == 0 {
		P = r
		goto f
	}
	s = r
	L = K << 4
g:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(s+12))) = uint8(ap)
	N = s + 16
	O = L + -16
	if O != 0 {
		s = N
		L = O
		goto g
	}
	P = N
f:
	if uint32(J) < 112 {
		goto a
	}
	d = P
h:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d+124))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+108))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+92))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+76))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+60))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(e)
	Q = d + 128
	if Q != r+I {
		d = Q
		goto h
	}
a:
	Fn11607(m, b+20, 1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == -1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn11610(m, b+64, f, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == -1 {
		goto j
	}
	if c != 0 {
		goto k
	}
	k = 0
b:
	Fn11624(m, b+32, b+64, k)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ar != 2 {
		goto l
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	if c == 0 {
		goto m
	}
	l = f
	ae = c
n:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if as != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l+4)))
		Fn12726(m, at)
		a = m.M
	}
	af = ae + -1
	if af != 0 {
		l = l + 16
		ae = af
		goto n
	}
m:
	if t != 0 {
		goto d
	}
c:
	m.G0 = b + 464
	return
o:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8571(m, 4, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	goto c
d:
	Fn12726(m, f)
	a = m.M
	goto c
l:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	if c == 0 {
		goto q
	}
	ag = c << 4
	E = Fn12723(m, ag)
	a = m.M
	if E == 0 {
		goto p
	}
	i = f
	n = 0
	ah = c
r:
	if c<<4 == n {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g != 0 {
		goto t
	}
	F = 1
e:
	p = E + n
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	*(*uint8)(unsafe.Add(a, uint32(p+12))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(p+8))) = g
	*(*int32)(unsafe.Add(a, uint32(p+4))) = F
	ai = 16
	aj = ah + -1
	if aj != 0 {
		i = i + ai
		n = n + ai
		ah = aj
		goto r
	}
s:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	q = f
	ak = c
u:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
		Fn12726(m, ax)
		a = m.M
	}
	al = ak + -1
	if al != 0 {
		q = q + 16
		ak = al
		goto u
	}
v:
	if t == 0 {
		goto c
	}
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if c == 1 {
		k = u
		goto b
	}
	R = 268435455
	v = c + R
	S = 3
	T = v & S
	if uint32(v&R+-1) < uint32(S) {
		Z = u
		aa = 0
		goto w
	}
	w = u
	h = f + 72
	U = 0
x:
	V = *(*int32)(unsafe.Add(a, uint32(h+-48)))
	if uint32(V) < uint32(w) {
		goto y
	}
	x = V
z:
	W = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	if uint32(W) < uint32(x) {
		goto A
	}
	y = W
B:
	X = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if uint32(X) < uint32(y) {
		goto C
	}
	z = X
D:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(Y) < uint32(z) {
		goto E
	}
	j = Y
F:
	A = U + 4
	if v&268435452 != A {
		w = j
		h = h + 64
		U = A
		goto x
	}
	if T == 0 {
		k = j
		goto b
	}
	Z = j
	aa = A
w:
	B = Z
	C = aa<<4 + f + 24
	ab = T
G:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ac) < uint32(B) {
		goto H
	}
	D = ac
I:
	ad = ab + -1
	if ad != 0 {
		B = D
		C = C + 16
		ab = ad
		goto G
	}
	k = D
	goto b
y:
	x = w
	goto z
A:
	y = x
	goto B
C:
	z = y
	goto D
E:
	j = z
	goto F
H:
	D = B
	goto I
q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 17179869184
	goto v
t:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = Fn12723(m, g)
	a = m.M
	if o == 0 {
		goto o
	}
	if g == 0 {
		F = o
		goto e
	}
	base.MemoryCopy(m, o, au, g)
	F = o
	goto e
}
func Fn11654(m *base.Module, l0 int32) {
	a := m.M
	var b, g, v, w, af, f, x, y, z, A, B, h, C, D, ag, i int32
	var E, ah, ai, aj, F, G, ak, j, H, al, am, k, I, an, ao, ap int32
	var c, l, J, K, aq, n, L, N, ar, as, o, O, at, au, av, P int32
	var aw, d, p, Q, R, S, q, T, U, ax, r, V, ay, az, aA, W int32
	var aB, e, s, X, Y, Z, t, aa, ab, aC, u, ac, aD, aE, aF, ad int32
	var aG, ae, aH int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11657(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == -1 {
		goto o
	}
	if 1114111 < uint32(g) {
		goto p
	}
	v = 2
q:
	switch v {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = af
	x = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1114111 < uint32(y) {
		goto v
	}
	z = 2
w:
	switch z {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == 0 {
		goto z
	}
	h = A
	C = B
A:
	Fn11655(m, h)
	a = m.M
	D = C + -1
	if D != 0 {
		h = h + 88
		C = D
		goto A
	}
z:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag == 0 {
		goto e
	}
	j = A
i:
	Fn12725(m, j)
	a = m.M
e:
	H = x + -1
	if H != 0 {
		f = f + 88
		x = H
		goto u
	}
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, am)
	a = m.M
	Fn12726(m, b)
	a = m.M
	return
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b+4+ae)))
	Fn12726(m, aH)
	a = m.M
	Fn12726(m, b)
	a = m.M
	return
a:
	Fn12726(m, b)
	a = m.M
	return
o:
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn11657(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == -1 {
		goto B
	}
	if 1114111 < uint32(p) {
		goto C
	}
	Q = 2
D:
	switch Q {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto E
	case 6:
		goto F
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == 0 {
		goto G
	}
	q = R
	T = S
H:
	Fn11655(m, q)
	a = m.M
	U = T + -1
	if U != 0 {
		q = q + 88
		T = U
		goto H
	}
G:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax == 0 {
		goto b
	}
	Fn12725(m, R)
	a = m.M
	Fn12725(m, d)
	a = m.M
f:
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn11657(m, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == -1 {
		goto I
	}
	if 1114111 < uint32(s) {
		goto J
	}
	X = 2
K:
	switch X {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z == 0 {
		goto N
	}
	t = Y
	aa = Z
O:
	Fn11655(m, t)
	a = m.M
	ab = aa + -1
	if ab != 0 {
		t = t + 88
		aa = ab
		goto O
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == 0 {
		goto c
	}
	Fn12725(m, Y)
	a = m.M
	Fn12725(m, e)
	a = m.M
g:
	goto a
s:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn11657(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == -1 {
		goto P
	}
	if 1114111 < uint32(l) {
		goto Q
	}
	J = 2
R:
	switch J {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto S
	case 6:
		goto T
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto U
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = aq
	L = K
V:
	Fn11655(m, n)
	a = m.M
	N = L + -1
	if N != 0 {
		n = n + 88
		L = N
		goto V
	}
U:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, as)
	a = m.M
	Fn12725(m, c)
	a = m.M
h:
	Fn12726(m, b)
	a = m.M
	return
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k < 0 {
		goto W
	}
	I = 2
X:
	switch I {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if k != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn12726(m, an)
		a = m.M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto a
	}
	ae = 16
	goto j
p:
	v = g + -1114112
	goto q
k:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4+G)))
	j = ak
	goto i
y:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn11656(m, F)
	a = m.M
	j = F
	goto i
x:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i < 0 {
		goto Z
	}
	E = 2
aa:
	switch E {
	case 0:
		goto e
	case 1:
		goto ab
	default:
	}
	if i == 0 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, ah)
	a = m.M
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ai == 0 {
		goto e
	}
	G = 16
	goto k
v:
	z = y + -1114112
	goto w
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj == 0 {
		goto e
	}
	G = 8
	goto k
Z:
	E = i ^ -2147483648
	goto aa
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap == 0 {
		goto a
	}
	ae = 8
	goto j
W:
	I = k ^ -2147483648
	goto X
l:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4+P)))
	Fn12725(m, aw)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto h
d:
	Fn12725(m, c)
	a = m.M
	goto h
P:
	Fn11658(m, c+4)
	a = m.M
	Fn11658(m, c+8)
	a = m.M
	goto d
T:
	Fn11654(m, c+4)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto h
S:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < 0 {
		goto ad
	}
	O = 2
ae:
	switch O {
	case 0:
		goto d
	case 1:
		goto af
	default:
	}
	if o == 0 {
		goto ag
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, at)
	a = m.M
ag:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au == 0 {
		goto d
	}
	P = 16
	goto l
Q:
	J = l + -1114112
	goto R
af:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 0 {
		goto d
	}
	P = 8
	goto l
ad:
	O = o ^ -2147483648
	goto ae
m:
	aB = *(*int32)(unsafe.Add(a, uint32(d+4+W)))
	Fn12725(m, aB)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto f
b:
	Fn12725(m, d)
	a = m.M
	goto f
B:
	Fn11658(m, d+4)
	a = m.M
	Fn11658(m, d+8)
	a = m.M
	goto b
F:
	Fn11654(m, d+4)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto f
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r < 0 {
		goto ah
	}
	V = 2
ai:
	switch V {
	case 0:
		goto b
	case 1:
		goto aj
	default:
	}
	if r == 0 {
		goto ak
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, ay)
	a = m.M
ak:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if az == 0 {
		goto b
	}
	W = 16
	goto m
C:
	Q = p + -1114112
	goto D
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aA == 0 {
		goto b
	}
	W = 8
	goto m
ah:
	V = r ^ -2147483648
	goto ai
n:
	aG = *(*int32)(unsafe.Add(a, uint32(e+4+ad)))
	Fn12725(m, aG)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto g
c:
	Fn12725(m, e)
	a = m.M
	goto g
I:
	Fn11658(m, e+4)
	a = m.M
	Fn11658(m, e+8)
	a = m.M
	goto c
M:
	Fn11654(m, e+4)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto g
L:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u < 0 {
		goto al
	}
	ac = 2
am:
	switch ac {
	case 0:
		goto c
	case 1:
		goto an
	default:
	}
	if u == 0 {
		goto ao
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, aD)
	a = m.M
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aE == 0 {
		goto c
	}
	ad = 16
	goto n
J:
	X = s + -1114112
	goto K
an:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF == 0 {
		goto c
	}
	ad = 8
	goto n
al:
	ac = u ^ -2147483648
	goto am
}
func Fn11655(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, p, c, q, r, s, t, u, d, v, w, K, e, x int32
	var L, N, O, y, z, P, f, A, Q, g, B, R, S, T, b, h int32
	var C, D, E, i, F, G, U, j, H, V, W, X, I, Y, J, Z int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114111 < uint32(l) {
		goto j
	}
	n = 2
k:
	switch n {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto l
	case 6:
		goto m
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto n
	}
	c = o
	q = p
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(r) {
		goto p
	}
	s = 2
q:
	switch s {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto t
	}
	d = t
	v = u
u:
	Fn11655(m, d)
	a = m.M
	w = v + -1
	if w != 0 {
		d = d + 88
		v = w
		goto u
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == 0 {
		goto c
	}
	f = t
e:
	Fn12725(m, f)
	a = m.M
c:
	A = q + -1
	if A != 0 {
		c = c + 88
		q = A
		goto o
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q == 0 {
		goto b
	}
	k = o
f:
	Fn12726(m, k)
	a = m.M
b:
	return
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4+J)))
	k = Z
	goto f
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn11657(m, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == -1 {
		goto v
	}
	if 1114111 < uint32(h) {
		goto w
	}
	C = 2
x:
	switch C {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto y
	case 6:
		goto z
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		goto A
	}
	i = D
	F = E
B:
	Fn11655(m, i)
	a = m.M
	G = F + -1
	if G != 0 {
		i = i + 88
		F = G
		goto B
	}
A:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto a
	}
	Fn12725(m, D)
	a = m.M
d:
	k = b
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g < 0 {
		goto C
	}
	B = 2
D:
	switch B {
	case 0:
		goto b
	case 1:
		goto E
	default:
	}
	if g != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, R)
		a = m.M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto b
	}
	J = 16
	goto g
j:
	n = l + -1114112
	goto k
h:
	P = *(*int32)(unsafe.Add(a, uint32(c+4+z)))
	f = P
	goto e
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn11656(m, y)
	a = m.M
	f = y
	goto e
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < 0 {
		goto F
	}
	x = 2
G:
	switch x {
	case 0:
		goto c
	case 1:
		goto H
	default:
	}
	if e == 0 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, L)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N == 0 {
		goto c
	}
	z = 16
	goto h
p:
	s = r + -1114112
	goto q
H:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto c
	}
	z = 8
	goto h
F:
	x = e ^ -2147483648
	goto G
E:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T == 0 {
		goto b
	}
	J = 8
	goto g
C:
	B = g ^ -2147483648
	goto D
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4+I)))
	Fn12725(m, Y)
	a = m.M
	goto d
a:
	goto d
v:
	Fn11658(m, b+4)
	a = m.M
	Fn11658(m, b+8)
	a = m.M
	goto a
z:
	Fn11654(m, b+4)
	a = m.M
	goto d
y:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j < 0 {
		goto J
	}
	H = 2
K:
	switch H {
	case 0:
		goto a
	case 1:
		goto L
	default:
	}
	if j == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, V)
	a = m.M
M:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto a
	}
	I = 16
	goto i
w:
	C = h + -1114112
	goto x
L:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto a
	}
	I = 8
	goto i
J:
	H = j ^ -2147483648
	goto K
}
func Fn11656(m *base.Module, l0 int32) {
	a := m.M
	var f, u, v, w, e, x, y, z, A, B, g, C, D, af, h, E int32
	var ag, ah, ai, F, G, aj, i, H, ak, j, I, al, am, an, b, k int32
	var J, K, ao, l, L, N, ap, aq, n, O, ar, as, at, P, au, c int32
	var o, Q, R, S, p, T, U, av, q, V, aw, ax, ay, W, az, d int32
	var r, X, Y, Z, s, aa, ab, aA, t, ac, aB, aC, aD, ad, aE, ae int32
	var aF int32
	Fn11657(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == -1 {
		goto o
	}
	if 1114111 < uint32(f) {
		goto p
	}
	u = 2
q:
	switch u {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto t
	}
	e = v
	x = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1114111 < uint32(y) {
		goto v
	}
	z = 2
w:
	switch z {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		goto z
	}
	g = A
	C = B
A:
	Fn11655(m, g)
	a = m.M
	D = C + -1
	if D != 0 {
		g = g + 88
		C = D
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af == 0 {
		goto e
	}
	i = A
i:
	Fn12725(m, i)
	a = m.M
e:
	H = x + -1
	if H != 0 {
		e = e + 88
		x = H
		goto u
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak == 0 {
		goto a
	}
	Fn12726(m, v)
	a = m.M
	return
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4+ae)))
	Fn12726(m, aF)
	a = m.M
	return
a:
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn11657(m, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == -1 {
		goto B
	}
	if 1114111 < uint32(o) {
		goto C
	}
	Q = 2
D:
	switch Q {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto E
	case 6:
		goto F
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto G
	}
	p = R
	T = S
H:
	Fn11655(m, p)
	a = m.M
	U = T + -1
	if U != 0 {
		p = p + 88
		T = U
		goto H
	}
G:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av == 0 {
		goto b
	}
	Fn12725(m, R)
	a = m.M
	Fn12725(m, c)
	a = m.M
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn11657(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == -1 {
		goto I
	}
	if 1114111 < uint32(r) {
		goto J
	}
	X = 2
K:
	switch X {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == 0 {
		goto N
	}
	s = Y
	aa = Z
O:
	Fn11655(m, s)
	a = m.M
	ab = aa + -1
	if ab != 0 {
		s = s + 88
		aa = ab
		goto O
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA == 0 {
		goto c
	}
	Fn12725(m, Y)
	a = m.M
	Fn12725(m, d)
	a = m.M
g:
	goto a
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn11657(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == -1 {
		goto P
	}
	if 1114111 < uint32(k) {
		goto Q
	}
	J = 2
R:
	switch J {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto S
	case 6:
		goto T
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = ao
	L = K
V:
	Fn11655(m, l)
	a = m.M
	N = L + -1
	if N != 0 {
		l = l + 88
		L = N
		goto V
	}
U:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, aq)
	a = m.M
	Fn12725(m, b)
	a = m.M
h:
	return
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j < 0 {
		goto W
	}
	I = 2
X:
	switch I {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if j != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, al)
		a = m.M
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto a
	}
	ae = 16
	goto j
p:
	u = f + -1114112
	goto q
k:
	aj = *(*int32)(unsafe.Add(a, uint32(e+4+G)))
	i = aj
	goto i
y:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn11656(m, F)
	a = m.M
	i = F
	goto i
x:
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h < 0 {
		goto Z
	}
	E = 2
aa:
	switch E {
	case 0:
		goto e
	case 1:
		goto ab
	default:
	}
	if h == 0 {
		goto ac
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, ag)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah == 0 {
		goto e
	}
	G = 16
	goto k
v:
	z = y + -1114112
	goto w
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto e
	}
	G = 8
	goto k
Z:
	E = h ^ -2147483648
	goto aa
Y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		goto a
	}
	ae = 8
	goto j
W:
	I = j ^ -2147483648
	goto X
l:
	au = *(*int32)(unsafe.Add(a, uint32(b+4+P)))
	Fn12725(m, au)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto h
d:
	Fn12725(m, b)
	a = m.M
	goto h
P:
	Fn11658(m, b+4)
	a = m.M
	Fn11658(m, b+8)
	a = m.M
	goto d
T:
	Fn11654(m, b+4)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto h
S:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n < 0 {
		goto ad
	}
	O = 2
ae:
	switch O {
	case 0:
		goto d
	case 1:
		goto af
	default:
	}
	if n == 0 {
		goto ag
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, ar)
	a = m.M
ag:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == 0 {
		goto d
	}
	P = 16
	goto l
Q:
	J = k + -1114112
	goto R
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at == 0 {
		goto d
	}
	P = 8
	goto l
ad:
	O = n ^ -2147483648
	goto ae
m:
	az = *(*int32)(unsafe.Add(a, uint32(c+4+W)))
	Fn12725(m, az)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto f
b:
	Fn12725(m, c)
	a = m.M
	goto f
B:
	Fn11658(m, c+4)
	a = m.M
	Fn11658(m, c+8)
	a = m.M
	goto b
F:
	Fn11654(m, c+4)
	a = m.M
	Fn12725(m, c)
	a = m.M
	goto f
E:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q < 0 {
		goto ah
	}
	V = 2
ai:
	switch V {
	case 0:
		goto b
	case 1:
		goto aj
	default:
	}
	if q == 0 {
		goto ak
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, aw)
	a = m.M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax == 0 {
		goto b
	}
	W = 16
	goto m
C:
	Q = o + -1114112
	goto D
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		goto b
	}
	W = 8
	goto m
ah:
	V = q ^ -2147483648
	goto ai
n:
	aE = *(*int32)(unsafe.Add(a, uint32(d+4+ad)))
	Fn12725(m, aE)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto g
c:
	Fn12725(m, d)
	a = m.M
	goto g
I:
	Fn11658(m, d+4)
	a = m.M
	Fn11658(m, d+8)
	a = m.M
	goto c
M:
	Fn11654(m, d+4)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto g
L:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t < 0 {
		goto al
	}
	ac = 2
am:
	switch ac {
	case 0:
		goto c
	case 1:
		goto an
	default:
	}
	if t == 0 {
		goto ao
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, aB)
	a = m.M
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aC == 0 {
		goto c
	}
	ad = 16
	goto n
J:
	X = r + -1114112
	goto K
an:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD == 0 {
		goto c
	}
	ad = 8
	goto n
al:
	ac = t ^ -2147483648
	goto am
}
func Fn11658(m *base.Module, l0 int32) {
	a := m.M
	var c, g, v, w, x, f, y, z, A, B, C, h, D, E, ag, i int32
	var F, ah, ai, aj, G, H, ak, j, I, al, k, J, am, an, ao, b int32
	var l, K, L, ap, n, N, O, aq, ar, o, P, as, at, au, Q, av int32
	var d, p, R, S, T, q, U, V, aw, r, W, ax, ay, az, X, aA int32
	var e, s, Y, Z, aa, t, ab, ac, aB, u, ad, aC, aD, aE, ae, aF int32
	var af, aG int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11657(m, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == -1 {
		goto o
	}
	if 1114111 < uint32(g) {
		goto p
	}
	v = 2
q:
	switch v {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto r
	case 6:
		goto s
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == 0 {
		goto t
	}
	f = w
	y = x
u:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1114111 < uint32(z) {
		goto v
	}
	A = 2
w:
	switch A {
	case 0, 1, 2, 3, 5:
		goto e
	case 4:
		goto x
	case 6:
		goto y
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == 0 {
		goto z
	}
	h = B
	D = C
A:
	Fn11655(m, h)
	a = m.M
	E = D + -1
	if E != 0 {
		h = h + 88
		D = E
		goto A
	}
z:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag == 0 {
		goto e
	}
	j = B
i:
	Fn12725(m, j)
	a = m.M
e:
	I = y + -1
	if I != 0 {
		f = f + 88
		y = I
		goto u
	}
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al == 0 {
		goto a
	}
	Fn12726(m, w)
	a = m.M
	Fn12726(m, c)
	a = m.M
	return
j:
	aG = *(*int32)(unsafe.Add(a, uint32(c+4+af)))
	Fn12726(m, aG)
	a = m.M
	Fn12726(m, c)
	a = m.M
	return
a:
	Fn12726(m, c)
	a = m.M
	return
o:
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn11657(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == -1 {
		goto B
	}
	if 1114111 < uint32(p) {
		goto C
	}
	R = 2
D:
	switch R {
	case 0, 1, 2, 3, 5:
		goto b
	case 4:
		goto E
	case 6:
		goto F
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T == 0 {
		goto G
	}
	q = S
	U = T
H:
	Fn11655(m, q)
	a = m.M
	V = U + -1
	if V != 0 {
		q = q + 88
		U = V
		goto H
	}
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw == 0 {
		goto b
	}
	Fn12725(m, S)
	a = m.M
	Fn12725(m, d)
	a = m.M
f:
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn11657(m, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == -1 {
		goto I
	}
	if 1114111 < uint32(s) {
		goto J
	}
	Y = 2
K:
	switch Y {
	case 0, 1, 2, 3, 5:
		goto c
	case 4:
		goto L
	case 6:
		goto M
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == 0 {
		goto N
	}
	t = Z
	ab = aa
O:
	Fn11655(m, t)
	a = m.M
	ac = ab + -1
	if ac != 0 {
		t = t + 88
		ab = ac
		goto O
	}
N:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB == 0 {
		goto c
	}
	Fn12725(m, Z)
	a = m.M
	Fn12725(m, e)
	a = m.M
g:
	goto a
s:
	b = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn11657(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == -1 {
		goto P
	}
	if 1114111 < uint32(l) {
		goto Q
	}
	K = 2
R:
	switch K {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto S
	case 6:
		goto T
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = ap
	N = L
V:
	Fn11655(m, n)
	a = m.M
	O = N + -1
	if O != 0 {
		n = n + 88
		N = O
		goto V
	}
U:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, ar)
	a = m.M
	Fn12725(m, b)
	a = m.M
h:
	Fn12726(m, c)
	a = m.M
	return
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k < 0 {
		goto W
	}
	J = 2
X:
	switch J {
	case 0:
		goto a
	case 1:
		goto Y
	default:
	}
	if k != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Fn12726(m, am)
		a = m.M
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if an == 0 {
		goto a
	}
	af = 16
	goto j
p:
	v = g + -1114112
	goto q
k:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4+H)))
	j = ak
	goto i
y:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn11656(m, G)
	a = m.M
	j = G
	goto i
x:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i < 0 {
		goto Z
	}
	F = 2
aa:
	switch F {
	case 0:
		goto e
	case 1:
		goto ab
	default:
	}
	if i == 0 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, ah)
	a = m.M
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ai == 0 {
		goto e
	}
	H = 16
	goto k
v:
	A = z + -1114112
	goto w
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj == 0 {
		goto e
	}
	H = 8
	goto k
Z:
	F = i ^ -2147483648
	goto aa
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao == 0 {
		goto a
	}
	af = 8
	goto j
W:
	J = k ^ -2147483648
	goto X
l:
	av = *(*int32)(unsafe.Add(a, uint32(b+4+Q)))
	Fn12725(m, av)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto h
d:
	Fn12725(m, b)
	a = m.M
	goto h
P:
	Fn11658(m, b+4)
	a = m.M
	Fn11658(m, b+8)
	a = m.M
	goto d
T:
	Fn11654(m, b+4)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto h
S:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o < 0 {
		goto ad
	}
	P = 2
ae:
	switch P {
	case 0:
		goto d
	case 1:
		goto af
	default:
	}
	if o == 0 {
		goto ag
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, as)
	a = m.M
ag:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if at == 0 {
		goto d
	}
	Q = 16
	goto l
Q:
	K = l + -1114112
	goto R
af:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if au == 0 {
		goto d
	}
	Q = 8
	goto l
ad:
	P = o ^ -2147483648
	goto ae
m:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4+X)))
	Fn12725(m, aA)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto f
b:
	Fn12725(m, d)
	a = m.M
	goto f
B:
	Fn11658(m, d+4)
	a = m.M
	Fn11658(m, d+8)
	a = m.M
	goto b
F:
	Fn11654(m, d+4)
	a = m.M
	Fn12725(m, d)
	a = m.M
	goto f
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r < 0 {
		goto ah
	}
	W = 2
ai:
	switch W {
	case 0:
		goto b
	case 1:
		goto aj
	default:
	}
	if r == 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, ax)
	a = m.M
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ay == 0 {
		goto b
	}
	X = 16
	goto m
C:
	R = p + -1114112
	goto D
aj:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az == 0 {
		goto b
	}
	X = 8
	goto m
ah:
	W = r ^ -2147483648
	goto ai
n:
	aF = *(*int32)(unsafe.Add(a, uint32(e+4+ae)))
	Fn12725(m, aF)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto g
c:
	Fn12725(m, e)
	a = m.M
	goto g
I:
	Fn11658(m, e+4)
	a = m.M
	Fn11658(m, e+8)
	a = m.M
	goto c
M:
	Fn11654(m, e+4)
	a = m.M
	Fn12725(m, e)
	a = m.M
	goto g
L:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u < 0 {
		goto al
	}
	ad = 2
am:
	switch ad {
	case 0:
		goto c
	case 1:
		goto an
	default:
	}
	if u == 0 {
		goto ao
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, aC)
	a = m.M
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aD == 0 {
		goto c
	}
	ae = 16
	goto n
J:
	Y = s + -1114112
	goto K
an:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aE == 0 {
		goto c
	}
	ae = 8
	goto n
al:
	ad = u ^ -2147483648
	goto am
}
func Fn11663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, a7, b, Y, k, Z, w, A, aa, ab, ac, ad, ae, af, ag, l int32
	var ah, B, a8, C, a9, ba, bb, D, ai, aj, E, ak, al, am, an, ao int32
	var ap, aq, F, G, ar, bc, as, at, H, I, bd, be, bf, bg, au, av int32
	var aw, ax, ay, az, aA, n, q, x, J, d, r, s, K, t, u, aB int32
	var L, bh, aC, aD, c, o, aE, aF, aG, aH, aI, bi, aJ, aK, aL, aM int32
	var N, aN, bj, aO, aP, aQ, aR, aS, aT, bk, j, aU, y, aV, aW, bl int32
	var bm, O, P, bn, aX, v, bo, p, aY, bp, bq, aZ, br, e, Q, bs int32
	var bt, g, z, bu, a0, a1, bv, R, S, T, U, V, W, X, bw, a2 int32
	var bx, f, by, h int32
	var a3, a4, bz, bA, bB, bC, bD, bE, a5, a6 int64
	i = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	R = 4917
	S = 1
	T = 0
	U = i
	V = i
	W = i
	X = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+23))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 4921
	m.G0 = b + 64
	return
g:
	by = m.G0
	h = by - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	a6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a6 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a6 | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19766616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bw)
	a2 = 8
	bx = m.G0
	f = bx - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19767240
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + a2
	a5 = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a5)%64) | base.I64_extend_i32_u(f+a2)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a5)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19767256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 == Y {
		R = 4918
		S = Y
		T = k
		U = k
		V = i
		W = i
		X = i
		goto b
	}
	Z = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	A = k<<(uint(Z)%32) + w
	aa = 2
	if l2 == aa {
		H = aa
		I = A
		goto c
	}
	ab = 2
	ac = l1 + ab
	ad = l2 + -2
	ae = ad & 3
	if uint32(l2) < 6 {
		al = ab
		am = A
		an = ac
		goto i
	}
	af = 2
	ag = A
	l = ac
	ah = ad & -4
j:
	B = 2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l+B))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	D = (ag<<(uint(B)%32)+a8<<(uint(C)%32)+a9)<<(uint(B)%32) + ba<<(uint(C)%32) + bb
	ai = 4
	aj = l + ai
	E = af << (uint(ai) % 32)
	ak = ah + -4
	if ak != 0 {
		af = E
		ag = D
		l = aj
		ah = ak
		goto j
	}
	if ae == 0 {
		H = E
		I = D
		goto c
	}
	al = E
	am = D
	an = aj
i:
	ao = ae
	ap = al
	aq = am
	F = an
k:
	G = 1
	ar = ap << (uint(G) % 32)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	as = aq<<(uint(G)%32) + bc
	at = ao + -1
	if at != 0 {
		ao = at
		ap = ar
		aq = as
		F = F + G
		goto k
	}
	H = ar
	I = as
c:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bd)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[152]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[152]))))
	if uint32(bf) < uint32(bg) {
		goto l
	}
	aw = Z
	ax = k
	ay = 0
	az = w
m:
	aA = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	q = aw
	J = ax
	r = aA
	K = ay
	u = az
	n = q
	x = J
	d = r
	s = K
	t = u
d:
	if d != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aB == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + -1
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L == bh {
		goto a
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD + aC
	j = aD
	aU = L
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[152]))))
	aW = x & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[152]))))
	if uint32(aV) < uint32(bl) {
		goto p
	}
	if y == aW {
		O = n
		P = t
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t&255)+uint32(_consts[152]))))
	if uint32(bm) <= uint32(aV) {
		O = n
		P = t
		goto e
	}
	if 255 < uint32(j) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(j)
	O = j
	P = y
e:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = O
	r = bn
	u = P
	n = q
	d = r
	t = u
	goto d
l:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(au)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(av)
	aw = au
	ax = w
	ay = av
	az = k
	goto m
q:
	if uint32(l2) <= uint32(v) {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[152]))))
	if uint32(bs) <= 250 {
		goto s
	}
	a0 = 4919
	a1 = x
t:
	Fn11895(m, b+32, l1, l2)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+41))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = bB
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	R = a0
	S = H
	T = I
	U = bv
	V = a1
	W = Q
	X = s
	goto b
u:
	bq = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bq)
	aZ = 8
	br = m.G0
	e = br - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767240
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + aZ
	a3 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a3)%64) | base.I64_extend_i32_u(e+aZ)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a3)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19767272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(s)
	if 255 < uint32(j) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(j)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = s
	J = y
	r = bp
	K = j
	u = x
	n = q
	x = J
	d = r
	s = K
	t = u
	goto d
a:
	aX = 255
	v = s & aX
	if v != n&aX {
		goto q
	}
	bo = m.G0
	p = bo - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 62
	aY = 19620340
	Fn9160(m, 1, p+8, aY, p+12, aY, 0, p, 19767224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = b + 32
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(o) {
		goto v
	}
	if o != 0 {
		goto w
	}
x:
	aP = d
	aQ = 0
y:
	aR = aP
	aS = aQ
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aT == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	j = bk
	aU = aT
	goto o
w:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = o + -1
	N = aL - aK
	if uint32(aM) < uint32(N) {
		goto A
	}
	aN = aL
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if uint32(N) <= uint32(aM) {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj + o
C:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = N
	aQ = aO
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + (d ^ -1)
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = aE + d
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = aG - aE
	if uint32(d) < uint32(aH) {
		goto D
	}
	aI = aG
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if uint32(aH) <= uint32(d) {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = bi + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ + 1
	aR = aJ
	aS = aF
	goto z
D:
	aI = aF + 1
	goto E
A:
	aN = aK + o
	goto B
s:
	z = n & 255
	if uint32(l2) <= uint32(z) {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	a0 = 4920
	a1 = Q<<16 | bu<<24 | z<<8 | v
	goto t
r:
	bt = m.G0
	g = bt - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	a4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a4 | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a4 | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19766600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var S, T, U, g, r, c, d, b, l, V, W, s, B, X, Y, Z int32
	var C, D, aa, h, t, E, F, ab, G, H, u, v, ac, ad, ae, af int32
	var ag, w, x, I, J, ah, q, p, i, ai, K, aj, ak, al, j, am int32
	var an, y, ao, L, ap, aq, ar, z, N, A, n, as, at, au, k, O int32
	var av, aw, ax, ay, az, aA, aB, e, P, aC, o, Q, aD, f, aE int32
	var aF, aG, aH, aI, R int64
	S = l8
	T = l9
	U = m.G0
	g = U - 16
	m.G0 = g
	r = l3 + 1
	if l10 == r {
		goto k
	}
	if l10 != l3+3 {
		k = l10
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l10) < uint32(l3) {
		goto b
	}
	if uint32(c) < uint32(l10) {
		goto b
	}
	if l3 == c {
		goto g
	}
	if l3 != 0 {
		goto l
	}
m:
	if c == l10 {
		goto g
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+l10))))
	if al <= -65 {
		goto b
	}
g:
	if l10-l3 != 3 {
		k = l10
		goto a
	}
	j = d + l3
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if (am^12090|(an^46))&65535 != 0 {
		k = l10
		goto a
	}
	if uint32(c) <= uint32(l10) {
		goto n
	}
	y = d + l10
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ao != 47 {
		goto o
	}
	L = l10 + 1
	if uint32(c) <= uint32(L) {
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+L))))
	if ap == 47 {
		A = l10
		n = c
		goto q
	}
p:
	if l3 == 0 {
		goto r
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if aq <= -65 {
		goto s
	}
r:
	ar = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ar)
	z = c - l10
	if z == 0 {
		goto t
	}
	base.MemoryCopy(m, d+r, y, z)
t:
	N = r + z
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	A = l10 + -2
	n = N
q:
	if l3 == 0 {
		goto c
	}
	if uint32(l3) < uint32(n) {
		goto u
	}
	if n == l3 {
		goto c
	}
v:
	Fn11158(m, d, n, l3, n, 20105988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 20106004, 159, 20106084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = m.G0
	f = aD - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 91
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 20105056
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 20105972
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	P = 0
	aC = m.G0
	o = aC - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 20105580
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	Q = 20105208
	Fn9160(m, P, o+8, Q, o+12, Q, P, o, 20106100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = m.G0
	e = aB - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l10
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = R | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 20105956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn12294(m, g, l1, l2, l3, l11, l12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O != 2 {
		goto x
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn12726(m, ax)
		a = m.M
	}
y:
	m.G0 = g + 16
	return
c:
	if uint32(n-l3) < 3 {
		k = A
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if (at^12090|(au^47))&65535 == 0 {
		goto w
	}
	k = A
	goto a
u:
	as = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if as < -64 {
		goto v
	}
	goto c
b:
	Fn11158(m, d, c, l3, l10, 20105940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = b - l10
	if uint32(s) < 2 {
		q = l10
		p = l
		i = b
		goto e
	}
	B = l + l10
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if X != 12079 {
		q = l10
		p = l
		i = b
		goto e
	}
	if l10 == 0 {
		goto h
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if -65 < Y {
		goto h
	}
	Fn8594(m, 20105360, 89, 20106132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11158(m, l, b, l10, b, 20106116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	W = int32(*(*int8)(unsafe.Add(a, uint32(l+l10))))
	if -65 < W {
		goto d
	}
	goto i
l:
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+l3))))
	if -65 < V {
		goto m
	}
	goto b
k:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l10 == 0 {
		goto d
	}
	if uint32(l10) < uint32(b) {
		goto z
	}
	if b != l10 {
		goto i
	}
	goto d
e:
	if l3 == 0 {
		goto f
	}
	if uint32(l3) < uint32(i) {
		goto A
	}
	if i == l3 {
		goto f
	}
B:
	Fn11158(m, p, i, l3, i, 20106148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(Z-b) {
		w = l
		goto j
	}
	C = 2
	D = 1
	aa = m.G0
	h = aa - 16
	m.G0 = h
	t = C + b
	if uint32(C) <= uint32(t) {
		goto C
	}
	E = 0
	Fn8633(m, E, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = w + l10
	if s == 0 {
		goto D
	}
	base.MemoryCopy(m, x+2, x, s)
D:
	I = 2
	J = b + I
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	ah = 11823
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ah)
	q = l10 + I
	p = w
	i = J
	goto e
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = ag
	goto j
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = 8
	H = F << 1
	if uint32(t) < uint32(H) {
		goto F
	}
	u = t
G:
	if uint32(u) < uint32(G) {
		goto H
	}
	v = u
I:
	Fn12274(m, h+4, F, ab, v, D, D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac != 1 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = H
	goto G
H:
	v = G
	goto I
J:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = af
	m.G0 = h + 16
	goto E
f:
	if uint32(i-l3) < 3 {
		k = q
		goto a
	}
	K = p + l3
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	if (aj^12090|(ak^47))&65535 != 0 {
		k = q
		goto a
	}
	Fn8594(m, 20106004, 159, 20106164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(p+l3))))
	if ai < -64 {
		goto B
	}
	goto f
x:
	aF = *(*int64)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aI
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aA)
	goto y
}
func Fn12579(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var Q, R, S, T, U, V, W, X, Y, A, g, Z, u, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, h, k, ak, al, am, an, ao, b, d int64
	var i, j, ap, B, C, D, aq, E, l, F, G, ar, as, at, au, e int64
	var av, aw, ax, ay, H, az, aA, aB int64
	var aC, aD, aE, aF, I, aG, aH, aI, aJ, J, aK, aL, aM, aN, v, w int32
	var K, aO, aP, aQ, o, c, L, aR, f, aS, x, aT, aU, aV, n, M int32
	var N, a, aW, aX, aY, aZ, p, a0, a1, a2, a3, q int32
	var a4, y, O, a5, z, a6, P, a7, a8, r, s, a9, ba, t float64
	Q = base.I64_reinterpret_f64(l0)
	aC = base.I32_wrap_i64(int64(uint64(Q) >> 52))
	aD = aC & 2047
	if aD != 0 {
		S = Q
		I = aD
		goto f
	}
	R = base.I64_reinterpret_f64(base.F64_mul(l0, float64(9.223372036854776e+18)))
	aE = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if aE != 0 {
		goto g
	}
	aF = 2048
h:
	S = R
	I = aF
f:
	T = base.I64_reinterpret_f64(l1)
	aG = base.I32_wrap_i64(int64(uint64(T) >> 52))
	aH = aG & 2047
	if aH != 0 {
		V = T
		J = aH
		goto i
	}
	U = base.I64_reinterpret_f64(base.F64_mul(l1, float64(9.223372036854776e+18)))
	aI = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if aI != 0 {
		goto j
	}
	aJ = 2048
k:
	V = U
	J = aJ
i:
	W = base.I64_reinterpret_f64(l2)
	aK = base.I32_wrap_i64(int64(uint64(W) >> 52))
	aL = aK & 2047
	if aL != 0 {
		v = aL
		Y = W
		goto l
	}
	X = base.I64_reinterpret_f64(base.F64_mul(l2, float64(9.223372036854776e+18)))
	aM = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if aM != 0 {
		goto m
	}
	aN = 2048
n:
	v = aN
	Y = X
l:
	if 2046 < I {
		goto o
	}
	if J < 2047 {
		goto p
	}
o:
	return base.F64_add(base.F64_mul(l0, l1), l2)
g:
	aF = aE + -63
	goto h
j:
	aJ = aI + -63
	goto k
m:
	aN = aM + -63
	goto n
p:
	w = v + -1076
	if v < 2047 {
		goto q
	}
	if w == 971 {
		goto r
	}
	a4 = base.F64_mul(l0, l1)
s:
	return a4
q:
	K = 2048
	aO = aC & K
	aP = aG & K
	aQ = aK & K
	A = 1
	g = Y<<(uint(A)%64)&9007199254740990 | 9007199254740992
	Z = V << (uint(A) % 64)
	u = 32
	aa = 2097151
	ab = 2097152
	ac = int64(uint64(Z)>>(uint(u)%64))&aa | ab
	ad = S << (uint(A) % 64)
	ae = 4294967294
	af = ad & ae
	ag = Z & ae
	ah = int64(uint64(ad)>>(uint(u)%64))&aa | ab
	ai = ac*af + ag*ah
	aj = ai << (uint(u) % 64)
	h = aj + ag*af
	k = int64(uint64(ai)>>(uint(u)%64)) + ac*ah + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(aj)))
	o = I + J + -2152
	c = w - o
	if c < 1 {
		goto t
	}
	if 63 < uint32(c) {
		goto u
	}
	b = g << (uint(base.I64_extend_i32_u(c)) % 64)
	f = o
	d = h
	i = int64(uint64(g) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	j = k
a:
	aS = aP ^ aO
	if aS != aQ {
		goto v
	}
	ap = b + d
	F = i + j + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(b)))
	aT = aQ
	G = ap
w:
	ar = base.I64_clz(F)
	aU = base.I32_wrap_i64(ar) + -1
	as = base.I64_extend_i32_u(aU)
	e = F<<(uint(as)%64) | int64(uint64(G)>>(uint(65-ar)%64)) | base.I64_extend_i32_u(base.B2i32(G<<(uint(as)%64) != 0))
	n = aT
	M = f + 64
	N = aU
e:
	if n != 0 {
		goto x
	}
	av = e
y:
	y = base.F64_convert_i64_s(av)
	a = M - N
	if -1085 < a {
		s = y
		goto d
	}
	if a != -1085 {
		goto z
	}
	if n != 0 {
		goto A
	}
	O = float64(9.223372036854776e+18)
B:
	if base.F64_eq(O, y) != 0 {
		goto C
	}
	if e&2047 == 0 {
		s = y
		goto d
	}
	aw = 1
	ax = e&aw | int64(uint64(e)>>(uint(aw)%64)) | 4611686018427387904
	if n != 0 {
		goto D
	}
	ay = ax
E:
	a5 = base.F64_convert_i64_s(ay)
	z = base.F64_sub(base.F64_add(a5, a5), O)
	a6 = base.F64_mul(z, float64(1.8928834978668395e-270))
	P = base.F64_add(base.F64_mul(base.F64_mul(a6, a6), base.F64_sub(z, z)), z)
	if a < 1024 {
		goto F
	}
	a7 = base.F64_mul(P, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto G
	}
	r = a7
	p = a + -1023
b:
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023)<<52))
r:
	a4 = l2
	goto s
t:
	if w != o {
		goto H
	}
	b = g
	f = w
	d = h
	i = 0
	j = k
	goto a
u:
	L = v + -1140
	aR = c + -64
	if aR == 0 {
		b = 0
		f = L
		d = h
		i = g
		j = k
		goto a
	}
	if !(uint32(c) <= 127) {
		ak = 0
		b = ak
		f = L
		d = 1
		i = g
		j = ak
		goto a
	}
	al = 0
	am = base.I64_extend_i32_u(128 - c)
	an = base.I64_extend_i32_u(aR)
	b = al
	f = L
	d = k<<(uint(am)%64) | int64(uint64(h)>>(uint(an)%64)) | base.I64_extend_i32_u(base.B2i32(h<<(uint(am)%64) != al))
	i = g
	j = int64(uint64(k) >> (uint(an) % 64))
	goto a
H:
	if !(4294967233 <= uint32(c)) {
		b = 1
		f = o
		d = h
		i = 0
		j = k
		goto a
	}
	ao = 0
	b = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-c))%64)) | base.I64_extend_i32_u(base.B2i32(g<<(uint(base.I64_extend_i32_u(c+64))%64) != ao))
	f = o
	d = h
	i = ao
	j = k
	goto a
I:
	if l == 0 {
		goto J
	}
	at = base.I64_clz(l)
	if at != 0 {
		goto K
	}
	au = 1
	e = int64(uint64(l)>>(uint(au)%64)) | l&au
	n = x
	M = f
	N = -1
	goto e
v:
	B = d - b
	C = j - i - base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(b)))
	if C <= -1 {
		goto L
	}
	E = C
	x = aS
	l = B
M:
	if E == 0 {
		goto I
	}
	F = E
	aT = x
	G = l
	goto w
L:
	D = 0
	if B != D {
		goto N
	}
	aq = D
O:
	E = aq - C
	x = base.B2i32(aO == aP)
	l = D - B
	goto M
N:
	aq = -1
	goto O
K:
	aV = base.I32_wrap_i64(at) + -1
	e = l << (uint(base.I64_extend_i32_u(aV)) % 64)
	n = x
	M = f
	N = aV
	goto e
J:
	return base.F64_add(base.F64_mul(l0, l1), l2)
x:
	av = 0 - e
	goto y
d:
	if a < 1024 {
		goto P
	}
	a9 = base.F64_mul(s, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto Q
	}
	t = a9
	q = a + -1023
c:
	return base.F64_mul(t, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
z:
	H = 0
	if e&1023 == H {
		goto R
	}
	az = 1024
S:
	aA = az | e&-1024
	if n != 0 {
		goto T
	}
	aB = aA
U:
	s = base.F64_convert_i64_s(aB)
	goto d
C:
	return base.F64_mul(base.F64_promote_f32(base.F32_demote_f64(base.F64_mul(y, float64(1.2744734909236908e-57)))), float64(1.8928834978668395e-270))
A:
	O = float64(-9.223372036854776e+18)
	goto B
D:
	ay = 0 - ax
	goto E
F:
	if -1023 < a {
		r = P
		p = a
		goto b
	}
	a8 = base.F64_mul(P, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto V
	}
	r = a8
	p = a + 969
	goto b
G:
	aW = 3069
	if uint32(a) < uint32(aW) {
		goto W
	}
	aX = aW
X:
	r = base.F64_mul(a7, float64(8.98846567431158e+307))
	p = aX + -2046
	goto b
W:
	aX = a
	goto X
V:
	aY = -2960
	if uint32(aY) < uint32(a) {
		goto Y
	}
	aZ = aY
Z:
	r = base.F64_mul(a8, float64(2.004168360008973e-292))
	p = aZ + 1938
	goto b
Y:
	aZ = a
	goto Z
R:
	az = H
	goto S
T:
	aB = H - aA
	goto U
P:
	if -1023 < a {
		t = s
		q = a
		goto c
	}
	ba = base.F64_mul(s, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto aa
	}
	t = ba
	q = a + 969
	goto c
Q:
	a0 = 3069
	if uint32(a) < uint32(a0) {
		goto ab
	}
	a1 = a0
ac:
	t = base.F64_mul(a9, float64(8.98846567431158e+307))
	q = a1 + -2046
	goto c
ab:
	a1 = a
	goto ac
aa:
	a2 = -2960
	if uint32(a2) < uint32(a) {
		goto ad
	}
	a3 = a2
ae:
	t = base.F64_mul(ba, float64(2.004168360008973e-292))
	q = a3 + 1938
	goto c
ad:
	a3 = a
	goto ae
}
func Fn12728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dW, dX, k, E, F, G, dY, A, l, af, aS, Z, dZ, i, bE, aJ int32
	var x, f, d0, H, aT, d1, d2, ag, bF, bG, bH, bI, bJ, I, ah, aU int32
	var ai, bK, bL, bM, bN, q, bO, bP, d3, d4, d5, d6, aV, aW, b, n int32
	var aj, d7, d8, d9, bQ, ea, bR, bS, eb, ec, aK, ak, J, aX, ed, ee int32
	var al, bT, bU, bV, bW, bX, K, am, aY, an, bY, bZ, r, b0, b1, ef int32
	var eg, eh, ei, aZ, a0, B, a1, b2, b3, b4, ej, a2, b5, b6, aa, a3 int32
	var b7, b8, b9, ek, a4, L, el, ca, cb, cc, em, en, cd, ce, eo, cf int32
	var cg, ep, eq, ao, aL, ch, ci, a5, er, cj, ck, es, cl, cm, cn, et int32
	var aM, ap, aq, N, a6, eu, ev, ar, co, cp, cq, cr, cs, O, as, a7 int32
	var at, ct, cu, s, cv, cw, ew, ex, ey, ez, a8, a9, cx, cy, eA, ba int32
	var ab, cz, eB, j, cA, aN, y, g, eC, P, bb, eD, eE, au, cB, cC int32
	var cD, cE, cF, Q, av, bc, aw, cG, cH, cI, cJ, t, cK, cL, eF, eG int32
	var eH, eI, bd, be, c, o, ax, eJ, eK, eL, cM, eM, cN, cO, eN, eO int32
	var aO, ay, R, bf, eP, eQ, az, cP, cQ, cR, cS, cT, S, aA, bg, aB int32
	var cU, cV, u, cW, cX, eR, eS, eT, eU, bh, bi, C, bj, cY, cZ, c0 int32
	var eV, bk, c1, c2, ac, bl, c3, c4, c5, eW, bm, T, eX, c6, c7, c8 int32
	var bn, c9, da, db, bo, dc, aP, bp, bq, h, aQ, e, eY, z, eZ, U int32
	var br, e0, e1, aC, dd, de, df, dg, dh, V, aD, bs, aE, di, dj, dk int32
	var dl, v, dm, dn, e2, e3, e4, e5, bt, bu, p, d, ad, e6, e7, e8 int32
	var do, e9, dp, dq, fa, fb, aR, aF, W, bv, fc, fd, aG, dr, ds, dt int32
	var du, dv, X, aH, bw, aI, dw, dx, w, dy, dz, fe, ff, fg, fh, bx int32
	var by, D, bz, dA, dB, dC, fi, bA, dD, dE, ae, bB, dF, dG, dH, fj int32
	var bC, Y, fk, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, fl, fm int32
	var dT, dU, dV, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d1, d4, d8, eb, ed, eg, eo, et, eu, ex, eD, eG, eK, eN, eP, eS
	_, _, _, _, _, _, _ = e0, e3, e7, fa, fc, ff, fl
	if l0 == 0 {
		dW = Fn12723(m, l1)
		a = m.M
		return dW
	}
	if !(uint32(l1) < 4294967232) {
		dX = 0
		*(*int32)(unsafe.Add(a, _consts[108])) = 48
		return dX
	}
	if uint32(l1) < 11 {
		goto N
	}
	k = (l1 + 19) & -16
O:
	E = l0 + -4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = F & -8
	if F&3 != 0 {
		goto P
	}
	if uint32(k) < 256 {
		goto j
	}
	if uint32(G) <= uint32(k) {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(G-k) <= uint32(dY<<1) {
		bD = l0
		goto m
	}
j:
	bn = Fn12723(m, l1)
	a = m.M
	if bn != 0 {
		goto Q
	}
	return 0
N:
	k = 16
	goto O
m:
	return bD
P:
	A = l0 + -8
	l = A + G
	if uint32(G) < uint32(k) {
		goto R
	}
	af = G - k
	if uint32(af) < 16 {
		bD = l0
		goto m
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&aS | 2
	Z = A + k
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = af | 3
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dZ | aS
	i = Z + af
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bE&aS != 0 {
		b = Z
		n = af
		goto a
	}
	if bE&2 == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aJ + af
	f = Z - aJ
	d0 = *(*int32)(unsafe.Add(a, _consts[154]))
	if f == d0 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 255 < uint32(aJ) {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aT {
		goto U
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = d2 & base.I32_rotl(int32(-2), int32(uint32(aJ)>>3))
	b = f
	n = x
a:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aj&2 != 0 {
		goto V
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[156]))
	if i != d7 {
		goto W
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	d9 = *(*int32)(unsafe.Add(a, _consts[157]))
	bQ = d9 + n
	*(*int32)(unsafe.Add(a, _consts[157])) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ | 1
	ea = *(*int32)(unsafe.Add(a, _consts[154]))
	if b != ea {
		goto n
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = bR
	*(*int32)(unsafe.Add(a, _consts[154])) = bR
d:
	return l0
R:
	em = *(*int32)(unsafe.Add(a, _consts[156]))
	if l != em {
		goto X
	}
	en = *(*int32)(unsafe.Add(a, _consts[157]))
	cd = en + G
	if uint32(cd) <= uint32(k) {
		goto j
	}
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ce | 2
	eo = 0
	cf = A + k
	*(*int32)(unsafe.Add(a, _consts[156])) = cf
	cg = cd - k
	*(*int32)(unsafe.Add(a, _consts[157])) = cg
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cg | ce
	return l0
n:
	goto d
o:
	if ag == 0 {
		b = f
		n = x
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bP = bO << 2
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[159])))
	if f != d3 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[159]))) = q
	if q != 0 {
		goto v
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = d5 & base.I32_rotl(int32(-2), bO)
	b = f
	n = x
	goto a
Z:
	q = 0
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = H
	b = f
	n = x
	goto a
S:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = 3
	if bM&bN != bN {
		b = f
		n = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bM & -2
	*(*int32)(unsafe.Add(a, _consts[158])) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x | 1
	goto d
T:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if H != f {
		bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(bF)+12)) = H
		*(*int32)(unsafe.Add(a, uint32(H)+8)) = bF
		q = H
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bG == 0 {
		goto aa
	}
	bI = bG
	bJ = f + 20
ab:
	ah = bI
	ai = bJ
	I = ah
	aU = ai
w:
	bK = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if bK != 0 {
		ah = bK
		ai = I + 20
		I = ah
		aU = ai
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bL != 0 {
		ah = bL
		ai = I + 16
		I = ah
		aU = ai
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	q = I
	goto o
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bH == 0 {
		goto Z
	}
	bI = bH
	bJ = f + 16
	goto ab
v:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aV == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = q
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aW == 0 {
		b = f
		n = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = q
	b = f
	n = x
	goto a
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if d6 != f {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
ae:
	if q == 0 {
		b = f
		n = x
		goto a
	}
	goto v
ad:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
	goto ae
x:
	if 255 < uint32(B) {
		goto af
	}
	a1 = B & 248
	b2 = a1 + 20543744
	b3 = *(*int32)(unsafe.Add(a, _consts[155]))
	b4 = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if b3&b4 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = int32(int64(b3) | int64(b4))
	a2 = b2
ah:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[161]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak | 1
	if b != bS {
		B = ak
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = ak
	goto d
p:
	if al == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b1 = b0 << 2
	ef = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[159])))
	if i != ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[159]))) = r
	if r != 0 {
		goto y
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = eh & base.I32_rotl(int32(-2), b0)
	goto e
aj:
	r = 0
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(b+n))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n | 1
	B = n
	goto x
W:
	bS = *(*int32)(unsafe.Add(a, _consts[154]))
	if i == bS {
		eb = 0
		*(*int32)(unsafe.Add(a, _consts[154])) = b
		ec = *(*int32)(unsafe.Add(a, _consts[158]))
		aK = ec + n
		*(*int32)(unsafe.Add(a, _consts[158])) = aK
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK | 1
		*(*int32)(unsafe.Add(a, uint32(b+aK))) = aK
		goto d
	}
	ak = aj&-8 + n
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(aj) {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J != aX {
		goto al
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = ee & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto e
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J == i {
		goto am
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bT
	r = J
	goto p
al:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = J
	goto e
am:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bU == 0 {
		goto an
	}
	bW = bU
	bX = i + 20
ao:
	am = bW
	an = bX
	K = am
	aY = an
z:
	bY = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bY != 0 {
		am = bY
		an = K + 20
		K = am
		aY = an
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bZ != 0 {
		am = bZ
		an = K + 16
		K = am
		aY = an
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	r = K
	goto p
an:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV == 0 {
		goto aj
	}
	bW = bV
	bX = i + 16
	goto ao
y:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aZ == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = r
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if a0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = r
	goto e
ai:
	ei = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if ei != i {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
ar:
	if r == 0 {
		goto e
	}
	goto y
aq:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
	goto ar
af:
	if 16777215 < uint32(B) {
		aa = 31
		goto as
	}
	b5 = base.I32_clz(int32(uint32(B) >> 8))
	b6 = 1
	aa = int32(uint32(B)>>(uint(38-b5)%32))&b6 | b5<<(uint(b6)%32) ^ 62
as:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	a3 = aa << 2
	b7 = *(*int32)(unsafe.Add(a, _consts[160]))
	b8 = int32(1) << (uint(aa) % 32)
	if b7&b8 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159]))) = b
	*(*int32)(unsafe.Add(a, _consts[160])) = int32(int64(b7) | int64(b8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3 + 20544008
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ag:
	ej = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[161])))
	a2 = ej
	goto ah
at:
	if aa == 31 {
		goto au
	}
	b9 = 25 - int32(uint32(aa)>>1)
av:
	ek = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159])))
	a4 = B << (uint(b9) % 32)
	L = ek
aw:
	el = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if el&-8 == B {
		goto ax
	}
	ca = L + int32(uint32(a4)>>29)&4
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if cb != 0 {
		a4 = a4 << 1
		L = cb
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ca+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
au:
	b9 = 0
	goto av
ax:
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	goto n
X:
	ep = *(*int32)(unsafe.Add(a, _consts[154]))
	if l != ep {
		goto ay
	}
	eq = *(*int32)(unsafe.Add(a, _consts[158]))
	ao = eq + G
	if uint32(ao) < uint32(k) {
		goto j
	}
	aL = ao - k
	if uint32(aL) < 16 {
		goto az
	}
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ch | 2
	ci = A + k
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = aL | ch
	a5 = A + ao
	*(*int32)(unsafe.Add(a, uint32(a5))) = aL
	er = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = er & -2
	cm = aL
	cn = ci
aA:
	et = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = cn
	*(*int32)(unsafe.Add(a, _consts[158])) = cm
	return l0
ay:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM&2 != 0 {
		goto j
	}
	ap = aM&-8 + G
	if uint32(ap) < uint32(k) {
		goto j
	}
	aq = ap - k
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 255 < uint32(aM) {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if N != a6 {
		goto aC
	}
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = ev & base.I32_rotl(int32(-2), int32(uint32(aM)>>3))
k:
	if 15 < uint32(aq) {
		goto aD
	}
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F&cx | ap | 2
	cy = A + ap
	eA = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = eA | cx
	return l0
az:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F&cj | ao | 2
	ck = A + ao
	es = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = es | cj
	cl = 0
	cm = cl
	cn = cl
	goto aA
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if N == l {
		goto aE
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = co
	s = N
A:
	if ar == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cw = cv << 2
	ew = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[159])))
	if l != ew {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[159]))) = s
	if s != 0 {
		goto B
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = ey & base.I32_rotl(int32(-2), cv)
	goto k
aC:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = N
	goto k
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cp == 0 {
		goto aG
	}
	cr = cp
	cs = l + 20
aH:
	as = cr
	at = cs
	O = as
	a7 = at
C:
	ct = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ct != 0 {
		as = ct
		at = O + 20
		O = as
		a7 = at
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cu != 0 {
		as = cu
		at = O + 16
		O = as
		a7 = at
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	s = O
	goto A
aI:
	s = 0
	goto A
aG:
	cq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cq == 0 {
		goto aI
	}
	cr = cq
	cs = l + 16
	goto aH
B:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ar
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a8 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = s
aJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if a9 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = s
	goto k
aF:
	ez = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if ez != l {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = s
aL:
	if s == 0 {
		goto k
	}
	goto B
aK:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = s
	goto aL
aD:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ba | 2
	ab = A + k
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aq | 3
	cz = A + ap
	eB = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eB | ba
	j = ab + aq
	cA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cA&ba != 0 {
		c = ab
		o = aq
		goto b
	}
	if cA&2 == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = aN + aq
	g = ab - aN
	eC = *(*int32)(unsafe.Add(a, _consts[154]))
	if g == eC {
		goto aM
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 255 < uint32(aN) {
		goto aN
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P != bb {
		goto aO
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = eE & base.I32_rotl(int32(-2), int32(uint32(aN)>>3))
	c = g
	o = y
b:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ax&2 != 0 {
		goto aP
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[156]))
	if j != eJ {
		goto aQ
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[156])) = c
	eL = *(*int32)(unsafe.Add(a, _consts[157]))
	cM = eL + o
	*(*int32)(unsafe.Add(a, _consts[157])) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM | 1
	eM = *(*int32)(unsafe.Add(a, _consts[154]))
	if c != eM {
		goto q
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = cN
	*(*int32)(unsafe.Add(a, _consts[154])) = cN
f:
	return l0
q:
	goto f
r:
	if au == 0 {
		c = g
		o = y
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cL = cK << 2
	eF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[159])))
	if g != eF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[159]))) = t
	if t != 0 {
		goto D
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = eH & base.I32_rotl(int32(-2), cK)
	c = g
	o = y
	goto b
aS:
	t = 0
	goto r
aO:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = P
	c = g
	o = y
	goto b
aM:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cJ = 3
	if cI&cJ != cJ {
		c = g
		o = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cI & -2
	*(*int32)(unsafe.Add(a, _consts[158])) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 1
	goto f
aN:
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if P != g {
		cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(cB)+12)) = P
		*(*int32)(unsafe.Add(a, uint32(P)+8)) = cB
		t = P
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cC == 0 {
		goto aT
	}
	cE = cC
	cF = g + 20
aU:
	av = cE
	aw = cF
	Q = av
	bc = aw
E:
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if cG != 0 {
		av = cG
		aw = Q + 20
		Q = av
		bc = aw
		goto E
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if cH != 0 {
		av = cH
		aw = Q + 16
		Q = av
		bc = aw
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	t = Q
	goto r
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cD == 0 {
		goto aS
	}
	cE = cD
	cF = g + 16
	goto aU
D:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = au
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = t
aV:
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if be == 0 {
		c = g
		o = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = t
	c = g
	o = y
	goto b
aR:
	eI = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if eI != g {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = t
aX:
	if t == 0 {
		c = g
		o = y
		goto b
	}
	goto D
aW:
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = t
	goto aX
F:
	if 255 < uint32(C) {
		goto aY
	}
	bj = C & 248
	cY = bj + 20543744
	cZ = *(*int32)(unsafe.Add(a, _consts[155]))
	c0 = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if cZ&c0 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = int32(int64(cZ) | int64(c0))
	bk = cY
a0:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[161]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+ay))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay | 1
	if c != cO {
		C = ay
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = ay
	goto f
s:
	if az == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cX = cW << 2
	eR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[159])))
	if j != eR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[159]))) = u
	if u != 0 {
		goto G
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = eT & base.I32_rotl(int32(-2), cW)
	goto g
a2:
	u = 0
	goto s
aP:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ax & -2
	*(*int32)(unsafe.Add(a, uint32(c+o))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o | 1
	C = o
	goto F
aQ:
	cO = *(*int32)(unsafe.Add(a, _consts[154]))
	if j == cO {
		eN = 0
		*(*int32)(unsafe.Add(a, _consts[154])) = c
		eO = *(*int32)(unsafe.Add(a, _consts[158]))
		aO = eO + o
		*(*int32)(unsafe.Add(a, _consts[158])) = aO
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO | 1
		*(*int32)(unsafe.Add(a, uint32(c+aO))) = aO
		goto f
	}
	ay = ax&-8 + o
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 255 < uint32(ax) {
		goto a3
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R != bf {
		goto a4
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = eQ & base.I32_rotl(int32(-2), int32(uint32(ax)>>3))
	goto g
a3:
	az = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if R == j {
		goto a5
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cP
	u = R
	goto s
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = R
	goto g
a5:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cQ == 0 {
		goto a6
	}
	cS = cQ
	cT = j + 20
a7:
	aA = cS
	aB = cT
	S = aA
	bg = aB
H:
	cU = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if cU != 0 {
		aA = cU
		aB = S + 20
		S = aA
		bg = aB
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cV != 0 {
		aA = cV
		aB = S + 16
		S = aA
		bg = aB
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	u = S
	goto s
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cR == 0 {
		goto a2
	}
	cS = cR
	cT = j + 16
	goto a7
G:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = az
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bh == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+24)) = u
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bi == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = u
	goto g
a1:
	eU = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if eU != j {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = u
ba:
	if u == 0 {
		goto g
	}
	goto G
a9:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = u
	goto ba
aY:
	if 16777215 < uint32(C) {
		ac = 31
		goto bb
	}
	c1 = base.I32_clz(int32(uint32(C) >> 8))
	c2 = 1
	ac = int32(uint32(C)>>(uint(38-c1)%32))&c2 | c1<<(uint(c2)%32) ^ 62
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bl = ac << 2
	c3 = *(*int32)(unsafe.Add(a, _consts[160]))
	c4 = int32(1) << (uint(ac) % 32)
	if c3&c4 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[159]))) = c
	*(*int32)(unsafe.Add(a, _consts[160])) = int32(int64(c3) | int64(c4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bl + 20544008
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto f
aZ:
	eV = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[161])))
	bk = eV
	goto a0
bc:
	if ac == 31 {
		goto bd
	}
	c5 = 25 - int32(uint32(ac)>>1)
be:
	eW = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[159])))
	bm = C << (uint(c5) % 32)
	T = eW
bf:
	eX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eX&-8 == C {
		goto bg
	}
	c6 = T + int32(uint32(bm)>>29)&4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	if c7 != 0 {
		bm = bm << 1
		T = c7
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c6+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto f
bd:
	c5 = 0
	goto be
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c8
	goto q
Q:
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c9&3 != 0 {
		goto bh
	}
	da = -8
bi:
	db = da + c9&-8
	if uint32(db) < uint32(l1) {
		goto bj
	}
	bo = l1
bk:
	if bo == 0 {
		goto bl
	}
	base.MemoryCopy(m, bn, l0, bo)
bl:
	if l0 == 0 {
		goto h
	}
	dc = -8
	aP = l0 + dc
	bp = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	bq = bp & dc
	h = aP + bq
	if bp&1 != 0 {
		p = bq
		d = aP
		goto c
	}
	if bp&2 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = aP - aQ
	eY = *(*int32)(unsafe.Add(a, _consts[162]))
	if uint32(e) < uint32(eY) {
		goto h
	}
	z = aQ + bq
	eZ = *(*int32)(unsafe.Add(a, _consts[154]))
	if e == eZ {
		goto bm
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 255 < uint32(aQ) {
		goto bn
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U != br {
		goto bo
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = e1 & base.I32_rotl(int32(-2), int32(uint32(aQ)>>3))
	p = z
	d = e
c:
	if uint32(h) <= uint32(d) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&1 == 0 {
		goto h
	}
	if ad&2 != 0 {
		goto bp
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[156]))
	if h != e6 {
		goto bq
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[156])) = d
	e8 = *(*int32)(unsafe.Add(a, _consts[157]))
	do = e8 + p
	*(*int32)(unsafe.Add(a, _consts[157])) = do
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = do | 1
	e9 = *(*int32)(unsafe.Add(a, _consts[154]))
	if d != e9 {
		goto h
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = dp
	*(*int32)(unsafe.Add(a, _consts[154])) = dp
l:
	bD = bn
	goto m
bh:
	da = -4
	goto bi
bj:
	bo = db
	goto bk
h:
	goto l
t:
	if aC == 0 {
		p = z
		d = e
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = dm << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[159])))
	if e != e2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[159]))) = v
	if v != 0 {
		goto I
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = e4 & base.I32_rotl(int32(-2), dm)
	p = z
	d = e
	goto c
bs:
	v = 0
	goto t
bo:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = U
	p = z
	d = e
	goto c
bm:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = 3
	if dk&dl != dl {
		p = z
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dk & -2
	*(*int32)(unsafe.Add(a, _consts[158])) = z
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z | 1
	goto l
bn:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if U != e {
		dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(dd)+12)) = U
		*(*int32)(unsafe.Add(a, uint32(U)+8)) = dd
		v = U
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if de == 0 {
		goto bt
	}
	dg = de
	dh = e + 20
bu:
	aD = dg
	aE = dh
	V = aD
	bs = aE
J:
	di = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if di != 0 {
		aD = di
		aE = V + 20
		V = aD
		bs = aE
		goto J
	}
	dj = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dj != 0 {
		aD = dj
		aE = V + 16
		V = aD
		bs = aE
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	v = V
	goto t
bt:
	df = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if df == 0 {
		goto bs
	}
	dg = df
	dh = e + 16
	goto bu
I:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aC
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bt == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = v
bv:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bu == 0 {
		p = z
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = v
	p = z
	d = e
	goto c
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if e5 != e {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = v
bx:
	if v == 0 {
		p = z
		d = e
		goto c
	}
	goto I
bw:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = v
	goto bx
K:
	if 255 < uint32(D) {
		goto by
	}
	bz = D & 248
	dA = bz + 20543744
	dB = *(*int32)(unsafe.Add(a, _consts[155]))
	dC = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if dB&dC != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = int32(int64(dB) | int64(dC))
	bA = dA
bA:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[161]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bA
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(d+aF))) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF | 1
	if d != dq {
		D = aF
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = aF
	goto l
u:
	if aG == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dz = dy << 2
	fe = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[159])))
	if h != fe {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[159]))) = w
	if w != 0 {
		goto L
	}
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = fg & base.I32_rotl(int32(-2), dy)
	goto i
bC:
	w = 0
	goto u
bp:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad & -2
	*(*int32)(unsafe.Add(a, uint32(d+p))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 1
	D = p
	goto K
bq:
	dq = *(*int32)(unsafe.Add(a, _consts[154]))
	if h == dq {
		fa = 0
		*(*int32)(unsafe.Add(a, _consts[154])) = d
		fb = *(*int32)(unsafe.Add(a, _consts[158]))
		aR = fb + p
		*(*int32)(unsafe.Add(a, _consts[158])) = aR
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR | 1
		*(*int32)(unsafe.Add(a, uint32(d+aR))) = aR
		goto l
	}
	aF = ad&-8 + p
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 255 < uint32(ad) {
		goto bD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W != bv {
		goto bE
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = fd & base.I32_rotl(int32(-2), int32(uint32(ad)>>3))
	goto i
bD:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if W == h {
		goto bF
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dr
	w = W
	goto u
bE:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = W
	goto i
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ds == 0 {
		goto bG
	}
	du = ds
	dv = h + 20
bH:
	aH = du
	aI = dv
	X = aH
	bw = aI
M:
	dw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if dw != 0 {
		aH = dw
		aI = X + 20
		X = aH
		bw = aI
		goto M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if dx != 0 {
		aH = dx
		aI = X + 16
		X = aH
		bw = aI
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	w = X
	goto u
bG:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dt == 0 {
		goto bC
	}
	du = dt
	dv = h + 16
	goto bH
L:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aG
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bx == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = w
bI:
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if by == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = w
	goto i
bB:
	fh = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if fh != h {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = w
bK:
	if w == 0 {
		goto i
	}
	goto L
bJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = w
	goto bK
by:
	if 16777215 < uint32(D) {
		ae = 31
		goto bL
	}
	dD = base.I32_clz(int32(uint32(D) >> 8))
	dE = 1
	ae = int32(uint32(D)>>(uint(38-dD)%32))&dE | dD<<(uint(dE)%32) ^ 62
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bB = ae << 2
	dF = *(*int32)(unsafe.Add(a, _consts[160]))
	dG = int32(1) << (uint(ae) % 32)
	if dF&dG != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[159]))) = d
	*(*int32)(unsafe.Add(a, _consts[160])) = int32(int64(dF) | int64(dG))
	dK = 8
	dL = 24
	dM = bB + 20544008
bN:
	dO = dK
	dP = dL
	dQ = d
	dR = d
	dS = dM
bO:
	*(*int32)(unsafe.Add(a, uint32(d+dP))) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(d+dO))) = dQ
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[163]))
	dT = -1
	dU = fm + dT
	if dU != 0 {
		goto bP
	}
	dV = dT
bQ:
	*(*int32)(unsafe.Add(a, _consts[163])) = dV
	goto h
bz:
	fi = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[161])))
	bA = fi
	goto bA
bR:
	dN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = d
	dO = 24
	dP = 8
	dQ = 0
	dR = Y
	dS = dN
	goto bO
bM:
	if ae == 31 {
		goto bS
	}
	dH = 25 - int32(uint32(ae)>>1)
bT:
	fj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[159])))
	bC = D << (uint(dH) % 32)
	Y = fj
bU:
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fk&-8 == D {
		goto bR
	}
	dI = Y + int32(uint32(bC)>>29)&4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if dJ != 0 {
		bC = bC << 1
		Y = dJ
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dI+16))) = d
	dK = 8
	dL = 24
	dM = Y
	goto bN
bS:
	dH = 0
	goto bT
bP:
	dV = dU
	goto bQ
}
