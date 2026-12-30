//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p28"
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
	a2 = Fn3444(m, q, 16942986)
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
	a6 = Fn3444(m, a5, 16965833)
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
	b = Fn5197(m, l9, 48)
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
	bK = Fn89(m, l0, bG, bH, aO, bI, aQ, 16924108, B)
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
	ba = Fn3444(m, q, 16777762)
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
	f = Fn2575(m, j+1)
	a = m.M
	if f != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = Fn1228(m, bq)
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
	Fn3245(m, at)
	a = m.M
	bt = Fn3325(m, at, 16976367, e)
	a = m.M
	if -1 < bt {
		goto V
	}
	Fn3249(m, k+12)
	a = m.M
	g = 0
W:
	m.G0 = k + 48
	Fn2578(m, f)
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
	bA = Fn3703(m, bz, g, av, aw, by, ay)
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
	bE = Fn4470(m, aB, bB)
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
	Fn2323(m, p)
	a = m.M
c:
	Fn4522(m, g, av, aw, bv+ax, bw, bx+ax)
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
	Fn2323(m, g)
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
	bu = Fn3264(m, k+12)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, bm, 16891482)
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
	Fn4007(m, j)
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
	i = Fn5197(m, cO, 16)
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
	Fn4467(m, bP, 16850416)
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
	d = Fn5197(m, bN, 36)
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
	Fn4467(m, b7, 16850416)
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
	e = Fn5197(m, b5, 36)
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
	Fn4467(m, cp, 16850416)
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
	f = Fn5197(m, cn, 36)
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
	cw = Fn5331(m)
	a = m.M
	cx = Fn4006(m, cw, 1)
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
	P = Fn3772(m, a9, 7, ba, cE, cD, cG, cH, cI)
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
	cK = Fn4469(m)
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
func Fn696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, d, A, S, aV, aW, T, aX, t, o, U, aY, B, V, W, aZ int32
	var a0, a1, a2, X, a3, a4, a5, s, Y, Z, i, aa, a6, ab, a7, ac int32
	var a8, ad, ae, u, af, a9, C, ba, D, ag, ah, bb, ai, bc, bd, aj int32
	var E, ak, p, v, F, j, G, al, am, w, H, I, q, x, be, bf int32
	var b, h, an, bg, r, bh, bi, e, y, bj, bk, bl, bm, k, ao, bn int32
	var ap, aq, ar, l, as, at, au, J, av, bo, aw, f, ax, bp, bq, br int32
	var bs, n, ay, bt, az, aA, aB, g, K, aC, aD, aE, bu, aF, aG, aH int32
	var aI, L, N, z, bv, bw, aJ, bx, by, aK, bz, bA, aL, bB, bC, aM int32
	var O, aN, aO, P, Q, aP, bD, bE, aQ, bF, bG, bH, bI, aR, aS, R int32
	var aT, bJ, bK, bL, bM, c int32
	_, _ = a5, bI
	aU = m.G0
	d = aU - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if S == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S+132)))
	if aV == 0 {
		goto g
	}
	aW = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = m.G0
	t = aX - 16
	m.G0 = t
	o = Fn509(m, l1)
	a = m.M
	if o != 0 {
		goto n
	}
	i = -1
c:
	m.G0 = t + 16
	if i != -1 {
		goto o
	}
	aa = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if ab == aa {
		ac = aa
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a7
p:
	if ac != 0 {
		c = aW
		goto a
	}
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = aR + i
	if aS < 0 {
		goto r
	}
	R = aS
	aT = aR
s:
	if R < aT {
		goto t
	}
r:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bK, 16906049)
	a = m.M
	c = bJ
a:
	m.G0 = d + 16
	return c
t:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+R))))
	c = bM<<4 + 19674560
	goto a
g:
	if A != 19636064 {
		goto u
	}
	ad = d + 12
	ae = d + 8
	u = d + 4
	af = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if af != 19619644 {
		goto v
	}
	D = 1
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	ag = D
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ah != 19619644 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag >> 31 & 2147483647
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ai != 19619644 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc>>31 ^ 2147483647
B:
	E = 0
h:
	if E < 0 {
		c = 0
		goto a
	}
	ak = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	v = d + 12
	F = d + ak
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < G {
		goto C
	}
	al = G + p
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if -1 < al {
		goto i
	}
	am = j >> 31
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = am
i:
	w = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < w {
		goto E
	}
	H = w + p
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	if -1 < H {
		q = H
		goto j
	}
	I = j >> 31
F:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	q = I
j:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < j {
		goto G
	}
	if q < x {
		goto H
	}
	b = 0
d:
	if 0 < b {
		goto I
	}
	h = Fn2328(m, 19573120)
	a = m.M
	if h == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 19690960
	an = 19690976
	*(*int32)(unsafe.Add(a, uint32(h+20))) = an
	*(*int32)(unsafe.Add(a, uint32(h+16))) = an
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bg
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	c = h
	goto a
o:
	if i < 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = i
	aT = a8
	goto s
n:
	U = Fn1792(m, o)
	a = m.M
	if U != -1 {
		s = U
		goto k
	}
	aY = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if V == aY {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if W == 0 {
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = Fn4470(m, W, a0)
	a = m.M
	if a1 == aZ {
		goto b
	}
	Fn4460(m, B)
	a = m.M
	if T != 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a2&3 == 2 {
		goto K
	}
	X = 2147483647
L:
	s = X
k:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		i = s
		goto c
	}
	Fn2323(m, o)
	a = m.M
	i = s
	goto c
b:
	s = -1
	goto k
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	a5 = Fn4459(m, B, T, 16846570, t)
	a = m.M
	goto b
K:
	X = -2147483648
	goto L
u:
	bF = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = Fn4454(m, bH, 16825042, d)
	a = m.M
	c = bG
	goto a
l:
	E = aj
	goto h
v:
	a9 = Fn4095(m, af, u)
	a = m.M
	if a9 == 0 {
		aj = -1
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if C == -2147483648 {
		D = -2147483647
		goto w
	}
	if C != 0 {
		ag = C
		goto x
	}
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ba, 16851345)
	a = m.M
	E = -1
	goto h
m:
	aj = -1
	goto l
y:
	bb = Fn4095(m, ah, ad)
	a = m.M
	if bb == 0 {
		goto m
	}
	goto z
A:
	bd = Fn4095(m, ai, ae)
	a = m.M
	if bd != 0 {
		goto B
	}
	goto m
I:
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh != 1 {
		goto M
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Fn2328(m, 19573120)
	a = m.M
	if e != 0 {
		goto N
	}
	c = 0
	goto a
C:
	if G < p {
		goto i
	}
	am = j>>31 + p
	goto D
E:
	if w < p {
		q = w
		goto j
	}
	I = j>>31 + p
	goto F
G:
	if x < q {
		goto O
	}
	b = 0
	goto d
H:
	be = base.I32_div_s(x+(q^-1), 0-j)
	b = be + 1
	goto d
O:
	bf = base.I32_div_s(q+(x^-1), j)
	b = bf + 1
	goto d
M:
	f = Fn2328(m, 19573120)
	a = m.M
	if f != 0 {
		goto P
	}
	c = 0
	goto a
N:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	if -1 < b {
		goto Q
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bk, 16883995)
	a = m.M
	l = bj
e:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l
	if l != 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		c = y
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		c = y
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = y
	goto a
Q:
	if b == 0 {
		l = 19690960
		goto e
	}
	if !(uint32(b) < 2147483631) {
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bm, 16905618)
		a = m.M
		l = bl
		goto e
	}
	k = Fn2589(m, b+17)
	a = m.M
	if k == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ao + 1
T:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(k+b+16))) = uint8(bn)
	aq = k
U:
	ar = aq
V:
	l = ar
	goto e
S:
	ap = Fn4493(m)
	a = m.M
	if ap != 0 {
		aq = ap
		goto U
	}
	ar = 0
	goto V
R:
	au = 16
	J = l + au
	*(*int32)(unsafe.Add(a, uint32(e+20))) = J
	*(*int32)(unsafe.Add(a, uint32(e+au))) = J
	av = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l+av)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bo
	*(*int32)(unsafe.Add(a, uint32(e+av))) = b
	aw = r + bi
	if aw == 0 {
		c = e
		goto a
	}
	if b == 0 {
		c = e
		goto a
	}
	base.MemoryCopy(m, J, aw, b)
	c = e
	goto a
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = ax
	if -1 < b {
		goto W
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bq, 16883995)
	a = m.M
	g = bp
f:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g
	if g != 0 {
		goto X
	}
	K = 0
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		c = K
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		c = K
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = K
	goto a
W:
	if b == 0 {
		g = 19690960
		goto f
	}
	if !(uint32(b) < 2147483631) {
		br = 0
		bs = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bs, 16905618)
		a = m.M
		g = br
		goto f
	}
	n = Fn2589(m, b+17)
	a = m.M
	if n == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19575216
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ay + 1
Z:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = b
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b+16))) = uint8(bt)
	aA = n
aa:
	aB = aA
ab:
	g = aB
	goto f
Y:
	az = Fn4493(m)
	a = m.M
	if az != 0 {
		aA = az
		goto aa
	}
	aB = 0
	goto ab
X:
	aE = 8
	bu = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bu
	*(*int32)(unsafe.Add(a, uint32(f+aE))) = b
	aF = 16
	aG = g + aF
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aG
	*(*int32)(unsafe.Add(a, uint32(f+aF))) = aG
	aH = b & 3
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b) < 4 {
		aN = aI
		aO = ax
		goto ac
	}
	L = aI
	N = 0
ad:
	z = g + N
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r+L))))
	*(*uint8)(unsafe.Add(a, uint32(z+16))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = bw + L
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(z+17))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = by + aJ
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r+aK))))
	*(*uint8)(unsafe.Add(a, uint32(z+18))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = bA + aK
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(r+aL))))
	*(*uint8)(unsafe.Add(a, uint32(z+19))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = bC + aL
	O = N + 4
	if b&2147483644 != O {
		L = aM
		N = O
		goto ad
	}
	if aH == 0 {
		goto ae
	}
	aN = aM
	aO = O
ac:
	P = aN
	Q = aO + g + 16
	aP = aH
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r+P))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = aP + -1
	if aQ != 0 {
		P = bE + P
		Q = Q + 1
		aP = aQ
		goto af
	}
ae:
	c = f
	goto a
}
func Fn919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aL = Fn889(m, l0, l1, d, N&2147483647, l5)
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
	aW = Fn889(m, l0, l1, b+124, 1, 0)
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
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, q)
	a = m.M
d:
	l = Fn3324(m, 16854222, Q)
	a = m.M
	if l == 0 {
		goto e
	}
	Fn4458(m, l0, aN, l)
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
	Fn2323(m, l)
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
	Fn2323(m, i)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = b + 80
	aS = m.G0
	Z = 16
	A = aS - Z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	Fn4490(m, l0, aR, 16794399, Y)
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
	al = Fn2579(m, G+4)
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
	a6 = Fn889(m, l0, l1, e, am&2147483647, l5)
	a = m.M
	f = a6
b:
	if e == b+96 {
		c = f
		goto a
	}
	Fn2582(m, e)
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
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, t)
	a = m.M
f:
	n = Fn3324(m, 16854222, b)
	a = m.M
	if n == 0 {
		goto g
	}
	Fn4458(m, l0, aY, n)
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
	Fn2323(m, n)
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
	Fn2323(m, j)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	E = 16
	ak = b + E
	a3 = m.G0
	F = a3 - E
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ak
	Fn4490(m, l0, a2, 16794399, ak)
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
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if h == bh {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 19731580
	az = h + 8
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = bi
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = bk + -1
	Fn2386(m, h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn4451(m, l0, L)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, v)
	a = m.M
h:
	o = Fn3324(m, 16854222, ap)
	a = m.M
	if o == 0 {
		goto i
	}
	Fn4458(m, l0, a8, o)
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
	Fn2323(m, o)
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
	Fn2323(m, k)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = b + 48
	bd = m.G0
	ay = 16
	J = bd - ay
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ax
	Fn4490(m, l0, bc, 16794399, ax)
	a = m.M
	m.G0 = J + ay
	f = bb
	goto b
E:
	Fn5245(m, 16779107, 16793574)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aG = g + 114812
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if 1073741823 < aH {
		L = aG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = aH + 1
	L = aG
	goto l
}
func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, aJ, aK, o, R, aL, aM, aN, aO, aP, p, S, aQ, T, aR int32
	var aS, q, aT, aU, aV, H, U, aW, V, aX, W, aY, aZ, r, a0, a1 int32
	var a2, I, X, a3, Y, a4, Z, a5, a6, s, a7, a8, a9, J, aa, ba int32
	var ab, bb, ac, bc, bd, t, be, bf, bg, K, ad, bh, ae, bi, af, bj int32
	var bk, u, bl, bm, bn, L, ag, bo, ah, bp, ai, bq, br, v, bs, bt int32
	var bu, N, aj, bv, ak, bw, al, w, bx, by, bz, b, bA, bB, bC, am int32
	var bD, x, an, bE, bF, bG, c, bH, bI, bJ, ao, bK, y, ap, bL, bM int32
	var bN, d, bO, bP, bQ, aq, bR, z, ar, bS, bT, bU, e, bV, bW, bX int32
	var as, bY, A, bZ, b0, b1, f, b2, b3, b4, at, b5, B, b6, b7, b8 int32
	var g, b9, ca, cb, au, cc, C, cd, ce, cf, h, cg, ch, ci, av, cj int32
	var ck, cl, D, cm, cn, co, O, aw, cp, ax, cq, ay, E, cr, cs, ct int32
	var i, cu, cv, cw, az, cx, F, cy, cz, cA, j, cB, cC, cD, aA, cE int32
	var aB, aC, n, aD, cF, cG, cH, k, cI, cJ, cK, aE, cL, G, aF, cM int32
	var cN, cO, l, cP, cQ, cR, aG, cS, P, Q, cT int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aP, bD, bK, bR, bY, b5, cc, cj, cx, cE, cL, cS
	if l0 == 19578504 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	aH = 148
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aI == aJ {
		goto e
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(S+-16) < 3 {
		goto g
	}
	aQ = Fn4626(m, 16911565, S, 16, 18)
	a = m.M
	if aQ == 0 {
		goto a
	}
g:
	T = 16
	aR = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	aS = m.G0
	q = aS - T
	m.G0 = q
	aT = Fn1789(m, aR, q+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aU == 0 {
		H = aT
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aV, 16788227)
	a = m.M
	H = -1
h:
	m.G0 = q + 16
	if H != -1 {
		goto i
	}
	U = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if V == U {
		W = U
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aX
j:
	if W != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	a0 = Fn1789(m, aY, r+12)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a1 == 0 {
		I = a0
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a2, 16788227)
	a = m.M
	I = -1
k:
	m.G0 = r + 16
	if I != -1 {
		goto l
	}
	X = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if Y == X {
		Z = X
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a4
m:
	if Z != 0 {
		goto a
	}
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a6 = m.G0
	s = a6 - 16
	m.G0 = s
	a7 = Fn1789(m, a5, s+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a8 == 0 {
		J = a7
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a9, 16788227)
	a = m.M
	J = -1
n:
	m.G0 = s + 16
	if J != -1 {
		goto o
	}
	aa = 0
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ab == aa {
		ac = aa
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = bb
p:
	if ac != 0 {
		goto a
	}
o:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bd = m.G0
	t = bd - 16
	m.G0 = t
	be = Fn1789(m, bc, t+12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bf == 0 {
		K = be
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bg, 16788227)
	a = m.M
	K = -1
q:
	m.G0 = t + 16
	if K != -1 {
		goto r
	}
	ad = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if ae == ad {
		af = ad
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = bi
s:
	if af != 0 {
		goto a
	}
r:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bk = m.G0
	u = bk - 16
	m.G0 = u
	bl = Fn1789(m, bj, u+12)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bm == 0 {
		L = bl
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bn, 16788227)
	a = m.M
	L = -1
t:
	m.G0 = u + 16
	if L != -1 {
		goto u
	}
	ag = 0
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if ah == ag {
		ai = ag
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bp
v:
	if ai != 0 {
		goto a
	}
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	br = m.G0
	v = br - 16
	m.G0 = v
	bs = Fn1789(m, bq, v+12)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bt == 0 {
		N = bs
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bu, 16788227)
	a = m.M
	N = -1
w:
	m.G0 = v + 16
	if N != -1 {
		goto x
	}
	aj = 0
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if ak == aj {
		al = aj
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bw
y:
	if al != 0 {
		goto a
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(w+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&8 != 0 {
		goto z
	}
	bz = m.G0
	b = bz - 16
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 19619644 {
		goto A
	}
	am = 16896318
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16980676
	*(*int32)(unsafe.Add(a, uint32(b))) = 16911565
	bD = Fn4454(m, bA, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
c:
	cT = Fn1024(m, H, I, J, K, L, N, w, x, y, z, A, B, C, O, E, F, Q, P)
	a = m.M
	return cT
a:
	return 0
e:
	aK = m.G0
	o = aK - 16
	m.G0 = o
	R = 1
	if l2 == 0 {
		p = R
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aL == 19611248 {
		goto C
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	p = 0
d:
	m.G0 = o + 16
	if p == 0 {
		goto a
	}
	goto b
f:
	if l2 == 0 {
		goto b
	}
	goto e
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aM == 0 {
		p = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 16911565
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = Fn4454(m, aO, 16804505, o)
	a = m.M
	p = aN
	goto d
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	an = 4
	bE = *(*int32)(unsafe.Add(a, uint32(x+an)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if bF&an != 0 {
		goto D
	}
	bG = m.G0
	c = bG - 16
	m.G0 = c
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	if x != 19619644 {
		goto E
	}
	ao = 16896318
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16980473
	*(*int32)(unsafe.Add(a, uint32(c))) = 16911565
	bK = Fn4454(m, bH, 16823403, c)
	a = m.M
	m.G0 = c + 16
	return 0
A:
	bB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	am = bC
	goto B
D:
	y = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	ap = 4
	bL = *(*int32)(unsafe.Add(a, uint32(y+ap)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+87))))
	if bM&ap != 0 {
		goto G
	}
	bN = m.G0
	d = bN - 16
	m.G0 = d
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	if y != 19619644 {
		goto H
	}
	aq = 16896318
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16980280
	*(*int32)(unsafe.Add(a, uint32(d))) = 16911565
	bR = Fn4454(m, bO, 16823403, d)
	a = m.M
	m.G0 = d + 16
	return 0
E:
	bI = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	ao = bJ
	goto F
G:
	z = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	ar = 4
	bS = *(*int32)(unsafe.Add(a, uint32(z+ar)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if bT&ar != 0 {
		goto J
	}
	bU = m.G0
	e = bU - 16
	m.G0 = e
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	if z != 19619644 {
		goto K
	}
	as = 16896318
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983891
	*(*int32)(unsafe.Add(a, uint32(e))) = 16911565
	bY = Fn4454(m, bV, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
H:
	bP = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aq = bQ
	goto I
J:
	A = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&16 != 0 {
		goto M
	}
	b1 = m.G0
	f = b1 - 16
	m.G0 = f
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if A != 19619644 {
		goto N
	}
	at = 16896318
O:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16983188
	*(*int32)(unsafe.Add(a, uint32(f))) = 16911565
	b5 = Fn4454(m, b2, 16823403, f)
	a = m.M
	m.G0 = f + 16
	return 0
K:
	bW = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	as = bX
	goto L
M:
	B = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	b6 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&16 != 0 {
		goto P
	}
	b8 = m.G0
	g = b8 - 16
	m.G0 = g
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if B != 19619644 {
		goto Q
	}
	au = 16896318
R:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16982777
	*(*int32)(unsafe.Add(a, uint32(g))) = 16911565
	cc = Fn4454(m, b9, 16823403, g)
	a = m.M
	m.G0 = g + 16
	return 0
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	at = b4
	goto O
P:
	C = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	cd = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&16 != 0 {
		goto S
	}
	cf = m.G0
	h = cf - 16
	m.G0 = h
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	if C != 19619644 {
		goto T
	}
	av = 16896318
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16982272
	*(*int32)(unsafe.Add(a, uint32(h))) = 16911565
	cj = Fn4454(m, cg, 16823403, h)
	a = m.M
	m.G0 = h + 16
	return 0
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(B+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	au = cb
	goto R
S:
	ck = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	cl = m.G0
	D = cl - 16
	m.G0 = D
	cm = Fn1789(m, ck, D+12)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cn == 0 {
		O = cm
		goto V
	}
	co = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, co, 16788227)
	a = m.M
	O = -1
V:
	m.G0 = D + 16
	if O != -1 {
		goto W
	}
	aw = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if ax == aw {
		ay = aw
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = cq
X:
	if ay != 0 {
		goto a
	}
W:
	E = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	cr = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+87))))
	if cs&8 != 0 {
		goto Y
	}
	ct = m.G0
	i = ct - 16
	m.G0 = i
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	if E != 19619644 {
		goto Z
	}
	az = 16896318
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16981450
	*(*int32)(unsafe.Add(a, uint32(i))) = 16911565
	cx = Fn4454(m, cu, 16823403, i)
	a = m.M
	m.G0 = i + 16
	return 0
T:
	ch = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	av = ci
	goto U
Y:
	F = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	cy = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if cz&8 != 0 {
		goto ab
	}
	cA = m.G0
	j = cA - 16
	m.G0 = j
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	if F != 19619644 {
		goto ac
	}
	aA = 16896318
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16817289
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16981063
	*(*int32)(unsafe.Add(a, uint32(j))) = 16911565
	cE = Fn4454(m, cB, 16823403, j)
	a = m.M
	m.G0 = j + 16
	return 0
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	az = cw
	goto aa
ab:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 17 <= aC {
		goto ae
	}
	P = aB
	Q = 0
	goto c
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	aA = cD
	goto ad
ae:
	n = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	aD = 4
	cF = *(*int32)(unsafe.Add(a, uint32(n+aD)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+87))))
	if cG&aD != 0 {
		goto af
	}
	cH = m.G0
	k = cH - 16
	m.G0 = k
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	if n != 19619644 {
		goto ag
	}
	aE = 16896318
ah:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16980664
	*(*int32)(unsafe.Add(a, uint32(k))) = 16911565
	cL = Fn4454(m, cI, 16823403, k)
	a = m.M
	m.G0 = k + 16
	return 0
af:
	if aC == 17 {
		P = aB
		Q = n
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	aF = 4
	cM = *(*int32)(unsafe.Add(a, uint32(G+aF)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+87))))
	if cN&aF != 0 {
		P = G
		Q = n
		goto c
	}
	cO = m.G0
	l = cO - 16
	m.G0 = l
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	if G != 19619644 {
		goto ai
	}
	aG = 16896318
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16980432
	*(*int32)(unsafe.Add(a, uint32(l))) = 16911565
	cS = Fn4454(m, cP, 16823403, l)
	a = m.M
	m.G0 = l + 16
	goto a
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	aE = cK
	goto ah
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	aG = cR
	goto aj
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, e, h, bt, x, G, H, i, ax, I, J, ay, K, bu, y, d int32
	var o, p, az, bv, aA, bw, aB, b, z, L, bx, by, aC, N, O, aD int32
	var aE, aF, P, aG, bz, aH, Q, R, q, bA, bB, aI, aJ, A, S, bC int32
	var bD, aK, T, U, aL, aM, aN, V, aO, bE, aP, W, X, r, bF, bG int32
	var aQ, aR, Y, aS, Z, aa, aT, aU, aV, ab, aW, bH, aX, ac, ad, aY int32
	var aZ, a0, ae, bI, af, bJ, bK, bL, a1, a2, bM, ag, s, ah, bN, a3 int32
	var a4, B, a5, a6, j, a7, a8, C, t, ai, a9, ba, k, aj, bb, ak int32
	var al, bc, bd, be, am, bf, bO, bg, an, ao, bP, bh, bi, bQ, ap, u int32
	var aq, bR, bj, bk, D, bl, bm, l, bn, bo, E, v, bp, bq, ar, bS int32
	var F, c int32
	var as, at, au, av, g, f, bT, bU, aw, w, n, br float64
	_, _ = bB, bG
	bs = m.G0
	e = bs - 64
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	G = l1 + 16
	H = bt + h
o:
	i = 0
	ax = Fn4625(m, G, h, l2, i, 19579488, i, 2, i, i, e+56)
	a = m.M
	if ax == i {
		c = i
		goto a
	}
	I = ax
	J = H
w:
	ay = 0
	if J != 0 {
		goto x
	}
	y = 0
	d = ay
p:
	if y != 0 {
		goto y
	}
	o = 19674560
z:
	p = Fn1056(m, o)
	a = m.M
	if p != 0 {
		b = p
		goto q
	}
	az = 0
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if aA == az {
		aB = az
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bw
A:
	if aB == 0 {
		b = o
		goto q
	}
	c = 0
a:
	m.G0 = e + 64
	return c
v:
	x = l1 + 16
	if x == 0 {
		G = x
		H = h
		goto o
	}
	if 3 <= uint32(h) {
		G = x
		H = h
		goto o
	}
	I = x
	J = h
	goto w
x:
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 1 {
		goto B
	}
	if K != 0 {
		y = K
		d = ay
		goto p
	}
B:
	bu = *(*int32)(unsafe.Add(a, uint32(I+4)))
	y = K
	d = bu
	goto p
y:
	o = y
	goto z
q:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if L == 0 {
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L+72)))
	if bx != 0 {
		goto d
	}
	if z == 19579228 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(L+132)))
	if by != 0 {
		goto d
	}
	aC = 19579228
	N = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if N != 0 {
		goto D
	}
	O = z
E:
	if O != aC {
		goto F
	}
	R = 1
r:
	if R != 0 {
		goto d
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	q = 0
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = Fn4454(m, bA, 16952565, e)
	a = m.M
	if p == q {
		c = q
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		c = q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		c = q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = q
	goto a
d:
	if d == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	S = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if S == 0 {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S+72)))
	if bC != 0 {
		goto c
	}
	if A == 19579228 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S+132)))
	if bD != 0 {
		goto c
	}
	aK = 19579228
	T = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if T != 0 {
		goto H
	}
	U = A
I:
	if U != aK {
		goto J
	}
	X = 1
s:
	if X != 0 {
		goto c
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	r = 0
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = Fn4454(m, bF, 16952621, e+16)
	a = m.M
	if p == r {
		c = r
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		c = r
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	if aR != 0 {
		c = r
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = r
	goto a
f:
	R = Q
	goto r
D:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aF < 1 {
		Q = aE
		goto f
	}
	P = N + 16
	aG = aF
K:
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if bz == aC {
		goto L
	}
	aH = aG + -1
	if aH == 0 {
		Q = aE
		goto f
	}
	P = P + 4
	aG = aH
	goto K
M:
	Q = 0
	goto f
F:
	aD = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if aD != 0 {
		O = aD
		goto E
	}
	goto M
L:
	R = 1
	goto r
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Y == 19579228 {
		goto N
	}
	aS = 19579228
	Z = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if Z != 0 {
		goto O
	}
	aa = Y
P:
	if aa != aS {
		goto Q
	}
	ad = 1
t:
	if ad == 0 {
		goto R
	}
N:
	as = *(*float64)(unsafe.Add(a, uint32(b+16)))
	at = *(*float64)(unsafe.Add(a, uint32(b+8)))
	if p == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	a0 = 0
	ae = base.B2i32(d != a0)
	bI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bI+48)))
	if af == a0 {
		goto S
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af+72)))
	if bJ != 0 {
		k = ae
		g = as
		f = at
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af+132)))
	if bK != 0 {
		k = ae
		g = as
		f = at
		goto b
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = o
	bL = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[17]))
	a2 = e + 48
	bM = m.G0
	ag = bM - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a2
	s = Fn3324(m, 16952565, a2)
	a = m.M
	if s != 0 {
		goto T
	}
	C = -1
h:
	m.G0 = ag + 16
	if C == 0 {
		k = ae
		g = as
		f = at
		goto b
	}
	c = bL
	goto a
i:
	X = W
	goto s
H:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aN < 1 {
		W = aM
		goto i
	}
	V = T + 16
	aO = aN
U:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE == aK {
		goto V
	}
	aP = aO + -1
	if aP == 0 {
		W = aM
		goto i
	}
	V = V + 4
	aO = aP
	goto U
W:
	W = 0
	goto i
J:
	aL = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aL != 0 {
		U = aL
		goto I
	}
	goto W
V:
	X = 1
	goto s
b:
	if d != 0 {
		goto X
	}
	w = f
	n = g
e:
	ar = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	F = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l0, ar)
	a = m.M
	if F == ar {
		c = ar
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(F+8))) = w
	if k != 0 {
		goto Y
	}
	br = n
Z:
	*(*float64)(unsafe.Add(a, uint32(F+16))) = br
	c = F
	goto a
R:
	t = Fn578(m, b)
	a = m.M
	if t != 0 {
		goto aa
	}
	c = 0
	goto a
j:
	ad = ac
	goto t
O:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aV < 1 {
		ac = aU
		goto j
	}
	ab = Z + 16
	aW = aV
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bH == aS {
		goto ac
	}
	aX = aW + -1
	if aX == 0 {
		ac = aU
		goto j
	}
	ab = ab + 4
	aW = aX
	goto ab
ad:
	ac = 0
	goto j
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if aT != 0 {
		aa = aT
		goto P
	}
	goto ad
ac:
	ad = 1
	goto t
T:
	ah = 0
	bN = *(*int32)(unsafe.Add(a, _consts[18]))
	if a1 != 0 {
		goto ae
	}
	a3 = bN
af:
	a4 = 0
	B = Fn3700(m, s, a3, 1, a4, a4)
	a = m.M
	if B != 0 {
		goto ag
	}
	j = -1
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		C = j
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		C = j
		goto h
	}
	Fn2323(m, s)
	a = m.M
	C = j
	goto h
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		j = ah
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		j = ah
		goto k
	}
	Fn2323(m, B)
	a = m.M
	j = ah
	goto k
ae:
	a3 = a1
	goto af
aa:
	au = Fn1450(m, t)
	a = m.M
	av = float64(0)
	ai = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		k = ai
		g = av
		f = au
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		k = ai
		g = av
		f = au
		goto b
	}
	Fn2323(m, t)
	a = m.M
	k = ai
	g = av
	f = au
	goto b
X:
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj == 19579228 {
		goto ah
	}
	bb = 19579228
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if ak != 0 {
		goto ai
	}
	al = aj
aj:
	if al != bb {
		goto ak
	}
	ao = 1
u:
	if ao == 0 {
		goto al
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	bP = 0
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	bi = e + 32
	bQ = m.G0
	ap = bQ - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bi
	u = Fn3324(m, 16952621, bi)
	a = m.M
	if u != 0 {
		goto am
	}
	E = -1
l:
	m.G0 = ap + 16
	if E != 0 {
		c = bP
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(d+16)))
	bU = *(*float64)(unsafe.Add(a, uint32(d+8)))
	w = base.F64_sub(f, bT)
	n = bU
	goto e
al:
	v = Fn578(m, d)
	a = m.M
	if v != 0 {
		goto an
	}
	c = 0
	goto a
m:
	ao = an
	goto u
ai:
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if be < 1 {
		an = bd
		goto m
	}
	am = ak + 16
	bf = be
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if bO == bb {
		goto ap
	}
	bg = bf + -1
	if bg == 0 {
		an = bd
		goto m
	}
	am = am + 4
	bf = bg
	goto ao
aq:
	an = 0
	goto m
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if bc != 0 {
		al = bc
		goto aj
	}
	goto aq
ap:
	ao = 1
	goto u
am:
	aq = 0
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	if bh != 0 {
		goto ar
	}
	bj = bR
as:
	bk = 0
	D = Fn3700(m, u, bj, 1, bk, bk)
	a = m.M
	if D != 0 {
		goto at
	}
	l = -1
n:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		E = l
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		E = l
		goto l
	}
	Fn2323(m, u)
	a = m.M
	E = l
	goto l
at:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		l = aq
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		l = aq
		goto n
	}
	Fn2323(m, D)
	a = m.M
	l = aq
	goto n
ar:
	bj = bh
	goto as
an:
	aw = Fn1450(m, v)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		w = f
		n = aw
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		w = f
		n = aw
		goto e
	}
	Fn2323(m, v)
	a = m.M
	w = f
	n = aw
	goto e
Y:
	br = base.F64_add(g, n)
	goto Z
}
func Fn1303(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, bM, b, c, ah, bN, bO, O, ai, bP, i, d, aj, ak, al, am int32
	var p, j, bQ, an, bR, ao, bS, ap, bT, x, aq, ar, P, as, at, au int32
	var Q, R, bU, S, av, aw, ax, ay, az, h, y, bV, aA, bW, aB, bX int32
	var aC, bY, z, aD, aE, aF, aG, aH, T, aI, bZ, U, aJ, aK, aL, aM int32
	var aN, q, k, b0, aO, b1, aP, b2, aQ, b3, A, aR, aS, V, aT, aU int32
	var W, X, b4, Y, aV, e, aW, B, b5, Z, b6, b7, aX, w, C, b8 int32
	var aY, aZ, a0, a1, a2, r, a3, a4, b9, a5, a6, a7, ca, a8, cb, D int32
	var l, f, g, cc, aa, a9, ba, cd, bb, E, bc, ce, cf, bd, be, n int32
	var F, cg, bf, bg, bh, bi, bj, ch, ab, ac, bk, ci, G, bl, bm, H int32
	var bn, bo, ad, cj, s, bp, ck, cl, bq, br, cm, t, bs, cn, co, bt int32
	var I, bu, bv, bw, cp, cq, bx, by, o, J, cr, bz, bA, bB, bC, bD int32
	var cs, ae, af, bE, ct, K, bF, bG, L, bH, bI, ag, bJ, cu, u, bK int32
	var cv, cw, bL, v int32
	N = 0
	bM = m.G0
	b = bM - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if c == N {
		f = N
		goto e
	}
	ah = 0
	bN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+87))))
	if bO&16 == ah {
		f = ah
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if O&32 == 0 {
		goto r
	}
	if O&64 != 0 {
		goto s
	}
	ai = 28
t:
	i = c + ai
u:
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < 1 {
		goto v
	}
	switch int32(uint32(O)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aK = d & 3
	aL = 0
	if uint32(d) < 4 {
		aS = aL
		V = aL
		goto y
	}
	aM = 0
	aN = aM
	q = i
	k = 2
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b0 == 47 {
		goto A
	}
	aO = aN
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b1 == 47 {
		goto C
	}
	aP = aO
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b2 == 47 {
		goto E
	}
	aQ = aP
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b3 == 47 {
		goto G
	}
	A = aQ
H:
	aR = k + 4
	if aM-d&2147483644+aR != 2 {
		aN = A
		q = q + 16
		k = aR
		goto z
	}
	if aK == 0 {
		e = A
		goto a
	}
	aS = A
	V = k + 2
y:
	aT = aS
	aU = aK
	W = i + V<<2
	X = V + 1
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b4 == 47 {
		goto J
	}
	Y = aT
K:
	aV = aU + -1
	if aV != 0 {
		aT = Y
		aU = aV
		W = W + 4
		X = X + 1
		goto I
	}
	e = Y
a:
	if e != 0 {
		goto L
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
M:
	f = c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if g == 0 {
		aa = N
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aa = base.B2i32(cc == 19610276)
N:
	if f != 0 {
		goto l
	}
	if aa != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if a9 != 0 {
		goto O
	}
	ba = 19619644
P:
	cd = Fn2333(m, ba)
	a = m.M
	v = cd
b:
	m.G0 = b + 48
	return v
r:
	bP = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = bP
	goto u
s:
	ai = 20
	goto t
L:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e != 0 {
		goto m
	}
	if d < B {
		goto m
	}
	b5 = Fn3457(m, c)
	a = m.M
	l = b5
c:
	if l != 0 {
		f = l
		goto e
	}
	v = 0
	goto b
w:
	aw = d & 3
	ax = 0
	if uint32(d) < 4 {
		aE = ax
		aF = ax
		goto Q
	}
	ay = 0
	az = ay
	h = 2
R:
	y = i + h
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(y+-2))))
	if bV == 47 {
		goto S
	}
	aA = az
T:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	if bW == 47 {
		goto U
	}
	aB = aA
V:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bX == 47 {
		goto W
	}
	aC = aB
X:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if bY == 47 {
		goto Y
	}
	z = aC
Z:
	aD = h + 4
	if ay-d&2147483644+aD != 2 {
		az = z
		h = aD
		goto R
	}
	if aw == 0 {
		e = z
		goto a
	}
	aE = z
	aF = h + 2
Q:
	aG = aE
	aH = aw
	T = aF
aa:
	aI = T + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	if bZ == 47 {
		goto ab
	}
	U = aG
ac:
	aJ = aH + -1
	if aJ != 0 {
		aG = U
		aH = aJ
		T = aI
		goto aa
	}
	e = U
	goto a
x:
	aj = d & 3
	ak = 0
	if uint32(d) < 4 {
		ar = ak
		P = ak
		goto ad
	}
	al = 0
	am = al
	p = i
	j = 2
ae:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bQ == 47 {
		goto af
	}
	an = am
ag:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if bR == 47 {
		goto ah
	}
	ao = an
ai:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if bS == 47 {
		goto aj
	}
	ap = ao
ak:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if bT == 47 {
		goto al
	}
	x = ap
am:
	aq = j + 4
	if al-d&2147483644+aq != 2 {
		am = x
		p = p + 8
		j = aq
		goto ae
	}
	if aj == 0 {
		e = x
		goto a
	}
	ar = x
	P = j + 2
ad:
	as = 1
	at = ar
	au = aj
	Q = i + P<<(uint(as)%32)
	R = P + as
an:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if bU == 47 {
		goto ao
	}
	S = at
ap:
	av = au + -1
	if av != 0 {
		at = S
		au = av
		Q = Q + 2
		R = R + 1
		goto an
	}
	e = S
	goto a
af:
	an = j + -1
	goto ag
ah:
	ao = j
	goto ai
aj:
	ap = j + 1
	goto ak
al:
	x = j + 2
	goto am
ao:
	S = R
	goto ap
S:
	aA = h + -1
	goto T
U:
	aB = h
	goto V
W:
	aC = h + 1
	goto X
Y:
	z = h + 2
	goto Z
ab:
	U = aI
	goto ac
A:
	aO = k + -1
	goto B
C:
	aP = k
	goto D
E:
	aQ = k + 1
	goto F
G:
	A = k + 2
	goto H
J:
	Y = X
	goto K
m:
	if e < 0 {
		goto aq
	}
	if d < B {
		goto ar
	}
	Z = B
as:
	if -1 < Z {
		goto at
	}
aq:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b7, 16906276)
	a = m.M
	l = b6
	goto c
at:
	aX = 19697544
	if d < e {
		D = aX
		goto d
	}
	if B <= e {
		D = aX
		goto d
	}
	w = Z - e
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if C&64 == 0 {
		goto au
	}
	if C&32 == 0 {
		goto av
	}
	aY = c + 20
aw:
	aZ = aY + e
	if w != 1 {
		goto ax
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	a1 = a0 & 255
	if a0 < 0 {
		goto ay
	}
	a2 = a1*24 + 19724404
az:
	l = a2
	goto c
ar:
	Z = d
	goto as
d:
	l = D
	goto c
au:
	a6 = c + 28
	a7 = int32(uint32(C)>>2) & 7
	if C&32 != 0 {
		a8 = a6
		goto aA
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = ca
aA:
	cb = Fn3316(m, a7, a8+a7*e, w)
	a = m.M
	D = cb
	goto d
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aY = b8
	goto aw
ax:
	r = Fn3297(m, w, 127)
	a = m.M
	if r != 0 {
		goto aB
	}
	l = 0
	goto c
ay:
	a2 = a1<<5 + 19723380
	goto az
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if a3&32 == 0 {
		goto aC
	}
	if a3&64 != 0 {
		goto aD
	}
	a4 = 28
aE:
	a5 = r + a4
aF:
	if w == 0 {
		D = r
		goto d
	}
	base.MemoryCopy(m, a5, aZ, w)
	l = r
	goto c
aC:
	b9 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	a5 = b9
	goto aF
aD:
	a4 = 20
	goto aE
l:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bb != 0 {
		goto aG
	}
	E = 19619644
aH:
	if base.B2i32(f != 0)&aa != 1 {
		goto aI
	}
	bc = b + 44
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	if g != 0 {
		goto aJ
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	ad = -1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	cj = m.G0
	s = cj - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	bp = s + 12
	Fn3245(m, bp)
	a = m.M
	ck = Fn3325(m, bp, 17015395, b)
	a = m.M
	if -1 < ck {
		goto aK
	}
	Fn3249(m, s+12)
	a = m.M
	bq = 0
aL:
	m.G0 = s + 48
	I = bq
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		v = I
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		v = I
		goto b
	}
	Fn2323(m, f)
	a = m.M
	v = I
	goto b
O:
	ba = a9
	goto P
aG:
	E = bb
	goto aH
aN:
	bw = b + 44
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	if g != 0 {
		goto aO
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	ag = -1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	bJ = b + 32
	cu = m.G0
	u = cu - 48
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bJ
	bK = u + 12
	Fn3245(m, bK)
	a = m.M
	cv = Fn3325(m, bK, 17015381, bJ)
	a = m.M
	if -1 < cv {
		goto aP
	}
	Fn3249(m, u+12)
	a = m.M
	bL = 0
aQ:
	m.G0 = u + 48
	v = bL
	goto b
aI:
	if f == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	br = b + 16
	cm = m.G0
	t = cm - 48
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = br
	bs = t + 12
	Fn3245(m, bs)
	a = m.M
	cn = Fn3325(m, bs, 17017173, br)
	a = m.M
	if -1 < cn {
		goto aR
	}
	Fn3249(m, t+12)
	a = m.M
	bt = 0
aS:
	m.G0 = t + 48
	I = bt
	goto aM
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+84)))
	bd = cf & 16777216
	if bd != 0 {
		n = g
		goto p
	}
	be = Fn509(m, g)
	a = m.M
	if be != 0 {
		n = be
		goto p
	}
	ad = -1
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(F) {
		goto aT
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n+12)))
	H = cg * (1 - F&3)
f:
	if bd != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	ad = H
	goto n
aT:
	bf = 3
	bg = int32(uint32(F) >> (uint(bf) % 32))
	bh = F & bf
	bi = 1 - bh
	bj = bg<<2 + n
	ch = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	ab = ch
	ac = bj + 4
	bk = bg + -1
aU:
	if 4 <= uint32(ab) {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	G = ci | ab<<30
	bl = bk + -1
	if 0 < bl {
		ab = G
		ac = ac + -4
		bk = bl
		goto aU
	}
	if G < 0 {
		goto aV
	}
	H = G * bi
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bi
	H = -1
	goto f
aV:
	if uint32(bh) < 2 {
		goto h
	}
	bm = -2147483648
	if G == bm {
		H = bm
		goto f
	}
	goto h
aK:
	cl = Fn3264(m, s+12)
	a = m.M
	bq = cl
	goto aL
aR:
	co = Fn3264(m, t+12)
	a = m.M
	bt = co
	goto aS
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+84)))
	bx = cq & 16777216
	if bx != 0 {
		o = g
		goto q
	}
	by = Fn509(m, g)
	a = m.M
	if by != 0 {
		o = by
		goto q
	}
	ag = -1
	goto o
q:
	J = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 15 < uint32(J) {
		goto aW
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o+12)))
	L = cr * (1 - J&3)
i:
	if bx != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto j
	}
	Fn2323(m, o)
	a = m.M
j:
	ag = L
	goto o
aW:
	bz = 3
	bA = int32(uint32(J) >> (uint(bz) % 32))
	bB = J & bz
	bC = 1 - bB
	bD = bA<<2 + o
	cs = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	ae = cs
	af = bD + 4
	bE = bA + -1
aX:
	if 4 <= uint32(ae) {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	K = ct | ae<<30
	bF = bE + -1
	if 0 < bF {
		ae = K
		af = af + -4
		bE = bF
		goto aX
	}
	if K < 0 {
		goto aY
	}
	L = K * bC
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bC
	L = -1
	goto i
aY:
	if uint32(bB) < 2 {
		goto k
	}
	bG = -2147483648
	if K == bG {
		L = bG
		goto i
	}
	goto k
aP:
	cw = Fn3264(m, u+12)
	a = m.M
	bL = cw
	goto aQ
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, N, O, i, P, aV, e, Q, aW, y, R, aX, aY, aZ, a0 int32
	var a1, a2, r, a3, a4, S, f, T, U, z, A, a5, g, B, a6, a7 int32
	var a8, V, W, j, a9, X, Y, ba, Z, bb, aa, ab, bc, ac, ad, ae int32
	var bd, o, af, ag, ah, s, t, C, be, u, D, bf, bg, bh, ai, p int32
	var aj, h, v, ak, E, al, bi, bj, k, am, bk, an, d, ao, ap, F int32
	var aq, ar, bl, bm, as, at, b, au, bn, l, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, w, aF, aG, q, aH, aI, G, aJ, aK, bo, bp, bq int32
	var x, aL, aM, aN, H, aO, br, aP, bs, aQ, I, J, aR, bt, bu, bv int32
	var bw, aS, K, aT, n int32
	var L int64
	_ = bc
	aU = m.G0
	c = aU - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
u:
	if l2 != 0 {
		e = l2
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	e = aV
v:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
w:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+27))))
	if aW&4 == 0 {
		f = 19619644
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = 4
	aX = *(*int32)(unsafe.Add(a, uint32(y+R)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&R != 0 {
		goto y
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	r = 0
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&16 != 0 {
		goto z
	}
	S = 19619644
A:
	f = S
x:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
B:
	U = 0
	z = 19702160
	A = c + 12
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B == 19614240 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if a6&536870912 != 0 {
		goto c
	}
	a7 = Fn2866(m, B, 19614240)
	a = m.M
	if a7 != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
i:
	m.G0 = g + 16
	if C < 0 {
		l = U
		goto j
	}
	be = m.G0
	u = be - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D == 19614240 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if bf&536870912 != 0 {
		goto d
	}
	bg = Fn2866(m, D, 19614240)
	a = m.M
	if bg != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2698)
	a = m.M
	d = 0
a:
	m.G0 = u + 16
	if d == 0 {
		l = U
		goto j
	}
	ao = 19605664
	ap = 0
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	if F&4 == ap {
		at = aq
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	bl = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = bl + bm
	at = aq + as<<2 + (as+3)&-4 + 4
C:
	b = Fn4589(m, at, (int32(uint32(F)>>14)&1+base.B2i32(F&24 != ap))<<3)
	a = m.M
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ao
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = au + 1
D:
	Fn2386(m, b)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bn&4 == 0 {
		goto k
	}
	Fn2054(m, b, ao)
	a = m.M
k:
	if b != 0 {
		goto E
	}
	l = d
j:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	if aw != 0 {
		goto l
	}
	Fn2323(m, l1)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	if ay != 0 {
		goto m
	}
	Fn2323(m, l0)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto n
	}
	Fn2323(m, i)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	q = 0
	if l == q {
		n = q
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		n = q
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		n = q
		goto b
	}
	Fn2323(m, l)
	a = m.M
	n = q
b:
	m.G0 = c + 16
	return n
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if !(0 < aZ) {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a1, 16906327)
		a = m.M
		r = a0
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	r = a2
	goto h
z:
	S = r
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	aJ = 24
	*(*int32)(unsafe.Add(a, uint32(b+aJ))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(b+aK))) = i
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b+44))) = L
	*(*int64)(unsafe.Add(a, uint32(b+28))) = L
	*(*int64)(unsafe.Add(a, uint32(b+56))) = L
	*(*int32)(unsafe.Add(a, uint32(b+72))) = G
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 627
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if bp&134217744 != aK {
	}
	bq = 0
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	aL = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	aM = aL + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	H = b + -8
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = b + -4
	br = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN | br&3
	aP = x + 3824
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = H
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))))
	if aQ == bq {
		n = b
		goto b
	}
	I = aQ
	J = x + 4464
F:
	if I&1 == 0 {
		goto G
	}
	aR = 0
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, aR, b, aR)
	a = m.M
	if !(-1 < bu) {
		bv = *(*int32)(unsafe.Add(a, uint32(b+20)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = bv
		*(*int32)(unsafe.Add(a, uint32(c))) = 16970115
		bw = m.G0
		aS = 16
		K = bw - aS
		m.G0 = K
		*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
		Fn4472(m, 16850923, c, 0)
		a = m.M
		m.G0 = K + aS
	}
G:
	aT = int32(uint32(I)>>1) & 127
	if aT != 0 {
		I = aT
		J = J + 4
		goto F
	}
	n = b
	goto b
c:
	a8 = *(*int32)(unsafe.Add(a, _consts[19]))
	if a8 != 19646544 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	if V != -1 {
		ae = V
		goto q
	}
H:
	W = Fn2347(m, z)
	a = m.M
	if W != -1 {
		ae = W
		goto q
	}
	j = Fn4477(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	if a9 == X {
		goto I
	}
	Fn4456(m, j)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
	goto i
q:
	bd = Fn1934(m, l1, z, ae, g+12)
	a = m.M
	if bd != -3 {
		goto J
	}
	s = 0
	t = -1
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = s
	C = t
	goto i
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Y != 19614240 {
		goto K
	}
	aa = 17017318
	ab = X
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	bc = Fn4454(m, ab, aa, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
	goto f
K:
	ba = Fn2866(m, Y, 19614240)
	a = m.M
	if ba != 0 {
		goto M
	}
	Z = 17017359
N:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = Z
	ab = bb
	goto L
M:
	Z = 17017318
	goto N
J:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		af = 0
		s = af
		t = af
		goto g
	}
	ag = 1
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		s = o
		t = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	s = o
	t = ag
	goto g
d:
	bh = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = Fn1934(m, l1, 19699392, bh, u+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if p == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if aj < 1073741824 {
		goto P
	}
	h = p | 1
Q:
	if ai != -3 {
		goto R
	}
	d = 0
	goto a
S:
	E = h & -2
	al = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if al == 19619052 {
		goto T
	}
	bi = Fn2866(m, al, 19619052)
	a = m.M
	if bi == 0 {
		k = E
		goto U
	}
T:
	bj = *(*int32)(unsafe.Add(a, uint32(E+8)))
	k = bj
U:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
V:
	if h&1 != 0 {
		d = k
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	an = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		d = k
		goto a
	}
	Fn2323(m, h)
	a = m.M
	d = k
	goto a
r:
	v = Fn4081(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	d = v
	goto a
R:
	if h != 1 {
		goto S
	}
	goto r
O:
	if ai != -3 {
		goto r
	}
	d = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	h = p
	goto Q
}
func Fn1840(m *base.Module, l0 int32, l1 int32) float64 {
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
	aV = *(*int32)(unsafe.Add(a, uint32(aj&7<<(uint(w)%32))+uint32(_consts[27])))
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
func Fn1854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, bY, d, bZ, b0, b1, b2, b3, Y, b4, b5, b6, b7, e, ax, ay int32
	var Z, o, b8, b9, B, C, ca, cb, u, cc, az, D, aa, aA, aB, ab int32
	var E, ac, v, f, cd, ce, cf, cg, F, G, ch, ci, aC, w, cj, aD int32
	var ad, p, aE, aF, aG, H, aH, aI, k, aJ, I, J, aK, ck, aL, cl int32
	var K, aM, L, aN, aO, aP, ae, af, aQ, cm, cn, aR, aS, aT, N, aU int32
	var x, aV, aW, b, co, cp, y, cq, O, P, cr, cs, aX, aY, aZ, ag int32
	var a0, a1, g, ct, cu, cv, cw, a2, a3, a4, a5, ah, a6, cx, a7, cy int32
	var Q, a8, R, ai, aj, cz, a9, ba, cA, cB, bb, bc, cC, ak, bd, be int32
	var cD, cE, q, S, al, am, cF, bf, bg, cG, cH, bh, bi, an, bj, bk int32
	var cI, cJ, cK, r, h, bl, bm, c, bn, ao, ap, bo, cL, bp, bq, cM int32
	var cN, br, bs, aq, bt, bu, cO, cP, cQ, s, bv, ar, as, bw, cR, bx int32
	var by, cS, cT, bz, bA, cU, at, bB, bC, cV, cW, t, i, bD, bE, cX int32
	var T, U, cY, cZ, bF, bG, bH, au, bI, bJ, j, c0, c1, c2, c3, bK int32
	var bL, bM, bN, av, bO, c4, bP, c5, V, bQ, W, bR, bS, z, X, bT int32
	var bU, l int32
	var n, bV, bW, aw, bX int64
	_, _, _ = cc, cf, cj
	A = 0
	bY = m.G0
	d = bY - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&1 == A {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&1 != 0 {
		goto y
	}
x:
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b3, 16863551)
	a = m.M
	l = A
a:
	m.G0 = d + 16
	return l
y:
	Y = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	b6 = Fn1855(m, l0, l1, d+12, d+Y)
	a = m.M
	if b6 < 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = Fn1848(m, b7, 1)
	a = m.M
	if e == 0 {
		goto b
	}
	ax = 3
	ay = 2
	Z = base.B2i32(b5&ax == ay) ^ base.B2i32(b4&ax == ay)
	if Z != 0 {
		goto z
	}
	k = e
A:
	aJ = 8
	I = *(*int32)(unsafe.Add(a, uint32(l1+aJ)))
	J = *(*int32)(unsafe.Add(a, uint32(k+aJ)))
	if 15 < uint32(I|J) {
		goto B
	}
	aK = 12
	ck = *(*int32)(unsafe.Add(a, uint32(l1+aK)))
	aL = 3
	cl = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	x = ck*(I&aL+-1) + cl*(1-J&aL)
k:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto l
	}
	Fn2323(m, k)
	a = m.M
l:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cp&3 != 2 {
		goto C
	}
	if 0 <= x {
		goto m
	}
n:
	if Z == 0 {
		goto D
	}
	R = 19674576
	ai = *(*int32)(unsafe.Add(a, _consts[28]))
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(ai|aj) {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a9 = 1
	ba = 3
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	cB = Fn1835(m, base.I64_extend_i32_s(cz*(a9-aj&ba))-base.I64_extend_i32_s(cA*(a9-ai&ba)))
	a = m.M
	q = cB
c:
	h = q
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	if bm != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 0 {
		goto G
	}
	bn = 8
	ao = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	if 15 < uint32(ao|ap) {
		goto H
	}
	bo = 12
	cL = *(*int32)(unsafe.Add(a, uint32(l1+bo)))
	bp = 1
	bq = 3
	cM = *(*int32)(unsafe.Add(a, uint32(c+bo)))
	cN = Fn1835(m, base.I64_extend_i32_s(cL*(bp-ao&bq))+base.I64_extend_i32_s(cM*(bp-ap&bq)))
	a = m.M
	s = cN
d:
	i = s
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	if i == 0 {
		goto b
	}
	cX = 0
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	if U == cX {
		goto J
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31]))) = cZ + -1
	Fn2386(m, U)
	a = m.M
	j = U
K:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = i
	*(*int32)(unsafe.Add(a, uint32(j+16))) = h
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+85))))
	if c1&64 != 0 {
		goto L
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+85))))
	if c3&64 == 0 {
		V = j
		goto g
	}
L:
	bK = *(*int32)(unsafe.Add(a, _consts[12]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+3836)))
	bM = bL + 4
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	av = j + -8
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	bO = j + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN | c4&3
	bP = bK + 3824
	c5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM))) = av
	bQ = j
M:
	l = bQ
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto j
	}
	Fn2323(m, W)
	a = m.M
j:
	z = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == z {
		l = z
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		l = z
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		l = z
		goto a
	}
	Fn2323(m, X)
	a = m.M
	l = z
	goto a
z:
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(o) {
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	n = 0 - base.I64_extend_i32_s(b8*(1-o&3))
	if 1029 < uint64(n+5) {
		goto O
	}
	v = base.I32_wrap_i64(n)<<4 + 19674560
h:
	H = v
q:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto r
	}
	Fn2323(m, e)
	a = m.M
r:
	if H == 0 {
		goto b
	}
	k = H
	goto A
N:
	f = int32(uint32(o) >> 3)
	if f < 536870909 {
		goto P
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ce, 16845704)
	a = m.M
	p = cd
s:
	if p != 0 {
		goto Q
	}
	H = 0
	goto q
O:
	if uint64(n+-1073741824) < 18446744071562067969 {
		goto R
	}
	b9 = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	if C == b9 {
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33]))) = cb + -1
	Fn2386(m, C)
	a = m.M
	D = C
T:
	aa = base.I32_wrap_i64(n)
	aA = aa >> 31
	*(*int32)(unsafe.Add(a, uint32(D+12))) = aa ^ aA - aA
	aB = 8
	*(*int32)(unsafe.Add(a, uint32(D+aB))) = int32(uint32(aa)>>30)&2 | aB
	v = D
	goto h
R:
	bV = n >> 63
	bW = n ^ bV - bV
	if uint64(bW) < 1152921504606846976 {
		goto U
	}
	ab = 3
V:
	E = Fn1781(m, ab)
	a = m.M
	if E != 0 {
		goto W
	}
	v = 0
	goto h
S:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		cc = Fn4493(m)
		a = m.M
		v = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = az + 1
X:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	D = u
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ab<<3 | base.I32_wrap_i64(int64(uint64(n)>>62))&2
	ac = E + 12
	aw = bW
Y:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(aw) & 1073741823
	bX = int64(uint64(aw) >> 30)
	if bX != 0 {
		ac = ac + 4
		aw = bX
		goto Y
	}
	v = E
	goto h
U:
	ab = 2
	goto V
Q:
	aE = p + 8
	*(*int32)(unsafe.Add(a, uint32(aE))) = o & -5
	aF = f << 2
	if aF == 0 {
		goto Z
	}
	aG = 12
	base.MemoryCopy(m, p+aG, e+aG, aF)
Z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 2 - o&3 | o&-8
	H = p
	goto q
P:
	cf = base.B2i32(1 < uint32(f))
	if 1 < uint32(f) {
		goto t
	}
	cg = 0
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	if G == cg {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33]))) = ci + -1
	Fn2386(m, G)
	a = m.M
	ad = G
aa:
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = f<<3 | base.B2i32(f == 0)
	p = ad
	goto s
t:
	if 1 < uint32(f) {
		goto ab
	}
	aC = 1
ac:
	w = Fn2589(m, aC<<2+12)
	a = m.M
	if w == 0 {
		cj = Fn4493(m)
		a = m.M
		p = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19610276
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aD + 1
ad:
	Fn2386(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 1
	ad = w
	goto aa
ab:
	aC = f
	goto ac
B:
	K = 3
	aM = J & K
	L = int32(uint32(J) >> (uint(K) % 32))
	aN = (I&K+-1)*int32(uint32(I)>>(uint(K)%32)) + (1-aM)*L
	if aN != 0 {
		x = aN
		goto k
	}
	aO = 0
	if L == aO {
		N = aO
		goto u
	}
	aP = L<<2 + 8
	ae = k + aP
	af = l1 + aP
	aQ = L + 1
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	aR = cm - cn
	if aR != 0 {
		N = aR
		goto u
	}
	aS = -4
	aT = aQ + -1
	if 2 <= aT {
		ae = ae + aS
		af = af + aS
		aQ = aT
		goto ae
	}
	N = 0
u:
	if aM == 2 {
		goto af
	}
	aU = N
ag:
	x = aU
	goto k
af:
	aU = 0 - N
	goto ag
m:
	if x != 0 {
		goto ah
	}
	if co&1 != 0 {
		goto n
	}
ah:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = 0
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	if P == cq {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[30]))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31]))) = cs + -1
	Fn2386(m, P)
	a = m.M
	g = P
aj:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = y
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	ct = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+85))))
	if cu&64 != 0 {
		goto ak
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+85))))
	if cw&64 == 0 {
		Q = g
		goto i
	}
ak:
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+3836)))
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ah = g + -8
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah
	a6 = g + -4
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 | cx&3
	a7 = a2 + 3824
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	a8 = g
al:
	l = a8
	goto a
C:
	if 0 < x {
		goto n
	}
	goto m
i:
	a8 = Q
	goto al
ai:
	aX = Fn4590(m, 19637168, 2)
	a = m.M
	if aX != 0 {
		g = aX
		goto aj
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto v
	}
	Fn2323(m, b)
	a = m.M
v:
	ag = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		Q = ag
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		Q = ag
		goto i
	}
	Fn2323(m, y)
	a = m.M
	Q = ag
	goto i
D:
	S = 19674576
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(al|am) {
		goto am
	}
	cF = *(*int32)(unsafe.Add(a, _consts[29]))
	bf = 1
	bg = 3
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cH = Fn1835(m, base.I64_extend_i32_s(cF*(bf-al&bg))+base.I64_extend_i32_s(cG*(bf-am&bg)))
	a = m.M
	r = cH
e:
	h = r
	goto F
E:
	bb = 3
	bc = ai & bb
	if aj&bb != 2 {
		goto an
	}
	if bc != 2 {
		goto ao
	}
	cC = Fn1857(m, R, b)
	a = m.M
	q = cC
	goto c
an:
	if bc != 2 {
		goto ap
	}
	cD = Fn1858(m, b, R)
	a = m.M
	q = cD
	goto c
ao:
	ak = Fn1858(m, b, R)
	a = m.M
	if ak == 0 {
		q = 0
		goto c
	}
	bd = ak + 8
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 2 - be&3 | be&-8
	q = ak
	goto c
ap:
	cE = Fn1857(m, b, R)
	a = m.M
	q = cE
	goto c
am:
	bh = 3
	bi = al & bh
	if am&bh != 2 {
		goto aq
	}
	if bi != 2 {
		goto ar
	}
	an = Fn1858(m, b, S)
	a = m.M
	if an != 0 {
		goto as
	}
	r = 0
	goto e
aq:
	if bi != 2 {
		goto at
	}
	cJ = Fn1857(m, b, S)
	a = m.M
	r = cJ
	goto e
ar:
	cI = Fn1857(m, S, b)
	a = m.M
	r = cI
	goto e
as:
	bj = an + 8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 2 - bk&3 | bk&-8
	r = an
	goto e
at:
	cK = Fn1858(m, b, S)
	a = m.M
	r = cK
	goto e
G:
	bv = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l1+bv)))
	as = *(*int32)(unsafe.Add(a, uint32(c+bv)))
	if 15 < uint32(ar|as) {
		goto au
	}
	bw = 12
	cR = *(*int32)(unsafe.Add(a, uint32(c+bw)))
	bx = 1
	by = 3
	cS = *(*int32)(unsafe.Add(a, uint32(l1+bw)))
	cT = Fn1835(m, base.I64_extend_i32_s(cR*(bx-as&by))-base.I64_extend_i32_s(cS*(bx-ar&by)))
	a = m.M
	t = cT
f:
	i = t
	goto I
H:
	br = 3
	bs = ao & br
	if ap&br != 2 {
		goto av
	}
	if bs != 2 {
		goto aw
	}
	aq = Fn1858(m, c, l1)
	a = m.M
	if aq != 0 {
		goto ax
	}
	s = 0
	goto d
av:
	if bs != 2 {
		goto ay
	}
	cP = Fn1857(m, c, l1)
	a = m.M
	s = cP
	goto d
aw:
	cO = Fn1857(m, l1, c)
	a = m.M
	s = cO
	goto d
ax:
	bt = aq + 8
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 2 - bu&3 | bu&-8
	s = aq
	goto d
ay:
	cQ = Fn1858(m, c, l1)
	a = m.M
	s = cQ
	goto d
au:
	bz = 3
	bA = ar & bz
	if as&bz != 2 {
		goto az
	}
	if bA != 2 {
		goto aA
	}
	cU = Fn1857(m, l1, c)
	a = m.M
	t = cU
	goto f
az:
	if bA != 2 {
		goto aB
	}
	cV = Fn1858(m, c, l1)
	a = m.M
	t = cV
	goto f
aA:
	at = Fn1858(m, c, l1)
	a = m.M
	if at == 0 {
		t = 0
		goto f
	}
	bB = at + 8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 2 - bC&3 | bC&-8
	t = at
	goto f
aB:
	cW = Fn1857(m, c, l1)
	a = m.M
	t = cW
	goto f
g:
	bQ = V
	goto M
J:
	bF = Fn4590(m, 19637168, 2)
	a = m.M
	if bF != 0 {
		j = bF
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto w
	}
	Fn2323(m, h)
	a = m.M
w:
	au = 0
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		V = au
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		V = au
		goto g
	}
	Fn2323(m, i)
	a = m.M
	V = au
	goto g
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if p == 19614240 {
		goto r
	}
	U = 19614240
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
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bp, 16789825)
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
	if bv != 19646544 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ac != -1 {
		f = ac
		goto h
	}
x:
	ad = Fn2347(m, l1)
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
	af = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2323(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4780
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	bu = Fn4459(m, bs, bt, 16855515, l)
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
	if b != 19614452 {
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
	bE = Fn1961(m, l0, l1, f, l2)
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
	if E != 19614240 {
		goto G
	}
	aq = 17017318
	ar = af
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	bD = Fn4454(m, ar, aq, i)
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
	Fn2323(m, j)
	a = m.M
	goto c
G:
	aj = 19614240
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
	ap = 17017359
M:
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ap = 17017318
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
	if bG != 19646544 {
		goto j
	}
	az = Fn1930(m, b, l1, f)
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
	Fn1942(m, t, 0, l0, l1, l2)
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
	bY = Fn1967(m, l0, f, l1, l2)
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
	Fn2323(m, l1)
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
	Fn2323(m, l2)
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
	bX = Fn1934(m, l0, l1, f, i+12)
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
	Fn1942(m, t, 1, l0, l1, l2)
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
	Fn2323(m, u)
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
func Fn2003(m *base.Module, l0 int32, l1 int32) int32 {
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
	if L == 19614240 {
		goto b
	}
	as = 19614240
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
	ay = 19614240
	Q = *(*int32)(unsafe.Add(a, _consts[35]))
	az = 1
	aA = int32(uint32(Q)>>14)&az + base.B2i32(Q&24 != u)
	aB = 3
	aC = aA << (uint(aB) % 32)
	bX = *(*int32)(unsafe.Add(a, _consts[36]))
	bY = *(*int32)(unsafe.Add(a, _consts[37]))
	aD = (bX + bY*az + aB) & -4
	if Q&4 == u {
		R = aD
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[38]))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aF = bZ + b0
	R = aD + aF<<2 + (aF+3)&-4 + 4
n:
	S = Fn2589(m, R+aC)
	a = m.M
	if S != 0 {
		goto o
	}
	b1 = Fn4493(m)
	a = m.M
	l = b1
p:
	if l == 0 {
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l+24))) = 19614452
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
	Fn2582(m, d)
	a = m.M
	return 0
s:
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	cY = Fn1228(m, cX)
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
	d = Fn2579(m, aR+(W+3)&508+4)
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
	f = 19611248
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
	b = Fn4589(m, ba, (int32(uint32(ab)>>14)&1+base.B2i32(ab&24 != a6))<<3)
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
	Fn2386(m, b)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if cl&4 == 0 {
		goto e
	}
	Fn2054(m, b, f)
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
	aH = 19611248
	T = *(*int32)(unsafe.Add(a, _consts[39]))
	aI = 1
	aJ = int32(uint32(T)>>14)&aI + base.B2i32(T&24 != w)
	aK = 3
	aL = aJ << (uint(aK) % 32)
	b5 = *(*int32)(unsafe.Add(a, _consts[40]))
	b6 = *(*int32)(unsafe.Add(a, _consts[41]))
	aM = (b5 + b6*aI + aK) & -4
	if T&4 == w {
		U = aM
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, _consts[42]))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aO = b7 + b8
	U = aM + aO<<2 + (aO+3)&-4 + 4
F:
	V = Fn2589(m, U+aL)
	a = m.M
	if V != 0 {
		goto G
	}
	b9 = Fn4493(m)
	a = m.M
	n = b9
H:
	if n == 0 {
		e = w
		goto a
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(n+28))) = aQ
	*(*int32)(unsafe.Add(a, uint32(n+24))) = 19614452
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
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if b2&64 == 0 {
		goto J
	}
	Fn4586(m, g)
	a = m.M
J:
	aG = R + -8
	if aG == 0 {
		goto K
	}
	base.MemoryFill(m, g+8, int32(0), aG)
K:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ay
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	b3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b3 != 0 {
		goto L
	}
	if 1073741823 < v {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = v + 1
M:
	Fn2386(m, g)
	a = m.M
N:
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if b4&4 == 0 {
		goto O
	}
	Fn2054(m, g, ay)
	a = m.M
O:
	l = g
	goto p
L:
	if 1073741823 < v {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = v + 1
P:
	Fn2386(m, g)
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
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if ca&64 == 0 {
		goto R
	}
	Fn4586(m, h)
	a = m.M
R:
	aP = U + -8
	if aP == 0 {
		goto S
	}
	base.MemoryFill(m, h+8, int32(0), aP)
S:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aH
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	cb = *(*int32)(unsafe.Add(a, _consts[41]))
	if cb != 0 {
		goto T
	}
	if 1073741823 < x {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = x + 1
U:
	Fn2386(m, h)
	a = m.M
V:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cc&4 == 0 {
		goto W
	}
	Fn2054(m, h, aH)
	a = m.M
W:
	n = h
	goto H
T:
	if 1073741823 < x {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = x + 1
X:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = w
	goto V
t:
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+108)))
	if cp != 797 {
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
	if bk == 19614240 {
		goto Y
	}
	ct = Fn2866(m, bk, 19614240)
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
	c = Fn2579(m, ai)
	a = m.M
	if c != 0 {
		goto ab
	}
	cy = Fn4493(m)
	a = m.M
ac:
	if c == 0 {
		e = bj
		goto a
	}
	if l1 == 0 {
		goto ad
	}
	q = Fn4588(m, 19614240)
	a = m.M
	if q != 0 {
		goto ae
	}
	Fn1928(m, c)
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
	f = 19614240
	goto z
g:
	if l1 == 0 {
		goto ah
	}
	G = 0
	bB = 19614240
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	bC = 1
	bD = int32(uint32(am)>>14)&bC + base.B2i32(am&24 != G)
	bE = 3
	bF = bD << (uint(bE) % 32)
	cG = *(*int32)(unsafe.Add(a, _consts[36]))
	cH = *(*int32)(unsafe.Add(a, _consts[37]))
	bG = (cG + cH*bC + bE) & -4
	if am&4 == G {
		an = bG
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, _consts[38]))
	cI = *(*int32)(unsafe.Add(a, uint32(bH+16)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	bI = cI + cJ
	an = bG + bI<<2 + (bI+3)&-4 + 4
ai:
	ao = Fn2589(m, an+bF)
	a = m.M
	if ao != 0 {
		goto aj
	}
	cK = Fn4493(m)
	a = m.M
	o = cK
ak:
	if o == 0 {
		e = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	s = o
al:
	K = 0
	cW = Fn1983(m, s, l0, 1, K)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
	if E == cC {
		goto ax
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48]))) = cE + -1
	Fn2386(m, E)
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
	bx = Fn4588(m, 19611248)
	a = m.M
	if bx != 0 {
		r = bx
		goto ay
	}
	Fn1928(m, c)
	a = m.M
	bz = 0
	goto az
ah:
	I = 0
	bK = 19611248
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	bL = 1
	bM = int32(uint32(ap)>>14)&bL + base.B2i32(ap&24 != I)
	bN = 3
	bO = bM << (uint(bN) % 32)
	cO = *(*int32)(unsafe.Add(a, _consts[40]))
	cP = *(*int32)(unsafe.Add(a, _consts[41]))
	bP = (cO + cP*bL + bN) & -4
	if ap&4 == I {
		aq = bP
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[42]))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	cR = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	bR = cQ + cR
	aq = bP + bR<<2 + (bR+3)&-4 + 4
aA:
	ar = Fn2589(m, aq+bO)
	a = m.M
	if ar != 0 {
		goto aB
	}
	cS = Fn4493(m)
	a = m.M
	p = cS
aC:
	if p == 0 {
		e = I
		goto a
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = bT
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 19614452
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
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if cL&64 == 0 {
		goto aE
	}
	Fn4586(m, j)
	a = m.M
aE:
	bJ = an + -8
	if bJ == 0 {
		goto aF
	}
	base.MemoryFill(m, j+8, int32(0), bJ)
aF:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bB
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	cM = *(*int32)(unsafe.Add(a, _consts[37]))
	if cM != 0 {
		goto aG
	}
	if 1073741823 < H {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = H + 1
aH:
	Fn2386(m, j)
	a = m.M
aI:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cN&4 == 0 {
		goto aJ
	}
	Fn2054(m, j, bB)
	a = m.M
aJ:
	o = j
	goto ak
aG:
	if 1073741823 < H {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = H + 1
aK:
	Fn2386(m, j)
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
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if cT&64 == 0 {
		goto aM
	}
	Fn4586(m, k)
	a = m.M
aM:
	bS = aq + -8
	if bS == 0 {
		goto aN
	}
	base.MemoryFill(m, k+8, int32(0), bS)
aN:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bK
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	cU = *(*int32)(unsafe.Add(a, _consts[41]))
	if cU != 0 {
		goto aO
	}
	if 1073741823 < J {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = J + 1
aP:
	Fn2386(m, k)
	a = m.M
aQ:
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cV&4 == 0 {
		goto aR
	}
	Fn2054(m, k, bK)
	a = m.M
aR:
	p = k
	goto aC
aO:
	if 1073741823 < J {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = J + 1
aS:
	Fn2386(m, k)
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
	Fn2323(m, s)
	a = m.M
	e = K
	goto a
}
func Fn2021(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, c8, c, au, bp, av, c9, bq, aw, da, U, ax, db, ay, br, dc int32
	var bs, dd, z, az, bt, bu, de, df, bv, dg, bw, bx, dh, by, A, di int32
	var dj, aA, dk, aB, V, dl, bz, dm, bA, bB, dn, do, bC, dp, bD, aC int32
	var dq, dr, ds, W, aD, dt, du, bE, dv, e, bF, dw, X, bG, bH, Y int32
	var dx, dy, dz, b, B, dA, dB, bI, dC, dD, r, aE, dE, dF, aF, bJ int32
	var bK, bL, bM, bN, aG, dG, dH, h, aH, aI, dI, bO, dJ, bP, dK, bQ int32
	var bR, dL, dM, C, Z, aJ, dN, bS, dO, aa, aK, bT, bU, dP, ab, aL int32
	var bV, bW, dQ, aM, aN, aO, o, bX, g, bY, k, bZ, dR, dS, dT, D int32
	var dU, b0, b1, ac, E, dV, dW, b2, dX, dY, s, aP, dZ, d0, aQ, b3 int32
	var F, d1, d2, b4, d3, d4, t, aR, d5, d6, aS, b5, d7, d8, d9, G int32
	var ea, b6, b7, ad, b8, b9, ca, cb, cc, cd, ce, cf, aT, eb, ec, i int32
	var aU, aV, ed, cg, ee, ch, ef, ci, cj, eg, eh, H, ae, aW, ei, ck int32
	var ej, af, aX, cl, cm, ek, ag, aY, cn, co, el, aZ, a0, a1, p, cp int32
	var f, cq, l, cr, I, em, en, cs, eo, ep, u, a2, eq, er, a3, ct int32
	var J, es, et, cu, eu, ev, v, a4, ew, ex, a5, cv, ey, ez, eA, K int32
	var eB, cw, cx, ah, L, eC, eD, cy, eE, eF, w, a6, eG, eH, a7, cz int32
	var N, eI, eJ, cA, eK, eL, x, a8, eM, eN, a9, cB, eO, eP, eQ, O int32
	var eR, cC, cD, ai, cE, cF, cG, cH, cI, cJ, cK, cL, ba, eS, eT, j int32
	var bb, bc, eU, cM, eV, cN, eW, cO, cP, eX, eY, P, aj, bd, eZ, cQ int32
	var e0, ak, be, cR, cS, e1, al, bf, cT, cU, e2, bg, bh, bi, q, cV int32
	var Q, e3, e4, cW, e5, e6, y, bj, e7, e8, bk, cX, e9, d, fa, cY int32
	var R, fb, fc, bl, fd, bm, am, fe, cZ, ff, an, c0, c1, ao, fg, fh int32
	var c2, c3, S, ap, c4, c5, fi, c6, T, fj, fk, bn, fl, bo, aq, fm int32
	var c7, fn, fo, ar, fp, fq, n int32
	var as int64
	_, _, _ = dm, ff, fn
	at = 0
	c8 = m.G0
	c = c8 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	au = Fn5319(m)
	a = m.M
	if au != 0 {
		goto Y
	}
	az = 0
Z:
	if az == 0 {
		goto aa
	}
	if az < 1 {
		n = at
		goto b
	}
	bt = 16777674
	bu = Fn9540(m, bt)
	a = m.M
	if -1 < bu {
		goto ab
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, df, 16876201)
	a = m.M
	bw = de
ac:
	n = bw
b:
	m.G0 = c + 16
	return n
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bx != 0 {
		goto ad
	}
	dh = Fn4477(m)
	a = m.M
	by = Fn5319(m)
	a = m.M
	if by == 0 {
		goto c
	}
	A = Fn1956(m, by, 19698520)
	a = m.M
	if A == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+87))))
	if dj&2 == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aA+-1 < 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aB = aA<<2 + dk + -4
	V = aA
ae:
	dl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dl == l0 {
		goto af
	}
	bz = V + -1
	if bz < 1 {
		goto c
	}
	aB = aB + -4
	V = bz
	goto ae
Y:
	bp = Fn1956(m, au, 19698520)
	a = m.M
	if bp != 0 {
		U = bp
		goto ag
	}
	av = -1
	c9 = Fn4469(m)
	a = m.M
	if c9 != 0 {
		z = av
		goto i
	}
	bq = 0
	aw = Fn1692(m, bq)
	a = m.M
	if aw == bq {
		z = av
		goto i
	}
	da = Fn1960(m, au, 19698520, aw)
	a = m.M
	if da < 0 {
		z = av
		goto i
	}
	U = aw
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if ax+-1 < 0 {
		goto ah
	}
	db = *(*int32)(unsafe.Add(a, uint32(U+12)))
	ay = ax<<2 + db + -4
	br = ax
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dc == l0 {
		z = 1
		goto i
	}
	bs = br + -1
	if 1 <= bs {
		ay = ay + -4
		br = bs
		goto ai
	}
ah:
	dd = Fn1701(m, U, l0)
	a = m.M
	z = dd >> 31
i:
	az = z
	goto Z
ab:
	bv = 0
	dg = Fn3308(m, bt, bu, 1, bv, bv)
	a = m.M
	bw = dg
	goto ac
ad:
	aC = bx * 6
	if -1 < aC {
		goto aj
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dr, 16884362)
	a = m.M
	b = dq
j:
	if b != 0 {
		goto ak
	}
	d = 0
a:
	fa = Fn4477(m)
	a = m.M
	cY = Fn5319(m)
	a = m.M
	if cY == 0 {
		goto d
	}
	R = Fn1956(m, cY, 19698520)
	a = m.M
	if R == 0 {
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R+4)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+87))))
	if fc&2 == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if bl+-1 < 0 {
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bm = bl<<2 + fd + -4
	am = bl
al:
	fe = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fe == l0 {
		goto am
	}
	cZ = am + -1
	if cZ < 1 {
		goto d
	}
	bm = bm + -4
	am = cZ
	goto al
an:
	bA = 16777607
	bB = Fn9540(m, bA)
	a = m.M
	if -1 < bB {
		goto ao
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, do, 16876201)
	a = m.M
	bD = dn
ap:
	n = bD
	goto b
c:
	Fn4456(m, dh)
	a = m.M
	goto an
af:
	dm = Fn1707(m, A, V+-1, V, 0)
	a = m.M
	goto c
ao:
	bC = 0
	dp = Fn3308(m, bA, bB, 1, bC, bC)
	a = m.M
	bD = dp
	goto ap
aq:
	fi = Fn4477(m)
	a = m.M
	c6 = Fn5319(m)
	a = m.M
	if c6 == 0 {
		goto e
	}
	T = Fn1956(m, c6, 19698520)
	a = m.M
	if T == 0 {
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(T+4)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+87))))
	if fk&2 == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if bn+-1 < 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(T+12)))
	bo = bn<<2 + fl + -4
	aq = bn
ar:
	fm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fm == l0 {
		goto as
	}
	c7 = aq + -1
	if c7 < 1 {
		goto e
	}
	bo = bo + -4
	aq = c7
	goto ar
ak:
	B = 123
	dA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(dA) < uint32(B) {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < dB-bI {
		r = bI
		goto u
	}
at:
	dC = Fn3247(m, b, 1, B)
	a = m.M
	if 0 <= dC {
		goto au
	}
	bJ = -1
av:
	if bJ < 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	bK = 4
	bL = c + bK
	bM = c + 12
	bN = c + 8
	aG = *(*int32)(unsafe.Add(a, uint32(l0+bK)))
	if aG == 19614240 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if dG&536870912 != 0 {
		goto k
	}
	dH = Fn2866(m, aG, 19614240)
	a = m.M
	if dH != 0 {
		goto k
	}
	bX = 0
aw:
	if bX == 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
ax:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ + 1
ay:
	if g != 0 {
		goto az
	}
	dR = Fn3257(m, b, 16979853, 6)
	a = m.M
	ac = dR
l:
	if ac < 0 {
		d = g
		goto a
	}
	E = 58
	dV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(dV) < uint32(E) {
		goto aA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < dW-b2 {
		s = b2
		goto w
	}
aA:
	dX = Fn3247(m, b, 1, E)
	a = m.M
	if 0 <= dX {
		goto aB
	}
	b3 = -1
aC:
	if b3 < 0 {
		d = g
		goto a
	}
	F = 32
	d1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(d1) < uint32(F) {
		goto aD
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < d2-b4 {
		t = b4
		goto x
	}
aD:
	d3 = Fn3247(m, b, 1, F)
	a = m.M
	if 0 <= d3 {
		goto aE
	}
	b5 = -1
aF:
	if b5 < 0 {
		d = g
		goto a
	}
	if k != 0 {
		goto aG
	}
	d7 = Fn3257(m, b, 16979853, 6)
	a = m.M
	ad = d7
m:
	if ad < 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto z
	}
	Fn2323(m, k)
	a = m.M
z:
	cc = 4
	cd = c + cc
	ce = c + 12
	cf = c + 8
	aT = *(*int32)(unsafe.Add(a, uint32(l0+cc)))
	if aT == 19614240 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if eb&536870912 != 0 {
		goto n
	}
	ec = Fn2866(m, aT, 19614240)
	a = m.M
	if ec != 0 {
		goto n
	}
	cp = 0
aH:
	if cp == 0 {
		goto v
	}
aI:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
aJ:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cr {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cr + 1
aK:
	I = 44
	em = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(em) < uint32(I) {
		goto aL
	}
	en = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < en-cs {
		u = cs
		goto A
	}
aL:
	eo = Fn3247(m, b, 1, I)
	a = m.M
	if 0 <= eo {
		goto aM
	}
	ct = -1
aN:
	if ct < 0 {
		d = f
		goto a
	}
	J = 32
	es = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(es) < uint32(J) {
		goto aO
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < et-cu {
		v = cu
		goto B
	}
aO:
	eu = Fn3247(m, b, 1, J)
	a = m.M
	if 0 <= eu {
		goto aP
	}
	cv = -1
aQ:
	if cv < 0 {
		d = f
		goto a
	}
	if f != 0 {
		goto aR
	}
	ey = Fn3257(m, b, 16979853, 6)
	a = m.M
	ah = ey
o:
	if ah < 0 {
		d = f
		goto a
	}
	L = 58
	eC = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(eC) < uint32(L) {
		goto aS
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cy = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < eD-cy {
		w = cy
		goto C
	}
aS:
	eE = Fn3247(m, b, 1, L)
	a = m.M
	if 0 <= eE {
		goto aT
	}
	cz = -1
aU:
	if cz < 0 {
		d = f
		goto a
	}
	N = 32
	eI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(eI) < uint32(N) {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < eJ-cA {
		x = cA
		goto D
	}
aV:
	eK = Fn3247(m, b, 1, N)
	a = m.M
	if 0 <= eK {
		goto aW
	}
	cB = -1
aX:
	if cB < 0 {
		d = f
		goto a
	}
	if l != 0 {
		goto aY
	}
	eO = Fn3257(m, b, 16979853, 6)
	a = m.M
	ai = eO
p:
	if ai < 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto E
	}
	Fn2323(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cG {
		goto F
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		goto F
	}
	Fn2323(m, l)
	a = m.M
F:
	cI = 4
	cJ = c + cI
	cK = c + 12
	cL = c + 8
	ba = *(*int32)(unsafe.Add(a, uint32(l0+cI)))
	if ba == 19614240 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ba+84)))
	if eS&536870912 != 0 {
		goto q
	}
	eT = Fn2866(m, ba, 19614240)
	a = m.M
	if eT != 0 {
		goto q
	}
	cV = 0
aZ:
	if cV != 0 {
		goto aI
	}
v:
	Q = 125
	e3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(e3) < uint32(Q) {
		goto a0
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < e4-cW {
		y = cW
		goto G
	}
a0:
	e5 = Fn3247(m, b, 1, Q)
	a = m.M
	if 0 <= e5 {
		goto a1
	}
	cX = -1
a2:
	if -1 < cX {
		goto aq
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = e9
	goto a
aj:
	ds = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	if aD == ds {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49]))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50]))) = du + -1
	e = aD
a4:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 127
	if aC == bF {
		goto H
	}
	dw = Fn3247(m, e, aC, 127)
	a = m.M
	if -1 < dw {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto r
	}
	Fn2323(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	if dx != 0 {
		goto a5
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50]))) = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49]))) = e
	b = 0
	goto j
a3:
	bE = Fn2579(m, 36)
	a = m.M
	if bE != 0 {
		e = bE
		goto a4
	}
	dv = Fn4493(m)
	a = m.M
	b = dv
	goto j
H:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(dz)
	b = e
	goto j
a5:
	Fn2582(m, e)
	a = m.M
	b = 0
	goto j
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch dE + -1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+r<<2))) = B
	aF = r
I:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aF + 1
	bJ = 0
	goto av
au:
	dD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	r = dD
	goto u
a7:
	*(*uint16)(unsafe.Add(a, uint32(aE+r<<1))) = uint16(B)
	aF = r
	goto I
a6:
	*(*uint8)(unsafe.Add(a, uint32(aE+r))) = uint8(B)
	dF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aF = dF
	goto I
k:
	h = *(*int32)(unsafe.Add(a, uint32(bL)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aH == 0 {
		goto a8
	}
	aI = 0
	if h < aI {
		o = aI
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dI <= h {
		o = aI
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bO+5))))
	bP = aH + 4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bQ = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP+dK<<(uint(bQ)%32)+h))))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(int64(bO)+int64(int32(1)<<(uint(dJ)%32)))+bR<<3+20)))
	dM = *(*int32)(unsafe.Add(a, uint32(bP+bR<<(uint(bQ)%32))))
	aM = h
	aN = dM
	aO = dL
J:
	*(*int32)(unsafe.Add(a, uint32(bL))) = aM + 1
	if bM == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = aO
a9:
	if bN == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = aN
ba:
	o = 1
f:
	bX = o
	goto aw
a8:
	C = 0
	if h < C {
		o = C
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if aJ <= h {
		o = C
		goto f
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(Z+5))))
	bS = int32(int64(Z)+int64(int32(1)<<(uint(dN)%32))) + 20
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	if dO == 0 {
		goto bb
	}
	aa = bS + h<<3
	aK = h
bc:
	bT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if bT != 0 {
		goto bd
	}
	bU = aK + 1
	if aJ != bU {
		aa = aa + 8
		aK = bU
		goto bc
	}
	o = C
	goto f
bb:
	ab = bS + h*12
	aL = h
be:
	bV = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bV != 0 {
		goto bf
	}
	bW = aL + 1
	if aJ != bW {
		ab = ab + 12
		aL = bW
		goto be
	}
	o = C
	goto f
bd:
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = aK
	aN = bT
	aO = dP
	goto J
bf:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	aM = aL
	aN = bV
	aO = dQ
	goto J
az:
	dS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if dS == 19610276 {
		dT = Fn1829(m, b, g, 10, 0)
		a = m.M
		ac = dT
		goto l
	}
	D = Fn2334(m, g)
	a = m.M
	if D == 0 {
		ac = -1
		goto l
	}
	dU = Fn3254(m, b, D)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto K
	}
	Fn2323(m, D)
	a = m.M
K:
	ac = dU
	goto l
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch dZ + -1 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aP+s<<2))) = E
	aQ = s
L:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aQ + 1
	b3 = 0
	goto aC
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(b+20)))
	s = dY
	goto w
bh:
	*(*uint16)(unsafe.Add(a, uint32(aP+s<<1))) = uint16(E)
	aQ = s
	goto L
bg:
	*(*uint8)(unsafe.Add(a, uint32(aP+s))) = uint8(E)
	d0 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aQ = d0
	goto L
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch d5 + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = F
	aS = t
M:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aS + 1
	b5 = 0
	goto aF
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	t = d4
	goto x
bj:
	*(*uint16)(unsafe.Add(a, uint32(aR+t<<1))) = uint16(F)
	aS = t
	goto M
bi:
	*(*uint8)(unsafe.Add(a, uint32(aR+t))) = uint8(F)
	d6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aS = d6
	goto M
aG:
	d8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if d8 == 19610276 {
		d9 = Fn1829(m, b, k, 10, 0)
		a = m.M
		ad = d9
		goto m
	}
	G = Fn2334(m, k)
	a = m.M
	if G == 0 {
		ad = -1
		goto m
	}
	ea = Fn3254(m, b, G)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto N
	}
	Fn2323(m, G)
	a = m.M
N:
	ad = ea
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(cd)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aU == 0 {
		goto bk
	}
	aV = 0
	if i < aV {
		p = aV
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ed <= i {
		p = aV
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cg+5))))
	ch = aU + 4
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	ci = 2
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ch+ef<<(uint(ci)%32)+i))))
	eg = *(*int32)(unsafe.Add(a, uint32(int32(int64(cg)+int64(int32(1)<<(uint(ee)%32)))+cj<<3+20)))
	eh = *(*int32)(unsafe.Add(a, uint32(ch+cj<<(uint(ci)%32))))
	aZ = i
	a0 = eh
	a1 = eg
O:
	*(*int32)(unsafe.Add(a, uint32(cd))) = aZ + 1
	if ce == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = a1
bl:
	if cf == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = a0
bm:
	p = 1
g:
	cp = p
	goto aH
bk:
	H = 0
	if i < H {
		p = H
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if aW <= i {
		p = H
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ae+5))))
	ck = int32(int64(ae)+int64(int32(1)<<(uint(ei)%32))) + 20
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ae+6))))
	if ej == 0 {
		goto bn
	}
	af = ck + i<<3
	aX = i
bo:
	cl = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if cl != 0 {
		goto bp
	}
	cm = aX + 1
	if aW != cm {
		af = af + 8
		aX = cm
		goto bo
	}
	p = H
	goto g
bn:
	ag = ck + i*12
	aY = i
bq:
	cn = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if cn != 0 {
		goto br
	}
	co = aY + 1
	if aW != co {
		ag = ag + 12
		aY = co
		goto bq
	}
	p = H
	goto g
bp:
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	aZ = aX
	a0 = cl
	a1 = ek
	goto O
br:
	el = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aZ = aY
	a0 = cn
	a1 = el
	goto O
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch eq + -1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a2+u<<2))) = I
	a3 = u
P:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a3 + 1
	ct = 0
	goto aN
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(b+20)))
	u = ep
	goto A
bt:
	*(*uint16)(unsafe.Add(a, uint32(a2+u<<1))) = uint16(I)
	a3 = u
	goto P
bs:
	*(*uint8)(unsafe.Add(a, uint32(a2+u))) = uint8(I)
	er = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a3 = er
	goto P
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch ew + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a4+v<<2))) = J
	a5 = v
Q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a5 + 1
	cv = 0
	goto aQ
aP:
	ev = *(*int32)(unsafe.Add(a, uint32(b+20)))
	v = ev
	goto B
bv:
	*(*uint16)(unsafe.Add(a, uint32(a4+v<<1))) = uint16(J)
	a5 = v
	goto Q
bu:
	*(*uint8)(unsafe.Add(a, uint32(a4+v))) = uint8(J)
	ex = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a5 = ex
	goto Q
aR:
	ez = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ez == 19610276 {
		eA = Fn1829(m, b, f, 10, 0)
		a = m.M
		ah = eA
		goto o
	}
	K = Fn2334(m, f)
	a = m.M
	if K == 0 {
		ah = -1
		goto o
	}
	eB = Fn3254(m, b, K)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto R
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto R
	}
	Fn2323(m, K)
	a = m.M
R:
	ah = eB
	goto o
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch eG + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a6+w<<2))) = L
	a7 = w
S:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a7 + 1
	cz = 0
	goto aU
aT:
	eF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = eF
	goto C
bx:
	*(*uint16)(unsafe.Add(a, uint32(a6+w<<1))) = uint16(L)
	a7 = w
	goto S
bw:
	*(*uint8)(unsafe.Add(a, uint32(a6+w))) = uint8(L)
	eH = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = eH
	goto S
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch eM + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a8+x<<2))) = N
	a9 = x
T:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a9 + 1
	cB = 0
	goto aX
aW:
	eL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	x = eL
	goto D
bz:
	*(*uint16)(unsafe.Add(a, uint32(a8+x<<1))) = uint16(N)
	a9 = x
	goto T
by:
	*(*uint8)(unsafe.Add(a, uint32(a8+x))) = uint8(N)
	eN = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a9 = eN
	goto T
aY:
	eP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if eP == 19610276 {
		eQ = Fn1829(m, b, l, 10, 0)
		a = m.M
		ai = eQ
		goto p
	}
	O = Fn2334(m, l)
	a = m.M
	if O == 0 {
		ai = -1
		goto p
	}
	eR = Fn3254(m, b, O)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cD
	if cD != 0 {
		goto U
	}
	Fn2323(m, O)
	a = m.M
U:
	ai = eR
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bb == 0 {
		goto bA
	}
	bc = 0
	if j < bc {
		q = bc
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if eU <= j {
		q = bc
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cM+5))))
	cN = bb + 4
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cO = 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cN+eW<<(uint(cO)%32)+j))))
	eX = *(*int32)(unsafe.Add(a, uint32(int32(int64(cM)+int64(int32(1)<<(uint(eV)%32)))+cP<<3+20)))
	eY = *(*int32)(unsafe.Add(a, uint32(cN+cP<<(uint(cO)%32))))
	bg = j
	bh = eY
	bi = eX
V:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bg + 1
	if cK == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = bi
bB:
	if cL == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = bh
bC:
	q = 1
h:
	cV = q
	goto aZ
bA:
	P = 0
	if j < P {
		q = P
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bd = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	if bd <= j {
		q = P
		goto h
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	cQ = int32(int64(aj)+int64(int32(1)<<(uint(eZ)%32))) + 20
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+6))))
	if e0 == 0 {
		goto bD
	}
	ak = cQ + j<<3
	be = j
bE:
	cR = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if cR != 0 {
		goto bF
	}
	cS = be + 1
	if bd != cS {
		ak = ak + 8
		be = cS
		goto bE
	}
	q = P
	goto h
bD:
	al = cQ + j*12
	bf = j
bG:
	cT = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if cT != 0 {
		goto bH
	}
	cU = bf + 1
	if bd != cU {
		al = al + 12
		bf = cU
		goto bG
	}
	q = P
	goto h
bF:
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bg = be
	bh = cR
	bi = e1
	goto V
bH:
	e2 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bg = bf
	bh = cT
	bi = e2
	goto V
G:
	bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch e7 + -1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bj+y<<2))) = Q
	bk = y
W:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bk + 1
	cX = 0
	goto a2
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	y = e6
	goto G
bJ:
	*(*uint16)(unsafe.Add(a, uint32(bj+y<<1))) = uint16(Q)
	bk = y
	goto W
bI:
	*(*uint8)(unsafe.Add(a, uint32(bj+y))) = uint8(Q)
	e8 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bk = e8
	goto W
bK:
	if b == 0 {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto s
	}
	Fn2323(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[50])))
	if fg != 0 {
		goto bL
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[50]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[49]))) = b
bM:
	if d == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto t
	}
	Fn2323(m, d)
	a = m.M
t:
	S = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == S {
		n = S
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		n = S
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		n = S
		goto b
	}
	Fn2323(m, ap)
	a = m.M
	n = S
	goto b
d:
	Fn4456(m, fa)
	a = m.M
	goto bK
am:
	ff = Fn1707(m, R, am+-1, am, 0)
	a = m.M
	goto d
X:
	goto bM
bL:
	Fn2582(m, b)
	a = m.M
	goto X
bN:
	fo = Fn3264(m, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50])))
	if fp != 0 {
		goto bO
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[50]))) = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49]))) = b
bP:
	n = fo
	goto b
e:
	Fn4456(m, fi)
	a = m.M
	goto bN
as:
	fn = Fn1707(m, T, aq+-1, aq, 0)
	a = m.M
	goto e
bO:
	Fn2582(m, b)
	a = m.M
	goto bP
}
func Fn2129(m *base.Module, l0 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, bt, 16857165)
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
	if Q == 19614240 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if bQ&536870912 != 0 {
		goto c
	}
	bR = Fn2866(m, Q, 19614240)
	a = m.M
	if bR != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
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
		b1 = *(*int32)(unsafe.Add(a, _consts[52]))
		b2 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4458(m, b2, b1, b)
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
	Fn2323(m, b)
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
	Fn2323(m, D)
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
	Fn2323(m, E)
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
	Fn2323(m, v)
	a = m.M
	c = w
	goto a
t:
	aw = 0
	bO = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, bO, 16860955)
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
	Y = Fn2347(m, H)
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
	k = Fn2579(m, int32(4)<<(uint(I)%32))
	a = m.M
	if k != 0 {
		goto B
	}
A:
	bz = Fn4493(m)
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
		bK = *(*int32)(unsafe.Add(a, _consts[52]))
		bL = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		bM = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4458(m, bM, bK, bL)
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
	Fn2323(m, s)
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
	L = Fn1934(m, d, H, Y, i+12)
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
	J = Fn1934(m, d, bB, bA, i+8)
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
	Fn2582(m, k)
	a = m.M
	n = -1
	goto g
H:
	ad = r
	goto I
n:
	ah = d + 40
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn2582(m, bE)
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
	Fn2323(m, b)
	a = m.M
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = b4
	goto a
c:
	bS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bS != 19646544 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aB != -1 {
		aK = aB
		goto p
	}
P:
	aC = Fn2347(m, b)
	a = m.M
	if aC != -1 {
		aK = aC
		goto p
	}
	j = Fn4477(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	if bT == aD {
		goto Q
	}
	Fn4456(m, j)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	R = -1
	goto k
p:
	bX = Fn1934(m, O, b, aK, g+12)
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
	if aE != 19614240 {
		goto S
	}
	aG = 17017318
	aH = aD
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	bW = Fn4454(m, aH, aG, g)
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
	Fn2323(m, j)
	a = m.M
	goto h
S:
	bU = Fn2866(m, aE, 19614240)
	a = m.M
	if bU != 0 {
		goto U
	}
	aF = 17017359
V:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = aF
	aH = bV
	goto T
U:
	aF = 17017318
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
	Fn2323(m, S)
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
	Fn2323(m, T)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	z = e + -8
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b6 != 0 {
		goto X
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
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
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	if B == ca {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31]))) = cc + -1
	Fn2386(m, B)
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
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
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
	a5 = Fn4590(m, 19637168, 2)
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
	Fn2323(m, b)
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
	Fn2323(m, p)
	a = m.M
	C = U
	goto b
}
func Fn2486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, au, e, av, J, K, L, s, aw, ax, N, O, b, P, Q, t int32
	var ay, az, R, S, u, T, aA, aB, h, v, U, V, W, X, Y, i int32
	var w, f, Z, x, aC, aa, ab, j, aD, aE, aF, aG, aH, ac, y, aI int32
	var z, c, ad, aJ, A, ae, af, k, ag, B, ah, ai, aj, C, ak, al int32
	var aK, am, aL, an, ao, aM, aN, aO, ap, aP int32
	var aq, aQ, D, aR, l, n, ar, aS, E, aT, aU, F, aV, o, p, as int64
	var aW, G, aX, aY, H, aZ, q, r, at, a0, I, a1, a2, a3, g int64
	_ = aK
	d = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	e = l0 + 10
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	J = au * av
	if J == 0 {
		b = d
		goto b
	}
	aq = base.I64_extend_i32_u(J)
	K = d + 96
	if uint32(K) < 19620544 {
		goto e
	}
	if 19624704 <= uint32(K) {
		goto e
	}
	L = d + 112
	aQ = *(*int64)(unsafe.Add(a, uint32(L)))
	D = aQ - aq
	*(*int64)(unsafe.Add(a, uint32(L))) = D
	s = d + 104
	aR = *(*int64)(unsafe.Add(a, uint32(s)))
	l = aR
j:
	if D <= l {
		goto k
	}
	n = *(*int64)(unsafe.Add(a, uint32(s)))
	aw = base.B2i32(n == l)
	if n == l {
		goto l
	}
	ar = n
m:
	*(*int64)(unsafe.Add(a, uint32(s))) = ar
	if aw == 0 {
		l = n
		goto j
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	b = ax
b:
	P = b + 8
	if uint32(P) < 19620544 {
		goto f
	}
	if 19624704 <= uint32(P) {
		goto f
	}
	Q = b + 24
	aU = *(*int64)(unsafe.Add(a, uint32(Q)))
	F = aU + -1
	*(*int64)(unsafe.Add(a, uint32(Q))) = F
	t = b + 16
	aV = *(*int64)(unsafe.Add(a, uint32(t)))
	o = aV
n:
	if F <= o {
		goto o
	}
	p = *(*int64)(unsafe.Add(a, uint32(t)))
	ay = base.B2i32(p == o)
	if p == o {
		goto p
	}
	as = p
q:
	*(*int64)(unsafe.Add(a, uint32(t))) = as
	if ay == 0 {
		o = p
		goto n
	}
o:
	az = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	u = az
g:
	T = 73
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if aA&4 != 0 {
		i = T
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = aB + 3
	v = int32(uint32(h) >> 2)
	if 19 < uint32(h) {
		goto r
	}
	U = 1
	if 7 < uint32(h) {
		goto s
	}
	V = U
t:
	i = V
c:
	w = (l0 + -1) & -4194304
	f = u + 2384 + i*24
	if uint32(f) < 19620544 {
		goto h
	}
	if 19624704 <= uint32(f) {
		goto h
	}
	Z = f + 16
	aY = *(*int64)(unsafe.Add(a, uint32(Z)))
	H = aY + -1
	*(*int64)(unsafe.Add(a, uint32(Z))) = H
	x = f + 8
	aZ = *(*int64)(unsafe.Add(a, uint32(x)))
	q = aZ
u:
	if H <= q {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(x)))
	aC = base.B2i32(r == q)
	if r == q {
		goto v
	}
	at = r
w:
	*(*int64)(unsafe.Add(a, uint32(x))) = at
	if aC == 0 {
		q = r
		goto u
	}
d:
	if l0 != 0 {
		goto x
	}
	j = 0
y:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w+20))))
	if aD != 1 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[53]))
	if aE != 0 {
		goto z
	}
	Fn2428(m, 19626620)
	a = m.M
z:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[54]))
	if aG == aF {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 15
	y = aH << (uint(ac) % 32)
	aI = base.I32_div_s(l0-j+-124, int32(60))
	z = j + aI<<(uint(ac)%32)
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if 32767 < uint32(c+-1) {
		k = 0
		goto A
	}
	ad = 0
	aJ = base.I32_rem_u_s(z, c)
	A = c - aJ
	if uint32(y) < uint32(A+c) {
		goto B
	}
	ae = A
C:
	if uint32(c) <= uint32(A) {
		goto D
	}
	af = ae
E:
	k = af
A:
	if uint32(c) < 4 {
		B = k
		goto i
	}
	if 64 < uint32(c) {
		goto F
	}
	B = k + c*3
i:
	ah = (B + 15) & -16
	if y == ah {
		goto a
	}
	ai = z + ah
	if ai == 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aj != 0 {
		goto G
	}
	C = -4096
H:
	if aj != 0 {
		goto I
	}
	ak = 4096
J:
	al = C&(z+y) - (ai+ak+-1)&C
	if al < 1 {
		goto a
	}
	aK = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = a2 + base.I64_extend_i32_u(al)
	a3 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[57])) = a3 + 1
a:
	am = l0 + 27
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	ao = l0 + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aN = aM & 253
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	aO = Fn2518(m, l0, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w+78))) = uint8(an)
	ap = j + 88
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + -1
	return aO
e:
	N = d + 112
	aS = *(*int64)(unsafe.Add(a, uint32(N)))
	E = aS - aq
	*(*int64)(unsafe.Add(a, uint32(N))) = E
	O = d + 104
	aT = *(*int64)(unsafe.Add(a, uint32(O)))
	if E <= aT {
		b = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = E
	b = d
	goto b
l:
	ar = D
	goto m
f:
	R = b + 24
	aW = *(*int64)(unsafe.Add(a, uint32(R)))
	G = aW + -1
	*(*int64)(unsafe.Add(a, uint32(R))) = G
	S = b + 16
	aX = *(*int64)(unsafe.Add(a, uint32(S)))
	if G <= aX {
		u = b
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = G
	u = b
	goto g
p:
	as = F
	goto q
r:
	if 32771 < uint32(h) {
		i = T
		goto c
	}
	if uint32(h) < 68 {
		goto K
	}
	W = v
L:
	X = W + -1
	Y = base.I32_clz(X)
	i = int32(uint32(X)>>(uint(29-Y)%32))&3 - Y<<2 + 121
	goto c
s:
	V = (v + U) & 14
	goto t
K:
	W = (v + 3) & 60
	goto L
h:
	aa = f + 16
	a0 = *(*int64)(unsafe.Add(a, uint32(aa)))
	I = a0 + -1
	*(*int64)(unsafe.Add(a, uint32(aa))) = I
	ab = f + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(ab)))
	if I <= a1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = I
	goto d
v:
	at = H
	goto w
x:
	j = w
	goto y
B:
	ae = ad
	goto C
D:
	af = ad
	goto E
F:
	if uint32(c) < 513 {
		goto M
	}
	ag = 0
N:
	B = k + ag
	goto i
M:
	ag = c
	goto N
G:
	C = -65536
	goto H
I:
	ak = 65536
	goto J
}
func Fn2487(m *base.Module, l0 int32, l1 int32) {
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
	N = *(*int32)(unsafe.Add(a, _consts[58]))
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
	P = base.B2i32(19620544 <= uint32(f)) & base.B2i32(uint32(f) < 19624704)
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
	Fn2468(m, l0, ag, (base.I32_popcnt(aH)+base.I32_popcnt(aI)+base.I32_popcnt(aG)+base.I32_popcnt(aF))*int32(uint32(ag)>>7), d+8)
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
func Fn2635(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn509(m, l1)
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
	if A != 19636064 {
		goto w
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = Fn2752(m, l1, aP, b+12, b+8, b+4)
	a = m.M
	if aQ == -1 {
		e = t
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = Fn548(m, aR, aS)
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
	Fn2323(m, u)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ad != 19674576 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = Fn547(m, aT, ac)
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
	Fn2323(m, v)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aj != 19674576 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = Fn547(m, aW, ai)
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
	Fn2323(m, x)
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
	Fn2323(m, y)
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
	Fn2323(m, z)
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
	Fn2323(m, j)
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
	Fn2323(m, k)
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
	Fn2323(m, l)
	a = m.M
	e = r
	goto a
v:
	B = 0
	aG = Fn2344(m, d, 19674560, B)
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
	L = Fn2344(m, c, 19674560, 0)
	a = m.M
	if L != 0 {
		N = L
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aJ = Fn2344(m, c, aI, 5)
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
	if S != 19674576 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = Fn547(m, aM, c)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
	a = m.M
	e = s
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE == 19610276 {
		d = g
		goto q
	}
	aF = Fn1783(m, g)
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
	Fn2323(m, g)
	a = m.M
s:
	d = aF
	goto q
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = Fn547(m, aH, d)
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
	Fn2323(m, c)
	a = m.M
t:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aL, 16906221)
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
	o = Fn548(m, c, S)
	a = m.M
	if o == 0 {
		h = 0
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = Fn547(m, aO, o)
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
	Fn2323(m, o)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = Fn4454(m, a2, 16825256, b)
	a = m.M
	e = a1
	goto a
x:
	p = Fn548(m, ac, ad)
	a = m.M
	if p == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = Fn547(m, aV, p)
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
	Fn2323(m, p)
	a = m.M
	f = E
	goto f
y:
	q = Fn548(m, ai, aj)
	a = m.M
	if q == 0 {
		j = f
		k = 0
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn547(m, aY, q)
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
	Fn2323(m, q)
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
	Fn2323(m, w)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = Fn2636(m, aZ, f, n, l)
	a = m.M
	if ao != 0 {
		e = ao
		goto a
	}
	j = f
	k = n
	goto i
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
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
	bd = *(*int32)(unsafe.Add(a, _consts[62]))
	be = Fn4454(m, bd, 17029227, c)
	a = m.M
	d = bc
a:
	m.G0 = c + 32
	return d
v:
	if Q&2 == 0 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	R = bg + -1
	x = bf + R*28
	S = x + 91548
	if 10 < uint32(R) {
		goto x
	}
	T = x + 97240
y:
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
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
	y = 19699116
	z = c + 28
	bi = m.G0
	g = bi - 16
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A == 19614240 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if bj&536870912 != 0 {
		goto c
	}
	bk = Fn2866(m, A, 19614240)
	a = m.M
	if bk != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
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
	Fn2323(m, b)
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
	D = 19699152
	E = c + 28
	br = m.G0
	h = br - 16
	m.G0 = h
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 19614240 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if bs&536870912 != 0 {
		goto d
	}
	bt = Fn2866(m, F, 19614240)
	a = m.M
	if bt != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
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
	Fn2323(m, b)
	a = m.M
	d = H
	goto a
c:
	bl = *(*int32)(unsafe.Add(a, _consts[60]))
	if bl != 19646544 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	if X != -1 {
		ag = X
		goto m
	}
E:
	Y = Fn2347(m, y)
	a = m.M
	if Y != -1 {
		ag = Y
		goto m
	}
	i = Fn4477(m)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	if bm == Z {
		goto F
	}
	Fn4456(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = -1
	goto j
m:
	bq = Fn1934(m, b, y, ag, g+12)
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
	if aa != 19614240 {
		goto H
	}
	ac = 17017318
	ad = Z
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	bp = Fn4454(m, ad, ac, g)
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
	Fn2323(m, i)
	a = m.M
	goto e
H:
	bn = Fn2866(m, aa, 19614240)
	a = m.M
	if bn != 0 {
		goto J
	}
	ab = 17017359
K:
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = ab
	ad = bo
	goto I
J:
	ab = 17017318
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
	Fn2323(m, b)
	a = m.M
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = bT
	goto a
L:
	e = Fn2348(m, l0, 16942954)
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
	Fn2323(m, b)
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
	Fn2323(m, k)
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
	bu = *(*int32)(unsafe.Add(a, _consts[63]))
	if bu != 19646544 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, _consts[64]))
	if an != -1 {
		aw = an
		goto o
	}
N:
	ao = Fn2347(m, D)
	a = m.M
	if ao != -1 {
		aw = ao
		goto o
	}
	j = Fn4477(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if bv == ap {
		goto O
	}
	Fn4456(m, j)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	G = -1
	goto l
o:
	bz = Fn1934(m, b, D, aw, h+12)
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
	if aq != 19614240 {
		goto Q
	}
	as = 17017318
	at = ap
R:
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	by = Fn4454(m, at, as, h)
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
	Fn2323(m, j)
	a = m.M
	goto g
Q:
	bw = Fn2866(m, aq, 19614240)
	a = m.M
	if bw != 0 {
		goto S
	}
	ar = 17017359
T:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	as = ar
	at = bx
	goto R
S:
	ar = 17017318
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
	s = Fn903(m, e, 19674576)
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
	Fn2323(m, b)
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
	Fn2323(m, e)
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
	Fn2323(m, e)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == 0 {
		goto b
	}
	bN = 19699152
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if bO&32 != 0 {
		goto Y
	}
	if O == 19614240 {
		goto Z
	}
	bP = Fn2866(m, O, 19614240)
	a = m.M
	if bP == 0 {
		goto aa
	}
Z:
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bQ, 16789825)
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
	Fn2323(m, w)
	a = m.M
	goto b
W:
	bI = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	if u == bI {
		goto ac
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48]))) = bK + -1
	Fn2386(m, u)
	a = m.M
	f = u
ad:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+3836)))
	aX = aW + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = f + -8
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = f + -4
	bL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY | bL&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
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
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = Fn4454(m, bG, 16950764, c+16)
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
	Fn2323(m, K)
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
	Fn2323(m, e)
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
	Fn2323(m, b)
	a = m.M
	d = L
	goto a
ac:
	aT = Fn4588(m, 19611248)
	a = m.M
	if aT != 0 {
		f = aT
		goto ad
	}
	Fn1928(m, 19614452)
	a = m.M
	a1 = 0
	goto ae
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if bS == 0 {
		goto b
	}
	Fn2854(m, l0)
	a = m.M
	goto b
Y:
	a4 = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < a4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = a4 + 1
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5 + 1
ag:
	bR = Fn1946(m, b, bN, v)
	a = m.M
	P = bR
	goto s
aa:
	Fn4503(m, 16937485, 2799)
	a = m.M
	P = -1
	goto s
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, y, q, aT, z, W, A, k, X, e, f, aU, aV, B, aW, aX int32
	var C, Y, D, Z, E, r, aa, ab, F, ac, s, G, ad, ae, H, af int32
	var ag, I, ah, ai, J, aj, aY, t, l, u, aZ, a0, v, ak, al, am int32
	var a1, a2, an, ao, K, L, N, O, n, j, P, o, Q, R, ap, S int32
	var a3, aq, ar, as, a4, a5, p, at, a6, au, w, av, aw, ax, g, ay int32
	var a7, d, T, az, aA, a8, a9, aB, aC, b, aD, ba, aE, aF, aG, x int32
	var aH, aI, aJ, aK, U, aL, bb, aM, bc, bd, aN, aO, h, aP, aQ, V int32
	var be, i, bf, bg, bh, aR, bi, c int32
	_ = bi
	aS = m.G0
	y = aS - 32
	m.G0 = y
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l1 + 16
	A = aT + q
n:
	k = 0
	X = 1
	e = Fn4625(m, W, q, l2, k, 19644428, X, X, k, k, y)
	a = m.M
	if e == k {
		c = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if aV&16 != 0 {
		goto o
	}
	V = f
p:
	be = m.G0
	i = be - 16
	m.G0 = i
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	if V != 19619644 {
		goto q
	}
	aR = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17028426
	*(*int32)(unsafe.Add(a, uint32(i))) = 16899990
	bi = Fn4454(m, bf, 16823403, i)
	a = m.M
	m.G0 = i + 16
	c = 0
a:
	m.G0 = y + 32
	return c
c:
	ap = 0
	S = 19619644
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	if aq == ap {
		g = S
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if ar == 1 {
		g = S
		goto d
	}
	as = ar & -2
	a4 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if a4 == 19605664 {
		goto s
	}
	Fn4503(m, 16937876, 405)
	a = m.M
	p = 0
t:
	if p != 0 {
		goto u
	}
	at = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	au = a6 + 88
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	if w == at {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	g = S
d:
	ay = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	d = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66])))
	T = *(*int32)(unsafe.Add(a, uint32(d+84)))
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if T&4 == ay {
		aC = az
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+444)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	aB = a8 + a9
	aC = az + aB<<2 + (aB+3)&-4 + 4
v:
	b = Fn4589(m, aC, (int32(uint32(T)>>14)&1+base.B2i32(T&24 != ay))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
w:
	Fn2386(m, b)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ba&4 == 0 {
		goto g
	}
	Fn2054(m, b, d)
	a = m.M
g:
	if b == 0 {
		h = ap
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
y:
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if j == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
h:
	x = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	U = b + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = U
	aL = b + -4
	bb = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | bb&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = x
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	aM = aH + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = U
	bd = Fn2354(m, b, 16943095, g)
	a = m.M
	if bd <= -1 {
		goto z
	}
	h = b
b:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		c = h
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		c = h
		goto a
	}
	Fn2323(m, g)
	a = m.M
	c = h
	goto a
f:
	O = 0
	n = K
	j = 19642484
	P = O
	o = N
	Q = O
	R = base.B2i32(L != O)
	goto c
i:
	K = an
	L = ao
	N = 19619644
	goto f
o:
	C = 0
	Y = A + -1
	if Y == C {
		an = f
		ao = C
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if D != 0 {
		goto A
	}
	E = Y
	r = 19619644
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aa != 0 {
		goto C
	}
	s = 0
	G = E
D:
	ad = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ad == 0 {
		ag = G
		I = 0
		goto j
	}
	ae = 0
	H = Fn2345(m, ad)
	a = m.M
	if H < ae {
		c = ae
		goto a
	}
	af = G + -1
	if af != 0 {
		ag = af
		I = H
		goto j
	}
	t = 19642484
	l = H
	u = 0
k:
	if s == 0 {
		goto l
	}
	if l == 0 {
		goto l
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a0, 16998221)
	a = m.M
	c = aZ
	goto a
E:
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 == 0 {
		V = B
		goto p
	}
	an = B
	ao = 0
	goto i
m:
	z = l1 + 16
	if z == 0 {
		goto F
	}
	if q == 1 {
		goto E
	}
F:
	W = z
	A = q
	goto n
A:
	Z = A + -2
	if Z == 0 {
		K = f
		L = C
		N = D
		goto f
	}
	E = Z
	r = D
	goto B
C:
	ab = 0
	F = Fn2345(m, aa)
	a = m.M
	if F < ab {
		c = ab
		goto a
	}
	ac = E + -1
	if ac == 0 {
		K = f
		L = F
		N = r
		goto f
	}
	s = F
	G = ac
	goto D
j:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ah != 0 {
		goto G
	}
	aj = 0
H:
	aY = *(*int32)(unsafe.Add(a, uint32(e+20)))
	t = aY
	l = I
	u = aj
	goto k
G:
	ai = 0
	J = Fn2345(m, ah)
	a = m.M
	if J < ai {
		c = ai
		goto a
	}
	if 2 <= uint32(ag) {
		aj = J
		goto H
	}
	t = 19642484
	l = I
	u = J
	goto k
l:
	v = 0
	ak = base.B2i32(l != v)
	al = base.B2i32(s != v)
	am = base.B2i32(u != v)
	if l|s == v {
		n = f
		j = t
		P = am
		o = r
		Q = ak
		R = al
		goto c
	}
	if u == 0 {
		n = f
		j = t
		P = am
		o = r
		Q = ak
		R = al
		goto c
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a2, 16997561)
	a = m.M
	c = a1
	goto a
u:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
I:
	g = p
	goto d
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	p = a5
	goto t
z:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		h = x
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		h = x
		goto b
	}
	Fn2323(m, b)
	a = m.M
	h = x
	goto b
q:
	bg = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	aR = bh
	goto r
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn4625(m, W, q, l2, j, 19644964, X, X, j, j, C)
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
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	if V != 19619644 {
		goto n
	}
	aT = 16896318
o:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17028426
	*(*int32)(unsafe.Add(a, uint32(i))) = 16936762
	bk = Fn4454(m, bh, 16823403, i)
	a = m.M
	m.G0 = i + 16
	c = 0
a:
	m.G0 = C + 32
	return c
d:
	ar = 0
	S = 19619644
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
	if a6 == 19605664 {
		goto p
	}
	Fn4503(m, 16937876, 405)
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
	Fn2323(m, A)
	a = m.M
f:
	g = S
e:
	aA = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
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
	b = Fn4589(m, aE, (int32(uint32(T)>>14)&1+base.B2i32(T&24 != aA))<<3)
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
	Fn2386(m, b)
	a = m.M
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if bc&4 == 0 {
		goto g
	}
	Fn2054(m, b, e)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bf = Fn2354(m, b, 16943095, g)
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
	Fn2323(m, g)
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
	z = 19619644
	goto c
l:
	r = 0
	Y = 19642484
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
	k = 19619644
z:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != 0 {
		goto A
	}
	s = 19642484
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
	L = Fn2345(m, ag)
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
	ak = Fn2345(m, a0)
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
	Fn4467(m, a2, 16998221)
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
	aq = 19642484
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
	K = Fn2345(m, ac)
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
	Fn4467(m, a4, 16997561)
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
	Fn2323(m, b)
	a = m.M
	h = B
	goto b
n:
	bi = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	aT = bj
	goto o
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = Fn1450(m, l0)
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
	d = Fn5795(m, bj, base.I32_extend8_s(ak), am, an, b+24)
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
	bC = Fn3257(m, l2, d, c)
	a = m.M
	bg = bC
	bh = d
X:
	Fn2582(m, bh)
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
	Fn2323(m, G)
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
	Fn2323(m, H)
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
	Fn2323(m, I)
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
	aA = az*24 + 19724404
ac:
	e = aA
r:
	Fn2582(m, d)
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
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[68]))))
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
	t = Fn3297(m, c, 127)
	a = m.M
	if t != 0 {
		goto aq
	}
	e = 0
	goto r
ab:
	aA = az<<5 + 19723380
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
	b4 = Fn3335(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	aT = 44
	if p == aT {
		goto aH
	}
	aU = 95
aI:
	aV = Fn3335(m, aU)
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
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 17038679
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
	a2 = Fn3335(m, a1)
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
	v = Fn3236(m, b+32, a4, a5, g, c, cd, ce, cf, b, l1, b+28)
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
	cl = Fn3237(m, l2, b+32, e, g, ad, ad, ck, b, ad)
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
	Fn2323(m, e)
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[68]))))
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP<<2)+uint32(_consts[68]))))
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
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[68]))))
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[68]))))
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
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[68]))))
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
	b9 = Fn3335(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	aY = Fn2414(m, 7)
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
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 17111357
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 17038677
	goto g
aF:
	aX = Fn9400(m)
	a = m.M
	b6 = Fn5858(m, aX, b, b+4)
	a = m.M
	if b6 < 0 {
		i = -1
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ac = Fn2585(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ac
	if ac != 0 {
		goto a0
	}
	b8 = Fn4493(m)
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
	cc = Fn2414(m, 7)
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
	if cb != 17111357 {
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 17038679
	F = 0
	goto n
aO:
	a5 = 45
	goto aP
q:
	a7 = -1
	cj = Fn3247(m, l2, v, a6)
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
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, f, B, bY, ar, S, C, bZ, as, D, E, b0, at, au, h, F int32
	var av, aw, ax, ay, T, G, az, aA, aB, aC, aD, aE, H, aF, U, V int32
	var W, aG, aH, aI, aJ, aK, aL, I, X, aM, aN, g, b1, aO, b2, aP int32
	var q, b3, b4, aQ, b5, aR, aS, Y, aT, aU, r, aV, s, aW, aX, aY int32
	var aZ, Z, aa, t, a0, a1, a2, a3, a4, a5, a6, ab, a7, a8, a9, ac int32
	var ba, bb, k, ad, b6, J, b7, b8, b9, bc, ca, bd, ae, be, bf, bg int32
	var cb, bh, bi, u, l, K, bj, af, L, bk, bl, bm, bn, bo, bp, N int32
	var bq, ag, br, ah, bs, bt, bu, bv, bw, bx, by, O, b, ai, cc, bz int32
	var cd, bA, bB, n, ce, cf, bC, bD, cg, bE, bF, bG, bH, bI, aj, ak int32
	var al, bJ, am, bK, ch, v, bL, bM, w, ci, x, bN, bO, y, cj, z int32
	var bP, bQ, bR, A, ck, bS, i, c, d, cl, P, an, cm, bT, bU, bV int32
	var ao, ap, Q, o, p, R, bW, cn, bX, aq, e int32
	j = -1
	if l1 < l3 {
		e = j
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		e = j
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 != 1 {
		goto o
	}
	if 15 < l1 {
		goto p
	}
	if uint32(l0+l1) <= uint32(l0) {
		e = j
		goto a
	}
	B = 0
q:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if bY != f {
		goto r
	}
	return B
a:
	return e
p:
	bK = 0
	if l0&3 == bK {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch != f&255 {
		goto s
	}
	o = l0
	p = l1
c:
	R = o
	bW = p
t:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cn != f&255 {
		goto u
	}
	aq = R
v:
	if aq == 0 {
		e = j
		goto a
	}
	return aq - l0
n:
	if l4 == 2 {
		goto w
	}
	if l1 < 2500 {
		goto h
	}
	if uint32(l3) < 6 {
		goto h
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto x
	}
h:
	h = l3 + -1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	av = 0
	if l3 == 2 {
		W = av
		aG = av
		aH = h
		goto y
	}
	aw = -2
	ax = 0
	ay = F & 255
	T = l3 + aw
	G = ax
	az = ax
	aA = h
z:
	aB = l2 + G
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == ay {
		goto A
	}
	aD = aA
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	if aE == ay {
		goto C
	}
	H = aD
D:
	aF = 1
	U = int32(int64(aF<<(uint(aE)%32)) | int64(int32(int64(aF<<(uint(aC)%32))|int64(az))))
	V = G + 2
	if h&aw != V {
		T = T + -2
		G = V
		az = U
		aA = H
		goto z
	}
	if h&1 == 0 {
		aK = U
		aL = H
		goto E
	}
	W = V
	aG = U
	aH = H
y:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+W))))
	if aI == F&255 {
		goto F
	}
	aJ = aH
G:
	aK = int32(int64(int32(1)<<(uint(aI)%32)) | int64(aG))
	aL = aJ
E:
	I = l1 - l3
	if 0 <= I {
		goto H
	}
	return -1
o:
	if l1 < 16 {
		goto I
	}
	S = 0
	if l1 == S {
		D = S
		goto e
	}
	C = l1
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+C))))
	if bZ == f&255 {
		goto K
	}
	as = C + -1
	if as == 0 {
		D = S
		goto e
	}
	C = as
	goto J
r:
	ar = B + 1
	if l1 != ar {
		B = ar
		goto q
	}
	e = j
	goto a
I:
	if uint32(l0+l1) <= uint32(l0) {
		e = j
		goto a
	}
	E = l1 + -1
L:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E))))
	if b0 == f {
		goto M
	}
	at = -1
	au = E + at
	if uint32(l0+au+1) <= uint32(l0) {
		e = at
		goto a
	}
	E = au
	goto L
N:
	if D == 0 {
		e = j
		goto a
	}
	return D - l0
e:
	goto N
K:
	D = l0 + C + -1
	goto e
M:
	return E
x:
	bg = 2
	if uint32(int32(uint32(l1)>>(uint(bg)%32))) <= uint32(int32(uint32(l3)>>(uint(bg)%32))*3) {
		goto O
	}
	cb = Fn3504(m, l0, l1, l2, l3)
	a = m.M
	return cb
w:
	aU = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aV = aU << (uint(r) % 32)
	s = l3 + -1
	if s&aU != 0 {
		goto P
	}
	aZ = s
	Z = s
	aa = aV
Q:
	if l3 == 2 {
		a9 = Z
		ac = aa
		goto R
	}
	t = aZ
	a0 = Z
	a1 = aa
S:
	a2 = t + -2
	a3 = l2 + t
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 == r {
		goto T
	}
	a5 = a0
U:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+-1))))
	if a6 == r {
		goto V
	}
	ab = a5
W:
	a7 = 1
	a8 = int32(int64(a7<<(uint(a6)%32)) | int64(int32(int64(a7<<(uint(a4)%32))|int64(a1))))
	if 2 < t {
		t = a2
		a0 = ab
		a1 = a8
		goto S
	}
	a9 = ab
	ac = a8
R:
	ba = l1 - l3
	if 0 <= ba {
		goto X
	}
	return -1
A:
	aD = T
	goto B
C:
	H = h + (G ^ -2)
	goto D
F:
	aJ = h + (W ^ -1)
	goto G
H:
	X = l0 + h
	aM = int32(int64(aK) | int64(int32(1)<<(uint(F)%32)))
	aN = l3 + -1
	g = 0
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(X+g))))
	if b1 == F&255 {
		goto Z
	}
	aO = g + 1
	if I < aO {
		Y = g
		goto i
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(X+aO))))
	if int32(uint32(aM)>>(uint(b2)%32))&1 != 0 {
		goto aa
	}
	aP = l3
ab:
	Y = aP + g
i:
	aT = Y + 1
	if aT <= I {
		g = aT
		goto Y
	}
	e = -1
	goto a
Z:
	q = 0
ac:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g+q))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if b3 == b4 {
		goto ad
	}
	if aN != q {
		goto ae
	}
	return g
aa:
	aP = 0
	goto ab
af:
	return g
ad:
	aS = q + 1
	if aN != aS {
		q = aS
		goto ac
	}
	goto af
ae:
	aQ = g + 1
	if I < aQ {
		goto ag
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+aQ))))
	if int32(uint32(aM)>>(uint(b5)%32))&1 == 0 {
		aR = l3
		goto ah
	}
ag:
	aR = aL
ah:
	Y = aR + g
	goto i
P:
	aW = l3 + -2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+s))))
	if aX == r {
		goto ai
	}
	aY = s
aj:
	aZ = aW
	Z = aY
	aa = int32(int64(int32(1)<<(uint(aX)%32)) | int64(aV))
	goto Q
ai:
	aY = aW
	goto aj
T:
	a5 = t + -1
	goto U
V:
	ab = a2
	goto W
X:
	bb = -1
	k = ba
ak:
	ad = l0 + k
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if b6 != r {
		goto al
	}
	J = l3
am:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bb+k+J))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bb+J))))
	if b7 == b8 {
		goto an
	}
	if k == 0 {
		goto ao
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+-1))))
	if int32(uint32(ac)>>(uint(b9)%32))&1 == 0 {
		ae = l3
		goto j
	}
ao:
	ae = a9
j:
	be = -1
	bf = k - ae
	if 0 < bf {
		k = bf + be
		goto ak
	}
	e = be
	goto a
al:
	if k != 0 {
		goto ap
	}
	return -1
aq:
	return k
an:
	bc = J + -1
	if 1 < bc {
		J = bc
		goto am
	}
	goto aq
ap:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ad+-1))))
	if int32(uint32(ac)>>(uint(ca)%32))&1 != 0 {
		goto ar
	}
	bd = l3
as:
	ae = bd
	goto j
ar:
	bd = 0
	goto as
O:
	bh = 0
	bi = -2
	u = l1 - l3
	l = l3 + -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l))))
	bj = K & 255
	af = l3 + bi
	L = bh
	bk = bh
	bl = l
at:
	bm = l2 + L
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bn == bj {
		goto au
	}
	bo = bl
av:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bp == bj {
		goto aw
	}
	N = bo
ax:
	bq = 1
	ag = int32(int64(bq<<(uint(bp)%32)) | int64(int32(int64(bq<<(uint(bn)%32))|int64(bk))))
	br = af + -2
	ah = L + 2
	if l&bi != ah {
		af = br
		L = ah
		bk = ag
		bl = N
		goto at
	}
	if l&1 == 0 {
		bu = ag
		bv = N
		goto ay
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ah))))
	if bs == K&255 {
		goto az
	}
	bt = N
aA:
	bu = int32(int64(int32(1)<<(uint(bs)%32)) | int64(ag))
	bv = bt
ay:
	if 0 <= u {
		goto aB
	}
	am = -1
k:
	e = am
	goto a
au:
	bo = af
	goto av
aw:
	N = l + (L ^ -2)
	goto ax
az:
	bt = br
	goto aA
aB:
	bw = int32(int64(bu) | int64(int32(1)<<(uint(K)%32)))
	bx = l3 + -1
	by = 0
	O = by
	b = by
aC:
	ai = l0 + l + b
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cc == K&255 {
		goto aD
	}
	if u <= b {
		ak = O
		al = b
		goto l
	}
	bz = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bz))))
	if int32(uint32(bw)>>(uint(cd)%32))&bz != 0 {
		goto aE
	}
	bA = l3
aF:
	ak = O
	al = bA + b
l:
	bJ = al + 1
	if bJ <= u {
		O = ak
		b = bJ
		goto aC
	}
	am = -1
	goto k
aD:
	bB = l0 + b
	n = 0
aG:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bB+n))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if ce == cf {
		goto aH
	}
	if bx == n {
		aj = b
		goto f
	}
	bC = O + n + 1
	if bC <= int32(uint32(l3)>>2) {
		goto aI
	}
	if 2000 < u-b {
		goto aJ
	}
aI:
	if u <= b {
		goto aK
	}
	bD = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bD))))
	if int32(uint32(bw)>>(uint(cg)%32))&bD == 0 {
		bE = l3
		goto aL
	}
aK:
	bE = bv
aL:
	ak = bC
	al = bE + b
	goto l
aE:
	bA = 0
	goto aF
f:
	am = aj
	goto k
aJ:
	bG = -1
	bH = Fn3504(m, bB, l1-b, l2, l3)
	a = m.M
	if bH == bG {
		goto aM
	}
	bI = bH + b
aN:
	aj = bI
	goto f
aH:
	bF = n + 1
	if bx != bF {
		n = bF
		goto aG
	}
	aj = b
	goto f
aM:
	bI = bG
	goto aN
d:
	aq = 0
	goto v
b:
	if i == 0 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl == f&255 {
		ap = c
		Q = d
		goto m
	}
	if uint32(d) < 4 {
		ap = c
		Q = d
		goto m
	}
	P = c
	an = d
aO:
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	bT = cm ^ f&255*16843009
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		o = P
		p = an
		goto c
	}
	bV = P + 4
	ao = an + -4
	if 3 < uint32(ao) {
		P = bV
		an = ao
		goto aO
	}
	ap = bV
	Q = ao
m:
	if Q == 0 {
		goto d
	}
	o = ap
	p = Q
	goto c
g:
	i = base.B2i32(l1 != bK)
	c = l0
	d = l1
	goto b
s:
	v = l1 + -1
	bL = 0
	bM = base.B2i32(v != bL)
	w = l0 + 1
	if w&3 == bL {
		i = bM
		c = w
		d = v
		goto b
	}
	if v == 0 {
		i = bM
		c = w
		d = v
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ci == f&255 {
		o = w
		p = v
		goto c
	}
	x = l1 + -2
	bN = 0
	bO = base.B2i32(x != bN)
	y = l0 + 2
	if y&3 == bN {
		i = bO
		c = y
		d = x
		goto b
	}
	if x == 0 {
		i = bO
		c = y
		d = x
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cj == f&255 {
		o = y
		p = x
		goto c
	}
	z = l1 + -3
	bP = 0
	bQ = base.B2i32(z != bP)
	bR = 3
	A = l0 + bR
	if A&bR == bP {
		i = bQ
		c = A
		d = z
		goto b
	}
	if z == 0 {
		i = bQ
		c = A
		d = z
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ck == f&255 {
		o = A
		p = z
		goto c
	}
	bS = l1 + -4
	i = base.B2i32(bS != 0)
	c = l0 + 4
	d = bS
	goto b
u:
	bX = bW + -1
	if bX != 0 {
		R = R + 1
		bW = bX
		goto t
	}
	goto d
	goto d
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aR = Fn3379(m, ah, aQ, l2&65535)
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
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3606(m *base.Module, l0 int32) int32 {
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
	Fn4503(m, 16937432, 3284)
	a = m.M
	f = 0
u:
	if f == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = Fn2682(m, aE)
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
	Q = 19648964
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	S = *(*int32)(unsafe.Add(a, _consts[70]))
	if w&4 == R {
		V = S
		goto x
	}
	T = *(*int32)(unsafe.Add(a, _consts[71]))
	aK = *(*int32)(unsafe.Add(a, uint32(T+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = aK + aL
	V = S + U<<2 + (U+3)&-4 + 4
x:
	b = Fn4589(m, V, (int32(uint32(w)>>14)&1+base.B2i32(w&24 != R))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = Q
	W = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = W + 1
y:
	Fn2386(m, b)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aM&4 == 0 {
		goto f
	}
	Fn2054(m, b, Q)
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
	Fn2323(m, x)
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
	Fn2323(m, y)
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
	Fn2323(m, p)
	a = m.M
c:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2323(m, n)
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
	Fn2323(m, t)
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
	Fn2323(m, o)
	a = m.M
	return e
q:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aw, 16988263)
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
	Fn2323(m, r)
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
	Fn2323(m, s)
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
	Fn2323(m, l)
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
	Fn2323(m, A)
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
	Fn2323(m, B)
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
	Fn2323(m, q)
	a = m.M
	c = j
	goto a
t:
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aD = Fn2802(m, aB, aC)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, i)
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
	Fn4503(m, 16937432, 3284)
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
	aJ = Fn2802(m, aH, aI)
	a = m.M
	u = aJ
	goto C
}
func Fn3951(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, S, T, b, U, g, V, h, W, i, X, j, Y, k, Z int32
	var l, aa, n, ab, o, ac, p, ad, q, ae, r, af, s, ag, t, ah int32
	var u, ai, v, aj, w, ak, x, al, y, am, z, an, A, ao, B, ap int32
	var C, aq, D, ar, E, as, F, at, G, au, H, av, I, aw, J, ax int32
	var K, ay, L, az, N, aA, aB, d, aC, O, P, Q, R, c int32
	e = Fn2267(m, 19652148, 1013)
	a = m.M
	if e == 0 {
		return 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if f == 19619052 {
		goto b
	}
	S = Fn2866(m, f, 19619052)
	a = m.M
	if S != 0 {
		goto b
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	b = 0
d:
	U = Fn2031(m, b, 16896318, 19619644)
	a = m.M
	if U < 0 {
		c = 0
		goto a
	}
	g = 0
	V = Fn2031(m, b, 16813578, 19635908)
	a = m.M
	if V < g {
		c = g
		goto a
	}
	h = 0
	W = Fn2031(m, b, 16925810, 19620436)
	a = m.M
	if W < h {
		c = h
		goto a
	}
	i = 0
	X = Fn2031(m, b, 16891682, 19571624)
	a = m.M
	if X < i {
		c = i
		goto a
	}
	j = 0
	Y = Fn2031(m, b, 16885565, 19571608)
	a = m.M
	if Y < j {
		c = j
		goto a
	}
	k = 0
	Z = Fn2031(m, b, 16868280, 19571784)
	a = m.M
	if Z < k {
		c = k
		goto a
	}
	l = 0
	aa = Fn2031(m, b, 16782756, 19617476)
	a = m.M
	if aa < l {
		c = l
		goto a
	}
	n = 0
	ab = Fn2031(m, b, 16780998, 19573120)
	a = m.M
	if ab < n {
		c = n
		goto a
	}
	o = 0
	ac = Fn2031(m, b, 16817289, 19575216)
	a = m.M
	if ac < o {
		c = o
		goto a
	}
	p = 0
	ad = Fn2031(m, b, 16919849, 19606084)
	a = m.M
	if ad < p {
		c = p
		goto a
	}
	q = 0
	ae = Fn2031(m, b, 16781745, 19579228)
	a = m.M
	if ae < q {
		c = q
		goto a
	}
	r = 0
	af = Fn2031(m, b, 16795654, 19611248)
	a = m.M
	if af < r {
		c = r
		goto a
	}
	s = 0
	ag = Fn2031(m, b, 16890830, 19582624)
	a = m.M
	if ag < s {
		c = s
		goto a
	}
	t = 0
	ah = Fn2031(m, b, 16841126, 19651392)
	a = m.M
	if ah < t {
		c = t
		goto a
	}
	u = 0
	ai = Fn2031(m, b, 16800183, 19603868)
	a = m.M
	if ai < u {
		c = u
		goto a
	}
	v = 0
	aj = Fn2031(m, b, 16795263, 19614240)
	a = m.M
	if aj < v {
		c = v
		goto a
	}
	w = 0
	ak = Fn2031(m, b, 16793657, 19635216)
	a = m.M
	if ak < w {
		c = w
		goto a
	}
	x = 0
	al = Fn2031(m, b, 16777959, 19582204)
	a = m.M
	if al < x {
		c = x
		goto a
	}
	y = 0
	am = Fn2031(m, b, 16788313, 19610276)
	a = m.M
	if am < y {
		c = y
		goto a
	}
	z = 0
	an = Fn2031(m, b, 16785353, 19608672)
	a = m.M
	if an < z {
		c = z
		goto a
	}
	A = 0
	ao = Fn2031(m, b, 16850362, 19651664)
	a = m.M
	if ao < A {
		c = A
		goto a
	}
	B = 0
	ap = Fn2031(m, b, 16799253, 19638760)
	a = m.M
	if ap < B {
		c = B
		goto a
	}
	C = 0
	aq = Fn2031(m, b, 16906907, 19632480)
	a = m.M
	if aq < C {
		c = C
		goto a
	}
	D = 0
	ar = Fn2031(m, b, 16927519, 19582912)
	a = m.M
	if ar < D {
		c = D
		goto a
	}
	E = 0
	as = Fn2031(m, b, 16869514, 19633548)
	a = m.M
	if as < E {
		c = E
		goto a
	}
	F = 0
	at = Fn2031(m, b, 16794619, 19634640)
	a = m.M
	if at < F {
		c = F
		goto a
	}
	G = 0
	au = Fn2031(m, b, 16913264, 19636064)
	a = m.M
	if au < G {
		c = G
		goto a
	}
	H = 0
	av = Fn2031(m, b, 16919876, 19606500)
	a = m.M
	if av < H {
		c = H
		goto a
	}
	I = 0
	aw = Fn2031(m, b, 16835469, 19646544)
	a = m.M
	if aw < I {
		c = I
		goto a
	}
	J = 0
	ax = Fn2031(m, b, 16843226, 19641952)
	a = m.M
	if ax < J {
		c = J
		goto a
	}
	K = 0
	ay = Fn2031(m, b, 16901327, 19637168)
	a = m.M
	if ay < K {
		c = K
		goto a
	}
	L = 0
	az = Fn2031(m, b, 16894119, 19638356)
	a = m.M
	if az < L {
		c = L
		goto a
	}
	N = 0
	aA = Fn2031(m, b, 16850139, 19651936)
	a = m.M
	if aA < N {
		c = N
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	if aB == 0 {
		goto e
	}
	d = 19571624
f:
	aC = Fn2031(m, b, 16942755, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	Q = 0
	if aC < Q {
		goto g
	}
	R = e
h:
	c = R
a:
	return c
b:
	T = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b = T
	goto d
e:
	d = 19571608
	goto f
g:
	R = Q
	goto h
}
func Fn3973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = Fn4625(m, l1, l2, p, l3, 19653268, 1, 3, p, p, c+4)
	a = m.M
	if ao == p {
		f = p
		goto a
	}
	w = ao
	N = L
A:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = 19619644
	if N == 0 {
		aq = ap
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if O == 0 {
		P = 19619644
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
	if g == 19619644 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if z == 19614240 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if bm&536870912 != 0 {
		goto e
	}
	at = 19614240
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
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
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
	aA = 16795207
H:
	Fn4467(m, bo, aA)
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
	if x == 19619644 {
		g = P
		q = ar
		y = 1
		r = 19619644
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
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bl, 16879406)
	a = m.M
	f = bk
	goto a
d:
	ah = 0
	bE = Fn4087(m, q, h, ah)
	a = m.M
	if bE < ah {
		e = ah
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bF != 19578504 {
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
	bJ = Fn5582(m, bI, 16936750, 16963679, c)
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
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bM, 16820756)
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
	Fn2323(m, h)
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
	Fn2323(m, k)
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
	aP = Fn4084(m)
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
	Fn2323(m, s)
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
	aA = 17010974
	goto H
O:
	C = Fn4086(m, q)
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
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bD, 16897700)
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
	aX = Fn3380(m, d, b+60)
	a = m.M
	if aX == 0 {
		i = aj
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = bQ
	u = aX
i:
	bX = Fn9540(m, u)
	a = m.M
	if bX == F {
		i = u
		goto c
	}
	a1 = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bY, 16816769)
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
	Fn2323(m, G)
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
	bN = Fn4013(m, d, h, k)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16869833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911385
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = Fn4454(m, bZ, 16796429, b)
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
	if ak == 19573120 {
		goto ac
	}
	bR = Fn2866(m, ak, 19573120)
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
	bT = Fn524(m, d, b+16, al)
	a = m.M
	if bT != 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = Fn770(m, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	Fn519(m, b+16)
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
	J = Fn5390(m, I, 0, 258, h, k, c+16)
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
	Fn2323(m, K)
	a = m.M
	e = J
	goto b
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var s, bb, d, bc, bd, be, t, u, bf, bg, Y, Z, J, j, aa, ab int32
	var v, ac, ad, w, bh, bi, K, ae, af, ag, ah, ai, aj, L, ak, bj int32
	var al, bk, am, b, bl, x, N, bm, bn, bo, an, o, ao, e, y, ap int32
	var O, aq, bp, bq, k, ar, br, as, c, at, au, av, bs, bt, bu, bv int32
	var aw, bw, bx, z, A, by, bz, ax, ay, P, p, az, aA, aB, aC, aD int32
	var Q, aE, bA, aF, bB, f, aG, l, aH, aI, aJ, B, aK, C, D, bC int32
	var R, bD, aL, bE, aM, bF, S, aN, aO, T, U, aP, bG, aQ, aR, E int32
	var aS, F, V, aT, aU, bH, aV, aW, W, G, aX, g, aY, X, aZ, a0 int32
	var a1, bI, bJ, bK, bL, q, H, I, n, a2, a3, a4, bM, bN, bO, bP int32
	var h, r, a5, a6, a7, bQ, bR, bS, bT, a8, a9, ba, bU, bV, bW, bX int32
	var i int32
	_, _, _, _, _ = bt, bJ, bN, bR, bV
	s = 0
	bb = m.G0
	d = bb - 32
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	if l8 != 0 {
		goto q
	}
	b = 19731580
g:
	if b == 0 {
		i = s
		goto b
	}
	bl = m.G0
	x = bl - 16
	m.G0 = x
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 19614240 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bm&536870912 != 0 {
		goto d
	}
	bn = Fn2866(m, N, 19614240)
	a = m.M
	if bn != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2698)
	a = m.M
	c = 0
a:
	m.G0 = x + 16
	if c != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		i = s
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		i = s
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[74]))
	if av == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, _consts[75]))
	bt = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bs)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	m.T0[bv].(func(*base.Module, int32))(m, b)
	a = m.M
	i = s
b:
	m.G0 = d + 32
	return i
q:
	if -1 < l8 {
		goto t
	}
	Fn4503(m, 16937735, 40)
	a = m.M
h:
	am = 0
u:
	b = am
	goto g
i:
	aa = 0
	ab = l8
	v = aa
	ac = aa
v:
	ad = 1
	w = *(*int32)(unsafe.Add(a, uint32(l7+v)))
	if ac&ad != 0 {
		K = ad
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+85))))
	K = int32(uint32(bi&64) >> 6)
w:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ae + 1
x:
	*(*int32)(unsafe.Add(a, uint32(j+v+16))) = w
	af = ab + -1
	if af != 0 {
		ab = af
		v = v + 4
		ac = K
		goto v
	}
	if K == 0 {
		am = j
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = j + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = L
	ak = j + -4
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bj&3
	al = ag + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	b = j
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	j = J
	goto i
t:
	if 20 < uint32(l8) {
		goto y
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	t = be + l8<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	if u == bd {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33]))) = bg + -1
	Fn2386(m, u)
	a = m.M
	J = u
	goto j
z:
	Z = Fn4493(m)
	a = m.M
	if Z != 0 {
		j = Z
		goto i
	}
	goto h
k:
	Y = Fn4590(m, 19637168, l8)
	a = m.M
	if Y != 0 {
		J = Y
		goto j
	}
	goto h
y:
	if 536870907 < uint32(l8) {
		goto z
	}
	goto k
r:
	if l6 != 0 {
		goto A
	}
	aw = 0
	aW = l3
	W = aw
	G = aw
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l10
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aX = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	g = Fn1564(m, d)
	a = m.M
	if g == 0 {
		q = 0
		goto e
	}
	if l2 != 0 {
		goto C
	}
	aY = l1
D:
	X = Fn4016(m, bc, g, aY, aW, l4, G)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		q = X
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		q = X
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[74]))
	if a1 == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, _consts[75]))
	bJ = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, bI)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+24)))
	m.T0[bL].(func(*base.Module, int32))(m, g)
	a = m.M
	q = X
e:
	if G == 0 {
		h = q
		r = W
		goto c
	}
	H = q
	I = W
	n = G
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		h = H
		r = I
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		h = H
		r = I
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[74]))
	if a4 == 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, _consts[75]))
	bN = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, n, 1, bM)
	a = m.M
G:
	bO = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	m.T0[bP].(func(*base.Module, int32))(m, n)
	a = m.M
	h = H
	r = I
c:
	Fn2582(m, r)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[74]))
	if a7 == 0 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[75]))
	bR = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, bQ)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+24)))
	m.T0[bT].(func(*base.Module, int32))(m, c)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		i = h
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if a9 != 0 {
		i = h
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, _consts[74]))
	if ba == 0 {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, _consts[75]))
	bV = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bU)
	a = m.M
I:
	bW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	m.T0[bX].(func(*base.Module, int32))(m, b)
	a = m.M
	i = h
	goto b
d:
	bo = *(*int32)(unsafe.Add(a, _consts[26]))
	an = Fn1934(m, l1, 19699392, bo, x+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if o == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if ao < 1073741824 {
		goto K
	}
	e = o | 1
L:
	if an != -3 {
		goto M
	}
	c = 0
	goto a
N:
	O = e & -2
	aq = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if aq == 19619052 {
		goto O
	}
	bp = Fn2866(m, aq, 19619052)
	a = m.M
	if bp == 0 {
		k = O
		goto P
	}
O:
	bq = *(*int32)(unsafe.Add(a, uint32(O+8)))
	k = bq
P:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
Q:
	if e&1 != 0 {
		c = k
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	as = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = k
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = k
	goto a
m:
	y = Fn4081(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		c = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	c = y
	goto a
M:
	if e != 1 {
		goto N
	}
	goto m
J:
	if an != -3 {
		goto m
	}
	c = 0
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	e = o
	goto L
A:
	if l6 != 0 {
		goto R
	}
	f = 19731580
f:
	if f == 0 {
		aG = 0
		h = aG
		r = aG
		goto c
	}
	l = Fn2579(m, (l6+l4)<<2)
	a = m.M
	if l != 0 {
		goto S
	}
	aH = 0
	H = aH
	I = aH
	n = f
	goto F
R:
	if !(-1 < l6) {
		Fn4503(m, 16937735, 40)
		a = m.M
		f = 0
		goto f
	}
	if 20 < uint32(l6) {
		goto T
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	z = bx + l6<<3
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	if A == bw {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33]))) = bz + -1
	Fn2386(m, A)
	a = m.M
	P = A
U:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = -1
	p = P
V:
	az = l6 << 2
	if az == 0 {
		goto W
	}
	base.MemoryFill(m, p+16, int32(0), az)
W:
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Q = p + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q
	aE = p + -4
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | bA&3
	aF = aA + 3824
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bB + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = Q
	f = p
	goto f
o:
	f = 0
	goto f
X:
	ay = Fn4493(m)
	a = m.M
	if ay != 0 {
		p = ay
		goto V
	}
	goto o
n:
	ax = Fn4590(m, 19637168, l6)
	a = m.M
	if ax != 0 {
		P = ax
		goto U
	}
	goto o
T:
	if 536870907 < uint32(l6) {
		goto X
	}
	goto n
S:
	if l4 < 1 {
		goto p
	}
	aI = l4 & 3
	if uint32(l4) < 4 {
		aN = 0
		goto Y
	}
	aJ = 0
	B = aJ
	aK = aJ
Z:
	C = l + B
	D = l3 + B
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	R = 4
	bD = *(*int32)(unsafe.Add(a, uint32(D+R)))
	*(*int32)(unsafe.Add(a, uint32(C+R))) = bD
	aL = 8
	bE = *(*int32)(unsafe.Add(a, uint32(D+aL)))
	*(*int32)(unsafe.Add(a, uint32(C+aL))) = bE
	aM = 12
	bF = *(*int32)(unsafe.Add(a, uint32(D+aM)))
	*(*int32)(unsafe.Add(a, uint32(C+aM))) = bF
	S = aK + R
	if l4&2147483644 != S {
		B = B + 16
		aK = S
		goto Z
	}
	if aI == 0 {
		goto p
	}
	aN = S
Y:
	aO = aN << 2
	T = l + aO
	U = l3 + aO
	aP = aI
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	aQ = 4
	aR = aP + -1
	if aR != 0 {
		T = T + aQ
		U = U + aQ
		aP = aR
		goto aa
	}
p:
	if l6 < 1 {
		goto ab
	}
	E = l5
	aS = l6
	F = 16
ac:
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(f+F))) = V
	aU = 4
	bH = *(*int32)(unsafe.Add(a, uint32(E+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+l4<<2+F+-16))) = bH
	aV = aS + -1
	if aV != 0 {
		E = E + 8
		aS = aV
		F = F + aU
		goto ac
	}
ab:
	aW = l
	W = l
	G = f
	goto B
C:
	aY = l2
	goto D
}
func Fn4105(m *base.Module, l0 int32) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	k = Fn3310(m, 16861263)
	a = m.M
	if k == a7 {
		goto e
	}
	Fn4458(m, a9, a8, k)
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
	Fn2323(m, k)
	a = m.M
e:
	d = 0
b:
	m.G0 = b + 16
	return d
r:
	X = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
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
		bf = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bf, 16905623)
		a = m.M
		d = X
		goto b
	}
	e = Fn2579(m, c+1)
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[76]))))
	al = bg
x:
	am = e + t
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(al)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if an == 32 {
		ao = ai
		goto y
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[76]))))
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
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[76]))))
	aq = bi
z:
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(aq)
i:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(bj)
	ar = Fn9540(m, e)
	a = m.M
	if -1 < ar {
		goto A
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bl, 16876201)
	a = m.M
	at = bk
B:
	Fn2582(m, e)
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
	bo = Fn1228(m, bn)
	a = m.M
	E = bo
	goto C
A:
	as = 0
	bm = Fn3308(m, e, ar, 1, as, as)
	a = m.M
	at = bm
	goto B
D:
	au = b + 12
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	bq = Fn3312(m, h, bp, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = bq
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = b + 8
	br = m.G0
	f = br - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if I == 19614240 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if bs&536870912 != 0 {
		goto f
	}
	bt = Fn2866(m, I, 19614240)
	a = m.M
	if bt != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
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
	Fn2323(m, K)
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
	Fn2323(m, U)
	a = m.M
	d = F
	goto b
f:
	bu = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bu != 19646544 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if av != -1 {
		aE = av
		goto l
	}
H:
	aw = Fn2347(m, n)
	a = m.M
	if aw != -1 {
		aE = aw
		goto l
	}
	j = Fn4477(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	if bv == ax {
		goto I
	}
	Fn4456(m, j)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	J = -1
	goto j
l:
	bz = Fn1934(m, G, n, aE, f+12)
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
	if ay != 19614240 {
		goto K
	}
	aA = 17017318
	aB = ax
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	by = Fn4454(m, aB, aA, f)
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
	Fn2323(m, j)
	a = m.M
	goto g
K:
	bw = Fn2866(m, ay, 19614240)
	a = m.M
	if bw != 0 {
		goto M
	}
	az = 17017359
N:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = az
	aB = bx
	goto L
M:
	az = 17017318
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	bC = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+87))))
	if bD&2 != 0 {
		goto O
	}
	Fn4503(m, 16937432, 333)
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
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	bF = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+87))))
	if bG&2 != 0 {
		goto S
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bI, 16785342)
	a = m.M
	g = bH
m:
	if g == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = Fn903(m, g, bN)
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
	Fn2323(m, g)
	a = m.M
U:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = bO
T:
	if p == 0 {
		goto a
	}
	if p != 19619644 {
		goto V
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, _consts[79])) = aR
	if aR != 0 {
		goto n
	}
	Fn2323(m, 19619644)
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
	bW = *(*int32)(unsafe.Add(a, _consts[80]))
	bX = Fn4454(m, bW, 16834878, b)
	a = m.M
	goto a
O:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	w = bE
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn4467(m, bU, 16880809)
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
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bT, 16820504)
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
	Fn2323(m, N)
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
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4462(m, bM, 19697728)
	a = m.M
	aM = bL
	goto o
X:
	aW = b + 12
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	bZ = Fn3312(m, h, bY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if b0&32 != 0 {
		goto aa
	}
	if Q == 19614240 {
		goto ab
	}
	b1 = Fn2866(m, Q, 19614240)
	a = m.M
	if b1 == 0 {
		goto ac
	}
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b2, 16789825)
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
	Fn2323(m, S)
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
	Fn2323(m, T)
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
	b3 = Fn1946(m, aX, O, P)
	a = m.M
	R = b3
	goto p
ac:
	Fn4503(m, 16937485, 2799)
	a = m.M
	R = -1
	goto p
}
func Fn4236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, d, b, aJ, N, O, aK, v, P, Q, R, S, n, T, i, g int32
	var U, V, aL, aM, j, W, X, Y, Z, aa, ab, f, aN, aO, o, p int32
	var aP, aQ, ac, ad, w, k, ae, af, ag, ah, ai, x, aj, aR, ak, aS int32
	var e, al, am, y, an, z, aT, aU, aV, q, ao, aW, r, A, B, C int32
	var ap, aq, aX, D, E, aY, h, ar, as, at, au, aZ, l, av, aw, ax int32
	var s, F, G, H, a0, a1, a2, t, ay, a3, u, I, J, K, az, aA int32
	var a4, L, aB, aC, aD, aE, aF, aG, aH, c int32
	aI = m.G0
	d = aI - 16
	m.G0 = d
	if l1 != 19619644 {
		goto t
	}
	c = l1
a:
	m.G0 = d + 16
	return c
t:
	if l1 == 19635908 {
		c = l1
		goto a
	}
	b = Fn1022(m, l1)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	aJ = Fn1998(m, l0, b, b, d+12, 1)
	a = m.M
	if aJ == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = aK
	goto a
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if Q != 0 {
		goto i
	}
	Fn2323(m, v)
	a = m.M
i:
	if l2 == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 19637168 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if S < 1 {
		c = b
		goto a
	}
	n = l1 + 16
	T = S
w:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	g = Fn4236(m, l0, i, 1)
	a = m.M
	if g != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U <= 1073741823 {
		goto y
	}
	c = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	y = d + 8
	an = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	if z == 19634640 {
		goto b
	}
	if z == 19635216 {
		goto b
	}
	aT = Fn2866(m, z, 19634640)
	a = m.M
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aV = Fn2866(m, aU, 19635216)
	a = m.M
	if aV != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3131)
	a = m.M
	D = -1
j:
	if D == 0 {
		goto k
	}
	E = e + 16
A:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = Fn4236(m, l0, aY, 1)
	a = m.M
	if h != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto c
	}
C:
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
m:
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
v:
	if R != 19635216 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f == 0 {
		c = b
		goto a
	}
	if f != 0 {
		goto D
	}
	e = 19731580
e:
	if e != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al <= 1073741823 {
		goto E
	}
	c = 0
	goto a
x:
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 19637168 {
		j = g
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+20)))
	j = aM
F:
	if j == i {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	Fn2323(m, g)
	a = m.M
n:
	ab = T + -1
	if ab != 0 {
		n = n + 4
		T = ab
		goto w
	}
	c = b
	goto a
y:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V == 0 {
		goto m
	}
	c = 0
	goto a
D:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto e
	}
	if 20 < uint32(f) {
		goto H
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	o = aO + f<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if p == aN {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))) = aQ + -1
	Fn2386(m, p)
	a = m.M
	w = p
I:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	k = w
J:
	ae = f << 2
	if ae == 0 {
		goto K
	}
	base.MemoryFill(m, k+16, int32(0), ae)
K:
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = k + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	aj = k + -4
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aR&3
	ak = af + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	e = k
	goto e
p:
	e = 0
	goto e
L:
	ad = Fn4493(m)
	a = m.M
	if ad != 0 {
		k = ad
		goto J
	}
	goto p
o:
	ac = Fn4590(m, 19637168, f)
	a = m.M
	if ac != 0 {
		w = ac
		goto I
	}
	goto p
H:
	if 536870907 < uint32(f) {
		goto L
	}
	goto o
E:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am == 0 {
		goto m
	}
	c = 0
	goto a
M:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	if aH != 0 {
		goto q
	}
	Fn2323(m, l1)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aB
	c = b
	goto a
c:
	c = 0
	goto a
k:
	aB = Fn2682(m, e)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto r
	}
	Fn2323(m, e)
	a = m.M
r:
	if aB != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF == 0 {
		goto C
	}
	goto c
b:
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ao < q {
		ap = q
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	r = aW + q<<3
	A = q
O:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == 0 {
		goto P
	}
	if B != 19635428 {
		goto Q
	}
P:
	C = A + 1
	if C <= ao {
		r = r + 8
		A = C
		goto O
	}
	ap = C
N:
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	D = 0
	goto j
Q:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = A + aq
	*(*int32)(unsafe.Add(a, uint32(d+an))) = B
	aX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	D = aq
	goto j
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ == 19637168 {
		goto R
	}
	s = h
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	F = 4
	G = d + 8
	H = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	if H == 19634640 {
		goto d
	}
	if H == 19635216 {
		goto d
	}
	a0 = Fn2866(m, H, 19634640)
	a = m.M
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a2 = Fn2866(m, a1, 19635216)
	a = m.M
	if a2 != 0 {
		goto d
	}
	Fn4503(m, 16937459, 3131)
	a = m.M
	L = -1
s:
	if L != 0 {
		E = E + F
		goto A
	}
	goto k
R:
	l = *(*int32)(unsafe.Add(a, uint32(h+20)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
S:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		s = l
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		s = l
		goto g
	}
	Fn2323(m, h)
	a = m.M
	s = l
	goto g
d:
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ay < t {
		az = t
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	u = a3 + t<<3
	I = t
U:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J == 0 {
		goto V
	}
	if J != 19635428 {
		goto W
	}
V:
	K = I + 1
	if K <= ay {
		u = u + 8
		I = K
		goto U
	}
	az = K
T:
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
	L = 0
	goto s
W:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = I + aA
	*(*int32)(unsafe.Add(a, uint32(d+F))) = J
	a4 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	L = aA
	goto s
}
func Fn4545(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, i, A, P, Q, B, R, aO, aP, S, T, U, t, aQ, aR, V int32
	var aS, aT, aU, W, C, X, D, w, E, Y, Z, aV, aa, F, u, q int32
	var G, ab, aW, j, ac, b, k, aX, ad, d, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, f, aY, aZ, H, I, a0, a1, ar, as int32
	var J, a2, a3, a4, h, a5, c, a6, at, e, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, g, a7, a8, K, L, a9, ba, N, aH int32
	var aI, x, l, r, O, aJ, bb, bc, bd, aK, be, v, s, y, aL, z int32
	var bf, bg, bh, n, o, p, aM int32
	_, _, _, _, _, _, _ = aR, aU, a1, a4, ba, bd, bh
	aN = m.G0
	i = aN - 48
	m.G0 = i
	if l0 != 0 {
		goto k
	}
	U = 0
l:
	t = Fn2579(m, U)
	a = m.M
	if t != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = Fn1228(m, aQ)
	a = m.M
	aM = -1
n:
	m.G0 = i + 48
	return aM
k:
	A = l0
o:
	*(*int32)(unsafe.Add(a, uint32(A+44))) = -2147483648
	P = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if P != 0 {
		A = P
		goto o
	}
	Q = 0
	B = l0
p:
	R = B + 48
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aP = aO & 253
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aP)
	S = Q + 4
	T = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if T != 0 {
		Q = S
		B = T
		goto p
	}
	U = S
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if V < 1 {
		goto q
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = Fn4454(m, aT, 16874222, aS)
	a = m.M
	p = -1
e:
	Fn2582(m, t)
	a = m.M
	aM = p
	goto n
q:
	if -1 < V {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = W
	C = W
	X = t + 4
r:
	D = X + -4
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(w+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+44)))
	Z = w + 20
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1 <= aV {
		goto s
	}
	v = C
	s = D
	y = Y
t:
	if E == 0 {
		n = v
		o = s
		goto f
	}
	aL = E + 44
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	if z < 0 {
		goto u
	}
	if z != y {
		goto v
	}
u:
	if y <= z {
		n = v
		o = s
		goto f
	}
	if 99 < z {
		n = v
		o = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	*(*int32)(unsafe.Add(a, uint32(aL))) = y
	n = v
	o = s + 4
f:
	if o != t {
		C = n
		X = o
		goto r
	}
	p = n
	goto e
s:
	aa = 0
	F = C
	u = Y
	q = D
	G = aa
	ab = aa
w:
	aW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	j = aW + G
	ac = j + 4
	b = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 0 {
		H = k
		I = b
		goto h
	}
	if 254 < uint32(k) {
		goto x
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))))
	if k != aX {
		H = k
		I = b
		goto h
	}
x:
	switch k {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		ad = 0
		goto y
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto z
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto A
	case 4, 7, 35, 151, 152, 153, 251:
		goto B
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto C
	case 41:
		goto D
	case 43:
		goto E
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto F
	case 45:
		goto G
	case 50:
		goto H
	case 53:
		goto I
	case 64:
		goto J
	case 65:
		goto K
	case 77:
		goto L
	case 78:
		goto M
	case 97:
		goto N
	case 104:
		goto O
	case 106:
		goto P
	case 108:
		goto Q
	default:
	case 144:
		goto R
	case 145:
		goto S
	case 146:
		goto T
	case 147:
		goto U
	case 148:
		goto V
	case 149:
		goto W
	case 150:
		goto X
	case 154:
		goto Y
	case 155:
		goto Z
	case 156:
		goto aa
	case 159:
		goto ab
	case 160:
		goto ac
	case 161:
		goto ad
	case 162:
		goto ae
	case 163:
		goto af
	case 164:
		goto ag
	case 165:
		goto ah
	case 249:
		goto ai
	case 250:
		goto aj
	}
	ad = -1
y:
	d = ad
a:
	switch k {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		aq = 0
		goto ak
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto al
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto am
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto an
	case 41:
		goto ao
	case 57:
		goto ap
	case 64:
		goto aq
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto ar
	case 79:
		goto as
	case 91:
		goto at
	case 95:
		goto au
	case 117:
		goto av
	default:
	case 183:
		goto aw
	case 184:
		goto ax
	case 186:
		goto ay
	case 190:
		goto az
	case 194:
		goto aA
	case 195:
		goto aB
	case 196:
		goto aC
	case 197:
		goto aD
	case 248:
		goto aE
	}
	aq = -1
ak:
	f = aq
c:
	if d < 0 {
		goto aF
	}
	if -1 < f {
		goto aG
	}
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	H = aY
	I = aZ
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = Fn4454(m, a0, 16873818, i)
	a = m.M
	p = -1
	goto e
aH:
	v = r
	s = l
	y = J
	goto t
aG:
	if k&2147483646 != 264 {
		goto aI
	}
	ar = 0
aJ:
	if k != 263 {
		goto aK
	}
	as = 0
aL:
	J = as + u
	if -1 < J {
		goto aM
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = Fn4454(m, a3, 16933763, i+16)
	a = m.M
	p = -1
	goto e
D:
	d = 5
	goto a
Q:
	d = b + 1
	goto a
P:
	d = b + 1
	goto a
O:
	d = b + 1
	goto a
N:
	d = b + 2
	goto a
M:
	d = b + 1
	goto a
L:
	d = b + 1
	goto a
aj:
	d = b + 3
	goto a
ai:
	d = b + 2
	goto a
K:
	d = b + 1
	goto a
J:
	d = b + 4
	goto a
ah:
	d = b + 2
	goto a
ag:
	d = b + 2
	goto a
af:
	d = b + 2
	goto a
ae:
	d = b + 2
	goto a
ad:
	d = b + 2
	goto a
ac:
	d = b + 2
	goto a
ab:
	d = b + 2
	goto a
aa:
	d = b + 3
	goto a
Z:
	d = b + 3
	goto a
Y:
	d = b + 3
	goto a
I:
	d = b + 3
	goto a
C:
	d = 1
	goto a
B:
	d = 4
	goto a
X:
	d = b + 2
	goto a
W:
	d = b + 2
	goto a
V:
	d = b + 2
	goto a
U:
	d = b + 2
	goto a
T:
	d = b + 2
	goto a
S:
	d = b + 2
	goto a
R:
	d = b + 2
	goto a
H:
	d = b + 2
	goto a
G:
	d = b << 1
	goto a
F:
	d = b
	goto a
E:
	d = b&1 | 2
	goto a
z:
	d = 3
	goto a
A:
	d = 2
	goto a
ao:
	f = 6
	goto c
av:
	f = b&255 + b>>8 + 1
	goto c
au:
	ap = 1
	f = b&ap + ap
	goto c
aD:
	ao = 1
	f = b&ao + ao
	goto c
aC:
	an = 1
	f = b&an + an
	goto c
at:
	am = 1
	f = b&am + am
	goto c
aB:
	al = 1
	f = b&al + al
	goto c
aA:
	ak = 1
	f = b&ak + ak
	goto c
az:
	aj = 1
	f = b&aj + aj
	goto c
ay:
	ai = 1
	f = b&ai + ai
	goto c
ax:
	ah = 1
	f = b&ah + ah
	goto c
aw:
	ag = 1
	f = b&ag + ag
	goto c
as:
	af = 1
	f = b&af + af
	goto c
aE:
	ae = 1
	f = b&ae + ae
	goto c
ar:
	f = b
	goto c
aq:
	f = b + 3
	goto c
ap:
	f = b + 1
	goto c
an:
	f = 3
	goto c
am:
	f = 2
	goto c
al:
	f = 1
	goto c
aM:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 66 {
		l = q
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[82])))
	if base.B2i32(uint32(h+-266) < 4294967293)&base.B2i32(a5&8 == 0) != 0 {
		l = q
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h < 0 {
		K = h
		L = c
		goto i
	}
	if 254 < uint32(h) {
		goto aN
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))))
	if h != a6 {
		K = h
		L = c
		goto i
	}
aN:
	switch h {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		at = 0
		goto aO
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto aP
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto aQ
	case 4, 7, 35, 151, 152, 153, 251:
		goto aR
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto aS
	case 41:
		goto aT
	case 43:
		goto aU
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto aV
	case 45:
		goto aW
	case 50:
		goto aX
	case 53:
		goto aY
	case 64:
		goto aZ
	case 65:
		goto a0
	case 77:
		goto a1
	case 78:
		goto a2
	case 97:
		goto a3
	case 104:
		goto a4
	case 106:
		goto a5
	case 108:
		goto a6
	default:
	case 144:
		goto a7
	case 145:
		goto a8
	case 146:
		goto a9
	case 147:
		goto ba
	case 148:
		goto bb
	case 149:
		goto bc
	case 150:
		goto bd
	case 154:
		goto be
	case 155:
		goto bf
	case 156:
		goto bg
	case 159:
		goto bh
	case 160:
		goto bi
	case 161:
		goto bj
	case 162:
		goto bk
	case 163:
		goto bl
	case 164:
		goto bm
	case 165:
		goto bn
	case 249:
		goto bo
	case 250:
		goto bp
	}
	at = -1
aO:
	e = at
b:
	switch h {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		aG = 0
		goto bq
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto br
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto bs
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto bt
	case 41:
		goto bu
	case 57:
		goto bv
	case 64:
		goto bw
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto bx
	case 79:
		goto by
	case 91:
		goto bz
	case 95:
		goto bA
	case 117:
		goto bB
	default:
	case 183:
		goto bC
	case 184:
		goto bD
	case 186:
		goto bE
	case 190:
		goto bF
	case 194:
		goto bG
	case 195:
		goto bH
	case 196:
		goto bI
	case 197:
		goto bJ
	case 248:
		goto bK
	}
	aG = -1
bq:
	g = aG
d:
	if e < 0 {
		goto bL
	}
	if -1 < g {
		goto bM
	}
bL:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = a7
	L = a8
i:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	ba = Fn4454(m, a9, 16873818, i+32)
	a = m.M
	p = -1
	goto e
aI:
	ar = f - d
	goto aJ
aK:
	as = ar
	goto aL
j:
	switch O + -257 {
	case 0, 3:
		n = r
		o = l
		goto f
	case 1, 2:
		goto bN
	default:
	}
	if O == 33 {
		n = r
		o = l
		goto f
	}
bN:
	aK = ab + 1
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aK < be {
		F = r
		u = J
		q = l
		G = G + 32
		ab = aK
		goto w
	}
	goto aH
bO:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = Fn4454(m, bc, 16874222, bb)
	a = m.M
	p = -1
	goto e
g:
	if u < F {
		goto bP
	}
	r = u
bQ:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = O + -74
	if 30 < uint32(aJ) {
		goto j
	}
	if int32(1)<<(uint(aJ)%32)&1610612743 == 0 {
		goto j
	}
	n = r
	o = l
	goto f
bM:
	N = g - e + u
	aH = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aI = aH + 44
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	if x < 0 {
		goto bR
	}
	if x != N {
		goto bO
	}
bR:
	if N <= x {
		l = q
		goto g
	}
	if 99 < x {
		l = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = N
	l = q + 4
	goto g
aT:
	e = 5
	goto b
a6:
	e = c + 1
	goto b
a5:
	e = c + 1
	goto b
a4:
	e = c + 1
	goto b
a3:
	e = c + 2
	goto b
a2:
	e = c + 1
	goto b
a1:
	e = c + 1
	goto b
bp:
	e = c + 3
	goto b
bo:
	e = c + 2
	goto b
a0:
	e = c + 1
	goto b
aZ:
	e = c + 4
	goto b
bn:
	e = c + 2
	goto b
bm:
	e = c + 2
	goto b
bl:
	e = c + 2
	goto b
bk:
	e = c + 2
	goto b
bj:
	e = c + 2
	goto b
bi:
	e = c + 2
	goto b
bh:
	e = c + 2
	goto b
bg:
	e = c + 3
	goto b
bf:
	e = c + 3
	goto b
be:
	e = c + 3
	goto b
aY:
	e = c + 3
	goto b
aS:
	e = 1
	goto b
aR:
	e = 4
	goto b
bd:
	e = c + 2
	goto b
bc:
	e = c + 2
	goto b
bb:
	e = c + 2
	goto b
ba:
	e = c + 2
	goto b
a9:
	e = c + 2
	goto b
a8:
	e = c + 2
	goto b
a7:
	e = c + 2
	goto b
aX:
	e = c + 2
	goto b
aW:
	e = c << 1
	goto b
aV:
	e = c
	goto b
aU:
	e = c&1 | 2
	goto b
aP:
	e = 3
	goto b
aQ:
	e = 2
	goto b
bu:
	g = 6
	goto d
bB:
	g = c&255 + c>>8 + 1
	goto d
bA:
	aF = 1
	g = c&aF + aF
	goto d
bJ:
	aE = 1
	g = c&aE + aE
	goto d
bI:
	aD = 1
	g = c&aD + aD
	goto d
bz:
	aC = 1
	g = c&aC + aC
	goto d
bH:
	aB = 1
	g = c&aB + aB
	goto d
bG:
	aA = 1
	g = c&aA + aA
	goto d
bF:
	az = 1
	g = c&az + az
	goto d
bE:
	ay = 1
	g = c&ay + ay
	goto d
bD:
	ax = 1
	g = c&ax + ax
	goto d
bC:
	aw = 1
	g = c&aw + aw
	goto d
by:
	av = 1
	g = c&av + av
	goto d
bK:
	au = 1
	g = c&au + au
	goto d
bx:
	g = c
	goto d
bw:
	g = c + 3
	goto d
bv:
	g = c + 1
	goto d
bt:
	g = 3
	goto d
bs:
	g = 2
	goto d
br:
	g = 1
	goto d
bP:
	r = F
	goto bQ
v:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = Fn4454(m, bg, 16874222, bf)
	a = m.M
	p = -1
	goto e
}
func Fn4928(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, r, s, af, ag, C, c, D, E, F, G, H, z, I, ah, J int32
	var ai, b, aj, t, K, ak, al, e, f, A, L, am, u, N, an, ao int32
	var g, h, O, ap, v, P, aq, ar, i, j, Q, as, w, R, at, au int32
	var k, l, S, av, x, T, aw, ax, n, o, U, ay, y, V, az, aA int32
	var p, q, W, aB, X, Y, aC, aD, Z, aE, d, aF, aa, ab, ac, ad int32
	var B int32
	ae = 0
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	if s == ae {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48]))) = ag + -1
	Fn2386(m, s)
	a = m.M
	c = s
k:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	z = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = z
	I = c + -4
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ah&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = D
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = D
	J = E + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = z
	b = c
l:
	if b == 0 {
		return 0
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto m
	}
	t = 19571624
n:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
o:
	ak = Fn2031(m, b, 16935651, t)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto p
	}
	e = 19571624
q:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	if f == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	A = 0
	if ak < A {
		goto a
	}
	L = l0 + 4
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am != 0 {
		goto r
	}
	u = 19571624
s:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
t:
	an = Fn2031(m, b, 16871067, u)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if ao != 0 {
		goto u
	}
	g = 19571624
v:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	if an < 0 {
		goto a
	}
	O = l0 + 8
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if ap != 0 {
		goto w
	}
	v = 19571624
x:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
y:
	aq = Fn2031(m, b, 16936696, v)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if ar != 0 {
		goto z
	}
	i = 19571624
A:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	if aq < 0 {
		goto a
	}
	Q = l0 + 12
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if as != 0 {
		goto B
	}
	w = 19571624
C:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
D:
	at = Fn2031(m, b, 16822068, w)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au != 0 {
		goto E
	}
	k = 19571624
F:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	if at < 0 {
		goto a
	}
	S = l0 + 16
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if av != 0 {
		goto G
	}
	x = 19571624
H:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
I:
	aw = Fn2031(m, b, 16822082, x)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if ax != 0 {
		goto J
	}
	n = 19571624
K:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	if aw < 0 {
		goto a
	}
	U = l0 + 20
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if ay != 0 {
		goto L
	}
	y = 19571624
M:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
N:
	az = Fn2031(m, b, 16810885, y)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if aA != 0 {
		goto O
	}
	p = 19571624
P:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	if az < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if uint32(W) < 3 {
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aB, 16888317)
	a = m.M
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		B = A
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		B = A
		goto h
	}
	Fn2323(m, b)
	a = m.M
	return 0
j:
	C = Fn4588(m, 19611248)
	a = m.M
	if C != 0 {
		c = C
		goto k
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto l
m:
	t = 19571608
	goto n
p:
	e = 19571608
	goto q
h:
	return B
r:
	u = 19571608
	goto s
u:
	g = 19571608
	goto v
w:
	v = 19571608
	goto x
z:
	i = 19571608
	goto A
B:
	w = 19571608
	goto C
E:
	k = 19571608
	goto F
G:
	x = 19571608
	goto H
J:
	n = 19571608
	goto K
L:
	y = 19571608
	goto M
O:
	p = 19571608
	goto P
Q:
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[83])))
	Y = Fn9540(m, X)
	a = m.M
	if -1 < Y {
		goto R
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aD, 16876201)
	a = m.M
	d = aC
S:
	if d == 0 {
		goto a
	}
	aF = Fn2031(m, b, 16869121, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if aF <= -1 {
		goto a
	}
	B = b
	goto h
R:
	Z = 0
	aE = Fn3308(m, X, Y, 1, Z, Z)
	a = m.M
	d = aE
	goto S
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var b0, aq, n, D, E, F, ar, as, d, G, b, at, o, au, av, e int32
	var aw, b1, b2, H, ax, ay, az, aA, I, aB, b3, b4, b5, p, b6, f int32
	var q, J, aC, aD, b7, aE, aF, aG, aH, K, aI, aJ, aK, aL, b8, aM int32
	var L, N, b9, ca, cb, cc, r, cd, g, s, O, aN, aO, ce, aP, aQ int32
	var aR, aS, P, aT, aU, aV, aW, cf, aX, Q, R, cg, ch, ci, t, cj int32
	var h, u, S, aY, aZ, ck, a0, a1, a2, a3, T, a4, a5, a6, a7, cl int32
	var a8, U, V, cm, cn, co, cp, v, cq, i, w, W, a9, ba, cr, bb int32
	var bc, bd, be, X, bf, bg, bh, bi, cs, bj, Y, Z, ct, cu, cv, x int32
	var cw, j, y, aa, bk, bl, cx, bm, bn, bo, bp, ab, bq, br, bs, bt int32
	var cy, bu, ac, ad, cz, cA, cB, cC, z, cD, k, A, ae, bv, bw, cE int32
	var bx, by, bz, bA, af, bB, bC, bD, bE, cF, bF, ag, ah, cG, cH, cI int32
	var cJ, B, cK, l, C, ai, bG, bH, cL, bI, bJ, bK, bL, aj, bM, bN int32
	var bO, bP, cM, bQ, ak, al, bR, cN, cO, cP, am, bS, bT, cQ, cR, cS int32
	var an, cT, bU, bV int32
	var ao, bW, bX, bY, ap, c, bZ int64
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+3668)))
	if b0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16923790
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16841429
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1+3720))) = 19665168
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l1+3664))) = aq
	*(*int32)(unsafe.Add(a, uint32(l1+3656))) = aq
	*(*int64)(unsafe.Add(a, uint32(l1+3648))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1+3700))) = l1 + 114856
	*(*int32)(unsafe.Add(a, uint32(l1+3644))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1+3952))) = 5000
	*(*int32)(unsafe.Add(a, uint32(l1+3960))) = -1
	n = l1 + 3740
	*(*int32)(unsafe.Add(a, uint32(l1+3836))) = n
	D = l1 + 3772
	*(*int32)(unsafe.Add(a, uint32(l1+3776))) = D
	E = l1 + 3756
	*(*int32)(unsafe.Add(a, uint32(l1+3760))) = E
	*(*int32)(unsafe.Add(a, uint32(l1+3744))) = n
	F = l1 + 3788
	*(*int32)(unsafe.Add(a, uint32(l1+3792))) = F
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = E
	*(*int32)(unsafe.Add(a, uint32(n))) = n
	*(*int32)(unsafe.Add(a, uint32(F))) = F
	ar = 0
	base.MemoryFill(m, l1+4160, ar, int32(268))
	ao = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[84]))) = ao
	as = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[85]))) = as
	bW = 8589934591
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[86]))) = bW
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[87]))) = ao
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[88]))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89]))) = ar
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[90]))) = as
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[92]))) = ao
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[93]))) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[94]))) = bX
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95]))) = d
	bY = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = bY
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[73]))) = bX
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = bY
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[98]))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[99]))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[100]))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[101]))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[102]))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[103]))) = d
	G = -49152
v:
	b = l1 + G
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = at
	o = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = o
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = at
	au = G + 48
	if au != 0 {
		G = au
		goto v
	}
	av = l1 + 41380
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[112]))) = av
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))) = c
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[114]))) = uint8(e)
	aw = l1 + 5672
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[115]))) = aw
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[117]))) = c
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[120]))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[121]))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[122]))) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[123]))) = aw
	base.MemoryFill(m, l1+114064, e, int32(608))
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[127]))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[128]))) = 1000
	b1 = *(*int32)(unsafe.Add(a, _consts[129]))
	if b1 != 0 {
		H = e
		goto w
	}
	b2 = Fn9306(m, 16955482)
	a = m.M
	H = b2
w:
	if H != 0 {
		goto x
	}
	I = 4000
	aB = 8190
y:
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[130]))) = uint16(I)
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[129]))
	if b4 != 0 {
		p = b3
		goto z
	}
	b5 = Fn9306(m, 16969837)
	a = m.M
	p = b5
z:
	if p == 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b6 == 0 {
		goto a
	}
	f = p
h:
	q = f + 1
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aC = J & 255
	if aC == 32 {
		f = q
		goto h
	}
	if 4294967290 < uint32(J+-14) {
		f = q
		goto h
	}
	switch aC + -43 {
	case 0:
		aD = 1
		goto i
	default:
	case 2:
		goto A
	}
	aE = f + 0
	aF = J
	aG = 1
B:
	aH = aF + -48
	if 9 < uint32(aH) {
		L = 0
		goto C
	}
	K = aE + 1
	aI = aH
	aJ = 0
D:
	aK = 10
	aL = aJ*aK - aI
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aM = b8 + -48
	if uint32(aM) < uint32(aK) {
		K = K + 1
		aI = aM
		aJ = aL
		goto D
	}
	L = aL
C:
	if aG != 0 {
		goto E
	}
	N = L
F:
	if uint32(N+-8192) < 4294959105 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[130]))) = uint16(N)
a:
	b9 = 6
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[131]))) = uint16(b9)
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[129]))
	if cb != 0 {
		r = ca
		goto G
	}
	cc = Fn9306(m, 16968781)
	a = m.M
	r = cc
G:
	if r == 0 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cd == 0 {
		goto b
	}
	g = r
j:
	s = g + 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aN = O & 255
	if aN == 32 {
		g = s
		goto j
	}
	if 4294967290 < uint32(O+-14) {
		g = s
		goto j
	}
	switch aN + -43 {
	case 0:
		aO = 1
		goto k
	default:
	case 2:
		goto H
	}
	aP = g + 0
	aQ = O
	aR = 1
I:
	aS = aQ + -48
	if 9 < uint32(aS) {
		Q = 0
		goto J
	}
	P = aP + 1
	aT = aS
	aU = 0
K:
	aV = 10
	aW = aU*aV - aT
	cf = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aX = cf + -48
	if uint32(aX) < uint32(aV) {
		P = P + 1
		aT = aX
		aU = aW
		goto K
	}
	Q = aW
J:
	if aR != 0 {
		goto L
	}
	R = Q
M:
	if 6 < uint32(R) {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[131]))) = uint16(R)
b:
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[132]))) = uint16(aB)
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[129]))
	if ch != 0 {
		t = cg
		goto N
	}
	ci = Fn9306(m, 16969805)
	a = m.M
	t = ci
N:
	if t == 0 {
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cj == 0 {
		goto c
	}
	h = t
l:
	u = h + 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aY = S & 255
	if aY == 32 {
		h = u
		goto l
	}
	if 4294967290 < uint32(S+-14) {
		h = u
		goto l
	}
	switch aY + -43 {
	case 0:
		aZ = 1
		goto m
	default:
	case 2:
		goto O
	}
	a0 = h + 0
	a1 = S
	a2 = 1
P:
	a3 = a1 + -48
	if 9 < uint32(a3) {
		U = 0
		goto Q
	}
	T = a0 + 1
	a4 = a3
	a5 = 0
R:
	a6 = 10
	a7 = a5*a6 - a4
	cl = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	a8 = cl + -48
	if uint32(a8) < uint32(a6) {
		T = T + 1
		a4 = a8
		a5 = a7
		goto R
	}
	U = a7
Q:
	if a2 != 0 {
		goto S
	}
	V = U
T:
	if uint32(V+-8192) < 4294959105 {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[132]))) = uint16(V)
c:
	cm = 6
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[133]))) = uint16(cm)
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[129]))
	if co != 0 {
		v = cn
		goto U
	}
	cp = Fn9306(m, 16968747)
	a = m.M
	v = cp
U:
	if v == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cq == 0 {
		goto d
	}
	i = v
n:
	w = i + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	a9 = W & 255
	if a9 == 32 {
		i = w
		goto n
	}
	if 4294967290 < uint32(W+-14) {
		i = w
		goto n
	}
	switch a9 + -43 {
	case 0:
		ba = 1
		goto o
	default:
	case 2:
		goto V
	}
	bb = i + 0
	bc = W
	bd = 1
W:
	be = bc + -48
	if 9 < uint32(be) {
		Y = 0
		goto X
	}
	X = bb + 1
	bf = be
	bg = 0
Y:
	bh = 10
	bi = bg*bh - bf
	cs = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	bj = cs + -48
	if uint32(bj) < uint32(bh) {
		X = X + 1
		bf = bj
		bg = bi
		goto Y
	}
	Y = bi
X:
	if bd != 0 {
		goto Z
	}
	Z = Y
aa:
	if 6 < uint32(Z) {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[133]))) = uint16(Z)
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[134]))) = uint16(I)
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[129]))
	if cu != 0 {
		x = ct
		goto ab
	}
	cv = Fn9306(m, 16969770)
	a = m.M
	x = cv
ab:
	if x == 0 {
		goto e
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cw == 0 {
		goto e
	}
	j = x
p:
	y = j + 1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bk = aa & 255
	if bk == 32 {
		j = y
		goto p
	}
	if 4294967290 < uint32(aa+-14) {
		j = y
		goto p
	}
	switch bk + -43 {
	case 0:
		bl = 1
		goto q
	default:
	case 2:
		goto ac
	}
	bm = j + 0
	bn = aa
	bo = 1
ad:
	bp = bn + -48
	if 9 < uint32(bp) {
		ac = 0
		goto ae
	}
	ab = bm + 1
	bq = bp
	br = 0
af:
	bs = 10
	bt = br*bs - bq
	cy = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bu = cy + -48
	if uint32(bu) < uint32(bs) {
		ab = ab + 1
		bq = bu
		br = bt
		goto af
	}
	ac = bt
ae:
	if bo != 0 {
		goto ag
	}
	ad = ac
ah:
	if uint32(ad+-8192) < 4294959105 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[134]))) = uint16(ad)
e:
	cz = 6
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[135]))) = uint16(cz)
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[129]))
	if cB != 0 {
		z = cA
		goto ai
	}
	cC = Fn9306(m, 16968710)
	a = m.M
	z = cC
ai:
	if z == 0 {
		goto f
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cD == 0 {
		goto f
	}
	k = z
r:
	A = k + 1
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	bv = ae & 255
	if bv == 32 {
		k = A
		goto r
	}
	if 4294967290 < uint32(ae+-14) {
		k = A
		goto r
	}
	switch bv + -43 {
	case 0:
		bw = 1
		goto s
	default:
	case 2:
		goto aj
	}
	bx = k + 0
	by = ae
	bz = 1
ak:
	bA = by + -48
	if 9 < uint32(bA) {
		ag = 0
		goto al
	}
	af = bx + 1
	bB = bA
	bC = 0
am:
	bD = 10
	bE = bC*bD - bB
	cF = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bF = cF + -48
	if uint32(bF) < uint32(bD) {
		af = af + 1
		bB = bF
		bC = bE
		goto am
	}
	ag = bE
al:
	if bz != 0 {
		goto an
	}
	ah = ag
ao:
	if 6 < uint32(ah) {
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[135]))) = uint16(ah)
f:
	cG = 2500
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[136]))) = uint16(cG)
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[129]))
	if cI != 0 {
		B = cH
		goto ap
	}
	cJ = Fn9306(m, 16966339)
	a = m.M
	B = cJ
ap:
	if B == 0 {
		goto g
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cK == 0 {
		goto g
	}
	l = B
t:
	C = l + 1
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	bG = ai & 255
	if bG == 32 {
		l = C
		goto t
	}
	if 4294967290 < uint32(ai+-14) {
		l = C
		goto t
	}
	switch bG + -43 {
	case 0:
		bH = 1
		goto u
	default:
	case 2:
		goto aq
	}
	bI = l + 0
	bJ = ai
	bK = 1
ar:
	bL = bJ + -48
	if 9 < uint32(bL) {
		ak = 0
		goto as
	}
	aj = bI + 1
	bM = bL
	bN = 0
at:
	bO = 10
	bP = bN*bO - bM
	cM = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bQ = cM + -48
	if uint32(bQ) < uint32(bO) {
		aj = aj + 1
		bM = bQ
		bN = bP
		goto at
	}
	ak = bP
as:
	if bK != 0 {
		goto au
	}
	al = ak
av:
	if uint32(al+-2501) < 4294967271 {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[136]))) = uint16(al)
g:
	bR = 1
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[129]))
	if cO != 0 {
		am = cN
		goto aw
	}
	cP = Fn9306(m, 16968674)
	a = m.M
	am = cP
aw:
	if am == 0 {
		bT = bR
		goto ax
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bT = base.B2i32(bS == 0) | base.B2i32(bS == 48)
ax:
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[137]))) = uint8(bT)
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[129]))
	if cR != 0 {
		an = cQ
		goto ay
	}
	cS = Fn9306(m, 16969556)
	a = m.M
	an = cS
ay:
	if an == 0 {
		bU = bR
		goto az
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bU = base.B2i32(cT != 48)
az:
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[138]))) = uint8(bU)
	if l1 == 19731640 {
		goto aA
	}
	bV = 0
	base.MemoryFill(m, l1+6160, bV, int32(2368))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139]))) = bV
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[140]))) = l1 + 6224
aA:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l1+3668))) = 1
	return
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ay = base.B2i32(ax != 0) & base.B2i32(ax != 48) & 1
	if ay != 0 {
		goto aB
	}
	az = 4000
aC:
	if ay != 0 {
		goto aD
	}
	aA = 8190
aE:
	I = az
	aB = aA
	goto y
aB:
	az = 63
	goto aC
aD:
	aA = 127
	goto aE
i:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	aE = q
	aF = b7
	aG = aD
	goto B
A:
	aD = 0
	goto i
E:
	N = 0 - L
	goto F
k:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aP = s
	aQ = ce
	aR = aO
	goto I
H:
	aO = 0
	goto k
L:
	R = 0 - Q
	goto M
m:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	a0 = u
	a1 = ck
	a2 = aZ
	goto P
O:
	aZ = 0
	goto m
S:
	V = 0 - U
	goto T
o:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	bb = w
	bc = cr
	bd = ba
	goto W
V:
	ba = 0
	goto o
Z:
	Z = 0 - Y
	goto aa
q:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	bm = y
	bn = cx
	bo = bl
	goto ad
ac:
	bl = 0
	goto q
ag:
	ad = 0 - ac
	goto ah
s:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bx = A
	by = cE
	bz = bw
	goto ak
aj:
	bw = 0
	goto s
an:
	ah = 0 - ag
	goto ao
u:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	bI = C
	bJ = cL
	bK = bH
	goto ar
aq:
	bH = 0
	goto u
au:
	al = 0 - ak
	goto av
}
func Fn5566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, bG, b, bH, bI, bJ, A, I, bK, bL, aj, bM, ak, bN, al, v int32
	var bO, o, J, bP, bQ, bR, bS, am, an, p, bT, ao, bU, ap, K, aq int32
	var ar, bV, h, B, w, as, L, bW, i, N, bX, bY, bZ, at, au, q int32
	var b0, av, aw, b1, ax, b2, ay, az, b3, aA, aB, aC, b4, x, aD, aE int32
	var aF, C, D, O, aG, b5, b6, b7, b8, b9, E, aH, ca, cb, P, aI int32
	var aJ, aK, cc, aL, cd, aM, aN, j, Q, R, ce, cf, cg, aO, aP, ch int32
	var S, aQ, aR, e, d, f, T, r, ci, k, U, cj, ck, cl, aS, aT int32
	var F, s, cm, aU, aV, cn, aW, co, aX, aY, cp, aZ, a0, a1, cq, cr int32
	var g, cs, G, a2, ct, cu, a3, cv, a4, cw, a5, l, V, W, cx, cy int32
	var cz, a6, a7, cA, X, a8, a9, Y, ba, bb, bc, cB, bd, cC, be, y int32
	var cD, t, Z, cE, cF, cG, cH, bf, bg, u, cI, bh, cJ, bi, aa, bj int32
	var bk, cK, n, ab, bl, bm, ac, ad, cL, cM, cN, bn, bo, cO, ae, af int32
	var bp, bq, ag, ah, br, cP, bs, cQ, bt, bu, bv, ai, bw, bx, by, bz int32
	var bA, bB, H, bC, bD, bE, bF, c int32
	_, _, _, _, _ = bU, b3, cp, cq, cJ
	z = 0
	bG = m.G0
	b = bG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = z
D:
	bH = Fn1938(m, l0, b, b+12, b+8, 0)
	a = m.M
	if bH == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = m.G0
	A = bJ - 16
	m.G0 = A
	I = Fn1789(m, bI, A+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bK == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bL, 16876685)
	a = m.M
F:
	m.G0 = A + 16
	if I != -1 {
		goto m
	}
	aj = 0
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if ak == aj {
		al = aj
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bN
G:
	if al == 0 {
		goto m
	}
	c = 0
a:
	m.G0 = b + 16
	return c
E:
	e = 0
	d = Fn1784(m, 16384)
	a = m.M
	if d == e {
		c = e
		goto a
	}
	f = Fn591(m, l3)
	a = m.M
	if f == 0 {
		goto H
	}
	T = Fn592(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if T == 0 {
		goto I
	}
	r = T
J:
	ci = m.G0
	k = ci - 16
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 19614240 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if cj&536870912 != 0 {
		goto i
	}
	ck = Fn2866(m, U, 19614240)
	a = m.M
	if ck != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	g = 0
d:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto K
	}
	if l5 == 0 {
		goto L
	}
	cs = m.G0
	G = cs - 16
	m.G0 = G
	a2 = Fn1789(m, g, G+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ct == 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cu, 16876685)
	a = m.M
M:
	m.G0 = G + 16
	if a2 != -1 {
		goto N
	}
	a3 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if a4 == a3 {
		a5 = a3
		goto O
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = cw
O:
	if a5 != 0 {
		goto b
	}
N:
	l = Fn1784(m, a2|64)
	a = m.M
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if cx&32 != 0 {
		goto P
	}
	if W == 19614240 {
		goto Q
	}
	cy = Fn2866(m, W, 19614240)
	a = m.M
	if cy == 0 {
		goto R
	}
Q:
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cz, 16789825)
	a = m.M
	X = -1
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto o
	}
	Fn2323(m, l)
	a = m.M
o:
	if X < 0 {
		goto b
	}
L:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb
	if bb != 0 {
		goto c
	}
	ag = Y
p:
	Fn2323(m, ag)
	a = m.M
c:
	ah = Fn592(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	if ah != 0 {
		r = ah
		goto J
	}
I:
	br = 0
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, uint32(cP+88)))
	if bs == br {
		bt = br
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = cQ
S:
	if bt != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	ai = 1
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		c = ai
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		c = ai
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = ai
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = m.G0
	o = bO - 16
	m.G0 = o
	J = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if J == 19634640 {
		goto g
	}
	if J == 19635216 {
		goto g
	}
	bP = Fn2866(m, J, 19634640)
	a = m.M
	if bP != 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bR = Fn2866(m, bQ, 19635216)
	a = m.M
	if bR != 0 {
		goto g
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	h = -1
e:
	m.G0 = o + 16
	if h < 0 {
		c = 0
		goto a
	}
	B = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = 4
	L = b + as
	bW = m.G0
	i = bW - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	if N == 19614240 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bX&536870912 != 0 {
		goto j
	}
	bY = Fn2866(m, N, 19614240)
	a = m.M
	if bY != 0 {
		goto j
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = -1
r:
	m.G0 = i + 16
	if O < 0 {
		c = B
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG != 0 {
		goto T
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, b8, b6, b7)
	a = m.M
	c = b5
	goto a
g:
	bS = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bS != 19646544 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if am != -1 {
		ar = am
		goto s
	}
U:
	an = Fn2347(m, v)
	a = m.M
	if an != -1 {
		ar = an
		goto s
	}
	p = Fn4477(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	if bT == ao {
		goto V
	}
	Fn4456(m, p)
	a = m.M
	h = -1
	goto e
s:
	bV = Fn2663(m, l4, v, ar, o+12)
	a = m.M
	h = bV
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	bU = Fn4454(m, ao, 17017394, o)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		h = -1
		goto e
	}
	K = -1
	aq = ap + K
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		h = K
		goto e
	}
	Fn2323(m, p)
	a = m.M
	h = K
	goto e
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bZ != 19646544 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if at != -1 {
		aC = at
		goto t
	}
W:
	au = Fn2347(m, w)
	a = m.M
	if au != -1 {
		aC = au
		goto t
	}
	q = Fn4477(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if b0 == av {
		goto X
	}
	Fn4456(m, q)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	O = -1
	goto r
t:
	b4 = Fn1934(m, l1, w, aC, i+12)
	a = m.M
	if b4 != -3 {
		goto Y
	}
	C = 0
	D = -1
l:
	*(*int32)(unsafe.Add(a, uint32(L))) = C
	O = D
	goto r
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aw != 19614240 {
		goto Z
	}
	ay = 17017318
	az = av
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	b3 = Fn4454(m, az, ay, i)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	Fn2323(m, q)
	a = m.M
	goto k
Z:
	b1 = Fn2866(m, aw, 19614240)
	a = m.M
	if b1 != 0 {
		goto ab
	}
	ax = 17017359
ac:
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = ax
	az = b2
	goto aa
ab:
	ax = 17017318
	goto ac
Y:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if x == 0 {
		aD = 0
		C = aD
		D = aD
		goto l
	}
	aE = 1
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		C = x
		D = aE
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	C = x
	D = aE
	goto l
T:
	b9 = m.G0
	E = b9 - 16
	m.G0 = E
	aH = Fn1789(m, aG, E+12)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ca == 0 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cb, 16876685)
	a = m.M
ad:
	m.G0 = E + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	if aJ != 0 {
		goto u
	}
	Fn2323(m, P)
	a = m.M
u:
	if aH != -1 {
		goto ae
	}
	aK = 0
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aL == aK {
		aM = aK
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cd
af:
	if aM != 0 {
		c = B
		goto a
	}
ae:
	if h != 0 {
		goto ag
	}
	aN = I
ah:
	j = Fn1784(m, aH<<12|aN)
	a = m.M
	if j == 0 {
		c = B
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if ce&32 != 0 {
		goto ai
	}
	if R == 19614240 {
		goto aj
	}
	cf = Fn2866(m, R, 19614240)
	a = m.M
	if cf == 0 {
		goto ak
	}
aj:
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cg, 16789825)
	a = m.M
	S = -1
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto w
	}
	Fn2323(m, j)
	a = m.M
w:
	if -1 < S {
		goto D
	}
	c = B
	goto a
ag:
	aN = I | 2048
	goto ah
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
al:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
am:
	ch = Fn1946(m, l0, Q, j)
	a = m.M
	S = ch
	goto v
ak:
	Fn4503(m, 16937485, 2799)
	a = m.M
	S = -1
	goto v
H:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		c = e
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		c = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = e
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto x
	}
	Fn2323(m, d)
	a = m.M
x:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto y
	}
	Fn2323(m, f)
	a = m.M
y:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		c = e
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		c = e
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		c = e
		goto a
	}
	Fn2323(m, H)
	a = m.M
	c = e
	goto a
i:
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cl != 19646544 {
		goto an
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if aS != -1 {
		a1 = aS
		goto z
	}
an:
	aT = Fn2347(m, r)
	a = m.M
	if aT != -1 {
		a1 = aT
		goto z
	}
	F = 0
	s = Fn4477(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	if cm == aU {
		goto ao
	}
	Fn4456(m, s)
	a = m.M
	g = F
	goto d
z:
	cq = Fn1934(m, l0, r, a1, k+12)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = cr
	goto d
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aV != 19614240 {
		goto ap
	}
	aX = 17017318
	aY = aU
aq:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	cp = Fn4454(m, aY, aX, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		g = F
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		g = F
		goto d
	}
	Fn2323(m, s)
	a = m.M
	g = F
	goto d
ap:
	cn = Fn2866(m, aV, 19614240)
	a = m.M
	if cn != 0 {
		goto ar
	}
	aW = 17017359
as:
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	aX = aW
	aY = co
	goto aq
ar:
	aW = 17017318
	goto as
K:
	bc = 0
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if bd == bc {
		be = bc
		goto at
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = cC
at:
	if be != 0 {
		goto b
	}
	if l2 == 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cD = m.G0
	t = cD - 16
	m.G0 = t
	Z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Z == 19634640 {
		goto h
	}
	if Z == 19635216 {
		goto h
	}
	cE = Fn2866(m, Z, 19634640)
	a = m.M
	if cE != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cG = Fn2866(m, cF, 19635216)
	a = m.M
	if cG != 0 {
		goto h
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	n = -1
f:
	m.G0 = t + 16
	if n < 0 {
		goto b
	}
	if n != 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm
	if bm == 0 {
		ag = ab
		goto p
	}
	goto c
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a7 + 1
av:
	cA = Fn1946(m, l0, V, l)
	a = m.M
	X = cA
	goto n
R:
	Fn4503(m, 16937485, 2799)
	a = m.M
	X = -1
	goto n
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if cL&32 != 0 {
		goto aw
	}
	if ad == 19614240 {
		goto ax
	}
	cM = Fn2866(m, ad, 19614240)
	a = m.M
	if cM == 0 {
		goto ay
	}
ax:
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cN, 16789825)
	a = m.M
	ae = -1
B:
	if ae < 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	if bq != 0 {
		goto c
	}
	ag = af
	goto p
h:
	cH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cH != 19646544 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if bf != -1 {
		bk = bf
		goto C
	}
az:
	bg = Fn2347(m, y)
	a = m.M
	if bg != -1 {
		bk = bg
		goto C
	}
	u = Fn4477(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	if cI == bh {
		goto aA
	}
	Fn4456(m, u)
	a = m.M
	n = -1
	goto f
C:
	cK = Fn2663(m, l2, y, bk, t+12)
	a = m.M
	n = cK
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	cJ = Fn4454(m, bh, 17017394, t)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		n = -1
		goto f
	}
	aa = -1
	bj = bi + aa
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		n = aa
		goto f
	}
	Fn2323(m, u)
	a = m.M
	n = aa
	goto f
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn + 1
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aC:
	cO = Fn1946(m, l0, ac, d)
	a = m.M
	ae = cO
	goto B
ay:
	Fn4503(m, 16937485, 2799)
	a = m.M
	ae = -1
	goto B
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, l, W, X, Y, n, o, x, Z, aa, ab, y, c, z, ac, ad int32
	var ae, A, af, B, ag, C, ah, j, b, f, p, d, ai, aj, ak, al int32
	var D, E, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, F, ay int32
	var az, aA, aB, aC, k, h, g, q, e, aD, aE, r, aF, i, aG, G int32
	var H, aH, aI, aJ, I, J, K, aK, aL, s, L, t, u, N, O, P int32
	var aM, v, Q, R, S, aN, aO, aP, aQ, aR, aS, T, aT, aU, aV, w int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, U, ba int32
	var bb, bc int32
	V = m.G0
	l = V - 16
	m.G0 = l
	if l2 == 0 {
		goto j
	}
r:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = W
	X = Fn9189(m, l0, 17036222, 32)
	a = m.M
	if -1 < X {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[141]))
	if Y == 27 {
		goto r
	}
j:
	if uint32(l1) < 256 {
		goto a
	}
	if l1 == -842150451 {
		goto a
	}
	if l1 == -572662307 {
		goto a
	}
	if l1 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l1) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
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
	if 4294967039 < uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if -2 < o {
		goto s
	}
	if o == -842150451 {
		goto a
	}
	if o == -572662307 {
		goto a
	}
	if o == -33686019 {
		goto a
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if y == 0 {
		goto k
	}
	c = y
	z = 0
u:
	if uint32(c) < 256 {
		goto g
	}
	if c == -842150451 {
		goto g
	}
	if c == -572662307 {
		goto g
	}
	if c == -33686019 {
		goto g
	}
	if uint32(c) < 4294967040 {
		goto v
	}
g:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = ac
	ad = Fn9189(m, l0, 17035870, 16)
	a = m.M
	if -1 < ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[141]))
	if ae == 27 {
		goto g
	}
f:
	m.G0 = l + 16
	return
a:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = Z
	aa = Fn9189(m, l0, 17035806, 23)
	a = m.M
	if -1 < aa {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, _consts[141]))
	if ab == 27 {
		goto a
	}
w:
	goto f
s:
	x = 1
	if uint32(x) < uint32(o+x) {
		goto t
	}
	goto a
k:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = ba
	bb = Fn9189(m, l0, 17035830, 20)
	a = m.M
	if -1 < bb {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, _consts[141]))
	if bc == 27 {
		goto k
	}
x:
	goto f
v:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+38))))
	if af == 3 {
		goto l
	}
	B = c + 12
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if ag == 0 {
		goto b
	}
	C = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if ah == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(j) < 256 {
		goto b
	}
	if j == -842150451 {
		goto b
	}
	if j == -572662307 {
		goto b
	}
	if j == -33686019 {
		goto b
	}
	if 4294967039 < uint32(j) {
		goto b
	}
	b = j & -2
	f = 1
	if uint32(b) < 256 {
		d = f
		goto d
	}
	if b == -842150451 {
		d = f
		goto d
	}
	if b == -572662307 {
		d = f
		goto d
	}
	if b == -33686019 {
		d = f
		goto d
	}
	if 4294967039 < uint32(b) {
		d = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(p) < 256 {
		d = f
		goto d
	}
	if p == -842150451 {
		d = f
		goto d
	}
	if p == -572662307 {
		d = f
		goto d
	}
	if p == -33686019 {
		d = f
		goto d
	}
	d = base.B2i32(4294967039 < uint32(p))
d:
	if d != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ai != 19578504 {
		goto b
	}
y:
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = aj
	ak = Fn9189(m, l0, 17031627, 7)
	a = m.M
	if -1 < ak {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, _consts[141]))
	if al == 27 {
		goto y
	}
z:
	D = b + 80
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(E+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		goto h
	}
A:
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = ao
	ap = Fn9189(m, l0, 17031393, 1)
	a = m.M
	if -1 < ap {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, _consts[141]))
	if aq == 27 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn5739(m, l0, ar)
	a = m.M
C:
	as = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = as
	at = Fn9189(m, l0, 17031393, 1)
	a = m.M
	if -1 < at {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, _consts[141]))
	if au == 27 {
		goto C
	}
D:
	F = 0
m:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = ay
	az = Fn9189(m, l0, 17031609, 7)
	a = m.M
	if -1 < az {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, _consts[141]))
	if aA == 27 {
		goto m
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aC == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 256 {
		goto c
	}
	if k == -842150451 {
		goto c
	}
	if k == -572662307 {
		goto c
	}
	if k == -33686019 {
		goto c
	}
	if 4294967039 < uint32(k) {
		goto c
	}
	h = k & -2
	g = 1
	if uint32(h) < 256 {
		e = g
		goto e
	}
	if h == -842150451 {
		e = g
		goto e
	}
	if h == -572662307 {
		e = g
		goto e
	}
	if h == -33686019 {
		e = g
		goto e
	}
	if 4294967039 < uint32(h) {
		e = g
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(q) < 256 {
		e = g
		goto e
	}
	if q == -842150451 {
		e = g
		goto e
	}
	if q == -572662307 {
		e = g
		goto e
	}
	if q == -33686019 {
		e = g
		goto e
	}
	e = base.B2i32(4294967039 < uint32(q))
e:
	if e != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 19578504 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = aE - h + -128
	if r < 0 {
		goto c
	}
	aF = m.G0
	i = aF - 32
	m.G0 = i
	if -1 < r {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	s = aG
i:
	m.G0 = i + 32
	if s < 0 {
		goto c
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(L)
	t = s
	u = L
G:
	N = 9
	O = 10
	P = base.I32_div_u_s(t, O)
	aM = t - P*O | 48
	*(*uint8)(unsafe.Add(a, uint32(l+5+u+N))) = uint8(aM)
	v = u + -1
	if uint32(N) < uint32(t) {
		t = P
		u = v
		goto G
	}
	Q = 0 - v
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto H
	}
	S = R
n:
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = aN
	aO = Fn9189(m, l0, l+5+v+10, S)
	a = m.M
	if -1 < aO {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, _consts[141]))
	if aP == 27 {
		goto n
	}
I:
	T = F
o:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = aT
	aU = Fn9189(m, l0, 17031507, 4)
	a = m.M
	if -1 < aU {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, _consts[141]))
	if aV == 27 {
		goto o
	}
J:
	w = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if w == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 != 0 {
		goto K
	}
p:
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = aY
	aZ = Fn9189(m, l0, 16976304, 3)
	a = m.M
	if -1 < aZ {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[141]))
	if a0 == 27 {
		goto p
	}
q:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = a1
	a2 = Fn9189(m, l0, 17038673, 1)
	a = m.M
	if -1 < a2 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[141]))
	if a3 == 27 {
		goto q
	}
b:
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = a7
	a8 = Fn9189(m, l0, 17035851, 18)
	a = m.M
	if -1 < a8 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[141]))
	if a9 == 27 {
		goto b
	}
L:
	goto f
l:
	if A == 0 {
		goto f
	}
	U = z + 1
	if U != 100 {
		c = A
		z = U
		goto u
	}
	goto f
h:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = av
	aw = Fn9189(m, l0, 16976304, 3)
	a = m.M
	if -1 < aw {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, _consts[141]))
	if ax == 27 {
		goto h
	}
M:
	F = 1
	goto m
c:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = aQ
	aR = Fn9189(m, l0, 16976304, 3)
	a = m.M
	if -1 < aR {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, _consts[141]))
	if aS == 27 {
		goto c
	}
N:
	T = 1
	goto o
F:
	G = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if G == 0 {
		goto O
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+68)))
	if H != 0 {
		aH = Fn4947(m, b, H, int32(uint32(r)>>1))
		a = m.M
		s = aH
		goto i
	}
O:
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aI<<1 <= r {
		s = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	I = *(*int32)(unsafe.Add(a, uint32(b+92)))
	J = I + 16
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	K = 8
	aK = *(*int32)(unsafe.Add(a, uint32(I+K)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J + aK
	aL = Fn990(m, r, i+K)
	a = m.M
	s = aL
	goto i
H:
	S = Q
	goto n
K:
	Fn5739(m, l0, w)
	a = m.M
P:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = a4
	a5 = Fn9189(m, l0, 17038673, 1)
	a = m.M
	if -1 < a5 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[141]))
	if a6 == 27 {
		goto P
	}
Q:
	if T == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, ay, b, az, Q, R, k, S, e, n, D, T, E, U, aA, r int32
	var aB, aC, aD, s, V, aE, W, aF, X, Y, l, F, Z, aG, t, aH int32
	var aI, aJ, u, aa, aK, ab, aL, ac, ad, G, o, ae, aM, v, aN, aO int32
	var aP, w, af, aQ, ag, aR, ah, ai, H, x, aj, aS, y, aT, aU, aV int32
	var z, ak, aW, al, aX, am, an, ao, I, J, ap, aY, A, aZ, a0, a1 int32
	var B, aq, a2, ar, a3, as, at, a4, a5, f, g, h, i, j, au, a6 int32
	var a7, a8, C, a9, d, K, p, ba, av, bb, bc, bd, be, bf, bg, bh int32
	var L, bi, bj, N, bk, bl, O, aw, ax, c, bm int32
	var q int64
	_, _, _ = a7, bj, bl
	P = 0
	ay = m.G0
	b = ay - 112
	m.G0 = b
	if l3 == P {
		Q = P
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Q = az
i:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	if l1 == R {
		goto e
	}
	if 6 < uint32(l2) {
		goto e
	}
	if l3 == 0 {
		e = l1
		goto j
	}
e:
	k = 0
	S = Fn4625(m, l1, l2, k, l3, 19853204, k, 6, k, k, b+80)
	a = m.M
	if S == k {
		c = k
		goto a
	}
	e = S
j:
	n = 0
	D = 15
	T = 8
	E = Q + l2
	if E != 0 {
		goto k
	}
	f = -1
	g = 8
	h = n
	i = D
	j = T
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if au == 19619052 {
		goto f
	}
	a6 = Fn2866(m, au, 19619052)
	a = m.M
	if a6 != 0 {
		goto f
	}
	a7 = Fn4492(m)
	a = m.M
	C = 0
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	d = Fn5916(m, a9)
	a = m.M
	if d == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 2129
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 2130
	*(*int32)(unsafe.Add(a, uint32(d+48))) = 0
	K = d + 8
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	p = Fn8705(m, K, f, j, i, g, h, 16983231, 56)
	a = m.M
	switch p + 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 4:
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if p == -6 {
		goto p
	}
	L = bh
q:
	if L != 0 {
		N = L
		goto d
	}
	switch p + 5 {
	case 0:
		N = 16868017
		goto d
	default:
	case 2:
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16796750
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bj = Fn4454(m, bi, 16834682, b)
	a = m.M
c:
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		c = O
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		c = O
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = O
a:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bm == 0 {
		goto s
	}
	Fn519(m, b+32)
	a = m.M
s:
	m.G0 = b + 112
	return c
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U != 0 {
		goto t
	}
	l = -1
	F = E
u:
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Z != 0 {
		goto v
	}
	G = F
	o = 8
w:
	ae = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ae != 0 {
		goto x
	}
	H = G
	x = 15
y:
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj != 0 {
		goto z
	}
	ao = H
	I = 8
A:
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ap == J {
		at = J
		goto g
	}
	aY = m.G0
	A = aY - 16
	m.G0 = A
	aZ = Fn1789(m, ap, A+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a0 == 0 {
		B = aZ
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a1, 16788227)
	a = m.M
	B = -1
B:
	m.G0 = A + 16
	if B != -1 {
		goto h
	}
	aq = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if ar == aq {
		as = aq
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a3
C:
	if as == 0 {
		goto h
	}
	c = 0
	goto a
t:
	aA = m.G0
	r = aA - 16
	m.G0 = r
	aB = Fn1789(m, U, r+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aC == 0 {
		s = aB
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aD, 16788227)
	a = m.M
	s = -1
D:
	m.G0 = r + 16
	if s != -1 {
		goto E
	}
	V = 0
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if W == V {
		X = V
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aF
F:
	if X != 0 {
		c = 0
		goto a
	}
E:
	Y = E + -1
	if Y != 0 {
		l = s
		F = Y
		goto u
	}
	f = s
	g = 8
	h = n
	i = D
	j = T
	goto b
v:
	aG = m.G0
	t = aG - 16
	m.G0 = t
	aH = Fn1789(m, Z, t+12)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aI == 0 {
		u = aH
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aJ, 16788227)
	a = m.M
	u = -1
G:
	m.G0 = t + 16
	if u != -1 {
		goto H
	}
	aa = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if ab == aa {
		ac = aa
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aL
I:
	if ac != 0 {
		c = 0
		goto a
	}
H:
	ad = F + -1
	if ad != 0 {
		G = ad
		o = u
		goto w
	}
	f = l
	g = 8
	h = n
	i = D
	j = u
	goto b
x:
	aM = m.G0
	v = aM - 16
	m.G0 = v
	aN = Fn1789(m, ae, v+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aO == 0 {
		w = aN
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aP, 16788227)
	a = m.M
	w = -1
J:
	m.G0 = v + 16
	if w != -1 {
		goto K
	}
	af = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if ag == af {
		ah = af
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aR
L:
	if ah != 0 {
		c = 0
		goto a
	}
K:
	ai = G + -1
	if ai != 0 {
		H = ai
		x = w
		goto y
	}
	f = l
	g = 8
	h = n
	i = w
	j = o
	goto b
z:
	aS = m.G0
	y = aS - 16
	m.G0 = y
	aT = Fn1789(m, aj, y+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aU == 0 {
		z = aT
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aV, 16788227)
	a = m.M
	z = -1
M:
	m.G0 = y + 16
	if z != -1 {
		goto N
	}
	ak = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if al == ak {
		am = ak
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = aX
O:
	if am != 0 {
		c = 0
		goto a
	}
N:
	an = H + -1
	if an == 0 {
		f = l
		g = z
		h = n
		i = x
		j = o
		goto b
	}
	ao = an
	I = z
	goto A
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a5 = Fn524(m, a4, b+32, 0)
	a = m.M
	if a5 != 0 {
		c = J
		goto a
	}
	f = l
	g = I
	h = at
	i = x
	j = o
	goto b
h:
	if uint32(ao) < 2 {
		f = l
		g = I
		h = B
		i = x
		j = o
		goto b
	}
	at = B
	goto g
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = a8
	goto l
n:
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bg, 16853552)
	a = m.M
	goto c
m:
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bf, 16796705)
	a = m.M
	goto c
o:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(d+73))) = uint8(ba)
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == 0 {
		c = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = Fn8709(m, K, av, bb)
	a = m.M
	switch bc + 2 {
	case 0:
		goto P
	default:
	case 2:
		c = d
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, be, 17019520)
	a = m.M
	goto c
P:
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bd, 16779257)
	a = m.M
	goto c
d:
	bk = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16796750
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	bl = Fn4454(m, bk, 16830555, b+16)
	a = m.M
	goto c
p:
	L = 16875404
	goto q
r:
	N = 16939073
	goto d
}
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn581(m, l0)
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
		U = 16912317
		goto s
	}
r:
	U = 16876757
s:
	aB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = Fn4454(m, aC, U, y)
	a = m.M
	e = -1
a:
	m.G0 = y + 16
	return e
q:
	V = 16793373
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
	aI = *(*int32)(unsafe.Add(a, _consts[142]))
	aJ = Fn4459(m, r, aI, 16832682, c+16)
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
	aN = Fn9512(m, Z, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa+100)))
	ab = base.B2i32(l4 == 19619644)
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
	aP = Fn2344(m, l1, g, 0)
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
	Fn2323(m, d)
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
	aS = Fn2344(m, l1, w, 0)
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
	if k != 19571608 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, _consts[143]))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, 19571608)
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
	Fn2323(m, b)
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
	A = Fn903(m, l4, g)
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
	Fn2323(m, g)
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
	if k != 19620436 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, _consts[144])) = ap
	if ap != 0 {
		goto l
	}
	Fn2323(m, 19620436)
	a = m.M
l:
	aq = 0
	aR = Fn2344(m, l1, b, aq)
	a = m.M
	s = h
	t = i
	d = b
	u = aq
	q = j
	l = aR
	goto b
G:
	B = Fn903(m, l4, p)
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
	Fn2323(m, p)
	a = m.M
	b = B
	goto e
H:
	if k != 19571624 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, _consts[145])) = al
	if al != 0 {
		goto m
	}
	Fn2323(m, 19571624)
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
	Fn2323(m, b)
	a = m.M
n:
	L = h
	C = j + 1
	goto I
K:
	N = Fn2345(m, k)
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
	Fn2323(m, k)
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
	Fn2323(m, x)
	a = m.M
	e = P
	goto a
}
func Fn6113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn581(m, l0)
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
		U = 16912317
		goto s
	}
r:
	U = 16876757
s:
	aB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = Fn4454(m, aC, U, y)
	a = m.M
	e = -1
a:
	m.G0 = y + 16
	return e
q:
	V = 16793550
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
	aI = *(*int32)(unsafe.Add(a, _consts[142]))
	aJ = Fn4459(m, r, aI, 16832682, c+16)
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
	aN = Fn9512(m, Z, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa+100)))
	ab = base.B2i32(l4 == 19619644)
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
	aP = Fn2344(m, g, l1, 0)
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
	Fn2323(m, d)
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
	aS = Fn2344(m, w, l1, 0)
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
	if k != 19571608 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, _consts[143]))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, 19571608)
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
	Fn2323(m, b)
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
	A = Fn903(m, l4, g)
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
	Fn2323(m, g)
	a = m.M
	D = n
	E = o
	w = A
	F = v
	goto c
G:
	B = Fn903(m, l4, p)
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
	Fn2323(m, p)
	a = m.M
	b = B
	goto e
H:
	if k != 19571624 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, _consts[145])) = al
	if al != 0 {
		goto l
	}
	Fn2323(m, 19571624)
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
	Fn2323(m, b)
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
	if k != 19620436 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, _consts[144])) = ap
	if ap != 0 {
		goto n
	}
	Fn2323(m, 19620436)
	a = m.M
n:
	aq = 0
	aR = Fn2344(m, b, l1, aq)
	a = m.M
	s = h
	t = i
	d = b
	u = aq
	q = j
	l = aR
	goto b
K:
	L = Fn2345(m, k)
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
	Fn2323(m, k)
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
	Fn2323(m, x)
	a = m.M
	e = P
	goto a
}
func Fn6239(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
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
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[146]))))
	if uint64(cj) < uint64(l0) {
		goto s
	}
	aa = 3
	ck = *(*int64)(unsafe.Add(a, uint32(A<<(uint(aa)%32))+uint32(_consts[147])))
	aB = base.I32_wrap_i64(l0)
	cl = *(*int64)(unsafe.Add(a, uint32(aB<<(uint(aa)%32))+uint32(_consts[148])))
	aC = base.I32_wrap_i64(l0 - l1)
	cm = *(*int64)(unsafe.Add(a, uint32(aC<<(uint(aa)%32))+uint32(_consts[147])))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[149]))))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[149]))))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[149]))))
	j = ck * cl * cm << (uint((cn-(co+cp))&4294967295) % 64)
	if 1024 < uint64(j) {
		goto t
	}
	o = base.I32_wrap_i64(j)<<4 + 19674560
c:
	return o
i:
	if 1024 < uint64(e) {
		goto u
	}
	z = base.I32_wrap_i64(e)<<4 + 19674560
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
	x = base.I32_wrap_i64(d)<<4 + 19674560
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
	f = Fn6239(m, l0, Z, l2)
	a = m.M
	if f == O {
		i = O
		goto a
	}
	v = Fn6239(m, l0-Z, l1-Z, l2)
	a = m.M
	if v == 0 {
		P = f
		goto m
	}
	b = Fn548(m, f, v)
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
	Fn2323(m, f)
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
	Fn2323(m, v)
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
	cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(l1)<<3)+uint32(_consts[150])))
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
	s = base.I32_wrap_i64(l0)<<4 + 19674560
f:
	return s
s:
	if 13 < uint64(l1) {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[151])))
	if uint64(cq) < uint64(l0) {
		goto b
	}
	if 2 <= uint64(l1) {
		goto E
	}
	if 1024 < uint64(l0) {
		goto F
	}
	q = base.I32_wrap_i64(l0)<<4 + 19674560
g:
	return q
t:
	if 1073741823 < uint64(j) {
		goto G
	}
	bN = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	if C == bN {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33]))) = bP + -1
	Fn2386(m, C)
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
	ab = Fn1781(m, aF)
	a = m.M
	if ab != 0 {
		goto L
	}
	o = 0
	goto c
H:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		bQ = Fn4493(m)
		a = m.M
		o = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < aD {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aD + 1
M:
	Fn2386(m, n)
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
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	if F == bR {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))) = bT + -1
	Fn2386(m, F)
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
	ad = Fn1781(m, aI)
	a = m.M
	if ad != 0 {
		goto U
	}
	q = 0
	goto g
Q:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		bU = Fn4493(m)
		a = m.M
		q = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	aG = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aG + 1
V:
	Fn2386(m, p)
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
	cv = *(*int64)(unsafe.Add(a, uint32(aM<<(uint(aN)%32))+uint32(_consts[147])))
	aO = base.I32_wrap_i64(l0)
	cw = *(*int64)(unsafe.Add(a, uint32(aO<<(uint(aN)%32))+uint32(_consts[148])))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[149]))))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[149]))))
	l = cv * cw << (uint((cx-cy)&4294967295) % 64)
	if 1024 < uint64(l) {
		goto aa
	}
	u = base.I32_wrap_i64(l)<<4 + 19674560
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
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	if I == bV {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33]))) = bX + -1
	Fn2386(m, I)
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
	af = Fn1781(m, aL)
	a = m.M
	if af != 0 {
		goto ag
	}
	s = 0
	goto f
ac:
	r = Fn2589(m, 16)
	a = m.M
	if r == 0 {
		bY = Fn4493(m)
		a = m.M
		s = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	aJ = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aJ + 1
ah:
	Fn2386(m, r)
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
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	if L == bZ {
		goto ak
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32]))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33]))) = b1 + -1
	Fn2386(m, L)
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
	ah = Fn1781(m, aR)
	a = m.M
	if ah != 0 {
		goto ao
	}
	u = 0
	goto h
ak:
	t = Fn2589(m, 16)
	a = m.M
	if t == 0 {
		b2 = Fn4493(m)
		a = m.M
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19610276
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aP + 1
ap:
	Fn2386(m, t)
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
	aY = Fn540(m, b, g, 116)
	a = m.M
	if aY != 19620436 {
		Q = aY
		goto as
	}
	b4 = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, _consts[144])) = a0
	if a0 != 0 {
		goto p
	}
	Fn2323(m, 19620436)
	a = m.M
p:
	a1 = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a2 = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+a2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b6
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ca = Fn4454(m, b9, 17025835, h)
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
	Fn2323(m, b)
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
	Fn2323(m, g)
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
	Fn2323(m, P)
	a = m.M
	return 0
A:
	if b == 0 {
		return b
	}
	g = Fn6239(m, l1, Z, 1)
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
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	if S == cb {
		goto au
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33]))) = cd + -1
	Fn2386(m, S)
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
	aj = Fn1781(m, a9)
	a = m.M
	if aj != 0 {
		goto ay
	}
	x = 0
	goto e
au:
	w = Fn2589(m, 16)
	a = m.M
	if w == 0 {
		ce = Fn4493(m)
		a = m.M
		x = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 19610276
	a7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < a7 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = a7 + 1
az:
	Fn2386(m, w)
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
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	if V == cf {
		goto aC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33]))) = ch + -1
	Fn2386(m, V)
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
	al = Fn1781(m, bc)
	a = m.M
	if al != 0 {
		goto aG
	}
	z = 0
	goto d
aC:
	y = Fn2589(m, 16)
	a = m.M
	if y == 0 {
		ci = Fn4493(m)
		a = m.M
		z = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 19610276
	ba = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ba + 1
aH:
	Fn2386(m, y)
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
func Fn6309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4467(m, bB, 16984733)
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
	Fn4467(m, bq, 17013340)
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
	Fn4467(m, br, 16897631)
	a = m.M
	i = -1
	goto c
k:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if bt != 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, bu, 16927231)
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
	aa = Fn6311(m, l0, l1, l2)
	a = m.M
	if !(0 <= aa) {
		i = -1
		goto c
	}
	if !(uint32(l2) <= uint32(aa)) {
		bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, bv, 16927231)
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
	b = Fn1784(m, j)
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
	if G == 19614240 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if bD&536870912 != 0 {
		goto h
	}
	bE = Fn2866(m, G, 19614240)
	a = m.M
	if bE != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2624)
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
	Fn2323(m, b)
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
	I = Fn2581(m, as, H<<2)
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
	Fn2323(m, b)
	a = m.M
	c = K
	goto a
h:
	bF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bF != 19646544 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ae != -1 {
		an = ae
		goto m
	}
H:
	af = Fn2347(m, b)
	a = m.M
	if af != -1 {
		an = af
		goto m
	}
	x = 0
	o = Fn4477(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	if bG == ag {
		goto I
	}
	Fn4456(m, o)
	a = m.M
	h = x
	goto d
m:
	bK = Fn1934(m, F, b, an, l+12)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = bL
	goto d
I:
	ah = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ah != 19614240 {
		goto J
	}
	aj = 17017318
	ak = ag
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	bJ = Fn4454(m, ak, aj, l)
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
	Fn2323(m, o)
	a = m.M
	h = x
	goto d
J:
	bH = Fn2866(m, ah, 19614240)
	a = m.M
	if bH != 0 {
		goto L
	}
	ai = 17017359
M:
	bI = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = ai
	ak = bI
	goto K
L:
	ai = 17017318
	goto M
i:
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	bP = Fn1228(m, bO)
	a = m.M
	c = k
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bS = m.G0
	n = bS - 16
	m.G0 = n
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if N == 19614240 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bT&536870912 != 0 {
		goto j
	}
	bU = Fn2866(m, N, 19614240)
	a = m.M
	if bU != 0 {
		goto j
	}
	Fn4503(m, 16937485, 2624)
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
	Fn2323(m, b)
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
	b5 = Fn4454(m, b4, 16922501, e)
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
	Fn4503(m, 16937735, 96)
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
	cj = Fn2368(m, z, f+12, 19712160, f+8)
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
	Fn2323(m, v)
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
	Fn2323(m, A)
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
	Fn2323(m, b)
	a = m.M
	c = Q
	goto a
j:
	bV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bV != 19646544 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aB != -1 {
		aK = aB
		goto p
	}
U:
	aC = Fn2347(m, b)
	a = m.M
	if aC != -1 {
		aK = aC
		goto p
	}
	y = 0
	q = Fn4477(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	if bW == aD {
		goto V
	}
	Fn4456(m, q)
	a = m.M
	g = y
	goto e
p:
	b0 = Fn1934(m, L, b, aK, n+12)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = b1
	goto e
V:
	aE = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aE != 19614240 {
		goto W
	}
	aG = 17017318
	aH = aD
X:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	bZ = Fn4454(m, aH, aG, n)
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
	Fn2323(m, q)
	a = m.M
	g = y
	goto e
W:
	bX = Fn2866(m, aE, 19614240)
	a = m.M
	if bX != 0 {
		goto Y
	}
	aF = 17017359
Z:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = aF
	aH = bY
	goto X
Y:
	aF = 17017318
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
	Fn2323(m, b)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = Fn4454(m, cw, 16814633, e+16)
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
	if R == 19614240 {
		goto ab
	}
	cq = Fn2866(m, R, 19614240)
	a = m.M
	if cq == 0 {
		goto ac
	}
ab:
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cr, 16789825)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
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
	ci = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, z, ci, 16896653)
	a = m.M
	d = ch
	goto b
S:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aX
	a2 = -2
	P = Fn922(m, z, cm&a2, v&a2, aX)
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
	Fn2323(m, B)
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
	Fn2323(m, C)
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
	cs = Fn1946(m, a7, b, d)
	a = m.M
	S = cs
	goto r
ac:
	Fn4503(m, 16937485, 2799)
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
	V = Fn2581(m, bg, U<<2)
	a = m.M
	if V != 0 {
		goto ah
	}
v:
	cu = Fn4493(m)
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
func Fn6347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn4625(m, an, A, l2, k, 19863692, T, T, k, k, j+16)
	a = m.M
	if o == k {
		e = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	U = 16795051
	ao = 16967237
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
	aa = 16967237
	aF = W
x:
	x = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if x != 0 {
		goto y
	}
	aS = 16795051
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
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4467(m, b6, 16927357)
	a = m.M
B:
	e = -1
a:
	m.G0 = j + 48
	return e
C:
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	r = 16967237
	s = 16795051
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
	V = Fn2345(m, aq)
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
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 19619644 {
		goto F
	}
	as = 16896318
G:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(l))) = 16843726
	bI = Fn4454(m, bF, 16823403, l)
	a = m.M
	m.G0 = l + 16
	e = g
	goto a
E:
	c = Fn3380(m, v, j+12)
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
	Fn4467(m, bP, 16842662)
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
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	if x != 19619644 {
		goto N
	}
	aG = 16896318
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(n))) = 16843726
	bW = Fn4454(m, bT, 16823403, n)
	a = m.M
	m.G0 = n + 16
	e = g
	goto a
M:
	d = Fn3380(m, x, j+12)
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
	Fn4467(m, b3, 16842662)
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
	b8 = Fn6343(m, l0)
	a = m.M
V:
	ae = l0 + 120
	b9 = Fn2340(m, f, 19718636, ae)
	a = m.M
	if b9 < 0 {
		goto h
	}
	ca = Fn2340(m, f, 19719636, l0+112)
	a = m.M
	if ca < 0 {
		goto h
	}
	aU = l0 + 108
	cb = Fn2340(m, f, 19719520, aU)
	a = m.M
	if cb < 0 {
		goto h
	}
	aV = l0 + 116
	cc = Fn2340(m, f, 19719700, aV)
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
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cf, 16817494)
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
	Fn2323(m, I)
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
	Fn2323(m, J)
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
	Fn2323(m, K)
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
	Fn2323(m, L)
	a = m.M
	z = af
i:
	if z < 0 {
		goto g
	}
	a8 = l0 + 128
	cg = Fn2585(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg
	a9 = Fn2585(m, s)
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
	cj = Fn1228(m, ci)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 0
	goto B
Y:
	if h == 0 {
		goto Z
	}
	if h != 19619644 {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = t
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = 19861988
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
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	cs = Fn4454(m, cr, 16899538, O)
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
	b = Fn4589(m, bl, (int32(uint32(ak)>>14)&1+base.B2i32(ak&24 != bh))<<3)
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
	Fn2386(m, b)
	a = m.M
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i+84))))
	if cw&4 == 0 {
		goto p
	}
	Fn2054(m, b, i)
	a = m.M
p:
	if b != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	goto g
aa:
	ba = Fn591(m, h)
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
	bp = Fn2579(m, 32)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 32
	al = Fn2579(m, 128)
	a = m.M
	if al != 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = Fn1228(m, cB)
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
	Fn2323(m, b)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	by = Fn1228(m, cA)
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
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bd = Fn6824(m, b, U, W)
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
	g = 19619644
C:
	Y = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if Y == 0 {
		u = g
		goto f
	}
	bg = Fn1954(m, Y, g, t+12)
	a = m.M
	if bg != 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bi = Fn1964(m, bh, g, g)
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
	Fn2323(m, g)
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
	h = 19619644
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ac == 0 {
		w = h
		goto g
	}
	bm = Fn1954(m, ac, h, v+12)
	a = m.M
	if bm != 0 {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bo = Fn1964(m, bn, h, h)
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
	Fn2323(m, h)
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
	i = 19619644
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ag == 0 {
		y = i
		goto h
	}
	bs = Fn1954(m, ag, i, x+12)
	a = m.M
	if bs != 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bu = Fn1964(m, bt, i, i)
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
	Fn2323(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2867
	aj = 17018093
	ak = 16
	al = c + ak
	K = 0
	bw = m.G0
	d = bw - ak
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	z = Fn5126(m, aj, K)
	a = m.M
	if z < K {
		e = K
		goto i
	}
	if z != 0 {
		goto K
	}
	e = 19619644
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
	bB = *(*int32)(unsafe.Add(a, _consts[152]))
	if bB == bA {
		goto q
	}
	A = 19876064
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
	Fn2323(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(ar+132))) = 2865
N:
	f = an
	goto a
B:
	bf = Fn9540(m, l2)
	a = m.M
	X = Fn3391(m, l2, bf, 16795051)
	a = m.M
	if X != 0 {
		g = X
		goto C
	}
	u = 0
	goto f
E:
	bl = Fn9540(m, l3)
	a = m.M
	ab = Fn3391(m, l3, bl, 16795051)
	a = m.M
	if ab != 0 {
		h = ab
		goto F
	}
	w = 0
	goto g
H:
	br = Fn9540(m, l4)
	a = m.M
	af = Fn3391(m, l4, br, 16795051)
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
		by = Fn5127(m, d+8, d+4)
		a = m.M
		e = by
		goto i
	}
	bz = Fn5128(m, d+8, d+4, 0, z)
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
	l = Fn900(m, bH, k, e, bG)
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
	Fn2323(m, k)
	a = m.M
r:
	if l != 0 {
		goto b
	}
	ax = 825
	bI = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = Fn4461(m, N)
	a = m.M
	j = Fn1927(m)
	a = m.M
	if j == bI {
		goto c
	}
	r = Fn988(m, 16937951, 16882375, ax)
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
	Fn2323(m, j)
	a = m.M
c:
	Fn4487(m, ay)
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
	Fn2323(m, e)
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
	bN = *(*int32)(unsafe.Add(a, _consts[152]))
	if bN == bM {
		goto t
	}
	C = 19876064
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
	Fn2323(m, D)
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
	*(*int32)(unsafe.Add(a, uint32(aN+132))) = 2865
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
	Fn2323(m, e)
	a = m.M
	f = 0
	goto a
R:
	n = Fn1511(m, N, r, j, 0)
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
	Fn2323(m, j)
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
	Fn2323(m, r)
	a = m.M
v:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+20))) = ax
	Fn4451(m, N, ay)
	a = m.M
	bJ = Fn5731(m, n)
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
	Fn2323(m, n)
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
	aO = Fn1789(m, l, E+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bT == 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bU, 16876685)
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
	Fn2323(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16882375
	bZ = m.G0
	p = bZ - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	aV = p + 12
	Fn3245(m, aV)
	a = m.M
	b0 = Fn3325(m, aV, 16887849, c)
	a = m.M
	if -1 < b0 {
		goto ac
	}
	Fn3249(m, p+12)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	b6 = Fn4454(m, b5, 17026190, F)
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
	Fn2323(m, q)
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
	Fn2323(m, H)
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
	Fn2323(m, I)
	a = m.M
l:
	f = aO
	goto a
ac:
	b1 = Fn3264(m, p+12)
	a = m.M
	q = b1
	goto ad
af:
	G = Fn1242(m, P, q)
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
	Fn2323(m, G)
	a = m.M
	s = Q
	goto d
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	bm = Fn6824(m, l0, W, Y)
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
	e = 19619644
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ab == 0 {
		u = e
		goto f
	}
	bp = Fn1954(m, ab, e, t+12)
	a = m.M
	if bp != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	br = Fn1964(m, bq, e, e)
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
	Fn2323(m, e)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bs
f:
	m.G0 = t + 16
	if l3 != 0 {
		goto H
	}
	ae = 19619644
I:
	bu = m.G0
	v = bu - 16
	m.G0 = v
	if l5 != 0 {
		goto J
	}
	f = 19619644
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ag == 0 {
		w = f
		goto g
	}
	bw = Fn1954(m, ag, f, v+12)
	a = m.M
	if bw != 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	by = Fn1964(m, bx, f, f)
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
	Fn2323(m, f)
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
	g = 19619644
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		y = g
		goto h
	}
	bC = Fn1954(m, ak, g, x+12)
	a = m.M
	if bC != 0 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bE = Fn1964(m, bD, g, g)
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
	Fn2323(m, g)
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
	h = 19619644
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ao == 0 {
		A = h
		goto i
	}
	bI = Fn1954(m, ao, h, z+12)
	a = m.M
	if bI != 0 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bK = Fn1964(m, bJ, h, h)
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
	Fn2323(m, h)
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
	i = 19619644
T:
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if as == 0 {
		C = i
		goto j
	}
	bO = Fn1954(m, as, i, B+12)
	a = m.M
	if bO != 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bQ = Fn1964(m, bP, i, i)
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
	Fn2323(m, i)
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
	av = 16964249
	aw = 16
	ax = b + aw
	N = 0
	bS = m.G0
	c = bS - aw
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	D = Fn5126(m, av, N)
	a = m.M
	if D < N {
		d = N
		goto k
	}
	if D != 0 {
		goto V
	}
	d = 19619644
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
	bX = *(*int32)(unsafe.Add(a, _consts[152]))
	if bX == bW {
		goto u
	}
	E = 19876064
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
	Fn2323(m, F)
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
	*(*int32)(unsafe.Add(a, uint32(aC+132))) = 2865
a:
	m.G0 = b + 48
	return
E:
	bo = Fn9540(m, l1)
	a = m.M
	aa = Fn3391(m, l1, bo, 16795051)
	a = m.M
	if aa != 0 {
		e = aa
		goto F
	}
	u = 0
	goto f
H:
	bt = Fn3308(m, l3, l4, 0, 16795051, 0)
	a = m.M
	ae = bt
	goto I
J:
	bv = Fn9540(m, l5)
	a = m.M
	af = Fn3391(m, l5, bv, 16795051)
	a = m.M
	if af != 0 {
		f = af
		goto K
	}
	w = 0
	goto g
M:
	bB = Fn9540(m, l6)
	a = m.M
	aj = Fn3391(m, l6, bB, 16795051)
	a = m.M
	if aj != 0 {
		g = aj
		goto N
	}
	y = 0
	goto h
P:
	bH = Fn9540(m, l7)
	a = m.M
	an = Fn3391(m, l7, bH, 16795051)
	a = m.M
	if an != 0 {
		h = an
		goto Q
	}
	A = 0
	goto i
S:
	bN = Fn9540(m, l8)
	a = m.M
	ar = Fn3391(m, l8, bN, 16795051)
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
		bU = Fn5127(m, c+8, c+4)
		a = m.M
		d = bU
		goto k
	}
	bV = Fn5128(m, c+8, c+4, 0, D)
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
	Fn2323(m, d)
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
	q = Fn900(m, b3, k, d, b2)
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
	Fn2323(m, k)
	a = m.M
v:
	if q != 0 {
		goto b
	}
	aI = 648
	b4 = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = Fn4461(m, P)
	a = m.M
	j = Fn1927(m)
	a = m.M
	if j == b4 {
		goto c
	}
	r = Fn988(m, 16937951, 16869673, aI)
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
	Fn2323(m, j)
	a = m.M
c:
	Fn4487(m, aJ)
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
	Fn2323(m, d)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[152]))
	if b9 == b8 {
		goto x
	}
	G = 19876064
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
	Fn2323(m, H)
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
	*(*int32)(unsafe.Add(a, uint32(aX+132))) = 2865
ai:
	goto a
aa:
	l = Fn1511(m, P, r, j, 0)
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
	Fn2323(m, j)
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
	Fn2323(m, r)
	a = m.M
z:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+20))) = aI
	Fn4451(m, P, aJ)
	a = m.M
	b5 = Fn5731(m, l)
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
	Fn2323(m, l)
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
	Fn2323(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16869673
	ci = m.G0
	o = ci - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	a4 = o + 12
	Fn3245(m, a4)
	a = m.M
	cj = Fn3325(m, a4, 16887849, b)
	a = m.M
	if -1 < cj {
		goto ak
	}
	Fn3249(m, o+12)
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
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	cp = Fn4454(m, co, 17026190, I)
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
	Fn2323(m, p)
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
	Fn2323(m, K)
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
	Fn2323(m, L)
	a = m.M
n:
	goto a
ak:
	ck = Fn3264(m, o+12)
	a = m.M
	p = ck
	goto al
an:
	J = Fn1242(m, R, p)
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
	Fn2323(m, J)
	a = m.M
	s = S
	goto d
}
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aO = Fn6824(m, l0, J, L)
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
	aQ = Fn4010(m, O, 16869537)
	a = m.M
	if aQ != 0 {
		c = 0
		goto b
	}
l:
	Q = 0
	R = l2 + 12
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	j = Fn2792(m, aR)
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
	U = Fn6868(m, aT+y)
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
	Fn2323(m, j)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[152]))
	if aZ == aY {
		goto n
	}
	B = 0
	p = 19876064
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
	Fn2323(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(ab+132))) = 2865
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn8940(m, bw, l2)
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
	e = 19619644
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ad == 0 {
		n = e
		goto g
	}
	a6 = Fn1954(m, ad, e, r+12)
	a = m.M
	if a6 != 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a8 = Fn1964(m, a7, e, e)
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
	Fn2323(m, e)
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
	Fn2323(m, c)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if ba == 0 {
		goto q
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[152]))
	if bc == bb {
		goto q
	}
	C = 0
	s = 19876064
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
	Fn2323(m, t)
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
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2865
G:
	goto a
m:
	aV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(d))) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2867
	aW = Fn5125(m, 17018136, d)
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
	am = 16964269
	D = 0
	bh = m.G0
	b = bh - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	u = Fn5126(m, am, D)
	a = m.M
	if u < D {
		f = D
		goto i
	}
	if u != 0 {
		goto H
	}
	f = 19619644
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
	bm = *(*int32)(unsafe.Add(a, _consts[152]))
	if bm == bl {
		goto r
	}
	E = 0
	v = 19876064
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
	Fn2323(m, w)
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
	*(*int32)(unsafe.Add(a, uint32(ar+132))) = 2865
K:
	goto a
B:
	a5 = Fn9540(m, l1)
	a = m.M
	ac = Fn3391(m, l1, a5, 16795051)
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
		bj = Fn5127(m, b+8, b+4)
		a = m.M
		f = bj
		goto i
	}
	bk = Fn5128(m, b+8, b+4, 0, u)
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
	x = Fn900(m, bs, h, f, br)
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
	Fn2323(m, h)
	a = m.M
s:
	if x != 0 {
		goto M
	}
	av = 729
	bt = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = Fn4461(m, F)
	a = m.M
	g = Fn1927(m)
	a = m.M
	if g == bt {
		goto e
	}
	o = Fn988(m, 16937951, 16869696, av)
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
	Fn2323(m, g)
	a = m.M
e:
	Fn4487(m, aw)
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
	Fn6827(m, l0)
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
	Fn2323(m, f)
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
	Fn2323(m, x)
	a = m.M
	goto d
N:
	k = Fn1511(m, F, o, g, 0)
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
	Fn2323(m, g)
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
	Fn2323(m, o)
	a = m.M
u:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+20))) = av
	Fn4451(m, F, aw)
	a = m.M
	bu = Fn5731(m, k)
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
	Fn2323(m, k)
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
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, c, ay, az, k, aA, aB, o, i, d, E, t, F, z, aC, G int32
	var u, H, I, aD, A, aE, J, K, L, b, N, O, l, aF, aG, P int32
	var j, Q, v, R, S, T, U, h, aH, aI, B, aJ, aK, aL, C, aM int32
	var q, aN, aO, aP, V, W, w, aQ, D, aR, aS, X, r, x, aT, Y int32
	var Z, aa, ab, ac, p, ad, ae, aU, af, ag, ah, aV, ai, aW, y, n int32
	var aj, ak, al, am, an, ao, ap, aq, e, f, ar, as, at, au, s, av int32
	var aw, g int32
	_, _ = aJ, aN
	ax = m.G0
	c = ax - 32
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 != 0 {
		o = l1
		i = 0
		goto k
	}
	k = Fn2333(m, l1)
	a = m.M
	if k != 0 {
		goto q
	}
	g = 0
a:
	m.G0 = c + 32
	return g
b:
	if i == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	s = 0
	if e == s {
		g = s
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		g = s
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		g = s
		goto a
	}
	Fn2323(m, e)
	a = m.M
	g = s
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		e = b
		f = d
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		e = b
		f = d
		goto b
	}
	Fn2323(m, j)
	a = m.M
	e = b
	f = d
	goto b
l:
	Fn2323(m, ao)
	a = m.M
	g = an
	goto a
h:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	O = 8
	l = *(*int32)(unsafe.Add(a, uint32(b+O)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l2 != 0 {
		goto r
	}
	P = N
s:
	j = Fn7137(m, aF, l0+12, b, c+28, aG, P)
	a = m.M
	if j != 0 {
		goto t
	}
	Q = l0 + 24
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	if v != 0 {
		goto u
	}
	e = b
	f = 0
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		b = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	b = o
	goto h
w:
	e = 0
	f = d
	goto b
x:
	A = 0
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aE, 16988878)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		g = A
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K == 0 {
		an = A
		ao = k
		goto l
	}
	g = A
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		z = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		z = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	z = t
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	Fn3451(m, c+28, o)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC == 0 {
		goto w
	}
	G = l0 + 24
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if I != 0 {
		goto i
	}
	Fn2323(m, u)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b = aD
	goto h
q:
	aA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&16 == 0 {
		goto x
	}
	o = k
	i = k
	goto k
t:
	if d == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l <= h {
		goto n
	}
	if l-h < 3 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(c+B))) = 16782500
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[153]))
	aL = m.G0
	C = aL - B
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn910(m, aM, aK, 16811062, c)
	a = m.M
	m.G0 = C + B
	if q == 0 {
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[153]))
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, aP, aO, q)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto c
	}
	Fn2323(m, q)
	a = m.M
	goto c
r:
	P = 3
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(R <= 1073741823) {
		e = b
		f = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	if S != 0 {
		e = b
		f = 0
		goto b
	}
	Fn2323(m, v)
	a = m.M
	e = b
	f = 0
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	if i == 0 {
		g = j
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		g = j
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		g = j
		goto a
	}
	an = j
	ao = i
	goto l
y:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h != 0 {
		goto p
	}
	if l < w {
		goto p
	}
	aQ = Fn3457(m, b)
	a = m.M
	n = aQ
d:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = n
	if n == 0 {
		goto c
	}
	goto n
p:
	if h < 0 {
		goto z
	}
	if l < w {
		goto A
	}
	D = w
B:
	if -1 < D {
		goto C
	}
z:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aS, 16906276)
	a = m.M
	n = aR
	goto d
C:
	X = 19697544
	if l < h {
		y = X
		goto e
	}
	if w <= h {
		y = X
		goto e
	}
	r = D - h
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if x&64 == 0 {
		goto D
	}
	if x&32 == 0 {
		goto E
	}
	Y = b + 20
F:
	Z = Y + h
	if r != 1 {
		goto G
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	ab = aa & 255
	if aa < 0 {
		goto H
	}
	ac = ab*24 + 19724404
I:
	n = ac
	goto d
A:
	D = l
	goto B
e:
	n = y
	goto d
D:
	ag = b + 28
	ah = int32(uint32(x)>>2) & 7
	if x&32 != 0 {
		ai = ag
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = aV
J:
	aW = Fn3316(m, ah, ai+ah*h, r)
	a = m.M
	y = aW
	goto e
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = aT
	goto F
G:
	p = Fn3297(m, r, 127)
	a = m.M
	if p != 0 {
		goto K
	}
	n = 0
	goto d
H:
	ac = ab<<5 + 19723380
	goto I
K:
	ad = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if ad&32 == 0 {
		goto L
	}
	if ad&64 != 0 {
		goto M
	}
	ae = 28
N:
	af = p + ae
O:
	if r == 0 {
		y = p
		goto e
	}
	base.MemoryCopy(m, af, Z, r)
	n = p
	goto d
L:
	aU = *(*int32)(unsafe.Add(a, uint32(p+28)))
	af = aU
	goto O
M:
	ae = 20
	goto N
}
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, an, F, j, G, x, H, ao, ap, I, aq, J, K, k int32
	var r, c, i, ar, as, L, s, at, au, y, N, av, z, e, aw, O int32
	var P, Q, R, ax, S, A, B, ay, az, aA, aB, aC, l, n, o, C int32
	var aD, aE, T, U, aF, aG, V, f, aH, p, aI, aJ, aK, W, X, Y int32
	var aL, d, D, Z, aa, aM, ab, aN, aO, ac, ad, ae, af, aP, g, t int32
	var ag, ah, aQ, aR, aS, u, ai, aj, v, ak, al, h, aT int32
	var q, w int64
	_, _, _ = as, au, aI
	E = 0
	am = m.G0
	b = am - 112
	m.G0 = b
	if l3 == E {
		F = E
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = an
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	if l3 != 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if uint32(l2+-1) < 2 {
		x = l1
		goto n
	}
h:
	j = 0
	G = Fn4625(m, l1, l2, j, l3, 19883184, 1, 2, j, j, b+52)
	a = m.M
	if G == j {
		h = j
		goto a
	}
	x = G
n:
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = Fn524(m, ao, b+8, H)
	a = m.M
	if ap != 0 {
		h = H
		goto a
	}
	if F+l2 == 1 {
		K = 0
		goto o
	}
	I = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x+4)))
	J = Fn2345(m, aq)
	a = m.M
	if J < I {
		h = I
		goto a
	}
	K = J
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = b + 76
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(b+104))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if i != 0 {
		goto p
	}
	z = k
	e = r
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + z
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw + z
	O = l0 + 8
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(Q) <= uint32(P) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(O)))
	ax = *(*int32)(unsafe.Add(a, uint32(R+24)))
	S = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0+12, R, b+60, Q-P, c)
	a = m.M
	switch S + 2 {
	case 0, 2:
		goto i
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aS = Fn7139(m, aQ, b+60, aR, S)
	a = m.M
	if aS == 0 {
		goto r
	}
b:
	if e == 0 {
		goto c
	}
	if e == r {
		goto c
	}
	Fn2582(m, e)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
e:
	h = 0
a:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aT == 0 {
		goto s
	}
	Fn519(m, b+8)
	a = m.M
s:
	m.G0 = b + 112
	return h
p:
	if !(k <= i^2147483647) {
		ar = *(*int32)(unsafe.Add(a, _consts[2]))
		as = Fn1228(m, ar)
		a = m.M
		goto c
	}
	L = i + k
	s = Fn2579(m, L)
	a = m.M
	if s == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[2]))
		au = Fn1228(m, at)
		a = m.M
		goto c
	}
	y = l0 + 32
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N == 0 {
		goto t
	}
	base.MemoryCopy(m, s, l0+24, N)
t:
	if k == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, s+av, r, k)
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = L
	e = s
	goto q
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		l = B
		n = A
		goto j
	}
	if uint32(A) <= uint32(B) {
		l = B
		n = A
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aA = Fn7139(m, ay, b+60, az, -2)
	a = m.M
	if aA != 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = aC
	n = aB
j:
	if uint32(n) <= uint32(l) {
		goto k
	}
	o = n - l
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if C^2147483647 < o {
		goto w
	}
	if C+o < 9 {
		goto x
	}
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = n - T
	aF = 0
	aG = m.G0
	V = 32
	f = aG - V
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f+16))) = U
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 16782500
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	aH = *(*int32)(unsafe.Add(a, _consts[154]))
	p = Fn909(m, aH, 16811068, f)
	a = m.M
	m.G0 = f + V
	if p == 0 {
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[154]))
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, aK, aJ, p)
	a = m.M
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
	goto b
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if D != 0 {
		goto y
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	aM = Fn3290(m)
	a = m.M
	g = aM
g:
	if g == 0 {
		goto b
	}
	if e == r {
		goto z
	}
	Fn2582(m, e)
	a = m.M
z:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		h = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		h = g
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		h = g
		goto a
	}
	Fn2323(m, t)
	a = m.M
	h = g
	goto a
x:
	if o == 0 {
		goto A
	}
	base.MemoryCopy(m, l0+C+24, l, o)
A:
	Y = l0 + 32
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + o
	goto k
v:
	if i == 0 {
		goto B
	}
	base.MemoryCopy(m, l0+24, e, i)
B:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = i
	goto b
y:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+109))))
	if aN != ab {
		g = d
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aO != D {
		goto C
	}
	af = d
D:
	aP = Fn3295(m, af)
	a = m.M
	g = aP
	goto g
C:
	ac = Fn3296(m, d, D)
	a = m.M
	if ac != 0 {
		af = ac
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	g = 0
	goto g
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, b, aR, d, T, h, U, t, B, aS, C, aT, u, D, V, aU int32
	var aV, aW, i, aX, aY, aZ, a0, a1, a2, a3, E, W, X, n, Y, Z int32
	var a4, a5, v, F, aa, a6, a7, a8, j, a9, ba, bb, bc, bd, be, bf int32
	var G, ab, ac, o, c, ad, bg, bh, bi, bj, ae, H, Q, bk, bl, p int32
	var bm, bn, bo, bp, k, af, bq, ag, ah, ai, l, aj, ak, al, br, am int32
	var an, bs, w, q, I, bt, ao, ap, aq, ar, as, bu, at, bv, bw, bx int32
	var by, bz, J, K, bA, bB, bC, bD, bE, x, y, z, R, bF, bG, au int32
	var av, bH, bI, aw, f, bJ, A, bK, bL, bM, ax, ay, bN, az, aA, bO int32
	var e, S, aB, aC, bP, aD, bQ, bR, aE, aF, aG, aH, bS, g, L, aI int32
	var aJ, r, aK, aL, N, aM, aN, O, aO, aP, s int32
	var P int64
	_, _, _, _, _ = a2, be, bj, bl, bK
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	if l2 != 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, _consts[155]))
	s = aR
a:
	m.G0 = b + 80
	return s
v:
	d = b + 44
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(b+72))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	T = l0 + 24
	h = l0 + 32
	U = l0 + 20
	t = l2
w:
	B = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aS = base.B2i32(-1 < t)
	if -1 < t {
		goto x
	}
	C = 0
	aT = m.G0
	u = aT - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == C {
		goto y
	}
	if l1 != 0 {
		goto z
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if V == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aU == 0 {
		goto l
	}
	n = 0
b:
	m.G0 = u + 16
	c = n
A:
	if c == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if bg&8 != 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = Fn4454(m, bi, 17007660, b)
	a = m.M
	r = c
f:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto e
	}
	Fn2323(m, r)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aN
	if aN != 0 {
		goto g
	}
	Fn2323(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto h
	}
	Fn2323(m, O)
	a = m.M
h:
	s = 0
	goto a
C:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if S != 0 {
		goto D
	}
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	bP = Fn3290(m)
	a = m.M
	g = bP
j:
	if g == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		s = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		s = g
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	if aJ != 0 {
		s = g
		goto a
	}
	Fn2323(m, L)
	a = m.M
	s = g
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Y = 16
	Z = b + Y
	a4 = 0
	a5 = m.G0
	v = a5 - Y
	m.G0 = v
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == a4 {
		goto E
	}
	if l1 != 0 {
		goto F
	}
E:
	aa = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if aa == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if a6 == 0 {
		goto m
	}
	o = 0
c:
	m.G0 = v + 16
	c = o
	goto A
z:
	i = Fn2348(m, B, l1)
	a = m.M
	if i != 0 {
		goto G
	}
	n = 0
	goto b
l:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, D, aW, 16896653)
	a = m.M
	n = aV
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	aX = Fn2373(m, i)
	a = m.M
	if aX != 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = Fn4459(m, D, a1, 16904163, u)
	a = m.M
	E = a0
I:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		n = E
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		n = E
		goto b
	}
	Fn2323(m, i)
	a = m.M
	n = E
	goto b
H:
	a3 = Fn910(m, D, i, C, C)
	a = m.M
	E = a3
	goto I
F:
	j = Fn2348(m, B, l1)
	a = m.M
	if j != 0 {
		goto J
	}
	o = 0
	goto c
m:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, F, a8, 16896653)
	a = m.M
	o = a7
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Z
	a9 = Fn2373(m, j)
	a = m.M
	if a9 != 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	be = Fn4459(m, F, bd, 16904163, v)
	a = m.M
	G = bc
L:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		o = G
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		o = G
		goto c
	}
	Fn2323(m, j)
	a = m.M
	o = G
	goto c
K:
	bf = Fn910(m, F, j, 16874214, Z)
	a = m.M
	G = bf
	goto L
B:
	ae = c + 8
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 <= Q {
		goto M
	}
	w = H
	q = c
N:
	I = q + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt + w
	ao = I + w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if w < 1 {
		J = I
		K = ao
		goto n
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aq) <= uint32(ap) {
		goto o
	}
	ar = l0 + 8
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = *(*int32)(unsafe.Add(a, uint32(as+24)))
	at = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0+12, as, b+28, aq-ap, d)
	a = m.M
	switch at + 2 {
	case 0, 2:
		goto o
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	bx = Fn7139(m, bv, b+28, bw, at)
	a = m.M
	if bx == 0 {
		goto O
	}
d:
	r = q
	goto f
M:
	if !(H <= Q^2147483647) {
		bk = *(*int32)(unsafe.Add(a, _consts[2]))
		bl = Fn1228(m, bk)
		a = m.M
		r = c
		goto f
	}
	p = Q + H
	if -1 < p {
		goto P
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bn, 16883995)
	a = m.M
	l = bm
k:
	if l == 0 {
		r = c
		goto f
	}
	aj = l + 16
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak == 0 {
		goto Q
	}
	base.MemoryCopy(m, aj, T, ak)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(ae)))
	if al == 0 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, aj+br, c+16, al)
R:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = bs
	q = l
	goto N
P:
	if p == 0 {
		l = 19690960
		goto k
	}
	if !(uint32(p) < 2147483631) {
		bo = 0
		bp = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bp, 16905618)
		a = m.M
		l = bo
		goto k
	}
	k = Fn2589(m, p+17)
	a = m.M
	if k == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = af + 1
T:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = p
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(k+p+16))) = uint8(bq)
	ah = k
U:
	ai = ah
V:
	l = ai
	goto k
S:
	ag = Fn4493(m)
	a = m.M
	if ag != 0 {
		ah = ag
		goto U
	}
	ai = 0
	goto V
q:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto r
	}
	Fn2323(m, q)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	if t < 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bO == 0 {
		t = 1
		goto w
	}
s:
	goto C
W:
	if z == 0 {
		goto X
	}
	base.MemoryCopy(m, T+R, x, z)
X:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bN + z
	goto q
n:
	if aS&base.B2i32(H != 0) != 0 {
		x = J
		y = K
		goto t
	}
	if uint32(K) <= uint32(J) {
		x = J
		y = K
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	bC = Fn7139(m, bA, b+28, bB, -2)
	a = m.M
	if bC != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = bE
	y = bD
t:
	if uint32(y) <= uint32(x) {
		goto q
	}
	z = y - x
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R^2147483647 < z {
		goto Y
	}
	if R+z < 9 {
		goto W
	}
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = y - au
	bH = 0
	bI = m.G0
	aw = 32
	f = bI - aw
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f+16))) = av
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 16782500
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	bJ = *(*int32)(unsafe.Add(a, _consts[154]))
	A = Fn909(m, bJ, 16811068, f)
	a = m.M
	m.G0 = f + aw
	if A == 0 {
		goto d
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[154]))
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, bM, bL, A)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto d
	}
	Fn2323(m, A)
	a = m.M
	goto d
o:
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = bz
	K = by
	goto n
D:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+77))))
	if bQ != aD {
		g = e
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bR != S {
		goto Z
	}
	aH = e
aa:
	bS = Fn3295(m, aH)
	a = m.M
	g = bS
	goto j
Z:
	aE = Fn3296(m, e, S)
	a = m.M
	if aE != 0 {
		aH = aE
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	Fn2323(m, e)
	a = m.M
u:
	g = 0
	goto j
}
func Fn7564(m *base.Module, l0 int32) int32 {
	a := m.M
	var bn, c, d, bo, X, Y, e, bp, Z, aa, f, bq, ab, ac, g, br int32
	var ad, ae, h, bs, af, ag, i, bt, ah, ai, j, bu, aj, ak, k, bv int32
	var al, am, l, bw, an, ao, n, bx, ap, aq, o, by, ar, as, p, bz int32
	var at, au, q, bA, av, aw, r, bB, ax, ay, s, bC, az, aA, t, bD int32
	var aB, aC, u, bE, aD, aE, v, bF, aF, aG, w, bG, aH, aI, x, bH int32
	var aJ, aK, y, bI, aL, aM, z, bJ, aN, aO, A, bK, aP, aQ, B, bL int32
	var aR, aS, C, bM, aT, aU, D, bN, aV, aW, E, bO, aX, aY, F, bP int32
	var aZ, a0, G, bQ, a1, a2, H, bR, a3, a4, I, bS, a5, a6, J, bT int32
	var a7, a8, K, bU, a9, ba, L, bV, bb, bc, bd, bW, bX, O, bY, bZ int32
	var b0, b1, V, b2, b3, b4, P, Q, R, b5, S, b6, be, b7, T, bf int32
	var bg, bh, bi, U, b8, N, b9, bj, bk, W, bl, bm, ca, b int32
	var cb int64
	_, _ = b5, ca
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cb = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(bn))) = cb
	c = -1
	d = Fn1784(m, 65)
	a = m.M
	bo = Fn5134(m, l0, 16968330, d)
	a = m.M
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	if bo < 0 {
		b = c
		goto a
	}
	e = Fn1784(m, 1)
	a = m.M
	bp = Fn5134(m, l0, 16962617, e)
	a = m.M
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	if bp < 0 {
		b = c
		goto a
	}
	f = Fn1784(m, 2)
	a = m.M
	bq = Fn5134(m, l0, 16948492, f)
	a = m.M
	if f == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if bq < 0 {
		b = c
		goto a
	}
	g = Fn1784(m, 3)
	a = m.M
	br = Fn5134(m, l0, 16948790, g)
	a = m.M
	if g == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if br < 0 {
		b = c
		goto a
	}
	h = Fn1784(m, 4)
	a = m.M
	bs = Fn5134(m, l0, 16965575, h)
	a = m.M
	if h == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	if bs < 0 {
		b = c
		goto a
	}
	i = Fn1784(m, 5)
	a = m.M
	bt = Fn5134(m, l0, 16963117, i)
	a = m.M
	if i == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	if bt < 0 {
		b = c
		goto a
	}
	j = Fn1784(m, 6)
	a = m.M
	bu = Fn5134(m, l0, 16948138, j)
	a = m.M
	if j == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	if bu < 0 {
		b = c
		goto a
	}
	k = Fn1784(m, 6)
	a = m.M
	bv = Fn5134(m, l0, 16947902, k)
	a = m.M
	if k == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
i:
	if bv < 0 {
		b = c
		goto a
	}
	l = Fn1784(m, 8)
	a = m.M
	bw = Fn5134(m, l0, 16970509, l)
	a = m.M
	if l == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	if bw < 0 {
		b = c
		goto a
	}
	n = Fn1784(m, 9)
	a = m.M
	bx = Fn5134(m, l0, 16965567, n)
	a = m.M
	if n == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	if bx < 0 {
		b = c
		goto a
	}
	o = Fn1784(m, 7)
	a = m.M
	by = Fn5134(m, l0, 16955033, o)
	a = m.M
	if o == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	if by < 0 {
		b = c
		goto a
	}
	p = Fn1784(m, 11)
	a = m.M
	bz = Fn5134(m, l0, 16946198, p)
	a = m.M
	if p == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	if bz < 0 {
		b = c
		goto a
	}
	q = Fn1784(m, 31)
	a = m.M
	bA = Fn5134(m, l0, 16954958, q)
	a = m.M
	if q == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
n:
	if bA < 0 {
		b = c
		goto a
	}
	r = Fn1784(m, 13)
	a = m.M
	bB = Fn5134(m, l0, 16970495, r)
	a = m.M
	if r == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto o
	}
	Fn2323(m, r)
	a = m.M
o:
	if bB < 0 {
		b = c
		goto a
	}
	s = Fn1784(m, 14)
	a = m.M
	bC = Fn5134(m, l0, 16964732, s)
	a = m.M
	if s == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto p
	}
	Fn2323(m, s)
	a = m.M
p:
	if bC < 0 {
		b = c
		goto a
	}
	t = Fn1784(m, 15)
	a = m.M
	bD = Fn5134(m, l0, 16964755, t)
	a = m.M
	if t == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto q
	}
	Fn2323(m, t)
	a = m.M
q:
	if bD < 0 {
		b = c
		goto a
	}
	u = Fn1784(m, 10)
	a = m.M
	bE = Fn5134(m, l0, 16983126, u)
	a = m.M
	if u == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto r
	}
	Fn2323(m, u)
	a = m.M
r:
	if bE < 0 {
		b = c
		goto a
	}
	v = Fn1784(m, 12)
	a = m.M
	bF = Fn5134(m, l0, 16982421, v)
	a = m.M
	if v == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto s
	}
	Fn2323(m, v)
	a = m.M
s:
	if bF < 0 {
		b = c
		goto a
	}
	w = Fn1784(m, 17)
	a = m.M
	bG = Fn5134(m, l0, 16972772, w)
	a = m.M
	if w == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto t
	}
	Fn2323(m, w)
	a = m.M
t:
	if bG < 0 {
		b = c
		goto a
	}
	x = Fn1784(m, 30)
	a = m.M
	bH = Fn5134(m, l0, 16957057, x)
	a = m.M
	if x == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto u
	}
	Fn2323(m, x)
	a = m.M
u:
	if bH < 0 {
		b = c
		goto a
	}
	y = Fn1784(m, 29)
	a = m.M
	bI = Fn5134(m, l0, 16963488, y)
	a = m.M
	if y == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto v
	}
	Fn2323(m, y)
	a = m.M
v:
	if bI < 0 {
		b = c
		goto a
	}
	z = Fn1784(m, 23)
	a = m.M
	bJ = Fn5134(m, l0, 16967863, z)
	a = m.M
	if z == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto w
	}
	Fn2323(m, z)
	a = m.M
w:
	if bJ < 0 {
		b = c
		goto a
	}
	A = Fn1784(m, 28)
	a = m.M
	bK = Fn5134(m, l0, 16967585, A)
	a = m.M
	if A == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto x
	}
	Fn2323(m, A)
	a = m.M
x:
	if bK < 0 {
		b = c
		goto a
	}
	B = Fn1784(m, 29)
	a = m.M
	bL = Fn5134(m, l0, 16965559, B)
	a = m.M
	if B == 0 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto y
	}
	Fn2323(m, B)
	a = m.M
y:
	if bL < 0 {
		b = c
		goto a
	}
	C = Fn1784(m, 19)
	a = m.M
	bM = Fn5134(m, l0, 16962714, C)
	a = m.M
	if C == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto z
	}
	Fn2323(m, C)
	a = m.M
z:
	if bM < 0 {
		b = c
		goto a
	}
	D = Fn1784(m, 20)
	a = m.M
	bN = Fn5134(m, l0, 16962624, D)
	a = m.M
	if D == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto A
	}
	Fn2323(m, D)
	a = m.M
A:
	if bN < 0 {
		b = c
		goto a
	}
	E = Fn1784(m, 18)
	a = m.M
	bO = Fn5134(m, l0, 16948178, E)
	a = m.M
	if E == 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto B
	}
	Fn2323(m, E)
	a = m.M
B:
	if bO < 0 {
		b = c
		goto a
	}
	F = Fn1784(m, 21)
	a = m.M
	bP = Fn5134(m, l0, 16964292, F)
	a = m.M
	if F == 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto C
	}
	Fn2323(m, F)
	a = m.M
C:
	if bP < 0 {
		b = c
		goto a
	}
	G = Fn1784(m, 22)
	a = m.M
	bQ = Fn5134(m, l0, 16946394, G)
	a = m.M
	if G == 0 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	if a2 != 0 {
		goto D
	}
	Fn2323(m, G)
	a = m.M
D:
	if bQ < 0 {
		b = c
		goto a
	}
	H = Fn1784(m, 26)
	a = m.M
	bR = Fn5134(m, l0, 16964722, H)
	a = m.M
	if H == 0 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto E
	}
	Fn2323(m, H)
	a = m.M
E:
	if bR < 0 {
		b = c
		goto a
	}
	I = Fn1784(m, 27)
	a = m.M
	bS = Fn5134(m, l0, 16968570, I)
	a = m.M
	if I == 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto F
	}
	Fn2323(m, I)
	a = m.M
F:
	if bS < 0 {
		b = c
		goto a
	}
	J = Fn1784(m, 24)
	a = m.M
	bT = Fn5134(m, l0, 16946386, J)
	a = m.M
	if J == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	if a8 != 0 {
		goto G
	}
	Fn2323(m, J)
	a = m.M
G:
	if bT < 0 {
		b = c
		goto a
	}
	K = Fn1784(m, 25)
	a = m.M
	bU = Fn5134(m, l0, 16944416, K)
	a = m.M
	if K == 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto H
	}
	Fn2323(m, K)
	a = m.M
H:
	if bU < 0 {
		b = c
		goto a
	}
	L = Fn1784(m, 16)
	a = m.M
	bV = Fn5134(m, l0, 16948763, L)
	a = m.M
	if L == 0 {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bc
	if bc != 0 {
		goto I
	}
	Fn2323(m, L)
	a = m.M
I:
	if bV < 0 {
		b = c
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bd == 19619052 {
		goto L
	}
	bW = Fn2866(m, bd, 19619052)
	a = m.M
	if bW != 0 {
		goto L
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	O = 0
N:
	bY = *(*int32)(unsafe.Add(a, _consts[156]))
	bZ = Fn2031(m, O, 16965848, bY)
	a = m.M
	if bZ < 0 {
		b = c
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[157]))
	b1 = Fn2031(m, O, 16964382, b0)
	a = m.M
	if b1 < 0 {
		b = c
		goto a
	}
	V = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	b4 = *(*int32)(unsafe.Add(a, _consts[158]))
	if b3 != b4 {
		b = V
		goto a
	}
	P = 19666360
	Q = 1
O:
	R = Fn8689(m, Q, 1914)
	a = m.M
	if R == 1915 {
		goto P
	}
	b5 = Fn8689(m, Q, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = *(*int32)(unsafe.Add(a, _consts[157]))
	if R == 1914 {
		goto Q
	}
	be = 19619644
R:
	b7 = *(*int32)(unsafe.Add(a, _consts[156]))
	if R != 0 {
		goto S
	}
	T = b7
T:
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bf + 1
U:
	*(*int32)(unsafe.Add(a, uint32(P))) = T
	if S == 0 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	if bh != 0 {
		goto J
	}
	Fn2323(m, S)
	a = m.M
J:
	bi = Q + 1
	if bi != 65 {
		P = P + 8
		Q = bi
		goto O
	}
	U = *(*int32)(unsafe.Add(a, _consts[159]))
	b8 = *(*int32)(unsafe.Add(a, _consts[156]))
	if U != b8 {
		b = V
		goto a
	}
	N = Fn3310(m, 16843971)
	a = m.M
	if N != 0 {
		goto V
	}
	W = 0
W:
	if W != 0 {
		goto X
	}
	return -1
a:
	return b
L:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = bX
	goto N
Q:
	be = b6
	goto R
S:
	T = be
	goto T
X:
	*(*int32)(unsafe.Add(a, _consts[159])) = W
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bm
	if bm != 0 {
		goto M
	}
	Fn2323(m, U)
	a = m.M
M:
	ca = Fn8689(m, 2, 3500)
	a = m.M
	b = V
	goto a
K:
	W = b9
	goto W
V:
	b9 = Fn506(m, O, N)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	if bk != 0 {
		goto K
	}
	Fn2323(m, N)
	a = m.M
	goto K
}
func Fn7751(m *base.Module, l0 int32) int32 {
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
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	if K != 0 {
		goto B
	}
	Fn5245(m, 16794878, 16841581)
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
	Fn2323(m, w)
	a = m.M
h:
	m.G0 = o + 16
	return bS
a:
	Fn7749(m, b)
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
	as = Fn5292(m, K)
	a = m.M
	if as == ar {
		goto f
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	b3 = Fn1954(m, as, 19707652, c+8)
	a = m.M
	if b3 < at {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto b
	}
	if L == 19619644 {
		goto b
	}
	b4 = Fn3647(m, L, c+12)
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
	Fn2323(m, N)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	aB = -1
D:
	m.G0 = c + 16
	if aB < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[160]))
	aD = Fn9547(m, aC, 46)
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
	if aF == 19619052 {
		goto n
	}
	b8 = Fn2866(m, aF, 19619052)
	a = m.M
	if b8 != 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b9, 16899825)
	a = m.M
	P = -1
o:
	m.G0 = x + 16
	if P < 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[161]))
	aI = Fn9547(m, aH, 46)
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
	if aK == 19619052 {
		goto p
	}
	cf = Fn2866(m, aK, 19619052)
	a = m.M
	if cf != 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cg, 16899825)
	a = m.M
	Q = -1
q:
	m.G0 = y + 16
	if Q < 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[162]))
	aN = Fn9547(m, aM, 46)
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
	if aP == 19619052 {
		goto r
	}
	cm = Fn2866(m, aP, 19619052)
	a = m.M
	if cm != 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cn, 16899825)
	a = m.M
	R = -1
s:
	m.G0 = z + 16
	if R < 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[163]))
	aS = Fn9547(m, aR, 46)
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
	if aU == 19619052 {
		goto t
	}
	ct = Fn2866(m, aU, 19619052)
	a = m.M
	if ct != 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cu, 16899825)
	a = m.M
	S = -1
u:
	m.G0 = A + 16
	if S < 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[164]))
	aX = Fn9547(m, aW, 46)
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
	if aZ == 19619052 {
		goto v
	}
	cA = Fn2866(m, aZ, 19619052)
	a = m.M
	if cA != 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cB, 16899825)
	a = m.M
	T = -1
w:
	m.G0 = B + 16
	if T < 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[165]))
	a2 = Fn9547(m, a1, 46)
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
	if a4 == 19619052 {
		goto x
	}
	cH = Fn2866(m, a4, 19619052)
	a = m.M
	if cH != 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cI, 16899825)
	a = m.M
	U = -1
y:
	m.G0 = C + 16
	if U < 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = 0
	W = Fn2882(m, a6, 19901284, a6, l0, 19637168)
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
	s = Fn1784(m, 1)
	a = m.M
	c8 = Fn5134(m, l0, 16958146, s)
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
	Fn2323(m, s)
	a = m.M
i:
	if c8 < 0 {
		goto a
	}
	t = Fn1784(m, 9999)
	a = m.M
	c9 = Fn5134(m, l0, 16958138, t)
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
	Fn2323(m, t)
	a = m.M
j:
	if c9 < 0 {
		goto a
	}
	da = m.G0
	J = da - 16
	m.G0 = J
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bI == 19619052 {
		goto z
	}
	db = Fn2866(m, bI, 19619052)
	a = m.M
	if db != 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dc, 16899825)
	a = m.M
	al = -1
A:
	m.G0 = J + 16
	if al < 0 {
		goto a
	}
	k = Fn4588(m, 19576388)
	a = m.M
	if k != 0 {
		goto aa
	}
	n = 0
ab:
	dh = Fn5134(m, l0, 16967158, n)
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
	Fn2323(m, n)
	a = m.M
k:
	if dh < 0 {
		goto a
	}
	bM = 0
	bN = -1
	bO = Fn5292(m, K)
	a = m.M
	if bO == bM {
		v = bN
		goto g
	}
	bP = 0
	u = Fn3643(m, l0, bP)
	a = m.M
	if u == bP {
		v = bN
		goto g
	}
	am = Fn1964(m, bO, 19707652, u)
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
	Fn2323(m, u)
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
	if b5 != 19619644 {
		goto l
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	aw = *(*int32)(unsafe.Add(a, _consts[79]))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, _consts[79])) = ax
	if ax != 0 {
		goto l
	}
	Fn2323(m, 19619644)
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
	Fn2323(m, O)
	a = m.M
	goto b
E:
	aE = aD + 1
	goto F
n:
	aG = Fn2277(m, l0)
	a = m.M
	if aG == 0 {
		ca = *(*int32)(unsafe.Add(a, _consts[10]))
		cb = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = cb
		cc = Fn4454(m, ca, 16940840, x)
		a = m.M
		P = -1
		goto o
	}
	cd = Fn2031(m, aG, aE, 19897952)
	a = m.M
	P = cd
	goto o
G:
	aJ = aI + 1
	goto H
p:
	aL = Fn2277(m, l0)
	a = m.M
	if aL == 0 {
		ch = *(*int32)(unsafe.Add(a, _consts[10]))
		ci = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(y))) = ci
		cj = Fn4454(m, ch, 16940840, y)
		a = m.M
		Q = -1
		goto q
	}
	ck = Fn2031(m, aL, aJ, 19900044)
	a = m.M
	Q = ck
	goto q
I:
	aO = aN + 1
	goto J
r:
	aQ = Fn2277(m, l0)
	a = m.M
	if aQ == 0 {
		co = *(*int32)(unsafe.Add(a, _consts[10]))
		cp = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(z))) = cp
		cq = Fn4454(m, co, 16940840, z)
		a = m.M
		R = -1
		goto s
	}
	cr = Fn2031(m, aQ, aO, 19898828)
	a = m.M
	R = cr
	goto s
K:
	aT = aS + 1
	goto L
t:
	aV = Fn2277(m, l0)
	a = m.M
	if aV == 0 {
		cv = *(*int32)(unsafe.Add(a, _consts[10]))
		cw = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(A))) = cw
		cx = Fn4454(m, cv, 16940840, A)
		a = m.M
		S = -1
		goto u
	}
	cy = Fn2031(m, aV, aT, 19897088)
	a = m.M
	S = cy
	goto u
M:
	aY = aX + 1
	goto N
v:
	a0 = Fn2277(m, l0)
	a = m.M
	if a0 == 0 {
		cC = *(*int32)(unsafe.Add(a, _consts[10]))
		cD = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = cD
		cE = Fn4454(m, cC, 16940840, B)
		a = m.M
		T = -1
		goto w
	}
	cF = Fn2031(m, a0, aY, 19896592)
	a = m.M
	T = cF
	goto w
O:
	a3 = a2 + 1
	goto P
x:
	a5 = Fn2277(m, l0)
	a = m.M
	if a5 == 0 {
		cJ = *(*int32)(unsafe.Add(a, _consts[10]))
		cK = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(C))) = cK
		cL = Fn4454(m, cJ, 16940840, C)
		a = m.M
		U = -1
		goto y
	}
	cM = Fn2031(m, a5, a3, 19900944)
	a = m.M
	U = cM
	goto y
Q:
	bf = Fn1784(m, 1000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = bf
	if bf == 0 {
		goto a
	}
	bg = Fn1784(m, 1000000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bg
	if bg == 0 {
		goto a
	}
	bh = Fn1784(m, 60000000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bh
	if bh == 0 {
		goto a
	}
	bi = Fn1784(m, 86400)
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
	cO = Fn1784(m, base.I32_trunc_sat_f64_s(e))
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
	cV = Fn1784(m, base.I32_trunc_sat_f64_s(f))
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
	c2 = Fn1784(m, base.I32_trunc_sat_f64_s(g))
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
	bD = Fn7580(m, 1970, bC, bC, l, l, l, l, 19896428, l, 19900044)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bD
	if bD == l {
		goto a
	}
	goto Z
ac:
	if base.F64_ne(bV, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, cQ, 16845627)
		a = m.M
		h = cP
		goto c
	}
	if base.F64_eq(e, e) == 0 {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, cS, 16845668)
		a = m.M
		h = cR
		goto c
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto af
	}
	bW = e
ag:
	dj = Fn9435(m, bW, D+12)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = cT + -1
	E = base.I32_div_s(af, int32(30))
	p = Fn1781(m, E+1)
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
	dk = Fn9437(m, dj, af-E*30+1)
	a = m.M
	an = dk
	bl = E + bk
	ag = E<<(uint(bk)%32) + p + 12
aj:
	bm = base.I32_trunc_sat_f64_u(an)
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm
	dl = Fn9437(m, base.F64_sub(an, base.F64_convert_i32_u(bm)), 30)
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
		cX = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, cX, 16845627)
		a = m.M
		i = cW
		goto d
	}
	if base.F64_eq(f, f) == 0 {
		cY = 0
		cZ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, cZ, 16845668)
		a = m.M
		i = cY
		goto d
	}
	if base.F64_lt(f, float64(0)) != 0 {
		goto ak
	}
	bY = f
al:
	dm = Fn9435(m, bY, F+12)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ah = c0 + -1
	G = base.I32_div_s(ah, int32(30))
	q = Fn1781(m, G+1)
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
	dn = Fn9437(m, dm, ah-G*30+1)
	a = m.M
	ao = dn
	br = G + bq
	ai = G<<(uint(bq)%32) + q + 12
ao:
	bs = base.I32_trunc_sat_f64_u(ao)
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs
	do = Fn9437(m, base.F64_sub(ao, base.F64_convert_i32_u(bs)), 30)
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
		c4 = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, c4, 16845627)
		a = m.M
		j = c3
		goto e
	}
	if base.F64_eq(g, g) == 0 {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, c6, 16845668)
		a = m.M
		j = c5
		goto e
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto ap
	}
	b0 = g
aq:
	dp = Fn9435(m, b0, H+12)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = c7 + -1
	I = base.I32_div_s(aj, int32(30))
	r = Fn1781(m, I+1)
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
	dq = Fn9437(m, dp, aj-I*30+1)
	a = m.M
	ap = dq
	bx = I + bw
	ak = I<<(uint(bw)%32) + r + 12
at:
	by = base.I32_trunc_sat_f64_u(ap)
	*(*int32)(unsafe.Add(a, uint32(ak))) = by
	dr = Fn9437(m, base.F64_sub(ap, base.F64_convert_i32_u(by)), 30)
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
	bJ = Fn2277(m, l0)
	a = m.M
	if bJ == 0 {
		dd = *(*int32)(unsafe.Add(a, _consts[10]))
		de = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(J))) = de
		df = Fn4454(m, dd, 16940840, J)
		a = m.M
		al = -1
		goto A
	}
	dg = Fn2031(m, bJ, 16973934, 19896428)
	a = m.M
	al = dg
	goto A
aa:
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 16967149
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 19901568
	n = k
	goto ab
}
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bn = Fn4626(m, 16983014, l2, H, 1)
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
	e = Fn509(m, bo)
	a = m.M
	if e == 0 {
		goto G
	}
	if e != 0 {
		goto H
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, e)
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
	Fn4467(m, a6, 16930740)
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
	Fn5083(m, Y)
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
	Fn4467(m, bH, 16902322)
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
		br = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, br, 16928100)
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
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bv, 16800745)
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
	bI = *(*int32)(unsafe.Add(a, _consts[166]))
	return bI
R:
	p = Fn2349(m, ap, 19708364)
	a = m.M
	if p == 0 {
		return 0
	}
	K = Fn2345(m, p)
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
	Fn2323(m, p)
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
	bM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bM, 16883995)
	a = m.M
	j = bL
c:
	if j != 0 {
		goto Y
	}
	return 0
j:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	cC = Fn5433(m, 0)
	a = m.M
	bS = Fn5057(m, bR, cC, 0)
	a = m.M
	if bS != 0 {
		goto Z
	}
	bT = m.G0
	l = bT - 32
	m.G0 = l
	bU = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bV = Fn5698(m)
	a = m.M
	if bU != bV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[51]))
	bY = Fn4454(m, bX, 16961528, l)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[167]))
	if b5 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = 1
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if b6 != 0 {
		goto ab
	}
	b7 = 1
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(b7)
ab:
	Q = 19666336
	b8 = Fn9331(m, Q)
	a = m.M
	b9 = Fn9332(m, Q, 19551284)
	a = m.M
	if b9 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = Q
w:
	aC = Fn9342(m)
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
	cD = Fn8014(m, l0, bg-Z, 1)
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
	Fn2323(m, c)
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
	g = Fn1811(m, F)
	a = m.M
	if g == 0 {
		h = v
		goto b
	}
	t = Fn1784(m, 1)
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
	Fn2323(m, g)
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
	aT = *(*int32)(unsafe.Add(a, _consts[79]))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, _consts[79])) = aU
	if aU != 0 {
		goto k
	}
	Fn2323(m, 19619644)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	d = Fn774(m, k, 0)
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
	Fn5083(m, U)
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
		j = bN*24 + 19690980
		goto c
	}
am:
	if b == 0 {
		j = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bO = 0
		bP = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bP, 16905618)
		a = m.M
		j = bO
		goto c
	}
	i = Fn2589(m, b+17)
	a = m.M
	if i == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19575216
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = at + 1
ao:
	Fn2386(m, i)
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
	au = Fn4493(m)
	a = m.M
	if au != 0 {
		r = au
		goto ap
	}
	N = 0
	goto m
aa:
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	b0 = Fn5246(m, bZ)
	a = m.M
	aw = Fn4657(m)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if b0 == 0 {
		ay = 1
		b1 = Fn5715(m, ax, ay)
		a = m.M
		Fn4658(m, aw)
		a = m.M
		O = ay
		goto v
	}
	b2 = Fn5713(m, ax, 1000000, 0)
	a = m.M
	Fn4658(m, aw)
	a = m.M
	az = 1
	if b2 == az {
		O = az
		goto v
	}
	aA = Fn2336(m, l0)
	a = m.M
	if aA == 0 {
		aB = 16979303
		goto aq
	}
	b3 = Fn3381(m, aA)
	a = m.M
	aB = b3
aq:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB
	Fn5249(m, 16778512, 16822115, l+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	c = 19619644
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
	aF = Fn8015(m, l0, cd+base.I32_wrap_i64(aa), base.I32_wrap_i64(bh-aa))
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
	ch = Fn7545(m)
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
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16880008
	S = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	ce = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	cf = *(*int32)(unsafe.Add(a, _consts[170]))
	s = Fn909(m, cf, 16852402, n)
	a = m.M
	if s == S {
		c = S
		goto a
	}
	T = 0
	cg = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn4462(m, cg, s)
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
	Fn2323(m, s)
	a = m.M
	c = T
	goto a
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	u = Fn921(m, cl, 19720692, f+16)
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
	Fn2323(m, g)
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
	Fn2323(m, t)
	a = m.M
A:
	if u == 0 {
		h = v
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn7886(m, u, cm)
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
	Fn2323(m, u)
	a = m.M
B:
	ab = -1
	if ab < G {
		goto at
	}
	cn = Fn4469(m)
	a = m.M
	if cn != 0 {
		h = ab
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	co = *(*int32)(unsafe.Add(a, _consts[171]))
	cp = Fn4454(m, co, 16922022, f)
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
	W = Fn8012(m, l0, aY, k)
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
	Fn5083(m, X)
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
	Fn2323(m, B)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	if cu != 0 {
		goto aA
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172]))) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173]))) = d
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
	cw = Fn776(m, d, a3)
	a = m.M
	D = cw
	goto d
D:
	goto aB
aA:
	Fn2582(m, d)
	a = m.M
	goto D
aC:
	a3 = 0
	goto aD
N:
	a5 = a4
	goto O
M:
	Fn4467(m, a6, 16798682)
	a = m.M
	return 0
}
func Fn8184(m *base.Module, l0 int32) int32 {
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
	d = 19731580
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
	g = 19731580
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
	Fn2323(m, c)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto c
	}
	if 20 < uint32(b) {
		goto A
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	o = a3 + b<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if p == a2 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))) = a5 + -1
	Fn2386(m, p)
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
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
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
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		l = X
		goto C
	}
	goto h
g:
	W = Fn4590(m, 19637168, b)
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
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn4503(m, 16937735, 40)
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
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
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
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	r = be + b<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	if s == bd {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))) = bg + -1
	Fn2386(m, s)
	a = m.M
	H = s
	goto k
M:
	aq = Fn4493(m)
	a = m.M
	if aq != 0 {
		i = aq
		goto j
	}
	goto i
l:
	ap = Fn4590(m, 19637168, b)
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
	Fn2323(m, V)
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
func Fn8536(m *base.Module, l0 int32) int32 {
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
	q = *(*int32)(unsafe.Add(b, _consts[174]))
	if q != 0 {
		s = q
		goto h
	}
	r = 19950300
	*(*int32)(unsafe.Add(b, _consts[174])) = r
	s = r
h:
	t = Fn9398(m, l0, s)
	b = m.M
	if t != 0 {
		goto i
	}
	u = 17038680
j:
	e = u
c:
	O = Fn9540(m, e)
	b = m.M
	P = Fn3293(m, 0)
	b = m.M
	Q = Fn3371(m, e, O, P, 1)
	b = m.M
	return Q
b:
	W = 0
	X = *(*int32)(unsafe.Add(b, _consts[5]))
	Fn4467(m, X, 16791510)
	b = m.M
	return W
k:
	H = 0
	R = Fn9404(m, H, f)
	b = m.M
	S = Fn9540(m, c)
	b = m.M
	T = Fn3293(m, H)
	b = m.M
	U = Fn3371(m, c, S, T, 1)
	b = m.M
	V = Fn9404(m, 0, d)
	b = m.M
	Fn2582(m, d)
	b = m.M
	return U
a:
	v = *(*int32)(unsafe.Add(b, _consts[174]))
	if v != 0 {
		x = v
		goto l
	}
	w = 19950300
	*(*int32)(unsafe.Add(b, _consts[174])) = w
	x = w
l:
	y = Fn9398(m, l0, x)
	b = m.M
	if y != 0 {
		goto m
	}
	c = 17038680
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
	a = 19038552
	goto a
r:
	a = 19038540
	goto a
s:
	a = 19038528
	goto a
t:
	a = 19038516
	goto a
u:
	a = 19038504
	goto a
v:
	a = 19038492
	goto a
w:
	a = 19038480
	goto a
x:
	a = 19038468
	goto a
y:
	a = 19038444
	goto a
z:
	a = 19038432
	goto a
A:
	a = 19038420
	goto a
B:
	a = 19038408
	goto a
C:
	a = 19038396
	goto a
D:
	a = 19038384
	goto a
g:
	a = 19038372
	goto a
f:
	a = 19038360
	goto a
E:
	a = 19038348
	goto a
F:
	a = 19038336
	goto a
G:
	a = 19038324
	goto a
H:
	a = 19038312
	goto a
I:
	a = 19038300
	goto a
J:
	a = 19038288
	goto a
K:
	a = 19038276
	goto a
L:
	a = 19038264
	goto a
M:
	a = 19038252
	goto a
N:
	a = 19038240
	goto a
O:
	a = 19038228
	goto a
P:
	a = 19038216
	goto a
Q:
	a = 19038204
	goto a
R:
	a = 19038192
	goto a
S:
	a = 19038180
	goto a
T:
	a = 19038168
	goto a
U:
	a = 19038156
	goto a
V:
	a = 19038144
	goto a
W:
	a = 19038132
	goto a
X:
	a = 19038120
	goto a
Y:
	a = 19038108
	goto a
Z:
	a = 19038096
	goto a
aa:
	a = 19038084
	goto a
ab:
	a = 19038072
	goto a
ac:
	a = 19038060
	goto a
ad:
	a = 19038048
	goto a
ae:
	a = 19038036
	goto a
af:
	a = 19038024
	goto a
ag:
	a = 19038012
	goto a
ah:
	a = 19038000
	goto a
ai:
	a = 19037988
	goto a
aj:
	a = 19037976
	goto a
ak:
	a = 19037964
	goto a
al:
	a = 19037952
	goto a
am:
	a = 19037940
	goto a
an:
	a = 19037928
	goto a
ao:
	a = 19037916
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
		a = 19037904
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
	D = Fn9404(m, C, C)
	b = m.M
	if D == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(b, _consts[51]))
		Fn4467(m, K, 16905209)
		b = m.M
		return J
	}
	d = Fn2585(m, D)
	b = m.M
	if d == 0 {
		L = *(*int32)(unsafe.Add(b, _consts[2]))
		N = Fn1228(m, L)
		b = m.M
		return 0
	}
	E = 0
	f = Fn9404(m, I, E)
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
	Fn2582(m, d)
	b = m.M
	e = c
	goto c
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f8, b, dl, dm, dn, do, f9, ga, dp, a0, gb, dq, k, R, S, a1 int32
	var dr, l, n, o, p, T, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, a2, q, gc, ds, dt, gd, du int32
	var dv, dw, dx, dy, dz, a3, dA, dB, dC, dD, dE, r, s, t, u, U int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, a4, v, ge, dF, dG, gf, dH, dI, dJ, dK, aZ, f, dL int32
	var g, dM, h, dN, i, dO, j, dP, w, dQ, x, dR, y, dS, z, dT int32
	var A, dU, B, dV, C, dW, D, dX, E, dY, F, a5, G, dZ, H, d0 int32
	var I, d1, J, d2, K, d3, L, d4, N, d5, O, d6, P, d7, d8, a6 int32
	var Q, gg, d9, ea, gh, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, eu, gJ, gK, gL, gM, gN int64
	var ev, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, ew, ex, ey, ez, V, W, eA int64
	var eB, eC, X, eD, eE, eF, Y, Z, aa, eG, g7, g8, g9, ha, bs, bt int64
	var bu, c, bv, bw, bx, by, bz, eH, bA, eI, bB, eJ, eK, eL, bC, bD int64
	var bE, bF, bG, eM, eN, eO, eP, eQ, bH, bI, bJ, bK, bL, eR, eS, eT int64
	var eU, eV, bM, bN, bO, bP, bQ, eW, eX, eY, eZ, e0, hb, e1, hc, hd int64
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, e2, hD, hE, hF, hG, hH, e3 int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, e4, e5, e6, e7, ab, ac, e8, e9 int64
	var fa, ad, fb, fc, fd, ae, af, ag, fe, h1, h2, h3, h4, cc, cd, ce int64
	var d, cf, cg, ch, ci, cj, ff, ck, fg, cl, fh, fi, fj, cm, cn, co int64
	var cp, cq, fk, fl, fm, fn, fo, cr, cs, ct, cu, cv, fp, fq, fr, fs int64
	var ft, cw, cx, cy, cz, cA, fu, fv, fw, fx, fy, h5, fz, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, fA, jl, jm, jn, jo, jp, fB int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int64
	var jG, jH, jI, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, fC, fD, fE, fF, ah, ai, fG, fH int64
	var fI, aj, fJ, fK, fL, ak, al, am, fM, jJ, jK, jL, jM, cW, cX, cY int64
	var e, cZ, c0, c1, c2, c3, fN, c4, fO, c5, fP, fQ, fR, c6, c7, c8 int64
	var c9, da, fS, fT, fU, fV, fW, db, dc, dd, de, df, fX, fY, fZ, f0 int64
	var f1, dg, dh, di, dj, dk, f2, f3, f4, f5, f6, jN, f7 int64
	_ = gb
	f8 = m.G0
	b = f8 - 528
	m.G0 = b
	dl = b + 160
	switch l0 + -8 {
	case 0, 5:
		goto c
	case 1:
		k = 144
		R = dl
		S = dl
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938329
	f9 = *(*int32)(unsafe.Add(a, _consts[179]))
	ga = m.G0
	dp = 16
	a0 = ga - dp
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b
	gb = Fn9572(m, f9, 17035231, b)
	a = m.M
	m.G0 = a0 + dp
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0&254 == 12 {
		goto g
	}
	a1 = 6
h:
	if l3 != k {
		goto i
	}
	dr = 0
	base.MemoryFill(m, b+272, dr, int32(256))
	if l3 == dr {
		goto j
	}
	base.MemoryCopy(m, b+272, l2, l3)
j:
	gi = *(*int64)(unsafe.Add(a, uint32(b+320)))
	gj = *(*int64)(unsafe.Add(a, uint32(b+328)))
	gk = *(*int64)(unsafe.Add(a, uint32(b+336)))
	gl = *(*int64)(unsafe.Add(a, uint32(b+344)))
	gm = *(*int64)(unsafe.Add(a, uint32(b+352)))
	gn = *(*int64)(unsafe.Add(a, uint32(b+360)))
	gp = *(*int64)(unsafe.Add(a, uint32(b+368)))
	gq = *(*int64)(unsafe.Add(a, uint32(b+376)))
	gr = *(*int64)(unsafe.Add(a, uint32(b+384)))
	gs = *(*int64)(unsafe.Add(a, uint32(b+392)))
	gt = *(*int64)(unsafe.Add(a, uint32(b+400)))
	gu = *(*int64)(unsafe.Add(a, uint32(b+408)))
	gv = *(*int64)(unsafe.Add(a, uint32(b+416)))
	gw = *(*int64)(unsafe.Add(a, uint32(b+424)))
	gx = *(*int64)(unsafe.Add(a, uint32(b+432)))
	gy = *(*int64)(unsafe.Add(a, uint32(b+440)))
	gz = *(*int64)(unsafe.Add(a, uint32(b+448)))
	gA = *(*int64)(unsafe.Add(a, uint32(b+456)))
	gB = *(*int64)(unsafe.Add(a, uint32(b+464)))
	gC = *(*int64)(unsafe.Add(a, uint32(b+312)))
	gD = *(*int64)(unsafe.Add(a, uint32(b+304)))
	gE = *(*int64)(unsafe.Add(a, uint32(b+296)))
	gF = *(*int64)(unsafe.Add(a, uint32(b+288)))
	gG = *(*int64)(unsafe.Add(a, uint32(b+280)))
	gH = *(*int64)(unsafe.Add(a, uint32(b+272)))
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	eu = gH ^ gI
	*(*int64)(unsafe.Add(a, uint32(l1))) = eu
	l = l1 + 8
	gJ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = gG ^ gJ
	n = l1 + 16
	gK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = gF ^ gK
	o = l1 + 24
	gL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gE ^ gL
	p = l1 + 32
	gM = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = gD ^ gM
	T = l1 + 40
	gN = *(*int64)(unsafe.Add(a, uint32(T)))
	ev = gC ^ gN
	*(*int64)(unsafe.Add(a, uint32(T))) = ev
	an = l1 + 192
	gO = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = l1 + 184
	gP = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = l1 + 176
	gQ = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = l1 + 168
	gR = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = l1 + 160
	gS = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = l1 + 152
	gT = *(*int64)(unsafe.Add(a, uint32(as)))
	at = l1 + 144
	gU = *(*int64)(unsafe.Add(a, uint32(at)))
	au = l1 + 136
	gV = *(*int64)(unsafe.Add(a, uint32(au)))
	av = l1 + 128
	gW = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = l1 + 120
	gX = *(*int64)(unsafe.Add(a, uint32(aw)))
	ax = l1 + 112
	gY = *(*int64)(unsafe.Add(a, uint32(ax)))
	ay = l1 + 104
	gZ = *(*int64)(unsafe.Add(a, uint32(ay)))
	az = l1 + 96
	g0 = *(*int64)(unsafe.Add(a, uint32(az)))
	aA = l1 + 88
	g1 = *(*int64)(unsafe.Add(a, uint32(aA)))
	aB = l1 + 80
	g2 = *(*int64)(unsafe.Add(a, uint32(aB)))
	aC = l1 + 72
	g3 = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = l1 + 64
	g4 = *(*int64)(unsafe.Add(a, uint32(aD)))
	aE = l1 + 56
	g5 = *(*int64)(unsafe.Add(a, uint32(aE)))
	aF = l1 + 48
	g6 = *(*int64)(unsafe.Add(a, uint32(aF)))
	a7 = gj ^ g5
	a8 = gk ^ g4
	a9 = gl ^ g3
	ba = gm ^ g2
	bb = gn ^ g1
	bc = gp ^ g0
	bd = gq ^ gZ
	be = gr ^ gY
	bf = gs ^ gX
	bg = gt ^ gW
	bh = gu ^ gV
	bi = gv ^ gU
	bj = gw ^ gT
	bk = gx ^ gS
	bl = gy ^ gR
	bm = gz ^ gQ
	bn = gA ^ gP
	bo = gB ^ gO
	bp = ev
	bq = gi ^ g6
	br = eu
	a2 = 0
k:
	ew = *(*int64)(unsafe.Add(a, uint32(p)))
	ex = a9 ^ ew ^ be ^ bj ^ bo
	ey = *(*int64)(unsafe.Add(a, uint32(l)))
	ez = bq ^ ey ^ bb ^ bg ^ bl
	V = 1
	W = ex ^ base.I64_rotl(ez, V)
	*(*int64)(unsafe.Add(a, uint32(ar))) = W ^ bk
	*(*int64)(unsafe.Add(a, uint32(aw))) = W ^ bf
	*(*int64)(unsafe.Add(a, uint32(aB))) = W ^ ba
	*(*int64)(unsafe.Add(a, uint32(T))) = W ^ bp
	*(*int64)(unsafe.Add(a, uint32(l1))) = W ^ br
	eA = *(*int64)(unsafe.Add(a, uint32(n)))
	eB = a7 ^ eA ^ bc ^ bh ^ bm
	eC = bp ^ br ^ ba ^ bf ^ bk
	X = base.I64_rotl(eB, V) ^ eC
	*(*int64)(unsafe.Add(a, uint32(aq))) = X ^ bl
	*(*int64)(unsafe.Add(a, uint32(av))) = X ^ bg
	*(*int64)(unsafe.Add(a, uint32(aA))) = X ^ bb
	*(*int64)(unsafe.Add(a, uint32(aF))) = X ^ bq
	eD = X ^ ey
	*(*int64)(unsafe.Add(a, uint32(l))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(o)))
	eF = a8 ^ eE ^ bd ^ bi ^ bn
	Y = base.I64_rotl(eF, V) ^ ez
	*(*int64)(unsafe.Add(a, uint32(ap))) = Y ^ bm
	*(*int64)(unsafe.Add(a, uint32(au))) = Y ^ bh
	*(*int64)(unsafe.Add(a, uint32(az))) = Y ^ bc
	*(*int64)(unsafe.Add(a, uint32(aE))) = Y ^ a7
	*(*int64)(unsafe.Add(a, uint32(n))) = Y ^ eA
	Z = base.I64_rotl(ex, V) ^ eB
	*(*int64)(unsafe.Add(a, uint32(ao))) = Z ^ bn
	*(*int64)(unsafe.Add(a, uint32(at))) = Z ^ bi
	*(*int64)(unsafe.Add(a, uint32(ay))) = Z ^ bd
	*(*int64)(unsafe.Add(a, uint32(aD))) = Z ^ a8
	*(*int64)(unsafe.Add(a, uint32(o))) = Z ^ eE
	aa = eF ^ base.I64_rotl(eC, V)
	*(*int64)(unsafe.Add(a, uint32(p))) = ew ^ aa
	*(*int64)(unsafe.Add(a, uint32(aC))) = aa ^ a9
	*(*int64)(unsafe.Add(a, uint32(ax))) = aa ^ be
	*(*int64)(unsafe.Add(a, uint32(as))) = aa ^ bj
	*(*int64)(unsafe.Add(a, uint32(an))) = bo ^ aa
	q = -96
	eG = eD
l:
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	ds = 3
	dt = l1 + gc<<(uint(ds)%32)
	g7 = *(*int64)(unsafe.Add(a, uint32(dt)))
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+uint32(_consts[176]))))
	*(*int64)(unsafe.Add(a, uint32(dt))) = base.I64_rotl(eG, g8)
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[177])))
	du = l1 + gd<<(uint(ds)%32)
	g9 = *(*int64)(unsafe.Add(a, uint32(du)))
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(q)+uint32(_consts[178]))))
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_rotl(g7, ha)
	dv = q + 8
	if dv != 0 {
		q = dv
		eG = g9
		goto l
	}
	bs = *(*int64)(unsafe.Add(a, uint32(p)))
	bt = *(*int64)(unsafe.Add(a, uint32(l)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = -1
	*(*int64)(unsafe.Add(a, uint32(p))) = bs ^ bt&(bu^c)
	bv = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bu&(bs^c) ^ bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bs&(bv^c) ^ bw
	*(*int64)(unsafe.Add(a, uint32(l))) = bt ^ bv&(bw^c)
	bx = *(*int64)(unsafe.Add(a, uint32(aE)))
	by = *(*int64)(unsafe.Add(a, uint32(aF)))
	bz = *(*int64)(unsafe.Add(a, uint32(T)))
	eH = bx&(by^c) ^ bz
	*(*int64)(unsafe.Add(a, uint32(T))) = eH
	bA = *(*int64)(unsafe.Add(a, uint32(aD)))
	eI = by ^ bA&(bx^c)
	*(*int64)(unsafe.Add(a, uint32(aF))) = eI
	bB = *(*int64)(unsafe.Add(a, uint32(aC)))
	eJ = bx ^ bB&(bA^c)
	*(*int64)(unsafe.Add(a, uint32(aE))) = eJ
	eK = bA ^ bz&(bB^c)
	*(*int64)(unsafe.Add(a, uint32(aD))) = eK
	eL = bB ^ by&(bz^c)
	*(*int64)(unsafe.Add(a, uint32(aC))) = eL
	bC = *(*int64)(unsafe.Add(a, uint32(az)))
	bD = *(*int64)(unsafe.Add(a, uint32(ay)))
	bE = *(*int64)(unsafe.Add(a, uint32(ax)))
	bF = *(*int64)(unsafe.Add(a, uint32(aA)))
	bG = *(*int64)(unsafe.Add(a, uint32(aB)))
	eM = bE ^ bF&(bG^c)
	*(*int64)(unsafe.Add(a, uint32(ax))) = eM
	eN = bD ^ bG&(bE^c)
	*(*int64)(unsafe.Add(a, uint32(ay))) = eN
	eO = bC ^ bE&(bD^c)
	*(*int64)(unsafe.Add(a, uint32(az))) = eO
	eP = bF ^ bD&(bC^c)
	*(*int64)(unsafe.Add(a, uint32(aA))) = eP
	eQ = bG ^ bC&(bF^c)
	*(*int64)(unsafe.Add(a, uint32(aB))) = eQ
	bH = *(*int64)(unsafe.Add(a, uint32(au)))
	bI = *(*int64)(unsafe.Add(a, uint32(at)))
	bJ = *(*int64)(unsafe.Add(a, uint32(as)))
	bK = *(*int64)(unsafe.Add(a, uint32(av)))
	bL = *(*int64)(unsafe.Add(a, uint32(aw)))
	eR = bJ ^ bK&(bL^c)
	*(*int64)(unsafe.Add(a, uint32(as))) = eR
	eS = bI ^ bL&(bJ^c)
	*(*int64)(unsafe.Add(a, uint32(at))) = eS
	eT = bH ^ bJ&(bI^c)
	*(*int64)(unsafe.Add(a, uint32(au))) = eT
	eU = bK ^ bI&(bH^c)
	*(*int64)(unsafe.Add(a, uint32(av))) = eU
	eV = bL ^ bH&(bK^c)
	*(*int64)(unsafe.Add(a, uint32(aw))) = eV
	bM = *(*int64)(unsafe.Add(a, uint32(ap)))
	bN = *(*int64)(unsafe.Add(a, uint32(ao)))
	bO = *(*int64)(unsafe.Add(a, uint32(an)))
	bP = *(*int64)(unsafe.Add(a, uint32(aq)))
	bQ = *(*int64)(unsafe.Add(a, uint32(ar)))
	eW = bO ^ bP&(bQ^c)
	*(*int64)(unsafe.Add(a, uint32(an))) = eW
	eX = bN ^ bQ&(bO^c)
	*(*int64)(unsafe.Add(a, uint32(ao))) = eX
	eY = bM ^ bO&(bN^c)
	*(*int64)(unsafe.Add(a, uint32(ap))) = eY
	eZ = bP ^ bN&(bM^c)
	*(*int64)(unsafe.Add(a, uint32(aq))) = eZ
	e0 = bQ ^ bM&(bP^c)
	*(*int64)(unsafe.Add(a, uint32(ar))) = e0
	hb = *(*int64)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[175])))
	e1 = bu ^ (bw&(bt^c) ^ hb)
	*(*int64)(unsafe.Add(a, uint32(l1))) = e1
	dw = a2 + 1
	if dw != 24 {
		a7 = eJ
		a8 = eK
		a9 = eL
		ba = eQ
		bb = eP
		bc = eO
		bd = eN
		be = eM
		bf = eV
		bg = eU
		bh = eT
		bi = eS
		bj = eR
		bk = e0
		bl = eZ
		bm = eY
		bn = eX
		bo = eW
		bp = eH
		bq = eI
		br = e1
		a2 = dw
		goto k
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = hc ^ base.I64_extend_i32_u(a1)
	dx = 16
	dy = b + dx
	dz = 0
	base.MemoryFill(m, dy, dz, int32(256))
	a3 = 128
	*(*uint8)(unsafe.Add(a, uint32(R+-1))) = uint8(a3)
	dA = 48
	ee = 64
	hd = *(*int64)(unsafe.Add(a, uint32(b+ee)))
	dB = 56
	ef = 72
	he = *(*int64)(unsafe.Add(a, uint32(b+ef)))
	eg = 80
	hf = *(*int64)(unsafe.Add(a, uint32(b+eg)))
	eh = 88
	hg = *(*int64)(unsafe.Add(a, uint32(b+eh)))
	ei = 96
	hh = *(*int64)(unsafe.Add(a, uint32(b+ei)))
	ej = 104
	hi = *(*int64)(unsafe.Add(a, uint32(b+ej)))
	ek = 112
	hj = *(*int64)(unsafe.Add(a, uint32(b+ek)))
	el = 120
	hk = *(*int64)(unsafe.Add(a, uint32(b+el)))
	hl = *(*int64)(unsafe.Add(a, uint32(b+a3)))
	em = 136
	hm = *(*int64)(unsafe.Add(a, uint32(b+em)))
	en = 144
	hn = *(*int64)(unsafe.Add(a, uint32(b+en)))
	eo = 152
	ho = *(*int64)(unsafe.Add(a, uint32(b+eo)))
	ep = 160
	hp = *(*int64)(unsafe.Add(a, uint32(b+ep)))
	eq = 168
	hq = *(*int64)(unsafe.Add(a, uint32(b+eq)))
	er = 176
	hr = *(*int64)(unsafe.Add(a, uint32(b+er)))
	es = 184
	hs = *(*int64)(unsafe.Add(a, uint32(b+es)))
	et = 192
	ht = *(*int64)(unsafe.Add(a, uint32(b+et)))
	hu = *(*int64)(unsafe.Add(a, uint32(b+200)))
	hv = *(*int64)(unsafe.Add(a, uint32(b+208)))
	dC = 40
	hw = *(*int64)(unsafe.Add(a, uint32(b+dB)))
	dD = 32
	hx = *(*int64)(unsafe.Add(a, uint32(b+dA)))
	dE = 24
	hy = *(*int64)(unsafe.Add(a, uint32(b+dC)))
	hz = *(*int64)(unsafe.Add(a, uint32(b+dD)))
	hA = *(*int64)(unsafe.Add(a, uint32(b+dE)))
	hB = *(*int64)(unsafe.Add(a, uint32(dy)))
	hC = *(*int64)(unsafe.Add(a, uint32(l1)))
	e2 = hB ^ hC
	*(*int64)(unsafe.Add(a, uint32(l1))) = e2
	r = l1 + 8
	hD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = hA ^ hD
	s = l1 + dx
	hE = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = hz ^ hE
	t = l1 + dE
	hF = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hy ^ hF
	u = l1 + dD
	hG = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hx ^ hG
	U = l1 + dC
	hH = *(*int64)(unsafe.Add(a, uint32(U)))
	e3 = hw ^ hH
	*(*int64)(unsafe.Add(a, uint32(U))) = e3
	aG = l1 + et
	hI = *(*int64)(unsafe.Add(a, uint32(aG)))
	aH = l1 + es
	hJ = *(*int64)(unsafe.Add(a, uint32(aH)))
	aI = l1 + er
	hK = *(*int64)(unsafe.Add(a, uint32(aI)))
	aJ = l1 + eq
	hL = *(*int64)(unsafe.Add(a, uint32(aJ)))
	aK = l1 + ep
	hM = *(*int64)(unsafe.Add(a, uint32(aK)))
	aL = l1 + eo
	hN = *(*int64)(unsafe.Add(a, uint32(aL)))
	aM = l1 + en
	hO = *(*int64)(unsafe.Add(a, uint32(aM)))
	aN = l1 + em
	hP = *(*int64)(unsafe.Add(a, uint32(aN)))
	aO = l1 + a3
	hQ = *(*int64)(unsafe.Add(a, uint32(aO)))
	aP = l1 + el
	hR = *(*int64)(unsafe.Add(a, uint32(aP)))
	aQ = l1 + ek
	hS = *(*int64)(unsafe.Add(a, uint32(aQ)))
	aR = l1 + ej
	hT = *(*int64)(unsafe.Add(a, uint32(aR)))
	aS = l1 + ei
	hU = *(*int64)(unsafe.Add(a, uint32(aS)))
	aT = l1 + eh
	hV = *(*int64)(unsafe.Add(a, uint32(aT)))
	aU = l1 + eg
	hW = *(*int64)(unsafe.Add(a, uint32(aU)))
	aV = l1 + ef
	hX = *(*int64)(unsafe.Add(a, uint32(aV)))
	aW = l1 + ee
	hY = *(*int64)(unsafe.Add(a, uint32(aW)))
	aX = l1 + dB
	hZ = *(*int64)(unsafe.Add(a, uint32(aX)))
	aY = l1 + dA
	h0 = *(*int64)(unsafe.Add(a, uint32(aY)))
	bR = he ^ hZ
	bS = hf ^ hY
	bT = hg ^ hX
	bU = hh ^ hW
	bV = hi ^ hV
	bW = hj ^ hU
	bX = hk ^ hT
	bY = hl ^ hS
	bZ = hm ^ hR
	b0 = hn ^ hQ
	b1 = ho ^ hP
	b2 = hp ^ hO
	b3 = hq ^ hN
	b4 = hr ^ hM
	b5 = hs ^ hL
	b6 = ht ^ hK
	b7 = hu ^ hJ
	b8 = hv ^ hI
	b9 = e3
	ca = hd ^ h0
	cb = e2
	a4 = dz
m:
	e4 = *(*int64)(unsafe.Add(a, uint32(u)))
	e5 = bT ^ e4 ^ bY ^ b3 ^ b8
	e6 = *(*int64)(unsafe.Add(a, uint32(r)))
	e7 = ca ^ e6 ^ bV ^ b0 ^ b5
	ab = 1
	ac = e5 ^ base.I64_rotl(e7, ab)
	*(*int64)(unsafe.Add(a, uint32(aK))) = ac ^ b4
	*(*int64)(unsafe.Add(a, uint32(aP))) = ac ^ bZ
	*(*int64)(unsafe.Add(a, uint32(aU))) = ac ^ bU
	*(*int64)(unsafe.Add(a, uint32(U))) = ac ^ b9
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac ^ cb
	e8 = *(*int64)(unsafe.Add(a, uint32(s)))
	e9 = bR ^ e8 ^ bW ^ b1 ^ b6
	fa = b9 ^ cb ^ bU ^ bZ ^ b4
	ad = base.I64_rotl(e9, ab) ^ fa
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ad ^ b5
	*(*int64)(unsafe.Add(a, uint32(aO))) = ad ^ b0
	*(*int64)(unsafe.Add(a, uint32(aT))) = ad ^ bV
	*(*int64)(unsafe.Add(a, uint32(aY))) = ad ^ ca
	fb = ad ^ e6
	*(*int64)(unsafe.Add(a, uint32(r))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(t)))
	fd = bS ^ fc ^ bX ^ b2 ^ b7
	ae = base.I64_rotl(fd, ab) ^ e7
	*(*int64)(unsafe.Add(a, uint32(aI))) = ae ^ b6
	*(*int64)(unsafe.Add(a, uint32(aN))) = ae ^ b1
	*(*int64)(unsafe.Add(a, uint32(aS))) = ae ^ bW
	*(*int64)(unsafe.Add(a, uint32(aX))) = ae ^ bR
	*(*int64)(unsafe.Add(a, uint32(s))) = ae ^ e8
	af = base.I64_rotl(e5, ab) ^ e9
	*(*int64)(unsafe.Add(a, uint32(aH))) = af ^ b7
	*(*int64)(unsafe.Add(a, uint32(aM))) = af ^ b2
	*(*int64)(unsafe.Add(a, uint32(aR))) = af ^ bX
	*(*int64)(unsafe.Add(a, uint32(aW))) = af ^ bS
	*(*int64)(unsafe.Add(a, uint32(t))) = af ^ fc
	ag = fd ^ base.I64_rotl(fa, ab)
	*(*int64)(unsafe.Add(a, uint32(u))) = e4 ^ ag
	*(*int64)(unsafe.Add(a, uint32(aV))) = ag ^ bT
	*(*int64)(unsafe.Add(a, uint32(aQ))) = ag ^ bY
	*(*int64)(unsafe.Add(a, uint32(aL))) = ag ^ b3
	*(*int64)(unsafe.Add(a, uint32(aG))) = b8 ^ ag
	v = -96
	fe = fb
n:
	ge = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	dF = 3
	dG = l1 + ge<<(uint(dF)%32)
	h1 = *(*int64)(unsafe.Add(a, uint32(dG)))
	h2 = int64(*(*uint32)(unsafe.Add(a, uint32(v)+uint32(_consts[176]))))
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_rotl(fe, h2)
	gf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	dH = l1 + gf<<(uint(dF)%32)
	h3 = *(*int64)(unsafe.Add(a, uint32(dH)))
	h4 = int64(*(*uint32)(unsafe.Add(a, uint32(v)+uint32(_consts[178]))))
	*(*int64)(unsafe.Add(a, uint32(dH))) = base.I64_rotl(h1, h4)
	dI = v + 8
	if dI != 0 {
		v = dI
		fe = h3
		goto n
	}
	cc = *(*int64)(unsafe.Add(a, uint32(u)))
	cd = *(*int64)(unsafe.Add(a, uint32(r)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = -1
	*(*int64)(unsafe.Add(a, uint32(u))) = cc ^ cd&(ce^d)
	cf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ce&(cc^d) ^ cf
	cg = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cc&(cf^d) ^ cg
	*(*int64)(unsafe.Add(a, uint32(r))) = cd ^ cf&(cg^d)
	ch = *(*int64)(unsafe.Add(a, uint32(aX)))
	ci = *(*int64)(unsafe.Add(a, uint32(aY)))
	cj = *(*int64)(unsafe.Add(a, uint32(U)))
	ff = ch&(ci^d) ^ cj
	*(*int64)(unsafe.Add(a, uint32(U))) = ff
	ck = *(*int64)(unsafe.Add(a, uint32(aW)))
	fg = ci ^ ck&(ch^d)
	*(*int64)(unsafe.Add(a, uint32(aY))) = fg
	cl = *(*int64)(unsafe.Add(a, uint32(aV)))
	fh = ch ^ cl&(ck^d)
	*(*int64)(unsafe.Add(a, uint32(aX))) = fh
	fi = ck ^ cj&(cl^d)
	*(*int64)(unsafe.Add(a, uint32(aW))) = fi
	fj = cl ^ ci&(cj^d)
	*(*int64)(unsafe.Add(a, uint32(aV))) = fj
	cm = *(*int64)(unsafe.Add(a, uint32(aS)))
	cn = *(*int64)(unsafe.Add(a, uint32(aR)))
	co = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cp = *(*int64)(unsafe.Add(a, uint32(aT)))
	cq = *(*int64)(unsafe.Add(a, uint32(aU)))
	fk = co ^ cp&(cq^d)
	*(*int64)(unsafe.Add(a, uint32(aQ))) = fk
	fl = cn ^ cq&(co^d)
	*(*int64)(unsafe.Add(a, uint32(aR))) = fl
	fm = cm ^ co&(cn^d)
	*(*int64)(unsafe.Add(a, uint32(aS))) = fm
	fn = cp ^ cn&(cm^d)
	*(*int64)(unsafe.Add(a, uint32(aT))) = fn
	fo = cq ^ cm&(cp^d)
	*(*int64)(unsafe.Add(a, uint32(aU))) = fo
	cr = *(*int64)(unsafe.Add(a, uint32(aN)))
	cs = *(*int64)(unsafe.Add(a, uint32(aM)))
	ct = *(*int64)(unsafe.Add(a, uint32(aL)))
	cu = *(*int64)(unsafe.Add(a, uint32(aO)))
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	fp = ct ^ cu&(cv^d)
	*(*int64)(unsafe.Add(a, uint32(aL))) = fp
	fq = cs ^ cv&(ct^d)
	*(*int64)(unsafe.Add(a, uint32(aM))) = fq
	fr = cr ^ ct&(cs^d)
	*(*int64)(unsafe.Add(a, uint32(aN))) = fr
	fs = cu ^ cs&(cr^d)
	*(*int64)(unsafe.Add(a, uint32(aO))) = fs
	ft = cv ^ cr&(cu^d)
	*(*int64)(unsafe.Add(a, uint32(aP))) = ft
	cw = *(*int64)(unsafe.Add(a, uint32(aI)))
	cx = *(*int64)(unsafe.Add(a, uint32(aH)))
	cy = *(*int64)(unsafe.Add(a, uint32(aG)))
	cz = *(*int64)(unsafe.Add(a, uint32(aJ)))
	cA = *(*int64)(unsafe.Add(a, uint32(aK)))
	fu = cy ^ cz&(cA^d)
	*(*int64)(unsafe.Add(a, uint32(aG))) = fu
	fv = cx ^ cA&(cy^d)
	*(*int64)(unsafe.Add(a, uint32(aH))) = fv
	fw = cw ^ cy&(cx^d)
	*(*int64)(unsafe.Add(a, uint32(aI))) = fw
	fx = cz ^ cx&(cw^d)
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fx
	fy = cA ^ cw&(cz^d)
	*(*int64)(unsafe.Add(a, uint32(aK))) = fy
	h5 = *(*int64)(unsafe.Add(a, uint32(a4<<3)+uint32(_consts[175])))
	fz = ce ^ (cg&(cd^d) ^ h5)
	*(*int64)(unsafe.Add(a, uint32(l1))) = fz
	dJ = a4 + 1
	if dJ != 24 {
		bR = fh
		bS = fi
		bT = fj
		bU = fo
		bV = fn
		bW = fm
		bX = fl
		bY = fk
		bZ = ft
		b0 = fs
		b1 = fr
		b2 = fq
		b3 = fp
		b4 = fy
		b5 = fx
		b6 = fw
		b7 = fv
		b8 = fu
		b9 = ff
		ca = fg
		cb = fz
		a4 = dJ
		goto m
	}
b:
	m.G0 = b + 528
	return
c:
	dq = b + 152
	k = 136
	R = dq
	S = dq
	goto a
f:
	do = b + 184
	k = 168
	R = do
	S = do
	goto a
e:
	dn = b + 88
	k = 72
	R = dn
	S = dn
	goto a
d:
	dm = b + 120
	k = 104
	R = dm
	S = dm
	goto a
g:
	a1 = 31
	goto h
i:
	dK = 0
	base.MemoryFill(m, b+272, dK, int32(256))
	aZ = base.I32_rem_u_s(l3, k)
	if aZ == dK {
		goto o
	}
	base.MemoryCopy(m, b+272, l2+l3-aZ, aZ)
o:
	*(*uint8)(unsafe.Add(a, uint32(b+272+aZ))) = uint8(a1)
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	ia = *(*int64)(unsafe.Add(a, uint32(b)+432))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+424))
	ic = *(*int64)(unsafe.Add(a, uint32(b)+416))
	id = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ie = *(*int64)(unsafe.Add(a, uint32(b)+400))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+384))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+368))
	ik = *(*int64)(unsafe.Add(a, uint32(b)+360))
	il = *(*int64)(unsafe.Add(a, uint32(b)+352))
	im = *(*int64)(unsafe.Add(a, uint32(b)+344))
	in = *(*int64)(unsafe.Add(a, uint32(b)+336))
	io = *(*int64)(unsafe.Add(a, uint32(b)+328))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+320))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ir = *(*int64)(unsafe.Add(a, uint32(b)+304))
	is = *(*int64)(unsafe.Add(a, uint32(b)+296))
	it = *(*int64)(unsafe.Add(a, uint32(b)+288))
	iu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	iv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	iw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = iv ^ iw
	f = l1 + 8
	ix = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iu ^ ix
	dL = 16
	g = l1 + dL
	iy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = it ^ iy
	dM = 24
	h = l1 + dM
	iz = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = is ^ iz
	dN = 32
	i = l1 + dN
	iA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ir ^ iA
	dO = 40
	j = l1 + dO
	iB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = iq ^ iB
	dP = 48
	w = l1 + dP
	iC = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ip ^ iC
	dQ = 56
	x = l1 + dQ
	iD = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(x))) = io ^ iD
	dR = 64
	y = l1 + dR
	iE = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(y))) = in ^ iE
	dS = 72
	z = l1 + dS
	iF = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z))) = im ^ iF
	dT = 80
	A = l1 + dT
	iG = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = il ^ iG
	dU = 88
	B = l1 + dU
	iH = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ik ^ iH
	dV = 96
	C = l1 + dV
	iI = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = ij ^ iI
	dW = 104
	D = l1 + dW
	iJ = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ii ^ iJ
	dX = 112
	E = l1 + dX
	iK = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ih ^ iK
	dY = 120
	F = l1 + dY
	iL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = ig ^ iL
	a5 = 128
	G = l1 + a5
	iM = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ie ^ iM
	dZ = 136
	H = l1 + dZ
	iN = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = id ^ iN
	d0 = 144
	I = l1 + d0
	iO = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = ic ^ iO
	d1 = 152
	J = l1 + d1
	iP = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ib ^ iP
	d2 = 160
	K = l1 + d2
	iQ = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K))) = ia ^ iQ
	d3 = 168
	L = l1 + d3
	iR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = h9 ^ iR
	d4 = 176
	N = l1 + d4
	iS = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = h8 ^ iS
	d5 = 184
	O = l1 + d5
	iT = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = h7 ^ iT
	d6 = 192
	P = l1 + d6
	iU = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = h6 ^ iU
	d7 = b + dL
	d8 = 0
	base.MemoryFill(m, d7, d8, int32(256))
	*(*uint8)(unsafe.Add(a, uint32(S+-1))) = uint8(a5)
	iV = *(*int64)(unsafe.Add(a, uint32(b+dR)))
	iW = *(*int64)(unsafe.Add(a, uint32(b+dS)))
	iX = *(*int64)(unsafe.Add(a, uint32(b+dT)))
	iY = *(*int64)(unsafe.Add(a, uint32(b+dU)))
	iZ = *(*int64)(unsafe.Add(a, uint32(b+dV)))
	i0 = *(*int64)(unsafe.Add(a, uint32(b+dW)))
	i1 = *(*int64)(unsafe.Add(a, uint32(b+dX)))
	i2 = *(*int64)(unsafe.Add(a, uint32(b+dY)))
	i3 = *(*int64)(unsafe.Add(a, uint32(b+a5)))
	i4 = *(*int64)(unsafe.Add(a, uint32(b+dZ)))
	i5 = *(*int64)(unsafe.Add(a, uint32(b+d0)))
	i6 = *(*int64)(unsafe.Add(a, uint32(b+d1)))
	i7 = *(*int64)(unsafe.Add(a, uint32(b+d2)))
	i8 = *(*int64)(unsafe.Add(a, uint32(b+d3)))
	i9 = *(*int64)(unsafe.Add(a, uint32(b+d4)))
	ja = *(*int64)(unsafe.Add(a, uint32(b+d5)))
	jb = *(*int64)(unsafe.Add(a, uint32(b+d6)))
	jc = *(*int64)(unsafe.Add(a, uint32(b+200)))
	jd = *(*int64)(unsafe.Add(a, uint32(b+208)))
	je = *(*int64)(unsafe.Add(a, uint32(b+dQ)))
	jf = *(*int64)(unsafe.Add(a, uint32(b+dP)))
	jg = *(*int64)(unsafe.Add(a, uint32(b+dO)))
	jh = *(*int64)(unsafe.Add(a, uint32(b+dN)))
	ji = *(*int64)(unsafe.Add(a, uint32(b+dM)))
	jj = *(*int64)(unsafe.Add(a, uint32(d7)))
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	fA = jj ^ jk
	*(*int64)(unsafe.Add(a, uint32(l1))) = fA
	jl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ji ^ jl
	jm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = jh ^ jm
	jn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = jg ^ jn
	jo = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = jf ^ jo
	jp = *(*int64)(unsafe.Add(a, uint32(j)))
	fB = je ^ jp
	*(*int64)(unsafe.Add(a, uint32(j))) = fB
	jq = *(*int64)(unsafe.Add(a, uint32(P)))
	jr = *(*int64)(unsafe.Add(a, uint32(O)))
	js = *(*int64)(unsafe.Add(a, uint32(N)))
	jt = *(*int64)(unsafe.Add(a, uint32(L)))
	ju = *(*int64)(unsafe.Add(a, uint32(K)))
	jv = *(*int64)(unsafe.Add(a, uint32(J)))
	jw = *(*int64)(unsafe.Add(a, uint32(I)))
	jx = *(*int64)(unsafe.Add(a, uint32(H)))
	jy = *(*int64)(unsafe.Add(a, uint32(G)))
	jz = *(*int64)(unsafe.Add(a, uint32(F)))
	jA = *(*int64)(unsafe.Add(a, uint32(E)))
	jB = *(*int64)(unsafe.Add(a, uint32(D)))
	jC = *(*int64)(unsafe.Add(a, uint32(C)))
	jD = *(*int64)(unsafe.Add(a, uint32(B)))
	jE = *(*int64)(unsafe.Add(a, uint32(A)))
	jF = *(*int64)(unsafe.Add(a, uint32(z)))
	jG = *(*int64)(unsafe.Add(a, uint32(y)))
	jH = *(*int64)(unsafe.Add(a, uint32(x)))
	jI = *(*int64)(unsafe.Add(a, uint32(w)))
	cB = iW ^ jH
	cC = iX ^ jG
	cD = iY ^ jF
	cE = iZ ^ jE
	cF = i0 ^ jD
	cG = i1 ^ jC
	cH = i2 ^ jB
	cI = i3 ^ jA
	cJ = i4 ^ jz
	cK = i5 ^ jy
	cL = i6 ^ jx
	cM = i7 ^ jw
	cN = i8 ^ jv
	cO = i9 ^ ju
	cP = ja ^ jt
	cQ = jb ^ js
	cR = jc ^ jr
	cS = jd ^ jq
	cT = fB
	cU = iV ^ jI
	cV = fA
	a6 = d8
p:
	fC = *(*int64)(unsafe.Add(a, uint32(i)))
	fD = cD ^ fC ^ cI ^ cN ^ cS
	fE = *(*int64)(unsafe.Add(a, uint32(f)))
	fF = cU ^ fE ^ cF ^ cK ^ cP
	ah = 1
	ai = fD ^ base.I64_rotl(fF, ah)
	*(*int64)(unsafe.Add(a, uint32(K))) = ai ^ cO
	*(*int64)(unsafe.Add(a, uint32(F))) = ai ^ cJ
	*(*int64)(unsafe.Add(a, uint32(A))) = ai ^ cE
	*(*int64)(unsafe.Add(a, uint32(j))) = ai ^ cT
	*(*int64)(unsafe.Add(a, uint32(l1))) = ai ^ cV
	fG = *(*int64)(unsafe.Add(a, uint32(g)))
	fH = cB ^ fG ^ cG ^ cL ^ cQ
	fI = cT ^ cV ^ cE ^ cJ ^ cO
	aj = base.I64_rotl(fH, ah) ^ fI
	*(*int64)(unsafe.Add(a, uint32(L))) = aj ^ cP
	*(*int64)(unsafe.Add(a, uint32(G))) = aj ^ cK
	*(*int64)(unsafe.Add(a, uint32(B))) = aj ^ cF
	*(*int64)(unsafe.Add(a, uint32(w))) = aj ^ cU
	fJ = aj ^ fE
	*(*int64)(unsafe.Add(a, uint32(f))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(h)))
	fL = cC ^ fK ^ cH ^ cM ^ cR
	ak = base.I64_rotl(fL, ah) ^ fF
	*(*int64)(unsafe.Add(a, uint32(N))) = ak ^ cQ
	*(*int64)(unsafe.Add(a, uint32(H))) = ak ^ cL
	*(*int64)(unsafe.Add(a, uint32(C))) = ak ^ cG
	*(*int64)(unsafe.Add(a, uint32(x))) = ak ^ cB
	*(*int64)(unsafe.Add(a, uint32(g))) = ak ^ fG
	al = base.I64_rotl(fD, ah) ^ fH
	*(*int64)(unsafe.Add(a, uint32(O))) = al ^ cR
	*(*int64)(unsafe.Add(a, uint32(I))) = al ^ cM
	*(*int64)(unsafe.Add(a, uint32(D))) = al ^ cH
	*(*int64)(unsafe.Add(a, uint32(y))) = al ^ cC
	*(*int64)(unsafe.Add(a, uint32(h))) = al ^ fK
	am = fL ^ base.I64_rotl(fI, ah)
	*(*int64)(unsafe.Add(a, uint32(i))) = fC ^ am
	*(*int64)(unsafe.Add(a, uint32(z))) = am ^ cD
	*(*int64)(unsafe.Add(a, uint32(E))) = am ^ cI
	*(*int64)(unsafe.Add(a, uint32(J))) = am ^ cN
	*(*int64)(unsafe.Add(a, uint32(P))) = cS ^ am
	Q = -96
	fM = fJ
q:
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	d9 = 3
	ea = l1 + gg<<(uint(d9)%32)
	jJ = *(*int64)(unsafe.Add(a, uint32(ea)))
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+uint32(_consts[176]))))
	*(*int64)(unsafe.Add(a, uint32(ea))) = base.I64_rotl(fM, jK)
	gh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[177])))
	eb = l1 + gh<<(uint(d9)%32)
	jL = *(*int64)(unsafe.Add(a, uint32(eb)))
	jM = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+uint32(_consts[178]))))
	*(*int64)(unsafe.Add(a, uint32(eb))) = base.I64_rotl(jJ, jM)
	ec = Q + 8
	if ec != 0 {
		Q = ec
		fM = jL
		goto q
	}
	cW = *(*int64)(unsafe.Add(a, uint32(i)))
	cX = *(*int64)(unsafe.Add(a, uint32(f)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = -1
	*(*int64)(unsafe.Add(a, uint32(i))) = cW ^ cX&(cY^e)
	cZ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cY&(cW^e) ^ cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cW&(cZ^e) ^ c0
	*(*int64)(unsafe.Add(a, uint32(f))) = cX ^ cZ&(c0^e)
	c1 = *(*int64)(unsafe.Add(a, uint32(x)))
	c2 = *(*int64)(unsafe.Add(a, uint32(w)))
	c3 = *(*int64)(unsafe.Add(a, uint32(j)))
	fN = c1&(c2^e) ^ c3
	*(*int64)(unsafe.Add(a, uint32(j))) = fN
	c4 = *(*int64)(unsafe.Add(a, uint32(y)))
	fO = c2 ^ c4&(c1^e)
	*(*int64)(unsafe.Add(a, uint32(w))) = fO
	c5 = *(*int64)(unsafe.Add(a, uint32(z)))
	fP = c1 ^ c5&(c4^e)
	*(*int64)(unsafe.Add(a, uint32(x))) = fP
	fQ = c4 ^ c3&(c5^e)
	*(*int64)(unsafe.Add(a, uint32(y))) = fQ
	fR = c5 ^ c2&(c3^e)
	*(*int64)(unsafe.Add(a, uint32(z))) = fR
	c6 = *(*int64)(unsafe.Add(a, uint32(C)))
	c7 = *(*int64)(unsafe.Add(a, uint32(D)))
	c8 = *(*int64)(unsafe.Add(a, uint32(E)))
	c9 = *(*int64)(unsafe.Add(a, uint32(B)))
	da = *(*int64)(unsafe.Add(a, uint32(A)))
	fS = c8 ^ c9&(da^e)
	*(*int64)(unsafe.Add(a, uint32(E))) = fS
	fT = c7 ^ da&(c8^e)
	*(*int64)(unsafe.Add(a, uint32(D))) = fT
	fU = c6 ^ c8&(c7^e)
	*(*int64)(unsafe.Add(a, uint32(C))) = fU
	fV = c9 ^ c7&(c6^e)
	*(*int64)(unsafe.Add(a, uint32(B))) = fV
	fW = da ^ c6&(c9^e)
	*(*int64)(unsafe.Add(a, uint32(A))) = fW
	db = *(*int64)(unsafe.Add(a, uint32(H)))
	dc = *(*int64)(unsafe.Add(a, uint32(I)))
	dd = *(*int64)(unsafe.Add(a, uint32(J)))
	de = *(*int64)(unsafe.Add(a, uint32(G)))
	df = *(*int64)(unsafe.Add(a, uint32(F)))
	fX = dd ^ de&(df^e)
	*(*int64)(unsafe.Add(a, uint32(J))) = fX
	fY = dc ^ df&(dd^e)
	*(*int64)(unsafe.Add(a, uint32(I))) = fY
	fZ = db ^ dd&(dc^e)
	*(*int64)(unsafe.Add(a, uint32(H))) = fZ
	f0 = de ^ dc&(db^e)
	*(*int64)(unsafe.Add(a, uint32(G))) = f0
	f1 = df ^ db&(de^e)
	*(*int64)(unsafe.Add(a, uint32(F))) = f1
	dg = *(*int64)(unsafe.Add(a, uint32(N)))
	dh = *(*int64)(unsafe.Add(a, uint32(O)))
	di = *(*int64)(unsafe.Add(a, uint32(P)))
	dj = *(*int64)(unsafe.Add(a, uint32(L)))
	dk = *(*int64)(unsafe.Add(a, uint32(K)))
	f2 = di ^ dj&(dk^e)
	*(*int64)(unsafe.Add(a, uint32(P))) = f2
	f3 = dh ^ dk&(di^e)
	*(*int64)(unsafe.Add(a, uint32(O))) = f3
	f4 = dg ^ di&(dh^e)
	*(*int64)(unsafe.Add(a, uint32(N))) = f4
	f5 = dj ^ dh&(dg^e)
	*(*int64)(unsafe.Add(a, uint32(L))) = f5
	f6 = dk ^ dg&(dj^e)
	*(*int64)(unsafe.Add(a, uint32(K))) = f6
	jN = *(*int64)(unsafe.Add(a, uint32(a6<<3)+uint32(_consts[175])))
	f7 = cY ^ (c0&(cX^e) ^ jN)
	*(*int64)(unsafe.Add(a, uint32(l1))) = f7
	ed = a6 + 1
	if ed != 24 {
		cB = fP
		cC = fQ
		cD = fR
		cE = fW
		cF = fV
		cG = fU
		cH = fT
		cI = fS
		cJ = f1
		cK = f0
		cL = fZ
		cM = fY
		cN = fX
		cO = f6
		cP = f5
		cQ = f4
		cR = f3
		cS = f2
		cT = fN
		cU = fO
		cV = f7
		a6 = ed
		goto p
	}
	goto b
	goto b
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		Fn8839(m, b+992, 64, l1, l2, I, I)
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
			Fn8830(m, af, b+608, ah, ah, aI, int64(uint64(aG&(aI^-1))>>63)+bE, v)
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
				Fn8830(m, b+320, b+608, an, an, aN, int64(uint64(aL&(aN^-1))>>63)+bF, y)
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
		Fn8830(m, b+176, b+608, 1, z, aR, int64(uint64(aQ&(aR^-1))>>63)+bG, h)
		a = m.M
		Fn8841(m, h, 128)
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
		Fn8830(m, ad, b+608, 1, u, aF, int64(uint64(aE&(aF^-1))>>63)+bD, f)
		a = m.M
		Fn8841(m, f, 128)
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
	Fn8841(m, c, 64)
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
		Fn8830(m, ar, b+608, at, at, a2, int64(uint64(a0&(a2^-1))>>63)+bP, A)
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
	Fn8830(m, au, b+608, 1, B, a8, int64(uint64(a7&(a8^-1))>>63)+bQ, i)
	a = m.M
	Fn8841(m, i, 128)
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
	Fn8841(m, d, 64)
	a = m.M
	m.G0 = d + 64
	m.G0 = b + 1120
	return
}
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ag, b, d, ah, u, v, i, w, ai, x, o, y, z, A, c, B int32
	var C, aj, D, E, F, G, H, I, ak, al, e, g, J, am, an, ao int32
	var ap, K, L, h, N, O, aq, p, ar, as, q, at, P, Q, au, av int32
	var R, S, T, U, j, aw, ax, ay, az, aA, aB, V, aC, W, aD, aE int32
	var aF, aG, k, aH, aI, aJ, X, aK, Y, aL, aM, f int32
	var Z, aa, ab, r, ac, aN, s, l, t, n int64
	var ad, aO, ae, af float32
	_, _, _ = aj, ao, at
	ag = m.G0
	b = ag - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ah {
		goto e
	}
	u = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	i = u
	w = l0 + 312
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, l3, b+52)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 4
	z = x + y
	if uint32(y) < uint32(z) {
		goto g
	}
	if z != 1 {
		K = o
		goto h
	}
g:
	A = -1
	c = l0
i:
	B = A + 1
	C = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if C != 0 {
		A = B
		c = C
		goto i
	}
	aj = base.B2i32(l0 == c)
	if l0 == c {
		goto j
	}
	D = 568
k:
	Z = *(*int64)(unsafe.Add(a, uint32(c+D)))
	E = o - d
	aa = base.I64_extend_i32_s(E)
	if uint64(aa^-1) < uint64(Z) {
		goto b
	}
	F = c + 560
	G = c + 568
	if l0 == c {
		goto l
	}
	H = G
m:
	*(*int64)(unsafe.Add(a, uint32(H))) = Z + aa
	ab = *(*int64)(unsafe.Add(a, uint32(G)))
	r = *(*int64)(unsafe.Add(a, uint32(F)))
	ac = ab + r
	if r == 0 {
		goto n
	}
	ad = base.F32_div(base.F32_convert_i64_u(ac), base.F32_convert_i64_u(r))
o:
	aN = *(*int64)(unsafe.Add(a, uint32(c+584)))
	if uint64(ac) < uint64(aN) {
		I = 0
		goto p
	}
	aO = *(*float32)(unsafe.Add(a, uint32(c+580)))
	I = base.F32_le(ad, aO) ^ 1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if uint32(ak) < 2 {
		goto q
	}
	al = m.G0
	e = al - 48
	m.G0 = e
	g = c
r:
	J = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if J != 0 {
		g = J
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if am == 0 {
		goto s
	}
	s = *(*int64)(unsafe.Add(a, uint32(g+568)))
	l = *(*int64)(unsafe.Add(a, uint32(g+560)))
	if l == 0 {
		goto t
	}
	ae = base.F32_div(base.F32_convert_i64_u(s+l), base.F32_convert_i64_u(l))
u:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 17038680
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_promote_f32(ae)
	*(*int64)(unsafe.Add(a, uint32(e+16))) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	an = *(*int32)(unsafe.Add(a, _consts[179]))
	ao = Fn9489(m, an, 16832426, e)
	a = m.M
s:
	m.G0 = e + 48
	Fn8973(m, c, B, d, o, E, 5044, 0)
	a = m.M
q:
	if I != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = ap
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	L = 4
	switch x + L {
	case 0, 3:
		goto v
	default:
	case 2:
		goto w
	case 4:
		goto x
	case 46:
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	f = 23
a:
	m.G0 = b + 64
	return f
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	i = v
	w = v + 4
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	f = 0
	goto a
v:
	if l5 != 0 {
		goto c
	}
	f = 2
	goto a
w:
	if l5 != 0 {
		goto c
	}
	f = 6
	goto a
x:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	f = L
	goto a
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if au != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != av {
		goto A
	}
	S = l0 + 312
	T = l0 + 308
B:
	U = l0 + 64
	j = l0 + 636
C:
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, Q, b+56, ax)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + V
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, aC, W, aD-W)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(T))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + -1
	if uint32(V) < uint32(az) {
		goto C
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	*(*int32)(unsafe.Add(a, uint32(l4))) = X
	aK = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if aK == 2 {
		goto D
	}
	Y = 0
E:
	f = Y
	goto a
b:
	h = l0
F:
	N = *(*int32)(unsafe.Add(a, uint32(h+516)))
	if N != 0 {
		h = N
		goto F
	}
	O = 43
	aq = *(*int32)(unsafe.Add(a, uint32(h+576)))
	if aq == 0 {
		f = O
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(h+568)))
	n = *(*int64)(unsafe.Add(a, uint32(h+560)))
	if n == 0 {
		goto G
	}
	af = base.F32_div(base.F32_convert_i64_u(t+n), base.F32_convert_i64_u(n))
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(af)
	p = 16
	*(*int64)(unsafe.Add(a, uint32(b+p))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ar = *(*int32)(unsafe.Add(a, _consts[179]))
	as = m.G0
	q = as - p
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	at = Fn9572(m, ar, 16832426, b)
	a = m.M
	m.G0 = q + p
	f = O
	goto a
j:
	D = 560
	goto k
l:
	H = F
	goto m
n:
	ad = base.F32_div(base.F32_convert_i64_u(ab+22), float32(22))
	goto o
t:
	ae = base.F32_div(base.F32_convert_i64_u(s+22), float32(22))
	goto u
G:
	af = base.F32_div(base.F32_convert_i64_u(t+22), float32(22))
	goto H
z:
	k = l0 + 636
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, aI, d, Q-d)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + -1
	goto d
A:
	R = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	S = R + 4
	T = R
	goto B
D:
	Y = 35
	goto E
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	R = Fn9062(m, l2, u, e, b+8, b+4, b+12, b+16)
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
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, j, v, 19548940)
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
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, k, I, 19548957)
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
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, r, s-ar, 19548968)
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
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, q, p, 19548948)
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
	an = Fn9062(m, l2, G, e, b+8, b+4, b+12, b+16)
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
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, d, d+x, 19548975)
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
	ad = Fn9062(m, l2, n, e, b+8, b+4, b+12, b+16)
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
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, r, s-au, 19548972)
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
func Fn9433(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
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
func Fn9583(m *base.Module, l0 int32, l1 int32) int32 {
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
		dW = Fn9578(m, l1)
		a = m.M
		return dW
	}
	if !(uint32(l1) < 4294967232) {
		dX = 0
		*(*int32)(unsafe.Add(a, _consts[141])) = 48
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
	dY = *(*int32)(unsafe.Add(a, _consts[180]))
	if uint32(G-k) <= uint32(dY<<1) {
		bD = l0
		goto m
	}
j:
	bn = Fn9578(m, l1)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[181]))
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
	d2 = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = d2 & base.I32_rotl(int32(-2), int32(uint32(aJ)>>3))
	b = f
	n = x
a:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aj&2 != 0 {
		goto V
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[183]))
	if i != d7 {
		goto W
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	d9 = *(*int32)(unsafe.Add(a, _consts[184]))
	bQ = d9 + n
	*(*int32)(unsafe.Add(a, _consts[184])) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ | 1
	ea = *(*int32)(unsafe.Add(a, _consts[181]))
	if b != ea {
		goto n
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[185])) = bR
	*(*int32)(unsafe.Add(a, _consts[181])) = bR
d:
	return l0
R:
	em = *(*int32)(unsafe.Add(a, _consts[183]))
	if l != em {
		goto X
	}
	en = *(*int32)(unsafe.Add(a, _consts[184]))
	cd = en + G
	if uint32(cd) <= uint32(k) {
		goto j
	}
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = k | F&ce | 2
	eo = 0
	cf = A + k
	*(*int32)(unsafe.Add(a, _consts[183])) = cf
	cg = cd - k
	*(*int32)(unsafe.Add(a, _consts[184])) = cg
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[186])))
	if f != d3 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[186]))) = q
	if q != 0 {
		goto v
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = d5 & base.I32_rotl(int32(-2), bO)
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
	*(*int32)(unsafe.Add(a, _consts[185])) = x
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
	b2 = a1 + 19953856
	b3 = *(*int32)(unsafe.Add(a, _consts[182]))
	b4 = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if b3&b4 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = int32(int64(b3) | int64(b4))
	a2 = b2
ah:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[188]))) = b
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
	*(*int32)(unsafe.Add(a, _consts[185])) = ak
	goto d
p:
	if al == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b1 = b0 << 2
	ef = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[186])))
	if i != ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[186]))) = r
	if r != 0 {
		goto y
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = eh & base.I32_rotl(int32(-2), b0)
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
	bS = *(*int32)(unsafe.Add(a, _consts[181]))
	if i == bS {
		eb = 0
		*(*int32)(unsafe.Add(a, _consts[181])) = b
		ec = *(*int32)(unsafe.Add(a, _consts[185]))
		aK = ec + n
		*(*int32)(unsafe.Add(a, _consts[185])) = aK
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
	ee = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = ee & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[187]))
	b8 = int32(1) << (uint(aa) % 32)
	if b7&b8 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[186]))) = b
	*(*int32)(unsafe.Add(a, _consts[187])) = int32(int64(b7) | int64(b8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3 + 19954120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
ag:
	ej = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[188])))
	a2 = ej
	goto ah
at:
	if aa == 31 {
		goto au
	}
	b9 = 25 - int32(uint32(aa)>>1)
av:
	ek = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[186])))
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
	ep = *(*int32)(unsafe.Add(a, _consts[181]))
	if l != ep {
		goto ay
	}
	eq = *(*int32)(unsafe.Add(a, _consts[185]))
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
	*(*int32)(unsafe.Add(a, _consts[181])) = cn
	*(*int32)(unsafe.Add(a, _consts[185])) = cm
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
	ev = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = ev & base.I32_rotl(int32(-2), int32(uint32(aM)>>3))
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
	ew = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[186])))
	if l != ew {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[186]))) = s
	if s != 0 {
		goto B
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = ey & base.I32_rotl(int32(-2), cv)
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
	eC = *(*int32)(unsafe.Add(a, _consts[181]))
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
	eE = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = eE & base.I32_rotl(int32(-2), int32(uint32(aN)>>3))
	c = g
	o = y
b:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ax&2 != 0 {
		goto aP
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[183]))
	if j != eJ {
		goto aQ
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = c
	eL = *(*int32)(unsafe.Add(a, _consts[184]))
	cM = eL + o
	*(*int32)(unsafe.Add(a, _consts[184])) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM | 1
	eM = *(*int32)(unsafe.Add(a, _consts[181]))
	if c != eM {
		goto q
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[185])) = cN
	*(*int32)(unsafe.Add(a, _consts[181])) = cN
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
	eF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[186])))
	if g != eF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[186]))) = t
	if t != 0 {
		goto D
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = eH & base.I32_rotl(int32(-2), cK)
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
	*(*int32)(unsafe.Add(a, _consts[185])) = y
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
	cY = bj + 19953856
	cZ = *(*int32)(unsafe.Add(a, _consts[182]))
	c0 = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if cZ&c0 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = int32(int64(cZ) | int64(c0))
	bk = cY
a0:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[188]))) = c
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
	*(*int32)(unsafe.Add(a, _consts[185])) = ay
	goto f
s:
	if az == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cX = cW << 2
	eR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[186])))
	if j != eR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[186]))) = u
	if u != 0 {
		goto G
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = eT & base.I32_rotl(int32(-2), cW)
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
	cO = *(*int32)(unsafe.Add(a, _consts[181]))
	if j == cO {
		eN = 0
		*(*int32)(unsafe.Add(a, _consts[181])) = c
		eO = *(*int32)(unsafe.Add(a, _consts[185]))
		aO = eO + o
		*(*int32)(unsafe.Add(a, _consts[185])) = aO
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
	eQ = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = eQ & base.I32_rotl(int32(-2), int32(uint32(ax)>>3))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[187]))
	c4 = int32(1) << (uint(ac) % 32)
	if c3&c4 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[186]))) = c
	*(*int32)(unsafe.Add(a, _consts[187])) = int32(int64(c3) | int64(c4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bl + 19954120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto f
aZ:
	eV = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[188])))
	bk = eV
	goto a0
bc:
	if ac == 31 {
		goto bd
	}
	c5 = 25 - int32(uint32(ac)>>1)
be:
	eW = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[186])))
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
	eY = *(*int32)(unsafe.Add(a, _consts[189]))
	if uint32(e) < uint32(eY) {
		goto h
	}
	z = aQ + bq
	eZ = *(*int32)(unsafe.Add(a, _consts[181]))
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
	e1 = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = e1 & base.I32_rotl(int32(-2), int32(uint32(aQ)>>3))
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
	e6 = *(*int32)(unsafe.Add(a, _consts[183]))
	if h != e6 {
		goto bq
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = d
	e8 = *(*int32)(unsafe.Add(a, _consts[184]))
	do = e8 + p
	*(*int32)(unsafe.Add(a, _consts[184])) = do
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = do | 1
	e9 = *(*int32)(unsafe.Add(a, _consts[181]))
	if d != e9 {
		goto h
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[185])) = dp
	*(*int32)(unsafe.Add(a, _consts[181])) = dp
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
	e2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[186])))
	if e != e2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[186]))) = v
	if v != 0 {
		goto I
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = e4 & base.I32_rotl(int32(-2), dm)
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
	*(*int32)(unsafe.Add(a, _consts[185])) = z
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
	dA = bz + 19953856
	dB = *(*int32)(unsafe.Add(a, _consts[182]))
	dC = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if dB&dC != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = int32(int64(dB) | int64(dC))
	bA = dA
bA:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[188]))) = d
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
	*(*int32)(unsafe.Add(a, _consts[185])) = aF
	goto l
u:
	if aG == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dz = dy << 2
	fe = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[186])))
	if h != fe {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[186]))) = w
	if w != 0 {
		goto L
	}
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = fg & base.I32_rotl(int32(-2), dy)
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
	dq = *(*int32)(unsafe.Add(a, _consts[181]))
	if h == dq {
		fa = 0
		*(*int32)(unsafe.Add(a, _consts[181])) = d
		fb = *(*int32)(unsafe.Add(a, _consts[185]))
		aR = fb + p
		*(*int32)(unsafe.Add(a, _consts[185])) = aR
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
	fd = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = fd & base.I32_rotl(int32(-2), int32(uint32(ad)>>3))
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
	dF = *(*int32)(unsafe.Add(a, _consts[187]))
	dG = int32(1) << (uint(ae) % 32)
	if dF&dG != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[186]))) = d
	*(*int32)(unsafe.Add(a, _consts[187])) = int32(int64(dF) | int64(dG))
	dK = 8
	dL = 24
	dM = bB + 19954120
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
	fm = *(*int32)(unsafe.Add(a, _consts[190]))
	dT = -1
	dU = fm + dT
	if dU != 0 {
		goto bP
	}
	dV = dT
bQ:
	*(*int32)(unsafe.Add(a, _consts[190])) = dV
	goto h
bz:
	fi = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[188])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[186])))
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
