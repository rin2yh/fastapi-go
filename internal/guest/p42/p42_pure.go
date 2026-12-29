//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41"
	"math"
	"unsafe"
)

func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ed, bW, d, ee, ef, eg, eh, ei, aa, bX, bY, bf, bZ, ej, c, i int32
	var b0, ek, el, b1, G, b2, em, en, eo, ep, H, b3, eq, b4, b5, b6 int32
	var e, ab, P, as, Q, b7, R, er, bg, es, et, eu, b8, b9, bh, S int32
	var ca, T, ev, at, bi, ew, ex, ey, cb, cc, bj, b, bk, ez, eA, cd int32
	var au, bl, eB, eC, ce, cf, av, ac, ad, k, ae, l, cg, ch, I, aw int32
	var J, K, ci, cj, ck, cl, cm, cn, co, cp, bm, ax, ay, az, aA, cq int32
	var cr, cs, L, N, aB, aC, aD, aE, aF, af, aG, n, ct, bn, aH, aI int32
	var aJ, aK, aL, cu, cv, cw, cx, cy, cz, x, aM, aN, ag, ah, cA, aO int32
	var cB, eD, cC, eE, cD, eF, eG, eH, eI, bo, cE, aP, aQ, aR, aS, cF int32
	var cG, cH, cI, aT, ai, aj, aU, aV, cJ, eJ, cK, eK, cL, eL, ak, aW int32
	var y, bp, bq, br, bs, cM, aX, aY, aZ, a0, a1, cN, cO, cP, cQ, cR int32
	var cS, j, o, B, al, g, C, cT, eM, cU, U, cV, eN, D, cW, eO int32
	var eP, eQ, eR, eS, eT, eU, a2, cX, cY, eV, V, cZ, eW, E, c0, eX int32
	var eY, eZ, e0, e1, e2, e3, a3, c1, c2, c3, bt, c4, bu, e4, e5, bv int32
	var c5, e6, bw, e7, e8, bx, by, e9, fa, O, c6, c7, fb, c8, c9, fc int32
	var h, a4, a5, W, da, X, fd, bz, fe, ff, fg, db, dc, bA, Y, dd int32
	var Z, fh, a6, bB, fi, fj, fk, de, df, bC, a7, dg, am, bD, dh, bE int32
	var bF, di, fl, dj, dk, dl, bG, dm, p, q, fm, z, dn, fn, do, fo int32
	var fp, fq, fr, fs, ft, dp, dq, a8, dr, an, bH, ds, bI, bJ, dt, fu int32
	var du, dv, dw, bK, dx, r, s, fv, dy, fw, dz, fx, fy, fz, fA, fB int32
	var fC, dA, dB, F, dC, dD, ao, a9, dE, dF, ba, dG, dH, ap, bL, fD int32
	var fE, bM, fF, bN, dI, fG, fH, dJ, dK, bb, dL, dM, bc, dN, dO, bd int32
	var dP, dQ, be, fI, fJ, bO, bP, aq, dR, dS, dT, bQ, bR, fK, dU, dV int32
	var dW, dX, dY, t, u, fL, A, dZ, fM, d0, fN, fO, fP, fQ, fR, fS int32
	var d1, bS, bT, ar, d2, d3, d4, bU, bV, fT, d5, d6, d7, d8, d9, v int32
	var w, fU, ea, fV, eb, fW, fX, fY, fZ, f0, f1, ec, f int32
	ed = m.G0
	bW = 16
	d = ed - bW
	m.G0 = d
	ee = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee+87))))
	if ef&bW != 0 {
		goto G
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn3052(m, 16885718)
	a = m.M
	if aa == eg {
		goto g
	}
	Fn4107(m, ei, eh, aa)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto g
	}
	Fn2144(m, aa)
	a = m.M
g:
	f = 0
a:
	m.G0 = d + 16
	return f
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bf&32 == 0 {
		goto H
	}
	if bf&64 != 0 {
		goto I
	}
	bZ = 28
J:
	c = l0 + bZ
K:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 != 0 {
		goto L
	}
	b0 = 536870910
M:
	if i <= b0 {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	el = Fn1132(m, ek)
	a = m.M
	f = el
	goto a
H:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = ej
	goto K
I:
	bZ = 20
	goto J
N:
	b1 = 2
	G = (i + base.B2i32(l2 == 0)) << (uint(b1) % 32)
	b2 = int32(uint32(bf)>>(uint(b1)%32)) & 7
	if b2 != 1 {
		goto O
	}
	if -1 < G {
		goto P
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, en, 16907759)
	a = m.M
	e = em
h:
	if e == 0 {
		f = 0
		goto a
	}
	if l2 == 0 {
		goto Q
	}
	ab = e + 16
R:
	if 1 <= i {
		goto S
	}
	f = e
	goto a
L:
	b0 = 536870911
	goto M
o:
	if uint32(ar) < uint32(P) {
		goto T
	}
	f = e
	goto a
p:
	if uint32(aq) < uint32(P) {
		goto U
	}
	f = e
	goto a
O:
	b = Fn743(m, G, 0)
	a = m.M
	if b != 0 {
		goto V
	}
	f = 0
	goto a
P:
	if G == 0 {
		e = 20268832
		goto h
	}
	if !(uint32(G) < 2147483631) {
		eo = 0
		ep = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ep, 16928966)
		a = m.M
		e = eo
		goto h
	}
	H = Fn2372(m, G+17)
	a = m.M
	if H == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20154224
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < b3 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = b3 + 1
X:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = G
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(H+G+16))) = uint8(eq)
	b5 = H
Y:
	b6 = b5
Z:
	e = b6
	goto h
W:
	b4 = Fn4137(m)
	a = m.M
	if b4 != 0 {
		b5 = b4
		goto Y
	}
	b6 = 0
	goto Z
Q:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 65279
	ab = e + 20
	goto R
S:
	P = c + i
	as = c + i&2147483644
	if 0 < l2 {
		goto aa
	}
	if uint32(c) < uint32(as) {
		goto ab
	}
	bS = ab
	bT = c
	ar = c
	goto o
aa:
	if uint32(c) < uint32(as) {
		goto ac
	}
	bO = ab
	bP = c
	aq = c
	goto p
ab:
	Q = ab
	b7 = c
	R = c
ad:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	bg = 4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	*(*int32)(unsafe.Add(a, uint32(Q+bg))) = es
	et = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = eu
	b8 = b7 + bg
	b9 = Q + 16
	bh = R + bg
	if uint32(bh) < uint32(as) {
		Q = b9
		b7 = b8
		R = bh
		goto ad
	}
	bS = b9
	bT = b8
	ar = bh
	goto o
ac:
	S = ab
	ca = c
	T = c
ae:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	at = 24
	*(*int32)(unsafe.Add(a, uint32(S))) = ev << (uint(at) % 32)
	bi = 4
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	*(*int32)(unsafe.Add(a, uint32(S+bi))) = ew << (uint(at) % 32)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = ex << (uint(at) % 32)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	*(*int32)(unsafe.Add(a, uint32(S+12))) = ey << (uint(at) % 32)
	cb = ca + bi
	cc = S + 16
	bj = T + bi
	if uint32(bj) < uint32(as) {
		S = cc
		ca = cb
		T = bj
		goto ae
	}
	bO = cc
	bP = cb
	aq = bj
	goto p
V:
	bk = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bk == 0 {
		cd = b
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if ez == 0 {
		goto af
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	au = eA
ag:
	if l2 != 0 {
		bl = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 65279
	bl = au + 4
ah:
	if i != 0 {
		goto ai
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+260)))
	eC = Fn744(m, b, eB)
	a = m.M
	f = eC
	goto a
q:
	au = cd
	goto ag
af:
	cd = bk + 16
	goto q
ai:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce
	if i < 1 {
		ap = bl
		goto d
	}
	if l2 == 1 {
		goto aj
	}
	cf = 17001678
ak:
	if l2 == -1 {
		goto al
	}
	av = cf
am:
	ac = c + i<<1
	ad = c + i<<2
	k = bl
	ae = 0
an:
	l = i - ae
	cg = l & -4
	if b2 != 2 {
		goto ao
	}
	ch = 1
	I = c + ae<<(uint(ch)%32)
	aw = I + cg<<(uint(ch)%32)
	if 0 < l2 {
		goto ap
	}
	if uint32(aw) <= uint32(I) {
		ax = k
		ay = I
		goto r
	}
	J = k
	K = I
aq:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(K+6))))
	cj = 55296
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(K+2))))
	cm = -10240
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(K+4))))
	if uint32((ci^cj)&((ck^cj)&(cl^cm)&(cn^cm))) < 2048 {
		ax = J
		ay = K
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	*(*int32)(unsafe.Add(a, uint32(J+12))) = ci
	co = 8
	*(*int32)(unsafe.Add(a, uint32(J+co))) = cn
	*(*int32)(unsafe.Add(a, uint32(J+4))) = cl
	cp = J + 16
	bm = K + co
	if uint32(bm) < uint32(aw) {
		J = cp
		K = bm
		goto aq
	}
	ax = cp
	ay = bm
r:
	if uint32(ac) <= uint32(ay) {
		j = ax
		o = l
		goto b
	}
	az = ax
	aA = ay
ar:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if cq&63488 == 55296 {
		cx = az
		cy = aA
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	cr = az + 4
	cs = aA + 2
	if uint32(cs) < uint32(ac) {
		az = cr
		aA = cs
		goto ar
	}
	j = cr
	o = l
b:
	B = o + ae
	if B == i {
		ao = j
		goto t
	}
	al = B + 1
	g = Fn3101(m, l1, d+12, av, 16947580, l0, d+8, B, al, d+4)
	a = m.M
	if g == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cT = g + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(eM+84)))
	if cU&134217728 == 0 {
		goto as
	}
	if C&3 == 0 {
		goto at
	}
	U = d + 8
	cV = 16947580
	eN = m.G0
	D = eN - 32
	m.G0 = D
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if cW != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D+16))) = cV
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = al
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	eP = Fn867(m, eO, 16835663, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = eP
e:
	m.G0 = D + 32
av:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 0 {
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(dI+87))))
	if fG&64 == 0 {
		goto aw
	}
	Fn4111(m, dI, bN)
	a = m.M
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dL {
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dM
	if dM != 0 {
		goto k
	}
	Fn2144(m, bb)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dN {
		goto l
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO
	if dO != 0 {
		goto l
	}
	Fn2144(m, bc)
	a = m.M
l:
	if b == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bd == 0 {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dQ
	if dQ != 0 {
		goto m
	}
	Fn2144(m, bd)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	if fI != 0 {
		goto ax
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7]))) = 1
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8]))) = b
ay:
	f = 0
	goto a
d:
	bL = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bL == 0 {
		bM = b
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if fD == 0 {
		goto az
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bL+20)))
	bM = fE
v:
	fF = Fn744(m, b, ap-bM)
	a = m.M
	f = fF
	goto a
aj:
	cf = 16936882
	goto ak
al:
	av = 16928623
	goto am
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9 == 0 {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dE {
		goto n
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dF
	if dF != 0 {
		goto n
	}
	Fn2144(m, a9)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba == 0 {
		ap = ao
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dG {
		ap = ao
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dH
	if dH != 0 {
		ap = ao
		goto d
	}
	Fn2144(m, ba)
	a = m.M
	ap = ao
	goto d
ao:
	cz = 2
	x = c + ae<<(uint(cz)%32)
	aM = x + cg<<(uint(cz)%32)
	if 0 < l2 {
		goto aB
	}
	if uint32(x) < uint32(aM) {
		goto aC
	}
	aP = x
	aQ = k
w:
	if uint32(aP) < uint32(ad) {
		goto aD
	}
	j = aQ
	o = l
	goto b
s:
	j = cx
	o = l + ((ac-(cy+2))>>1 ^ -1)
	goto b
ap:
	if uint32(aw) <= uint32(I) {
		aH = k
		aI = I
		goto x
	}
	L = k
	N = I
aE:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(N+2))))
	aC = 55296
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(N+4))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(N+6))))
	if uint32((aB^aC)&(aD^aC)&(aE^aC)&(aF^aC)) < 2048 {
		aH = L
		aI = N
		goto x
	}
	af = 16
	aG = -16711936
	n = 8
	*(*int32)(unsafe.Add(a, uint32(L+12))) = int32(uint32((aF|base.I32_rotr(aF, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aF, n)
	*(*int32)(unsafe.Add(a, uint32(L+n))) = int32(uint32((aE|base.I32_rotr(aE, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aE, n)
	*(*int32)(unsafe.Add(a, uint32(L+4))) = int32(uint32((aB|base.I32_rotr(aB, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aB, n)
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(uint32((aD|base.I32_rotr(aD, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aD, n)
	ct = L + af
	bn = N + n
	if uint32(bn) < uint32(aw) {
		L = ct
		N = bn
		goto aE
	}
	aH = ct
	aI = bn
x:
	if uint32(ac) <= uint32(aI) {
		j = aH
		o = l
		goto b
	}
	aJ = aH
	aK = aI
aF:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if aL&63488 == 55296 {
		cx = aJ
		cy = aK
		goto s
	}
	cu = 8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(uint32((aL|base.I32_rotr(aL, int32(16)))&-16711936)>>(uint(cu)%32)) ^ base.I32_rotr(aL, cu)
	cv = aJ + 4
	cw = aK + 2
	if uint32(cw) < uint32(ac) {
		aJ = cv
		aK = cw
		goto aF
	}
	j = cv
	o = l
	goto b
y:
	j = cR
	o = l + ((ad-cS)>>2 ^ -1)
	goto b
aG:
	cR = aS
	cS = aR + 4
	goto y
aB:
	if uint32(x) < uint32(aM) {
		goto aH
	}
	aX = x
	aY = k
z:
	if uint32(aX) < uint32(ad) {
		goto aI
	}
	j = aY
	o = l
	goto b
aC:
	aN = 0
aJ:
	ag = k + aN
	ah = x + aN
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	aO = 55296
	cB = ah + 4
	eD = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = ah + 8
	eE = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = ah + 12
	eF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if (cA&63488^aO)&(eD^aO)&(eE^aO)&(eF^aO) == 0 {
		aP = ah
		aQ = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA
	eG = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = eI
	bo = aN + 16
	cE = x + bo
	if uint32(cE) < uint32(aM) {
		aN = bo
		goto aJ
	}
	aP = cE
	aQ = k + bo
	goto w
aD:
	aR = aP
	aS = aQ
aK:
	cF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cF&-2048 == 55296 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF
	cG = 4
	cH = aS + cG
	cI = aR + cG
	if uint32(cI) < uint32(ad) {
		aR = cI
		aS = cH
		goto aK
	}
	j = cH
	o = l
	goto b
aH:
	aT = 0
aL:
	ai = k + aT
	aj = x + aT
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aV = 55296
	cJ = aj + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = aj + 8
	eK = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = aj + 12
	eL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if (aU&63488^aV)&(eJ^aV)&(eK^aV)&(eL^aV) == 0 {
		aX = aj
		aY = ai
		goto z
	}
	ak = 16
	aW = -16711936
	y = 8
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(uint32((aU^base.I32_rotr(aU, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(aU, y)
	bp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = int32(uint32((bp^base.I32_rotr(bp, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(bp, y)
	bq = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(ai+y))) = int32(uint32((bq^base.I32_rotr(bq, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(bq, y)
	br = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = int32(uint32((br^base.I32_rotr(br, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(br, y)
	bs = aT + ak
	cM = x + bs
	if uint32(cM) < uint32(aM) {
		aT = bs
		goto aL
	}
	aX = cM
	aY = k + bs
	goto z
aI:
	aZ = aX
	a0 = aY
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a1&-2048 == 55296 {
		goto aN
	}
	cN = 8
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(uint32((a1^base.I32_rotr(a1, int32(16)))&-16711936)>>(uint(cN)%32)) ^ base.I32_rotr(a1, cN)
	cO = 4
	cP = a0 + cO
	cQ = aZ + cO
	if uint32(cQ) < uint32(ad) {
		aZ = cQ
		a0 = cP
		goto aM
	}
	j = cP
	o = l
	goto b
aN:
	cR = a0
	cS = aZ + 4
	goto y
t:
	goto aA
A:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = B - bt + c3
	if c4 < 1 {
		O = j
		c6 = cU
		goto aO
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bu == 0 {
		bv = b
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if e4 == 0 {
		goto aP
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bu+20)))
	bv = e5
B:
	c5 = 0
	e6 = Fn746(m, b, c4<<2)
	a = m.M
	if e6 < c5 {
		by = c5
		goto aQ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bw == 0 {
		bx = b
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if e7 == 0 {
		goto aR
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bw+20)))
	bx = e8
C:
	by = bx + (j - bv)
aQ:
	if by == 0 {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+84)))
	O = by
	c6 = fa
aO:
	c7 = g + 16
	if c6&134217728 == 0 {
		goto aS
	}
	if C == 0 {
		goto aT
	}
	base.MemoryCopy(m, O, c7, C)
aT:
	fb = base.I32_div_s(C, int32(4))
	F = O + fb<<2
c:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto D
	}
	Fn2144(m, g)
	a = m.M
D:
	if bt < i {
		k = F
		ae = bt
		goto an
	}
	ao = F
	goto t
at:
	c3 = C >> 2
	goto A
as:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if eV&64 != 0 {
		c3 = C
		goto A
	}
	V = d + 8
	cZ = 16947580
	eW = m.G0
	E = eW - 32
	m.G0 = E
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if c0 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = al
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	eY = Fn867(m, eX, 16835663, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = eY
f:
	m.G0 = E + 32
	goto av
au:
	eQ = Fn1120(m, cW, B)
	a = m.M
	if eQ != 0 {
		goto E
	}
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	eS = Fn1124(m, eR, al)
	a = m.M
	if eS != 0 {
		goto E
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	eU = Fn1127(m, eT, cV)
	a = m.M
	if eU == 0 {
		goto e
	}
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cX {
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cY
	if cY != 0 {
		goto e
	}
	Fn2144(m, a2)
	a = m.M
	goto e
aU:
	eZ = Fn1120(m, c0, B)
	a = m.M
	if eZ != 0 {
		goto F
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(V)))
	e1 = Fn1124(m, e0, al)
	a = m.M
	if e1 != 0 {
		goto F
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(V)))
	e3 = Fn1127(m, e2, cZ)
	a = m.M
	if e3 == 0 {
		goto f
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = c2
	if c2 != 0 {
		goto f
	}
	Fn2144(m, a3)
	a = m.M
	goto f
aP:
	bv = bu + 16
	goto B
aR:
	bx = bw + 16
	goto C
aS:
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8&32 == 0 {
		goto aV
	}
	if c8&64 != 0 {
		goto aW
	}
	c9 = 28
aX:
	h = g + c9
aY:
	a4 = h + C
	a5 = h + C&-4
	if 0 < l2 {
		goto aZ
	}
	if uint32(h) < uint32(a5) {
		goto a0
	}
	a8 = O
	dr = h
	an = h
a1:
	if uint32(a4) <= uint32(an) {
		F = a8
		goto c
	}
	bH = a4 - dr
	ds = bH & 7
	if ds != 0 {
		goto a2
	}
	bK = a8
	dx = an
a3:
	if uint32(bH+-1) < 7 {
		F = bK
		goto c
	}
	r = bK
	s = dx
a4:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	dy = 4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*int32)(unsafe.Add(a, uint32(r+dy))) = fw
	dz = 8
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	*(*int32)(unsafe.Add(a, uint32(r+dz))) = fx
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(s+dy))))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*int32)(unsafe.Add(a, uint32(r+20))) = fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	*(*int32)(unsafe.Add(a, uint32(r+24))) = fB
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*int32)(unsafe.Add(a, uint32(r+28))) = fC
	dA = r + 32
	dB = s + dz
	if dB != an+bH {
		r = dA
		s = dB
		goto a4
	}
	F = dA
	goto c
aV:
	fc = *(*int32)(unsafe.Add(a, uint32(g+28)))
	h = fc
	goto aY
aW:
	c9 = 20
	goto aX
aZ:
	if uint32(h) < uint32(a5) {
		goto a5
	}
	a7 = O
	dg = h
	am = h
a6:
	if uint32(a4) <= uint32(am) {
		F = a7
		goto c
	}
	bD = a4 - dg
	dh = bD & 7
	if dh != 0 {
		goto a7
	}
	bG = a7
	dm = am
a8:
	if uint32(bD+-1) < 7 {
		F = bG
		goto c
	}
	p = bG
	q = dm
a9:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = 24
	*(*int32)(unsafe.Add(a, uint32(p))) = fm << (uint(z) % 32)
	dn = 4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*int32)(unsafe.Add(a, uint32(p+dn))) = fn << (uint(z) % 32)
	do = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(p+do))) = fo << (uint(z) % 32)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = fp << (uint(z) % 32)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(q+dn))))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = fq << (uint(z) % 32)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*int32)(unsafe.Add(a, uint32(p+20))) = fr << (uint(z) % 32)
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	*(*int32)(unsafe.Add(a, uint32(p+z))) = fs << (uint(z) % 32)
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*int32)(unsafe.Add(a, uint32(p+28))) = ft << (uint(z) % 32)
	dp = p + 32
	dq = q + do
	if dq != am+bD {
		p = dp
		q = dq
		goto a9
	}
	F = dp
	goto c
a0:
	W = O
	da = h
	X = h
ba:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	bz = 4
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	*(*int32)(unsafe.Add(a, uint32(W+bz))) = fe
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	*(*int32)(unsafe.Add(a, uint32(W+12))) = fg
	db = da + bz
	dc = W + 16
	bA = X + bz
	if uint32(bA) < uint32(a5) {
		W = dc
		da = db
		X = bA
		goto ba
	}
	a8 = dc
	dr = db
	an = bA
	goto a1
a5:
	Y = O
	dd = h
	Z = h
bb:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a6 = 24
	*(*int32)(unsafe.Add(a, uint32(Y))) = fh << (uint(a6) % 32)
	bB = 4
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	*(*int32)(unsafe.Add(a, uint32(Y+bB))) = fi << (uint(a6) % 32)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = fj << (uint(a6) % 32)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Z+3))))
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fk << (uint(a6) % 32)
	de = dd + bB
	df = Y + 16
	bC = Z + bB
	if uint32(bC) < uint32(a5) {
		Y = df
		dd = de
		Z = bC
		goto bb
	}
	a7 = df
	dg = de
	am = bC
	goto a6
a7:
	bE = a7
	bF = am
	di = dh
bc:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*int32)(unsafe.Add(a, uint32(bE))) = fl << 24
	dj = bE + 4
	dk = bF + 1
	dl = di + -1
	if dl != 0 {
		bE = dj
		bF = dk
		di = dl
		goto bc
	}
	bG = dj
	dm = dk
	goto a8
a2:
	bI = a8
	bJ = an
	dt = ds
bd:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fu
	du = bI + 4
	dv = bJ + 1
	dw = dt + -1
	if dw != 0 {
		bI = du
		bJ = dv
		dt = dw
		goto bd
	}
	bK = du
	dx = dv
	goto a3
az:
	bM = bL + 16
	goto v
aw:
	fH = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fH, 16935915)
	a = m.M
	goto j
u:
	goto ay
ax:
	Fn2365(m, b)
	a = m.M
	goto u
U:
	dR = P - bP
	dS = dR & 7
	if dS != 0 {
		goto be
	}
	dX = bO
	dY = aq
bf:
	if uint32(bP-P) <= 4294967288 {
		goto bg
	}
	f = e
	goto a
be:
	dT = dS
	bQ = bO
	bR = aq
bh:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fK << 24
	dU = bQ + 4
	dV = bR + 1
	dW = dT + -1
	if dW != 0 {
		dT = dW
		bQ = dU
		bR = dV
		goto bh
	}
	dX = dU
	dY = dV
	goto bf
bg:
	t = dX
	u = dY
bi:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	A = 24
	*(*int32)(unsafe.Add(a, uint32(t))) = fL << (uint(A) % 32)
	dZ = 4
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*int32)(unsafe.Add(a, uint32(t+dZ))) = fM << (uint(A) % 32)
	d0 = 8
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	*(*int32)(unsafe.Add(a, uint32(t+d0))) = fN << (uint(A) % 32)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = fO << (uint(A) % 32)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(u+dZ))))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = fP << (uint(A) % 32)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = fQ << (uint(A) % 32)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(u+6))))
	*(*int32)(unsafe.Add(a, uint32(t+A))) = fR << (uint(A) % 32)
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*int32)(unsafe.Add(a, uint32(t+28))) = fS << (uint(A) % 32)
	d1 = u + d0
	if d1 != aq+dR {
		t = t + 32
		u = d1
		goto bi
	}
	f = e
	goto a
T:
	d2 = P - bT
	d3 = d2 & 7
	if d3 != 0 {
		goto bj
	}
	d8 = bS
	d9 = ar
bk:
	if uint32(bT-P) <= 4294967288 {
		goto bl
	}
	f = e
	goto a
bj:
	d4 = d3
	bU = bS
	bV = ar
bm:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fT
	d5 = bU + 4
	d6 = bV + 1
	d7 = d4 + -1
	if d7 != 0 {
		d4 = d7
		bU = d5
		bV = d6
		goto bm
	}
	d8 = d5
	d9 = d6
	goto bk
bl:
	v = d8
	w = d9
bn:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	ea = 4
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	*(*int32)(unsafe.Add(a, uint32(v+ea))) = fV
	eb = 8
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+eb))) = fW
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(w+ea))))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = fY
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*int32)(unsafe.Add(a, uint32(v+20))) = fZ
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+24))) = f0
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*int32)(unsafe.Add(a, uint32(v+28))) = f1
	ec = w + eb
	if ec != ar+d2 {
		v = v + 32
		w = ec
		goto bn
	}
	f = e
	goto a
}
func Fn3109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bL, dy, b, y, ae, X, aS, aT, aw, g, ax, dz, aU, dA, bM, dB int32
	var dC, af, F, aV, ay, aW, aX, bN, bO, aY, bP, ag, O, aZ, a0, bQ int32
	var bR, bS, bT, a1, ah, G, a2, az, ai, bU, bV, bW, bX, aj, P, a3 int32
	var a4, bY, bZ, j, e, B, a5, b0, b1, b2, b3, b4, a6, b5, a7, aA int32
	var b6, a8, a9, b7, dD, ba, aB, b8, b9, ca, aC, cb, k, l, n, cc int32
	var cd, dE, ce, bb, ak, H, cf, cg, Q, al, am, bc, bd, ch, ci, cj int32
	var ck, an, R, cl, cm, be, cn, co, h, c, z, cp, cq, aD, cr, bf int32
	var aE, cs, bg, ct, cu, dF, cv, bh, aF, cw, cx, cy, ao, Y, r, s int32
	var t, cz, dG, ap, I, cA, cB, S, aq, ar, dH, cC, dI, cD, dJ, bi int32
	var dK, cE, cF, as, T, cG, cH, bj, cI, cJ, i, d, A, cK, dL, cL int32
	var cM, bk, cN, bl, aG, cO, dM, bm, cP, cQ, dN, cR, bn, aH, cS, cT int32
	var aI, at, u, v, w, x, C, f, bo, cU, cV, bp, cW, bq, aJ, cX int32
	var br, bs, cY, dO, bt, aK, cZ, c0, o, p, q, D, au, c1, bu, c2 int32
	var aL, dP, dQ, dR, c3, c4, bv, dS, dT, c5, dU, dV, Z, bw, dW, dX int32
	var bx, dY, c6, c7, by, bz, av, J, bA, K, c8, dZ, d0, d1, d2, d3 int32
	var d4, d5, c9, bB, aa, ab, da, d6, d7, db, d8, d9, ac, bC, ea, eb int32
	var ec, ed, bD, dc, ee, ef, eg, eh, ad, dd, bE, de, df, bF, ei, ej int32
	var bG, dg, dh, di, dj, ek, L, aM, el, em, en, eo, E, N, dk, aN int32
	var dl, bH, ep, U, aO, dm, dn, bI, aP, do, dp, bJ, aQ, dq, dr, ds int32
	var aR, dt, bK, du, dv, dw, dx, V, W int32
	bL = 0
	dy = m.G0
	b = dy - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if uint32(l3) <= uint32(l2) {
		aN = l2
		goto k
	}
	y = l0 + 20
	ae = l0 + 8
	X = l0 + 4
	aS = l0 + 12
	aT = l0 + 16
	aw = l2
	g = l3
	ax = l4
Q:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch dz + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	cc = b + 24
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = cd + dE<<2
	bb = *(*int32)(unsafe.Add(a, uint32(cc)))
	if uint32(bb) < uint32(g) {
		goto T
	}
	r = ce
	s = bb
	t = 0
c:
	*(*int32)(unsafe.Add(a, uint32(cc))) = s
	*(*int32)(unsafe.Add(a, uint32(y))) = (r - cd) >> 2
	D = t
l:
	switch D {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3, 4:
		goto g
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(dS) < uint32(D) {
		goto X
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aT)))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < dT-c5 {
		Z = c5
		goto Y
	}
X:
	dU = Fn2996(m, l0, 1, D)
	a = m.M
	if dU < 0 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = dV
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	dW = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch dW + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+Z<<2))) = D
	bx = Z
G:
	*(*int32)(unsafe.Add(a, uint32(y))) = bx + 1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = dY
	N = ax
e:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(E) < uint32(dk) {
		aw = E
		g = dk
		ax = N
		goto Q
	}
	aN = E
k:
	if l6 == 0 {
		U = b
		goto ab
	}
	dl = aN
	bH = b
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	*(*int32)(unsafe.Add(a, uint32(l6))) = dl - ep
	U = bH
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aO == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dn
	if dn != 0 {
		goto m
	}
	Fn2144(m, aO)
	a = m.M
m:
	bI = 0
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aP == bI {
		V = bI
		W = U
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < do {
		V = bI
		W = U
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dp
	bJ = 0
	if dp == bJ {
		dv = aP
		dw = bJ
		dx = U
		goto H
	}
	V = bJ
	W = U
f:
	m.G0 = W + 32
	return V
H:
	Fn2144(m, dv)
	a = m.M
	V = dw
	W = dx
	goto f
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dr
	if dr != 0 {
		goto n
	}
	Fn2144(m, aQ)
	a = m.M
n:
	ds = -1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aR == 0 {
		V = ds
		W = b
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		V = ds
		W = b
		goto f
	}
	bK = -1
	du = dt + bK
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		V = bK
		W = b
		goto f
	}
	dv = aR
	dw = bK
	dx = b
	goto H
a:
	*(*int32)(unsafe.Add(a, uint32(y))) = o - aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	D = q
	goto l
I:
	bo = C & 255
	if 4294967263 < uint32(C) {
		goto ad
	}
	if 4294967234 <= uint32(C) {
		goto ae
	}
	o = x
	p = f
	q = 1
	goto a
S:
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = cz + dG<<1
	I = aw
af:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	cB = cA & 255
	if 0 <= cA {
		goto ag
	}
	i = ap
	d = I
	A = cB
ah:
	if 223 < uint32(A) {
		goto ai
	}
	if 194 <= uint32(A) {
		goto aj
	}
	u = i
	v = d
	w = 1
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = (u - cz) >> 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	D = w
	goto l
R:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	bM = aU + dA
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+16))))
	if dC&64 == 0 {
		goto ak
	}
	af = bM
	F = aw
al:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if 0 <= aV {
		goto am
	}
	x = af
	C = aV
	f = F
	goto I
ak:
	ah = bM
	G = aw
an:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if 0 <= a2 {
		goto ao
	}
	j = ah
	e = G
	B = a2
ap:
	a5 = B & 255
	if 4294967263 < uint32(B) {
		goto aq
	}
	if 4294967234 <= uint32(B) {
		goto ar
	}
	k = j
	l = e
	n = 1
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = k - aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	D = n
	goto l
as:
	o = bT
	p = a1
	q = 0
	goto a
am:
	if F&3 == 0 {
		goto at
	}
	a0 = af
	bQ = aV
	bR = F
au:
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bQ)
	bS = 1
	bT = a0 + bS
	a1 = bR + bS
	if uint32(a1) < uint32(g) {
		af = bT
		F = a1
		goto al
	}
	goto as
at:
	if uint32(F+4) <= uint32(g) {
		goto av
	}
	ag = af
	O = F
J:
	if O != g {
		goto aw
	}
	o = ag
	p = O
	q = 0
	goto a
av:
	ay = af
	aW = F
	aX = F
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bN&-2139062144 == 0 {
		goto ay
	}
	ag = ay
	O = aX
	goto J
az:
	ag = bP
	O = aY
	goto J
ay:
	bO = 4
	aY = aW + bO
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN
	bP = ay + bO
	if uint32(aW+8) <= uint32(g) {
		ay = bP
		aW = aY
		aX = aY
		goto ax
	}
	goto az
aw:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if aZ < 0 {
		x = ag
		C = aZ
		f = O
		goto I
	}
	a0 = ag
	bQ = aZ
	bR = O
	goto au
aA:
	k = cb
	l = aC
	n = 0
	goto b
K:
	cb = ca + 1
	if uint32(aC) < uint32(g) {
		ah = cb
		G = aC
		goto an
	}
	goto aA
ao:
	if G&3 == 0 {
		goto aB
	}
	a4 = ah
	bY = G
	bZ = a2
aC:
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(bZ)
	ca = a4
	aC = bY + 1
	goto K
aB:
	if uint32(G+4) <= uint32(g) {
		goto aD
	}
	aj = ah
	P = G
L:
	if P != g {
		goto aE
	}
	k = aj
	l = P
	n = 0
	goto b
aD:
	az = ah
	ai = G
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU&-2139062144 == 0 {
		goto aG
	}
	aj = az
	P = ai
	goto L
aH:
	aj = bW
	P = bX
	goto L
aG:
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	bV = 4
	bW = az + bV
	bX = ai + bV
	if uint32(ai+8) <= uint32(g) {
		az = bW
		ai = bX
		goto aF
	}
	goto aH
aE:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if a3 < 0 {
		j = aj
		e = P
		B = a3
		goto ap
	}
	a4 = aj
	bY = P
	bZ = a3
	goto aC
aq:
	if 4294967279 < uint32(B) {
		goto aI
	}
	b4 = g - e
	if 2 < b4 {
		goto aJ
	}
	if b4 != 2 {
		goto o
	}
	a6 = 2
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if -65 < b5 {
		k = j
		l = e
		n = a6
		goto b
	}
	if 4294967199 < uint32(b5) {
		goto aK
	}
	if B != -32 {
		goto o
	}
	k = j
	l = e
	n = a6
	goto b
ar:
	if !(2 <= g-e) {
		k = j
		l = e
		n = 0
		goto b
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if !(b0 <= -65) {
		k = j
		l = e
		n = 2
		goto b
	}
	b1 = e + 2
	b2 = a5<<6 + b0&255
	b3 = b2 + -12416
	if !(uint32(b2) <= 12671) {
		k = j
		l = b1
		n = b3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b3)
	ca = j
	aC = b1
	goto K
p:
	k = j
	l = e
	n = 3
	goto b
aI:
	if uint32(B) <= 4294967284 {
		goto aL
	}
	k = j
	l = e
	n = 1
	goto b
aJ:
	a7 = 2
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if -65 < aA {
		k = j
		l = e
		n = a7
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if B != -32 {
		goto aM
	}
	if 4294967200 <= uint32(aA) {
		goto q
	}
	k = j
	l = e
	n = a7
	goto b
o:
	k = j
	l = e
	n = 0
	goto b
aK:
	if B == -19 {
		k = j
		l = e
		n = a6
		goto b
	}
	goto o
q:
	if -65 < base.I32_extend8_s(b6) {
		goto p
	}
	k = j
	l = e + 3
	n = a5<<12 + aA&255<<6 + b6 + -925824
	goto b
aM:
	if B != -19 {
		goto q
	}
	if 4294967199 < uint32(aA) {
		k = j
		l = e
		n = a7
		goto b
	}
	goto q
aL:
	a8 = g - e
	if 3 < a8 {
		goto aN
	}
	a9 = 0
	if a8 < 2 {
		k = j
		l = e
		n = a9
		goto b
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if b7 <= -65 {
		goto aO
	}
	k = j
	l = e
	n = 2
	goto b
aN:
	ba = 2
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if -65 < aB {
		k = j
		l = e
		n = ba
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if B != -16 {
		goto aP
	}
	if 4294967184 <= uint32(aB) {
		goto r
	}
	k = j
	l = e
	n = ba
	goto b
aO:
	if 4294967183 < uint32(b7) {
		goto aQ
	}
	if B == -16 {
		k = j
		l = e
		n = 2
		goto b
	}
aR:
	if a8 != 3 {
		k = j
		l = e
		n = a9
		goto b
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if dD < -64 {
		k = j
		l = e
		n = a9
		goto b
	}
	goto p
aQ:
	if B != -12 {
		goto aR
	}
	k = j
	l = e
	n = 2
	goto b
r:
	if -65 < base.I32_extend8_s(b9) {
		goto p
	}
	if base.I32_extend8_s(b8) <= -65 {
		goto aS
	}
	k = j
	l = e
	n = 4
	goto b
aP:
	if B != -12 {
		goto r
	}
	if 4294967183 < uint32(aB) {
		k = j
		l = e
		n = ba
		goto b
	}
	goto r
aS:
	k = j
	l = e + 4
	n = a5<<18 + aB&255<<12 + b9<<6 + b8 + -63447168
	goto b
T:
	ak = ce
	H = bb
aT:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	cg = cf & 255
	if 0 <= cf {
		goto aU
	}
	h = ak
	c = H
	z = cg
aV:
	if 223 < uint32(z) {
		goto aW
	}
	if 194 <= uint32(z) {
		goto aX
	}
	r = h
	s = c
	t = 1
	goto c
aY:
	r = ao
	s = Y
	t = 0
	goto c
j:
	if uint32(Y) < uint32(g) {
		ak = ao
		H = Y
		goto aT
	}
	goto aY
aU:
	if H&3 == 0 {
		goto aZ
	}
	be = ak
	cn = H
	co = cg
a0:
	*(*int32)(unsafe.Add(a, uint32(be))) = co
	ao = be + 4
	Y = cn + 1
	goto j
aZ:
	if uint32(H+4) <= uint32(g) {
		goto a1
	}
	an = ak
	R = H
M:
	if R != g {
		goto a2
	}
	r = an
	s = R
	t = 0
	goto c
a1:
	Q = ak
	al = H
a3:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am&-2139062144 == 0 {
		goto a4
	}
	an = Q
	R = al
	goto M
a5:
	an = cj
	R = ck
	goto M
a4:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = int32(uint32(am) >> 24)
	bc = 127
	*(*int32)(unsafe.Add(a, uint32(Q))) = am & bc
	bd = 8
	ch = 16
	*(*int32)(unsafe.Add(a, uint32(Q+bd))) = int32(uint32(am)>>(uint(ch)%32)) & bc
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(Q+ci))) = int32(uint32(am)>>(uint(bd)%32)) & bc
	cj = Q + ch
	ck = al + ci
	if uint32(al+bd) <= uint32(g) {
		Q = cj
		al = ck
		goto a3
	}
	goto a5
a2:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cm = cl & 255
	if cl < 0 {
		h = an
		c = R
		z = cm
		goto aV
	}
	be = an
	cn = R
	co = cm
	goto a0
aW:
	if 239 < uint32(z) {
		goto a6
	}
	cq = g - c
	if 2 < cq {
		goto a7
	}
	aD = 2
	if cq != aD {
		goto s
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < cr {
		r = h
		s = c
		t = aD
		goto c
	}
	if 4294967199 < uint32(cr) {
		goto a8
	}
	if z != 224 {
		goto s
	}
	r = h
	s = c
	t = aD
	goto c
aX:
	if !(2 <= g-c) {
		r = h
		s = c
		t = 0
		goto c
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if !(cp <= -65) {
		r = h
		s = c
		t = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z<<6 + cp&255 + -12416
	ao = h + 4
	Y = c + 2
	goto j
a6:
	if uint32(z) <= 244 {
		goto a9
	}
	r = h
	s = c
	t = 1
	goto c
a7:
	bf = 2
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < aE {
		r = h
		s = c
		t = bf
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if z != 224 {
		goto ba
	}
	if 4294967200 <= uint32(aE) {
		goto t
	}
	r = h
	s = c
	t = bf
	goto c
s:
	r = h
	s = c
	t = 0
	goto c
a8:
	if z == 237 {
		r = h
		s = c
		t = aD
		goto c
	}
	goto s
t:
	if base.I32_extend8_s(cs) < -64 {
		goto bb
	}
	r = h
	s = c
	t = 3
	goto c
ba:
	if z != 237 {
		goto t
	}
	if 4294967199 < uint32(aE) {
		r = h
		s = c
		t = bf
		goto c
	}
	goto t
bb:
	*(*int32)(unsafe.Add(a, uint32(h))) = z<<12 + aE&255<<6 + cs + -925824
	ao = h + 4
	Y = c + 3
	goto j
a9:
	bg = g - c
	if 3 < bg {
		goto bc
	}
	ct = 0
	if bg < 2 {
		r = h
		s = c
		t = ct
		goto c
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if cu <= -65 {
		goto bd
	}
	r = h
	s = c
	t = 2
	goto c
bc:
	bh = 2
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < aF {
		r = h
		s = c
		t = bh
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if z != 240 {
		goto be
	}
	if 4294967184 <= uint32(aF) {
		goto u
	}
	r = h
	s = c
	t = bh
	goto c
bd:
	if 4294967183 < uint32(cu) {
		goto bf
	}
	if z == 240 {
		r = h
		s = c
		t = 2
		goto c
	}
bg:
	if bg != 3 {
		r = h
		s = c
		t = ct
		goto c
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if dF < -64 {
		goto bh
	}
	cv = 3
bi:
	r = h
	s = c
	t = cv
	goto c
bf:
	if z != 244 {
		goto bg
	}
	r = h
	s = c
	t = 2
	goto c
bh:
	cv = 0
	goto bi
u:
	if base.I32_extend8_s(cx) <= -65 {
		goto bj
	}
	r = h
	s = c
	t = 3
	goto c
be:
	if z != 244 {
		goto u
	}
	if 4294967183 < uint32(aF) {
		r = h
		s = c
		t = bh
		goto c
	}
	goto u
bj:
	if !(base.I32_extend8_s(cw) <= -65) {
		r = h
		s = c
		t = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z<<18 + aF&255<<12 + cx<<6 + cw + -63447168
	cy = 4
	ao = h + cy
	Y = c + cy
	goto j
bk:
	u = aI
	v = at
	w = 0
	goto d
v:
	if uint32(at) < uint32(g) {
		ap = aI
		I = at
		goto af
	}
	goto bk
ag:
	if I&3 == 0 {
		goto bl
	}
	bj = ap
	cI = I
	cJ = cB
bm:
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(cJ)
	aI = bj + 2
	at = cI + 1
	goto v
bl:
	if uint32(I+4) <= uint32(g) {
		goto bn
	}
	as = ap
	T = I
N:
	if T != g {
		goto bo
	}
	u = as
	v = T
	w = 0
	goto d
bn:
	S = ap
	aq = I
bp:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar&-2139062144 == 0 {
		goto bq
	}
	as = S
	T = aq
	goto N
br:
	as = cE
	T = cF
	goto N
bq:
	dH = int32(uint32(ar) >> 24)
	*(*uint16)(unsafe.Add(a, uint32(S+6))) = uint16(dH)
	cC = 127
	dI = ar & cC
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(dI)
	cD = 4
	dJ = int32(uint32(ar)>>16) & cC
	*(*uint16)(unsafe.Add(a, uint32(S+cD))) = uint16(dJ)
	bi = 8
	dK = int32(uint32(ar&65280) >> (uint(bi) % 32))
	*(*uint16)(unsafe.Add(a, uint32(S+2))) = uint16(dK)
	cE = S + bi
	cF = aq + cD
	if uint32(aq+bi) <= uint32(g) {
		S = cE
		aq = cF
		goto bp
	}
	goto br
bo:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cH = cG & 255
	if cG < 0 {
		i = as
		d = T
		A = cH
		goto ah
	}
	bj = as
	cI = T
	cJ = cH
	goto bm
ai:
	if 239 < uint32(A) {
		goto bs
	}
	cM = g - d
	if 2 < cM {
		goto bt
	}
	if cM != 2 {
		goto w
	}
	bk = 2
	cN = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < cN {
		u = i
		v = d
		w = bk
		goto d
	}
	if 4294967199 < uint32(cN) {
		goto bu
	}
	if A != 224 {
		goto w
	}
	u = i
	v = d
	w = bk
	goto d
aj:
	if !(2 <= g-d) {
		u = i
		v = d
		w = 0
		goto d
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if !(cK <= -65) {
		u = i
		v = d
		w = 2
		goto d
	}
	dL = A<<6 + cK&255 + -12416
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dL)
	cL = 2
	aI = i + cL
	at = d + cL
	goto v
bs:
	if uint32(A) <= 244 {
		goto bv
	}
	u = i
	v = d
	w = 1
	goto d
bt:
	bl = 2
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < aG {
		u = i
		v = d
		w = bl
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if A != 224 {
		goto bw
	}
	if 4294967200 <= uint32(aG) {
		goto x
	}
	u = i
	v = d
	w = bl
	goto d
w:
	u = i
	v = d
	w = 0
	goto d
bu:
	if A == 237 {
		u = i
		v = d
		w = bk
		goto d
	}
	goto w
x:
	if base.I32_extend8_s(cO) < -64 {
		goto bx
	}
	u = i
	v = d
	w = 3
	goto d
bw:
	if A != 237 {
		goto x
	}
	if 4294967199 < uint32(aG) {
		u = i
		v = d
		w = bl
		goto d
	}
	goto x
bx:
	dM = aG&255<<6 + A<<12 + cO + -8320
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dM)
	aI = i + 2
	at = d + 3
	goto v
bv:
	bm = g - d
	if 3 < bm {
		goto by
	}
	cP = 0
	if bm < 2 {
		u = i
		v = d
		w = cP
		goto d
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if cQ <= -65 {
		goto bz
	}
	u = i
	v = d
	w = 2
	goto d
by:
	bn = 2
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < aH {
		u = i
		v = d
		w = bn
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if A != 240 {
		goto bA
	}
	if 4294967184 <= uint32(aH) {
		goto y
	}
	u = i
	v = d
	w = bn
	goto d
bz:
	if 4294967183 < uint32(cQ) {
		goto bB
	}
	if A == 240 {
		u = i
		v = d
		w = 2
		goto d
	}
bC:
	if bm != 3 {
		u = i
		v = d
		w = cP
		goto d
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if dN < -64 {
		goto bD
	}
	cR = 3
bE:
	u = i
	v = d
	w = cR
	goto d
bB:
	if A != 244 {
		goto bC
	}
	u = i
	v = d
	w = 2
	goto d
bD:
	cR = 0
	goto bE
y:
	if base.I32_extend8_s(cT) <= -65 {
		goto bF
	}
	u = i
	v = d
	w = 3
	goto d
bA:
	if A != 244 {
		goto y
	}
	if 4294967183 < uint32(aH) {
		u = i
		v = d
		w = bn
		goto d
	}
	goto y
bF:
	if !(base.I32_extend8_s(cS) <= -65) {
		u = i
		v = d
		w = 4
		goto d
	}
	u = i
	v = d + 4
	w = A<<18 + aH&255<<12 + cT<<6 + cS + -63447168
	goto d
ad:
	if 4294967279 < uint32(C) {
		goto bG
	}
	cV = g - f
	if 2 < cV {
		goto bH
	}
	if cV != 2 {
		goto z
	}
	bp = 2
	cW = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < cW {
		o = x
		p = f
		q = bp
		goto a
	}
	if 4294967199 < uint32(cW) {
		goto bI
	}
	if C != -32 {
		goto z
	}
	o = x
	p = f
	q = bp
	goto a
ae:
	if !(2 <= g-f) {
		o = x
		p = f
		q = 0
		goto a
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if !(cU <= -65) {
		o = x
		p = f
		q = 2
		goto a
	}
	o = x
	p = f + 2
	q = bo<<6 + cU&255 + -12416
	goto a
A:
	o = x
	p = f
	q = 3
	goto a
bG:
	if uint32(C) <= 4294967284 {
		goto bJ
	}
	o = x
	p = f
	q = 1
	goto a
bH:
	bq = 2
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < aJ {
		o = x
		p = f
		q = bq
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if C != -32 {
		goto bK
	}
	if 4294967200 <= uint32(aJ) {
		goto B
	}
	o = x
	p = f
	q = bq
	goto a
z:
	o = x
	p = f
	q = 0
	goto a
bI:
	if C == -19 {
		o = x
		p = f
		q = bp
		goto a
	}
	goto z
B:
	if -65 < base.I32_extend8_s(cX) {
		goto A
	}
	o = x
	p = f + 3
	q = bo<<12 + aJ&255<<6 + cX + -925824
	goto a
bK:
	if C != -19 {
		goto B
	}
	if 4294967199 < uint32(aJ) {
		o = x
		p = f
		q = bq
		goto a
	}
	goto B
bJ:
	br = g - f
	if 3 < br {
		goto bL
	}
	bs = 0
	if br < 2 {
		o = x
		p = f
		q = bs
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if cY <= -65 {
		goto bM
	}
	o = x
	p = f
	q = 2
	goto a
bL:
	bt = 2
	aK = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < aK {
		o = x
		p = f
		q = bt
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if C != -16 {
		goto bN
	}
	if 4294967184 <= uint32(aK) {
		goto C
	}
	o = x
	p = f
	q = bt
	goto a
bM:
	if 4294967183 < uint32(cY) {
		goto bO
	}
	if C == -16 {
		o = x
		p = f
		q = 2
		goto a
	}
bP:
	if br != 3 {
		o = x
		p = f
		q = bs
		goto a
	}
	dO = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if dO < -64 {
		o = x
		p = f
		q = bs
		goto a
	}
	goto A
bO:
	if C != -12 {
		goto bP
	}
	o = x
	p = f
	q = 2
	goto a
C:
	if -65 < base.I32_extend8_s(c0) {
		goto A
	}
	if base.I32_extend8_s(cZ) <= -65 {
		goto bQ
	}
	o = x
	p = f
	q = 4
	goto a
bN:
	if C != -12 {
		goto C
	}
	if 4294967183 < uint32(aK) {
		o = x
		p = f
		q = bt
		goto a
	}
	goto C
bQ:
	o = x
	p = f + 4
	q = bo<<18 + aK&255<<12 + c0<<6 + cZ + -63447168
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if ax != 0 {
		ab = ax
		goto bR
	}
	c8 = 1
	if l5 == 0 {
		bB = c8
		goto E
	}
	dZ = Fn12679(m, l5, 16798100)
	a = m.M
	if dZ == 0 {
		bB = c8
		goto E
	}
	d0 = Fn12679(m, l5, 16918738)
	a = m.M
	if d0 != 0 {
		goto bS
	}
	aa = 2
i:
	ab = aa
bR:
	switch ab + -2 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
	}
	ek = Fn3087(m, l5, b+8, 16999566, bA, b+28, b+20, b+16, b+12, b+4, b+24, l0)
	a = m.M
	if ek != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(el) < 127 {
		goto bW
	}
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	en = *(*int32)(unsafe.Add(a, uint32(y)))
	if aM-L <= em-en {
		E = L
		N = ab
		goto e
	}
	if aM != L {
		goto F
	}
	E = L
	N = ab
	goto e
V:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	by = c6 - c7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = c7
	av = c6
	J = by + 1
	bA = 16912504
	K = by
	goto D
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = c3 - c4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	bz = c4
	av = c3
	J = D + bv + -1
	bA = 16912523
	K = bv
	goto D
W:
	if l6 == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dP != 237 {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dQ-aL != 2 {
		goto g
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	if dR&224 == 160 {
		dl = aL
		bH = b
		goto ac
	}
	goto g
U:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l6 != 0 {
		aN = au
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == c1 {
		aN = au
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = au - bu
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	bz = bu
	av = au
	J = c1 - bu
	bA = 16962507
	K = c2
	goto D
aa:
	*(*uint16)(unsafe.Add(a, uint32(bw+Z<<1))) = uint16(D)
	bx = Z
	goto G
Z:
	*(*uint8)(unsafe.Add(a, uint32(bw+Z))) = uint8(D)
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = dX
	goto G
E:
	aa = bB
	goto i
bS:
	d1 = Fn12679(m, l5, 16936858)
	a = m.M
	if d1 == 0 {
		aa = 3
		goto i
	}
	d2 = Fn12679(m, l5, 16916140)
	a = m.M
	if d2 == 0 {
		aa = 4
		goto i
	}
	d3 = Fn12679(m, l5, 16936819)
	a = m.M
	if d3 == 0 {
		aa = 5
		goto i
	}
	d4 = Fn12679(m, l5, 16809078)
	a = m.M
	if d4 == 0 {
		aa = 6
		goto i
	}
	d5 = Fn12679(m, l5, 16936836)
	a = m.M
	if d5 != 0 {
		goto bX
	}
	c9 = 7
bY:
	bB = c9
	goto E
bX:
	c9 = 8
	goto bY
bT:
	ee = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1 < ee {
		goto bZ
	}
	ef = *(*int32)(unsafe.Add(a, _consts[9]))
	eg = Fn2996(m, l0, 0, ef)
	a = m.M
	if eg < 0 {
		goto h
	}
bZ:
	if J <= K {
		goto b0
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = eh
	dd = J - K
	bE = bz + K
b1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	df = de | 56320
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch ei + -1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bF+ad<<2))) = df
	bG = ad
O:
	dg = 1
	dh = bG + dg
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	di = dd + -1
	if di != 0 {
		ad = dh
		dd = di
		bE = bE + dg
		goto b1
	}
b0:
	dj = av + (J - K)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	E = dj
	N = 2
	goto e
bU:
	d6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(d6) < 65533 {
		goto b4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < d7-db {
		ac = db
		goto b5
	}
b4:
	d8 = Fn2996(m, l0, 1, 65533)
	a = m.M
	if d8 < 0 {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = d9
b5:
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch ea + -1 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bC+ac<<2))) = 65533
	bD = ac
P:
	*(*int32)(unsafe.Add(a, uint32(y))) = bD + 1
	dc = av + (J - K)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	E = dc
	N = 3
	goto e
bV:
	da = av + (J - K)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = da
	E = da
	N = 4
	goto e
b7:
	ed = 65533
	*(*uint16)(unsafe.Add(a, uint32(bC+ac<<1))) = uint16(ed)
	bD = ac
	goto P
b6:
	eb = 253
	*(*uint8)(unsafe.Add(a, uint32(bC+ac))) = uint8(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = ec
	goto P
b3:
	*(*uint16)(unsafe.Add(a, uint32(bF+ad<<1))) = uint16(df)
	bG = ad
	goto O
b2:
	*(*uint8)(unsafe.Add(a, uint32(bF+ad))) = uint8(de)
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = ej
	goto O
F:
	eo = Fn2996(m, l0, aM-L, 127)
	a = m.M
	if eo < 0 {
		goto h
	}
	E = L
	N = ab
	goto e
bW:
	if aM == L {
		E = L
		N = ab
		goto e
	}
	goto F
	goto F
}
func Fn7670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, da, I, db, a6, aw, a7, a8, a9, ax, ba, dc, bb, ay, x int32
	var bc, P, k, az, aA, Q, dd, bd, y, de, be, bf, bg, bh, aB, bi int32
	var df, bj, bk, bl, bm, bn, dg, aC, ae, dh, aD, J, aE, di, bo, dj int32
	var bp, bq, dk, af, aF, br, dl, bs, bt, bu, z, h, bv, bw, e, l int32
	var r, dm, dn, do, dp, dq, dr, ds, dt, du, bx, dv, dw, dx, by, dy int32
	var dz, bz, s, bA, bB, bC, K, dA, aG, ag, bD, bE, bF, bG, bH, dB int32
	var bI, aH, A, bJ, R, n, aI, aJ, S, dC, bK, B, dD, bL, bM, bN int32
	var bO, bP, aK, bQ, dE, bR, bS, bT, bU, bV, dF, aL, ah, dG, aM, L int32
	var aN, dH, bW, dI, bX, bY, aO, dJ, ai, aP, bZ, dK, b0, b1, b2, C int32
	var i, b3, b4, f, o, t, dL, dM, dN, dO, dP, dQ, dR, dS, dT, b5 int32
	var dU, dV, dW, b6, dX, dY, b7, u, b8, b9, ca, aj, dZ, aQ, ak, cb int32
	var cc, cd, ce, d0, cf, aR, N, cg, T, q, ch, aS, U, d1, ci, D int32
	var d2, cj, ck, cl, cm, cn, co, cp, cq, d3, aT, al, d4, aU, O, aV int32
	var d5, cr, d6, cs, ct, cu, d7, am, aW, cv, d8, cw, cx, cy, E, j int32
	var cz, cA, g, p, v, d9, ea, eb, ec, ed, ee, ef, eg, eh, cB, ei int32
	var ej, ek, cC, el, em, cD, w, cE, cF, cG, cH, en, aX, an, eo, F int32
	var ao, ep, eq, cI, cJ, cK, cL, cM, cN, cO, er, ap, aY, cP, V, W int32
	var cQ, es, et, X, aZ, cR, eu, a0, aq, ev, G, ar, ew, ex, cS, cT int32
	var cU, cV, cW, cX, cY, ey, as, a1, cZ, Y, Z, c0, ez, eA, aa, a2 int32
	var c1, eB, a3, at, eC, H, au, eD, eE, c2, c3, c4, c5, c6, c7, eF int32
	var av, a4, c8, ab, ac, c9, eG, eH, ad, a5, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	da = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	switch da + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aj = 0
	if uint32(c) < uint32(d) {
		b = aj
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dZ != 14 {
		V = l1
		W = c
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ak == 0 {
		goto T
	}
	if uint32((c-d)>>2) < uint32(ak) {
		b = aj
		goto a
	}
T:
	cb = c + (1-ak)<<2
	if uint32(d) < uint32(cb) {
		goto U
	}
	cc = d
V:
	if 1 < uint32(ak) {
		goto W
	}
	cd = c
X:
	if aQ&1 == 0 {
		goto Y
	}
	ce = l1 + 4
	d0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = 2
	aR = ce + d0<<(uint(cf)%32)
	N = l1 + 28
	cg = aQ & cf
	T = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if q != 1 {
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = aS
	if uint32(c) <= uint32(d) {
		b = aS
		goto a
	}
	if cg == 0 {
		goto aa
	}
	U = d
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if d1 == ch {
		goto ac
	}
	ci = U + 4
	if uint32(ci) < uint32(c) {
		U = ci
		goto ab
	}
	b = aS
a:
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c9 = Fn7663(m, l0, ab, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	if c9 != 0 {
		b = c9
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eG != 6 {
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	switch eH {
	case 0, 2:
		goto ae
	default:
	}
ad:
	if uint32(d) < uint32(ac) {
		goto af
	}
	return 0
j:
	ab = c8
	ac = a9
	goto i
ag:
	c1 = d
ah:
	eB = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = c1
ai:
	at = a3 + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eC == eB&255 {
		goto aj
	}
	if uint32(at) < uint32(c) {
		a3 = at
		goto ai
	}
	b = 0
	goto a
k:
	c8 = bs
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c0 = Fn7664(m, l0, Y, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	if c0 != 0 {
		b = c0
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ez != 6 {
		goto ak
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	switch eA {
	case 0, 2:
		goto al
	default:
	}
ak:
	if uint32(d) < uint32(Z) {
		goto am
	}
	return 0
m:
	Y = cZ
	Z = bG
	goto l
an:
	cR = d
ao:
	eu = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = cR
ap:
	aq = a0 + 2
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if ev == eu&65535 {
		goto aq
	}
	if uint32(aq) < uint32(c) {
		a0 = aq
		goto ap
	}
	b = 0
	goto a
n:
	cZ = b0
	goto m
S:
	K = 0
	if uint32(c) < uint32(d) {
		b = K
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dA != 14 {
		Y = l1
		Z = c
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ag == 0 {
		goto ar
	}
	if uint32((c-d)>>1) < uint32(ag) {
		b = K
		goto a
	}
ar:
	bD = 1
	bE = c + (bD-ag)<<(uint(bD)%32)
	if uint32(d) < uint32(bE) {
		goto as
	}
	bF = d
at:
	if 1 < uint32(ag) {
		goto au
	}
	bG = c
av:
	if aG&1 == 0 {
		goto aw
	}
	bH = l1 + 4
	dB = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = 2
	aH = bH + dB<<(uint(bI)%32)
	A = l1 + 28
	bJ = aG & bI
	R = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if n != 1 {
		goto ax
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 65535 < uint32(aI) {
		b = K
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = aJ
	if uint32(c) <= uint32(d) {
		b = aJ
		goto a
	}
	if bJ == 0 {
		goto ay
	}
	S = d
az:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dC == aI&65535 {
		goto aA
	}
	bK = S + 2
	if uint32(bK) < uint32(c) {
		S = bK
		goto az
	}
	b = aJ
	goto a
R:
	I = 0
	if uint32(c) < uint32(d) {
		b = I
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	if db != 14 {
		ab = l1
		ac = c
		goto i
	}
	a6 = c - d
	aw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(a6) < uint32(aw) {
		b = I
		goto a
	}
	a7 = c - aw + 1
	if uint32(d) < uint32(a7) {
		goto aB
	}
	a8 = d
aC:
	if 1 < uint32(aw) {
		goto aD
	}
	a9 = c
aE:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ax&1 == 0 {
		goto aF
	}
	ba = l1 + 4
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = 2
	ay = ba + dc<<(uint(bb)%32)
	x = l1 + 28
	bc = ax & bb
	P = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if k != 1 {
		goto aG
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 255 < uint32(az) {
		b = I
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = aA
	if uint32(c) <= uint32(d) {
		b = aA
		goto a
	}
	if bc == 0 {
		goto aH
	}
	Q = d
aI:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dd == az&255 {
		goto aJ
	}
	bd = Q + 1
	if bd != c {
		Q = bd
		goto aI
	}
	b = aA
	goto a
aB:
	a8 = a7
	goto aC
aD:
	a9 = a8
	goto aE
aF:
	br = l1 + 4
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = br + dl<<2
	bt = l1 + 20
	if bt == 0 {
		goto k
	}
	if ax&4 == 0 {
		goto k
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = bu
	if uint32(c) <= uint32(d) {
		b = bu
		goto a
	}
	z = d
o:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bv = 1
	bw = bv << (uint(h) % 32)
	e = bt
	l = bv
b:
	r = e + 4
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	switch dm {
	case 0:
		goto aK
	default:
		bz = 0
	case 8:
		goto aL
	case 9:
		goto aM
	case 10:
		goto aN
	case 16:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 42:
		goto aR
	}
aS:
	s = bz
c:
	if s != 0 {
		goto aT
	}
	bA = z + 1
	if uint32(bA) < uint32(c) {
		z = bA
		goto o
	}
	b = 0
	goto a
aG:
	if 2 <= k {
		goto aU
	}
	c8 = ay
	goto j
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + P
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	return 1
aH:
	y = d
p:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if de == az&255 {
		goto aV
	}
	be = y + 1
	if uint32(be) < uint32(c) {
		y = be
		goto p
	}
	b = 0
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + P
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	bf = Fn7663(m, l0, ay+P<<3, 0)
	a = m.M
	if bf != 0 {
		b = bf
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	bg = y + 1
	if uint32(bg) < uint32(c) {
		y = bg
		goto p
	}
	b = 0
	goto a
aU:
	if a6 < k {
		b = I
		goto a
	}
	bh = x + k<<2 + -4
	aB = x
	bi = k
aW:
	df = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 256 <= uint32(df) {
		b = I
		goto a
	}
	bj = bi + -1
	if bj != 0 {
		aB = aB + 4
		bi = bj
		goto aW
	}
	if uint32(c) <= uint32(d) {
		b = I
		goto a
	}
	bk = 1
	bl = bk - k
	bm = P - k + bk
	if bc == 0 {
		goto ag
	}
	bn = d
aX:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = bn
aY:
	ae = aC + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dh == dg&255 {
		goto aZ
	}
	if uint32(ae) < uint32(c) {
		aC = ae
		goto aY
	}
	b = 0
	goto a
aZ:
	aD = 0
	if uint32(c) <= uint32(ae) {
		b = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	J = ae
	aE = 1
a0:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bo = aE << 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(x+bo))))
	if di != dj {
		goto a1
	}
	bp = aE + 1
	if bp == k {
		goto a2
	}
	bq = J + 1
	if uint32(bq) < uint32(c) {
		af = bq
		aF = bp
		goto q
	}
	b = aD
	goto a
a3:
	if uint32(af) < uint32(c) {
		bn = af
		goto aX
	}
	b = aD
	goto a
q:
	if aF != 0 {
		J = af
		aE = aF
		goto a0
	}
	goto a3
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(bh+bo)))
	af = J
	aF = dk
	goto q
a2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + bm
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + bl
	return 1
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	bB = Fn7663(m, l0, bs, 0)
	a = m.M
	if bB != 0 {
		b = bB
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	bC = z + 1
	if uint32(bC) < uint32(c) {
		z = bC
		goto o
	}
	b = 0
	goto a
aK:
	bz = base.B2i32(l == 0)
	goto aS
aN:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 65535 < uint32(h) {
		goto r
	}
	by = 8
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(h)>>8)+by))))
	dz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(dy<<(uint(by)%32)|h&224)>>3)+264)))
	if dz&bw == 0 {
		goto r
	}
	s = l
	goto c
aP:
	e = r
	l = l ^ 1
	goto b
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(h) < uint32(dt) {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(du) < uint32(h) {
		goto s
	}
	s = l
	goto c
aQ:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(h) < uint32(dr) {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(ds) < uint32(h) {
		goto t
	}
	s = l
	goto c
aM:
	if 255 < uint32(h) {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(h)>>5)<<2)))
	if dq&bw == 0 {
		goto u
	}
	s = l
	goto c
aL:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	dp = Fn7682(m, do, h)
	a = m.M
	if dp == 0 {
		goto a4
	}
	s = l
	goto c
aO:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == dn {
		s = l
		goto c
	}
	e = e + 8
	goto b
a4:
	e = e + 8
	goto b
u:
	e = e + 36
	goto b
t:
	e = e + 12
	goto b
s:
	bx = Fn3027(m, h)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bx) < uint32(dv) {
		goto a5
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(dw) < uint32(bx)) {
		s = l
		goto c
	}
a5:
	e = e + 12
	goto b
r:
	e = e + dx<<5 + 264
	goto b
as:
	bF = bE
	goto at
au:
	bG = bF
	goto av
aw:
	bZ = l1 + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bZ + dK<<2
	b1 = l1 + 20
	if b1 == 0 {
		goto n
	}
	if aG&4 == 0 {
		goto n
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = b2
	if uint32(c) <= uint32(d) {
		b = b2
		goto a
	}
	C = d
v:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	b3 = 1
	b4 = b3 << (uint(i) % 32)
	f = b1
	o = b3
d:
	t = f + 4
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	switch dL {
	case 0:
		goto a6
	default:
		b7 = 0
	case 8:
		goto a7
	case 9:
		goto a8
	case 10:
		goto a9
	case 16:
		goto ba
	case 21:
		goto bb
	case 22:
		goto bc
	case 42:
		goto bd
	}
be:
	u = b7
e:
	if u != 0 {
		goto bf
	}
	b8 = C + 2
	if uint32(b8) < uint32(c) {
		C = b8
		goto v
	}
	b = 0
	goto a
ax:
	if 2 <= n {
		goto bg
	}
	cZ = aH
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + R<<(uint(bO)%32)
	return bO
ay:
	B = d
w:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if dD == aI&65535 {
		goto bh
	}
	bL = B + 2
	if uint32(bL) < uint32(c) {
		B = bL
		goto w
	}
	b = 0
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + R<<1
	bM = Fn7664(m, l0, aH+R<<3, 0)
	a = m.M
	if bM != 0 {
		b = bM
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	bN = B + 2
	if uint32(bN) < uint32(c) {
		B = bN
		goto w
	}
	b = 0
	goto a
bg:
	if (c-d)>>1 < n {
		b = K
		goto a
	}
	bP = A + n<<2 + -4
	aK = A
	bQ = n
bi:
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 65536 <= uint32(dE) {
		b = K
		goto a
	}
	bR = bQ + -1
	if bR != 0 {
		aK = aK + 4
		bQ = bR
		goto bi
	}
	if uint32(c) <= uint32(d) {
		b = K
		goto a
	}
	bS = 1
	bT = bS - n
	bU = R - n + bS
	if bJ == 0 {
		goto an
	}
	bV = d
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	aL = bV
bk:
	ah = aL + 2
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if dG == dF&65535 {
		goto bl
	}
	if uint32(ah) < uint32(c) {
		aL = ah
		goto bk
	}
	b = 0
	goto a
bl:
	aM = 0
	if uint32(c) <= uint32(ah) {
		b = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	L = ah
	aN = 1
bm:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bW = aN << 2
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(A+bW))))
	if dH != dI {
		goto bn
	}
	bX = aN + 1
	if bX == n {
		goto bo
	}
	bY = L + 2
	if uint32(bY) < uint32(c) {
		ai = bY
		aP = bX
		goto x
	}
	b = aM
	goto a
bp:
	if uint32(ai) < uint32(c) {
		bV = ai
		goto bj
	}
	b = aM
	goto a
x:
	if aP != 0 {
		L = ai
		aN = aP
		goto bm
	}
	goto bp
bn:
	dJ = *(*int32)(unsafe.Add(a, uint32(bP+bW)))
	ai = L
	aP = dJ
	goto x
bo:
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + bU<<(uint(aO)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + bT<<(uint(aO)%32)
	return aO
bf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	b9 = Fn7664(m, l0, b0, 0)
	a = m.M
	if b9 != 0 {
		b = b9
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	ca = C + 2
	if uint32(ca) < uint32(c) {
		C = ca
		goto v
	}
	b = 0
	goto a
a6:
	b7 = base.B2i32(o == 0)
	goto be
a9:
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 65535 < uint32(i) {
		goto y
	}
	b6 = 8
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(i)>>8)+b6))))
	dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(dX<<(uint(b6)%32)|i&224)>>3)+264)))
	if dY&b4 == 0 {
		goto y
	}
	u = o
	goto e
bb:
	f = t
	o = o ^ 1
	goto d
bd:
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(i) < uint32(dS) {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(dT) < uint32(i) {
		goto z
	}
	u = o
	goto e
bc:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(i) < uint32(dQ) {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(dR) < uint32(i) {
		goto A
	}
	u = o
	goto e
a8:
	if 255 < uint32(i) {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(i)>>5)<<2)))
	if dP&b4 == 0 {
		goto B
	}
	u = o
	goto e
a7:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	dO = Fn7682(m, dN, i)
	a = m.M
	if dO == 0 {
		goto bq
	}
	u = o
	goto e
ba:
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == dM {
		u = o
		goto e
	}
	f = f + 8
	goto d
bq:
	f = f + 8
	goto d
B:
	f = f + 36
	goto d
A:
	f = f + 12
	goto d
z:
	b5 = Fn3027(m, i)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(b5) < uint32(dU) {
		goto br
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(uint32(dV) < uint32(b5)) {
		u = o
		goto e
	}
br:
	f = f + 12
	goto d
y:
	f = f + dW<<5 + 264
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	cQ = Fn7665(m, l0, V, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	if cQ != 0 {
		b = cQ
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(V)))
	if es != 6 {
		goto bs
	}
	et = *(*int32)(unsafe.Add(a, uint32(V+4)))
	switch et {
	case 0, 2:
		goto bt
	default:
	}
bs:
	if uint32(d) < uint32(W) {
		goto bu
	}
	return 0
U:
	cc = cb
	goto V
W:
	cd = cc
	goto X
C:
	V = cP
	W = cd
	goto h
bv:
	cH = d
bw:
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = cH
bx:
	an = aX + 4
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo == en {
		goto by
	}
	if uint32(an) < uint32(c) {
		aX = an
		goto bx
	}
	b = 0
	goto a
Y:
	cv = l1 + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = cv + d8<<2
	cx = l1 + 20
	if cx == 0 {
		goto D
	}
	if aQ&4 == 0 {
		goto D
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = cy
	if uint32(c) <= uint32(d) {
		b = cy
		goto a
	}
	E = d
E:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	cz = 1
	cA = cz << (uint(j) % 32)
	g = cx
	p = cz
f:
	v = g + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch d9 {
	case 0:
		goto bz
	default:
		cD = 0
	case 8:
		goto bA
	case 9:
		goto bB
	case 10:
		goto bC
	case 16:
		goto bD
	case 21:
		goto bE
	case 22:
		goto bF
	case 42:
		goto bG
	}
bH:
	w = cD
g:
	if w != 0 {
		goto bI
	}
	cE = E + 4
	if uint32(cE) < uint32(c) {
		E = cE
		goto E
	}
	b = 0
	goto a
Z:
	if 2 <= q {
		goto bJ
	}
	cP = aR
	goto C
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + T<<2
	return 1
aa:
	D = d
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d2 == ch {
		goto bK
	}
	cj = D + 4
	if uint32(cj) < uint32(c) {
		D = cj
		goto F
	}
	b = 0
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + T<<2
	ck = Fn7665(m, l0, aR+T<<3, 0)
	a = m.M
	if ck != 0 {
		b = ck
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cl = D + 4
	if uint32(cl) < uint32(c) {
		D = cl
		goto F
	}
	b = 0
	goto a
bJ:
	if uint32(c) <= uint32(d) {
		b = aj
		goto a
	}
	if (c-d)>>2 < q {
		b = aj
		goto a
	}
	cm = N + q<<2 + -4
	cn = 1
	co = cn - q
	cp = T - q + cn
	if cg == 0 {
		goto bv
	}
	cq = d
bL:
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	aT = cq
bM:
	al = aT + 4
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if d4 == d3 {
		goto bN
	}
	if uint32(al) < uint32(c) {
		aT = al
		goto bM
	}
	b = 0
	goto a
bN:
	aU = 0
	if uint32(c) <= uint32(al) {
		b = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	O = al
	aV = 1
bO:
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = aV << 2
	d6 = *(*int32)(unsafe.Add(a, uint32(N+cr)))
	if d5 != d6 {
		goto bP
	}
	cs = aV + 1
	if cs == q {
		goto bQ
	}
	ct = O + 4
	if uint32(ct) < uint32(c) {
		am = ct
		aW = cs
		goto G
	}
	b = aU
	goto a
bR:
	if uint32(am) < uint32(c) {
		cq = am
		goto bL
	}
	b = aU
	goto a
G:
	if aW != 0 {
		O = am
		aV = aW
		goto bO
	}
	goto bR
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(cm+cr)))
	am = O
	aW = d7
	goto G
bQ:
	cu = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + cp<<(uint(cu)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + co<<(uint(cu)%32)
	return 1
D:
	cP = cw
	goto C
bI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	cF = Fn7665(m, l0, cw, 0)
	a = m.M
	if cF != 0 {
		b = cF
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cG = E + 4
	if uint32(cG) < uint32(c) {
		E = cG
		goto E
	}
	b = 0
	goto a
bz:
	cD = base.B2i32(p == 0)
	goto bH
bC:
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if 65535 < uint32(j) {
		goto H
	}
	cC = 8
	el = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(j)>>8)+cC))))
	em = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(el<<(uint(cC)%32)|j&224)>>3)+264)))
	if em&cA == 0 {
		goto H
	}
	w = p
	goto g
bE:
	g = v
	p = p ^ 1
	goto f
bG:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(j) < uint32(eg) {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(eh) < uint32(j) {
		goto I
	}
	w = p
	goto g
bF:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(j) < uint32(ee) {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(ef) < uint32(j) {
		goto J
	}
	w = p
	goto g
bB:
	if 255 < uint32(j) {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v+int32(uint32(j)>>5)<<2)))
	if ed&cA == 0 {
		goto K
	}
	w = p
	goto g
bA:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	ec = Fn7682(m, eb, j)
	a = m.M
	if ec == 0 {
		goto bS
	}
	w = p
	goto g
bD:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if j == ea {
		w = p
		goto g
	}
	g = g + 8
	goto f
bS:
	g = g + 8
	goto f
K:
	g = g + 36
	goto f
J:
	g = g + 12
	goto f
I:
	cB = Fn3027(m, j)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cB) < uint32(ei) {
		goto bT
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(uint32(ej) < uint32(cB)) {
		w = p
		goto g
	}
bT:
	g = g + 12
	goto f
H:
	g = g + ek<<5 + 264
	goto f
by:
	if !(uint32(an) < uint32(c)) {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	F = an
	ao = 1
bU:
	ep = *(*int32)(unsafe.Add(a, uint32(F)))
	eq = *(*int32)(unsafe.Add(a, uint32(N+ao<<2)))
	if ep != eq {
		cN = F
		cO = ao
		goto L
	}
	cI = ao + 1
	if cI == q {
		goto bV
	}
	cJ = F + 4
	if uint32(cJ) < uint32(c) {
		ap = cJ
		aY = cI
		goto M
	}
	return 0
bW:
	if uint32(ap) < uint32(c) {
		cH = ap
		goto bw
	}
	b = 0
	goto a
M:
	if aY != 0 {
		F = ap
		ao = aY
		goto bU
	}
	goto bW
L:
	er = *(*int32)(unsafe.Add(a, uint32(cm+cO<<2)))
	ap = cN
	aY = er
	goto M
bV:
	cK = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + cp<<(uint(cK)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + co<<(uint(cK)%32)
	cL = Fn7665(m, l0, aR+T<<3, 0)
	a = m.M
	if cL != 0 {
		b = cL
		goto a
	}
	cM = F + 4
	if !(uint32(cM) < uint32(c)) {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cN = cM
	cO = q
	goto L
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W
	return 0
bu:
	X = d + 4
bX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X
	aZ = Fn7665(m, l0, V, 0)
	a = m.M
	if aZ != 0 {
		b = aZ
		goto a
	}
	if uint32(X) < uint32(W) {
		X = X + 4
		goto bX
	}
	b = aZ
	goto a
aq:
	if !(uint32(aq) < uint32(c)) {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	G = aq
	ar = 1
bY:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(A+ar<<2))))
	if ew != ex {
		cX = G
		cY = ar
		goto N
	}
	cS = ar + 1
	if cS == n {
		goto bZ
	}
	cT = G + 2
	if uint32(cT) < uint32(c) {
		as = cT
		a1 = cS
		goto O
	}
	return 0
b0:
	if uint32(as) < uint32(c) {
		cR = as
		goto ao
	}
	b = 0
	goto a
O:
	if a1 != 0 {
		G = as
		ar = a1
		goto bY
	}
	goto b0
N:
	ey = *(*int32)(unsafe.Add(a, uint32(bP+cY<<2)))
	as = cX
	a1 = ey
	goto O
bZ:
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + bU<<(uint(cU)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + bT<<(uint(cU)%32)
	cV = Fn7664(m, l0, aH+R<<3, 0)
	a = m.M
	if cV != 0 {
		b = cV
		goto a
	}
	cW = G + 2
	if !(uint32(cW) < uint32(c)) {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cX = cW
	cY = n
	goto N
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z
	return 0
am:
	aa = d + 2
b1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa
	a2 = Fn7664(m, l0, Y, 0)
	a = m.M
	if a2 != 0 {
		b = a2
		goto a
	}
	if uint32(aa) < uint32(Z) {
		aa = aa + 2
		goto b1
	}
	b = a2
	goto a
aj:
	if !(uint32(at) < uint32(c)) {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	H = at
	au = 1
b2:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(x+au<<2))))
	if eD != eE {
		c6 = H
		c7 = au
		goto P
	}
	c2 = au + 1
	if c2 == k {
		goto b3
	}
	c3 = H + 1
	if uint32(c3) < uint32(c) {
		av = c3
		a4 = c2
		goto Q
	}
	return 0
b4:
	if uint32(av) < uint32(c) {
		c1 = av
		goto ah
	}
	b = 0
	goto a
Q:
	if a4 != 0 {
		H = av
		au = a4
		goto b2
	}
	goto b4
P:
	eF = *(*int32)(unsafe.Add(a, uint32(bh+c7<<2)))
	av = c6
	a4 = eF
	goto Q
b3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + bm
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + bl
	c4 = Fn7663(m, l0, ay+P<<3, 0)
	a = m.M
	if c4 != 0 {
		b = c4
		goto a
	}
	c5 = H + 1
	if !(uint32(c5) < uint32(c)) {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	c6 = c5
	c7 = k
	goto P
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
	return 0
af:
	ad = d + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	a5 = Fn7663(m, l0, ab, 0)
	a = m.M
	if a5 != 0 {
		b = a5
		goto a
	}
	if uint32(ad) < uint32(ac) {
		ad = ad + 1
		goto b5
	}
	b = a5
	goto a
}
func Fn8418(m *base.Module) int32 {
	return 1908
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, h, N, o, v, w, x, O, P, Q, b, y, q, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, R, f, z, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, S, T, U, r int32
	var V, a1, a2, W, X, t, Y, Z, a3, E, A, aa, F, ab, ac, a4 int32
	var G, p, ad, ae, H, af, d, B, a5, ag, a6, a7, a8, a9, ba, bb int32
	var ah, I, bc, bd, u, J, ai, aj, s, be, bf, ak, C, n, e, bg int32
	var bh, al, bi, bj, bk, bl, am, an, bm, bn, bo, bp, ao, ap, bq, br int32
	var bs, bt, aq, ar, as, at, K, au, D, L, bu, av, aw, g, k, ax int32
	var l, i, j, c int32
	_ = bu
	ay = m.G0
	h = ay - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	N = l2 - l1
	if 1 <= N {
		goto l
	}
	c = -1
a:
	m.G0 = h + 16
	return c
l:
	o = l0 + 72
	v = l0 + 352
	w = l0 + 356
	x = l0 + 360
	O = l0 + 340
	P = l0 + 344
	Q = l0 + 348
	b = l1
	y = N
	q = 0
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o+az))))
	switch aA + -5 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		i = 0
		j = b
	case 4, 5, 16:
		goto q
	case 9:
		t = b
		goto h
	case 17, 19, 20, 21, 22:
		goto r
	case 18:
		goto s
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	c = i
	goto a
d:
	i = 0
	j = l
	goto b
t:
	c = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	ax = l2 - g
	if 0 < ax {
		b = g
		y = ax
		q = k
		goto m
	}
	goto t
i:
	H = ae + 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	af = l2 - H
	if 1 <= af {
		goto u
	}
	c = -1
	goto a
e:
	l = p
	goto d
j:
	l = A + 1
	goto d
r:
	g = b + 1
	k = q
	goto c
h:
	Y = 1
	Z = t + Y
	if Y <= l2-Z {
		goto v
	}
	c = -1
	goto a
q:
	S = 1
	T = b + S
	U = l2 - T
	if S <= U {
		goto w
	}
	c = -1
	goto a
s:
	if q != 0 {
		p = b
		goto e
	}
	R = 1
	f = b + R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	z = l2 - f
	if R <= z {
		goto x
	}
	c = -1
	goto a
p:
	if 4 <= uint32(y) {
		goto y
	}
	c = -2
	goto a
o:
	if 3 <= uint32(y) {
		goto z
	}
	c = -2
	goto a
n:
	if y == 1 {
		c = -2
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aC != 0 {
		p = b
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aE == 0 {
		p = b
		goto e
	}
	g = b + 2
	k = q
	goto c
z:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aG != 0 {
		p = b
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aI == 0 {
		p = b
		goto e
	}
	g = b + 3
	k = q
	goto c
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aK != 0 {
		p = b
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aM == 0 {
		p = b
		goto e
	}
	g = b + 4
	k = q
	goto c
x:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN))))
	switch aO + -5 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
	default:
		i = 0
		j = f
		goto b
	case 17, 19:
		goto C
	}
	if 4 <= uint32(z) {
		goto D
	}
	c = -2
	goto a
B:
	if 3 <= uint32(z) {
		goto E
	}
	c = -2
	goto a
A:
	if z != 1 {
		goto F
	}
	c = -2
	goto a
C:
	g = b + 2
	k = 1
	goto c
F:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aQ != 0 {
		l = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aS == 0 {
		l = f
		goto d
	}
	g = b + 3
	k = 1
	goto c
E:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aU != 0 {
		l = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aW == 0 {
		l = f
		goto d
	}
	g = b + 4
	k = 1
	goto c
D:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if aY != 0 {
		l = f
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if a0 == 0 {
		l = f
		goto d
	}
	g = b + 5
	k = 1
	goto c
w:
	r = T
	V = U
G:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+a1))))
	switch a2 + -9 {
	case 0, 1, 12:
		goto H
	default:
		p = r
		goto e
	case 5:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	t = r
	goto h
H:
	W = -1
	X = V + W
	if X <= 0 {
		c = W
		goto a
	}
	r = r + 1
	V = X
	goto G
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o+a3))))
	if E&254 == 12 {
		ad = E
		ae = t
		goto i
	}
	A = t
	aa = E
	F = l2 + -2 - t
I:
	ab = aa & 255
	if 21 < uint32(ab) {
		goto j
	}
	if int32(1)<<(uint(ab)%32)&2098688 == 0 {
		goto j
	}
	if F <= 0 {
		goto J
	}
	ac = A + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o+a4))))
	if G&254 == 12 {
		ad = G
		ae = ac
		goto i
	}
	A = ac
	aa = G
	F = F + -1
	goto I
J:
	c = -1
	goto a
u:
	d = H
	B = af
K:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o+a5))))
	if ag == ad {
		goto L
	}
	switch ag {
	case 0, 1, 2, 8:
		i = 0
		j = d
		goto b
	case 3:
		goto M
	default:
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	}
	u = d + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	J = u
Q:
	ai = l2 - J
	if 0 < ai {
		d = J
		B = ai
		goto K
	}
	c = -1
	goto a
L:
	aj = 1
	s = d + aj
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	if aj <= l2-s {
		goto R
	}
	c = -1
	goto a
M:
	ah = 1
	I = Fn8452(m, l0, d+ah, l2, h+12)
	a = m.M
	if I < ah {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = bc
	goto Q
T:
	u = d + 4
	goto f
g:
	l = d
	goto d
P:
	if 4 <= uint32(B) {
		goto U
	}
	c = -2
	goto a
O:
	if 3 <= uint32(B) {
		goto V
	}
	c = -2
	goto a
N:
	if B == 1 {
		c = -2
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if a7 != 0 {
		goto g
	}
	u = d + 2
	goto f
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if a9 != 0 {
		goto g
	}
	u = d + 3
	goto f
U:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bb == 0 {
		goto T
	}
	goto g
S:
	if I != 0 {
		c = I
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = bd
	goto d
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o+be))))
	switch bf + -9 {
	case 0, 1, 12:
		goto W
	case 2:
		as = s
		goto k
	default:
		i = 0
		j = s
		goto b
	case 8:
		K = s
	}
X:
	au = 1
	D = K + au
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	if l2-D < au {
		c = -1
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bu = base.B2i32(L == 62)
	if L == 62 {
		goto Y
	}
	av = D
Z:
	if L == 62 {
		goto aa
	}
	aw = 0
ab:
	i = aw
	j = av
	goto b
k:
	at = 1
	i = at
	j = as + at
	goto b
W:
	ak = d + 2
	if !(1 <= l2-ak) {
		c = -1
		goto a
	}
	C = l2 - d
	n = 0
	e = ak
ac:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o+bg))))
	switch bh + -5 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		l = e
		goto d
	case 4, 5, 16:
	case 6:
		as = e
		goto k
	case 12:
		K = e
		goto X
	case 17, 19:
		goto ag
	}
	aq = -1
	ar = n + aq
	if 0 < C+ar+-2 {
		n = ar
		e = e + 1
		goto ac
	}
	c = aq
	goto a
af:
	ao = -2
	if uint32(C+n+ao) < 4 {
		c = ao
		goto a
	}
	ap = 0
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if br != 0 {
		i = ap
		j = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bt == 0 {
		i = ap
		j = e
		goto b
	}
	g = d - n + 6
	k = 0
	goto c
ae:
	am = -2
	if uint32(C+n+am) < 3 {
		c = am
		goto a
	}
	an = 0
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bn != 0 {
		i = an
		j = e
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bp == 0 {
		i = an
		j = e
		goto b
	}
	g = d - n + 5
	k = 0
	goto c
ad:
	if C+n != 3 {
		goto ah
	}
	c = -2
	goto a
ag:
	g = d - n + 3
	k = 0
	goto c
ah:
	al = 0
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bj != 0 {
		i = al
		j = e
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bl == 0 {
		i = al
		j = e
		goto b
	}
	g = d - n + 4
	k = 0
	goto c
Y:
	av = K + 2
	goto Z
aa:
	aw = 3
	goto ab
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, i, ao, ap, D, j, ac, aq, aa, ar, as, ad, at, S, au, av int32
	var T, ae, l, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, ab, af, bk, ag, bl, n, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, ah, ai, k int32
	var V, aj, ak, al, am, s, U, W, b, c, d, e, f, g, h, t int64
	var E, u, X, v, F, w, G, o, Y, H, Z, x, I, y, J, p int64
	var K, z, L, A, N, q, O, B, P, C, Q, r, R, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ay, aB, aE, aH, aK, aN, aQ, aT, aW, aZ, a2, a5, a8, bb, be, bh
	an = m.G0
	i = an - 112
	m.G0 = i
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 1 {
		goto d
	}
	ap = Fn9624(m, l0+8, l1, l2)
	a = m.M
	k = ap ^ 1
a:
	m.G0 = i + 112
	return k
e:
	Fn11121(m, 296, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < 16 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	if ac != 0 {
		aa = ac
		goto g
	}
	aq = Fn8643(m)
	a = m.M
	aa = aq
g:
	ar = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	if ad != 0 {
		S = ad
		goto h
	}
	at = Fn8644(m)
	a = m.M
	S = at
h:
	au = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(S+8)))
	aj = *(*int64)(unsafe.Add(a, uint32(S)+56))
	ak = *(*int64)(unsafe.Add(a, uint32(S)+40))
	al = *(*int64)(unsafe.Add(a, uint32(S)+48))
	am = *(*int64)(unsafe.Add(a, uint32(S)+32))
	s = *(*int64)(unsafe.Add(a, uint32(S)))
	T = Fn12723(m, 296)
	a = m.M
	if T == 0 {
		goto e
	}
	U = -1
	*(*int64)(unsafe.Add(a, uint32(T)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+280)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+256)) = U
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 120259084319
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T + 256
	W = V ^ base.I64_extend_i32_u(av)
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	t = -6364136223846793006
	E = (W<<(uint(b)%64) | W&c<<(uint(d)%64) | (W&e<<(uint(f)%64) | W&g<<(uint(h)%64)) | (int64(uint64(V)>>(uint(h)%64))&g | int64(uint64(V)>>(uint(f)%64))&e | (int64(uint64(V)>>(uint(d)%64))&c | int64(uint64(V)>>(uint(b)%64))))) * t
	u = 3278503208170049880
	X = E<<(uint(b)%64) | E&c<<(uint(d)%64) | (E&e<<(uint(f)%64) | E&g<<(uint(h)%64)) | (int64(uint64(E)>>(uint(h)%64))&g | int64(uint64(E)>>(uint(f)%64))&e | (int64(uint64(E)>>(uint(d)%64))&c | int64(uint64(E)>>(uint(b)%64)))) ^ W*u
	v = X ^ aj
	F = (v<<(uint(b)%64) | v&c<<(uint(d)%64) | (v&e<<(uint(f)%64) | v&g<<(uint(h)%64)) | (int64(uint64(v)>>(uint(h)%64))&g | int64(uint64(v)>>(uint(f)%64))&e | (int64(uint64(v)>>(uint(d)%64))&c | int64(uint64(v)>>(uint(b)%64))))) * t
	w = v*u ^ (F<<(uint(b)%64) | F&c<<(uint(d)%64) | (F&e<<(uint(f)%64) | F&g<<(uint(h)%64)) | (int64(uint64(F)>>(uint(h)%64))&g | int64(uint64(F)>>(uint(f)%64))&e | (int64(uint64(F)>>(uint(d)%64))&c | int64(uint64(F)>>(uint(b)%64))))) ^ am
	G = (w<<(uint(b)%64) | w&c<<(uint(d)%64) | (w&e<<(uint(f)%64) | w&g<<(uint(h)%64)) | (int64(uint64(w)>>(uint(h)%64))&g | int64(uint64(w)>>(uint(f)%64))&e | (int64(uint64(w)>>(uint(d)%64))&c | int64(uint64(w)>>(uint(b)%64))))) * t
	o = G<<(uint(b)%64) | G&c<<(uint(d)%64) | (G&e<<(uint(f)%64) | G&g<<(uint(h)%64)) | (int64(uint64(G)>>(uint(h)%64))&g | int64(uint64(G)>>(uint(f)%64))&e | (int64(uint64(G)>>(uint(d)%64))&c | int64(uint64(G)>>(uint(b)%64)))) ^ w*u
	Y = s ^ U
	H = (o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))) * Y
	Z = s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = base.I64_rotl(H<<(uint(b)%64)|H&c<<(uint(d)%64)|(H&e<<(uint(f)%64)|H&g<<(uint(h)%64))|(int64(uint64(H)>>(uint(h)%64))&g|int64(uint64(H)>>(uint(f)%64))&e|(int64(uint64(H)>>(uint(d)%64))&c|int64(uint64(H)>>(uint(b)%64))))^o*Z, o)
	x = X ^ al
	I = (x<<(uint(b)%64) | x&c<<(uint(d)%64) | (x&e<<(uint(f)%64) | x&g<<(uint(h)%64)) | (int64(uint64(x)>>(uint(h)%64))&g | int64(uint64(x)>>(uint(f)%64))&e | (int64(uint64(x)>>(uint(d)%64))&c | int64(uint64(x)>>(uint(b)%64))))) * t
	y = x*u ^ (I<<(uint(b)%64) | I&c<<(uint(d)%64) | (I&e<<(uint(f)%64) | I&g<<(uint(h)%64)) | (int64(uint64(I)>>(uint(h)%64))&g | int64(uint64(I)>>(uint(f)%64))&e | (int64(uint64(I)>>(uint(d)%64))&c | int64(uint64(I)>>(uint(b)%64))))) ^ ak
	J = (y<<(uint(b)%64) | y&c<<(uint(d)%64) | (y&e<<(uint(f)%64) | y&g<<(uint(h)%64)) | (int64(uint64(y)>>(uint(h)%64))&g | int64(uint64(y)>>(uint(f)%64))&e | (int64(uint64(y)>>(uint(d)%64))&c | int64(uint64(y)>>(uint(b)%64))))) * t
	p = J<<(uint(b)%64) | J&c<<(uint(d)%64) | (J&e<<(uint(f)%64) | J&g<<(uint(h)%64)) | (int64(uint64(J)>>(uint(h)%64))&g | int64(uint64(J)>>(uint(f)%64))&e | (int64(uint64(J)>>(uint(d)%64))&c | int64(uint64(J)>>(uint(b)%64)))) ^ y*u
	K = (p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))) * Y
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_rotl(K<<(uint(b)%64)|K&c<<(uint(d)%64)|(K&e<<(uint(f)%64)|K&g<<(uint(h)%64))|(int64(uint64(K)>>(uint(h)%64))&g|int64(uint64(K)>>(uint(f)%64))&e|(int64(uint64(K)>>(uint(d)%64))&c|int64(uint64(K)>>(uint(b)%64))))^p*Z, p)
	z = X ^ ak
	L = (z<<(uint(b)%64) | z&c<<(uint(d)%64) | (z&e<<(uint(f)%64) | z&g<<(uint(h)%64)) | (int64(uint64(z)>>(uint(h)%64))&g | int64(uint64(z)>>(uint(f)%64))&e | (int64(uint64(z)>>(uint(d)%64))&c | int64(uint64(z)>>(uint(b)%64))))) * t
	A = z*u ^ (L<<(uint(b)%64) | L&c<<(uint(d)%64) | (L&e<<(uint(f)%64) | L&g<<(uint(h)%64)) | (int64(uint64(L)>>(uint(h)%64))&g | int64(uint64(L)>>(uint(f)%64))&e | (int64(uint64(L)>>(uint(d)%64))&c | int64(uint64(L)>>(uint(b)%64))))) ^ aj
	N = (A<<(uint(b)%64) | A&c<<(uint(d)%64) | (A&e<<(uint(f)%64) | A&g<<(uint(h)%64)) | (int64(uint64(A)>>(uint(h)%64))&g | int64(uint64(A)>>(uint(f)%64))&e | (int64(uint64(A)>>(uint(d)%64))&c | int64(uint64(A)>>(uint(b)%64))))) * t
	q = N<<(uint(b)%64) | N&c<<(uint(d)%64) | (N&e<<(uint(f)%64) | N&g<<(uint(h)%64)) | (int64(uint64(N)>>(uint(h)%64))&g | int64(uint64(N)>>(uint(f)%64))&e | (int64(uint64(N)>>(uint(d)%64))&c | int64(uint64(N)>>(uint(b)%64)))) ^ A*u
	O = (q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))) * Y
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_rotl(O<<(uint(b)%64)|O&c<<(uint(d)%64)|(O&e<<(uint(f)%64)|O&g<<(uint(h)%64))|(int64(uint64(O)>>(uint(h)%64))&g|int64(uint64(O)>>(uint(f)%64))&e|(int64(uint64(O)>>(uint(d)%64))&c|int64(uint64(O)>>(uint(b)%64))))^q*Z, q)
	B = X ^ am
	P = (B<<(uint(b)%64) | B&c<<(uint(d)%64) | (B&e<<(uint(f)%64) | B&g<<(uint(h)%64)) | (int64(uint64(B)>>(uint(h)%64))&g | int64(uint64(B)>>(uint(f)%64))&e | (int64(uint64(B)>>(uint(d)%64))&c | int64(uint64(B)>>(uint(b)%64))))) * t
	C = B*u ^ (P<<(uint(b)%64) | P&c<<(uint(d)%64) | (P&e<<(uint(f)%64) | P&g<<(uint(h)%64)) | (int64(uint64(P)>>(uint(h)%64))&g | int64(uint64(P)>>(uint(f)%64))&e | (int64(uint64(P)>>(uint(d)%64))&c | int64(uint64(P)>>(uint(b)%64))))) ^ al
	Q = (C<<(uint(b)%64) | C&c<<(uint(d)%64) | (C&e<<(uint(f)%64) | C&g<<(uint(h)%64)) | (int64(uint64(C)>>(uint(h)%64))&g | int64(uint64(C)>>(uint(f)%64))&e | (int64(uint64(C)>>(uint(d)%64))&c | int64(uint64(C)>>(uint(b)%64))))) * t
	r = Q<<(uint(b)%64) | Q&c<<(uint(d)%64) | (Q&e<<(uint(f)%64) | Q&g<<(uint(h)%64)) | (int64(uint64(Q)>>(uint(h)%64))&g | int64(uint64(Q)>>(uint(f)%64))&e | (int64(uint64(Q)>>(uint(d)%64))&c | int64(uint64(Q)>>(uint(b)%64)))) ^ C*u
	R = (r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))) * Y
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_rotl(R<<(uint(b)%64)|R&c<<(uint(d)%64)|(R&e<<(uint(f)%64)|R&g<<(uint(h)%64))|(int64(uint64(R)>>(uint(h)%64))&g|int64(uint64(R)>>(uint(f)%64))&e|(int64(uint64(R)>>(uint(d)%64))&c|int64(uint64(R)>>(uint(b)%64))))^r*Z, r)
	l = i + 8
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = Fn9624(m, l, aw, ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = Fn9624(m, l, az, aA)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aE = Fn9624(m, l, aC, aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aH = Fn9624(m, l, aF, aG)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aK = Fn9624(m, l, aI, aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aN = Fn9624(m, l, aL, aM)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aQ = Fn9624(m, l, aO, aP)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aT = Fn9624(m, l, aR, aS)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aW = Fn9624(m, l, aU, aV)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aZ = Fn9624(m, l, aX, aY)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a2 = Fn9624(m, l, a0, a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a5 = Fn9624(m, l, a3, a4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a8 = Fn9624(m, l, a6, a7)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bb = Fn9624(m, l, a9, ba)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	be = Fn9624(m, l, bc, bd)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bh = Fn9624(m, l, bf, bg)
	a = m.M
	bi = Fn9624(m, l, l1, l2)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(i)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = bV
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj == ae {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab == 0 {
		goto c
	}
	af = ab << 3
	if af+ab != -17 {
		bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, bk-af+-8)
		a = m.M
	}
c:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	bW = *(*int64)(unsafe.Add(a, uint32(i)+60))
	*(*int64)(unsafe.Add(a, uint32(D))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(i)+68))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(i)+76))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+84))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+92))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+100))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = b1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = bl
	k = bi ^ ag
	goto a
f:
	if j == 0 {
		goto b
	}
	n = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bm != l1 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bn == l2 {
		k = n
		goto a
	}
i:
	if j == 1 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bo != l1 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bp == l2 {
		k = n
		goto a
	}
j:
	if j == 2 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq != l1 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if br == l2 {
		k = n
		goto a
	}
k:
	if j == 3 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bs != l1 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bt == l2 {
		k = n
		goto a
	}
l:
	if j == 4 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bu != l1 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bv == l2 {
		k = n
		goto a
	}
m:
	if j == 5 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bw != l1 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bx == l2 {
		k = n
		goto a
	}
n:
	if j == 6 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if by != l1 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bz == l2 {
		k = n
		goto a
	}
o:
	if j == 7 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bA != l1 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bB == l2 {
		k = n
		goto a
	}
p:
	if j == 8 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bC != l1 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bD == l2 {
		k = n
		goto a
	}
q:
	if j == 9 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bE != l1 {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bF == l2 {
		k = n
		goto a
	}
r:
	if j == 10 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bG != l1 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bH == l2 {
		k = n
		goto a
	}
s:
	if j == 11 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bI != l1 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bJ == l2 {
		k = n
		goto a
	}
t:
	if j == 12 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bK != l1 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bL == l2 {
		k = n
		goto a
	}
u:
	if j == 13 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bM != l1 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bN == l2 {
		k = n
		goto a
	}
v:
	if j == 14 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bO != l1 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bP == l2 {
		k = n
		goto a
	}
b:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = j + ah
	ai = l0 + 8 + j<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ai))) = l1
	k = ah
	goto a
}
func Fn9672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, b, aK, dx, dy, dz, dA, ab, aL, bc, dB, bd, be, bf, bg, bh int32
	var bi, dC, aM, aN, bj, bk, bl, dD, dE, dF, dG, c, bm, d, dH, dI int32
	var bn, bo, ac, aO, ad, ae, af, dJ, bp, bq, J, s, dK, br, X, dL int32
	var dM, bs, bt, ag, bu, bv, aP, bw, dN, bx, dO, by, bz, dP, y, dQ int32
	var bA, bB, ah, ai, aj, bC, bD, dR, dS, bE, bF, bG, bH, aQ, K, bI int32
	var dT, bJ, dU, bK, ak, al, am, bL, bM, dV, dW, bN, bO, dX, bP, bQ int32
	var dY, dZ, t, aR, bR, bS, bT, bU, aS, an, d0, d1, ao, bV, d2, D int32
	var aT, bW, aU, bX, d3, bY, aV, aW, d4, d5, d6, d7, d8, aX, E, bZ int32
	var aY, b0, b1, aZ, b2, b3, b4, L, d9, ap, ea, eb, b5, b6, b7, ec int32
	var F, ed, ee, b8, b9, q, aq, ar, ef, G, eg, ca, eh, ei, ej, ek int32
	var el, em, en, eo, ep, a0, cb, cc, cd, N, eq, as, er, es, ce, cf int32
	var cg, et, eu, ev, ch, ci, ew, cj, at, au, ex, ey, ck, r, cl, cm int32
	var cn, ez, co, cp, cq, cr, cs, a1, ct, eA, cu, eB, h, cv, av, aw int32
	var g, cw, a2, ax, v, cx, H, eC, e, eD, eE, eF, cy, eG, eH, eI int32
	var ay, eJ, eK, cz, cA, w, cB, a3, eL, eM, eN, a4, cC, eO, Y, cD int32
	var a5, z, u, a6, I, k, eP, f, eQ, eR, eS, cE, eT, eU, eV, az int32
	var eW, eX, cF, cG, x, cH, eY, A, eZ, e0, cI, e1, cJ, a7, e2, e3 int32
	var aA, e4, e5, cK, aB, e6, e7, e8, e9, O, cL, cM, fa, fb, fc, fd int32
	var cN, fe, cO, l, ff, P, aC, cP, cQ, cR, cS, aD, cT, cU, fg, cV int32
	var cW, B, fh, cX, cY, cZ, Q, fi, fj, fk, aE, fl, fm, c0, c1, c2 int32
	var fn, aF, fo, fp, c3, c4, c5, a8, Z, fq, n, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, R, fA, c6, aa, fB, fC, c7, aG, fD, fE, fF, fG int32
	var S, c8, c9, fH, fI, fJ, fK, aH, da, fL, db, o, fM, T, aI, dc int32
	var dd, de, fN, a9, fO, C, fP, df, dg, ba, dh, di, dj, dk, dl, U int32
	var V, dm, dn, do, dp, fQ, fR, fS, p, j, i, fT, fU, dq, aJ, dr int32
	var ds, fV, W, fW, fX, bb, fY, fZ int32
	var dt, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, du, gy, gz, gA, dv, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	_, _, _, _, _ = dB, fr, fu, fx, fY
	dw = m.G0
	b = dw - 512
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	if aK <= -1 {
		goto Q
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = aK + 1
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if dy == dx {
		goto R
	}
	dz = 0
	dA = m.G0
	ab = dA - 16
	m.G0 = ab
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aL == 1 {
		goto S
	}
	bc = aL
T:
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(bc)
	if aL != 1 {
		goto k
	}
	dB = 0
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(ab)+15)) = uint8(bd)
	if bd == be {
		goto U
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	if bg == bf {
		goto V
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[16]))
	dC = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[17])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[15])) = bh
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(bh)
	aM = bf
W:
	aN = *(*int32)(unsafe.Add(a, uint32(bi+aM)))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk
	if bk != 0 {
		goto r
	}
	Fn2144(m, aN)
	a = m.M
r:
	bl = aM + 4
	if bg<<2 != bl {
		aM = bl
		goto W
	}
	if dC == 0 {
		goto k
	}
	Fn12725(m, bi)
	a = m.M
k:
	m.G0 = ab + 16
R:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	Fn8626(m, b+440, 19594552, l1, l2, l3, b+8, 4)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if f0 != 1 {
		goto X
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+472))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+468))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	p = dG
	j = dF
	i = dE
a:
	if p != 1 {
		goto Y
	}
	if j != 0 {
		goto Z
	}
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = fU + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = i
	if aJ == fT {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dr {
		goto h
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ds
	if ds != 0 {
		goto h
	}
	Fn2144(m, aJ)
	a = m.M
h:
	bb = 0
s:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = fZ + -1
	m.G0 = b + 512
	return bb
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+424))
	p = fS
	j = fR
	i = fQ
	goto a
b:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
f:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto t
	}
	Fn2144(m, d)
	a = m.M
	if U == 0 {
		bb = V
		goto s
	}
	goto e
u:
	Fn2144(m, dl)
	a = m.M
	U = dj
	V = dk
	goto f
l:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	ba = base.B2i32(aa == 0)
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		U = ba
		V = aa
		goto f
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		U = ba
		V = aa
		goto f
	}
	dj = ba
	dk = aa
	dl = h
	goto u
aa:
	Fn8570(m, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8570(m, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fO = m.G0
	C = fO - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 19759420
	fP = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+28)) = uint16(fP)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 12
	Fn11145(m, C+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fN = m.G0
	a9 = fN - 16
	m.G0 = a9
	if aK != -1 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, a9+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bc = dz
	goto T
V:
	dD = 0
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(dD)
	goto k
U:
	Fn10203(m, ab+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto ae
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
ag:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+87)))
	if dI&2 != 0 {
		goto ai
	}
	bn = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < bn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = bn + 1
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
ak:
	ac = Fn12723(m, 8)
	a = m.M
	if ac == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+468)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+440)) = uint8(aO)
	Fn8641(m, b+32, 19594449, 11, b+440)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dJ = *(*int32)(unsafe.Add(a, _consts[12]))
	if aO < dJ {
		goto al
	}
	Fn8601(m, c)
	a = m.M
	p = af
	j = ae
	i = ad
	goto a
w:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bI == 0 {
		goto am
	}
	Fn8690(m, b+440, bI)
	a = m.M
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if dT != 0 {
		goto an
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bJ)
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dU)
	if bJ != 0 {
		goto ao
	}
	bK = 20150632
ap:
	bP = bK
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 264
	Fn9673(m, b+336, b+308)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if dZ == -2 {
		goto as
	}
	t = Fn12723(m, 224)
	a = m.M
	if t != 0 {
		goto at
	}
	Fn8571(m, 8, 224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bG = 6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = 19581965
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aQ = bG
	K = bH
	goto w
av:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	Fn8641(m, b+72, 19594460, 10, b+336)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto x
	}
	Fn2144(m, d)
	a = m.M
x:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[12]))
	if dR < dS {
		goto aw
	}
	Fn8601(m, c)
	a = m.M
	p = aj
	j = ai
	i = ah
	goto a
al:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		p = af
		j = ae
		i = ad
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		p = af
		j = ae
		i = ad
		goto a
	}
	Fn2144(m, c)
	a = m.M
	p = af
	j = ae
	i = ad
	goto a
ah:
	dP = m.G0
	y = dP - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 19759420
	dQ = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(dQ)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn11145(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ax:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J == bq {
		goto au
	}
	s = b + 440
	dK = m.G0
	br = 16
	X = dK - br
	m.G0 = X
	dL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+87)))
	if dM&br != 0 {
		goto ay
	}
	bs = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bs + 1
az:
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
aA:
	ag = Fn12722(m, 8)
	a = m.M
	if ag == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = ag
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
aC:
	m.G0 = X + 16
	dO = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if dO != 0 {
		goto av
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aQ = by
	K = bz
	goto w
aB:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aP
	bw = Fn3114(m, J, X+12)
	a = m.M
	if bw == aP {
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bw
	bx = aP
aE:
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	goto aC
aD:
	Fn8616(m, b+448)
	a = m.M
	bx = 1
	goto aE
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		p = aj
		j = ai
		i = ah
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		p = aj
		j = ai
		i = ah
		goto a
	}
	Fn2144(m, c)
	a = m.M
	p = aj
	j = ai
	i = ah
	goto a
am:
	dX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(dX)
	bP = 20150632
	goto aq
an:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f8
	Fn8641(m, b+112, 19594470, 10, b+336)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto y
	}
	Fn2144(m, d)
	a = m.M
y:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[12]))
	if dV < dW {
		goto aF
	}
	Fn8601(m, c)
	a = m.M
	p = am
	j = al
	i = ak
	goto a
ao:
	bK = 20150616
	goto ap
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		p = am
		j = al
		i = ak
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		p = am
		j = al
		i = ak
		goto a
	}
	Fn2144(m, c)
	a = m.M
	p = am
	j = al
	i = ak
	goto a
c:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if gq != 1 {
		goto aG
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gu
	aZ = b + 324
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if b3 == 0 {
		goto aH
	}
	b4 = b3
	L = b2 + 44
aI:
	Fn9357(m, L+-44)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if d9 == -1 {
		goto aJ
	}
	Fn9358(m, L)
	a = m.M
aJ:
	ap = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[12]))
	if ea < eb {
		goto aK
	}
	Fn8601(m, ap)
	a = m.M
m:
	b7 = b4 + -1
	if b7 != 0 {
		b4 = b7
		L = L + 56
		goto aI
	}
aH:
	ec = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ec == 0 {
		goto aL
	}
	Fn12725(m, b2)
	a = m.M
aL:
	F = b + 148
	gv = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = gx
	du = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(F))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = du
	gy = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gA
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[12]))
	if ee <= ed {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
at:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(t))) = gf
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 4
	gg = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gh
	bU = t
	aS = 56
	an = bT
aM:
	Fn9673(m, b+440, b+392)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if d0 == -2 {
		goto aN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if an != d1 {
		aX = bU
		goto A
	}
	ao = b + 324
	bV = 1
	d2 = m.G0
	D = d2 - 16
	m.G0 = D
	aT = bV + an
	if uint32(bV) <= uint32(aT) {
		goto aO
	}
	bW = 0
	Fn8633(m, bW, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 34359738368
	aR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bR {
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bS
	if bS != 0 {
		goto c
	}
	Fn2144(m, aR)
	a = m.M
	goto c
aN:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	b0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1
	if b1 != 0 {
		goto c
	}
	Fn2144(m, aY)
	a = m.M
	goto c
A:
	E = aX + aS
	gi = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(E))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = gp
	bZ = an + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bZ
	bU = aX
	aS = aS + 56
	an = bZ
	goto aM
aP:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aX = d8
	goto A
aO:
	aU = 4
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bY = bX << 1
	if uint32(aT) < uint32(bY) {
		goto aQ
	}
	aV = aT
aR:
	if uint32(aV) < uint32(aU) {
		goto aS
	}
	aW = aV
aT:
	Fn8635(m, D+aU, bX, d3, aW, 8, 56)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if d4 != 1 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	aV = bY
	goto aR
aS:
	aW = aU
	goto aT
aU:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = d7
	m.G0 = D + 16
	goto aP
aV:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q
	if -1 < q {
		goto aW
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	h = 0
B:
	if h == 0 {
		goto ac
	}
	cv = q * 56
	av = aq + cv
	if q == 0 {
		a5 = aq
		goto C
	}
	aw = b + 344
	g = b + 448
	cw = 0
	a2 = cw
	ax = cw
	v = aq
	cx = cv
aX:
	gF = *(*int64)(unsafe.Add(a, uint32(v)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g))) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ax
	H = b + 336
	eC = m.G0
	e = eC - 96
	m.G0 = e
	gM = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gS
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if eD == 3 {
		cy = 20514720
		goto aY
	}
	Fn9658(m, e+56)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if eE != 0 {
		goto aZ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cy = eF
aY:
	eG = *(*int32)(unsafe.Add(a, uint32(cy)))
	Fn8599(m, e+56, 20217688, eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if eH != 1 {
		goto a0
	}
	gT = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	Fn9357(m, e)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eI == -1 {
		goto a1
	}
	Fn9358(m, e+44)
	a = m.M
a1:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[12]))
	if eJ < eK {
		goto a2
	}
	Fn8601(m, ay)
	a = m.M
i:
	m.G0 = e + 96
	a3 = v + 56
	eL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if eL != 1 {
		goto a3
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g7
	aD = a3
a4:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto D
	}
	Fn2144(m, h)
	a = m.M
D:
	fg = base.I32_div_u_s(av-aD, int32(56))
	cV = 1
	if av == aD {
		a8 = cV
		goto E
	}
	cW = fg
	B = aD + 44
a5:
	Fn9357(m, B+-44)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	if fh == -1 {
		goto F
	}
	cX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cY == 0 {
		goto a6
	}
	cZ = cY
	Q = cX
a7:
	fi = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch fi {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
d:
	c2 = cZ + -1
	if c2 != 0 {
		cZ = c2
		Q = Q + 16
		goto a7
	}
a6:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	if fn == 0 {
		goto F
	}
	Fn12725(m, cX)
	a = m.M
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B+-4)))
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[12]))
	if fo < fp {
		goto ba
	}
	Fn8601(m, aF)
	a = m.M
n:
	c5 = cW + -1
	if c5 != 0 {
		cW = c5
		B = B + 56
		goto a5
	}
	a8 = cV
E:
	if base.I32_wrap_i64(dv) != 0 {
		Fn12726(m, aq)
		a = m.M
	}
	if a8 == 0 {
		goto bb
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hQ
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto bc
	}
	U = 1
	V = Z
	goto f
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
z:
	Fn8601(m, c)
	a = m.M
	goto b
aG:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dv
	q = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ar = b + 224
	ef = m.G0
	G = ef - 16
	m.G0 = G
	switch aQ + -4 {
	case 0:
		goto be
	default:
	case 2:
		goto bf
	}
G:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G))) = K
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(G)
	Fn9186(m, b+232, 16780001, G+8)
	a = m.M
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(en)
o:
	m.G0 = G + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if ep != 1 {
		goto aV
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gE
	a0 = b + 144
	cb = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if cc == 0 {
		goto bg
	}
	cd = cc
	N = cb + 44
bh:
	Fn9357(m, N+-44)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(N)))
	if eq == -1 {
		goto bi
	}
	Fn9358(m, N)
	a = m.M
bi:
	as = *(*int32)(unsafe.Add(a, uint32(N+-4)))
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[12]))
	if er < es {
		goto bj
	}
	Fn8601(m, as)
	a = m.M
p:
	cg = cd + -1
	if cg != 0 {
		cd = cg
		N = N + 56
		goto bh
	}
bg:
	et = *(*int32)(unsafe.Add(a, uint32(a0)))
	if et == 0 {
		goto bk
	}
	Fn12725(m, cb)
	a = m.M
bk:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[12]))
	if eu < ev {
		goto bd
	}
	goto z
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b6
	if b6 != 0 {
		goto m
	}
	Fn2144(m, ap)
	a = m.M
	goto m
bl:
	eo = 512
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(eo)
	goto o
bm:
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if el^1769108595|(em^26478) == 0 {
		goto bl
	}
	goto G
be:
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if ej != 1852797802 {
		goto G
	}
	ek = 256
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(ek)
	goto o
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(K)))
	ca = K + 4
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if eg^1752463728|(eh^28271) != 0 {
		goto bm
	}
	ei = 0
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(ei)
	goto o
bj:
	ce = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cf
	if cf != 0 {
		goto p
	}
	Fn2144(m, as)
	a = m.M
	goto p
aW:
	cj = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
	if au == cj {
		goto bn
	}
	ex = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21]))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[22]))) = ey + -1
	Fn2197(m, au)
	a = m.M
	r = au
bo:
	if q != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
bq:
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+3836)))
	cr = cq + 4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a1 = r + -8
	*(*int32)(unsafe.Add(a, uint32(cs))) = a1
	ct = r + -4
	eA = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs | eA&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = q
	*(*int32)(unsafe.Add(a, uint32(r+8))) = q
	cu = cp + 3824
	eB = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = eB + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cq
	*(*int32)(unsafe.Add(a, uint32(cr))) = a1
	h = r
	goto B
H:
	h = co
	goto B
bn:
	ck = Fn4220(m, 20187664)
	a = m.M
	if ck == 0 {
		co = cj
		goto H
	}
	r = ck
	goto bo
bp:
	cl = Fn2363(m, q, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cl
	if cl != 0 {
		goto bq
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto I
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto I
	}
	Fn2144(m, r)
	a = m.M
I:
	ez = Fn4137(m)
	a = m.M
	co = ez
	goto H
J:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hM
	aD = cS
	goto a4
br:
	cS = u + 56
	goto J
q:
	a8 = 0
	goto E
C:
	if a5 == av {
		goto q
	}
	z = b + 344
	u = a5
bs:
	g8 = *(*int64)(unsafe.Add(a, uint32(u)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = he
	a6 = u + 56
	I = b + 336
	k = b + 440
	eP = m.G0
	f = eP - 96
	m.G0 = f
	hf = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hl
	eQ = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if eQ == 3 {
		cE = 20514720
		goto bt
	}
	Fn9658(m, f+56)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if eR != 0 {
		goto bu
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cE = eS
bt:
	eT = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn8599(m, f+56, 20217688, eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if eU != 1 {
		goto bv
	}
	hm = *(*int64)(unsafe.Add(a, uint32(f)+88))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = hp
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	Fn9357(m, f)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if eV == -1 {
		goto bw
	}
	Fn9358(m, f+44)
	a = m.M
bw:
	az = *(*int32)(unsafe.Add(a, uint32(f)+40))
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[12]))
	if eW < eX {
		goto bx
	}
	Fn8601(m, az)
	a = m.M
j:
	m.G0 = f + 96
	eY = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if eY != 1 {
		goto by
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hA
	cS = a6
	goto J
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = a4
	if q == a4 {
		goto q
	}
	eO = m.G0
	Y = eO - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b + 308
	cD = 20102848
	Fn9160(m, 0, Y+8, cD, Y+12, cD, 19759108, 205, 19581292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn8602(m, e+64, 19580056, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	w = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(H))) = cB
	gX = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = g3
	goto i
a2:
	cz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cA
	if cA != 0 {
		goto i
	}
	Fn2144(m, ay)
	a = m.M
	goto i
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(eM+a2))) = eN
	if q+-1 == ax {
		a5 = a3
		goto C
	}
	a4 = ax + 1
	cC = cx + -56
	if cC != 0 {
		a2 = a2 + 4
		ax = a4
		v = a3
		cx = cC
		goto aX
	}
	goto bz
bu:
	Fn8602(m, f+64, 19580056, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	x = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = cH
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	hq = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = hw
	goto j
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cG
	if cG != 0 {
		goto j
	}
	Fn2144(m, az)
	a = m.M
	goto j
by:
	A = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if A == 0 {
		goto K
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+84)))
	if e0&33554432 == 0 {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cI + 1
bA:
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cJ = h + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if e1 <= a7 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a7 + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(e2+a7<<2))) = A
	aA = 0
L:
	if -1 < aA {
		goto M
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = e5 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = e4
	if aB == 0 {
		goto bC
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if e7 == 2 {
		goto bD
	}
	e8 = 0
	e9 = m.G0
	O = e9 - 16
	m.G0 = O
	cL = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = e8
	cM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 511
	fa = *(*int32)(unsafe.Add(a, _consts[23]))
	if fa != 2 {
		goto bE
	}
	Fn4273(m, cM)
	a = m.M
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cL
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fc == fb {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	m.G0 = O + 16
bD:
	fd = *(*int32)(unsafe.Add(a, _consts[24]))
	if e6 == fd {
		goto ab
	}
	cN = 0
	fe = m.G0
	cO = 48
	l = fe - cO
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(cN)
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(ff)
	Fn11411(m, l+36, l+47)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = hE
	m.G0 = l + cO
	hF = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hI
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto O
	}
	Fn2144(m, A)
	a = m.M
O:
	if aA < 0 {
		goto br
	}
	if a6 != av {
		u = a6
		goto bs
	}
	goto q
K:
	Fn4147(m, 16960581, 569)
	a = m.M
	aA = -1
	goto L
bB:
	e3 = Fn1566(m, h, A)
	a = m.M
	aA = e3
	goto L
bC:
	P = b + 264
	aC = Fn12722(m, 8)
	a = m.M
	if aC != 0 {
		goto bF
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn11406(m, O+4)
	a = m.M
	goto N
bF:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aC))) = 19765396
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cP)
	goto M
a9:
	aE = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[12]))
	if fl < fm {
		goto bG
	}
	Fn8601(m, aE)
	a = m.M
	goto d
a8:
	fj = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fj == 0 {
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	Fn12725(m, fk)
	a = m.M
	goto d
bG:
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c0 {
		goto d
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1
	if c1 != 0 {
		goto d
	}
	Fn2144(m, aE)
	a = m.M
	goto d
ba:
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c4
	if c4 != 0 {
		goto n
	}
	Fn2144(m, aF)
	a = m.M
	goto n
bc:
	dd = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	de = 1
	if dd != 0 {
		U = de
		V = Z
		goto f
	}
	dj = de
	dk = Z
	dl = c
	goto u
bb:
	fq = m.G0
	n = fq - 16
	m.G0 = n
	switch ew & 255 {
	default:
	case 1:
		goto bH
	case 2:
		goto bI
	}
	fr = 0
	hR = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = hR
	fs = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if fs == 2 {
		R = 20510692
		goto g
	}
	ft = Fn8648(m, 20510688, n)
	a = m.M
	R = ft
g:
	fA = *(*int32)(unsafe.Add(a, uint32(R)))
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c6
	aa = Fn859(m, l0, b+340, -2147483644, c6)
	a = m.M
	if aa != 0 {
		goto l
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = fC + 88
	aG = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fB
	if aG == 0 {
		goto bJ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fE = *(*int32)(unsafe.Add(a, _consts[23]))
	if fE == 2 {
		goto bK
	}
	fF = 0
	fG = m.G0
	S = fG - 16
	m.G0 = S
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = fF
	c9 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b + 511
	fH = *(*int32)(unsafe.Add(a, _consts[23]))
	if fH != 2 {
		goto bL
	}
	Fn4273(m, c9)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = c8
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fJ == fI {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = S + 16
bK:
	fK = *(*int32)(unsafe.Add(a, _consts[24]))
	if fD == fK {
		goto aa
	}
	aH = b + 448
	da = 0
	fL = m.G0
	db = 48
	o = fL - db
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(da)
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(fM)
	Fn11411(m, o+36, o+47)
	a = m.M
	hU = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(aH))) = hX
	m.G0 = o + db
	hY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	goto l
bI:
	fx = 0
	hT = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = hT
	fy = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if fy == 2 {
		R = 20510676
		goto g
	}
	fz = Fn8648(m, 20510672, n)
	a = m.M
	R = fz
	goto g
bH:
	fu = 0
	hS = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = hS
	fv = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if fv == 2 {
		R = 20510660
		goto g
	}
	fw = Fn8648(m, 20510656, n)
	a = m.M
	R = fw
	goto g
bJ:
	T = b + 408
	aI = Fn12722(m, 8)
	a = m.M
	if aI != 0 {
		goto bM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn11406(m, S+4)
	a = m.M
	goto P
bM:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aI))) = 19765396
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+28)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dc)
	goto l
af:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if U != 0 {
		goto e
	}
	bb = V
	goto s
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fX = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn8567(m, j, fW, fX)
	a = m.M
	goto h
Y:
	fV = m.G0
	W = fV - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(W))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(W)
	Fn8594(m, 16780778, W+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eC, b, eD, bG, bH, bi, h, bI, eE, bJ, ak, eF, G, bK, eG, bL int32
	var bM, bN, eH, bO, eI, eJ, eK, eL, eM, i, eN, eO, bP, aE, eP, eQ int32
	var eR, eS, H, bQ, bR, eT, eU, eV, eW, aF, bS, eX, bT, f, eY, I int32
	var aG, bU, aH, eZ, J, bV, e0, K, al, L, aI, e1, e2, e3, bW, bX int32
	var e4, aJ, bY, bZ, e5, e6, b0, b1, aK, e7, b2, bj, e8, t, bk, e9 int32
	var fa, b3, fb, fc, fd, b4, fe, ff, fg, fh, am, b5, b6, fi, bl, aL int32
	var fj, fk, fl, b7, fm, fn, fo, aM, j, fp, an, b8, b9, fq, bm, ca int32
	var fr, fs, ft, fu, A, bn, fv, N, O, fw, fx, fy, fz, ao, cb, aN int32
	var fA, fB, fC, cc, cd, aO, ce, cf, fD, cg, fE, ch, bo, ci, fF, cj int32
	var fG, ck, fH, ap, bp, fI, u, k, cl, cm, fJ, r, aP, aq, fK, fL int32
	var cn, aQ, fM, fN, fO, fP, P, co, cp, fQ, fR, fS, fT, aR, cq, fU int32
	var cr, g, fV, Q, aS, cs, aT, R, fW, S, ct, aU, fX, fY, fZ, aV int32
	var cu, cv, cw, cx, f0, f1, f2, cy, f3, v, bq, f4, f5, cz, f6, f7 int32
	var f8, cA, f9, ga, gb, gc, ar, T, gd, B, cB, cC, ge, gf, gg, aW int32
	var l, gh, as, cD, cE, gi, br, cF, gj, gk, gl, gm, C, bs, gn, U int32
	var V, gp, gq, gr, gs, at, cG, aX, gt, gu, gv, cH, cI, aY, cJ, cK int32
	var gw, cL, gx, bt, cM, gy, cN, gz, gA, au, bu, gB, w, n, cO, cP int32
	var gC, s, aZ, av, gD, bv, a0, gE, gF, gG, W, a1, cQ, X, gH, Y int32
	var cR, a2, gI, gJ, gK, a3, cS, cT, cU, cV, gL, gM, gN, cW, cX, gO int32
	var c, cY, cZ, c0, gP, gQ, gR, gS, D, bw, gT, Z, aa, gU, gV, gW int32
	var gX, aw, c1, a4, gY, gZ, g0, c2, c3, a5, c4, c5, g1, c6, g2, bx int32
	var c7, g3, c8, g4, g5, ax, by, g6, x, o, c9, da, a6, ay, g7, bz int32
	var a7, g8, g9, ha, ab, a8, db, ac, hb, ad, dc, a9, hc, hd, he, ba int32
	var dd, de, df, dg, hf, hg, hh, dh, di, hi, d, dj, dk, dl, hj, hk int32
	var hl, hm, E, bA, hn, ae, af, ho, hp, hq, hr, az, dm, bb, hs, ht int32
	var hu, dn, do, bc, dp, dq, hv, dr, hw, bB, ds, hx, dt, hy, hz, aA int32
	var bC, hA, y, p, du, dv, bd, ag, hB, ah, aB, be, hC, hD, hE, hF int32
	var bf, dw, dx, hG, hH, hI, dy, dz, hJ, e, dA, dB, dC, hK, hL, hM int32
	var hN, F, bD, hO, ai, aj, hP, hQ, hR, hS, aC, dD, bg, hT, hU, hV int32
	var dE, dF, bh, dG, dH, hW, dI, hX, bE, dJ, hY, dK, hZ, h0, aD, bF int32
	var h1, z, q, dL, dM, dN, dO int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int64
	var iz, iA, iB, iC, iD, dP, dQ, dR, dS, iE, iF, iG, iH, iI, iJ, iK int64
	var dT, dU, dV, dW, dX, dY, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb, jc, jd, dZ, d0, d1, d2, je, jf, jg, jh, ji, jj, jk, d3, d4 int64
	var d5, d6, d7, d8, d9, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int64
	var jM, jN, jO, ea, eb, ec, ed, jP, jQ, jR, jS, jT, jU, jV, ee, ef int64
	var eg, eh, ei, ej, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, ek, el, em, en, kq, kr, ks, kt, ku, kv, kw, eo, ep, eq int64
	var er, es, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int64
	var kL, kM, kN, kO, kP, kQ, kR, et, eu, ev, ew, kS, kT, kU, kV, kW int64
	var kX, kY, ex, ey, ez, eA, eB int64
	_, _, _, _, _ = eM, fr, fs, gj, gk
	eC = m.G0
	b = eC - 416
	m.G0 = b
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bG == 2 {
		goto S
	}
	bH = bG
T:
	Fn10182(m, b+368, l2, bH&3)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bI == -1 {
		goto U
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+393))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+385))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+377))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = h5
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = bI
b:
	m.G0 = b + 416
	return
S:
	bH = eD
	goto T
U:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch eE {
	default:
	case 1:
		goto V
	case 2:
		bJ = bi
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak == 0 {
		goto c
	}
	eF = m.G0
	G = eF - 16
	m.G0 = G
	bK = Fn524(m, h, ak, 12)
	a = m.M
	if bK != 20199428 {
		i = bK
		goto W
	}
	eG = 0
	bL = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, _consts[31])) = bM
	if bM != 0 {
		goto A
	}
	Fn2144(m, 20199428)
	a = m.M
A:
	bN = 4
	eH = *(*int32)(unsafe.Add(a, uint32(ak+bN)))
	bO = 12
	eI = *(*int32)(unsafe.Add(a, uint32(eH+bO)))
	eJ = *(*int32)(unsafe.Add(a, uint32(h+bN)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+bO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eI
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = Fn4103(m, eL, 17045799, G)
	a = m.M
	i = eG
W:
	m.G0 = G + 16
	if i != 0 {
		goto X
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = eO + 88
	aE = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = eN
	if aE == 0 {
		goto Y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if eQ == 2 {
		goto Z
	}
	eR = 0
	eS = m.G0
	H = eS - 16
	m.G0 = H
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = eR
	bR = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b + 415
	eT = *(*int32)(unsafe.Add(a, _consts[23]))
	if eT != 2 {
		goto aa
	}
	Fn4273(m, bR)
	a = m.M
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bQ
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eV == eU {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = H + 16
Z:
	eW = *(*int32)(unsafe.Add(a, _consts[24]))
	if eP == eW {
		goto ab
	}
	aF = b + 256
	bS = 0
	eX = m.G0
	bT = 48
	f = eX - bT
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bS)
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(eY)
	Fn11411(m, f+36, f+47)
	a = m.M
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(aF))) = h9
	m.G0 = f + bT
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aH = b + 256
	ia = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ii
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eZ
a:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
y:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bJ)
	goto z
V:
	if bi&255 != 0 {
		goto z
	}
	bJ = 0
	goto y
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aP == 0 {
		goto C
	}
	aq = Fn2159(m, h, aP, 1)
	a = m.M
	if aq != 0 {
		goto ad
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = fL + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fK
	if aQ == 0 {
		goto ae
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	fN = *(*int32)(unsafe.Add(a, _consts[23]))
	if fN == 2 {
		goto af
	}
	fO = 0
	fP = m.G0
	P = fP - 16
	m.G0 = P
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = fO
	cp = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b + 415
	fQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if fQ != 2 {
		goto ag
	}
	Fn4273(m, cp)
	a = m.M
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = co
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fS == fR {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = P + 16
af:
	fT = *(*int32)(unsafe.Add(a, _consts[24]))
	if fM == fT {
		goto ah
	}
	aR = b + 336
	cq = 0
	fU = m.G0
	cr = 48
	g = fU - cr
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cq)
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(fV)
	Fn11411(m, g+36, g+47)
	a = m.M
	iL = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aR))) = iO
	m.G0 = g + cr
ai:
	aT = b + 336
	iP = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iS
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i4
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f1
	goto a
ak:
	fJ = m.G0
	r = fJ - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 415
	dY = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dY)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dY)%64) | base.I64_extend_i32_u(r)
	Fn8594(m, 16780435, r+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	J = b + 16
	bV = 0
	e0 = m.G0
	K = e0 - 48
	m.G0 = K
	al = Fn1648(m, bV)
	a = m.M
	if al == bV {
		goto al
	}
	L = Fn2159(m, i, al, 2)
	a = m.M
	if L != 0 {
		goto E
	}
	aI = Fn4125(m)
	a = m.M
	if aI == 0 {
		goto am
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	e2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if e2 == 2 {
		goto an
	}
	Fn8564(m, K+47)
	a = m.M
an:
	e3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e1 == e3 {
		goto ao
	}
	Fn8565(m, K+8, aI)
	a = m.M
E:
	bW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bX
	if bX != 0 {
		goto F
	}
	Fn2144(m, al)
	a = m.M
F:
	if L != 0 {
		goto ap
	}
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(e4)
	aJ = K + 8
	ij = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = il
	im = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = im
d:
	m.G0 = K + 48
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if e5 != 1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	in = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iu
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e6
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
Y:
	I = b + 256
	aG = Fn12722(m, 8)
	a = m.M
	if aG != 0 {
		goto ar
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn11406(m, H+4)
	a = m.M
	goto B
ar:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aG))) = 19765396
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bU)
	goto ac
ao:
	Fn8570(m, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8566(m, K+8)
	a = m.M
	goto E
al:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8981(m, J, L)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto d
	}
	Fn2144(m, L)
	a = m.M
	goto d
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if e7 != 0 {
		goto as
	}
	if 1073741823 < aK {
		goto G
	}
	b2 = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto G
	}
	Fn2144(m, i)
	a = m.M
G:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	e8 = m.G0
	t = e8 - 16
	m.G0 = t
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	if bj < bk {
		goto at
	}
	if bk == -1 {
		goto au
	}
	e9 = Fn4712(m)
	a = m.M
	fa = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if e9 == fa {
		goto av
	}
	if b3&255 == 3 {
		goto aw
	}
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+14)) = uint8(fb)
	Fn11401(m, t+14)
	a = m.M
aw:
	fc = Fn4710(m)
	a = m.M
	if fc != 0 {
		goto ax
	}
ay:
	fh = Fn11403(m)
	a = m.M
	am = fh
e:
	m.G0 = t + 16
	b5 = Fn2152(m, ak)
	a = m.M
	if b5 != 0 {
		goto az
	}
	b6 = b + 376
	fi = m.G0
	bl = fi - 16
	m.G0 = bl
	aL = Fn4125(m)
	a = m.M
	if aL == 0 {
		goto aA
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fk = *(*int32)(unsafe.Add(a, _consts[23]))
	if fk == 2 {
		goto aB
	}
	Fn8564(m, bl+15)
	a = m.M
aB:
	fl = *(*int32)(unsafe.Add(a, _consts[24]))
	if fj == fl {
		goto aC
	}
	Fn8565(m, b6, aL)
	a = m.M
aD:
	m.G0 = bl + 16
	iv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iy
	b7 = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b7
	fm = Fn8801(m, ak, b+288, b, 19618064)
	a = m.M
	if am == 2 {
		goto aF
	}
	fn = 0
	fo = m.G0
	aM = fo - 16
	m.G0 = aM
	j = *(*int32)(unsafe.Add(a, _consts[33]))
	if j == fn {
		goto aG
	}
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != fp {
		goto aH
	}
	an = j + 100
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	if b9 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	Fn4760(m, j)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = fq + -1
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = bm
	*(*int32)(unsafe.Add(a, _consts[6])) = bm
	Fn4763(m, j, 1, bm)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if j != ca+114856 {
		goto aJ
	}
	base.MemoryCopy(m, j, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(ca+3700))) = j
f:
	m.G0 = aM + 16
aF:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = ft + -1
	if fm != 0 {
		goto ak
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	iz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 19581032
	A = b + 368
	bn = b + 288
	fv = m.G0
	N = fv - 48
	m.G0 = N
	O = Fn1776(m)
	a = m.M
	if O == 0 {
		goto aK
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	fz = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ao = Fn3049(m, fy, fz)
	a = m.M
	if ao == 0 {
		goto aL
	}
	cb = Fn1807(m, O, ao, fx)
	a = m.M
	if -1 < cb {
		goto g
	}
	aN = Fn4125(m)
	a = m.M
	if aN == 0 {
		goto aM
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fB = *(*int32)(unsafe.Add(a, _consts[23]))
	if fB == 2 {
		goto aN
	}
	Fn8564(m, N+47)
	a = m.M
aN:
	fC = *(*int32)(unsafe.Add(a, _consts[24]))
	if fA != fC {
		goto aO
	}
	Fn8570(m, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483625
	ap = b + 288
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	fI = m.G0
	u = fI - 48
	m.G0 = u
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto aQ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cl {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cl + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bp
	cm = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	iK = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = iK
	dT = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(ap)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = dX
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = dX
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = dW
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dV
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dU
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = u + 48
	goto a
as:
	if 1073741823 < aK {
		goto c
	}
	ck = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
ax:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if b3&255 == 3 {
		goto ay
	}
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(ff)
	Fn11402(m, t+15)
	a = m.M
	fg = Fn11403(m)
	a = m.M
	am = fg
	goto e
au:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, t, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bk + 1
	b4 = 2
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fe == fd {
		am = b4
		goto e
	}
	Fn8563(m)
	a = m.M
	am = b4
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b5
	b7 = bj
	goto aE
aC:
	Fn8570(m, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8566(m, b6)
	a = m.M
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(aM))) = j
	Fn4738(m, 16915629, 16901368, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if am != 1 {
		goto f
	}
	fr = Fn4272(m)
	a = m.M
	goto f
aJ:
	Fn2361(m, j)
	a = m.M
	goto f
aS:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if fD == 0 {
		goto aP
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dS
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = dS
	iE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = dR
	iF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = dQ
	iG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = dP
	iH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = iH
	fE = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fE
	ch = b + 216
	bo = *(*int32)(unsafe.Add(a, uint32(ch)))
	if bo < 0 {
		goto aT
	}
	ci = cg
aU:
	switch ci {
	case 0, 2:
		goto h
	case 1:
		goto aV
	default:
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if fF == 0 {
		goto h
	}
	cj = b + 224
aW:
	fG = *(*int32)(unsafe.Add(a, uint32(cj)))
	Fn12725(m, fG)
	a = m.M
h:
	goto a
aL:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		goto H
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cd
	if cd != 0 {
		goto H
	}
	Fn2144(m, ao)
	a = m.M
H:
	if -1 < cb {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aO = N + 8
	iA = *(*int64)(unsafe.Add(a, uint32(aO)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = iD
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto i
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto i
	}
	Fn2144(m, O)
	a = m.M
i:
	m.G0 = N + 48
	goto aS
aO:
	Fn8565(m, N+8, aN)
	a = m.M
	goto g
aM:
	Fn8566(m, N+8)
	a = m.M
	goto g
aX:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = O
	goto i
aV:
	if bo == 0 {
		goto h
	}
	cj = b + 220
	goto aW
aT:
	ci = bo ^ -2147483648
	goto aU
aQ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 0 {
		goto I
	}
	av = Fn2159(m, h, aZ, 0)
	a = m.M
	if av != 0 {
		goto aY
	}
	gD = m.G0
	bv = gD - 16
	m.G0 = bv
	a0 = Fn4125(m)
	a = m.M
	if a0 == 0 {
		d9 = 0
		goto aZ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gF = *(*int32)(unsafe.Add(a, _consts[23]))
	if gF == 2 {
		goto a0
	}
	Fn8564(m, bv+15)
	a = m.M
a0:
	gG = *(*int32)(unsafe.Add(a, _consts[24]))
	if gE == gG {
		goto a1
	}
	Fn8565(m, b+376, a0)
	a = m.M
	d9 = 1
aZ:
	*(*int64)(unsafe.Add(a, uint32(b+368))) = d9
	m.G0 = bv + 16
	jl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if jl != 1 {
		goto a2
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jp
a3:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jt
a4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	jy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jF
	gM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gM
	goto a
a5:
	gC = m.G0
	s = gC - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(s))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 415
	d8 = 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(d8)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(d8)%64) | base.I64_extend_i32_u(s)
	Fn8594(m, 16780435, s+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8570(m, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if f2 != 0 {
		goto C
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	f3 = m.G0
	v = f3 - 16
	m.G0 = v
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	if cy < bq {
		goto a7
	}
	if bq == -1 {
		goto a8
	}
	f4 = Fn4712(m)
	a = m.M
	f5 = 0
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if f4 == f5 {
		goto a9
	}
	if cz&255 == 3 {
		goto ba
	}
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+14)) = uint8(f6)
	Fn11401(m, v+14)
	a = m.M
ba:
	f7 = Fn4710(m)
	a = m.M
	if f7 != 0 {
		goto bb
	}
bc:
	gc = Fn11403(m)
	a = m.M
	ar = gc
j:
	m.G0 = v + 16
	T = b + 368
	gd = m.G0
	B = gd - 48
	m.G0 = B
	cB = Fn2152(m, aP)
	a = m.M
	if cB != 0 {
		goto bd
	}
	Fn8616(m, B+16)
	a = m.M
	i5 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = i8
	cC = 1
be:
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	m.G0 = B + 48
	ge = Fn8801(m, aP, b+368, b+216, 19618064)
	a = m.M
	if ar == 2 {
		goto bf
	}
	gf = 0
	gg = m.G0
	aW = gg - 16
	m.G0 = aW
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	if l == gf {
		goto bg
	}
	gh = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != gh {
		goto bh
	}
	as = l + 100
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	if cE != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cD
	Fn4760(m, l)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = gi + -1
	br = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = br
	*(*int32)(unsafe.Add(a, _consts[6])) = br
	Fn4763(m, l, 1, br)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if l != cF+114856 {
		goto bj
	}
	base.MemoryCopy(m, l, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(cF+3700))) = l
k:
	m.G0 = aW + 16
bf:
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = gl + -1
	if ge != 0 {
		goto a5
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gm
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19949790
	C = b + 368
	bs = b + 216
	gn = m.G0
	U = gn - 48
	m.G0 = U
	V = Fn1776(m)
	a = m.M
	if V == 0 {
		goto bk
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(bs)))
	gs = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	at = Fn3049(m, gr, gs)
	a = m.M
	if at == 0 {
		goto bl
	}
	cG = Fn1807(m, V, at, gq)
	a = m.M
	if -1 < cG {
		goto l
	}
	aX = Fn4125(m)
	a = m.M
	if aX == 0 {
		goto bm
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gu = *(*int32)(unsafe.Add(a, _consts[23]))
	if gu == 2 {
		goto bn
	}
	Fn8564(m, U+47)
	a = m.M
bn:
	gv = *(*int32)(unsafe.Add(a, _consts[24]))
	if gt != gv {
		goto bo
	}
	Fn8570(m, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	R = b + 56
	fW = m.G0
	S = fW - 48
	m.G0 = S
	ct = Fn2163(m, aq)
	a = m.M
	if -1 < ct {
		goto bp
	}
	aU = Fn4125(m)
	a = m.M
	if aU == 0 {
		goto bq
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fY = *(*int32)(unsafe.Add(a, _consts[23]))
	if fY == 2 {
		goto br
	}
	Fn8564(m, S+47)
	a = m.M
br:
	fZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if fX == fZ {
		goto bs
	}
	Fn8565(m, S+8, aU)
	a = m.M
bt:
	aV = S + 8
	iT = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = iW
	cv = 1
bu:
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cv)
	m.G0 = S + 48
	cw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx
	if cx != 0 {
		goto J
	}
	Fn2144(m, aq)
	a = m.M
J:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if f0 == 0 {
		goto a6
	}
	goto aj
ae:
	Q = b + 336
	aS = Fn12722(m, 8)
	a = m.M
	if aS != 0 {
		goto bv
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn11406(m, P+4)
	a = m.M
	goto D
bv:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aS))) = 19765396
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+28)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cs)
	goto ai
bs:
	Fn8570(m, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(base.B2i32(ct != cu))
	cv = cu
	goto bu
bq:
	Fn8566(m, S+8)
	a = m.M
	goto bt
bb:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if cz&255 == 3 {
		goto bc
	}
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(ga)
	Fn11402(m, v+15)
	a = m.M
	gb = Fn11403(m)
	a = m.M
	ar = gb
	goto j
a8:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, v, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bq + 1
	cA = 2
	f9 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if f9 == f8 {
		ar = cA
		goto j
	}
	Fn8563(m)
	a = m.M
	ar = cA
	goto j
bd:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cB
	cC = 0
	goto be
bh:
	*(*int32)(unsafe.Add(a, uint32(aW))) = l
	Fn4738(m, 16915629, 16901368, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if ar != 1 {
		goto k
	}
	gj = Fn4272(m)
	a = m.M
	goto k
bj:
	Fn2361(m, l)
	a = m.M
	goto k
bw:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if gw != 1 {
		goto bx
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d2
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = d2
	je = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = d1
	jf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = d0
	jg = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = dZ
	jh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jh
	gx = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gx
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if bt < 0 {
		goto by
	}
	cM = cL
bz:
	switch cM {
	case 0, 2:
		goto m
	case 1:
		goto bA
	default:
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gy == 0 {
		goto m
	}
	cN = b + 8
bB:
	gz = *(*int32)(unsafe.Add(a, uint32(cN)))
	Fn12725(m, gz)
	a = m.M
m:
	goto a
bl:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		goto K
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cI
	if cI != 0 {
		goto K
	}
	Fn2144(m, at)
	a = m.M
K:
	if -1 < cG {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	aY = U + 8
	ja = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = jd
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cK
	if cK != 0 {
		goto n
	}
	Fn2144(m, V)
	a = m.M
n:
	m.G0 = U + 48
	goto bw
bo:
	Fn8565(m, U+8, aX)
	a = m.M
	goto l
bm:
	Fn8566(m, U+8)
	a = m.M
	goto l
bC:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	goto n
bx:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gA
	ji = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483626
	au = b + 288
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	gB = m.G0
	w = gB - 48
	m.G0 = w
	n = Fn12722(m, 72)
	a = m.M
	if n == 0 {
		goto bD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cO {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cO + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bu
	cP = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	jk = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = jk
	d3 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(au)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = d7
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = d7
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = d6
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = d5
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = d4
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = w + 48
	goto a
bA:
	if bt == 0 {
		goto m
	}
	cN = b + 4
	goto bB
by:
	cM = bt ^ -2147483648
	goto bz
bD:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 == 0 {
		goto L
	}
	ay = Fn2159(m, h, a6, 5)
	a = m.M
	if ay != 0 {
		goto bF
	}
	g7 = m.G0
	bz = g7 - 16
	m.G0 = bz
	a7 = Fn4125(m)
	a = m.M
	if a7 == 0 {
		ej = 0
		goto bG
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	g9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if g9 == 2 {
		goto bH
	}
	Fn8564(m, bz+15)
	a = m.M
bH:
	ha = *(*int32)(unsafe.Add(a, _consts[24]))
	if g8 == ha {
		goto bI
	}
	Fn8565(m, b+376, a7)
	a = m.M
	ej = 1
bG:
	*(*int64)(unsafe.Add(a, uint32(b+368))) = ej
	m.G0 = bz + 16
	jW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if jW != 1 {
		goto bJ
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j0
bK:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j4
bL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kg
	hg = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hg
	goto a
bM:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if gN != 0 {
		goto I
	}
	cW = b | 4
	cX = 0
	gO = m.G0
	c = gO - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cX
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	cY = Fn8818(m)
	a = m.M
	cZ = Fn2152(m, aZ)
	a = m.M
	if cZ != 0 {
		goto bN
	}
	Fn8616(m, c+72)
	a = m.M
	jG = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jJ
	c0 = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c0
	gP = Fn8801(m, aZ, c+24, c+12, 19618064)
	a = m.M
	if cY == 2 {
		goto bP
	}
	Fn4821(m, cY)
	a = m.M
bP:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = gR + -1
	if gP == gQ {
		goto bQ
	}
	Fn8600(m, 20089860, 55, c+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	X = b + 96
	gH = m.G0
	Y = gH - 48
	m.G0 = Y
	cR = Fn2163(m, av)
	a = m.M
	if -1 < cR {
		goto bR
	}
	a2 = Fn4125(m)
	a = m.M
	if a2 == 0 {
		goto bS
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gJ = *(*int32)(unsafe.Add(a, _consts[23]))
	if gJ == 2 {
		goto bT
	}
	Fn8564(m, Y+47)
	a = m.M
bT:
	gK = *(*int32)(unsafe.Add(a, _consts[24]))
	if gI == gK {
		goto bU
	}
	Fn8565(m, Y+8, a2)
	a = m.M
bV:
	a3 = Y + 8
	ju = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = jx
	cT = 1
bW:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cT)
	m.G0 = Y + 48
	cU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cU {
		goto M
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cV
	if cV != 0 {
		goto M
	}
	Fn2144(m, av)
	a = m.M
M:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if gL == 0 {
		goto bM
	}
	goto a4
a1:
	Fn8570(m, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	W = b + 288
	a1 = Fn12722(m, 8)
	a = m.M
	if a1 != 0 {
		goto bX
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	goto a3
bX:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a1))) = 19765396
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+28)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cQ)
	goto bY
bU:
	Fn8570(m, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(base.B2i32(cR != cS))
	cT = cS
	goto bW
bS:
	Fn8566(m, Y+8)
	a = m.M
	goto bV
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19938421
	D = b + 368
	bw = b + 216
	gT = m.G0
	Z = gT - 48
	m.G0 = Z
	aa = Fn1776(m)
	a = m.M
	if aa == 0 {
		goto b0
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	gX = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aw = Fn3049(m, gW, gX)
	a = m.M
	if aw == 0 {
		goto b1
	}
	c1 = Fn1807(m, aa, aw, gV)
	a = m.M
	if -1 < c1 {
		goto o
	}
	a4 = Fn4125(m)
	a = m.M
	if a4 == 0 {
		goto b2
	}
	gY = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	gZ = *(*int32)(unsafe.Add(a, _consts[23]))
	if gZ == 2 {
		goto b3
	}
	Fn8564(m, Z+47)
	a = m.M
b3:
	g0 = *(*int32)(unsafe.Add(a, _consts[24]))
	if gY != g0 {
		goto b4
	}
	Fn8570(m, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cZ
	c0 = cX
	goto bO
bQ:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = gS
	jK = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(cW))) = jK
	m.G0 = c + 112
	goto bZ
b5:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if g1 != 1 {
		goto b6
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ed
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ed
	jP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ec
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = eb
	jR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = ea
	jS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = jS
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g2
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx < 0 {
		goto b7
	}
	c7 = c6
b8:
	switch c7 {
	case 0, 2:
		goto p
	case 1:
		goto b9
	default:
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g3 == 0 {
		goto p
	}
	c8 = b + 8
ca:
	g4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	Fn12725(m, g4)
	a = m.M
p:
	goto a
b1:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c2 {
		goto N
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c3
	if c3 != 0 {
		goto N
	}
	Fn2144(m, aw)
	a = m.M
N:
	if -1 < c1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	a5 = Z + 8
	jL = *(*int64)(unsafe.Add(a, uint32(a5)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = jO
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto q
	}
	Fn2144(m, aa)
	a = m.M
q:
	m.G0 = Z + 48
	goto b5
b4:
	Fn8565(m, Z+8, a4)
	a = m.M
	goto o
b2:
	Fn8566(m, Z+8)
	a = m.M
	goto o
cb:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa
	goto q
b6:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g5
	jT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483627
	ax = b + 288
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	g6 = m.G0
	x = g6 - 48
	m.G0 = x
	o = Fn12722(m, 72)
	a = m.M
	if o == 0 {
		goto cc
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c9 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = by
	da = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	jV = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = jV
	ee = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(ax)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = ei
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = ei
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = eh
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = eg
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ef
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = da
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = x + 48
	goto a
b9:
	if bx == 0 {
		goto p
	}
	c8 = b + 4
	goto ca
b7:
	c7 = bx ^ -2147483648
	goto b8
cc:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bd == 0 {
		goto O
	}
	ag = b + 176
	hB = m.G0
	ah = hB - 48
	m.G0 = ah
	aB = Fn2159(m, h, bd, 4)
	a = m.M
	if aB != 0 {
		goto ce
	}
	be = Fn4125(m)
	a = m.M
	if be == 0 {
		goto cf
	}
	hC = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hD = *(*int32)(unsafe.Add(a, _consts[23]))
	if hD == 2 {
		goto cg
	}
	Fn8564(m, ah+47)
	a = m.M
cg:
	hE = *(*int32)(unsafe.Add(a, _consts[24]))
	if hC == hE {
		goto ch
	}
	Fn8565(m, ah+8, be)
	a = m.M
ci:
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(hF)
	bf = ah + 8
	kx = *(*int64)(unsafe.Add(a, uint32(bf)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = kA
r:
	m.G0 = ah + 48
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if hG == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	kB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kI
	hH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hH
	goto a
ck:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if hh != 0 {
		goto L
	}
	dh = b | 4
	di = 0
	hi = m.G0
	d = hi - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = di
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	dj = Fn8818(m)
	a = m.M
	dk = Fn2152(m, a6)
	a = m.M
	if dk != 0 {
		goto cl
	}
	Fn8616(m, d+72)
	a = m.M
	kh = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = kk
	dl = 1
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dl
	hj = Fn8801(m, a6, d+24, d+12, 19618064)
	a = m.M
	if dj == 2 {
		goto cn
	}
	Fn4821(m, dj)
	a = m.M
cn:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = hl + -1
	if hj == hk {
		goto co
	}
	Fn8600(m, 20089860, 55, d+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ac = b + 136
	hb = m.G0
	ad = hb - 48
	m.G0 = ad
	dc = Fn2163(m, ay)
	a = m.M
	if -1 < dc {
		goto cp
	}
	a9 = Fn4125(m)
	a = m.M
	if a9 == 0 {
		goto cq
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hd = *(*int32)(unsafe.Add(a, _consts[23]))
	if hd == 2 {
		goto cr
	}
	Fn8564(m, ad+47)
	a = m.M
cr:
	he = *(*int32)(unsafe.Add(a, _consts[24]))
	if hc == he {
		goto cs
	}
	Fn8565(m, ad+8, a9)
	a = m.M
ct:
	ba = ad + 8
	j5 = *(*int64)(unsafe.Add(a, uint32(ba)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = j8
	de = 1
cu:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(de)
	m.G0 = ad + 48
	df = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg
	if dg != 0 {
		goto P
	}
	Fn2144(m, ay)
	a = m.M
P:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if hf == 0 {
		goto ck
	}
	goto bL
bI:
	Fn8570(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	ab = b + 288
	a8 = Fn12722(m, 8)
	a = m.M
	if a8 != 0 {
		goto cv
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	goto bK
cv:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a8))) = 19765396
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+28)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(db)
	goto cw
cs:
	Fn8570(m, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(base.B2i32(dc != dd))
	de = dd
	goto cu
cq:
	Fn8566(m, ad+8)
	a = m.M
	goto ct
cx:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19581043
	E = b + 368
	bA = b + 216
	hn = m.G0
	ae = hn - 48
	m.G0 = ae
	af = Fn1776(m)
	a = m.M
	if af == 0 {
		goto cy
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	hr = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	az = Fn3049(m, hq, hr)
	a = m.M
	if az == 0 {
		goto cz
	}
	dm = Fn1807(m, af, az, hp)
	a = m.M
	if -1 < dm {
		goto s
	}
	bb = Fn4125(m)
	a = m.M
	if bb == 0 {
		goto cA
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ht = *(*int32)(unsafe.Add(a, _consts[23]))
	if ht == 2 {
		goto cB
	}
	Fn8564(m, ae+47)
	a = m.M
cB:
	hu = *(*int32)(unsafe.Add(a, _consts[24]))
	if hs != hu {
		goto cC
	}
	Fn8570(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dk
	dl = di
	goto cm
co:
	hm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = hm
	kl = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(dh))) = kl
	m.G0 = d + 112
	goto cx
cD:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hv != 1 {
		goto cE
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = en
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = en
	kq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = em
	kr = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = el
	ks = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = ek
	kt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kt
	hw = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hw
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if bB < 0 {
		goto cF
	}
	ds = dr
cG:
	switch ds {
	case 0, 2:
		goto t
	case 1:
		goto cH
	default:
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hx == 0 {
		goto t
	}
	dt = b + 8
cI:
	hy = *(*int32)(unsafe.Add(a, uint32(dt)))
	Fn12725(m, hy)
	a = m.M
t:
	goto a
cz:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto Q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto Q
	}
	Fn2144(m, az)
	a = m.M
Q:
	if -1 < dm {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	bc = ae + 8
	km = *(*int64)(unsafe.Add(a, uint32(bc)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = kp
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto u
	}
	Fn2144(m, af)
	a = m.M
u:
	m.G0 = ae + 48
	goto cD
cC:
	Fn8565(m, ae+8, bb)
	a = m.M
	goto s
cA:
	Fn8566(m, ae+8)
	a = m.M
	goto s
cJ:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = af
	goto u
cE:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hz
	ku = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483628
	aA = b + 288
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	hA = m.G0
	y = hA - 48
	m.G0 = y
	p = Fn12722(m, 72)
	a = m.M
	if p == 0 {
		goto cK
	}
	du = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < du {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = du + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bC
	dv = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	kw = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = kw
	eo = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = er
	es = *(*int64)(unsafe.Add(a, uint32(aA)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = es
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = es
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = er
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ep
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = dv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = y + 48
	goto a
cH:
	if bB == 0 {
		goto t
	}
	dt = b + 4
	goto cI
cF:
	ds = bB ^ -2147483648
	goto cG
cK:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto b
ch:
	Fn8570(m, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn8981(m, ag, aB)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto r
	}
	Fn2144(m, aB)
	a = m.M
	goto r
cf:
	Fn8566(m, ah+8)
	a = m.M
	goto ci
cj:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if hI != 0 {
		goto O
	}
	dy = b | 4
	dz = 0
	hJ = m.G0
	e = hJ - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dz
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	dA = Fn8818(m)
	a = m.M
	dB = Fn2152(m, bd)
	a = m.M
	if dB != 0 {
		goto cM
	}
	Fn8616(m, e+72)
	a = m.M
	kJ = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = kM
	dC = 1
cN:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dC
	hK = Fn8801(m, bd, e+24, e+12, 19618064)
	a = m.M
	if dA == 2 {
		goto cO
	}
	Fn4821(m, dA)
	a = m.M
cO:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = hM + -1
	if hK == hL {
		goto cP
	}
	Fn8600(m, 20089860, 55, e+111, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 19581045
	F = b + 368
	bD = b + 216
	hO = m.G0
	ai = hO - 48
	m.G0 = ai
	aj = Fn1776(m)
	a = m.M
	if aj == 0 {
		goto cR
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(bD)))
	hS = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aC = Fn3049(m, hR, hS)
	a = m.M
	if aC == 0 {
		goto cS
	}
	dD = Fn1807(m, aj, aC, hQ)
	a = m.M
	if -1 < dD {
		goto v
	}
	bg = Fn4125(m)
	a = m.M
	if bg == 0 {
		goto cT
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hU = *(*int32)(unsafe.Add(a, _consts[23]))
	if hU == 2 {
		goto cU
	}
	Fn8564(m, ai+47)
	a = m.M
cU:
	hV = *(*int32)(unsafe.Add(a, _consts[24]))
	if hT != hV {
		goto cV
	}
	Fn8570(m, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dB
	dC = dz
	goto cN
cP:
	hN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = hN
	kN = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(dy))) = kN
	m.G0 = e + 112
	goto cQ
cW:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if hW != 1 {
		goto cX
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ew
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ew
	kS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = ev
	kT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = eu
	kU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = et
	kV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kV
	hX = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hX
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if bE < 0 {
		goto cY
	}
	dJ = dI
cZ:
	switch dJ {
	case 0, 2:
		goto w
	case 1:
		goto c0
	default:
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hY == 0 {
		goto w
	}
	dK = b + 8
c1:
	hZ = *(*int32)(unsafe.Add(a, uint32(dK)))
	Fn12725(m, hZ)
	a = m.M
w:
	goto a
cS:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto R
	}
	Fn2144(m, aC)
	a = m.M
R:
	if -1 < dD {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	bh = ai + 8
	kO = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = kR
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto x
	}
	Fn2144(m, aj)
	a = m.M
x:
	m.G0 = ai + 48
	goto cW
cV:
	Fn8565(m, ai+8, bg)
	a = m.M
	goto v
cT:
	Fn8566(m, ai+8)
	a = m.M
	goto v
c2:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aj
	goto x
cX:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h0
	kW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -2147483629
	aD = b + 288
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	h1 = m.G0
	z = h1 - 48
	m.G0 = z
	q = Fn12722(m, 72)
	a = m.M
	if q == 0 {
		goto c3
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dL {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dL + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bF
	dM = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	kY = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = kY
	ex = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(aD)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = eB
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = eB
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = z + 48
	goto a
c0:
	if bE == 0 {
		goto w
	}
	dK = b + 4
	goto c1
cY:
	dJ = bE ^ -2147483648
	goto cZ
c3:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dh, b, bo, di, E, dj, bp, dk, dl, k, bq, br, dm, bs, dn, bt int32
	var do, bu, dp, bv, dq, dr, ag, ds, aA, dt, bw, du, dv, dw, bx, dx int32
	var dy, O, by, bz, dz, dA, dB, dC, bA, dD, dE, F, dF, dG, bB, aB int32
	var dH, dI, dJ, dK, T, bC, bD, dL, dM, dN, dO, a0, aC, bE, dP, g int32
	var dQ, bF, dR, bG, bH, dS, dT, U, aD, dU, z, ah, dV, V, aE, bI int32
	var aF, dW, n, dX, c, dY, dZ, aG, d0, bJ, bK, a1, d1, d2, bL, bM int32
	var bN, a2, P, bO, bP, d3, d4, bQ, bR, a3, d5, aH, bS, bT, bU, bV int32
	var d6, bW, A, d7, d8, bX, aI, d9, ea, eb, ec, W, bY, bZ, ed, ee int32
	var ef, eg, aJ, b0, eh, b1, h, ei, b2, b3, b4, ej, b5, b6, b7, Q int32
	var ek, q, b8, b9, el, em, en, eo, ep, r, ai, eq, er, e, f, aj int32
	var ca, a4, i, aK, aL, aM, cb, es, et, a5, eu, a6, cc, cd, ev, aN int32
	var a7, ce, ew, a8, ex, a9, ey, ba, ak, aO, ez, cf, al, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, X, aP, cg, aQ, j, eK, H, eL, eM int32
	var ch, ci, aR, cj, ck, cl, bb, R, aS, bc, bd, cm, cn, eN, Y, be int32
	var eO, I, G, co, eP, eQ, eR, cp, cq, eS, eT, eU, J, K, L, bf int32
	var B, cr, cs, eV, ct, eW, eX, cu, eY, eZ, e0, e1, Z, aa, ab, ac int32
	var ad, ae, cv, cw, cx, e2, e3, e4, l, cy, cz, e5, cA, cB, cC, cD int32
	var cE, e6, C, bg, cF, e7, cG, cH, cI, e8, e9, fa, bh, s, cJ, cK int32
	var fb, cL, cM, aT, aU, aV, aW, aX, aY, aZ, cN, cO, am, an, ao, ap int32
	var aq, ar, cP, cQ, o, t, p, u, v, w, cR, bi, S, cS, cT, as int32
	var bj, fc, N, x, cU, cV, fd, D, at, bk, bl, bm, cW, cX, cY, cZ int32
	var c0, au, af, av, aw, ax, ay, az, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, bn, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, c1, c2, c3, c4, c5, fQ, fR, y, d, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, c6, c7, c8, c9, f0, f1, f2, f3, f4, f5 int64
	var da, f6, f7, f8, f9, ga, db, dc, dd, de, df, dg, gb, gc int64
	_ = du
	dh = m.G0
	b = dh - 288
	m.G0 = b
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19580540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(b))) = 19581915
	di = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 287
	if di != 2 {
		goto G
	}
	ag = 20539196
H:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	aA = Fn10359(m, l2, ds)
	a = m.M
	if aA == 0 {
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dt == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = 0
	fm = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = fm
	dv = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 287
	if dv == 2 {
		bA = 20512476
		goto J
	}
	dw = 20512472
	bx = b + 176
	dx = 0
	dy = m.G0
	O = dy - 32
	m.G0 = O
	by = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dx
	bz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = by
	dz = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = dz
	fn = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = fn
	dA = *(*int32)(unsafe.Add(a, _consts[36]))
	if dA != 2 {
		goto K
	}
	Fn4273(m, bz)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = by
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if dC == dB {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = O + 32
	bA = 20512476
J:
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	F = Fn2167(m, dD, dE)
	a = m.M
	if F != 0 {
		goto L
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = dG + 88
	aB = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dF
	if aB == 0 {
		goto M
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dI = *(*int32)(unsafe.Add(a, _consts[23]))
	if dI == 2 {
		goto N
	}
	dJ = 0
	dK = m.G0
	T = dK - 16
	m.G0 = T
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dJ
	bD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b + 287
	dL = *(*int32)(unsafe.Add(a, _consts[23]))
	if dL != 2 {
		goto O
	}
	Fn4273(m, bD)
	a = m.M
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bC
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if dN == dM {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = T + 16
N:
	dO = *(*int32)(unsafe.Add(a, _consts[24]))
	if dH == dO {
		goto P
	}
	a0 = 48
	aC = b + a0
	bE = 0
	dP = m.G0
	g = dP - a0
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bE)
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(dQ)
	Fn11411(m, g+36, g+47)
	a = m.M
	fo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aC))) = fr
	m.G0 = g + a0
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aF = b + 48
	fs = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fz
	dW = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dW
b:
	m.G0 = b + 288
	return
e:
	fe = int32(uint32(af) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(fe)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ay<<8 | az&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	gb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gc
	ff = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ff
	goto b
p:
	au = cW
	af = 0
	av = cX
	aw = cY
	ax = 1
	ay = cZ
	az = c0
	goto e
i:
	cW = bk
	cX = bl
	cY = bm
	cZ = aD
	c0 = U
	goto p
f:
	bk = at
	bl = 0
	bm = 1
	goto i
R:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fd = m.G0
	D = fd - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(D))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 287
	dg = 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dg)%64) | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dg)%64) | base.I64_extend_i32_u(D)
	Fn8594(m, 16780435, D+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if U == int32(uint32(o&240)>>4) {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = Fn12723(m, 72)
	a = m.M
	if S == 0 {
		goto R
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cS {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cS + 1
W:
	cT = -1
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = cT
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(S))) = cT
	at = S
	goto f
X:
	cR = 1
	if cR <= ah {
		goto Y
	}
	bk = s
	bl = 0
	bm = cR
	goto i
c:
	if aD&1 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn10476(m, l0, ag, b)
	a = m.M
	goto b
Z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+189))
	an = *(*int32)(unsafe.Add(a, uint32(b)+185))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+181)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+177))
	if ah == -2 {
		goto aa
	}
	if ah < 1 {
		o = ap
		t = am
		p = an
		u = ao
		v = aq
		w = ar
		goto c
	}
	Fn12726(m, z)
	a = m.M
	o = ap
	t = am
	p = an
	u = ao
	v = aq
	w = ar
	goto c
q:
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		au = aT
		af = aU
		av = aV
		aw = aW
		ax = aX
		ay = aY
		az = aZ
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		au = aT
		af = aU
		av = aV
		aw = aW
		ax = aX
		ay = aY
		az = aZ
		goto e
	}
	Fn2144(m, z)
	a = m.M
	au = aT
	af = aU
	av = aV
	aw = aW
	ax = aX
	ay = aY
	az = aZ
	goto e
r:
	Fn10474(m, b+176, cI, cH)
	a = m.M
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if e8 != 1 {
		goto Z
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 4294967296
	e9 = Fn10475(m, b+88, b+148)
	a = m.M
	if e9 != 0 {
		goto T
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f8
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = Fn12723(m, 72)
	a = m.M
	if s == 0 {
		goto S
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bh
	cK = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = f9
	fb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = fb
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = cK
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cL
	if ah != -2 {
		goto X
	}
	cM = 1
	aT = s
	aU = 0
	aV = cL
	aW = cM
	aX = cM
	aY = aD
	aZ = U
	goto q
m:
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	cF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= cF {
		cG = bg
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cF + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	cG = e7
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cG
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+151)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	e3 = Fn10475(m, b+176, b+88)
	a = m.M
	if e3 != 0 {
		goto ae
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e4
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f4
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cy + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	cz = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = f5
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = e5
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = cz
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cA
	if ai == -2 {
		goto ah
	}
	if uint32(ai+-1) <= 4294967293 {
		goto ai
	}
	bk = l
	bl = cA
	bm = 1
	goto i
s:
	if ai == -2 {
		goto aj
	}
	if 4294967293 < uint32(ai+-1) {
		o = Z
		t = aa
		p = ab
		u = ac
		v = ad
		w = ae
		goto c
	}
	Fn12726(m, r)
	a = m.M
	o = Z
	t = aa
	p = ab
	u = ac
	v = ad
	w = ae
	goto c
t:
	if f != 16 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(eW)
	eX = *(*int32)(unsafe.Add(a, uint32(e)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+151)) = eX
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	eY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+81))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+154)))
	Z = e1
	aa = eY
	ab = eZ
	ac = ct
	ad = e0
	ae = cu
	goto s
ak:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8570(m, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = c9
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = c8
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = c7
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = c6
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f3
	eV = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eV
	goto b
G:
	E = b + 176
	dj = 20539192
	bp = b + 104
	dk = 0
	dl = m.G0
	k = dl - 64
	m.G0 = k
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dk
	br = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bq
	fg = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fg
	dm = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dm
	bs = 20539196
	dn = *(*int32)(unsafe.Add(a, _consts[34]))
	if dn != 2 {
		goto aq
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bs
	Fn4273(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = bq
	do = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if do == bt {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 64
	dq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dq != 0 {
		goto ap
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ag = dr
	goto H
aq:
	Fn9145(m, k+24, dj, k)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(k)+24))
	if fh == 1 {
		fi = *(*int64)(unsafe.Add(a, uint32(k)+56))
		*(*int64)(unsafe.Add(a, uint32(E)+32)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(k)+48))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(k)+40))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = fk
		fl = *(*int64)(unsafe.Add(a, uint32(k)+32))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = fl
		*(*int32)(unsafe.Add(a, uint32(E))) = 1
		goto j
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	dp = *(*int32)(unsafe.Add(a, _consts[37]))
	if dp != 0 {
		goto ar
	}
	bv = bu
as:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bv
	goto j
ar:
	bv = bs
	goto as
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = Fn12723(m, 72)
	a = m.M
	if B == 0 {
		goto ak
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cr {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cr + 1
at:
	cs = -1
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = cs
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
au:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	J = eS
	K = eT
	L = eU
	goto d
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+208))
	be = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	I = 4
	G = Fn12723(m, I)
	a = m.M
	if G == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 1145656661
	if eO != 0 {
		goto av
	}
	J = 4
	K = G
	L = I
	goto d
aw:
	j = b + 176
	eK = m.G0
	H = eK - 48
	m.G0 = H
	eL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+87)))
	if eM&16 != 0 {
		goto ax
	}
	ch = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ch {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ch + 1
ay:
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ci + 1
az:
	aR = Fn12722(m, 8)
	a = m.M
	if aR == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(aR))) = A
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aR
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cj)
	bd = ck
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	m.G0 = H + 48
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto w
	}
	Fn2144(m, A)
	a = m.M
w:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if eN != 1 {
		goto au
	}
	goto u
x:
	aQ = b + 248
	fS = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fV
	goto u
aB:
	X = b + 248
	aP = Fn12722(m, 8)
	a = m.M
	if aP != 0 {
		goto aC
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn9637(m, b+176)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9636(m, b+104, Q, 1, 0)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ek == -1 {
		goto aE
	}
	q = Fn12723(m, 72)
	a = m.M
	if q == 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	b9 = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	fP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fP
	el = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = b9
	Fn9637(m, b+104)
	a = m.M
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fR
	em = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	en = int32(*(*uint16)(unsafe.Add(a, uint32(b)+121)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b+123))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	cW = q
	cX = el
	cY = 1
	cZ = en | eo<<16
	c0 = ep
	goto p
aG:
	Fn9641(m, b+176, z)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b4 == -1 {
		cH = b2
		cI = b3
		goto r
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fO
	ej = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ej
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b6 = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aT = b2
	aU = int32(uint32(b5) >> (uint(b6) % 32))
	aV = b4
	aW = b5
	aX = b3
	aY = int32(uint32(b7) >> (uint(b6) % 32))
	aZ = b7
	goto q
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+85))))
	if d5&2 == 0 {
		goto aI
	}
	aH = *(*int32)(unsafe.Add(a, uint32(a3+440)))
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bS {
		bW = aH
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bS + 1
	A = aH
aJ:
	if A != 0 {
		goto aw
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = d8 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = d7
	if aI == 0 {
		goto aB
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ea = *(*int32)(unsafe.Add(a, _consts[23]))
	if ea == 2 {
		goto aK
	}
	eb = 0
	ec = m.G0
	W = ec - 16
	m.G0 = W
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = eb
	bZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b + 287
	ed = *(*int32)(unsafe.Add(a, _consts[23]))
	if ed != 2 {
		goto aL
	}
	Fn4273(m, bZ)
	a = m.M
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bY
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if ef == ee {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = W + 16
aK:
	eg = *(*int32)(unsafe.Add(a, _consts[24]))
	if d9 == eg {
		goto an
	}
	aJ = b + 248
	b0 = 0
	eh = m.G0
	b1 = 48
	h = eh - b1
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(b0)
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(ei)
	Fn11411(m, h+36, h+47)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fM
	m.G0 = h + b1
	goto x
L:
	if F != 20198636 {
		goto aM
	}
	bL = 0
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto A
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bN
	if bN != 0 {
		goto A
	}
	Fn2144(m, F)
	a = m.M
A:
	if bL != 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = Fn12723(m, 72)
	a = m.M
	if P == 0 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bO + 1
aO:
	bP = -1
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
M:
	V = b + 48
	aE = Fn12722(m, 8)
	a = m.M
	if aE != 0 {
		goto aP
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bG == 2 {
		goto aQ
	}
	bH = bG
aR:
	if bH&1 == 0 {
		goto aS
	}
	if bF&255 == 0 {
		goto aH
	}
aS:
	if bF&255 != 0 {
		goto B
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((dS+-1)&255) {
		goto B
	}
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dT)
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn10343(m, b+176, l2, 1, 0)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dU != -1 {
		goto aD
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ah == -2 {
		goto aG
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cH = dV
	cI = z
	goto r
K:
	Fn8670(m, dw, O+8)
	a = m.M
	goto n
O:
	Fn11406(m, T+4)
	a = m.M
	goto o
aQ:
	bH = dR
	goto aR
aP:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aE))) = 19765396
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+28)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bI)
	goto Q
aT:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fI
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto b
	}
	Fn2144(m, F)
	a = m.M
	goto b
aM:
	n = b + 176
	dX = m.G0
	c = dX - 80
	m.G0 = c
	Fn9706(m, c+8, F)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if fA != 1 {
		goto aU
	}
	fB = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fD
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bn
	a1 = 1
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	m.G0 = c + 80
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if d1 != 0 {
		goto aT
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bL = base.B2i32(d2 == bw)
	goto aN
aV:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	if !(4294967295 < uint64(bn)) {
		*(*uint32)(unsafe.Add(a, uint32(n)+4)) = uint32(bn)
		a1 = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	dY = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if dY != 0 {
		goto aW
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dZ
	fE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fE
	aG = Fn12722(m, 12)
	a = m.M
	if aG == 0 {
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = d0
	fF = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aG))) = fF
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aG
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bJ)
	a1 = bK
	goto C
y:
	A = bW
	goto aJ
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	bU = Fn12692(m, bT, 46)
	a = m.M
	if bU != 0 {
		goto aX
	}
	bV = bT
aY:
	d6 = Fn3052(m, bV)
	a = m.M
	bW = d6
	goto y
aX:
	bV = bU + 1
	goto aY
aL:
	Fn11406(m, W+4)
	a = m.M
	goto z
aE:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == -2 {
		goto aZ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = r
	f = eq
a0:
	aj = b + 88
	if f == 0 {
		goto D
	}
	ca = f + -7
	if uint32(f) < uint32(ca) {
		goto a1
	}
	a4 = ca
a2:
	i = 0
a3:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
	aL = base.I32_extend8_s(aK)
	if aL < 0 {
		goto a4
	}
	if ((e+3)&-4-e-i)&3 != 0 {
		goto a5
	}
	if uint32(a4) <= uint32(i) {
		ak = i
		goto E
	}
	aM = i
a6:
	cb = e + aM
	es = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	et = *(*int32)(unsafe.Add(a, uint32(cb)))
	if (es|et)&-2139062144 != 0 {
		ak = aM
		goto E
	}
	a5 = aM + 8
	if uint32(a5) < uint32(a4) {
		aM = a5
		goto a6
	}
	ak = a5
E:
	if uint32(f) <= uint32(ak) {
		al = ak
		goto g
	}
	aO = ak
a7:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(e+aO))))
	if ez < 0 {
		al = aO
		goto g
	}
	cf = aO + 1
	if f != cf {
		aO = cf
		goto a7
	}
D:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
a8:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eA == 1 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10474(m, b+176, eB, eC)
	a = m.M
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if eD == 1 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+189))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+185))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+181)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+177))
	Z = eH
	aa = eE
	ab = eF
	ac = eG
	ad = eI
	ae = eJ
	goto s
aZ:
	er = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = r + 16
	f = er
	goto a0
a1:
	a4 = 0
	goto a2
g:
	if uint32(al) < uint32(f) {
		i = al
		goto a3
	}
	goto D
a5:
	al = i + 1
	goto g
a4:
	y = 1103806595072
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[43]))))
	switch eu + -2 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
		d = y
	}
a:
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = d | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	goto a8
k:
	al = ba + 1
	goto g
h:
	a9 = i + 2
	if uint32(f) <= uint32(a9) {
		d = 0
		goto a
	}
	ey = int32(*(*int8)(unsafe.Add(a, uint32(e+a9))))
	if ey <= -65 {
		ba = a9
		goto k
	}
	d = 2203318222848
	goto a
bc:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e+cd))))
	switch aK + -240 {
	case 0:
		goto bd
	default:
	case 4:
		goto be
	}
	if 2 < uint32((aL+15)&255) {
		d = y
		goto a
	}
	if a7 < -64 {
		goto l
	}
	d = y
	goto a
bf:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(e+cc))))
	switch aK + -224 {
	case 0:
		goto bg
	default:
	case 13:
		goto bh
	}
	if uint32((aL+31)&255) < 12 {
		goto bi
	}
	if aL&-2 != -18 {
		d = y
		goto a
	}
	if aN < -64 {
		goto h
	}
	d = y
	goto a
bj:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(e+a6))))
	if -65 < ev {
		d = y
		goto a
	}
	ba = a6
	goto k
bb:
	cd = i + 1
	if uint32(cd) < uint32(f) {
		goto bc
	}
	d = 0
	goto a
ba:
	cc = i + 1
	if uint32(cc) < uint32(f) {
		goto bf
	}
	d = 0
	goto a
a9:
	a6 = i + 1
	if uint32(a6) < uint32(f) {
		goto bj
	}
	d = 0
	goto a
bh:
	if -97 < aN {
		d = y
		goto a
	}
	goto h
bg:
	if aN&-32 == -96 {
		goto h
	}
	d = y
	goto a
bi:
	if aN < -64 {
		goto h
	}
	d = y
	goto a
l:
	ce = i + 2
	if uint32(ce) < uint32(f) {
		goto bk
	}
	d = 0
	goto a
be:
	if -113 < a7 {
		d = y
		goto a
	}
	goto l
bd:
	if uint32((a7+112)&255) < 48 {
		goto l
	}
	d = y
	goto a
bk:
	ew = int32(*(*int8)(unsafe.Add(a, uint32(e+ce))))
	if !(ew <= -65) {
		d = 2203318222848
		goto a
	}
	a8 = i + 3
	if uint32(f) <= uint32(a8) {
		d = 0
		goto a
	}
	ex = int32(*(*int8)(unsafe.Add(a, uint32(e+a8))))
	if ex < -64 {
		ba = a8
		goto k
	}
	d = 3302829850624
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aP))) = 19765396
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+28)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cg)
	goto x
bl:
	Fn8633(m, 1, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = 0
	cl = Fn3114(m, A, H+44)
	a = m.M
	if cl == 0 {
		Fn8616(m, H+8)
		a = m.M
		fW = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = fW
		bb = H + 16
		fX = *(*int64)(unsafe.Add(a, uint32(bb)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(bb)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(bb)+16))
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = fZ
		bd = 1
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if R != 0 {
		goto bm
	}
	bc = 1
F:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	bd = 0
	goto v
bm:
	aS = Fn12722(m, R)
	a = m.M
	if aS == 0 {
		goto bl
	}
	if R == 0 {
		bc = aS
		goto F
	}
	base.MemoryCopy(m, aS, cl, R)
	bc = aS
	goto F
av:
	if be == 0 {
		goto bn
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if co == 0 {
		goto bo
	}
	m.T0[co].(func(*base.Module, int32))(m, be)
	a = m.M
bo:
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if eP != 0 {
		goto bp
	}
	J = 4
	K = G
	L = I
	goto d
bn:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[12]))
	if eQ < eR {
		goto bq
	}
	Fn8601(m, Y)
	a = m.M
	J = 4
	K = G
	L = I
	goto d
bp:
	Fn12726(m, be)
	a = m.M
	J = 4
	K = G
	L = I
	goto d
bq:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(cp <= 1073741823) {
		J = 4
		K = G
		L = I
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		J = 4
		K = G
		L = I
		goto d
	}
	Fn2144(m, Y)
	a = m.M
	J = 4
	K = G
	L = I
	goto d
aj:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		o = Z
		t = aa
		p = ab
		u = ac
		v = ad
		w = ae
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		o = Z
		t = aa
		p = ab
		u = ac
		v = ad
		w = ae
		goto c
	}
	Fn2144(m, r)
	a = m.M
	o = Z
	t = aa
	p = ab
	u = ac
	v = ad
	w = ae
	goto c
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	e6 = m.G0
	C = e6 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(C))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 287
	da = 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(da)%64) | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(da)%64) | base.I64_extend_i32_u(C)
	Fn8594(m, 16780435, C+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		at = l
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		at = l
		goto f
	}
	Fn2144(m, r)
	a = m.M
	cD = 0
	cE = 1
	au = l
	af = cD
	av = cD
	aw = cE
	ax = cE
	ay = aD
	az = U
	goto e
ai:
	Fn12726(m, r)
	a = m.M
	at = l
	goto f
aa:
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		o = ap
		t = am
		p = an
		u = ao
		v = aq
		w = ar
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		o = ap
		t = am
		p = an
		u = ao
		v = aq
		w = ar
		goto c
	}
	Fn2144(m, z)
	a = m.M
	o = ap
	t = am
	p = an
	u = ao
	v = aq
	w = ar
	goto c
Y:
	Fn12726(m, z)
	a = m.M
	at = s
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if p&192 == 128 {
		Fn10476(m, l0, ag, b)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 2147483751
	as = b + 176
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	fc = m.G0
	N = fc - 48
	m.G0 = N
	x = Fn12722(m, 72)
	a = m.M
	if x == 0 {
		goto br
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bj
	cV = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cV
	ga = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ga
	db = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = de
	df = *(*int64)(unsafe.Add(a, uint32(as)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = df
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = df
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = de
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dd
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = N + 48
	goto b
br:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fi, b, bm, cy, fj, bn, fk, W, cz, x, fl, t, bo, cA, cB, cC int32
	var cD, fm, i, cE, y, fn, cF, aq, z, fo, cG, cH, fp, ar, fq, bp int32
	var aU, bq, cI, fr, br, fs, X, cJ, A, ft, u, bs, fu, fv, j, cK int32
	var B, fw, cL, as, C, fx, cM, cN, fy, at, fz, bt, aV, ac, cO, fA int32
	var n, cP, aW, fB, fC, fD, aX, cQ, cR, au, cS, av, fE, c, D, fF int32
	var fG, o, fH, cT, aw, E, fI, cU, cV, fJ, ax, fK, bu, fL, fM, cW int32
	var cX, fN, F, cY, aY, fO, fP, fQ, fR, bv, cZ, fS, fT, c0, aZ, bw int32
	var bx, c1, c2, c3, c4, ay, by, c5, az, fU, d, G, fV, fW, p, fX int32
	var c6, aA, H, fY, c7, c8, fZ, aB, f0, bz, f1, f2, f3, c9, da, f4 int32
	var I, db, a0, f5, f6, f7, f8, bA, dc, f9, ga, dd, bB, a1, de, gb int32
	var Y, bC, df, bD, dg, gc, dh, bE, bF, gd, ge, gf, gg, gh, bG, di int32
	var bH, dj, dk, gi, gj, ad, ae, aC, dl, dm, dn, do, dp, bI, a2, gk int32
	var gl, dq, dr, ds, bJ, bK, bL, af, gm, q, dt, du, a3, gn, gp, gq int32
	var a4, dv, dw, aD, dx, aE, gr, e, J, gs, gt, r, gu, dy, aF, K int32
	var gv, dz, dA, gw, aG, gx, bM, gy, gz, dB, dC, gA, L, dD, a5, gB int32
	var gC, gD, gE, bN, dE, gF, gG, dF, a6, bO, bP, dG, dH, dI, dJ, aH int32
	var bQ, dK, aI, gH, f, N, gI, gJ, s, gK, dL, aJ, O, gL, dM, dN int32
	var gM, aK, gN, bR, gO, gP, gQ, dO, dP, gR, P, dQ, a7, gS, gT, gU int32
	var gV, bS, dR, gW, gX, dS, bT, a8, dT, gY, Z, bU, dU, bV, dV, gZ int32
	var dW, bW, bX, g0, g1, g2, g3, g4, bY, dX, bZ, dY, dZ, g5, g6, ag int32
	var ah, aL, d0, d1, d2, d3, d4, b0, a9, g7, g8, d5, d6, d7, b1, b2 int32
	var b3, g9, d8, ha, hb, d9, ba, hc, hd, he, hf, ai, ea, eb, hg, hh int32
	var hi, hj, bb, ec, hk, ed, g, hl, ee, hm, hn, ef, bc, ho, hp, hq int32
	var hr, aj, eg, eh, hs, ht, hu, hv, bd, ei, hw, ej, h, hx, b4, b5 int32
	var ek, el, em, en, aM, b6, eo, Q, hy, v, b7, ep, eq, er, es, hz int32
	var k, et, R, hA, eu, aN, S, hB, ev, ew, hC, aO, hD, b8, hE, be int32
	var ex, ey, hF, aa, b9, ez, ca, eA, hG, eB, cb, cc, hH, hI, hJ, hK int32
	var hL, cd, eC, ce, eD, eE, hM, hN, ak, al, aP, eF, eG, eH, eI, eJ int32
	var cf, bf, hO, hP, eK, eL, eM, cg, ch, ci, cj, ck, eN, eO, eP, eQ int32
	var aQ, cl, eR, T, hQ, w, cm, hR, hS, l, eS, U, hT, eT, aR, V int32
	var hU, eU, eV, hV, aS, hW, cn, hX, bg, eW, eX, hY, ab, co, eY, cp int32
	var eZ, hZ, e0, cq, cr, h0, h1, h2, h3, h4, cs, e1, ct, e2, e3, h5 int32
	var h6, am, an, aT, e4, e5, e6, e7, e8, cu, bh, h7, h8, e9, fa, fb int32
	var cv, cw, cx, ao, bi, fc, bj, h9, ap, bk, fd, bl, ia, fe, ff, fg int32
	var fh int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int64
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int64
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL int64
	var kM, kN int64
	fi = m.G0
	b = fi - 256
	m.G0 = b
	switch l1 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	cy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cy {
		bn = bm
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cy + 1
	fj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = fj
ab:
	fk = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 255
	x = b + 88
	fl = m.G0
	t = fl - 80
	m.G0 = t
	bo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if uint32(cA) < uint32(cC) {
		goto ac
	}
	cD = cC
ad:
	if uint32(cD) <= uint32(bo) {
		bp = W
		goto ae
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	i = *(*int32)(unsafe.Add(a, uint32(fm+bo<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cE + 1
af:
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bo + 1
	fn = *(*int32)(unsafe.Add(a, uint32(x)+24))
	Fn10768(m, t, fn)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if cF != -1 {
		goto ag
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		ar = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
	if aq == 1073741823 {
		ar = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		ar = i
		goto b
	}
	Fn2144(m, i)
	a = m.M
	ar = i
b:
	fq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fq + 1
	bp = ar
ae:
	m.G0 = t + 80
	if bp == 0 {
		goto ah
	}
	aU = Fn12723(m, 16)
	a = m.M
	if aU != 0 {
		goto ai
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8570(m, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8570(m, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
r:
	Fn2144(m, l2)
	a = m.M
	goto a
al:
	Fn10774(m, l0+8, l3, ee)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fg {
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fh
	if fh != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bl = b + 216
	kG = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(bl)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = kN
	ia = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ia
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	fe = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fe {
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ff
	if ff == 0 {
		goto r
	}
	goto a
am:
	ap = b + 216
	bk = Fn12722(m, 8)
	a = m.M
	if bk != 0 {
		goto an
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10774(m, l0+8, l3, d8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bj = b + 176
	ky = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(bj)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = kF
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h9
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ap:
	ao = b + 176
	bi = Fn12722(m, 8)
	a = m.M
	if bi != 0 {
		goto aq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e4 != -1 {
		goto ar
	}
	cv = am
	cw = an
	cx = aT
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e4
	kv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kx
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt
	eP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	eQ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eQ
	kg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kj
	aQ = eP
	cl = eQ
	eR = aV
at:
	T = b + 120
	hQ = m.G0
	w = hQ - 80
	m.G0 = w
	cm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(hR) <= uint32(cm) {
		cn = 0
		goto au
	}
	hS = *(*int32)(unsafe.Add(a, uint32(T)))
	l = *(*int32)(unsafe.Add(a, uint32(hS+cm<<2+16)))
	eS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eS + 1
av:
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cm + 1
	hT = *(*int32)(unsafe.Add(a, uint32(T)+24))
	Fn10768(m, w, hT)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(w)))
	if eT != -1 {
		goto aw
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		aS = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR + 1
	if aR == 1073741823 {
		aS = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		aS = l
		goto d
	}
	Fn2144(m, l)
	a = m.M
	aS = l
d:
	hW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hW + 1
	cn = aS
au:
	m.G0 = w + 80
	if cn == 0 {
		goto ax
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ != hX {
		cs = eR
		goto v
	}
	bg = b + 156
	eW = 1
	eX = 4
	hY = m.G0
	ab = hY - 16
	m.G0 = ab
	co = eW + aQ
	if uint32(eW) <= uint32(co) {
		goto ay
	}
	eY = 0
	Fn8633(m, eY, eY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cj = 4
	ck = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if eN <= 1073741823 {
		goto aA
	}
	am = X
	an = cj
	aT = 0
	goto c
e:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eF != -1 {
		goto aB
	}
	cg = ak
	ch = al
	ci = aP
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eF
	kd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kf
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp
	em = 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aU
	en = 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = en
	jY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j1
	aM = em
	b6 = en
	eo = aU
aC:
	Q = b + 120
	hy = m.G0
	v = hy - 80
	m.G0 = v
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	if uint32(ep) < uint32(er) {
		goto aD
	}
	es = er
aE:
	if uint32(es) <= uint32(b7) {
		b8 = 0
		goto aF
	}
	hz = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	k = *(*int32)(unsafe.Add(a, uint32(hz+b7<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < et {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = et + 1
aG:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b7 + 1
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	Fn10768(m, v, hA)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(v)))
	if eu != -1 {
		goto aH
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		aO = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
	if aN == 1073741823 {
		aO = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		aO = k
		goto f
	}
	Fn2144(m, k)
	a = m.M
	aO = k
f:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = hD + 1
	b8 = aO
aF:
	m.G0 = v + 80
	if b8 == 0 {
		goto aI
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aM != hE {
		cd = eo
		goto x
	}
	be = b + 156
	ex = 1
	ey = 4
	hF = m.G0
	aa = hF - 16
	m.G0 = aa
	b9 = ex + aM
	if uint32(ex) <= uint32(b9) {
		goto aJ
	}
	ez = 0
	Fn8633(m, ez, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b4 = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ek = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ek <= 1073741823 {
		goto aK
	}
	ak = W
	al = b4
	aP = 0
	goto e
aa:
	ee = Fn571(m, l2)
	a = m.M
	if ee != 0 {
		goto al
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = hn + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = hm
	if bc == 0 {
		goto am
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hp = *(*int32)(unsafe.Add(a, _consts[23]))
	if hp == 2 {
		goto aL
	}
	hq = 0
	hr = m.G0
	aj = hr - 16
	m.G0 = aj
	eg = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = hq
	eh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = b + 255
	hs = *(*int32)(unsafe.Add(a, _consts[23]))
	if hs != 2 {
		goto aM
	}
	Fn4273(m, eh)
	a = m.M
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eg
	hu = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if hu == ht {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = aj + 16
aL:
	hv = *(*int32)(unsafe.Add(a, _consts[24]))
	if ho == hv {
		goto aj
	}
	bd = b + 216
	ei = 0
	hw = m.G0
	ej = 48
	h = hw - ej
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ei)
	hx = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(hx)
	Fn11411(m, h+36, h+47)
	a = m.M
	jU = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(bd))) = jX
	m.G0 = h + ej
	goto s
Z:
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d8 = Fn571(m, g9)
	a = m.M
	if d8 != 0 {
		goto ao
	}
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	d9 = hb + 88
	ba = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ha
	if ba == 0 {
		goto ap
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hd = *(*int32)(unsafe.Add(a, _consts[23]))
	if hd == 2 {
		goto aN
	}
	he = 0
	hf = m.G0
	ai = hf - 16
	m.G0 = ai
	ea = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = he
	eb = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b + 255
	hg = *(*int32)(unsafe.Add(a, _consts[23]))
	if hg != 2 {
		goto aO
	}
	Fn4273(m, eb)
	a = m.M
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ea
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if hi == hh {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = ai + 16
aN:
	hj = *(*int32)(unsafe.Add(a, _consts[24]))
	if hc == hj {
		goto ak
	}
	bb = b + 176
	ec = 0
	hk = m.G0
	ed = 48
	g = hk - ed
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ec)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(ec)
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(hl)
	Fn11411(m, g+36, g+47)
	a = m.M
	jQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(bb))) = jT
	m.G0 = g + ed
	goto t
Y:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	gm = m.G0
	q = gm - 80
	m.G0 = q
	dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dt + 1
aP:
	du = Fn571(m, af)
	a = m.M
	if du != 0 {
		goto aQ
	}
	a3 = Fn4125(m)
	a = m.M
	if a3 == 0 {
		goto aR
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gp = *(*int32)(unsafe.Add(a, _consts[23]))
	if gp == 2 {
		goto aS
	}
	Fn8564(m, q+79)
	a = m.M
aS:
	gq = *(*int32)(unsafe.Add(a, _consts[24]))
	if gn == gq {
		goto aT
	}
	Fn8565(m, q+40, a3)
	a = m.M
aU:
	a4 = q + 40
	jc = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(q))) = jf
	Fn8600(m, 19764736, 35, q, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
aV:
	fA = m.G0
	n = fA - 80
	m.G0 = n
	cP = Fn571(m, ac)
	a = m.M
	if cP != 0 {
		goto aW
	}
	aW = Fn4125(m)
	a = m.M
	if aW == 0 {
		goto aX
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fC = *(*int32)(unsafe.Add(a, _consts[23]))
	if fC == 2 {
		goto aY
	}
	Fn8564(m, n+79)
	a = m.M
aY:
	fD = *(*int32)(unsafe.Add(a, _consts[24]))
	if fB == fD {
		goto aZ
	}
	Fn8565(m, n+40, aW)
	a = m.M
a0:
	aX = n + 40
	iy = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(n))) = iB
	Fn8600(m, 19764688, 29, n, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= cI {
		br = bq
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cI + 1
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = fr
a1:
	fs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cJ
	in = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 255
	A = b + 88
	ft = m.G0
	u = ft - 80
	m.G0 = u
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(fu) <= uint32(bs) {
		bt = X
		goto a2
	}
	fv = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(fv+bs<<2+16)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cK + 1
a3:
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bs + 1
	fw = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Fn10768(m, u, fw)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if cL != -1 {
		goto a4
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		at = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
	if as == 1073741823 {
		at = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		at = j
		goto g
	}
	Fn2144(m, j)
	a = m.M
	at = j
g:
	fz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fz + 1
	bt = at
a2:
	m.G0 = u + 80
	if bt == 0 {
		goto az
	}
	aV = Fn12723(m, 16)
	a = m.M
	if aV != 0 {
		goto as
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cD = cA
	goto ad
ag:
	z = t + 48
	ie = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ii
	fo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto A
	}
	Fn2144(m, i)
	a = m.M
A:
	fp = *(*int32)(unsafe.Add(a, uint32(y)))
	if fp == -1 {
		goto a5
	}
	Fn9637(m, y)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	ij = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = il
	im = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = im
	ar = 0
	goto b
a4:
	C = u + 48
	iq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = is
	it = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = it
	fx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto B
	}
	Fn2144(m, j)
	a = m.M
B:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if fy == -1 {
		goto a6
	}
	Fn9637(m, B)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	iu = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = ix
	at = 0
	goto g
a7:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cS
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iE
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 255
	av = b + 16
	fE = m.G0
	c = fE - 80
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(av)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn8673(m, c+40, fF)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	switch fG {
	case 0:
		goto a8
	default:
	case 2:
		goto a9
	}
	iF = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = iI
	Fn8600(m, 19765996, 34, c, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn8570(m, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cQ {
		goto C
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR
	if cR != 0 {
		goto C
	}
	Fn2144(m, ac)
	a = m.M
C:
	m.G0 = n + 80
	goto a7
aX:
	Fn8566(m, n+40)
	a = m.M
	goto a0
h:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dl != -1 {
		goto ba
	}
	bJ = aC
	bK = ae
	bL = ad
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dl
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jb
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bu
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	iR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iT
	ay = c3
	by = c4
	c5 = aZ
bc:
	az = b + 88
	fU = m.G0
	d = fU - 80
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(az)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn8673(m, d+40, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	switch fW {
	case 0:
		goto bd
	default:
	case 2:
		goto be
	}
	iU = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = iX
	Fn8600(m, 19765996, 34, d, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bw = 4
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if c1 <= 1073741823 {
		goto bg
	}
	ad = au
	ae = bw
	aC = 0
	goto h
bh:
	if bu == 0 {
		goto bf
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM != -1 {
		goto bi
	}
	cW = b + 88
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fN = m.G0
	F = fN - 48
	m.G0 = F
	cY = Fn503(m, cX, 0)
	a = m.M
	if -1 < cY {
		c0 = cY
		goto bj
	}
	aY = Fn4125(m)
	a = m.M
	if aY == 0 {
		goto bk
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fP = *(*int32)(unsafe.Add(a, _consts[23]))
	if fP == 2 {
		goto bl
	}
	Fn8564(m, F+47)
	a = m.M
bl:
	fQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if fO == fQ {
		goto bm
	}
	Fn8565(m, F+8, aY)
	a = m.M
bn:
	fR = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if fR != 1 {
		goto bo
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if cZ != 0 {
		goto bp
	}
	Fn4105(m, bv)
	a = m.M
bq:
	Fn4155(m, cX)
	a = m.M
	c0 = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cW))) = c0
	m.G0 = F + 48
bi:
	aZ = Fn12723(m, 16)
	a = m.M
	if aZ != 0 {
		goto bb
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = c + 80
	goto bh
a8:
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+16))
	Fn10768(m, c, fH)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT != -1 {
		goto br
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		ax = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	if aw == 1073741823 {
		ax = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		ax = o
		goto i
	}
	Fn2144(m, o)
	a = m.M
	ax = o
i:
	fK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fK + 1
	bu = ax
	goto E
a9:
	bu = 0
	goto E
br:
	E = c + 48
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = iM
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto F
	}
	Fn2144(m, o)
	a = m.M
F:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fJ == -1 {
		goto bs
	}
	Fn9637(m, D)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	iN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = iQ
	ax = 0
	goto i
bm:
	Fn8570(m, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8566(m, F+8)
	a = m.M
	goto bn
bp:
	fS = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	fT = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	Fn8567(m, cZ, fS, fT)
	a = m.M
	goto bq
bo:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = c2
	if c2 != 0 {
		ad = au
		ae = bw
		aC = 0
		goto h
	}
	Fn2144(m, bx)
	a = m.M
	ad = au
	ae = bw
	aC = 0
	goto h
bt:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dk
	if dk != 0 {
		goto G
	}
	Fn2144(m, bH)
	a = m.M
G:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = ay
	ae = gj
	aC = gi
	goto h
bu:
	if bz == 0 {
		goto bt
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay != f1 {
		bG = c5
		goto H
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 != -1 {
		goto bv
	}
	c9 = b + 156
	da = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f4 = m.G0
	I = f4 - 48
	m.G0 = I
	db = Fn503(m, da, 0)
	a = m.M
	if -1 < db {
		dd = db
		goto bw
	}
	a0 = Fn4125(m)
	a = m.M
	if a0 == 0 {
		goto bx
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if f6 == 2 {
		goto by
	}
	Fn8564(m, I+47)
	a = m.M
by:
	f7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f5 == f7 {
		goto bz
	}
	Fn8565(m, I+8, a0)
	a = m.M
bA:
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if f8 != 1 {
		goto bB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if dc != 0 {
		goto bC
	}
	Fn4105(m, bA)
	a = m.M
bD:
	Fn4155(m, da)
	a = m.M
	dd = 0
bw:
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = dd
	m.G0 = I + 48
bv:
	bB = 4
	a1 = b + bB
	de = 1
	gb = m.G0
	Y = gb - 16
	m.G0 = Y
	bC = de + ay
	if uint32(de) <= uint32(bC) {
		goto bE
	}
	df = 0
	Fn8633(m, df, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = d + 80
	goto bu
bd:
	p = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+16))
	Fn10768(m, d, fX)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 != -1 {
		goto bF
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		aB = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	if aA == 1073741823 {
		aB = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		aB = p
		goto j
	}
	Fn2144(m, p)
	a = m.M
	aB = p
j:
	f0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f0 + 1
	bz = aB
	goto I
be:
	bz = 0
	goto I
bF:
	H = d + 48
	iY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = i1
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto J
	}
	Fn2144(m, p)
	a = m.M
J:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if fZ == -1 {
		goto bG
	}
	Fn9637(m, G)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(G))) = c6
	i2 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = i5
	aB = 0
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(bG+by))) = bz
	di = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	ay = di
	by = by + 4
	c5 = bG
	goto bc
bz:
	Fn8570(m, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8566(m, I+8)
	a = m.M
	goto bA
bC:
	f9 = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	ga = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	Fn8567(m, dc, f9, ga)
	a = m.M
	goto bD
bB:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bG = gh
	goto H
bE:
	bD = 4
	dg = *(*int32)(unsafe.Add(a, uint32(a1)))
	gc = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dh = dg << 1
	if uint32(bC) < uint32(dh) {
		goto bI
	}
	bE = bC
bJ:
	if uint32(bE) < uint32(bD) {
		goto bK
	}
	bF = bE
bL:
	Fn8635(m, Y+bD, dg, gc, bF, bB, bB)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if gd != 1 {
		goto bM
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, ge, gf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bE = dh
	goto bJ
bK:
	bF = bD
	goto bL
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = gg
	m.G0 = Y + 16
	goto bH
ba:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i8
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad == 0 {
		goto bN
	}
	dp = ad
	bI = ae
bO:
	a2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[12]))
	if gk < gl {
		goto bP
	}
	Fn8601(m, a2)
	a = m.M
n:
	ds = dp + -1
	if ds != 0 {
		dp = ds
		bI = bI + 4
		goto bO
	}
bN:
	if aC == 0 {
		bJ = do
		bK = dn
		bL = dm
		goto D
	}
	Fn12726(m, ae)
	a = m.M
	bJ = do
	bK = dn
	bL = dm
	goto D
bP:
	dq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr
	if dr != 0 {
		goto n
	}
	Fn2144(m, a2)
	a = m.M
	goto n
bQ:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ji
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 255
	aE = b + 16
	gr = m.G0
	e = gr - 80
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	Fn8673(m, e+40, gs)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	switch gt {
	case 0:
		goto bR
	default:
	case 2:
		goto bS
	}
	jj = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = jm
	Fn8600(m, 19766048, 40, e, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8570(m, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto K
	}
	Fn2144(m, af)
	a = m.M
K:
	m.G0 = q + 80
	goto bQ
aR:
	Fn8566(m, q+40)
	a = m.M
	goto aU
k:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d0 != -1 {
		goto bT
	}
	b1 = aL
	b2 = ah
	b3 = ag
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d0
	jN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jP
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(a6))) = bM
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	jv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	aH = dI
	bQ = dJ
	dK = a6
bV:
	aI = b + 88
	gH = m.G0
	f = gH - 80
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(aI)))
	Fn8673(m, f+40, gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	switch gJ {
	case 0:
		goto bW
	default:
	case 2:
		goto bX
	}
	jy = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(f))) = jB
	Fn8600(m, 19766048, 40, f, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	bO = 4
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dG <= 1073741823 {
		goto bZ
	}
	ag = aD
	ah = bO
	aL = 0
	goto k
b0:
	if bM == 0 {
		goto bY
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz != -1 {
		goto b1
	}
	dB = b + 88
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gA = m.G0
	L = gA - 48
	m.G0 = L
	dD = Fn503(m, dC, 0)
	a = m.M
	if -1 < dD {
		dF = dD
		goto b2
	}
	a5 = Fn4125(m)
	a = m.M
	if a5 == 0 {
		goto b3
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gC = *(*int32)(unsafe.Add(a, _consts[23]))
	if gC == 2 {
		goto b4
	}
	Fn8564(m, L+47)
	a = m.M
b4:
	gD = *(*int32)(unsafe.Add(a, _consts[24]))
	if gB == gD {
		goto b5
	}
	Fn8565(m, L+8, a5)
	a = m.M
b6:
	gE = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if gE != 1 {
		goto b7
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if dE != 0 {
		goto b8
	}
	Fn4105(m, bN)
	a = m.M
b9:
	Fn4155(m, dC)
	a = m.M
	dF = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dB))) = dF
	m.G0 = L + 48
b1:
	a6 = Fn12723(m, 16)
	a = m.M
	if a6 != 0 {
		goto bU
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = e + 80
	goto b0
bR:
	r = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gu = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	Fn10768(m, e, gu)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	if dy != -1 {
		goto ca
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		aG = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
	if aF == 1073741823 {
		aG = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		aG = r
		goto l
	}
	Fn2144(m, r)
	a = m.M
	aG = r
l:
	gx = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gx + 1
	bM = aG
	goto M
bS:
	bM = 0
	goto M
ca:
	K = e + 48
	jn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = jq
	gv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto N
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto N
	}
	Fn2144(m, r)
	a = m.M
N:
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	if gw == -1 {
		goto cb
	}
	Fn9637(m, J)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	jr = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = ju
	aG = 0
	goto l
b5:
	Fn8570(m, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn8566(m, L+8)
	a = m.M
	goto b6
b8:
	gF = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	gG = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	Fn8567(m, dE, gF, gG)
	a = m.M
	goto b9
b7:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dH
	if dH != 0 {
		ag = aD
		ah = bO
		aL = 0
		goto k
	}
	Fn2144(m, bP)
	a = m.M
	ag = aD
	ah = bO
	aL = 0
	goto k
cc:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dY {
		goto O
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dZ
	if dZ != 0 {
		goto O
	}
	Fn2144(m, bZ)
	a = m.M
O:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = aH
	ah = g6
	aL = g5
	goto k
cd:
	if bR == 0 {
		goto cc
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH != gO {
		bY = dK
		goto P
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if gQ != -1 {
		goto ce
	}
	dO = b + 156
	dP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gR = m.G0
	P = gR - 48
	m.G0 = P
	dQ = Fn503(m, dP, 0)
	a = m.M
	if -1 < dQ {
		dS = dQ
		goto cf
	}
	a7 = Fn4125(m)
	a = m.M
	if a7 == 0 {
		goto cg
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gT = *(*int32)(unsafe.Add(a, _consts[23]))
	if gT == 2 {
		goto ch
	}
	Fn8564(m, P+47)
	a = m.M
ch:
	gU = *(*int32)(unsafe.Add(a, _consts[24]))
	if gS == gU {
		goto ci
	}
	Fn8565(m, P+8, a7)
	a = m.M
cj:
	gV = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if gV != 1 {
		goto ck
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)+32))
	dR = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if dR != 0 {
		goto cl
	}
	Fn4105(m, bS)
	a = m.M
cm:
	Fn4155(m, dP)
	a = m.M
	dS = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = dS
	m.G0 = P + 48
ce:
	bT = 4
	a8 = b + bT
	dT = 1
	gY = m.G0
	Z = gY - 16
	m.G0 = Z
	bU = dT + aH
	if uint32(dT) <= uint32(bU) {
		goto cn
	}
	dU = 0
	Fn8633(m, dU, dU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = f + 80
	goto cd
bW:
	s = *(*int32)(unsafe.Add(a, uint32(f)+44))
	gK = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	Fn10768(m, f, gK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if dL != -1 {
		goto co
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		aK = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
	if aJ == 1073741823 {
		aK = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		aK = s
		goto m
	}
	Fn2144(m, s)
	a = m.M
	aK = s
m:
	gN = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gN + 1
	bR = aK
	goto Q
bX:
	bR = 0
	goto Q
co:
	O = f + 48
	jC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = jF
	gL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto R
	}
	Fn2144(m, s)
	a = m.M
R:
	gM = *(*int32)(unsafe.Add(a, uint32(N)))
	if gM == -1 {
		goto cp
	}
	Fn9637(m, N)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	jG = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = jJ
	aK = 0
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(bY+bQ))) = bR
	dX = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dX
	aH = dX
	bQ = bQ + 4
	dK = bY
	goto bV
ci:
	Fn8570(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn8566(m, P+8)
	a = m.M
	goto cj
cl:
	gW = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	gX = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	Fn8567(m, dR, gW, gX)
	a = m.M
	goto cm
ck:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = g4
	goto P
cn:
	bV = 4
	dV = *(*int32)(unsafe.Add(a, uint32(a8)))
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dW = dV << 1
	if uint32(bU) < uint32(dW) {
		goto cr
	}
	bW = bU
cs:
	if uint32(bW) < uint32(bV) {
		goto ct
	}
	bX = bW
cu:
	Fn8635(m, Z+bV, dV, gZ, bX, bT, bT)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if g0 != 1 {
		goto cv
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn8633(m, g1, g2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	bW = dW
	goto cs
ct:
	bX = bV
	goto cu
cv:
	g3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bX
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = g3
	m.G0 = Z + 16
	goto cq
bT:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jM
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag == 0 {
		goto cw
	}
	d4 = ag
	b0 = ah
cx:
	a9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[12]))
	if g7 < g8 {
		goto cy
	}
	Fn8601(m, a9)
	a = m.M
o:
	d7 = d4 + -1
	if d7 != 0 {
		d4 = d7
		b0 = b0 + 4
		goto cx
	}
cw:
	if aL == 0 {
		b1 = d3
		b2 = d2
		b3 = d1
		goto L
	}
	Fn12726(m, ah)
	a = m.M
	b1 = d3
	b2 = d2
	b3 = d1
	goto L
cy:
	d5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d5 {
		goto o
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d6
	if d6 != 0 {
		goto o
	}
	Fn2144(m, a9)
	a = m.M
	goto o
aO:
	Fn11406(m, ai+4)
	a = m.M
	goto z
aM:
	Fn11406(m, aj+4)
	a = m.M
	goto y
aK:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = el
	if el != 0 {
		ak = W
		al = b4
		aP = 0
		goto e
	}
	Fn2144(m, b5)
	a = m.M
	ak = W
	al = b4
	aP = 0
	goto e
aI:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eD {
		goto S
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eE
	if eE != 0 {
		goto S
	}
	Fn2144(m, ce)
	a = m.M
S:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ak = aM
	al = hN
	aP = hM
	goto e
aD:
	es = ep
	goto aE
aH:
	S = v + 48
	j2 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(S))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = j5
	hB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		goto T
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ew
	if ew != 0 {
		goto T
	}
	Fn2144(m, k)
	a = m.M
T:
	hC = *(*int32)(unsafe.Add(a, uint32(R)))
	if hC == -1 {
		goto cz
	}
	Fn9637(m, R)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(R))) = eu
	j6 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = j9
	aO = 0
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(cd+b6))) = b8
	eC = aM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	aM = eC
	b6 = b6 + 4
	eo = cd
	goto aC
cA:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cd = hL
	goto x
aJ:
	ca = 4
	eA = *(*int32)(unsafe.Add(a, uint32(be)))
	hG = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eB = eA << 1
	if uint32(b9) < uint32(eB) {
		goto cB
	}
	cb = b9
cC:
	if uint32(cb) < uint32(ca) {
		goto cD
	}
	cc = cb
cE:
	Fn8635(m, aa+ca, eA, hG, cc, ey, ey)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if hH != 1 {
		goto cF
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn8633(m, hI, hJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	cb = eB
	goto cC
cD:
	cc = ca
	goto cE
cF:
	hK = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = cc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = hK
	m.G0 = aa + 16
	goto cA
aB:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kc
	eG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak == 0 {
		goto cG
	}
	eJ = ak
	cf = al
cH:
	bf = *(*int32)(unsafe.Add(a, uint32(cf)))
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[12]))
	if hO < hP {
		goto cI
	}
	Fn8601(m, bf)
	a = m.M
p:
	eM = eJ + -1
	if eM != 0 {
		eJ = eM
		cf = cf + 4
		goto cH
	}
cG:
	if aP == 0 {
		cg = eG
		ch = eH
		ci = eI
		goto w
	}
	Fn12726(m, al)
	a = m.M
	cg = eG
	ch = eH
	ci = eI
	goto w
cI:
	eK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL
	if eL != 0 {
		goto p
	}
	Fn2144(m, bf)
	a = m.M
	goto p
aA:
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eO
	if eO != 0 {
		am = X
		an = cj
		aT = 0
		goto c
	}
	Fn2144(m, ck)
	a = m.M
	am = X
	an = cj
	aT = 0
	goto c
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = e3
	if e3 != 0 {
		goto U
	}
	Fn2144(m, ct)
	a = m.M
U:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	am = aQ
	an = h6
	aT = h5
	goto c
aw:
	V = w + 48
	kk = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = kn
	hU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eU {
		goto V
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eV
	if eV != 0 {
		goto V
	}
	Fn2144(m, l)
	a = m.M
V:
	hV = *(*int32)(unsafe.Add(a, uint32(U)))
	if hV == -1 {
		goto cJ
	}
	Fn9637(m, U)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(U))) = eT
	ko = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = kr
	aS = 0
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(cs+cl))) = cn
	e1 = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e1
	aQ = e1
	cl = cl + 4
	eR = cs
	goto at
cK:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cs = h4
	goto v
ay:
	cp = 4
	eZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	e0 = eZ << 1
	if uint32(co) < uint32(e0) {
		goto cL
	}
	cq = co
cM:
	if uint32(cq) < uint32(cp) {
		goto cN
	}
	cr = cq
cO:
	Fn8635(m, ab+cp, eZ, hZ, cr, eX, eX)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if h0 != 1 {
		goto cP
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn8633(m, h1, h2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	cq = e0
	goto cM
cN:
	cr = cp
	goto cO
cP:
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = h3
	m.G0 = ab + 16
	goto cK
ar:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ku
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		goto cQ
	}
	e8 = am
	cu = an
cR:
	bh = *(*int32)(unsafe.Add(a, uint32(cu)))
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[12]))
	if h7 < h8 {
		goto cS
	}
	Fn8601(m, bh)
	a = m.M
q:
	fb = e8 + -1
	if fb != 0 {
		e8 = fb
		cu = cu + 4
		goto cR
	}
cQ:
	if aT == 0 {
		cv = e5
		cw = e6
		cx = e7
		goto u
	}
	Fn12726(m, an)
	a = m.M
	cv = e5
	cw = e6
	cx = e7
	goto u
cS:
	e9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e9 {
		goto q
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fa
	if fa != 0 {
		goto q
	}
	Fn2144(m, bh)
	a = m.M
	goto q
aq:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bi))) = 19765396
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+28)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(fc)
	goto t
an:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bk))) = 19765396
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+28)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(fd)
	goto s
}
func Fn10425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c3, b, a5, c4, c5, c6, c7, aL, a6, c8, C, aM, a7, a8, c9, da int32
	var D, aN, N, db, n, a9, ba, dc, bb, bc, bd, dd, de, aO, aj, be int32
	var bf, aP, bg, df, bh, dg, E, dh, e, di, ac, o, bi, bj, dj, bk int32
	var bl, bm, bn, dk, bo, aQ, bp, dl, F, bq, br, dm, bs, bt, ak, i int32
	var bu, aR, dn, O, aS, do, dp, dq, bv, bw, Q, dr, bx, by, ds, bz int32
	var dt, bA, bB, du, bC, bD, bE, dv, ad, bF, bG, bH, al, am, an, j int32
	var ao, dw, c, dx, dy, ap, dz, bI, bJ, aT, dA, aU, bK, dB, bL, bM int32
	var dC, dD, bN, aq, dE, dF, dG, dH, R, bO, bP, dI, dJ, dK, dL, S int32
	var ar, bQ, as, bR, dM, bS, f, dN, dO, dP, at, bT, T, bU, dQ, au int32
	var G, av, bV, dR, ae, dS, dT, bW, aw, dU, dV, dW, dX, U, bX, bY int32
	var dY, dZ, d0, d1, bZ, d2, b0, g, d3, V, ax, b1, b2, W, d4, X int32
	var b3, ay, d5, d6, d7, az, b4, b5, b6, b7, d8, d9, aV, b8, ea, eb int32
	var H, ec, Y, aW, b9, ed, ee, ef, ca, cb, cc, eg, I, eh, p, aX int32
	var aA, cd, aB, ce, af, k, aY, ei, P, aZ, ej, ek, el, cf, cg, Z int32
	var em, ch, ci, en, cj, eo, ck, cl, ep, cm, cn, co, eq, ag, cp, cq int32
	var cr, aC, aD, aE, l, aF, er, d, es, et, aG, eu, cs, ct, a0, ev int32
	var a1, cu, ew, cv, cw, ex, ey, cx, aH, ez, eA, eB, eC, aa, cy, cz int32
	var eD, eE, eF, eG, ab, aI, cA, eH, J, aJ, cB, eI, cC, h, eJ, aK int32
	var eK, q, ah, cD, cE, z, cF, cG int32
	var cH, cI, eL, cJ, cK, cL, cM, cN, eM, eN, eO, eP, eQ, cO, A, r int64
	var s, t, u, v, w, x, K, y, B, L, cP, a2, cQ, ai, eR, cR int64
	var eS, cS, cT, cU, cV, cW, eT, eU, eV, cX, a3, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, cY, cZ, fu int64
	var fv, fw, fx, c0, a4, fy, fz, fA, fB, fC, fD, c1, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, c2 int64
	_, _, _, _ = dc, dj, du, ep
	c3 = m.G0
	b = c3 - 224
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 == 2 {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10073(m, b+168, c4, 1)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c5 != -1 {
		goto F
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if c6 != 0 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c7 == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aL) < uint32(a6) {
		a8 = aL
		goto r
	}
	c8 = m.G0
	C = c8 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aL
	cH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cH | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cH | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19575780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 224
	return
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aN == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	db = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if db == 20189268 {
		goto H
	}
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a9 + 1
J:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	ba = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	eL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eL
	dc = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn9637(m, b+8)
	a = m.M
f:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if dh == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if di == 20225472 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ac {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ac + 1
	if ac == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		goto g
	}
	Fn2144(m, 20225472)
	a = m.M
g:
	o = Fn12723(m, 72)
	a = m.M
	if o == 0 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
M:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	bj = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	eS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eS
	dj = 0
	cS = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = cV
	cW = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	Fn9637(m, b+48)
	a = m.M
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if ak == 0 {
		goto N
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bu + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aR = b + 92
	dn = m.G0
	O = dn - 16
	m.G0 = O
	aS = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aS == 20193232 {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(aS+84)))
	if do&536870912 != 0 {
		goto h
	}
	dp = Fn2627(m, aS, 20193232)
	a = m.M
	if dp != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	an = -1
s:
	m.G0 = O + 16
	if an < 0 {
		goto P
	}
	if an == 0 {
		goto t
	}
	j = b + 168
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dw = m.G0
	c = dw - 80
	m.G0 = c
	Fn9706(m, c+8, ao)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if eW != 1 {
		goto Q
	}
	eX = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	aT = 1
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	m.G0 = c + 80
	dA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dA == 1 {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bK) <= uint32(aU) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dB + aU<<2
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		z = i
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		z = i
		goto b
	}
	Fn2144(m, ao)
	a = m.M
	z = i
b:
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
T:
	da = m.G0
	D = da - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aM
	cI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cI | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cI | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19575796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn9637(m, b+168)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c9 + a8<<2
	goto a
G:
	if a5&1 == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(a7) <= uint32(aM) {
		goto T
	}
	a8 = aM
	goto r
I:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bb + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10596(m, b+168, b+16)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bd != bc {
		eM = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eO
		dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
		eP = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dd
		*(*int32)(unsafe.Add(a, uint32(l0))) = bd
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if de == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	A = eQ ^ cO
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	K = (A<<(uint(r)%64) | A&s<<(uint(t)%64) | (A&u<<(uint(v)%64) | A&w<<(uint(x)%64)) | (int64(uint64(A)>>(uint(x)%64))&w | int64(uint64(A)>>(uint(v)%64))&u | (int64(uint64(A)>>(uint(t)%64))&s | int64(uint64(A)>>(uint(r)%64))))) * -6364136223846793006
	y = K<<(uint(r)%64) | K&s<<(uint(t)%64) | (K&u<<(uint(v)%64) | K&w<<(uint(x)%64)) | (int64(uint64(K)>>(uint(x)%64))&w | int64(uint64(K)>>(uint(v)%64))&u | (int64(uint64(K)>>(uint(t)%64))&s | int64(uint64(K)>>(uint(r)%64)))) ^ A*3278503208170049880
	B = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	L = (y<<(uint(r)%64) | y&s<<(uint(t)%64) | (y&u<<(uint(v)%64) | y&w<<(uint(x)%64)) | (int64(uint64(y)>>(uint(x)%64))&w | int64(uint64(y)>>(uint(v)%64))&u | (int64(uint64(y)>>(uint(t)%64))&s | int64(uint64(y)>>(uint(r)%64))))) * (B ^ -1)
	cP = base.I64_rotl(L<<(uint(r)%64)|L&s<<(uint(t)%64)|(L&u<<(uint(v)%64)|L&w<<(uint(x)%64))|(int64(uint64(L)>>(uint(x)%64))&w|int64(uint64(L)>>(uint(v)%64))&u|(int64(uint64(L)>>(uint(t)%64))&s|int64(uint64(L)>>(uint(r)%64))))^y*(B<<(uint(r)%64)|B&s<<(uint(t)%64)|(B&u<<(uint(v)%64)|B&w<<(uint(x)%64))|(int64(uint64(B)>>(uint(x)%64))&w|int64(uint64(B)>>(uint(v)%64))&u|(int64(uint64(B)>>(uint(t)%64))&s|int64(uint64(B)>>(uint(r)%64))))), y)
	aj = aO & base.I32_wrap_i64(cP)
	be = 0
V:
	a2 = *(*int64)(unsafe.Add(a, uint32(aN+aj)))
	cQ = a2 ^ int64(uint64(cP)>>25)&127*72340172838076673
	ai = (cQ ^ -1) & (cQ + -72340172838076673) & -9187201950435737472
W:
	if ai == 0 {
		goto X
	}
	bf = aN - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ai)))>>3)+aj)&aO<<4
	eR = *(*int64)(unsafe.Add(a, uint32(bf+-16)))
	if cO != eR {
		ai = (ai + -1) & ai
		goto W
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bf+-8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bg) <= uint32(aP) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	df = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = df + aP<<2
	goto a
Z:
	dg = m.G0
	E = dg - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aP
	cR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cR | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cR | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19575812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto Z
X:
	if a2&(a2<<1)&-9187201950435737472 != 0 {
		goto f
	}
	bh = be + 8
	aj = (aj + bh) & aO
	be = bh
	goto V
L:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -4294967297
	Fn9641(m, b+168, e)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bn == -1 {
		goto ab
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eV
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
ab:
	bo = Fn10597(m, l1+64, bm, bl)
	a = m.M
	if bo == 0 {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aQ) < uint32(bp) {
		goto ae
	}
	dl = m.G0
	F = dl - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aQ
	cX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cX | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cX | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19575828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm + aQ<<2
	goto ac
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto a
	}
	Fn2144(m, ah)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aY = b + 168
	ei = m.G0
	P = ei - 16
	m.G0 = P
	aZ = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if aZ == 20193232 {
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if ej&536870912 != 0 {
		goto k
	}
	ek = Fn2627(m, aZ, 20193232)
	a = m.M
	if ek != 0 {
		goto k
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aE = -1
v:
	m.G0 = P + 16
	if aE < 0 {
		goto af
	}
	if aE == 0 {
		ah = k
		goto i
	}
	l = b + 168
	aF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	er = m.G0
	d = er - 80
	m.G0 = d
	Fn9706(m, d+8, aF)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	fy = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if fy != 1 {
		goto ag
	}
	fz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fB
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a4
	a0 = 1
w:
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	m.G0 = d + 80
	ev = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ev == 1 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(cu) <= uint32(a1) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ew + a1<<2
	cv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cv {
		z = k
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cw
	if cw != 0 {
		z = k
		goto b
	}
	Fn2144(m, aF)
	a = m.M
	z = k
	goto b
l:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ce == 0 {
		ah = aB
		goto i
	}
	af = ce
	k = aB
	goto j
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aX == 0 {
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		af = aX
		k = aA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd + 1
	af = aX
	k = aA
	goto j
R:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fx
	eh = m.G0
	p = eh - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 96
	c0 = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(c0)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(c0)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+16, 19575876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eg = m.G0
	I = eg - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aU
	cZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cZ | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cZ | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19575844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if bU == 0 {
		aB = T
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	au = b + 56
	G = b + 176
	av = dQ
	bV = bU << 3
al:
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	ae = Fn2159(m, dR, T, 2)
	a = m.M
	if ae != 0 {
		goto am
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = dT + 88
	aw = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dS
	if aw == 0 {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dV = *(*int32)(unsafe.Add(a, _consts[23]))
	if dV == 2 {
		goto ao
	}
	dW = 0
	dX = m.G0
	U = dX - 16
	m.G0 = U
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dW
	bY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = b + 223
	dY = *(*int32)(unsafe.Add(a, _consts[23]))
	if dY != 2 {
		goto ap
	}
	Fn4273(m, bY)
	a = m.M
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bX
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if d0 == dZ {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = U + 16
ao:
	d1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if dU == d1 {
		goto aq
	}
	bZ = 0
	d2 = m.G0
	b0 = 48
	g = d2 - b0
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bZ)
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(d3)
	Fn11411(m, g+36, g+47)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = fh
	m.G0 = g + b0
	fi = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fl
ar:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(au))) = fp
as:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ec == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aW == 0 {
		goto at
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b9 == 0 {
		goto au
	}
	m.T0[b9].(func(*base.Module, int32))(m, aW)
	a = m.M
au:
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ed != 0 {
		Fn12726(m, aW)
		a = m.M
	}
c:
	cc = bV + -8
	if cc == 0 {
		aB = T
		goto l
	}
	av = av + 8
	bV = cc
	goto al
N:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if dP == -1 {
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		T = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
	T = at
	goto m
t:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if dO != -1 {
		T = i
		goto m
	}
	aB = i
	goto l
P:
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = dD + 88
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dC
	if aq == 0 {
		goto av
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dF = *(*int32)(unsafe.Add(a, _consts[23]))
	if dF == 2 {
		goto aw
	}
	dG = 0
	dH = m.G0
	R = dH - 16
	m.G0 = R
	bO = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dG
	bP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b + 223
	dI = *(*int32)(unsafe.Add(a, _consts[23]))
	if dI != 2 {
		goto ax
	}
	Fn4273(m, bP)
	a = m.M
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bO
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if dK == dJ {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = R + 16
aw:
	dL = *(*int32)(unsafe.Add(a, _consts[24]))
	if dE != dL {
		goto ay
	}
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if dq != 20225472 {
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bv != -1 {
		bE = bv
		goto z
	}
az:
	bw = Fn2165(m, i)
	a = m.M
	if bw != -1 {
		bE = bw
		goto z
	}
	Q = Fn4125(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if dr == bx {
		goto aA
	}
	Fn4105(m, Q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	an = -1
	goto s
z:
	dv = Fn1781(m, ak, i, bE, O+12)
	a = m.M
	if dv != -3 {
		goto aB
	}
	al = 0
	am = -1
o:
	*(*int32)(unsafe.Add(a, uint32(aR))) = al
	an = am
	goto s
aA:
	by = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if by != 20193232 {
		goto aC
	}
	bA = 17036955
	bB = bx
aD:
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Q
	du = Fn4103(m, bB, bA, O)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto n
	}
	Fn2144(m, Q)
	a = m.M
	goto n
aC:
	ds = Fn2627(m, by, 20193232)
	a = m.M
	if ds != 0 {
		goto aE
	}
	bz = 17036996
aF:
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = bz
	bB = dt
	goto aD
aE:
	bz = 17036955
	goto aF
aB:
	ad = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ad == 0 {
		bF = 0
		al = bF
		am = bF
		goto o
	}
	bG = 1
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bH {
		al = ad
		am = bG
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH + 1
	al = ad
	am = bG
	goto o
aG:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if !(4294967295 < uint64(a3)) {
		*(*uint32)(unsafe.Add(a, uint32(j)+4)) = uint32(a3)
		aT = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	dx = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if dx != 0 {
		goto aH
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dy
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e0
	ap = Fn12722(m, 12)
	a = m.M
	if ap == 0 {
		goto aG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dz
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ap))) = e1
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ap
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bI)
	aT = bJ
	goto u
A:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn8988(m, b+48)
	a = m.M
	goto t
ay:
	as = b + 176
	bR = 0
	dM = m.G0
	bS = 48
	f = dM - bS
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bR)
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dN)
	Fn11411(m, f+36, f+47)
	a = m.M
	e2 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(as))) = e5
	m.G0 = f + bS
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e9
	goto A
av:
	S = b + 96
	ar = Fn12722(m, 8)
	a = m.M
	if ar != 0 {
		goto aI
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn11406(m, R+4)
	a = m.M
	goto y
aI:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ar))) = 19765396
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+28)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bQ)
	goto A
aq:
	Fn8570(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	b2 = 48
	W = b + b2
	d4 = m.G0
	X = d4 - b2
	m.G0 = X
	b3 = Fn2163(m, ae)
	a = m.M
	if -1 < b3 {
		goto aJ
	}
	ay = Fn4125(m)
	a = m.M
	if ay == 0 {
		goto aK
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d6 == 2 {
		goto aL
	}
	Fn8564(m, X+47)
	a = m.M
aL:
	d7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d5 == d7 {
		goto aM
	}
	Fn8565(m, X+8, ay)
	a = m.M
aN:
	az = X + 8
	fq = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ft
	b5 = 1
aO:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(b5)
	m.G0 = X + 48
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto B
	}
	Fn2144(m, ae)
	a = m.M
B:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if d8 != 0 {
		goto as
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if d9 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(av)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(b8) <= uint32(aV) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ea + aV<<2
	z = T
	goto b
an:
	V = b + 96
	ax = Fn12722(m, 8)
	a = m.M
	if ax != 0 {
		goto aQ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn11406(m, U+4)
	a = m.M
	goto x
aQ:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ax))) = 19765396
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+28)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(b1)
	goto ar
aM:
	Fn8570(m, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+1)) = uint8(base.B2i32(b3 != b4))
	b5 = b4
	goto aO
aK:
	Fn8566(m, X+8)
	a = m.M
	goto aN
aP:
	eb = m.G0
	H = eb - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aV
	cY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cY | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cY | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19575892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(ee < ef) {
		Fn8601(m, Y)
		a = m.M
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto c
	}
	Fn2144(m, Y)
	a = m.M
	goto c
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	eK = m.G0
	q = eK - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(q))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 96
	c2 = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(c2)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(c2)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 19575924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	aK = b + 136
	fI = *(*int64)(unsafe.Add(a, uint32(aK)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fL
	Fn8988(m, b+48)
	a = m.M
	ah = k
	goto i
aR:
	aJ = b + 136
	cB = 0
	eI = m.G0
	cC = 48
	h = eI - cC
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(cB)
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eJ)
	Fn11411(m, h+36, h+47)
	a = m.M
	fE = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fH
	m.G0 = h + cC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 1
	goto C
ai:
	eH = m.G0
	J = eH - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	c1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = c1 | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = c1 | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19575908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = ey + 88
	aH = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ex
	if aH == 0 {
		goto aS
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eA = *(*int32)(unsafe.Add(a, _consts[23]))
	if eA == 2 {
		goto aT
	}
	eB = 0
	eC = m.G0
	aa = eC - 16
	m.G0 = aa
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = eB
	cz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b + 223
	eD = *(*int32)(unsafe.Add(a, _consts[23]))
	if eD != 2 {
		goto aU
	}
	Fn4273(m, cz)
	a = m.M
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cy
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eF == eE {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = aa + 16
aT:
	eG = *(*int32)(unsafe.Add(a, _consts[24]))
	if ez != eG {
		goto aR
	}
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	el = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if el != 20225472 {
		goto aV
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if cf != -1 {
		co = cf
		goto E
	}
aV:
	cg = Fn2165(m, k)
	a = m.M
	if cg != -1 {
		co = cg
		goto E
	}
	Z = Fn4125(m)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	if em == ch {
		goto aW
	}
	Fn4105(m, Z)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aE = -1
	goto v
E:
	eq = Fn1781(m, af, k, co, P+12)
	a = m.M
	if eq != -3 {
		goto aX
	}
	aC = 0
	aD = -1
q:
	*(*int32)(unsafe.Add(a, uint32(aY))) = aC
	aE = aD
	goto v
aW:
	ci = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if ci != 20193232 {
		goto aY
	}
	ck = 17036955
	cl = ch
aZ:
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Z
	ep = Fn4103(m, cl, ck, P)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto p
	}
	Fn2144(m, Z)
	a = m.M
	goto p
aY:
	en = Fn2627(m, ci, 20193232)
	a = m.M
	if en != 0 {
		goto a0
	}
	cj = 17036996
a1:
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = cj
	cl = eo
	goto aZ
a0:
	cj = 17036955
	goto a1
aX:
	ag = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ag == 0 {
		cp = 0
		aC = cp
		aD = cp
		goto q
	}
	cq = 1
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		aC = ag
		aD = cq
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr + 1
	aC = ag
	aD = cq
	goto q
a2:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn8600(m, 20089860, 55, d+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if !(4294967295 < uint64(a4)) {
		*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(a4)
		a0 = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 64
	es = Fn8815(m, d+8, 19642000, 38)
	a = m.M
	if es != 0 {
		goto a3
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = et
	fC = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fC
	aG = Fn12722(m, 12)
	a = m.M
	if aG == 0 {
		goto a2
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eu
	fD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(aG))) = fD
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aG
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cs)
	a0 = ct
	goto w
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ab = b + 136
	aI = Fn12722(m, 8)
	a = m.M
	if aI != 0 {
		goto a4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn11406(m, aa+4)
	a = m.M
	goto D
a4:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aI))) = 19765396
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+28)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cA)
	goto C
}
func Fn10519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, eU, b, eV, cs, ct, eW, bn, e, cu, cv, eX, eY, aG, eZ, aH int32
	var aI, bo, cw, U, cx, e0, bp, bq, br, bs, cy, bt, cz, cA, e1, e2 int32
	var bu, f, cB, cC, e3, e4, aJ, e5, aK, aL, bv, cD, V, cE, e6, bw int32
	var bx, by, bz, cF, bA, cG, cH, e7, e8, e9, fa, fb, cI, bB, an, fc int32
	var cJ, fd, cK, fe, ff, aM, aN, fg, fh, cL, K, cM, cN, cO, cP, cQ int32
	var bC, cR, fi, cS, fj, n, cT, fk, fl, cU, cV, cW, cX, cY, bD, aO int32
	var cZ, bE, bF, c0, bG, L, C, c, o, s, p, x, v, q, u, D int32
	var E, F, c1, fm, fn, G, H, i, j, k, c2, c3, fo, fp, c4, c5 int32
	var aP, fq, c6, c7, c8, aQ, aR, bH, bI, w, aS, fr, au, fs, ft, fu int32
	var bJ, aT, fv, W, bK, c9, fw, da, bL, fx, fy, fz, fA, fB, bM, av int32
	var db, aU, aV, dc, bN, fC, X, bO, dd, fD, de, bP, fE, fF, fG, fH int32
	var fI, aW, ao, df, fJ, aX, fK, Y, bQ, dg, fL, dh, bR, fM, fN, fO int32
	var fP, di, bS, aY, dj, aw, dk, fQ, I, fR, dl, fS, fT, t, dm, dn int32
	var fU, do, fV, dp, fW, dq, fX, dr, fY, fZ, ds, f0, aZ, a0, f1, f2 int32
	var bT, g, dt, du, f3, f4, a1, f5, a2, a3, bU, dv, Z, dw, f6, bV int32
	var bW, bX, bY, dx, bZ, dy, dz, f7, f8, dA, a4, f9, ga, gb, gc, ap int32
	var dB, dC, gd, ge, gf, gg, a5, dD, gh, dE, r, gi, aq, a6, dF, gj int32
	var gk, gl, gm, gn, b0, b1, dG, dH, b2, dI, dJ, dK, aa, dL, gp, gq int32
	var a7, gr, gs, dM, dN, dO, gt, b3, dP, dQ, dR, ab, dS, gu, gv, a8 int32
	var gw, gx, dT, dU, dV, gy, b4, b5, b6, b7, b8, a9, dW, b9, gz, ac int32
	var dX, dY, gA, gB, ba, gC, gD, dZ, d0, d1, gE, gF, h, ca, l, J int32
	var d, d2, d3, gG, gH, d4, d5, N, O, cb, cc, d6, d7, d8, d9, ad int32
	var P, ax, gI, ar, gJ, bb, gK, gL, gM, bc, ea, eb, ec, ed, gN, gO int32
	var gP, gQ, gR, ee, ef, gS, bd, gT, gU, cd, gV, eg, be, eh, ei, ej int32
	var ae, ce, ek, gW, ay, gX, bf, gY, af, cf, el, cg, em, gZ, en, ch int32
	var ci, g0, g1, g2, g3, g4, g5, cj, ck, eo, cl, ep, cm, eq, bg, bh int32
	var er, cn, g6, ag, co, es, g7, et, cp, g8, g9, ha, hb, hc, bi, as int32
	var eu, bj, ev, ew, ex, bk, cq, ey, ez, eA, ah, eB, hd, he, bl, hf int32
	var hg, eC, eD, eE, hh, az, aA, aB, hi, hj, eF, eG, ai, aj, ak, al int32
	var hk, hl, eH, eI, aC, aD, aE, aF, y, z, A, B, cr, eJ, eK, eL int32
	var am, eM, hm, hn, bm, ho, hp, eN, eO, eP, hq, eQ, eR, Q, R, S int32
	var T, eS int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, eT, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in float64
	_, _, _ = e1, e7, fs
	at = 0
	eU = m.G0
	b = eU - 368
	m.G0 = b
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if cs == 2 {
		goto V
	}
	ct = cs
W:
	if ct&1 != 0 {
		goto X
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eW == -2147483641 {
		goto q
	}
	bn = Fn12723(m, 72)
	a = m.M
	if bn == 0 {
		goto Y
	}
	e = b + 216
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cu < 0 {
		goto Z
	}
	cv = 3
aa:
	switch cv {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
c:
	cA = b + 288
	Fn10560(m, cA, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	e1 = 0
	hs = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hs
	ht = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hu
	hv = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hw
	base.MemoryCopy(m, bn, cA, int32(72))
	eS = bn
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
aj:
	m.G0 = b + 368
	return
r:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	an = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	ff = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54])))
	if aN == ff {
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54]))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[55]))) = fh + -1
	Fn2197(m, aN)
	a = m.M
	K = aN
al:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+3836)))
	cP = cO + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bC = K + -8
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bC
	cR = K + -4
	fi = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ | fi&3
	*(*int32)(unsafe.Add(a, uint32(K+28))) = cM
	*(*int32)(unsafe.Add(a, uint32(K+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(K+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(K+8))) = cM
	cS = cN + 3824
	fj = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = fj + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP))) = bC
	n = K
am:
	if n == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if bB != 0 {
		goto ao
	}
	cU = -2
	cV = bB
	cW = an
	cX = at
	cY = at
ap:
	bD = b + 192
	aO = 8
	cZ = fa + aO
	bE = an + bB<<5
	bF = b + 104 | 4
	c0 = b + 164
	bG = 0
	L = b + 344
	C = cU
	c = cV
	o = bG
	s = bG
	p = cW
	x = cX
	v = cY
	q = aO
	u = aO
	D = at
	E = at
	F = at
a:
	c1 = base.B2i32(p == bE)
	if c1 == 0 {
		goto aq
	}
	G = bE
	H = -2
	i = D
	j = E
	k = F
ar:
	if C != -2 {
		goto as
	}
	if o != 0 {
		N = o
		O = q
		goto g
	}
	if fe == 0 {
		goto at
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(c2) < uint32(cK) {
		goto au
	}
at:
	c3 = 11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 19580347
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19582823
	fo = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 367
	if fo != 2 {
		goto av
	}
	ds = 20539392
aw:
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	aZ = Fn862(m, f0, n)
	a = m.M
	if aZ == 0 {
		goto ax
	}
	b0 = o
	b1 = q
ay:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		goto s
	}
	Fn2144(m, n)
	a = m.M
s:
	if aZ != 0 {
		goto az
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h5
	b2 = b + 36
	dI = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if dJ == 0 {
		goto aA
	}
	dK = dJ
	aa = dI
aB:
	Fn9357(m, aa+16)
	a = m.M
	dL = aa + 56
	gp = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gp == -1 {
		goto aC
	}
	Fn9358(m, dL)
	a = m.M
aC:
	gq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gq != -1 {
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[12]))
	if gr < gs {
		goto aE
	}
	Fn8601(m, a7)
	a = m.M
i:
	dO = dK + -1
	if dO != 0 {
		dK = dO
		aa = aa + 72
		goto aB
	}
aA:
	gt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gt == 0 {
		goto aF
	}
	Fn12725(m, dI)
	a = m.M
aF:
	Q = 1
	R = aZ
	S = b0
	T = b1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	ii = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ik
	goto aj
aG:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if e8 != 2 {
		goto r
	}
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e9)
	goto r
X:
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e2 == -2147483641 {
		goto q
	}
	bu = Fn12723(m, 72)
	a = m.M
	if bu == 0 {
		goto aG
	}
	f = b + 216
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cB < 0 {
		goto aH
	}
	cC = 3
aI:
	switch cC {
	default:
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
e:
	cH = b + 288
	Fn10560(m, cH, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	e7 = 0
	hy = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hy
	hz = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hz
	hA = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hA
	hB = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hB
	hC = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hC
	base.MemoryCopy(m, bu, cH, int32(72))
	eS = bu
	goto ai
V:
	ct = eV
	goto W
aQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	goto c
t:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8633(m, 1, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8633(m, 4, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cz + 1
	if cz < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	goto c
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cy + 1
	if 0 <= cy {
		goto aQ
	}
	goto t
af:
	cw = -1
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e0 != cw {
		goto aT
	}
	bq = cx
	br = cw
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	il = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = il
	goto c
ad:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 0 {
		goto aU
	}
	bo = 4
v:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hr
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(eX)
	goto c
Z:
	cv = cu ^ -2147483648
	goto aa
aU:
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = aG << 2
	aI = Fn12722(m, aH)
	a = m.M
	if aI == 0 {
		goto aS
	}
	if aH == 0 {
		bo = aI
		goto v
	}
	base.MemoryCopy(m, aI, eZ, aH)
	bo = aI
	goto v
aT:
	if U == 0 {
		bq = 1
		br = 0
		goto u
	}
	bp = Fn12722(m, U)
	a = m.M
	if bp == 0 {
		goto aR
	}
	if U == 0 {
		goto aV
	}
	base.MemoryCopy(m, bp, cx, U)
aV:
	bq = bp
	br = U
	goto u
aW:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bz
	goto e
w:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8633(m, 1, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8633(m, 4, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
	if cG < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	goto e
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cF + 1
	if 0 <= cF {
		goto aW
	}
	goto w
aN:
	cD = -1
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e6 != cD {
		goto aZ
	}
	bx = cE
	by = cD
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto e
aM:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	im = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = im
	goto e
aL:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ != 0 {
		goto a0
	}
	bv = 4
y:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hx
	goto e
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(e3)
	goto e
aH:
	cC = cB ^ -2147483648
	goto aI
a0:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = aJ << 2
	aL = Fn12722(m, aK)
	a = m.M
	if aL == 0 {
		goto aY
	}
	if aK == 0 {
		bv = aL
		goto y
	}
	base.MemoryCopy(m, aL, e5, aK)
	bv = aL
	goto y
aZ:
	if V == 0 {
		bx = 1
		by = 0
		goto x
	}
	bw = Fn12722(m, V)
	a = m.M
	if bw == 0 {
		goto aX
	}
	if V == 0 {
		goto a1
	}
	base.MemoryCopy(m, bw, cE, V)
a1:
	bx = bw
	by = V
	goto x
b:
	cr = b + 36
	eJ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if eK == 0 {
		goto a2
	}
	eL = eK
	am = eJ
a3:
	Fn9357(m, am+16)
	a = m.M
	eM = am + 56
	hm = *(*int32)(unsafe.Add(a, uint32(eM)))
	if hm == -1 {
		goto a4
	}
	Fn9358(m, eM)
	a = m.M
a4:
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	if hn != -1 {
		goto a5
	}
	bm = *(*int32)(unsafe.Add(a, uint32(am+4)))
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[12]))
	if ho < hp {
		goto a6
	}
	Fn8601(m, bm)
	a = m.M
j:
	eP = eL + -1
	if eP != 0 {
		eL = eP
		am = am + 72
		goto a3
	}
a2:
	hq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if hq == 0 {
		goto a7
	}
	Fn12725(m, eJ)
	a = m.M
a7:
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		Q = y
		R = z
		S = A
		T = B
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR != 0 {
		Q = y
		R = z
		S = A
		T = B
		goto d
	}
	Fn2144(m, n)
	a = m.M
	Q = y
	R = z
	S = A
	T = B
	goto d
an:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cL = Fn4220(m, 20190240)
	a = m.M
	if cL != 0 {
		K = cL
		goto al
	}
	Fn1777(m, 20193444)
	a = m.M
	n = 0
	goto am
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cU = -1
	cV = fl
	cW = an + 32
	cX = an + 16
	cY = fk
	goto ap
aq:
	fm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = p + 32
	H = -1
	i = p + 16
	j = fm
	k = fn
	goto ar
h:
	C = H
	c = k
	o = aC
	s = aD
	p = G
	x = i
	v = j
	q = aE
	u = aF
	D = i
	E = j
	F = k
	goto a
z:
	switch ae {
	case 0:
		goto a8
	default:
	case 2:
		goto a9
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ih
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		y = ae
		z = aB
		A = az
		B = aA
		goto b
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[12]))
	if hi < hj {
		goto ba
	}
	Fn8601(m, d)
	a = m.M
	y = ae
	z = aB
	A = az
	B = aA
	goto b
bb:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn8571(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ej = 1
	y = eh
	z = ej
	A = ej
	B = ei
	goto b
bd:
	if fd == 0 {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(gS) <= uint32(cJ) {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	bd = Fn12723(m, 11)
	a = m.M
	if bd == 0 {
		goto bc
	}
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(bd)+7)) = gU
	id = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(bd))) = id
	cd = Fn12723(m, 72)
	a = m.M
	if cd == 0 {
		goto bb
	}
	gV = m.G0
	eg = 16
	be = gV - eg
	m.G0 = be
	Fn10559(m, be, l2)
	a = m.M
	Fn10560(m, b+288, be)
	a = m.M
	m.G0 = be + eg
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 11
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 2147483674
	base.MemoryCopy(m, cd, b+288, int32(72))
	eh = gT
	ei = cd
	goto A
be:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[12]))
	if gQ < gR {
		goto bf
	}
	Fn8601(m, P)
	a = m.M
	aC = h
	aD = ad
	aE = l
	aF = J
	goto h
B:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	y = 1
	z = c
	A = gO
	B = gP
	goto b
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto be
	}
	ax = b + 288
	gI = m.G0
	ar = gI - 48
	m.G0 = ar
	gJ = Fn1807(m, n, d, P)
	a = m.M
	if -1 < gJ {
		eT = 0
		goto bg
	}
	bb = Fn4125(m)
	a = m.M
	if bb == 0 {
		goto bh
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gL = *(*int32)(unsafe.Add(a, _consts[23]))
	if gL == 2 {
		goto bi
	}
	Fn8564(m, ar+47)
	a = m.M
bi:
	gM = *(*int32)(unsafe.Add(a, _consts[24]))
	if gK == gM {
		goto bj
	}
	Fn8565(m, ar+8, bb)
	a = m.M
bk:
	bc = ar + 8
	h6 = *(*int64)(unsafe.Add(a, uint32(bc)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = h9
	eT = 1
bg:
	*(*int64)(unsafe.Add(a, uint32(ax))) = eT
	ea = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ea {
		goto D
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eb
	if eb != 0 {
		goto D
	}
	Fn2144(m, P)
	a = m.M
D:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto E
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto E
	}
	Fn2144(m, d)
	a = m.M
E:
	m.G0 = ar + 48
	gN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if gN == 0 {
		goto bd
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ic
	goto B
bl:
	Fn10249(m, b+104, cZ, x, l3)
	a = m.M
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d9 != -1 {
		ae = d9
		ce = d8
		goto z
	}
	ad = d8
	goto C
g:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cc = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d6 {
		Q = cc
		R = cb
		S = N
		T = O
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d7
	if d7 != 0 {
		Q = cc
		R = cb
		S = N
		T = O
		goto d
	}
	Fn2144(m, n)
	a = m.M
	Q = cc
	R = cb
	S = N
	T = O
	goto d
F:
	if p == bE {
		goto bm
	}
	d2 = 0
bn:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(d2)
	if fc&1 != 0 {
		goto bo
	}
	Fn10249(m, b+104, cZ, x, l3)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d3 == -1 {
		ad = ca
		goto C
	}
	ae = d3
	ce = ca
	goto z
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	a9 = b + 88
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gz = base.I32_div_u_s(dW-b9, int32(72))
	if dW == b9 {
		goto bp
	}
	ac = b9
	dX = gz
bq:
	Fn9357(m, ac+16)
	a = m.M
	dY = ac + 56
	gA = *(*int32)(unsafe.Add(a, uint32(dY)))
	if gA == -1 {
		goto br
	}
	Fn9358(m, dY)
	a = m.M
br:
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gB != -1 {
		goto bs
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[12]))
	if gC < gD {
		goto bt
	}
	Fn8601(m, ba)
	a = m.M
k:
	d1 = dX + -1
	if d1 != 0 {
		ac = ac + 72
		dX = d1
		goto bq
	}
bp:
	gE = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if gE == 0 {
		goto bu
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn12725(m, gF)
	a = m.M
bu:
	h = b4
	ca = b5
	l = b6
	J = b7
	d = 0
	goto F
bv:
	b4 = c8
	b5 = aR
	b6 = bH
	b7 = bI
	b8 = w + 72
	goto n
bw:
	Fn8570(m, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8571(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn9637(m, b+48)
	a = m.M
	aC = o
	aD = s
	aE = q
	aF = u
	goto h
bE:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h2
	gl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = c4
	z = gn
	A = gl
	B = gm
	goto b
ax:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = f8 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = f7
	if a4 == 0 {
		goto bF
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ga = *(*int32)(unsafe.Add(a, _consts[23]))
	if ga == 2 {
		goto bG
	}
	gb = 0
	gc = m.G0
	ap = gc - 16
	m.G0 = ap
	dB = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = gb
	dC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b + 367
	gd = *(*int32)(unsafe.Add(a, _consts[23]))
	if gd != 2 {
		goto bH
	}
	Fn4273(m, dC)
	a = m.M
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dB
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if gf == ge {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = ap + 16
bG:
	gg = *(*int32)(unsafe.Add(a, _consts[24]))
	if f9 == gg {
		goto bw
	}
	a5 = b + 184
	dD = 0
	gh = m.G0
	dE = 48
	r = gh - dE
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(dD)
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(dD)
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+47)) = uint8(gi)
	Fn11411(m, r+36, r+47)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(a5))) = hZ
	m.G0 = r + dE
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b0 = gj
	b1 = gk
	goto ay
bJ:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hV
	goto B
au:
	a0 = Fn12723(m, 11)
	a = m.M
	if a0 == 0 {
		goto by
	}
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(a0)+7)) = f2
	hR = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(a0))) = hR
	bT = Fn12723(m, 72)
	a = m.M
	if bT == 0 {
		goto bx
	}
	g = b + 216
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dt < 0 {
		goto bK
	}
	du = 3
bL:
	switch du {
	default:
	case 1:
		goto bM
	case 2:
		goto bN
	case 3:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	case 6:
		goto bR
	case 7:
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
f:
	dz = b + 288
	Fn10560(m, dz, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 49392123929
	base.MemoryCopy(m, bT, dz, int32(72))
	eh = f1
	ei = bT
	goto A
av:
	I = b + 288
	fR = 20539388
	dl = b + 216
	fS = 0
	fT = m.G0
	t = fT - 64
	m.G0 = t
	dm = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = fS
	dn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = dm
	hL = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hL
	fU = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fU
	do = 20539392
	fV = *(*int32)(unsafe.Add(a, _consts[56]))
	if fV != 2 {
		goto bT
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = do
	Fn4273(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = dm
	fW = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fW == dp {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = t + 64
	fY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fY != 0 {
		goto bJ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ds = fZ
	goto aw
as:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(fp)
	Fn10592(m, b+48, fb+aO, v, c, l3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch c4 + 1 {
	case 0:
	case 1:
		goto bU
	default:
		goto bE
	case 3:
		goto bD
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = o
	ca = s
	l = q
	J = u
	d = fQ
	goto F
bU:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	c6 = c5 * 72
	c7 = aP + c6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	if c5 == 0 {
		b4 = o
		b5 = s
		b6 = q
		b7 = u
		b8 = aP
		goto n
	}
	c8 = o
	aQ = 0
	aR = s
	bH = q
	bI = u
bV:
	w = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if aS == -2 {
		goto bv
	}
	hD = *(*int64)(unsafe.Add(a, uint32(w+60)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = hD
	fr = *(*int32)(unsafe.Add(a, uint32(w+68)))
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aS
	hE = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hK
	au = Fn12723(m, 5)
	a = m.M
	if au == 0 {
		goto bC
	}
	fs = 0
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(au)+4)) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(au))) = fu
	if aS == -1 {
		goto bW
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != aS {
		goto H
	}
	aT = b + 160
	fv = m.G0
	W = fv - 16
	m.G0 = W
	bK = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	fw = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	da = c9 << 1
	if uint32(bK) < uint32(da) {
		goto bX
	}
	bL = bK
bY:
	Fn8635(m, W+bK, c9, fw, bL, 8, 16)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if fx != 1 {
		goto bZ
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, fy, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	b4 = aw
	b5 = aw
	b6 = bS
	b7 = aY
	b8 = c7
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db
	base.MemoryCopy(m, b+288, b+104, int32(72))
	if c != 0 {
		goto b1
	}
	aV = 1
J:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dc == -1 {
		goto b2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bN != dc {
		goto K
	}
	fC = m.G0
	X = fC - 16
	m.G0 = X
	bO = 4
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	fD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	de = dd << 1
	if uint32(bO) < uint32(de) {
		goto b3
	}
	bP = bO
b4:
	Fn8635(m, X+bO, dd, fD, bP, 8, 16)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if fE != 1 {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn8633(m, fF, fG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	av = Fn12723(m, 48)
	a = m.M
	if av == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(av))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	db = 1
	goto I
H:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bM = fB + bJ<<4
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(bM))) = 21474836480
	db = bJ + 1
	goto I
bX:
	bL = da
	goto bY
bZ:
	fA = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = fA
	m.G0 = W + 16
	goto H
b1:
	aU = Fn12723(m, c)
	a = m.M
	if aU == 0 {
		goto bA
	}
	if c == 0 {
		aV = aU
		goto J
	}
	base.MemoryCopy(m, aU, v, c)
	aV = aU
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = df
	base.MemoryCopy(m, b+216, b+288, int32(72))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aR != fJ {
		bS = bH
		aY = bI
		goto M
	}
	aX = b + 36
	fK = m.G0
	Y = fK - 16
	m.G0 = Y
	bQ = 4
	dg = *(*int32)(unsafe.Add(a, uint32(aX)))
	fL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	dh = dg << 1
	if uint32(bQ) < uint32(dh) {
		goto b6
	}
	bR = bQ
b7:
	Fn8635(m, Y+bQ, dg, fL, bR, 8, 72)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fM != 1 {
		goto b8
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, fN, fO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	ao = Fn12723(m, 48)
	a = m.M
	if ao == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	df = 1
	goto L
K:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+348))
	aW = fI + bN<<4
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	df = bN + 1
	goto L
b3:
	bP = de
	goto b4
b5:
	fH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fH
	m.G0 = X + 16
	goto K
M:
	dj = 72
	base.MemoryCopy(m, aY+s*72+aQ, b+216, dj)
	aw = aR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	dk = aQ + dj
	if c6 != dk {
		c8 = aw
		aQ = dk
		aR = aw
		bH = bS
		bI = aY
		goto bV
	}
	goto b0
b9:
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bS = di
	aY = di
	goto M
b6:
	bR = dh
	goto b7
b8:
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = fP
	m.G0 = Y + 16
	goto b9
bT:
	Fn9145(m, t+24, fR, t)
	a = m.M
	hM = *(*int64)(unsafe.Add(a, uint32(t)+24))
	if hM == 1 {
		hN = *(*int64)(unsafe.Add(a, uint32(t)+56))
		*(*int64)(unsafe.Add(a, uint32(I)+32)) = hN
		hO = *(*int64)(unsafe.Add(a, uint32(t)+48))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = hO
		hP = *(*int64)(unsafe.Add(a, uint32(t)+40))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(t)+32))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = hQ
		*(*int32)(unsafe.Add(a, uint32(I))) = 1
		goto o
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	fX = *(*int32)(unsafe.Add(a, _consts[61]))
	if fX != 0 {
		goto ca
	}
	dr = dq
cb:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dr
	goto o
ca:
	dr = do
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bY
	goto f
N:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn8633(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn8633(m, 4, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dy + 1
	if dy < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bZ
	goto f
bR:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dx + 1
	if 0 <= dx {
		goto cc
	}
	goto N
bQ:
	dv = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f6 != dv {
		goto cf
	}
	bW = dw
	bX = dv
O:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto f
bP:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	in = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = in
	goto f
bO:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a1 != 0 {
		goto cg
	}
	bU = 4
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hS
	goto f
bM:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(f3)
	goto f
bK:
	du = dt ^ -2147483648
	goto bL
cg:
	f5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = a1 << 2
	a3 = Fn12722(m, a2)
	a = m.M
	if a3 == 0 {
		goto ce
	}
	if a2 == 0 {
		bU = a3
		goto P
	}
	base.MemoryCopy(m, a3, f5, a2)
	bU = a3
	goto P
cf:
	if Z == 0 {
		bW = 1
		bX = 0
		goto O
	}
	bV = Fn12722(m, Z)
	a = m.M
	if bV == 0 {
		goto cd
	}
	if Z == 0 {
		goto ch
	}
	base.MemoryCopy(m, bV, dw, Z)
ch:
	bW = bV
	bX = Z
	goto O
bF:
	aq = b + 184
	a6 = Fn12722(m, 8)
	a = m.M
	if a6 != 0 {
		goto ci
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn11406(m, ap+4)
	a = m.M
	goto G
ci:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a6))) = 19765396
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+28)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dF)
	goto bI
az:
	b3 = b + 36
	dP = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if dQ == 0 {
		goto cj
	}
	dR = dQ
	ab = dP
ck:
	Fn9357(m, ab+16)
	a = m.M
	dS = ab + 56
	gu = *(*int32)(unsafe.Add(a, uint32(dS)))
	if gu == -1 {
		goto cl
	}
	Fn9358(m, dS)
	a = m.M
cl:
	gv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gv != -1 {
		goto cm
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[12]))
	if gw < gx {
		goto cn
	}
	Fn8601(m, a8)
	a = m.M
l:
	dV = dR + -1
	if dV != 0 {
		dR = dV
		ab = ab + 72
		goto ck
	}
cj:
	gy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gy == 0 {
		goto co
	}
	Fn12725(m, dP)
	a = m.M
co:
	Q = -1
	R = aZ
	S = b0
	T = b1
	goto d
aD:
	Fn9645(m, aa)
	a = m.M
	goto i
aE:
	dM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dN
	if dN != 0 {
		goto i
	}
	Fn2144(m, a7)
	a = m.M
	goto i
cm:
	Fn9645(m, ab)
	a = m.M
	goto l
cn:
	dT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dT {
		goto l
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dU
	if dU != 0 {
		goto l
	}
	Fn2144(m, a8)
	a = m.M
	goto l
bs:
	Fn9645(m, ac)
	a = m.M
	goto k
bt:
	dZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dZ {
		goto k
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = d0
	if d0 != 0 {
		goto k
	}
	Fn2144(m, ba)
	a = m.M
	goto k
bm:
	d2 = cT
	goto bn
bo:
	if h == 0 {
		goto bl
	}
	if d == 0 {
		N = h
		O = l
		goto g
	}
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(gG < gH) {
		Fn8601(m, d)
		a = m.M
		N = h
		O = l
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		N = h
		O = l
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 != 0 {
		N = h
		O = l
		goto g
	}
	Fn2144(m, d)
	a = m.M
	N = h
	O = l
	goto g
bj:
	Fn8570(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8566(m, ar+8)
	a = m.M
	goto bk
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	Fn2144(m, P)
	a = m.M
	aC = h
	aD = ad
	aE = l
	aF = J
	goto h
p:
	if d == 0 {
		C = H
		c = k
		o = ai
		s = aj
		p = G
		x = i
		v = j
		q = ak
		u = al
		D = i
		E = j
		F = k
		goto a
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[12]))
	if hk < hl {
		goto cp
	}
	Fn8601(m, d)
	a = m.M
	aC = ai
	aD = aj
	aE = ak
	aF = al
	goto h
cq:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn9637(m, b+104)
	a = m.M
	ai = h
	aj = ce
	ak = l
	al = J
	goto p
a8:
	if base.B2i32(cT&255 != bG)&c1 != 0 {
		goto cs
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ay) <= uint32(gX-h) {
		goto ct
	}
	bf = b + 36
	gY = m.G0
	af = gY - 16
	m.G0 = af
	cf = ay + h
	if uint32(ay) <= uint32(cf) {
		goto cu
	}
	el = 0
	Fn8633(m, el, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	ey = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ez == 0 {
		goto cv
	}
	eA = ez
	ah = ey
cw:
	Fn9357(m, ah+16)
	a = m.M
	eB = ah + 56
	hd = *(*int32)(unsafe.Add(a, uint32(eB)))
	if hd == -1 {
		goto cx
	}
	Fn9358(m, eB)
	a = m.M
cx:
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if he != -1 {
		goto cy
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[12]))
	if hf < hg {
		goto cz
	}
	Fn8601(m, bl)
	a = m.M
m:
	eE = eA + -1
	if eE != 0 {
		eA = eE
		ah = ah + 72
		goto cw
	}
cv:
	hh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hh == 0 {
		goto cA
	}
	Fn12725(m, ey)
	a = m.M
cA:
	ai = h
	aj = ce
	ak = l
	al = J
	goto p
Q:
	if gW != 0 {
		Fn12726(m, ek)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	ai = bk
	aj = bk
	ak = cq
	al = cq
	goto p
R:
	eo = 72
	cl = ek
	ep = cj
	cm = ck + cj*eo
	eq = ay * eo
cB:
	base.MemoryCopy(m, b+288, cl, int32(72))
	if c != 0 {
		goto cC
	}
	bh = 1
S:
	er = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if er == -1 {
		goto cD
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cn != er {
		goto T
	}
	g6 = m.G0
	ag = g6 - 16
	m.G0 = ag
	co = 4
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = es << 1
	if uint32(co) < uint32(et) {
		goto cE
	}
	cp = co
cF:
	Fn8635(m, ag+co, es, g7, cp, 8, 16)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if g8 != 1 {
		goto cG
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn8633(m, g9, ha)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if ay == 0 {
		bk = h
		cq = l
		goto Q
	}
	cj = h
	ck = l
	goto R
cH:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cj = g5
	ck = g4
	goto R
cu:
	cg = 4
	em = *(*int32)(unsafe.Add(a, uint32(bf)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	en = em << 1
	if uint32(cf) < uint32(en) {
		goto cI
	}
	ch = cf
cJ:
	if uint32(ch) < uint32(cg) {
		goto cK
	}
	ci = ch
cL:
	Fn8635(m, af+cg, em, gZ, ci, 8, 72)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if g0 != 1 {
		goto cM
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn8633(m, g1, g2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	ch = en
	goto cJ
cK:
	ci = cg
	goto cL
cM:
	g3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ci
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = g3
	m.G0 = af + 16
	goto cH
cN:
	bk = ew
	cq = ck
	goto Q
cC:
	bg = Fn12723(m, c)
	a = m.M
	if bg == 0 {
		goto cr
	}
	if c == 0 {
		bh = bg
		goto S
	}
	base.MemoryCopy(m, bg, v, c)
	bh = bg
	goto S
U:
	bj = 72
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eu
	ev = b + 216
	base.MemoryCopy(m, ev, b+288, bj)
	base.MemoryCopy(m, cm, ev, bj)
	ew = ep + 1
	ex = eq + -72
	if ex != 0 {
		cl = cl + bj
		ep = ew
		cm = cm + bj
		eq = ex
		goto cB
	}
	goto cN
cD:
	as = Fn12723(m, 48)
	a = m.M
	if as == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	eu = 1
	goto U
T:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bi = hc + cn<<4
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	eu = cn + 1
	goto U
cE:
	cp = et
	goto cF
cG:
	hb = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = hb
	m.G0 = ag + 16
	goto T
cy:
	Fn9645(m, ah)
	a = m.M
	goto m
cz:
	eC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eC {
		goto m
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eD
	if eD != 0 {
		goto m
	}
	Fn2144(m, bl)
	a = m.M
	goto m
ba:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		y = ae
		z = aB
		A = az
		B = aA
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		y = ae
		z = aB
		A = az
		B = aA
		goto b
	}
	Fn2144(m, d)
	a = m.M
	y = ae
	z = aB
	A = az
	B = aA
	goto b
cp:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		C = H
		c = k
		o = ai
		s = aj
		p = G
		x = i
		v = j
		q = ak
		u = al
		D = i
		E = j
		F = k
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		C = H
		c = k
		o = ai
		s = aj
		p = G
		x = i
		v = j
		q = ak
		u = al
		D = i
		E = j
		F = k
		goto a
	}
	Fn2144(m, d)
	a = m.M
	aC = ai
	aD = aj
	aE = ak
	aF = al
	goto h
a5:
	Fn9645(m, am)
	a = m.M
	goto j
a6:
	eN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eN {
		goto j
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eO
	if eO != 0 {
		goto j
	}
	Fn2144(m, bm)
	a = m.M
	goto j
}
func Fn10520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, eT, b, eU, cs, ct, eV, bn, e, cu, cv, eW, eX, aG, eY, aH int32
	var aI, bo, cw, U, cx, eZ, bp, bq, br, bs, cy, bt, cz, cA, e0, e1 int32
	var bu, f, cB, cC, e2, e3, aJ, e4, aK, aL, bv, cD, V, cE, e5, bw int32
	var bx, by, bz, cF, bA, cG, cH, e6, e7, e8, e9, fa, cI, bB, an, fb int32
	var cJ, fc, cK, fd, fe, aM, aN, ff, fg, cL, K, cM, cN, cO, cP, cQ int32
	var bC, cR, fh, cS, fi, n, cT, fj, fk, cU, cV, cW, cX, cY, bD, aO int32
	var cZ, bE, bF, c0, bG, L, C, c, o, s, p, x, v, q, u, D int32
	var E, F, c1, fl, fm, G, H, i, j, k, c2, fn, fo, c3, c4, aP int32
	var fp, c5, c6, c7, aQ, aR, bH, bI, w, aS, fq, au, fr, fs, ft, bJ int32
	var aT, fu, W, bK, c8, fv, c9, bL, fw, fx, fy, fz, fA, bM, av, da int32
	var aU, aV, db, bN, fB, X, bO, dc, fC, dd, bP, fD, fE, fF, fG, fH int32
	var aW, ao, de, fI, aX, fJ, Y, bQ, df, fK, dg, bR, fL, fM, fN, fO int32
	var dh, bS, aY, di, aw, dj, fP, I, fQ, dk, fR, fS, t, dl, dm, fT int32
	var dn, fU, do, fV, dp, fW, dq, fX, fY, dr, fZ, aZ, a0, f0, f1, f2 int32
	var bT, g, ds, dt, f3, f4, a1, f5, a2, a3, bU, du, Z, dv, f6, bV int32
	var bW, bX, bY, dw, bZ, dx, dy, f7, f8, dz, a4, f9, ga, gb, gc, ap int32
	var dA, dB, gd, ge, gf, gg, a5, dC, gh, dD, r, gi, aq, a6, dE, gj int32
	var gk, gl, gm, gn, b0, b1, dF, dG, b2, dH, dI, dJ, aa, dK, gp, gq int32
	var a7, gr, gs, dL, dM, dN, gt, b3, dO, dP, dQ, ab, dR, gu, gv, a8 int32
	var gw, gx, dS, dT, dU, gy, b4, b5, b6, b7, b8, a9, dV, b9, gz, ac int32
	var dW, dX, gA, gB, ba, gC, gD, dY, dZ, d0, gE, gF, h, ca, l, J int32
	var d, d1, d2, gG, gH, d3, d4, N, O, cb, cc, d5, d6, d7, d8, ad int32
	var P, ax, gI, ar, gJ, bb, gK, gL, gM, bc, d9, ea, eb, ec, gN, gO int32
	var gP, gQ, gR, ed, ee, gS, bd, gT, gU, gV, cd, gW, ef, be, eg, eh int32
	var ei, ae, ce, ej, gX, ay, gY, bf, gZ, af, cf, ek, cg, el, g0, em int32
	var ch, ci, g1, g2, g3, g4, g5, g6, cj, ck, en, cl, eo, cm, ep, bg int32
	var bh, eq, cn, g7, ag, co, er, g8, es, cp, g9, ha, hb, hc, hd, bi int32
	var as, et, bj, eu, ev, ew, bk, cq, ex, ey, ez, ah, eA, he, hf, bl int32
	var hg, hh, eB, eC, eD, hi, az, aA, aB, hj, hk, eE, eF, ai, aj, ak int32
	var al, hl, hm, eG, eH, aC, aD, aE, aF, y, z, A, B, cr, eI, eJ int32
	var eK, am, eL, hn, ho, bm, hp, hq, eM, eN, eO, hr, eP, eQ, Q, R int32
	var S, T, eR int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, eS, ia, ib, ic int64
	var id, ie, ig, ih, ii, ij int64
	var ik, il, im float64
	_, _, _ = e0, e6, fr
	at = 0
	eT = m.G0
	b = eT - 368
	m.G0 = b
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if cs == 2 {
		goto V
	}
	ct = cs
W:
	if ct&1 != 0 {
		goto X
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eV == -2147483641 {
		goto q
	}
	bn = Fn12723(m, 72)
	a = m.M
	if bn == 0 {
		goto Y
	}
	e = b + 216
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cu < 0 {
		goto Z
	}
	cv = 3
aa:
	switch cv {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
c:
	cA = b + 288
	Fn10560(m, cA, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	e0 = 0
	ht = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ht
	hu = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hu
	hv = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hx
	base.MemoryCopy(m, bn, cA, int32(72))
	eR = bn
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eR
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
aj:
	m.G0 = b + 368
	return
r:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	an = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(l1)))
	fe = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54])))
	if aN == fe {
		goto ak
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54]))) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[55]))) = fg + -1
	Fn2197(m, aN)
	a = m.M
	K = aN
al:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+3836)))
	cP = cO + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bC = K + -8
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bC
	cR = K + -4
	fh = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ | fh&3
	*(*int32)(unsafe.Add(a, uint32(K+28))) = cM
	*(*int32)(unsafe.Add(a, uint32(K+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(K+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(K+8))) = cM
	cS = cN + 3824
	fi = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = fi + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP))) = bC
	n = K
am:
	if n == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if bB != 0 {
		goto ao
	}
	cU = -2
	cV = bB
	cW = an
	cX = at
	cY = at
ap:
	bD = b + 192
	aO = 8
	cZ = e9 + aO
	bE = an + bB<<5
	bF = b + 104 | 4
	c0 = b + 164
	bG = 0
	L = b + 344
	C = cU
	c = cV
	o = bG
	s = bG
	p = cW
	x = cX
	v = cY
	q = aO
	u = aO
	D = at
	E = at
	F = at
a:
	c1 = base.B2i32(p == bE)
	if c1 == 0 {
		goto aq
	}
	G = bE
	H = -2
	i = D
	j = E
	k = F
ar:
	if C != -2 {
		goto as
	}
	if o != 0 {
		N = o
		O = q
		goto g
	}
	if fd == 0 {
		goto at
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(c2) < uint32(cK) {
		goto au
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19582823
	fn = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 367
	if fn != 2 {
		goto av
	}
	dr = 20539416
aw:
	fZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	aZ = Fn862(m, fZ, n)
	a = m.M
	if aZ == 0 {
		goto ax
	}
	b0 = o
	b1 = q
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto s
	}
	Fn2144(m, n)
	a = m.M
s:
	if aZ != 0 {
		goto az
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h5
	b2 = b + 36
	dH = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if dI == 0 {
		goto aA
	}
	dJ = dI
	aa = dH
aB:
	Fn9357(m, aa+16)
	a = m.M
	dK = aa + 56
	gp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gp == -1 {
		goto aC
	}
	Fn9358(m, dK)
	a = m.M
aC:
	gq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gq != -1 {
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[12]))
	if gr < gs {
		goto aE
	}
	Fn8601(m, a7)
	a = m.M
i:
	dN = dJ + -1
	if dN != 0 {
		dJ = dN
		aa = aa + 72
		goto aB
	}
aA:
	gt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gt == 0 {
		goto aF
	}
	Fn12725(m, dH)
	a = m.M
aF:
	Q = 1
	R = aZ
	S = b0
	T = b1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	ih = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ij
	goto aj
aG:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if e7 != 2 {
		goto r
	}
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e8)
	goto r
X:
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e1 == -2147483641 {
		goto q
	}
	bu = Fn12723(m, 72)
	a = m.M
	if bu == 0 {
		goto aG
	}
	f = b + 216
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cB < 0 {
		goto aH
	}
	cC = 3
aI:
	switch cC {
	default:
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
e:
	cH = b + 288
	Fn10560(m, cH, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	e6 = 0
	hz = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hz
	hA = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hA
	hB = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hB
	hC = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hC
	hD = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hD
	base.MemoryCopy(m, bu, cH, int32(72))
	eR = bu
	goto ai
V:
	ct = eU
	goto W
aQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	goto c
t:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8633(m, 1, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8633(m, 4, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cz + 1
	if cz < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	goto c
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cy + 1
	if 0 <= cy {
		goto aQ
	}
	goto t
af:
	cw = -1
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eZ != cw {
		goto aT
	}
	bq = cx
	br = cw
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	ik = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ik
	goto c
ad:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 0 {
		goto aU
	}
	bo = 4
v:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hs
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(eW)
	goto c
Z:
	cv = cu ^ -2147483648
	goto aa
aU:
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = aG << 2
	aI = Fn12722(m, aH)
	a = m.M
	if aI == 0 {
		goto aS
	}
	if aH == 0 {
		bo = aI
		goto v
	}
	base.MemoryCopy(m, aI, eY, aH)
	bo = aI
	goto v
aT:
	if U == 0 {
		bq = 1
		br = 0
		goto u
	}
	bp = Fn12722(m, U)
	a = m.M
	if bp == 0 {
		goto aR
	}
	if U == 0 {
		goto aV
	}
	base.MemoryCopy(m, bp, cx, U)
aV:
	bq = bp
	br = U
	goto u
aW:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bz
	goto e
w:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8633(m, 1, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8633(m, 4, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
	if cG < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	goto e
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cF + 1
	if 0 <= cF {
		goto aW
	}
	goto w
aN:
	cD = -1
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e5 != cD {
		goto aZ
	}
	bx = cE
	by = cD
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto e
aM:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	il = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = il
	goto e
aL:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ != 0 {
		goto a0
	}
	bv = 4
y:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hy
	goto e
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(e2)
	goto e
aH:
	cC = cB ^ -2147483648
	goto aI
a0:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = aJ << 2
	aL = Fn12722(m, aK)
	a = m.M
	if aL == 0 {
		goto aY
	}
	if aK == 0 {
		bv = aL
		goto y
	}
	base.MemoryCopy(m, aL, e4, aK)
	bv = aL
	goto y
aZ:
	if V == 0 {
		bx = 1
		by = 0
		goto x
	}
	bw = Fn12722(m, V)
	a = m.M
	if bw == 0 {
		goto aX
	}
	if V == 0 {
		goto a1
	}
	base.MemoryCopy(m, bw, cE, V)
a1:
	bx = bw
	by = V
	goto x
b:
	cr = b + 36
	eI = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if eJ == 0 {
		goto a2
	}
	eK = eJ
	am = eI
a3:
	Fn9357(m, am+16)
	a = m.M
	eL = am + 56
	hn = *(*int32)(unsafe.Add(a, uint32(eL)))
	if hn == -1 {
		goto a4
	}
	Fn9358(m, eL)
	a = m.M
a4:
	ho = *(*int32)(unsafe.Add(a, uint32(am)))
	if ho != -1 {
		goto a5
	}
	bm = *(*int32)(unsafe.Add(a, uint32(am+4)))
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[12]))
	if hp < hq {
		goto a6
	}
	Fn8601(m, bm)
	a = m.M
j:
	eO = eK + -1
	if eO != 0 {
		eK = eO
		am = am + 72
		goto a3
	}
a2:
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if hr == 0 {
		goto a7
	}
	Fn12725(m, eI)
	a = m.M
a7:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		Q = y
		R = z
		S = A
		T = B
		goto d
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		Q = y
		R = z
		S = A
		T = B
		goto d
	}
	Fn2144(m, n)
	a = m.M
	Q = y
	R = z
	S = A
	T = B
	goto d
an:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cL = Fn4220(m, 20190240)
	a = m.M
	if cL != 0 {
		K = cL
		goto al
	}
	Fn1777(m, 20193444)
	a = m.M
	n = 0
	goto am
ao:
	fj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cU = -1
	cV = fk
	cW = an + 32
	cX = an + 16
	cY = fj
	goto ap
aq:
	fl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = p + 32
	H = -1
	i = p + 16
	j = fl
	k = fm
	goto ar
h:
	C = H
	c = k
	o = aC
	s = aD
	p = G
	x = i
	v = j
	q = aE
	u = aF
	D = i
	E = j
	F = k
	goto a
z:
	switch ae {
	case 0:
		goto a8
	default:
	case 2:
		goto a9
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ig
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		y = ae
		z = aB
		A = az
		B = aA
		goto b
	}
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[12]))
	if hj < hk {
		goto ba
	}
	Fn8601(m, d)
	a = m.M
	y = ae
	z = aB
	A = az
	B = aA
	goto b
bb:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ei = 1
	y = eg
	z = ei
	A = ei
	B = eh
	goto b
bd:
	if fc == 0 {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(gS) <= uint32(cJ) {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	bd = Fn12723(m, 7)
	a = m.M
	if bd == 0 {
		goto bc
	}
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(bd)+3)) = gU
	gV = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	cd = Fn12723(m, 72)
	a = m.M
	if cd == 0 {
		goto bb
	}
	gW = m.G0
	ef = 16
	be = gW - ef
	m.G0 = be
	Fn10559(m, be, l2)
	a = m.M
	Fn10560(m, b+288, be)
	a = m.M
	m.G0 = be + ef
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 2147483674
	base.MemoryCopy(m, cd, b+288, int32(72))
	eg = gT
	eh = cd
	goto A
be:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[12]))
	if gQ < gR {
		goto bf
	}
	Fn8601(m, P)
	a = m.M
	aC = h
	aD = ad
	aE = l
	aF = J
	goto h
B:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	y = 1
	z = c
	A = gO
	B = gP
	goto b
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto be
	}
	ax = b + 288
	gI = m.G0
	ar = gI - 48
	m.G0 = ar
	gJ = Fn1807(m, n, d, P)
	a = m.M
	if -1 < gJ {
		eS = 0
		goto bg
	}
	bb = Fn4125(m)
	a = m.M
	if bb == 0 {
		goto bh
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gL = *(*int32)(unsafe.Add(a, _consts[23]))
	if gL == 2 {
		goto bi
	}
	Fn8564(m, ar+47)
	a = m.M
bi:
	gM = *(*int32)(unsafe.Add(a, _consts[24]))
	if gK == gM {
		goto bj
	}
	Fn8565(m, ar+8, bb)
	a = m.M
bk:
	bc = ar + 8
	h6 = *(*int64)(unsafe.Add(a, uint32(bc)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = h9
	eS = 1
bg:
	*(*int64)(unsafe.Add(a, uint32(ax))) = eS
	d9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ea
	if ea != 0 {
		goto D
	}
	Fn2144(m, P)
	a = m.M
D:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		goto E
	}
	Fn2144(m, d)
	a = m.M
E:
	m.G0 = ar + 48
	gN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if gN == 0 {
		goto bd
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ic
	goto B
bl:
	Fn10249(m, b+104, cZ, x, l3)
	a = m.M
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d8 != -1 {
		ae = d8
		ce = d7
		goto z
	}
	ad = d7
	goto C
g:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cc = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d5 {
		Q = cc
		R = cb
		S = N
		T = O
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d6
	if d6 != 0 {
		Q = cc
		R = cb
		S = N
		T = O
		goto d
	}
	Fn2144(m, n)
	a = m.M
	Q = cc
	R = cb
	S = N
	T = O
	goto d
F:
	if p == bE {
		goto bm
	}
	d1 = 0
bn:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(d1)
	if fb&1 != 0 {
		goto bo
	}
	Fn10249(m, b+104, cZ, x, l3)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 == -1 {
		ad = ca
		goto C
	}
	ae = d2
	ce = ca
	goto z
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	a9 = b + 88
	dV = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gz = base.I32_div_u_s(dV-b9, int32(72))
	if dV == b9 {
		goto bp
	}
	ac = b9
	dW = gz
bq:
	Fn9357(m, ac+16)
	a = m.M
	dX = ac + 56
	gA = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gA == -1 {
		goto br
	}
	Fn9358(m, dX)
	a = m.M
br:
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gB != -1 {
		goto bs
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[12]))
	if gC < gD {
		goto bt
	}
	Fn8601(m, ba)
	a = m.M
k:
	d0 = dW + -1
	if d0 != 0 {
		ac = ac + 72
		dW = d0
		goto bq
	}
bp:
	gE = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if gE == 0 {
		goto bu
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn12725(m, gF)
	a = m.M
bu:
	h = b4
	ca = b5
	l = b6
	J = b7
	d = 0
	goto F
bv:
	b4 = c7
	b5 = aR
	b6 = bH
	b7 = bI
	b8 = w + 72
	goto n
bw:
	Fn8570(m, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn9637(m, b+48)
	a = m.M
	aC = o
	aD = s
	aE = q
	aF = u
	goto h
bE:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h2
	gl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = c3
	z = gn
	A = gl
	B = gm
	goto b
ax:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	dz = f8 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = f7
	if a4 == 0 {
		goto bF
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ga = *(*int32)(unsafe.Add(a, _consts[23]))
	if ga == 2 {
		goto bG
	}
	gb = 0
	gc = m.G0
	ap = gc - 16
	m.G0 = ap
	dA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = gb
	dB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b + 367
	gd = *(*int32)(unsafe.Add(a, _consts[23]))
	if gd != 2 {
		goto bH
	}
	Fn4273(m, dB)
	a = m.M
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = dA
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if gf == ge {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = ap + 16
bG:
	gg = *(*int32)(unsafe.Add(a, _consts[24]))
	if f9 == gg {
		goto bw
	}
	a5 = b + 184
	dC = 0
	gh = m.G0
	dD = 48
	r = gh - dD
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(dC)
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(dC)
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+47)) = uint8(gi)
	Fn11411(m, r+36, r+47)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(a5))) = hZ
	m.G0 = r + dD
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b0 = gj
	b1 = gk
	goto ay
bJ:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hV
	goto B
au:
	a0 = Fn12723(m, 7)
	a = m.M
	if a0 == 0 {
		goto by
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(a0)+3)) = f1
	f2 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(a0))) = f2
	bT = Fn12723(m, 72)
	a = m.M
	if bT == 0 {
		goto bx
	}
	g = b + 216
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ds < 0 {
		goto bK
	}
	dt = 3
bL:
	switch dt {
	default:
	case 1:
		goto bM
	case 2:
		goto bN
	case 3:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	case 6:
		goto bR
	case 7:
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
f:
	dy = b + 288
	Fn10560(m, dy, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 32212254745
	base.MemoryCopy(m, bT, dy, int32(72))
	eg = f0
	eh = bT
	goto A
av:
	I = b + 288
	fQ = 20539412
	dk = b + 216
	fR = 0
	fS = m.G0
	t = fS - 64
	m.G0 = t
	dl = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = fR
	dm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = dl
	hM = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hM
	fT = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fT
	dn = 20539416
	fU = *(*int32)(unsafe.Add(a, _consts[67]))
	if fU != 2 {
		goto bT
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = do
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dn
	Fn4273(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = dl
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fV == do {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = t + 64
	fX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fX != 0 {
		goto bJ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dr = fY
	goto aw
as:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(fo)
	Fn10592(m, b+48, fa+aO, v, c, l3)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch c3 + 1 {
	case 0:
	case 1:
		goto bU
	default:
		goto bE
	case 3:
		goto bD
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = o
	ca = s
	l = q
	J = u
	d = fP
	goto F
bU:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	c5 = c4 * 72
	c6 = aP + c5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	if c4 == 0 {
		b4 = o
		b5 = s
		b6 = q
		b7 = u
		b8 = aP
		goto n
	}
	c7 = o
	aQ = 0
	aR = s
	bH = q
	bI = u
bV:
	w = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if aS == -2 {
		goto bv
	}
	hE = *(*int64)(unsafe.Add(a, uint32(w+60)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = hE
	fq = *(*int32)(unsafe.Add(a, uint32(w+68)))
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aS
	hF = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hL
	au = Fn12723(m, 5)
	a = m.M
	if au == 0 {
		goto bC
	}
	fr = 0
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(au)+4)) = uint8(fs)
	ft = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(au))) = ft
	if aS == -1 {
		goto bW
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != aS {
		goto H
	}
	aT = b + 160
	fu = m.G0
	W = fu - 16
	m.G0 = W
	bK = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	fv = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c9 = c8 << 1
	if uint32(bK) < uint32(c9) {
		goto bX
	}
	bL = bK
bY:
	Fn8635(m, W+bK, c8, fv, bL, 8, 16)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if fw != 1 {
		goto bZ
	}
	fx = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, fx, fy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	b4 = aw
	b5 = aw
	b6 = bS
	b7 = aY
	b8 = c6
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	base.MemoryCopy(m, b+288, b+104, int32(72))
	if c != 0 {
		goto b1
	}
	aV = 1
J:
	db = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if db == -1 {
		goto b2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bN != db {
		goto K
	}
	fB = m.G0
	X = fB - 16
	m.G0 = X
	bO = 4
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	fC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = dc << 1
	if uint32(bO) < uint32(dd) {
		goto b3
	}
	bP = bO
b4:
	Fn8635(m, X+bO, dc, fC, bP, 8, 16)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if fD != 1 {
		goto b5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn8633(m, fE, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	av = Fn12723(m, 48)
	a = m.M
	if av == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(av))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	da = 1
	goto I
H:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bM = fA + bJ<<4
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(bM))) = 21474836480
	da = bJ + 1
	goto I
bX:
	bL = c9
	goto bY
bZ:
	fz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = fz
	m.G0 = W + 16
	goto H
b1:
	aU = Fn12723(m, c)
	a = m.M
	if aU == 0 {
		goto bA
	}
	if c == 0 {
		aV = aU
		goto J
	}
	base.MemoryCopy(m, aU, v, c)
	aV = aU
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = de
	base.MemoryCopy(m, b+216, b+288, int32(72))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aR != fI {
		bS = bH
		aY = bI
		goto M
	}
	aX = b + 36
	fJ = m.G0
	Y = fJ - 16
	m.G0 = Y
	bQ = 4
	df = *(*int32)(unsafe.Add(a, uint32(aX)))
	fK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	dg = df << 1
	if uint32(bQ) < uint32(dg) {
		goto b6
	}
	bR = bQ
b7:
	Fn8635(m, Y+bQ, df, fK, bR, 8, 72)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fL != 1 {
		goto b8
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, fM, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	ao = Fn12723(m, 48)
	a = m.M
	if ao == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	de = 1
	goto L
K:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+348))
	aW = fH + bN<<4
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	de = bN + 1
	goto L
b3:
	bP = dd
	goto b4
b5:
	fG = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fG
	m.G0 = X + 16
	goto K
M:
	di = 72
	base.MemoryCopy(m, aY+s*72+aQ, b+216, di)
	aw = aR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	dj = aQ + di
	if c5 != dj {
		c7 = aw
		aQ = dj
		aR = aw
		bH = bS
		bI = aY
		goto bV
	}
	goto b0
b9:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bS = dh
	aY = dh
	goto M
b6:
	bR = dg
	goto b7
b8:
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = fO
	m.G0 = Y + 16
	goto b9
bT:
	Fn9145(m, t+24, fQ, t)
	a = m.M
	hN = *(*int64)(unsafe.Add(a, uint32(t)+24))
	if hN == 1 {
		hO = *(*int64)(unsafe.Add(a, uint32(t)+56))
		*(*int64)(unsafe.Add(a, uint32(I)+32)) = hO
		hP = *(*int64)(unsafe.Add(a, uint32(t)+48))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(t)+40))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = hQ
		hR = *(*int64)(unsafe.Add(a, uint32(t)+32))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = hR
		*(*int32)(unsafe.Add(a, uint32(I))) = 1
		goto o
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	fW = *(*int32)(unsafe.Add(a, _consts[70]))
	if fW != 0 {
		goto ca
	}
	dq = dp
cb:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dq
	goto o
ca:
	dq = dn
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bY
	goto f
N:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn8633(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn8633(m, 4, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dx + 1
	if dx < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bZ
	goto f
bR:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dw + 1
	if 0 <= dw {
		goto cc
	}
	goto N
bQ:
	du = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f6 != du {
		goto cf
	}
	bW = dv
	bX = du
O:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto f
bP:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	im = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = im
	goto f
bO:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a1 != 0 {
		goto cg
	}
	bU = 4
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hS
	goto f
bM:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(f3)
	goto f
bK:
	dt = ds ^ -2147483648
	goto bL
cg:
	f5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = a1 << 2
	a3 = Fn12722(m, a2)
	a = m.M
	if a3 == 0 {
		goto ce
	}
	if a2 == 0 {
		bU = a3
		goto P
	}
	base.MemoryCopy(m, a3, f5, a2)
	bU = a3
	goto P
cf:
	if Z == 0 {
		bW = 1
		bX = 0
		goto O
	}
	bV = Fn12722(m, Z)
	a = m.M
	if bV == 0 {
		goto cd
	}
	if Z == 0 {
		goto ch
	}
	base.MemoryCopy(m, bV, dv, Z)
ch:
	bW = bV
	bX = Z
	goto O
bF:
	aq = b + 184
	a6 = Fn12722(m, 8)
	a = m.M
	if a6 != 0 {
		goto ci
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn11406(m, ap+4)
	a = m.M
	goto G
ci:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a6))) = 19765396
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+28)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dE)
	goto bI
az:
	b3 = b + 36
	dO = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if dP == 0 {
		goto cj
	}
	dQ = dP
	ab = dO
ck:
	Fn9357(m, ab+16)
	a = m.M
	dR = ab + 56
	gu = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gu == -1 {
		goto cl
	}
	Fn9358(m, dR)
	a = m.M
cl:
	gv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gv != -1 {
		goto cm
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[12]))
	if gw < gx {
		goto cn
	}
	Fn8601(m, a8)
	a = m.M
l:
	dU = dQ + -1
	if dU != 0 {
		dQ = dU
		ab = ab + 72
		goto ck
	}
cj:
	gy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gy == 0 {
		goto co
	}
	Fn12725(m, dO)
	a = m.M
co:
	Q = -1
	R = aZ
	S = b0
	T = b1
	goto d
aD:
	Fn9645(m, aa)
	a = m.M
	goto i
aE:
	dL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dL {
		goto i
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dM
	if dM != 0 {
		goto i
	}
	Fn2144(m, a7)
	a = m.M
	goto i
cm:
	Fn9645(m, ab)
	a = m.M
	goto l
cn:
	dS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dS {
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dT
	if dT != 0 {
		goto l
	}
	Fn2144(m, a8)
	a = m.M
	goto l
bs:
	Fn9645(m, ac)
	a = m.M
	goto k
bt:
	dY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dZ
	if dZ != 0 {
		goto k
	}
	Fn2144(m, ba)
	a = m.M
	goto k
bm:
	d1 = cT
	goto bn
bo:
	if h == 0 {
		goto bl
	}
	if d == 0 {
		N = h
		O = l
		goto g
	}
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(gG < gH) {
		Fn8601(m, d)
		a = m.M
		N = h
		O = l
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d3 {
		N = h
		O = l
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d4
	if d4 != 0 {
		N = h
		O = l
		goto g
	}
	Fn2144(m, d)
	a = m.M
	N = h
	O = l
	goto g
bj:
	Fn8570(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8566(m, ar+8)
	a = m.M
	goto bk
bf:
	ed = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ed {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ee
	if ee != 0 {
		C = H
		c = k
		o = h
		s = ad
		p = G
		x = i
		v = j
		q = l
		u = J
		D = i
		E = j
		F = k
		goto a
	}
	Fn2144(m, P)
	a = m.M
	aC = h
	aD = ad
	aE = l
	aF = J
	goto h
p:
	if d == 0 {
		C = H
		c = k
		o = ai
		s = aj
		p = G
		x = i
		v = j
		q = ak
		u = al
		D = i
		E = j
		F = k
		goto a
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[12]))
	if hl < hm {
		goto cp
	}
	Fn8601(m, d)
	a = m.M
	aC = ai
	aD = aj
	aE = ak
	aF = al
	goto h
cq:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn9637(m, b+104)
	a = m.M
	ai = h
	aj = ce
	ak = l
	al = J
	goto p
a8:
	if base.B2i32(cT&255 != bG)&c1 != 0 {
		goto cs
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ay) <= uint32(gY-h) {
		goto ct
	}
	bf = b + 36
	gZ = m.G0
	af = gZ - 16
	m.G0 = af
	cf = ay + h
	if uint32(ay) <= uint32(cf) {
		goto cu
	}
	ek = 0
	Fn8633(m, ek, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ey == 0 {
		goto cv
	}
	ez = ey
	ah = ex
cw:
	Fn9357(m, ah+16)
	a = m.M
	eA = ah + 56
	he = *(*int32)(unsafe.Add(a, uint32(eA)))
	if he == -1 {
		goto cx
	}
	Fn9358(m, eA)
	a = m.M
cx:
	hf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hf != -1 {
		goto cy
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[12]))
	if hg < hh {
		goto cz
	}
	Fn8601(m, bl)
	a = m.M
m:
	eD = ez + -1
	if eD != 0 {
		ez = eD
		ah = ah + 72
		goto cw
	}
cv:
	hi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hi == 0 {
		goto cA
	}
	Fn12725(m, ex)
	a = m.M
cA:
	ai = h
	aj = ce
	ak = l
	al = J
	goto p
Q:
	if gX != 0 {
		Fn12726(m, ej)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	ai = bk
	aj = bk
	ak = cq
	al = cq
	goto p
R:
	en = 72
	cl = ej
	eo = cj
	cm = ck + cj*en
	ep = ay * en
cB:
	base.MemoryCopy(m, b+288, cl, int32(72))
	if c != 0 {
		goto cC
	}
	bh = 1
S:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if eq == -1 {
		goto cD
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cn != eq {
		goto T
	}
	g7 = m.G0
	ag = g7 - 16
	m.G0 = ag
	co = 4
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	es = er << 1
	if uint32(co) < uint32(es) {
		goto cE
	}
	cp = co
cF:
	Fn8635(m, ag+co, er, g8, cp, 8, 16)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if g9 != 1 {
		goto cG
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn8633(m, ha, hb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if ay == 0 {
		bk = h
		cq = l
		goto Q
	}
	cj = h
	ck = l
	goto R
cH:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cj = g6
	ck = g5
	goto R
cu:
	cg = 4
	el = *(*int32)(unsafe.Add(a, uint32(bf)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	em = el << 1
	if uint32(cf) < uint32(em) {
		goto cI
	}
	ch = cf
cJ:
	if uint32(ch) < uint32(cg) {
		goto cK
	}
	ci = ch
cL:
	Fn8635(m, af+cg, el, g0, ci, 8, 72)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if g1 != 1 {
		goto cM
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn8633(m, g2, g3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	ch = em
	goto cJ
cK:
	ci = cg
	goto cL
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ci
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = g4
	m.G0 = af + 16
	goto cH
cN:
	bk = ev
	cq = ck
	goto Q
cC:
	bg = Fn12723(m, c)
	a = m.M
	if bg == 0 {
		goto cr
	}
	if c == 0 {
		bh = bg
		goto S
	}
	base.MemoryCopy(m, bg, v, c)
	bh = bg
	goto S
U:
	bj = 72
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = et
	eu = b + 216
	base.MemoryCopy(m, eu, b+288, bj)
	base.MemoryCopy(m, cm, eu, bj)
	ev = eo + 1
	ew = ep + -72
	if ew != 0 {
		cl = cl + bj
		eo = ev
		cm = cm + bj
		ep = ew
		goto cB
	}
	goto cN
cD:
	as = Fn12723(m, 48)
	a = m.M
	if as == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 3
	et = 1
	goto U
T:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bi = hd + cn<<4
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	et = cn + 1
	goto U
cE:
	cp = es
	goto cF
cG:
	hc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = hc
	m.G0 = ag + 16
	goto T
cy:
	Fn9645(m, ah)
	a = m.M
	goto m
cz:
	eB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eB {
		goto m
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eC
	if eC != 0 {
		goto m
	}
	Fn2144(m, bl)
	a = m.M
	goto m
ba:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		y = ae
		z = aB
		A = az
		B = aA
		goto b
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		y = ae
		z = aB
		A = az
		B = aA
		goto b
	}
	Fn2144(m, d)
	a = m.M
	y = ae
	z = aB
	A = az
	B = aA
	goto b
cp:
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		C = H
		c = k
		o = ai
		s = aj
		p = G
		x = i
		v = j
		q = ak
		u = al
		D = i
		E = j
		F = k
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		C = H
		c = k
		o = ai
		s = aj
		p = G
		x = i
		v = j
		q = ak
		u = al
		D = i
		E = j
		F = k
		goto a
	}
	Fn2144(m, d)
	a = m.M
	aC = ai
	aD = aj
	aE = ak
	aF = al
	goto h
a5:
	Fn9645(m, am)
	a = m.M
	goto j
a6:
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		goto j
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eN
	if eN != 0 {
		goto j
	}
	Fn2144(m, bm)
	a = m.M
	goto j
}
func Fn10633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f5, b, f6, an, cR, h, e, ao, bg, cS, ap, bh, bi, W, p, cT int32
	var cU, cV, cW, cX, cY, bj, aq, bk, cZ, bl, bm, bn, bo, bp, ar, bq int32
	var f7, c0, c1, c2, c3, br, c4, E, c5, as, at, f8, c6, bs, c7, f9 int32
	var c8, c9, da, bt, bu, ga, db, gb, dc, dd, au, av, X, bv, bw, de int32
	var bx, df, dg, dh, di, dj, aw, ax, gc, dk, dl, dm, ay, dn, do, Y int32
	var by, az, gd, dp, dq, dr, ge, s, aA, aB, ds, aC, bz, gf, z, dt int32
	var du, aD, gg, dv, dw, F, Z, aE, bA, gh, A, dx, dy, aF, gi, dz int32
	var dA, G, gj, dB, bB, dC, aa, bC, aG, bD, aH, dD, bE, H, dE, bF int32
	var dF, dG, q, bG, dH, dI, dJ, dK, dL, dM, dN, bH, bI, I, dO, dP int32
	var bJ, aI, dQ, gk, dR, dS, bK, bL, bM, aJ, r, aK, bN, ab, dT, dU int32
	var bO, J, bP, gl, d, bQ, dV, bR, bS, bT, bU, bV, aL, bW, bX, gm int32
	var dW, ac, aM, bY, dX, dY, dZ, gn, d0, d1, d2, bZ, d3, aN, aO, aP int32
	var ad, d4, b0, ae, K, aQ, L, b1, aR, gp, b2, d5, b3, b4, b5, d6 int32
	var gq, b6, b7, aS, aT, gr, c, b8, aU, aV, d7, gs, d8, d9, ea, eb int32
	var ec, ed, ee, N, b9, ef, ca, gt, eg, eh, gu, ei, cb, ej, aW, ek int32
	var el, cc, em, cd, gv, af, ce, cf, en, gw, cg, aX, eo, ep, eq, er int32
	var ch, ci, es, et, eu, ev, gx, aY, cj, ew, ex, ck, cl, ey, ez, cm int32
	var cn, O, P, n, B, eA, co, eB, eC, gy, gz, C, Q, o, D, eD int32
	var cp, eE, eF, gA, gB, eG, eH, g, i, j, ag, ah, ai int32
	var cq, eI, cr, eJ, eK, cs, ct, aj, eL, eM, eN, cu, eO, cv, eP, eQ int64
	var eR, cw, eS, cx, eT, eU, eV, aZ, a0, eW, eX, R, cy, eY, eZ, cz int64
	var cA, cB, ak, al, a1, cC, am, cD, cE, cF, e0, a2, k, f, e1, cG int64
	var S, e2, e3, a3, e4, e5, e6, e7, e8, gC, e9, gD, gE, gF, fa, cH int64
	var a4, gG, fb, fc, fd, cI, fe, gH, ff, fg, fh, a5, cJ, fi, fj, t int64
	var fk, fl, fm, cK, a6, fn, fo, fp, fq, T, gI, cL, cM, a7, gJ, fr int64
	var fs, ft, cN, fu, gK, fv, fw, fx, a8, cO, fy, fz, u, fA, fB, fC int64
	var cP, a9, fD, fE, fF, fG, U, gL, fH, fI, fJ, ba, fK, bb, fL, fM int64
	var v, fN, fO, gM, fP, fQ, gN, bc, fR, fS, gO, w, V, fT, fU, fV int64
	var gP, fW, fX, gQ, bd, fY, fZ, gR, x, y, cQ, l int64
	var f0, gS, be, f1, gT, bf, f2, f3, f4 float64
	_, _, _, _ = gb, gg, gi, gu
	f5 = m.G0
	b = f5 - 1600
	m.G0 = b
	if l2 != 0 {
		goto V
	}
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f6)
	ag = l0
	ah = b
	ai = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ai)
	m.G0 = ah + 1600
	return
V:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch an + -43 {
	case 0, 2:
		goto W
	default:
		h = l1
		e = l2
	}
X:
	if uint32(e) < 8 {
		bh = h
		ct = 0
		bi = e
		goto i
	}
	ao = h
	cq = 0
	bg = e
Y:
	eI = *(*int64)(unsafe.Add(a, uint32(ao)))
	cr = eI + -3472328296227680304
	if base.B2i32((eI+5063812098665367110|cr)&-9187201950435737472 == 0) == 0 {
		bh = ao
		ct = cq
		bi = bg
		goto i
	}
	eJ = cr*10 + int64(uint64(cr)>>8)
	eK = 1095216660735
	cs = int64(uint64(int64(uint64(eJ)>>16)&eK*42949672960001+eJ&eK*4294967296000100)>>32) + cq*100000000
	cS = ao + 8
	ap = bg + -8
	if 7 < uint32(ap) {
		ao = cS
		cq = cs
		bg = ap
		goto Y
	}
	if ap != 0 {
		bh = cS
		ct = cs
		bi = ap
		goto i
	}
	eM = cs
	eN = 0
	cX = 1
Z:
	ak = eM
	au = 0
	al = 0
	a1 = eN
	av = cX
	X = e
j:
	if 20 <= X {
		goto aa
	}
	aB = 0
	k = ak
	f = al
v:
	if av == 0 {
		goto c
	}
	if base.B2i32(uint64(f+-38) < 18446744073709551556)|base.B2i32(9007199254740992 < uint64(k))|aB != 0 {
		goto k
	}
	if 22 < f {
		goto ab
	}
	ds = base.I32_wrap_i64(f)
	f0 = base.F64_convert_i64_u(k)
	if f < 0 {
		goto ac
	}
	gS = *(*float64)(unsafe.Add(a, uint32(ds<<3)+uint32(_consts[71])))
	bf = base.F64_mul(gS, f0)
w:
	if an == 45 {
		goto ad
	}
	f2 = bf
ae:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = f2
	ag = l0
	ah = b
	ai = 0
	goto f
a:
	f3 = base.F64_reinterpret_i64(base.I64_extend_i32_u(j)<<52 | l)
	if an == 45 {
		goto af
	}
	f4 = f3
ag:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = f4
	ag = g
	ah = i
	ai = 0
	goto f
l:
	base.MemoryCopy(m, b+36, b+816, int32(780))
	v = 0
	cd = 0
	gv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gv == cd {
		g = l0
		i = b
		l = v
		j = cd
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af < -324 {
		g = l0
		i = b
		l = v
		j = cd
		goto a
	}
	ce = 2047
	if 309 < af {
		g = l0
		i = b
		l = v
		j = ce
		goto a
	}
	if 1 <= af {
		goto ah
	}
	ep = af
	eq = 0
ai:
	er = b + 44
	ch = ep
	ci = eq
aj:
	if ch != 0 {
		goto ak
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if 4 < uint32(es) {
		ex = ci
		goto x
	}
	et = 2
	if uint32(es) < uint32(et) {
		goto al
	}
	eu = 1
am:
	aY = eu
y:
	Fn11155(m, b+36, aY)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cj <= 2047 {
		goto an
	}
	g = l0
	i = b
	l = v
	j = 2047
	goto a
z:
	em = 19 - cc
	if em == 0 {
		goto l
	}
	base.MemoryFill(m, b+816+cc+8, int32(0), em)
	goto l
A:
	if aV == 0 {
		goto B
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if gs|32 != 101 {
		goto B
	}
	d8 = aV + -1
	if d8 != 0 {
		goto ao
	}
	el = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = d7 + el
B:
	if 18 < uint32(b8) {
		goto l
	}
	cc = b8
	goto z
m:
	if ae != 0 {
		goto aq
	}
	b6 = 0
	b7 = aQ
C:
	b8 = b6
	aU = b0
	aV = K
	d7 = b7
	goto A
g:
	d4 = ad - aO
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = d4
	b0 = aN
	ae = aP
	K = ad
	aQ = d4
	goto m
D:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dW = gm + -48
	if 9 < uint32(dW&255) {
		d2 = aL
		bZ = bW
		d3 = bX
		goto E
	}
	ac = bW
	aM = aL + 1
	bY = bX
	dX = dW
ar:
	if 767 < uint32(ac) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(dC+ac))) = uint8(dX)
as:
	if bY == 1 {
		goto at
	}
	dY = bY + -1
	dZ = 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	d0 = gn + -48
	if 9 < uint32(d0&255) {
		d1 = dY
		goto F
	}
	ac = ac + dZ
	aM = aM + dZ
	bY = dY
	dX = d0
	goto ar
G:
	if bV != 0 {
		aL = bT
		bW = bU
		bX = bV
		goto D
	}
	aN = bT
	aO = bL
	aP = bU
	ad = 0
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = r
	bT = dU
	bU = r
	bV = bO
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = bS
	aL = aK
	bW = bS
	bX = bN
	goto D
av:
	bS = r + -8
	goto H
I:
	*(*uint8)(unsafe.Add(a, uint32(bQ)+1)) = uint8(bR)
	ag = bQ
	ah = dV
	ai = bR
	goto f
W:
	cR = l2 + -1
	if cR == 0 {
		bQ = l0
		dV = b
		bR = 1
		goto I
	}
	h = l1 + 1
	e = cR
	goto X
n:
	bQ = l0
	dV = b
	bR = 1
	goto I
k:
	aC = b + 16
	bz = 0
	cH = 0
	gf = m.G0
	z = gf - 32
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 2047
	*(*int64)(unsafe.Add(a, uint32(aC))) = cH
	if f < -342 {
		T = cH
		F = bz
		goto d
	}
	if k == 0 {
		T = cH
		F = bz
		goto d
	}
	if 308 < f {
		goto J
	}
	a4 = 0
	dt = base.I32_wrap_i64(f)
	du = dt << 4
	gG = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[72])))
	fb = base.I64_clz(k)
	fc = k << (uint(fb) % 64)
	Fn12736(m, z+16, gG, a4, fc, a4)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(z)+16))
	cI = *(*int64)(unsafe.Add(a, uint32(z)+24))
	fe = 511
	if cI&fe != fe {
		a5 = cI
		cJ = fd
		goto aw
	}
	gH = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[73])))
	ff = 0
	Fn12736(m, z, gH, ff, fc, ff)
	a = m.M
	fg = *(*int64)(unsafe.Add(a, uint32(z)+8))
	fh = fg + fd
	a5 = base.I64_extend_i32_u(base.B2i32(uint64(fh) < uint64(fg))) + cI
	cJ = fh
aw:
	if uint64(f+27) < 83 {
		goto K
	}
	if cJ != -1 {
		goto K
	}
	T = a4
	F = -1
d:
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(aC))) = T
J:
	m.G0 = z + 32
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB&base.B2i32(-1 < Z) != 0 {
		goto ax
	}
	if Z < 0 {
		goto o
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	g = l0
	i = b
	l = gI
	j = Z
	goto a
ac:
	gT = *(*float64)(unsafe.Add(a, uint32(20102552-ds<<3)))
	bf = base.F64_div(f0, gT)
	goto w
c:
	switch e + -3 {
	case 0:
		goto ay
	default:
		goto n
	case 5:
		goto az
	}
aA:
	if cT&255 == 46 {
		goto aB
	}
	E = W
	aZ = aj
	a0 = 0
	c5 = 0
	as = p
aC:
	at = c5 + (e - p)
	if at == 0 {
		goto c
	}
	eW = 0
	if as != 0 {
		goto aD
	}
	ak = aZ
	au = p
	al = a0
	a1 = eW
	av = 1
	X = at
	goto j
i:
	W = bh
	aj = ct
	p = bi
aE:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cU = cT + -48
	if 9 < uint32(cU&255) {
		goto aA
	}
	eL = aj*10 + base.I64_extend_i32_u(cU)&255
	cV = 1
	cW = p + -1
	if cW != 0 {
		W = W + cV
		aj = eL
		p = cW
		goto aE
	}
	eM = eL
	eN = 0
	cX = cV
	goto Z
aB:
	cY = W + 1
	bj = p + -1
	if 9 <= p {
		goto aF
	}
	bm = cY
	cw = aj
	bn = bj
aG:
	if bn == 0 {
		c2 = bm
		eU = cw
		goto L
	}
	bo = bm
	eS = cw
	bp = bn
aH:
	cx = eS
	ar = bo
	bq = bp
aI:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	c0 = f7 + -48
	if uint32(c0&255) <= 9 {
		goto aJ
	}
	c3 = ar
	eV = cx
	br = bq
aK:
	c4 = bj - br
	E = c3
	aZ = eV
	a0 = base.I64_extend_i32_s(0 - c4)
	c5 = c4
	as = br
	goto aC
L:
	c3 = c2
	eV = eU
	br = 0
	goto aK
aF:
	aq = cY
	cu = aj
	bk = bj
aL:
	eO = *(*int64)(unsafe.Add(a, uint32(aq)))
	cv = eO + -3472328296227680304
	if base.B2i32((eO+5063812098665367110|cv)&-9187201950435737472 == 0) == 0 {
		bo = aq
		eS = cu
		bp = bk
		goto aH
	}
	eP = cv*10 + int64(uint64(cv)>>8)
	eQ = 1095216660735
	eR = int64(uint64(int64(uint64(eP)>>16)&eQ*42949672960001+eP&eQ*4294967296000100)>>32) + cu*100000000
	cZ = aq + 8
	bl = bk + -8
	if 7 < uint32(bl) {
		aq = cZ
		cu = eR
		bk = bl
		goto aL
	}
	bm = cZ
	cw = eR
	bn = bl
	goto aG
aM:
	c2 = bo + bp
	eU = eT
	goto L
aJ:
	eT = cx*10 + base.I64_extend_i32_u(c0)&255
	c1 = bq + -1
	if c1 != 0 {
		cx = eT
		ar = ar + 1
		bq = c1
		goto aI
	}
	goto aM
aD:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if f8|32 != 101 {
		ak = aZ
		au = p
		al = a0
		a1 = eW
		av = 0
		X = at
		goto j
	}
	c6 = as + -1
	if c6 == 0 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	switch bs + -43 {
	case 0, 2:
		goto aN
	default:
		c8 = c6
		c9 = E + 1
		da = bs
	}
aO:
	if 9 < uint32((da+-48)&255) {
		goto c
	}
	eX = 0
	R = eX
	bt = c8
	bu = c9
	cy = eX
aP:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	db = ga + -48
	if 9 < uint32(db&255) {
		dd = bt
		cA = cy
		goto aQ
	}
	eY = R*10 + base.I64_extend_i32_u(db)&255
	gb = base.B2i32(R < 65536)
	if R < 65536 {
		goto aR
	}
	eZ = R
aS:
	if R < 65536 {
		goto aT
	}
	cz = cy
aU:
	dc = bt + -1
	if dc != 0 {
		R = eZ
		bt = dc
		bu = bu + 1
		cy = cz
		goto aP
	}
	dd = 0
	cA = cz
aQ:
	if bs == 45 {
		goto aV
	}
	cB = cA
aW:
	ak = aZ
	au = p
	al = cB + a0
	a1 = cB
	av = base.B2i32(dd == 0)
	X = at
	goto j
aN:
	c7 = as + -2
	if c7 == 0 {
		goto c
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	c8 = c7
	c9 = E + 2
	da = f9
	goto aO
aR:
	eZ = eY
	goto aS
aT:
	cz = eY
	goto aU
aV:
	cB = 0 - cA
	goto aW
aa:
	bv = h
	bw = X + -19
	de = e
aX:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	switch bx + -46 {
	case 0, 2:
		goto aY
	default:
		dj = bw
	}
aZ:
	if 1 <= dj {
		goto a0
	}
	aB = 0
	k = ak
	f = al
	goto v
a1:
	dj = dh
	goto aZ
aY:
	df = bx + -47
	if uint32(bx) < uint32(df) {
		goto a2
	}
	dg = df
a3:
	dh = bw - dg
	di = de + -1
	if di != 0 {
		bv = bv + 1
		bw = dh
		de = di
		goto aX
	}
	goto a1
a2:
	dg = 0
	goto a3
a0:
	aw = h
	cC = 0
	ax = 0 - e
a4:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dk = gc + -48
	if 9 < uint32(dk&255) {
		goto a5
	}
	dl = 1
	dm = aw + dl
	ay = ax + dl
	am = cC*10 + base.I64_extend_i32_u(dk)&255
	if 999999999999999999 < uint64(am) {
		goto a6
	}
	if ay != 0 {
		aw = dm
		cC = am
		ax = ay
		goto a4
	}
a6:
	if 999999999999999999 < uint64(am) {
		goto a7
	}
	if ax == -1 {
		goto a8
	}
	dn = dm
	cD = am
	do = 0 - ay
a9:
	Y = do + -1
	if Y != 0 {
		goto ba
	}
	aA = 0 - Y
	a2 = cD
p:
	aB = 1
	k = a2
	f = a1 + base.I64_extend_i32_s(aA)
	goto v
a7:
	aA = 0 - (au + ay)
	a2 = am
	goto p
a8:
	ge = m.G0
	s = ge - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	e0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = e0 | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = e0 | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778741, s+16, 19639648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dn = aw
	cD = cC
	do = 0 - ax
	goto a9
ba:
	by = dn + 1
	cE = cD
	az = Y
bb:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dp = gd + -48
	if uint32(dp&255) <= 9 {
		goto bc
	}
	aA = az - Y
	a2 = cE
	goto p
bd:
	aA = dq - Y
	a2 = cF
	goto p
bc:
	dq = az + -1
	cF = cE*10 + base.I64_extend_i32_u(dp)&255
	if 999999999999999999 < uint64(cF) {
		goto be
	}
	dr = 1
	if az != dr {
		by = by + dr
		cE = cF
		az = dq
		goto bb
	}
be:
	goto bd
ab:
	e1 = 0
	cG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)<<3)+uint32(_consts[74])))
	S = 32
	e2 = int64(uint64(cG) >> (uint(S) % 64))
	e3 = int64(uint64(k) >> (uint(S) % 64))
	a3 = 4294967295
	e4 = cG & a3
	e5 = k & a3
	e6 = e4 * e5
	e7 = int64(uint64(e6)>>(uint(S)%64)) + e4*e3
	e8 = e7&a3 + e2*e5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1*k + e1*cG + e2*e3 + int64(uint64(e7)>>(uint(S)%64)) + int64(uint64(e8)>>(uint(S)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = e8<<(uint(S)%64) | e6&a3
	gC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if gC != 0 {
		goto k
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)))
	if 9007199254740992 < uint64(e9) {
		goto k
	}
	bf = base.F64_mul(base.F64_convert_i64_u(e9), float64(1e+22))
	goto w
q:
	if an == 45 {
		goto bf
	}
	f1 = be
bg:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = f1
	ag = l0
	ah = b
	ai = 0
	goto f
ay:
	gE = int64(*(*uint16)(unsafe.Add(a, uint32(h))))
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	fa = (gE | gF<<16) & 14671839
	if fa != 4607561 {
		goto bh
	}
	be = math.Float64frombits(uint64(0x7ff0000000000000))
	goto q
az:
	gD = *(*int64)(unsafe.Add(a, uint32(h)))
	if gD&-2314885530818453537 != 6436850368004902473 {
		goto n
	}
	be = math.Float64frombits(uint64(0x7ff0000000000000))
	goto q
bh:
	if fa != 5128526 {
		goto n
	}
	be = math.Float64frombits(uint64(0x7ff8000000000000))
	goto q
bf:
	f1 = base.F64_neg(be)
	goto bg
ad:
	f2 = base.F64_neg(bf)
	goto ae
K:
	fi = int64(uint64(a5) >> 63)
	fj = fi + 9
	t = int64(uint64(a5) >> (uint(fj) % 64))
	aD = dt*217706>>16 - base.I32_wrap_i64(fb) + base.I32_wrap_i64(fi) + 63
	if aD < -1022 {
		goto bi
	}
	if t<<(uint(fj)%64) == a5 {
		goto bj
	}
	fk = t
bk:
	if t&3 == 1 {
		goto bl
	}
	fl = t
bm:
	if uint64(cJ) < 2 {
		goto bn
	}
	fm = t
bo:
	if uint64(f+4) < 28 {
		goto bp
	}
	cK = t
bq:
	a6 = cK&1 + cK
	gg = base.B2i32(18014398509481983 < uint64(a6))
	if 18014398509481983 < uint64(a6) {
		goto br
	}
	dv = 1023
bs:
	dw = dv + aD
	if 2046 < uint32(dw) {
		goto J
	}
	if 18014398509481983 < uint64(a6) {
		goto bt
	}
	fn = int64(uint64(a6)>>1) & 9218868437227405311
bu:
	T = fn
	F = dw
	goto d
bi:
	if uint32(aD) < 4294966211 {
		T = a4
		F = bz
		goto d
	}
	fo = int64(uint64(t) >> (uint(base.I64_extend_i32_u(-1022-aD)) % 64))
	fp = 1
	fq = fo&fp + fo
	T = int64(uint64(fq) >> (uint(fp) % 64))
	F = base.B2i32(9007199254740991 < uint64(fq))
	goto d
bj:
	fk = t & 72057594037927932
	goto bk
bl:
	fl = fk
	goto bm
bn:
	fm = fl
	goto bo
bp:
	cK = fm
	goto bq
br:
	dv = 1024
	goto bs
bt:
	fn = 0
	goto bu
o:
	dB = b + 816
	bB = 0
	base.MemoryFill(m, dB, bB, int32(777))
	dC = b + 824
	aa = bB
	bC = bB
bv:
	aG = h + aa
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bD == 48 {
		goto bw
	}
	aH = e + bC
	dD = bD + -48
	if 9 < uint32(dD&255) {
		goto bx
	}
	bE = h + aa
	H = 0
	dE = dD
	bF = aH
by:
	if 767 < uint32(H) {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(dC+H))) = uint8(dE)
bz:
	dF = 1
	dG = bE + H + dF
	q = H + dF
	if aa^-1+e == H {
		goto bA
	}
	bG = bF + -1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	dI = dH + -48
	if 9 < uint32(dI&255) {
		goto bB
	}
	H = q
	dE = dI
	bF = bG
	goto by
ax:
	aE = b + 816
	cL = k + 1
	bA = 0
	cM = 0
	gh = m.G0
	A = gh - 32
	m.G0 = A
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 2047
	*(*int64)(unsafe.Add(a, uint32(aE))) = cM
	if f < -342 {
		U = cM
		G = bA
		goto e
	}
	if cL == 0 {
		U = cM
		G = bA
		goto e
	}
	if 308 < f {
		goto M
	}
	a7 = 0
	dx = base.I32_wrap_i64(f)
	dy = dx << 4
	gJ = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[72])))
	fr = base.I64_clz(cL)
	fs = cL << (uint(fr) % 64)
	Fn12736(m, A+16, gJ, a7, fs, a7)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(A)+16))
	cN = *(*int64)(unsafe.Add(a, uint32(A)+24))
	fu = 511
	if cN&fu != fu {
		a8 = cN
		cO = ft
		goto bC
	}
	gK = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[73])))
	fv = 0
	Fn12736(m, A, gK, fv, fs, fv)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(A)+8))
	fx = fw + ft
	a8 = base.I64_extend_i32_u(base.B2i32(uint64(fx) < uint64(fw))) + cN
	cO = fx
bC:
	if uint64(f+27) < 83 {
		goto N
	}
	if cO != -1 {
		goto N
	}
	U = a7
	G = -1
e:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(aE))) = U
M:
	m.G0 = A + 32
	gL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	if gL != fH {
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if Z == gj {
		g = l0
		i = b
		l = fH
		j = Z
		goto a
	}
	goto o
N:
	fy = int64(uint64(a8) >> 63)
	fz = fy + 9
	u = int64(uint64(a8) >> (uint(fz) % 64))
	aF = dx*217706>>16 - base.I32_wrap_i64(fr) + base.I32_wrap_i64(fy) + 63
	if aF < -1022 {
		goto bD
	}
	if u<<(uint(fz)%64) == a8 {
		goto bE
	}
	fA = u
bF:
	if u&3 == 1 {
		goto bG
	}
	fB = u
bH:
	if uint64(cO) < 2 {
		goto bI
	}
	fC = u
bJ:
	if uint64(f+4) < 28 {
		goto bK
	}
	cP = u
bL:
	a9 = cP&1 + cP
	gi = base.B2i32(18014398509481983 < uint64(a9))
	if 18014398509481983 < uint64(a9) {
		goto bM
	}
	dz = 1023
bN:
	dA = dz + aF
	if 2046 < uint32(dA) {
		goto M
	}
	if 18014398509481983 < uint64(a9) {
		goto bO
	}
	fD = int64(uint64(a9)>>1) & 9218868437227405311
bP:
	U = fD
	G = dA
	goto e
bD:
	if uint32(aF) < 4294966211 {
		U = a7
		G = bA
		goto e
	}
	fE = int64(uint64(u) >> (uint(base.I64_extend_i32_u(-1022-aF)) % 64))
	fF = 1
	fG = fE&fF + fE
	U = int64(uint64(fG) >> (uint(fF) % 64))
	G = base.B2i32(9007199254740991 < uint64(fG))
	goto e
bE:
	fA = u & 72057594037927932
	goto bF
bG:
	fB = fA
	goto bH
bI:
	fC = fB
	goto bJ
bK:
	cP = fC
	goto bL
bM:
	dz = 1024
	goto bN
bO:
	fD = 0
	goto bP
O:
	if uint32(aJ) < 8 {
		bT = bK
		bU = bM
		bV = aJ
		goto G
	}
	r = bM + 8
	aK = bK
	bN = aJ
bQ:
	if uint32(r) < 768 {
		goto bR
	}
	bS = r + -8
	goto H
P:
	if I != 0 {
		goto bS
	}
	bJ = 0
	aN = bI
	aO = bJ
	aP = bJ
	ad = bJ
	goto g
bT:
	dN = bE + q + 1
	bH = bF + -2
	if q != 0 {
		bK = dN
		bL = bH
		bM = q
		aJ = bH
		goto O
	}
	bI = dN
	I = bH
	dO = dL
	dP = bG
	goto P
bx:
	if bD == 46 {
		goto bU
	}
	dM = 0
	b8 = dM
	aU = aG
	aV = aH
	d7 = dM
	goto A
bB:
	dL = bE + q
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = q
	if dH&255 == 46 {
		goto bT
	}
	b0 = dL
	ae = q
	K = bG
	aQ = 0
	goto m
bV:
	cc = 0
	goto z
bw:
	dK = aa + 1
	if e != dK {
		aa = dK
		bC = bC + -1
		goto bv
	}
	goto bV
bA:
	*(*int32)(unsafe.Add(a, uint32(dB))) = q
	dJ = 0
	b0 = dG
	ae = q
	K = dJ
	aQ = dJ
	goto m
bU:
	bI = aG + 1
	I = aH + -1
	dO = aG
	dP = aH
	goto P
bS:
	aI = 0
bW:
	dQ = bI + aI
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if gk != 48 {
		goto bX
	}
	dR = aI + 1
	if I != dR {
		aI = dR
		goto bW
	}
	dS = 0
	aN = dO + dP
	aO = I
	aP = dS
	ad = dS
	goto g
bX:
	bK = dQ
	bL = I
	bM = 0
	aJ = I - aI
	goto O
bY:
	J = 768
	bP = 19638160
	gl = m.G0
	d = gl - 32
	m.G0 = d
	if uint32(J) < uint32(ab) {
		goto bZ
	}
	ba = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ab) <= uint32(J) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ba | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ba | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fI = *(*int64)(unsafe.Add(a, uint32(aK)))
	fJ = fI + -3472328296227680304
	if (fI+5063812098665367110|fJ)&-9187201950435737472 != 0 {
		goto av
	}
	ab = r + -8
	if 768 < uint32(ab) {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b+816+r))) = fJ
	dT = 8
	dU = aK + dT
	bO = bN + -8
	if uint32(bO) <= 7 {
		goto au
	}
	r = r + dT
	aK = dU
	bN = bO
	goto bQ
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ba | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ba | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	fK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fK | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fK | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = bZ
	aN = d2
	aO = bL
	aP = bZ
	ad = d3
	goto g
F:
	d2 = aM
	bZ = ac + 1
	d3 = d1
	goto E
at:
	d1 = 0
	goto F
b1:
	aS = 0
	aT = 19638176
	gr = m.G0
	c = gr - 32
	m.G0 = c
	if uint32(e) < uint32(aS) {
		goto b2
	}
	if uint32(e) < uint32(L) {
		goto b3
	}
	bb = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aS) <= uint32(L) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	L = e - K
	if uint32(e) < uint32(K) {
		goto b1
	}
	if e == K {
		b3 = 0
		goto Q
	}
	b1 = L
	aR = 0
b5:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1+b1))))
	switch gp + -46 {
	case 0:
		b2 = aR
		goto R
	default:
		b3 = aR
	case 2:
		goto b6
	}
Q:
	b4 = aQ + ae
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = b4
	b5 = ae - b3
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = b5
	if uint32(b5) < 769 {
		b6 = b5
		b7 = b4
		goto C
	}
	d6 = 768
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = d6
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1592)) = uint8(gq)
	b6 = d6
	b7 = b4
	goto C
b7:
	b3 = b2
	goto Q
R:
	d5 = b1 + -1
	if d5 != 0 {
		b1 = d5
		aR = b2
		goto b5
	}
	goto b7
b6:
	b2 = aR + 1
	goto R
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fM | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fM | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	fL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fL | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fL | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	d9 = aU + 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	switch ea + -43 {
	case 0, 2:
		goto b8
	default:
		ec = d9
		ed = d8
	}
b9:
	ee = 0
	N = ee
	b9 = ec
	ef = ed
	ca = ee
ca:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	eg = (gt + -48) & 255
	if 9 < uint32(eg) {
		aW = ca
		goto S
	}
	eh = N*10 + eg
	gu = base.B2i32(N < 65536)
	if N < 65536 {
		goto cb
	}
	ei = N
cc:
	if N < 65536 {
		goto cd
	}
	cb = ca
ce:
	ej = ef + -1
	if ej != 0 {
		N = ei
		b9 = b9 + 1
		ef = ej
		ca = cb
		goto ca
	}
	aW = cb
S:
	if ea == 45 {
		goto cf
	}
	ek = aW
cg:
	el = ek
	goto ap
ch:
	aW = 0
	goto S
b8:
	eb = aV + -2
	if eb == 0 {
		goto ch
	}
	ec = aU + 2
	ed = eb
	goto b9
cb:
	ei = eh
	goto cc
cd:
	cb = eh
	goto ce
cf:
	ek = 0 - aW
	goto cg
ah:
	cf = af
	en = 0
ci:
	if 19 <= uint32(cf) {
		cg = 60
		goto cj
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[75]))))
	cg = gw
cj:
	Fn11156(m, b+36, cg)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX <= -2048 {
		goto ck
	}
	eo = cg + en
	if aX < 1 {
		ep = aX
		eq = eo
		goto ai
	}
	cf = aX
	en = eo
	goto ci
ck:
	g = l0
	i = b
	l = v
	j = 0
	goto a
x:
	ck = ex + -1
	if -1023 < ck {
		O = ck
		goto cl
	}
	cl = ck
cm:
	ey = -1022 - cl
	ez = 60
	if uint32(ey) < uint32(ez) {
		goto cn
	}
	cm = ez
co:
	Fn11156(m, b+36, cm)
	a = m.M
	cn = cm + cl
	if uint32(cn) < 4294966274 {
		cl = cn
		goto cm
	}
	O = cn
cl:
	if 2046 < O+1023 {
		g = l0
		i = b
		l = v
		j = ce
		goto a
	}
	Fn11155(m, b+36, 53)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 0 {
		goto T
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n < 0 {
		goto T
	}
	if 18 < uint32(n) {
		goto cp
	}
	if n != 0 {
		goto cq
	}
	w = 0
r:
	if uint32(P) <= uint32(n) {
		V = w
		goto h
	}
	eB = er + n
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if n+1 != P {
		goto cr
	}
	if eC&255 == 5 {
		goto cs
	}
cr:
	if 4 < uint32(eC&255) {
		goto s
	}
	V = w
h:
	if uint64(V) < 9007199254740992 {
		eG = O
		cQ = V
		goto ct
	}
cp:
	C = b + 36
	Fn11156(m, C, 1)
	a = m.M
	fT = 0
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q == 0 {
		y = fT
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if o < 0 {
		y = fT
		goto b
	}
	if 18 < uint32(o) {
		y = -1
		goto b
	}
	if o != 0 {
		goto cu
	}
	x = 0
t:
	if uint32(Q) <= uint32(o) {
		y = x
		goto b
	}
	eE = C + o
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+8)))
	if o+1 != Q {
		goto cv
	}
	if eF&255 == 5 {
		goto cw
	}
cv:
	if 4 < uint32(eF&255) {
		goto u
	}
	y = x
b:
	if 2046 < O+1024 {
		g = l0
		i = b
		l = v
		j = ce
		goto a
	}
	eG = O + 1
	cQ = y
ct:
	if uint64(cQ) < 4503599627370496 {
		goto cx
	}
	eH = 1023
cy:
	g = l0
	i = b
	l = cQ & 4503599627370495
	j = eH + eG
	goto a
cz:
	ex = ew
	goto x
ak:
	ev = 0 - ch
	if 19 <= uint32(ev) {
		aY = 60
		goto y
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[75]))))
	aY = gx
	goto y
al:
	eu = et
	goto am
an:
	ew = ci - aY
	if cj < 1 {
		ch = cj
		ci = ew
		goto aj
	}
	goto cz
cn:
	cm = ey
	goto co
U:
	fS = fR * 10
	if uint32(P) <= uint32(co) {
		w = fS
		goto r
	}
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(er+co))))
	w = fS + gO
	goto r
cA:
	if n&1 == 0 {
		w = bc
		goto r
	}
	co = B + 2
	fR = bc
	goto U
T:
	g = l0
	i = b
	l = v
	j = O + 1022
	goto a
cq:
	if n == 1 {
		co = 0
		fR = 0
		goto U
	}
	fN = 0
	B = 0
cB:
	fO = fN * 10
	if uint32(P) <= uint32(B) {
		fP = fO
		goto cC
	}
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(b+36+B+8))))
	fP = fO + gM
cC:
	fQ = fP * 10
	if uint32(P) <= uint32(B+1) {
		bc = fQ
		goto cD
	}
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(b+36+B+9))))
	bc = fQ + gN
cD:
	eA = B + 2
	if eA == n&30 {
		goto cA
	}
	fN = bc
	B = eA
	goto cB
s:
	V = w + 1
	goto h
cs:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+812)))
	if gy != 0 {
		goto s
	}
	if n == 0 {
		V = w
		goto h
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(eB+-1))))
	if gz&1 == 0 {
		V = w
		goto h
	}
	goto s
cu:
	if o != 1 {
		goto cE
	}
	fY = 0
	cp = 0
cF:
	fZ = fY * 10
	if uint32(Q) <= uint32(cp) {
		x = fZ
		goto t
	}
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(b+44+cp))))
	x = fZ + gR
	goto t
cE:
	fU = 0
	D = 0
cG:
	fV = fU * 10
	if uint32(Q) <= uint32(D) {
		fW = fV
		goto cH
	}
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+8))))
	fW = fV + gP
cH:
	fX = fW * 10
	if uint32(Q) <= uint32(D+1) {
		bd = fX
		goto cI
	}
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+9))))
	bd = fX + gQ
cI:
	eD = D + 2
	if eD != o&30 {
		fU = bd
		D = eD
		goto cG
	}
	if o&1 == 0 {
		x = bd
		goto t
	}
	fY = bd
	cp = D + 2
	goto cF
u:
	y = x + 1
	goto b
cw:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+776)))
	if gA != 0 {
		goto u
	}
	if o == 0 {
		y = x
		goto b
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(eE+7))))
	if gB&1 == 0 {
		y = x
		goto b
	}
	goto u
cx:
	eH = 1022
	goto cy
af:
	f4 = base.F64_neg(f3)
	goto ag
}
func Fn10695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ck, b, R, cl, S, ag, aJ, aK, cm, cn, co, t, cp, cq, l, aL int32
	var aM, cr, cs, n, T, ah, ct, cu, cv, aN, cw, cx, cy, cz, U, ai int32
	var V, aj, C, ak, aO, al, aP, o, am, aQ, cA, an, cB, aR, cC, aS int32
	var aT, aU, aV, aW, ao, aX, aY, aZ, v, a0, cD, cE, W, cF, cG, a1 int32
	var a2, a3, cH, a4, a5, a6, d, a7, X, ap, a8, a9, D, E, F, G int32
	var Y, aq, ba, bb, s, w, z, u, A, bc, bd, be, bf, bg, bh, bi int32
	var cI, bj, bk, x, ar, B, as, cJ, c, cK, at, cL, cM, cN, cO, cP int32
	var cQ, Z, H, cR, cS, bl, bm, cT, cU, cV, cW, cX, I, J, K, cY int32
	var bn, bo, bp, bq, br, cZ, c0, c1, e, aa, au, c2, c3, p, c4, bs int32
	var bt, bu, bv, bw, c5, c6, c7, f, c8, L, c9, da, bx, db, N, av int32
	var dc, dd, q, de, by, bz, bA, bB, bC, df, bD, bE, dg, g, dh, di int32
	var bF, O, h, ab, aw, bG, dj, bH, bI, bJ, bK, bL, dk, bM, bN, bO int32
	var dl, i, dm, dn, bP, P, j, ac, ax, bQ, do, dp, dq, dr, ds, dt int32
	var du, bR, y, bS, dv, dw, dx, bT, ay, az, aA, bU, aB, aC, bV, bW int32
	var aD, aE, dy, bX, bY, r, ad, aF, dz, dA, dB, dC, Q, k, ae, aG int32
	var bZ, b0, b1 int32
	var dD, dE, dF, dG, dH, af, dI, dJ, dK, b2, dL, dM, dN, dO, b3, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, b4, dX, dY, b5, b6, dZ, d0, d1, d2 int64
	var b7, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, b8, el, em, b9, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ca, cb, cc, cd, ez, eA, eB, eC, aH, aI, ce, cf, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, cg, ch, ci, cj, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	_, _ = dy, dC
	ck = m.G0
	b = ck - 272
	m.G0 = b
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	Fn10730(m, b+16, l2, l3, S)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag == -1 {
		goto I
	}
	if ag != 0 {
		goto J
	}
	if R&255 == 2 {
		goto K
	}
	aJ = R
L:
	if aJ&1 == 0 {
		goto M
	}
J:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
a:
	m.G0 = b + 272
	return
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == -1 {
		goto d
	}
	B = b + 152
	as = b + 8
	cJ = m.G0
	c = cJ - 80
	m.G0 = c
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if cK != 1 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Fn8826(m, c+8)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM == 1 {
		goto O
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cL == cO {
		goto P
	}
	Fn8826(m, c+8)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cP == 1 {
		goto Q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(cQ)))
	H = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = H + 1
	if H == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, Z)
	a = m.M
f:
	Fn8852(m, B, b+12)
	a = m.M
i:
	m.G0 = c + 80
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if cW == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ei
	cX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cX
b:
	if bk&65535 == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto a
	}
	Fn2144(m, x)
	a = m.M
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	bk = base.I32_wrap_i64(af)
	x = base.I32_wrap_i64(int64(uint64(af) >> 32))
	b7 = af
	goto h
j:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bj)
	goto g
M:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((cn+-1)&255) {
		goto S
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(co)
S:
	t = b + 224
	cp = 0
	cq = m.G0
	l = cq - 48
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+40)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(S)
	Fn10160(m, l+12, l2, l3, l+32)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aL != 2 {
		goto T
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[76])))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[77]))))
	n = Fn12722(m, 72)
	a = m.M
	if n == 0 {
		goto U
	}
	if l3 == 0 {
		ah = 1
		goto k
	}
	T = Fn12722(m, l3)
	a = m.M
	if T == 0 {
		goto V
	}
	if l3 == 0 {
		ah = T
		goto k
	}
	base.MemoryCopy(m, T, l2, l3)
	ah = T
k:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cs
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(n))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967296
W:
	m.G0 = l + 48
	cu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	switch cu + 1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	Fn9637(m, b+224)
	a = m.M
	a4 = R
	a5 = S
	a6 = ag
Z:
	s = 2
	w = a4
	z = -1
	u = a5
	A = a6
c:
	if z == -1 {
		goto aa
	}
	bc = l1
	bd = 0
	be = s
	bf = w
	bg = u
	bh = A
	b4 = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	dX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b4 | base.I64_extend_i32_u(bh)
	bi = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf<<(uint(bi)%32) | be&65535
	Fn9637(m, b+bi)
	a = m.M
	goto a
I:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+20))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch cm {
	default:
		goto g
	case 1:
		goto ac
	case 2:
		bj = aK
		goto j
	}
K:
	aJ = cl
	goto L
ac:
	if aK&255 != 0 {
		goto g
	}
	bj = 0
	goto j
V:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dI = *(*int64)(unsafe.Add(a, uint32(l)+16))
	dJ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dJ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	goto W
ad:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if s&65535 == 2 {
		goto af
	}
	Fn9637(m, b+16)
	a = m.M
	b5 = 65535
	b6 = base.I64_extend_i32_u(u)<<32 | base.I64_extend_i32_u(w)&b5<<16 | base.I64_extend_i32_u(s)&b5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	bk = s
	x = u
	b7 = b6
	goto h
l:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+236))
	if dR&72057594037927935 == 0 {
		goto ag
	}
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto ae
	}
	a7 = 1
	if l3 == 0 {
		ap = a7
		goto m
	}
	X = Fn12723(m, l3)
	a = m.M
	if X == 0 {
		goto ad
	}
	if l3 == 0 {
		ap = X
		goto m
	}
	base.MemoryCopy(m, X, l2, l3)
	ap = X
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	a8 = 0
	dS = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dV
	dW = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dW
	D = a7
	E = a8
	F = a8
	G = d
ah:
	Y = 1
	if aN != 2 {
		s = D
		w = E
		z = F
		u = G
		A = Y
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ba {
		s = D
		w = E
		z = F
		u = G
		A = Y
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bb
	if bb != 0 {
		s = D
		w = E
		z = F
		u = G
		A = Y
		goto c
	}
	Fn2144(m, aq)
	a = m.M
	s = D
	w = E
	z = F
	u = G
	A = Y
	goto c
n:
	ao = b + 224 | 4
	aX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if aY == 0 {
		goto ai
	}
	aZ = aY
	v = aX
aj:
	Fn9357(m, v+16)
	a = m.M
	a0 = v + 56
	cD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cD == -1 {
		goto ak
	}
	Fn9358(m, a0)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	if cE != -1 {
		goto al
	}
	W = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	if cF < cG {
		goto am
	}
	Fn8601(m, W)
	a = m.M
e:
	a3 = aZ + -1
	if a3 != 0 {
		aZ = a3
		v = v + 72
		goto aj
	}
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cH == 0 {
		goto an
	}
	Fn12725(m, aX)
	a = m.M
an:
	a4 = aV
	a5 = aW
	a6 = C
	goto Z
Y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if C == 0 {
		aV = R
		aW = S
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aO = 0
	al = aO
	aP = aO
ao:
	o = ak + al*72
	am = al
ap:
	aQ = o + 16
	cA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cA == -2147483575 {
		goto aq
	}
	an = am + 1
	if C != an {
		o = o + 72
		am = an
		goto ap
	}
	if aP&1 != 0 {
		goto o
	}
	aV = an
	aW = ak
	goto n
X:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	dK = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	aN = base.I32_wrap_i64(b2)
	if aN != 2 {
		cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = cw
		dL = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = dL
		dM = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = dM
		goto l
	}
	Fn8848(m, b+224, b+56|4)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cx != 1 {
		goto l
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ai {
		aj = ai
		goto p
	}
	V = ai + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		aj = V
		goto p
	}
	Fn2144(m, U)
	a = m.M
	aj = V
p:
	bc = cy
	bd = 1
	be = U
	bf = aj
	bg = cz
	bh = base.I32_wrap_i64(b3)
	b4 = b3 & -4294967296
	goto ab
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s = aU
	w = int32(uint32(aU) >> 16)
	z = 0
	u = ak
	A = C
	goto c
o:
	goto ar
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aR
	dP = *(*int64)(unsafe.Add(a, uint32(o)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dP
	Fn9357(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483582
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aR
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = dQ
	cC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cC
	aS = 1
	aT = am + aS
	if aT != C {
		al = aT
		aP = aS
		goto ao
	}
	goto o
al:
	Fn9645(m, v)
	a = m.M
	goto e
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a2
	if a2 != 0 {
		goto e
	}
	Fn2144(m, W)
	a = m.M
	goto e
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	D = 0
	E = a9
	F = -1
	G = int32(uint32(a9) >> 16)
	goto ah
af:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
as:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = b + 96
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto au
	}
	if l3 == 0 {
		aG = 1
		goto r
	}
	ae = Fn12722(m, l3)
	a = m.M
	if ae == 0 {
		goto av
	}
	if l3 == 0 {
		aG = ae
		goto r
	}
	base.MemoryCopy(m, ae, l2, l3)
	aG = ae
r:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = -1
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	eV = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = eZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
s:
	dC = 0
	eQ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	eR = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eR
	eS = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	goto q
d:
	bX = base.I32_wrap_i64(b7)
	if bX&1 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto a
Q:
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ea
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d6
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cU = 0
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(as)+2))
	*(*int32)(unsafe.Add(a, uint32(B)+2)) = cV
	goto i
P:
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cR)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(at)+15)))
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(cS)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(at)+13)))
	bm = 8
	cT = bl<<(uint(bm)%32) | int32(uint32(bl)>>(uint(bm)%32))
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cT)
	goto i
R:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+157)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if cY != 1 {
		goto t
	}
	bn = K & 65535
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if bn == bo {
		goto ax
	}
	br = base.B2i32(uint32(bn) <= uint32(bo))
ay:
	if br == 0 {
		goto u
	}
t:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	if c4 == 0 {
		goto v
	}
	bs = K & 65535
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if bs == bt {
		goto az
	}
	bw = base.B2i32(uint32(bs) < uint32(bt))
aA:
	if bw == 0 {
		goto w
	}
v:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if de == 0 {
		goto x
	}
	by = K & 65535
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	if by == bz {
		goto aB
	}
	bC = base.B2i32(uint32(bz) <= uint32(by))
aC:
	if bC == 0 {
		goto y
	}
x:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if dj == 0 {
		goto z
	}
	bH = K & 65535
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if bH == bI {
		goto aD
	}
	bL = base.B2i32(uint32(bI) < uint32(bH))
aE:
	if bL == 0 {
		goto A
	}
z:
	if ar == 2 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10430(m, b+224, ar, do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dp != 1 {
		goto aF
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = cd
	ez = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = cc
	eA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = cb
	eB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = ca
	eC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eC
	dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dq
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	c0 = Fn8849(m, l1+14, b+224)
	a = m.M
	if c0 != 0 {
		goto aG
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c1
	ej = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto aH
	}
	if l3 == 0 {
		au = 1
		goto B
	}
	aa = Fn12723(m, l3)
	a = m.M
	if aa == 0 {
		goto aI
	}
	if l3 == 0 {
		au = aa
		goto B
	}
	base.MemoryCopy(m, aa, l2, l3)
	au = aa
B:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	ek = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = ek
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
aJ:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if uint32(I&255) <= uint32(cZ) {
		goto t
	}
	goto u
ax:
	bp = J & 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bp == bq {
		goto aJ
	}
	br = base.B2i32(uint32(bp) <= uint32(bq))
	goto ay
aI:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c3 = m.G0
	p = c3 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 271
	b8 = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(b8)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(b8)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 56
	c6 = Fn8849(m, l1+20, b+224)
	a = m.M
	if c6 != 0 {
		goto aK
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c7
	el = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto aL
	}
	if l3 == 0 {
		av = 1
		goto C
	}
	c8 = m.G0
	L = c8 - 16
	m.G0 = L
	if 1 <= uint32(l3) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	c9 = Fn12730(m, L+12, 4, l3)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if c9 != 0 {
		goto aN
	}
	bx = da
aO:
	N = bx
aP:
	m.G0 = L + 16
	if N == 0 {
		goto aQ
	}
	if l3 == 0 {
		av = N
		goto C
	}
	base.MemoryCopy(m, N, l2, l3)
	av = N
C:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	em = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = em
	dc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
aR:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if uint32(I&255) < uint32(c5) {
		goto v
	}
	goto w
az:
	bu = J & 255
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if bu == bv {
		goto aR
	}
	bw = base.B2i32(uint32(bu) < uint32(bv))
	goto aA
aQ:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dd = m.G0
	q = dd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 271
	b9 = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(b9)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(b9)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	db = Fn12722(m, l3)
	a = m.M
	N = db
	goto aP
aN:
	bx = 0
	goto aO
y:
	bD = b + 236
	bE = 0
	dg = m.G0
	g = dg - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	dh = Fn8849(m, l1+26, g+12)
	a = m.M
	if dh == bE {
		goto aS
	}
	Fn8600(m, 20089860, 55, g+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if uint32(df) <= uint32(I&255) {
		goto x
	}
	goto y
aB:
	bA = J & 255
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bA == bB {
		goto aT
	}
	bC = base.B2i32(uint32(bB) <= uint32(bA))
	goto aC
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483628
	O = b + 224
	h = Fn12722(m, 72)
	a = m.M
	if h == bF {
		goto aV
	}
	if l3 == 0 {
		aw = 1
		goto D
	}
	ab = Fn12722(m, l3)
	a = m.M
	if ab == 0 {
		goto aW
	}
	if l3 == 0 {
		aw = ab
		goto D
	}
	base.MemoryCopy(m, ab, l2, l3)
	aw = ab
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	eo = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = er
	es = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = es
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aS:
	di = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = di
	en = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(bD))) = en
	m.G0 = g + 32
	goto aU
aW:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = b + 236
	bN = 32
	bO = 0
	dl = m.G0
	i = dl - bN
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i
	dm = Fn8849(m, l1+bN, i+12)
	a = m.M
	if dm == bO {
		goto aX
	}
	Fn8600(m, 20089860, 55, i+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(dk) < uint32(I&255) {
		goto z
	}
	goto A
aD:
	bJ = J & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if bJ == bK {
		goto aY
	}
	bL = base.B2i32(uint32(bK) < uint32(bJ))
	goto aE
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -2147483645
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -2147483629
	P = b + 224
	j = Fn12722(m, 72)
	a = m.M
	if j == bP {
		goto a0
	}
	if l3 == 0 {
		ax = 1
		goto E
	}
	ac = Fn12722(m, l3)
	a = m.M
	if ac == 0 {
		goto a1
	}
	if l3 == 0 {
		ax = ac
		goto E
	}
	base.MemoryCopy(m, ac, l2, l3)
	ax = ac
E:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	eu = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ey
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aX:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dn
	et = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = et
	m.G0 = i + 32
	goto aZ
a1:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn10431(m, b+192, dr)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ds == 2 {
		dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
		du = m.G0
		bR = 16
		y = du - bR
		m.G0 = y
		bS = dt & 255
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[88]))))
		*(*int32)(unsafe.Add(a, uint32(y)+4)) = dv
		dw = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[89])))
		*(*int32)(unsafe.Add(a, uint32(y))) = dw
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(y)
		Fn9351(m, b+192, 16779635, y+8)
		a = m.M
		m.G0 = y + bR
		aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+250)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+226)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+58)) = aI
		ce = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+66)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+74)) = cf
		*(*int64)(unsafe.Add(a, uint32(b)+82)) = aH
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = aI
		eD = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eD
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = ce
		eE = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eE
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = cf
		eF = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eF
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = aH
		eG = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eG
		dx = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dx
		goto b
	}
	bT = 65535
	ay = K & bT
	az = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aA = az & bT
	if ay == aA {
		goto a2
	}
	aD = base.B2i32(uint32(aA) < uint32(ay)) - base.B2i32(uint32(ay) < uint32(aA))
F:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aD & 255 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	if aE&1 != 0 {
		goto s
	}
	goto d
a2:
	bU = 255
	aB = J & bU
	aC = int32(uint32(az)>>16) & bU
	if aB != aC {
		aD = base.B2i32(uint32(aC) < uint32(aB)) - base.B2i32(uint32(aB) < uint32(aC))
		goto F
	}
	bV = I & 255
	bW = int32(uint32(az) >> 24)
	aD = base.B2i32(uint32(bW) < uint32(bV)) - base.B2i32(uint32(bV) < uint32(bW))
	goto F
G:
	dy = 0
	eH = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eL
	goto q
a4:
	if aE&1 != 0 {
		goto d
	}
	goto G
a3:
	if aE&1 == 0 {
		goto G
	}
	goto s
aw:
	bY = int32(uint32(bX) >> 16)
	if bY != 0 {
		goto a5
	}
	r = Fn12723(m, 72)
	a = m.M
	if r == 0 {
		goto at
	}
	if l3 == 0 {
		aF = 1
		goto H
	}
	ad = Fn12723(m, l3)
	a = m.M
	if ad == 0 {
		goto as
	}
	if l3 == 0 {
		aF = ad
		goto H
	}
	base.MemoryCopy(m, ad, l2, l3)
	aF = ad
H:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = 22
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19576136
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
a5:
	Fn10433(m, b+224, bY, x, int32(uint32(x)>>8))
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dz == 1 {
		cg = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+228)) = cj
		eM = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eM
		*(*int64)(unsafe.Add(a, uint32(b)+236)) = ci
		eN = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eN
		*(*int64)(unsafe.Add(a, uint32(b)+244)) = ch
		eO = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eO
		*(*int64)(unsafe.Add(a, uint32(b)+252)) = cg
		eP = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eP
		dA = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dA
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB
	goto a
av:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c7, b, a6, c8, c9, da, db, dc, aM, a7, dd, C, aN, a8, a9, de int32
	var df, D, aO, dg, ai, dh, ab, aj, di, ba, bb, bc, n, bd, be, dj int32
	var bf, dk, dl, aP, ak, bg, bh, aQ, bi, dm, bj, dn, E, do, h, dp int32
	var o, bk, bl, dq, bm, bn, bo, bp, bq, dr, br, aR, bs, ds, F, bt int32
	var bu, dt, bv, bw, al, i, bx, aS, du, N, aT, dv, dw, dx, by, bz int32
	var P, dy, bA, bB, dz, bC, dA, bD, bE, dB, bF, bG, bH, dC, ac, bI int32
	var bJ, bK, am, an, ao, j, ap, dD, c, dE, dF, aq, dG, bL, bM, aU int32
	var dH, aV, bN, dI, bO, bP, dJ, dK, bQ, ar, dL, dM, dN, dO, Q, bR int32
	var bS, dP, dQ, dR, dS, R, as, bT, at, bU, dT, bV, e, dU, dV, dW int32
	var au, bW, S, bX, dX, av, G, aw, bY, dY, ad, dZ, d0, bZ, ax, d1 int32
	var d2, d3, d4, T, b0, b1, d5, d6, d7, d8, b2, d9, b3, f, ea, U int32
	var ay, b4, b5, V, eb, W, b6, az, ec, ed, ee, aA, b7, b8, b9, ca int32
	var ef, eg, aW, cb, eh, ei, H, ej, X, aX, cc, ek, el, em, cd, ce int32
	var cf, en, I, eo, p, aY, aB, cg, aC, ch, ae, k, aZ, ep, O, a0 int32
	var eq, er, es, ci, cj, Y, et, ck, cl, eu, cm, ev, cn, co, ew, cp int32
	var cq, cr, ex, af, cs, ct, cu, aD, aE, aF, l, aG, ey, d, ez, eA int32
	var aH, eB, cv, cw, a1, eC, a2, cx, eD, cy, cz, eE, eF, cA, aI, eG int32
	var eH, eI, eJ, Z, cB, cC, eK, eL, eM, eN, aa, aJ, cD, eO, J, aK int32
	var cE, eP, cF, g, eQ, aL, eR, q, ag, cG, cH, z, cI, cJ int32
	var cK, cL, eS, cM, cN, cO, cP, cQ, eT, eU, eV, eW, eX, cR, eY, eZ int64
	var e0, e1, e2, cS, A, r, s, t, u, v, w, x, K, y, B, L int64
	var cT, a3, cU, ah, e3, cV, e4, cW, cX, cY, cZ, c0, e5, e6, e7, c1 int64
	var a4, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, fE, fF, c2, c3, fG, fH, fI, fJ, c4, a5, fK, fL, fM, fN, fO int64
	var fP, c5, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, c6 int64
	_, _, _, _ = dj, dq, dB, ew
	c7 = m.G0
	b = c7 - 224
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a6 == 2 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10905(m, b+88, c8, c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if da != -1 {
		goto G
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if db != 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dc == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aM) < uint32(a7) {
		a9 = aM
		goto r
	}
	dd = m.G0
	C = dd - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aM
	cK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cK | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cK | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19575780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 224
	return
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aO == 0 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10904(m, b+48, dg, ai)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh != -1 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if di == 2 {
		goto J
	}
	if aj < 0 {
		goto K
	}
	ba = 2
L:
	switch ba {
	case 0, 1:
		goto d
	case 2:
		goto M
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	if bc != 0 {
		goto d
	}
	Fn2144(m, ab)
	a = m.M
d:
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bd {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
O:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	be = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eS
	dj = 0
	cM = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
P:
	Fn9637(m, b+8)
	a = m.M
g:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if do == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dp != 1 {
		goto Q
	}
	o = Fn12723(m, 72)
	a = m.M
	if o == 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
S:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	bl = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = e4
	dq = 0
	cW = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bm)
	Fn9637(m, b+48)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if al == 0 {
		goto T
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aS = b + 140
	du = m.G0
	N = du - 16
	m.G0 = N
	aT = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if aT == 20193232 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if dv&536870912 != 0 {
		goto h
	}
	dw = Fn2627(m, aT, 20193232)
	a = m.M
	if dw != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	ao = -1
s:
	m.G0 = N + 16
	if ao < 0 {
		goto V
	}
	if ao == 0 {
		goto t
	}
	j = b + 88
	ap = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dD = m.G0
	c = dD - 80
	m.G0 = c
	Fn9706(m, c+8, ap)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if e8 != 1 {
		goto W
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fb
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a4
	aU = 1
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	m.G0 = c + 80
	dH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dH == 1 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bN) <= uint32(aV) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dI + aV<<2
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		z = i
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP
	if bP != 0 {
		z = i
		goto b
	}
	Fn2144(m, ap)
	a = m.M
	z = i
b:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
Z:
	df = m.G0
	D = df - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aN
	cL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cL | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cL | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19575796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn9637(m, b+88)
	a = m.M
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	de = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = de + a9<<2
	goto a
H:
	if a6&1 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(a8) <= uint32(aN) {
		goto Z
	}
	a9 = aN
	goto r
v:
	Fn10596(m, b+88, b+16)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bf == -1 {
		goto aa
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
	dk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf
	goto a
N:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	cR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	if base.I32_wrap_i64(cR) == -1 {
		goto v
	}
	goto P
J:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto v
M:
	if aj == 0 {
		goto d
	}
	Fn12726(m, ab)
	a = m.M
	goto d
K:
	ba = aj ^ -2147483648
	goto L
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dl == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	A = e2 ^ cS
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	K = (A<<(uint(r)%64) | A&s<<(uint(t)%64) | (A&u<<(uint(v)%64) | A&w<<(uint(x)%64)) | (int64(uint64(A)>>(uint(x)%64))&w | int64(uint64(A)>>(uint(v)%64))&u | (int64(uint64(A)>>(uint(t)%64))&s | int64(uint64(A)>>(uint(r)%64))))) * -6364136223846793006
	y = K<<(uint(r)%64) | K&s<<(uint(t)%64) | (K&u<<(uint(v)%64) | K&w<<(uint(x)%64)) | (int64(uint64(K)>>(uint(x)%64))&w | int64(uint64(K)>>(uint(v)%64))&u | (int64(uint64(K)>>(uint(t)%64))&s | int64(uint64(K)>>(uint(r)%64)))) ^ A*3278503208170049880
	B = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	L = (y<<(uint(r)%64) | y&s<<(uint(t)%64) | (y&u<<(uint(v)%64) | y&w<<(uint(x)%64)) | (int64(uint64(y)>>(uint(x)%64))&w | int64(uint64(y)>>(uint(v)%64))&u | (int64(uint64(y)>>(uint(t)%64))&s | int64(uint64(y)>>(uint(r)%64))))) * (B ^ -1)
	cT = base.I64_rotl(L<<(uint(r)%64)|L&s<<(uint(t)%64)|(L&u<<(uint(v)%64)|L&w<<(uint(x)%64))|(int64(uint64(L)>>(uint(x)%64))&w|int64(uint64(L)>>(uint(v)%64))&u|(int64(uint64(L)>>(uint(t)%64))&s|int64(uint64(L)>>(uint(r)%64))))^y*(B<<(uint(r)%64)|B&s<<(uint(t)%64)|(B&u<<(uint(v)%64)|B&w<<(uint(x)%64))|(int64(uint64(B)>>(uint(x)%64))&w|int64(uint64(B)>>(uint(v)%64))&u|(int64(uint64(B)>>(uint(t)%64))&s|int64(uint64(B)>>(uint(r)%64))))), y)
	ak = aP & base.I32_wrap_i64(cT)
	bg = 0
ab:
	a3 = *(*int64)(unsafe.Add(a, uint32(aO+ak)))
	cU = a3 ^ int64(uint64(cT)>>25)&127*72340172838076673
	ah = (cU ^ -1) & (cU + -72340172838076673) & -9187201950435737472
ac:
	if ah == 0 {
		goto ad
	}
	bh = aO - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ah)))>>3)+ak)&aP<<4
	e3 = *(*int64)(unsafe.Add(a, uint32(bh+-16)))
	if cS != e3 {
		ah = (ah + -1) & ah
		goto ac
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(bh+-8)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bi) <= uint32(aQ) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm + aQ<<2
	goto a
af:
	dn = m.G0
	E = dn - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aQ
	cV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cV | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cV | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19575812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	goto af
ad:
	if a3&(a3<<1)&-9187201950435737472 != 0 {
		goto g
	}
	bj = bg + 8
	ak = (ak + bj) & aP
	bg = bj
	goto ab
R:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bn + 1
ag:
	Fn9641(m, b+88, h)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == -1 {
		goto ah
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e7
	dr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0))) = bq
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
ah:
	br = Fn10597(m, l1+64, bp, bo)
	a = m.M
	if br == 0 {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aR) < uint32(bs) {
		goto ak
	}
	ds = m.G0
	F = ds - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aR
	c1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = c1 | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = c1 | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19575828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dt + aR<<2
	goto ai
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto a
	}
	Fn2144(m, ag)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aZ = b + 88
	ep = m.G0
	O = ep - 16
	m.G0 = O
	a0 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if a0 == 20193232 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a0+84)))
	if eq&536870912 != 0 {
		goto k
	}
	er = Fn2627(m, a0, 20193232)
	a = m.M
	if er != 0 {
		goto k
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	aF = -1
w:
	m.G0 = O + 16
	if aF < 0 {
		goto al
	}
	if aF == 0 {
		ag = k
		goto i
	}
	l = b + 88
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ey = m.G0
	d = ey - 80
	m.G0 = d
	Fn9706(m, d+8, aG)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	fK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if fK != 1 {
		goto am
	}
	fL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fN
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a5
	a1 = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	m.G0 = d + 80
	eC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eC == 1 {
		goto an
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(cx) <= uint32(a2) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eD + a2<<2
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cy {
		z = k
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cz
	if cz != 0 {
		z = k
		goto b
	}
	Fn2144(m, aG)
	a = m.M
	z = k
	goto b
l:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ch == 0 {
		ag = aC
		goto i
	}
	ae = ch
	k = aC
	goto j
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aY == 0 {
		goto aq
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cg {
		ae = aY
		k = aB
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg + 1
	ae = aY
	k = aB
	goto j
X:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fJ
	eo = m.G0
	p = eo - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 144
	c4 = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(c4)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(c4)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+16, 19575876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	en = m.G0
	I = en - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aV
	c3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = c3 | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = c3 | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19575844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if bX == 0 {
		aC = S
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	av = b + 56
	G = b + 96
	aw = dX
	bY = bX << 3
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(aw)))
	ad = Fn2159(m, dY, S, 2)
	a = m.M
	if ad != 0 {
		goto as
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = d0 + 88
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dZ
	if ax == 0 {
		goto at
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d2 == 2 {
		goto au
	}
	d3 = 0
	d4 = m.G0
	T = d4 - 16
	m.G0 = T
	b0 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = d3
	b1 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b + 223
	d5 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d5 != 2 {
		goto av
	}
	Fn4273(m, b1)
	a = m.M
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = b0
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if d7 == d6 {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = T + 16
au:
	d8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d1 == d8 {
		goto aw
	}
	b2 = 0
	d9 = m.G0
	b3 = 48
	f = d9 - b3
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(b2)
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ea)
	Fn11411(m, f+36, f+47)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = ft
	m.G0 = f + b3
	fu = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fx
ax:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(av))) = fB
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ej == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX == 0 {
		goto az
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if cc == 0 {
		goto aA
	}
	m.T0[cc].(func(*base.Module, int32))(m, aX)
	a = m.M
aA:
	ek = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if ek != 0 {
		Fn12726(m, aX)
		a = m.M
	}
c:
	cf = bY + -8
	if cf == 0 {
		aC = S
		goto l
	}
	aw = aw + 8
	bY = cf
	goto ar
T:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if dW == -1 {
		goto ap
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bW {
		S = au
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bW + 1
	S = au
	goto m
t:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if dV != -1 {
		S = i
		goto m
	}
	aC = i
	goto l
V:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = dK + 88
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dJ
	if ar == 0 {
		goto aB
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dM = *(*int32)(unsafe.Add(a, _consts[23]))
	if dM == 2 {
		goto aC
	}
	dN = 0
	dO = m.G0
	Q = dO - 16
	m.G0 = Q
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = dN
	bS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 223
	dP = *(*int32)(unsafe.Add(a, _consts[23]))
	if dP != 2 {
		goto aD
	}
	Fn4273(m, bS)
	a = m.M
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bR
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if dR == dQ {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = Q + 16
aC:
	dS = *(*int32)(unsafe.Add(a, _consts[24]))
	if dL != dS {
		goto aE
	}
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dx = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if dx != 20225472 {
		goto aF
	}
	by = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if by != -1 {
		bH = by
		goto A
	}
aF:
	bz = Fn2165(m, i)
	a = m.M
	if bz != -1 {
		bH = bz
		goto A
	}
	P = Fn4125(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	if dy == bA {
		goto aG
	}
	Fn4105(m, P)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	ao = -1
	goto s
A:
	dC = Fn1781(m, al, i, bH, N+12)
	a = m.M
	if dC != -3 {
		goto aH
	}
	am = 0
	an = -1
o:
	*(*int32)(unsafe.Add(a, uint32(aS))) = am
	ao = an
	goto s
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bB != 20193232 {
		goto aI
	}
	bD = 17036955
	bE = bA
aJ:
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = P
	dB = Fn4103(m, bE, bD, N)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto n
	}
	Fn2144(m, P)
	a = m.M
	goto n
aI:
	dz = Fn2627(m, bB, 20193232)
	a = m.M
	if dz != 0 {
		goto aK
	}
	bC = 17036996
aL:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = bC
	bE = dA
	goto aJ
aK:
	bC = 17036955
	goto aL
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ac == 0 {
		bI = 0
		am = bI
		an = bI
		goto o
	}
	bJ = 1
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		am = ac
		an = bJ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK + 1
	am = ac
	an = bJ
	goto o
aM:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if !(4294967295 < uint64(a4)) {
		*(*uint32)(unsafe.Add(a, uint32(j)+4)) = uint32(a4)
		aU = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	dE = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if dE != 0 {
		goto aN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dF
	fc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fc
	aq = Fn12722(m, 12)
	a = m.M
	if aq == 0 {
		goto aM
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = dG
	fd = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aq))) = fd
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aq
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bM
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bL)
	aU = bM
	goto u
B:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn8988(m, b+48)
	a = m.M
	goto t
aE:
	at = b + 96
	bU = 0
	dT = m.G0
	bV = 48
	e = dT - bV
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bU)
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dU)
	Fn11411(m, e+36, e+47)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(at))) = fh
	m.G0 = e + bV
	fi = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fl
	goto B
aB:
	R = b + 144
	as = Fn12722(m, 8)
	a = m.M
	if as != 0 {
		goto aO
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn11406(m, Q+4)
	a = m.M
	goto z
aO:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19765396
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bT)
	goto B
aw:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	b5 = 48
	V = b + b5
	eb = m.G0
	W = eb - b5
	m.G0 = W
	b6 = Fn2163(m, ad)
	a = m.M
	if -1 < b6 {
		goto aP
	}
	az = Fn4125(m)
	a = m.M
	if az == 0 {
		goto aQ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ed = *(*int32)(unsafe.Add(a, _consts[23]))
	if ed == 2 {
		goto aR
	}
	Fn8564(m, W+47)
	a = m.M
aR:
	ee = *(*int32)(unsafe.Add(a, _consts[24]))
	if ec == ee {
		goto aS
	}
	Fn8565(m, W+8, az)
	a = m.M
aT:
	aA = W + 8
	fC = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = fF
	b8 = 1
aU:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(b8)
	m.G0 = W + 48
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ca
	if ca != 0 {
		goto C
	}
	Fn2144(m, ad)
	a = m.M
C:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ef != 0 {
		goto ay
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if eg == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(cb) <= uint32(aW) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eh + aW<<2
	z = S
	goto b
at:
	U = b + 144
	ay = Fn12722(m, 8)
	a = m.M
	if ay != 0 {
		goto aW
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn11406(m, T+4)
	a = m.M
	goto y
aW:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ay))) = 19765396
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+28)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(b4)
	goto ax
aS:
	Fn8570(m, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(base.B2i32(b6 != b7))
	b8 = b7
	goto aU
aQ:
	Fn8566(m, W+8)
	a = m.M
	goto aT
aV:
	ei = m.G0
	H = ei - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aW
	c2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = c2 | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = c2 | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19575892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(el < em) {
		Fn8601(m, X)
		a = m.M
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto c
	}
	Fn2144(m, X)
	a = m.M
	goto c
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f1
	eR = m.G0
	q = eR - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(q))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 144
	c6 = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(c6)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(c6)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 19575924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	aL = b + 184
	fU = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn8988(m, b+48)
	a = m.M
	ag = k
	goto i
aX:
	aK = b + 184
	cE = 0
	eP = m.G0
	cF = 48
	g = eP - cF
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cE)
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(eQ)
	Fn11411(m, g+36, g+47)
	a = m.M
	fQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aK))) = fT
	m.G0 = g + cF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 1
	goto D
ao:
	eO = m.G0
	J = eO - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a2
	c5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = c5 | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = c5 | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19575908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = eF + 88
	aI = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eE
	if aI == 0 {
		goto aY
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eH = *(*int32)(unsafe.Add(a, _consts[23]))
	if eH == 2 {
		goto aZ
	}
	eI = 0
	eJ = m.G0
	Z = eJ - 16
	m.G0 = Z
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = eI
	cC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b + 223
	eK = *(*int32)(unsafe.Add(a, _consts[23]))
	if eK != 2 {
		goto a0
	}
	Fn4273(m, cC)
	a = m.M
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cB
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if eM == eL {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = Z + 16
aZ:
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	if eG != eN {
		goto aX
	}
	Fn8570(m, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	es = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if es != 20225472 {
		goto a1
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ci != -1 {
		cr = ci
		goto F
	}
a1:
	cj = Fn2165(m, k)
	a = m.M
	if cj != -1 {
		cr = cj
		goto F
	}
	Y = Fn4125(m)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	if et == ck {
		goto a2
	}
	Fn4105(m, Y)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	aF = -1
	goto w
F:
	ex = Fn1781(m, ae, k, cr, O+12)
	a = m.M
	if ex != -3 {
		goto a3
	}
	aD = 0
	aE = -1
q:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aD
	aF = aE
	goto w
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if cl != 20193232 {
		goto a4
	}
	cn = 17036955
	co = ck
a5:
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Y
	ew = Fn4103(m, co, cn, O)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto p
	}
	Fn2144(m, Y)
	a = m.M
	goto p
a4:
	eu = Fn2627(m, cl, 20193232)
	a = m.M
	if eu != 0 {
		goto a6
	}
	cm = 17036996
a7:
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = cm
	co = ev
	goto a5
a6:
	cm = 17036955
	goto a7
a3:
	af = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if af == 0 {
		cs = 0
		aD = cs
		aE = cs
		goto q
	}
	ct = 1
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		aD = af
		aE = ct
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cu + 1
	aD = af
	aE = ct
	goto q
a8:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8600(m, 20089860, 55, d+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if !(4294967295 < uint64(a5)) {
		*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(a5)
		a1 = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 64
	ez = Fn8815(m, d+8, 19642000, 38)
	a = m.M
	if ez != 0 {
		goto a9
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eA
	fO = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fO
	aH = Fn12722(m, 12)
	a = m.M
	if aH == 0 {
		goto a8
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = eB
	fP = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(aH))) = fP
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aH
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cv)
	a1 = cw
	goto x
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	aa = b + 184
	aJ = Fn12722(m, 8)
	a = m.M
	if aJ != 0 {
		goto ba
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn11406(m, Z+4)
	a = m.M
	goto E
ba:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 19765396
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+28)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cD)
	goto D
}
func Fn11010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, dT, c, b, d, dU, az, dV, aZ, aA, a0, dW, dX, a1, aB, a2 int32
	var dY, bM, dZ, a3, bN, d0, bO, d1, d2, ak, bP, d3, bQ, bR, bS, a4 int32
	var a5, a6, a7, a8, d4, ah, bT, al, am, an, ao, d5, d6, a9, bU, d7 int32
	var ap, d8, d9, ba, bV, ea, bW, eb, ec, aq, bX, ed, bY, bb, bc, bZ int32
	var ee, f, ef, g, eg, h, b0, eh, i, ei, j, ej, k, ek, ar, as int32
	var at, au, b1, el, l, em, en, n, b2, eo, o, ep, p, aC, bd, eq int32
	var b3, er, be, b4, es, b5, et, eu, aD, b6, ev, b7, bf, bg, bh, bi int32
	var bj, ew, ai, aE, aF, b8, aG, aH, ex, ey, bk, b9, ez, av, eA, eB int32
	var bl, ca, eC, cb, eD, eE, aI, cc, eF, cd, ce, cf, eG, q, eH, eI int32
	var r, eJ, s, eK, t, cg, eL, u, eM, v, aJ, aK, aL, aM, ch, bm int32
	var bn, bo, bp, eN, w, eO, eP, x, ci, eQ, y, eR, z, cj, ck, aN int32
	var bq, eS, eT, eU, br, cl, eV, cm, eW, eX, aO, cn, eY, co, cp, eZ int32
	var cq, bs, aP, cr, cs, ct, A, cu, e0, e1, bt, cv, e2, aw, e3, e4 int32
	var e5, bu, cw, e6, cx, e7, e8, aQ, cy, bv, e9, cz, fa, fb, B, fc int32
	var C, fd, D, cA, fe, E, ff, F, fg, G, fh, cB, bw, fi, H, fj int32
	var fk, I, cC, fl, J, fm, K, aR, bx, fn, cD, by, bz, fo, ax, cE int32
	var fp, fq, bA, cF, fr, ay, fs, cG, ft, bB, cH, fu, cI, fv, fw, aS int32
	var cJ, fx, cK, fy, bC, cL, fz, cM, fA, fB, aT, cN, bD, fC, cO, fD int32
	var L, cP, fE, N, fF, O, fG, P, fH, fI, Q, fJ, R, fK, S, cQ int32
	var fL, T, fM, U, fN, V, fO, fP, fQ, fR, bE, cR, fS, cS, fT, fU int32
	var aU, cT, fV, cU, cV, cW, cX, cY, fW, cZ, bF, aV, c0, c1, fX, fY int32
	var c2, aW, c3, c4, e, c5, fZ, f0, bG, c6, f1, ag, f2, f3, f4, bH int32
	var c7, f5, c8, f6, f7, aX, c9, da, aY, f8, db, f9, W, ga, gb, gc int32
	var dc, gd, X, ge, Y, gf, Z, dd, gg, aa, gh, ab, gi, ac, gj, gk int32
	var ad, de, gl, ae, gm, af, bI, bJ, bK, bL int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var gn, gp, dL, dM, dN, dO, dP, dQ, dR, dS int64
	aj = 0
	dT = m.G0
	c = dT - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(d) < uint32(b) {
		goto p
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+344)))
	if dU == 0 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dV != 0 {
		a1 = az
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aZ == 0 {
		goto r
	}
	if az&1 != 0 {
		ck = aZ
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aA != 0 {
		goto s
	}
	a0 = Fn12722(m, 2)
	a = m.M
	if a0 != 0 {
		goto t
	}
	Fn8571(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0))) = bI
	goto a
s:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aA) <= uint32(fQ) {
		goto u
	}
	cV = 0
	cW = aj
	cX = aj
v:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = (fW + -1) & -8
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	m.T0[c0].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, aZ+cZ+8, bF, aV, b, d)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch c1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	goto a
z:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fP
	gn = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gn
	goto g
h:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aR != 0 {
		goto A
	}
	bx = Fn12723(m, 2)
	a = m.M
	if bx == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
f:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aN != 0 {
		goto C
	}
	bq = Fn12723(m, 2)
	a = m.M
	if bq == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
E:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if cj == 0 {
		goto h
	}
	ck = cj
	goto f
r:
	if az&1 != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if aC != 0 {
		goto F
	}
	bd = Fn12722(m, 2)
	a = m.M
	if bd != 0 {
		goto G
	}
	Fn8571(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	if aB != 0 {
		goto H
	}
	a2 = Fn12723(m, 2)
	a = m.M
	if a2 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
q:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dX == 0 {
		goto E
	}
	a1 = 1
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	goto a
t:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dW)
	goto J
I:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aB) <= uint32(bM) {
		goto K
	}
	a4 = 0
	a5 = aj
	a6 = aj
L:
	if uint32(b) < uint32(d) {
		goto M
	}
	bI = a4
	bJ = a5
	bK = a6
	bL = b
	goto b
N:
	ep = m.G0
	p = ep - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a3
	dm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dm | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dm | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b2 = 0
	eo = m.G0
	o = eo - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b2
	dl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dl | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dl | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	en = m.G0
	n = en - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	dk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dk | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dk | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	el = m.G0
	l = el - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19767312
	em = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	a3 = int32(uint32(aB)>>(uint(dZ)%32)) + -2
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bN) <= uint32(a3) {
		goto N
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = d0 + a3*12
	d1 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if d1 == 0 {
		goto O
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d2)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(bP) <= uint32(ak) {
		goto P
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(d3+ak<<2)))
	if uint32(b) < uint32(bQ) {
		goto Q
	}
	bR = b - bQ
	bS = 1
	if a1&bS != 0 {
		goto R
	}
	a4 = bS
	a5 = ak
	a6 = bR
	goto L
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b) < uint32(a7) {
		goto S
	}
	a8 = b
T:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = b
	bT = aB
	al = a4
	am = a5
	an = a6
	ao = b
U:
	if a8 == ah {
		goto V
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+ah))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+d5))))
	a9 = bT + d6
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bU) <= uint32(a9) {
		goto W
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d7+a9<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(d8) < uint32(ap) {
		ar = al
		as = am
		at = an
		au = ao
		goto c
	}
	if ap == 0 {
		bI = al
		bJ = am
		bK = an
		bL = ao
		goto b
	}
	if uint32(bM) < uint32(ap) {
		ar = al
		as = am
		at = an
		au = ao
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ba = int32(uint32(ap)>>(uint(d9)%32)) + -2
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bV) <= uint32(ba) {
		goto X
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = ea + ba*12
	eb = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if eb == 0 {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ec)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(bX) <= uint32(aq) {
		goto Z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(ed+aq<<2)))
	bb = ah + 1
	if uint32(bb) < uint32(bY) {
		goto aa
	}
	bc = ah - bY + 1
	if uint32(b) < uint32(bc) {
		ar = al
		as = am
		at = an
		au = ao
		goto c
	}
	bZ = 1
	if a1&bZ != 0 {
		goto ab
	}
	ar = bZ
	as = aq
	at = bc
	au = bb
c:
	b1 = ah + 1
	if d == b1 {
		bI = ar
		bJ = as
		bK = at
		bL = au
		goto b
	}
	ah = b1
	bT = ap
	al = ar
	am = as
	an = at
	ao = au
	goto U
S:
	a8 = a7
	goto T
aa:
	ej = m.G0
	k = ej - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19767312
	ek = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ek)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ei = m.G0
	j = ei - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	dj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dj | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dj | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	b0 = 0
	eh = m.G0
	i = eh - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b0
	di = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = di | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = di | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eg = m.G0
	h = eg - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba
	dh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dh | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dh | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ef = m.G0
	g = ef - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a8
	dg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dg | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dg | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19620656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ee = m.G0
	f = ee - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	df = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = df | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = df | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aC) <= uint32(b3) {
		goto ac
	}
	bf = az
	bg = aj
	bh = 0
ad:
	if uint32(d) <= uint32(b) {
		bm = b
		bn = bf
		bo = bg
		bp = bh
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b) < uint32(bi) {
		goto ae
	}
	bj = b
af:
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = b
	aE = b
	aF = bf
	b8 = aC
	aG = bg
	aH = bh
ag:
	if bj == ai {
		goto ah
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+ai))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+ex))))
	bk = b8 + ey
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b9) <= uint32(bk) {
		goto ai
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ez+bk<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(eA) < uint32(av) {
		aJ = aE
		aK = aF
		aL = aG
		aM = aH
		goto j
	}
	if av == 0 {
		bm = aE
		bn = aF
		bo = aG
		bp = aH
		goto i
	}
	if uint32(b3) < uint32(av) {
		aJ = aE
		aK = aF
		aL = aG
		aM = aH
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bl = int32(uint32(av)>>(uint(eB)%32)) + -2
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ca) <= uint32(bl) {
		goto aj
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cb = eC + bl*12
	eD = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if eD == 0 {
		goto ak
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(eE)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cc) <= uint32(aI) {
		goto al
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(eF+aI<<2)))
	ce = ai + 1
	if uint32(ce) < uint32(cd) {
		goto am
	}
	cf = 1
	aJ = ce
	aK = aI
	aL = ai - cd + cf
	aM = cf
j:
	ch = ai + 1
	if d != ch {
		ai = ch
		aE = aJ
		aF = aK
		b8 = av
		aG = aL
		aH = aM
		goto ag
	}
	bm = aJ
	bn = aK
	bo = aL
	bp = aM
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = bp
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	goto a
G:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(eq)
	goto an
ao:
	eR = m.G0
	z = eR - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = be
	du = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = du | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = du | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ci = 0
	eQ = m.G0
	y = eQ - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ci
	dt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dt | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dt | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eP = m.G0
	x = eP - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aD
	ds = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ds | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ds | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	eN = m.G0
	w = eN - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 19767312
	eO = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn11145(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	er = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	be = int32(uint32(aC)>>(uint(er)%32)) + -2
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(b4) <= uint32(be) {
		goto ao
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b5 = es + be*12
	et = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if et == 0 {
		goto ap
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eu)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(b6) <= uint32(aD) {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(ev+aD<<2)))
	if uint32(b) < uint32(b7) {
		goto ar
	}
	bf = aD
	bg = b - b7
	bh = 1
	goto ad
ae:
	bj = bi
	goto af
al:
	eM = m.G0
	v = eM - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	dr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dr | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dr | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cg = 0
	eL = m.G0
	u = eL - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cg
	dq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dq | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dq | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eK = m.G0
	t = eK - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bl
	dp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dp | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dp | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eJ = m.G0
	s = eJ - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bj
	do = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = do | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = do | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19620656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eI = m.G0
	r = eI - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bk
	dn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dn | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dn | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eG = m.G0
	q = eG - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19767312
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(eT) < uint32(aN) {
		goto as
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	br = int32(uint32(aN)>>(uint(eU)%32)) + -2
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cl) <= uint32(br) {
		goto at
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cm = eV + br*12
	eW = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if eW == 0 {
		goto au
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(eX)))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cn) <= uint32(aO) {
		goto av
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	co = *(*int32)(unsafe.Add(a, uint32(eY+aO<<2)))
	if uint32(b) < uint32(co) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b - co
	goto a
at:
	fm = m.G0
	K = fm - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = br
	dC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = dC | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dC | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cC = 0
	fl = m.G0
	J = fl - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cC
	dB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = dB | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = dB | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	fk = m.G0
	I = fk - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aO
	dA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = dA | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dA | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fi = m.G0
	H = fi - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 19767312
	fj = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+28)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = H + 12
	Fn11145(m, H+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cq = ck + (eZ+-1)&-8 + 8
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	m.T0[cr].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, cq, bs, aP, b, d)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cs {
	default:
		goto g
	case 1:
		goto z
	case 2:
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d) <= uint32(ct) {
		goto k
	}
	A = ct
	cu = aN
ax:
	if uint32(aP) <= uint32(A) {
		goto ay
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+A))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+e0))))
	bt = cu + e1
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(cv) <= uint32(bt) {
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(e2+bt<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(e3) < uint32(aw) {
		goto l
	}
	if aw == 0 {
		goto aA
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(e4) < uint32(aw) {
		goto aB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bu = int32(uint32(aw)>>(uint(e5)%32)) + -2
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cw) <= uint32(bu) {
		goto aC
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cx = e6 + bu*12
	e7 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if e7 == 0 {
		goto aD
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(e8)))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cy) <= uint32(aQ) {
		goto aE
	}
	bv = A + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(e9+aQ<<2)))
	if uint32(bv) < uint32(cz) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv - cz
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	if uint32(bw) < uint32(d) {
		A = bw
		cu = aw
		goto ax
	}
	goto k
l:
	bw = A + 1
	goto m
aG:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(A) < uint32(cB) {
		bw = cB
		goto m
	}
	goto l
aF:
	fg = m.G0
	G = fg - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 19767312
	fh = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+28)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = G + 12
	Fn11145(m, G+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ff = m.G0
	F = ff - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aQ
	dz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dz | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dz | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cA = 0
	fe = m.G0
	E = fe - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cA
	dy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = dy | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = dy | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fd = m.G0
	D = fd - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bu
	dx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dx | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dx | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fc = m.G0
	C = fc - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	dw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dw | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = dw | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19620656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fb = m.G0
	B = fb - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bt
	dv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dv | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dv | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.T0[cr].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, cq, bs, aP, A, d)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if fa != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aH:
	fN = m.G0
	V = fN - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 19767312
	fO = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+28)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 12
	Fn11145(m, V+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	fM = m.G0
	U = fM - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aT
	dK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = dK | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = dK | base.I64_extend_i32_u(U+12)
	Fn8594(m, 16778292, U+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cQ = 0
	fL = m.G0
	T = fL - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cQ
	dJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dJ | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dJ | base.I64_extend_i32_u(T+12)
	Fn8594(m, 16778292, T+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	fK = m.G0
	S = fK - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bC
	dI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = dI | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = dI | base.I64_extend_i32_u(S+12)
	Fn8594(m, 16778292, S+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fJ = m.G0
	R = fJ - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bz
	dH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = dH | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = dH | base.I64_extend_i32_u(R+12)
	Fn8594(m, 16778292, R+16, 19620656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	fI = m.G0
	Q = fI - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bA
	dG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = dG | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = dG | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	fG = m.G0
	P = fG - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 19767312
	fH = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+28)) = uint16(fH)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = P + 12
	Fn11145(m, P+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fF = m.G0
	O = fF - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aS
	dF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = dF | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = dF | base.I64_extend_i32_u(O+12)
	Fn8594(m, 16778292, O+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cP = 0
	fE = m.G0
	N = fE - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cP
	dE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dE | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dE | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	fD = m.G0
	L = fD - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bB
	dD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = dD | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = dD | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(aR) <= uint32(cD) {
		goto aR
	}
	if uint32(d) <= uint32(b) {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(b) < uint32(by) {
		goto aT
	}
	bz = b
aU:
	fo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = b
	cE = aR
aV:
	if bz == ax {
		goto aL
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+ax))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+fp))))
	bA = cE + fq
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(cF) <= uint32(bA) {
		goto aM
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fr+bA<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(fs) < uint32(ay) {
		goto aW
	}
	if ay == 0 {
		goto aX
	}
	if uint32(ay) <= uint32(cD) {
		goto aY
	}
aW:
	cG = ax + 1
	if d != cG {
		ax = cG
		cE = ay
		goto aV
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aY:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bC = int32(uint32(ay)>>(uint(fy)%32)) + -2
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cL) <= uint32(bC) {
		goto aK
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cM = fz + bC*12
	fA = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if fA == 0 {
		goto aJ
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(fB)))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cN) <= uint32(aT) {
		goto aI
	}
	bD = ax + 1
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(fC+aT<<2)))
	if uint32(bD) < uint32(cO) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD - cO
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aR:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bB = int32(uint32(aR)>>(uint(ft)%32)) + -2
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cH) <= uint32(bB) {
		goto aQ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cI = fu + bB*12
	fv = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if fv == 0 {
		goto aP
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(fw)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cJ) <= uint32(aS) {
		goto aO
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(fx+aS<<2)))
	if uint32(b) < uint32(cK) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b - cK
	goto a
aT:
	bz = by
	goto aU
aZ:
	gm = m.G0
	af = gm - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bE
	dS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = dS | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = dS | base.I64_extend_i32_u(af+12)
	Fn8594(m, 16778292, af+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	de = 0
	gl = m.G0
	ae = gl - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = de
	dR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = dR | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = dR | base.I64_extend_i32_u(ae+12)
	Fn8594(m, 16778292, ae+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	gk = m.G0
	ad = gk - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aU
	dQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = dQ | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = dQ | base.I64_extend_i32_u(ad+12)
	Fn8594(m, 16778292, ad+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gi = m.G0
	ac = gi - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 19767312
	gj = 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+28)) = uint16(gj)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ac + 12
	Fn11145(m, ac+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bE = int32(uint32(aA)>>(uint(fR)%32)) + -2
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cR) <= uint32(bE) {
		goto aZ
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cS = fS + bE*12
	fT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if fT == 0 {
		goto a0
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(fU)))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cT) <= uint32(aU) {
		goto a1
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(fV+aU<<2)))
	if uint32(b) < uint32(cU) {
		goto a2
	}
	cV = 1
	cW = b - cU
	cX = aU
	goto v
a3:
	c2 = b
	aW = aA
	c3 = cV
	c4 = cW
	e = fX
	c5 = cX
d:
	if uint32(d) <= uint32(e) {
		goto n
	}
	if uint32(aV) <= uint32(e) {
		goto a4
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF+e))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+64+fZ))))
	bG = aW + f0
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c6) <= uint32(bG) {
		goto a5
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(f1+bG<<2)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if uint32(f2) < uint32(ag) {
		goto o
	}
	if ag == 0 {
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	if uint32(f3) < uint32(ag) {
		goto a6
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bH = int32(uint32(ag)>>(uint(f4)%32)) + -2
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c7) <= uint32(bH) {
		goto a7
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c8 = f5 + bH*12
	f6 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if f6 == 0 {
		goto a8
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(f7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(c9) <= uint32(aX) {
		goto a9
	}
	da = 1
	aY = e + da
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	db = *(*int32)(unsafe.Add(a, uint32(f8+aX<<2)))
	if uint32(db) <= uint32(aY) {
		c2 = aY
		aW = ag
		c3 = da
		c4 = aY - db
		e = aY
		c5 = aX
		goto d
	}
	f9 = m.G0
	W = f9 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 19767312
	ga = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+28)) = uint16(ga)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 19767348
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = W + 12
	Fn11145(m, W+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fY
	gp = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gp
	goto y
x:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	goto a3
a9:
	gh = m.G0
	ab = gh - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aX
	dP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = dP | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = dP | base.I64_extend_i32_u(ab+12)
	Fn8594(m, 16778292, ab+16, 19774876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	dd = 0
	gg = m.G0
	aa = gg - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dd
	dO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = dO | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dO | base.I64_extend_i32_u(aa+12)
	Fn8594(m, 16778292, aa+16, 19774908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	gf = m.G0
	Z = gf - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bH
	dN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = dN | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = dN | base.I64_extend_i32_u(Z+12)
	Fn8594(m, 16778292, Z+16, 19774892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aW = ag
	e = e + 1
	goto d
a4:
	ge = m.G0
	Y = ge - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = e
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = dM | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dM | base.I64_extend_i32_u(Y+12)
	Fn8594(m, 16778292, Y+16, 19620656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	gd = m.G0
	X = gd - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bG
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = dL | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = dL | base.I64_extend_i32_u(X+12)
	Fn8594(m, 16778292, X+16, 19774860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3
	goto a
a6:
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.T0[c0].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, gb+cZ+8, bF, aV, e, d)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if gc == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dc) <= uint32(e) {
		goto o
	}
	aW = ag
	e = dc
	goto d
}
func Fn12562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, el, b, bf, s, i, g, t, bg, al, bh, bi, L, am, N, bj int32
	var em, en, bk, O, bl, an, eo, e, ao, bm, u, ap, aq, P, Q, bn int32
	var bo, ar, as, bp, bq, br, bs, d, bt, R, S, bu, bv, T, bw, bx int32
	var by, bz, bA, bB, v, w, ep, bC, bD, bE, bF, eq, at, U, bG, au int32
	var bH, bI, bJ, x, bK, bL, bM, bN, bO, bP, bQ, bR, bS, av, aw, bT int32
	var bU, bV, bW, bX, V, bY, bZ, er, ax, b0, b1, b2, b3, b4, y, z int32
	var j, b5, b6, n, b7, b8, b9, es, et, eu, ev, ay, ca, cb, cc, cd int32
	var ce, az, cf, cg, ew, ch, ci, cj, aA, ck, cl, cm, cn, ex, aB, co int32
	var aC, ey, aD, aE, cp, cq, W, ez, aF, X, Y, cr, cs, aG, aH, ct int32
	var h, cu, cv, cw, cx, A, cy, cz, aI, cA, c, f, cB, cC, cD, cE int32
	var B, eA, Z, aa, ab, cF, eB, eC, cG, ac, ad, aJ, ae, cH, cI, cJ int32
	var aK, l, cK, af, aL, cL, ag, cM, cN, aM, cO, aN, o, cP, cQ, cR int32
	var cS, C, cT, cU, cV, aO, cW, cX, cY, aP, cZ, c0, c1, c2, c3, aQ int32
	var p, c4, c5, c6, aR, c7, c8, c9, da, db, aS, q, dc, dd, de, df int32
	var dg, r, aT, dh, di, aU, dj, dk int32
	var dl, dm, dn, do, dp, dq, eD, eE, eF, eG, aV, dr, eH, eI, aW, aX float64
	var aY, ds, dt, du, eJ, dv, dw, eK, aZ, a0, dx, eL, D, dy, dz, E float64
	var dA, dB, F, dC, a1, dD, dE, G, k, dF, dG, eM, eN, eO, eP, a2 float64
	var dH, eQ, eR, a3, dI, dJ, H, ah, a4, dK, dL, I, a5, dM, a6, dN float64
	var dO, dP, eS, eT, eU, eV, eW, eX, eY, eZ, a7, dQ, dR, e0, e1, dS float64
	var a8, a9, dT, dU, dV, dW, dX, dY, ba, dZ, d0, d1, d2, d3, e2, d4 float64
	var J, d5, e3, d6, e4, d7, bb, d8, e5, e6, e7, e8, d9, ai, ea, eb float64
	var e9, ec, bc, ed, fa, fb, fc, fd, ee, K, ef, fe, bd, eg, ff, fg float64
	var fh, fi, be, eh, ei, fj, ej, aj, ek, fk float64
	_ = ep
	ak = 0
	el = m.G0
	b = el - 560
	m.G0 = b
	bf = base.I32_div_s(l2+-3, int32(24))
	if ak < bf {
		goto t
	}
	s = ak
u:
	i = s*-24 + l2
	g = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[100])))
	t = l3 + -1
	bg = g + t
	if bg < 0 {
		goto i
	}
	al = s - t
	if bg == 0 {
		bl = ak
		an = al
		goto v
	}
	bh = g + l3
	bi = 2
	L = b + 320
	am = 0
	N = s<<(uint(bi)%32) - l3<<(uint(bi)%32) + 20133368
w:
	dl = float64(0)
	bj = al + am
	if bj < 0 {
		dm = dl
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(N+-4)))
	dm = base.F64_convert_i32_s(em)
x:
	*(*float64)(unsafe.Add(a, uint32(L))) = dm
	if bj < -1 {
		dn = dl
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	dn = base.F64_convert_i32_s(en)
y:
	bk = 8
	*(*float64)(unsafe.Add(a, uint32(L+bk))) = dn
	O = am + 2
	if bh&-2 != O {
		L = L + 16
		am = O
		N = N + bk
		goto w
	}
	if bh&1 == 0 {
		goto i
	}
	bl = O
	an = al + O
v:
	if 0 <= an {
		goto z
	}
	do = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b+320+bl<<3))) = do
i:
	e = i + -24
	ao = 0
	if ao < g {
		goto B
	}
	bm = ao
C:
	u = ao
	ap = l3<<3 + (b + 320) + -16
D:
	if 1 <= l3 {
		goto E
	}
	aW = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b+u<<3))) = aW
	if u != bm {
		u = u + 1
		ap = ap + 8
		goto D
	}
	bq = 48 - i
	br = b + 476
	bs = 2
	d = g
F:
	bt = d << 3
	aX = *(*float64)(unsafe.Add(a, uint32(b+bt)))
	if d < 1 {
		D = aX
		goto k
	}
	if d != 1 {
		goto G
	}
	bw = d
	bx = 0
	a0 = aX
H:
	dx = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a0, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+480+bx<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dx, float64(-1.6777216e+07)), a0))
	eL = *(*float64)(unsafe.Add(a, uint32(b+bw<<3+-8)))
	D = base.F64_add(eL, dx)
k:
	if e < 1024 {
		goto I
	}
	dy = base.F64_mul(D, float64(8.98846567431158e+307))
	if 2047 <= uint32(e) {
		goto J
	}
	E = dy
	v = i + -1047
a:
	dA = base.F64_mul(E, base.F64_reinterpret_i64(base.I64_extend_i32_u(v+1023)<<52))
	dB = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(dA, float64(0.125))), float64(-8)), dA)
	w = base.I32_trunc_sat_f64_s(dB)
	F = base.F64_sub(dB, base.F64_convert_i32_s(w))
	ep = base.B2i32(e < 1)
	if e < 1 {
		goto K
	}
	bC = b + 480 + d<<2 + -4
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = bD >> (uint(bq) % 32)
	bF = bD - bE<<(uint(bq)%32)
	*(*int32)(unsafe.Add(a, uint32(bC))) = bF
	at = bE + w
	U = bF >> (uint(47-i) % 32)
L:
	if U < 1 {
		k = F
		z = at
		j = U
		goto b
	}
	bG = at
	au = U
M:
	bH = 1
	if d < bH {
		V = bH
		goto g
	}
	bI = 0
	if d == 1 {
		bT = bI
		bU = bI
		goto N
	}
	bJ = 0
	x = b + 480
	bK = bJ
	bL = bJ
O:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if bL == 0 {
		goto P
	}
	bN = 16777215
Q:
	*(*int32)(unsafe.Add(a, uint32(x))) = bN - bM
	bO = 0
R:
	bP = x + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bO != 0 {
		goto S
	}
	bR = 16777215
T:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - bQ
	bS = 0
	av = 1
U:
	aw = bK + 2
	if d&2147483646 != aw {
		x = x + 8
		bK = aw
		bL = av
		goto O
	}
	if d&1 == 0 {
		V = bS
		goto g
	}
	bT = aw
	bU = av
N:
	bV = b + 480 + bT<<2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bU == 0 {
		goto V
	}
	bX = 16777215
W:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - bW
	V = 0
g:
	if e < 1 {
		goto l
	}
	switch i + -25 {
	case 0:
		bY = 8388607
		goto m
	case 1:
		goto X
	default:
	}
l:
	ax = bG + 1
	if au != 2 {
		k = F
		z = ax
		j = au
		goto b
	}
	dC = base.F64_sub(float64(1), F)
	b0 = 2
	if V != 0 {
		k = dC
		z = ax
		j = b0
		goto b
	}
	a1 = float64(1)
	if e < 1024 {
		goto Y
	}
	dD = base.F64_mul(a1, float64(8.98846567431158e+307))
	if 2047 <= uint32(e) {
		goto Z
	}
	G = dD
	y = i + -1047
c:
	k = base.F64_sub(dC, base.F64_mul(G, base.F64_reinterpret_i64(base.I64_extend_i32_u(y+1023)<<52)))
	z = ax
	j = b0
b:
	if base.F64_ne(k, float64(0)) != 0 {
		goto aa
	}
	if d <= g {
		goto n
	}
	b5 = d - g
	b6 = b5 & 3
	if 4294967292 < uint32(g-d) {
		cd = 0
		ce = d
		goto ab
	}
	n = b + 464 + d<<2
	b7 = 0
	b8 = b5 & -4
	b9 = d
ac:
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	et = *(*int32)(unsafe.Add(a, uint32(n+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ay = es | (et | (eu | (ev | b7)))
	ca = -4
	cb = b9 + ca
	cc = b8 + ca
	if cc != 0 {
		n = n + -16
		b7 = ay
		b8 = cc
		b9 = cb
		goto ac
	}
	if b6 == 0 {
		cj = ay
		goto ad
	}
	cd = ay
	ce = cb
ab:
	az = br + ce<<2
	cf = cd
	cg = b6
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(az)))
	ch = ew | cf
	ci = cg + -1
	if ci != 0 {
		az = az + -4
		cf = ch
		cg = ci
		goto ae
	}
	cj = ch
ad:
	if cj == 0 {
		goto n
	}
	aA = b + 480 + d<<2 + -4
	ck = d
	cl = e
af:
	cm = ck + -1
	cn = cl + -24
	ex = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ex == 0 {
		aA = aA + -4
		ck = cm
		cl = cn
		goto af
	}
	c = cm
	f = cn
ag:
	if c < 0 {
		goto ah
	}
	a4 = float64(1)
	if f < 1024 {
		goto ai
	}
	dK = base.F64_mul(a4, float64(8.98846567431158e+307))
	if 2047 <= uint32(f) {
		goto aj
	}
	I = dK
	B = f + -1023
d:
	a5 = base.F64_mul(I, base.F64_reinterpret_i64(base.I64_extend_i32_u(B+1023)<<52))
	if c&1 == 0 {
		goto ak
	}
	Z = c
	dM = a5
al:
	if c == 0 {
		goto am
	}
	aa = Z<<2 + (b + 480) + -4
	ab = Z<<3 + b + -8
	cF = Z + 1
	a6 = dM
an:
	dN = float64(5.960464477539063e-08)
	dO = base.F64_mul(a6, dN)
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_mul(dO, base.F64_convert_i32_s(eB))
	eC = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*float64)(unsafe.Add(a, uint32(ab+8))) = base.F64_mul(a6, base.F64_convert_i32_s(eC))
	cG = cF + -2
	if cG != 0 {
		aa = aa + -8
		ab = ab + -16
		cF = cG
		a6 = base.F64_mul(dO, dN)
		goto an
	}
am:
	ac = c
	ad = b + c<<3
ao:
	aJ = c - ac
	if g < aJ {
		goto ap
	}
	ae = aJ
aq:
	if 0 <= ae {
		goto ar
	}
	a8 = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b+160+aJ<<3))) = a8
	if 0 < ac {
		ac = ac + -1
		ad = ad + -8
		goto ao
	}
ah:
	switch l4 {
	case 0:
		goto as
	case 1, 2:
		goto at
	case 3:
		goto au
	default:
	}
e:
	m.G0 = b + 560
	return z & 7
t:
	s = bf
	goto u
z:
	eo = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[101])))
	do = base.F64_convert_i32_s(eo)
	goto A
B:
	bm = g
	goto C
E:
	aq = 0
	dp = float64(0)
	if t == aq {
		as = aq
		dr = dp
		goto av
	}
	P = ap
	Q = l0
	bn = aq
	dq = dp
aw:
	bo = 8
	eD = *(*float64)(unsafe.Add(a, uint32(Q+bo)))
	eE = *(*float64)(unsafe.Add(a, uint32(P)))
	eF = *(*float64)(unsafe.Add(a, uint32(Q)))
	eG = *(*float64)(unsafe.Add(a, uint32(P+bo)))
	aV = base.F64_add(base.F64_mul(eD, eE), base.F64_add(base.F64_mul(eF, eG), dq))
	ar = bn + 2
	if l3&2147483646 != ar {
		P = P + -16
		Q = Q + 16
		bn = ar
		dq = aV
		goto aw
	}
	if l3&1 == 0 {
		aW = aV
		goto j
	}
	as = ar
	dr = aV
av:
	bp = 3
	eH = *(*float64)(unsafe.Add(a, uint32(l0+as<<(uint(bp)%32))))
	eI = *(*float64)(unsafe.Add(a, uint32(b+320+(u+t-as)<<(uint(bp)%32))))
	aW = base.F64_add(base.F64_mul(eH, eI), dr)
	goto j
aa:
	h = 24 - i
	if h < 1024 {
		goto ax
	}
	dI = base.F64_mul(k, float64(8.98846567431158e+307))
	if 2047 <= uint32(h) {
		goto ay
	}
	H = dI
	A = h + -1023
f:
	ah = base.F64_mul(H, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	if base.F64_ge(ah, float64(1.6777216e+07)) == 0 {
		goto az
	}
	cy = base.I32_trunc_sat_f64_s(base.F64_mul(ah, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cy), float64(-1.6777216e+07)), ah))
	cz = cy
	aI = d + 1
	cA = i
aA:
	*(*int32)(unsafe.Add(a, uint32(b+480+aI<<2))) = cz
	c = aI
	f = cA
	goto ag
G:
	R = b + -16 + bt
	S = b + 480
	bu = 0
	aY = aX
aB:
	ds = float64(5.960464477539063e-08)
	dt = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aY, ds)))
	du = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(S))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dt, du), aY))
	bv = 8
	eJ = *(*float64)(unsafe.Add(a, uint32(R+bv)))
	dv = base.F64_add(eJ, dt)
	dw = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dv, ds)))
	*(*int32)(unsafe.Add(a, uint32(S+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dw, du), dv))
	eK = *(*float64)(unsafe.Add(a, uint32(R)))
	aZ = base.F64_add(eK, dw)
	T = bu + 2
	if d&2147483646 != T {
		R = R + -16
		S = S + bv
		bu = T
		aY = aZ
		goto aB
	}
	if d&1 == 0 {
		D = aZ
		goto k
	}
	bw = d - T
	bx = T
	a0 = aZ
	goto H
I:
	if -1023 < e {
		E = D
		v = e
		goto a
	}
	dz = base.F64_mul(D, float64(2.004168360008973e-292))
	if uint32(e) <= 4294965304 {
		goto aC
	}
	E = dz
	v = i + 945
	goto a
J:
	by = 3069
	if uint32(e) < uint32(by) {
		goto aD
	}
	bz = by
aE:
	E = base.F64_mul(dy, float64(8.98846567431158e+307))
	v = bz + -2046
	goto a
aD:
	bz = e
	goto aE
aC:
	bA = -2960
	if uint32(bA) < uint32(e) {
		goto aF
	}
	bB = bA
aG:
	E = base.F64_mul(dz, float64(2.004168360008973e-292))
	v = bB + 1938
	goto a
aF:
	bB = e
	goto aG
aH:
	if base.F64_ge(F, float64(0.5)) != 0 {
		bG = w
		au = 2
		goto M
	}
	k = F
	z = w
	j = 0
	goto b
K:
	if e != 0 {
		goto aH
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b+480+d<<2+-4)))
	at = w
	U = eq >> 23
	goto L
aI:
	bO = 1
	goto R
P:
	if bM == 0 {
		goto aI
	}
	bN = 16777216
	goto Q
aJ:
	bS = 1
	av = 0
	goto U
S:
	if bQ == 0 {
		goto aJ
	}
	bR = 16777216
	goto T
V:
	if bW == 0 {
		V = 1
		goto g
	}
	bX = 16777216
	goto W
m:
	bZ = b + 480 + d<<2 + -4
	er = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = er & bY
	goto l
X:
	bY = 4194303
	goto m
Y:
	if -1023 < e {
		G = a1
		y = e
		goto c
	}
	dE = base.F64_mul(a1, float64(2.004168360008973e-292))
	if uint32(e) <= 4294965304 {
		goto aK
	}
	G = dE
	y = i + 945
	goto c
Z:
	b1 = 3069
	if uint32(e) < uint32(b1) {
		goto aL
	}
	b2 = b1
aM:
	G = base.F64_mul(dD, float64(8.98846567431158e+307))
	y = b2 + -2046
	goto c
aL:
	b2 = e
	goto aM
aK:
	b3 = -2960
	if uint32(b3) < uint32(e) {
		goto aN
	}
	b4 = b3
aO:
	G = base.F64_mul(dE, float64(2.004168360008973e-292))
	y = b4 + 1938
	goto c
aN:
	b4 = e
	goto aO
n:
	aB = br + g<<(uint(bs)%32)
	co = d
aP:
	aC = co + 1
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ey == 0 {
		aB = aB + -4
		co = aC
		goto aP
	}
	aD = d
	aE = b + 312 + (l3+d)<<3
aQ:
	cp = aD + l3
	cq = 1
	W = aD + cq
	ez = *(*int32)(unsafe.Add(a, uint32(s<<(uint(bs)%32)+20133360+W<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+320+cp<<3))) = base.F64_convert_i32_s(ez)
	if cq <= l3 {
		goto aR
	}
	a3 = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b+W<<3))) = a3
	if W < aC {
		aD = W
		aE = aE + 8
		goto aQ
	}
	d = aC
	goto F
aR:
	aF = 0
	dF = float64(0)
	if t == aF {
		aH = aF
		dH = dF
		goto aS
	}
	X = aE
	Y = l0
	cr = aF
	dG = dF
aT:
	cs = 8
	eM = *(*float64)(unsafe.Add(a, uint32(Y+cs)))
	eN = *(*float64)(unsafe.Add(a, uint32(X)))
	eO = *(*float64)(unsafe.Add(a, uint32(Y)))
	eP = *(*float64)(unsafe.Add(a, uint32(X+cs)))
	a2 = base.F64_add(base.F64_mul(eM, eN), base.F64_add(base.F64_mul(eO, eP), dG))
	aG = cr + 2
	if l3&2147483646 != aG {
		X = X + -16
		Y = Y + 16
		cr = aG
		dG = a2
		goto aT
	}
	if l3&1 == 0 {
		a3 = a2
		goto p
	}
	aH = aG
	dH = a2
aS:
	ct = 3
	eQ = *(*float64)(unsafe.Add(a, uint32(l0+aH<<(uint(ct)%32))))
	eR = *(*float64)(unsafe.Add(a, uint32(b+320+(cp-aH)<<(uint(ct)%32))))
	a3 = base.F64_add(base.F64_mul(eQ, eR), dH)
	goto p
az:
	cz = base.I32_trunc_sat_f64_s(ah)
	aI = d
	cA = e
	goto aA
ax:
	if -1023 < h {
		H = k
		A = h
		goto f
	}
	dJ = base.F64_mul(k, float64(2.004168360008973e-292))
	if uint32(h) <= 4294965304 {
		goto aU
	}
	H = dJ
	A = h + 969
	goto f
ay:
	cu = 3069
	if uint32(h) < uint32(cu) {
		goto aV
	}
	cv = cu
aW:
	H = base.F64_mul(dI, float64(8.98846567431158e+307))
	A = cv + -2046
	goto f
aV:
	cv = h
	goto aW
aU:
	cw = -2960
	if uint32(cw) < uint32(h) {
		goto aX
	}
	cx = cw
aY:
	H = base.F64_mul(dJ, float64(2.004168360008973e-292))
	A = cx + 1938
	goto f
aX:
	cx = h
	goto aY
ai:
	if -1023 < f {
		I = a4
		B = f
		goto d
	}
	dL = base.F64_mul(a4, float64(2.004168360008973e-292))
	if uint32(f) <= 4294965304 {
		goto aZ
	}
	I = dL
	B = f + 969
	goto d
aj:
	cB = 3069
	if uint32(f) < uint32(cB) {
		goto a0
	}
	cC = cB
a1:
	I = base.F64_mul(dK, float64(8.98846567431158e+307))
	B = cC + -2046
	goto d
a0:
	cC = f
	goto a1
aZ:
	cD = -2960
	if uint32(cD) < uint32(f) {
		goto a2
	}
	cE = cD
a3:
	I = base.F64_mul(dL, float64(2.004168360008973e-292))
	B = cE + 1938
	goto d
a2:
	cE = f
	goto a3
ak:
	eA = *(*int32)(unsafe.Add(a, uint32(b+480+c<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+c<<3))) = base.F64_mul(a5, base.F64_convert_i32_s(eA))
	Z = c + -1
	dM = base.F64_mul(a5, float64(5.960464477539063e-08))
	goto al
ar:
	cH = ae + 1
	cI = 3
	cJ = cH & cI
	if uint32(cI) <= uint32(ae) {
		goto a4
	}
	cL = 0
	dQ = float64(0)
a5:
	ag = cL << 3
	cM = cJ
	dR = dQ
a6:
	e0 = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[102])))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad+ag)))
	dS = base.F64_add(base.F64_mul(e0, e1), dR)
	cN = cM + -1
	if cN != 0 {
		ag = ag + 8
		cM = cN
		dR = dS
		goto a6
	}
	a8 = dS
	goto o
ap:
	ae = g
	goto aq
a4:
	aK = 0
	l = aK
	cK = aK
	dP = float64(0)
a7:
	eS = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	af = ad + l
	eT = *(*float64)(unsafe.Add(a, uint32(af+24)))
	eU = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	eV = *(*float64)(unsafe.Add(a, uint32(af+16)))
	eW = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	eX = *(*float64)(unsafe.Add(a, uint32(af+8)))
	eY = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	eZ = *(*float64)(unsafe.Add(a, uint32(af)))
	a7 = base.F64_add(base.F64_mul(eS, eT), base.F64_add(base.F64_mul(eU, eV), base.F64_add(base.F64_mul(eW, eX), base.F64_add(base.F64_mul(eY, eZ), dP))))
	aL = cK + -4
	if aK-cH&-4 != aL {
		l = l + 32
		cK = aL
		dP = a7
		goto a7
	}
	if cJ == 0 {
		a8 = a7
		goto o
	}
	cL = 0 - aL
	dQ = a7
	goto a5
a8:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(d5)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(J)
	fk = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fk)
	goto e
at:
	if 0 <= c {
		goto a9
	}
	K = float64(0)
q:
	if j != 0 {
		goto ba
	}
	ef = K
bb:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ef
	fe = *(*float64)(unsafe.Add(a, uint32(b)+160))
	bd = base.F64_sub(fe, K)
	de = 1
	if c < de {
		aj = bd
		goto r
	}
	df = 3
	dg = c & df
	if uint32(c+-1) < uint32(df) {
		di = de
		eh = bd
		goto bc
	}
	r = b + 192
	aT = 0
	eg = bd
bd:
	ff = *(*float64)(unsafe.Add(a, uint32(r+-24)))
	fg = *(*float64)(unsafe.Add(a, uint32(r+-16)))
	fh = *(*float64)(unsafe.Add(a, uint32(r+-8)))
	fi = *(*float64)(unsafe.Add(a, uint32(r)))
	be = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eg, ff), fg), fh), fi)
	dh = aT + 4
	if c&2147483644 != dh {
		r = r + 32
		aT = dh
		eg = be
		goto bd
	}
	if dg == 0 {
		aj = be
		goto r
	}
	di = aT + 5
	eh = be
bc:
	aU = b + 160 + di<<3
	dj = dg
	ei = eh
be:
	fj = *(*float64)(unsafe.Add(a, uint32(aU)))
	ej = base.F64_add(ei, fj)
	dk = dj + -1
	if dk != 0 {
		aU = aU + 8
		dj = dk
		ei = ej
		goto be
	}
	aj = ej
r:
	if j != 0 {
		goto bf
	}
	ek = aj
bg:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = ek
	goto e
as:
	if 0 <= c {
		goto bh
	}
	ai = float64(0)
s:
	if j != 0 {
		goto bi
	}
	ea = ai
bj:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ea
	goto e
au:
	a9 = float64(0)
	if c < 1 {
		J = a9
		goto h
	}
	if c&1 == 0 {
		aN = c
		goto bk
	}
	aM = b + 160 + c<<3
	cO = aM + -8
	dT = *(*float64)(unsafe.Add(a, uint32(cO)))
	dU = *(*float64)(unsafe.Add(a, uint32(aM)))
	dV = base.F64_add(dT, dU)
	*(*float64)(unsafe.Add(a, uint32(cO))) = dV
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(dU, base.F64_sub(dT, dV))
	aN = c + -1
bk:
	if c == 1 {
		J = a9
		goto h
	}
	o = aN<<3 + (b + 160) + -16
	cP = aN + 2
bl:
	dW = *(*float64)(unsafe.Add(a, uint32(o)))
	cQ = o + 8
	dX = *(*float64)(unsafe.Add(a, uint32(cQ)))
	cR = o + 16
	dY = *(*float64)(unsafe.Add(a, uint32(cR)))
	ba = base.F64_add(dX, dY)
	dZ = base.F64_add(dW, ba)
	*(*float64)(unsafe.Add(a, uint32(o))) = dZ
	*(*float64)(unsafe.Add(a, uint32(cR))) = base.F64_add(dY, base.F64_sub(dX, ba))
	*(*float64)(unsafe.Add(a, uint32(cQ))) = base.F64_add(ba, base.F64_sub(dW, dZ))
	cS = cP + -2
	if 2 < cS {
		o = o + -16
		cP = cS
		goto bl
	}
	if c == 1 {
		J = a9
		goto h
	}
	C = c<<3 + (b + 160) + -8
	cT = c + 1
bm:
	d0 = *(*float64)(unsafe.Add(a, uint32(C)))
	cU = C + 8
	d1 = *(*float64)(unsafe.Add(a, uint32(cU)))
	d2 = base.F64_add(d0, d1)
	*(*float64)(unsafe.Add(a, uint32(C))) = d2
	*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_add(d1, base.F64_sub(d0, d2))
	cV = cT + -1
	if 2 < uint32(cV) {
		C = C + -8
		cT = cV
		goto bm
	}
	aO = b + 160 + c<<3
	cW = c + 1
	d3 = float64(0)
bn:
	e2 = *(*float64)(unsafe.Add(a, uint32(aO)))
	d4 = base.F64_add(d3, e2)
	cX = cW + -1
	if 2 < uint32(cX) {
		aO = aO + -8
		cW = cX
		d3 = d4
		goto bn
	}
	J = d4
h:
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if j != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = d5
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = e3
	goto e
bh:
	cY = (c + 1) & 3
	if cY != 0 {
		goto bo
	}
	aQ = c
	bb = float64(0)
bp:
	if uint32(c) < 3 {
		ai = bb
		goto s
	}
	p = aQ<<3 + (b + 160) + -24
	c4 = aQ + 1
	d8 = bb
bq:
	e5 = *(*float64)(unsafe.Add(a, uint32(p+24)))
	e6 = *(*float64)(unsafe.Add(a, uint32(p+16)))
	e7 = *(*float64)(unsafe.Add(a, uint32(p+8)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)))
	d9 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d8, e5), e6), e7), e8)
	c5 = c4 + -4
	if c5 != 0 {
		p = p + -32
		c4 = c5
		d8 = d9
		goto bq
	}
	ai = d9
	goto s
bo:
	aP = b + 160 + c<<3
	cZ = c
	c0 = cY
	d6 = float64(0)
br:
	c1 = -1
	c2 = cZ + c1
	e4 = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, e4)
	c3 = c0 + c1
	if c3 != 0 {
		aP = aP + -8
		cZ = c2
		c0 = c3
		d6 = d7
		goto br
	}
	aQ = c2
	bb = d7
	goto bp
bi:
	ea = base.F64_neg(ai)
	goto bj
a9:
	c6 = (c + 1) & 3
	if c6 != 0 {
		goto bs
	}
	aS = c
	bc = float64(0)
bt:
	if uint32(c) < 3 {
		K = bc
		goto q
	}
	q = aS<<3 + (b + 160) + -24
	dc = aS + 1
	ed = bc
bu:
	fa = *(*float64)(unsafe.Add(a, uint32(q+24)))
	fb = *(*float64)(unsafe.Add(a, uint32(q+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(q+8)))
	fd = *(*float64)(unsafe.Add(a, uint32(q)))
	ee = base.F64_add(base.F64_add(base.F64_add(base.F64_add(ed, fa), fb), fc), fd)
	dd = dc + -4
	if dd != 0 {
		q = q + -32
		dc = dd
		ed = ee
		goto bu
	}
	K = ee
	goto q
bs:
	aR = b + 160 + c<<3
	c7 = c
	c8 = c6
	eb = float64(0)
bv:
	c9 = -1
	da = c7 + c9
	e9 = *(*float64)(unsafe.Add(a, uint32(aR)))
	ec = base.F64_add(eb, e9)
	db = c8 + c9
	if db != 0 {
		aR = aR + -8
		c7 = da
		c8 = db
		eb = ec
		goto bv
	}
	aS = da
	bc = ec
	goto bt
ba:
	ef = base.F64_neg(K)
	goto bb
bf:
	ek = base.F64_neg(aj)
	goto bg
}
