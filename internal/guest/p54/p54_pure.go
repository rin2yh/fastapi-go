//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53"
	"unsafe"
)

func Fn921(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b2, c, aD, J, b3, l, aE, aF, b4, b5, b6, aG, b7, aH, b8 int32
	var aI, aJ, K, b9, n, aK, aL, ca, cb, cc, aM, aN, cd, ce, p, h int32
	var aO, cf, aP, aQ, o, cg, ch, aR, aS, ci, j, L, aT, aU, aV, N int32
	var aW, O, aX, aY, cj, i, P, Q, aZ, ck, a0, R, cl, a1, a2, a3 int32
	var S, T, a4, a5, q, a6, a7, r, s, a8, t, U, cm, V, a9, W int32
	var X, Y, Z, aa, ba, bb, bc, u, cn, bd, be, co, bf, bg, ab, bh int32
	var ac, bi, bj, bk, ad, d, g, cp, cq, b, bl, bm, cr, cs, ct, v int32
	var ae, cu, af, ag, w, bn, x, y, z, bo, A, B, C, bp, bq, br int32
	var bs, bt, cv, k, ah, bu, ai, aj, bv, ak, al, bw, am, cw, cx, cy int32
	var cz, cA, cB, bx, cC, cD, an, by, ao, bz, ap, bA, aq, bB, ar, bC int32
	var cE, bD, bE, as, bF, cF, bG, at, D, bH, bI, bJ, E, F, au, cG int32
	var cH, bK, av, cI, cJ, aw, cK, G, cL, bL, cM, cN, cO, bM, bN, bO int32
	var bP, bQ, H, ax, ay, bR, bS, cP, I, bT, bU, cQ, bV, bW, az, aA int32
	var cR, cS, cT, bX, aB, bY, bZ, b0, cU, cV, e, f int32
	var cW, b1 int64
	_, _ = ch, cs
	aC = 0
	b2 = m.G0
	c = b2 - 16
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	J = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if J+-1 < aC {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = J<<2 + aD + 12
	aE = J
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF == 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if b4 != 20225472 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = Fn3053(m, b3, b5, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	aG = aE + -1
	if 0 < aG {
		l = l + -4
		aE = aG
		goto q
	}
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aH = 0
	b8 = Fn922(m, b7, aH)
	a = m.M
	if b8 < aH {
		e = c
		f = aC
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	K = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if K+-1 < aI {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	n = K<<2 + aJ + 12
	aK = K
s:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if ca != 20225472 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = Fn3053(m, b9, cb, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	aM = aK + -1
	if 0 < aM {
		n = n + -4
		aK = aM
		goto s
	}
r:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if aN != 0 {
		goto t
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return f
b:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cV, 16790412)
	a = m.M
	e = c
	f = cU
	goto a
i:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	b = Fn2148(m, 20157512, int32(uint32(cq)>>1))
	a = m.M
	if b != 0 {
		goto u
	}
	if g == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = Fn1132(m, cr)
	a = m.M
	e = d
	f = 0
	goto a
v:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[3])))
	if ce != 0 {
		d = c
		g = aI
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = Fn2372(m, 49)
	a = m.M
	if h == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < aO {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = aO + 1
x:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 32
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(h+48))) = uint8(cf)
	aQ = h
y:
	o = aQ
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if o != 0 {
		goto A
	}
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = Fn1132(m, cg)
	a = m.M
	e = c
	f = 0
	goto a
t:
	cd = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	goto v
w:
	aP = Fn4137(m)
	a = m.M
	if aP != 0 {
		aQ = aP
		goto y
	}
	o = 0
	goto z
A:
	aR = o + 16
	aS = p + 8
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ci < 1 {
		bf = o
		bg = aR
		goto j
	}
	j = 0
	L = aR
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = L - aT
	aV = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if aU < aV {
		i = L
		goto C
	}
	N = c + 12
	aW = Fn779(m, N, aV<<1)
	a = m.M
	if -1 < aW {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto d
	}
	Fn2144(m, O)
	a = m.M
d:
	if aW < 0 {
		bk = c
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = cj + (aU + -16) + 16
C:
	P = p + 16 + j
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aZ = 120
	if Q&aZ != aZ {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Q)
	Z = i + 1
E:
	aa = *(*int32)(unsafe.Add(a, uint32(aS)))
	ba = j + 1
	if ba < aa {
		goto F
	}
	bb = ba
G:
	bc = bb + -1
	if j == bc {
		goto e
	}
	u = j
H:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(p+17+u))))
	if cn <= -1 {
		goto I
	}
	bd = u + 1
	if bc == bd {
		goto e
	}
	u = bd
	goto H
J:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		goto K
	}
	e = c
	f = 0
	goto a
k:
	e = bk
	f = 0
	goto a
j:
	ab = c + 12
	bh = Fn779(m, ab, bg-bf+-16)
	a = m.M
	if -1 < bh {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj
	if bj != 0 {
		goto f
	}
	Fn2144(m, ac)
	a = m.M
f:
	if bh == 0 {
		goto J
	}
	bk = c
	goto k
L:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = co
	bg = Z
	goto j
D:
	ck = Q&7 | 232
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ck)
	a0 = 1
	R = i + a0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch int32(uint32(cl)>>3)&15 + -11 {
	case 0:
		r = a0
		goto g
	case 1:
		goto M
	case 2, 3:
		goto N
	default:
	}
	r = 0
g:
	s = r << 1
O:
	a8 = 1
	if 64 <= uint32(s) {
		goto P
	}
	W = s
	X = R
	Y = a8
l:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(W)
	Z = R + Y
	goto E
M:
	r = 2
	goto g
N:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	a2 = a1 & 63
	if a1&64 == 0 {
		q = a2
		goto Q
	}
	a3 = a2
	S = 6
	T = p + 18 + j
R:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a5 = int32(int64(a4&63<<(uint(S)%32)) | int64(a3))
	if a4&64 != 0 {
		a3 = a5
		S = S + 6
		T = T + 1
		goto R
	}
	q = a5
Q:
	a6 = 1
	a7 = int32(uint32(q) >> (uint(a6) % 32))
	if q&a6 == 0 {
		r = a7
		goto g
	}
	if a7 != 0 {
		s = q
		goto O
	}
	W = 0
	X = R
	Y = 1
	goto l
P:
	t = s
	U = a8
S:
	cm = t&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(i+U))) = uint8(cm)
	V = U + 1
	a9 = int32(uint32(t) >> 6)
	if 4095 < uint32(t) {
		t = a9
		U = V
		goto S
	}
	W = a9
	X = i + V
	Y = V
	goto l
e:
	goto L
F:
	bb = aa
	goto G
I:
	be = u + 1
	if be < aa {
		j = be
		L = Z
		goto B
	}
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = ad
	d = c
	g = ad
	goto i
u:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	v = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	if 1 <= v {
		goto T
	}
	ae = 0
	bq = ae
	br = ae
	bs = ae
U:
	bt = l0 + 56
	cv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cv != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
V:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
W:
	ai = b + 80
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
X:
	ak = b + 84
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bw + 1
Y:
	am = b + 88
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	cx = Fn3053(m, k, cw, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	cz = Fn3053(m, k, cy, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	cB = Fn3053(m, k, cA, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = cB
	bx = 24
	cC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b+bx))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = cD
	an = *(*int32)(unsafe.Add(a, uint32(l0+bx)))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b+92))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = ar
	cE = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = cE
	cW = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = cW
	bD = l0 + 56
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bE
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bF {
		bG = bE
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bF + 1
	cF = *(*int32)(unsafe.Add(a, uint32(bD)))
	bG = cF
ae:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = br
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = as
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bs
	*(*int32)(unsafe.Add(a, uint32(b+60))) = bq
	*(*int32)(unsafe.Add(a, uint32(b+52))) = v + bG + 10
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = at
	if at == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))) = at + 1
af:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b+96))) = b1
	*(*int64)(unsafe.Add(a, uint32(b+104))) = b1
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b+112))) = D
	*(*int32)(unsafe.Add(a, uint32(b+124))) = D
	bH = b + 128
	bI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	if bJ == D {
		goto ag
	}
	base.MemoryCopy(m, bH, bI+16, bJ)
ag:
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if E < 1 {
		av = D
		goto m
	}
	F = b + 129
	au = 0
ah:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(F+-1))))
	if cG != 128 {
		goto ai
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cH&7 != 4 {
		av = au
		goto m
	}
ai:
	bK = au + 1
	if E != bK {
		F = F + 2
		au = bK
		goto ah
	}
	av = E
m:
	*(*int32)(unsafe.Add(a, uint32(b+120))) = av
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))))
	cJ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cI != 0 {
		goto aj
	}
	aw = 7
	bM = aw
	bN = aw
	bO = aw
ak:
	bP = E + -1
	if bP < 1 {
		goto al
	}
	if cJ&384 != 0 {
		goto am
	}
	bQ = 3
an:
	H = 0
ao:
	ax = bH + H<<1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[7]))))
	if ay != 70 {
		goto n
	}
	bS = ax + 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if cP&255 == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(bQ)
n:
	if bR == 0 {
		bT = H
		goto ap
	}
	switch ay + -74 {
	case 0:
		I = bO
		goto h
	default:
	case 25, 26, 27, 28:
		goto aq
	case 54:
		goto ar
	}
	I = bN
h:
	*(*uint16)(unsafe.Add(a, uint32(ax+2))) = uint16(I)
	bT = H + bR
ap:
	bU = bT + 1
	if bU < bP {
		H = bU
		goto ao
	}
al:
	cQ = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[8]))))
	if bW == cQ {
		goto as
	}
	az = bW
	aA = bV + 5724
at:
	if az&1 == 0 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	if !(-1 < cS) {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(d))) = 16990271
		cT = m.G0
		bX = 16
		aB = cT - bX
		m.G0 = aB
		*(*int32)(unsafe.Add(a, uint32(aB)+12)) = d
		Fn4120(m, 16981837, d, 0)
		a = m.M
		m.G0 = aB + bX
	}
au:
	bY = int32(uint32(az)>>1) & 127
	if bY != 0 {
		az = bY
		aA = aA + 4
		goto at
	}
as:
	if g == 0 {
		e = d
		f = b
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		e = d
		f = b
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		e = d
		f = b
		goto a
	}
	Fn2144(m, g)
	a = m.M
	e = d
	f = b
	goto a
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	af = 0
	ag = cu + 16
	w = af
	bn = v
	x = af
	y = af
av:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if z&32 == 0 {
		goto aw
	}
	bo = 1
	A = int32(uint32(z)>>6)&bo + w
	B = x + bo
	C = y
o:
	bp = bn + -1
	if bp != 0 {
		ag = ag + 1
		w = A
		bn = bp
		x = B
		y = C
		goto av
	}
	bq = A
	br = B
	bs = C
	goto U
aw:
	if z&64 != 0 {
		A = w + 1
		B = x
		C = y
		goto o
	}
	A = w
	B = x
	C = y + int32(uint32(z)>>7)
	goto o
aj:
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))))
	bL = 3
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[12]))))
	bM = cL<<(uint(bL)%32) | cM
	bN = 9
	bO = cN<<(uint(bL)%32) | cO
	goto ak
am:
	bQ = 2
	goto an
aq:
	I = 21845
	goto h
ar:
	I = bM
	goto h
}
func Fn1434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, cN, aA, k, cO, s, L, t, cP, u, aB, aC, aD, cQ, l, aE int32
	var B, cR, aF, cS, N, aG, aH, aI, g, aJ, c, aK, aL, i, O, aM int32
	var aN, aO, aP, P, aQ, aR, cT, cU, aS, aT, aU, p, d, aV, v, C int32
	var Q, cV, cW, aW, aX, cX, cY, cZ, c0, aY, c1, c2, R, c3, c4, c5 int32
	var S, aZ, c6, a0, a1, a2, T, a3, a4, a5, w, a6, x, D, U, c7 int32
	var c8, a7, a8, c9, da, db, dc, a9, dd, de, V, df, dg, dh, W, ba int32
	var di, bb, E, X, bc, bd, be, bf, bg, q, bh, n, dj, f, Y, j int32
	var bi, bj, Z, bk, bl, bm, bn, bo, bp, bq, aa, ab, br, bs, bt, dk int32
	var bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, e, ac, bO, ad, dl, bP, F, ae, bQ, bR, bS int32
	var bT, af, bU, bV, G, bW, dm, ag, bX, dn, bY, ah, bZ, b0, b1, b2 int32
	var ai, b3, b4, H, b5, b6, b7, aj, b8, b9, ca, cb, cc, ak, cd, ce int32
	var cf, cg, I, ch, ci, cj, y int32
	var ck, o, b, cl, do, al, am, cm, cn, co, cp, an, cq, cr, cs, ct int64
	var J, cu, cv, ao, ap, cw, cx, cy, cz, cA, aq, cB, cC, ar, cD, as int64
	var at, au, K, cE, av, cF, aw, cG, ax, cH, ay, z, cI, dp, r, cJ int64
	var cK, cL, az, cM int64
	_, _ = cP, cU
	A = 0
	cN = m.G0
	aA = 16
	k = cN - aA
	m.G0 = k
	cO = m.G0
	s = cO - aA
	m.G0 = s
	L = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if L != 0 {
		goto m
	}
	t = Fn2362(m, 16)
	a = m.M
	if t == 0 {
		goto n
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(t))) = ck
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = t
	aC = t
o:
	aD = l0 + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = Fn740(m, l0+128, cQ<<1)
	a = m.M
	if l != 0 {
		goto p
	}
	g = 0
b:
	m.G0 = s + 16
	if g == 0 {
		y = A
		goto c
	}
	aJ = l1 + 1
	if 268435455 < uint32(aJ) {
		goto e
	}
	c = Fn2362(m, aJ<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	aK = 1
	if l1 < aK {
		goto f
	}
	aL = l1 & 7
	if uint32(l1) < 8 {
		aP = aK
		goto q
	}
	i = c
	O = 0
r:
	aM = i + 64
	o = -2
	*(*int64)(unsafe.Add(a, uint32(aM))) = o
	*(*int64)(unsafe.Add(a, uint32(i+56))) = o
	*(*int64)(unsafe.Add(a, uint32(i+48))) = o
	*(*int64)(unsafe.Add(a, uint32(i+40))) = o
	*(*int64)(unsafe.Add(a, uint32(i+32))) = o
	*(*int64)(unsafe.Add(a, uint32(i+24))) = o
	*(*int64)(unsafe.Add(a, uint32(i+16))) = o
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(i+aN))) = o
	aO = O + aN
	if l1&2147483640 != aO {
		i = aM
		O = aO
		goto r
	}
	if aL == 0 {
		goto f
	}
	aP = O + 9
q:
	P = c + aP<<3
	aQ = aL
s:
	*(*int64)(unsafe.Add(a, uint32(P))) = -2
	aR = aQ + -1
	if aR != 0 {
		P = P + 8
		aQ = aR
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
t:
	if l1 < 1 {
		ac = 0
		goto u
	}
	aU = 0
	p = aU
	d = aU
v:
	aV = p << 3
	b = *(*int64)(unsafe.Add(a, uint32(c+aV)))
	v = k + 14
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0+p<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(C)
	Q = C & 255
	if 232 < uint32(Q) {
		goto w
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cV)
g:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if a2 == 67 {
		goto x
	}
	bf = a2
	bg = 0
	q = p
	bh = a1
y:
	n = bf & 255
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))))
	f = q + dj + 1
	if b == -2 {
		e = d
		goto a
	}
	Y = bh & 255
	j = bg | Y
	switch n + -14 {
	case 0:
		goto z
	default:
	case 13:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	case 19, 89, 90:
		e = d
		goto a
	case 43:
		goto D
	case 52:
		goto E
	case 54:
		goto F
	case 56:
		goto G
	case 60, 61:
		goto H
	case 62:
		goto I
	case 65:
		goto J
	case 77:
		goto K
	case 85, 86, 87, 88:
		goto L
	case 91:
		goto M
	case 102:
		goto N
	}
	bt = 2147483647
	if n < 0 {
		h = bt
		goto h
	}
	if 254 < uint32(n) {
		goto O
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))))
	if n != dk {
		h = bt
		goto h
	}
O:
	bu = Fn3824(m, n, j)
	a = m.M
	bv = Fn3825(m, n, j)
	a = m.M
	if bu|bv < 0 {
		goto P
	}
	bw = bv - bu
Q:
	h = bw
h:
	if -1 < h {
		goto R
	}
	bx = (0 - h) & 7
	if bx != 0 {
		goto S
	}
	bC = h
	aq = b
T:
	if 4294967288 < uint32(h) {
		z = aq
		goto d
	}
	bD = bC
	cB = aq
U:
	cC = cB >> 24
	bE = bD + 8
	if bE != 0 {
		bD = bE
		cB = cC
		goto U
	}
	z = cC
d:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = z
	e = d
a:
	if f < l1 {
		p = f
		d = e
		goto v
	}
	ac = e
u:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ad = bO + 16
	dl = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	bP = ad + dl
	if uint32(bP) <= uint32(ad) {
		ch = ac
		goto V
	}
	F = ad
	ae = ac
W:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bR = bQ & 63
	if bQ&64 == 0 {
		G = F
		bW = bR
		goto X
	}
	bS = F
	bT = bR
Y:
	af = bS + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bV = bT<<6 | bU&63
	if bU&64 != 0 {
		bS = af
		bT = bV
		goto Y
	}
	G = af
	bW = bV
X:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if dm&64 == 0 {
		bY = G
		goto Z
	}
	ag = G
aa:
	bX = ag + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	if dn&64 != 0 {
		ag = bX
		goto aa
	}
	bY = bX
Z:
	ah = bY + 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	b0 = bZ & 63
	if bZ&64 == 0 {
		H = ah
		b5 = b0
		goto ab
	}
	b1 = ah
	b2 = b0
ac:
	ai = b1 + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	b4 = b2<<6 | b3&63
	if b3&64 != 0 {
		b1 = ai
		b2 = b4
		goto ac
	}
	H = ai
	b5 = b4
ab:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	b7 = b6 & 63
	if b6&64 == 0 {
		cc = H
		ak = b7
		goto ad
	}
	aj = H
	b8 = b7
ae:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	ca = b8<<6 | b9&63
	cb = aj + 1
	if b9&64 != 0 {
		aj = cb
		b8 = ca
		goto ae
	}
	cc = cb
	ak = ca
ad:
	cd = cc + 2
	cI = *(*int64)(unsafe.Add(a, uint32(c+bW<<3)))
	if cI == -2 {
		I = ae
		goto i
	}
	ce = c + b5<<3
	dp = *(*int64)(unsafe.Add(a, uint32(ce)))
	if dp != -2 {
		I = ae
		goto i
	}
	cf = 1
	cg = ak >> (uint(cf) % 32)
	if cg != 0 {
		goto af
	}
	cK = 5
	cL = 0
ag:
	if ak&cf != 0 {
		goto ah
	}
	az = cL
ai:
	if 1152921504606846975 < uint64(az) {
		goto aj
	}
	cM = az<<3 | 2
ak:
	*(*int64)(unsafe.Add(a, uint32(ce))) = cM
	I = 1
i:
	if uint32(cd) < uint32(bP) {
		F = cd
		ae = I
		goto W
	}
	ch = I
V:
	if ch != 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	y = c
c:
	m.G0 = k + 16
	return y
m:
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	if u == 0 {
		aC = L
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	g = u
	goto b
n:
	cP = Fn4137(m)
	a = m.M
	g = 0
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE < 1 {
		goto al
	}
	B = 0
am:
	Fn4498(m, s+14, l0, B)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+14)))
	aF = B << 1
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	*(*uint16)(unsafe.Add(a, uint32(l+16+aF))) = uint16(cS)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[7]))))
	if N == 0 {
		goto k
	}
	aG = N << 1
	if aG == 0 {
		goto k
	}
	base.MemoryFill(m, l+18+aF, int32(0), aG)
k:
	aH = B + N + 1
	if aH < aE {
		B = aH
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(aC))) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	g = l
	goto b
e:
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = Fn1132(m, cT)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		y = A
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		y = A
		goto c
	}
	Fn2144(m, g)
	a = m.M
	y = A
	goto c
w:
	switch C&255 + -253 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		R = Q
	}
ap:
	if R != 237 {
		S = R
		goto aq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+76)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+p))))
	S = c5
aq:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[14]))))
	if aZ != 0 {
		a0 = aZ
		goto ar
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))))
	a0 = c6
ar:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a0)
	goto g
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aY = *(*int32)(unsafe.Add(a, uint32(c0+68)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+p*c1+1))))
	R = c2
	goto ap
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aW = 8
	aX = *(*int32)(unsafe.Add(a, uint32(cW+int32(uint32(C)>>(uint(aW)%32))<<2+aW)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aX+17))))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cZ)
	goto g
x:
	T = c + 8 + aV
	a3 = 0
	a4 = p
	a5 = a1
as:
	w = k + 12
	a6 = 1
	x = a4 + a6
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x<<(uint(a6)%32)+128))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(D)
	U = D & 255
	if 232 < uint32(U) {
		goto at
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(c7)
l:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(T))) = b
	X = 8
	bc = 255
	bd = a3<<(uint(X)%32) | a5&bc
	be = int32(uint32(E) >> (uint(X) % 32))
	if E&bc == 67 {
		T = T + X
		a3 = bd
		a4 = x
		a5 = be
		goto as
	}
	bf = E
	bg = bd << 8
	q = x
	bh = be
	goto y
at:
	switch D&255 + -253 {
	case 0:
		goto au
	case 1:
		goto av
	default:
		V = U
	}
aw:
	if V != 237 {
		W = V
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+76)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+x))))
	W = dh
ax:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[14]))))
	if ba != 0 {
		bb = ba
		goto ay
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[13]))))
	bb = di
ay:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bb)
	goto l
au:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	a9 = *(*int32)(unsafe.Add(a, uint32(dc+68)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a9+x*dd+1))))
	V = de
	goto aw
av:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	a7 = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(c8+int32(uint32(D)>>(uint(a7)%32))<<2+a7)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+17))))
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(db)
	goto l
D:
	bs = 3
	if 1152921504606846975 < uint64(b) {
		goto az
	}
	cy = b>>(uint(base.I64_extend_i32_u(j*bs+-3))%64)&7 | b<<3
aA:
	*(*int64)(unsafe.Add(a, uint32(c+f<<(uint(bs)%32)))) = cy
	e = d
	goto a
N:
	bq = 3
	aa = 7
	ab = j*bq + -3
	br = base.I32_wrap_i64(b)
	*(*int64)(unsafe.Add(a, uint32(c+f<<(uint(bq)%32)))) = base.I64_extend_i32_u(int32(int64(int32(int64(aa<<(uint(ab)%32))^int64(int32(-1)))&br)|int64(br&aa<<(uint(ab)%32)))&-8 | base.I32_wrap_i64(b>>(uint(base.I64_extend_i32_u(ab))%64))&aa)
	e = d
	goto a
J:
	if Y&1 == 0 {
		cx = b
		goto aB
	}
	ao = -1
	if ao < b {
		goto aC
	}
	ap = ao
aD:
	if 1152921504606846975 < uint64(ap) {
		goto aE
	}
	cw = ap<<3 | 4
aF:
	cx = cw
aB:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cx
	e = d
	goto a
K:
	cs = -1
	ct = 3
	if 1152921504606846975 < uint64(b) {
		goto aG
	}
	J = b<<(uint(ct)%64) | ct
aH:
	if 1152921504606846975 < uint64(J) {
		goto aI
	}
	cu = J<<3 | 4
aJ:
	if Y&1 != 0 {
		goto aK
	}
	cv = J
aL:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cv
	e = d
	goto a
C:
	if 1152921504606846975 < uint64(b) {
		goto aM
	}
	cr = b<<3 | 4
aN:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cr
	e = d
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = b >> 3
	e = d
	goto a
B:
	if 1152921504606846975 < uint64(b) {
		goto aO
	}
	cq = b<<3 | 2
aP:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cq
	e = d
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = b >> 6
	e = d
	goto a
F:
	cp = 3
	if 1152921504606846975 < uint64(b) {
		goto aQ
	}
	an = b<<(uint(cp)%64) | cp
aR:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = an
	bp = 3
	*(*int64)(unsafe.Add(a, uint32(c+j<<(uint(bp)%32)+q<<(uint(bp)%32)+16))) = an
	e = d
	goto a
z:
	cn = -1
	if cn < b {
		goto aS
	}
	co = cn
aT:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = co
	e = d
	goto a
G:
	al = -1
	if al < b {
		goto aU
	}
	am = al
aV:
	if 1152921504606846975 < uint64(am) {
		goto aW
	}
	cm = am<<3 | 1
aX:
	*(*int64)(unsafe.Add(a, uint32(c+f<<3))) = cm
	e = d
	goto a
H:
	bl = f - j
	bm = c + bl<<3
	do = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(bm))) = b
	if do == -2 {
		goto aY
	}
	bn = d
aZ:
	if bl < q {
		goto a0
	}
	bo = d
a1:
	e = bo
	goto a
I:
	bk = 3
	*(*int64)(unsafe.Add(a, uint32(c+j<<(uint(bk)%32)+q<<(uint(bk)%32)+8))) = b
	e = d
	goto a
M:
	Z = 3
	*(*int64)(unsafe.Add(a, uint32(c+j<<(uint(Z)%32)+q<<(uint(Z)%32)+16))) = b
	*(*int64)(unsafe.Add(a, uint32(c+f<<(uint(Z)%32)))) = b
	e = d
	goto a
L:
	bi = 3
	bj = c + f<<(uint(bi)%32)
	cl = b >> 3
	*(*int64)(unsafe.Add(a, uint32(bj+j<<(uint(bi)%32)))) = cl
	*(*int64)(unsafe.Add(a, uint32(bj))) = cl
	e = d
	goto a
aY:
	bn = 1
	goto aZ
a0:
	bo = bn
	goto a1
aU:
	am = b&-8 | 1
	goto aV
aW:
	cm = al
	goto aX
aS:
	co = b&-8 | 1
	goto aT
aQ:
	an = -1
	goto aR
aO:
	cq = -1
	goto aP
aM:
	cr = -1
	goto aN
aG:
	J = cs
	goto aH
aI:
	cu = cs
	goto aJ
aK:
	cv = cu
	goto aL
aC:
	ap = b&-8 | 3
	goto aD
aE:
	cw = ao
	goto aF
az:
	cy = -1
	goto aA
R:
	if h == 0 {
		z = b
		goto d
	}
	bF = h & 3
	if bF != 0 {
		goto a2
	}
	bL = h
	at = b
a3:
	if uint32(h) < 4 {
		z = at
		goto d
	}
	bM = bL + 4
	au = at
a4:
	K = -1
	cE = 3
	if 1152921504606846975 < uint64(au) {
		goto a5
	}
	av = au<<(uint(cE)%64) | cE
a6:
	cF = 3
	if 1152921504606846975 < uint64(av) {
		goto a7
	}
	aw = av<<(uint(cF)%64) | cF
a8:
	cG = 3
	if 1152921504606846975 < uint64(aw) {
		goto a9
	}
	ax = aw<<(uint(cG)%64) | cG
ba:
	cH = 3
	if 1152921504606846975 < uint64(ax) {
		goto bb
	}
	ay = ax<<(uint(cH)%64) | cH
bc:
	bN = bM + -4
	if 4 < bN {
		bM = bN
		au = ay
		goto a4
	}
	z = ay
	goto d
P:
	bw = 2147483647
	goto Q
S:
	by = h
	bz = bx
	cz = b
bd:
	bA = by + 1
	cA = cz >> 3
	bB = bz + -1
	if bB != 0 {
		by = bA
		bz = bB
		cz = cA
		goto bd
	}
	bC = bA
	aq = cA
	goto T
a2:
	bG = h
	bH = bF
	ar = b
be:
	cD = 3
	if 1152921504606846975 < uint64(ar) {
		goto bf
	}
	as = ar<<(uint(cD)%64) | cD
bg:
	bI = -1
	bJ = bG + bI
	bK = bH + bI
	if bK != 0 {
		bG = bJ
		bH = bK
		ar = as
		goto be
	}
	bL = bJ
	at = as
	goto a3
bf:
	as = -1
	goto bg
a5:
	av = K
	goto a6
a7:
	aw = K
	goto a8
a9:
	ax = K
	goto ba
bb:
	ay = K
	goto bc
af:
	r = cI
bh:
	if int64(7)<<(uint(base.I64_extend_i32_u(cg*3+-3))%64) < r {
		r = r >> 3
		goto bh
	}
	if 1152921504606846975 < uint64(r) {
		goto bi
	}
	cJ = r<<3 | 5
bj:
	cK = cJ
	cL = r
	goto ag
bi:
	cJ = -1
	goto bj
ah:
	az = cK
	goto ai
aj:
	cM = -1
	goto ak
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cI, b, cJ, cK, k, cL, g, aA, cM, aB, aC, aD, cN, cO, cP, aE int32
	var cQ, aF, cR, l, aG, cS, cT, h, F, aH, aI, aJ, cU, cV, cW, cX int32
	var aK, aL, aM, aN, cY, cZ, c0, c1, c2, aO, aP, c3, G, aQ, aR, aS int32
	var c4, c5, c6, c7, c8, aT, aU, aV, c9, da, aW, db, Y, c, R, dc int32
	var aX, aY, aZ, dd, de, df, dg, Z, dh, n, a0, di, dj, a1, dk, f int32
	var a2, dl, a3, aa, a4, a5, a6, H, dm, dn, ab, a7, a8, i, a9, ac int32
	var ba, do, bb, I, S, dp, bc, bd, be, bf, ad, dq, J, dr, ds, bg int32
	var bh, dt, o, p, ae, T, du, bi, dv, dw, bj, bk, dx, bl, U, V int32
	var bm, af, ag, bn, bo, bp, ah, bq, dy, br, ai, aj, bs, bt, bu, ak int32
	var al, bv, bw, bx, am, by, dz, bz, an, ao, dA, q, dB, r, ap, dC int32
	var dD, dE, dF, bA, bB, s, dG, bC, dH, bD, aq, bE, bF, dI, j, K int32
	var bG, bH, bI, dJ, dK, dL, dM, L, t, bJ, bK, bL, dN, dO, dP, dQ int32
	var N, bM, dR, ar, bN, as, at, bO, bP, bQ, au, bR, dS, bS, av, aw int32
	var dT, W, bT, dU, dV, bU, bV, bW, u, dW, dX, bX, bY, dY, dZ, O int32
	var bZ, d0, d1, b0, d2, b1, d3, b2, b3, X, b4, b5, d4, b6, d5, v int32
	var b7, d6, d7, b8, b9, d8, P, ca, d9, ax, ay, cb, cc, w, Q, cd int32
	var ea, x, ce, eb, ec, cf, cg, ed, y, ch, ee, ef, ci, cj, ck, eg int32
	var z, cl, eh, ei, cm, cn, ej, A, co, ek, el, cp, cq, em, B, cr int32
	var en, eo, cs, d, ep, eq, er, ct, es, C, et, cu, cv, cw, cx, cy int32
	var eu, ev, ew, ex, D, cz, cA, cB, ey, ez, eA, eB, E, cC, cD, cE int32
	var eC, eD, eE, eF, az, cF, cG, cH, eG, eH, eI, eJ, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cO, cV, cZ, c5, de, dr, dH, dK, dO, dV, ev, ez, eD, eH
	cI = m.G0
	b = cI - 144
	m.G0 = b
	cJ = Fn2158(m, l1, l2, b+140)
	a = m.M
	if cJ == 0 {
		goto F
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	e = cK
a:
	m.G0 = b + 144
	return e
F:
	k = 0
	cL = Fn2158(m, l1, 20280032, b+136)
	a = m.M
	if cL < k {
		e = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if cM&16 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	if aD == 0 {
		aE = aA
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, _consts[16]))
	cO = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, cN)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aE = cP
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	m.T0[cQ].(func(*base.Module, int32))(m, g)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT != 0 {
		c = aT
		goto I
	}
v:
	aU = 16998306
	aV = Fn12685(m, aU)
	a = m.M
	if -1 < aV {
		goto J
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, da, 16900328)
	a = m.M
	Y = c9
K:
	if Y == 0 {
		e = k
		goto a
	}
	c = Y
I:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	dc = Fn2158(m, l1, 20281556, b+128)
	a = m.M
	if -1 < dc {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		e = R
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		e = R
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aZ == 0 {
		goto M
	}
	dd = *(*int32)(unsafe.Add(a, _consts[16]))
	de = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, dd)
	a = m.M
M:
	df = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+24)))
	m.T0[dg].(func(*base.Module, int32))(m, c)
	a = m.M
	e = R
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	aF = b + 112
	cR = m.G0
	l = cR - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aF
	aG = l + 12
	Fn2994(m, aG)
	a = m.M
	cS = Fn3065(m, aG, 16970236, aF)
	a = m.M
	if -1 < cS {
		goto N
	}
	Fn2998(m, l+12)
	a = m.M
	h = 0
O:
	m.G0 = l + 48
	if h != 0 {
		goto P
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		e = k
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI != 0 {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aJ == 0 {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, _consts[16]))
	cV = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, F, 1, cU)
	a = m.M
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(F+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+24)))
	m.T0[cX].(func(*base.Module, int32))(m, F)
	a = m.M
	e = k
	goto a
P:
	aK = Fn4353(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		aO = aK
		goto R
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	if aN == 0 {
		goto T
	}
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	cZ = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, h, 1, cY)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+24)))
	m.T0[c1].(func(*base.Module, int32))(m, h)
	a = m.M
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aO = c2
R:
	if aO != 0 {
		goto U
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aP == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if c3 == 0 {
		goto m
	}
U:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aR != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	if aS == 0 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[16]))
	c5 = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, G, 1, c4)
	a = m.M
V:
	c6 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	m.T0[c7].(func(*base.Module, int32))(m, G)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	e = c8
	goto a
N:
	cT = Fn3011(m, l+12)
	a = m.M
	h = cT
	goto O
J:
	aW = 0
	db = Fn3050(m, aU, aV, 1, aW, aW)
	a = m.M
	Y = db
	goto K
L:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	dh = m.G0
	n = dh - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	a0 = n + 12
	Fn2994(m, a0)
	a = m.M
	di = Fn3065(m, a0, 17029396, b)
	a = m.M
	if -1 < di {
		goto X
	}
	Fn2998(m, n+12)
	a = m.M
	a1 = 0
Y:
	m.G0 = n + 48
	d = a1
c:
	if d == 0 {
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	er = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	es = *(*int32)(unsafe.Add(a, _consts[18]))
	C = Fn4143(m, ct, es, d, ep, eq, l2)
	a = m.M
	if C == er {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Fn4107(m, ct, et, C)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cv
	if cv != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[15]))
	if cy == 0 {
		goto Z
	}
	eu = *(*int32)(unsafe.Add(a, _consts[16]))
	ev = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, eu)
	a = m.M
Z:
	ew = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+24)))
	m.T0[ex].(func(*base.Module, int32))(m, d)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, _consts[15]))
	if cB == 0 {
		goto aa
	}
	ey = *(*int32)(unsafe.Add(a, _consts[16]))
	ez = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, D, 1, ey)
	a = m.M
aa:
	eA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+24)))
	m.T0[eB].(func(*base.Module, int32))(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	if cE == 0 {
		goto ab
	}
	eC = *(*int32)(unsafe.Add(a, _consts[16]))
	eD = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, E, 1, eC)
	a = m.M
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(E+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+24)))
	m.T0[eF].(func(*base.Module, int32))(m, E)
	a = m.M
p:
	az = 0
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		e = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		e = az
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	if cH == 0 {
		goto ac
	}
	eG = *(*int32)(unsafe.Add(a, _consts[16]))
	eH = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, eG)
	a = m.M
ac:
	eI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+24)))
	m.T0[eJ].(func(*base.Module, int32))(m, c)
	a = m.M
	e = az
	goto a
W:
	dk = m.G0
	f = dk - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a2 = Fn2158(m, Z, 20291068, f+12)
	a = m.M
	if a2 < 1 {
		i = a2
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = Fn2163(m, dl)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a5
	if a5 != 0 {
		goto x
	}
	Fn2144(m, aa)
	a = m.M
x:
	if a3 < 1 {
		i = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	a6 = Fn2158(m, Z, 20296076, f+8)
	a = m.M
	if a6 < 1 {
		i = a6
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(H+4)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+87))))
	if dn&16 != 0 {
		goto ad
	}
	ab = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		i = ab
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		i = ab
		goto d
	}
	Fn2144(m, H)
	a = m.M
	i = ab
d:
	m.G0 = f + 16
	if i < 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ac = 0
	if a9 == ac {
		ae = ac
		goto q
	}
	ba = Fn4823(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(ba+188)))
	if do != 0 {
		ae = ac
		goto q
	}
	bb = 0
	I = Fn3074(m, a9, bb)
	a = m.M
	if I != 0 {
		goto ae
	}
	T = -1
af:
	if T < 0 {
		goto b
	}
	if T != 0 {
		goto ag
	}
	bM = 1
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dR != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ar == 20198044 {
		goto ai
	}
	bN = 20198044
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if as != 0 {
		goto aj
	}
	at = ar
ak:
	if at != bN {
		goto al
	}
	aw = 1
y:
	if aw == 0 {
		goto e
	}
ai:
	dT = m.G0
	W = dT - 16
	m.G0 = W
	bT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bT == 20198044 {
		goto z
	}
	dU = Fn2627(m, bT, 20198044)
	a = m.M
	if dU != 0 {
		goto z
	}
	dV = Fn4136(m)
	a = m.M
	O = 0
r:
	m.G0 = W + 16
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O != 0 {
		goto e
	}
	bZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[2]))
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d1+88)))
	if b0 == bZ {
		b1 = bZ
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = d2
am:
	d3 = Fn4118(m, b1, d0)
	a = m.M
	if d3 == 0 {
		goto b
	}
	b2 = 0
	b3 = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	if X == b2 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		goto e
	}
	Fn2144(m, X)
	a = m.M
e:
	if bM != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	b6 = b + 96
	d5 = m.G0
	v = d5 - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b6
	b7 = v + 12
	Fn2994(m, b7)
	a = m.M
	d6 = Fn3065(m, b7, 17032117, b6)
	a = m.M
	if -1 < d6 {
		goto ao
	}
	Fn2998(m, v+12)
	a = m.M
	b8 = 0
ap:
	m.G0 = v + 48
	d = b8
	goto c
X:
	dj = Fn3011(m, n+12)
	a = m.M
	a1 = dj
	goto Y
ad:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = H
	i = 1
	goto d
q:
	T = ae
	goto af
ae:
	S = Fn12703(m, I, 47)
	a = m.M
	if S != 0 {
		goto aq
	}
	o = bb
	p = 0
f:
	Fn2365(m, I)
	a = m.M
	Fn2365(m, p)
	a = m.M
	ae = o
	goto q
aq:
	dp = Fn12698(m, S+4, 17112892)
	a = m.M
	if dp != 0 {
		be = S
		goto A
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = bc
	bd = Fn12703(m, I, 47)
	a = m.M
	if bd != 0 {
		be = bd
		goto A
	}
	o = bc
	p = 0
	goto f
A:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	ad = *(*int32)(unsafe.Add(a, uint32(ba+288)))
	if ad == 0 {
		o = bf
		p = 0
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dq != 0 {
		bg = 0
		bh = ad
		goto B
	}
	J = Fn2362(m, 16384)
	a = m.M
	if J != 0 {
		goto ar
	}
	dr = Fn4137(m)
	a = m.M
	o = -1
	p = 0
	goto f
as:
	o = 0
	p = J
	goto f
B:
	dt = Fn12698(m, bh, I)
	a = m.M
	o = base.B2i32(dt == 0)
	p = bg
	goto f
ar:
	ds = Fn5246(m, J, 4096)
	a = m.M
	if ds == 0 {
		goto as
	}
	bg = J
	bh = J
	goto B
ag:
	du = 0
	bi = b + 124
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(dw+3840)))
	if bj != 0 {
		goto at
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	bl = bk
au:
	if bl < 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if U == 0 {
		N = du
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if V == 20213584 {
		q = U
		goto j
	}
	if V == 20214160 {
		q = U
		goto j
	}
	bm = 20213584
	af = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if af != 0 {
		goto av
	}
	ag = V
aw:
	if ag != bm {
		goto ax
	}
	aj = 1
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj != 0 {
		q = bs
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bu = 20214160
	ak = *(*int32)(unsafe.Add(a, uint32(bt+172)))
	if ak != 0 {
		goto ay
	}
	al = bt
az:
	if al != bu {
		goto aA
	}
	ao = 1
D:
	if ao != 0 {
		goto aB
	}
	L = 0
aC:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if t == 0 {
		N = L
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		N = L
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		N = L
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, _consts[15]))
	if bL == 0 {
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, _consts[16]))
	dO = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, t, 1, dN)
	a = m.M
aD:
	dP = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+24)))
	m.T0[dQ].(func(*base.Module, int32))(m, t)
	a = m.M
	N = L
i:
	bM = base.B2i32(N == 0)
	goto ah
at:
	dx = Fn1869(m, bj, 16844485, bi)
	a = m.M
	bl = dx
	goto au
j:
	dB = m.G0
	r = dB - 16
	m.G0 = r
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if ap == 20213584 {
		goto k
	}
	if ap == 20214160 {
		goto k
	}
	dC = Fn2627(m, ap, 20213584)
	a = m.M
	if dC != 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dE = Fn2627(m, dD, 20214160)
	a = m.M
	if dE != 0 {
		goto k
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	j = -1
g:
	m.G0 = r + 16
	if -1 < j {
		L = j
		goto aC
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	if bI == 0 {
		goto aE
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[16]))
	dK = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, K, 1, dJ)
	a = m.M
aE:
	dL = *(*int32)(unsafe.Add(a, uint32(K+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+24)))
	m.T0[dM].(func(*base.Module, int32))(m, K)
	a = m.M
	goto b
s:
	aj = ai
	goto C
av:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if bp < 1 {
		ai = bo
		goto s
	}
	ah = af + 16
	bq = bp
aF:
	dy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dy == bm {
		goto aG
	}
	br = bq + -1
	if br == 0 {
		ai = bo
		goto s
	}
	ah = ah + 4
	bq = br
	goto aF
aH:
	ai = 0
	goto s
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(ag+128)))
	if bn != 0 {
		ag = bn
		goto aw
	}
	goto aH
aG:
	aj = 1
	goto C
aB:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = dA
	goto j
t:
	ao = an
	goto D
ay:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bx < 1 {
		an = bw
		goto t
	}
	am = ak + 16
	by = bx
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if dz == bu {
		goto aJ
	}
	bz = by + -1
	if bz == 0 {
		an = bw
		goto t
	}
	am = am + 4
	by = bz
	goto aI
aK:
	an = 0
	goto t
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if bv != 0 {
		al = bv
		goto az
	}
	goto aK
aJ:
	ao = 1
	goto D
k:
	dF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dF != 20225472 {
		goto aL
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bA != -1 {
		bF = bA
		goto E
	}
aL:
	bB = Fn2165(m, c)
	a = m.M
	if bB != -1 {
		bF = bB
		goto E
	}
	s = Fn4125(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bC = *(*int32)(unsafe.Add(a, _consts[19]))
	if dG == bC {
		goto aM
	}
	Fn4105(m, s)
	a = m.M
	j = -1
	goto g
E:
	dI = Fn2442(m, q, c, bF, r+12)
	a = m.M
	j = dI
	goto g
aM:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	dH = Fn4103(m, bC, 17037031, r)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		j = -1
		goto g
	}
	aq = -1
	bE = bD + aq
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		j = aq
		goto g
	}
	Fn2144(m, s)
	a = m.M
	j = aq
	goto g
u:
	aw = av
	goto y
aj:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if bQ < 1 {
		av = bP
		goto u
	}
	au = as + 16
	bR = bQ
aN:
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if dS == bN {
		goto aO
	}
	bS = bR + -1
	if bS == 0 {
		av = bP
		goto u
	}
	au = au + 4
	bR = bS
	goto aN
aP:
	av = 0
	goto u
al:
	bO = *(*int32)(unsafe.Add(a, uint32(at+128)))
	if bO != 0 {
		at = bO
		goto ak
	}
	goto aP
aO:
	aw = 1
	goto y
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bU == 0 {
		goto h
	}
	bV = 0
	bW = Fn1799(m, bU, 20278152, W+12)
	a = m.M
	if bW < bV {
		O = bV
		goto r
	}
	if bW == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(u+4)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+87))))
	if dX&16 != 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dZ, 16901276)
	a = m.M
	O = dY
	goto r
aQ:
	if u != 20198636 {
		O = u
		goto r
	}
	goto h
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	d8 = m.G0
	P = d8 - 16
	m.G0 = P
	if b9 != 0 {
		goto aR
	}
	w = 0
l:
	m.G0 = P + 16
	if w < 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto aS
	}
	if T == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	cd = b + 80
	ea = m.G0
	x = ea - 48
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cd
	ce = x + 12
	Fn2994(m, ce)
	a = m.M
	eb = Fn3065(m, ce, 17024163, cd)
	a = m.M
	if -1 < eb {
		goto aU
	}
	Fn2998(m, x+12)
	a = m.M
	cf = 0
aV:
	m.G0 = x + 48
	d = cf
	goto c
ao:
	d7 = Fn3011(m, v+12)
	a = m.M
	b8 = d7
	goto ap
aR:
	ca = Fn2158(m, b9, 20282980, P+12)
	a = m.M
	if ca < 1 {
		w = ca
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ax = Fn2163(m, d9)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cb {
		w = ax
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc
	if cc != 0 {
		w = ax
		goto l
	}
	Fn2144(m, ay)
	a = m.M
	w = ax
	goto l
aS:
	if Q == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	cn = b + 32
	ej = m.G0
	A = ej - 48
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cn
	co = A + 12
	Fn2994(m, co)
	a = m.M
	ek = Fn3065(m, co, 17037069, cn)
	a = m.M
	if -1 < ek {
		goto aX
	}
	Fn2998(m, A+12)
	a = m.M
	cp = 0
aY:
	m.G0 = A + 48
	d = cp
	goto c
aT:
	if Q == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	cg = b + 64
	ed = m.G0
	y = ed - 48
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cg
	ch = y + 12
	Fn2994(m, ch)
	a = m.M
	ee = Fn3065(m, ch, 17037104, cg)
	a = m.M
	if -1 < ee {
		goto a0
	}
	Fn2998(m, y+12)
	a = m.M
	ci = 0
a1:
	m.G0 = y + 48
	d = ci
	goto c
aU:
	ec = Fn3011(m, x+12)
	a = m.M
	cf = ec
	goto aV
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	cj = 48
	ck = b + cj
	eg = m.G0
	z = eg - cj
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ck
	cl = z + 12
	Fn2994(m, cl)
	a = m.M
	eh = Fn3065(m, cl, 17023782, ck)
	a = m.M
	if -1 < eh {
		goto a2
	}
	Fn2998(m, z+12)
	a = m.M
	cm = 0
a3:
	m.G0 = z + 48
	d = cm
	goto c
a0:
	ef = Fn3011(m, y+12)
	a = m.M
	ci = ef
	goto a1
a2:
	ei = Fn3011(m, z+12)
	a = m.M
	cm = ei
	goto a3
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	cq = b + 16
	em = m.G0
	B = em - 48
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cq
	cr = B + 12
	Fn2994(m, cr)
	a = m.M
	en = Fn3065(m, cr, 17029396, cq)
	a = m.M
	if -1 < en {
		goto a4
	}
	Fn2998(m, B+12)
	a = m.M
	cs = 0
a5:
	m.G0 = B + 48
	d = cs
	goto c
aX:
	el = Fn3011(m, A+12)
	a = m.M
	cp = el
	goto aY
a4:
	eo = Fn3011(m, B+12)
	a = m.M
	cs = eo
	goto a5
}
func Fn3809(m *base.Module, l0 int32) int32 {
	a := m.M
	var cB, cC, b, U, A, V, W, aB, aC, aD, X, aE, cD, aF, Y, Z int32
	var cE, cF, cG, aG, aH, aI, aa, aJ, ab, B, cH, k, g, cI, cJ, cK int32
	var cL, cM, cN, aK, p, aL, aM, ac, C, ad, aN, aO, ae, af, aP, aQ int32
	var aR, ag, aS, aT, q, c, cO, cP, aU, aV, D, aW, aX, aY, e, l int32
	var ah, ai, E, aj, aZ, a0, ak, a1, a2, a3, a4, a5, a6, a7, a8, al int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, am, bj, bk, bl, bm, bn int32
	var bo, bp, bq, an, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, F int32
	var bC, G, bD, H, I, bE, J, bF, ao, bG, bH, bI, K, bJ, ap, bK int32
	var r, bL, s, bM, bN, bO, L, cQ, bP, aq, bQ, t, bR, u, bS, bT int32
	var bU, bV, bW, bX, bY, N, bZ, O, b0, P, Q, b1, R, b2, ar, b3 int32
	var x, b4, S, b5, d, b6, cR, cS, cT, j, cU, b7, b8, cV, cW, h int32
	var as, b9, ca, cb, cc, cd, cX, ce, cf, cg, at, y, n, z, au, ch int32
	var cY, ci, cZ, cj, c0, ck, c1, cl, c2, cm, c3, i, c4, cn, v, av int32
	var aw, co, ax, ay, cp, cq, c5, cr, c6, cs, ct, cu, cv, cw, az, c7 int32
	var f, T, c8, c9, da, w, aA, cx, cy, cz, cA, o int32
	_, _, _ = cG, cJ, cN
	cB = 0
	cC = m.G0
	b = cC - 48
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	if U == A {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if V != 0 {
		goto t
	}
	W = U
u:
	if W != A {
		goto v
	}
	Z = 1
p:
	if Z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[19]))
	cG = Fn4103(m, cF, 16897213, b+16)
	a = m.M
	o = cE
b:
	m.G0 = b + 48
	return o
o:
	aG = b + 44
	aH = 40
	aI = b + aH
	aa = b + 36
	aJ = 32
	ab = b + aJ
	B = b + 28
	cH = m.G0
	k = cH - aJ
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if g != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16801820
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	cJ = Fn4103(m, cI, 16797031, k)
	a = m.M
	q = -1
c:
	m.G0 = k + 32
	if q < 0 {
		o = cB
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 214748364 < cO {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = cP
y:
	if e <= c {
		d = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ai = ah & 32
	if ah&64 != 0 {
		goto z
	}
	E = 28
A:
	aj = l + E
	switch int32(uint32(ah)>>2)&7 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if ai == 0 {
		goto D
	}
	bJ = 0
	ap = l + (E + c<<2)
	bK = e - c
E:
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(r) < 10 {
		s = 4
		goto d
	}
	if 100 <= uint32(r) {
		goto F
	}
	s = 5
d:
	bM = s + bJ
	bN = bK + -1
	if bN != 0 {
		bJ = bM
		ap = ap + 4
		bK = bN
		goto E
	}
	d = bM
a:
	if d != 0 {
		goto G
	}
	h = 20275416
g:
	if h != 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b9 {
		o = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ca
	cb = 0
	if ca != 0 {
		o = cb
		goto b
	}
	cz = as
	cA = cb
I:
	Fn2144(m, cz)
	a = m.M
	o = cA
	goto b
i:
	Z = Y
	goto p
t:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if aD < 1 {
		Y = aC
		goto i
	}
	X = V + 16
	aE = aD
J:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if cD == A {
		goto K
	}
	aF = aE + -1
	if aF == 0 {
		Y = aC
		goto i
	}
	X = X + 4
	aE = aF
	goto J
L:
	Y = base.B2i32(A == 20217688)
	goto i
v:
	aB = *(*int32)(unsafe.Add(a, uint32(W+128)))
	if aB != 0 {
		W = aB
		goto u
	}
	goto L
K:
	Z = 1
	goto p
w:
	cK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+84)))
	if cL&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16902900
		cM = *(*int32)(unsafe.Add(a, _consts[19]))
		cN = Fn4103(m, cM, 16859100, k+16)
		a = m.M
		q = -1
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
M:
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = p
N:
	if aa|B == 0 {
		ad = -1
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aM = 0
	if aM < aL {
		goto O
	}
	ac = aM
P:
	if ac < p {
		goto Q
	}
	C = p - base.B2i32(p != 0)
R:
	if aa == 0 {
		ad = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	ad = C
q:
	if ab|B == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aO = 1
	if aO < aN {
		goto S
	}
	ae = aO
T:
	if ae < p {
		goto U
	}
	af = p
V:
	if ab == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = af
W:
	if B == 0 {
		goto r
	}
	aP = af - ad
	aQ = 0
	if aQ < aP {
		goto X
	}
	aR = aQ
Y:
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
r:
	if aG == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	q = 0
	goto c
O:
	ac = aL
	goto P
Q:
	C = ac
	goto R
S:
	ae = aN
	goto T
U:
	af = ae
	goto V
X:
	aR = aP
	goto Y
Z:
	ag = 0
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		q = ag
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		q = ag
		goto c
	}
	Fn2144(m, g)
	a = m.M
	q = ag
	goto c
x:
	aU = c + 214748364
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aU < aV {
		goto aa
	}
	D = aV
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	aW = D - c
	aX = 0
	if aX < aW {
		goto ac
	}
	aY = aX
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	e = D
	goto y
aa:
	D = aU
	goto ab
ac:
	aY = aW
	goto ad
z:
	E = 20
	goto A
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if e == c+1 {
		x = 0
		b4 = c
		goto af
	}
	bV = e - c
	bW = 1
	bX = 0
	bY = c
	N = bU + c<<(uint(bW)%32)
	bZ = bV & -2
ag:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32(O) < 10 {
		P = 4
		goto j
	}
	if 100 <= uint32(O) {
		goto ah
	}
	P = 5
j:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(N+2))))
	if 10 <= uint32(Q) {
		goto ai
	}
	R = 4
k:
	b2 = bY + 2
	ar = R + (P + bX)
	b3 = bZ + -2
	if b3 != 0 {
		bX = ar
		bY = b2
		N = N + 4
		bZ = b3
		goto ag
	}
	if bV&bW == 0 {
		d = ar
		goto a
	}
	x = ar
	b4 = b2
af:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bU+b4<<1))))
	if 10 <= uint32(S) {
		goto aj
	}
	d = 4 + x
	goto a
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bP = 0
	aq = cQ + c<<2
	bQ = e - c
ak:
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(t) < 10 {
		u = 4
		goto e
	}
	if 100 <= uint32(t) {
		goto al
	}
	u = 5
e:
	bS = u + bP
	bT = bQ + -1
	if bT != 0 {
		bP = bS
		aq = aq + 4
		bQ = bT
		goto ak
	}
	d = bS
	goto a
h:
	d = L + bH
	goto a
am:
	if 100 <= uint32(K) {
		goto an
	}
	L = 5
	goto h
C:
	if ai == 0 {
		goto ae
	}
	if e == c+1 {
		bH = 0
		bI = c
		goto ao
	}
	by = e - c
	bz = 1
	bA = 0
	bB = c
	F = l + (E + c<<(uint(bz)%32))
	bC = by & -2
ap:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(G) < 10 {
		H = 4
		goto l
	}
	if 100 <= uint32(G) {
		goto aq
	}
	H = 5
l:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	if 10 <= uint32(I) {
		goto ar
	}
	J = 4
m:
	bF = bB + 2
	ao = J + (H + bA)
	bG = bC + -2
	if bG != 0 {
		bA = ao
		bB = bF
		F = F + 4
		bC = bG
		goto ap
	}
	if by&bz == 0 {
		d = ao
		goto a
	}
	bH = ao
	bI = bF
ao:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aj+bI<<1))))
	if 10 <= uint32(K) {
		goto am
	}
	L = 4
	goto h
B:
	if ai == 0 {
		goto as
	}
	if e == c+1 {
		bb = 0
		bc = c
		goto at
	}
	aZ = e - c
	a0 = 0
	ak = c
	a1 = aZ & -2
au:
	a2 = aj + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	if uint32(a3) < 100 {
		goto av
	}
	a4 = 6
aw:
	if uint32(a3) < 10 {
		goto ax
	}
	a5 = a4
ay:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32(a6) < 100 {
		goto az
	}
	a7 = 6
aA:
	if uint32(a6) < 10 {
		goto aB
	}
	a8 = a7
aC:
	al = a5 + (a8 + a0)
	a9 = ak + 2
	ba = a1 + -2
	if ba != 0 {
		a0 = al
		ak = a9
		a1 = ba
		goto au
	}
	if aZ&1 == 0 {
		d = al
		goto a
	}
	bb = al
	bc = a9
at:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj+bc))))
	if uint32(bd) < 100 {
		goto aD
	}
	be = 6
aE:
	if uint32(bd) < 10 {
		goto aF
	}
	bf = be
aG:
	d = bf + bb
	goto a
as:
	bg = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if e == c+1 {
		bt = 0
		bu = c
		goto aH
	}
	bh = e - c
	bi = 0
	am = c
	bj = bh & -2
aI:
	bk = bg + am
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if uint32(bl) < 100 {
		goto aJ
	}
	bm = 6
aK:
	if uint32(bl) < 10 {
		goto aL
	}
	bn = bm
aM:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if uint32(bo) < 100 {
		goto aN
	}
	bp = 6
aO:
	if uint32(bo) < 10 {
		goto aP
	}
	bq = bp
aQ:
	an = bn + (bq + bi)
	br = am + 2
	bs = bj + -2
	if bs != 0 {
		bi = an
		am = br
		bj = bs
		goto aI
	}
	if bh&1 == 0 {
		d = an
		goto a
	}
	bt = an
	bu = br
aH:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bu))))
	if uint32(bv) < 100 {
		goto aR
	}
	bw = 6
aS:
	if uint32(bv) < 10 {
		goto aT
	}
	bx = bw
aU:
	d = bx + bt
	goto a
av:
	a4 = 5
	goto aw
ax:
	a5 = 4
	goto ay
az:
	a7 = 5
	goto aA
aB:
	a8 = 4
	goto aC
aD:
	be = 5
	goto aE
aF:
	bf = 4
	goto aG
aJ:
	bm = 5
	goto aK
aL:
	bn = 4
	goto aM
aN:
	bp = 5
	goto aO
aP:
	bq = 4
	goto aQ
aR:
	bw = 5
	goto aS
aT:
	bx = 4
	goto aU
aq:
	if !(1000 <= uint32(G)) {
		H = 6
		goto l
	}
	if uint32(G) < 10000 {
		goto aV
	}
	bD = 8
aW:
	H = bD
	goto l
aV:
	bD = 7
	goto aW
ar:
	if !(100 <= uint32(I)) {
		J = 5
		goto m
	}
	if !(1000 <= uint32(I)) {
		J = 6
		goto m
	}
	if uint32(I) < 10000 {
		goto aX
	}
	bE = 8
aY:
	J = bE
	goto m
aX:
	bE = 7
	goto aY
F:
	if !(1000 <= uint32(r)) {
		s = 6
		goto d
	}
	if !(10000 <= uint32(r)) {
		s = 7
		goto d
	}
	if !(100000 <= uint32(r)) {
		s = 8
		goto d
	}
	if uint32(r) < 1000000 {
		goto aZ
	}
	bL = 10
a0:
	s = bL
	goto d
aZ:
	bL = 9
	goto a0
an:
	if !(1000 <= uint32(K)) {
		L = 6
		goto h
	}
	if uint32(K) < 10000 {
		goto a1
	}
	bO = 8
a2:
	L = bO
	goto h
a1:
	bO = 7
	goto a2
al:
	if !(1000 <= uint32(t)) {
		u = 6
		goto e
	}
	if !(10000 <= uint32(t)) {
		u = 7
		goto e
	}
	if !(100000 <= uint32(t)) {
		u = 8
		goto e
	}
	if uint32(t) < 1000000 {
		goto a3
	}
	bR = 10
a4:
	u = bR
	goto e
a3:
	bR = 9
	goto a4
ah:
	if !(1000 <= uint32(O)) {
		P = 6
		goto j
	}
	if uint32(O) < 10000 {
		goto a5
	}
	b0 = 8
a6:
	P = b0
	goto j
a5:
	b0 = 7
	goto a6
ai:
	if !(100 <= uint32(Q)) {
		R = 5
		goto k
	}
	if !(1000 <= uint32(Q)) {
		R = 6
		goto k
	}
	if uint32(Q) < 10000 {
		goto a7
	}
	b1 = 8
a8:
	R = b1
	goto k
a7:
	b1 = 7
	goto a8
aj:
	if !(100 <= uint32(S)) {
		d = 5 + x
		goto a
	}
	if !(1000 <= uint32(S)) {
		d = 6 + x
		goto a
	}
	if uint32(S) < 10000 {
		goto a9
	}
	b5 = 8
ba:
	d = b5 + x
	goto a
a9:
	b5 = 7
	goto ba
H:
	cc = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if cc&32 == 0 {
		goto bb
	}
	if cc&64 != 0 {
		goto bc
	}
	cd = 28
bd:
	ce = h + cd
be:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cg <= cf {
		cv = cg
		goto bf
	}
	at = ce
	y = cf
bg:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(n+16)))
	au = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	if au == 0 {
		goto bj
	}
	if z&64 != 0 {
		goto bk
	}
	cl = 28
bl:
	cm = n + cl
bm:
	c3 = *(*int32)(unsafe.Add(a, uint32(cm+y<<2)))
	i = c3
s:
	c4 = 8998
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(c4)
	if 10 <= uint32(i) {
		goto bn
	}
	v = 1
f:
	av = at + 2
	aw = av + v
	co = aw + -1
	if uint32(co) < uint32(av) {
		goto bo
	}
	ax = i
	ay = co
bp:
	cp = 10
	cq = base.I32_div_u_s(ax, cp)
	c5 = ax - cq*cp | 48
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c5)
	cr = ay + -1
	if uint32(av) <= uint32(cr) {
		ax = cq
		ay = cr
		goto bp
	}
bo:
	c6 = 59
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(c6)
	cs = 1
	ct = y + cs
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ct < cu {
		at = aw + cs
		y = ct
		goto bg
	}
	cv = cu
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	cw = 17030149
	az = 0
	c7 = m.G0
	f = c7 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cw
	T = Fn4648(m, cw, az)
	a = m.M
	if T < az {
		w = az
		goto n
	}
	if T != 0 {
		goto bq
	}
	w = 20198636
n:
	m.G0 = f + 16
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		o = w
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		o = w
		goto b
	}
	cz = aA
	cA = w
	goto I
G:
	b6 = 1
	if !(-1 < d) {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, cS, 16786371)
		a = m.M
		h = cR
		goto g
	}
	if !(uint32(d) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(b6))%32)))) {
		cT = Fn4137(m)
		a = m.M
		h = cT
		goto g
	}
	j = Fn2372(m, 20+b6*(d+1))
	a = m.M
	if j == 0 {
		cU = Fn4137(m)
		a = m.M
		h = cU
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20225472
	b7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < b7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = b7 + 1
br:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	b8 = j + 16
	cV = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = cV&-256 | 4 | 64 | 32
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(j+20+d))) = uint8(cW)
	h = j
	goto g
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ce = cX
	goto be
bc:
	cd = 20
	goto bd
bi:
	if au == 0 {
		goto bs
	}
	if z&64 != 0 {
		goto bt
	}
	cj = 28
bu:
	ck = n + cj
bv:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ck+y<<1))))
	i = c1
	goto s
bh:
	if au == 0 {
		goto bw
	}
	if z&64 != 0 {
		goto bx
	}
	ch = 28
by:
	ci = n + ch
bz:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ci+y))))
	i = cZ
	goto s
bw:
	cY = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ci = cY
	goto bz
bx:
	ch = 20
	goto by
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ck = c0
	goto bv
bt:
	cj = 20
	goto bu
bj:
	c2 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	cm = c2
	goto bm
bk:
	cl = 20
	goto bl
bn:
	if !(100 <= uint32(i)) {
		v = 2
		goto f
	}
	if !(1000 <= uint32(i)) {
		v = 3
		goto f
	}
	if !(10000 <= uint32(i)) {
		v = 4
		goto f
	}
	if !(100000 <= uint32(i)) {
		v = 5
		goto f
	}
	if uint32(i) < 1000000 {
		goto bA
	}
	cn = 7
bB:
	v = cn
	goto f
bA:
	cn = 6
	goto bB
bq:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c8
	if T == 1 {
		c9 = Fn4649(m, f+8, f+4)
		a = m.M
		w = c9
		goto n
	}
	da = Fn4650(m, f+8, f+4, 0, T)
	a = m.M
	w = da
	goto n
}
func Fn4649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gR, v, gS, h, gT, aq, cg, ch, ar, q, B, bd, gU, C, D, be int32
	var ci, cj, E, ck, r, bf, bg, cl, cm, cn, co, cp, bh, cq, cr, cs int32
	var ct, cu, cv, gV, cw, cx, bi, cy, cz, cA, bj, F, cB, cC, cD, as int32
	var s, G, bk, gW, H, I, bl, cE, cF, g, cG, at, au, gX, gY, cH int32
	var i, cI, cJ, cK, gZ, cL, cM, cN, cO, cP, bm, cQ, g0, cR, g1, j int32
	var bn, bo, cS, av, aw, J, cT, bp, g2, cU, cV, cW, g3, ax, cX, cY int32
	var cZ, c0, c1, bq, c2, c3, c4, c5, c6, c7, g4, br, c8, c9, da, db int32
	var g5, dc, dd, de, bs, df, dg, dh, di, dj, g6, g7, bt, dk, dl, dm int32
	var dn, do, K, dp, dq, dr, ay, t, L, bu, g8, N, O, bv, ds, dt int32
	var d, g9, ha, P, du, bw, hb, dv, dw, dx, hc, az, dy, dz, dA, dB int32
	var dC, bx, dD, dE, dF, dG, dH, dI, hd, by, dJ, dK, he, aA, aB, hf int32
	var hg, dL, u, dM, dN, dO, dP, dQ, bz, dR, hh, dS, hi, e, aC, l int32
	var aD, Q, dT, bA, hj, dU, dV, dW, hk, aE, dX, dY, dZ, d0, d1, bB int32
	var d2, d3, d4, d5, d6, d7, hl, bC, d8, d9, bD, ea, eb, k, bE, hm int32
	var hn, ho, ec, ed, hp, bF, aF, R, ee, bG, hq, ef, eg, eh, hr, aG int32
	var ei, ej, ek, el, em, bH, en, eo, ep, eq, er, es, hs, bI, et, eu int32
	var ev, ew, ex, ey, bJ, ez, eA, eB, eC, eD, eE, eF, eG, bK, eH, eI int32
	var eJ, eK, eL, ht, hu, bL, eM, eN, eO, eP, eQ, eR, hv, hw, eS, hx int32
	var hy, eT, ab, hz, aH, aI, hA, hB, ac, hC, eU, aJ, eV, S, hD, eW int32
	var bM, bN, eX, ad, eY, hE, hF, eZ, ae, hG, aK, aL, hH, hI, af, hJ int32
	var e0, aM, e1, T, hK, e2, bO, bP, e3, ag, hL, e4, hM, aN, aO, hN int32
	var hO, ah, hP, e5, aP, bQ, e6, e7, bR, aQ, bS, ai, hQ, e8, hR, aR int32
	var aS, hS, hT, aj, hU, e9, aT, fa, fb, bT, bU, ak, fc, aU, fd, hV int32
	var fe, ff, fg, fh, hW, fi, hX, aV, bV, hY, hZ, aW, h0, fj, al, fk int32
	var fl, fm, fn, h1, aX, bW, h2, h3, aY, h4, fo, U, fp, fq, h5, aZ int32
	var fr, h6, w, fs, h7, ft, a0, fu, bX, fv, n, h8, h9, fw, o, am int32
	var fx, ia, fy, ib, x, fz, ic, fA, fB, f, fC, id, fD, fE, fF, fG int32
	var fH, c, fI, ie, fJ, fK, fL, fM, ig, a1, y, ih, ii, ij, ik, il int32
	var fN, bY, im, fO, in, fP, io, ip, iq, ir, V, fQ, bZ, is, fR, fS int32
	var fT, it, a2, fU, fV, fW, fX, fY, b0, fZ, f0, f1, f2, f3, f4, iu int32
	var b1, f5, f6, W, f7, b2, iv, f8, f9, ga, iw, a3, gb, gc, gd, ge int32
	var gf, b3, gg, gh, gi, gj, gk, gl, ix, b4, gm, gn, iy, a4, iz, a5 int32
	var iA, gp, a6, iB, b5, X, gq, gr, gs, gt, b6, gu, gv, gw, b7, gx int32
	var gy, iC, an, b8, iD, iE, p, iF, iG, iH, iI, iJ, z, gz, iK, gA int32
	var ao, b9, Y, iL, a7, iM, a8, iN, gB, a9, iO, ca, Z, gC, gD, gE int32
	var gF, cb, gG, gH, gI, cc, gJ, gK, iP, ap, cd, iQ, iR, ba, iS, iT int32
	var gL, iU, iV, iW, bb, bc, iX, gM, iY, b int32
	var A, gN, gO, ce, gP, aa, cf, gQ, iZ, i0, i1, i2 int64
	var i3 float64
	_, _, _, _, _, _ = hC, hD, hJ, hK, hP, hU
	gR = m.G0
	v = gR - 32
	m.G0 = v
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = gS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	switch gT + -9 {
	case 0, 23, 35, 49:
		goto aG
	default:
	case 31:
		goto aH
	case 57, 89, 95, 96:
		goto aI
	case 58:
		goto aJ
	case 59:
		goto aK
	case 63:
		goto aL
	case 64:
		goto aM
	case 66:
		goto aN
	case 67:
		goto aO
	case 69, 70, 74:
		goto aP
	case 76, 106, 113:
		goto aQ
	case 82:
		goto aR
	case 90:
		goto aS
	case 91, 93:
		goto aT
	case 98:
		goto aU
	case 99, 101:
		goto aV
	case 103:
		goto aW
	case 108:
		goto aX
	case 112:
		goto aY
	case 114:
		goto aZ
	}
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ir, 16912270)
	a = m.M
	b = iq
a:
	m.G0 = v + 32
	return b
E:
	iY = Fn3047(m, aU, gM)
	a = m.M
	b = iY
	goto a
F:
	bc = 0
a0:
	iX = *(*int32)(unsafe.Add(a, uint32(aU+bc)))
	if iX != 0 {
		bc = bc + 4
		goto a0
	}
	gM = (bc + 0) >> 2
	goto E
G:
	if -1 < ba {
		goto a1
	}
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, iT, 16907809)
	a = m.M
	bb = iS
m:
	b = bb
	goto a
H:
	if f&3 == 0 {
		Z = f
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iL != 0 {
		goto a2
	}
	cd = f - f
a3:
	if -1 < cd {
		ba = cd
		goto G
	}
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, iR, 16902094)
	a = m.M
	b = iQ
	goto a
I:
	if -1 < p {
		goto a4
	}
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, iG, 16907759)
	a = m.M
	Y = iF
d:
	b = Y
	goto a
J:
	if c&3 == 0 {
		X = c
		goto e
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iy != 0 {
		goto a5
	}
	b8 = c - c
a6:
	if -1 < b8 {
		p = b8
		goto I
	}
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, iE, 16841195)
	a = m.M
	b = iD
	goto a
a7:
	W = Fn2567(m, d)
	a = m.M
	if d < 1 {
		goto K
	}
	if W == 0 {
		goto a8
	}
	f7 = d
	b2 = W + 16
a9:
	iv = Fn4125(m)
	a = m.M
	f8 = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, iv)
	a = m.M
	if f8 == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = f8
ba:
	f9 = f7 + -1
	if f9 != 0 {
		f7 = f9
		b2 = b2 + 4
		goto a9
	}
K:
	if W == 0 {
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ge {
		goto n
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gf
	if gf != 0 {
		goto n
	}
	Fn2144(m, W)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	gh = 125
	if gg == gh {
		gn = b3
		goto L
	}
	gi = b3
	gj = gg
bb:
	gk = gj & 255
	gl = gk + -32
	if 26 < uint32(gl) {
		goto bc
	}
	if int32(1)<<(uint(gl)%32)&67112961 != 0 {
		goto M
	}
bc:
	if gk == 9 {
		goto M
	}
	ix = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ix, 16802958)
	a = m.M
bd:
	b = K
	goto a
be:
	V = Fn2567(m, g)
	a = m.M
	if g < 1 {
		goto N
	}
	if V == 0 {
		goto bf
	}
	fQ = g
	bZ = V + 16
bg:
	is = Fn4125(m)
	a = m.M
	fR = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, is)
	a = m.M
	if fR == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fR
bh:
	fS = fQ + -1
	if fS != 0 {
		fQ = fS
		bZ = bZ + 4
		goto bg
	}
N:
	if V == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fY
	if fY != 0 {
		goto o
	}
	Fn2144(m, V)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	f0 = 93
	if fZ == f0 {
		f6 = b0
		goto O
	}
	f1 = b0
	f2 = fZ
bi:
	f3 = f2 & 255
	f4 = f3 + -32
	if 26 < uint32(f4) {
		goto bj
	}
	if int32(1)<<(uint(f4)%32)&67112961 != 0 {
		goto P
	}
bj:
	if f3 == 9 {
		goto P
	}
	iu = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, iu, 16802958)
	a = m.M
bk:
	b = F
	goto a
aP:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1 + 4
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ig != 38 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1 + 8
	ih = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii + 1
	ij = m.T0[y].(func(*base.Module, int32) int32)(m, ih)
	a = m.M
	b = ij
	goto a
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fH + 4
	c = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if ie != 35 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fI + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fJ + 4
	if c == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if -1 < fK {
		p = fK
		goto I
	}
	goto J
aQ:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fB + 4
	f = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if id != 35 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fC + 1
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fD + 4
	if f == 0 {
		goto R
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if -1 < fE {
		ba = fE
		goto G
	}
	goto H
aW:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fz + 4
	ic = *(*int32)(unsafe.Add(a, uint32(fz)))
	if ic != 0 {
		goto bo
	}
	fA = 20150632
bp:
	b = fA
	goto a
aJ:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fv + 4
	n = *(*int32)(unsafe.Add(a, uint32(fv)))
	if uint32(n) < 1114112 {
		goto bq
	}
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, h9, 17038727)
	a = m.M
	x = h8
b:
	b = x
	goto a
aS:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fq + 4
	h5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*uint8)(unsafe.Add(a, uint32(v)+31)) = uint8(h5)
	aZ = v + 31
	fr = 1
	if aZ == 0 {
		goto br
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bX = h6*24 + 20268852
S:
	b = bX
	goto a
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fl + 4
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	iZ = *(*int64)(unsafe.Add(a, uint32(fm)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(fm)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = i0
	fn = v + 8
	h1 = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	if bW == h1 {
		goto bs
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23]))) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24]))) = h3 + -1
	U = bW
T:
	Fn2197(m, U)
	a = m.M
	i1 = *(*int64)(unsafe.Add(a, uint32(fn)+8))
	*(*int64)(unsafe.Add(a, uint32(U+16))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(fn)))
	*(*int64)(unsafe.Add(a, uint32(U+8))) = i2
	fp = U
bt:
	b = fp
	goto a
aT:
	hW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fi = (hW + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l1))) = fi + 8
	i3 = *(*float64)(unsafe.Add(a, uint32(fi)))
	hX = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
	if bV == hX {
		goto bu
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25]))) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26]))) = hZ + -1
	al = bV
U:
	Fn2197(m, al)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al+8))) = i3
	fk = al
bv:
	b = fk
	goto a
aX:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fc + 4
	aU = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if hV != 35 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fd + 1
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fe + 4
	if aU == 0 {
		goto V
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if -1 < ff {
		gM = ff
		goto E
	}
	goto F
aN:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e8 = (hQ + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l1))) = e8 + 8
	aa = *(*int64)(unsafe.Add(a, uint32(e8)))
	if 1024 < uint64(aa) {
		goto bx
	}
	ak = base.I32_wrap_i64(aa)<<4 + 20252432
h:
	b = ak
	goto a
aO:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = (hL + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l1))) = e4 + 8
	A = *(*int64)(unsafe.Add(a, uint32(e4)))
	if 1029 < uint64(A+5) {
		goto by
	}
	ai = base.I32_wrap_i64(A)<<4 + 20252432
i:
	b = ai
	goto a
aU:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eZ + 4
	ae = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1024 < uint32(ae) {
		goto bz
	}
	ag = ae<<4 + 20252432
j:
	b = ag
	goto a
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eY + 4
	hE = *(*int32)(unsafe.Add(a, uint32(eY)))
	hF = Fn1648(m, hE)
	a = m.M
	b = hF
	goto a
aM:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eT + 4
	ab = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1024 < uint32(ab) {
		goto bA
	}
	ad = ab<<4 + 20252432
k:
	b = ad
	goto a
aL:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eS + 4
	hx = *(*int32)(unsafe.Add(a, uint32(eS)))
	hy = Fn1648(m, hx)
	a = m.M
	b = hy
	goto a
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = eR + 4
	hv = *(*int32)(unsafe.Add(a, uint32(eR)))
	hw = Fn1648(m, hv)
	a = m.M
	b = hw
	goto a
aZ:
	K = 0
	dp = 125
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dq == dp {
		dt = K
		goto bB
	}
	dr = 0
	ay = h + 1
	t = dr
	L = dr
	bu = dq
W:
	switch bu & 255 {
	case 0:
		goto bC
	default:
	case 9, 32, 35, 38, 44, 58:
		N = t
		O = L
		goto p
	case 40, 91, 123:
		goto bD
	case 41, 93, 125:
		goto bE
	}
	N = t
	O = L + base.B2i32(t == 0)
p:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ds = ay + 1
	if 0 < N {
		ay = ds
		t = N
		L = O
		bu = bv
		goto W
	}
	if bv&255 != dp {
		ay = ds
		t = N
		L = O
		bu = bv
		goto W
	}
	dt = O
bB:
	d = dt
bF:
	if d < 0 {
		b = K
		goto a
	}
	if d&1 == 0 {
		goto bG
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ha, 16802833)
	a = m.M
	P = Fn2567(m, d)
	a = m.M
	if d < 1 {
		goto X
	}
	if P == 0 {
		goto bH
	}
	du = d
	bw = P + 16
bI:
	hb = Fn4125(m)
	a = m.M
	dv = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, hb)
	a = m.M
	if dv == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dv
bJ:
	dw = du + -1
	if dw != 0 {
		du = dw
		bw = bw + 4
		goto bI
	}
X:
	if P == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dC
	if dC != 0 {
		goto q
	}
	Fn2144(m, P)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dE = 125
	if dD == dE {
		dK = bx
		goto Y
	}
	dF = bx
	dG = dD
bK:
	dH = dG & 255
	dI = dH + -32
	if 26 < uint32(dI) {
		goto bL
	}
	if int32(1)<<(uint(dI)%32)&67112961 != 0 {
		goto Z
	}
bL:
	if dH == 9 {
		goto Z
	}
	hd = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, hd, 16802958)
	a = m.M
bM:
	b = g9
	goto a
aR:
	F = 0
	cB = 93
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cC == cB {
		cF = F
		goto bN
	}
	cD = 0
	as = h + 1
	s = cD
	G = cD
	bk = cC
aa:
	switch bk & 255 {
	case 0:
		goto bO
	default:
	case 9, 32, 35, 38, 44, 58:
		H = s
		I = G
		goto r
	case 40, 91, 123:
		goto bP
	case 41, 93, 125:
		goto bQ
	}
	H = s
	I = G + base.B2i32(s == 0)
r:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cE = as + 1
	if 0 < H {
		as = cE
		s = H
		G = I
		bk = bl
		goto aa
	}
	if bl&255 != cB {
		as = cE
		s = H
		G = I
		bk = bl
		goto aa
	}
	cF = I
bN:
	g = cF
bR:
	if g < 0 {
		b = F
		goto a
	}
	if -1 < g {
		goto bS
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	j = 0
ab:
	if j == 0 {
		goto be
	}
	if g == 0 {
		goto ac
	}
	bn = 0
	bo = 1 - g
bT:
	cS = Fn4649(m, l0, l1)
	a = m.M
	if cS != 0 {
		goto bU
	}
	av = 0
	aw = av - bo
	J = Fn2567(m, aw)
	a = m.M
	if aw < 1 {
		goto ad
	}
	if J == 0 {
		goto bV
	}
	cT = aw
	bp = J + 16
bW:
	g2 = Fn4125(m)
	a = m.M
	cU = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, g2)
	a = m.M
	if cU == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU
bX:
	cV = cT + -1
	if cV != 0 {
		cT = cV
		bp = bp + 4
		goto bW
	}
ad:
	if J == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto s
	}
	Fn2144(m, J)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	c3 = 93
	if c2 == c3 {
		c9 = bq
		goto ae
	}
	c4 = bq
	c5 = c2
bY:
	c6 = c5 & 255
	c7 = c6 + -32
	if 26 < uint32(c7) {
		goto bZ
	}
	if int32(1)<<(uint(c7)%32)&67112961 != 0 {
		goto af
	}
bZ:
	if c6 == 9 {
		goto af
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, g4, 16802958)
	a = m.M
b0:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		b = av
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		b = av
		goto a
	}
	Fn2144(m, j)
	a = m.M
	b = av
	goto a
aH:
	aq = 41
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cg == aq {
		cj = 0
		goto b1
	}
	ch = 0
	ar = h + 1
	q = ch
	B = ch
	bd = cg
ag:
	switch bd & 255 {
	case 0:
		goto b2
	default:
	case 9, 32, 35, 38, 44, 58:
		C = q
		D = B
		goto t
	case 40, 91, 123:
		goto b3
	case 41, 93, 125:
		goto b4
	}
	C = q
	D = B + base.B2i32(q == 0)
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ci = ar + 1
	if 0 < C {
		ar = ci
		q = C
		B = D
		bd = be
		goto ag
	}
	if be&255 != aq {
		ar = ci
		q = C
		B = D
		bd = be
		goto ag
	}
	cj = D
b1:
	E = cj
b5:
	ck = 0
	if E < ck {
		cA = ck
		goto ah
	}
	r = Fn2567(m, E)
	a = m.M
	if r == 0 {
		goto b6
	}
	if E == 0 {
		goto ai
	}
	bf = r + 16
	bg = 1 - E
b7:
	cl = Fn4649(m, l0, l1)
	a = m.M
	if cl != 0 {
		goto b8
	}
	Fn4653(m, l0, l1, aq, 0-bg)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn == 0 {
		goto aj
	}
l:
	bj = 0
ak:
	b = bj
	goto a
aG:
	h = h + 1
	goto aF
b4:
	C = q + -1
	D = B
	goto t
b3:
	C = q + 1
	D = B + base.B2i32(q == 0)
	goto t
b2:
	gU = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, gU, 16802932)
	a = m.M
	E = -1
	goto b5
aj:
	Fn2144(m, r)
	a = m.M
	goto l
b6:
	Fn4653(m, l0, l1, aq, E)
	a = m.M
	bj = 0
	goto ak
ah:
	bj = cA
	goto ak
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cr = 41
	if cq == cr {
		cz = bh
		goto al
	}
	cs = bh
	ct = cq
b9:
	cu = ct & 255
	cv = cu + -32
	if 26 < uint32(cv) {
		goto ca
	}
	if int32(1)<<(uint(cv)%32)&67112961 != 0 {
		goto am
	}
ca:
	if cu == 9 {
		goto am
	}
	gV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, gV, 16802958)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto l
	}
	goto aj
b8:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cl
	co = 1
	cp = bg + co
	if cp != co {
		bf = bf + 4
		bg = cp
		goto b7
	}
	goto ai
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz + 1
	cA = r
	goto ah
cb:
	cz = bi
	goto al
am:
	bi = cs + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cy != cr {
		cs = bi
		ct = cy
		goto b9
	}
	goto cb
bQ:
	H = s + -1
	I = G
	goto r
bP:
	H = s + 1
	I = G + base.B2i32(s == 0)
	goto r
bO:
	gW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, gW, 16802932)
	a = m.M
	g = -1
	goto bR
bS:
	cG = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27])))
	if au == cG {
		goto cc
	}
	gX = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27]))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[28]))) = gY + -1
	Fn2197(m, au)
	a = m.M
	i = au
cd:
	if g != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
cf:
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+3836)))
	cO = cN + 4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bm = i + -8
	*(*int32)(unsafe.Add(a, uint32(cP))) = bm
	cQ = i + -4
	g0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP | g0&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = g
	*(*int32)(unsafe.Add(a, uint32(i+8))) = g
	cR = cM + 3824
	g1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cN
	*(*int32)(unsafe.Add(a, uint32(cO))) = bm
	j = i
	goto ab
an:
	j = cL
	goto ab
cc:
	cH = Fn4220(m, 20187664)
	a = m.M
	if cH == 0 {
		cL = cG
		goto an
	}
	i = cH
	goto cd
ce:
	cI = Fn2363(m, g, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cI
	if cI != 0 {
		goto cf
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto ao
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto ao
	}
	Fn2144(m, i)
	a = m.M
ao:
	gZ = Fn4137(m)
	a = m.M
	cL = gZ
	goto an
ac:
	de = 93
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if df == de {
		dl = bs
		goto ap
	}
	dg = bs
	dh = df
cg:
	di = dh & 255
	dj = di + -32
	if 26 < uint32(dj) {
		goto ch
	}
	if int32(1)<<(uint(dj)%32)&67112961 != 0 {
		goto aq
	}
ch:
	if di == 9 {
		goto aq
	}
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, g7, 16802958)
	a = m.M
	dm = g6
ci:
	if dm == 0 {
		goto cj
	}
	b = j
	goto a
bU:
	g5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(g5+bn))) = cS
	dc = 1
	dd = bo + dc
	if dd != dc {
		bn = bn + 4
		bo = dd
		goto bT
	}
	goto ac
bV:
	cW = aw
ck:
	g3 = Fn4125(m)
	a = m.M
	ax = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, g3)
	a = m.M
	if ax == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY
	if cY != 0 {
		goto u
	}
	Fn2144(m, ax)
	a = m.M
u:
	cZ = cW + -1
	if cZ != 0 {
		cW = cZ
		goto ck
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
	goto b0
cl:
	c9 = br
	goto ae
af:
	br = c4 + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if c8 != c3 {
		c4 = br
		c5 = c8
		goto bY
	}
	goto cl
cj:
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		b = F
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		b = F
		goto a
	}
	Fn2144(m, j)
	a = m.M
	b = F
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dl + 1
	dm = 1
	goto ci
cm:
	dl = bt
	goto ap
aq:
	bt = dg + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dk != de {
		dg = bt
		dh = dk
		goto cg
	}
	goto cm
bE:
	N = t + -1
	O = L
	goto p
bD:
	N = t + 1
	O = L + base.B2i32(t == 0)
	goto p
bC:
	g8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, g8, 16802932)
	a = m.M
	d = -1
	goto bF
bG:
	he = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	if aB == he {
		goto cn
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29]))) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[30]))) = hg + -1
	Fn2197(m, aB)
	a = m.M
	u = aB
co:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+3836)))
	dP = dO + 4
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bz = u + -8
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bz
	dR = u + -4
	hh = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ | hh&3
	*(*int32)(unsafe.Add(a, uint32(u+28))) = dM
	*(*int32)(unsafe.Add(a, uint32(u+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(u+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+8))) = dM
	dS = dN + 3824
	hi = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = hi + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dO
	*(*int32)(unsafe.Add(a, uint32(dP))) = bz
	e = u
cp:
	if e == 0 {
		goto a7
	}
	if d == 0 {
		goto ar
	}
	aC = 0
cq:
	l = Fn4649(m, l0, l1)
	a = m.M
	if l != 0 {
		goto cr
	}
	aD = aC ^ -1 + d
	Q = Fn2567(m, aD)
	a = m.M
	if aD < 1 {
		goto as
	}
	if Q == 0 {
		goto cs
	}
	dT = aD
	bA = Q + 16
ct:
	hj = Fn4125(m)
	a = m.M
	dU = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, hj)
	a = m.M
	if dU == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dU
cu:
	dV = dT + -1
	if dV != 0 {
		dT = dV
		bA = bA + 4
		goto ct
	}
as:
	if Q == 0 {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d1
	if d1 != 0 {
		goto v
	}
	Fn2144(m, Q)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	d3 = 125
	if d2 == d3 {
		d9 = bB
		goto at
	}
	d4 = bB
	d5 = d2
cv:
	d6 = d5 & 255
	d7 = d6 + -32
	if 26 < uint32(d7) {
		goto cw
	}
	if int32(1)<<(uint(d7)%32)&67112961 != 0 {
		goto au
	}
cw:
	if d6 == 9 {
		goto au
	}
	hl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, hl, 16802958)
	a = m.M
cx:
	bD = 0
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		b = bD
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		b = bD
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = bD
	goto a
bH:
	dx = d
cy:
	hc = Fn4125(m)
	a = m.M
	az = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, hc)
	a = m.M
	if az == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto w
	}
	Fn2144(m, az)
	a = m.M
w:
	dA = dx + -1
	if dA != 0 {
		dx = dA
		goto cy
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dK + 1
	goto bM
cz:
	dK = by
	goto Y
Z:
	by = dF + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dJ != dE {
		dF = by
		dG = dJ
		goto bK
	}
	goto cz
cn:
	dL = Fn4220(m, 20190240)
	a = m.M
	if dL != 0 {
		u = dL
		goto co
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto cp
ar:
	eG = 125
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if eH == eG {
		eN = bK
		goto av
	}
	eI = bK
	eJ = eH
cA:
	eK = eJ & 255
	eL = eK + -32
	if 26 < uint32(eL) {
		goto cB
	}
	if int32(1)<<(uint(eL)%32)&67112961 != 0 {
		goto aw
	}
cB:
	if eK == 9 {
		goto aw
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, hu, 16802958)
	a = m.M
	eO = ht
cC:
	if eO == 0 {
		goto cD
	}
	b = e
	goto a
cr:
	k = Fn4649(m, l0, l1)
	a = m.M
	if k == 0 {
		goto cE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if hm&32 != 0 {
		goto cF
	}
	if bE == 20193232 {
		goto cG
	}
	hn = Fn2627(m, bE, 20193232)
	a = m.M
	if hn == 0 {
		goto cH
	}
cG:
	ho = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, ho, 16792923)
	a = m.M
	bF = -1
ax:
	if -1 < bF {
		goto cI
	}
cE:
	aF = d - aC + -2
	R = Fn2567(m, aF)
	a = m.M
	if aF < 1 {
		goto ay
	}
	if R == 0 {
		goto cJ
	}
	ee = aF
	bG = R + 16
cK:
	hq = Fn4125(m)
	a = m.M
	ef = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, hq)
	a = m.M
	if ef == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ef
cL:
	eg = ee + -1
	if eg != 0 {
		ee = eg
		bG = bG + 4
		goto cK
	}
ay:
	if R == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto x
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto x
	}
	Fn2144(m, R)
	a = m.M
x:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	eo = 125
	if en == eo {
		eu = bH
		goto az
	}
	ep = bH
	eq = en
cM:
	er = eq & 255
	es = er + -32
	if 26 < uint32(es) {
		goto cN
	}
	if int32(1)<<(uint(es)%32)&67112961 != 0 {
		goto aA
	}
cN:
	if er == 9 {
		goto aA
	}
	hs = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, hs, 16802958)
	a = m.M
cO:
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		goto aB
	}
	Fn2144(m, l)
	a = m.M
aB:
	if k == 0 {
		goto y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		goto y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ey
	if ey != 0 {
		goto y
	}
	Fn2144(m, k)
	a = m.M
y:
	bJ = 0
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		b = bJ
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		b = bJ
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = bJ
	goto a
cs:
	dW = aD
cP:
	hk = Fn4125(m)
	a = m.M
	aE = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, hk)
	a = m.M
	if aE == 0 {
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto z
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto z
	}
	Fn2144(m, aE)
	a = m.M
z:
	dZ = dW + -1
	if dZ != 0 {
		dW = dZ
		goto cP
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9 + 1
	goto cx
cQ:
	d9 = bC
	goto at
au:
	bC = d4 + 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if d8 != d3 {
		d4 = bC
		d5 = d8
		goto cv
	}
	goto cQ
cI:
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto aC
	}
	Fn2144(m, l)
	a = m.M
aC:
	eD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eD {
		goto aD
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eE
	if eE != 0 {
		goto aD
	}
	Fn2144(m, k)
	a = m.M
aD:
	eF = aC + 2
	if eF < d {
		aC = eF
		goto cq
	}
	goto ar
cF:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ec + 1
cR:
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ed + 1
cS:
	hp = Fn1792(m, e, l, k)
	a = m.M
	bF = hp
	goto ax
cH:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bF = -1
	goto ax
cJ:
	eh = aF
cT:
	hr = Fn4125(m)
	a = m.M
	aG = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, hr)
	a = m.M
	if aG == 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto A
	}
	Fn2144(m, aG)
	a = m.M
A:
	ek = eh + -1
	if ek != 0 {
		eh = ek
		goto cT
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu + 1
	goto cO
cU:
	eu = bI
	goto az
aA:
	bI = ep + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if et != eo {
		ep = bI
		eq = et
		goto cM
	}
	goto cU
cD:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		b = K
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		b = K
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = K
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN + 1
	eO = 1
	goto cC
cV:
	eN = bL
	goto av
aw:
	bL = eI + 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eM != eG {
		eI = bL
		eJ = eM
		goto cA
	}
	goto cV
bA:
	if 1073741823 < uint32(ab) {
		goto cW
	}
	hz = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[31])))
	if aI == hz {
		goto cX
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[31]))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[32]))) = hB + -1
	Fn2197(m, aI)
	a = m.M
	aJ = aI
cY:
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = ab
	eV = 8
	*(*int32)(unsafe.Add(a, uint32(aJ+eV))) = eV
	ad = aJ
	goto k
cW:
	S = Fn2372(m, 20)
	a = m.M
	if S != 0 {
		goto cZ
	}
	hD = Fn4137(m)
	a = m.M
	ad = 0
	goto k
cX:
	ac = Fn2372(m, 16)
	a = m.M
	if ac == 0 {
		hC = Fn4137(m)
		a = m.M
		ad = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 20189268
	eU = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < eU {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = eU + 1
c0:
	Fn2197(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = 1
	aJ = ac
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 20189268
	eW = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < eW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = eW + 1
c1:
	Fn2197(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 16
	bM = ab
	bN = S + 12
c2:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM & 1073741823
	eX = int32(uint32(bM) >> 30)
	if eX != 0 {
		bM = eX
		bN = bN + 4
		goto c2
	}
	ad = S
	goto k
bz:
	if 1073741823 < uint32(ae) {
		goto c3
	}
	hG = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[31])))
	if aL == hG {
		goto c4
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[31]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32]))) = hI + -1
	Fn2197(m, aL)
	a = m.M
	aM = aL
c5:
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = ae
	e1 = 8
	*(*int32)(unsafe.Add(a, uint32(aM+e1))) = e1
	ag = aM
	goto j
c3:
	T = Fn2372(m, 20)
	a = m.M
	if T != 0 {
		goto c6
	}
	hK = Fn4137(m)
	a = m.M
	ag = 0
	goto j
c4:
	af = Fn2372(m, 16)
	a = m.M
	if af == 0 {
		hJ = Fn4137(m)
		a = m.M
		ag = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 20189268
	e0 = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < e0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = e0 + 1
c7:
	Fn2197(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af+8))) = 1
	aM = af
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 20189268
	e2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < e2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = e2 + 1
c8:
	Fn2197(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 16
	bO = ae
	bP = T + 12
c9:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO & 1073741823
	e3 = int32(uint32(bO) >> 30)
	if e3 != 0 {
		bO = e3
		bP = bP + 4
		goto c9
	}
	ag = T
	goto j
by:
	if 2147483646 < uint64(A+1073741823) {
		goto da
	}
	hM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31])))
	if aO == hM {
		goto db
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32]))) = hO + -1
	Fn2197(m, aO)
	a = m.M
	aP = aO
dc:
	bQ = base.I32_wrap_i64(A)
	e6 = bQ >> 31
	*(*int32)(unsafe.Add(a, uint32(aP+12))) = bQ ^ e6 - e6
	e7 = 8
	*(*int32)(unsafe.Add(a, uint32(aP+e7))) = int32(uint32(bQ)>>30)&2 | e7
	ai = aP
	goto i
da:
	gN = A >> 63
	gO = A ^ gN - gN
	if uint64(gO) < 1152921504606846976 {
		goto dd
	}
	bR = 3
de:
	aQ = Fn1646(m, bR)
	a = m.M
	if aQ != 0 {
		goto df
	}
	ai = 0
	goto i
db:
	ah = Fn2372(m, 16)
	a = m.M
	if ah == 0 {
		hP = Fn4137(m)
		a = m.M
		ai = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 20189268
	e5 = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < e5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = e5 + 1
dg:
	Fn2197(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = 1
	aP = ah
	goto dc
df:
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = bR<<3 | base.I32_wrap_i64(int64(uint64(A)>>62))&2
	bS = aQ + 12
	ce = gO
dh:
	*(*int32)(unsafe.Add(a, uint32(bS))) = base.I32_wrap_i64(ce) & 1073741823
	gP = int64(uint64(ce) >> 30)
	if gP != 0 {
		bS = bS + 4
		ce = gP
		goto dh
	}
	ai = aQ
	goto i
dd:
	bR = 2
	goto de
bx:
	if 1073741823 < uint64(aa) {
		goto di
	}
	hR = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[31])))
	if aS == hR {
		goto dj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[31]))) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32]))) = hT + -1
	Fn2197(m, aS)
	a = m.M
	aT = aS
dk:
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = base.I32_wrap_i64(aa)
	fa = 8
	*(*int32)(unsafe.Add(a, uint32(aT+fa))) = fa
	ak = aT
	goto h
di:
	if uint64(aa) < 1152921504606846976 {
		goto dl
	}
	fb = 3
dm:
	bT = Fn1646(m, fb)
	a = m.M
	if bT != 0 {
		goto dn
	}
	ak = 0
	goto h
dj:
	aj = Fn2372(m, 16)
	a = m.M
	if aj == 0 {
		hU = Fn4137(m)
		a = m.M
		ak = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 20189268
	e9 = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < e9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = e9 + 1
do:
	Fn2197(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = 1
	aT = aj
	goto dk
dn:
	cf = aa
	bU = bT + 12
dp:
	*(*int32)(unsafe.Add(a, uint32(bU))) = base.I32_wrap_i64(cf) & 1073741823
	gQ = int64(uint64(cf) >> 30)
	if gQ != 0 {
		cf = gQ
		bU = bU + 4
		goto dp
	}
	ak = bT
	goto h
dl:
	fb = 2
	goto dm
V:
	fg = 20198636
	fh = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < fh {
		b = fg
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = fh + 1
	b = fg
	goto a
bw:
	if aU != 0 {
		goto F
	}
	goto V
bu:
	aW = Fn2372(m, 16)
	a = m.M
	if aW == 0 {
		h0 = Fn4137(m)
		a = m.M
		fk = h0
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = 20182860
	fj = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < fj {
		al = aW
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = fj + 1
	al = aW
	goto U
bs:
	aY = Fn2372(m, 24)
	a = m.M
	if aY == 0 {
		h4 = Fn4137(m)
		a = m.M
		fp = h4
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = 20158236
	fo = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < fo {
		U = aY
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = fo + 1
	U = aY
	goto T
br:
	w = Fn2372(m, 18)
	a = m.M
	if w == 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20154224
	fs = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < fs {
		goto dr
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = fs + 1
dr:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = fr
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(w+17))) = uint8(h7)
	a0 = w
ds:
	if aZ == 0 {
		fu = a0
		goto aE
	}
	base.MemoryCopy(m, a0+16, aZ, fr)
	bX = a0
	goto S
aE:
	bX = fu
	goto S
dq:
	ft = Fn4137(m)
	a = m.M
	if ft != 0 {
		a0 = ft
		goto ds
	}
	fu = 0
	goto aE
bq:
	if 255 < uint32(n) {
		goto dt
	}
	if uint32(n) < 128 {
		goto du
	}
	fw = n<<5 + 20301252
dv:
	x = fw
	goto b
dt:
	o = Fn3042(m, 1, n)
	a = m.M
	if o != 0 {
		goto dw
	}
	x = 0
	goto b
du:
	fw = n*24 + 20302276
	goto dv
dw:
	am = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if am&28 != 8 {
		goto dx
	}
	if am&32 == 0 {
		goto dy
	}
	if am&64 != 0 {
		goto dz
	}
	fx = 28
dA:
	*(*uint16)(unsafe.Add(a, uint32(o+fx))) = uint16(n)
	x = o
	goto b
dx:
	if am&32 == 0 {
		goto dB
	}
	if am&64 != 0 {
		goto dC
	}
	fy = 28
dD:
	*(*int32)(unsafe.Add(a, uint32(o+fy))) = n
	x = o
	goto b
dy:
	ia = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*uint16)(unsafe.Add(a, uint32(ia))) = uint16(n)
	x = o
	goto b
dz:
	fx = 20
	goto dA
dB:
	ib = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = n
	x = o
	goto b
dC:
	fy = 20
	goto dD
bo:
	fA = 20150616
	goto bp
R:
	fF = 20198636
	fG = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < fG {
		b = fF
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = fG + 1
	b = fF
	goto a
bn:
	if f != 0 {
		goto H
	}
	goto R
Q:
	fL = 20198636
	fM = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < fM {
		b = fL
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = fM + 1
	b = fL
	goto a
bm:
	if c != 0 {
		goto J
	}
	goto Q
bl:
	if y == 0 {
		goto dE
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik+-1))))
	if il == 78 {
		b = y
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fN + 1
	b = y
	goto a
dE:
	bY = 0
	im = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = *(*int32)(unsafe.Add(a, uint32(im+88)))
	if fO == bY {
		fP = bY
		goto dF
	}
	in = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	fP = in
dF:
	if fP != 0 {
		b = bY
		goto a
	}
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ip, 16912234)
	a = m.M
	b = io
	goto a
bf:
	fT = g
dG:
	it = Fn4125(m)
	a = m.M
	a2 = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, it)
	a = m.M
	if a2 == 0 {
		goto B
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fU {
		goto B
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fV
	if fV != 0 {
		goto B
	}
	Fn2144(m, a2)
	a = m.M
B:
	fW = fT + -1
	if fW != 0 {
		fT = fW
		goto dG
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f6 + 1
	goto bk
dH:
	f6 = b1
	goto O
P:
	b1 = f1 + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if f5 != f0 {
		f1 = b1
		f2 = f5
		goto bi
	}
	goto dH
a8:
	ga = d
dI:
	iw = Fn4125(m)
	a = m.M
	a3 = Fn4649(m, l0, l1)
	a = m.M
	Fn4105(m, iw)
	a = m.M
	if a3 == 0 {
		goto C
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gb {
		goto C
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gc
	if gc != 0 {
		goto C
	}
	Fn2144(m, a3)
	a = m.M
C:
	gd = ga + -1
	if gd != 0 {
		ga = gd
		goto dI
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn + 1
	goto bd
dJ:
	gn = b4
	goto L
M:
	b4 = gi + 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if gm != gh {
		gi = b4
		gj = gm
		goto bb
	}
	goto dJ
f:
	b8 = an - c
	goto a6
e:
	gq = X + -5
	gr = X + -4
dK:
	gs = 4
	gt = gq + gs
	b6 = gr + gs
	gu = *(*int32)(unsafe.Add(a, uint32(b6)))
	gv = -2139062144
	if (16843008-gu|gu)&gv == gv {
		gq = gt
		gr = b6
		goto dK
	}
	gw = gt
	b7 = b6
dL:
	gx = 1
	gy = gw + gx
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if iC != 0 {
		gw = gy
		b7 = b7 + gx
		goto dL
	}
	an = gy
	goto f
a5:
	a4 = c + 1
	if a4&3 == 0 {
		X = a4
		goto e
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if iz == 0 {
		an = a4
		goto f
	}
	a5 = c + 2
	if a5&3 == 0 {
		X = a5
		goto e
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if iA == 0 {
		an = a5
		goto f
	}
	gp = 3
	a6 = c + gp
	if a6&gp == 0 {
		X = a6
		goto e
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if iB == 0 {
		an = a6
		goto f
	}
	b5 = c + 4
	if b5&3 != 0 {
		an = b5
		goto f
	}
	X = b5
	goto e
a4:
	if c == 0 {
		goto dM
	}
	if p == 1 {
		iH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		Y = iH*24 + 20268852
		goto d
	}
dM:
	if p == 0 {
		Y = 20268832
		goto d
	}
	if !(uint32(p) < 2147483631) {
		iI = 0
		iJ = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, iJ, 16928966)
		a = m.M
		Y = iI
		goto d
	}
	z = Fn2372(m, p+17)
	a = m.M
	if z == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20154224
	gz = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < gz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = gz + 1
dO:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(z+8))) = p
	iK = 0
	*(*uint8)(unsafe.Add(a, uint32(z+p+16))) = uint8(iK)
	ao = z
dP:
	if c == 0 {
		b9 = ao
		goto D
	}
	if p == 0 {
		b9 = ao
		goto D
	}
	base.MemoryCopy(m, ao+16, c, p)
	Y = ao
	goto d
D:
	Y = b9
	goto d
dN:
	gA = Fn4137(m)
	a = m.M
	if gA != 0 {
		ao = gA
		goto dP
	}
	b9 = 0
	goto D
g:
	cd = ap - f
	goto a3
c:
	gC = Z + -5
	gD = Z + -4
dQ:
	gE = 4
	gF = gC + gE
	cb = gD + gE
	gG = *(*int32)(unsafe.Add(a, uint32(cb)))
	gH = -2139062144
	if (16843008-gG|gG)&gH == gH {
		gC = gF
		gD = cb
		goto dQ
	}
	gI = gF
	cc = cb
dR:
	gJ = 1
	gK = gI + gJ
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if iP != 0 {
		gI = gK
		cc = cc + gJ
		goto dR
	}
	ap = gK
	goto g
a2:
	a7 = f + 1
	if a7&3 == 0 {
		Z = a7
		goto c
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if iM == 0 {
		ap = a7
		goto g
	}
	a8 = f + 2
	if a8&3 == 0 {
		Z = a8
		goto c
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if iN == 0 {
		ap = a8
		goto g
	}
	gB = 3
	a9 = f + gB
	if a9&gB == 0 {
		Z = a9
		goto c
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if iO == 0 {
		ap = a9
		goto g
	}
	ca = f + 4
	if ca&3 != 0 {
		ap = ca
		goto g
	}
	Z = ca
	goto c
a1:
	if f != 0 {
		gL = 0
		iU = Fn3050(m, f, ba, 1, gL, gL)
		a = m.M
		bb = iU
		goto m
	}
	if ba == 0 {
		bb = 20275416
		goto m
	}
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, iW, 16907861)
	a = m.M
	bb = iV
	goto m
}
func Fn4759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, ak, cb, cc, al, W, cd, am, an, i, ao, ap, ce, X, Y, aq int32
	var cf, ar, b, Z, j, cg, as, at, g, e, ch, au, aa, av, ci, aw int32
	var cj, d, k, ck, ax, ay, h, f, cl, az, cm, aA, cn, l, aB, aC int32
	var aD, ab, aE, n, aF, aG, aH, ac, aI, o, aJ, aK, aL, ad, aM, p int32
	var aN, aO, aP, ae, aQ, q, aR, aS, aT, af, aU, r, aV, aW, aX, ag int32
	var aY, s, aZ, a0, a1, ah, a2, t, a3, a4, a5, ai, a6, u, a7, a8 int32
	var a9, v, ba, bb, w, bc, bd, x, be, bf, y, bg, bh, z, bi, bj int32
	var A, bk, bl, B, bm, bn, C, bo, bp, D, bq, br, E, bs, bt, F int32
	var bu, bv, G, bw, bx, H, by, bz, I, bA, bB, co, bC, J, bD, bE int32
	var bF, K, bG, bH, bI, cp, bJ, L, bK, cq, N, cr, O, bL, bM, bN int32
	var cs, ct, bO, bP, bQ, cu, cv, bR, cw, bS, bT, bU, cx, P, bV, bW int32
	var Q, bX, bY, R, bZ, b0, S, b1, b2, cy, cz, aj, cA, b3, cB, T int32
	var b4, b5, U, b6, b7, cC, b8, cD, b9 int32
	var ca, c int64
	_, _, _, _, _, _, _ = cf, cg, ch, ci, ck, cl, co
	V = 0
	ak = l0 + 3720
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	cc = m.G0
	al = 16
	W = cc - al
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	cd = Fn5018(m, l1, 16872766, V, V)
	a = m.M
	m.G0 = W + al
	if -1 < cd {
		goto a
	}
	am = 0
	an = l1 + 88
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	if i == am {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	X = ce + 920
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y != 0 {
		goto K
	}
	aq = 1
L:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aq)
	if Y == 0 {
		goto M
	}
	cf = Fn4595(m, X, -1, 0)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if ar == 0 {
		goto N
	}
	b = cb + 920
	Z = ar
O:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cg = base.B2i32(j == 1)
	if j == 1 {
		goto P
	}
	as = j
Q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	if j == 1 {
		goto G
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at&1 == 0 {
		goto H
	}
	g = at
R:
	if g&2 == 0 {
		goto S
	}
	Fn4674(m, b, 1904, b)
	a = m.M
G:
	Fn4760(m, Z)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto T
	}
	av = 1
U:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	if aa == 0 {
		goto V
	}
	ci = Fn4595(m, b, -1, 0)
	a = m.M
V:
	aw = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aw != 0 {
		Z = aw
		goto O
	}
N:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	d = cj + 920
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ck = base.B2i32(k == 1)
	if k == 1 {
		goto W
	}
	ax = k
X:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ax)
	if k == 1 {
		goto I
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay&1 == 0 {
		goto J
	}
	h = ay
Y:
	if h&2 == 0 {
		goto Z
	}
	Fn4674(m, d, 1904, d)
	a = m.M
I:
	cm = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cm != l0 {
		goto aa
	}
	aA = l1 + 16
	cn = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn & -65
aa:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = aD
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = ca
	ab = 114064
ab:
	aE = l0 + ab
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	aH = ab + 4
	if aH != 114140 {
		ab = aH
		goto ab
	}
	ac = 114140
ac:
	aI = l0 + ac
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	aL = ac + 4
	if aL != 114216 {
		ac = aL
		goto ac
	}
	ad = 114216
ad:
	aM = l0 + ad
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	aP = ad + 4
	if aP != 114292 {
		ad = aP
		goto ad
	}
	ae = 114292
ae:
	aQ = l0 + ae
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	aT = ae + 4
	if aT != 114368 {
		ae = aT
		goto ae
	}
	af = 114368
af:
	aU = l0 + af
	r = *(*int32)(unsafe.Add(a, uint32(aU)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	aX = af + 4
	if aX != 114444 {
		af = aX
		goto af
	}
	ag = 114444
ag:
	aY = l0 + ag
	s = *(*int32)(unsafe.Add(a, uint32(aY)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	a1 = ag + 4
	if a1 != 114520 {
		ag = a1
		goto ag
	}
	ah = 114520
ah:
	a2 = l0 + ah
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	a5 = ah + 4
	if a5 != 114596 {
		ah = a5
		goto ah
	}
	ai = 114596
ai:
	a6 = l0 + ai
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	a9 = ai + 4
	if a9 != 114672 {
		ai = a9
		goto ai
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto k
	}
	Fn2144(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if x == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = 0
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto m
	}
	Fn2144(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto n
	}
	Fn2144(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto o
	}
	Fn2144(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	if A == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto p
	}
	Fn2144(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	if B == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto q
	}
	Fn2144(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	if C == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto r
	}
	Fn2144(m, C)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = 0
	Fn4467(m, l0+4136)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	if D == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto s
	}
	Fn2144(m, D)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	if E == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto t
	}
	Fn2144(m, E)
	a = m.M
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if F == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto u
	}
	Fn2144(m, F)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if G == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto v
	}
	Fn2144(m, G)
	a = m.M
v:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if H == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = 0
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		goto w
	}
	Fn2144(m, H)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if I == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		goto x
	}
	Fn2144(m, I)
	a = m.M
x:
	Fn3440(m, l0)
	a = m.M
	Fn6769(m, l0)
	a = m.M
	co = Fn4207(m, l1, 2, 1)
	a = m.M
	bC = l0 + 3816
	J = *(*int32)(unsafe.Add(a, uint32(bC)))
	if J == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto y
	}
	Fn2144(m, J)
	a = m.M
y:
	bF = l0 + 3820
	K = *(*int32)(unsafe.Add(a, uint32(bF)))
	if K == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto z
	}
	Fn2144(m, K)
	a = m.M
z:
	bI = l0 + 3804
	cp = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn2361(m, cp)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+3740)))
	L = 4
	bK = bJ + L
	cq = *(*int32)(unsafe.Add(a, uint32(bK)))
	N = 3
	cr = *(*int32)(unsafe.Add(a, uint32(l0+3744)))
	O = -4
	bL = cr & O
	*(*int32)(unsafe.Add(a, uint32(bK))) = cq&N | bL
	*(*int32)(unsafe.Add(a, uint32(bL))) = bJ
	bM = *(*int32)(unsafe.Add(a, uint32(l0+3756)))
	bN = bM + L
	cs = *(*int32)(unsafe.Add(a, uint32(bN)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+3760)))
	bO = ct & O
	*(*int32)(unsafe.Add(a, uint32(bN))) = cs&N | bO
	*(*int32)(unsafe.Add(a, uint32(bO))) = bM
	bP = *(*int32)(unsafe.Add(a, uint32(l0+3772)))
	bQ = bP + L
	cu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+3776)))
	bR = cv & O
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cu&N | bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l0+3792)))
	bS = cw & O
	bT = *(*int32)(unsafe.Add(a, uint32(l0+3788)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = bT + L
	cx = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = cx&N | bS
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto A
	}
	Fn2144(m, P)
	a = m.M
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
	if Q == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto B
	}
	Fn2144(m, Q)
	a = m.M
B:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	if R == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto C
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto C
	}
	Fn2144(m, R)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if S == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		goto D
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		goto D
	}
	Fn2144(m, S)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if cy == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 0
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aq = Y
	goto L
P:
	as = 0
	goto Q
H:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	goto H
S:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ch = base.B2i32(e == g&255)
	if e == g&255 {
		goto al
	}
	au = e
am:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	if e == g&255 {
		goto G
	}
	if e&1 != 0 {
		g = e
		goto R
	}
	goto ak
al:
	au = 0
	goto am
T:
	av = aa
	goto U
W:
	ax = 0
	goto X
J:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	goto J
Z:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cl = base.B2i32(f == h&255)
	if f == h&255 {
		goto ao
	}
	az = f
ap:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(az)
	if f == h&255 {
		goto I
	}
	if f&1 != 0 {
		h = f
		goto Y
	}
	goto an
ao:
	az = 0
	goto ap
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if cz == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))) = 0
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aj = l0 + 3840
	cA = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn1819(m, cA)
	a = m.M
	b3 = l0 + 3844
	cB = *(*int32)(unsafe.Add(a, uint32(b3)))
	Fn1819(m, cB)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(aj)))
	if T == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto E
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto E
	}
	Fn2144(m, T)
	a = m.M
E:
	U = *(*int32)(unsafe.Add(a, uint32(b3)))
	if U == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3844))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto F
	}
	Fn2144(m, U)
	a = m.M
F:
	cC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if cC != l0 {
		goto ar
	}
	b8 = l1 + 16
	cD = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = cD | 64
ar:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))) = c
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint8(b9)
	base.MemoryFill(m, l0+5692, b9, int32(98))
	return
}
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, c, e, ak, y, bT, bU, bV, al, O, am, an, bW, ao, bX, bY int32
	var ap, z, bZ, aq, b0, t, b1, b2, b3, u, b4, ar, as, p, b5, at int32
	var au, b6, av, b7, aw, ax, b8, ay, P, az, aA, b9, q, aB, ca, aC int32
	var aD, aE, A, Q, cb, cc, R, aF, aG, aH, cd, B, ce, C, D, aI int32
	var g, l, aJ, cf, aK, aL, cg, aM, aN, aO, aP, ch, aQ, j, aR, aS int32
	var ci, S, E, aT, aU, cj, ck, aV, aW, F, aX, aY, n, T, aZ, a0 int32
	var cl, cm, a1, a2, v, a3, a4, cn, a5, a6, G, a7, a8, r, co, cp int32
	var H, cq, cr, cs, a9, U, ct, h, ba, bb, cu, cv, f, k, s, I int32
	var J, bc, bd, be, V, W, cw, cx, X, cy, bf, Y, i, w, cz, bg int32
	var Z, bh, cA, cB, bi, cC, cD, bj, bk, bl, bm, bn, K, aa, ab, bo int32
	var bp, bq, ac, br, cE, bs, ad, ae, bt, cF, cG, bu, cH, o, bv, af int32
	var bw, cI, cJ, bx, by, cK, cL, bz, ag, cM, bA, bB, bC, bD, bE, bF int32
	var cN, bG, ah, cO, bH, cP, cQ, cR, ai, cS, bI, bJ, cT, cU, bK, L int32
	var cV, cW, cX, bL, aj, bM, bN, bO, cY, d, b, bP, bQ, N, x, cZ int32
	var c0, bR, c1, c2 int32
	_ = b8
	bS = m.G0
	c = bS - 16
	m.G0 = c
	e = l0 & -2
	ak = e + 4
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y+84))))
	if bT&2 == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*int32)(unsafe.Add(a, uint32(y+180)))
	al = bV + -1
	O = bU + al*28
	am = O + 91548
	if 10 < uint32(al) {
		goto E
	}
	an = O + 97240
F:
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	if bW == y {
		goto G
	}
	ao = an
H:
	bX = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	ap = bX
I:
	if ap == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	bZ = 72
	aq = *(*int32)(unsafe.Add(a, uint32(z+bZ)))
	b0 = *(*int32)(unsafe.Add(a, _consts[72]))
	if aq != b0 {
		goto J
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+6))))
	if b2 != 1 {
		goto a
	}
	b3 = m.G0
	u = b3 - 16
	m.G0 = u
	b4 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b4 != 20225472 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if ar != -1 {
		aA = ar
		goto p
	}
K:
	as = Fn2165(m, l2)
	a = m.M
	if as != -1 {
		aA = as
		goto p
	}
	p = Fn4125(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	if b5 == at {
		goto L
	}
	Fn4105(m, p)
	a = m.M
	q = -1
h:
	m.G0 = u + 16
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB == 0 {
		goto M
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if ca == 20187136 {
		goto a
	}
M:
	if 65535 < uint32(q) {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(t+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if aE != 0 {
		Q = aE
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	if A == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73]))) = A + 1
O:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = A
	Q = A
N:
	if Q == 0 {
		goto a
	}
	cb = 190
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cb)
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = Q
	cc = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cc)
d:
	m.G0 = c + 16
	return
a:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c0)
	bR = l1 + 2
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1&7<<1)+uint32(_consts[74]))))
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(c2)
	goto d
D:
	bY = *(*int32)(unsafe.Add(a, uint32(y+132)))
	ap = bY
	goto I
E:
	an = am
	goto F
G:
	ao = am
	goto H
J:
	R = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if -1 < R {
		goto P
	}
	if aq != 977 {
		goto a
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = 12
	aH = c + aG
	cd = m.G0
	B = cd - 16
	m.G0 = B
	ce = Fn2629(m, z, l2, B+aG)
	a = m.M
	if aH == aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce
Q:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == 1 {
		g = 0
		goto j
	}
	if C&1 != 0 {
		goto R
	}
	g = C
j:
	m.G0 = B + 16
	if g == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if aJ&256 != 0 {
		goto S
	}
	j = 9
e:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	if uint32(j+-5) < 4 {
		goto q
	}
	if j != 1 {
		goto a
	}
q:
	ci = Fn4908(m, e, l2, c+8, c+4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto T
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU == 0 {
		x = E
		goto f
	}
	goto a
p:
	b9 = Fn1781(m, t, l2, aA, c+12)
	a = m.M
	q = b9
	goto h
L:
	au = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if au != 20193232 {
		goto U
	}
	aw = 17036955
	ax = at
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = l2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	b8 = Fn4103(m, ax, aw, u)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		q = -1
		goto h
	}
	P = -1
	az = ay + P
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		q = P
		goto h
	}
	Fn2144(m, p)
	a = m.M
	q = P
	goto h
U:
	b6 = Fn2627(m, au, 20193232)
	a = m.M
	if b6 != 0 {
		goto W
	}
	av = 17036996
X:
	b7 = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = av
	ax = b7
	goto V
W:
	av = 17036955
	goto X
f:
	Fn2144(m, x)
	a = m.M
	goto a
P:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if R&16 == r {
		h = r
		goto g
	}
	if R&4 == 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(z+444)))
	cp = Fn1779(m, co, l2, c+12)
	a = m.M
	h = base.B2i32(-1 < cp)
g:
	ba = 4
	bb = e + ba
	cu = *(*int32)(unsafe.Add(a, uint32(bb)))
	cv = Fn4908(m, cu, l2, c+8, c+ba)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto Z
	}
	d = -1
c:
	if f == 0 {
		N = d
		goto k
	}
	b = d
b:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		N = b
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		N = b
		goto k
	}
	Fn2144(m, f)
	a = m.M
	N = b
k:
	if N == 0 {
		goto d
	}
	goto a
R:
	D = C & -2
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		g = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	g = D
	goto j
S:
	cf = *(*int32)(unsafe.Add(a, uint32(l+140)))
	if cf == 0 {
		goto aa
	}
	if l != 20159212 {
		goto ab
	}
	aK = 3
	aL = 4
	cg = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(cg+aL)))
	if aM == 6 {
		goto ac
	}
	aN = aL
ad:
	if aM == 16 {
		goto ae
	}
	aO = aN
af:
	j = aO
	goto e
aa:
	ch = *(*int32)(unsafe.Add(a, uint32(l+136)))
	if ch != 0 {
		goto ag
	}
	j = 8
	goto e
ab:
	if l == 20161212 {
		goto ah
	}
	aP = 0
ai:
	j = aP
	goto e
ac:
	aN = aK
	goto ad
ae:
	aO = aK
	goto af
ah:
	aP = 2
	goto ai
ag:
	if aJ&131072 != 0 {
		j = 1
		goto e
	}
	if l == 20158932 {
		j = 6
		goto e
	}
	if l == 20185076 {
		goto aj
	}
	aQ = 5
ak:
	j = aQ
	goto e
aj:
	aQ = 7
	goto ak
T:
	cj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+84)))
	aV = ck & 256
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aV|aW != 0 {
		goto al
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY == 0 {
		x = F
		goto f
	}
	goto a
al:
	switch ci + -1 {
	case 0, 7:
		goto s
	default:
	case 8:
		goto am
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 == 0 {
		x = G
		goto f
	}
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = v
	if aV == 0 {
		goto an
	}
	a3 = 183
	a4 = S
ao:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(a3)
	cn = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = a4
	if v == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
	goto d
am:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if T == e {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto a
	}
	x = n
	goto f
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(T+136)))
	if cl != 0 {
		goto aq
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T+140)))
	if cm == 0 {
		goto s
	}
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 == 0 {
		x = n
		goto f
	}
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = S
	a3 = 184
	a4 = aW
	goto ao
Y:
	H = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if H == 0 {
		h = r
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if cq != 20190240 {
		h = r
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if cr != 0 {
		h = r
		goto g
	}
	cs = m.G0
	a9 = 16
	U = cs - a9
	m.G0 = U
	ct = Fn1794(m, H, l2, U+12)
	a = m.M
	m.G0 = U + a9
	h = base.B2i32(-1 < ct)
	goto g
Z:
	s = *(*int32)(unsafe.Add(a, uint32(bb)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch cv {
	default:
		d = -1
		goto c
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 5, 6, 7:
		goto au
	case 8:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 13:
		goto ay
	}
l:
	d = 0
	goto c
i:
	bH = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if bH&16 != 0 {
		goto az
	}
	d = -1
	goto c
aw:
	if h != 0 {
		goto i
	}
	cO = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cO)
	goto l
av:
	if h != 0 {
		goto i
	}
	if J&1 != 0 {
		goto aA
	}
	bA = 0
	bB = 4
	bC = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	bD = Fn2639(m, bC)
	a = m.M
	if bD&bB == bA {
		goto aB
	}
	if I != 0 {
		goto aC
	}
	ah = 0
t:
	if ah != 0 {
		d = bA
		goto c
	}
aA:
	d = -1
	goto c
au:
	if h != 0 {
		goto i
	}
	d = -1
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ag)
	cM = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cM)
	b = 0
	goto b
ay:
	o = -1
	bv = 24
	af = *(*int32)(unsafe.Add(a, uint32(f+bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(af+bv)))
	if bw&12 != 0 {
		b = o
		goto b
	}
	if bw&1 == 0 {
		b = o
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af+36)))
	if cI != 0 {
		b = o
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if cJ != 2 {
		b = o
		goto b
	}
	if J&1 != 0 {
		b = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if uint32(bx) < 2 {
		b = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[75])))
	if cK != 0 {
		goto aD
	}
	bz = 1
aE:
	if bz == 0 {
		b = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = bx
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	ag = 185
	goto m
ax:
	cG = 194
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cG)
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(l1+bu))) = k
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(bu)
	cH = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cH)
	goto l
at:
	bl = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bm = 8
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm)))
	K = *(*int32)(unsafe.Add(a, uint32(f+bm)))
	if s == K {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if aa != 0 {
		goto aF
	}
	ab = s
aG:
	if ab != K {
		goto aH
	}
	ae = 1
v:
	if ae != 0 {
		goto u
	}
	b = -1
	goto b
as:
	i = -1
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w == 0 {
		b = i
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cz != 20184656 {
		b = i
		goto b
	}
	bg = 24
	Z = *(*int32)(unsafe.Add(a, uint32(w+bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(Z+bg)))
	if bh&12 != 0 {
		b = i
		goto b
	}
	if bh&1 == 0 {
		b = i
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	if cA != 0 {
		b = i
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if cB != 1 {
		b = i
		goto b
	}
	if J&1 != 0 {
		b = i
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[75])))
	if cC != 0 {
		goto aI
	}
	bj = 1
aJ:
	if bj == 0 {
		b = i
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w+72)))
	if uint32(bk) < 2 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = w
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = bk
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	ag = 193
	goto m
ar:
	if h != 0 {
		goto i
	}
	if J&1 == 0 {
		d = -1
		goto c
	}
	bc = 4
	bd = *(*int32)(unsafe.Add(a, uint32(e+bc)))
	be = Fn2639(m, bd)
	a = m.M
	if be&bc == 0 {
		goto aK
	}
	if I != 0 {
		goto aL
	}
	Y = 0
w:
	d = Y + -1
	goto c
x:
	Y = bf
	goto w
n:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	cy = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cy)
	bf = 1
	goto x
aK:
	if be&16 != 0 {
		W = -12
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(bd+144)))
	if uint32(V) <= 32755 {
		goto aM
	}
	Y = 0
	goto w
aL:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
	X = -67
	goto n
y:
	cw = *(*int32)(unsafe.Add(a, uint32(e+W)))
	if cw != 0 {
		bf = 0
		goto x
	}
	cx = W + 12
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(cx)
	X = 187
	goto n
aM:
	if V != 0 {
		W = V
		goto y
	}
	X = -68
	goto n
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[76])))
	bj = base.B2i32(cD != 0)
	goto aJ
u:
	bt = -1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+12))))
	if cF&18 != 0 {
		b = bt
		goto b
	}
	if 65535 < uint32(bn) {
		b = bt
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(bn)
	ag = 194
	goto m
o:
	ae = ad
	goto v
aF:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if bq < 1 {
		ad = bp
		goto o
	}
	ac = aa + 16
	br = bq
aN:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cE == K {
		goto aO
	}
	bs = br + -1
	if bs == 0 {
		ad = bp
		goto o
	}
	ac = ac + 4
	br = bs
	goto aN
aP:
	ad = base.B2i32(K == 20217688)
	goto o
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if bo != 0 {
		ab = bo
		goto aG
	}
	goto aP
aO:
	ae = 1
	goto v
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[76])))
	bz = base.B2i32(cL != 0)
	goto aE
z:
	ah = bG
	goto t
A:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	cN = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cN)
	bG = 1
	goto z
aB:
	if bD&16 != 0 {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bC+144)))
	if uint32(bE) <= 32755 {
		goto aQ
	}
	ah = 0
	goto t
aC:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
	bF = -64
	goto A
B:
	bG = 0
	goto z
aQ:
	if bE != 0 {
		goto B
	}
	bF = -65
	goto A
az:
	if bH&4 == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s+16)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+cP+3))))
	if cQ == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if cR != 0 {
		d = -1
		goto c
	}
	ai = -1
	cS = *(*int32)(unsafe.Add(a, uint32(s+444)))
	bI = Fn1780(m, cS, l2)
	a = m.M
	if bI == ai {
		d = ai
		goto c
	}
	bJ = 4
	cT = *(*int32)(unsafe.Add(a, uint32(e+bJ)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+16)))
	bK = bI<<2 + cU + bJ
	if 65536 <= uint32(bK) {
		d = ai
		goto c
	}
	bN = bK
	bO = 186
aR:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = k
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(bN)
	cY = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(cY)
	goto l
C:
	L = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	if L == 0 {
		d = -1
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cV != 20190240 {
		d = -1
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if cW != 0 {
		d = -1
		goto c
	}
	cX = m.G0
	bL = 16
	aj = cX - bL
	m.G0 = aj
	bM = Fn1794(m, L, l2, aj+12)
	a = m.M
	m.G0 = aj + bL
	if 65535 < uint32(bM) {
		d = -1
		goto c
	}
	bN = bM
	bO = 195
	goto aR
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ct, b, cu, aI, aa, t, ab, F, aJ, u, f, ac, aK, aL, aM, v int32
	var cv, cw, cx, j, cy, cz, cA, aN, cB, c, cC, G, cD, H, cE, aO int32
	var I, cF, ad, q, aP, aQ, aR, aS, ae, aT, aU, aV, af, aW, aX, cG int32
	var w, aY, cH, cI, aZ, a0, ag, a1, ah, a2, cJ, x, y, k, a3, a4 int32
	var a5, a6, cK, ai, a7, a8, cL, a9, cM, ba, cN, cO, cP, bb, z, aj int32
	var cQ, bc, bd, J, be, bf, K, bg, bh, bi, bj, cR, L, cS, cT, cU int32
	var A, bk, cV, bl, cW, bm, cX, bn, cY, bo, N, bp, bq, ak, al, br int32
	var bs, g, cZ, c0, c1, r, c2, c3, c4, c5, bt, c6, c7, c8, c9, da int32
	var db, O, bu, bv, l, dc, dd, bw, de, bx, by, am, B, df, bz, bA int32
	var an, e, ao, bB, n, o, P, bC, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, Q, dq, dr, R, S, ap, bD, bE, bF, bG, bH, aq, bI, ds int32
	var bJ, ar, dt, du, bK, dv, dw, bL, dx, dy, dz, dA, bM, as, dB, at int32
	var bN, bO, dC, dD, bP, au, dE, dF, C, av, bQ, dG, dH, dI, dJ, dK int32
	var dL, aw, dM, dN, dO, bR, dP, bS, ax, dQ, h, dR, dS, bT, bU, dT int32
	var dU, T, dV, dW, dX, ay, bV, bW, dY, az, D, U, dZ, s, d0, bX int32
	var d1, V, aA, bY, d2, d3, d4, W, bZ, d5, b0, d6, b1, d7, d8, d9 int32
	var aB, ea, b2, eb, ec, aC, ed, ee, ef, eg, b3, eh, ei, ej, ek, el int32
	var em, en, b4, eo, b5, ep, eq, aD, er, es, b6, b7, b8, et, eu, ev int32
	var ew, ex, E, b9, ca, cb, ey, ez, eA, cc, X, cd, aE, ce, cf, eB int32
	var cg, eC, ch, eD, eE, ci, eF, aF, cj, p, eG, aG, ck, Y, cl, cm int32
	var cn, co, eH, cp, eI, i, Z, cq, cr, d int32
	var aH, cs int64
	_, _, _, _, _, _, _, _, _, _ = cB, cO, dn, dO, d4, d9, ec, ei, en, eE
	ct = m.G0
	b = ct - 112
	m.G0 = b
	if l2 != 0 {
		goto K
	}
	aI = 0
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	t = -1
	ab = l1 + 16
	if ab == 0 {
		goto s
	}
	if l2 != 0 {
		goto s
	}
	if uint32(aa+-1) < 4 {
		u = ab
		goto M
	}
s:
	F = 0
	aJ = Fn4244(m, ab, aa, l2, F, 20484092, 1, 4, F, F, b+80)
	a = m.M
	if aJ == F {
		d = t
		goto a
	}
	u = aJ
M:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = 20198636
	aK = 1
	aL = aI + aa
	aM = aL + -1
	if aM != 0 {
		goto N
	}
	x = ac
	y = aK
	k = 16873088
k:
	a3 = l0 + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	if a4 < a5 {
		goto l
	}
	a6 = -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6
	cK = int32(*(*int8)(unsafe.Add(a, uint32(l0+12))))
	if a6 < cK {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, ai)
	a = m.M
	Fn12440(m)
	a = m.M
	a7 = Fn12344(m, a4)
	a = m.M
	if a7 != 0 {
		goto O
	}
	a8 = 0
P:
	cL = *(*int32)(unsafe.Add(a, _consts[77]))
	if ai != 0 {
		goto Q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cu = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aI = cu
	goto L
a:
	m.G0 = b + 112
	return d
N:
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if v != 0 {
		goto R
	}
	a0 = aM
	ag = 16873088
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if a1 != 0 {
		goto T
	}
	a2 = 1
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	x = cJ
	y = a2
	k = ag
	goto k
R:
	cv = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&16 != 0 {
		goto V
	}
	cx = m.G0
	j = cx - 16
	m.G0 = j
	cy = *(*int32)(unsafe.Add(a, _consts[19]))
	if v != 20198636 {
		goto W
	}
	aN = 16920033
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17048612
	*(*int32)(unsafe.Add(a, uint32(j))) = 16984785
	cB = Fn4103(m, cy, 16847981, j)
	a = m.M
	m.G0 = j + 16
	d = t
	goto a
V:
	c = Fn3114(m, v, b+108)
	a = m.M
	if c == 0 {
		d = t
		goto a
	}
	if c&3 == 0 {
		q = c
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cC != 0 {
		goto Y
	}
	aY = c - c
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == cH {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, cI, 16867040)
	a = m.M
	d = t
	goto a
W:
	cz = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	aN = cA
	goto X
aa:
	aZ = aL + -2
	if aZ == 0 {
		x = ac
		y = aK
		k = c
		goto k
	}
	a0 = aZ
	ag = c
	goto S
f:
	aY = w - c
	goto Z
e:
	aP = q + -5
	aQ = q + -4
ab:
	aR = 4
	aS = aP + aR
	ae = aQ + aR
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = ae
		goto ab
	}
	aV = aS
	af = ae
ac:
	aW = 1
	aX = aV + aW
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cG != 0 {
		aV = aX
		af = af + aW
		goto ac
	}
	w = aX
	goto f
Y:
	G = c + 1
	if G&3 == 0 {
		q = G
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cD == 0 {
		w = G
		goto f
	}
	H = c + 2
	if H&3 == 0 {
		q = H
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cE == 0 {
		w = H
		goto f
	}
	aO = 3
	I = c + aO
	if I&aO == 0 {
		q = I
		goto e
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cF == 0 {
		w = I
		goto f
	}
	ad = c + 4
	if ad&3 != 0 {
		w = ad
		goto f
	}
	q = ad
	goto e
T:
	ah = Fn2163(m, a1)
	a = m.M
	if ah < 0 {
		d = t
		goto a
	}
	if a0 == 1 {
		x = ac
		y = ah
		k = ag
		goto k
	}
	a2 = ah
	goto U
l:
	cP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cP != 20150792 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, _consts[78]))
	z = Fn3052(m, 16860708)
	a = m.M
	if z != 0 {
		goto ad
	}
	bi = -1
ae:
	if bi == 0 {
		goto t
	}
	d = -1
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[77])) = a7
	a8 = -1
	goto P
af:
	a9 = l0 + 16
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn2365(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	if -1 < a8 {
		goto l
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = cL
	cN = *(*int32)(unsafe.Add(a, _consts[79]))
	cO = Fn4139(m, cN, ba, ba)
	a = m.M
	d = -1
	goto a
Q:
	Fn4781(m, ai)
	a = m.M
	goto af
t:
	bj = 0
	cR = m.G0
	L = cR - 16
	m.G0 = L
	cS = Fn1653(m, f, L+12)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cT == bj {
		A = cS
		goto ag
	}
	cU = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, cU, 16791302)
	a = m.M
	A = -1
ag:
	m.G0 = L + 16
	if -1 < A {
		bz = bj
		goto u
	}
	bk = 0
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(cV+88)))
	if bl == bk {
		bm = bk
		goto ah
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = cW
ah:
	if bm != 0 {
		goto ai
	}
	cX = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, cX, 16860602)
	a = m.M
	d = -1
	goto a
ad:
	aj = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[78]))
	if bb != 0 {
		goto aj
	}
	bc = cQ
ak:
	bd = 0
	J = Fn3416(m, z, bc, 1, bd, bd)
	a = m.M
	if J != 0 {
		goto al
	}
	K = -1
m:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto v
	}
	Fn2144(m, z)
	a = m.M
v:
	bi = K
	goto ae
al:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		K = aj
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		K = aj
		goto m
	}
	Fn2144(m, J)
	a = m.M
	K = aj
	goto m
aj:
	bc = bb
	goto ak
u:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bA == 0 {
		goto c
	}
	an = 0
	e = l0 + 12
	ao = k + 1
	bB = bA
	n = an
	o = an
	P = an
am:
	bC = bB & 255
	switch bC + -97 {
	case 0:
		goto an
	case 1:
		R = n
		S = o
		ap = P
		goto n
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21:
		goto ao
	case 17:
		goto ap
	case 22:
		goto aq
	case 23:
		goto ar
	default:
	}
	if bC == 43 {
		goto as
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	dm = *(*int32)(unsafe.Add(a, _consts[22]))
	dn = Fn4103(m, dm, 16855111, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = -1
w:
	cp = l0 + 16
	eI = *(*int32)(unsafe.Add(a, uint32(cp)))
	Fn2365(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	i = -1
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		d = i
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		d = i
		goto a
	}
	Fn2144(m, Z)
	a = m.M
	d = i
	goto a
ai:
	bn = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = cY + 88
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	if N == bn {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto o
	}
	Fn2144(m, N)
	a = m.M
o:
	ak = b + 108
	if f != 0 {
		goto at
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bs
	if bs != 0 {
		goto x
	}
	Fn2144(m, al)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	B = 1
h:
	if B == 0 {
		d = -1
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = df + 16
	goto u
at:
	g = Fn6806(m, f)
	a = m.M
	if g == 0 {
		B = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&8 == 0 {
		goto au
	}
	l = g
av:
	dc = *(*int32)(unsafe.Add(a, uint32(l+8)))
	dd = Fn12685(m, l+16)
	a = m.M
	if dc == dd {
		goto aw
	}
	bw = 0
	de = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, de, 16912549)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		am = bw
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		am = bw
		goto p
	}
	Fn2144(m, l)
	a = m.M
	B = 0
	goto h
au:
	c1 = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	if c2 == c1 {
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81])))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	c5 = Fn3092(m, g, c3, c4)
	a = m.M
	O = c5
y:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto z
	}
	Fn2144(m, g)
	a = m.M
z:
	if O != 0 {
		l = O
		goto av
	}
	B = 0
	goto h
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[83])))
	if bt != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
		c7 = Fn3093(m, g, bt, c6)
		a = m.M
		O = c7
		goto y
	}
	c8 = Fn4789(m, r)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+76)))
	da = Fn3094(m, c9)
	a = m.M
	db = Fn3090(m, g, da, 0)
	a = m.M
	O = db
	goto y
p:
	B = am
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	am = 131072
	goto p
c:
	eH = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, eH, 16804240)
	a = m.M
	goto b
ay:
	if S == 0 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if bE&2 != 0 {
		goto az
	}
	bF = 268435456
aA:
	bG = 6
	if bE&bG == bG {
		goto aB
	}
	bH = bF
aC:
	aq = bH | R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	bI = b + 64
	ds = m.G0
	bJ = 16
	ar = ds - bJ
	m.G0 = ar
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bI
	du = Fn5018(m, dt, 16889973, 16897744, bI)
	a = m.M
	m.G0 = ar + bJ
	if du < 0 {
		goto b
	}
	if A < 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	bK = l0 + 12
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dw = dv&127 | y<<7
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(dw)
aE:
	aB = l0 + 16
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2365(m, ea)
	a = m.M
	b2 = Fn2362(m, 144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2
	if b2 != 0 {
		goto aF
	}
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = Fn1132(m, eb)
	a = m.M
i:
	if 0 <= A {
		goto b
	}
aG:
	cb = l0 + 8
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ey < 0 {
		goto w
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = eA + 88
	X = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cd < 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = -1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, aE)
	a = m.M
	Fn12440(m)
	a = m.M
	ce = Fn12344(m, cd)
	a = m.M
	if ce != 0 {
		goto aI
	}
	cf = 0
aJ:
	eB = *(*int32)(unsafe.Add(a, _consts[77]))
	if aE != 0 {
		goto aK
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bD != 0 {
		ao = ao + 1
		bB = bD
		n = R
		o = S
		P = ap
		goto am
	}
	goto ay
as:
	if P != 0 {
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dr = dq | 6
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dr)
	R = n
	S = o
	ap = 1
	goto n
j:
	R = Q
	S = 1
	ap = P
	goto n
aL:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dp = do | 5
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dp)
	Q = n | 20480
	goto j
an:
	if o != 0 {
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dl = dk | 12
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dl)
	Q = n | 4097
	goto j
aq:
	if o != 0 {
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dj = di | 68
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dj)
	Q = n | 36864
	goto j
ap:
	if o != 0 {
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dh = dg | 2
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dh)
	Q = n
	goto j
ar:
	if o == 0 {
		goto aL
	}
	goto c
az:
	bF = 67108864
	goto aA
aB:
	bH = 335544320
	goto aC
aD:
	bL = l0 + 12
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dy = dx | 128
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dy)
	if y == 0 {
		dz = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, dz, 16922272)
		a = m.M
		goto b
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = dA
	if x != 20198636 {
		goto aM
	}
	bM = l0 + 8
aN:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 438
	dB = m.G0
	at = dB - 16
	m.G0 = at
	bN = Fn12405(m, bz, at+12, 20539868, 20539872, 1)
	a = m.M
	bO = -1
	if bN != bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 44
	bP = bO
aP:
	m.G0 = at + 16
	*(*int32)(unsafe.Add(a, uint32(bM))) = bP
	if as != 0 {
		goto aQ
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bZ = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d5+88)))
	if b0 == bZ {
		b1 = bZ
		goto aS
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = d6
aS:
	if b1 != 0 {
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d7
	d8 = *(*int32)(unsafe.Add(a, _consts[22]))
	d9 = Fn4103(m, d8, 16958363, b+32)
	a = m.M
	goto b
A:
	dZ = m.G0
	s = dZ - 32
	m.G0 = s
	if D == 0 {
		goto aT
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d0 != -1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	bX = Fn12311(m, U, 1, s+16)
	a = m.M
	if bX == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bX & 1
aU:
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d1 != 0 {
		W = 0
		goto q
	}
aT:
	V = 0
	aA = Fn12311(m, U, 1, V)
	a = m.M
	if aA < V {
		goto B
	}
	bY = aA | 1
	if bY == aA {
		W = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	d2 = Fn12311(m, U, 2, s)
	a = m.M
	if -1 < d2 {
		W = V
		goto q
	}
B:
	d3 = *(*int32)(unsafe.Add(a, _consts[79]))
	d4 = Fn4141(m, d3)
	a = m.M
	W = -1
q:
	m.G0 = s + 32
	if 0 <= W {
		goto aE
	}
	goto aG
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	bR = b + 48
	dP = m.G0
	bS = 16
	ax = dP - bS
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bR
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn868(m, dQ, x, 16898118, bR)
	a = m.M
	m.G0 = ax + bS
	if h == 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+87))))
	if dS&1 != 0 {
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto C
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto C
	}
	Fn2144(m, h)
	a = m.M
C:
	dT = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, dT, 16867912)
	a = m.M
	goto b
D:
	if au <= -1 {
		goto aW
	}
	D = 20429488
	U = au
	goto A
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[84]))
	dD = Fn12381(m, bN, dC, aq)
	a = m.M
	bP = dD
	goto aP
aX:
	au = *(*int32)(unsafe.Add(a, uint32(bM)))
	if -1 < au {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, _consts[77]))
	if dE != 27 {
		goto D
	}
	dF = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	av = C + 12
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ&16 == dF {
		goto aY
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dG & -17
	Fn4219(m, C)
	a = m.M
aY:
	if bQ&8 == 0 {
		goto E
	}
	dH = Fn4282(m, C)
	a = m.M
	if 0 <= dH {
		goto E
	}
	aw = -1
F:
	if aw == 0 {
		goto aN
	}
	goto b
aQ:
	Fn4781(m, as)
	a = m.M
	goto aX
E:
	dI = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dJ = Fn4829(m)
	a = m.M
	if dJ == 0 {
		goto G
	}
	dK = Fn4809(m)
	a = m.M
	if dI != dK {
		goto G
	}
	dL = Fn6924(m, C)
	a = m.M
	if !(0 <= dL) {
		aw = -1
		goto F
	}
G:
	aw = 0
	goto F
aW:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[79]))
	dO = Fn4139(m, dN, f, dM)
	a = m.M
	goto b
aV:
	dU = m.G0
	T = dU - 16
	m.G0 = T
	dV = Fn1653(m, h, T+12)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dW == 0 {
		ay = dV
		goto aZ
	}
	dX = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, dX, 16791302)
	a = m.M
	ay = -1
aZ:
	m.G0 = T + 16
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ay
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		az = ay
		goto a0
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto a1
	}
	Fn2144(m, h)
	a = m.M
a1:
	dY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = dY
a0:
	if az <= -1 {
		goto aR
	}
	D = 0
	U = az
	goto A
aF:
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, aC)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	ef = Fn12319(m, ed, ee)
	a = m.M
	if aC != 0 {
		goto a2
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if -1 < ef {
		goto a4
	}
	eg = *(*int32)(unsafe.Add(a, _consts[77]))
	if eg != 8 {
		goto a5
	}
	b3 = 0
	eh = *(*int32)(unsafe.Add(a, _consts[79]))
	ei = Fn4139(m, eh, b3, b3)
	a = m.M
	goto i
a2:
	Fn4781(m, aC)
	a = m.M
	goto a3
H:
	b5 = 0
	ep = Fn2171(m, l0, 20294932, f)
	a = m.M
	if ep < b5 {
		goto i
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if eq&8 == 0 {
		i = b5
		goto g
	}
	aD = 0
	er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	es = Fn4272(m)
	a = m.M
	aH = Fn12330(m, er, 0, 2)
	a = m.M
	Fn4273(m, es)
	a = m.M
	b6 = l0 + 12
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7&32 == 0 {
		goto a6
	}
	if -1 < aH {
		goto a7
	}
	b8 = 0
a8:
	et = b7&207 | b8
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(et)
a6:
	if -1 < aH {
		cs = aH
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, _consts[77]))
	if eu == 70 {
		cs = 0
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, _consts[79]))
	ew = Fn4141(m, ev)
	a = m.M
	E = ew
a9:
	if E == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		i = aD
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		i = aD
		goto g
	}
	Fn2144(m, E)
	a = m.M
	i = aD
	goto g
a5:
	b4 = l0 + 16
	eo = *(*int32)(unsafe.Add(a, uint32(b4)))
	Fn2365(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	goto H
a4:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+24)))
	if ek&61440 != 16384 {
		goto H
	}
	el = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = 31
	em = *(*int32)(unsafe.Add(a, _consts[79]))
	en = Fn4139(m, em, f, el)
	a = m.M
	goto i
ba:
	E = ex
	goto a9
a7:
	b8 = 16
	goto a8
I:
	ex = Fn1669(m, cs)
	a = m.M
	goto ba
r:
	if X == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = aF + 88
	p = *(*int32)(unsafe.Add(a, uint32(cj)))
	if p != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = X
J:
	goto w
aH:
	ci = l0 + 16
	eF = *(*int32)(unsafe.Add(a, uint32(ci)))
	Fn2365(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	goto r
aI:
	*(*int32)(unsafe.Add(a, _consts[77])) = ce
	cf = -1
	goto aJ
bc:
	cg = l0 + 16
	eC = *(*int32)(unsafe.Add(a, uint32(cg)))
	Fn2365(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	if -1 < cf {
		goto r
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = eB
	eD = *(*int32)(unsafe.Add(a, _consts[79]))
	eE = Fn4139(m, eD, ch, ch)
	a = m.M
	goto r
aK:
	Fn4781(m, aE)
	a = m.M
	goto bc
d:
	goto J
bb:
	eG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if eG == 0 {
		goto bd
	}
	aG = aF + 88
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	Fn1104(m, p, X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = p
	if Y == ck {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto d
	}
	Fn2144(m, Y)
	a = m.M
	goto J
bd:
	*(*int32)(unsafe.Add(a, uint32(aF+88))) = X
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
	goto d
}
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ba, D, s, ab, K, ac, L, G, bb, bc, ad, g, bd, be, bf, H int32
	var bg, E, ae, b, d, I, af, J, N, bh, bi, O, ag, P, Q, bj int32
	var ah, bk, ai, F, A, R, aj, bl, r, bm, bn, bo, bp, ak, bq, al int32
	var S, t, am, an, br, B, bs, ao, ap, aq, bt, ar, h, bu, bv, as int32
	var at, au, u, av, aw, bw, bx, ax, T, by, bz, bA, ay, i, bB, bC int32
	var bD, U, az, v, aA, aB, bE, aC, bF, aD, V, bG, bH, bI, aE, j int32
	var bJ, bK, bL, w, aF, aG, bM, bN, aH, W, bO, bP, bQ, aI, k, bR int32
	var bS, bT, c, e, aJ, l, bU, aK, bV, aL, aM, x, aN, aO, bW, aP int32
	var bX, aQ, X, bY, bZ, b0, aR, n, b1, b2, b3, aS, y, aT, aU, b4 int32
	var aV, b5, aW, Y, b6, b7, b8, aX, o, b9, ca, cb, z, aY, aZ, cc int32
	var cd, a0, Z, ce, cf, cg, a1, p, ch, ci, cj, ck, cl, q int32
	var cm, cn, a2, co, aa, cp, a3, a4, a5, a6, f, C, a7, a8, a9 int64
	var cq float32
	_, _, _, _, _, _, _, _ = be, bv, bC, bK, bS, b2, ca, ci
	ba = m.G0
	D = ba - 16
	m.G0 = D
	if l4 == 0 {
		goto c
	}
	s = l4
h:
	ab = *(*int32)(unsafe.Add(a, uint32(s+516)))
	if ab != 0 {
		s = ab
		goto h
	}
	K = 0
	ac = *(*int32)(unsafe.Add(a, uint32(s+592)))
	if 4294966647 < uint32(ac) {
		G = K
		goto i
	}
	cm = *(*int64)(unsafe.Add(a, uint32(s+608)))
	L = ac + 648
	if uint64(base.I64_extend_i32_u(L)) < uint64(cm) {
		goto c
	}
	cn = *(*int64)(unsafe.Add(a, uint32(s+560)))
	cq = *(*float32)(unsafe.Add(a, uint32(s+604)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(L), base.F32_convert_i64_u(cn)), cq) == 0 {
		goto c
	}
	G = L
i:
	bb = *(*int32)(unsafe.Add(a, uint32(s+600)))
	if bb == 0 {
		q = K
		goto a
	}
	bc = m.G0
	ad = 48
	g = bc - ad
	m.G0 = g
	a2 = *(*int64)(unsafe.Add(a, uint32(s+560)))
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 1310
	*(*int32)(unsafe.Add(a, uint32(g+28))) = G
	*(*int32)(unsafe.Add(a, uint32(g+24))) = G
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 648
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(g+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(G), base.F32_convert_i64_u(a2)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	bd = *(*int32)(unsafe.Add(a, _consts[85]))
	be = Fn12634(m, bd, 17058643, g)
	a = m.M
	m.G0 = g + ad
	q = K
a:
	m.G0 = D + 16
	return q
c:
	if l1 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = m.T0[bf].(func(*base.Module, int32) int32)(m, 648)
	a = m.M
	if H != 0 {
		goto k
	}
	q = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ae
	d = b + 8
	if d != 0 {
		goto l
	}
	q = 0
	goto a
j:
	E = Fn12723(m, 648)
	a = m.M
	if E != 0 {
		goto m
	}
	q = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(H))) = 640
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(H+20))) = co
	bg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = bg
	b = H
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = 640
	*(*int32)(unsafe.Add(a, uint32(E+24))) = 4452
	*(*int32)(unsafe.Add(a, uint32(E+20))) = 2033
	ae = 2034
	b = E
	goto d
l:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b+616))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+608))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+600))) = aa
	if l4 != 0 {
		goto n
	}
	I = 16988283
	Fn12408(m)
	a = m.M
	af = Fn12678(m, I, 61)
	a = m.M
	if af != I {
		goto o
	}
	A = 0
p:
	if A == 0 {
		S = 0
		goto e
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = R
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = R
	aj = D + 12
	bl = m.G0
	r = bl - 128
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	Fn12665(m, r, 0)
	a = m.M
	cp = Fn12667(m, r, 10, 1, 4294967295)
	a = m.M
	if aj == R {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+104))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + (bm - bn) + bo
q:
	m.G0 = r + 128
	bp = *(*int32)(unsafe.Add(a, _consts[77]))
	if bp != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ak == A {
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bq == 0 {
		S = base.I32_wrap_i64(cp)
		goto e
	}
f:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = al
	S = al
e:
	*(*int64)(unsafe.Add(a, uint32(b+616))) = 67108864
	*(*int32)(unsafe.Add(a, uint32(b+612))) = 1120403456
	*(*int32)(unsafe.Add(a, uint32(b+608))) = S
	*(*int64)(unsafe.Add(a, uint32(b+568))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+524))) = 0
r:
	t = d
s:
	am = *(*int32)(unsafe.Add(a, uint32(t+516)))
	if am != 0 {
		t = am
		goto s
	}
	an = t + 592
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	B = br + 648
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	bs = *(*int32)(unsafe.Add(a, uint32(t+600)))
	if uint32(bs) < 2 {
		goto t
	}
	ao = t + 596
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(B) <= uint32(ap) {
		aq = ap
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	aq = B
u:
	bt = m.G0
	ar = 48
	h = bt - ar
	m.G0 = h
	a3 = *(*int64)(unsafe.Add(a, uint32(t+560)))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = 1395
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aq
	*(*int32)(unsafe.Add(a, uint32(h+24))) = B
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 648
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(h+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(B), base.F32_convert_i64_u(a3)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	bu = *(*int32)(unsafe.Add(a, _consts[85]))
	bv = Fn12634(m, bu, 17058643, h)
	a = m.M
	m.G0 = h + ar
t:
	as = 16
	*(*int32)(unsafe.Add(a, uint32(b+416))) = as
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = at
	*(*int32)(unsafe.Add(a, uint32(b+as))) = at
	au = Fn8243(m, d, 256, 1405)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+428))) = au
	if au != 0 {
		goto v
	}
	u = d
w:
	av = *(*int32)(unsafe.Add(a, uint32(u+516)))
	if av != 0 {
		u = av
		goto w
	}
	aw = u + 592
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = bx + 8
	T = bw - ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = T
	by = *(*int32)(unsafe.Add(a, uint32(u+600)))
	if !(uint32(by) < 2) {
		bz = *(*int32)(unsafe.Add(a, uint32(u+596)))
		bA = m.G0
		ay = 48
		i = bA - ay
		m.G0 = i
		a4 = *(*int64)(unsafe.Add(a, uint32(u+560)))
		*(*int32)(unsafe.Add(a, uint32(i+40))) = 1407
		*(*int32)(unsafe.Add(a, uint32(i+28))) = bz
		*(*int32)(unsafe.Add(a, uint32(i+24))) = T
		*(*int32)(unsafe.Add(a, uint32(i+20))) = ax
		*(*int32)(unsafe.Add(a, uint32(i+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(i+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(T), base.F32_convert_i64_u(a4)))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = a4
		*(*int32)(unsafe.Add(a, uint32(i))) = u
		bB = *(*int32)(unsafe.Add(a, _consts[85]))
		bC = Fn12634(m, bB, 17058643, i)
		a = m.M
		m.G0 = i + ay
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[bD].(func(*base.Module, int32))(m, b)
	a = m.M
	q = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+524))) = l4
	goto r
o:
	J = 0
	N = af - I
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[86]))))
	if bh != 0 {
		F = J
		goto b
	}
	bi = 0
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	if O == bi {
		F = J
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag == 0 {
		F = J
		goto b
	}
	P = ag
	Q = O + 4
x:
	bj = Fn12687(m, I, P, N)
	a = m.M
	if bj != 0 {
		goto y
	}
	ah = P + N
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bk == 61 {
		goto z
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ai != 0 {
		P = ai
		Q = Q + 4
		goto x
	}
	F = J
b:
	A = F
	goto p
z:
	F = ah + 1
	goto b
v:
	U = Fn8243(m, d, 1024, 1410)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+72))) = U
	if U != 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+428)))
	if az == 0 {
		goto B
	}
	v = d
C:
	aA = *(*int32)(unsafe.Add(a, uint32(v+516)))
	if aA != 0 {
		v = aA
		goto C
	}
	aB = v + 592
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = az + -8
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bF + 8
	V = bE - aD
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	bG = *(*int32)(unsafe.Add(a, uint32(v+600)))
	if !(uint32(bG) < 2) {
		bH = *(*int32)(unsafe.Add(a, uint32(v+596)))
		bI = m.G0
		aE = 48
		j = bI - aE
		m.G0 = j
		a5 = *(*int64)(unsafe.Add(a, uint32(v+560)))
		*(*int32)(unsafe.Add(a, uint32(j+40))) = 1412
		*(*int32)(unsafe.Add(a, uint32(j+28))) = bH
		*(*int32)(unsafe.Add(a, uint32(j+24))) = V
		*(*int32)(unsafe.Add(a, uint32(j+20))) = aD
		*(*int32)(unsafe.Add(a, uint32(j+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(j+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(V), base.F32_convert_i64_u(a5)))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = a5
		*(*int32)(unsafe.Add(a, uint32(j))) = v
		bJ = *(*int32)(unsafe.Add(a, _consts[85]))
		bK = Fn12634(m, bJ, 17058643, j)
		a = m.M
		m.G0 = j + aE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[bL].(func(*base.Module, int32))(m, aC)
	a = m.M
B:
	w = d
D:
	aF = *(*int32)(unsafe.Add(a, uint32(w+516)))
	if aF != 0 {
		w = aF
		goto D
	}
	aG = w + 592
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bN + 8
	W = bM - aH
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	bO = *(*int32)(unsafe.Add(a, uint32(w+600)))
	if !(uint32(bO) < 2) {
		bP = *(*int32)(unsafe.Add(a, uint32(w+596)))
		bQ = m.G0
		aI = 48
		k = bQ - aI
		m.G0 = k
		a6 = *(*int64)(unsafe.Add(a, uint32(w+560)))
		*(*int32)(unsafe.Add(a, uint32(k+40))) = 1413
		*(*int32)(unsafe.Add(a, uint32(k+28))) = bP
		*(*int32)(unsafe.Add(a, uint32(k+24))) = W
		*(*int32)(unsafe.Add(a, uint32(k+20))) = aH
		*(*int32)(unsafe.Add(a, uint32(k+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(k+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(W), base.F32_convert_i64_u(a6)))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = a6
		*(*int32)(unsafe.Add(a, uint32(k))) = w
		bR = *(*int32)(unsafe.Add(a, _consts[85]))
		bS = Fn12634(m, bR, 17058643, k)
		a = m.M
		m.G0 = k + aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[bT].(func(*base.Module, int32))(m, b)
	a = m.M
	q = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = U + 1024
	if l3 != 0 {
		aJ = l3
		goto E
	}
	c = Fn8243(m, d, 192, 7865)
	a = m.M
	if c == 0 {
		goto F
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c+96))) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c+88))) = f
	*(*int64)(unsafe.Add(a, uint32(c+80))) = f
	*(*int64)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+100))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = f
	*(*int32)(unsafe.Add(a, uint32(c+120))) = e
	*(*int32)(unsafe.Add(a, uint32(c+124))) = d
	*(*int64)(unsafe.Add(a, uint32(c+8))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c+28))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = d
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int64)(unsafe.Add(a, uint32(c+68))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	*(*int32)(unsafe.Add(a, uint32(c+60))) = e
	*(*int32)(unsafe.Add(a, uint32(c+76))) = d
	*(*int64)(unsafe.Add(a, uint32(c+140))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+136))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c+148))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = f
	*(*uint8)(unsafe.Add(a, uint32(c+160))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c+164))) = f
	*(*int64)(unsafe.Add(a, uint32(c+172))) = f
	*(*int64)(unsafe.Add(a, uint32(c+180))) = f
	*(*int32)(unsafe.Add(a, uint32(c+188))) = e
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 1
	aJ = c
E:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b+412))) = l
	*(*int32)(unsafe.Add(a, uint32(b+392))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+404))) = l
	*(*int32)(unsafe.Add(a, uint32(b+340))) = l
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+512))) = C
	bU = 33
	*(*uint8)(unsafe.Add(a, uint32(b+520))) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l
	*(*int32)(unsafe.Add(a, uint32(b+152))) = l
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b+464))) = C
	aK = b + 256
	*(*int32)(unsafe.Add(a, uint32(aK))) = l
	*(*int64)(unsafe.Add(a, uint32(b+472))) = C
	*(*int32)(unsafe.Add(a, uint32(b+480))) = l
	*(*int64)(unsafe.Add(a, uint32(b+432))) = C
	*(*uint8)(unsafe.Add(a, uint32(b+440))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b+484))) = d
	*(*int32)(unsafe.Add(a, uint32(b+504))) = l
	*(*int64)(unsafe.Add(a, uint32(b+496))) = C
	*(*int64)(unsafe.Add(a, uint32(b+488))) = C
	*(*int32)(unsafe.Add(a, uint32(b+508))) = d
	Fn8244(m, d, l0)
	a = m.M
	if l0 == l {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bV != 0 {
		goto g
	}
	if l3 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+392))) = 0
G:
	Fn8245(m, d)
	a = m.M
	q = 0
	goto a
g:
	if l2 == 0 {
		goto H
	}
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b+260))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 19573172
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b+520))) = uint8(cl)
	q = d
	goto a
F:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b+392))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if aM == aL {
		goto I
	}
	x = d
J:
	aN = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if aN != 0 {
		x = aN
		goto J
	}
	aO = x + 592
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = aM + -8
	bX = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bX + 8
	X = bW - aQ
	*(*int32)(unsafe.Add(a, uint32(aO))) = X
	bY = *(*int32)(unsafe.Add(a, uint32(x+600)))
	if !(uint32(bY) < 2) {
		bZ = *(*int32)(unsafe.Add(a, uint32(x+596)))
		b0 = m.G0
		aR = 48
		n = b0 - aR
		m.G0 = n
		a7 = *(*int64)(unsafe.Add(a, uint32(x+560)))
		*(*int32)(unsafe.Add(a, uint32(n+40))) = 1423
		*(*int32)(unsafe.Add(a, uint32(n+28))) = bZ
		*(*int32)(unsafe.Add(a, uint32(n+24))) = X
		*(*int32)(unsafe.Add(a, uint32(n+20))) = aQ
		*(*int32)(unsafe.Add(a, uint32(n+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(n+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(X), base.F32_convert_i64_u(a7)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = a7
		*(*int32)(unsafe.Add(a, uint32(n))) = x
		b1 = *(*int32)(unsafe.Add(a, _consts[85]))
		b2 = Fn12634(m, b1, 17058643, n)
		a = m.M
		m.G0 = n + aR
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[b3].(func(*base.Module, int32))(m, aP)
	a = m.M
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b+428)))
	if aS == 0 {
		goto K
	}
	y = d
L:
	aT = *(*int32)(unsafe.Add(a, uint32(y+516)))
	if aT != 0 {
		y = aT
		goto L
	}
	aU = y + 592
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aS + -8
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b5 + 8
	Y = b4 - aW
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	b6 = *(*int32)(unsafe.Add(a, uint32(y+600)))
	if !(uint32(b6) < 2) {
		b7 = *(*int32)(unsafe.Add(a, uint32(y+596)))
		b8 = m.G0
		aX = 48
		o = b8 - aX
		m.G0 = o
		a8 = *(*int64)(unsafe.Add(a, uint32(y+560)))
		*(*int32)(unsafe.Add(a, uint32(o+40))) = 1424
		*(*int32)(unsafe.Add(a, uint32(o+28))) = b7
		*(*int32)(unsafe.Add(a, uint32(o+24))) = Y
		*(*int32)(unsafe.Add(a, uint32(o+20))) = aW
		*(*int32)(unsafe.Add(a, uint32(o+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(o+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Y), base.F32_convert_i64_u(a8)))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = a8
		*(*int32)(unsafe.Add(a, uint32(o))) = y
		b9 = *(*int32)(unsafe.Add(a, _consts[85]))
		ca = Fn12634(m, b9, 17058643, o)
		a = m.M
		m.G0 = o + aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[cb].(func(*base.Module, int32))(m, aV)
	a = m.M
K:
	z = d
M:
	aY = *(*int32)(unsafe.Add(a, uint32(z+516)))
	if aY != 0 {
		z = aY
		goto M
	}
	aZ = z + 592
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = cd + 8
	Z = cc - a0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z
	ce = *(*int32)(unsafe.Add(a, uint32(z+600)))
	if !(uint32(ce) < 2) {
		cf = *(*int32)(unsafe.Add(a, uint32(z+596)))
		cg = m.G0
		a1 = 48
		p = cg - a1
		m.G0 = p
		a9 = *(*int64)(unsafe.Add(a, uint32(z+560)))
		*(*int32)(unsafe.Add(a, uint32(p+40))) = 1425
		*(*int32)(unsafe.Add(a, uint32(p+28))) = cf
		*(*int32)(unsafe.Add(a, uint32(p+24))) = Z
		*(*int32)(unsafe.Add(a, uint32(p+20))) = a0
		*(*int32)(unsafe.Add(a, uint32(p+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(p+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Z), base.F32_convert_i64_u(a9)))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = a9
		*(*int32)(unsafe.Add(a, uint32(p))) = z
		ch = *(*int32)(unsafe.Add(a, _consts[85]))
		ci = Fn12634(m, ch, 17058643, p)
		a = m.M
		m.G0 = p + a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.T0[cj].(func(*base.Module, int32))(m, b)
	a = m.M
	q = 0
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 19571280
	q = d
	goto a
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, aP, b, K, b4, am, b5, b6, aQ, aR, aS, aT, aU, p, an, aV int32
	var b7, b8, aW, b9, L, aX, ca, cb, cc, aY, cd, G, aZ, N, B, a0 int32
	var a1, a2, a3, a4, q, ao, a5, ce, cf, a6, cg, O, a7, ch, ci, cj int32
	var a8, ck, H, a9, P, C, ba, ap, bb, cl, cm, cn, bc, aq, bd, Q int32
	var ar, R, co, cp, cq, cr, be, bf, bg, t, as, cs, ct, S, bh, bi int32
	var cu, cv, bj, bk, bl, I, T, cw, bm, at, bn, u, bo, cx, cy, cz int32
	var bp, bq, br, A, au, av, cA, cB, cC, cD, bs, cE, bt, bu, g, U int32
	var D, aw, cF, cG, cH, cI, bv, bw, cJ, bx, v, w, l, by, ax, bz int32
	var cK, cL, cM, cN, bA, V, bB, cO, cP, cQ, bC, ay, bD, bE, x, az int32
	var n, aA, cR, cS, cT, cU, bF, cV, bG, bH, h, W, aB, cW, cX, cY int32
	var cZ, bI, bJ, c0, bK, i, j, y, bL, bM, bN, c1, bO, bP, c2, c3 int32
	var c4, X, bQ, bR, bS, Y, c, o, Z, aa, c5, c6, c7, bT, z, aC int32
	var ab, aD, c8, bU, aE, bV, c9, da, e, ac, aF, ad, aG, db, dc, dd int32
	var bW, bX, bY, d, ae, aH, af, aI, de, df, dg, k, r, s, dh, bZ int32
	var b0, di, aJ, aK, E, F, aL, aM, ag, ah, ai, aj, ak, b1, al, aN int32
	var f, J, b2, b3 int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	aO = l2 - l1
	if aO&1 == 0 {
		b = l2
		goto ak
	}
	aP = aO & -2
	if aP == 0 {
		goto al
	}
	b = l1 + aP
ak:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch K + -216 {
	case 0, 1, 2, 3:
		goto K
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto v
	case 39:
		goto am
	default:
	}
	if K == 0 {
		goto an
	}
v:
	bL = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bL))))
	bN = bL << (uint(bM) % 32)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[88]))))
	bO = 5
	bP = int32(uint32(bM)>>(uint(bO)%32)) << 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1<<(uint(bO)%32)|bP)+uint32(_consts[89])))
	if bN&c2 == 0 {
		goto ao
	}
	X = 18
L:
	bQ = 2
	bR = l1 + bQ
	bS = b - bR
	if bQ <= bS {
		goto ap
	}
	al = X
w:
	aN = 0 - al
M:
	return aN
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	return 15
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
N:
	X = 19
	goto L
K:
	if 4 <= b-l1 {
		goto f
	}
	return -2
an:
	am = -2
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b5+72))))
	switch b6 + am {
	case 0:
		goto aq
	default:
		goto f
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto K
	case 7:
		goto au
	case 8, 19:
		goto O
	case 9:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 17:
		goto ay
	case 18:
		goto az
	case 20, 22:
		X = 18
		goto L
	case 21, 23, 24, 25:
		goto N
	case 27:
		goto v
	case 28:
		goto aA
	case 29:
		goto aB
	case 30:
		goto aC
	case 33:
		goto aD
	case 34:
		goto aE
	}
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 253 < uint32(b4) {
		goto f
	}
	goto v
al:
	return -1
at:
	if 3 <= b-l1 {
		goto f
	}
	aN = am
	goto M
as:
	if b-l1 < 2 {
		aN = am
		goto M
	}
	goto f
ay:
	bE = 2
	x = l1 + bE
	az = b - x
	if bE <= az {
		goto aF
	}
	y = -1
g:
	return y
av:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 17
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 21
aC:
	bA = 2
	V = l1 + bA
	if bA <= b-V {
		goto aG
	}
	return -24
aB:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 23
ar:
	by = 2
	ax = l1 + by
	bz = b - ax
	if by <= bz {
		goto aH
	}
	return -26
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 25
aD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 38
aA:
	br = 2
	A = l1 + br
	au = b - A
	if br <= au {
		goto aI
	}
	l = -1
c:
	return l
O:
	bm = 2
	at = l1 + bm
	bn = b - at
	if bn < bm {
		J = at
		goto i
	}
	u = at
	bo = bn
aJ:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cx != 0 {
		J = u
		goto i
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cy))))
	switch cz + -9 {
	case 0:
		goto aK
	case 1, 12:
		goto P
	default:
		J = u
		goto i
	}
au:
	if l1+2 != b {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return -15
aq:
	ba = 2
	ap = l1 + ba
	if ba <= b-ap {
		goto aL
	}
	return -1
ax:
	a0 = 2
	a1 = l1 + a0
	a2 = -1
	a3 = b - a1
	if a3 < a0 {
		P = a2
		goto x
	}
	a4 = l0 + 72
	q = a1
	ao = a3
aM:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch a5 + -216 {
	case 0, 1, 2, 3:
		goto Q
	case 4, 5, 6, 7:
		goto l
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto y
	case 39:
		goto aN
	default:
	}
	if a5 != 0 {
		goto y
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+cf))))
	switch a6 {
	case 0, 1, 8:
		goto l
	default:
	case 6:
		goto aO
	case 7:
		goto Q
	case 12, 13:
		goto aP
	}
y:
	H = q + 2
z:
	a9 = b - H
	if 1 < a9 {
		q = H
		ao = a9
		goto aM
	}
	P = a2
x:
	C = P
j:
	return C
aw:
	aQ = 2
	aR = l1 + aQ
	aS = -1
	aT = b - aR
	if aT < aQ {
		N = aS
		goto A
	}
	aU = l0 + 72
	p = aR
	an = aT
aQ:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aV + -216 {
	case 0, 1, 2, 3:
		goto R
	case 4, 5, 6, 7:
		goto m
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto B
	case 39:
		goto aR
	default:
	}
	if aV != 0 {
		goto B
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aU+b8))))
	switch aW {
	case 0, 1, 8:
		goto m
	default:
	case 6:
		goto aS
	case 7:
		goto R
	case 12, 13:
		goto aT
	}
B:
	G = p + 2
C:
	aZ = b - G
	if 1 < aZ {
		p = G
		an = aZ
		goto aQ
	}
	N = aS
A:
	B = N
k:
	return B
aT:
	L = p + 2
	if 12 == aW {
		goto aU
	}
	G = L
	goto C
aV:
	G = p + 4
	goto C
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	B = 0
	goto k
R:
	if 4 <= uint32(an) {
		goto aW
	}
	B = -2
	goto k
aR:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if 253 < uint32(b7) {
		goto m
	}
	goto B
aS:
	if an == 2 {
		B = -2
		goto k
	}
	G = p + 3
	goto C
aW:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if b9&252 == 220 {
		goto aV
	}
	goto m
aU:
	if !(2 <= b-L) {
		B = -27
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	aX = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ca != 0 {
		N = aX
		goto A
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cb))))
	aY = (cc + -9) & 255
	if 22 <= uint32(aY) {
		N = aX
		goto A
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[90]))))
	B = cd
	goto k
aP:
	O = q + 2
	if 13 == a6 {
		goto aX
	}
	H = O
	goto z
aY:
	H = q + 4
	goto z
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	C = 0
	goto j
Q:
	if 4 <= uint32(ao) {
		goto aZ
	}
	C = -2
	goto j
aN:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if 253 < uint32(ce) {
		goto l
	}
	goto y
aO:
	if ao == 2 {
		C = -2
		goto j
	}
	H = q + 3
	goto z
aZ:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if cg&252 == 220 {
		goto aY
	}
	goto l
aX:
	if !(2 <= b-O) {
		C = -27
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	a7 = 0
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ch != 0 {
		P = a7
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a4+ci))))
	a8 = (cj + -9) & 255
	if 22 <= uint32(a8) {
		P = a7
		goto x
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[90]))))
	C = ck
	goto j
aL:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bb != 0 {
		goto a0
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cl+72))))
	bd = cm
a1:
	Q = bd & 255
	if 29 < uint32(Q) {
		goto S
	}
	if int32(1)<<(uint(Q)%32)&557842656 != 0 {
		goto a2
	}
	if Q == 15 {
		goto a3
	}
	if Q != 16 {
		goto S
	}
	ar = l1 + 4
	R = -1
	if b-ar < 2 {
		I = R
		goto n
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if co != 0 {
		goto a4
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cp+72))))
	switch cq + -20 {
	case 0:
		goto a5
	default:
	case 2, 4:
		goto a6
	case 7:
		goto a7
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar
a8:
	I = 0
n:
	T = I
D:
	return T
a0:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch bb + 40 {
	case 0, 1, 2, 3:
		bc = 7
		goto a9
	case 4, 5, 6, 7:
		goto ba
	default:
	case 39:
		goto bb
	}
bc:
	bc = 29
a9:
	aq = bc
T:
	bd = aq
	goto a1
bb:
	if uint32(cn) <= 4294967293 {
		goto bc
	}
	aq = 0
	goto T
ba:
	aq = 8
	goto T
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap
	return 0
a2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 29
a3:
	cw = Fn8511(m, l0, l1+4, b, l3)
	a = m.M
	return cw
a6:
	be = l1 + 6
	bf = b - be
	if bf < 2 {
		I = R
		goto n
	}
	bg = l0 + 72
	t = be
	as = bf
bd:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cs != 0 {
		goto o
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bg+ct))))
	if 30 < uint32(S) {
		goto o
	}
	if int32(1)<<(uint(S)%32)&20971520 != 0 {
		goto be
	}
	if int32(1)<<(uint(S)%32)&2098688 != 0 {
		goto U
	}
	if S != 30 {
		goto o
	}
	if uint32(as) < 4 {
		I = R
		goto n
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if bi != 0 {
		goto bf
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh))))
	bj = cu
bg:
	bk = bj & 255
	if 30 < uint32(bk) {
		goto U
	}
	if int32(1)<<(uint(bk)%32)&1075840512 != 0 {
		goto o
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	T = 16
	goto D
a5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 6
	T = 33
	goto D
a7:
	cr = Fn8531(m, l0, l1+6, b, l3)
	a = m.M
	T = cr
	goto D
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	goto a8
be:
	bl = as + -2
	if 1 < bl {
		t = t + 2
		as = bl
		goto bd
	}
	I = R
	goto n
bf:
	cv = Fn8481(m, bi, base.I32_extend8_s(bh))
	a = m.M
	bj = cv
	goto bg
P:
	bp = u + 2
	bq = bo + -2
	if 1 < bq {
		u = bp
		bo = bq
		goto aJ
	}
	J = bp
	goto i
aK:
	if u+2 == b {
		J = u
		goto i
	}
	goto P
aI:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch av + -216 {
	case 0, 1, 2, 3:
		goto V
	case 4, 5, 6, 7:
		goto E
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto F
	case 39:
		goto bh
	default:
	}
	if av == 0 {
		goto bi
	}
F:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[88]))))
	b2 = 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b2))))
	cE = *(*int32)(unsafe.Add(a, uint32(cD<<5|int32(uint32(bs)>>(uint(b2)%32))&28)+uint32(_consts[89])))
	if int32(uint32(cE)>>(uint(bs)%32))&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	l = w
	goto c
bj:
	g = bt
	U = bu
bk:
	D = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aw + -216 {
	case 0, 1, 2, 3:
		goto X
	case 4, 5, 6, 7:
		v = g
		w = D
		goto e
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto p
	case 39:
		goto bl
	default:
	}
	if aw != 0 {
		goto p
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cG))))
	switch cH + -6 {
	case 0:
		goto bm
	case 1:
		goto X
	default:
		v = g
		w = D
		goto e
	case 12:
		goto bn
	case 16, 18, 19, 20, 21:
		goto Y
	case 23:
		goto p
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
V:
	if uint32(au) < 4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
bp:
	if au != 2 {
		goto bq
	}
	l = -2
	goto c
W:
	bt = l1 + 4
	bu = b - bt
	if 2 <= bu {
		goto bj
	}
	l = -1
	goto c
bi:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cB+72))))
	switch cC + -6 {
	case 0:
		goto bp
	case 1:
		goto V
	default:
		goto E
	case 3, 4, 15, 24:
		v = A
		w = 22
		goto e
	case 16, 18:
		goto W
	case 23:
		goto F
	}
bh:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(cA) <= 253 {
		goto F
	}
	goto E
bq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	l = 0
	goto c
bo:
	l = -2
	goto c
bn:
	v = g + 2
	w = 28
	goto e
X:
	if 4 <= uint32(U) {
		v = g
		w = D
		goto e
	}
	l = -2
	goto c
bm:
	if U != 2 {
		v = g
		w = D
		goto e
	}
	l = -2
	goto c
br:
	l = -1
	goto c
Y:
	bx = U + -2
	if 1 < bx {
		g = g + 2
		U = bx
		goto bk
	}
	goto br
p:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[91]))))
	bv = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+bv))))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<5|int32(uint32(bw)>>3)&28)+uint32(_consts[89])))
	if int32(uint32(cJ)>>(uint(bw)%32))&bv == 0 {
		v = g
		w = D
		goto e
	}
	goto Y
bl:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(cF) <= 253 {
		goto p
	}
	v = g
	w = D
	goto e
aH:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cK != 0 {
		goto q
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if cL != 93 {
		goto q
	}
	if 4 <= uint32(bz) {
		goto bs
	}
	return -1
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	return 26
bs:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if cM != 0 {
		goto q
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if cN != 62 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 6
	return 34
aG:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if bB != 0 {
		goto bt
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cO+72))))
	bD = cP
bu:
	switch bD&255 + -9 {
	case 0, 1, 2, 12, 23, 26, 27:
		goto bv
	default:
	case 6:
		goto bw
	case 24:
		goto bx
	case 25:
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	return 0
bt:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch bB + 40 {
	case 0, 1, 2, 3:
		bC = 7
		goto bz
	case 4, 5, 6, 7:
		goto bA
	default:
	case 39:
		goto bB
	}
bC:
	bC = 29
bz:
	ay = bC
Z:
	bD = ay
	goto bu
bB:
	if uint32(cQ) <= 4294967293 {
		goto bC
	}
	ay = 0
	goto Z
bA:
	ay = 8
	goto Z
bv:
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	return 24
by:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 37
bw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 35
bx:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 4
	return 36
aF:
	n = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch aA + -216 {
	case 0, 1, 2, 3:
		goto aa
	case 4, 5, 6, 7:
		i = x
		j = n
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto r
	case 39:
		goto bD
	default:
	}
	if aA != 0 {
		goto r
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cS+72))))
	switch cT + -6 {
	case 0:
		goto bE
	case 1:
		goto aa
	default:
		i = x
		j = n
	case 16, 18:
		goto ab
	case 23:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	y = j
	goto g
bF:
	h = bG
	W = bH
bG:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aB + -216 {
	case 0, 1, 2, 3:
		goto ac
	case 4, 5, 6, 7:
		i = h
		j = n
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto s
	case 39:
		goto bH
	default:
	}
	if aB != 0 {
		goto s
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+cX))))
	switch cY + -6 {
	case 0:
		goto bI
	case 1:
		goto ac
	default:
		i = h
		j = n
		goto b
	case 3, 4, 5, 15, 24, 26, 30:
		goto bJ
	case 16, 18, 19, 20, 21:
		goto ad
	case 23:
		goto s
	}
aa:
	if 4 <= uint32(az) {
		i = x
		j = n
		goto b
	}
	y = -2
	goto g
bE:
	if az != 2 {
		i = x
		j = n
		goto b
	}
	y = -2
	goto g
ab:
	bG = l1 + 4
	bH = b - bG
	if 2 <= bH {
		goto bF
	}
	y = -20
	goto g
r:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[88]))))
	b3 = 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b3))))
	cV = *(*int32)(unsafe.Add(a, uint32(cU<<5|int32(uint32(bF)>>(uint(b3)%32))&28)+uint32(_consts[89])))
	if int32(uint32(cV)>>(uint(bF)%32))&1 == 0 {
		i = x
		j = n
		goto b
	}
	goto ab
bD:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(cR) <= 253 {
		goto r
	}
	i = x
	j = n
	goto b
bJ:
	i = h
	j = 20
	goto b
ac:
	if 4 <= uint32(W) {
		i = h
		j = n
		goto b
	}
	y = -2
	goto g
bI:
	if W != 2 {
		i = h
		j = n
		goto b
	}
	y = -2
	goto g
bK:
	y = -20
	goto g
ad:
	bK = W + -2
	if 1 < bK {
		h = h + 2
		W = bK
		goto bG
	}
	goto bK
s:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[91]))))
	bI = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+bI))))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ<<5|int32(uint32(bJ)>>3)&28)+uint32(_consts[89])))
	if int32(uint32(c0)>>(uint(bJ)%32))&bI == 0 {
		i = h
		j = n
		goto b
	}
	goto ad
bH:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32(cW) <= 253 {
		goto s
	}
	i = h
	j = n
	goto b
ao:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[91]))))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<5|bP)+uint32(_consts[89])))
	if c4&bN == 0 {
		goto f
	}
	goto N
ap:
	Y = l0 + 72
	c = bR
	o = X
	Z = bS
bL:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aa + -216 {
	case 0, 1, 2, 3:
		E = c
		F = Z
		goto h
	case 4, 5, 6, 7:
		f = c
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = c
		r = aa
		s = o
		goto d
	case 39:
		goto bM
	default:
	}
	if aa != 0 {
		bT = aa
		goto ae
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+c5))))
	switch c6 + -5 {
	default:
		f = c
		goto a
	case 1:
		aJ = c
		aK = Z
		goto G
	case 2:
		E = c
		F = Z
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = c
		aM = o
		goto H
	case 10:
		goto bN
	case 17, 19, 20, 21, 22:
		ah = c
		ai = o
		goto t
	case 18:
		goto bO
	case 24:
		k = c
		r = 0
		s = o
		goto d
	case 28:
		goto bP
	case 29:
		goto bQ
	}
bR:
	al = ak
	goto w
I:
	b1 = b - aj
	if 1 < b1 {
		c = aj
		o = ak
		Z = b1
		goto bL
	}
	goto bR
t:
	aj = ah + 2
	ak = ai
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	return 0
bS:
	ag = d
	goto u
bT:
	aj = d + 2
	ak = 19
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL
	return aM
h:
	if 4 <= uint32(F) {
		f = E
		goto a
	}
	return -2
G:
	if aK != 2 {
		f = aJ
		goto a
	}
	return -2
d:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))))
	bZ = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bZ))))
	di = *(*int32)(unsafe.Add(a, uint32(dh<<5|int32(uint32(b0)>>3)&28)+uint32(_consts[89])))
	if int32(uint32(di)>>(uint(b0)%32))&bZ != 0 {
		ah = k
		ai = s
		goto t
	}
	f = k
	goto a
J:
	ae = b - d
	if 1 < ae {
		goto bU
	}
	al = 19
	goto w
bV:
	d = c + 6
	goto J
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bY + 2
	return 30
bW:
	bY = e
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bX + 2
	return 31
bX:
	bX = e
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bW + 2
	return 32
bY:
	aF = 41
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ad + -216 {
	case 0, 1, 2, 3:
		E = e
		F = ac
		goto h
	case 4, 5, 6, 7:
		f = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = e
		r = ad
		s = aF
		goto d
	case 39:
		goto bZ
	default:
	}
	if ad != 0 {
		k = e
		r = ad
		s = aF
		goto d
	}
	aG = 41
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Y+db))))
	switch dc + -5 {
	default:
		f = e
		goto a
	case 1:
		aJ = e
		aK = ac
		goto G
	case 2:
		E = e
		F = ac
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = e
		aM = aG
		goto H
	case 10:
		goto bW
	case 17, 19, 20, 21, 22:
		ah = e
		ai = aG
		goto t
	case 18:
		goto bV
	case 24:
		k = e
		r = 0
		s = aG
		goto d
	case 28:
		goto bX
	case 29:
		goto b0
	}
bN:
	if o == 19 {
		ag = c
		goto u
	}
	bY = c
	goto af
bP:
	if o == 19 {
		ag = c
		goto u
	}
	bX = c
	goto ag
bQ:
	if o == 19 {
		ag = c
		goto u
	}
	bW = c
	goto ah
bO:
	z = c + 2
	if o == 18 {
		goto b1
	}
	if o != 41 {
		aj = z
		ak = o
		goto I
	}
	d = z
	goto J
ae:
	k = c
	r = bT
	s = o
	goto d
bM:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if !(uint32(c7) <= 253) {
		f = c
		goto a
	}
	bT = 255
	goto ae
b1:
	aC = b - z
	if !(2 <= aC) {
		return -1
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aD != 0 {
		goto b2
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+ab))))
	bV = c8
b3:
	switch bV&255 + -5 {
	case 0:
		f = z
		goto a
	case 1:
		goto b4
	case 2:
		goto b5
	default:
		d = z
		goto J
	case 17, 19, 20, 21, 22:
		goto ai
	case 24:
		goto b6
	}
b2:
	switch base.I32_extend8_s(aD) + 40 {
	case 0, 1, 2, 3:
		bU = 7
		goto b7
	case 4, 5, 6, 7:
		goto b8
	default:
	case 39:
		goto b9
	}
ca:
	bU = 29
b7:
	aE = bU
aj:
	bV = aE
	goto b3
b9:
	if uint32(base.I32_extend8_s(ab)) <= 4294967293 {
		goto ca
	}
	aE = 0
	goto aj
b8:
	aE = 8
	goto aj
b5:
	if 4 <= uint32(aC) {
		f = z
		goto a
	}
	return -2
b4:
	if aC != 2 {
		f = z
		goto a
	}
	return -2
ai:
	e = c + 4
	ac = b - e
	if 1 < ac {
		goto bY
	}
	al = 41
	goto w
b6:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[91]))))
	da = *(*int32)(unsafe.Add(a, uint32(c9<<5|int32(uint32(ab)>>3)&28)+uint32(_consts[89])))
	if int32(uint32(da)>>(uint(ab)%32))&1 == 0 {
		f = z
		goto a
	}
	goto ai
b0:
	bW = e
	goto ah
bZ:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if 253 < uint32(dd) {
		f = e
		goto a
	}
	k = e
	r = 255
	s = aF
	goto d
bU:
	aH = 19
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch af + -216 {
	case 0, 1, 2, 3:
		E = d
		F = ae
		goto h
	case 4, 5, 6, 7:
		f = d
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		k = d
		r = af
		s = aH
		goto d
	case 39:
		goto cb
	default:
	}
	if af != 0 {
		k = d
		r = af
		s = aH
		goto d
	}
	aI = 19
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Y+de))))
	switch df + -5 {
	default:
		f = d
		goto a
	case 1:
		aJ = d
		aK = ae
		goto G
	case 2:
		E = d
		F = ae
		goto h
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		aL = d
		aM = aI
		goto H
	case 10, 28, 29:
		goto bS
	case 17, 19, 20, 21, 22:
		ah = d
		ai = aI
		goto t
	case 18:
		goto bT
	case 24:
		k = d
		r = 0
		s = aI
		goto d
	}
cb:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if 253 < uint32(dg) {
		f = d
		goto a
	}
	k = d
	r = 255
	s = aH
	goto d
}
func Fn8645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bH, d, J, U, c, E, at, au, Y, av, F, bI, K, bJ, bK, aw int32
	var ax, ay, H, az, V, aA, G, bL, bM, bN, Z, aB, aC, aD, aE, I int32
	var g, bO, L, aF, aa, ab, aG, aH, aI, aJ, ac, ad, aK, aL, aM, aN int32
	var ae, aO, af, ag, aP, aQ, bP, W, aR, ah, aS, aT, ai, aU, b, aV int32
	var aj, ak, aW, al, aX, aY, aZ, a0, a1, h, am, bQ, a2, an, ao, N int32
	var a3, ap, aq, a4, a5, bR, O, a6, bS, a7, ar, a8, a9, ba, bb, P int32
	var bT, k, bU int32
	var bV, bW, bc, i, bd, be, bf, bg, bh, bi, bj, bk, bX, Q, as, bY int64
	var bl, bm, X, bZ, R, l, n, o, p, q, r, s, t, e, u, b0 int64
	var bn, b1, bo, bp, b2, b3, bq, br, bs, bt, bu, bv, bw, b4, j, bx int64
	var by, bz, bA, bB, bC, bD, S, b5, T, v, w, x, y, z, A, B int64
	var C, f, D, b6, bE, b7, bF, bG, b8, b9, ca, cb int64
	_ = bJ
	bH = m.G0
	d = bH - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = J + 1
	if U == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = c + 1
	at = int32(uint32(E) >> 3)
	au = at * 7
	if uint32(c) < 8 {
		goto f
	}
	Y = au
g:
	if uint32(U) <= uint32(int32(uint32(Y)>>1)) {
		goto h
	}
	av = Y + 1
	if uint32(av) < uint32(U) {
		goto i
	}
	F = av
j:
	bI = m.G0
	K = bI - 16
	m.G0 = K
	if F != 0 {
		goto k
	}
	bJ = 0
	bV = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bW
l:
	m.G0 = K + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		P = I
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = 56
	be = 65280
	bf = 40
	bg = 16711680
	bh = 24
	bi = 4278190080
	bj = 8
	bk = -1
	bX = *(*int64)(unsafe.Add(a, uint32(L)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = J
	aa = 0
	ab = L
	as = (bX ^ bk) & -9187201950435737472
n:
	if as != 0 {
		ad = aa
		aK = ab
		X = as
		goto o
	}
	aG = aa
	aH = ab
p:
	aI = 8
	aJ = aG + aI
	ac = aH + aI
	bY = *(*int64)(unsafe.Add(a, uint32(ac)))
	bl = -9187201950435737472
	bm = bY & bl
	if bm == bl {
		aG = aJ
		aH = ac
		goto p
	}
	ad = aJ
	aK = ac
	X = bm ^ -9187201950435737472
o:
	aL = 3
	aM = int32(uint32(base.I32_wrap_i64(base.I64_ctz(X)))>>(uint(aL)%32)) + ad
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(L-aM<<(uint(aL)%32)+-8))))
	R = Q ^ bZ
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	t = (R<<(uint(l)%64) | R&n<<(uint(o)%64) | (R&p<<(uint(q)%64) | R&r<<(uint(s)%64)) | (int64(uint64(Q)>>(uint(s)%64))&r | int64(uint64(Q)>>(uint(q)%64))&p | (int64(uint64(Q)>>(uint(o)%64))&n | int64(uint64(Q)>>(uint(l)%64))))) * -6364136223846793006
	e = t<<(uint(l)%64) | t&n<<(uint(o)%64) | (t&p<<(uint(q)%64) | t&r<<(uint(s)%64)) | (int64(uint64(t)>>(uint(s)%64))&r | int64(uint64(t)>>(uint(q)%64))&p | (int64(uint64(t)>>(uint(o)%64))&n | int64(uint64(t)>>(uint(l)%64)))) ^ R*3278503208170049880
	u = (e<<(uint(l)%64) | e&n<<(uint(o)%64) | (e&p<<(uint(q)%64) | e&r<<(uint(s)%64)) | (int64(uint64(e)>>(uint(s)%64))&r | int64(uint64(e)>>(uint(q)%64))&p | (int64(uint64(e)>>(uint(o)%64))&n | int64(uint64(e)>>(uint(l)%64))))) * (i ^ bk)
	aN = base.I32_wrap_i64(base.I64_rotl(u<<(uint(l)%64)|u&n<<(uint(o)%64)|(u&p<<(uint(q)%64)|u&r<<(uint(s)%64))|(int64(uint64(u)>>(uint(s)%64))&r|int64(uint64(u)>>(uint(q)%64))&p|(int64(uint64(u)>>(uint(o)%64))&n|int64(uint64(u)>>(uint(l)%64))))^e*(i<<(uint(bd)%64)|i&be<<(uint(bf)%64)|(i&bg<<(uint(bh)%64)|i&bi<<(uint(bj)%64))|(int64(uint64(i)>>(uint(bj)%64))&bi|int64(uint64(i)>>(uint(bh)%64))&bg|(int64(uint64(i)>>(uint(bf)%64))&be|int64(uint64(i)>>(uint(bd)%64))))), e))
	ae = I & aN
	b0 = *(*int64)(unsafe.Add(a, uint32(g+ae)))
	bn = b0 & -9187201950435737472
	if bn != 0 {
		bp = bn
		aP = ae
		goto q
	}
	aO = ae
	af = 8
r:
	ag = (aO + af) & I
	b1 = *(*int64)(unsafe.Add(a, uint32(g+ag)))
	bo = b1 & -9187201950435737472
	if bo == 0 {
		aO = ag
		af = af + 8
		goto r
	}
	bp = bo
	aP = ag
q:
	aQ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3) + aP) & I
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g+aQ))))
	if bP < 0 {
		W = aQ
		goto s
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(g)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b2&-9187201950435737472))) >> 3)
s:
	aR = int32(uint32(aN) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+W))) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(g+(W+-8)&I+8))) = uint8(aR)
	ah = -1
	aS = 3
	b3 = *(*int64)(unsafe.Add(a, uint32(L+(aM^ah)<<(uint(aS)%32))))
	*(*int64)(unsafe.Add(a, uint32(g+(W^ah)<<(uint(aS)%32)))) = b3
	aT = aF + ah
	if aT != 0 {
		aF = aT
		aa = ad
		ab = aK
		as = (X + -1) & X
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bO - J
	ai = -1
	if c == 0 {
		P = ai
		goto a
	}
	aU = (c<<3 + 15) & -8
	if c+aU == -9 {
		P = ai
		goto a
	}
	Fn12726(m, L-aU)
	a = m.M
	P = ai
a:
	m.G0 = d + 16
	return P
e:
	bT = m.G0
	k = bT - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19643026
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if E != 0 {
		goto t
	}
	bb = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb - J
	P = -1
	goto a
f:
	Y = c
	goto g
i:
	F = U
	goto j
k:
	if uint32(F) < 15 {
		goto v
	}
	if 536870911 < uint32(F) {
		goto w
	}
	bK = base.I32_div_u_s(F<<3, int32(7))
	H = int32(1) << (uint(32-base.I32_clz(bK+-1)) % 32)
x:
	bc = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(H)
	if base.I32_wrap_i64(int64(uint64(bc)>>32)) != 0 {
		goto b
	}
	az = base.I32_wrap_i64(bc)
	if 4294967288 < uint32(az) {
		goto b
	}
	V = H + 8
	aA = (az + 7) & -8
	G = V + aA
	if uint32(G) < uint32(V) {
		goto b
	}
	if 2147483640 < uint32(G) {
		goto b
	}
	if G != 0 {
		goto y
	}
	aB = 8
z:
	aC = aB + aA
	if V == 0 {
		goto A
	}
	base.MemoryFill(m, aC, int32(255), V)
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aD = H + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if uint32(H) < 9 {
		goto B
	}
	aE = int32(uint32(H)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	goto l
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aw = 4
	ax = 8
	if uint32(F) < uint32(aw) {
		goto D
	}
	ay = F&ax + ax
E:
	H = ay
	goto x
D:
	ay = aw
	goto E
y:
	if 7 < uint32(G) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	bL = Fn12730(m, K+12, 8, G)
	a = m.M
	if bL != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Z = bM
H:
	if Z != 0 {
		aB = Z
		goto z
	}
G:
	Fn8571(m, 8, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bN = Fn12722(m, G)
	a = m.M
	Z = bN
	goto H
B:
	aE = aD
	goto C
t:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = 0
	aj = at + base.B2i32(E&7 != aV)
	if aj == 1 {
		a0 = aV
		goto I
	}
	ak = 0
	aW = aj & 1073741822
J:
	al = b + ak
	bq = *(*int64)(unsafe.Add(a, uint32(al)))
	br = -1
	bs = 7
	bt = 72340172838076673
	bu = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(al))) = int64(uint64(bq^br)>>(uint(bs)%64))&bt + (bq | bu)
	aX = al + 8
	bv = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = int64(uint64(bv^br)>>(uint(bs)%64))&bt + (bv | bu)
	aY = ak + 16
	aZ = aW + -2
	if aZ != 0 {
		ak = aY
		aW = aZ
		goto J
	}
	if aj&1 == 0 {
		goto K
	}
	a0 = aY
I:
	a1 = b + a0
	bw = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = int64(uint64(bw^-1)>>7)&72340172838076673 + (bw | 9187201950435737471)
K:
	if uint32(E) < 8 {
		goto L
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+E))) = b4
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	bx = 56
	by = 65280
	bz = 40
	bA = 16711680
	bB = 24
	bC = 4278190080
	bD = 8
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = 0
M:
	am = b + h
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bQ != 128 {
		goto d
	}
	a2 = 3
	an = b + (h^-1)<<(uint(a2)%32)
N:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b-h<<(uint(a2)%32)+-8))))
	T = S ^ b5
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	C = (T<<(uint(v)%64) | T&w<<(uint(x)%64) | (T&y<<(uint(z)%64) | T&A<<(uint(B)%64)) | (int64(uint64(S)>>(uint(B)%64))&A | int64(uint64(S)>>(uint(z)%64))&y | (int64(uint64(S)>>(uint(x)%64))&w | int64(uint64(S)>>(uint(v)%64))))) * -6364136223846793006
	f = C<<(uint(v)%64) | C&w<<(uint(x)%64) | (C&y<<(uint(z)%64) | C&A<<(uint(B)%64)) | (int64(uint64(C)>>(uint(B)%64))&A | int64(uint64(C)>>(uint(z)%64))&y | (int64(uint64(C)>>(uint(x)%64))&w | int64(uint64(C)>>(uint(v)%64)))) ^ T*3278503208170049880
	D = (f<<(uint(v)%64) | f&w<<(uint(x)%64) | (f&y<<(uint(z)%64) | f&A<<(uint(B)%64)) | (int64(uint64(f)>>(uint(B)%64))&A | int64(uint64(f)>>(uint(z)%64))&y | (int64(uint64(f)>>(uint(x)%64))&w | int64(uint64(f)>>(uint(v)%64))))) * (j ^ -1)
	ao = base.I32_wrap_i64(base.I64_rotl(D<<(uint(v)%64)|D&w<<(uint(x)%64)|(D&y<<(uint(z)%64)|D&A<<(uint(B)%64))|(int64(uint64(D)>>(uint(B)%64))&A|int64(uint64(D)>>(uint(z)%64))&y|(int64(uint64(D)>>(uint(x)%64))&w|int64(uint64(D)>>(uint(v)%64))))^f*(j<<(uint(bx)%64)|j&by<<(uint(bz)%64)|(j&bA<<(uint(bB)%64)|j&bC<<(uint(bD)%64))|(int64(uint64(j)>>(uint(bD)%64))&bC|int64(uint64(j)>>(uint(bB)%64))&bA|(int64(uint64(j)>>(uint(bz)%64))&by|int64(uint64(j)>>(uint(bx)%64))))), f))
	N = c & ao
	b6 = *(*int64)(unsafe.Add(a, uint32(b+N)))
	bE = b6 & -9187201950435737472
	if bE != 0 {
		a4 = N
		bG = bE
		goto O
	}
	a3 = N
	ap = 8
P:
	aq = (a3 + ap) & c
	b7 = *(*int64)(unsafe.Add(a, uint32(b+aq)))
	bF = b7 & -9187201950435737472
	if bF == 0 {
		a3 = aq
		ap = ap + 8
		goto P
	}
	a4 = aq
	bG = bF
O:
	a5 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG)))>>3) + a4) & c
	bR = int32(*(*int8)(unsafe.Add(a, uint32(b+a5))))
	if bR < 0 {
		O = a5
		goto Q
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	O = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b8&-9187201950435737472))) >> 3)
Q:
	if uint32((O-N^(h-N))&c) < 8 {
		goto R
	}
	a6 = b + O
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = int32(uint32(ao) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(b+(O+-8)&c+8))) = uint8(a7)
	ar = b + (O^-1)<<3
	if bS != 255 {
		goto S
	}
	a8 = 255
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a8)
	b9 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = b9
d:
	if h != c {
		h = h + 1
		goto M
	}
	if uint32(c) < 8 {
		goto T
	}
	ba = au
U:
	bb = ba
	goto u
L:
	if E == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, b, E)
	goto c
R:
	a9 = int32(uint32(ao) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a9)
	goto d
S:
	ca = *(*int64)(unsafe.Add(a, uint32(an)))
	cb = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(an))) = cb
	*(*int64)(unsafe.Add(a, uint32(ar))) = ca
	goto N
T:
	ba = c
	goto U
}
func Fn8823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dl, b, dm, dn, ax, L, f, do, r, j, dp, dq, bv, bw, T, bx int32
	var by, bz, bA, U, dr, ds, dt, V, ay, du, dv, c, dw, dx, bB, bC int32
	var dy, dz, dA, dB, bD, az, dC, dD, bE, W, dE, dF, dG, dH, s, bF int32
	var bG, dI, dJ, dK, dL, t, X, bH, Y, u, aA, N, dM, O, aB, v int32
	var dN, dO, dP, aC, bI, bJ, aD, aE, aF, dQ, dR, dS, g, P, dT, w int32
	var dU, dV, dW, dX, dY, bK, bL, bM, bN, bO, bP, bQ, aG, bR, dZ, d0 int32
	var bS, Z, d1, d2, d3, d4, x, bT, bU, d5, d6, d7, d8, aa, bV, d9 int32
	var bW, d, ea, y, ab, bX, ac, z, eb, aH, bY, ec, bZ, b0, b1, b2 int32
	var l, n, b3, b4, b5, b6, b7, A, Q, ad, b8, b9, ae, ca, cb, cc int32
	var cd, ce, aI, aJ, o, B, cf, cg, ed, af, ee, ch, ci, ef, aK, ag int32
	var aL, cj, ck, cl, aM, ah, cm, eg, cn, ai, co, eh, cp, e, ei, aN int32
	var cq, ej, aj, aO, cr, aP, ak, ek, p, aQ, cs, el, ct, aR, em, en int32
	var eo, ep, eq, er, aS, cu, es, et, cv, eu, al, aT, cw, aU, am, ev int32
	var q, aV, cx, ew, cy, aW, ex, ey, ez, eA, eB, eC, aX, cz, aY, eD int32
	var aZ, cA, cB, a0, a1, k, cC, a2, cD, cE, cF, cG, a3, R, cH, cI int32
	var cJ, cK, an, a4, a5, a6, C, ao, D, cL, eE, ap, aq, eF, cM, h int32
	var a7, cN, cO, E, F, a8, cP, cQ, a9, ba, bb, bc, cR, cS, ar, cT int32
	var cU, cV, cW, G, cX, as, bd, be, H, at, I, cY, eG, au, av, eH int32
	var cZ, i, bf, c0, c1, J, K, bg, c2, c3, bh, bi, bj, bk, c4, c5 int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, c6, c7, bl, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, S, bm, c8, eZ, c9, e0, da, e1, bn, e2, e3, db int64
	var bo, aw, e4, e5, e6, e7, e8, e9, fa, fb, fc, bp, dc, fd, fe, bq int64
	var dd, ff, fg, br, de, bs, df, dg, dh, bt, di, dj, bu, dk, fh int64
	_, _, _ = dX, ee, es
	dl = m.G0
	b = dl - 176
	m.G0 = b
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+84))
	ax = dn & 16777216
	if ax != 0 {
		c = l1
		goto l
	}
	L = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < L {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = L + 1
	if L == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, 20189268)
	a = m.M
d:
	f = b + 104
	do = m.G0
	r = do - 48
	m.G0 = r
	j = Fn560(m, l1)
	a = m.M
	if j == 0 {
		goto G
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&1 != 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < bv {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = bv + 1
I:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bw + 1
J:
	T = Fn12722(m, 8)
	a = m.M
	if T == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 20189268
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bz)
	ay = bA
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	m.G0 = r + 48
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if du == 0 {
		goto L
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 176
	return
l:
	dw = *(*int32)(unsafe.Add(a, _consts[94]))
	if dw == 2 {
		goto o
	}
	dx = 0
	bB = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = dx
	bC = Fn4272(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[94]))
	if dy != 2 {
		goto M
	}
	Fn4273(m, bC)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = bB
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if dA == dz {
		goto p
	}
	Fn8563(m)
	a = m.M
o:
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dB != 0 {
		goto N
	}
	bD = 0
	az = Fn1665(m, c, bD, bD, 1)
	a = m.M
	if -1 < az {
		goto O
	}
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = dD + 88
	W = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dC
	if W == 0 {
		goto P
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dF = *(*int32)(unsafe.Add(a, _consts[98]))
	if dF == 2 {
		goto Q
	}
	dG = 0
	dH = m.G0
	s = dH - 16
	m.G0 = s
	bF = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = dG
	bG = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 175
	dI = *(*int32)(unsafe.Add(a, _consts[98]))
	if dI != 2 {
		goto R
	}
	Fn4273(m, bG)
	a = m.M
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = bF
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if dK == dJ {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = s + 16
Q:
	dL = *(*int32)(unsafe.Add(a, _consts[99]))
	if dE != dL {
		goto S
	}
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = r + 8
	eI = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eL
	ay = 1
	goto n
T:
	Fn8566(m, r+8)
	a = m.M
	goto r
U:
	Fn8565(m, r+8, U)
	a = m.M
	goto r
H:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	ay = 0
	goto n
G:
	U = Fn4125(m)
	a = m.M
	if U == 0 {
		goto T
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ds = *(*int32)(unsafe.Add(a, _consts[98]))
	if ds == 2 {
		goto V
	}
	Fn8564(m, r+47)
	a = m.M
V:
	dt = *(*int32)(unsafe.Add(a, _consts[99]))
	if dr != dt {
		goto U
	}
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = dv
	goto l
p:
	goto o
M:
	Fn11485(m, bB, bC)
	a = m.M
	goto p
s:
	Fn2144(m, c)
	a = m.M
	goto a
b:
	cX = 4
	as = l0 + cX
	bd = b + cX
	be = 0
	H = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if I == be {
		i = be
		goto e
	}
	cY = I << 2
	eG = *(*int32)(unsafe.Add(a, uint32(H+cY+-4)))
	if eG == 0 {
		goto W
	}
	i = I
e:
	if uint32(i) < uint32(int32(uint32(at)>>2)) {
		goto X
	}
	J = at
	K = H
f:
	bg = 1
	if G&255 == bg {
		goto Y
	}
	if i != 0 {
		goto Z
	}
	c2 = 1
aa:
	bh = J
	bi = K
	bj = i
	bk = c2
t:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(as))) = bh
	*(*uint8)(unsafe.Add(a, uint32(as)+12)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if ax != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto a
	}
	goto s
c:
	if ax != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW == 0 {
		goto s
	}
	goto a
u:
	an = l0 + 4
	if bm&255 == 0 {
		goto ab
	}
	a4 = 0
ac:
	a5 = b + 160
	a6 = 0
	C = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if D == a6 {
		h = a6
		goto g
	}
	cL = D << 2
	eE = *(*int32)(unsafe.Add(a, uint32(C+cL+-4)))
	if eE == 0 {
		goto ad
	}
	h = D
g:
	if uint32(h) < uint32(int32(uint32(ao)>>2)) {
		goto ae
	}
	E = ao
	F = C
h:
	a8 = 1
	if a4&255 == a8 {
		goto af
	}
	if h != 0 {
		goto ag
	}
	cP = 1
ah:
	a9 = E
	ba = F
	bb = h
	bc = cP
v:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(an))) = a9
	*(*uint8)(unsafe.Add(a, uint32(an)+12)) = uint8(bc)
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cR
	cS = b + 100
	ar = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ar == cR {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU
	if cU != 0 {
		goto i
	}
	Fn2144(m, ar)
	a = m.M
i:
	goto c
w:
	if uint32(n) <= uint32(k) {
		cK = k
		goto ai
	}
	dh = eZ<<(uint(dg)%64) | df
	cC = (n - k) & 3
	if cC != 0 {
		goto aj
	}
	a3 = k
	dj = dh
ak:
	if 4294967292 < uint32(k-n) {
		goto al
	}
	R = l + a3<<2
	cH = a3
	bu = dj
am:
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(bu)
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(R+8))) = dk
	cI = 4
	fh = int64(uint64(bu) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(R+cI))) = uint32(fh)
	cJ = cH + cI
	if n != cJ {
		R = R + 16
		cH = cJ
		bu = dk
		goto am
	}
al:
	cK = n
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	goto u
j:
	k = a1
	df = bs
	dg = base.I64_extend_i32_u(a0)
	goto w
an:
	*(*uint32)(unsafe.Add(a, uint32(l+B<<2))) = uint32(br)
	a0 = o + -2
	a1 = B + 1
	bs = int64(uint64(br) >> 32)
	goto j
x:
	a0 = cA | 30
	a1 = cB
	bs = de
	goto j
ao:
	if aH&1 != 0 {
		a0 = o
		a1 = B
		bs = aw
		goto j
	}
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(aJ))))
	br = fg<<(uint(base.I64_extend_i32_u(o))%64) | aw
	if 1 < uint32(o) {
		goto an
	}
	cA = o
	cB = B
	de = br
	goto x
ap:
	if -1 < S {
		goto aq
	}
	cq = 0
	ej = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	fc = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fc
	aj = 1
	aO = cq
	cr = 4
	bp = 0 - S
	aP = cq
ar:
	if aj+-1 != aP {
		aS = cr
		cu = aP
		goto y
	}
	ak = b + 144
	ek = m.G0
	p = ek - 16
	m.G0 = p
	aQ = 4
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	el = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ct = cs << 1
	if uint32(aQ) < uint32(ct) {
		goto as
	}
	aR = aQ
at:
	Fn11364(m, p+aQ, cs, el, aR)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if em != 1 {
		goto au
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, en, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aN = b + 32
	e9 = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fb
	goto c
S:
	ai = b + 24
	co = 0
	eh = m.G0
	cp = 48
	e = eh - cp
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(co)
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ei)
	Fn11411(m, e+36, e+47)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = e7
	m.G0 = e + cp
	goto z
av:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ee = Fn1665(m, c, af, aA&2147483644, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	ch = 2
	ci = af + N<<(uint(ch)%32)
	ef = *(*int32)(unsafe.Add(a, uint32(ci+-4)))
	if -1 < ef {
		G = ch
		goto b
	}
	aK = 0
	ag = af
	aL = N << 2
aw:
	if aL == 0 {
		G = aK
		goto b
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj - ck
	cl = aL + -4
	aM = ag + 4
	if ck == cj {
		ag = aM
		aL = cl
		goto aw
	}
	if aM == ci {
		G = aK
		goto b
	}
	ah = aM
	cm = cl
ax:
	eg = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eg ^ -1
	cn = cm + -4
	if cn != 0 {
		ah = ah + 4
		cm = cn
		goto ax
	}
	G = aK
	goto b
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg == 0 {
		goto az
	}
	Fn8571(m, cg, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	P = b + 56
	dT = m.G0
	w = dT - 16
	m.G0 = w
	dU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+87))))
	if dV&1 != 0 {
		goto aA
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(P))) = bl
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	dW = *(*int32)(unsafe.Add(a, _consts[19]))
	dX = Fn4103(m, dW, 16976927, w)
	a = m.M
	bR = -1
aB:
	m.G0 = w + 16
	if -1 < bR {
		goto aC
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = d0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dZ
	if Z == 0 {
		goto aD
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d2 = *(*int32)(unsafe.Add(a, _consts[98]))
	if d2 == 2 {
		goto aE
	}
	d3 = 0
	d4 = m.G0
	x = d4 - 16
	m.G0 = x
	bT = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = d3
	bU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b + 175
	d5 = *(*int32)(unsafe.Add(a, _consts[98]))
	if d5 != 2 {
		goto aF
	}
	Fn4273(m, bU)
	a = m.M
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = bT
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if d7 == d6 {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = x + 16
aE:
	d8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if d1 == d8 {
		goto aG
	}
	aa = b + 112
	bV = 0
	d9 = m.G0
	bW = 48
	d = d9 - bW
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bV)
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ea)
	Fn11411(m, d+36, d+47)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = eU
	m.G0 = d + bW
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ac = b + 112
	eV = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	goto c
aI:
	Y = b + 104
	u = 4
	aA = az + 3
	N = int32(uint32(aA) >> 2)
	dM = m.G0
	O = dM - 16
	m.G0 = O
	aB = 1
	c6 = base.I64_extend_i32_u(u) * base.I64_extend_i32_u(N)
	if base.I32_wrap_i64(int64(uint64(c6)>>32)) == 0 {
		goto aJ
	}
	aD = 0
	aE = aB
	aF = u
B:
	*(*int32)(unsafe.Add(a, uint32(Y+aF))) = aD
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE
	m.G0 = O + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dQ == 1 {
		goto ay
	}
	if -1 < aA {
		goto av
	}
	dR = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dR)
	dS = m.G0
	g = dS - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19763300
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 104
	c7 = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(c7)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(c7)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19763316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t = b + 24
	X = Fn12722(m, 8)
	a = m.M
	if X != 0 {
		goto aK
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if az != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	G = 2
	goto b
R:
	Fn11406(m, s+4)
	a = m.M
	goto q
aK:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(X))) = 19765396
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bH)
	goto z
aJ:
	v = base.I32_wrap_i64(c6)
	if !(uint32(v) <= 2147483644) {
		aD = 0
		aE = aB
		aF = u
		goto B
	}
	if v != 0 {
		goto aL
	}
	bI = u
aM:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bI
	bJ = 0
aN:
	aD = v
	aE = bJ
	aF = 8
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = u
	bJ = aB
	goto aN
D:
	if aC != 0 {
		bI = aC
		goto aM
	}
	goto C
aL:
	if uint32(u) <= uint32(v) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	dN = Fn12730(m, O+8, 4, v)
	a = m.M
	if dN != 0 {
		goto C
	}
	dO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = dO
	goto D
aO:
	dP = Fn12722(m, v)
	a = m.M
	aC = dP
	goto D
aG:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	S = *(*int64)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto ap
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	c8 = int64(uint64(bm) >> 32)
	if c8 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 17179869184
	goto u
aA:
	eQ = Fn1673(m, c, w+12)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dY != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b+68))) = 0
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(b+64))) = uint8(bK)
	aG = bK
E:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = aG
	bR = 0
	goto aB
aQ:
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c + 12
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bM = 3
	*(*uint8)(unsafe.Add(a, uint32(b+64))) = uint8(base.B2i32(bL&bM == 2))
	bN = int32(uint32(bL) >> (uint(bM) % 32))
	bO = 1
	if uint32(bO) < uint32(bN) {
		goto aR
	}
	bP = bO
aS:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		aG = c
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	aG = c
	goto E
aR:
	bP = bN
	goto aS
aD:
	y = b + 112
	ab = Fn12722(m, 8)
	a = m.M
	if ab != 0 {
		goto aT
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn11406(m, x+4)
	a = m.M
	goto A
aT:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ab))) = 19765396
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bX)
	goto aH
aP:
	aH = base.I32_wrap_i64(c8)
	bY = aH + -1
	ec = *(*int32)(unsafe.Add(a, uint32(z+bY<<2)))
	bZ = bY*30 - base.I32_clz(ec)
	if bZ == -32 {
		l = 4
		n = 0
		goto aU
	}
	b0 = int32(uint32(bZ+31)>>5) + 1
	b1 = b0 << 2
	b2 = Fn12723(m, b1)
	a = m.M
	if b2 == 0 {
		goto aV
	}
	l = b2
	n = b0
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	b3 = aH << 2
	b4 = b3 + -4
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(z+b4))))
	if b4 != 0 {
		goto aW
	}
	c9 = 0
	k = 0
	df = c9
	dg = c9
	goto w
aV:
	Fn8571(m, 4, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	b5 = b3 + -8
	if b5 == 0 {
		e0 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
		b6 = 0
		cA = b6
		cB = b6
		de = e0
		goto x
	}
	b7 = 0
	A = z
	Q = b7
	ad = b7
	da = 0
	b8 = (int32(uint32(b5)>>2) + 1) & 2147483646
aX:
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bn = e1<<(uint(base.I64_extend_i32_u(Q))%64) | da
	if 1 < uint32(Q) {
		goto aY
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(A)+4)))
	b9 = Q | 30
	cd = A + 8
	ce = b9
	aI = ad
	bo = e2<<(uint(base.I64_extend_i32_u(b9))%64) | bn
aZ:
	*(*uint32)(unsafe.Add(a, uint32(l+aI<<2))) = uint32(bo)
	aJ = cd
	o = ce + -2
	B = aI + 1
	aw = int64(uint64(bo) >> 32)
a0:
	cf = b8 + -2
	if cf == 0 {
		goto ao
	}
	A = aJ
	Q = o
	ad = B
	da = aw
	b8 = cf
	goto aX
aY:
	*(*uint32)(unsafe.Add(a, uint32(l+ad<<2))) = uint32(bn)
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(A)+4)))
	ae = Q + -2
	db = e3<<(uint(base.I64_extend_i32_u(ae))%64) | int64(uint64(bn)>>32)
	ca = A + 8
	cb = 1
	cc = ad + cb
	if uint32(cb) < uint32(ae) {
		cd = ca
		ce = ae
		aI = cc
		bo = db
		goto aZ
	}
	aJ = ca
	o = ae | 30
	B = cc
	aw = db
	goto a0
az:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eD
	ff = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ff
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(aZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	goto c
aq:
	if S != 0 {
		goto a1
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	fd = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fd
	aY = 1
	goto k
a2:
	aY = 0
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(aS+aO))) = base.I32_wrap_i64(bp)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	dc = int64(uint64(bp) >> 32)
	if dc != 0 {
		aj = aj + 1
		aO = aO + 4
		cr = aS
		bp = dc
		aP = cu
		goto ar
	}
	goto a2
a3:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	er = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aS = eq
	cu = er
	goto y
as:
	aR = ct
	goto at
au:
	ep = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ep
	m.G0 = p + 16
	goto a3
a1:
	cv = 0
	eu = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	fe = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fe
	al = 1
	aT = cv
	cw = 4
	bq = S
	aU = cv
a4:
	if al+-1 != aU {
		aX = cw
		cz = aU
		goto F
	}
	am = b + 144
	ev = m.G0
	q = ev - 16
	m.G0 = q
	aV = 4
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	ew = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cy = cx << 1
	if uint32(aV) < uint32(cy) {
		goto a5
	}
	aW = aV
a6:
	Fn11364(m, q+aV, cx, ew, aW)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ex != 1 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, ey, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aY = 2
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(aX+aT))) = base.I32_wrap_i64(bq)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	dd = int64(uint64(bq) >> 32)
	if base.B2i32(dd == 0) == 0 {
		al = al + 1
		aT = aT + 4
		cw = aX
		bq = dd
		aU = cz
		goto a4
	}
	goto a8
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aX = eB
	cz = eC
	goto F
a5:
	aW = cy
	goto a6
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = aW
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = eA
	m.G0 = q + 16
	goto a9
aj:
	a2 = l + k<<2
	cD = k
	bt = dh
	cE = cC
ba:
	*(*uint32)(unsafe.Add(a, uint32(a2))) = uint32(bt)
	di = int64(uint64(bt) >> 32)
	cF = cD + 1
	cG = cE + -1
	if cG != 0 {
		a2 = a2 + 4
		cD = cF
		bt = di
		cE = cG
		goto ba
	}
	a3 = cF
	dj = di
	goto ak
ab:
	a4 = 2
	goto ac
ad:
	ap = cL
	aq = D & 1073741823
bb:
	if ap == 0 {
		h = a6
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C+-4+ap)))
	if eF == 0 {
		ap = ap + -4
		aq = aq + -1
		goto bb
	}
	if uint32(aq) < uint32(D) {
		goto bc
	}
	cM = D
bd:
	h = cM
	goto g
bc:
	cM = aq
	goto bd
be:
	Fn8633(m, 4, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if uint32(ao) < uint32(h) {
		goto bf
	}
	a7 = 0
	if ao == a7 {
		E = a7
		F = C
		goto h
	}
	if h == 0 {
		Fn12725(m, C)
		a = m.M
		E = a7
		F = 4
		goto h
	}
	cN = h << 2
	cO = Fn12728(m, C, cN)
	a = m.M
	if cO == 0 {
		goto be
	}
	E = h
	F = cO
	goto h
af:
	if uint32(E) < 4 {
		a9 = E
		ba = F
		bb = 0
		bc = a8
		goto v
	}
	Fn12725(m, F)
	a = m.M
	cQ = 0
	a9 = cQ
	ba = 4
	bb = cQ
	bc = a8
	goto v
ag:
	cP = a4
	goto ah
W:
	au = cY
	av = I & 1073741823
bg:
	if au == 0 {
		i = be
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(H+-4+au)))
	if eH == 0 {
		au = au + -4
		av = av + -1
		goto bg
	}
	if uint32(av) < uint32(I) {
		goto bh
	}
	cZ = I
bi:
	i = cZ
	goto e
bh:
	cZ = av
	goto bi
bj:
	Fn8633(m, 4, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if uint32(at) < uint32(i) {
		goto bk
	}
	bf = 0
	if at == bf {
		J = bf
		K = H
		goto f
	}
	if i == 0 {
		Fn12725(m, H)
		a = m.M
		J = bf
		K = 4
		goto f
	}
	c0 = i << 2
	c1 = Fn12728(m, H, c0)
	a = m.M
	if c1 == 0 {
		goto bj
	}
	J = i
	K = c1
	goto f
Y:
	if uint32(J) < 4 {
		bh = J
		bi = K
		bj = 0
		bk = bg
		goto t
	}
	Fn12725(m, K)
	a = m.M
	c3 = 0
	bh = c3
	bi = 4
	bj = c3
	bk = bg
	goto t
Z:
	c2 = G
	goto aa
}
func Fn8835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cj, b, ck, cl, aO, aP, cm, cn, co, cp, B, aQ, C, cq, aR, aS int32
	var af, cr, ag, aT, ah, aU, aV, aW, aX, c, aY, D, aZ, E, cs, j int32
	var a0, ct, a1, a2, ai, cu, cv, cw, cx, cy, cz, aj, ak, a3, cA, F int32
	var cB, k, a4, cC, a5, a6, al, cD, cE, cF, cG, cH, cI, am, an, a7 int32
	var cJ, G, cK, l, a8, cL, a9, ba, ao, cM, cN, cO, cP, cQ, cR, ap int32
	var bb, bc, cS, H, cT, n, bd, cU, be, bf, aq, cV, cW, cX, cY, cZ int32
	var ar, I, bg, bh, c0, as, at, J, K, c1, o, bi, c2, bj, bk, au int32
	var c3, c4, c5, c6, c7, bl, c8, bm, bn, av, c9, h, L, bo, bp, N int32
	var da, db, O, w, dc, bq, br, bs, bt, bu, P, bv, dd, p, de, Q int32
	var R, df, dg, x, dh, bw, S, bx, r, di, by, aw, ax, bz, s, T int32
	var bA, bB, dj, bC, U, bD, bE, bF, bG, V, bH, dk, t, y, ay, bI int32
	var az, W, bJ, bK, bL, aA, bM, aB, bN, bO, aC, X, dl, bP, bQ, bR int32
	var f, dm, Y, Z, dn, do, z, dp, bS, aa, bT, bU, u, dq, bV, bW int32
	var aD, aE, bX, v, ab, dr, ds, e, bY, dt, i, du, dv, aF, ac, dw int32
	var q, bZ, dx, b0, aG, dy, dz, dA, dB, dC, b1, dD, b2, g, dE, b3 int32
	var b4, b5, d, b6, b7, aH, dF, dG, dH, b8, dI, aI, dJ, b9, dK, ca int32
	var aJ, aK, cb, aL, cc, dL, dM, A, dN, aM, dO, aN, cd int32
	var ce, cf, dP, cg, ch, ad, dQ, ae, ci int64
	_, _, _, _ = dh, di, dp, dq
	cj = m.G0
	b = cj - 32
	m.G0 = b
	ck = *(*int32)(unsafe.Add(a, _consts[94]))
	if ck == 2 {
		goto g
	}
	cl = 0
	aO = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cl
	aP = Fn4272(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[94]))
	if cm != 2 {
		goto t
	}
	Fn4273(m, aP)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aO
	co = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if co == cn {
		goto h
	}
	Fn8563(m)
	a = m.M
g:
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cp != 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 0 {
		goto v
	}
	aQ = 1
	C = Fn12723(m, aQ)
	a = m.M
	if C == 0 {
		goto w
	}
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cq)
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	h = aQ
	L = C
x:
	bo = -1
	bp = int32(*(*int8)(unsafe.Add(a, uint32(L+h+bo))))
	if bo < bp {
		g = h
		goto e
	}
	if bp != -128 {
		goto i
	}
	N = h
y:
	if N == 1 {
		goto z
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(L+-2+N))))
	if da == 0 {
		N = N + -1
		goto y
	}
i:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != dv {
		b1 = L
		goto j
	}
	aF = 8
	ac = b + aF
	dw = m.G0
	q = dw - 16
	m.G0 = q
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b0 = bZ << 1
	if uint32(aF) < uint32(b0) {
		goto A
	}
	aG = aF
B:
	Fn11123(m, q+4, bZ, dx, aG)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dy != 1 {
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dz, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto g
t:
	Fn11485(m, aO, aP)
	a = m.M
	goto h
D:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 32
	return
a:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM != 0 {
		goto E
	}
	Fn4147(m, 16960771, 1470)
	a = m.M
	aN = 0
F:
	if aN == 0 {
		goto D
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	if dN == cd {
		goto f
	}
	Fn12726(m, aM)
	a = m.M
	goto f
e:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dE != 0 {
		A = g
		goto a
	}
	if g != 0 {
		goto G
	}
	A = 0
	goto a
H:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dt = m.G0
	i = dt - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 67
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763364
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19763400
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8571(m, 1, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bY = 1
	Fn11121(m, bY, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto K
	}
	ch = 0
L:
	bq = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bs = base.I32_wrap_i64(ch)
	bt = 30
	bu = base.I32_div_u_s(bs, bt)
	P = bu + base.B2i32(bs-bu*bt != bq)
	switch P {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	bA = b + 20
	if T < P {
		goto O
	}
	bB = 0
	dj = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, dj, 16908101)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	V = bB
P:
	if V == 0 {
		goto I
	}
	bH = O + w<<2
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = 0
	y = O
	ay = dk
	bI = P
	ad = 0
Q:
	if uint32(t) <= 29 {
		goto R
	}
	az = y
	W = t
	ae = ad
k:
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.I32_wrap_i64(ae) & 1073741823
	bJ = W + -30
	if uint32(W) < uint32(bJ) {
		goto S
	}
	bK = bJ
T:
	bL = bI + -1
	if bL != 0 {
		t = bK
		y = az
		ay = ay + 4
		bI = bL
		ad = int64(uint64(ae) >> 30)
		goto Q
	}
	aA = V + 8
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = int32(uint32(bM) >> 3)
	if aB == 0 {
		goto l
	}
	bN = 3
	bO = aB << 2
	aC = aB<<(uint(bN)%32) | bM&bN
	X = 0
U:
	dl = *(*int32)(unsafe.Add(a, uint32(aA+bO+X)))
	if dl != 0 {
		goto V
	}
	bP = X + -4
	if bO+bP != 0 {
		aC = aC + -8
		X = bP
		goto U
	}
	bQ = 1
W:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ
l:
	bR = Fn1662(m, V)
	a = m.M
	if bR != 0 {
		ab = bR
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aS = 0
	ce = base.I64_extend_i32_u(B) << 5
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(af+B<<2+-4)))
	cf = base.I64_extend_i32_u(base.I32_clz(cr))
	if ce == cf {
		ah = 1
		aU = aS
		goto X
	}
	ag = base.I32_wrap_i64(int64(uint64(ce-cf+7) >> 3))
	aT = Fn12723(m, ag)
	a = m.M
	if aT == 0 {
		goto J
	}
	ah = aT
	aU = ag
X:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	aW = B + -1
	aX = aW << 2
	if aW == aV {
		bg = aS
		goto m
	}
	c = 0
	aY = ah
Y:
	D = *(*int32)(unsafe.Add(a, uint32(af+c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != aZ {
		aj = aY
		ak = aZ
		goto n
	}
	E = b + 20
	cs = m.G0
	j = cs - 16
	m.G0 = j
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a1 = a0 << 1
	a2 = 8
	if uint32(a2) < uint32(a1) {
		goto Z
	}
	ai = a2
aa:
	Fn11123(m, j+4, a0, ct, ai)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cu != 1 {
		goto ab
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, cv, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = *(*int32)(unsafe.Add(a, uint32(af+aX)))
	if bh == 0 {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = bh
	at = c0
	J = bg
ac:
	if J != at {
		bl = at
		goto p
	}
	K = b + 20
	c1 = m.G0
	o = c1 - 16
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bj = bi << 1
	bk = 8
	if uint32(bk) < uint32(bj) {
		goto ad
	}
	au = bk
ae:
	Fn11123(m, o+4, bi, c2, au)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c3 != 1 {
		goto af
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, c4, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bg = I
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(aj+c))) = uint8(D)
	a3 = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	cA = int32(uint32(D) >> 8)
	if a3 != ak {
		am = aj
		an = ak
		goto q
	}
	F = b + 20
	cB = m.G0
	k = cB - 16
	m.G0 = k
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a5 = a4 << 1
	a6 = 8
	if uint32(a6) < uint32(a5) {
		goto ah
	}
	al = a6
ai:
	Fn11123(m, k+4, a4, cC, al)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cD != 1 {
		goto aj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, cE, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = cy
	ak = cz
	goto n
Z:
	ai = a1
	goto aa
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cx
	m.G0 = j + 16
	goto ak
q:
	*(*uint8)(unsafe.Add(a, uint32(am+c+1))) = uint8(cA)
	a7 = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	cJ = int32(uint32(D) >> 16)
	if a7 != an {
		ap = am
		bb = an
		goto r
	}
	G = b + 20
	cK = m.G0
	l = cK - 16
	m.G0 = l
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	cL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a9 = a8 << 1
	ba = 8
	if uint32(ba) < uint32(a9) {
		goto al
	}
	ao = ba
am:
	Fn11123(m, l+4, a8, cL, ao)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cM != 1 {
		goto an
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, cN, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = cH
	an = cI
	goto q
ah:
	al = a5
	goto ai
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cG
	m.G0 = k + 16
	goto ao
r:
	*(*uint8)(unsafe.Add(a, uint32(ap+c+2))) = uint8(cJ)
	bc = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc
	cS = int32(uint32(D) >> 24)
	if bc != bb {
		ar = ap
		goto s
	}
	H = b + 20
	cT = m.G0
	n = cT - 16
	m.G0 = n
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	cU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	be = bd << 1
	bf = 8
	if uint32(bf) < uint32(be) {
		goto ap
	}
	aq = bf
aq:
	Fn11123(m, n+4, bd, cU, aq)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cV != 1 {
		goto ar
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, cW, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = cQ
	bb = cR
	goto r
al:
	ao = a9
	goto am
an:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cP
	m.G0 = l + 16
	goto as
s:
	*(*uint8)(unsafe.Add(a, uint32(ar+c+3))) = uint8(cS)
	I = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if aX != I {
		c = I
		aY = ar
		goto Y
	}
	goto ag
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = cZ
	goto s
ap:
	aq = be
	goto aq
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cY
	m.G0 = n + 16
	goto at
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	dP = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	if av != 0 {
		goto au
	}
	A = 0
	goto a
p:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(c8+J))) = uint8(as)
	bm = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = int32(uint32(as) >> 8)
	if bn != 0 {
		as = bn
		at = bl
		J = bm
		goto ac
	}
	goto o
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = c7
	goto p
ad:
	au = bj
	goto ae
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c6
	m.G0 = o + 16
	goto av
au:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = av
	L = c9
	goto x
z:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if db != 0 {
		goto i
	}
	g = h
	goto e
aw:
	dr = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(dr)
	ds = m.G0
	e = ds - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(e))) = 19766120
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19763300
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 20
	ci = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ci)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ci)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19766152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dc = *(*int32)(unsafe.Add(a, uint32(O+w<<2+-4)))
	cg = base.I64_extend_i32_u(w)<<5 - base.I64_extend_i32_u(base.I32_clz(dc))
	if 4294967295 < uint64(cg) {
		goto aw
	}
	ch = cg
	goto L
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto f
ax:
	f = 0 - p
	if 1029 < uint32(f+5) {
		goto ay
	}
	v = f<<4 + 20252432
c:
	if v == 0 {
		goto H
	}
	ab = v
	goto b
N:
	if w == 0 {
		p = bq
		goto az
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	p = dd & 1073741823
az:
	if br&255 == 0 {
		goto ax
	}
	if 1024 < uint32(p) {
		goto aA
	}
	s = p<<4 + 20252432
d:
	if s != 0 {
		ab = s
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bv = *(*int32)(unsafe.Add(a, _consts[104]))
	if bv != 0 {
		ab = bv
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if 1073741823 < uint32(p) {
		goto aB
	}
	de = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	if R == de {
		goto aC
	}
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32]))) = dg + -1
	Fn2197(m, R)
	a = m.M
	S = R
aD:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = p
	bx = 8
	*(*int32)(unsafe.Add(a, uint32(S+bx))) = bx
	s = S
	goto d
aB:
	r = Fn2372(m, 20)
	a = m.M
	if r != 0 {
		goto aE
	}
	di = Fn4137(m)
	a = m.M
	s = 0
	goto d
aC:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		dh = Fn4137(m)
		a = m.M
		s = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = bw + 1
aF:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	S = x
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	by = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = by + 1
aG:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 16
	aw = p
	ax = r + 12
aH:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw & 1073741823
	bz = int32(uint32(aw) >> 30)
	if bz != 0 {
		aw = bz
		ax = ax + 4
		goto aH
	}
	s = r
	goto d
O:
	bC = 0
	U = Fn1646(m, P)
	a = m.M
	if U == bC {
		bF = T
		bG = bC
		goto aI
	}
	if base.B2i32(br&255 == T) == 0 {
		goto aJ
	}
	bD = U + 8
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 2 - bE&3 | bE&-8
aJ:
	bF = U + 12
	bG = U
aI:
	*(*int32)(unsafe.Add(a, uint32(bA))) = bF
	V = bG
	goto P
R:
	if y == bH {
		az = bH
		W = t
		ae = ad
		goto k
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	az = y + 4
	W = t | 32
	ae = dQ<<(uint(base.I64_extend_i32_u(t))%64) | ad
	goto k
S:
	bK = 0
	goto T
V:
	if X == 0 {
		goto l
	}
	bQ = aC
	goto W
ay:
	if 2147483646 < uint32(f+1073741823) {
		goto aK
	}
	dm = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	if Z == dm {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31]))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32]))) = do + -1
	Fn2197(m, Z)
	a = m.M
	aa = Z
aM:
	bT = f >> 31
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = f ^ bT - bT
	bU = 8
	*(*int32)(unsafe.Add(a, uint32(aa+bU))) = int32(uint32(f)>>30)&2 | bU
	v = aa
	goto c
aK:
	u = Fn2372(m, 20)
	a = m.M
	if u != 0 {
		goto aN
	}
	dq = Fn4137(m)
	a = m.M
	v = 0
	goto c
aL:
	z = Fn2372(m, 16)
	a = m.M
	if z == 0 {
		dp = Fn4137(m)
		a = m.M
		v = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20189268
	bS = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = bS + 1
aO:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	aa = z
	goto aM
aN:
	bV = f >> 31
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	bW = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < bW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = bW + 1
aP:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = int32(uint32(f)>>30)&2 | 16
	aD = u + 12
	aE = f ^ bV - bV
aQ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE & 1073741823
	bX = int32(uint32(aE) >> 30)
	if bX != 0 {
		aD = aD + 4
		aE = bX
		goto aQ
	}
	v = u
	goto c
j:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(b1+h))) = uint8(dD)
	b2 = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	g = b2
	goto e
aR:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b1 = dC
	goto j
A:
	aG = b0
	goto B
C:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = dB
	m.G0 = q + 16
	goto aR
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b4 = 1
	if g == b4 {
		aL = b3
		cc = b4
		goto aS
	}
	b5 = 1
	d = b3
	b6 = g & -2
	b7 = b5
aT:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dF = aH ^ -1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dF)
	if b7&1 != 0 {
		goto aU
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dH = dG ^ -1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(dH)
	aJ = d + 2
	aK = 0
aV:
	cb = b6 + -2
	if cb != 0 {
		d = aJ
		b6 = cb
		b7 = aK
		goto aT
	}
	if g&b5 == 0 {
		A = g
		goto a
	}
	aL = aJ
	cc = aK
aS:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dM = dL ^ -1 + cc
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dM)
	A = g
	goto a
aU:
	b8 = 0
	dI = b8 - aH
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dI)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dJ = aI ^ -1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(dJ)
	if aH&255 != 0 {
		ca = b8
		goto aW
	}
	b9 = 0
	dK = b9 - aI
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(dK)
	ca = base.B2i32(aI&255 == b9)
aW:
	aJ = d + 2
	aK = ca
	goto aV
E:
	dO = Fn1661(m, aM, A, 1, 1)
	a = m.M
	aN = dO
	goto F
}
func Fn9464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, bq, b, br, bs, ac, bt, bu, j, ad, ae, bv, bw, bx, by, af int32
	var ag, bz, g, ah, J, ai, aj, ak, bA, K, al, am, bB, v, L, N int32
	var an, ao, w, ap, aq, q, O, ar, bC, P, as, at, Q, au, bD, R int32
	var av, aw, bE, x, ax, ay, bF, k, S, az, T, aA, bG, aB, U, V int32
	var bH, bI, bJ, bK, bL, W, aC, bM, y, aD, aE, bN, bO, d, h, l int32
	var bP, bQ, aF, z, aG, aH, r, aI, aJ, A, aK, X, aL, Y, Z, aM int32
	var bR, aN, aO, bS, bT, bU, aP, bV, bW, n, aQ, aR, bX, bY, bZ, b0 int32
	var aS, f, b1, aT, b2, c, aU, B, b3, b4, b5, C, b6, b7, b8, D int32
	var b9, aV, aW, aX, aY, ca, cb, cc, cd, ce, aZ, E, a0, a1, s, a2 int32
	var a3, a4, o, a5, cf, t, cg, F, ch, p, aa, a6, ci, a7, ab, cj int32
	var ck, cl, cm, a8, G, a9, ba, H, bb, cn, co, bc, bd, cp, cq, cr int32
	var cs, be, I, bf, bg, u, bh, bi, ct, cu, cv, e, cw, bj, cx, bk int32
	var bl, cy, i, bm, bn int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var bo int64
	_, _ = bp, bS
	bp = 0
	bq = m.G0
	b = bq - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	cz = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cz
	br = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if br == 2 {
		af = 20511548
		goto p
	}
	bs = 20511544
	ac = b + 120
	bt = 0
	bu = m.G0
	j = bu - 32
	m.G0 = j
	ad = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bt
	ae = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ad
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bv
	cA = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cA
	bw = *(*int32)(unsafe.Add(a, _consts[106]))
	if bw != 2 {
		goto q
	}
	Fn4273(m, ae)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = ad
	by = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if by == bx {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = j + 32
	af = 20511548
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+40, ag, af)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bz != 1 {
		goto r
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
q:
	Fn8670(m, bs, j+8)
	a = m.M
	goto h
s:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
t:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ai = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 96
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if uint32(J) < uint32(aj) {
		goto u
	}
	ak = aj
v:
	if ak == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bA)))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	am = Fn9500(m, b+120, K)
	a = m.M
	if am != 0 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	v = bB
z:
	L = 4
	N = 0
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if an <= 1073741823 {
		goto A
	}
	d = 0
	h = L
	l = N
d:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if cI != 1 {
		goto B
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	bP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d == 0 {
		goto C
	}
	aF = d
	z = h
D:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH + -1
	if aH != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn8868(m, r+8)
	a = m.M
	if r == -1 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI + -1
	if aI != 1 {
		goto e
	}
	Fn12725(m, r)
	a = m.M
e:
	aJ = aF + -1
	if aJ != 0 {
		aF = aJ
		z = z + 4
		goto D
	}
C:
	if l != 0 {
		Fn12726(m, h)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	cM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto a
	}
i:
	Fn2144(m, g)
	a = m.M
	goto a
y:
	w = Fn12723(m, 16)
	a = m.M
	if w == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	cF = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	q = ap
	O = aq
	ar = w
E:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	as = *(*int32)(unsafe.Add(a, uint32(P)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if uint32(at) < uint32(as) {
		goto F
	}
	au = as
G:
	if uint32(au) <= uint32(Q) {
		y = P
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bD+Q<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q + 1
	aw = Fn9500(m, b+144, R)
	a = m.M
	if aw == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q != bE {
		W = ar
		goto k
	}
	x = b + 108
	ax = 1
	ay = 4
	bF = m.G0
	k = bF - 16
	m.G0 = k
	S = ax + q
	if uint32(ax) <= uint32(S) {
		goto J
	}
	az = 0
	Fn8633(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = g
	goto z
u:
	ak = J
	goto v
A:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		d = 0
		h = L
		l = N
		goto d
	}
	Fn2144(m, v)
	a = m.M
	d = 0
	h = L
	l = N
	goto d
j:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto l
	}
	Fn2144(m, y)
	a = m.M
l:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = q
	h = bO
	l = bN
	goto d
I:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	y = bM
	goto j
F:
	au = at
	goto G
k:
	*(*int32)(unsafe.Add(a, uint32(W+O))) = aw
	aC = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	q = aC
	O = O + 4
	ar = W
	goto E
K:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	W = bL
	goto k
J:
	T = 4
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aB = aA << 1
	if uint32(S) < uint32(aB) {
		goto L
	}
	U = S
M:
	if uint32(U) < uint32(T) {
		goto N
	}
	V = U
O:
	Fn8635(m, k+T, aA, bG, V, ay, ay)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bH != 1 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	U = aB
	goto M
N:
	V = T
	goto O
P:
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bK
	m.G0 = k + 16
	goto K
B:
	A = d << 3
	if 2147483645 <= uint32(A) {
		goto Q
	}
	if A != 0 {
		goto R
	}
	X = 4
	aL = 0
S:
	if d == 0 {
		goto T
	}
	Y = X
	Z = h
	aM = d
U:
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aN = 8
	Fn9431(m, b, bR+aN)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = cP
	aO = aM + -1
	if aO != 0 {
		Y = Y + aN
		Z = Z + 4
		aM = aO
		goto U
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	bS = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cQ
	bT = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 159
	if bT == 2 {
		aS = 20511564
		goto V
	}
	bU = 20511560
	aP = b + 120
	bV = 0
	bW = m.G0
	n = bW - 32
	m.G0 = n
	aQ = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bV
	aR = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aQ
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bX
	cR = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cR
	bY = *(*int32)(unsafe.Add(a, _consts[108]))
	if bY != 2 {
		goto W
	}
	Fn4273(m, aR)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aQ
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if b0 == bZ {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = n + 32
	aS = 20511564
V:
	f = b + 40
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 0
	b2 = m.G0
	c = b2 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	aU = Fn1799(m, ag, b1, c+8)
	a = m.M
	if aU < aT {
		goto X
	}
	if aU == 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8860(m, c+8, B)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 0 {
		goto Z
	}
	cS = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cU
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = b5
	aW = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto c
	}
	Fn2144(m, B)
	a = m.M
c:
	m.G0 = c + 96
	ca = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ca != 1 {
		goto ab
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cd != 0 {
		ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
		Fn12726(m, ce)
		a = m.M
	}
	if d == 0 {
		goto ac
	}
	aZ = d
	E = h
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + -1
	if a1 != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn8868(m, s+8)
	a = m.M
	if s == -1 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a2 + -1
	if a2 != 1 {
		goto f
	}
	Fn12725(m, s)
	a = m.M
f:
	a3 = aZ + -1
	if a3 != 0 {
		aZ = a3
		E = E + 4
		goto ad
	}
ac:
	if l == 0 {
		goto b
	}
	Fn12726(m, h)
	a = m.M
	goto b
ae:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cy = m.G0
	i = cy - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	bo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bo | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bo | base.I64_extend_i32_u(i+8)
	Fn8594(m, 17041686, i+16, 19608944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8571(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aK = Fn12723(m, A)
	a = m.M
	if aK == 0 {
		goto ag
	}
	X = aK
	aL = d
	goto S
W:
	Fn8670(m, bU, n+8)
	a = m.M
	goto m
ah:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	aV = b9
	aW = 0
	goto aa
Y:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
X:
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto ai
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b7 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b7 == 2 {
		goto aj
	}
	Fn8564(m, c+95)
	a = m.M
aj:
	b8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if b6 == b8 {
		goto ah
	}
	Fn8565(m, c+56, C)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	D = c + 56
	cV = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cY
	goto c
ai:
	Fn8566(m, c+56)
	a = m.M
	goto ak
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 != 0 {
		goto al
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = o
	H = cf
am:
	bb = b + 40
	Fn9373(m, bb, H, ba, 19774836, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(bb)
	Fn8591(m, b+120, 16968073, b+144)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn12726(m, co)
		a = m.M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9480(m, b+40, l1)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq != 1 {
		goto an
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c4
	cr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs
	if d == 0 {
		goto ao
	}
	be = d
	I = h
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg + -1
	if bg != 1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn8868(m, u+8)
	a = m.M
	if u == -1 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bh + -1
	if bh != 1 {
		goto g
	}
	Fn12725(m, u)
	a = m.M
g:
	bi = be + -1
	if bi != 0 {
		be = bi
		I = I + 4
		goto ap
	}
ao:
	if l != 0 {
		Fn12726(m, h)
		a = m.M
	}
	if bc != 0 {
		Fn12726(m, bd)
		a = m.M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ct == 0 {
		goto b
	}
	Fn12726(m, H)
	a = m.M
	goto b
al:
	t = a4 + 1
	if uint32(o) < uint32(t) {
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o != cg {
		goto n
	}
	F = b + 84
	ch = m.G0
	p = ch - 16
	m.G0 = p
	aa = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a7 = a6 << 1
	if uint32(aa) < uint32(a7) {
		goto aq
	}
	ab = aa
ar:
	Fn11339(m, p+aa, a6, ci, ab, 4, 8)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cj != 1 {
		goto as
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = a8 + t<<3
	if uint32(o) <= uint32(t) {
		goto o
	}
	a9 = (o - t) << 3
	if a9 == 0 {
		goto o
	}
	base.MemoryCopy(m, G+8, G, a9)
o:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(G))) = 19577860
	ba = o + 1
	H = a8
	goto am
aq:
	ab = a7
	goto ar
as:
	cm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cm
	m.G0 = p + 16
	goto n
an:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = Fn12723(m, 112)
	a = m.M
	if e == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
	cw = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bj
	cx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cx != bj {
		Fn12726(m, H)
		a = m.M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn9496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bF, d, L, S, c, G, ar, as, W, at, H, bG, N, bH, bI, au int32
	var av, aw, J, ax, T, ay, I, bJ, bK, bL, X, az, aA, aB, aC, K int32
	var g, bM, O, aD, Y, Z, aE, aF, aG, aH, aa, ab, aI, aJ, aK, aL int32
	var ac, aM, ad, ae, aN, aO, bN, U, aP, af, aQ, aR, ag, aS, b, aT int32
	var ah, ai, aU, aj, aV, aW, aX, aY, aZ, h, ak, bO, a0, al, am, P int32
	var a1, an, ao, a2, a3, bP, Q, a4, bQ, a5, ap, a6, a7, a8, a9, R int32
	var bR, n, bS int32
	var bT, bU, ba, i, bb, bc, bd, be, bf, bg, bh, bi, bV, bW, aq, bX int64
	var bj, bk, V, bY, j, o, p, q, r, s, t, u, v, e, w, bZ int64
	var bl, b0, bm, bn, b1, b2, bo, bp, bq, br, bs, bt, bu, b3, k, bv int64
	var bw, bx, by, bz, bA, bB, b4, b5, l, x, y, z, A, B, C, D int64
	var E, f, F, b6, bC, b7, bD, bE, b8, b9, ca, cb int64
	_ = bH
	bF = m.G0
	d = bF - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = L + 1
	if S == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = c + 1
	ar = int32(uint32(G) >> 3)
	as = ar * 7
	if uint32(c) < 8 {
		goto f
	}
	W = as
g:
	if uint32(S) <= uint32(int32(uint32(W)>>1)) {
		goto h
	}
	at = W + 1
	if uint32(at) < uint32(S) {
		goto i
	}
	H = at
j:
	bG = m.G0
	N = bG - 16
	m.G0 = N
	if H != 0 {
		goto k
	}
	bH = 0
	bT = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bU
l:
	m.G0 = N + 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		R = K
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	bb = 56
	bc = 65280
	bd = 40
	be = 16711680
	bf = 24
	bg = 4278190080
	bh = 8
	bi = -1
	bV = *(*int64)(unsafe.Add(a, uint32(O)))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = L
	Y = 0
	Z = O
	aq = (bV ^ bi) & -9187201950435737472
n:
	if aq != 0 {
		ab = Y
		aI = Z
		V = aq
		goto o
	}
	aE = Y
	aF = Z
p:
	aG = 8
	aH = aE + aG
	aa = aF + aG
	bX = *(*int64)(unsafe.Add(a, uint32(aa)))
	bj = -9187201950435737472
	bk = bX & bj
	if bk == bj {
		aE = aH
		aF = aa
		goto p
	}
	ab = aH
	aI = aa
	V = bk ^ -9187201950435737472
o:
	aJ = 3
	aK = int32(uint32(base.I32_wrap_i64(base.I64_ctz(V)))>>(uint(aJ)%32)) + ab
	bY = *(*int64)(unsafe.Add(a, uint32(O-aK<<(uint(aJ)%32)+-8)))
	j = bW ^ bY
	o = 56
	p = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	u = 8
	v = (j<<(uint(o)%64) | j&p<<(uint(q)%64) | (j&r<<(uint(s)%64) | j&t<<(uint(u)%64)) | (int64(uint64(j)>>(uint(u)%64))&t | int64(uint64(j)>>(uint(s)%64))&r | (int64(uint64(j)>>(uint(q)%64))&p | int64(uint64(j)>>(uint(o)%64))))) * -6364136223846793006
	e = v<<(uint(o)%64) | v&p<<(uint(q)%64) | (v&r<<(uint(s)%64) | v&t<<(uint(u)%64)) | (int64(uint64(v)>>(uint(u)%64))&t | int64(uint64(v)>>(uint(s)%64))&r | (int64(uint64(v)>>(uint(q)%64))&p | int64(uint64(v)>>(uint(o)%64)))) ^ j*3278503208170049880
	w = (e<<(uint(o)%64) | e&p<<(uint(q)%64) | (e&r<<(uint(s)%64) | e&t<<(uint(u)%64)) | (int64(uint64(e)>>(uint(u)%64))&t | int64(uint64(e)>>(uint(s)%64))&r | (int64(uint64(e)>>(uint(q)%64))&p | int64(uint64(e)>>(uint(o)%64))))) * (i ^ bi)
	aL = base.I32_wrap_i64(base.I64_rotl(w<<(uint(o)%64)|w&p<<(uint(q)%64)|(w&r<<(uint(s)%64)|w&t<<(uint(u)%64))|(int64(uint64(w)>>(uint(u)%64))&t|int64(uint64(w)>>(uint(s)%64))&r|(int64(uint64(w)>>(uint(q)%64))&p|int64(uint64(w)>>(uint(o)%64))))^e*(i<<(uint(bb)%64)|i&bc<<(uint(bd)%64)|(i&be<<(uint(bf)%64)|i&bg<<(uint(bh)%64))|(int64(uint64(i)>>(uint(bh)%64))&bg|int64(uint64(i)>>(uint(bf)%64))&be|(int64(uint64(i)>>(uint(bd)%64))&bc|int64(uint64(i)>>(uint(bb)%64))))), e))
	ac = K & aL
	bZ = *(*int64)(unsafe.Add(a, uint32(g+ac)))
	bl = bZ & -9187201950435737472
	if bl != 0 {
		bn = bl
		aN = ac
		goto q
	}
	aM = ac
	ad = 8
r:
	ae = (aM + ad) & K
	b0 = *(*int64)(unsafe.Add(a, uint32(g+ae)))
	bm = b0 & -9187201950435737472
	if bm == 0 {
		aM = ae
		ad = ad + 8
		goto r
	}
	bn = bm
	aN = ae
q:
	aO = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bn)))>>3) + aN) & K
	bN = int32(*(*int8)(unsafe.Add(a, uint32(g+aO))))
	if bN < 0 {
		U = aO
		goto s
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(g)))
	U = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b1&-9187201950435737472))) >> 3)
s:
	aP = int32(uint32(aL) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+U))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(g+(U+-8)&K+8))) = uint8(aP)
	af = -1
	aQ = 3
	b2 = *(*int64)(unsafe.Add(a, uint32(O+(aK^af)<<(uint(aQ)%32))))
	*(*int64)(unsafe.Add(a, uint32(g+(U^af)<<(uint(aQ)%32)))) = b2
	aR = aD + af
	if aR != 0 {
		aD = aR
		Y = ab
		Z = aI
		aq = (V + -1) & V
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM - L
	ag = -1
	if c == 0 {
		R = ag
		goto a
	}
	aS = (c<<3 + 15) & -8
	if c+aS == -9 {
		R = ag
		goto a
	}
	Fn12726(m, O-aS)
	a = m.M
	R = ag
a:
	m.G0 = d + 16
	return R
e:
	bR = m.G0
	n = bR - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19643026
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if G != 0 {
		goto t
	}
	a9 = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9 - L
	R = -1
	goto a
f:
	W = c
	goto g
i:
	H = S
	goto j
k:
	if uint32(H) < 15 {
		goto v
	}
	if 536870911 < uint32(H) {
		goto w
	}
	bI = base.I32_div_u_s(H<<3, int32(7))
	J = int32(1) << (uint(32-base.I32_clz(bI+-1)) % 32)
x:
	ba = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(J)
	if base.I32_wrap_i64(int64(uint64(ba)>>32)) != 0 {
		goto b
	}
	ax = base.I32_wrap_i64(ba)
	if 4294967288 < uint32(ax) {
		goto b
	}
	T = J + 8
	ay = (ax + 7) & -8
	I = T + ay
	if uint32(I) < uint32(T) {
		goto b
	}
	if 2147483640 < uint32(I) {
		goto b
	}
	if I != 0 {
		goto y
	}
	az = 8
z:
	aA = az + ay
	if T == 0 {
		goto A
	}
	base.MemoryFill(m, aA, int32(255), T)
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aB = J + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if uint32(J) < 9 {
		goto B
	}
	aC = int32(uint32(J)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	goto l
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = 4
	av = 8
	if uint32(H) < uint32(au) {
		goto D
	}
	aw = H&av + av
E:
	J = aw
	goto x
D:
	aw = au
	goto E
y:
	if 7 < uint32(I) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	bJ = Fn12730(m, N+12, 8, I)
	a = m.M
	if bJ != 0 {
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	X = bK
H:
	if X != 0 {
		az = X
		goto z
	}
G:
	Fn8571(m, 8, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bL = Fn12722(m, I)
	a = m.M
	X = bL
	goto H
B:
	aC = aB
	goto C
t:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = 0
	ah = ar + base.B2i32(G&7 != aT)
	if ah == 1 {
		aY = aT
		goto I
	}
	ai = 0
	aU = ah & 1073741822
J:
	aj = b + ai
	bo = *(*int64)(unsafe.Add(a, uint32(aj)))
	bp = -1
	bq = 7
	br = 72340172838076673
	bs = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(aj))) = int64(uint64(bo^bp)>>(uint(bq)%64))&br + (bo | bs)
	aV = aj + 8
	bt = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = int64(uint64(bt^bp)>>(uint(bq)%64))&br + (bt | bs)
	aW = ai + 16
	aX = aU + -2
	if aX != 0 {
		ai = aW
		aU = aX
		goto J
	}
	if ah&1 == 0 {
		goto K
	}
	aY = aW
I:
	aZ = b + aY
	bu = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = int64(uint64(bu^-1)>>7)&72340172838076673 + (bu | 9187201950435737471)
K:
	if uint32(G) < 8 {
		goto L
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = b3
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	bv = 56
	bw = 65280
	bx = 40
	by = 16711680
	bz = 24
	bA = 4278190080
	bB = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = 0
M:
	ak = b + h
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bO != 128 {
		goto d
	}
	a0 = 3
	al = b + (h^-1)<<(uint(a0)%32)
N:
	b5 = *(*int64)(unsafe.Add(a, uint32(b-h<<(uint(a0)%32)+-8)))
	l = b4 ^ b5
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	E = (l<<(uint(x)%64) | l&y<<(uint(z)%64) | (l&A<<(uint(B)%64) | l&C<<(uint(D)%64)) | (int64(uint64(l)>>(uint(D)%64))&C | int64(uint64(l)>>(uint(B)%64))&A | (int64(uint64(l)>>(uint(z)%64))&y | int64(uint64(l)>>(uint(x)%64))))) * -6364136223846793006
	f = E<<(uint(x)%64) | E&y<<(uint(z)%64) | (E&A<<(uint(B)%64) | E&C<<(uint(D)%64)) | (int64(uint64(E)>>(uint(D)%64))&C | int64(uint64(E)>>(uint(B)%64))&A | (int64(uint64(E)>>(uint(z)%64))&y | int64(uint64(E)>>(uint(x)%64)))) ^ l*3278503208170049880
	F = (f<<(uint(x)%64) | f&y<<(uint(z)%64) | (f&A<<(uint(B)%64) | f&C<<(uint(D)%64)) | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))&A | (int64(uint64(f)>>(uint(z)%64))&y | int64(uint64(f)>>(uint(x)%64))))) * (k ^ -1)
	am = base.I32_wrap_i64(base.I64_rotl(F<<(uint(x)%64)|F&y<<(uint(z)%64)|(F&A<<(uint(B)%64)|F&C<<(uint(D)%64))|(int64(uint64(F)>>(uint(D)%64))&C|int64(uint64(F)>>(uint(B)%64))&A|(int64(uint64(F)>>(uint(z)%64))&y|int64(uint64(F)>>(uint(x)%64))))^f*(k<<(uint(bv)%64)|k&bw<<(uint(bx)%64)|(k&by<<(uint(bz)%64)|k&bA<<(uint(bB)%64))|(int64(uint64(k)>>(uint(bB)%64))&bA|int64(uint64(k)>>(uint(bz)%64))&by|(int64(uint64(k)>>(uint(bx)%64))&bw|int64(uint64(k)>>(uint(bv)%64))))), f))
	P = c & am
	b6 = *(*int64)(unsafe.Add(a, uint32(b+P)))
	bC = b6 & -9187201950435737472
	if bC != 0 {
		a2 = P
		bE = bC
		goto O
	}
	a1 = P
	an = 8
P:
	ao = (a1 + an) & c
	b7 = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	bD = b7 & -9187201950435737472
	if bD == 0 {
		a1 = ao
		an = an + 8
		goto P
	}
	a2 = ao
	bE = bD
O:
	a3 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bE)))>>3) + a2) & c
	bP = int32(*(*int8)(unsafe.Add(a, uint32(b+a3))))
	if bP < 0 {
		Q = a3
		goto Q
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	Q = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b8&-9187201950435737472))) >> 3)
Q:
	if uint32((Q-P^(h-P))&c) < 8 {
		goto R
	}
	a4 = b + Q
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = int32(uint32(am) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(b+(Q+-8)&c+8))) = uint8(a5)
	ap = b + (Q^-1)<<3
	if bQ != 255 {
		goto S
	}
	a6 = 255
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a6)
	b9 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b9
d:
	if h != c {
		h = h + 1
		goto M
	}
	if uint32(c) < 8 {
		goto T
	}
	a8 = as
U:
	a9 = a8
	goto u
L:
	if G == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, b, G)
	goto c
R:
	a7 = int32(uint32(am) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a7)
	goto d
S:
	ca = *(*int64)(unsafe.Add(a, uint32(al)))
	cb = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(al))) = cb
	*(*int64)(unsafe.Add(a, uint32(ap))) = ca
	goto N
T:
	a8 = c
	goto U
}
func Fn9517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bG, d, J, U, c, E, at, au, Y, av, F, bH, K, bI, bJ, aw int32
	var ax, ay, H, az, V, aA, G, bK, bL, bM, Z, aB, aC, aD, aE, I int32
	var g, bN, L, aF, aa, ab, aG, aH, aI, aJ, ac, ad, aK, aL, aM, ae int32
	var aN, af, ag, aO, aP, bO, W, aQ, ah, aR, bP, aS, ai, aT, b, aU int32
	var aj, ak, aV, al, aW, aX, aY, aZ, a0, h, am, bQ, a1, an, ao, N int32
	var a2, ap, aq, a3, a4, bR, O, a5, bS, a6, ar, a7, bT, bU, bV, a8 int32
	var a9, ba, P, bW, k, bX int32
	var bY, bZ, bb, i, bc, bd, be, bf, bg, bh, bi, bj, b0, Q, as, b1 int64
	var bk, bl, X, b2, R, l, n, o, p, q, r, s, t, e, u, b3 int64
	var bm, b4, bn, bo, b5, bp, bq, br, bs, bt, bu, bv, b6, j, bw, bx int64
	var by, bz, bA, bB, bC, S, b7, T, v, w, x, y, z, A, B, C int64
	var f, D, b8, bD, b9, bE, bF, ca int64
	_ = bI
	bG = m.G0
	d = bG - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = J + 1
	if U == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = c + 1
	at = int32(uint32(E) >> 3)
	au = at * 7
	if uint32(c) < 8 {
		goto f
	}
	Y = au
g:
	if uint32(U) <= uint32(int32(uint32(Y)>>1)) {
		goto h
	}
	av = Y + 1
	if uint32(av) < uint32(U) {
		goto i
	}
	F = av
j:
	bH = m.G0
	K = bH - 16
	m.G0 = K
	if F != 0 {
		goto k
	}
	bI = 0
	bY = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bZ
l:
	m.G0 = K + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		P = I
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = 56
	bd = 65280
	be = 40
	bf = 16711680
	bg = 24
	bh = 4278190080
	bi = 8
	bj = -1
	b0 = *(*int64)(unsafe.Add(a, uint32(L)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = J
	aa = 0
	ab = L
	as = (b0 ^ bj) & -9187201950435737472
n:
	if as != 0 {
		ad = aa
		aK = ab
		X = as
		goto o
	}
	aG = aa
	aH = ab
p:
	aI = 8
	aJ = aG + aI
	ac = aH + aI
	b1 = *(*int64)(unsafe.Add(a, uint32(ac)))
	bk = -9187201950435737472
	bl = b1 & bk
	if bl == bk {
		aG = aJ
		aH = ac
		goto p
	}
	ad = aJ
	aK = ac
	X = bl ^ -9187201950435737472
o:
	aL = int32(uint32(base.I32_wrap_i64(base.I64_ctz(X)))>>3) + ad
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(L-aL<<2+-4))))
	R = Q ^ b2
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	t = (R<<(uint(l)%64) | R&n<<(uint(o)%64) | (R&p<<(uint(q)%64) | R&r<<(uint(s)%64)) | (int64(uint64(Q)>>(uint(s)%64))&r | int64(uint64(Q)>>(uint(q)%64))&p | (int64(uint64(Q)>>(uint(o)%64))&n | int64(uint64(Q)>>(uint(l)%64))))) * -6364136223846793006
	e = t<<(uint(l)%64) | t&n<<(uint(o)%64) | (t&p<<(uint(q)%64) | t&r<<(uint(s)%64)) | (int64(uint64(t)>>(uint(s)%64))&r | int64(uint64(t)>>(uint(q)%64))&p | (int64(uint64(t)>>(uint(o)%64))&n | int64(uint64(t)>>(uint(l)%64)))) ^ R*3278503208170049880
	u = (e<<(uint(l)%64) | e&n<<(uint(o)%64) | (e&p<<(uint(q)%64) | e&r<<(uint(s)%64)) | (int64(uint64(e)>>(uint(s)%64))&r | int64(uint64(e)>>(uint(q)%64))&p | (int64(uint64(e)>>(uint(o)%64))&n | int64(uint64(e)>>(uint(l)%64))))) * (i ^ bj)
	aM = base.I32_wrap_i64(base.I64_rotl(u<<(uint(l)%64)|u&n<<(uint(o)%64)|(u&p<<(uint(q)%64)|u&r<<(uint(s)%64))|(int64(uint64(u)>>(uint(s)%64))&r|int64(uint64(u)>>(uint(q)%64))&p|(int64(uint64(u)>>(uint(o)%64))&n|int64(uint64(u)>>(uint(l)%64))))^e*(i<<(uint(bc)%64)|i&bd<<(uint(be)%64)|(i&bf<<(uint(bg)%64)|i&bh<<(uint(bi)%64))|(int64(uint64(i)>>(uint(bi)%64))&bh|int64(uint64(i)>>(uint(bg)%64))&bf|(int64(uint64(i)>>(uint(be)%64))&bd|int64(uint64(i)>>(uint(bc)%64))))), e))
	ae = I & aM
	b3 = *(*int64)(unsafe.Add(a, uint32(g+ae)))
	bm = b3 & -9187201950435737472
	if bm != 0 {
		bo = bm
		aO = ae
		goto q
	}
	aN = ae
	af = 8
r:
	ag = (aN + af) & I
	b4 = *(*int64)(unsafe.Add(a, uint32(g+ag)))
	bn = b4 & -9187201950435737472
	if bn == 0 {
		aN = ag
		af = af + 8
		goto r
	}
	bo = bn
	aO = ag
q:
	aP = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3) + aO) & I
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g+aP))))
	if bO < 0 {
		W = aP
		goto s
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(g)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(b5&-9187201950435737472))) >> 3)
s:
	aQ = int32(uint32(aM) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+W))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(g+(W+-8)&I+8))) = uint8(aQ)
	ah = -1
	aR = 2
	bP = *(*int32)(unsafe.Add(a, uint32(L+(aL^ah)<<(uint(aR)%32))))
	*(*int32)(unsafe.Add(a, uint32(g+(W^ah)<<(uint(aR)%32)))) = bP
	aS = aF + ah
	if aS != 0 {
		aF = aS
		aa = ad
		ab = aK
		as = (X + -1) & X
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN - J
	ai = -1
	if c == 0 {
		P = ai
		goto a
	}
	aT = (c<<2 + 11) & -8
	if c+aT == -9 {
		P = ai
		goto a
	}
	Fn12726(m, L-aT)
	a = m.M
	P = ai
a:
	m.G0 = d + 16
	return P
e:
	bW = m.G0
	k = bW - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19643026
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if E != 0 {
		goto t
	}
	ba = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba - J
	P = -1
	goto a
f:
	Y = c
	goto g
i:
	F = U
	goto j
k:
	if uint32(F) < 15 {
		goto v
	}
	if 536870911 < uint32(F) {
		goto w
	}
	bJ = base.I32_div_u_s(F<<3, int32(7))
	H = int32(1) << (uint(32-base.I32_clz(bJ+-1)) % 32)
x:
	bb = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(H)
	if base.I32_wrap_i64(int64(uint64(bb)>>32)) != 0 {
		goto b
	}
	az = base.I32_wrap_i64(bb)
	if 4294967288 < uint32(az) {
		goto b
	}
	V = H + 8
	aA = (az + 7) & -8
	G = V + aA
	if uint32(G) < uint32(V) {
		goto b
	}
	if 2147483640 < uint32(G) {
		goto b
	}
	if G != 0 {
		goto y
	}
	aB = 8
z:
	aC = aB + aA
	if V == 0 {
		goto A
	}
	base.MemoryFill(m, aC, int32(255), V)
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aD = H + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if uint32(H) < 9 {
		goto B
	}
	aE = int32(uint32(H)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	goto l
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aw = 4
	ax = 8
	if uint32(F) < uint32(aw) {
		goto D
	}
	ay = F&ax + ax
E:
	H = ay
	goto x
D:
	ay = aw
	goto E
y:
	if 7 < uint32(G) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	bK = Fn12730(m, K+12, 8, G)
	a = m.M
	if bK != 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Z = bL
H:
	if Z != 0 {
		aB = Z
		goto z
	}
G:
	Fn8571(m, 8, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bM = Fn12722(m, G)
	a = m.M
	Z = bM
	goto H
B:
	aE = aD
	goto C
t:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = 0
	aj = at + base.B2i32(E&7 != aU)
	if aj == 1 {
		aZ = aU
		goto I
	}
	ak = 0
	aV = aj & 1073741822
J:
	al = b + ak
	bp = *(*int64)(unsafe.Add(a, uint32(al)))
	bq = -1
	br = 7
	bs = 72340172838076673
	bt = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(al))) = int64(uint64(bp^bq)>>(uint(br)%64))&bs + (bp | bt)
	aW = al + 8
	bu = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = int64(uint64(bu^bq)>>(uint(br)%64))&bs + (bu | bt)
	aX = ak + 16
	aY = aV + -2
	if aY != 0 {
		ak = aX
		aV = aY
		goto J
	}
	if aj&1 == 0 {
		goto K
	}
	aZ = aX
I:
	a0 = b + aZ
	bv = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = int64(uint64(bv^-1)>>7)&72340172838076673 + (bv | 9187201950435737471)
K:
	if uint32(E) < 8 {
		goto L
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+E))) = b6
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	bw = 56
	bx = 65280
	by = 40
	bz = 16711680
	bA = 24
	bB = 4278190080
	bC = 8
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = 0
M:
	am = b + h
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bQ != 128 {
		goto d
	}
	a1 = 2
	an = b + (h^-1)<<(uint(a1)%32)
N:
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b-h<<(uint(a1)%32)+-4))))
	T = S ^ b7
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	C = (T<<(uint(v)%64) | T&w<<(uint(x)%64) | (T&y<<(uint(z)%64) | T&A<<(uint(B)%64)) | (int64(uint64(S)>>(uint(B)%64))&A | int64(uint64(S)>>(uint(z)%64))&y | (int64(uint64(S)>>(uint(x)%64))&w | int64(uint64(S)>>(uint(v)%64))))) * -6364136223846793006
	f = C<<(uint(v)%64) | C&w<<(uint(x)%64) | (C&y<<(uint(z)%64) | C&A<<(uint(B)%64)) | (int64(uint64(C)>>(uint(B)%64))&A | int64(uint64(C)>>(uint(z)%64))&y | (int64(uint64(C)>>(uint(x)%64))&w | int64(uint64(C)>>(uint(v)%64)))) ^ T*3278503208170049880
	D = (f<<(uint(v)%64) | f&w<<(uint(x)%64) | (f&y<<(uint(z)%64) | f&A<<(uint(B)%64)) | (int64(uint64(f)>>(uint(B)%64))&A | int64(uint64(f)>>(uint(z)%64))&y | (int64(uint64(f)>>(uint(x)%64))&w | int64(uint64(f)>>(uint(v)%64))))) * (j ^ -1)
	ao = base.I32_wrap_i64(base.I64_rotl(D<<(uint(v)%64)|D&w<<(uint(x)%64)|(D&y<<(uint(z)%64)|D&A<<(uint(B)%64))|(int64(uint64(D)>>(uint(B)%64))&A|int64(uint64(D)>>(uint(z)%64))&y|(int64(uint64(D)>>(uint(x)%64))&w|int64(uint64(D)>>(uint(v)%64))))^f*(j<<(uint(bw)%64)|j&bx<<(uint(by)%64)|(j&bz<<(uint(bA)%64)|j&bB<<(uint(bC)%64))|(int64(uint64(j)>>(uint(bC)%64))&bB|int64(uint64(j)>>(uint(bA)%64))&bz|(int64(uint64(j)>>(uint(by)%64))&bx|int64(uint64(j)>>(uint(bw)%64))))), f))
	N = c & ao
	b8 = *(*int64)(unsafe.Add(a, uint32(b+N)))
	bD = b8 & -9187201950435737472
	if bD != 0 {
		a3 = N
		bF = bD
		goto O
	}
	a2 = N
	ap = 8
P:
	aq = (a2 + ap) & c
	b9 = *(*int64)(unsafe.Add(a, uint32(b+aq)))
	bE = b9 & -9187201950435737472
	if bE == 0 {
		a2 = aq
		ap = ap + 8
		goto P
	}
	a3 = aq
	bF = bE
O:
	a4 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF)))>>3) + a3) & c
	bR = int32(*(*int8)(unsafe.Add(a, uint32(b+a4))))
	if bR < 0 {
		O = a4
		goto Q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)))
	O = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ca&-9187201950435737472))) >> 3)
Q:
	if uint32((O-N^(h-N))&c) < 8 {
		goto R
	}
	a5 = b + O
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = int32(uint32(ao) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(b+(O+-8)&c+8))) = uint8(a6)
	ar = b + (O^-1)<<2
	if bS != 255 {
		goto S
	}
	a7 = 255
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a7)
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bT
d:
	if h != c {
		h = h + 1
		goto M
	}
	if uint32(c) < 8 {
		goto T
	}
	a9 = au
U:
	ba = a9
	goto u
L:
	if E == 0 {
		goto c
	}
	base.MemoryCopy(m, b+8, b, E)
	goto c
R:
	a8 = int32(uint32(ao) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(h+-8)+8))) = uint8(a8)
	goto d
S:
	bU = *(*int32)(unsafe.Add(a, uint32(an)))
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bV
	*(*int32)(unsafe.Add(a, uint32(ar))) = bU
	goto N
T:
	a9 = c
	goto U
}
func Fn9562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bf, b, ad, g, bg, bh, ae, w, bi, bj, bk, bl, o, af, ag, bm int32
	var bn, bo, bp, x, ah, bq, ai, c, br, aj, S, ak, p, y, al, z int32
	var am, an, bs, T, A, bt, bu, bv, bw, bx, ao, ap, f, B, U, aq int32
	var ar, h, as, i, by, bz, at, C, bA, bB, bC, bD, q, au, av, bE int32
	var bF, bG, bH, D, aw, bI, ax, d, bJ, E, ay, r, F, az, G, aA int32
	var aB, bK, V, H, bL, bM, bN, bO, bP, aC, aD, j, I, s, W, aE int32
	var aF, J, K, aG, k, bQ, bR, aH, L, bS, bT, bU, bV, t, aI, aJ int32
	var bW, bX, bY, bZ, N, aK, b0, aL, e, b1, X, aM, u, O, aN, P int32
	var aO, aP, b2, Y, Q, b3, b4, b5, b6, b7, aQ, aR, b8, l, R, Z int32
	var aS, aT, aa, b9, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ca, cb, cc, cd, ce, cf, cg int32
	var v, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, ab, n, ac, cP int64
	_ = b9
	bf = m.G0
	b = bf - 320
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ad == 0 {
		goto m
	}
	g = Fn2153(m, ad)
	a = m.M
	if g != 0 {
		goto n
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bh + 88
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg
	if w == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[98]))
	if bj == 2 {
		goto p
	}
	bk = 0
	bl = m.G0
	o = bl - 16
	m.G0 = o
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bk
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 319
	bm = *(*int32)(unsafe.Add(a, _consts[98]))
	if bm != 2 {
		goto q
	}
	Fn4273(m, ag)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = af
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bo == bn {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = o + 16
p:
	bp = *(*int32)(unsafe.Add(a, _consts[99]))
	if bi == bp {
		goto r
	}
	x = b + 200
	ah = 0
	bq = m.G0
	ai = 48
	c = bq - ai
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ah)
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(br)
	Fn11411(m, c+36, c+47)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cl
	m.G0 = c + ai
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 200
	cm = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
a:
	m.G0 = b + 320
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if as == 0 {
		goto t
	}
	i = Fn2153(m, as)
	a = m.M
	if i != 0 {
		goto u
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	at = bz + 88
	C = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = by
	if C == 0 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = *(*int32)(unsafe.Add(a, _consts[98]))
	if bB == 2 {
		goto w
	}
	bC = 0
	bD = m.G0
	q = bD - 16
	m.G0 = q
	au = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bC
	av = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 319
	bE = *(*int32)(unsafe.Add(a, _consts[98]))
	if bE != 2 {
		goto x
	}
	Fn4273(m, av)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = au
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bG == bF {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = q + 16
w:
	bH = *(*int32)(unsafe.Add(a, _consts[99]))
	if bA == bH {
		goto y
	}
	D = b + 240
	aw = 0
	bI = m.G0
	ax = 48
	d = bI - ax
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aw)
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bJ)
	Fn11411(m, d+36, d+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = cw
	m.G0 = d + ax
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = b + 240
	cx = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	v = h
b:
	if v == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12726(m, ch)
	a = m.M
	goto a
A:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	am = Fn3114(m, g, b+36)
	a = m.M
	if am != 0 {
		goto C
	}
	an = b + 112
	bs = m.G0
	T = bs - 16
	m.G0 = T
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = *(*int32)(unsafe.Add(a, _consts[98]))
	if bu == 2 {
		goto E
	}
	Fn8564(m, T+15)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, _consts[99]))
	if bt == bv {
		goto F
	}
	Fn8565(m, an, A)
	a = m.M
G:
	m.G0 = T + 16
	cq = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cs
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
o:
	p = b + 200
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aj = 4
	S = Fn12723(m, aj)
	a = m.M
	if S == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 1701736270
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	h = aj
	goto c
q:
	Fn11406(m, o+4)
	a = m.M
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(al)
	goto s
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f != 0 {
		goto I
	}
	U = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		h = f
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		h = f
		goto c
	}
	Fn2144(m, g)
	a = m.M
	h = f
	goto c
F:
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8566(m, an)
	a = m.M
	goto G
I:
	B = Fn12723(m, f)
	a = m.M
	if B == 0 {
		goto A
	}
	if f == 0 {
		U = B
		goto i
	}
	base.MemoryCopy(m, B, am, f)
	U = B
	goto i
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aG == 0 {
		goto J
	}
	k = Fn2153(m, aG)
	a = m.M
	if k != 0 {
		goto K
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = bR + 88
	L = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bQ
	if L == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bT = *(*int32)(unsafe.Add(a, _consts[98]))
	if bT == 2 {
		goto M
	}
	bU = 0
	bV = m.G0
	t = bV - 16
	m.G0 = t
	aI = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bU
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 319
	bW = *(*int32)(unsafe.Add(a, _consts[98]))
	if bW != 2 {
		goto N
	}
	Fn4273(m, aJ)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aI
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bY == bX {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = t + 16
M:
	bZ = *(*int32)(unsafe.Add(a, _consts[99]))
	if bS == bZ {
		goto O
	}
	N = b + 280
	aK = 0
	b0 = m.G0
	aL = 48
	e = b0 - aL
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aK)
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b1)
	Fn11411(m, e+36, e+47)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = cH
	m.G0 = e + aL
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = b + 280
	cI = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
f:
	if K != 0 {
		v = h
		goto b
	}
	Fn12726(m, J)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = b8
	goto b
Q:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aA = Fn3114(m, i, b+36)
	a = m.M
	if aA != 0 {
		goto S
	}
	aB = b + 112
	bK = m.G0
	V = bK - 16
	m.G0 = V
	H = Fn4125(m)
	a = m.M
	if H == 0 {
		goto T
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[98]))
	if bM == 2 {
		goto U
	}
	Fn8564(m, V+15)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, _consts[99]))
	if bL == bN {
		goto V
	}
	Fn8565(m, aB, H)
	a = m.M
W:
	m.G0 = V + 16
	cB = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cD
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		v = h
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		v = h
		goto b
	}
	Fn2144(m, i)
	a = m.M
	v = h
	goto b
v:
	r = b + 240
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	E = Fn12723(m, 4)
	a = m.M
	if E == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1701736270
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	J = E
	K = 0
	goto d
x:
	Fn11406(m, q+4)
	a = m.M
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(az)
	goto z
S:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j != 0 {
		goto Y
	}
	s = 1
k:
	W = base.B2i32(j == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		J = s
		K = W
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		J = s
		K = W
		goto d
	}
	Fn2144(m, i)
	a = m.M
	J = s
	K = W
	goto d
V:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8566(m, aB)
	a = m.M
	goto W
Y:
	I = Fn12723(m, j)
	a = m.M
	if I == 0 {
		goto Q
	}
	if j == 0 {
		s = I
		goto k
	}
	base.MemoryCopy(m, I, aA, j)
	s = I
	goto k
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	b9 = base.B2i32(aa == 1)
	if aa == 1 {
		goto Z
	}
	aU = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	if aa == 1 {
		goto ab
	}
	aV = 19595178
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if aW != 0 {
		goto ad
	}
	aX = 5
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	if aW != 0 {
		goto af
	}
	aY = 19595178
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if aZ != 0 {
		goto ah
	}
	a0 = 5
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if aZ != 0 {
		goto aj
	}
	a1 = 19595178
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if a2 != 0 {
		goto al
	}
	a3 = 5
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	if a2 != 0 {
		goto an
	}
	a4 = 19595178
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+39)))
	if a5 != 0 {
		goto ap
	}
	a6 = 5
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	if a5 != 0 {
		goto ar
	}
	a7 = 19595178
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if a8 != 0 {
		goto at
	}
	a9 = 5
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	if a8 != 0 {
		goto av
	}
	ba = 19595178
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if bb != 0 {
		goto ax
	}
	bc = 5
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if bb != 0 {
		goto az
	}
	bd = 19595178
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	ab = 32
	n = base.I64_extend_i32_u(int32(4606)) << (uint(ab) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n | base.I64_extend_i32_u(b+96)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n | base.I64_extend_i32_u(b+64)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n | base.I64_extend_i32_u(b+48)
	be = 12
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(int32(4737))<<(uint(ab)%64) | base.I64_extend_i32_u(l1+be)
	ac = base.I64_extend_i32_u(int32(4631)) << (uint(ab) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac | base.I64_extend_i32_u(b+36)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac | base.I64_extend_i32_u(b+be)
	Fn8591(m, b, 17040799, b+104)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ca != 0 {
		cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn12726(m, cb)
		a = m.M
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cc != 0 {
		cd = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, cd)
		a = m.M
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ce != 0 {
		cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12726(m, cf)
		a = m.M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cg
	cP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aB:
	Fn8571(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l != 0 {
		goto aE
	}
	Z = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aO = Fn3114(m, k, b+96)
	a = m.M
	if aO != 0 {
		goto aD
	}
	aP = b + 112
	b2 = m.G0
	Y = b2 - 16
	m.G0 = Y
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		goto aF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b4 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b4 == 2 {
		goto aG
	}
	Fn8564(m, Y+15)
	a = m.M
aG:
	b5 = *(*int32)(unsafe.Add(a, _consts[99]))
	if b3 == b5 {
		goto aH
	}
	Fn8565(m, aP, Q)
	a = m.M
aI:
	m.G0 = Y + 16
	cM = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cO
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
	goto f
L:
	u = b + 280
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto aJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	X = Fn12723(m, 4)
	a = m.M
	if X == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 1701736270
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	goto e
N:
	Fn11406(m, t+4)
	a = m.M
	goto j
aJ:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aN)
	goto P
aH:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8566(m, aP)
	a = m.M
	goto aI
aE:
	R = Fn12723(m, l)
	a = m.M
	if R == 0 {
		goto aB
	}
	if l == 0 {
		Z = R
		goto l
	}
	base.MemoryCopy(m, R, aO, l)
	Z = R
	goto l
Z:
	aU = 4
	goto aa
ab:
	aV = 19595168
	goto ac
ad:
	aX = 4
	goto ae
af:
	aY = 19595168
	goto ag
ah:
	a0 = 4
	goto ai
aj:
	a1 = 19595168
	goto ak
al:
	a3 = 4
	goto am
an:
	a4 = 19595168
	goto ao
ap:
	a6 = 4
	goto aq
ar:
	a7 = 19595168
	goto as
at:
	a9 = 4
	goto au
av:
	ba = 19595168
	goto aw
ax:
	bc = 4
	goto ay
az:
	bd = 19595168
	goto aA
}
func Fn10011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ci, cj, b, ck, cl, aw, cm, cn, q, ax, ay, co, cp, cq, cr, az int32
	var h, o, aA, aB, cs, d, aC, T, ct, U, cu, cv, cw, cx, V, cy int32
	var cz, aD, aE, aF, cA, aG, as, cB, i, cC, aH, cD, e, aI, W, cE int32
	var X, cF, cG, cH, cI, Y, cJ, cK, aJ, aK, aL, cL, cM, at, cN, cO int32
	var cP, aM, cQ, cR, r, aN, aO, cS, cT, cU, cV, aP, aQ, j, cW, aR int32
	var cX, f, aS, Z, cY, aa, cZ, c0, c1, ab, aT, aU, c2, c3, c4, aV int32
	var c5, c6, s, aW, aX, c7, c8, c9, da, aY, aZ, k, db, a0, dc, g int32
	var a1, ac, dd, ad, de, df, dg, ae, a2, a3, au, dh, di, dj, a4, dk int32
	var dl, t, a5, a6, dm, dn, do, dp, a7, dq, af, a8, a9, l, u, dr int32
	var ds, v, dt, du, ba, w, dv, p, bb, av, bc, ag, dw, dx, dy, ah int32
	var bd, be, bf, dz, x, n, dA, y, bg, ai, dB, dC, dD, aj, bh, bi int32
	var dE, bj, bk, ak, dF, bl, bm, z, bn, dG, A, H, B, al, dH, dI int32
	var dJ, bo, bp, dK, am, bq, br, dL, dM, C, dN, dO, c, dP, dQ, bs int32
	var dR, bt, dS, bu, dT, dU, dV, an, bv, bw, bx, dW, dX, dY, dZ, D int32
	var d0, d1, by, d2, I, d3, d4, bz, bA, bB, d5, d6, E, d7, d8, bC int32
	var d9, J, ea, eb, bD, bE, K, ec, ed, bF, bG, bH, ee, ef, F, eg int32
	var eh, bI, ei, L, ej, ek, bJ, bK, N, el, em, bL, bM, O, en, eo int32
	var bN, bO, bP, ep, eq, G, er, es, bQ, et, P, eu, ev, bR, bS, Q int32
	var ew, ex, bT, bU, R, ey, ez, bV, bW, S, eA, eB, bX, bY, bZ, eC int32
	var ao, b0, eD, b1, ap, b2, b3, eE, eF, b4, b5 int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, b6, e4, e5, e6, e7, b7, e8, e9 int64
	var fa, b8, b9, ca, cb, aq, fb, fc, fd, fe, ff, cc, fg, fh, fi, fj int64
	var cd, fk, fl, fm, ce, cf, cg, ch, ar, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	_, _, _, _, _, _, _, _, _, _ = ci, cN, c2, dh, dr, dN, dY, d5, ee, ep
	ci = 0
	cj = m.G0
	b = cj - 336
	m.G0 = b
	eG = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = eG
	ck = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 335
	if ck == 2 {
		az = 20509988
		goto C
	}
	cl = 20509984
	aw = b + 8
	cm = 0
	cn = m.G0
	q = cn - 32
	m.G0 = q
	ax = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cm
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ax
	co = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = co
	eH = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eH
	cp = *(*int32)(unsafe.Add(a, _consts[110]))
	if cp != 2 {
		goto D
	}
	Fn4273(m, ay)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = ax
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if cr == cq {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = q + 32
	az = 20509988
C:
	h = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = 0
	cs = m.G0
	d = cs - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aB
	aC = Fn1799(m, o, aA, d+44)
	a = m.M
	if aC < aB {
		goto E
	}
	if aC == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, T)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ct == 0 {
		goto G
	}
	eI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eL
	aD = 1
H:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aF
	if aF != 0 {
		goto c
	}
	Fn2144(m, T)
	a = m.M
c:
	m.G0 = d + 96
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cA != 1 {
		goto I
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
J:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 336
	return
D:
	Fn8670(m, cl, q+8)
	a = m.M
	goto s
K:
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cz)
	aD = 0
	goto H
F:
	cy = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cy)
	goto c
E:
	U = Fn4125(m)
	a = m.M
	if U == 0 {
		goto L
	}
	cu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cv = *(*int32)(unsafe.Add(a, _consts[98]))
	if cv == 2 {
		goto M
	}
	Fn8564(m, d+95)
	a = m.M
M:
	cw = *(*int32)(unsafe.Add(a, _consts[99]))
	if cu == cw {
		goto K
	}
	Fn8565(m, d+56, U)
	a = m.M
N:
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cx)
	V = d + 56
	eM = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eP
	goto c
L:
	Fn8566(m, d+56)
	a = m.M
	goto N
I:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aG != 2 {
		as = aG
		goto O
	}
	if l2 != 0 {
		goto P
	}
	as = 2
O:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(b)+169)) = uint8(as)
	at = as
Q:
	cN = 0
	e2 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = e2
	cO = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if cO == 2 {
		aP = 20510116
		goto R
	}
	cP = 20510112
	aM = b + 128
	cQ = 0
	cR = m.G0
	r = cR - 32
	m.G0 = r
	aN = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cQ
	aO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aN
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cS
	e3 = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = e3
	cT = *(*int32)(unsafe.Add(a, _consts[112]))
	if cT != 2 {
		goto S
	}
	Fn4273(m, aO)
	a = m.M
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aN
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if cV == cU {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = r + 32
	aP = 20510116
R:
	aQ = 8
	j = b + aQ
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = 0
	cX = m.G0
	f = cX - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aR
	aS = Fn1799(m, o, cW, f+aQ)
	a = m.M
	if aS < aR {
		goto T
	}
	if aS == 0 {
		goto U
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn9706(m, f+8, Z)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cY != 0 {
		goto V
	}
	b8 = b6
	b9 = 0
	ca = 1
W:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(j))) = b9
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	if aU != 0 {
		goto d
	}
	Fn2144(m, Z)
	a = m.M
d:
	m.G0 = f + 96
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if fb != 1 {
		goto X
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fd
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
P:
	i = b + 168
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = 0
	cD = m.G0
	e = cD - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aH
	aI = Fn1799(m, cC, aA, e+44)
	a = m.M
	if aI < aH {
		goto Y
	}
	if aI == 0 {
		goto Z
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, W)
	a = m.M
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cE == 0 {
		goto aa
	}
	eU = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eX
	aJ = 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	if aL != 0 {
		goto e
	}
	Fn2144(m, W)
	a = m.M
e:
	m.G0 = e + 96
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if cL != 0 {
		goto J
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+169)))
	at = cM
	goto Q
ac:
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(cK)
	aJ = 0
	goto ab
Z:
	cJ = 512
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cJ)
	goto e
Y:
	X = Fn4125(m)
	a = m.M
	if X == 0 {
		goto ad
	}
	cF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cG = *(*int32)(unsafe.Add(a, _consts[98]))
	if cG == 2 {
		goto ae
	}
	Fn8564(m, e+95)
	a = m.M
ae:
	cH = *(*int32)(unsafe.Add(a, _consts[99]))
	if cF == cH {
		goto ac
	}
	Fn8565(m, e+56, X)
	a = m.M
af:
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cI)
	Y = e + 56
	eY = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = e1
	goto e
ad:
	Fn8566(m, e+56)
	a = m.M
	goto af
S:
	Fn8670(m, cP, r+8)
	a = m.M
	goto t
ag:
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e8 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(f)+24))
	b8 = fa
	b9 = 1
	ca = b6
	goto W
U:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(j))) = b7
	goto d
T:
	aa = Fn4125(m)
	a = m.M
	if aa == 0 {
		goto ah
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c0 = *(*int32)(unsafe.Add(a, _consts[98]))
	if c0 == 2 {
		goto ai
	}
	Fn8564(m, f+95)
	a = m.M
ai:
	c1 = *(*int32)(unsafe.Add(a, _consts[99]))
	if cZ == c1 {
		goto ag
	}
	Fn8565(m, f+56, aa)
	a = m.M
aj:
	*(*int64)(unsafe.Add(a, uint32(j))) = 1
	ab = f + 56
	e4 = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = e7
	goto d
ah:
	Fn8566(m, f+56)
	a = m.M
	goto aj
X:
	c2 = 0
	fe = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = fe
	c3 = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if c3 == 2 {
		aY = 20510004
		goto ak
	}
	c4 = 20510000
	aV = b + 128
	c5 = 0
	c6 = m.G0
	s = c6 - 32
	m.G0 = s
	aW = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = c5
	aX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aW
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c7
	ff = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ff
	c8 = *(*int32)(unsafe.Add(a, _consts[114]))
	if c8 != 2 {
		goto al
	}
	Fn4273(m, aX)
	a = m.M
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aW
	da = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if da == c9 {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = s + 32
	aY = 20510004
ak:
	aZ = 8
	k = b + aZ
	db = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = 0
	dc = m.G0
	g = dc - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	a1 = Fn1799(m, o, db, g+aZ)
	a = m.M
	if a1 < a0 {
		goto am
	}
	if a1 == 0 {
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn9706(m, g+8, ac)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(g)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dd != 0 {
		goto ao
	}
	ce = cc
	cf = 0
	cg = 1
ap:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(k))) = cf
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a3
	if a3 != 0 {
		goto f
	}
	Fn2144(m, ac)
	a = m.M
f:
	m.G0 = g + 96
	ch = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if fn != 1 {
		goto aq
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fp
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
al:
	Fn8670(m, c4, s+8)
	a = m.M
	goto u
ar:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fk = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ce = fm
	cf = 1
	cg = cc
	goto ap
an:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(k))) = cd
	goto f
am:
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		goto as
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	df = *(*int32)(unsafe.Add(a, _consts[98]))
	if df == 2 {
		goto at
	}
	Fn8564(m, g+95)
	a = m.M
at:
	dg = *(*int32)(unsafe.Add(a, _consts[99]))
	if de == dg {
		goto ar
	}
	Fn8565(m, g+56, ad)
	a = m.M
au:
	*(*int64)(unsafe.Add(a, uint32(k))) = 1
	ae = g + 56
	fg = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fj
	goto f
as:
	Fn8566(m, g+56)
	a = m.M
	goto au
aq:
	if at&255 == 2 {
		goto av
	}
	au = at
aw:
	if ar|aq == 0 {
		goto ax
	}
	if au&1 != 0 {
		goto ay
	}
ax:
	dh = 0
	fq = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = fq
	di = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if di == 2 {
		a7 = 20510020
		goto az
	}
	dj = 20510016
	a4 = b + 128
	dk = 0
	dl = m.G0
	t = dl - 32
	m.G0 = t
	a5 = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = dk
	a6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = a5
	dm = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dm
	fr = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fr
	dn = *(*int32)(unsafe.Add(a, _consts[116]))
	if dn != 2 {
		goto aA
	}
	Fn4273(m, a6)
	a = m.M
	do = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = a5
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if dp == do {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = t + 32
	a7 = 20510020
az:
	Fn10101(m, b+8, o, a7)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dq == 0 {
		goto aB
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
av:
	au = 0
	goto aw
b:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[95]))
	if eE < eF {
		goto aC
	}
	Fn8601(m, l)
	a = m.M
	goto a
g:
	b0 = 8
	eD = m.G0
	b1 = eD - 16
	m.G0 = b1
	ap = Fn12722(m, b0)
	a = m.M
	if ap != 0 {
		goto aD
	}
	Fn8571(m, 4, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		goto w
	}
	u = b + 8
	dr = 20510024
	ds = m.G0
	v = ds - 16
	m.G0 = v
	fw = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = fw
	dt = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 15
	if dt != 2 {
		goto aF
	}
	ba = 20510036
aG:
	m.G0 = v + 16
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	dv = m.G0
	p = dv - 64
	m.G0 = p
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	av = 0
	bc = Fn873(m, w, p+12, -2147483647, av)
	a = m.M
	if bc == av {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bc
	bd = av
aJ:
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto x
	}
	Fn2144(m, w)
	a = m.M
x:
	m.G0 = p + 64
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dz == 0 {
		goto aK
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ay:
	af = Fn12723(m, 8)
	a = m.M
	if af == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 67
	*(*int32)(unsafe.Add(a, uint32(af))) = 19608088
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	goto a
aA:
	Fn8670(m, dj, t+8)
	a = m.M
	goto v
w:
	C = b + 288
	dN = 0
	dO = m.G0
	c = dO - 96
	m.G0 = c
	fV = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fV
	dP = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if dP == 2 {
		bs = 20506260
		goto aL
	}
	dQ = Fn8648(m, 20506256, c+48)
	a = m.M
	bs = dQ
aL:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn9349(m, c+48, dR, bt)
	a = m.M
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if dS != 1 {
		goto aM
	}
	fW = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fZ
aN:
	f0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = f3
	bx = 1
aO:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bx)
	m.G0 = c + 96
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if dW == 0 {
		goto aP
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l == 0 {
		goto a
	}
	goto b
aF:
	du = Fn8648(m, 20510032, v)
	a = m.M
	ba = du
	goto aG
aI:
	ag = Fn4125(m)
	a = m.M
	if ag == 0 {
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dx = *(*int32)(unsafe.Add(a, _consts[98]))
	if dx == 2 {
		goto aR
	}
	Fn8564(m, p+63)
	a = m.M
aR:
	dy = *(*int32)(unsafe.Add(a, _consts[99]))
	if dw == dy {
		goto aS
	}
	Fn8565(m, p+24, ag)
	a = m.M
aT:
	ah = p + 24
	fx = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fA
	bd = 1
	goto aJ
aS:
	Fn8570(m, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8566(m, p+24)
	a = m.M
	goto aT
aK:
	x = b + 208
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = m.G0
	y = dA - 48
	m.G0 = y
	bg = Fn2163(m, n)
	a = m.M
	if -1 < bg {
		goto aU
	}
	ai = Fn4125(m)
	a = m.M
	if ai == 0 {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dC = *(*int32)(unsafe.Add(a, _consts[98]))
	if dC == 2 {
		goto aW
	}
	Fn8564(m, y+47)
	a = m.M
aW:
	dD = *(*int32)(unsafe.Add(a, _consts[99]))
	if dB == dD {
		goto aX
	}
	Fn8565(m, y+8, ai)
	a = m.M
aY:
	aj = y + 8
	fF = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fI
	bi = 1
aZ:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bi)
	m.G0 = y + 48
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if dE != 1 {
		goto a0
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
aX:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(base.B2i32(bg != bh))
	bi = bh
	goto aZ
aV:
	Fn8566(m, y+8)
	a = m.M
	goto aY
a0:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if dF != 0 {
		goto a1
	}
	if 1073741823 < ak {
		goto g
	}
	bl = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
	goto g
a1:
	if 1073741823 < ak {
		goto y
	}
	bm = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto y
	}
	Fn2144(m, n)
	a = m.M
y:
	z = b + 248
	bn = 0
	dG = m.G0
	A = dG - 48
	m.G0 = A
	H = Fn1648(m, bn)
	a = m.M
	if H == bn {
		goto a2
	}
	B = Fn2159(m, l, H, 4)
	a = m.M
	if B != 0 {
		goto z
	}
	al = Fn4125(m)
	a = m.M
	if al == 0 {
		goto a3
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dI = *(*int32)(unsafe.Add(a, _consts[98]))
	if dI == 2 {
		goto a4
	}
	Fn8564(m, A+47)
	a = m.M
a4:
	dJ = *(*int32)(unsafe.Add(a, _consts[99]))
	if dH == dJ {
		goto a5
	}
	Fn8565(m, A+8, al)
	a = m.M
z:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto A
	}
	Fn2144(m, H)
	a = m.M
A:
	if B != 0 {
		goto a6
	}
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(dK)
	am = A + 8
	fN = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fQ
r:
	m.G0 = A + 48
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if dL == 0 {
		goto a7
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a5:
	Fn8570(m, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn8566(m, A+8)
	a = m.M
	goto z
a2:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8981(m, z, B)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto r
	}
	Fn2144(m, B)
	a = m.M
	goto r
a7:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if dM == 0 {
		goto g
	}
	goto w
aM:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if bu != 2 {
		an = bu
		goto B
	}
	if l2 == 0 {
		an = 2
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, c+8, dT, bt)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dU != 0 {
		goto aN
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	an = dV
B:
	bv = 0
	if an&255 == 2 {
		goto a8
	}
	bw = an
a9:
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(bw)
	bx = bv
	goto aO
a8:
	bw = bv
	goto a9
aP:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	dY = 20510040
	dZ = m.G0
	D = dZ - 16
	m.G0 = D
	f8 = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = f8
	d0 = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(D))) = D + 15
	if d0 != 2 {
		goto ba
	}
	by = 20510052
bb:
	m.G0 = D + 16
	Fn10101(m, b+128, o, by)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d2 != 1 {
		goto bc
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if I == 0 {
		goto h
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[95]))
	if d3 < d4 {
		goto bd
	}
	Fn8601(m, I)
	a = m.M
be:
	goto a
ba:
	d1 = Fn8648(m, 20510048, D)
	a = m.M
	by = d1
	goto bb
bc:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	d5 = 20510056
	d6 = m.G0
	E = d6 - 16
	m.G0 = E
	gd = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = gd
	d7 = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 15
	if d7 != 2 {
		goto bf
	}
	bC = 20510068
bg:
	m.G0 = E + 16
	Fn10101(m, b+128, o, bC)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d9 != 1 {
		goto bh
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if J == 0 {
		goto i
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[95]))
	if ea < eb {
		goto bi
	}
	Fn8601(m, J)
	a = m.M
bj:
	K = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if K == 0 {
		goto j
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[95]))
	if ec < ed {
		goto bk
	}
	Fn8601(m, K)
	a = m.M
bl:
	goto a
h:
	goto be
bd:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto h
	}
	Fn2144(m, I)
	a = m.M
	goto h
bf:
	d8 = Fn8648(m, 20510064, E)
	a = m.M
	bC = d8
	goto bg
bh:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	ee = 20510072
	ef = m.G0
	F = ef - 16
	m.G0 = F
	gi = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = gi
	eg = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 15
	if eg != 2 {
		goto bm
	}
	bI = 20510084
bn:
	m.G0 = F + 16
	Fn10101(m, b+128, o, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ei != 1 {
		goto bo
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	L = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if L == 0 {
		goto k
	}
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[95]))
	if ej < ek {
		goto bp
	}
	Fn8601(m, L)
	a = m.M
bq:
	N = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if N == 0 {
		goto l
	}
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[95]))
	if el < em {
		goto br
	}
	Fn8601(m, N)
	a = m.M
bs:
	O = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if O == 0 {
		goto m
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[95]))
	if en < eo {
		goto bt
	}
	Fn8601(m, O)
	a = m.M
bu:
	goto a
i:
	goto bj
bi:
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto i
	}
	Fn2144(m, J)
	a = m.M
	goto i
j:
	goto bl
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto j
	}
	Fn2144(m, K)
	a = m.M
	goto j
bm:
	eh = Fn8648(m, 20510080, F)
	a = m.M
	bI = eh
	goto bn
bo:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	ep = 20510088
	eq = m.G0
	G = eq - 16
	m.G0 = G
	gn = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = gn
	er = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 15
	if er != 2 {
		goto bv
	}
	bQ = 20510100
bw:
	m.G0 = G + 16
	Fn10101(m, b+128, o, bQ)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if et != 1 {
		goto bx
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(b+124)))
	if P == 0 {
		goto n
	}
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[95]))
	if eu < ev {
		goto by
	}
	Fn8601(m, P)
	a = m.M
bz:
	Q = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if Q == 0 {
		goto o
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[95]))
	if ew < ex {
		goto bA
	}
	Fn8601(m, Q)
	a = m.M
bB:
	R = *(*int32)(unsafe.Add(a, uint32(b+116)))
	if R == 0 {
		goto p
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[95]))
	if ey < ez {
		goto bC
	}
	Fn8601(m, R)
	a = m.M
bD:
	S = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if S == 0 {
		goto q
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[95]))
	if eA < eB {
		goto bE
	}
	Fn8601(m, S)
	a = m.M
bF:
	goto a
k:
	goto bq
bp:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto k
	}
	Fn2144(m, L)
	a = m.M
	goto k
l:
	goto bs
br:
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto l
	}
	Fn2144(m, N)
	a = m.M
	goto l
m:
	goto bu
bt:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto m
	}
	Fn2144(m, O)
	a = m.M
	goto m
bv:
	es = Fn8648(m, 20510096, G)
	a = m.M
	bQ = es
	goto bw
bx:
	if aq == 0 {
		goto bG
	}
	bZ = 1
bH:
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(dX)
	eC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19
	ao = Fn12722(m, 112)
	a = m.M
	if ao != 0 {
		goto bI
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto bz
by:
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto n
	}
	Fn2144(m, P)
	a = m.M
	goto n
o:
	goto bB
bA:
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto o
	}
	Fn2144(m, Q)
	a = m.M
	goto o
p:
	goto bD
bC:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto p
	}
	Fn2144(m, R)
	a = m.M
	goto p
q:
	goto bF
bE:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
	goto q
bG:
	bZ = base.I32_wrap_i64(ar)
	goto bH
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	goto a
bI:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4294967297
	base.MemoryCopy(m, ao+8, b+8, int32(104))
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19589600
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ap
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	goto b
aD:
	m.G0 = b1 + 16
	goto bK
aC:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
}
func Fn10054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var br, bs, b, ac, bt, ad, bu, bv, n, ae, af, bw, bx, by, bz, ag int32
	var ah, bA, j, O, ai, P, aj, bB, c, Q, ak, y, bC, bD, al, bE int32
	var R, z, am, an, bF, bG, bH, ao, bI, bJ, o, ap, aq, bK, bL, bM int32
	var bN, S, f, ar, bO, d, bP, as, A, bQ, B, bR, bS, bT, C, bU int32
	var at, au, av, bV, aw, T, bW, ax, ay, az, aA, bX, D, e, p, bY int32
	var aB, u, bZ, v, aC, k, E, U, aD, V, W, aE, aF, aG, aH, b0 int32
	var F, aI, aJ, aK, b1, aL, b2, X, aM, b3, aN, aO, b4, G, aP, b5 int32
	var b6, aQ, aR, b7, Y, Z, H, b8, aS, w, aT, aU, aV, r, b9, ca int32
	var aW, cb, aX, cc, aa, aY, aZ, a0, I, a1, l, cd, s, J, ce, a2 int32
	var a3, a4, h, a5, cf, cg, a6, a7, a8, a9, ch, ci, ba, bb, bc, bd int32
	var be, bf, bg, cj, ck, cl, bh, cm, cn, q, bi, bj, co, cp, cq, cr int32
	var ab, i, bk, cs, g, ct, bl, K, cu, cv, cw, L, t, x, cx, N int32
	var bm, bn int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, bo, cY, bp, bq, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	_, _ = bF, cj
	br = 0
	bs = m.G0
	b = bs - 80
	m.G0 = b
	cy = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cy
	ac = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if ac == 2 {
		ag = 20508484
		goto t
	}
	bt = 20508480
	ad = b + 56
	bu = 0
	bv = m.G0
	n = bv - 32
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bu
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bw
	cz = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cz
	bx = *(*int32)(unsafe.Add(a, _consts[130]))
	if bx != 2 {
		goto u
	}
	Fn4273(m, af)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = ae
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bz == by {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = n + 32
	ag = 20508484
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+16, ah, ag)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bA != 1 {
		goto v
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
u:
	Fn8670(m, bt, n+8)
	a = m.M
	goto j
v:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if O == 0 {
		goto k
	}
	ai = ac
	P = 0
	aj = br
w:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = *(*int32)(unsafe.Add(a, uint32(bB+P<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		y = Q
		goto x
	}
	ak = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	y = ak
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+87)))
	if bD&32 != 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, _consts[131]))
	if 1073741823 < al {
		R = y
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = al + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bE
z:
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
A:
	z = Fn12723(m, 8)
	a = m.M
	if z == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
c:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = cc
C:
	if 1073741823 < aa {
		goto e
	}
	aY = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
k:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto l
	}
	Fn2144(m, j)
	a = m.M
l:
	cj = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c1
	ck = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if ck == 2 {
		ab = 20508500
		goto D
	}
	cl = 20508496
	bh = b + 56
	cm = 0
	cn = m.G0
	q = cn - 32
	m.G0 = q
	bi = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cm
	bj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bj
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bi
	co = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = co
	c2 = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c2
	cp = *(*int32)(unsafe.Add(a, _consts[133]))
	if cp != 2 {
		goto E
	}
	Fn4273(m, bj)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = bi
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if cr == cq {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = q + 32
	ab = 20508500
D:
	i = b + 16
	bk = 0
	cs = m.G0
	g = cs - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	bl = Fn1799(m, ah, ct, g+8)
	a = m.M
	if bl < bk {
		goto F
	}
	if bl != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(g+4)
	Fn9433(m, b+24, 16780778, g+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
b:
	m.G0 = g + 64
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cx == 0 {
		goto H
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
I:
	Fn8594(m, 19623988, 41, 19595284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto I
K:
	h = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5 + -1
	if a5 != 1 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn12725(m, cg)
	a = m.M
L:
	if e == -1 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6 + -1
	if a6 != 1 {
		goto f
	}
	Fn12725(m, e)
	a = m.M
f:
	if l == -1 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a7 + -1
	if a7 == 1 {
		Fn12726(m, l)
		a = m.M
	}
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + -1
	if a8 != 1 {
		goto n
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if uint32(a9) < 2 {
		goto g
	}
	switch a9 + -2 {
	default:
	case 1:
		goto N
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a1 = P + 1
	l = *(*int32)(unsafe.Add(a, uint32(I)))
P:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = cd
Q:
	if s == -1 {
		goto P
	}
	if s < 0 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ce = base.B2i32(J == s)
	if J == s {
		goto R
	}
	a2 = J
S:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a2
	if ce == 0 {
		s = J
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 + 1
	if -1 < a4 {
		goto K
	}
	goto O
T:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 1073741823 < y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
X:
	bF = 0
	cE = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cE
	bG = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if bG == 2 {
		S = 20508516
		goto Y
	}
	bH = 20508512
	ao = b + 56
	bI = 0
	bJ = m.G0
	o = bJ - 32
	m.G0 = o
	ap = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bI
	aq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ap
	bK = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bK
	cF = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cF
	bL = *(*int32)(unsafe.Add(a, _consts[135]))
	if bL != 2 {
		goto Z
	}
	Fn4273(m, aq)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = ap
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bN == bM {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = o + 32
	S = 20508516
Y:
	f = b + 16
	ar = 0
	bO = m.G0
	d = bO - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	as = Fn1799(m, c, bP, d+8)
	a = m.M
	if as < ar {
		goto aa
	}
	if as == 0 {
		goto ab
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8810(m, d+8, A)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 0 {
		goto ac
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cJ
	at = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	if av != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	m.G0 = d + 96
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bV != 1 {
		goto ae
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto e
	}
	T = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		aa = T
		goto C
	}
	Fn2144(m, c)
	a = m.M
	goto c
Z:
	Fn8670(m, bH, o+8)
	a = m.M
	goto p
af:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bU
	cO = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cO
	at = 0
	goto ad
ab:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(d+4)
	Fn9433(m, b+24, 16780778, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto d
aa:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto ag
	}
	bR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bS = *(*int32)(unsafe.Add(a, _consts[98]))
	if bS == 2 {
		goto ah
	}
	Fn8564(m, d+95)
	a = m.M
ah:
	bT = *(*int32)(unsafe.Add(a, _consts[99]))
	if bR == bT {
		goto af
	}
	Fn8565(m, d+56, B)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	C = d + 56
	cK = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cN
	goto d
ag:
	Fn8566(m, d+56)
	a = m.M
	goto ai
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	Fn9804(m, b+16, b+12, l2, l3)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bX != 1 {
		goto aj
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if ay == 0 {
		goto c
	}
	Fn12726(m, ax)
	a = m.M
	goto c
aj:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = Fn12723(m, 20)
	a = m.M
	if e == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	Fn9499(m, b+16, l3, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = Fn12723(m, 16)
	a = m.M
	if u == 0 {
		goto V
	}
	bZ = 3
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	v = Fn12723(m, 28)
	a = m.M
	if v == 0 {
		goto U
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+24)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = E & aB
	cX = *(*int64)(unsafe.Add(a, uint32(k+U)))
	bo = cX & -9187201950435737472
	if bo != 0 {
		bq = bo
		aE = U
		goto al
	}
	aD = U
	V = 8
am:
	W = (aD + V) & E
	cY = *(*int64)(unsafe.Add(a, uint32(k+W)))
	bp = cY & -9187201950435737472
	if bp == 0 {
		aD = W
		V = V + 8
		goto am
	}
	bq = bp
	aE = W
al:
	aF = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bq)))>>3) + aE) & E
	aG = int32(*(*int8)(unsafe.Add(a, uint32(k+aF))))
	if aG < 0 {
		F = aF
		aI = aG
		goto an
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(k)))
	aH = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cZ&-9187201950435737472))) >> 3)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aH))))
	F = aH
	aI = b0
an:
	aJ = int32(uint32(aB) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+F))) = uint8(aJ)
	aK = -8
	*(*uint8)(unsafe.Add(a, uint32(k+(F+aK)&E+8))) = uint8(aJ)
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b1 - aI&aL
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b2 + aL
	X = k + (0-F)*12
	*(*int32)(unsafe.Add(a, uint32(X+-4))) = v
	aM = X + aK
	*(*int32)(unsafe.Add(a, uint32(aM))) = u
	*(*int32)(unsafe.Add(a, uint32(X+-12))) = bY
	I = aM
	goto o
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = b3 + -8
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+12)))
	if b4 != 3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	Z = D
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4731))<<32 | base.I64_extend_i32_u(b+68)
	Fn8591(m, b+16, 16963369, b+56)
	a = m.M
	H = Fn12723(m, 12)
	a = m.M
	if H == 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b8
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = c0
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS + -1
	if aS != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+72)))
	Fn9752(m, w+8)
	a = m.M
	if w == -1 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aT + -1
	if aT != 1 {
		goto h
	}
	Fn12725(m, w)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + -1
	if aV != 1 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b9 == 0 {
		goto aq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn12725(m, ca)
	a = m.M
aq:
	if r == -1 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aW + -1
	if aW != 1 {
		goto i
	}
	Fn12725(m, r)
	a = m.M
i:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai & -256
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto c
ao:
	G = aO + 8
	aP = b + 16
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch b5 + -2 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	b6 = 2
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(b6)
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR
	if aQ == aR {
		goto at
	}
	b7 = 3
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
as:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	if Y == 0 {
		I = aN
		goto o
	}
	Z = Y
	goto ap
ar:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8624(m, 19581832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a2 = s + 1
	goto S
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(O) < uint32(bd) {
		goto au
	}
	be = bd
av:
	if uint32(a1) < uint32(be) {
		ai = l
		P = a1
		aj = h
		goto w
	}
	goto k
g:
	if h == -1 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ba + -1
	if ba != 1 {
		goto s
	}
	Fn12725(m, h)
	a = m.M
s:
	goto n
N:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ch == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn12725(m, ci)
	a = m.M
	goto g
au:
	be = O
	goto av
E:
	Fn8670(m, cl, q+8)
	a = m.M
	goto m
aw:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if x < 1073741824 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	goto b
F:
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto ay
	}
	cu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = *(*int32)(unsafe.Add(a, _consts[98]))
	if cv == 2 {
		goto az
	}
	Fn8564(m, g+63)
	a = m.M
az:
	cw = *(*int32)(unsafe.Add(a, _consts[99]))
	if cu == cw {
		goto aw
	}
	Fn8565(m, g+24, K)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	L = g + 24
	c3 = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c6
	goto b
ay:
	Fn8566(m, g+24)
	a = m.M
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
	if x == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	if x != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
H:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	Fn9804(m, l0, b+72, l2, l3)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bn
	if bn != 0 {
		goto a
	}
	Fn2144(m, N)
	a = m.M
	goto a
}
func Fn10148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bm, b, bn, bo, bp, bq, Z, aa, ab, br, y, s, bs, bt, z, t int32
	var bu, u, bv, bw, ac, ad, l, ae, bx, af, Q, by, ag, ah, ai, bz int32
	var bA, aj, A, bB, bC, bD, bE, p, ak, al, bF, bG, bH, bI, am, an int32
	var ao, bJ, bK, bL, ap, bM, bN, f, aq, ar, bO, bP, bQ, as, bR, bS int32
	var g, at, au, B, av, bT, aw, c, bU, C, q, R, ax, bV, bW, bX int32
	var ay, az, n, bY, D, bZ, v, E, b0, b1, b2, w, b3, b4, r, S int32
	var aA, b5, j, aB, aC, aD, T, b6, b7, h, aE, aF, aG, aH, b8, b9 int32
	var ca, aI, aJ, F, aK, aL, G, aM, aN, aO, U, cb, H, V, W, aP int32
	var X, aQ, cc, cd, i, aR, aS, Y, x, ce, k, d, aT, aU, aV, cf int32
	var cg, ch, ci, e, aW, aX, cj int32
	var ck, cl, aY, o, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var aZ, cy, cz, cA, cB, cC, cD, a0, a1, I, a2, a3, cE, cF, cG, a4 int64
	var a5, cH, a6, cI, a7, a8, a9, ba, bb, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, bc, bd, be int64
	var bf, bg int64
	var bh, c3, J, K, L, N, O, bi, P, bj, bk, bl float64
	_ = cj
	bm = m.G0
	b = bm - 192
	m.G0 = b
	Fn8761(m, b+136, l1)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn != 0 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo
	ck = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ck
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+153)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bq)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aa = 2
	if Z == aa {
		goto u
	}
	ab = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ab)
b:
	m.G0 = b + 192
	return
t:
	Fn8914(m, b+136)
	a = m.M
	if l2 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if y&268435456 != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741824 <= s {
		z = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = s + 1
	if s == 1073741823 {
		z = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = s
	if s != 0 {
		z = y
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	z = bt
e:
	if z&134217728 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741824 <= t {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = t + 1
	if t == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	if t != 0 {
		goto f
	}
	Fn2144(m, 20154224)
	a = m.M
f:
	bu = m.G0
	u = bu - 16
	m.G0 = u
	if l1 != 0 {
		goto y
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	o = -1
k:
	m.G0 = u + 16
	if o != -1 {
		goto l
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bA + 88
	A = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bz
	if A == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[98]))
	if bC == 2 {
		goto z
	}
	bD = 0
	bE = m.G0
	p = bE - 16
	m.G0 = p
	ak = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bD
	al = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 191
	bF = *(*int32)(unsafe.Add(a, _consts[98]))
	if bF != 2 {
		goto A
	}
	Fn4273(m, al)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = ak
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bH == bG {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = p + 16
z:
	bI = *(*int32)(unsafe.Add(a, _consts[99]))
	if bB != bI {
		goto B
	}
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ab = aa
	goto v
a:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aW {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW + 1
D:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c2
	cj = 0
	bc = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
g:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c1
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
d:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if ch == -1 {
		goto g
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto b
n:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cU
	Fn9009(m, b+96)
	a = m.M
	goto g
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	J = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_ne(J, J) != 0 {
		goto G
	}
	K = base.F64_abs(J)
	F = base.I32_trunc_sat_f64_u(base.F64_div(K, float64(86400)))
	cH = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(K), int64(86400))
	aK = base.I32_wrap_i64(cH)
	L = base.F64_mul(base.F64_sub(K, base.F64_trunc(K)), float64(1e+06))
	a6 = base.I64_reinterpret_f64(L)
	aL = base.I32_wrap_i64(int64(uint64(a6)>>52)) & 2047
	if 1074 < uint32(aL) {
		bk = L
		goto o
	}
	if 1021 < uint32(aL) {
		goto H
	}
	bl = base.F64_mul(L, float64(0))
I:
	G = base.I32_trunc_sat_f64_u(bl)
	if uint32(G) < 1000000 {
		H = F
		V = G
		W = aK
		goto h
	}
	aM = 1000000
	aN = base.I32_div_u_s(G, aM)
	aO = G - aN*aM
	U = aN + aK
	if uint32(U) < 86400 {
		H = F
		V = aO
		W = U
		goto h
	}
	if F != -1 {
		goto J
	}
	aP = 34
K:
	X = b + 96
	aQ = aP & 255
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[141]))))
	cd = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[142])))
	i = Fn12722(m, 72)
	a = m.M
	if i == 0 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aR {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR + 1
M:
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cc
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cd
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(X))) = 4294967296
N:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == -1 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	cL = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	Fn9009(m, b+40)
	a = m.M
	goto b
O:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[95]))
	if b9 < ca {
		goto P
	}
	Fn8601(m, r)
	a = m.M
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a1 = o >> 63
	I = o ^ a1 - a1
	if 371085174374399 < uint64(I) {
		goto Q
	}
	if 86399999999999 < uint64(I) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(base.B2i32(-1 < o))
	a2 = 86400
	a3 = base.I64_div_u_s(I, a2)
	cE = I - a3*a2
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(cE)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = base.I32_wrap_i64(a3) & 2147483647
	goto n
B:
	B = b + 144
	av = 0
	bT = m.G0
	aw = 48
	c = bT - aw
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(av)
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bU)
	Fn11411(m, c+36, c+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = cw
	m.G0 = c + aw
	C = b + 144
	cx = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	aZ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	cy = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	if base.I32_wrap_i64(aZ) == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax == 0 {
		goto T
	}
	m.T0[ax].(func(*base.Module, int32))(m, R)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bV != 0 {
		Fn12726(m, R)
		a = m.M
	}
c:
	n = b + 40
	bY = m.G0
	D = bY - 48
	m.G0 = D
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bZ == 20182860 {
		goto U
	}
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = v + 1
	if v == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = v
	if v != 0 {
		goto i
	}
	Fn2144(m, 20182860)
	a = m.M
i:
	bh = Fn1341(m, l1)
	a = m.M
	if base.F64_eq(bh, float64(-1)) != 0 {
		goto V
	}
W:
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = bh
X:
	a0 = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(n))) = a0
	m.G0 = D + 48
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 == 0 {
		goto F
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b4 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA == 0 {
		goto Z
	}
	m.T0[aA].(func(*base.Module, int32))(m, S)
	a = m.M
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b5 == 0 {
		goto a
	}
	Fn12726(m, S)
	a = m.M
	goto a
x:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10149(m, b+136, l1+16, bO, l3)
	a = m.M
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if bP != 2 {
		goto aa
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	as = bQ & 255
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[141]))))
	bS = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[142])))
	g = Fn12722(m, 72)
	a = m.M
	if g == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 1
ac:
	au = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bR
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto d
w:
	Fn9641(m, b+136, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ao == -1 {
		goto ad
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	cm = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto b
y:
	bv = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+84)))
	ac = bw & 16777216
	if ac != 0 {
		l = l1
		goto q
	}
	ad = Fn507(m, l1)
	a = m.M
	if ad != 0 {
		l = ad
		goto q
	}
	o = -1
	goto k
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(ae) {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_s(bx * (1 - ae&3))
	ag = 0
af:
	if ac != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	cl = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if ag != 0 {
		goto ag
	}
	aY = cl
ah:
	o = aY
	goto k
ae:
	af = 8
	Q = 1
	by = Fn1664(m, l, u+af, af, Q, Q, Q)
	a = m.M
	ag = int32(uint32(by) >> 31)
	goto af
ag:
	aY = -1
	goto ah
A:
	Fn11406(m, p+4)
	a = m.M
	goto m
ad:
	Fn10149(m, b+136, an, am, l3)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if bK != 2 {
		goto ai
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	ap = bL & 255
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[141]))))
	bN = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[142])))
	f = Fn12722(m, 72)
	a = m.M
	if f == 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq + 1
ak:
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto d
ai:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto d
aj:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto d
ab:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[95]))
	if !(bW < bX) {
		Fn8601(m, q)
		a = m.M
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
V:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b1 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b1 == 2 {
		goto al
	}
	Fn8564(m, D+47)
	a = m.M
al:
	b2 = *(*int32)(unsafe.Add(a, _consts[99]))
	if b0 != b2 {
		goto am
	}
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = c3
	goto X
am:
	w = D + 8
	Fn8565(m, w, E)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cD
	a0 = 1
	goto Y
r:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cG
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b8
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	goto b
R:
	T = b + 136
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	b7 = *(*int32)(unsafe.Add(a, _consts[144]))
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE + 1
ao:
	aF = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(T))) = 4294967296
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == -1 {
		goto n
	}
	aH = aG
	goto r
Q:
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB + 1
ap:
	aC = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 41
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19610329
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	aH = 0
	goto r
an:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
p:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cS
	Fn9009(m, b+40)
	a = m.M
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	cg = base.F64_ge(J, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	cP = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	goto p
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 19579394
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -2147483566
	Y = b + 96
	x = b + 136
	ce = m.G0
	k = ce - 48
	m.G0 = k
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto ar
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	cI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cI
	a7 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bb
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4294967296
	m.G0 = k + 48
	goto N
h:
	if uint32(H) <= 999999999 {
		goto aq
	}
	aP = 36
	goto K
o:
	bl = bk
	goto I
H:
	N = base.F64_abs(L)
	O = base.F64_sub(base.F64_add(base.F64_add(N, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), N)
	if base.F64_gt(O, float64(0.5)) == 0 {
		goto at
	}
	P = base.F64_add(base.F64_add(N, O), float64(-1))
s:
	if a6 < 0 {
		goto au
	}
	bj = P
av:
	bk = bj
	goto o
at:
	bi = base.F64_add(N, O)
	if base.F64_le(O, float64(-0.5)) == 0 {
		P = bi
		goto s
	}
	P = base.F64_add(bi, float64(1))
	goto s
au:
	bj = base.F64_neg(P)
	goto av
J:
	cb = base.I32_rem_u_s(U, int32(86400))
	H = F + 1
	V = aO
	W = cb
	goto h
L:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, I, ai, bl, b, c, bm, p, bn, v, aj, bo, ak, bp, al, am int32
	var bq, an, J, br, bs, bt, K, ac, bu, bv, bw, q, ao, bx, w, ap int32
	var by, aq, bz, ar, as, bA, at, L, bB, bC, bD, N, ad, bE, bF, O int32
	var B, bG, r, au, bH, x, av, bI, aw, bJ, ax, ay, bK, az, P, bL int32
	var bM, bN, Q, ae, bO, bP, R, C, S, T, D, aA, bQ, y, U, E int32
	var bR, V, z, bS, W, X, bT, bU, bV, F, bW, bX, A, af, aB, bY int32
	var aC, bZ, aD, b0, aE, aF, aG, b1, s, b2, e, b3, aH, b4, b5, l int32
	var aI, aJ, b6, t, b7, b8, f, b9, aK, ca, cb, n, aL, aM, cc, g int32
	var aN, aO, cd, ce, cf, aP, aQ, u, cg, Y, ch, G, Z, ci, cj, ck int32
	var H, cl, aa, cm, d, aR, cn, co, cp, ag, aS, ab, cq, aT, aU, aV int32
	var cr, aW, cs, ct, o, aX, aY, cu, cv, cw, cx, aZ, cy, i, a0, cz int32
	var j, a1, cA, k, cB, cC, cD, h, a2, a3, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, a4, cR, cS, cT int64
	var cU, a5, cV, cW, cX, cY, cZ, c0, c1, c2, a6, a7, a8, a9, ba, c3 int64
	var c4, c5, c6, bb, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, bc, ds, dt, du, dv, bd, dw int64
	var dx, dy, dz, be, dA, dB, dC, dD, dE, dF, dG, dH, bf, bg, bh, bi int64
	var bj int64
	var bk, dI, dJ float64
	_, _, _, _, _ = bp, bz, bJ, cd, cE
	ah = l3
	I = l4
	ai = 0
	bl = m.G0
	b = bl - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = b + 88
	bn = m.G0
	v = bn - 48
	m.G0 = v
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	if aj == ai {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aj
	ac = ai
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	m.G0 = v + 48
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 1 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bm == bw {
		goto v
	}
	q = b + 88
	ao = 0
	bx = m.G0
	w = bx - 48
	m.G0 = w
	ap = *(*int32)(unsafe.Add(a, _consts[145]))
	if ap == ao {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ap
	ad = ao
k:
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	m.G0 = w + 48
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE == 1 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	B = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < B {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = B + 1
	if B == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, O)
	a = m.M
e:
	bG = Fn8714(m, c)
	a = m.M
	if bG != 0 {
		goto y
	}
	r = b + 88
	au = 0
	bH = m.G0
	x = bH - 48
	m.G0 = x
	av = *(*int32)(unsafe.Add(a, _consts[145]))
	if av == au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	ae = au
l:
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	m.G0 = x + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO == 1 {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	C = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741824 <= C {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = C + 1
	if C == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, R)
	a = m.M
f:
	if l2 != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if T&268435456 != 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741824 <= D {
		y = S
		U = T
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = D + 1
	if D == 1073741823 {
		y = S
		U = T
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	if D != 0 {
		y = S
		U = T
		goto g
	}
	Fn2144(m, 20225472)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	y = aA
	U = bQ
g:
	if U&134217728 != 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741824 <= E {
		V = y
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = E + 1
	if E == 1073741823 {
		V = y
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = E
	if E != 0 {
		V = y
		goto h
	}
	Fn2144(m, 20154224)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = bR
h:
	if V == 20150792 {
		goto D
	}
	z = b + 88
	bS = m.G0
	W = bS - 48
	m.G0 = W
	a4 = Fn1671(m, c)
	a = m.M
	if a4 != -1 {
		goto m
	}
	X = Fn4125(m)
	a = m.M
	if X == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bU = *(*int32)(unsafe.Add(a, _consts[98]))
	if bU == 2 {
		goto E
	}
	Fn8564(m, W+47)
	a = m.M
E:
	bV = *(*int32)(unsafe.Add(a, _consts[99]))
	if bT != bV {
		goto F
	}
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bo = *(*int32)(unsafe.Add(a, _consts[145]))
	if bo != 0 {
		goto n
	}
	ak = Fn882(m, 16987679, 1)
	a = m.M
	if ak == 0 {
		goto n
	}
	bp = 0
	al = *(*int32)(unsafe.Add(a, _consts[145]))
	if al != 0 {
		goto G
	}
	am = ak
H:
	*(*int32)(unsafe.Add(a, _consts[145])) = am
n:
	bq = 0
	an = *(*int32)(unsafe.Add(a, _consts[145]))
	if an == bq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an
	ac = 0
	goto j
G:
	am = al
	goto H
I:
	J = Fn4125(m)
	a = m.M
	if J == 0 {
		goto J
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bs = *(*int32)(unsafe.Add(a, _consts[98]))
	if bs == 2 {
		goto K
	}
	Fn8564(m, v+47)
	a = m.M
K:
	bt = *(*int32)(unsafe.Add(a, _consts[99]))
	if br == bt {
		goto L
	}
	Fn8565(m, v+8, J)
	a = m.M
M:
	K = v + 8
	cF = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cI
	ac = 1
	goto j
L:
	Fn8570(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, v+8)
	a = m.M
	goto M
a:
	m.G0 = b + 160
	return
d:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	dH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dH
	cE = 0
	bf = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
o:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cC
	dF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dG
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
p:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	goto a
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cB == -1 {
		goto o
	}
	goto p
P:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dz
	a1 = 8
	cA = m.G0
	k = cA - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + a1
	be = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(be)%64) | base.I64_extend_i32_u(k+a1)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(be)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	a0 = 8
	cz = m.G0
	j = cz - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + a0
	bd = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bd)%64) | base.I64_extend_i32_u(j+a0)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bd)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	do = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	aZ = 8
	cy = m.G0
	i = cy - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + aZ
	bc = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bc)%64) | base.I64_extend_i32_u(i+aZ)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bc)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn10159(m, b+48, ab)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cv != 1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	de = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dl
	cw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	goto a
T:
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+96))
	Fn10158(m, b+8, c, dJ, I)
	a = m.M
	Fn9009(m, b+88)
	a = m.M
	goto c
U:
	db = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aV = 0
	Fn10157(m, b+140, db, aV, I, 1, aV)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cr != 2 {
		goto V
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	cs = *(*int32)(unsafe.Add(a, uint32(aW<<2)+uint32(_consts[151])))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[152]))))
	o = Fn12723(m, 72)
	a = m.M
	if o == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
W:
	aY = -1
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ct
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cs
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	goto c
b:
	u = b + 88
	cg = m.G0
	Y = cg - 48
	m.G0 = Y
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ch == 20182860 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < G {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = G + 1
	if G == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, 20182860)
	a = m.M
i:
	bk = Fn1341(m, c)
	a = m.M
	if base.F64_eq(bk, float64(-1)) != 0 {
		goto Y
	}
Z:
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = bk
aa:
	bb = 0
ab:
	*(*int64)(unsafe.Add(a, uint32(u))) = bb
	m.G0 = Y + 48
	cl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cl == 0 {
		goto T
	}
	Fn9009(m, b+88)
	a = m.M
	aa = b + 140
	cm = m.G0
	d = cm - 80
	m.G0 = d
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = Fn8715(m, aR)
	a = m.M
	if cn != 0 {
		goto ac
	}
	Fn8826(m, d+8)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co == 1 {
		goto ad
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cp)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR
af:
	m.G0 = d + 80
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU
	if aU != 0 {
		goto d
	}
	Fn2144(m, ab)
	a = m.M
	goto d
ag:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[95]))
	if ce < cf {
		goto ah
	}
	Fn8601(m, A)
	a = m.M
	goto b
D:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	aO = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c2
	cd = 0
	a6 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	goto p
C:
	t = b + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = m.G0
	f = b8 - 48
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(I)
	Fn10160(m, f+12, c+16, b7, f+32)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b9 != 2 {
		goto aj
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[153])))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[154]))))
	n = Fn12722(m, 72)
	a = m.M
	if n == 0 {
		goto ak
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
al:
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cb
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967296
am:
	m.G0 = f + 48
	goto c
B:
	Fn9641(m, b+88, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == -1 {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	cV = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto a
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ao:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto a
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ap:
	bZ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto a
w:
	by = *(*int32)(unsafe.Add(a, _consts[145]))
	if by != 0 {
		goto q
	}
	aq = Fn882(m, 16987679, 1)
	a = m.M
	if aq == 0 {
		goto q
	}
	bz = 0
	ar = *(*int32)(unsafe.Add(a, _consts[145]))
	if ar != 0 {
		goto aq
	}
	as = aq
ar:
	*(*int32)(unsafe.Add(a, _consts[145])) = as
q:
	bA = 0
	at = *(*int32)(unsafe.Add(a, _consts[145]))
	if at == bA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = at
	ad = 0
	goto k
aq:
	as = ar
	goto ar
as:
	L = Fn4125(m)
	a = m.M
	if L == 0 {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[98]))
	if bC == 2 {
		goto au
	}
	Fn8564(m, w+47)
	a = m.M
au:
	bD = *(*int32)(unsafe.Add(a, _consts[99]))
	if bB == bD {
		goto av
	}
	Fn8565(m, w+8, L)
	a = m.M
aw:
	N = w + 8
	cJ = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cM
	ad = 1
	goto k
av:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8566(m, w+8)
	a = m.M
	goto aw
z:
	bI = *(*int32)(unsafe.Add(a, _consts[145]))
	if bI != 0 {
		goto r
	}
	aw = Fn882(m, 16987679, 1)
	a = m.M
	if aw == 0 {
		goto r
	}
	bJ = 0
	ax = *(*int32)(unsafe.Add(a, _consts[145]))
	if ax != 0 {
		goto ax
	}
	ay = aw
ay:
	*(*int32)(unsafe.Add(a, _consts[145])) = ay
r:
	bK = 0
	az = *(*int32)(unsafe.Add(a, _consts[145]))
	if az == bK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = az
	ae = 0
	goto l
ax:
	ay = ax
	goto ay
az:
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		goto aA
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[98]))
	if bM == 2 {
		goto aB
	}
	Fn8564(m, x+47)
	a = m.M
aB:
	bN = *(*int32)(unsafe.Add(a, _consts[99]))
	if bL == bN {
		goto aC
	}
	Fn8565(m, x+8, P)
	a = m.M
aD:
	Q = x + 8
	cN = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cQ
	ae = 1
	goto l
aC:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8566(m, x+8)
	a = m.M
	goto aD
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bW == 0 {
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bX == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if af == 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		goto aF
	}
	m.T0[aB].(func(*base.Module, int32))(m, af)
	a = m.M
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bY == 0 {
		goto b
	}
	Fn12726(m, af)
	a = m.M
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(z))) = a5
	m.G0 = W + 48
	goto aE
F:
	F = W + 8
	Fn8565(m, F, X)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cU
	a5 = 1
	goto s
m:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = a4
	a5 = 0
	goto s
an:
	s = b + 8
	b2 = m.G0
	e = b2 - 48
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(I)
	Fn10160(m, e+12, aF, aE, e+32)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b3 != 2 {
		goto aG
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[153])))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[154]))))
	l = Fn12722(m, 72)
	a = m.M
	if l == 0 {
		goto aH
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
aI:
	aJ = -1
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = b5
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = b4
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967296
aJ:
	m.G0 = e + 48
	goto c
aH:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b6
	cY = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	goto aJ
ak:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cc
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	goto am
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2144(m, A)
	a = m.M
	goto b
Y:
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto Z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cj = *(*int32)(unsafe.Add(a, _consts[98]))
	if cj == 2 {
		goto aK
	}
	Fn8564(m, Y+47)
	a = m.M
aK:
	ck = *(*int32)(unsafe.Add(a, _consts[99]))
	if ci != ck {
		goto aL
	}
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = dI
	goto aa
aL:
	H = Y + 8
	Fn8565(m, H, Z)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = c6
	bb = 1
	goto ab
ad:
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = da
	Fn8600(m, 19765580, 33, d+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = l1
	goto af
V:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cu
	dc = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto c
S:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	dm = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dn
	goto o
N:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, b, ag, bd, j, be, ah, bf, bg, g, ai, aj, bh, ak, bi, al int32
	var bj, am, bk, an, bl, bm, y, bn, c, s, t, u, ao, bo, ap, O int32
	var P, aq, ar, as, Q, at, bp, au, R, S, bq, v, br, bs, bt, bu int32
	var w, bv, bw, bx, av, aw, by, bz, x, T, bA, ax, bB, ay, bC, U int32
	var z, bD, bE, bF, A, bG, V, bH, W, az, aA, bI, bJ, aB, bK, bL int32
	var aC, B, bM, bN, bO, bP, n, aD, aE, bQ, bR, bS, bT, C, aF, bU int32
	var aG, d, bV, o, D, aH, E, bW, aI, X, bX, F, aJ, aK, aL, aM int32
	var bY, aN, i, bZ, b0, aO, G, b1, b2, b3, b4, p, aP, aQ, b5, b6 int32
	var b7, b8, H, aR, b9, aS, e, ca, q, I, aT, J, aU, f, cb, k int32
	var cc, cd, aV, aW, K, aX, aY, aZ, Y, l, L, Z, aa, a0, a1, ce int32
	var a2, N, cf, cg, ch, ci, r, ab, a3, cj, ck, cl, a4, a5, cm, cn int32
	var co, cp, cq, cr, ac, ad, ae, af, h, a6 int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var a7, a8, a9, ba, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, bb int64
	bc = m.G0
	b = bc - 272
	m.G0 = b
	ag = 7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19760459
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19760452
	bd = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 271
	if bd != 2 {
		goto r
	}
	y = 20539212
s:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	if s == bn {
		goto t
	}
	if l2 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if ao&268435456 != 0 {
		goto u
	}
	if u == 20150792 {
		goto i
	}
	if ao&16777216 == 0 {
		goto i
	}
u:
	Fn10186(m, b+104, l1, l1)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo == -1 {
		goto v
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
a:
	m.G0 = b + 272
	return
b:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = Fn586(m, bJ, c, bI)
	a = m.M
	if -1 < aB {
		goto w
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = bL + 88
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bK
	if B == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[98]))
	if bN == 2 {
		goto y
	}
	bO = 0
	bP = m.G0
	n = bP - 16
	m.G0 = n
	aD = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bO
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 271
	bQ = *(*int32)(unsafe.Add(a, _consts[98]))
	if bQ != 2 {
		goto z
	}
	Fn4273(m, aE)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aD
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bS == bR {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = n + 16
y:
	bT = *(*int32)(unsafe.Add(a, _consts[99]))
	if bM == bT {
		goto A
	}
	C = b + 152
	aF = 0
	bU = m.G0
	aG = 48
	d = bU - aG
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aF)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bV)
	Fn11411(m, d+36, d+47)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cX
	m.G0 = d + aG
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = b + 152
	cY = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c5
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	goto a
C:
	V = b + 104
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if bH != -1 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, W)
	a = m.M
E:
	goto b
F:
	ay = b + 192
	bC = m.G0
	U = bC - 16
	m.G0 = U
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bE = *(*int32)(unsafe.Add(a, _consts[98]))
	if bE == 2 {
		goto H
	}
	Fn8564(m, U+15)
	a = m.M
H:
	bF = *(*int32)(unsafe.Add(a, _consts[99]))
	if bD == bF {
		goto I
	}
	Fn8565(m, ay, z)
	a = m.M
J:
	m.G0 = U + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = b + 192
	cM = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cT
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bG
	goto a
K:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ba
	cI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a9
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a8
	cK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a7
	cL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cL
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	goto a
r:
	j = b + 104
	be = 20539208
	ah = b + 8
	bf = 0
	bg = m.G0
	g = bg - 64
	m.G0 = g
	ai = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bf
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	cs = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cs
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
	ak = 20539212
	bi = *(*int32)(unsafe.Add(a, _consts[155]))
	if bi != 2 {
		goto L
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	Fn4273(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[95])) = ai
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bj == al {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 64
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl != 0 {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = bm
	goto s
L:
	Fn9145(m, g+24, be, g)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if ct == 1 {
		cu = *(*int64)(unsafe.Add(a, uint32(g)+56))
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = cu
		cv = *(*int64)(unsafe.Add(a, uint32(g)+48))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = cv
		cw = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cw
		cx = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cx
		*(*int32)(unsafe.Add(a, uint32(j))) = 1
		goto f
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	bk = *(*int32)(unsafe.Add(a, _consts[156]))
	if bk != 0 {
		goto M
	}
	an = am
N:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an
	goto f
M:
	an = ak
	goto N
t:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= x {
		goto O
	}
	T = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if x != 1073741823 {
		goto P
	}
O:
	bA = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
v:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
i:
	if u == 20182860 {
		goto k
	}
	ap = 20182860
	O = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if O != 0 {
		goto Q
	}
	P = u
R:
	if P != ap {
		goto S
	}
	S = 1
l:
	if S != 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq == 20216096 {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	if 1073741824 <= v {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = v + 1
	if v == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, 20216096)
	a = m.M
	goto b
k:
	w = Fn2152(m, c)
	a = m.M
	if w == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10186(m, b+104, b+8, l1)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv == -1 {
		goto U
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
V:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
	goto a
g:
	S = R
	goto l
Q:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if as < 1 {
		R = ar
		goto g
	}
	Q = O + 16
	at = as
W:
	bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bp == ap {
		goto X
	}
	au = at + -1
	if au == 0 {
		R = ar
		goto g
	}
	Q = Q + 4
	at = au
	goto W
Y:
	R = 0
	goto g
S:
	aq = *(*int32)(unsafe.Add(a, uint32(P+128)))
	if aq != 0 {
		P = aq
		goto R
	}
	goto Y
X:
	S = 1
	goto l
T:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br != 3 {
		goto b
	}
	Fn10186(m, b+104, l1, l1)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bs != -1 {
		goto C
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
U:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto V
P:
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + ax
	if 1073741821 < x {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
I:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8566(m, ay)
	a = m.M
	goto J
e:
	goto E
D:
	Fn9637(m, V)
	a = m.M
	goto e
h:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
aa:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = bb
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
c:
	ac = N
	ad = -2147483564
	ae = 7
	af = a2
	goto h
ab:
	Fn12726(m, ab)
	a = m.M
	goto c
ac:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if aB == 1 {
		goto ae
	}
	if l2 != 0 {
		goto af
	}
	aI = 0
	ac = l1
	ad = -2147483544
	ae = aI
	af = aI
	goto h
x:
	o = b + 152
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto ag
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11406(m, n+4)
	a = m.M
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aH)
	goto B
ae:
	Fn10186(m, b+104, l1, l1)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cp == -1 {
		goto ah
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
	goto a
af:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if bX&2 == 0 {
		goto ai
	}
	F = *(*int32)(unsafe.Add(a, uint32(X+440)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		aN = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
	i = F
aj:
	if i != 0 {
		goto ak
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = b0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ
	if G == 0 {
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b2 == 2 {
		goto am
	}
	b3 = 0
	b4 = m.G0
	p = b4 - 16
	m.G0 = p
	aP = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = b3
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 271
	b5 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b5 != 2 {
		goto an
	}
	Fn4273(m, aQ)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aP
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if b7 == b6 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = p + 16
am:
	b8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if b1 == b8 {
		goto ad
	}
	H = b + 232
	aR = 0
	b9 = m.G0
	aS = 48
	e = b9 - aS
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aR)
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ca)
	Fn11411(m, e+36, e+47)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = c9
	m.G0 = e + aS
ao:
	J = b + 232
	da = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
ap:
	a2 = 7
	N = Fn12723(m, a2)
	a = m.M
	if N == 0 {
		goto ac
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(N)+3)) = cg
	ch = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci == cf {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto aq
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a3 == 0 {
		goto ar
	}
	m.T0[a3].(func(*base.Module, int32))(m, ab)
	a = m.M
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cj != 0 {
		goto ab
	}
	goto c
as:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	co = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ac = cn
	ad = -2147483564
	ae = cm
	af = co
	goto h
ak:
	aU = 48
	f = b + aU
	cb = m.G0
	k = cb - aU
	m.G0 = k
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&16 != 0 {
		goto at
	}
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aW + 1
av:
	K = Fn12722(m, 8)
	a = m.M
	if K == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aX)
	aa = aY
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	m.G0 = k + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ce != 1 {
		goto as
	}
	goto ap
m:
	i = aN
	goto aj
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(X+12)))
	aL = Fn12692(m, aK, 46)
	a = m.M
	if aL != 0 {
		goto ax
	}
	aM = aK
ay:
	bY = Fn3052(m, aM)
	a = m.M
	aN = bY
	goto m
ax:
	aM = aL + 1
	goto ay
al:
	q = b + 232
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto az
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11406(m, p+4)
	a = m.M
	goto n
az:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aT)
	goto ao
aA:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	aZ = Fn3114(m, i, k+44)
	a = m.M
	if aZ == 0 {
		Fn8616(m, k+8)
		a = m.M
		de = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = de
		Y = k + 16
		df = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(Y)+16))
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dh
		aa = 1
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if l != 0 {
		goto aB
	}
	Z = 1
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	aa = 0
	goto o
aB:
	L = Fn12722(m, l)
	a = m.M
	if L == 0 {
		goto aA
	}
	if l == 0 {
		Z = L
		goto q
	}
	base.MemoryCopy(m, L, aZ, l)
	Z = L
	goto q
aq:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[95]))
	if !(ck < cl) {
		Fn8601(m, r)
		a = m.M
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
	goto c
ah:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
Z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, a4, b, a5, R, a6, i, a7, S, a8, a9, e, T, U, ba, V int32
	var bb, W, bc, X, bd, Y, be, bf, Z, q, bg, bh, z, bi, bj, aa int32
	var r, bk, bl, bm, bn, k, ab, ac, bo, bp, bq, br, s, ad, bs, ae int32
	var d, bt, l, t, af, A, bu, bv, bw, bx, by, ag, bz, bA, bB, ah int32
	var g, ai, aj, bC, ak, f, bD, bE, c, bF, bG, al, bH, bI, n, u int32
	var bJ, bK, bL, v, bM, bN, am, an, ao, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, ap, aq, ar, as, at, bW, bX, bY, bZ, b0, B, C, D, E, F int32
	var G, b1, H, w, x, au, av, b2, aw, ax, ay, az, b3, b4, I, b5 int32
	var b6, b7, J, b8, b9, ca, K, cb, cc, aA, aB, cd, ce, L, o, N int32
	var aC, p, O, cf, j, h, aD, aE, P, aF, aG, aH, Q, y, cg, ch int32
	var aI, aJ, aK, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, aL, aM, aN, aO, aP, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, aQ, aR, aS, aT, dl, dm, dn, do, dp, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, dq, dr, ds, dt int64
	_ = bD
	a3 = 0
	a4 = m.G0
	b = a4 - 288
	m.G0 = b
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 19582851
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 19582823
	a6 = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 287
	if a6 != 2 {
		goto m
	}
	Z = 20539408
n:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn586(m, bh, q, bg)
	a = m.M
	if -1 < z {
		goto o
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bj + 88
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi
	if r == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, _consts[98]))
	if bl == 2 {
		goto q
	}
	bm = 0
	bn = m.G0
	k = bn - 16
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bm
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 287
	bo = *(*int32)(unsafe.Add(a, _consts[98]))
	if bo != 2 {
		goto r
	}
	Fn4273(m, ac)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = ab
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bq == bp {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = k + 16
q:
	br = *(*int32)(unsafe.Add(a, _consts[99]))
	if bk == br {
		goto s
	}
	s = b + 240
	ad = 0
	bs = m.G0
	ae = 48
	d = bs - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ad)
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bt)
	Fn11411(m, d+36, d+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = cw
	m.G0 = d + ae
	cx = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
t:
	A = b + 213
	cB = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	bu = *(*int32)(unsafe.Add(a, uint32(A)+15))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	by = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ap = 1
	aq = by
	ar = bv
	as = bw
	at = bx
u:
	B = ap
	C = aq
	D = ar
	E = 1
	F = as
	G = at
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+111))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	cR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = cS
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
a:
	m.G0 = b + 288
	return
g:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch b2 {
	default:
	case 1:
		goto v
	case 2:
		aw = H
		goto h
	}
i:
	Fn10372(m, b+8, x, w)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az + 8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19581008
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(b3)
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	Fn10397(m, b+232, x, w, b+96)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	cV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	I = *(*int32)(unsafe.Add(a, uint32(b)+240))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b5 == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	goto a
y:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+253))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+261))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	B = 4
	C = b0
	D = bX
	E = 1
	F = bY
	G = bZ
	goto f
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+253))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+261))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	bR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ap = 1
	aq = bV
	ar = bS
	as = bT
	at = bU
	goto u
m:
	i = b + 232
	a7 = 20539404
	S = b + 152
	a8 = 0
	a9 = m.G0
	e = a9 - 64
	m.G0 = e
	T = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = a8
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	cn = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cn
	ba = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
	V = 20539408
	bb = *(*int32)(unsafe.Add(a, _consts[160]))
	if bb != 2 {
		goto B
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	Fn4273(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[95])) = T
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bc == W {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 64
	be = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if be != 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Z = bf
	goto n
B:
	Fn9145(m, e+24, a7, e)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if co == 1 {
		cp = *(*int64)(unsafe.Add(a, uint32(e)+56))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(e)+48))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cs
		*(*int32)(unsafe.Add(a, uint32(i))) = 1
		goto b
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	bd = *(*int32)(unsafe.Add(a, _consts[161]))
	if bd != 0 {
		goto C
	}
	Y = X
D:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	goto b
C:
	Y = V
	goto D
o:
	if z == 1 {
		goto E
	}
	if R == 2 {
		goto F
	}
	ag = R
G:
	if ag&1 != 0 {
		goto j
	}
	Fn10396(m, b+232, l2)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bz != -1 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ah = 0
	H = ah
	w = bA
	x = bB
	au = ah
	av = a3
	goto g
p:
	l = b + 200
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto I
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, k+4)
	a = m.M
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(af)
	goto t
E:
	f = b + 232
	bD = 0
	bE = m.G0
	c = bE - 96
	m.G0 = c
	cE = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cE
	bF = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if bF == 2 {
		al = 20507956
		goto J
	}
	bG = Fn8648(m, 20507952, c+48)
	a = m.M
	al = bG
J:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	n = Fn2167(m, bH, bI)
	a = m.M
	if n != 0 {
		goto K
	}
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[98]))
	if bK == 2 {
		goto M
	}
	Fn8564(m, c+95)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, _consts[99]))
	if bJ == bL {
		goto N
	}
	Fn8565(m, c+16, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	v = c + 16
	cF = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cI
c:
	m.G0 = c + 96
	bO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bO != 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	H = 2
	w = l2
	x = 4
	au = bQ
	av = bP
	goto g
j:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	cD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cD
	bC = 0
	aL = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aj
	ak = 1
	B = ak
	C = g
	D = l3
	E = bC
	F = z
	G = ak
	goto f
F:
	ag = a5
	goto G
H:
	Fn9637(m, b+232)
	a = m.M
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto k
N:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if n == 20198636 {
		goto Q
	}
	Fn8860(m, c+48, n)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bM == 0 {
		goto R
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cM
	am = 1
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	goto k
L:
	Fn8566(m, c+16)
	a = m.M
	goto O
R:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	am = 0
	goto S
h:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aw)
	goto i
v:
	if H != 0 {
		goto i
	}
	aw = 0
	goto h
l:
	cb = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	dk = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cc == 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aA) < uint32(aB) {
		goto U
	}
T:
	Fn8744(m, b+232, b+136, 19581016)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cd == 0 {
		goto V
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = aT
	dl = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = aS
	dm = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = aR
	dn = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = aQ
	do = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = do
	ce = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ce
	goto a
W:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dj
	ca = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
x:
	if I != -1 {
		goto X
	}
	K = b + 40
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19581008
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn10398(m, b+232, x, w, b+96)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	J = *(*int32)(unsafe.Add(a, uint32(b)+240))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if c7 == 1 {
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b8
		c8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c8
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
		da = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = da
		db = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
		*(*int32)(unsafe.Add(a, uint32(l0))) = J
		goto a
	}
	if J != -1 {
		goto W
	}
	K = b + 80
	goto l
X:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = df
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	goto a
V:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn8789(m, b+96, cj, au, av)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ck != 1 {
		goto Y
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = a2
	dq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = a1
	dr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = a0
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = aZ
	dt = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dt
	cl = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cl
	goto a
U:
	L = b + 232 | 4
	o = 5
	N = Fn12722(m, o)
	a = m.M
	if N == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	base.MemoryCopy(m, N, int32(19581008), o)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aB
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483623
	p = b + 232
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	cf = m.G0
	j = cf - 48
	m.G0 = j
	h = Fn12722(m, 72)
	a = m.M
	if h == aC {
		goto aa
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	dp = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dp
	aU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = j + 48
	P = b + 136
	aF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aG == 0 {
		goto ac
	}
	aH = aG
	Q = aF
ad:
	y = *(*int32)(unsafe.Add(a, uint32(Q)))
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[95]))
	if cg < ch {
		goto ae
	}
	Fn8601(m, y)
	a = m.M
d:
	aK = aH + -1
	if aK != 0 {
		aH = aK
		Q = Q + 4
		goto ad
	}
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if ci == 0 {
		goto af
	}
	Fn12725(m, aF)
	a = m.M
af:
	goto a
Z:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto d
	}
	Fn2144(m, y)
	a = m.M
	goto d
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cm
	goto a
}
func Fn10646(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, z, aI, aJ, aK, aL, n, A, N, aM, O, P, Q, R, S int32
	var T, aN, B, C, U, V, W, aO, o, aP, k, p, aQ, X, Y, aR int32
	var aS, aT, aU, q, aV, Z, aW, aX, aY, aZ, a0, r, a1, aa, ab, D int32
	var ac, a2, ad, a3, a4, ae, s, a5, a6, a7, a8, h, af, ag, a9, ba int32
	var bb, bc, t, ah, bd, ai, c, be, i, u, aj, bf, bg, bh, bi, bj int32
	var bk, bl, j, ak, bm, bn, al, bo, bp, bq, br, bs, v, bt, am, an int32
	var E, ao, ap, bu, bv, aq, bw, bx, by, bz, bA, bB, F, ar, bC, G int32
	var bD, d, bE, as, bF, w, at, au, bG, bH, bI, bJ, H, av, aw, bK int32
	var bL, bM, I, J, bN, bO, ax, bP, bQ, bR, l, bS, bT, e, bU, f int32
	var K, x, bV, bW, ay, y, az, aA, bX, bY, aB, bZ, b0, b1, g int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aC, cf, aD int64
	var L, aE, aF, aG int64
	_, _ = aM, bZ
	aH = m.G0
	b = aH - 192
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	if z <= -1 {
		goto q
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = z + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if aJ == aI {
		goto r
	}
	aK = 0
	aL = m.G0
	n = aL - 16
	m.G0 = n
	A = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if A == 1 {
		goto s
	}
	N = A
t:
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(N)
	if A != 1 {
		goto e
	}
	aM = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(O)
	if O == P {
		goto u
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[170]))
	if R == Q {
		goto v
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[171]))
	aN = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = S
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(S)
	B = Q
w:
	C = *(*int32)(unsafe.Add(a, uint32(T+B)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	W = B + 4
	if R<<2 != W {
		B = W
		goto w
	}
	if aN == 0 {
		goto e
	}
	Fn12725(m, T)
	a = m.M
e:
	m.G0 = n + 16
r:
	o = b + 152
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aP
x:
	if k == -1 {
		goto y
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = base.B2i32(p == k)
	if p == k {
		goto z
	}
	X = p
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	if aQ == 0 {
		k = p
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y == 0 {
		goto B
	}
	Fn8725(m, b+120, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+72)
	aS = Fn8682(m, b+132, 19618064, 16780778, b+88)
	a = m.M
	if aS == 0 {
		goto h
	}
D:
	b1 = m.G0
	g = b1 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 191
	aG = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aG)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aG)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = b0 + -1
	m.G0 = b + 192
	return aB
j:
	if K != 0 {
		goto E
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bW + 88
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	if y == bV {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto d
	}
	Fn2144(m, y)
	a = m.M
d:
	aB = 0
	goto i
k:
	bU = m.G0
	f = bU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 191
	aF = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aF)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aF)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bT = m.G0
	e = bT - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aE)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aE)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = 32
	L = base.I64_extend_i32_u(int32(4631)) << (uint(aD) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4643))<<(uint(aD)%64) | base.I64_extend_i32_u(b+52)
	Fn8591(m, b|4, 17041082, b+88)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bG != 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
		Fn12726(m, bH)
		a = m.M
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bI != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, bJ)
		a = m.M
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	if aw != 0 {
		goto m
	}
	Fn2144(m, H)
	a = m.M
m:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn12726(m, bL)
		a = m.M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < J {
		goto F
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bO, 16907809)
	a = m.M
	l = bN
f:
	if l == 0 {
		goto G
	}
	if bM != 0 {
		Fn12726(m, I)
		a = m.M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bS + -1
	aB = l
	goto i
n:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
	goto a
H:
	Fn12726(m, as)
	a = m.M
	goto a
I:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	bE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch bF + 1 {
	case 0:
		w = as
		goto n
	case 1:
		goto a
	default:
		goto H
	}
K:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bD = m.G0
	d = bD - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 191
	aC = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aC)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aC)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bC = m.G0
	G = bC - 16
	m.G0 = G
	if z != -1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, G+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	N = aK
	goto t
v:
	aO = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(aO)
	goto e
u:
	Fn10203(m, n+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = Fn2153(m, a2)
	a = m.M
	if ad != 0 {
		goto Q
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = a4 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	if s == 0 {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a6 == 2 {
		goto S
	}
	a7 = 0
	a8 = m.G0
	h = a8 - 16
	m.G0 = h
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = a7
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 191
	a9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a9 != 2 {
		goto T
	}
	Fn4273(m, ag)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = af
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bb == ba {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = h + 16
S:
	bc = *(*int32)(unsafe.Add(a, _consts[99]))
	if a5 == bc {
		goto L
	}
	t = b + 152
	ah = 0
	bd = m.G0
	ai = 48
	c = bd - ai
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ah)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(be)
	Fn11411(m, c+36, c+47)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = b8
	m.G0 = c + ai
U:
	b9 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn12726(m, bg)
		a = m.M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bk + -1
	if bj == 1 {
		K = bh
		x = bi
		goto j
	}
	bl = m.G0
	j = bl - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(j))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16780778, j+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	D = Fn12723(m, 4)
	a = m.M
	if D == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1701736270
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	goto b
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch a1 + 1 {
	case 0:
		goto V
	case 1:
		goto b
	default:
	}
	Fn12726(m, r)
	a = m.M
	goto b
C:
	Z = b + 88
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8802(m, Z, aW)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(Z)
	aX = Fn8682(m, b+132, 19618064, 16780778, b+72)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(aY < 1) {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, aZ)
		a = m.M
	}
	if aX != 0 {
		goto D
	}
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 132
	aT = Fn8815(m, b+88, 19766285, 24)
	a = m.M
	if aT != 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aU
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	q = Fn12723(m, 12)
	a = m.M
	if q == 0 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aV
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(q))) = b3
	K = q
	x = 19765380
	goto j
z:
	X = k + 1
	goto A
V:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	Fn2144(m, r)
	a = m.M
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto W
	}
	Fn8725(m, b+120, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == -1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+72)
	bn = Fn8682(m, b+132, 19618064, 16780778, b+88)
	a = m.M
	if bn == 0 {
		goto p
	}
	goto k
R:
	i = b + 152
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto Y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11406(m, h+4)
	a = m.M
	goto o
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aj)
	goto U
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap == 0 {
		goto Z
	}
	Fn8725(m, b+120, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+72)
	bv = Fn8682(m, b+132, 19618064, 16780778, b+88)
	a = m.M
	if bv == 0 {
		goto J
	}
	goto l
W:
	E = Fn12723(m, 4)
	a = m.M
	if E == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1701736270
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	goto c
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cd = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch bt + 1 {
	case 0:
		goto ab
	case 1:
		goto c
	default:
	}
	Fn12726(m, v)
	a = m.M
	goto c
X:
	al = b + 88
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8802(m, al, bo)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(al)
	bp = Fn8682(m, b+132, 19618064, 16780778, b+72)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(bq < 1) {
		br = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, br)
		a = m.M
	}
	if bp != 0 {
		goto k
	}
	goto p
ab:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
	goto c
Z:
	F = Fn12723(m, 4)
	a = m.M
	if F == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1701736270
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	goto a
aa:
	aq = b + 88
	bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8802(m, aq, bw)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(aq)
	bx = Fn8682(m, b+132, 19618064, 16780778, b+72)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(by < 1) {
		bz = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, bz)
		a = m.M
	}
	if bx != 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ce = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	w = bB
	goto n
P:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if I != 0 {
		ax = 0
		bP = Fn3050(m, I, J, 1, ax, ax)
		a = m.M
		l = bP
		goto f
	}
	if J == 0 {
		l = 20275416
		goto f
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bR, 16907861)
	a = m.M
	l = bQ
	goto f
E:
	bX = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn8567(m, K, bX, bY)
	a = m.M
	goto d
}
func Fn11445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, b, A, aG, ae, af, aH, I, aI, bY, J, B, aJ, h, bZ, b0 int32
	var b1, aK, K, b2, b3, b4, b5, r, aL, aM, b6, b7, b8, b9, ag, L int32
	var aN, ca, c, cb, s, N, aO, cc, cd, aP, aQ, ce, ah, aR, O, cf int32
	var cg, aS, aT, aU, ch, ci, aV, aW, aX, P, cj, ai, aY, Q, ck, cl int32
	var aZ, a0, a1, cm, R, cn, C, D, a2, g, a3, co, cp, a4, a5, cq int32
	var a6, cr, aj, a7, S, a8, cs, a9, ct, cu, T, ba, bb, bc, cv, ak int32
	var t, bd, be, i, bf, n, u, v, al, am, an, ao, bg, bh, e, ap int32
	var bi, aq, ar, bj, U, V, W, as, bk, at, cw, X, bl, bm, au, bn int32
	var cx, av, cy, cz, aw, ax, bo, cA, bp, bq, br, bs, cB, bt, E, cC int32
	var cD, bu, cE, cF, bv, Y, cG, cH, cI, cJ, w, bw, bx, cK, cL, cM int32
	var cN, Z, by, cO, bz, d, cP, x, aa, bA, o, p, bB, bC, j, bD int32
	var q, y, z, ay, az, aA, aB, bE, bF, bG, bH, cQ, cR, F, bI, cS int32
	var G, bJ, cT, H, bK, f, aC, bL, aD, aE, bM, ab, ac, ad, aF, bN int32
	var bO, cU, bP, bQ int32
	var cV, cW, cX, cY, k, cZ, c0, c1, c2, c3, bR, bS, bT, c4, c5, c6 int64
	var c7, c8, c9, da, db, l, dc, dd, de, df, dg, bU, bV, bW, dh, di int64
	var dj, dk int64
	_ = cu
	bX = m.G0
	b = bX - 128
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ae = aG * 12
	af = A + ae
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aG == 0 {
		P = A
		goto m
	}
	aI = b + 48
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 0
x:
	B = A + J
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(B+8)))
	bZ = Fn2170(m, bY, aJ, h)
	a = m.M
	if -1 < bZ {
		goto z
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = b1 + 88
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0
	if K == 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b3 == 2 {
		goto B
	}
	b4 = 0
	b5 = m.G0
	r = b5 - 16
	m.G0 = r
	aL = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = b4
	aM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 127
	b6 = *(*int32)(unsafe.Add(a, _consts[98]))
	if b6 != 2 {
		goto C
	}
	Fn4273(m, aM)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = aL
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if b8 == b7 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = r + 16
B:
	b9 = *(*int32)(unsafe.Add(a, _consts[99]))
	if b2 == b9 {
		goto D
	}
	ag = 48
	L = b + ag
	aN = 0
	ca = m.G0
	c = ca - ag
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aN)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cb)
	Fn11411(m, c+36, c+47)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = cY
	m.G0 = c + ag
E:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[95]))
	if cc < cd {
		goto F
	}
	Fn8601(m, h)
	a = m.M
f:
	if af == B+12 {
		goto G
	}
	ce = base.I32_div_u_s(ae-J+-12, int32(12))
	ah = B + 20
	aR = ce
H:
	O = *(*int32)(unsafe.Add(a, uint32(ah)))
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[95]))
	if cf < cg {
		goto I
	}
	Fn8601(m, O)
	a = m.M
g:
	aU = aR + -1
	if aU != 0 {
		ah = ah + 12
		aR = aU
		goto H
	}
G:
	if aH == 0 {
		o = aI
		goto h
	}
	Fn12726(m, A)
	a = m.M
	o = aI
h:
	c8 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(bB)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bC)
	if bB == bC {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if j == 0 {
		goto c
	}
	bD = j & 3
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(j) < 4 {
		az = 0
		goto o
	}
	y = 0
	z = q
K:
	dc = *(*int64)(unsafe.Add(a, uint32(z)))
	if dc == l {
		f = y
		goto d
	}
	dd = *(*int64)(unsafe.Add(a, uint32(z+8)))
	if dd != l {
		goto L
	}
	f = y + 1
d:
	aC = f + 1
	if uint32(aC) < uint32(j) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
c:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cU)
	dh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	bP = 1
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	m.G0 = b + 128
	return
O:
	f = y + 2
	goto d
P:
	f = y + 3
	goto d
Q:
	Fn8672(m, 19631636, 43, 19763148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cT = m.G0
	H = cT - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 126
	bK = 20102832
	Fn9160(m, 0, H+8, bK, H+12, bK, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8570(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cS = m.G0
	G = cS - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 126
	bJ = 20102832
	Fn9160(m, 0, G+8, bJ, G+12, bJ, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cR = m.G0
	F = cR - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 126
	bI = 20102832
	Fn9160(m, 0, F+8, bI, F+12, bI, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cQ != 3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	bP = 0
	goto N
U:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto a
	}
	Fn2144(m, E)
	a = m.M
	goto a
i:
	if aH != 0 {
		Fn12726(m, A)
		a = m.M
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+36)))
	if cm == 0 {
		goto V
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	cn = m.G0
	C = cn - 16
	m.G0 = C
	D = *(*int32)(unsafe.Add(a, uint32(R+172)))
	if D != 0 {
		goto W
	}
	g = 20198636
p:
	a3 = 4
	co = *(*int32)(unsafe.Add(a, uint32(g+a3)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+87))))
	if cp&a3 != 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, cq, 16984636)
	a = m.M
	ak = -1
r:
	m.G0 = C + 16
	if ak <= -1 {
		goto Y
	}
V:
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(bd)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(be)
	if bd == be {
		goto T
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if i == 0 {
		goto j
	}
	bf = i & 3
	n = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(i) < 4 {
		am = 0
		goto Z
	}
	u = 0
	v = n
aa:
	cZ = *(*int64)(unsafe.Add(a, uint32(v)))
	if cZ == k {
		e = u
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(v+8)))
	if c0 == k {
		goto ab
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(v+16)))
	if c1 == k {
		goto ac
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(v+24)))
	if c2 == k {
		goto ad
	}
	al = u + 4
	if i&268435452 != al {
		u = al
		v = v + 32
		goto aa
	}
	if bf == 0 {
		goto j
	}
	am = al
Z:
	an = am
	ao = n + am<<3
	bg = bf
ae:
	c3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	if c3 == k {
		e = an
		goto b
	}
	bh = bg + -1
	if bh != 0 {
		an = an + 1
		ao = ao + 8
		bg = bh
		goto ae
	}
j:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cw)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(bl)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bm)
	if bl == bm {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= bn {
		av = au
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	av = cx
af:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cz == 3 {
		E = av
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 40
	aw = l1 + 4
	ax = b + 80
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32(bo) < 2 {
		goto ag
	}
	switch bo + -2 {
	default:
	case 1:
		goto t
	}
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cj = base.I32_div_u_s(af-P, int32(12))
	if af == P {
		goto i
	}
	ai = P + 8
	aY = cj
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(ai)))
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[95]))
	if ck < cl {
		goto ai
	}
	Fn8601(m, Q)
	a = m.M
k:
	a1 = aY + -1
	if a1 != 0 {
		ai = ai + 12
		aY = a1
		goto ah
	}
	goto i
D:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[95]))
	if ch < ci {
		goto aj
	}
	Fn8601(m, h)
	a = m.M
l:
	aX = J + 12
	if ae != aX {
		J = aX
		goto x
	}
	goto i
A:
	s = b + 48
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto ak
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	P = B + 12
	goto m
C:
	Fn11406(m, r+4)
	a = m.M
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aO)
	goto E
F:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
	goto f
I:
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT
	if aT != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
	goto g
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
	goto l
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0
	if a0 != 0 {
		goto k
	}
	Fn2144(m, Q)
	a = m.M
	goto k
Y:
	bQ = 88
	bu = b + bQ
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = cF + bQ
	Y = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cE
	if Y == 0 {
		goto al
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cH = *(*int32)(unsafe.Add(a, _consts[98]))
	if cH == 2 {
		goto am
	}
	cI = 0
	cJ = m.G0
	w = cJ - 16
	m.G0 = w
	bw = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cI
	bx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 127
	cK = *(*int32)(unsafe.Add(a, _consts[98]))
	if cK != 2 {
		goto an
	}
	Fn4273(m, bx)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = bw
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if cM == cL {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = w + 16
am:
	cN = *(*int32)(unsafe.Add(a, _consts[99]))
	if cG == cN {
		goto R
	}
	Z = b + 88
	by = 0
	cO = m.G0
	bz = 48
	d = cO - bz
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(by)
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cP)
	Fn11411(m, d+36, d+47)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(Z))) = c7
	m.G0 = d + bz
	o = bu
	goto h
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		g = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	g = D
	goto p
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a6 < 2 {
		T = 0
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aj = g + 20
	a7 = a6 + -1
ao:
	S = *(*int32)(unsafe.Add(a, uint32(aj)))
	a8 = base.B2i32(S == 0)
	if S == 0 {
		T = a8
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(S+85))))
	if cs&1 == 0 {
		goto ap
	}
	a9 = a7 + -1
	if a9 == 0 {
		T = a8
		goto e
	}
	aj = aj + 4
	a7 = a9
	goto ao
e:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto v
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto v
	}
	Fn2144(m, g)
	a = m.M
v:
	if T != 0 {
		ak = -1
		goto r
	}
	bc = R + 84
	cv = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cv | 256
	Fn2618(m, R)
	a = m.M
	ak = 0
	goto r
ap:
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = S
	ct = *(*int32)(unsafe.Add(a, _consts[19]))
	cu = Fn4103(m, ct, 16985824, C)
	a = m.M
	T = 1
	goto e
b:
	ap = e + 1
	if uint32(ap) < uint32(i) {
		goto aq
	}
	at = e
w:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	goto j
ad:
	e = u + 3
	goto b
ac:
	e = u + 2
	goto b
ab:
	e = u + 1
	goto b
aq:
	if (e-i)&1 == 0 {
		goto ar
	}
	aq = ap
	ar = e
as:
	if i+-2 == e {
		at = ar
		goto w
	}
	bj = i - aq
	U = n + aq<<3
	V = ar
at:
	bS = *(*int64)(unsafe.Add(a, uint32(U)))
	if bS == k {
		W = V
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(n+V<<3))) = bS
	W = V + 1
au:
	bT = *(*int64)(unsafe.Add(a, uint32(U+8)))
	if bT == k {
		as = W
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(n+W<<3))) = bT
	as = W + 1
av:
	bk = bj + -2
	if bk != 0 {
		bj = bk
		U = U + 16
		V = as
		goto at
	}
	at = as
	goto w
ar:
	bR = *(*int64)(unsafe.Add(a, uint32(n+ap<<3)))
	if bR == k {
		bi = e
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(n+e<<3))) = bR
	bi = e + 1
aw:
	aq = e + 2
	ar = bi
	goto as
s:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[95]))
	if cC < cD {
		goto U
	}
	Fn8601(m, E)
	a = m.M
	goto a
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bt == 0 {
		goto a
	}
	E = bt
	goto s
t:
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(bp))) = bs
	cB = 3
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(cB)
	goto t
ag:
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(cA)
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq
	if bp == bq {
		goto az
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	if bs != 0 {
		goto ay
	}
	Fn8624(m, 19763552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8624(m, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	x = b + 88
	aa = Fn12722(m, 8)
	a = m.M
	if aa != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11406(m, w+4)
	a = m.M
	goto u
aB:
	o = bu
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aa))) = 19765396
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bA)
	goto aB
o:
	aA = az
	aB = q + az<<3
	bE = bD
aC:
	dg = *(*int64)(unsafe.Add(a, uint32(aB)))
	if dg == l {
		f = aA
		goto d
	}
	bF = bE + -1
	if bF != 0 {
		aA = aA + 1
		aB = aB + 8
		bE = bF
		goto aC
	}
	goto c
aD:
	if bD == 0 {
		goto c
	}
	az = ay
	goto o
L:
	de = *(*int64)(unsafe.Add(a, uint32(z+16)))
	if de == l {
		goto O
	}
	df = *(*int64)(unsafe.Add(a, uint32(z+24)))
	if df == l {
		goto P
	}
	ay = y + 4
	if j&268435452 != ay {
		y = ay
		z = z + 32
		goto K
	}
	goto aD
M:
	if (f-j)&1 == 0 {
		goto aE
	}
	aD = aC
	aE = f
aF:
	if j+-2 == f {
		bO = aE
		goto aG
	}
	bM = j - aD
	ab = q + aD<<3
	ac = aE
aH:
	bV = *(*int64)(unsafe.Add(a, uint32(ab)))
	if bV == l {
		ad = ac
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(q+ac<<3))) = bV
	ad = ac + 1
aI:
	bW = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	if bW == l {
		aF = ad
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(q+ad<<3))) = bW
	aF = ad + 1
aJ:
	bN = bM + -2
	if bN != 0 {
		bM = bN
		ab = ab + 16
		ac = aF
		goto aH
	}
	bO = aF
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bO
	goto c
aE:
	bU = *(*int64)(unsafe.Add(a, uint32(q+aC<<3)))
	if bU == l {
		bL = f
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(q+f<<3))) = bU
	bL = f + 1
aK:
	aD = f + 2
	aE = bL
	goto aF
}
func Fn11703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, cg, b, l, aY, ch, ci, cj, ck, U, cl, cm, aZ, a0, K, cn int32
	var L, ao, ap, aq, co, cp, cq, a1, a2, cr, n, N, a3, cs, ct, ar int32
	var cu, cv, as, q, o, cw, r, at, au, a4, a5, V, cx, cy, O, cz int32
	var cA, P, cB, E, cC, cD, av, cE, cF, cG, cH, p, aw, Q, W, X int32
	var cI, s, a6, cJ, ax, a7, cK, a8, cL, cM, t, a9, ba, cN, ay, bb int32
	var cO, bc, i, bd, cP, F, cQ, Y, be, Z, aa, cR, c, cS, u, bf int32
	var bg, cT, v, bh, cU, w, bi, az, aA, cV, f, ab, ac, ad, bj, cW int32
	var x, cX, bk, R, aB, aC, aD, cY, bl, aE, bm, cZ, bn, bo, c0, c1 int32
	var bp, aF, bq, c2, aG, c3, aH, br, c4, bs, bt, c5, c6, bu, ae, bv int32
	var aI, bw, c7, c8, c9, aJ, bx, da, by, j, bz, db, G, bA, aK, aL int32
	var dc, g, af, ag, dd, d, de, y, ah, df, aM, bB, dg, dh, di, aN int32
	var bC, dj, bD, k, bE, dk, bF, dl, z, H, bG, aO, aP, dm, h, ai int32
	var aj, dn, e, do, A, aQ, bH, dp, aR, aS, bI, bJ, dq, aT, aU, aV int32
	var I, S, T, bK, bL, dr, B, ds, C, bM, dt, D int32
	var du, dv, dw, dx, bN, ak, bO, aW, aX, dy, bP, bQ, dz, bR, al, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, am, b3, b4, b5, b6, b7 int64
	var b8, b9, an, ca, cb, cc, cd, ce, cf int64
	J = 0
	cg = m.G0
	b = cg - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l == J {
		goto m
	}
	aY = l + -1
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(aY) < uint32(ch) {
		goto n
	}
m:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = ci
	ao = cj
	ap = 2
o:
	aq = ap & 255
	switch ao {
	default:
		N = aq
	case 1:
		goto p
	case 2:
		goto q
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(a3) <= uint32(N) {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+N<<2)))
	ar = ct
s:
	if -1 < ar {
		as = ar
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	Fn11535(m, b+48, b+56, ao, L, ap)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu != -1 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	as = cv
t:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(l) < uint32(o) {
		goto u
	}
	bk = l
	R = as
	aB = 0
	aC = J
	aD = J
v:
	if uint32(o) < uint32(q) {
		goto w
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	bl = cY + 1
	aE = bl + R&134217727
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bm) <= uint32(aE) {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ+aE<<2)))
	if bn <= -1 {
		goto y
	}
	bp = 0
	aF = bn
z:
	if bp&1 == 0 {
		goto A
	}
	bq = Fn12723(m, 12)
	a = m.M
	if bq != 0 {
		aQ = bq
		bH = q
		goto g
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bM = 0
	dt = m.G0
	D = dt - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bM
	cf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cf | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cf | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ds = m.G0
	C = ds - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	ce = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ce | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ce | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dr = m.G0
	B = dr - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	cd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cd | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cd | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
E:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+48)
	cW = m.G0
	x = cW - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 16779917
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn11145(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(q) < uint32(l) {
		goto F
	}
	av = q
G:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = l
	aw = as
	Q = 0
	W = J
	X = J
H:
	if av != p {
		goto I
	}
	cI = m.G0
	s = cI - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	bR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bR | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bR | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19773992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	at = b + 56
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	a4 = 2
	if uint32(a4) < uint32(au) {
		goto J
	}
	a5 = a4
K:
	switch a5 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	}
	V = Fn12722(m, 12)
	a = m.M
	if V == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cx)
	E = V
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 2 <= uint32(cC) {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn12726(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	goto a
n:
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ck+aY))))
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l3)))
	du = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	dv = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	dw = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if du|dv|(dw|dx) == 0 {
		goto O
	}
	aZ = b + 32
	a0 = l1 + 608 + int32(uint32(U)>>3)&16
	bN = *(*int64)(unsafe.Add(a, uint32(a0)))
	ak = *(*int64)(unsafe.Add(a, uint32(a0+8)))
	K = U & 127
	if K&64 == 0 {
		goto P
	}
	aW = int64(uint64(ak) >> (uint(base.I64_extend_i32_u(K+-64)) % 64))
	aX = 0
i:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = aX
	dy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if dy&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(U)
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
		goto c
	}
O:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U)+96)))
	L = cl
	ao = cm
	ap = cn
	goto o
P:
	if K == 0 {
		aW = bN
		aX = ak
		goto i
	}
	bO = base.I64_extend_i32_u(K)
	aW = ak<<(uint(base.I64_extend_i32_u(64-K))%64) | int64(uint64(bN)>>(uint(bO)%64))
	aX = int64(uint64(ak) >> (uint(bO) % 64))
	goto i
r:
	cw = m.G0
	r = cw - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	bQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bQ | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bQ | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if co == 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	goto c
p:
	N = aq + 6
	goto f
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+348))
	if !(uint32(cq) <= uint32(L)) {
		N = L*6 + aq + 12
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	a2 = int32(1) << (uint(a1) % 32)
	if !(27 <= uint32(a1&31)) {
		ar = int32(int64(a2) | int64(int32(1073741824)))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(a2)
	cr = m.G0
	n = cr - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 56
	bP = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bP)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bP)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if l == 0 {
		goto T
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	P = Fn12722(m, 12)
	a = m.M
	if P == 0 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(P)+1)) = uint8(cA)
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l + -1
	E = P
	goto h
M:
	cy = *(*int32)(unsafe.Add(a, uint32(at)+4))
	O = Fn12722(m, 12)
	a = m.M
	if O == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	cz = 3
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cz)
	E = O
	goto h
J:
	a5 = au + -3
	goto K
T:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	av = l
	goto G
U:
	bk = o
	R = t
	aB = ab
	aC = ac
	aD = ad
	goto v
I:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cH+p))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+352+a6))))
	ax = aw&134217727 + cJ
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(a7) <= uint32(ax) {
		goto V
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK+ax<<2)))
	if a8 <= -1 {
		goto W
	}
	t = a8
	a9 = 0
X:
	if a9&1 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
d:
	bj = p + 1
	if o != bj {
		p = bj
		aw = t
		Q = ab
		W = ac
		X = ad
		goto H
	}
	goto U
Z:
	bi = 0
	az = 4
	aA = 19774476
	cV = m.G0
	f = cV - 32
	m.G0 = f
	if uint32(F) < uint32(bi) {
		goto aa
	}
	if uint32(F) < uint32(az) {
		goto ab
	}
	bX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bX | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bh = 0
	cU = m.G0
	w = cU - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bh
	bW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bW | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bW | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cT = m.G0
	v = cT - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ax
	bV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bV | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bV | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	Fn11538(m, b+24, b+56, aw, a6<<8)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = cL
	a9 = cM
	goto X
Y:
	if uint32(t) <= 134217727 {
		ab = Q
		ac = W
		ad = X
		goto d
	}
	if t&134217728 != 0 {
		goto ad
	}
	if t&1073741824 != 0 {
		goto ae
	}
	if t&536870912 == 0 {
		ab = Q
		ac = W
		ad = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q ^ bf
	if Q&bf != 0 {
		goto ag
	}
	bg = p
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	goto a
ad:
	ba = 0
	cN = *(*int32)(unsafe.Add(a, uint32(cG)+348))
	if cN == 1 {
		Y = ba
		goto j
	}
	ay = int32(uint32(t&134217727) >> (uint(cE&31) % 32))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bb) <= uint32(ay) {
		goto ai
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bc = cO + ay<<3
	i = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if i == 0 {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	if cP&2 == 0 {
		Y = ba
		goto j
	}
	if uint32(i) < 13 {
		goto aj
	}
	F = i + -13
	if uint32(F) <= 3 {
		goto Z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+21))
	Y = cQ
j:
	be = 1
	if cF&be != 0 {
		goto af
	}
	ab = be
	ac = Y
	ad = p
	goto d
ai:
	cS = m.G0
	u = cS - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ay
	bU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bU | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bU | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Z = 13
	aa = 19772416
	cR = m.G0
	c = cR - 32
	m.G0 = c
	if uint32(i) < uint32(Z) {
		goto ak
	}
	if uint32(i) < uint32(i) {
		goto al
	}
	al = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(Z) <= uint32(i) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bT | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bg = W
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	bZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bZ | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	bY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bY | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bY | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = I ^ bK
	if I&bK != 0 {
		goto an
	}
	bL = bk
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bL
	goto a
e:
	I = aU
	S = aV
	T = aT
	goto b
k:
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+21))
	aT = bJ
	aU = 1
	aV = dq
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aS
	Fn12726(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	goto a
g:
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dp)
	aR = aQ
	aS = bH
	goto l
ap:
	if ae&134217728 != 0 {
		goto aq
	}
	if ae&536870912 == 0 {
		I = aB
		S = aC
		T = aD
		goto b
	}
	ah = Fn12723(m, 12)
	a = m.M
	if ah == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(aG)
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(df)
	aR = ah
	aS = o
	goto l
A:
	if aF&134217728 == 0 {
		I = aB
		S = aC
		T = aD
		goto b
	}
	aI = 1
	bw = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+348))
	if c8 == aI {
		aT = q
		aU = aI
		aV = bw
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	aJ = int32(uint32(aF&134217727) >> (uint(c9) % 32))
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bx) <= uint32(aJ) {
		goto ar
	}
	da = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	by = da + aJ<<3
	j = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if j == 0 {
		goto C
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+8)))
	if db&2 == 0 {
		aT = q
		aU = aI
		aV = bw
		goto e
	}
	if uint32(j) < 13 {
		goto as
	}
	G = j + -13
	if 3 < uint32(G) {
		bI = bz
		bJ = q
		goto k
	}
	bA = 0
	aK = 4
	aL = 19774476
	dc = m.G0
	g = dc - 32
	m.G0 = g
	if uint32(G) < uint32(bA) {
		goto at
	}
	if uint32(G) < uint32(aK) {
		goto au
	}
	b0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c2+o))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aG)+352)))
	aH = R&134217727 + c3
	br = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(br) <= uint32(aH) {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bs = *(*int32)(unsafe.Add(a, uint32(c4+aH<<2)))
	if bs <= -1 {
		goto av
	}
	bu = 0
	ae = bs
aw:
	if bu&1 == 0 {
		goto ap
	}
	bv = Fn12723(m, 12)
	a = m.M
	if bv != 0 {
		aQ = bv
		bH = o
		goto g
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bo = 16
	Fn11538(m, b+bo, b+56, R, bl<<(uint(bo)%32)|1)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = c1
	aF = c0
	goto z
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bt = 8
	Fn11538(m, b+bt, b+56, R, aG<<(uint(bt)%32))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = c6
	ae = c5
	goto aw
ar:
	de = m.G0
	y = de - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aJ
	b5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = b5 | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = b5 | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	af = 13
	ag = 19772416
	dd = m.G0
	d = dd - 32
	m.G0 = d
	if uint32(j) < uint32(af) {
		goto ax
	}
	if uint32(j) < uint32(j) {
		goto ay
	}
	am = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(af) <= uint32(j) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	b2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b2 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b2 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	b1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b1 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b1 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	b4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b4 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b4 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	b3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b3 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b3 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aM = 1
	bB = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+348))
	if dh == aM {
		I = aM
		S = bB
		T = o
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	aN = int32(uint32(ae&134217727) >> (uint(di) % 32))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bC) <= uint32(aN) {
		goto aA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bD = dj + aN<<3
	k = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if k == 0 {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+8)))
	if dk&2 != 0 {
		goto aC
	}
	I = aM
	S = bB
	T = o
	goto b
aA:
	do = m.G0
	A = do - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aN
	cc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cc | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cc | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if uint32(k) < 13 {
		goto aD
	}
	H = k + -13
	if 3 < uint32(H) {
		bI = bE
		bJ = o
		goto k
	}
	bG = 0
	aO = 4
	aP = 19774476
	dm = m.G0
	h = dm - 32
	m.G0 = h
	if uint32(H) < uint32(bG) {
		goto aE
	}
	if uint32(H) < uint32(aO) {
		goto aF
	}
	b7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b7 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b7 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bF = 0
	dl = m.G0
	z = dl - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	b6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b6 | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b6 | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = 13
	aj = 19772416
	dn = m.G0
	e = dn - 32
	m.G0 = e
	if uint32(k) < uint32(ai) {
		goto aG
	}
	if uint32(k) < uint32(k) {
		goto aH
	}
	an = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ai) <= uint32(k) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	b9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b9 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b9 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	b8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b8 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b8 | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	cb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cb | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cb | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	ca = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ca | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bL = S
	goto ao
}
func Fn12180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, cq, b, d, cr, bi, cs, g, c, ct, x, at, cu, n, cv, Z int32
	var K, cw, bj, au, cx, bk, cy, L, cz, cA, y, N, av, cB, o, cC int32
	var aa, O, cD, bl, aw, cE, bm, cF, e, ab, bn, z, cG, ac, bo, cH int32
	var v, ax, bp, bq, cI, br, bs, ay, az, cJ, cK, cL, cM, cN, h, aA int32
	var bt, bu, bv, cO, cP, cQ, cR, ad, bw, bx, A, by, B, bz, aB, cS int32
	var bA, bB, bC, aC, bD, aD, p, aE, cT, bE, cU, ae, cV, bF, cW, C int32
	var P, aF, cX, q, cY, af, Q, cZ, bG, aG, c0, bH, c1, R, c2, ag int32
	var aH, c3, D, S, aI, c4, r, c5, ah, T, c6, bI, aJ, c7, bJ, c8 int32
	var f, c9, bK, E, da, ai, bL, db, w, aK, bM, bN, dc, bO, bP, aL int32
	var aM, dd, de, df, dg, dh, i, aN, bQ, di, bR, bS, dj, dk, dl, bT int32
	var dm, aj, dn, do, F, U, aO, dp, s, dq, ak, V, dr, bU, aP, ds int32
	var bV, dt, G, bW, al, bX, bY, du, dv, H, W, aQ, dw, t, dx, am int32
	var X, dy, bZ, aR, dz, b0, dA, Y, dB, dC, an, aS, dD, b1, dE, b2 int32
	var b3, I, b4, J, b5, aT, dF, b6, b7, b8, aU, b9, aV, u, aW, dG int32
	var ca, dH, ao, aX, cb, cc, dI, cd, ce, l, j, aY, ap, aZ, a0, aq int32
	var cf, a1, ar, a2, a3, cg, a4, a5, ch, a6, a7, ci, cj, a8, a9, ck int32
	var ba, bb, cl, bc, bd, cm, be, bf, k, cn, dJ, dK, dL, dM, dN, dO int32
	var as, bg, dP int32
	var dQ, co, dR, dS, dT, dU, dV, cp, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	bh = l2
	cq = m.G0
	b = cq - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cr != 0 {
		goto L
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	cs = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	g = d + 80
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = m.G0
	x = ct - 16
	m.G0 = x
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(cu)+80))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	if n == bi {
		goto g
	}
	if uint32(n) < uint32(c) {
		goto M
	}
	if n == c {
		goto g
	}
N:
	Fn8634(m, at, c, n, c, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dP + 1
	m.G0 = b + 64
	return
P:
	b3 = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b4 == J {
		ao = b3
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(I)+84))
	dF = Fn11568(m, l1)
	a = m.M
	if dF != 10 {
		goto Q
	}
	if aT == -1 {
		goto R
	}
	b6 = 1
	b7 = b6
	b8 = aT + b6
S:
	aU = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aU) {
		goto T
	}
	aV = 1
y:
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = b7
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = b8
	u = aV + b4
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = u
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto h
	}
	if uint32(u) < uint32(J) {
		goto U
	}
	if u == J {
		goto h
	}
V:
	Fn8634(m, aW, J, u, J, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	do = m.G0
	F = do - 16
	m.G0 = F
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(dp)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	if s == 0 {
		goto i
	}
	if uint32(s) < uint32(U) {
		goto W
	}
	if s == U {
		goto i
	}
X:
	Fn8634(m, aO, U, s, U, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dm = m.G0
	aj = dm - 16
	m.G0 = aj
	*(*int64)(unsafe.Add(a, uint32(aj))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aj+15)
	Fn8594(m, 16780778, aj, 19781140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bh&255)+uint32(_consts[173]))))
	if uint32(L+-48) < 10 {
		goto A
	}
	switch L + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto A
	default:
		goto z
	}
g:
	if n == c {
		goto Z
	}
	Z = at + n
	K = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if K <= -1 {
		goto aa
	}
	L = K & 255
j:
	m.G0 = x + 16
	goto Y
M:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(at+n))))
	if cv < -64 {
		goto N
	}
	goto g
ab:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	L = bk<<6 | cy&63 | au<<18&1835008
	goto j
Z:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(x+4)
	Fn8594(m, 16778016, x+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bj = cw & 63
	au = K & 31
	if !(4294967263 < uint32(K)) {
		L = au<<6 | bj
		goto j
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	bk = bj<<6 | cx&63
	if 4294967280 <= uint32(K) {
		goto ab
	}
	L = bk | au<<12
	goto j
A:
	cA = m.G0
	y = cA - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(cB)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	if o == 0 {
		goto k
	}
	if uint32(o) < uint32(N) {
		goto ac
	}
	if o == N {
		goto k
	}
ad:
	Fn8634(m, av, N, o, N, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 128 <= uint32(e) {
		goto af
	}
	z = 1
B:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(z) <= uint32(cG-ab) {
		goto C
	}
	ac = d + 68
	bo = 1
	cH = m.G0
	v = cH - 16
	m.G0 = v
	ax = z + ab
	if uint32(z) <= uint32(ax) {
		goto ag
	}
	bp = 0
	Fn8633(m, bp, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if o == N {
		goto ah
	}
	aa = av + o
	O = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if O <= -1 {
		goto ai
	}
	e = O & 255
l:
	m.G0 = y + 16
	goto ae
ac:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(av+o))))
	if cC < -64 {
		goto ad
	}
	goto k
aj:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	e = bm<<6 | cF&63 | aw<<18&1835008
	goto l
ah:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778016, y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	bl = cD & 63
	aw = O & 31
	if !(4294967263 < uint32(O)) {
		e = aw<<6 | bl
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	bm = bl<<6 | cE&63
	if 4294967280 <= uint32(O) {
		goto aj
	}
	e = bm | aw<<12
	goto l
af:
	if !(2048 <= uint32(e)) {
		z = 2
		goto B
	}
	if uint32(e) < 65536 {
		goto ak
	}
	bn = 4
al:
	z = bn
	goto B
ak:
	bn = 3
	goto al
C:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h = cN + ab
	if uint32(e) < 128 {
		goto am
	}
	aA = e&63 | -128
	bt = int32(uint32(e) >> 6)
	if uint32(e) < 2048 {
		goto an
	}
	bu = int32(uint32(e) >> 12)
	bv = bt&63 | -128
	if uint32(e) < 65536 {
		goto ao
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bv)
	cO = bu&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cO)
	cP = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cP)
m:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = z + ab
	ad = d + 68
	bw = cz + -1
ap:
	bx = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(A)+80))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if by == B {
		ae = bx
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+84))
	cS = Fn11568(m, l1)
	a = m.M
	if cS != 10 {
		goto aq
	}
	if aB == -1 {
		goto ar
	}
	bA = 1
	bB = bA
	bC = aB + bA
as:
	aC = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aC) {
		goto at
	}
	aD = 1
D:
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bB
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = bC
	p = aD + by
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = p
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto n
	}
	if uint32(p) < uint32(B) {
		goto au
	}
	if p == B {
		goto n
	}
av:
	Fn8634(m, aE, B, p, B, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	goto C
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	cI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	br = 8
	bs = bq << 1
	if uint32(ax) < uint32(bs) {
		goto ax
	}
	ay = ax
ay:
	if uint32(ay) < uint32(br) {
		goto az
	}
	az = ay
aA:
	Fn12063(m, v+4, bq, cI, az, bo, bo)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cJ != 1 {
		goto aB
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, cK, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ay = bs
	goto ay
az:
	az = br
	goto aA
aB:
	cM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cM
	m.G0 = v + 16
	goto aw
am:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	goto m
an:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aA)
	cR = bt | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cR)
	goto m
ao:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bv)
	cQ = bu | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cQ)
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = E + ai
	bT = bw + -1
	if bT == 0 {
		goto P
	}
	bw = bT
	goto ap
aC:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	goto f
aD:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c3 = m.G0
	D = c3 - 16
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(c4)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	if r == 0 {
		goto o
	}
	if uint32(r) < uint32(S) {
		goto aE
	}
	if r == S {
		goto o
	}
aF:
	Fn8634(m, aI, S, r, S, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto c
aG:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = Fn12723(m, c)
	a = m.M
	if ag == 0 {
		goto aD
	}
	if c == 0 {
		aH = ag
		goto p
	}
	base.MemoryCopy(m, ag, c2, c)
	aH = ag
	goto p
aH:
	cW = m.G0
	C = cW - 16
	m.G0 = C
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(cX)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	if q == 0 {
		goto q
	}
	if uint32(q) < uint32(P) {
		goto aI
	}
	if q == P {
		goto q
	}
aJ:
	Fn8634(m, aF, P, q, P, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	co = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	if c != 0 {
		goto aG
	}
	aH = 1
	goto p
aK:
	if ae == 0 {
		goto F
	}
	Fn11567(m, l1)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if cV != c {
		goto aH
	}
	goto F
e:
	goto aK
ar:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if bz != -1 {
		bB = bz + 1
		bC = aB
		goto as
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if !(2048 <= uint32(aC)) {
		aD = 2
		goto D
	}
	if uint32(aC) < 65536 {
		goto aL
	}
	bD = 4
aM:
	aD = bD
	goto D
aL:
	bD = 3
	goto aM
n:
	if p == B {
		ae = bx
		goto e
	}
	bE = 1
	cU = int32(*(*int8)(unsafe.Add(a, uint32(aE+p))))
	if -1 < cU {
		ae = bE
		goto e
	}
	ae = bE
	goto e
au:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(aE+p))))
	if cT < -64 {
		goto av
	}
	goto n
aN:
	if uint32(R+-48) < 10 {
		goto E
	}
	switch R + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto E
	default:
		goto z
	}
q:
	if q == P {
		goto aO
	}
	af = aF + q
	Q = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if Q <= -1 {
		goto aP
	}
	R = Q & 255
r:
	m.G0 = C + 16
	goto aN
aI:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(aF+q))))
	if cY < -64 {
		goto aJ
	}
	goto q
aQ:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	R = bH<<6 | c1&63 | aG<<18&1835008
	goto r
aO:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(C+4)
	Fn8594(m, 16778016, C+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bG = cZ & 63
	aG = Q & 31
	if !(4294967263 < uint32(Q)) {
		R = aG<<6 | bG
		goto r
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bH = bG<<6 | c0&63
	if 4294967280 <= uint32(Q) {
		goto aQ
	}
	R = bH | aG<<12
	goto r
s:
	da = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(E) <= uint32(da-ai) {
		goto G
	}
	bL = 1
	db = m.G0
	w = db - 16
	m.G0 = w
	aK = E + ai
	if uint32(E) <= uint32(aK) {
		goto aR
	}
	bM = 0
	Fn8633(m, bM, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if 2048 <= uint32(f) {
		goto aT
	}
	E = 2
	goto s
aU:
	c9 = base.B2i32(uint32(f) < 128)
	if c9 == 0 {
		goto aS
	}
	E = 1
	goto s
o:
	if r == S {
		goto aV
	}
	ah = aI + r
	T = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if T <= -1 {
		goto aW
	}
	f = T & 255
t:
	m.G0 = D + 16
	goto aU
aE:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(aI+r))))
	if c5 < -64 {
		goto aF
	}
	goto o
aX:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	f = bJ<<6 | c8&63 | aJ<<18&1835008
	goto t
aV:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(D+4)
	Fn8594(m, 16778016, D+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bI = c6 & 63
	aJ = T & 31
	if !(4294967263 < uint32(T)) {
		f = aJ<<6 | bI
		goto t
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bJ = bI<<6 | c7&63
	if 4294967280 <= uint32(T) {
		goto aX
	}
	f = bJ | aJ<<12
	goto t
aT:
	if uint32(f) < 65536 {
		goto aY
	}
	bK = 4
aZ:
	E = bK
	goto s
aY:
	bK = 3
	goto aZ
G:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+72))
	i = dh + ai
	if uint32(f) < 128 {
		goto aC
	}
	aN = f&63 | -128
	bQ = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aN)
	di = bQ | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(di)
	goto f
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	dc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bO = 8
	bP = bN << 1
	if uint32(aK) < uint32(bP) {
		goto a1
	}
	aL = aK
a2:
	if uint32(aL) < uint32(bO) {
		goto a3
	}
	aM = aL
a4:
	Fn12063(m, w+4, bN, dc, aM, bL, bL)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dd != 1 {
		goto a5
	}
	de = *(*int32)(unsafe.Add(a, uint32(w)+8))
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aL = bP
	goto a2
a3:
	aM = bO
	goto a4
a5:
	dg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dg
	m.G0 = w + 16
	goto G
a0:
	bR = int32(uint32(f) >> 12)
	bS = bQ&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aN)
		*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bS)
		dj = bR | 224
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dj)
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bS)
	dk = bR&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(dk)
	dl = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dl)
	goto f
u:
	bX = al + dn
	if uint32(bX) < uint32(al) {
		goto a6
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bY == -1 {
		goto a7
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dv = m.G0
	H = dv - 16
	m.G0 = H
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(dw)+80))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	if t == 0 {
		goto v
	}
	if uint32(t) < uint32(W) {
		goto a8
	}
	if t == W {
		goto v
	}
a9:
	Fn8634(m, aQ, W, t, W, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if 2048 <= uint32(G) {
		goto bb
	}
	al = 2
	goto u
bc:
	if 128 <= uint32(G) {
		goto ba
	}
	al = 1
	goto u
i:
	if s == U {
		goto bd
	}
	ak = aO + s
	V = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if V <= -1 {
		goto be
	}
	G = V & 255
w:
	m.G0 = F + 16
	goto bc
W:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(aO+s))))
	if dq < -64 {
		goto X
	}
	goto i
bf:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+3)))
	G = bV<<6 | dt&63 | aP<<18&1835008
	goto w
bd:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(F+4)
	Fn8594(m, 16778016, F+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	bU = dr & 63
	aP = V & 31
	if !(4294967263 < uint32(V)) {
		G = aP<<6 | bU
		goto w
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	bV = bU<<6 | ds&63
	if 4294967280 <= uint32(V) {
		goto bf
	}
	G = bV | aP<<12
	goto w
bb:
	if uint32(G) < 65536 {
		goto bg
	}
	bW = 4
bh:
	al = bW
	goto u
bg:
	bW = 3
	goto bh
bi:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	dB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	dU = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dU
	if c == 0 {
		aS = 1
		goto H
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = Fn12723(m, c)
	a = m.M
	if an == 0 {
		goto bi
	}
	if c == 0 {
		aS = an
		goto H
	}
	base.MemoryCopy(m, an, dC, c)
	aS = an
H:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dD
	dV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dV
	b1 = 1
	dE = base.B2i32(Y == 10)
	if Y == 10 {
		goto bk
	}
	b2 = bY + b1
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = du + dE
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
	goto c
v:
	if t == W {
		goto bm
	}
	am = aQ + t
	X = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if X <= -1 {
		goto bn
	}
	Y = X & 255
x:
	m.G0 = H + 16
	goto bj
a8:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(aQ+t))))
	if dx < -64 {
		goto a9
	}
	goto v
bo:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	Y = b0<<6 | dA&63 | aR<<18&1835008
	goto x
bm:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(H+4)
	Fn8594(m, 16778016, H+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	bZ = dy & 63
	aR = X & 31
	if !(4294967263 < uint32(X)) {
		Y = aR<<6 | bZ
		goto x
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	b0 = bZ<<6 | dz&63
	if 4294967280 <= uint32(X) {
		goto bo
	}
	Y = b0 | aR<<12
	goto x
bk:
	b2 = b1
	goto bl
I:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+76))
	switch cb {
	case 0:
		goto a
	case 1:
		goto bp
	default:
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cd = dI
bq:
	ce = base.B2i32(cd&255 == 43)
	l = aX + ce
	j = cb - ce
	if uint32(j) < 9 {
		goto br
	}
	aY = j
	ap = 0
	aZ = l
bs:
	if aY == 0 {
		k = ap
		goto b
	}
	if 268435455 < uint32(ap) {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 57 < uint32(a0) {
		goto bt
	}
	aq = a0 + -48
bu:
	if 15 < uint32(aq) {
		goto a
	}
	cf = aq + ap<<4
	if uint32(aq) <= uint32(cf) {
		aY = aY + -1
		ap = cf
		aZ = aZ + 1
		goto bs
	}
a:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d0
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	if c != 0 {
		goto bv
	}
	bg = 1
J:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d3
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto c
bw:
	if ao == 0 {
		goto I
	}
	Fn11567(m, l1)
	a = m.M
	goto I
d:
	goto bw
R:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if b5 != -1 {
		b7 = b5 + 1
		b8 = aT
		goto S
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if !(2048 <= uint32(aU)) {
		aV = 2
		goto y
	}
	if uint32(aU) < 65536 {
		goto bx
	}
	b9 = 4
by:
	aV = b9
	goto y
bx:
	b9 = 3
	goto by
h:
	if u == J {
		ao = b3
		goto d
	}
	ca = 1
	dH = int32(*(*int8)(unsafe.Add(a, uint32(aW+u))))
	if -1 < dH {
		ao = ca
		goto d
	}
	ao = ca
	goto d
U:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(aW+u))))
	if dG < -64 {
		goto V
	}
	goto h
bp:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch cc + -43 {
	case 0, 2:
		goto a
	default:
		cd = cc
		goto bq
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cn
	cp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bh)
	dJ = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dX
	dL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	dY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
b:
	if uint32(k^55296+-1114112) < 4293855232 {
		goto a
	}
	cn = k
	goto K
br:
	if j != 0 {
		goto bz
	}
	cn = 0
	goto K
bt:
	aq = (a0+-65)&-33 + 10
	goto bu
bz:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 57 < uint32(a1) {
		goto bA
	}
	ar = a1 + -48
bB:
	if 15 < uint32(ar) {
		goto a
	}
	if j == 1 {
		k = ar
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 57 < uint32(a2) {
		goto bC
	}
	a3 = a2 + -48
bD:
	if 15 < uint32(a3) {
		goto a
	}
	cg = a3 | ar<<4
	if j == 2 {
		k = cg
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if 57 < uint32(a4) {
		goto bE
	}
	a5 = a4 + -48
bF:
	if 15 < uint32(a5) {
		goto a
	}
	ch = a5 | cg<<4
	if j == 3 {
		k = ch
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if 57 < uint32(a6) {
		goto bG
	}
	a7 = a6 + -48
bH:
	if 15 < uint32(a7) {
		goto a
	}
	ci = 4
	cj = a7 | ch<<(uint(ci)%32)
	if j == ci {
		k = cj
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if 57 < uint32(a8) {
		goto bI
	}
	a9 = a8 + -48
bJ:
	if 15 < uint32(a9) {
		goto a
	}
	ck = a9 | cj<<4
	if j == 5 {
		k = ck
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if 57 < uint32(ba) {
		goto bK
	}
	bb = ba + -48
bL:
	if 15 < uint32(bb) {
		goto a
	}
	cl = bb | ck<<4
	if j == 6 {
		k = cl
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if 57 < uint32(bc) {
		goto bM
	}
	bd = bc + -48
bN:
	if 15 < uint32(bd) {
		goto a
	}
	cm = bd | cl<<4
	if j == 7 {
		k = cm
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	if 57 < uint32(be) {
		goto bO
	}
	bf = be + -48
bP:
	if 15 < uint32(bf) {
		goto a
	}
	k = bf | cm<<4
	goto b
bA:
	ar = (a1+-65)&-33 + 10
	goto bB
bC:
	a3 = (a2+-65)&-33 + 10
	goto bD
bE:
	a5 = (a4+-65)&-33 + 10
	goto bF
bG:
	a7 = (a6+-65)&-33 + 10
	goto bH
bI:
	a9 = (a8+-65)&-33 + 10
	goto bJ
bK:
	bb = (ba+-65)&-33 + 10
	goto bL
bM:
	bd = (bc+-65)&-33 + 10
	goto bN
bO:
	bf = (be+-65)&-33 + 10
	goto bP
bv:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = Fn12723(m, c)
	a = m.M
	if as == 0 {
		goto O
	}
	if c == 0 {
		bg = as
		goto J
	}
	base.MemoryCopy(m, as, dO, c)
	bg = as
	goto J
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cB, cC, b, d, cD, bw, cE, cF, cG, w, N, aF, cH, k, cI, aj int32
	var O, cJ, bx, aG, cK, by, cL, x, cM, ak, bz, al, aH, bA, f, cN int32
	var bB, cO, y, P, aI, cP, l, cQ, am, Q, cR, bC, aJ, cS, bD, cT int32
	var R, cU, aK, bE, c, an, bF, z, bG, A, bH, aL, cV, bI, bJ, bK int32
	var aM, bL, aN, n, aO, cW, bM, cX, ao, cY, cZ, B, S, aP, c0, o int32
	var c1, ap, T, c2, bN, aQ, c3, bO, c4, aq, c5, C, U, aR, c6, p int32
	var c7, ar, V, c8, bP, aS, c9, bQ, da, W, db, dc, D, X, aT, dd int32
	var q, de, as, Y, df, bR, aU, dg, bS, dh, E, bT, at, bU, bV, di int32
	var dj, F, Z, aV, dk, r, dl, au, aa, dm, bW, aW, dn, bX, do, ab int32
	var dp, dq, dr, ac, ds, dt, bY, du, ad, aX, dv, bZ, dw, b0, dx, G int32
	var ae, aY, dy, s, dz, av, af, dA, b1, aZ, dB, b2, dC, e, dD, b3 int32
	var H, dE, aw, b4, dF, v, a0, b5, b6, dG, b7, b8, a1, a2, dH, dI int32
	var dJ, dK, dL, g, a3, b9, dM, ca, cb, dN, dO, dP, dQ, dR, a4, cc int32
	var dS, I, ag, a5, dT, t, dU, ax, ah, dV, cd, a6, dW, ce, dX, ai int32
	var cf, J, cg, K, ch, a7, dY, ci, cj, ck, a8, cl, a9, u, ba, dZ int32
	var cm, d0, ay, d1, d2, d3, az, bb, cn, d4, L, co, cp, d5, cq, cr int32
	var j, h, aA, bc, bd, be, aB, cs, bf, aC, bg, bh, ct, bi, bj, cu int32
	var bk, bl, cv, cw, bm, bn, cx, bo, bp, cy, bq, br, cz, bs, bt, i int32
	var cA, d6, d7, d8, d9, ea, aD, bu, eb, aE, bv, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	cB = l2
	cC = m.G0
	b = cC - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cD != 0 {
		goto N
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	cE = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	ee = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	cF = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cG = m.G0
	w = cG - 16
	m.G0 = w
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(cH)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	if k == bw {
		goto g
	}
	if uint32(k) < uint32(N) {
		goto O
	}
	if k == N {
		goto g
	}
P:
	Fn8634(m, aF, N, k, N, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = al + cF
	if uint32(aH) < uint32(al) {
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bA == -1 {
		goto R
	}
	f = d + 80
	cN = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bB = 1
	cO = m.G0
	y = cO - 16
	m.G0 = y
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(cP)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	if l == 0 {
		goto i
	}
	if uint32(l) < uint32(P) {
		goto S
	}
	if l == P {
		goto i
	}
T:
	Fn8634(m, aI, P, l, P, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if 2048 <= uint32(x) {
		goto V
	}
	al = 2
	goto h
N:
	cM = m.G0
	ak = cM - 16
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ak+15)
	Fn8594(m, 16780778, ak, 19780936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if 128 <= uint32(x) {
		goto U
	}
	al = 1
	goto h
g:
	if k == N {
		goto X
	}
	aj = aF + k
	O = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if O <= -1 {
		goto Y
	}
	x = O & 255
j:
	m.G0 = w + 16
	goto W
O:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aF+k))))
	if cI < -64 {
		goto P
	}
	goto g
Z:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	x = by<<6 | cL&63 | aG<<18&1835008
	goto j
X:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(w+4)
	Fn8594(m, 16778016, w+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	bx = cJ & 63
	aG = O & 31
	if !(4294967263 < uint32(O)) {
		x = aG<<6 | bx
		goto j
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	by = bx<<6 | cK&63
	if 4294967280 <= uint32(O) {
		goto Z
	}
	x = by | aG<<12
	goto j
V:
	if uint32(x) < 65536 {
		goto aa
	}
	bz = 4
ab:
	al = bz
	goto h
aa:
	bz = 3
	goto ab
ac:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ed + 1
	m.G0 = b + 64
	return
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if dQ == c {
		goto ad
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	eh = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dS = m.G0
	I = dS - 16
	m.G0 = I
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(dT)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	if t == 0 {
		goto l
	}
	if uint32(t) < uint32(ag) {
		goto ae
	}
	if t == ag {
		goto l
	}
af:
	Fn8634(m, a5, ag, t, ag, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cU = base.B2i32(R == 10)
	if R == 10 {
		goto ah
	}
	aK = bA + bB
ai:
	bE = cN + cU
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = d + 68
aj:
	bF = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bG == A {
		ao = bF
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+84))
	cV = Fn11568(m, l1)
	a = m.M
	if cV != 10 {
		goto ak
	}
	if aL == -1 {
		goto al
	}
	bI = 1
	bJ = bI
	bK = aL + bI
am:
	aM = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aM) {
		goto an
	}
	aN = 1
C:
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = bK
	n = aN + bG
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = n
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto m
	}
	if uint32(n) < uint32(A) {
		goto ao
	}
	if n == A {
		goto m
	}
ap:
	Fn8634(m, aO, A, n, A, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l == P {
		goto aq
	}
	am = aI + l
	Q = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if Q <= -1 {
		goto ar
	}
	R = Q & 255
n:
	m.G0 = y + 16
	goto ag
S:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(aI+l))))
	if cQ < -64 {
		goto T
	}
	goto i
as:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	R = bD<<6 | cT&63 | aJ<<18&1835008
	goto n
aq:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778016, y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	bC = cR & 63
	aJ = Q & 31
	if !(4294967263 < uint32(Q)) {
		R = aJ<<6 | bC
		goto n
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	bD = bC<<6 | cS&63
	if 4294967280 <= uint32(Q) {
		goto as
	}
	R = bD | aJ<<12
	goto n
ah:
	aK = bB
	goto ai
at:
	if ao == 0 {
		goto k
	}
	Fn11567(m, l1)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if cY == c {
		goto k
	}
	cZ = m.G0
	B = cZ - 16
	m.G0 = B
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(c0)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	if o == 0 {
		goto o
	}
	if uint32(o) < uint32(S) {
		goto au
	}
	if o == S {
		goto o
	}
av:
	Fn8634(m, aP, S, o, S, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto at
al:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if bH != -1 {
		bJ = bH + 1
		bK = aL
		goto am
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if !(2048 <= uint32(aM)) {
		aN = 2
		goto C
	}
	if uint32(aM) < 65536 {
		goto aw
	}
	bL = 4
ax:
	aN = bL
	goto C
aw:
	bL = 3
	goto ax
m:
	if n == A {
		ao = bF
		goto d
	}
	bM = 1
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aO+n))))
	if -1 < cX {
		ao = bM
		goto d
	}
	ao = bM
	goto d
ao:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(aO+n))))
	if cW < -64 {
		goto ap
	}
	goto m
ay:
	if aq == 125 {
		goto k
	}
	c5 = m.G0
	C = c5 - 16
	m.G0 = C
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c6)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	if p == 0 {
		goto p
	}
	if uint32(p) < uint32(U) {
		goto az
	}
	if p == U {
		goto p
	}
aA:
	Fn8634(m, aR, U, p, U, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if o == S {
		goto aB
	}
	ap = aP + o
	T = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if T <= -1 {
		goto aC
	}
	aq = T & 255
q:
	m.G0 = B + 16
	goto ay
au:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(aP+o))))
	if c1 < -64 {
		goto av
	}
	goto o
aD:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	aq = bO<<6 | c4&63 | aQ<<18&1835008
	goto q
aB:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(B+4)
	Fn8594(m, 16778016, B+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	bN = c2 & 63
	aQ = T & 31
	if !(4294967263 < uint32(T)) {
		aq = aQ<<6 | bN
		goto q
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	bO = bN<<6 | c3&63
	if 4294967280 <= uint32(T) {
		goto aD
	}
	aq = bO | aQ<<12
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = H + aw
	goto aj
aE:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto e
aF:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dx = m.G0
	G = dx - 16
	m.G0 = G
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(dy)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	if s == 0 {
		goto r
	}
	if uint32(s) < uint32(ae) {
		goto aI
	}
	if s == ae {
		goto r
	}
aJ:
	Fn8634(m, aY, ae, s, ae, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if uint32(W+-48) < 10 {
		goto D
	}
	switch W + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = m.G0
	D = dc - 16
	m.G0 = D
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(dd)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	if q == 0 {
		goto s
	}
	if uint32(q) < uint32(X) {
		goto aL
	}
	if q == X {
		goto s
	}
aM:
	Fn8634(m, aT, X, q, X, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if p == U {
		goto aN
	}
	ar = aR + p
	V = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if V <= -1 {
		goto aO
	}
	W = V & 255
t:
	m.G0 = C + 16
	goto aK
az:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(aR+p))))
	if c7 < -64 {
		goto aA
	}
	goto p
aP:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+3)))
	W = bQ<<6 | da&63 | aS<<18&1835008
	goto t
aN:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(C+4)
	Fn8594(m, 16778016, C+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	bP = c8 & 63
	aS = V & 31
	if !(4294967263 < uint32(V)) {
		W = aS<<6 | bP
		goto t
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	bQ = bP<<6 | c9&63
	if 4294967280 <= uint32(V) {
		goto aP
	}
	W = bQ | aS<<12
	goto t
u:
	bU = at + db
	if uint32(bU) < uint32(at) {
		goto aH
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bV == -1 {
		goto aG
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dj = m.G0
	F = dj - 16
	m.G0 = F
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(dk)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r
	if r == 0 {
		goto v
	}
	if uint32(r) < uint32(Z) {
		goto aQ
	}
	if r == Z {
		goto v
	}
aR:
	Fn8634(m, aV, Z, r, Z, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if 2048 <= uint32(E) {
		goto aT
	}
	at = 2
	goto u
aU:
	if 128 <= uint32(E) {
		goto aS
	}
	at = 1
	goto u
s:
	if q == X {
		goto aV
	}
	as = aT + q
	Y = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if Y <= -1 {
		goto aW
	}
	E = Y & 255
w:
	m.G0 = D + 16
	goto aU
aL:
	de = int32(*(*int8)(unsafe.Add(a, uint32(aT+q))))
	if de < -64 {
		goto aM
	}
	goto s
aX:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	E = bS<<6 | dh&63 | aU<<18&1835008
	goto w
aV:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(D+4)
	Fn8594(m, 16778016, D+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	bR = df & 63
	aU = Y & 31
	if !(4294967263 < uint32(Y)) {
		E = aU<<6 | bR
		goto w
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bS = bR<<6 | dg&63
	if 4294967280 <= uint32(Y) {
		goto aX
	}
	E = bS | aU<<12
	goto w
aT:
	if uint32(E) < 65536 {
		goto aY
	}
	bT = 4
aZ:
	at = bT
	goto u
aY:
	bT = 3
	goto aZ
a0:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ef = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	if c == 0 {
		aX = 1
		goto E
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = m.G0
	ac = dr - 16
	m.G0 = ac
	if 1 <= uint32(c) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	ds = Fn12730(m, ac+12, 4, c)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ds != 0 {
		goto a2
	}
	bY = dt
a3:
	ad = bY
a4:
	m.G0 = ac + 16
	if ad == 0 {
		goto aF
	}
	if c == 0 {
		aX = ad
		goto E
	}
	base.MemoryCopy(m, ad, dq, c)
	aX = ad
E:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dv
	eg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eg
	bZ = 1
	dw = base.B2i32(ab == 10)
	if ab == 10 {
		goto a5
	}
	b0 = bV + bZ
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = di + dw
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
	goto c
v:
	if r == Z {
		goto a7
	}
	au = aV + r
	aa = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if aa <= -1 {
		goto a8
	}
	ab = aa & 255
x:
	m.G0 = F + 16
	goto a0
aQ:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aV+r))))
	if dl < -64 {
		goto aR
	}
	goto v
a9:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	ab = bX<<6 | do&63 | aW<<18&1835008
	goto x
a7:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(F+4)
	Fn8594(m, 16778016, F+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	bW = dm & 63
	aW = aa & 31
	if !(4294967263 < uint32(aa)) {
		ab = aW<<6 | bW
		goto x
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	bX = bW<<6 | dn&63
	if 4294967280 <= uint32(aa) {
		goto a9
	}
	ab = bX | aW<<12
	goto x
a1:
	du = Fn12722(m, c)
	a = m.M
	ad = du
	goto a4
a2:
	bY = 0
	goto a3
a5:
	b0 = bZ
	goto a6
y:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(H) <= uint32(dE-aw) {
		goto F
	}
	b4 = 1
	dF = m.G0
	v = dF - 16
	m.G0 = v
	a0 = H + aw
	if uint32(H) <= uint32(a0) {
		goto ba
	}
	b5 = 0
	Fn8633(m, b5, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if 2048 <= uint32(e) {
		goto bc
	}
	H = 2
	goto y
bd:
	dD = base.B2i32(uint32(e) < 128)
	if dD == 0 {
		goto bb
	}
	H = 1
	goto y
r:
	if s == ae {
		goto be
	}
	av = aY + s
	af = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if af <= -1 {
		goto bf
	}
	e = af & 255
z:
	m.G0 = G + 16
	goto bd
aI:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(aY+s))))
	if dz < -64 {
		goto aJ
	}
	goto r
bg:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	e = b2<<6 | dC&63 | aZ<<18&1835008
	goto z
be:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(G+4)
	Fn8594(m, 16778016, G+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	b1 = dA & 63
	aZ = af & 31
	if !(4294967263 < uint32(af)) {
		e = aZ<<6 | b1
		goto z
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	b2 = b1<<6 | dB&63
	if 4294967280 <= uint32(af) {
		goto bg
	}
	e = b2 | aZ<<12
	goto z
bc:
	if uint32(e) < 65536 {
		goto bh
	}
	b3 = 4
bi:
	H = b3
	goto y
bh:
	b3 = 3
	goto bi
F:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+72))
	g = dL + aw
	if uint32(e) < 128 {
		goto aE
	}
	a3 = e&63 | -128
	b9 = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto bj
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a3)
	dM = b9 | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dM)
	goto e
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	dG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b7 = 8
	b8 = b6 << 1
	if uint32(a0) < uint32(b8) {
		goto bk
	}
	a1 = a0
bl:
	if uint32(a1) < uint32(b7) {
		goto bm
	}
	a2 = a1
bn:
	Fn12063(m, v+4, b6, dG, a2, b4, b4)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dH != 1 {
		goto bo
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	a1 = b8
	goto bl
bm:
	a2 = b7
	goto bn
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = a2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = dK
	m.G0 = v + 16
	goto F
bj:
	ca = int32(uint32(e) >> 12)
	cb = b9&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a3)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cb)
		dN = ca | 224
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dN)
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cb)
	dO = ca&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dO)
	dP = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dP)
	goto e
a:
	if c != 0 {
		goto bp
	}
	bv = 1
G:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ec
	et = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = et
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto c
bq:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eo
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d9
	ep = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ep
	if c != 0 {
		goto bt
	}
	bu = 1
H:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = es
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto c
I:
	cr = base.B2i32(cq&255 == 43)
	j = a4 + cr
	h = cc - cr
	if uint32(h) < 9 {
		goto bu
	}
	aA = 0
	bc = h
	bd = j
bv:
	if bc == 0 {
		i = aA
		goto b
	}
	if 268435455 < uint32(aA) {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if 57 < uint32(be) {
		goto bw
	}
	aB = be + -48
bx:
	if 15 < uint32(aB) {
		goto a
	}
	cs = aB + aA<<4
	if uint32(aB) <= uint32(cs) {
		aA = cs
		bc = bc + -1
		bd = bd + 1
		goto bv
	}
	goto a
by:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cq = d5
	goto I
bz:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	switch cp + -43 {
	case 0, 2:
		goto a
	default:
		cq = cp
		goto I
	}
bA:
	cn = 0
	d4 = m.G0
	L = d4 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 19780916
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 24
	co = 19778732
	Fn9160(m, cn, L+8, co, L+12, co, cn, L, 19780920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d2
	ej = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ej
	if c != 0 {
		goto bB
	}
	bb = 1
J:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = em
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto c
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	if ai != 125 {
		goto bA
	}
	cf = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(J)+80))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cg == K {
		ay = cf
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+84))
	dY = Fn11568(m, l1)
	a = m.M
	if dY != 10 {
		goto bD
	}
	if a7 == -1 {
		goto bE
	}
	ci = 1
	cj = ci
	ck = a7 + ci
bF:
	a8 = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(a8) {
		goto bG
	}
	a9 = 1
K:
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = ck
	u = a9 + cg
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto A
	}
	if uint32(u) < uint32(K) {
		goto bH
	}
	if u == K {
		goto A
	}
bI:
	Fn8634(m, ba, K, u, K, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if t == ag {
		goto bJ
	}
	ax = a5 + t
	ah = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if ah <= -1 {
		goto bK
	}
	ai = ah & 255
B:
	m.G0 = I + 16
	goto bC
ae:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(a5+t))))
	if dU < -64 {
		goto af
	}
	goto l
bL:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+3)))
	ai = ce<<6 | dX&63 | a6<<18&1835008
	goto B
bJ:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(I+4)
	Fn8594(m, 16778016, I+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	cd = dV & 63
	a6 = ah & 31
	if !(4294967263 < uint32(ah)) {
		ai = a6<<6 | cd
		goto B
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	ce = cd<<6 | dW&63
	if 4294967280 <= uint32(ah) {
		goto bL
	}
	ai = ce | a6<<12
	goto B
L:
	switch cc {
	case 0:
		goto bs
	case 1:
		goto bz
	default:
		goto by
	}
bM:
	if ay == 0 {
		goto L
	}
	Fn11567(m, l1)
	a = m.M
	goto L
f:
	goto bM
bE:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	if ch != -1 {
		cj = ch + 1
		ck = a7
		goto bF
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	if !(2048 <= uint32(a8)) {
		a9 = 2
		goto K
	}
	if uint32(a8) < 65536 {
		goto bN
	}
	cl = 4
bO:
	a9 = cl
	goto K
bN:
	cl = 3
	goto bO
A:
	if u == K {
		ay = cf
		goto f
	}
	cm = 1
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(ba+u))))
	if -1 < d0 {
		ay = cm
		goto f
	}
	ay = cm
	goto f
bH:
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(ba+u))))
	if dZ < -64 {
		goto bI
	}
	goto A
bB:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = Fn12723(m, c)
	a = m.M
	if az == 0 {
		goto br
	}
	if c == 0 {
		bb = az
		goto J
	}
	base.MemoryCopy(m, az, d3, c)
	bb = az
	goto J
M:
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(cB)
	d6 = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d7
	en = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = en
	goto c
b:
	if uint32(i^55296+-1114112) < 4293855232 {
		goto a
	}
	cA = i
	goto M
bu:
	if h != 0 {
		goto bP
	}
	cA = 0
	goto M
bw:
	aB = (be+-65)&-33 + 10
	goto bx
bP:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 57 < uint32(bf) {
		goto bQ
	}
	aC = bf + -48
bR:
	if 15 < uint32(aC) {
		goto a
	}
	if h == 1 {
		i = aC
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 57 < uint32(bg) {
		goto bS
	}
	bh = bg + -48
bT:
	if 15 < uint32(bh) {
		goto a
	}
	ct = bh | aC<<4
	if h == 2 {
		i = ct
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 57 < uint32(bi) {
		goto bU
	}
	bj = bi + -48
bV:
	if 15 < uint32(bj) {
		goto a
	}
	cu = bj | ct<<4
	if h == 3 {
		i = cu
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if 57 < uint32(bk) {
		goto bW
	}
	bl = bk + -48
bX:
	if 15 < uint32(bl) {
		goto a
	}
	cv = 4
	cw = bl | cu<<(uint(cv)%32)
	if h == cv {
		i = cw
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if 57 < uint32(bm) {
		goto bY
	}
	bn = bm + -48
bZ:
	if 15 < uint32(bn) {
		goto a
	}
	cx = bn | cw<<4
	if h == 5 {
		i = cx
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if 57 < uint32(bo) {
		goto b0
	}
	bp = bo + -48
b1:
	if 15 < uint32(bp) {
		goto a
	}
	cy = bp | cx<<4
	if h == 6 {
		i = cy
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if 57 < uint32(bq) {
		goto b2
	}
	br = bq + -48
b3:
	if 15 < uint32(br) {
		goto a
	}
	cz = br | cy<<4
	if h == 7 {
		i = cz
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if 57 < uint32(bs) {
		goto b4
	}
	bt = bs + -48
b5:
	if 15 < uint32(bt) {
		goto a
	}
	i = bt | cz<<4
	goto b
bQ:
	aC = (bf+-65)&-33 + 10
	goto bR
bS:
	bh = (bg+-65)&-33 + 10
	goto bT
bU:
	bj = (bi+-65)&-33 + 10
	goto bV
bW:
	bl = (bk+-65)&-33 + 10
	goto bX
bY:
	bn = (bm+-65)&-33 + 10
	goto bZ
b0:
	bp = (bo+-65)&-33 + 10
	goto b1
b2:
	br = (bq+-65)&-33 + 10
	goto b3
b4:
	bt = (bs+-65)&-33 + 10
	goto b5
bt:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = Fn12723(m, c)
	a = m.M
	if aD == 0 {
		goto bq
	}
	if c == 0 {
		bu = aD
		goto H
	}
	base.MemoryCopy(m, aD, ea, c)
	bu = aD
	goto H
bp:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = Fn12723(m, c)
	a = m.M
	if aE == 0 {
		goto ac
	}
	if c == 0 {
		bv = aE
		goto G
	}
	base.MemoryCopy(m, aE, eb, c)
	bv = aE
	goto G
}
func Fn12528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b0, c, aD, aE, aF, aG, aH, aI, y, aJ, aK, z, b1, b2, S, b3 int32
	var T, U, b4, b5, aL, aM, b6, b7, b8, V, W, aN, b9, ca, h, aO int32
	var A, aP, aQ, B, cb, cc, X, cd, Y, Z, ce, cf, aR, aS, cg, ch int32
	var ci, aa, ab, aT, cj, ck, i, aU, aV, aW, aX, ac, cl, cm, cn, aY int32
	var co, C, D, ad, aZ, E, a0, a1, cp, cq, cr, a2, a3, cs, ct, a4 int32
	var cu, cv, cw, ae, cx, cy, F, a5, a6, G, cz, cA, af, cB, ag, ah int32
	var cC, cD, a7, a8, cE, cF, cG, ai, aj, a9, cH, cI, j, ba, bb, cJ int32
	var bc, ak, cK, cL, bd, be, bf, bg, cM, bh, cN, bi, al, cO, cP, cQ int32
	var e, o, k, am, an, bj, cR, ao, cS, bk, cT, bl, ap, cU, cV, bm int32
	var aq, cW, p, cX, bn, u, bo, q, bp, bq, H, br, I, ar, bs, cY int32
	var bt, bu, as, J, cZ, c0, c1, l, at, b, c2, K, c3, L, c4, bv int32
	var N, c5, au, s, bw, bx, by, bz, av, bA, bB, bC, aw, bD, bE, c6 int32
	var v, bF, t, c7, bG, w, bH, r, bI, bJ, O, bK, P, ax, bL, c8 int32
	var bM, bN, ay, Q, c9, da, db, n, az, x, bO, bP, d int32
	var dc, dd, de, aA, aB, bQ, bR, R, df, bS, bT, dg, bU, bV, dh, di int64
	var dj, dk, dl, dm, dn, aC, do, bW, bX, bY, bZ, dp, f, g int64
	b0 = m.G0
	c = b0 - 80
	m.G0 = c
	switch l2 + -37 {
	case 0:
		goto F
	default:
		d = 0
	case 28:
		goto G
	case 29:
		goto H
	case 30:
		goto I
	case 31:
		x = 16784969
		goto j
	case 33:
		goto J
	case 34, 66:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 40:
		goto N
	case 45:
		goto O
	case 46:
		goto P
	case 47:
		goto Q
	case 48:
		goto R
	case 49:
		goto S
	case 50:
		goto T
	case 51:
		goto U
	case 52:
		goto V
	case 53:
		goto W
	case 60:
		goto X
	case 61, 67:
		goto Y
	case 62:
		t = 131112
		goto n
	case 63:
		aH = 48
		goto u
	case 64:
		goto Z
	case 69:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 75:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 82:
		goto ai
	case 83:
		goto aj
	case 84:
		goto ak
	case 85:
		goto al
	}
a:
	m.G0 = c + 80
	return d
j:
	bO = Fn12530(m, l0, 100, x, l3, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	if bO != 0 {
		goto am
	}
	bP = 0
an:
	d = bP
	goto a
n:
	if t != 14 {
		goto ao
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c7 != 0 {
		goto ap
	}
	bG = 16987762
aq:
	az = bG
v:
	x = az
	goto j
ae:
	t = 131115
	goto n
i:
	if b&3 == 0 {
		s = b
		goto k
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c2 != 0 {
		goto ar
	}
	bF = b - b
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bF
	d = b
	goto a
l:
	if p != 14 {
		goto at
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cX != 0 {
		goto au
	}
	bn = 16987762
av:
	at = bn
w:
	b = at
	goto i
aw:
	p = aD | 131072
	goto l
c:
	if l5 != 0 {
		goto ax
	}
	am = o
ay:
	if am == 95 {
		goto az
	}
	if am != 45 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	an = 16
	bj = c + an
	cR = m.G0
	ao = cR - an
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bj
	cS = Fn12661(m, l0, 100, 16945442, bj)
	a = m.M
	m.G0 = ao + an
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS
	d = l0
	goto a
b:
	o = e
	k = 2
	g = f
	goto c
aB:
	dp = base.I64_rem_s(R, int64(100))
	e = aV
	f = dp
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 17051453
	goto a
W:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if -1 < cP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = 17063712
	goto a
al:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if -1 < cL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = 17063712
	goto a
V:
	bY = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bZ = bY + 1900
	if 8100 <= bY {
		goto aE
	}
	o = 48
	k = 4
	g = bZ
	goto c
ak:
	do = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bW = base.I64_rem_s(do+1900, int64(100))
	bX = bW >> 63
	e = 48
	f = bW ^ bX - bX
	goto b
U:
	t = 131114
	goto n
aj:
	t = 131113
	goto n
o:
	o = 48
	k = 1
	g = aC
	goto c
ai:
	dn = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	aC = dn
	goto o
S:
	F = 53
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	G = 7
	cz = base.I32_rem_u_s(a6+6, G)
	cA = base.I32_div_u_s(a5-cz+G, G)
	af = a6 - a5
	cB = base.I32_rem_u_s(af+369, G)
	ag = cA + base.B2i32(uint32(cB) < 3)
	if ag == F {
		goto aF
	}
	if ag != 0 {
		j = ag
		goto d
	}
	ah = 52
	cC = base.I32_rem_u_s(af+6, int32(7))
	switch cC + -4 {
	case 0:
		goto p
	case 1:
		goto aG
	default:
		j = ah
	}
d:
	ba = j
aH:
	e = 48
	f = base.I64_extend_i32_u(ba)
	goto b
T:
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ae = 7
	cx = base.I32_rem_u_s(cw+6, ae)
	cy = base.I32_div_u_s(cv-cx+ae, ae)
	e = 48
	f = base.I64_extend_i32_u(cy)
	goto b
R:
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	a4 = 7
	cu = base.I32_div_u_s(cs-ct+a4, a4)
	e = 48
	f = base.I64_extend_i32_u(cu)
	goto b
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if a2 != 0 {
		goto aI
	}
	a3 = 7
aJ:
	aC = base.I64_extend_i32_s(a3)
	goto o
Q:
	x = 16978745
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 17063707
	goto a
P:
	dm = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	e = 48
	f = dm
	goto b
af:
	co = m.G0
	C = co - 16
	m.G0 = C
	bU = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(D) < 12 {
		bV = bU
		a1 = D
		goto aK
	}
	ad = 12
	aZ = base.I32_div_s(D, ad)
	E = D - aZ*ad
	if E < 0 {
		goto aL
	}
	a0 = E
aM:
	bV = base.I64_extend_i32_s(aZ+E>>31) + bU
	a1 = a0
aK:
	dh = Fn12524(m, bV, C+12)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cq = Fn12525(m, a1, cp)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	di = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	dj = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	dk = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	m.G0 = C + 16
	dl = int64(*(*int32)(unsafe.Add(a, uint32(l3)+36)))
	aC = dk + (dh + base.I64_extend_i32_s(cq) + base.I64_extend_i32_s(cr+-1)*86400 + di*3600 + dj*60) - dl
	goto o
O:
	x = 16986130
	goto j
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 11 < cn {
		goto aN
	}
	aY = 131110
aO:
	p = aY
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 17063705
	goto a
N:
	dg = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	e = 48
	f = dg
	goto b
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = 48
	f = base.I64_extend_i32_s(cm + 1)
	goto b
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	o = 48
	k = 3
	g = base.I64_extend_i32_s(cl + 1)
	goto c
M:
	aW = 48
	aX = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 0 {
		goto aP
	}
	o = aW
	k = aX
	g = 12
	goto c
L:
	df = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	e = 48
	f = df
	goto b
K:
	aA = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	aB = aA + 1900
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if 2 < aI {
		goto aQ
	}
	y = 53
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	z = 7
	b1 = base.I32_rem_u_s(aK+6, z)
	b2 = base.I32_div_u_s(aJ-b1+z, z)
	S = aK - aJ
	b3 = base.I32_rem_u_s(S+369, z)
	T = b2 + base.B2i32(uint32(b3) < 3)
	if T == y {
		goto aR
	}
	if T != 0 {
		h = T
		goto e
	}
	U = 52
	b4 = base.I32_rem_u_s(S+6, int32(7))
	switch b4 + -4 {
	case 0:
		goto q
	case 1:
		goto aS
	default:
		h = U
	}
e:
	aO = h
aT:
	if aO == 1 {
		goto aU
	}
	bQ = aA + 1899
aV:
	R = bQ
x:
	aV = 48
	if l2 == 103 {
		goto aB
	}
	o = aV
	k = 4
	g = R
	goto c
J:
	x = 16956744
	goto j
u:
	de = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	e = aH
	f = de
	goto b
Z:
	aH = 95
	goto u
I:
	dc = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	dd = base.I64_div_s(dc+1900, int64(100))
	e = 48
	f = dd
	goto b
H:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(aG) <= 11 {
		goto aW
	}
	b = 17022560
	goto i
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(aF) <= 11 {
		goto aX
	}
	b = 17022560
	goto i
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(aE) <= 6 {
		goto aY
	}
	b = 17022560
	goto i
X:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(aD) <= 6 {
		goto aw
	}
	b = 17022560
	goto i
aY:
	p = aE + 131079
	goto l
aX:
	p = aF + 131086
	goto l
aW:
	p = aG + 131098
	goto l
aQ:
	if uint32(aI) < 361 {
		R = aB
		goto x
	}
	A = 53
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	B = 7
	cb = base.I32_rem_u_s(aQ+6, B)
	cc = base.I32_div_u_s(aP-cb+B, B)
	X = aQ - aP
	cd = base.I32_rem_u_s(X+369, B)
	Y = cc + base.B2i32(uint32(cd) < 3)
	if Y == A {
		goto aZ
	}
	if Y != 0 {
		i = Y
		goto f
	}
	Z = 52
	ce = base.I32_rem_u_s(X+6, int32(7))
	switch ce + -4 {
	case 0:
		goto r
	case 1:
		goto a0
	default:
		i = Z
	}
f:
	aU = i
a1:
	if aU == 1 {
		goto a2
	}
	bR = aB
a3:
	R = bR
	goto x
aR:
	b8 = base.I32_rem_u_s(S+371, int32(7))
	switch b8 + -3 {
	case 0:
		goto a4
	case 1:
		h = y
		goto e
	default:
	}
y:
	h = 1
	goto e
q:
	aO = 53
	goto aT
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aL = base.I32_rem_s(b5, int32(400))
	if aL&3 != 1 {
		h = U
		goto e
	}
	aM = (aL + 1899) & 65535
	b6 = base.I32_rem_u_s(aM, int32(400))
	b7 = base.I32_rem_u_s(aM, int32(100))
	if b7 != 0 {
		goto q
	}
	if b6 != 0 {
		h = U
		goto e
	}
	goto q
a4:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < V {
		goto a5
	}
	W = V
a6:
	if W&3 != 0 {
		goto y
	}
	aN = W + 1900
	b9 = base.I32_rem_s(aN, int32(400))
	ca = base.I32_rem_s(aN, int32(100))
	if ca != 0 {
		h = y
		goto e
	}
	if b9 == 0 {
		h = y
		goto e
	}
	goto y
a5:
	W = V + -2000
	goto a6
aU:
	bQ = aB
	goto aV
aZ:
	ci = base.I32_rem_u_s(X+371, int32(7))
	switch ci + -3 {
	case 0:
		goto a7
	case 1:
		i = A
		goto f
	default:
	}
z:
	i = 1
	goto f
r:
	aU = 53
	goto a1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aR = base.I32_rem_s(cf, int32(400))
	if aR&3 != 1 {
		i = Z
		goto f
	}
	aS = (aR + 1899) & 65535
	cg = base.I32_rem_u_s(aS, int32(400))
	ch = base.I32_rem_u_s(aS, int32(100))
	if ch != 0 {
		goto r
	}
	if cg != 0 {
		i = Z
		goto f
	}
	goto r
a7:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aa {
		goto a8
	}
	ab = aa
a9:
	if ab&3 != 0 {
		goto z
	}
	aT = ab + 1900
	cj = base.I32_rem_s(aT, int32(400))
	ck = base.I32_rem_s(aT, int32(100))
	if ck != 0 {
		i = A
		goto f
	}
	if cj == 0 {
		i = A
		goto f
	}
	goto z
a8:
	ab = aa + -2000
	goto a9
a2:
	bR = aA + 1901
	goto a3
aP:
	bS = base.I64_extend_i32_s(ac)
	if 12 < ac {
		goto ba
	}
	bT = bS
bb:
	o = aW
	k = aX
	g = bT
	goto c
ba:
	bT = bS + -12
	goto bb
aN:
	aY = 131111
	goto aO
aL:
	a0 = E + ad
	goto aM
aI:
	a3 = a2
	goto aJ
aF:
	cG = base.I32_rem_u_s(af+371, int32(7))
	switch cG + -3 {
	case 0:
		goto bc
	case 1:
		j = F
		goto d
	default:
	}
A:
	j = 1
	goto d
p:
	ba = 53
	goto aH
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	a7 = base.I32_rem_s(cD, int32(400))
	if a7&3 != 1 {
		j = ah
		goto d
	}
	a8 = (a7 + 1899) & 65535
	cE = base.I32_rem_u_s(a8, int32(400))
	cF = base.I32_rem_u_s(a8, int32(100))
	if cF != 0 {
		goto p
	}
	if cE != 0 {
		j = ah
		goto d
	}
	goto p
bc:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < ai {
		goto bd
	}
	aj = ai
be:
	if aj&3 != 0 {
		goto A
	}
	a9 = aj + 1900
	cH = base.I32_rem_s(a9, int32(400))
	cI = base.I32_rem_s(a9, int32(100))
	if cI != 0 {
		j = F
		goto d
	}
	if cH == 0 {
		j = F
		goto d
	}
	goto A
bd:
	aj = ai + -2000
	goto be
aE:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bZ
	bb = c + 48
	cJ = m.G0
	bc = 16
	ak = cJ - bc
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bb
	cK = Fn12661(m, l0, 100, 16945264, bb)
	a = m.M
	m.G0 = ak + bc
	*(*int32)(unsafe.Add(a, uint32(l1))) = cK
	d = l0
	goto a
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	be = 3600
	bf = base.I32_div_s(bd, be)
	bg = 100
	cM = base.I32_div_s(base.I32_extend16_s(bd-bf*be), int32(60))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bf*bg + base.I32_extend16_s(cM)
	bh = c + 64
	cN = m.G0
	bi = 16
	al = cN - bi
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bh
	cO = Fn12661(m, l0, bg, 16956357, bh)
	a = m.M
	m.G0 = al + bi
	*(*int32)(unsafe.Add(a, uint32(l1))) = cO
	d = l0
	goto a
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	b = cQ
	goto i
aA:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cV = m.G0
	bm = 16
	aq = cV - bm
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = c
	cW = Fn12661(m, l0, 100, 16945251, c)
	a = m.M
	m.G0 = aq + bm
	*(*int32)(unsafe.Add(a, uint32(l1))) = cW
	d = l0
	goto a
az:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	bk = c + 32
	cT = m.G0
	bl = 16
	ap = cT - bl
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bk
	cU = Fn12661(m, l0, 100, 16945258, bk)
	a = m.M
	m.G0 = ap + bl
	*(*int32)(unsafe.Add(a, uint32(l1))) = cU
	d = l0
	goto a
ax:
	am = l5
	goto ay
at:
	u = p >> 16
	bo = 65535
	q = p & bo
	if q != bo {
		goto B
	}
	if 5 < u {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4+u<<2)))
	if bp != 0 {
		goto bf
	}
	bq = 16993615
bg:
	at = bq
	goto w
au:
	bn = 16999574
	goto av
B:
	H = 17063712
	switch u + -1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
		l = H
	case 3:
		goto bj
	case 4:
		goto bk
	}
g:
	at = l
	goto w
bf:
	bq = bp + 8
	goto bg
C:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cZ == 0 {
		l = J
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l4+u<<2)))
	c1 = Fn12542(m, J, c0)
	a = m.M
	l = c1
	goto g
s:
	if q == 0 {
		as = I
		goto bl
	}
	ar = I
	bs = q
bm:
	cY = Fn12685(m, ar)
	a = m.M
	bt = ar + cY + 1
	bu = bs + -1
	if bu != 0 {
		ar = bt
		bs = bu
		goto bm
	}
	as = bt
bl:
	if u == 1 {
		l = as
		goto g
	}
	J = as
	goto C
bk:
	if 3 < uint32(q) {
		l = H
		goto g
	}
	I = 20132960
	goto s
bj:
	br = 17063712
	if q == 0 {
		J = br
		goto C
	}
	l = br
	goto g
bi:
	if 49 < uint32(q) {
		l = H
		goto g
	}
	I = 20132640
	goto s
bh:
	if 1 < uint32(q) {
		l = H
		goto g
	}
	I = 20132630
	goto s
m:
	bF = v - b
	goto as
k:
	bw = s + -5
	bx = s + -4
bn:
	by = 4
	bz = bw + by
	av = bx + by
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	bB = -2139062144
	if (16843008-bA|bA)&bB == bB {
		bw = bz
		bx = av
		goto bn
	}
	bC = bz
	aw = av
bo:
	bD = 1
	bE = bC + bD
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c6 != 0 {
		bC = bE
		aw = aw + bD
		goto bo
	}
	v = bE
	goto m
ar:
	K = b + 1
	if K&3 == 0 {
		s = K
		goto k
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c3 == 0 {
		v = K
		goto m
	}
	L = b + 2
	if L&3 == 0 {
		s = L
		goto k
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c4 == 0 {
		v = L
		goto m
	}
	bv = 3
	N = b + bv
	if N&bv == 0 {
		s = N
		goto k
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c5 == 0 {
		v = N
		goto m
	}
	au = b + 4
	if au&3 != 0 {
		v = au
		goto m
	}
	s = au
	goto k
ao:
	w = t >> 16
	bH = 65535
	r = t & bH
	if r != bH {
		goto D
	}
	if 5 < w {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l4+w<<2)))
	if bI != 0 {
		goto bp
	}
	bJ = 16993615
bq:
	az = bJ
	goto v
ap:
	bG = 16999574
	goto aq
D:
	O = 17063712
	switch w + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
		n = O
	case 3:
		goto bt
	case 4:
		goto bu
	}
h:
	az = n
	goto v
bp:
	bJ = bI + 8
	goto bq
E:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c9 == 0 {
		n = Q
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(l4+w<<2)))
	db = Fn12542(m, Q, da)
	a = m.M
	n = db
	goto h
t:
	if r == 0 {
		ay = P
		goto bv
	}
	ax = P
	bL = r
bw:
	c8 = Fn12685(m, ax)
	a = m.M
	bM = ax + c8 + 1
	bN = bL + -1
	if bN != 0 {
		ax = bM
		bL = bN
		goto bw
	}
	ay = bM
bv:
	if w == 1 {
		n = ay
		goto h
	}
	Q = ay
	goto E
bu:
	if 3 < uint32(r) {
		n = O
		goto h
	}
	P = 20132960
	goto t
bt:
	bK = 17063712
	if r == 0 {
		Q = bK
		goto E
	}
	n = bK
	goto h
bs:
	if 49 < uint32(r) {
		n = O
		goto h
	}
	P = 20132640
	goto t
br:
	if 1 < uint32(r) {
		n = O
		goto h
	}
	P = 20132630
	goto t
am:
	bP = l0
	goto an
}
func Fn12530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, b, J, i, c, v, K, L, o, al, w, x, y, N, g, am int32
	var O, an, e, ao, ap, aq, ar, z, h, P, A, Q, j, as, R, S int32
	var k, at, T, au, av, aw, U, B, C, D, E, F, V, W, l, d int32
	var G, X, ax, p, ay, az, Y, Z, f, s, aa, ab, ac, H, n, t int32
	var q, ad, r, ae, u, I, af, ag, ah, ai, aA, aj int32
	var aB int64
	ak = m.G0
	b = ak - 128
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	aj = 0
g:
	m.G0 = b + 128
	return aj
f:
	J = l1 + -1
	i = l2
	c = 0
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == 37 {
		goto i
	}
	if v == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(v)
	ae = i
	u = c + 1
k:
	if uint32(u) < uint32(l1) {
		i = ae + 1
		c = u
		goto h
	}
	I = u
	af = l1 + -1
l:
	if I == l1 {
		goto m
	}
	ag = I
n:
	ah = 0
	ai = ag
o:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+ai))) = uint8(aA)
	aj = ah
	goto g
j:
	ah = c
	ai = c
	goto o
i:
	K = 0
	L = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch o + -45 {
	case 0, 3:
		goto p
	case 1, 2:
		w = o
		x = K
		y = L
		goto c
	default:
	}
	if o != 95 {
		w = o
		x = K
		y = L
		goto c
	}
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	w = al
	x = o
	y = 2
c:
	N = w & 255
	g = i + y + base.B2i32(N == 43)
	am = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32(am+-48) {
		goto q
	}
	O = b + 12
	an = m.G0
	e = an - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Fn12665(m, e, 0)
	a = m.M
	aB = Fn12667(m, e, 10, 1, 4294967295)
	a = m.M
	if O == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(O))) = g + (ao - ap) + aq
r:
	m.G0 = e + 128
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = base.I32_wrap_i64(aB)
	h = ar
s:
	P = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = A + -67
	if 22 < uint32(Q) {
		j = P
		goto a
	}
	if int32(1)<<(uint(Q)%32)&4194329 == 0 {
		j = P
		goto a
	}
	if z != 0 {
		j = z
		goto a
	}
	j = base.B2i32(h != g)
a:
	switch A + -69 {
	case 0, 10:
		goto t
	default:
		R = h
		S = A
	}
u:
	k = Fn12528(m, b+16, b+124, base.I32_extend8_s(S), l3, l4, x)
	a = m.M
	if k == 0 {
		I = c
		af = J
		goto l
	}
	if j != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = c
	t = k
	q = at
b:
	ad = l1 - n
	if uint32(q) < uint32(ad) {
		goto w
	}
	r = ad
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if r == 0 {
		goto y
	}
	base.MemoryCopy(m, l0+n, t, r)
y:
	ae = R
	u = r + n
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	z = 0
	h = g
	goto s
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	R = h + 1
	S = as
	goto u
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch T + -43 {
	case 0, 2:
		goto z
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	U = T
	B = k
	C = au
A:
	if U&255 != 48 {
		l = B
		d = C
		goto d
	}
	D = B
	E = C
B:
	F = D + 1
	V = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(V+-48) <= 9 {
		goto C
	}
	l = D
	d = E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	G = 0
D:
	X = G + 1
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l+G))))
	if uint32(ax+-48) < 10 {
		G = X
		goto D
	}
	if uint32(d) < uint32(j) {
		goto E
	}
	p = d
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if -1900 <= ay {
		goto G
	}
	Z = 45
H:
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(Z)
	f = c + 1
	s = p + -1
e:
	if uint32(s) <= uint32(d) {
		n = f
		t = l
		q = d
		goto b
	}
	if uint32(l1) <= uint32(f) {
		n = f
		t = l
		q = d
		goto b
	}
	aa = s + (d ^ -1)
	ab = J - f
	if uint32(aa) < uint32(ab) {
		goto I
	}
	ac = ab
J:
	H = ac + 1
	if H == 0 {
		goto K
	}
	base.MemoryFill(m, l0+f, int32(48), H)
K:
	n = H + f
	t = l
	q = d
	goto b
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	U = aw
	B = k + 1
	C = av + -1
	goto A
L:
	l = F
	d = W
	goto d
C:
	W = E + -1
	if V == 48 {
		D = F
		E = W
		goto B
	}
	goto L
E:
	p = j
	goto F
G:
	if N != 43 {
		f = c
		s = p
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if az == 67 {
		goto M
	}
	Y = 5
N:
	if uint32(d^-1+p+X) < uint32(Y) {
		f = c
		s = p
		goto e
	}
	Z = 43
	goto H
M:
	Y = 3
	goto N
I:
	ac = aa
	goto J
w:
	r = q
	goto x
m:
	ag = af
	goto n
}
