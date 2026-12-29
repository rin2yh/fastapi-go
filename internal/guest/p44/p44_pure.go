//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43"
	"unsafe"
)

func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cU, c, f, l, cV, cW, cX, n, cY, aG, aH, cZ, c0, c1, aI, c2 int32
	var c3, c4, g, aJ, c5, e, h, aK, c6, s, aL, c7, c8, c9, da, db int32
	var W, dc, dd, aM, de, t, aN, aO, df, dg, dh, X, di, u, aP, dj int32
	var aQ, dk, aR, dl, Y, dm, dn, do, aS, aT, aU, aV, dp, dq, dr, ds int32
	var dt, du, aW, v, i, dv, dw, dx, dy, aX, Z, aY, aZ, dz, a0, a1 int32
	var dA, a2, dB, dC, w, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aa int32
	var dN, dO, dP, dQ, dR, dS, ab, j, dT, a3, a4, dU, a5, dV, dW, a6 int32
	var a7, a8, ac, a9, ba, dX, dY, ad, bb, bc, bd, ae, x, dZ, be, af int32
	var bf, bg, d0, bh, bi, d1, bj, d2, d3, y, z, d4, bk, ag, bl, bm int32
	var d5, bn, bo, d6, bp, d7, d8, A, B, bq, br, bs, ah, bt, ai, d9 int32
	var ea, eb, ec, C, ed, aj, bu, bv, ee, bw, ef, bx, by, eg, bz, ak int32
	var eh, ei, o, ej, ek, D, bA, bB, bC, al, bD, am, el, em, en, eo int32
	var E, ep, an, bE, bF, eq, bG, er, bH, bI, es, bJ, ao, et, eu, p int32
	var ev, ew, F, bK, bL, bM, ap, bN, aq, ex, ey, ez, eA, G, eB, ar int32
	var bO, bP, eC, bQ, eD, bR, bS, eE, bT, as, eF, eG, q, eH, eI, at int32
	var H, bU, bV, bW, au, bX, av, eJ, eK, eL, eM, I, eN, aw, bY, bZ int32
	var eO, b0, eP, b1, b2, eQ, b3, ax, eR, eS, r, eT, eU, b4, eV, b5 int32
	var eW, eX, eY, eZ, e0, k, b6, e1, e2, b7, e3, e4, e5, e6, b8, ay int32
	var b9, ca, e7, cb, cc, e8, cd, e9, fa, J, fb, fc, fd, fe, K, ff int32
	var ce, az, cf, cg, fg, ch, ci, fh, cj, fi, fj, L, N, ck, fk, aA int32
	var cl, fl, fm, fn, cm, cn, fo, aB, co, fp, fq, O, fr, cp, aC, cq int32
	var cr, fs, cs, ct, ft, cu, fu, fv, P, Q, fw, cv, aD, cw, cx, fx int32
	var cy, cz, fy, cA, fz, fA, R, cB, fB, fC, cC, fD, cD, fE, fF, cE int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, cF, fP, cG, fQ, cH, fR, S int32
	var fS, cI, aE, cJ, cK, fT, cL, cM, fU, cN, fV, fW, T, U, fX, cO int32
	var aF, cP, cQ, fY, cR, cS, fZ, cT, f0, f1, V, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, b, d int32
	_, _, _, _, _, _, _, _ = cX, c1, c4, da, de, dh, do, dt
	cU = m.G0
	c = cU - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if f <= l {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = Fn4103(m, cW, 16946347, c)
	a = m.M
	d = cV
b:
	m.G0 = c + 80
	return d
X:
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if -1 < f {
		goto z
	}
	if l == f {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aH = cY
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = Fn4103(m, c0, 16946279, c+64)
	a = m.M
	d = cZ
	goto b
A:
	if l != f {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if n <= aI {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = Fn4103(m, c3, 16930043, c+16)
	a = m.M
	d = c2
	goto b
z:
	if -1 < n {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if n == aG {
		goto A
	}
	aH = aG
	goto Y
B:
	g = 0
	aJ = 16886299
	c5 = m.G0
	e = c5 - 112
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(aK) <= uint32(e) {
		W = g
		goto C
	}
	if uint32(e) < uint32(aK+-16384) {
		W = g
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(e) < uint32(c6) {
		goto Z
	}
	s = h + 44
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ
	c8 = base.I32_div_s(c7-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	da = Fn4108(m, h, c9, 16857192, e+16)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = db + -1
aa:
	W = base.B2i32(aL == 0)
C:
	m.G0 = e + 112
	if W != 0 {
		d = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 28 < uint32(t) {
		goto D
	}
	aN = int32(1) << (uint(t) % 32)
	if aN&436207616 != 0 {
		goto E
	}
	if aN&25165824 == 0 {
		goto ab
	}
	aT = 12
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	if aU == l1 {
		goto ad
	}
	aV = 2
	dp = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(aV)%32))+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(aV)%32))+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dq
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = Fn4103(m, ds, 16955233, c+48)
	a = m.M
	d = dr
	goto b
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	dd = base.I32_div_s(dc-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	aM = e + 32
	de = Fn12657(m, aM, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	v = 1
	switch aW + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto al
	case 8:
		goto am
	case 9:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	case 12:
		goto aq
	case 13:
		goto ar
	case 14:
		goto as
	case 15:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	case 18:
		goto aw
	case 19:
		goto ax
	case 20:
		goto ay
	case 21:
		goto az
	case 22:
		goto aA
	case 23:
		goto aB
	case 24:
		goto aC
	case 25:
		b = v
		goto a
	case 26:
		goto aD
	case 27:
		goto aE
	case 28:
		goto aF
	default:
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f9, 16887159)
	a = m.M
	b = f8
a:
	d = b
	goto b
E:
	aT = 8
	goto ac
aG:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	di = m.G0
	u = di - 16
	m.G0 = u
	aP = 16920033
	dj = Fn3172(m, X, aP)
	a = m.M
	if dj != 0 {
		Y = aP
		goto g
	}
	aQ = 16909273
	dk = Fn3172(m, X, aQ)
	a = m.M
	if dk != 0 {
		Y = aQ
		goto g
	}
	aR = 16915469
	dl = Fn3172(m, X, aR)
	a = m.M
	if dl != 0 {
		Y = aR
		goto g
	}
	aS = 1
aH:
	m.G0 = u + 16
	if aS == 0 {
		d = g
		goto b
	}
	goto E
D:
	if l1 == 1 {
		aW = t
		goto F
	}
	if l1 == 3 {
		goto aI
	}
	aO = 16916129
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = Fn4103(m, dg, 16787223, c+32)
	a = m.M
	d = df
	goto b
ab:
	if t == 26 {
		goto aG
	}
	goto D
aI:
	aO = 16894074
	goto aJ
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	do = Fn4103(m, dn, 16794648, u)
	a = m.M
	aS = dm
	goto aH
ad:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = du
	goto F
af:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == 26 {
		goto aK
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, f5, 16922690)
	a = m.M
	d = f4
	goto b
aE:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U != 0 {
		goto aL
	}
	V = 1
h:
	b = V
	goto a
aD:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S != 0 {
		goto aM
	}
	T = 1
i:
	b = T
	goto a
aF:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cF == 0 {
		goto G
	}
	fP = Fn3611(m, cF, 1)
	a = m.M
	if fP != 0 {
		goto G
	}
	b = 0
	goto a
aC:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fO = Fn3611(m, fN, l1)
	a = m.M
	b = fO
	goto a
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fK = Fn3611(m, fJ, 1)
	a = m.M
	if fK != 0 {
		goto aN
	}
	b = 0
	goto a
aA:
	fH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fI = Fn3611(m, fH, 1)
	a = m.M
	b = fI
	goto a
aw:
	cD = 1
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fF = Fn3611(m, fE, cD)
	a = m.M
	if fF == 0 {
		d = g
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cE == 0 {
		b = cD
		goto a
	}
	fG = Fn3611(m, cE, 1)
	a = m.M
	b = fG
	goto a
av:
	cB = 1
	fB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fC = Fn3611(m, fB, cB)
	a = m.M
	if fC == 0 {
		d = g
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cC == 0 {
		b = cB
		goto a
	}
	fD = Fn3611(m, cC, 1)
	a = m.M
	b = fD
	goto a
ay:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 0 {
		goto aO
	}
	R = 1
j:
	b = R
	goto a
ax:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O != 0 {
		goto aP
	}
	P = 1
k:
	b = P
	goto a
az:
	fp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fq = Fn3621(m, fp)
	a = m.M
	if fq != 0 {
		b = v
		goto a
	}
	d = g
	goto b
au:
	fd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fe = Fn3611(m, fd, 1)
	a = m.M
	if fe != 0 {
		goto aQ
	}
	b = 0
	goto a
at:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == 0 {
		goto aR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b6 != 0 {
		goto aS
	}
aR:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, e2, 16809802)
	a = m.M
	d = e1
	goto b
aq:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e0 = Fn3611(m, eZ, 1)
	a = m.M
	b = e0
	goto a
as:
	eX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eY = Fn3611(m, eX, 1)
	a = m.M
	b = eY
	goto a
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b5 == 0 {
		b = v
		goto a
	}
	eW = Fn3611(m, b5, 1)
	a = m.M
	b = eW
	goto a
ao:
	at = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bU = 16809769
	if H == at {
		ax = bU
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if bV == 0 {
		ax = bU
		goto l
	}
	bW = 1
	if bV < bW {
		b3 = bW
		goto H
	}
	au = 0
aT:
	bX = 2
	av = *(*int32)(unsafe.Add(a, uint32(H+8+au<<(uint(bX)%32))))
	eJ = *(*int32)(unsafe.Add(a, uint32(av)))
	eK = Fn3611(m, eJ, bX)
	a = m.M
	if eK != 0 {
		goto aU
	}
	r = 0
c:
	if r == 0 {
		b = at
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eU = Fn3611(m, eT, 1)
	a = m.M
	if eU == 0 {
		b = at
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b4 == 0 {
		b = 1
		goto a
	}
	eV = Fn3611(m, b4, 1)
	a = m.M
	b = eV
	goto a
ap:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bK = 16809769
	if F == 0 {
		as = bK
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if bL == 0 {
		as = bK
		goto m
	}
	bM = 1
	if bL < bM {
		bT = bM
		goto I
	}
	ap = 0
aV:
	bN = 2
	aq = *(*int32)(unsafe.Add(a, uint32(F+8+ap<<(uint(bN)%32))))
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	ey = Fn3611(m, ex, bN)
	a = m.M
	if ey != 0 {
		goto aW
	}
	q = 0
d:
	if q != 0 {
		goto aX
	}
	b = 0
	goto a
an:
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = 16809769
	if D == 0 {
		ao = bA
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if bB == 0 {
		ao = bA
		goto n
	}
	bC = 1
	if bB < bC {
		bJ = bC
		goto J
	}
	al = 0
aY:
	bD = 2
	am = *(*int32)(unsafe.Add(a, uint32(D+8+al<<(uint(bD)%32))))
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	em = Fn3611(m, el, bD)
	a = m.M
	if em != 0 {
		goto aZ
	}
	p = 0
e:
	if p != 0 {
		goto a0
	}
	b = 0
	goto a
am:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = 16809769
	if B == 0 {
		ak = bq
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if br == 0 {
		ak = bq
		goto o
	}
	bs = 1
	if br < bs {
		bz = bs
		goto K
	}
	ah = 0
a1:
	bt = 2
	ai = *(*int32)(unsafe.Add(a, uint32(B+8+ah<<(uint(bt)%32))))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ea = Fn3611(m, d9, bt)
	a = m.M
	if ea != 0 {
		goto a2
	}
	o = 0
f:
	if o != 0 {
		goto a3
	}
	b = 0
	goto a
al:
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z != 0 {
		goto a4
	}
	A = 1
p:
	b = A
	goto a
ak:
	ab = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == ab {
		a3 = ab
		goto a5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = dT
a5:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a4 == 0 {
		a5 = ab
		goto a6
	}
	dU = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = dU
a6:
	if a3 == a5 {
		goto a7
	}
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dW, 16839901)
	a = m.M
	d = dV
	goto b
aj:
	aa = 0
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dO = Fn3611(m, dN, 1)
	a = m.M
	if dO == aa {
		b = aa
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dQ = Fn3611(m, dP, 1)
	a = m.M
	if dQ == 0 {
		b = aa
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dS = Fn3611(m, dR, 1)
	a = m.M
	b = dS
	goto a
ai:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dK = Fn3613(m, dJ)
	a = m.M
	if dK != 0 {
		goto a8
	}
	b = 0
	goto a
ah:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dI = Fn3611(m, dH, 1)
	a = m.M
	b = dI
	goto a
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dE = Fn3611(m, dD, 1)
	a = m.M
	if dE != 0 {
		goto a9
	}
	b = 0
	goto a
ae:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto ba
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < dv {
		goto bb
	}
ba:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dx, 16840887)
	a = m.M
	d = dw
	goto b
bb:
	if i != 0 {
		goto bc
	}
	w = 1
q:
	b = w
	goto a
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = 1
	if dy < aX {
		a2 = aX
		goto L
	}
	Z = i + 8
	aY = 0
bd:
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aZ == 0 {
		goto be
	}
	dz = Fn3611(m, aZ, 1)
	a = m.M
	if dz == 0 {
		goto bf
	}
	a0 = 1
	a1 = aY + a0
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if dA <= a1 {
		a2 = a0
		goto L
	}
	Z = Z + 4
	aY = a1
	goto bd
be:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dC, 16788172)
	a = m.M
	w = dB
	goto q
L:
	w = a2
	goto q
bf:
	w = 0
	goto q
a9:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dG = Fn3611(m, dF, 1)
	a = m.M
	b = dG
	goto a
a8:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = Fn3611(m, dL, 1)
	a = m.M
	b = dM
	goto a
a7:
	if j != 0 {
		goto bg
	}
	ae = 1
M:
	if ae == 0 {
		b = 0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x != 0 {
		goto bh
	}
	y = 1
r:
	b = y
	goto a
bg:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = 1
	if a6 < a7 {
		bd = a7
		goto N
	}
	a8 = 0
	ac = j + 8
	a9 = a6
bi:
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ba == 0 {
		ad = a9
		goto O
	}
	dX = Fn3611(m, ba, 1)
	a = m.M
	if dX != 0 {
		goto bj
	}
	ae = 0
	goto M
N:
	ae = bd
	goto M
bk:
	bd = bb
	goto N
O:
	bb = 1
	bc = a8 + bb
	if bc < ad {
		a8 = bc
		ac = ac + 4
		a9 = ad
		goto bi
	}
	goto bk
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = dY
	goto O
bh:
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	be = 1
	if dZ < be {
		bj = be
		goto P
	}
	af = x + 8
	bf = 0
bl:
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	if bg == 0 {
		goto bm
	}
	d0 = Fn3611(m, bg, 1)
	a = m.M
	if d0 == 0 {
		goto bn
	}
	bh = 1
	bi = bf + bh
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d1 <= bi {
		bj = bh
		goto P
	}
	af = af + 4
	bf = bi
	goto bl
bm:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, d3, 16788172)
	a = m.M
	y = d2
	goto r
P:
	y = bj
	goto r
bn:
	y = 0
	goto r
a4:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = 1
	if d4 < bk {
		bp = bk
		goto Q
	}
	ag = z + 8
	bl = 0
bo:
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bm == 0 {
		goto bp
	}
	d5 = Fn3611(m, bm, 1)
	a = m.M
	if d5 == 0 {
		goto bq
	}
	bn = 1
	bo = bl + bn
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d6 <= bo {
		bp = bn
		goto Q
	}
	ag = ag + 4
	bl = bo
	goto bo
bp:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, d8, 16788172)
	a = m.M
	A = d7
	goto p
Q:
	A = bp
	goto p
bq:
	A = 0
	goto p
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ek = Fn3611(m, ej, 1)
	a = m.M
	b = ek
	goto a
o:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ei, ak)
	a = m.M
	o = eh
	goto f
K:
	o = bz
	goto f
br:
	bz = bx
	goto K
a2:
	eb = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	ec = Fn3611(m, eb, 1)
	a = m.M
	if ec == 0 {
		o = 0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if C == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if ed < 1 {
		goto s
	}
	aj = C + 8
	bu = 0
bs:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bv != 0 {
		goto bt
	}
	ak = 16788172
	goto o
s:
	bx = 1
	by = ah + bx
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if by < eg {
		ah = by
		goto a1
	}
	goto br
bu:
	o = 0
	goto f
bt:
	ee = Fn3611(m, bv, 1)
	a = m.M
	if ee == 0 {
		goto bu
	}
	bw = bu + 1
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if ef <= bw {
		goto s
	}
	aj = aj + 4
	bu = bw
	goto bs
a0:
	ev = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ew = Fn3611(m, ev, 1)
	a = m.M
	b = ew
	goto a
n:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, eu, ao)
	a = m.M
	p = et
	goto e
J:
	p = bJ
	goto e
bv:
	bJ = bH
	goto J
aZ:
	en = *(*int32)(unsafe.Add(a, uint32(am+4)))
	eo = Fn3611(m, en, 1)
	a = m.M
	if eo == 0 {
		p = 0
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if E == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	if ep < 1 {
		goto t
	}
	an = E + 8
	bE = 0
bw:
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if bF != 0 {
		goto bx
	}
	ao = 16788172
	goto n
t:
	bH = 1
	bI = al + bH
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI < es {
		al = bI
		goto aY
	}
	goto bv
by:
	p = 0
	goto e
bx:
	eq = Fn3611(m, bF, 1)
	a = m.M
	if eq == 0 {
		goto by
	}
	bG = bE + 1
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if er <= bG {
		goto t
	}
	an = an + 4
	bE = bG
	goto bw
aX:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eI = Fn3611(m, eH, 1)
	a = m.M
	b = eI
	goto a
m:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, eG, as)
	a = m.M
	q = eF
	goto d
I:
	q = bT
	goto d
bz:
	bT = bR
	goto I
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	eA = Fn3611(m, ez, 1)
	a = m.M
	if eA == 0 {
		q = 0
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if G == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if eB < 1 {
		goto u
	}
	ar = G + 8
	bO = 0
bA:
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bP != 0 {
		goto bB
	}
	as = 16788172
	goto m
u:
	bR = 1
	bS = ap + bR
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	if bS < eE {
		ap = bS
		goto aV
	}
	goto bz
bC:
	q = 0
	goto d
bB:
	eC = Fn3611(m, bP, 1)
	a = m.M
	if eC == 0 {
		goto bC
	}
	bQ = bO + 1
	eD = *(*int32)(unsafe.Add(a, uint32(G)))
	if eD <= bQ {
		goto u
	}
	ar = ar + 4
	bO = bQ
	goto bA
l:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, eS, ax)
	a = m.M
	r = eR
	goto c
H:
	r = b3
	goto c
bD:
	b3 = b1
	goto H
aU:
	eL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	eM = Fn3611(m, eL, 1)
	a = m.M
	if eM == 0 {
		r = 0
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if I == 0 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if eN < 1 {
		goto v
	}
	aw = I + 8
	bY = 0
bE:
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bZ != 0 {
		goto bF
	}
	ax = 16788172
	goto l
v:
	b1 = 1
	b2 = au + b1
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if b2 < eQ {
		au = b2
		goto aT
	}
	goto bD
bG:
	r = 0
	goto c
bF:
	eO = Fn3611(m, bZ, 1)
	a = m.M
	if eO == 0 {
		goto bG
	}
	b0 = bY + 1
	eP = *(*int32)(unsafe.Add(a, uint32(I)))
	if eP <= b0 {
		goto v
	}
	aw = aw + 4
	bY = b0
	goto bE
aS:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b7 == 0 {
		goto bH
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b6 == e3 {
		goto bI
	}
bH:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, e5, 16846251)
	a = m.M
	d = e4
	goto b
bI:
	if k != 0 {
		goto bJ
	}
	J = 1
w:
	if J == 0 {
		b = 0
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fc = Fn3611(m, fb, 1)
	a = m.M
	b = fc
	goto a
bJ:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = 1
	if e6 < b8 {
		cd = b8
		goto R
	}
	ay = k + 8
	b9 = 0
bK:
	ca = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ca == 0 {
		goto bL
	}
	e7 = Fn3611(m, ca, 1)
	a = m.M
	if e7 == 0 {
		goto bM
	}
	cb = 1
	cc = b9 + cb
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e8 <= cc {
		cd = cb
		goto R
	}
	ay = ay + 4
	b9 = cc
	goto bK
bL:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fa, 16788172)
	a = m.M
	J = e9
	goto w
R:
	J = cd
	goto w
bM:
	J = 0
	goto w
aQ:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K != 0 {
		goto bN
	}
	L = 1
x:
	if L == 0 {
		b = 0
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != 0 {
		goto bO
	}
	co = 1
bP:
	b = co
	goto a
bN:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	ce = 1
	if ff < ce {
		cj = ce
		goto S
	}
	az = K + 8
	cf = 0
bQ:
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if cg == 0 {
		goto bR
	}
	fg = Fn3611(m, cg, 1)
	a = m.M
	if fg == 0 {
		goto bS
	}
	ch = 1
	ci = cf + ch
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if fh <= ci {
		cj = ch
		goto S
	}
	az = az + 4
	cf = ci
	goto bQ
bR:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fj, 16788172)
	a = m.M
	L = fi
	goto x
S:
	L = cj
	goto x
bS:
	L = 0
	goto x
bO:
	ck = 1
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if fk < ck {
		aB = ck
		goto y
	}
	aA = N + 8
	cl = 0
bT:
	fl = *(*int32)(unsafe.Add(a, uint32(aA)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+4)))
	fn = Fn3611(m, fm, 1)
	a = m.M
	if fn == 0 {
		goto bU
	}
	cm = 1
	cn = cl + cm
	fo = *(*int32)(unsafe.Add(a, uint32(N)))
	if fo <= cn {
		aB = cm
		goto y
	}
	aA = aA + 4
	cl = cn
	goto bT
y:
	co = aB
	goto bP
bU:
	aB = 0
	goto y
aP:
	fr = *(*int32)(unsafe.Add(a, uint32(O)))
	cp = 1
	if fr < cp {
		cu = cp
		goto T
	}
	aC = O + 8
	cq = 0
bV:
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cr == 0 {
		goto bW
	}
	fs = Fn3611(m, cr, 1)
	a = m.M
	if fs == 0 {
		goto bX
	}
	cs = 1
	ct = cq + cs
	ft = *(*int32)(unsafe.Add(a, uint32(O)))
	if ft <= ct {
		cu = cs
		goto T
	}
	aC = aC + 4
	cq = ct
	goto bV
bW:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fv, 16788172)
	a = m.M
	P = fu
	goto k
T:
	P = cu
	goto k
bX:
	P = 0
	goto k
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	cv = 1
	if fw < cv {
		cA = cv
		goto U
	}
	aD = Q + 8
	cw = 0
bY:
	cx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cx == 0 {
		goto bZ
	}
	fx = Fn3611(m, cx, 1)
	a = m.M
	if fx == 0 {
		goto b0
	}
	cy = 1
	cz = cw + cy
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fy <= cz {
		cA = cy
		goto U
	}
	aD = aD + 4
	cw = cz
	goto bY
bZ:
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fA, 16788172)
	a = m.M
	R = fz
	goto j
U:
	R = cA
	goto j
b0:
	R = 0
	goto j
aN:
	fL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fM = Fn3611(m, fL, 1)
	a = m.M
	b = fM
	goto a
G:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cG == 0 {
		goto b1
	}
	fQ = Fn3611(m, cG, 1)
	a = m.M
	if fQ == 0 {
		b = 0
		goto a
	}
b1:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cH == 0 {
		b = v
		goto a
	}
	fR = Fn3611(m, cH, 1)
	a = m.M
	b = fR
	goto a
aM:
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	cI = 1
	if fS < cI {
		cN = cI
		goto V
	}
	aE = S + 8
	cJ = 0
b2:
	cK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cK == 0 {
		goto b3
	}
	fT = Fn3611(m, cK, l1)
	a = m.M
	if fT == 0 {
		goto b4
	}
	cL = 1
	cM = cJ + cL
	fU = *(*int32)(unsafe.Add(a, uint32(S)))
	if fU <= cM {
		cN = cL
		goto V
	}
	aE = aE + 4
	cJ = cM
	goto b2
b3:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fW, 16788172)
	a = m.M
	T = fV
	goto i
V:
	T = cN
	goto i
b4:
	T = 0
	goto i
aL:
	fX = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = 1
	if fX < cO {
		cT = cO
		goto W
	}
	aF = U + 8
	cP = 0
b5:
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cQ == 0 {
		goto b6
	}
	fY = Fn3611(m, cQ, l1)
	a = m.M
	if fY == 0 {
		goto b7
	}
	cR = 1
	cS = cP + cR
	fZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if fZ <= cS {
		cT = cR
		goto W
	}
	aF = aF + 4
	cP = cS
	goto b5
b6:
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, f1, 16788172)
	a = m.M
	V = f0
	goto h
W:
	V = cT
	goto h
b7:
	V = 0
	goto h
aK:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f7 = Fn3611(m, f6, 1)
	a = m.M
	b = f7
	goto a
}
func Fn3613(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, y, aP, b, P, Q, R, C, S, e, f, s, aQ, aR, aS, t int32
	var aT, T, U, aU, aV, aW, V, aX, aY, aZ, W, a0, a1, D, X, Y int32
	var g, z, a2, c, Z, aa, ab, E, ac, h, i, u, a3, a4, a5, v int32
	var a6, ad, ae, a7, a8, a9, af, ba, bb, bc, ag, bd, be, F, ah, ai int32
	var j, aj, ak, bf, A, bg, d, al, am, an, G, ao, k, l, w, bh int32
	var bi, bj, x, bk, ap, aq, bl, bm, bn, ar, bo, bp, bq, as, br, bs int32
	var H, at, au, n, av, aw, bt, I, p, bu, ax, ay, bv, az, aA, bw int32
	var aB, J, B, bx, aC, aD, by, aE, bz, K, aF, aG, bA, aH, bB, bC int32
	var q, aI, aJ, L, aK, aL, aM, bD, bE, N, aN, aO, o, O, bF, bG int32
	_, _, _, _, _, _, _, _, _ = aS, aW, aZ, a5, a9, bc, bj, bn, bq
	r = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = m.G0
	b = aP - 48
	m.G0 = b
	if y != 0 {
		goto v
	}
	g = 1
b:
	m.G0 = b + 48
	if g == 0 {
		o = r
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	if z != 0 {
		goto w
	}
	j = 1
c:
	m.G0 = c + 48
	if j == 0 {
		o = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if ak == 0 {
		goto f
	}
	bf = Fn3611(m, ak, 1)
	a = m.M
	if bf == 0 {
		o = r
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bg = m.G0
	d = bg - 48
	m.G0 = d
	if A != 0 {
		goto x
	}
	n = 1
d:
	m.G0 = d + 48
	if n == 0 {
		o = r
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if av == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if aw == 0 {
		goto g
	}
	bt = Fn3611(m, aw, 1)
	a = m.M
	if bt == 0 {
		o = r
		goto a
	}
g:
	I = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p == I {
		ax = I
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = bu
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
		az = I
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bv
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aA != 0 {
		goto A
	}
	aB = 0
B:
	if ax <= aB+az {
		goto C
	}
	O = 16806267
h:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bG, O)
	a = m.M
	return bF
a:
	return o
v:
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < P {
		g = P
		goto b
	}
	R = Q
	C = y + 8
	S = 0
D:
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	s = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if f <= s {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn4103(m, aR, 16946347, b)
	a = m.M
	g = aQ
	goto b
F:
	g = X
	goto b
E:
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if -1 < f {
		goto i
	}
	if s == f {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+24)))
	U = aT
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = Fn4103(m, aV, 16946279, b+32)
	a = m.M
	g = aU
	goto b
j:
	if s != f {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if t <= V {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = Fn4103(m, aY, 16930043, b+16)
	a = m.M
	g = aX
	goto b
i:
	if -1 < t {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if t == T {
		goto j
	}
	U = T
	goto G
k:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W == 0 {
		D = R
		goto l
	}
	a0 = Fn3611(m, W, 1)
	a = m.M
	if a0 != 0 {
		goto H
	}
	g = 0
	goto b
l:
	X = 1
	Y = S + X
	if Y < D {
		R = D
		C = C + 4
		S = Y
		goto D
	}
	goto F
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	D = a1
	goto l
w:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if aa < Z {
		j = Z
		goto c
	}
	ab = aa
	E = z + 8
	ac = 0
I:
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	i = *(*int32)(unsafe.Add(a, uint32(h+12)))
	u = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if i <= u {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = Fn4103(m, a4, 16946347, c)
	a = m.M
	j = a3
	goto c
K:
	j = ah
	goto c
J:
	v = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if -1 < i {
		goto m
	}
	if u == i {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ae = a6
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = Fn4103(m, a8, 16946279, c+32)
	a = m.M
	j = a7
	goto c
n:
	if u != i {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if v <= af {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = Fn4103(m, bb, 16930043, c+16)
	a = m.M
	j = ba
	goto c
m:
	if -1 < v {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if v == ad {
		goto n
	}
	ae = ad
	goto L
o:
	ag = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ag == 0 {
		F = ab
		goto p
	}
	bd = Fn3611(m, ag, 1)
	a = m.M
	if bd != 0 {
		goto M
	}
	j = 0
	goto c
p:
	ah = 1
	ai = ac + ah
	if ai < F {
		ab = F
		E = E + 4
		ac = ai
		goto I
	}
	goto K
M:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	F = be
	goto p
x:
	al = 1
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if am < al {
		n = al
		goto d
	}
	an = am
	G = A + 8
	ao = 0
N:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	l = *(*int32)(unsafe.Add(a, uint32(k+12)))
	w = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if l <= w {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = Fn4103(m, bi, 16946347, d)
	a = m.M
	n = bh
	goto d
P:
	n = at
	goto d
O:
	x = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if -1 < l {
		goto q
	}
	if w == l {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aq = bk
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = Fn4103(m, bm, 16946279, d+32)
	a = m.M
	n = bl
	goto d
r:
	if w != l {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if x <= ar {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn4103(m, bp, 16930043, d+16)
	a = m.M
	n = bo
	goto d
q:
	if -1 < x {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if x == ap {
		goto r
	}
	aq = ap
	goto Q
s:
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if as == 0 {
		H = an
		goto t
	}
	br = Fn3611(m, as, 1)
	a = m.M
	if br != 0 {
		goto R
	}
	n = 0
	goto d
t:
	at = 1
	au = ao + at
	if au < H {
		an = H
		G = G + 4
		ao = au
		goto N
	}
	goto P
R:
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	H = bs
	goto t
A:
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bw
	goto B
C:
	J = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B == J {
		aC = J
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = bx
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD == 0 {
		aE = J
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = by
T:
	if aC != aE {
		O = 16806202
		goto h
	}
	if p == 0 {
		q = B
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz < 1 {
		q = B
		goto e
	}
	K = p + 8
	aF = 0
U:
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if aG != 0 {
		goto V
	}
	O = 16788172
	goto h
e:
	if q != 0 {
		goto W
	}
	return 1
X:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	q = bC
	goto e
Y:
	return 0
V:
	bA = Fn3611(m, aG, 1)
	a = m.M
	if bA == 0 {
		goto Y
	}
	aH = aF + 1
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB <= aH {
		goto X
	}
	K = K + 4
	aF = aH
	goto U
W:
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ < aI {
		o = aI
		goto a
	}
	L = q + 8
	aK = 0
	aL = aJ
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if aM == 0 {
		N = aL
		goto u
	}
	bD = Fn3611(m, aM, 1)
	a = m.M
	if bD != 0 {
		goto aa
	}
	return 0
ab:
	o = aN
	goto a
u:
	aN = 1
	aO = aK + aN
	if aO < N {
		L = L + 4
		aK = aO
		aL = N
		goto Z
	}
	goto ab
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bE
	goto u
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, d, i, j, t, k, l, u, n, o, e, p, q, v int32
	var w, f, r, s, b, x, y int32
	if l0 == 0 {
		return 1
	}
	g = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto c
	}
	h = 1
	if c < h {
		b = h
		goto a
	}
	d = g
	i = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto e
	}
	t = Fn3611(m, j, l1)
	a = m.M
	if t == 0 {
		goto f
	}
	k = 1
	l = i + k
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= l {
		b = k
		goto a
	}
	d = d + 4
	i = l
	goto d
e:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, y, 16788172)
	a = m.M
	return x
a:
	return b
c:
	n = 1
	if c < n {
		b = n
		goto a
	}
	o = 0
	e = g
	p = c
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		f = p
		goto b
	}
	v = Fn3611(m, q, l1)
	a = m.M
	if v != 0 {
		goto h
	}
	return 0
f:
	return 0
i:
	b = r
	goto a
b:
	r = 1
	s = o + r
	if s < f {
		o = s
		e = e + 4
		p = f
		goto g
	}
	goto i
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = w
	goto b
}
func Fn3619(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, c, j, d, r, s, t, u, b, v, e, k, l, w int32
	var n, x, o, p, y, q, f, z, A int32
	g = 16809769
	if l0 == 0 {
		f = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		f = g
		goto a
	}
	i = 1
	if h < i {
		q = i
		goto c
	}
	c = 0
e:
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0+8+c<<(uint(j)%32))))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = Fn3611(m, r, j)
	a = m.M
	if s != 0 {
		goto f
	}
	return 0
a:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, A, f)
	a = m.M
	return z
c:
	return q
g:
	q = o
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = Fn3611(m, t, 1)
	a = m.M
	if u == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v < 1 {
		goto b
	}
	e = b + 8
	k = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto i
	}
	f = 16788172
	goto a
b:
	o = 1
	p = c + o
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < y {
		c = p
		goto e
	}
	goto g
d:
	return 0
i:
	w = Fn3611(m, l, 1)
	a = m.M
	if w == 0 {
		goto d
	}
	n = k + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x <= n {
		goto b
	}
	e = e + 4
	k = n
	goto h
	goto d
}
func Fn3620(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, i, j, k, f, g, l, c int32
	if l0 == 0 {
		return 1
	}
	d = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < d {
		c = d
		goto a
	}
	b = l0 + 8
	e = 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	k = Fn3611(m, j, 1)
	a = m.M
	if k == 0 {
		goto c
	}
	f = 1
	g = e + f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l <= g {
		c = f
		goto a
	}
	b = b + 4
	e = g
	goto b
a:
	return c
c:
	c = 0
	goto a
}
func Fn3623(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, j, k, l, h, n, c, d, f, v, w, x, g, y, o int32
	var p, z, A, B, q, C, D, E, r, F, G, i, s, t, e int32
	_, _, _ = x, B, E
	u = m.G0
	b = u - 48
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	e = 1
a:
	m.G0 = b + 48
	return e
f:
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k < j {
		e = j
		goto a
	}
	l = k
	h = l0 + 8
	n = 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if d <= f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn4103(m, w, 16946347, b)
	a = m.M
	e = v
	goto a
i:
	e = s
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if -1 < d {
		goto b
	}
	if f == d {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = y
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn4103(m, A, 16946279, b+32)
	a = m.M
	e = z
	goto a
c:
	if f != d {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if g <= q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn4103(m, D, 16930043, b+16)
	a = m.M
	e = C
	goto a
b:
	if -1 < g {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if g == o {
		goto c
	}
	p = o
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == 0 {
		i = l
		goto e
	}
	F = Fn3611(m, r, 1)
	a = m.M
	if F != 0 {
		goto k
	}
	e = 0
	goto a
e:
	s = 1
	t = n + s
	if t < i {
		l = i
		h = h + 4
		n = t
		goto g
	}
	goto i
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = G
	goto e
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aB, cq, d, f, aC, cr, i, aD, cs, ct, cu, cv, cw, K, cx int32
	var cy, aE, cz, cA, j, aF, aG, L, aH, aI, cB, cC, N, aJ, cD, cE int32
	var cF, cG, cH, h, aK, cI, cJ, aL, cK, aM, aN, cL, cM, k, aO, aP int32
	var O, cN, cO, aQ, cP, g, aR, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, l, aS, P, aT, aU, aV, c2, c3, Q, aW, n, aX, aY int32
	var R, aZ, a0, c4, c5, S, a1, o, a2, a3, T, a4, a5, c6, c7, U int32
	var a6, c8, c9, a7, V, p, a8, da, a9, q, W, db, dc, dd, de, r int32
	var ba, bb, X, bc, bd, df, dg, Y, be, dh, di, bf, Z, s, bg, dj int32
	var bh, t, aa, dk, dl, dm, dn, u, bi, bj, ab, bk, bl, do, dp, ac int32
	var bm, dq, dr, bn, ds, ad, v, bo, dt, bp, w, ae, du, dv, dw, dx int32
	var x, bq, br, af, bs, bt, dy, dz, ag, bu, dA, dB, bv, ah, y, bw int32
	var dC, bx, z, ai, dD, dE, dF, dG, A, by, bz, aj, bA, bB, dH, dI int32
	var ak, bC, dJ, dK, bD, dL, dM, dN, dO, dP, B, bE, bF, al, bG, bH int32
	var dQ, dR, am, bI, dS, dT, C, bJ, an, bK, bL, bM, dU, dV, ao, bN int32
	var D, bO, bP, ap, bQ, bR, dW, dX, dY, aq, bS, dZ, d0, bT, d1, d2 int32
	var d3, bU, d4, E, bV, bW, ar, bX, bY, d5, d6, as, bZ, F, b0, b1 int32
	var at, b2, b3, d7, d8, au, b4, d9, ea, eb, ec, ed, ee, ef, eg, b5 int32
	var eh, b6, ei, b7, ej, G, b8, b9, av, ca, cb, ek, el, aw, cc, H int32
	var cd, ce, ax, cf, cg, em, en, ay, ch, eo, ep, I, ci, az, cj, eq int32
	var ck, er, cl, es, aA, et, e, eu, ev, ew, ex, cm, cn, co, J, cp int32
	var ey, ez, b int32
	_, _ = cv, cz
	c = 0
	aB = 16886299
	cq = m.G0
	d = cq - 112
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(aC) <= uint32(d) {
		K = c
		goto l
	}
	if uint32(d) < uint32(aC+-16384) {
		K = c
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(d) < uint32(cr) {
		goto D
	}
	i = f + 44
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	ct = base.I32_div_s(cs-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	cv = Fn4108(m, f, cu, 16857192, d+16)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cw + -1
E:
	K = base.B2i32(aD == 0)
l:
	m.G0 = d + 112
	if K != 0 {
		b = c
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch cA + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 13:
		goto S
	case 14:
		goto T
	case 15:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	case 18:
		goto X
	case 19:
		goto Y
	case 20:
		goto Z
	default:
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	case 27:
		goto af
	case 28:
		goto ag
	}
a:
	b = 1
b:
	return b
D:
	cx = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	cy = base.I32_div_s(cx-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	aE = d + 32
	cz = Fn12657(m, aE, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ez = Fn3630(m, ey, l1, l2)
	a = m.M
	if ez == 0 {
		b = c
		goto b
	}
	goto a
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ep != 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ci = 16966298
	az = 0
	cj = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if cj&64 == az {
		aA = az
		goto m
	}
	eq = Fn12685(m, ci)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eq != ck {
		aA = az
		goto m
	}
	if cj&32 == 0 {
		goto ah
	}
	cl = I + 20
ai:
	es = Fn12675(m, cl, ci, ck)
	a = m.M
	aA = base.B2i32(es == 0)
m:
	if aA == 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if et == 0 {
		goto aj
	}
	e = 20150632
ak:
	if e != 0 {
		goto al
	}
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	ew = Fn4122(m, ev)
	a = m.M
	if ew != 0 {
		J = eu
		goto h
	}
	Fn4127(m)
	a = m.M
am:
	J = 1
h:
	cp = J
an:
	return cp
af:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if cd < 1 {
		goto a
	}
	ce = 0
	ax = H + 8
	cf = cd
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cg == 0 {
		ay = cf
		goto n
	}
	em = Fn3630(m, cg, l1, l2)
	a = m.M
	if em != 0 {
		goto ap
	}
	return 0
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b8 < 1 {
		goto a
	}
	b9 = 0
	av = G + 8
	ca = b8
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if cb == 0 {
		aw = ca
		goto o
	}
	ek = Fn3630(m, cb, l1, l2)
	a = m.M
	if ek != 0 {
		goto ar
	}
	return 0
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b5 == 0 {
		goto as
	}
	eh = Fn3630(m, b5, l1, l2)
	a = m.M
	if eh == 0 {
		b = c
		goto b
	}
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b6 == 0 {
		goto at
	}
	ei = Fn3630(m, b6, l1, l2)
	a = m.M
	if ei == 0 {
		b = c
		goto b
	}
at:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 == 0 {
		goto a
	}
	ej = Fn3630(m, b7, l1, l2)
	a = m.M
	if ej != 0 {
		goto a
	}
	b = c
	goto b
ac:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eg = Fn3630(m, ef, l1, l2)
	a = m.M
	if eg != 0 {
		goto a
	}
	b = c
	goto b
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ec = Fn3630(m, eb, l1, l2)
	a = m.M
	if ec == 0 {
		b = c
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = Fn3630(m, ed, l1, l2)
	a = m.M
	if ee != 0 {
		goto a
	}
	b = c
	goto b
aa:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ea = Fn3630(m, d9, l1, l2)
	a = m.M
	if ea != 0 {
		goto a
	}
	b = c
	goto b
Z:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if F == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b0 < 1 {
		goto a
	}
	b1 = 0
	at = F + 8
	b2 = b0
au:
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if b3 == 0 {
		au = b2
		goto p
	}
	d7 = Fn3630(m, b3, l1, l2)
	a = m.M
	if d7 != 0 {
		goto av
	}
	return 0
Y:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if bV < 1 {
		goto a
	}
	bW = 0
	ar = E + 8
	bX = bV
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bY == 0 {
		as = bX
		goto q
	}
	d5 = Fn3630(m, bY, l1, l2)
	a = m.M
	if d5 != 0 {
		goto ax
	}
	return 0
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = Fn3630(m, d2, l1, l2)
	a = m.M
	if d3 == 0 {
		b = c
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bU == 0 {
		goto a
	}
	d4 = Fn3630(m, bU, l1, l2)
	a = m.M
	if d4 != 0 {
		goto a
	}
	b = c
	goto b
W:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d0 = Fn3630(m, dZ, l1, l2)
	a = m.M
	if d0 == 0 {
		b = c
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bT == 0 {
		goto a
	}
	d1 = Fn3630(m, bT, l1, l2)
	a = m.M
	if d1 != 0 {
		goto a
	}
	b = c
	goto b
V:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dT = Fn3630(m, dS, l1, l2)
	a = m.M
	if dT == 0 {
		b = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if bJ < 1 {
		goto i
	}
	an = C + 8
	bK = 0
	bL = bJ
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if bM == 0 {
		ao = bL
		goto r
	}
	dU = Fn3630(m, bM, l1, l2)
	a = m.M
	if dU != 0 {
		goto az
	}
	return 0
U:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dP = Fn3630(m, dO, l1, l2)
	a = m.M
	if dP == 0 {
		b = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if bE < 1 {
		goto a
	}
	bF = 0
	al = B + 8
	bG = bE
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	if bH == 0 {
		am = bG
		goto s
	}
	dQ = Fn3630(m, bH, l1, l2)
	a = m.M
	if dQ != 0 {
		goto aB
	}
	return 0
T:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dN = Fn3630(m, dM, l1, l2)
	a = m.M
	if dN != 0 {
		goto a
	}
	b = c
	goto b
S:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bD == 0 {
		goto a
	}
	dL = Fn3630(m, bD, l1, l2)
	a = m.M
	if dL != 0 {
		goto a
	}
	b = c
	goto b
R:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dK = Fn3630(m, dJ, l1, l2)
	a = m.M
	if dK != 0 {
		goto a
	}
	b = c
	goto b
Q:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dB = Fn3630(m, dA, l1, l2)
	a = m.M
	if dB == 0 {
		b = c
		goto b
	}
	bv = 8
	ah = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	y = 0
aC:
	bw = 0
	if ah == bw {
		bx = bw
		goto aD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = dC
aD:
	if bx <= y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(ah+bv+y<<2)))
	if z == 0 {
		goto d
	}
	ai = 0
	dD = *(*int32)(unsafe.Add(a, uint32(z)))
	dE = Fn3630(m, dD, l1, l2)
	a = m.M
	if dE == ai {
		b = ai
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	dG = Fn3630(m, dF, l1, l2)
	a = m.M
	if dG == 0 {
		b = ai
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if by < 1 {
		goto d
	}
	bz = 0
	aj = A + 8
	bA = by
aE:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB == 0 {
		ak = bA
		goto t
	}
	dH = Fn3630(m, bB, l1, l2)
	a = m.M
	if dH != 0 {
		goto aF
	}
	return 0
P:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dr = Fn3630(m, dq, l1, l2)
	a = m.M
	if dr == 0 {
		b = c
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bn == 0 {
		goto aG
	}
	ds = Fn3630(m, bn, l1, l2)
	a = m.M
	if ds == 0 {
		b = c
		goto b
	}
aG:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = 0
aH:
	bo = 0
	if ad == bo {
		bp = bo
		goto aI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	bp = dt
aI:
	if bp <= v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(ad+8+v<<2)))
	if w == 0 {
		goto e
	}
	ae = 0
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	dv = Fn3630(m, du, l1, l2)
	a = m.M
	if dv == ae {
		b = ae
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dx = Fn3630(m, dw, l1, l2)
	a = m.M
	if dx == 0 {
		b = ae
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if bq < 1 {
		goto e
	}
	br = 0
	af = x + 8
	bs = bq
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if bt == 0 {
		ag = bs
		goto u
	}
	dy = Fn3630(m, bt, l1, l2)
	a = m.M
	if dy != 0 {
		goto aK
	}
	return 0
O:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	di = Fn3630(m, dh, l1, l2)
	a = m.M
	if di == 0 {
		b = c
		goto b
	}
	bf = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	s = 0
aL:
	bg = 0
	if Z == bg {
		bh = bg
		goto aM
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)))
	bh = dj
aM:
	if bh <= s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(Z+bf+s<<2)))
	if t == 0 {
		goto f
	}
	aa = 0
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	dl = Fn3630(m, dk, l1, l2)
	a = m.M
	if dl == aa {
		b = aa
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dn = Fn3630(m, dm, l1, l2)
	a = m.M
	if dn == 0 {
		b = aa
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if bi < 1 {
		goto f
	}
	bj = 0
	ab = u + 8
	bk = bi
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bl == 0 {
		ac = bk
		goto v
	}
	do = Fn3630(m, bl, l1, l2)
	a = m.M
	if do != 0 {
		goto aO
	}
	return 0
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c9 = Fn3630(m, c8, l1, l2)
	a = m.M
	if c9 == 0 {
		b = c
		goto b
	}
	a7 = 8
	V = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	p = 0
aP:
	a8 = 0
	if V == a8 {
		a9 = a8
		goto aQ
	}
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = da
aQ:
	if a9 <= p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(V+a7+p<<2)))
	if q == 0 {
		goto g
	}
	W = 0
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	dc = Fn3630(m, db, l1, l2)
	a = m.M
	if dc == W {
		b = W
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q+4)))
	de = Fn3630(m, dd, l1, l2)
	a = m.M
	if de == 0 {
		b = W
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if r == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if ba < 1 {
		goto g
	}
	bb = 0
	X = r + 8
	bc = ba
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if bd == 0 {
		Y = bc
		goto w
	}
	df = Fn3630(m, bd, l1, l2)
	a = m.M
	if df != 0 {
		goto aS
	}
	return 0
M:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a2 < 1 {
		goto a
	}
	a3 = 0
	T = o + 8
	a4 = a2
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a5 == 0 {
		U = a4
		goto x
	}
	c6 = Fn3630(m, a5, l1, l2)
	a = m.M
	if c6 != 0 {
		goto aU
	}
	return 0
L:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS < 1 {
		goto j
	}
	P = l + 8
	aT = 0
	aU = aS
aV:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if aV == 0 {
		Q = aU
		goto y
	}
	c2 = Fn3630(m, aV, l1, l2)
	a = m.M
	if c2 != 0 {
		goto aW
	}
	return 0
K:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cX = Fn3630(m, cW, l1, l2)
	a = m.M
	if cX == 0 {
		b = c
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cZ = Fn3630(m, cY, l1, l2)
	a = m.M
	if cZ == 0 {
		b = c
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c1 = Fn3630(m, c0, l1, l2)
	a = m.M
	if c1 != 0 {
		goto a
	}
	b = c
	goto b
J:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cT = Fn3632(m, cS, l1, l2)
	a = m.M
	if cT == 0 {
		b = c
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cV = Fn3630(m, cU, l1, l2)
	a = m.M
	if cV != 0 {
		goto a
	}
	b = c
	goto b
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cR = Fn3630(m, cQ, l1, l2)
	a = m.M
	if cR != 0 {
		goto a
	}
	b = c
	goto b
H:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cE = Fn3630(m, cD, l1, l2)
	a = m.M
	if cE == 0 {
		b = c
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cG = Fn3630(m, cF, l1, l2)
	a = m.M
	if cG == 0 {
		b = c
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	h = 1
	if cH != 0 {
		g = h
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cI != 22 {
		g = h
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cJ != 6 {
		g = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cK != 28 {
		g = h
		goto c
	}
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(aK+aM)))
	cL = *(*int32)(unsafe.Add(a, uint32(aN+aM)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+87))))
	if cM&16 == 0 {
		g = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if k == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO < 1 {
		goto k
	}
	aP = aO
	O = k + 8
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO == 25 {
		goto aY
	}
	aQ = aP + -1
	if aQ == 0 {
		goto k
	}
	aP = aQ
	O = O + 4
	goto aX
F:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF < 1 {
		goto a
	}
	aG = 0
	L = j + 8
	aH = aF
aZ:
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if aI == 0 {
		N = aH
		goto z
	}
	cB = Fn3630(m, aI, l1, l2)
	a = m.M
	if cB != 0 {
		goto a0
	}
	return 0
z:
	aJ = aG + 1
	if aJ < N {
		aG = aJ
		L = L + 4
		aH = N
		goto aZ
	}
	goto a
a0:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	N = cC
	goto z
A:
	if aR != 0 {
		goto a
	}
	b = c
	goto b
c:
	aR = g
	goto A
k:
	cP = Fn3640(m, l0, aN, k, l1)
	a = m.M
	g = cP
	goto c
aY:
	aR = 1
	goto A
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if aX < 1 {
		goto a
	}
	aY = 0
	R = n + 8
	aZ = aX
a1:
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a0 == 0 {
		S = aZ
		goto B
	}
	c4 = Fn3630(m, a0, l1, l2)
	a = m.M
	if c4 != 0 {
		goto a2
	}
	return 0
y:
	aW = aT + 1
	if aW < Q {
		P = P + 4
		aT = aW
		aU = Q
		goto aV
	}
	goto j
aW:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = c3
	goto y
B:
	a1 = aY + 1
	if a1 < S {
		aY = a1
		R = R + 4
		aZ = S
		goto a1
	}
	goto a
a2:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	S = c5
	goto B
x:
	a6 = a3 + 1
	if a6 < U {
		a3 = a6
		T = T + 4
		a4 = U
		goto aT
	}
	goto a
aU:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	U = c7
	goto x
g:
	p = p + 1
	goto aP
w:
	be = bb + 1
	if be < Y {
		bb = be
		X = X + 4
		bc = Y
		goto aR
	}
	goto g
aS:
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = dg
	goto w
f:
	s = s + 1
	goto aL
v:
	bm = bj + 1
	if bm < ac {
		bj = bm
		ab = ab + 4
		bk = ac
		goto aN
	}
	goto f
aO:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = dp
	goto v
e:
	v = v + 1
	goto aH
u:
	bu = br + 1
	if bu < ag {
		br = bu
		af = af + 4
		bs = ag
		goto aJ
	}
	goto e
aK:
	dz = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = dz
	goto u
d:
	y = y + 1
	goto aC
t:
	bC = bz + 1
	if bC < ak {
		bz = bC
		aj = aj + 4
		bA = ak
		goto aE
	}
	goto d
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = dI
	goto t
s:
	bI = bF + 1
	if bI < am {
		bF = bI
		al = al + 4
		bG = am
		goto aA
	}
	goto a
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	am = dR
	goto s
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if bO < 1 {
		goto a
	}
	bP = 0
	ap = D + 8
	bQ = bO
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bR == 0 {
		aq = bQ
		goto C
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	dX = Fn3630(m, dW, l1, l2)
	a = m.M
	if dX != 0 {
		goto a4
	}
	return 0
r:
	bN = bK + 1
	if bN < ao {
		an = an + 4
		bK = bN
		bL = ao
		goto ay
	}
	goto i
az:
	dV = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = dV
	goto r
C:
	bS = bP + 1
	if bS < aq {
		bP = bS
		ap = ap + 4
		bQ = aq
		goto a3
	}
	goto a
a4:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = dY
	goto C
q:
	bZ = bW + 1
	if bZ < as {
		bW = bZ
		ar = ar + 4
		bX = as
		goto aw
	}
	goto a
ax:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	as = d6
	goto q
p:
	b4 = b1 + 1
	if b4 < au {
		b1 = b4
		at = at + 4
		b2 = au
		goto au
	}
	goto a
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	au = d8
	goto p
o:
	cc = b9 + 1
	if cc < aw {
		b9 = cc
		av = av + 4
		ca = aw
		goto aq
	}
	goto a
ar:
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = el
	goto o
n:
	ch = ce + 1
	if ch < ay {
		ce = ch
		ax = ax + 4
		cf = ay
		goto ao
	}
	goto a
ap:
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = en
	goto n
ah:
	er = *(*int32)(unsafe.Add(a, uint32(I+28)))
	cl = er
	goto ai
aj:
	e = 20150616
	goto ak
al:
	ex = Fn4699(m, l1, e)
	a = m.M
	if -1 < ex {
		goto a5
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		J = cm
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		J = cm
		goto h
	}
	Fn2144(m, e)
	a = m.M
	cp = 0
	goto an
a5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = e
	goto am
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, u, f, n, v, w, ab, x, ac, ad, b, y, g, z, h, o int32
	var A, B, ae, C, af, ag, c, D, E, ah, F, ai, i, G, j, p int32
	var H, I, aj, J, ak, al, d, K, k, L, q, N, O, P, am, an int32
	var r, Q, R, ao, S, ap, l, T, U, s, V, W, X, aq, ar, t int32
	var Y, Z, aa int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1 {
		goto f
	}
	f = u
	n = e + 8
	v = 0
m:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w == 0 {
		b = f
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ab&1 != 0 {
		b = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 0 {
		b = f
		goto a
	}
	ac = Fn3630(m, x, l1, l2)
	a = m.M
	if ac != 0 {
		goto n
	}
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z < 1 {
		goto g
	}
	h = z
	o = g + 8
	A = 0
o:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		c = h
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ae&1 != 0 {
		c = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if C == 0 {
		c = h
		goto b
	}
	af = Fn3630(m, C, l1, l2)
	a = m.M
	if af != 0 {
		goto p
	}
	return 0
a:
	y = v + 1
	if y < b {
		f = b
		n = n + 4
		v = y
		goto m
	}
	goto f
n:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	b = ad
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ah&1 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if F == 0 {
		goto c
	}
	ai = Fn3630(m, F, l1, l2)
	a = m.M
	if ai != 0 {
		goto c
	}
	return 0
b:
	D = A + 1
	if D < c {
		h = c
		o = o + 4
		A = D
		goto o
	}
	goto g
p:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	c = ag
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G < 1 {
		goto h
	}
	j = G
	p = i + 8
	H = 0
q:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == 0 {
		d = j
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if aj&1 != 0 {
		d = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if J == 0 {
		d = j
		goto d
	}
	ak = Fn3630(m, J, l1, l2)
	a = m.M
	if ak != 0 {
		goto r
	}
	return 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if L < 1 {
		goto i
	}
	q = k + 8
	N = 0
	O = L
s:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P == 0 {
		r = O
		goto j
	}
	am = Fn3630(m, P, l1, l2)
	a = m.M
	if am != 0 {
		goto t
	}
	return 0
d:
	K = H + 1
	if K < d {
		j = d
		p = p + 4
		H = K
		goto q
	}
	goto h
r:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	d = al
	goto d
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if R == 0 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2+15))))
	if ao&1 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if S == 0 {
		goto e
	}
	ap = Fn3630(m, S, l1, l2)
	a = m.M
	if ap != 0 {
		goto e
	}
	return 0
j:
	Q = N + 1
	if Q < r {
		q = q + 4
		N = Q
		O = r
		goto s
	}
	goto i
t:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	r = an
	goto j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if l == 0 {
		return 1
	}
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U < T {
		aa = T
		goto k
	}
	s = l + 8
	V = 0
	W = U
u:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X == 0 {
		t = W
		goto l
	}
	aq = Fn3630(m, X, l1, l2)
	a = m.M
	if aq != 0 {
		goto v
	}
	return 0
k:
	return aa
w:
	aa = Y
	goto k
l:
	Y = 1
	Z = V + Y
	if Z < t {
		s = s + 4
		V = Z
		W = t
		goto u
	}
	goto w
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	t = ar
	goto l
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ff, i, fg, aK, P, bQ, aL, bR, bS, B, j, bT, Q, ac, bU, bV int32
	var bW, ad, bX, aM, fh, bY, bZ, aN, fi, b0, b1, b2, aO, aP, b3, b4 int32
	var b5, aQ, b6, fj, b7, aR, aS, aT, fk, b8, b9, ca, o, b, cb, cc int32
	var fl, fm, cd, ce, x, ae, fn, cf, cg, ch, ci, cj, fo, aU, aV, ck int32
	var fp, af, cl, cm, ag, cn, co, aW, fq, aX, cp, cq, aY, cr, cs, aZ int32
	var ct, a0, cu, a1, f, ah, g, cv, cw, a2, fr, cx, fs, cy, ft, ai int32
	var aj, fu, fv, R, fw, cz, ak, cA, cB, C, fx, cC, cD, a3, a4, cE int32
	var S, cF, cG, fy, cH, fz, fA, cI, cJ, y, al, fB, cK, cL, cM, cN int32
	var cO, fC, a5, a6, cP, fD, am, cQ, cR, an, cS, cT, a7, fE, ao, a8 int32
	var a9, cU, cV, fF, fG, ap, aq, fH, fI, T, fJ, cW, ar, cX, cY, D int32
	var fK, cZ, c0, ba, bb, c1, q, c2, c3, bc, c4, c5, c6, c7, c8, c9 int32
	var da, bd, db, dc, E, be, dd, de, as, e, df, dg, dh, fL, di, fM int32
	var dj, fN, at, bf, fO, fP, au, fQ, dk, U, dl, dm, dn, do, dp, fR int32
	var fS, av, dq, fT, fU, fV, aw, fW, fX, fY, dr, fZ, f0, ds, f1, dt int32
	var f2, du, dv, dw, dx, dy, bg, dz, dA, f3, ax, bh, f4, f5, ay, f6 int32
	var dB, V, F, dC, dD, bi, dE, dF, dG, dH, dI, dJ, dK, bj, dL, dM int32
	var f7, p, dN, v, dO, f8, G, dP, dQ, f9, dR, dS, dT, dU, bk, bl int32
	var W, bm, d, dV, dW, bn, ga, dX, gb, dY, gc, az, bo, gd, ge, aA int32
	var gf, dZ, H, d0, X, w, d1, gg, I, d2, d3, gh, d4, d5, gi, gj int32
	var aB, gk, gl, gm, d6, gn, gp, d7, gq, d8, gr, d9, ea, eb, ec, ed int32
	var bp, ee, ef, eg, bq, br, eh, ei, ej, bs, ek, gs, el, bt, bu, em int32
	var en, eo, gt, gu, aC, ep, gv, gw, aD, bv, gx, gy, aE, gz, eq, J int32
	var K, er, es, bw, et, eu, ev, ew, ex, ey, ez, bx, eA, eB, eC, r int32
	var Y, eD, gA, eE, gB, eF, by, eG, eH, eI, eJ, eK, eL, eM, z, eN int32
	var eO, k, l, c int32
	var gC, n, L, eP, bz, aF, bA, eQ, gD, gE, s, bB, eR, gF, gG, gH float64
	var eS, eT, aG, eU, eV, eW, eX, eY, bC, eZ, bD, bE, Z, bF, aa, e0 float64
	var bG, e1, bH, bI, t, ab, bJ, e2, bK, h, A, e3, bL, gI, gJ, gK float64
	var aH, N, e4, bM, aI, O, e5, bN, gL, gM, u, bO, e6, aJ, bP, e7 float64
	var e8, e9, gN, gO, fa, fb, gP, gQ, fc, fd, fe int64
	_, _, _, _, _, _ = fw, fx, fJ, fK, fS, gu
	ff = m.G0
	i = ff - 48
	m.G0 = i
	if l3 == 0 {
		goto al
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aK = fg + l2
v:
	P = 0
	bQ = Fn4244(m, l1, l2, P, l3, 20232676, 1, 2, P, P, i+8)
	a = m.M
	if bQ == P {
		c = P
		goto a
	}
	aL = bQ
	bR = aK
am:
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bR == 1 {
		goto an
	}
	B = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	j = Fn571(m, bS)
	a = m.M
	if j != 0 {
		goto ao
	}
	c = 0
a:
	m.G0 = i + 48
	return c
al:
	if l1 == 0 {
		aK = l2
		goto v
	}
	if 2 <= uint32(l2+-1) {
		aK = l2
		goto v
	}
	aL = l1
	bR = l2
	goto am
b:
	Fn2144(m, k)
	a = m.M
	c = l
	goto a
i:
	cb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cb == 20189268 {
		goto ap
	}
	E = o
	be = cb
aq:
	if be != 20182860 {
		p = E
		dN = be
		goto w
	}
	gC = *(*float64)(unsafe.Add(a, uint32(E+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto x
	}
	Fn2144(m, E)
	a = m.M
x:
	n = gC
	L = float64(0)
y:
	e8 = base.I64_reinterpret_f64(L) & 9223372036854775807
	if 9218868437227405311 < e8 {
		goto ar
	}
	eP = base.F64_add(n, L)
as:
	if e8 == 0 {
		goto at
	}
	bz = eP
au:
	as = 0
av:
	if as != 0 {
		goto aw
	}
	e = Fn572(m, b)
	a = m.M
	if e != 0 {
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < df {
		goto z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dg
	if dg != 0 {
		goto z
	}
	Fn2144(m, b)
	a = m.M
z:
	dh = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*int32)(unsafe.Add(a, uint32(fL+88)))
	if di == dh {
		dj = dh
		goto ay
	}
	fM = *(*int32)(unsafe.Add(a, uint32(di+4)))
	dj = fM
ay:
	if dj == 0 {
		goto az
	}
	c = 0
	goto a
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if bX&268435456 == 0 {
		goto aB
	}
	aM = 0
	fh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fh, 16967411)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		c = aM
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ == 0 {
		k = j
		l = aM
		goto b
	}
	c = aM
	goto a
A:
	ac = 0
	bU = Fn1648(m, ac)
	a = m.M
	if bU != 0 {
		o = bU
		b = Q
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		c = ac
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW == 0 {
		k = Q
		l = ac
		goto b
	}
	c = ac
	goto a
ao:
	if B != 0 {
		goto aA
	}
	Q = j
	goto A
an:
	bT = Fn571(m, bS)
	a = m.M
	if bT != 0 {
		Q = bT
		goto A
	}
	c = 0
	goto a
aB:
	if bX&134217728 == 0 {
		goto aC
	}
	aN = 0
	fi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fi, 16967361)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		c = aN
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 == 0 {
		k = j
		l = aN
		goto b
	}
	c = aN
	goto a
aC:
	if ad == 20152128 {
		goto aD
	}
	b2 = 20152128
	aO = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if aO != 0 {
		goto aE
	}
	aP = ad
aF:
	if aP != b2 {
		goto aG
	}
	aS = 1
B:
	if aS == 0 {
		goto aH
	}
aD:
	aT = 0
	fk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fk, 16967307)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		c = aT
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 == 0 {
		k = j
		l = aT
		goto b
	}
	c = aT
	goto a
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ca {
		o = B
		b = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ca + 1
	o = B
	b = j
	goto i
j:
	aS = aR
	goto B
aE:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if b5 < 1 {
		aR = b4
		goto j
	}
	aQ = aO + 16
	b6 = b5
aI:
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fj == b2 {
		goto aJ
	}
	b7 = b6 + -1
	if b7 == 0 {
		aR = b4
		goto j
	}
	aQ = aQ + 4
	b6 = b7
	goto aI
aK:
	aR = 0
	goto j
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(aP+128)))
	if b3 != 0 {
		aP = b3
		goto aF
	}
	goto aK
aJ:
	aS = 1
	goto B
ap:
	cc = i + 32
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	if o != 0 {
		goto aL
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	aW = -1
C:
	fq = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if fq == 0 {
		goto aM
	}
	aY = o
D:
	cr = aY
	cs = 1
aN:
	aZ = cr
	ct = o
	a0 = cs
	cu = aW
E:
	switch a0 {
	case 0:
		goto aO
	default:
	}
	a1 = aZ
	f = cu
F:
	ah = a1
aP:
	if ah != 0 {
		goto aQ
	}
	g = Fn572(m, b)
	a = m.M
	if g != 0 {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	if cw != 0 {
		goto G
	}
	Fn2144(m, b)
	a = m.M
G:
	a2 = 0
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = *(*int32)(unsafe.Add(a, uint32(fr+88)))
	if cx == a2 {
		cy = a2
		goto aS
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	cy = fs
aS:
	if cy != 0 {
		c = a2
		goto a
	}
	if 1029 < uint32(f+5) {
		goto aT
	}
	S = f<<4 + 20252432
c:
	c = S
	goto a
aL:
	fl = *(*int32)(unsafe.Add(a, uint32(o+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+84)))
	cd = fm & 16777216
	if cd != 0 {
		x = o
		goto H
	}
	ce = Fn507(m, o)
	a = m.M
	if ce != 0 {
		x = ce
		goto H
	}
	aW = -1
	goto C
H:
	ae = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if 15 < uint32(ae) {
		goto aU
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ag = fn * (1 - ae&3)
k:
	if cd != 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto l
	}
	Fn2144(m, x)
	a = m.M
l:
	aW = ag
	goto C
aU:
	cf = 3
	cg = int32(uint32(ae) >> (uint(cf) % 32))
	ch = ae & cf
	ci = 1 - ch
	cj = cg<<2 + x
	fo = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	aU = fo
	aV = cj + 4
	ck = cg + -1
aV:
	if 4 <= uint32(aU) {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	af = fp | aU<<30
	cl = ck + -1
	if 0 < cl {
		aU = af
		aV = aV + -4
		ck = cl
		goto aV
	}
	if af < 0 {
		goto aW
	}
	ag = af * ci
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ci
	ag = -1
	goto k
aW:
	if uint32(ch) < 2 {
		goto m
	}
	cm = -2147483648
	if af == cm {
		ag = cm
		goto k
	}
	goto m
aM:
	aX = 0
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		aY = aX
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		aY = aX
		goto D
	}
	cr = aX
	cs = 0
	goto aN
aX:
	bd = 0
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		c = bd
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc == 0 {
		k = b
		l = bd
		goto b
	}
	c = bd
	goto a
aO:
	Fn2144(m, ct)
	a = m.M
	aZ = 0
	a0 = 1
	goto E
d:
	if 1029 < uint32(f+5) {
		goto aY
	}
	q = f<<4 + 20252432
e:
	if q != 0 {
		goto aZ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto I
	}
	Fn2144(m, g)
	a = m.M
I:
	bc = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		c = bc
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	if c5 == 0 {
		k = b
		l = bc
		goto b
	}
	c = bc
	goto a
a0:
	aZ = a9
	ct = g
	a0 = 0
	cu = a8
	goto E
aQ:
	fF = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	E = ah
	be = fF
	goto aq
aR:
	cF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cF == 20189268 {
		goto a1
	}
	if cF != 20150792 {
		goto d
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(cG) {
		goto a2
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ao = fy * (1 - cG&3)
a3:
	if f < 0 {
		goto a4
	}
	if ao <= f^2147483647 {
		goto J
	}
	goto d
aT:
	if 2147483646 < uint32(f+1073741823) {
		goto a5
	}
	ft = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8])))
	if aj == ft {
		goto a6
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8]))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9]))) = fv + -1
	Fn2197(m, aj)
	a = m.M
	ak = aj
a7:
	cA = f >> 31
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = f ^ cA - cA
	cB = 8
	*(*int32)(unsafe.Add(a, uint32(ak+cB))) = int32(uint32(f)>>30)&2 | cB
	S = ak
	goto c
a5:
	C = Fn2372(m, 20)
	a = m.M
	if C != 0 {
		goto a8
	}
	fx = Fn4137(m)
	a = m.M
	S = 0
	goto c
a6:
	R = Fn2372(m, 16)
	a = m.M
	if R == 0 {
		fw = Fn4137(m)
		a = m.M
		S = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 20189268
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < cz {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cz + 1
a9:
	Fn2197(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 1
	ak = R
	goto a7
a8:
	cC = f >> 31
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20189268
	cD = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < cD {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cD + 1
ba:
	Fn2197(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = int32(uint32(f)>>30)&2 | 16
	a3 = C + 12
	a4 = f ^ cC - cC
bb:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 & 1073741823
	cE = int32(uint32(a4) >> 30)
	if cE != 0 {
		a3 = a3 + 4
		a4 = cE
		goto bb
	}
	S = C
	goto c
a2:
	cH = i + 32
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	if g != 0 {
		goto bc
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	a7 = -1
K:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if fE != 0 {
		goto d
	}
	ao = a7
	goto a3
bc:
	fz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+84)))
	cI = fA & 16777216
	if cI != 0 {
		y = g
		goto L
	}
	cJ = Fn507(m, g)
	a = m.M
	if cJ != 0 {
		y = cJ
		goto L
	}
	a7 = -1
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if 15 < uint32(al) {
		goto bd
	}
	fB = *(*int32)(unsafe.Add(a, uint32(y+12)))
	an = fB * (1 - al&3)
n:
	if cI != 0 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto o
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto o
	}
	Fn2144(m, y)
	a = m.M
o:
	a7 = an
	goto K
bd:
	cK = 3
	cL = int32(uint32(al) >> (uint(cK) % 32))
	cM = al & cK
	cN = 1 - cM
	cO = cL<<2 + y
	fC = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	a5 = fC
	a6 = cO + 4
	cP = cL + -1
be:
	if 4 <= uint32(a5) {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a6)))
	am = fD | a5<<30
	cQ = cP + -1
	if 0 < cQ {
		a5 = am
		a6 = a6 + -4
		cP = cQ
		goto be
	}
	if am < 0 {
		goto bf
	}
	an = am * cN
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(cH))) = cN
	an = -1
	goto n
bf:
	if uint32(cM) < 2 {
		goto p
	}
	cR = -2147483648
	if am == cR {
		an = cR
		goto n
	}
	goto p
J:
	a8 = ao + f
	a9 = 0
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		a1 = a9
		f = a8
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV == 0 {
		goto a0
	}
	a1 = a9
	f = a8
	goto F
a4:
	if ao < -2147483648-f {
		goto d
	}
	goto J
aZ:
	c6 = Fn531(m, q, g)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c8
	if c8 != 0 {
		goto M
	}
	Fn2144(m, q)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		goto N
	}
	Fn2144(m, g)
	a = m.M
N:
	if c6 != 0 {
		ah = c6
		goto aP
	}
	goto aX
aY:
	if 2147483646 < uint32(f+1073741823) {
		goto bg
	}
	fG = 0
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8])))
	if aq == fG {
		goto bh
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8]))) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))) = fI + -1
	Fn2197(m, aq)
	a = m.M
	ar = aq
bi:
	cX = f >> 31
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = f ^ cX - cX
	cY = 8
	*(*int32)(unsafe.Add(a, uint32(ar+cY))) = int32(uint32(f)>>30)&2 | cY
	q = ar
	goto e
bg:
	D = Fn2372(m, 20)
	a = m.M
	if D != 0 {
		goto bj
	}
	fK = Fn4137(m)
	a = m.M
	q = 0
	goto e
bh:
	T = Fn2372(m, 16)
	a = m.M
	if T == 0 {
		fJ = Fn4137(m)
		a = m.M
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 20189268
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < cW {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = cW + 1
bk:
	Fn2197(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 1
	ar = T
	goto bi
bj:
	cZ = f >> 31
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20189268
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < c0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = c0 + 1
bl:
	Fn2197(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+8))) = int32(uint32(f)>>30)&2 | 16
	ba = D + 12
	bb = f ^ cZ - cZ
bm:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb & 1073741823
	c1 = int32(uint32(bb) >> 30)
	if c1 != 0 {
		ba = ba + 4
		bb = c1
		goto bm
	}
	q = D
	goto e
w:
	if dN == 20158236 {
		goto bn
	}
	eC = p
bo:
	r = eC
bp:
	Y = Fn572(m, b)
	a = m.M
	if Y != 0 {
		goto bq
	}
	eD = 0
	gA = *(*int32)(unsafe.Add(a, _consts[1]))
	eE = *(*int32)(unsafe.Add(a, uint32(gA+88)))
	if eE == eD {
		eF = eD
		goto br
	}
	gB = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	eF = gB
br:
	if eF != 0 {
		goto bs
	}
	z = r
f:
	eN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eN {
		c = z
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	if eO != 0 {
		c = z
		goto a
	}
	k = b
	l = z
	goto b
aw:
	f7 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	p = as
	dN = f7
	goto w
bt:
	bj = 0
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dL {
		c = bj
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	if dM == 0 {
		k = b
		l = bj
		goto b
	}
	c = bj
	goto a
ar:
	eP = n
	goto as
at:
	bz = n
	goto au
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dm != 20182860 {
		goto bu
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e+8)))
	bA = base.F64_add(n, aF)
	if base.F64_ge(base.F64_abs(n), base.F64_abs(aF)) != 0 {
		goto bv
	}
	eQ = base.F64_add(n, base.F64_sub(aF, bA))
bw:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, _consts[11]))
	if dp == 0 {
		goto bx
	}
	fR = *(*int32)(unsafe.Add(a, _consts[12]))
	fS = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, e, 1, fR)
	a = m.M
bx:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	dq = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[13])))
	if 99 < uint32(dq) {
		goto by
	}
	fT = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[13]))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14]))) = e
q:
	n = bA
	L = base.F64_add(L, eQ)
	goto y
az:
	fN = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	if bf == fN {
		goto bz
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14]))) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13]))) = fP + -1
	U = bf
O:
	Fn2197(m, U)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(U+8))) = bz
	dl = U
bA:
	c = dl
	goto a
bz:
	au = Fn2372(m, 16)
	a = m.M
	if au == 0 {
		fQ = Fn4137(m)
		a = m.M
		dl = fQ
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 20182860
	dk = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < dk {
		U = au
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = dk + 1
	U = au
	goto O
bu:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(dm+87))))
	if fU&1 == 0 {
		goto bB
	}
	fV = m.G0
	aw = fV - 16
	m.G0 = aw
	if e != 0 {
		goto bC
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	s = float64(-1)
g:
	m.G0 = aw + 16
	if base.F64_ne(s, float64(-1)) != 0 {
		goto bD
	}
	ds = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = *(*int32)(unsafe.Add(a, uint32(f1+88)))
	if dt == ds {
		du = ds
		goto bE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	du = f2
bE:
	if du != 0 {
		goto bF
	}
bD:
	bB = base.F64_add(n, s)
	if base.F64_ge(base.F64_abs(n), base.F64_abs(s)) != 0 {
		goto bG
	}
	eR = base.F64_add(n, base.F64_sub(s, bB))
bH:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto P
	}
	Fn2144(m, e)
	a = m.M
P:
	n = bB
	L = base.F64_add(L, eR)
	goto y
bv:
	eQ = base.F64_add(aF, base.F64_sub(n, bA))
	goto bw
by:
	Fn2375(m, e)
	a = m.M
	goto q
bB:
	f3 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14])))
	if bh == f3 {
		goto bI
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13]))) = f5 + -1
	V = bh
Q:
	Fn2197(m, V)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(V+8))) = bz
	F = V
bJ:
	if F != 0 {
		goto bK
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto R
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto R
	}
	Fn2144(m, e)
	a = m.M
R:
	bi = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		c = bi
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	if dF == 0 {
		k = b
		l = bi
		goto b
	}
	c = bi
	goto a
bF:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto S
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto S
	}
	Fn2144(m, e)
	a = m.M
S:
	bg = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dz {
		c = bg
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	if dA == 0 {
		k = b
		l = bg
		goto b
	}
	c = bg
	goto a
bC:
	fW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if fX&1 == 0 {
		fY = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, fY, 16951298)
		a = m.M
		s = float64(-1)
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(dr)) {
		fZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
		s = base.F64_convert_i32_s(fZ * (1 - dr&3))
		goto g
	}
	gD = Fn1695(m, e, aw+8)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if !(e9 < 1025) {
		f0 = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, f0, 16802109)
		a = m.M
		s = float64(-1)
		goto g
	}
	gE = Fn12583(m, gD, base.I32_wrap_i64(e9))
	a = m.M
	s = gE
	goto g
bG:
	eR = base.F64_add(s, base.F64_sub(n, bB))
	goto bH
bK:
	dG = Fn531(m, F, e)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dH {
		goto T
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dI
	if dI != 0 {
		goto T
	}
	Fn2144(m, F)
	a = m.M
T:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto U
	}
	Fn2144(m, e)
	a = m.M
U:
	if dG != 0 {
		as = dG
		goto av
	}
	goto bt
bI:
	ay = Fn2372(m, 16)
	a = m.M
	if ay == 0 {
		f6 = Fn4137(m)
		a = m.M
		F = f6
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 20182860
	dB = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < dB {
		V = ay
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = dB + 1
	V = ay
	goto Q
bn:
	v = i + 32
	dO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dO == 20158236 {
		goto bL
	}
	f8 = Fn2627(m, dO, 20158236)
	a = m.M
	if f8 == 0 {
		goto bM
	}
bL:
	gN = *(*int64)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(v))) = gO
r:
	eS = *(*float64)(unsafe.Add(a, uint32(i)+40))
	eT = *(*float64)(unsafe.Add(a, uint32(i)+32))
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if dR <= 1073741823 {
		goto bN
	}
	eU = float64(0)
	eV = float64(0)
bO:
	dT = 1
	eW = eU
	eX = eV
bP:
	bk = p
	W = dT
	bC = eS
	bD = eT
	Z = eT
	aa = eS
	bG = eW
	bH = eX
	dU = bk
	bl = W
	eY = bC
	eZ = bD
	bE = Z
	bF = aa
	e0 = bG
	e1 = bH
V:
	switch bl {
	case 0:
		goto bQ
	default:
	}
	bI = bE
	t = bF
	ab = e0
	bJ = e1
W:
	fa = base.I64_reinterpret_f64(ab) & 9223372036854775807
	if 9218868437227405311 < fa {
		goto bR
	}
	e2 = base.F64_add(t, ab)
bS:
	if fa == 0 {
		goto bT
	}
	bK = e2
bU:
	h = bI
	A = bJ
X:
	fb = base.I64_reinterpret_f64(A) & 9223372036854775807
	if 9218868437227405311 < fb {
		goto bV
	}
	e3 = base.F64_add(h, A)
bW:
	if fb == 0 {
		goto bX
	}
	bL = e3
bY:
	bm = 0
bZ:
	if bm != 0 {
		eC = bm
		goto bo
	}
	d = Fn572(m, b)
	a = m.M
	if d != 0 {
		goto b0
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	if dW != 0 {
		goto Y
	}
	Fn2144(m, b)
	a = m.M
Y:
	bn = 0
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	dX = *(*int32)(unsafe.Add(a, uint32(ga+88)))
	if dX == bn {
		dY = bn
		goto b1
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	dY = gb
b1:
	if dY != 0 {
		c = bn
		goto a
	}
	gc = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	if bo == gc {
		goto b2
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17]))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18]))) = ge + -1
	H = bo
Z:
	Fn2197(m, H)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(H+16))) = bK
	*(*float64)(unsafe.Add(a, uint32(H+8))) = bL
	d0 = H
b3:
	c = d0
	goto a
bM:
	G = Fn974(m, p)
	a = m.M
	if G == 0 {
		goto b4
	}
	gF = *(*float64)(unsafe.Add(a, uint32(G+16)))
	gG = *(*float64)(unsafe.Add(a, uint32(G+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto aa
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto aa
	}
	Fn2144(m, G)
	a = m.M
aa:
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = gF
	*(*float64)(unsafe.Add(a, uint32(v))) = gG
	goto r
b4:
	f9 = Fn4117(m)
	a = m.M
	if f9 != 0 {
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(v))) = -4616189618054758400
		goto r
	}
	gH = Fn1341(m, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(v))) = gH
	goto r
bN:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	aG = float64(0)
	if dS != 0 {
		eU = aG
		eV = aG
		goto bO
	}
	dT = 0
	eW = aG
	eX = aG
	goto bP
bQ:
	Fn2144(m, dU)
	a = m.M
	W = 1
	Z = eZ
	aa = eY
	bl = W
	bE = Z
	bF = aa
	goto V
b5:
	bk = d
	W = 0
	bC = N
	bD = O
	Z = O
	aa = N
	bG = bM
	bH = bN
	dU = bk
	bl = W
	eY = bC
	eZ = bD
	bE = Z
	bF = aa
	e0 = bG
	e1 = bH
	goto V
b6:
	bx = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eA {
		c = bx
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	if eB == 0 {
		k = b
		l = bx
		goto b
	}
	c = bx
	goto a
bR:
	e2 = t
	goto bS
bT:
	bK = t
	goto bU
bV:
	e3 = h
	goto bW
bX:
	bL = h
	goto bY
b0:
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if X != 20158236 {
		goto b7
	}
	w = i + 16
	d1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if d1 == 20158236 {
		goto b8
	}
	gg = Fn2627(m, d1, 20158236)
	a = m.M
	if gg == 0 {
		goto b9
	}
b8:
	gP = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(w))) = gQ
s:
	fc = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = fd
	aH = base.F64_reinterpret_i64(fc)
	N = base.F64_add(t, aH)
	if base.F64_ge(base.F64_abs(t), base.F64_abs(aH)) != 0 {
		goto ca
	}
	e4 = base.F64_add(t, base.F64_sub(aH, N))
cb:
	bM = base.F64_add(ab, e4)
	aI = base.F64_reinterpret_i64(fd)
	O = base.F64_add(h, aI)
	if base.F64_ge(base.F64_abs(h), base.F64_abs(aI)) != 0 {
		goto cc
	}
	e5 = base.F64_add(h, base.F64_sub(aI, O))
cd:
	bN = base.F64_add(A, e5)
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		bI = O
		t = N
		ab = bM
		bJ = bN
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 == 0 {
		goto b5
	}
	bI = O
	t = N
	ab = bM
	bJ = bN
	goto W
b2:
	aA = Fn2372(m, 24)
	a = m.M
	if aA == 0 {
		gf = Fn4137(m)
		a = m.M
		d0 = gf
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 20158236
	dZ = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < dZ {
		H = aA
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = dZ + 1
	H = aA
	goto Z
b7:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if gi&1 == 0 {
		goto ce
	}
	gj = m.G0
	aB = gj - 16
	m.G0 = aB
	if d != 0 {
		goto cf
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	u = float64(-1)
h:
	m.G0 = aB + 16
	if base.F64_ne(u, float64(-1)) != 0 {
		goto cg
	}
	d7 = 0
	gq = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*int32)(unsafe.Add(a, uint32(gq+88)))
	if d8 == d7 {
		d9 = d7
		goto ch
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	d9 = gr
ch:
	if d9 != 0 {
		goto ci
	}
cg:
	bO = base.F64_add(h, u)
	if base.F64_ge(base.F64_abs(h), base.F64_abs(u)) != 0 {
		goto cj
	}
	e6 = base.F64_add(h, base.F64_sub(u, bO))
ck:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto ab
	}
	Fn2144(m, d)
	a = m.M
ab:
	h = bO
	A = base.F64_add(A, e6)
	goto X
b9:
	I = Fn974(m, d)
	a = m.M
	if I == 0 {
		goto cl
	}
	gI = *(*float64)(unsafe.Add(a, uint32(I+16)))
	gJ = *(*float64)(unsafe.Add(a, uint32(I+8)))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d3
	if d3 != 0 {
		goto ac
	}
	Fn2144(m, I)
	a = m.M
ac:
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = gI
	*(*float64)(unsafe.Add(a, uint32(w))) = gJ
	goto s
cl:
	gh = Fn4117(m)
	a = m.M
	if gh != 0 {
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(w))) = -4616189618054758400
		goto s
	}
	gK = Fn1341(m, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(w))) = gK
	goto s
ca:
	e4 = base.F64_add(aH, base.F64_sub(t, N))
	goto cb
cc:
	e5 = base.F64_add(aI, base.F64_sub(h, O))
	goto cd
ce:
	if X == 20182860 {
		goto cm
	}
	eg = 20182860
	bq = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if bq != 0 {
		goto cn
	}
	br = X
co:
	if br != eg {
		goto cp
	}
	bu = 1
ad:
	if bu == 0 {
		goto cq
	}
cm:
	aJ = *(*float64)(unsafe.Add(a, uint32(d+8)))
	bP = base.F64_add(h, aJ)
	if base.F64_ge(base.F64_abs(h), base.F64_abs(aJ)) != 0 {
		goto cr
	}
	e7 = base.F64_add(h, base.F64_sub(aJ, bP))
cs:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, _consts[11]))
	if eo == 0 {
		goto ct
	}
	gt = *(*int32)(unsafe.Add(a, _consts[12]))
	gu = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, gt)
	a = m.M
ct:
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13])))
	if 99 < uint32(ep) {
		goto cu
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13]))) = ep + 1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14]))) = d
t:
	h = bP
	A = base.F64_add(A, e7)
	goto X
ci:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto ae
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto ae
	}
	Fn2144(m, d)
	a = m.M
ae:
	bp = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ee {
		c = bp
		goto a
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	if ef == 0 {
		k = b
		l = bp
		goto b
	}
	c = bp
	goto a
cf:
	gk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+87))))
	if gl&1 == 0 {
		gm = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, gm, 16951298)
		a = m.M
		u = float64(-1)
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(d6)) {
		gn = *(*int32)(unsafe.Add(a, uint32(d+12)))
		u = base.F64_convert_i32_s(gn * (1 - d6&3))
		goto h
	}
	gL = Fn1695(m, d, aB+8)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if !(fe < 1025) {
		gp = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, gp, 16802109)
		a = m.M
		u = float64(-1)
		goto h
	}
	gM = Fn12583(m, gL, base.I32_wrap_i64(fe))
	a = m.M
	u = gM
	goto h
cj:
	e6 = base.F64_add(u, base.F64_sub(h, bO))
	goto ck
cq:
	gw = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	if bv == gw {
		goto cv
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17]))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18]))) = gy + -1
	J = bv
af:
	Fn2197(m, J)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(J+16))) = bK
	*(*float64)(unsafe.Add(a, uint32(J+8))) = bL
	K = J
cw:
	if K != 0 {
		goto cx
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto ag
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto ag
	}
	Fn2144(m, d)
	a = m.M
ag:
	bw = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		c = bw
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	if eu == 0 {
		k = b
		l = bw
		goto b
	}
	c = bw
	goto a
u:
	bu = bt
	goto ad
cn:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	if ej < 1 {
		bt = ei
		goto u
	}
	bs = bq + 16
	ek = ej
cy:
	gs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gs == eg {
		goto cz
	}
	el = ek + -1
	if el == 0 {
		bt = ei
		goto u
	}
	bs = bs + 4
	ek = el
	goto cy
cA:
	bt = 0
	goto u
cp:
	eh = *(*int32)(unsafe.Add(a, uint32(br+128)))
	if eh != 0 {
		br = eh
		goto co
	}
	goto cA
cz:
	bu = 1
	goto ad
cr:
	e7 = base.F64_add(aJ, base.F64_sub(h, bP))
	goto cs
cu:
	Fn2375(m, d)
	a = m.M
	goto t
cx:
	ev = Fn531(m, K, d)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ah
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ah
	}
	Fn2144(m, K)
	a = m.M
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto ai
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto ai
	}
	Fn2144(m, d)
	a = m.M
ai:
	if ev != 0 {
		bm = ev
		goto bZ
	}
	goto b6
cv:
	aE = Fn2372(m, 24)
	a = m.M
	if aE == 0 {
		gz = Fn4137(m)
		a = m.M
		K = gz
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = 20158236
	eq = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < eq {
		J = aE
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = eq + 1
	J = aE
	goto af
cB:
	z = 0
	goto f
bq:
	eI = Fn531(m, r, Y)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto aj
	}
	Fn2144(m, r)
	a = m.M
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		goto ak
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto ak
	}
	Fn2144(m, Y)
	a = m.M
ak:
	if eI != 0 {
		r = eI
		goto bp
	}
	goto cB
bs:
	by = 0
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		z = by
		goto f
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eH
	if eH != 0 {
		z = by
		goto f
	}
	Fn2144(m, r)
	a = m.M
	z = by
	goto f
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cO, b, cP, aw, a5, cQ, cR, cS, W, cT, i, a6, cU, cV, cW, X int32
	var a7, a8, cX, o, cY, a9, ba, Y, bb, bc, Z, cZ, r, c0, j, c1 int32
	var aa, k, ab, c2, N, c3, s, bd, be, ax, ay, bf, bg, bh, az, bi int32
	var c4, bj, aA, aB, O, c5, c6, h, aC, bk, aD, c7, c8, bl, c9, P int32
	var da, bm, bn, db, ac, ad, dc, dd, Q, de, bo, ae, bp, bq, aE, aF int32
	var f, br, df, t, aG, dg, dh, di, dj, bs, bt, u, dk, bu, dl, bv int32
	var aH, bw, bx, dm, v, dn, do, by, af, dp, dq, dr, ds, w, bz, bA int32
	var dt, du, dv, dw, bB, ag, bC, dx, bD, d, dy, x, ah, bE, dz, ai int32
	var bF, bG, bH, aI, aJ, bI, bJ, dA, dB, dC, bK, dD, dE, p, bL, bM int32
	var dF, dG, dH, dI, bN, aK, R, dJ, y, aL, dK, dL, dM, dN, bO, bP int32
	var z, dO, bQ, dP, bR, aM, bS, bT, dQ, A, dR, aN, aj, dS, dT, dU int32
	var B, ak, bU, c, l, bV, al, dV, S, dW, C, bW, aO, aP, bX, bY int32
	var bZ, aQ, b0, dX, b1, aR, aS, T, dY, dZ, n, aT, b2, aU, d0, d1 int32
	var b3, d2, U, b4, b5, d3, am, an, d4, d5, V, d6, b6, ao, b7, b8 int32
	var aV, aW, g, b9, d7, D, aX, d8, d9, ea, eb, ca, cb, E, ec, cc int32
	var ed, cd, aY, ce, cf, ee, F, ef, eg, cg, ap, ch, eh, ei, ej, G int32
	var ci, cj, ek, el, em, en, ck, aq, cl, eo, cm, e, ep, H, ar, cn int32
	var co, as, eq, cp, er, cq, at, cr, cs, ct, aZ, a0, cu, cv, q, es int32
	var et, I, eu, ev, cw, ew, ex, J, ey, au, ez, eA, eB, eC, cx, av int32
	var a1, eD, eE, cy, cz int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var K, a2, cA, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, cB int64
	var cC, cD, cE, e7, e8, cF, e9, fa, fb, fc, fd, a3, cG, cH, cI, fe int64
	var ff, fg, fh, fi, fj, fk, fl, L, a4, cJ, fm, fn, fo, fp, fq, fr int64
	var fs, ft, cK, cL, cM, cN, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG int64
	_, _, _, _, _, _, _ = de, dl, dA, dP, d6, ed, es
	cO = m.G0
	b = cO - 240
	m.G0 = b
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cP != 1 {
		goto V
	}
	j = l1 + 24
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = 0
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == aa {
		c = aa
		goto b
	}
	if k == 20198636 {
		c = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if c2&32 != 0 {
		goto W
	}
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < N {
		s = ab
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = N + 1
	if N == 1073741823 {
		s = ab
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = N
	if N != 0 {
		s = ab
		goto o
	}
	Fn2144(m, 20190240)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = c3
o:
	bd = j + 4
	if s == 20213584 {
		goto A
	}
	be = 20213584
	ax = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if ax != 0 {
		goto X
	}
	ay = s
Y:
	if ay != be {
		goto Z
	}
	aB = 1
B:
	if aB != 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741824 <= O {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = O + 1
	if O == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = O
	if O != 0 {
		goto p
	}
	Fn2144(m, 20213584)
	a = m.M
p:
	Fn8843(m, b+80, bd, l2)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if c5 == 0 {
		goto aa
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
e:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
V:
	aw = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a5 == aw {
		i = aw
		goto C
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8841(m, b+80, a5, cQ, cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cS&1 == 0 {
		goto ab
	}
	W = b + 88
	eF = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	goto e
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a6 == 0 {
		o = aw
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8841(m, b+152, a6, cU, cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cW&1 == 0 {
		goto ac
	}
	X = b + 160
	eJ = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eM
	if i == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = cT
	goto C
D:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cY != 1 {
		goto ad
	}
	if i == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto q
	}
	Fn2144(m, i)
	a = m.M
q:
	Y = l1 + 24
	if o == 0 {
		j = Y
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		j = Y
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		j = Y
		goto d
	}
	Fn2144(m, o)
	a = m.M
	j = Y
	goto d
ac:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o = cX
	goto D
ad:
	Z = l1 + 20
	cZ = m.G0
	r = cZ - 16
	m.G0 = r
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if c0 != 1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l1 + 24
	Fn9621(m, r+4)
	a = m.M
	Fn8594(m, 19576004, 29, 19576020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	j = l1 + 24
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	m.G0 = r + 16
	goto af
b:
	if c1 == 0 {
		goto ag
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l != 20198636 {
		goto ah
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	if c != 0 {
		goto ai
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV
	goto a
r:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto E
	}
	Fn2144(m, f)
	a = m.M
E:
	if aI == 0 {
		goto aj
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+110))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+102))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+94))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+86))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ak:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	switch dz {
	case 0:
		c = 0
		goto b
	default:
	case 2:
		goto am
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH
	goto a
A:
	K = base.I64_extend_i32_u(l2)
	if 1024 < uint64(K) {
		goto an
	}
	f = base.I32_wrap_i64(K)<<4 + 20252432
j:
	if f == 0 {
		goto al
	}
	br = 1
	df = m.G0
	t = df - 16
	m.G0 = t
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aG == 20213584 {
		goto k
	}
	if aG == 20214160 {
		goto k
	}
	dg = Fn2627(m, aG, 20213584)
	a = m.M
	if dg != 0 {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	di = Fn2627(m, dh, 20214160)
	a = m.M
	if di != 0 {
		goto k
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	v = -1
f:
	m.G0 = t + 16
	switch v {
	case 0:
		goto ao
	case 1:
		aI = 0
		aJ = br
		goto r
	default:
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	by = do + 88
	af = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dn
	if af == 0 {
		goto ap
	}
	dp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dq = *(*int32)(unsafe.Add(a, _consts[22]))
	if dq == 2 {
		goto aq
	}
	dr = 0
	ds = m.G0
	w = ds - 16
	m.G0 = w
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dr
	bA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 239
	dt = *(*int32)(unsafe.Add(a, _consts[22]))
	if dt != 2 {
		goto ar
	}
	Fn4273(m, bA)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bz
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dv == du {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = w + 16
aq:
	dw = *(*int32)(unsafe.Add(a, _consts[25]))
	if dp != dw {
		goto as
	}
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8844(m, b+152, k, l2)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 != 1 {
		goto at
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	aB = aA
	goto B
X:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if bh < 1 {
		aA = bg
		goto s
	}
	az = ax + 16
	bi = bh
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if c4 == be {
		goto av
	}
	bj = bi + -1
	if bj == 0 {
		aA = bg
		goto s
	}
	az = az + 4
	bi = bj
	goto au
aw:
	aA = 0
	goto s
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(ay+128)))
	if bf != 0 {
		ay = bf
		goto Y
	}
	goto aw
av:
	aB = 1
	goto B
at:
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h == 0 {
		c = aa
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aC {
		aD = aC
		goto ax
	}
	bk = aC + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = bk
	aD = bk
ax:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c7 < c8 {
		goto ay
	}
	Fn8601(m, 20214836)
	a = m.M
t:
	if h == 20214836 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c9 == 20150792 {
		goto az
	}
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	if P <= 1073741823 {
		goto aA
	}
	c = h
	goto b
ay:
	if 1073741823 < aD {
		goto t
	}
	bl = aD + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = bl
	if bl != 0 {
		goto t
	}
	Fn2144(m, 20214836)
	a = m.M
	goto t
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
az:
	if h == 20150616 {
		goto G
	}
	c = h
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[27])) = P + 1
	if P == 1073741823 {
		c = h
		goto b
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = P
	if P != da {
		c = h
		goto b
	}
	Fn2144(m, 20150792)
	a = m.M
	c = h
	goto b
an:
	if 1073741823 < uint64(K) {
		goto aB
	}
	db = 0
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	if ad == db {
		goto aC
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9]))) = dd + -1
	Fn2197(m, ad)
	a = m.M
	ae = ad
aD:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = base.I32_wrap_i64(K)
	bp = 8
	*(*int32)(unsafe.Add(a, uint32(ae+bp))) = bp
	f = ae
	goto j
aB:
	if uint64(K) < 1152921504606846976 {
		goto aE
	}
	bq = 3
aF:
	aE = Fn1646(m, bq)
	a = m.M
	if aE != 0 {
		goto aG
	}
	f = 0
	goto j
aC:
	Q = Fn2372(m, 16)
	a = m.M
	if Q == 0 {
		de = Fn4137(m)
		a = m.M
		f = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 20189268
	bo = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bo + 1
aH:
	Fn2197(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 1
	ae = Q
	goto aD
aG:
	a2 = K
	aF = aE + 12
aI:
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.I32_wrap_i64(a2) & 1073741823
	cA = int64(uint64(a2) >> 30)
	if cA != 0 {
		a2 = cA
		aF = aF + 4
		goto aI
	}
	f = aE
	goto j
aE:
	bq = 2
	goto aF
H:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+86)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+94)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = e6
	aI = 1
	aJ = br
	goto r
ap:
	x = b + 120
	ah = Fn12722(m, 8)
	a = m.M
	if ah != 0 {
		goto aJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ag = b + 160
	bC = 0
	dx = m.G0
	bD = 48
	d = dx - bD
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bC)
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dy)
	Fn11411(m, d+36, d+47)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ag))) = eY
	m.G0 = d + bD
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e2
	goto H
ao:
	bB = 0
	aI = bB
	aJ = bB
	goto r
k:
	dj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dj != 20225472 {
		goto aK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bs != -1 {
		bx = bs
		goto I
	}
aK:
	bt = Fn2165(m, f)
	a = m.M
	if bt != -1 {
		bx = bt
		goto I
	}
	u = Fn4125(m)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	if dk == bu {
		goto aL
	}
	Fn4105(m, u)
	a = m.M
	v = -1
	goto f
I:
	dm = Fn2442(m, k, f, bx, t+12)
	a = m.M
	v = dm
	goto f
aL:
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	dl = Fn4103(m, bu, 17037031, t)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		v = -1
		goto f
	}
	aH = -1
	bw = bv + aH
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		v = aH
		goto f
	}
	Fn2144(m, u)
	a = m.M
	v = aH
	goto f
ar:
	Fn11406(m, w+4)
	a = m.M
	goto F
aJ:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19765396
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bE)
	goto H
am:
	ai = Fn12723(m, 8)
	a = m.M
	if ai == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(ai))) = 19581308
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ai
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG
	goto a
aj:
	if aJ&1 != 0 {
		goto J
	}
	dA = 0
	e7 = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = e7
	dB = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 239
	if dB == 2 {
		bN = 20508148
		goto aM
	}
	dC = 20508144
	bK = b + 152
	dD = 0
	dE = m.G0
	p = dE - 32
	m.G0 = p
	bL = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dD
	bM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bL
	dF = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dF
	e8 = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = e8
	dG = *(*int32)(unsafe.Add(a, _consts[29]))
	if dG != 2 {
		goto aN
	}
	Fn4273(m, bM)
	a = m.M
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bL
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dI == dH {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = p + 32
	bN = 20508148
aM:
	aK = *(*int32)(unsafe.Add(a, uint32(bd)))
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	dJ = m.G0
	y = dJ - 16
	m.G0 = y
	aL = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if aL == 20213584 {
		goto l
	}
	if aL == 20214160 {
		goto l
	}
	dK = Fn2627(m, aL, 20213584)
	a = m.M
	if dK != 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	dM = Fn2627(m, dL, 20214160)
	a = m.M
	if dM != 0 {
		goto l
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	A = -1
g:
	m.G0 = y + 16
	switch A {
	case 0:
		goto aO
	case 1:
		goto J
	default:
	}
	dR = m.G0
	aN = dR - 16
	m.G0 = aN
	aj = Fn4125(m)
	a = m.M
	if aj == 0 {
		cF = 0
		goto aP
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dT = *(*int32)(unsafe.Add(a, _consts[22]))
	if dT == 2 {
		goto aQ
	}
	Fn8564(m, aN+15)
	a = m.M
aQ:
	dU = *(*int32)(unsafe.Add(a, _consts[25]))
	if dS == dU {
		goto aR
	}
	Fn8565(m, b+160, aj)
	a = m.M
	cF = 1
aP:
	*(*int64)(unsafe.Add(a, uint32(b+152))) = cF
	m.G0 = aN + 16
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if e9 != 1 {
		goto aS
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
aT:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = a3
	cG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	cI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cI
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aN:
	Fn8670(m, dC, p+8)
	a = m.M
	goto K
aO:
	c = 0
	goto b
l:
	dN = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if dN != 20225472 {
		goto aU
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if bO != -1 {
		bT = bO
		goto L
	}
aU:
	bP = Fn2165(m, R)
	a = m.M
	if bP != -1 {
		bT = bP
		goto L
	}
	z = Fn4125(m)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if dO == bQ {
		goto aV
	}
	Fn4105(m, z)
	a = m.M
	A = -1
	goto g
L:
	dQ = Fn2442(m, aK, R, bT, y+12)
	a = m.M
	A = dQ
	goto g
aV:
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	dP = Fn4103(m, bQ, 17037031, y)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		A = -1
		goto g
	}
	aM = -1
	bS = bR + aM
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		A = aM
		goto g
	}
	Fn2144(m, z)
	a = m.M
	A = aM
	goto g
aR:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	B = b + 120
	ak = Fn12722(m, 8)
	a = m.M
	if ak != 0 {
		goto aW
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	goto aT
aW:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+28)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bU)
	goto aX
c:
	if c == 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
aY:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
u:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto M
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto M
	}
	Fn2144(m, g)
	a = m.M
M:
	if aZ == 0 {
		goto aZ
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+182))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+174))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+166))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+158))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
a0:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto a
ah:
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if dV&32 != 0 {
		goto a1
	}
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < S {
		C = al
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = S + 1
	if S == 1073741823 {
		C = al
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = S
	if S != 0 {
		C = al
		goto v
	}
	Fn2144(m, 20190240)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = dW
v:
	if C == 20213584 {
		goto N
	}
	bW = 20213584
	aO = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if aO != 0 {
		goto a2
	}
	aP = C
a3:
	if aP != bW {
		goto a4
	}
	aS = 1
O:
	if aS != 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741824 <= T {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = T + 1
	if T == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = T
	if T != 0 {
		goto w
	}
	Fn2144(m, 20213584)
	a = m.M
w:
	Fn8843(m, b+152, j, l2)
	a = m.M
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if dY != 0 {
		fe = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	switch eq {
	case 0:
		goto a5
	default:
	case 2:
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
N:
	L = base.I64_extend_i32_u(l2)
	if 1024 < uint64(L) {
		goto a7
	}
	g = base.I32_wrap_i64(L)<<4 + 20252432
m:
	if g == 0 {
		goto a0
	}
	b9 = 1
	d7 = m.G0
	D = d7 - 16
	m.G0 = D
	aX = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aX == 20213584 {
		goto n
	}
	if aX == 20214160 {
		goto n
	}
	d8 = Fn2627(m, aX, 20213584)
	a = m.M
	if d8 != 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ea = Fn2627(m, d9, 20214160)
	a = m.M
	if ea != 0 {
		goto n
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	F = -1
i:
	m.G0 = D + 16
	switch F {
	case 0:
		goto a8
	case 1:
		aZ = 0
		a0 = b9
		goto u
	default:
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = eg + 88
	ap = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ef
	if ap == 0 {
		goto a9
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eh = *(*int32)(unsafe.Add(a, _consts[22]))
	if eh == 2 {
		goto ba
	}
	ei = 0
	ej = m.G0
	G = ej - 16
	m.G0 = G
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ei
	cj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b + 239
	ek = *(*int32)(unsafe.Add(a, _consts[22]))
	if ek != 2 {
		goto bb
	}
	Fn4273(m, cj)
	a = m.M
	el = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ci
	em = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if em == el {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = G + 16
ba:
	en = *(*int32)(unsafe.Add(a, _consts[25]))
	if ch != en {
		goto bc
	}
	Fn8570(m, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8844(m, b+152, l, l2)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dZ != 1 {
		goto bd
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
x:
	aS = aR
	goto O
a2:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if bZ < 1 {
		aR = bY
		goto x
	}
	aQ = aO + 16
	b0 = bZ
be:
	dX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dX == bW {
		goto bf
	}
	b1 = b0 + -1
	if b1 == 0 {
		aR = bY
		goto x
	}
	aQ = aQ + 4
	b0 = b1
	goto be
bg:
	aR = 0
	goto x
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(aP+128)))
	if bX != 0 {
		aP = bX
		goto a3
	}
	goto bg
bf:
	aS = 1
	goto O
bd:
	n = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if n == 0 {
		goto aY
	}
	aT = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aT {
		aU = aT
		goto bh
	}
	b2 = aT + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = b2
	aU = b2
bh:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d0 < d1 {
		goto bi
	}
	Fn8601(m, 20214836)
	a = m.M
y:
	if n == 20214836 {
		goto Q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if d2 == 20150792 {
		goto bj
	}
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < U {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = U + 1
	if U == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, 20150792)
	a = m.M
	goto h
bi:
	if 1073741823 < aU {
		goto y
	}
	b3 = aU + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = b3
	if b3 != 0 {
		goto y
	}
	Fn2144(m, 20214836)
	a = m.M
	goto y
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
bj:
	if n != 20150616 {
		goto h
	}
	goto Q
a7:
	if 1073741823 < uint64(L) {
		goto bk
	}
	d3 = 0
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	if an == d3 {
		goto bl
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8]))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[9]))) = d5 + -1
	Fn2197(m, an)
	a = m.M
	ao = an
bm:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = base.I32_wrap_i64(L)
	b7 = 8
	*(*int32)(unsafe.Add(a, uint32(ao+b7))) = b7
	g = ao
	goto m
bk:
	if uint64(L) < 1152921504606846976 {
		goto bn
	}
	b8 = 3
bo:
	aV = Fn1646(m, b8)
	a = m.M
	if aV != 0 {
		goto bp
	}
	g = 0
	goto m
bl:
	V = Fn2372(m, 16)
	a = m.M
	if V == 0 {
		d6 = Fn4137(m)
		a = m.M
		g = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 20189268
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = b6 + 1
bq:
	Fn2197(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 1
	ao = V
	goto bm
bp:
	a4 = L
	aW = aV + 12
br:
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.I32_wrap_i64(a4) & 1073741823
	cJ = int64(uint64(a4) >> 30)
	if cJ != 0 {
		a4 = cJ
		aW = aW + 4
		goto br
	}
	g = aV
	goto m
bn:
	b8 = 2
	goto bo
R:
	as = b + 200
	fq = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+182)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+174)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+166)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+158)) = ft
	aZ = 1
	a0 = co
	goto u
a9:
	H = b + 200
	ar = Fn12722(m, 8)
	a = m.M
	if ar != 0 {
		goto bs
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aq = b + 200
	cl = 0
	eo = m.G0
	cm = 48
	e = eo - cm
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cl)
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ep)
	Fn11411(m, e+36, e+47)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(aq))) = fp
	m.G0 = e + cm
	co = ch
	goto R
a8:
	ck = 0
	aZ = ck
	a0 = ck
	goto u
n:
	eb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if eb != 20225472 {
		goto bt
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ca != -1 {
		cf = ca
		goto S
	}
bt:
	cb = Fn2165(m, g)
	a = m.M
	if cb != -1 {
		cf = cb
		goto S
	}
	E = Fn4125(m)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	if ec == cc {
		goto bu
	}
	Fn4105(m, E)
	a = m.M
	F = -1
	goto i
S:
	ee = Fn2442(m, l, g, cf, D+12)
	a = m.M
	F = ee
	goto i
bu:
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
	ed = Fn4103(m, cc, 17037031, D)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		F = -1
		goto i
	}
	aY = -1
	ce = cd + aY
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		F = aY
		goto i
	}
	Fn2144(m, E)
	a = m.M
	F = aY
	goto i
bb:
	Fn11406(m, G+4)
	a = m.M
	goto P
bv:
	co = b9
	goto R
bs:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ar))) = 19765396
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+28)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cn)
	goto bv
a5:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	goto c
a6:
	cp = 8
	er = m.G0
	cq = er - 16
	m.G0 = cq
	at = Fn12722(m, cp)
	a = m.M
	if at != 0 {
		goto bw
	}
	Fn8571(m, 4, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(at))) = 19581349
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = at
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	goto c
bw:
	m.G0 = cq + 16
	goto bx
aZ:
	if a0&1 != 0 {
		goto T
	}
	q = b + 152
	es = 20508152
	et = m.G0
	I = et - 16
	m.G0 = I
	fu = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = fu
	eu = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(I))) = I + 15
	if eu != 2 {
		goto by
	}
	cw = 20508164
bz:
	m.G0 = I + 16
	ew = *(*int32)(unsafe.Add(a, uint32(cw)))
	ex = m.G0
	J = ex - 48
	m.G0 = J
	ey = Fn2466(m, l, ew)
	a = m.M
	switch ey {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	au = Fn4125(m)
	a = m.M
	if au == 0 {
		goto bC
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eA = *(*int32)(unsafe.Add(a, _consts[22]))
	if eA == 2 {
		goto bD
	}
	Fn8564(m, J+47)
	a = m.M
bD:
	eB = *(*int32)(unsafe.Add(a, _consts[25]))
	if ez != eB {
		goto bE
	}
	Fn8570(m, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
by:
	ev = Fn8648(m, 20508160, I)
	a = m.M
	cw = ev
	goto bz
bF:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if eD != 1 {
		goto bG
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
z:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a1)
	m.G0 = J + 48
	goto bF
U:
	av = J + 8
	fv = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fy
	a1 = 1
	goto z
bC:
	Fn8566(m, J+8)
	a = m.M
	goto U
bE:
	Fn8565(m, J+8, au)
	a = m.M
	goto U
bA:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(cx)
	a1 = cx
	goto z
bB:
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(eC)
	a1 = 0
	goto z
bG:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if eE != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cZ, b, av, c0, c1, aw, T, aP, aQ, aR, aS, ax, aT, c2, aU, c3 int32
	var aV, g, c4, c5, aW, U, c6, c7, c8, c9, x, aX, aY, da, db, dc int32
	var dd, V, aZ, de, a0, h, df, y, W, a1, X, i, Y, dg, K, dh int32
	var z, a2, ay, az, a3, a4, a5, aA, a6, di, a7, aB, aC, L, Z, a8 int32
	var a9, ba, aD, dj, aa, s, bb, dk, aE, dl, dm, c, bc, d, bd, aF int32
	var dn, w, aG, do, dp, dq, be, bf, A, dr, bg, bh, ds, bi, dt, bj int32
	var bk, du, bl, bm, bn, dv, N, bo, bp, bq, ab, ac, ad, aH, br, aI int32
	var e, dw, dx, dy, dz, bs, ae, dA, dB, dC, dD, B, bt, bu, dE, dF int32
	var dG, dH, af, bv, dI, bw, j, dJ, aJ, bx, by, C, ag, bz, bA, dK int32
	var O, bB, bC, bD, bE, bF, bG, P, dL, D, dM, ah, dN, dO, dP, ai int32
	var bH, bI, bJ, bK, dQ, dR, t, dS, dT, bL, bM, bN, bO, bP, bQ, p int32
	var aK, bR, aL, dU, dV, bS, dW, Q, dX, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, E, aM, dY, dZ, d0, b3, b4, d1, R, d2, d3, d4, b5 int32
	var aj, d5, d6, d7, d8, F, b6, b7, d9, ea, eb, ec, b8, ed, b9, k int32
	var ee, G, ak, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, aN, cr, cs, ef, ct, eg, eh, u, ei, cu, al, ej int32
	var n, v, am, ek, el, em, an, cv, cw, r, cx, en, f, cy, ao, eo int32
	var ep, eq, er, ap, es, et, eu, q, o, aO, ev, ew, ex, cz, ey, ez int32
	var cA, aq, eA, eB, eC, eD, H, cB, cC, eE, eF, eG, eH, ar, cD, eI int32
	var cE, l, eJ, cF, cG, I, as, cH, cI, cJ, cK, cL, cM, S, cN, eK int32
	var J, eL, at, eM, eN, eO, au, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, cW, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, cX, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, cY, fZ, f0, f1, f2, f3 int64
	_, _ = du, d2
	cZ = m.G0
	b = cZ - 240
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av == 0 {
		goto ad
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+87))))
	if c1&32 != 0 {
		goto ae
	}
ad:
	Fn4147(m, 16960634, 4552)
	a = m.M
	g = 0
af:
	if g != 0 {
		goto ag
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = c5 + 88
	U = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4
	if U == 0 {
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c7 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c7 == 2 {
		goto ai
	}
	c8 = 0
	c9 = m.G0
	x = c9 - 16
	m.G0 = x
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = c8
	aY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b + 239
	da = *(*int32)(unsafe.Add(a, _consts[22]))
	if da != 2 {
		goto aj
	}
	Fn4273(m, aY)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = aX
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dc == db {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = x + 16
ai:
	dd = *(*int32)(unsafe.Add(a, _consts[25]))
	if c6 == dd {
		goto ak
	}
	V = b + 128
	aZ = 0
	de = m.G0
	a0 = 48
	h = de - a0
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aZ)
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(df)
	Fn11411(m, h+36, h+47)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = eS
	m.G0 = h + a0
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	X = b + 128
	eT = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
f:
	m.G0 = b + 240
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto f
b:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
	goto f
v:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cu + 1
am:
	al = b + 88
	ej = m.G0
	n = ej - 80
	m.G0 = n
	v = Fn571(m, i)
	a = m.M
	if v != 0 {
		goto an
	}
	am = Fn4125(m)
	a = m.M
	if am == 0 {
		goto ao
	}
	ek = *(*int32)(unsafe.Add(a, uint32(am)+4))
	el = *(*int32)(unsafe.Add(a, _consts[22]))
	if el == 2 {
		goto ap
	}
	Fn8564(m, n+79)
	a = m.M
ap:
	em = *(*int32)(unsafe.Add(a, _consts[25]))
	if ek == em {
		goto aq
	}
	Fn8565(m, n+40, am)
	a = m.M
ar:
	an = n + 40
	fx = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fA
	Fn8600(m, 19764688, 29, n, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if dg&32 != 0 {
		goto as
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < K {
		z = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = K + 1
	if K == 1073741823 {
		z = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = K
	if K != 0 {
		z = Y
		goto j
	}
	Fn2144(m, 20190240)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = dh
j:
	if z == 20213584 {
		goto v
	}
	a2 = 20213584
	ay = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if ay != 0 {
		goto at
	}
	az = z
au:
	if az != a2 {
		goto av
	}
	aC = 1
w:
	if aC != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741824 <= L {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = L + 1
	if L == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = L
	if L != 0 {
		goto k
	}
	Fn2144(m, 20213584)
	a = m.M
k:
	Z = Fn12723(m, 8)
	a = m.M
	if Z == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 116
	*(*int32)(unsafe.Add(a, uint32(Z))) = 19599024
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	goto b
ae:
	aw = 0
	T = Fn1844(m, av, aw)
	a = m.M
	if T == aw {
		aV = aw
		goto ax
	}
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+3836)))
	aR = aQ + 4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	ax = T + -8
	*(*int32)(unsafe.Add(a, uint32(aS))) = ax
	aT = T + -4
	c2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | c2&3
	aU = aP + 3824
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = ax
	aV = T
ax:
	g = aV
	goto af
ah:
	y = b + 128
	W = Fn12722(m, 8)
	a = m.M
	if W != 0 {
		goto ay
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11406(m, x+4)
	a = m.M
	goto u
ay:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(W))) = 19765396
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a1)
	goto al
aw:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ba + 1
az:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD != dj {
		goto x
	}
	aa = b + 16
	s = b + 168
	bb = i
aA:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dk == -1 {
		goto aB
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	dl = Fn1785(m, bb, b+204, b+4, b+160, aE)
	a = m.M
	if dl == 0 {
		goto aC
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dm + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
aD:
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	aF = b + 160
	dn = m.G0
	w = dn - 16
	m.G0 = w
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG == 20193232 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if do&536870912 != 0 {
		goto l
	}
	dp = Fn2627(m, aG, 20193232)
	a = m.M
	if dp != 0 {
		goto l
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	ad = -1
y:
	m.G0 = w + 16
	if ad < 0 {
		goto aF
	}
	if ad == 0 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aH {
		aI = aH
		goto aH
	}
	br = aH + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = br
	aI = br
aH:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[23]))
	if dw < dx {
		goto aI
	}
	Fn8601(m, 20214836)
	a = m.M
m:
	if e == 20214836 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dK == 20150792 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < O {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = O + 1
	if O == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, 20150792)
	a = m.M
g:
	Fn9194(m, b+160, e)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dT == 0 {
		goto aK
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cr {
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cs
	if cs != 0 {
		goto b
	}
	Fn2144(m, aN)
	a = m.M
	goto b
o:
	aC = aB
	goto w
at:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if a5 < 1 {
		aB = a4
		goto o
	}
	aA = ay + 16
	a6 = a5
aL:
	di = *(*int32)(unsafe.Add(a, uint32(aA)))
	if di == a2 {
		goto aM
	}
	a7 = a6 + -1
	if a7 == 0 {
		aB = a4
		goto o
	}
	aA = aA + 4
	a6 = a7
	goto aL
aN:
	aB = 0
	goto o
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(az+128)))
	if a3 != 0 {
		az = a3
		goto au
	}
	goto aN
aM:
	aC = 1
	goto w
x:
	eh = m.G0
	u = eh - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19590536
	ei = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn11145(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	goto x
a:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eg = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if ef == eg {
		bb = ct
		goto aA
	}
	goto aO
B:
	Fn2144(m, c)
	a = m.M
	goto a
aP:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	p = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aK {
		aL = aK
		goto aQ
	}
	bR = aK + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = bR
	aL = bR
aQ:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[23]))
	if dU < dV {
		goto aR
	}
	Fn8601(m, 20214836)
	a = m.M
p:
	if d == 20214836 {
		goto C
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dW == 20150792 {
		goto aS
	}
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < Q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = Q + 1
	if Q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = Q
	if Q != 0 {
		goto h
	}
	Fn2144(m, 20150792)
	a = m.M
h:
	Fn9195(m, b+160, b+4, b)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dX == 0 {
		goto aT
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto D
	}
	Fn2144(m, p)
	a = m.M
D:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto E
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto E
	}
	Fn2144(m, e)
	a = m.M
E:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
aU:
	Fn8570(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dR = m.G0
	t = dR - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 19590479
	dS = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(dS)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn11145(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	P = b + 160
	dL = m.G0
	D = dL - 48
	m.G0 = D
	dM = Fn1807(m, g, c, d)
	a = m.M
	if -1 < dM {
		cW = 0
		goto aV
	}
	ah = Fn4125(m)
	a = m.M
	if ah == 0 {
		goto aW
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dO = *(*int32)(unsafe.Add(a, _consts[22]))
	if dO == 2 {
		goto aX
	}
	Fn8564(m, D+47)
	a = m.M
aX:
	dP = *(*int32)(unsafe.Add(a, _consts[25]))
	if dN == dP {
		goto aY
	}
	Fn8565(m, D+8, ah)
	a = m.M
aZ:
	ai = D + 8
	e5 = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = e8
	cW = 1
aV:
	*(*int64)(unsafe.Add(a, uint32(P))) = cW
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto F
	}
	Fn2144(m, d)
	a = m.M
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto G
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto G
	}
	Fn2144(m, c)
	a = m.M
G:
	m.G0 = D + 48
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dQ == 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
aI:
	if 1073741823 < aI {
		goto m
	}
	bA = aI + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = bA
	if bA != 0 {
		goto m
	}
	Fn2144(m, 20214836)
	a = m.M
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e1 = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	goto n
a0:
	C = b + 16
	ag = Fn12722(m, 8)
	a = m.M
	if ag != 0 {
		goto a1
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = by
	if by != 0 {
		goto c
	}
	Fn2144(m, aJ)
	a = m.M
	goto c
aF:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = dz + 88
	ae = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dy
	if ae == 0 {
		goto a0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dB = *(*int32)(unsafe.Add(a, _consts[22]))
	if dB == 2 {
		goto a2
	}
	dC = 0
	dD = m.G0
	B = dD - 16
	m.G0 = B
	bt = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dC
	bu = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b + 239
	dE = *(*int32)(unsafe.Add(a, _consts[22]))
	if dE != 2 {
		goto a3
	}
	Fn4273(m, bu)
	a = m.M
	dF = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bt
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dG == dF {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = B + 16
a2:
	dH = *(*int32)(unsafe.Add(a, _consts[25]))
	if dA == dH {
		goto aU
	}
	af = b + 16
	bv = 0
	dI = m.G0
	bw = 48
	j = dI - bw
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bv)
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(dJ)
	Fn11411(m, j+36, j+47)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(af))) = e0
	m.G0 = j + bw
	goto H
l:
	dq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dq != 20225472 {
		goto a4
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if be != -1 {
		bn = be
		goto J
	}
a4:
	bf = Fn2165(m, c)
	a = m.M
	if bf != -1 {
		bn = bf
		goto J
	}
	A = Fn4125(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	if dr == bg {
		goto a5
	}
	Fn4105(m, A)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	ad = -1
	goto y
J:
	dv = Fn1781(m, g, c, bn, w+12)
	a = m.M
	if dv != -3 {
		goto a6
	}
	ab = 0
	ac = -1
s:
	*(*int32)(unsafe.Add(a, uint32(aF))) = ab
	ad = ac
	goto y
a5:
	bh = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bh != 20193232 {
		goto a7
	}
	bj = 17036955
	bk = bg
a8:
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = A
	du = Fn4103(m, bk, bj, w)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto r
	}
	Fn2144(m, A)
	a = m.M
	goto r
a7:
	ds = Fn2627(m, bh, 20193232)
	a = m.M
	if ds != 0 {
		goto a9
	}
	bi = 17036996
ba:
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = bi
	bk = dt
	goto a8
a9:
	bi = 17036955
	goto ba
a6:
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if N == 0 {
		bo = 0
		ab = bo
		ac = bo
		goto s
	}
	bp = 1
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		ab = N
		ac = bp
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
	ab = N
	ac = bp
	goto s
a3:
	Fn11406(m, B+4)
	a = m.M
	goto I
a1:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ag))) = 19765396
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bz)
	goto H
z:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto K
	}
	Fn2144(m, e)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto L
	}
	Fn2144(m, d)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto a
	}
	goto B
aJ:
	if e != 20150616 {
		goto g
	}
	goto z
aY:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8566(m, D+8)
	a = m.M
	goto aZ
aR:
	if 1073741823 < aL {
		goto p
	}
	bS = aL + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = bS
	if bS != 0 {
		goto p
	}
	Fn2144(m, 20214836)
	a = m.M
	goto p
bb:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto M
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto M
	}
	Fn2144(m, p)
	a = m.M
M:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto N
	}
	Fn2144(m, e)
	a = m.M
N:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
aT:
	E = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if dY&32 != 0 {
		goto bc
	}
	if aM == 20193232 {
		goto bd
	}
	dZ = Fn2627(m, aM, 20193232)
	a = m.M
	if dZ == 0 {
		goto be
	}
bd:
	d0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, d0, 16792923)
	a = m.M
	R = -1
O:
	d2 = base.B2i32(-1 < R)
	if -1 < R {
		goto P
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = d4 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = d3
	if aj == 0 {
		goto bf
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d6 == 2 {
		goto bg
	}
	d7 = 0
	d8 = m.G0
	F = d8 - 16
	m.G0 = F
	b6 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = d7
	b7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b + 239
	d9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d9 != 2 {
		goto bh
	}
	Fn4273(m, b7)
	a = m.M
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b6
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eb == ea {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = F + 16
bg:
	ec = *(*int32)(unsafe.Add(a, _consts[25]))
	if d5 == ec {
		goto aP
	}
	b8 = 0
	ed = m.G0
	b9 = 48
	k = ed - b9
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(b8)
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(ee)
	Fn11411(m, k+36, k+47)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = fo
	m.G0 = k + b9
	fp = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fs
P:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto R
	}
	Fn2144(m, E)
	a = m.M
R:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto S
	}
	Fn2144(m, c)
	a = m.M
S:
	if -1 < R {
		goto bb
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto q
C:
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto T
	}
	Fn2144(m, p)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto U
	}
	Fn2144(m, e)
	a = m.M
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto V
	}
	Fn2144(m, d)
	a = m.M
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 == 0 {
		goto B
	}
	goto a
aS:
	if d == 20150616 {
		goto C
	}
	goto h
bc:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b4 + 1
bj:
	d1 = Fn1792(m, g, c, E)
	a = m.M
	R = d1
	goto O
be:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto O
bf:
	G = b + 48
	ak = Fn12722(m, 8)
	a = m.M
	if ak != 0 {
		goto bk
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn11406(m, F+4)
	a = m.M
	goto Q
bk:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ca)
	goto P
e:
	r = b + 160
	cx = 0
	en = m.G0
	f = en - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cx
	cy = Fn597(m, v, f+8)
	a = m.M
	if cy < cx {
		goto bl
	}
	if cy != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
W:
	m.G0 = f + 96
	et = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch et {
	case 0:
		goto bn
	default:
	case 2:
		goto bo
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fM
	eu = m.G0
	q = eu - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 200
	cX = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cX)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cX)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto X
	}
	Fn2144(m, i)
	a = m.M
X:
	m.G0 = n + 80
	goto e
ao:
	Fn8566(m, n+40)
	a = m.M
	goto ar
bp:
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto b
	}
	Fn2144(m, v)
	a = m.M
	goto b
bq:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	ap = f + 56
	fB = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = fI
	es = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = es
	goto W
br:
	Fn8566(m, f+56)
	a = m.M
	goto Y
bs:
	Fn8565(m, f+56, ao)
	a = m.M
	goto Y
bm:
	er = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto W
bl:
	ao = Fn4125(m)
	a = m.M
	if ao == 0 {
		goto br
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ep = *(*int32)(unsafe.Add(a, _consts[22]))
	if ep == 2 {
		goto bt
	}
	Fn8564(m, f+95)
	a = m.M
bt:
	eq = *(*int32)(unsafe.Add(a, _consts[25]))
	if eo != eq {
		goto bs
	}
	Fn8570(m, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cM = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741824 <= cM {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cM + 1
bv:
	S = b + 160
	cN = 20214836
	eK = m.G0
	J = eK - 48
	m.G0 = J
	eL = Fn1807(m, g, o, cN)
	a = m.M
	if -1 < eL {
		cY = 0
		goto bw
	}
	at = Fn4125(m)
	a = m.M
	if at == 0 {
		goto bx
	}
	eM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eN = *(*int32)(unsafe.Add(a, _consts[22]))
	if eN == 2 {
		goto by
	}
	Fn8564(m, J+47)
	a = m.M
by:
	eO = *(*int32)(unsafe.Add(a, _consts[25]))
	if eM == eO {
		goto bz
	}
	Fn8565(m, J+8, at)
	a = m.M
bA:
	au = J + 8
	fV = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = fY
	cY = 1
bw:
	*(*int64)(unsafe.Add(a, uint32(S))) = cY
	cO = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = cP
	if cP != 0 {
		goto Z
	}
	Fn2144(m, cN)
	a = m.M
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto aa
	}
	Fn2144(m, o)
	a = m.M
aa:
	m.G0 = J + 48
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if fZ != 1 {
		goto e
	}
	goto bq
bB:
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fR = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
	goto i
bC:
	I = b + 88
	as = Fn12722(m, 8)
	a = m.M
	if as != 0 {
		goto bD
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
	goto c
bn:
	o = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aO == 20193232 {
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if ev&536870912 != 0 {
		goto t
	}
	ew = Fn2627(m, aO, 20193232)
	a = m.M
	if ew != 0 {
		goto t
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	cz = -1
bE:
	switch cz {
	case 0:
		goto bu
	case 1:
		goto bB
	default:
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = ez + 88
	aq = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ey
	if aq == 0 {
		goto bC
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eB = *(*int32)(unsafe.Add(a, _consts[22]))
	if eB == 2 {
		goto bF
	}
	eC = 0
	eD = m.G0
	H = eD - 16
	m.G0 = H
	cB = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eC
	cC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b + 239
	eE = *(*int32)(unsafe.Add(a, _consts[22]))
	if eE != 2 {
		goto bG
	}
	Fn4273(m, cC)
	a = m.M
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cB
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eG == eF {
		goto ac
	}
	Fn8563(m)
	a = m.M
ac:
	m.G0 = H + 16
bF:
	eH = *(*int32)(unsafe.Add(a, _consts[25]))
	if eA == eH {
		goto bp
	}
	ar = b + 88
	cD = 0
	eI = m.G0
	cE = 48
	l = eI - cE
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(cD)
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(eJ)
	Fn11411(m, l+36, l+47)
	a = m.M
	fN = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ar))) = fQ
	m.G0 = l + cE
	goto ab
t:
	ex = Fn1831(m, g, o)
	a = m.M
	cz = ex
	goto bE
bG:
	Fn11406(m, H+4)
	a = m.M
	goto ac
bD:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19765396
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cH)
	goto ab
bz:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8566(m, J+8)
	a = m.M
	goto bA
}
func Fn9566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dk, b, dl, S, X, dm, bd, dn, Y, Z, do, dp, be, o, bf, bg int32
	var bh, bi, bj, aV, bk, dq, bl, dr, c, aa, bm, q, aW, ds, dt, du int32
	var bn, bo, dv, ab, dw, dx, bp, ac, dy, dz, dA, dB, z, bq, br, dC int32
	var dD, dE, dF, ad, bs, dG, bt, d, dH, dI, dJ, ae, dK, bu, bv, A int32
	var af, bw, bx, by, ag, bz, r, aX, dL, dM, dN, bA, bB, dO, ah, dP int32
	var dQ, bC, ai, dR, dS, dT, dU, B, bD, bE, dV, dW, dX, dY, aj, bF int32
	var dZ, bG, e, d0, C, ak, bH, bI, bJ, al, bK, s, aY, d1, d2, d3 int32
	var bL, bM, d4, am, d5, d6, bN, an, d7, d8, d9, ea, D, bO, bP, eb int32
	var ec, ed, ee, ao, bQ, ef, bR, f, eg, E, ap, bS, bT, bU, bV, t int32
	var aZ, eh, k, bW, bX, ei, ej, ek, a0, a1, bY, el, em, en, a2, a3 int32
	var bZ, b0, b1, b2, eo, ep, eq, b3, n, a4, er, es, et, b4, b5, eu int32
	var aq, ev, ew, b6, ar, ex, ey, ez, eA, F, b7, b8, eB, eC, eD, eE int32
	var as, b9, eF, ca, g, eG, G, at, cb, cc, cd, ce, cf, cg, ch, u int32
	var au, ci, cj, ck, a5, cl, p, a6, eH, eI, eJ, cm, cn, eK, av, eL int32
	var eM, co, aw, eN, eO, eP, eQ, H, cp, cq, eR, eS, eT, eU, ax, cr int32
	var eV, cs, h, eW, I, ay, ct, cu, cv, cw, cx, eX, cy, v, az, a7 int32
	var eY, eZ, e0, cz, cA, e1, aA, e2, e3, cB, aB, e4, e5, e6, e7, J int32
	var cC, cD, e8, e9, fa, fb, aC, cE, fc, cF, i, fd, K, aD, cG, cH int32
	var cI, fe, cJ, w, aE, a8, ff, fg, fh, cK, cL, fi, aF, fj, fk, cM int32
	var aG, fl, fm, fn, fo, L, cN, cO, fp, fq, fr, fs, aH, cP, ft, cQ int32
	var j, fu, N, aI, cR, cS, cT, fv, cU, x, aJ, a9, fw, fx, fy, cV int32
	var cW, fz, aK, fA, ba, aL, fB, fC, fD, O, aM, cX, cY, cZ, fE, c0 int32
	var y, aN, bb, fF, fG, fH, c1, c2, fI, aO, fJ, bc, aP, fK, fL, fM int32
	var P, aQ, c3, c4, c5, T, fN, fO, Q, U, c6, fP, aR, fQ, fR, fS int32
	var aS, c7, c8, V, fT, fU, R, W, c9, fV, aT, fW, fX, fY, aU, da int32
	var db, fZ, l, dc, dd, de, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var df, hk, hl, hm, hn, ho, hp, hq, hr, hs, dg, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, hE, hF, dh, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, di, hP, hQ, hR, hS, hT, dj, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5 int64
	_, _ = ei, el
	dk = m.G0
	b = dk - 368
	m.G0 = b
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	S = dl
S:
	if S == -1 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	dm = base.B2i32(X == S)
	if X == S {
		goto U
	}
	bd = X
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = bd
	if dm == 0 {
		S = X
		goto S
	}
	dn = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	if Z == dn {
		goto W
	}
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32]))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33]))) = dp + -1
	Fn2197(m, Z)
	a = m.M
	o = Z
X:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aV = o + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = aV
	bk = o + -4
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | dq&3
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bf
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bf
	bl = bg + 3824
	dr = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = dr + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = aV
	c = o
Y:
	if c == 0 {
		goto Z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aa == 0 {
		goto aa
	}
	bm = 0
	q = Fn3050(m, 19592962, 7, 1, bm, bm)
	a = m.M
	if q == 0 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if ds&32 != 0 {
		goto ac
	}
	if aW == 20193232 {
		goto ad
	}
	dt = Fn2627(m, aW, 20193232)
	a = m.M
	if dt == 0 {
		goto ae
	}
ad:
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, du, 16792923)
	a = m.M
	ab = -1
c:
	if -1 < ab {
		goto d
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = dx + 88
	ac = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = dw
	if ac == 0 {
		goto af
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dz = *(*int32)(unsafe.Add(a, _consts[22]))
	if dz == 2 {
		goto ag
	}
	dA = 0
	dB = m.G0
	z = dB - 16
	m.G0 = z
	bq = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dA
	br = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b + 367
	dC = *(*int32)(unsafe.Add(a, _consts[22]))
	if dC != 2 {
		goto ah
	}
	Fn4273(m, br)
	a = m.M
	dD = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bq
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dE == dD {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = z + 16
ag:
	dF = *(*int32)(unsafe.Add(a, _consts[25]))
	if dy == dF {
		goto ai
	}
	ad = b + 328
	bs = 0
	dG = m.G0
	bt = 48
	d = dG - bt
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bs)
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dH)
	Fn11411(m, d+36, d+47)
	a = m.M
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ad))) = f4
	m.G0 = d + bt
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f8
d:
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	if ab < 0 {
		goto aj
	}
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag == 0 {
		goto ak
	}
	bz = 0
	r = Fn3050(m, 19592969, 7, 1, bz, bz)
	a = m.M
	if r == 0 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if dL&32 != 0 {
		goto am
	}
	if aX == 20193232 {
		goto an
	}
	dM = Fn2627(m, aX, 20193232)
	a = m.M
	if dM == 0 {
		goto ao
	}
an:
	dN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dN, 16792923)
	a = m.M
	ah = -1
g:
	if -1 < ah {
		goto h
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = dQ + 88
	ai = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dP
	if ai == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dS = *(*int32)(unsafe.Add(a, _consts[22]))
	if dS == 2 {
		goto aq
	}
	dT = 0
	dU = m.G0
	B = dU - 16
	m.G0 = B
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = dT
	bE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b + 367
	dV = *(*int32)(unsafe.Add(a, _consts[22]))
	if dV != 2 {
		goto ar
	}
	Fn4273(m, bE)
	a = m.M
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bD
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dX == dW {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = B + 16
aq:
	dY = *(*int32)(unsafe.Add(a, _consts[25]))
	if dR == dY {
		goto as
	}
	aj = b + 328
	bF = 0
	dZ = m.G0
	bG = 48
	e = dZ - bG
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bF)
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(d0)
	Fn11411(m, e+36, e+47)
	a = m.M
	gb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(aj))) = ge
	m.G0 = e + bG
	gf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gi
h:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto j
	}
	Fn2144(m, r)
	a = m.M
j:
	if ah < 0 {
		goto at
	}
ak:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if al == 0 {
		goto au
	}
	bK = 0
	s = Fn3050(m, 19592732, 7, 1, bK, bK)
	a = m.M
	if s == 0 {
		goto av
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if d1&32 != 0 {
		goto aw
	}
	if aY == 20193232 {
		goto ax
	}
	d2 = Fn2627(m, aY, 20193232)
	a = m.M
	if d2 == 0 {
		goto ay
	}
ax:
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, d3, 16792923)
	a = m.M
	am = -1
k:
	if -1 < am {
		goto l
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = d6 + 88
	an = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = d5
	if an == 0 {
		goto az
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d8 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d8 == 2 {
		goto aA
	}
	d9 = 0
	ea = m.G0
	D = ea - 16
	m.G0 = D
	bO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = d9
	bP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b + 367
	eb = *(*int32)(unsafe.Add(a, _consts[22]))
	if eb != 2 {
		goto aB
	}
	Fn4273(m, bP)
	a = m.M
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bO
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ed == ec {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = D + 16
aA:
	ee = *(*int32)(unsafe.Add(a, _consts[25]))
	if d7 == ee {
		goto aC
	}
	ao = b + 328
	bQ = 0
	ef = m.G0
	bR = 48
	f = ef - bR
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bQ)
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(eg)
	Fn11411(m, f+36, f+47)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ao))) = gr
	m.G0 = f + bR
	gs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gv
l:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto n
	}
	Fn2144(m, s)
	a = m.M
n:
	if am < 0 {
		goto aD
	}
au:
	bV = 0
	t = Fn3050(m, 19775827, 4, 1, bV, bV)
	a = m.M
	if t == 0 {
		goto aE
	}
	aZ = l1 + 20
	eh = m.G0
	k = eh - 16
	m.G0 = k
	bW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bW < 0 {
		goto aF
	}
	bX = 2
aG:
	switch bX {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	}
	ei = 0
	gw = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = gw
	ej = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if ej == 2 {
		a0 = 20513364
		goto aJ
	}
	ek = Fn8648(m, 20513360, k)
	a = m.M
	a0 = ek
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	bY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bY < 1073741824 {
		b0 = a1
		b1 = a0
		b2 = bY
		goto o
	}
	n = a1
b:
	m.G0 = k + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if er&32 != 0 {
		goto aK
	}
	if a4 == 20193232 {
		goto aL
	}
	es = Fn2627(m, a4, 20193232)
	a = m.M
	if es == 0 {
		goto aM
	}
aL:
	et = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, et, 16792923)
	a = m.M
	aq = -1
p:
	if -1 < aq {
		goto q
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = ew + 88
	ar = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ev
	if ar == 0 {
		goto aN
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ey = *(*int32)(unsafe.Add(a, _consts[22]))
	if ey == 2 {
		goto aO
	}
	ez = 0
	eA = m.G0
	F = eA - 16
	m.G0 = F
	b7 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ez
	b8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b + 367
	eB = *(*int32)(unsafe.Add(a, _consts[22]))
	if eB != 2 {
		goto aP
	}
	Fn4273(m, b8)
	a = m.M
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b7
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eD == eC {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = F + 16
aO:
	eE = *(*int32)(unsafe.Add(a, _consts[25]))
	if ex == eE {
		goto aQ
	}
	as = b + 328
	b9 = 0
	eF = m.G0
	ca = 48
	g = eF - ca
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(b9)
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(eG)
	Fn11411(m, g+36, g+47)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(as))) = gB
	m.G0 = g + ca
	gC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gF
q:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto s
	}
	Fn2144(m, n)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto t
	}
	Fn2144(m, t)
	a = m.M
t:
	if 0 <= aq {
		goto aR
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = gJ
a:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto u
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h5
	de = 1
aS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = de
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = f0 + -1
aT:
	m.G0 = b + 368
	return
aU:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8570(m, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8570(m, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8570(m, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = h1
	goto a
aQ:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = hX
	goto a
as:
	Fn8570(m, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	fZ = m.G0
	l = fZ - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 367
	dj = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dj)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dj)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	C = b + 64
	ak = Fn12722(m, 8)
	a = m.M
	if ak != 0 {
		goto a4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = gm
	goto a
af:
	A = b + 32
	af = Fn12722(m, 8)
	a = m.M
	if af != 0 {
		goto a5
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 256
	dI = Fn8815(m, b+320, 19766285, 24)
	a = m.M
	if dI != 0 {
		goto a3
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dJ
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f9
	ae = Fn12723(m, 12)
	a = m.M
	if ae == 0 {
		goto a2
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dK
	ga = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(ae))) = ga
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv
	goto aT
U:
	bd = S + 1
	goto V
W:
	be = Fn4220(m, 20190240)
	a = m.M
	if be != 0 {
		o = be
		goto X
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto Y
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bn + 1
a6:
	bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo + 1
a7:
	dv = Fn1792(m, c, q, aa)
	a = m.M
	ab = dv
	goto c
ae:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ab = -1
	goto c
ah:
	Fn11406(m, z+4)
	a = m.M
	goto e
a5:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(af))) = 19765396
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bw)
	goto d
am:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB + 1
a9:
	dO = Fn1792(m, c, r, ag)
	a = m.M
	ah = dO
	goto g
ao:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ah = -1
	goto g
ar:
	Fn11406(m, B+4)
	a = m.M
	goto i
a4:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bH)
	goto h
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bL + 1
ba:
	bM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bM + 1
bb:
	d4 = Fn1792(m, c, s, al)
	a = m.M
	am = d4
	goto k
ay:
	Fn4147(m, 16960634, 2799)
	a = m.M
	am = -1
	goto k
az:
	E = b + 96
	ap = Fn12722(m, 8)
	a = m.M
	if ap != 0 {
		goto bc
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn11406(m, D+4)
	a = m.M
	goto m
bc:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ap))) = 19765396
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bS)
	goto l
aI:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	b3 = Fn3049(m, ep, eq)
	a = m.M
	if b3 != 0 {
		n = b3
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 1
	eo = *(*int32)(unsafe.Add(a, uint32(b1)))
	n = eo
	goto b
aH:
	el = 0
	gx = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = gx
	em = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if em == 2 {
		a2 = 20513380
		goto bd
	}
	en = Fn8648(m, 20513376, k)
	a = m.M
	a2 = en
bd:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= bZ {
		n = a3
		goto b
	}
	b0 = a3
	b1 = a2
	b2 = bZ
	goto o
aF:
	bX = bW ^ -2147483648
	goto aG
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b4 + 1
be:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b5 + 1
bf:
	eu = Fn1792(m, c, t, n)
	a = m.M
	aq = eu
	goto p
aM:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aq = -1
	goto p
aN:
	G = b + 128
	at = Fn12722(m, 8)
	a = m.M
	if at != 0 {
		goto bg
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn11406(m, F+4)
	a = m.M
	goto r
bg:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(at))) = 19765396
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cb)
	goto q
aR:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	ch = 0
	u = Fn3050(m, 19592976, 8, 1, ch, ch)
	a = m.M
	if u == 0 {
		goto a1
	}
	if cg&255 == 2 {
		goto bh
	}
	if cg&1 != 0 {
		goto bi
	}
	au = 20150632
bj:
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if ci < 1073741824 {
		a5 = au
		cl = ci
		goto v
	}
	p = au
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if eH&32 != 0 {
		goto bk
	}
	if a6 == 20193232 {
		goto bl
	}
	eI = Fn2627(m, a6, 20193232)
	a = m.M
	if eI == 0 {
		goto bm
	}
bl:
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, eJ, 16792923)
	a = m.M
	av = -1
x:
	if -1 < av {
		goto y
	}
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	co = eM + 88
	aw = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = eL
	if aw == 0 {
		goto bn
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eO = *(*int32)(unsafe.Add(a, _consts[22]))
	if eO == 2 {
		goto bo
	}
	eP = 0
	eQ = m.G0
	H = eQ - 16
	m.G0 = H
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eP
	cq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b + 367
	eR = *(*int32)(unsafe.Add(a, _consts[22]))
	if eR != 2 {
		goto bp
	}
	Fn4273(m, cq)
	a = m.M
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cp
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eT == eS {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = H + 16
bo:
	eU = *(*int32)(unsafe.Add(a, _consts[25]))
	if eN == eU {
		goto a0
	}
	ax = b + 328
	cr = 0
	eV = m.G0
	cs = 48
	h = eV - cs
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(cr)
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eW)
	Fn11411(m, h+36, h+47)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(ax))) = gN
	m.G0 = h + cs
	gO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gR
y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto A
	}
	Fn2144(m, p)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto B
	}
	Fn2144(m, u)
	a = m.M
B:
	if -1 < av {
		goto bq
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = gV
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cl + 1
	p = a5
	goto w
bh:
	cj = 20198636
	ck = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < ck {
		p = cj
		goto w
	}
	a5 = cj
	cl = ck
	goto v
bi:
	au = 20150616
	goto bj
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cm + 1
br:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cn + 1
bs:
	eK = Fn1792(m, c, u, p)
	a = m.M
	av = eK
	goto x
bm:
	Fn4147(m, 16960634, 2799)
	a = m.M
	av = -1
	goto x
bn:
	I = b + 160
	ay = Fn12722(m, 8)
	a = m.M
	if ay != 0 {
		goto bt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn11406(m, H+4)
	a = m.M
	goto z
bt:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ay))) = 19765396
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ct)
	goto y
bq:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cy = 0
	v = Fn3050(m, 19592984, 13, 1, cy, cy)
	a = m.M
	if v == 0 {
		goto aZ
	}
	if eX&1 != 0 {
		goto bu
	}
	az = 20150632
bv:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if eY&32 != 0 {
		goto bw
	}
	if a7 == 20193232 {
		goto bx
	}
	eZ = Fn2627(m, a7, 20193232)
	a = m.M
	if eZ == 0 {
		goto by
	}
bx:
	e0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, e0, 16792923)
	a = m.M
	aA = -1
C:
	if -1 < aA {
		goto D
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = e3 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = e2
	if aB == 0 {
		goto bz
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e5 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e5 == 2 {
		goto bA
	}
	e6 = 0
	e7 = m.G0
	J = e7 - 16
	m.G0 = J
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = e6
	cD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b + 367
	e8 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e8 != 2 {
		goto bB
	}
	Fn4273(m, cD)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cC
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if fa == e9 {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = J + 16
bA:
	fb = *(*int32)(unsafe.Add(a, _consts[25]))
	if e4 == fb {
		goto aY
	}
	aC = b + 328
	cE = 0
	fc = m.G0
	cF = 48
	i = fc - cF
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cE)
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(fd)
	Fn11411(m, i+36, i+47)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(aC))) = gZ
	m.G0 = i + cF
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g3
D:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto F
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto F
	}
	Fn2144(m, v)
	a = m.M
F:
	if -1 < aA {
		goto bC
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = g7
	goto a
bu:
	az = 20150616
	goto bv
bw:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cz + 1
bD:
	cA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cA + 1
bE:
	e1 = Fn1792(m, c, v, az)
	a = m.M
	aA = e1
	goto C
by:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aA = -1
	goto C
bz:
	K = b + 192
	aD = Fn12722(m, 8)
	a = m.M
	if aD != 0 {
		goto bF
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn11406(m, J+4)
	a = m.M
	goto E
bF:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aD))) = 19765396
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cG)
	goto D
bC:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	cJ = 0
	w = Fn3050(m, 19592997, 16, 1, cJ, cJ)
	a = m.M
	if w == 0 {
		goto aX
	}
	if fe&1 != 0 {
		goto bG
	}
	aE = 20150632
bH:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if ff&32 != 0 {
		goto bI
	}
	if a8 == 20193232 {
		goto bJ
	}
	fg = Fn2627(m, a8, 20193232)
	a = m.M
	if fg == 0 {
		goto bK
	}
bJ:
	fh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fh, 16792923)
	a = m.M
	aF = -1
G:
	if -1 < aF {
		goto H
	}
	fj = 0
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = fk + 88
	aG = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fj
	if aG == 0 {
		goto bL
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fm = *(*int32)(unsafe.Add(a, _consts[22]))
	if fm == 2 {
		goto bM
	}
	fn = 0
	fo = m.G0
	L = fo - 16
	m.G0 = L
	cN = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fn
	cO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b + 367
	fp = *(*int32)(unsafe.Add(a, _consts[22]))
	if fp != 2 {
		goto bN
	}
	Fn4273(m, cO)
	a = m.M
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cN
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if fr == fq {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = L + 16
bM:
	fs = *(*int32)(unsafe.Add(a, _consts[25]))
	if fl == fs {
		goto aW
	}
	aH = b + 328
	cP = 0
	ft = m.G0
	cQ = 48
	j = ft - cQ
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cP)
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(fu)
	Fn11411(m, j+36, j+47)
	a = m.M
	g8 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(aH))) = hb
	m.G0 = j + cQ
	hc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hf
H:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT != 0 {
		goto J
	}
	Fn2144(m, w)
	a = m.M
J:
	if -1 < aF {
		goto bO
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = hj
	goto a
bG:
	aE = 20150616
	goto bH
bI:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cK + 1
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cL + 1
bQ:
	fi = Fn1792(m, c, w, aE)
	a = m.M
	aF = fi
	goto G
bK:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aF = -1
	goto G
bL:
	N = b + 224
	aI = Fn12722(m, 8)
	a = m.M
	if aI != 0 {
		goto bR
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn11406(m, L+4)
	a = m.M
	goto I
bR:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aI))) = 19765396
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cR)
	goto H
bO:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	cU = 0
	x = Fn3050(m, 19593013, 12, 1, cU, cU)
	a = m.M
	if x == 0 {
		goto aV
	}
	if fv&1 != 0 {
		goto bS
	}
	aJ = 20150632
bT:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+87))))
	if fw&32 != 0 {
		goto bU
	}
	if a9 == 20193232 {
		goto bV
	}
	fx = Fn2627(m, a9, 20193232)
	a = m.M
	if fx == 0 {
		goto bW
	}
bV:
	fy = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fy, 16792923)
	a = m.M
	aK = -1
K:
	if -1 < aK {
		goto L
	}
	fA = m.G0
	ba = fA - 16
	m.G0 = ba
	aL = Fn4125(m)
	a = m.M
	if aL == 0 {
		df = 0
		goto bX
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fC = *(*int32)(unsafe.Add(a, _consts[22]))
	if fC == 2 {
		goto bY
	}
	Fn8564(m, ba+15)
	a = m.M
bY:
	fD = *(*int32)(unsafe.Add(a, _consts[25]))
	if fB == fD {
		goto bZ
	}
	Fn8565(m, b+328, aL)
	a = m.M
	df = 1
bX:
	*(*int64)(unsafe.Add(a, uint32(b+320))) = df
	m.G0 = ba + 16
	hk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if hk != 1 {
		goto b0
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ho
L:
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto M
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto M
	}
	Fn2144(m, x)
	a = m.M
M:
	if -1 < aK {
		goto b1
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = hs
	goto a
bS:
	aJ = 20150616
	goto bT
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cV + 1
b2:
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cW {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cW + 1
b3:
	fz = Fn1792(m, c, x, aJ)
	a = m.M
	aK = fz
	goto K
bW:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aK = -1
	goto K
bZ:
	Fn8570(m, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	O = b + 256
	aM = Fn12722(m, 8)
	a = m.M
	if aM != 0 {
		goto b4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	goto L
b4:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aM))) = 19765396
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+28)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cX)
	goto b5
b1:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	c0 = 0
	y = Fn3050(m, 19593025, 23, 1, c0, c0)
	a = m.M
	if y == 0 {
		goto aU
	}
	if fE&1 != 0 {
		goto b6
	}
	aN = 20150632
b7:
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if fF&32 != 0 {
		goto b8
	}
	if bb == 20193232 {
		goto b9
	}
	fG = Fn2627(m, bb, 20193232)
	a = m.M
	if fG == 0 {
		goto ca
	}
b9:
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fH, 16792923)
	a = m.M
	aO = -1
N:
	if -1 < aO {
		goto O
	}
	fJ = m.G0
	bc = fJ - 16
	m.G0 = bc
	aP = Fn4125(m)
	a = m.M
	if aP == 0 {
		dg = 0
		goto cb
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fL = *(*int32)(unsafe.Add(a, _consts[22]))
	if fL == 2 {
		goto cc
	}
	Fn8564(m, bc+15)
	a = m.M
cc:
	fM = *(*int32)(unsafe.Add(a, _consts[25]))
	if fK == fM {
		goto cd
	}
	Fn8565(m, b+328, aP)
	a = m.M
	dg = 1
cb:
	*(*int64)(unsafe.Add(a, uint32(b+320))) = dg
	m.G0 = bc + 16
	ht = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if ht != 1 {
		goto ce
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hx
O:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c4 {
		goto P
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c5
	if c5 != 0 {
		goto P
	}
	Fn2144(m, y)
	a = m.M
P:
	if -1 < aO {
		goto cf
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = hB
	goto a
b6:
	aN = 20150616
	goto b7
b8:
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c1 + 1
cg:
	c2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c2 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c2 + 1
ch:
	fI = Fn1792(m, c, y, aN)
	a = m.M
	aO = fI
	goto N
ca:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aO = -1
	goto N
cd:
	Fn8570(m, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	P = b + 288
	aQ = Fn12722(m, 8)
	a = m.M
	if aQ != 0 {
		goto ci
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	goto O
ci:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 19765396
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(c3)
	goto cj
cf:
	T = b + 320
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	fO = m.G0
	Q = fO - 48
	m.G0 = Q
	U = Fn3049(m, 19593048, 10)
	a = m.M
	if U == 0 {
		goto ck
	}
	if fN != 0 {
		goto cl
	}
	c6 = 20150632
cm:
	fP = Fn1807(m, c, U, c6)
	a = m.M
	if -1 < fP {
		dh = 0
		goto cn
	}
	aR = Fn4125(m)
	a = m.M
	if aR == 0 {
		goto co
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fR = *(*int32)(unsafe.Add(a, _consts[22]))
	if fR == 2 {
		goto cp
	}
	Fn8564(m, Q+47)
	a = m.M
cp:
	fS = *(*int32)(unsafe.Add(a, _consts[25]))
	if fQ == fS {
		goto cq
	}
	Fn8565(m, Q+8, aR)
	a = m.M
cr:
	aS = Q + 8
	hC = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = hF
	dh = 1
cn:
	*(*int64)(unsafe.Add(a, uint32(T))) = dh
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto Q
	}
	Fn2144(m, U)
	a = m.M
Q:
	m.G0 = Q + 48
	hG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if hG != 1 {
		goto cs
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = hK
	goto a
cq:
	Fn8570(m, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	c6 = 20150616
	goto cm
co:
	Fn8566(m, Q+8)
	a = m.M
	goto cr
cs:
	V = b + 320
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	fU = m.G0
	R = fU - 48
	m.G0 = R
	W = Fn3049(m, 19593074, 16)
	a = m.M
	if W == 0 {
		goto ct
	}
	if fT != 0 {
		goto cu
	}
	c9 = 20150632
cv:
	fV = Fn1807(m, c, W, c9)
	a = m.M
	if -1 < fV {
		di = 0
		goto cw
	}
	aT = Fn4125(m)
	a = m.M
	if aT == 0 {
		goto cx
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fX = *(*int32)(unsafe.Add(a, _consts[22]))
	if fX == 2 {
		goto cy
	}
	Fn8564(m, R+47)
	a = m.M
cy:
	fY = *(*int32)(unsafe.Add(a, _consts[25]))
	if fW == fY {
		goto cz
	}
	Fn8565(m, R+8, aT)
	a = m.M
cA:
	aU = R + 8
	hL = *(*int64)(unsafe.Add(a, uint32(aU)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = hO
	di = 1
cw:
	*(*int64)(unsafe.Add(a, uint32(V))) = di
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < da {
		goto R
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = db
	if db != 0 {
		goto R
	}
	Fn2144(m, W)
	a = m.M
R:
	m.G0 = R + 48
	hP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if hP != 1 {
		goto cB
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = hT
	goto a
cz:
	Fn8570(m, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	c9 = 20150616
	goto cv
cx:
	Fn8566(m, R+8)
	a = m.M
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	de = 0
	goto aS
}
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, aW, Q, i, aX, aY, aZ, R, S, eb, s, b, p, ec, ed, aE int32
	var a0, aF, ee, a1, ak, a2, a3, h, aG, j, a4, aH, c, D, a5, n int32
	var a6, T, al, ef, d, a7, a8, a9, ba, bb, bc, bd, be, t, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, u, v int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var w, x, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, y, z, b1, b2, am, eg, e, b3, b4, b5, J, E, K, b6 int32
	var F, b7, b8, b9, ca, cb, cc, cd, ce, cf, an, eh, f, cg, aI, aJ int32
	var ch, ci, ei, cj, ck, q, aK, U, cl, V, G, cm, aL, o, ao, aM int32
	var cn, ap, aN, ej, co, ek, cp, r, cq, aq, cr, cs, W, ar, X, as int32
	var at, Y, el, au, ct, em, cu, en, cv, eo, cw, aO, cx, cy, aP, av int32
	var cz, aQ, aw, ax, ep, cA, eq, cB, er, cC, es, cD, et, A, H, Z int32
	var L, N, aR, aa, I, ab, O, ac, ad, ae, af, cE, cF, cG, cH, cI int32
	var P, aS, eu, cJ, cK, cL, aT, ev, cM, cN, ew, ag, cO, ah, ai, aj int32
	var k, l, ay, az, ex, g, ey, B, ez int32
	var cP, aA, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, eA, c9, eB, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, eC, dr, eD, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, eE, dJ, eF int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, eG, d1, eH, aB, d2, d3, aC, d4, d5, d6, d7, C, d8, aU, aD int64
	var d9, ea int64
	aV = 3
	aW = l3 + aV
	Q = int32(uint32(aW) >> 2)
	i = Q * aV
	if Q == 0 {
		s = 1
		goto x
	}
	aX = 1
	if i != 0 {
		goto y
	}
	R = 0
r:
	S = Fn12723(m, R)
	a = m.M
	if S == 0 {
		goto m
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(S+-4))))
	if eb&3 == 0 {
		goto m
	}
	if R == 0 {
		goto m
	}
	base.MemoryFill(m, S, int32(0), R)
m:
	if S == 0 {
		goto z
	}
	s = S
x:
	b = l1 + 67
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+323)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aE = l3 & 3
	if aE != 1 {
		goto n
	}
	a0 = l3 + -1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+a0))))
	if aF == p&255 {
		goto n
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+aF))))
	if ee != 255 {
		goto n
	}
	C = base.I64_extend_i32_u(aF)<<8 | base.I64_extend_i32_u(a0)<<32
f:
	d8 = 255
	if C&d8 == d8 {
		goto h
	}
	aU = C
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aU
	if Q != 0 {
		Fn12726(m, s)
		a = m.M
	}
	return
h:
	ey = m.G0
	B = ey - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 139
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19580185
	ez = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(ez)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19580256
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn11145(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ay = 0
	az = 19624304
	ex = m.G0
	g = ex - 32
	m.G0 = g
	if uint32(l3) < uint32(ay) {
		goto B
	}
	if uint32(l3) < uint32(j) {
		goto C
	}
	aD = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ay) <= uint32(j) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aD | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aD | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a1 = l3 - aE
	if uint32(l3) < uint32(a1) {
		goto E
	}
	ak = a1
F:
	a2 = ak + -4
	if uint32(ak) < uint32(a2) {
		goto G
	}
	a3 = a2
H:
	if aE != 0 {
		goto I
	}
	h = a3
J:
	aG = int32(uint32(h) >> 2)
	if uint32(Q) < uint32(aG) {
		goto h
	}
	j = h & 2147483616
	if uint32(l3) < uint32(j) {
		goto A
	}
	if j == 0 {
		goto t
	}
	a4 = int32(uint32(aW) >> 5)
	aH = 0
	c = l2
	D = aH
	a5 = aH - h&-32
	n = aH
K:
	if a4 != n {
		goto L
	}
	a6 = 24
	T = a4*a6 + a6
	al = 19624288
	ef = m.G0
	d = ef - 32
	m.G0 = d
	if uint32(i) < uint32(D) {
		goto M
	}
	if uint32(i) < uint32(T) {
		goto N
	}
	aA = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(D) <= uint32(T) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cP = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(aX)
	aY = base.I32_wrap_i64(cP)
	if uint32(aX|i) < 65536 {
		R = aY
		goto r
	}
	if base.I32_wrap_i64(int64(uint64(cP)>>32)) != 0 {
		goto P
	}
	aZ = aY
Q:
	R = aZ
	goto r
P:
	aZ = -1
	goto Q
E:
	ak = 0
	goto F
G:
	a3 = 0
	goto H
I:
	h = ak
	goto J
a:
	C = base.I64_extend_i32_u(k)<<8 | base.I64_extend_i32_u(l)<<32
	goto f
R:
	b4 = h & 28
	if b4 == 0 {
		goto u
	}
	b5 = 0
	J = b5
	E = int32(uint32(h)>>5) * 24
	K = l2 + j
	b6 = b5 - b4
S:
	F = E + 3
	if uint32(i) < uint32(F) {
		goto T
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+b7))))
	if b8 == 255 {
		goto U
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+b9))))
	if ca != 255 {
		goto V
	}
	k = b9
	l = J<<2 + j | 1
	goto a
W:
	k = bd
	l = n<<5 | 6
	goto a
X:
	b3 = 5
	k = bc
	l = n<<(uint(b3)%32) | b3
	goto a
Y:
	k = bb
	l = n<<5 | 4
	goto a
Z:
	k = ba
	l = n<<5 | 3
	goto a
aa:
	k = a9
	l = n<<5 | 2
	goto a
ab:
	k = a8
	l = n<<5 | 1
	goto a
t:
	if uint32(h) <= uint32(l3) {
		goto R
	}
	am = 19624272
	eg = m.G0
	e = eg - 32
	m.G0 = e
	if uint32(l3) < uint32(j) {
		goto ac
	}
	if uint32(l3) < uint32(h) {
		goto ad
	}
	aB = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(j) <= uint32(h) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto t
L:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(b+a7))))
	if cS == 255 {
		goto ag
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(b+a8))))
	if cT == 255 {
		goto ab
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(b+a9))))
	if cU == 255 {
		goto aa
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(b+ba))))
	if cV == 255 {
		goto Z
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(b+bb))))
	if cW == 255 {
		goto Y
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(b+bc))))
	if cX == 255 {
		goto X
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(b+bd))))
	if cY == 255 {
		goto W
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(b+be))))
	if cZ != 255 {
		goto ah
	}
	k = be
	l = n<<5 | 7
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	cR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cR | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cR | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	cQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cQ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cQ | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	t = s + D
	c0 = cT<<52 | cS<<58
	c1 = c0 | cU<<46
	c2 = 40
	c3 = c1 | cV<<(uint(c2)%64) | cW<<34
	c4 = c3 | cX<<28
	c5 = 8
	c6 = 4278190080
	c7 = 24
	c8 = 16711680
	eA = int64(uint64(c4)>>(uint(c5)%64))&c6 | int64(uint64(c3)>>(uint(c7)%64))&c8 | (int64(uint64(c1)>>(uint(c2)%64))&65280 | int64(uint64(c0)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(eA)
	c9 = c4 | cY<<22 | cZ<<16
	eB = int64(uint64(c9&c8<<(uint(c7)%64)|c9&c6<<(uint(c5)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+4))) = uint16(eB)
	bf = 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+bf))))
	da = int64(*(*uint8)(unsafe.Add(a, uint32(b+bg))))
	if da == 255 {
		u = bg
		v = bf
		goto b
	}
	bh = 9
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh))))
	db = int64(*(*uint8)(unsafe.Add(a, uint32(b+bi))))
	if db == 255 {
		u = bi
		v = bh
		goto b
	}
	bj = 10
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+bj))))
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(b+bk))))
	if dc == 255 {
		u = bk
		v = bj
		goto b
	}
	bl = 11
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+bl))))
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(b+bm))))
	if dd == 255 {
		u = bm
		v = bl
		goto b
	}
	bn = 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+bn))))
	de = int64(*(*uint8)(unsafe.Add(a, uint32(b+bo))))
	if de == 255 {
		u = bo
		v = bn
		goto b
	}
	bp = 13
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+bp))))
	df = int64(*(*uint8)(unsafe.Add(a, uint32(b+bq))))
	if df == 255 {
		u = bq
		v = bp
		goto b
	}
	br = 14
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c+br))))
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(b+bs))))
	if dg == 255 {
		u = bs
		v = br
		goto b
	}
	bt = 15
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+bt))))
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(b+bu))))
	if dh != 255 {
		goto ai
	}
	u = bu
	v = bt
b:
	k = u
	l = v | n<<5
	goto a
ag:
	k = a7
	l = n << 5
	goto a
ai:
	di = db<<52 | da<<58
	dj = di | dc<<46
	dk = 40
	dl = dj | dd<<(uint(dk)%64) | de<<34
	dm = dl | df<<28
	dn = 8
	do = 4278190080
	dp = 24
	dq = 16711680
	eC = int64(uint64(dm)>>(uint(dn)%64))&do | int64(uint64(dl)>>(uint(dp)%64))&dq | (int64(uint64(dj)>>(uint(dk)%64))&65280 | int64(uint64(di)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t+6))) = uint32(eC)
	dr = dm | dg<<22 | dh<<16
	eD = int64(uint64(dr&dq<<(uint(dp)%64)|dr&do<<(uint(dn)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+10))) = uint16(eD)
	bv = 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+bv))))
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(b+bw))))
	if ds == 255 {
		w = bw
		x = bv
		goto c
	}
	bx = 17
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+bx))))
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(b+by))))
	if dt == 255 {
		w = by
		x = bx
		goto c
	}
	bz = 18
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+bz))))
	du = int64(*(*uint8)(unsafe.Add(a, uint32(b+bA))))
	if du == 255 {
		w = bA
		x = bz
		goto c
	}
	bB = 19
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+bB))))
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(b+bC))))
	if dv == 255 {
		w = bC
		x = bB
		goto c
	}
	bD = 20
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+bD))))
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(b+bE))))
	if dw == 255 {
		w = bE
		x = bD
		goto c
	}
	bF = 21
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+bF))))
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(b+bG))))
	if dx == 255 {
		w = bG
		x = bF
		goto c
	}
	bH = 22
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+bH))))
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(b+bI))))
	if dy == 255 {
		w = bI
		x = bH
		goto c
	}
	bJ = 23
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+bJ))))
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(b+bK))))
	if dz != 255 {
		goto aj
	}
	w = bK
	x = bJ
c:
	k = w
	l = x | n<<5
	goto a
aj:
	dA = dt<<52 | ds<<58
	dB = dA | du<<46
	dC = 40
	dD = dB | dv<<(uint(dC)%64) | dw<<34
	dE = dD | dx<<28
	dF = 8
	dG = 4278190080
	dH = 24
	dI = 16711680
	eE = int64(uint64(dE)>>(uint(dF)%64))&dG | int64(uint64(dD)>>(uint(dH)%64))&dI | (int64(uint64(dB)>>(uint(dC)%64))&65280 | int64(uint64(dA)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t+12))) = uint32(eE)
	dJ = dE | dy<<22 | dz<<16
	eF = int64(uint64(dJ&dI<<(uint(dH)%64)|dJ&dG<<(uint(dF)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+16))) = uint16(eF)
	bL = 24
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+bL))))
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(b+bM))))
	if dK == 255 {
		y = bM
		z = bL
		goto d
	}
	bN = 25
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+bN))))
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(b+bO))))
	if dL == 255 {
		y = bO
		z = bN
		goto d
	}
	bP = 26
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bP))))
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(b+bQ))))
	if dM == 255 {
		y = bQ
		z = bP
		goto d
	}
	bR = 27
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+bR))))
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(b+bS))))
	if dN == 255 {
		y = bS
		z = bR
		goto d
	}
	bT = 28
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+bT))))
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(b+bU))))
	if dO == 255 {
		y = bU
		z = bT
		goto d
	}
	bV = 29
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+bV))))
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(b+bW))))
	if dP == 255 {
		y = bW
		z = bV
		goto d
	}
	bX = 30
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+bX))))
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(b+bY))))
	if dQ == 255 {
		y = bY
		z = bX
		goto d
	}
	bZ = 31
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+bZ))))
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(b+b0))))
	if dR != 255 {
		goto ak
	}
	y = b0
	z = bZ
d:
	k = y
	l = z | n<<5
	goto a
ak:
	dS = dL<<52 | dK<<58
	dT = dS | dM<<46
	dU = 40
	dV = dT | dN<<(uint(dU)%64) | dO<<34
	dW = dV | dP<<28
	dX = 8
	dY = 4278190080
	dZ = 24
	d0 = 16711680
	eG = int64(uint64(dW)>>(uint(dX)%64))&dY | int64(uint64(dV)>>(uint(dZ)%64))&d0 | (int64(uint64(dT)>>(uint(dU)%64))&65280 | int64(uint64(dS)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t+18))) = uint32(eG)
	d1 = dW | dQ<<22 | dR<<16
	eH = int64(uint64(d1&d0<<(uint(dZ)%64)|d1&dY<<(uint(dX)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+22))) = uint16(eH)
	b1 = 32
	b2 = a5 + b1
	if b2 != 0 {
		c = c + b1
		D = D + 24
		a5 = b2
		n = n + 1
		goto K
	}
	goto af
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	d3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d3 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d3 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	d2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d2 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d2 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if h == l3 {
		goto al
	}
	d6 = base.I64_extend_i32_u(p) & 255
	q = l2 + h
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aK != p&255 {
		goto am
	}
	ah = 0
l:
	C = base.I64_extend_i32_u(ah+h)<<32 | d6<<8
	goto f
an:
	cg = s + E
	aI = 8
	aJ = ca<<20 | b8<<26 | cc<<14 | cf<<(uint(aI)%32)
	ch = 16
	ci = int32(uint32((aJ^base.I32_rotr(aJ, ch))&-16711936)>>(uint(aI)%32)) ^ base.I32_rotr(aJ, aI)
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(ci)
	ei = int32(uint32(ci) >> (uint(ch) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cg+2))) = uint8(ei)
	cj = 4
	ck = b6 + cj
	if ck != 0 {
		J = J + 1
		E = F
		K = K + cj
		b6 = ck
		goto S
	}
	goto u
U:
	k = b7
	l = J<<2 + j
	goto a
T:
	an = 19624256
	eh = m.G0
	f = eh - 32
	m.G0 = f
	if uint32(i) < uint32(E) {
		goto ao
	}
	if uint32(i) < uint32(F) {
		goto ap
	}
	aC = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(E) <= uint32(F) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+cb))))
	if cc == 255 {
		cd = 2
		k = cb
		l = J<<(uint(cd)%32) + j | cd
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b+ce))))
	if cf != 255 {
		goto an
	}
	k = ce
	l = J<<2 + j | 3
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	d5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d5 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d5 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	d4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d4 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d4 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = base.I64_extend_i32_u(ai)<<8 | base.I64_extend_i32_u(aj+h)<<32
	goto f
j:
	switch ec {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	}
v:
	cE = ac<<14 | ad<<8
	cF = ae<<20 | ab<<26
	cG = cE | cF
	cH = I * 6
	if ed&1 != 0 {
		goto at
	}
	if cG<<(uint(cH&24)%32) != 0 {
		goto au
	}
at:
	cI = 3
	P = aG * cI
	aS = int32(uint32(cH) >> (uint(cI) % 32))
	if aS == 0 {
		ag = P
		goto o
	}
	if uint32(Q) <= uint32(aG) {
		goto h
	}
	eu = int32(uint32(cF) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s+P))) = uint8(eu)
	cJ = 1
	cK = P + cJ
	if aS != cJ {
		goto av
	}
	ag = cK
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if uint32(i) < uint32(ag) {
		goto aw
	}
	cO = ag
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cO
	return
p:
	aa = V
	I = cm
	ab = U
	O = aR
	ac = 0
	ad = 0
	ae = G
	af = G
	goto j
g:
	aa = ao
	I = cr
	ab = U
	O = L
	ac = aq
	ad = N
	ae = G
	af = aq
	goto j
k:
	aa = ar
	I = cx
	ab = U
	O = Z
	ac = aq
	ad = aO
	ae = G
	af = aO
	goto j
e:
	C = base.I64_extend_i32_u(H)<<32 | d6<<8
	goto f
ay:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+ao))))
	if aq != 255 {
		goto az
	}
	ai = ao
	aj = 2
	goto i
w:
	C = base.I64_extend_i32_u(cq+h)<<32 | 1
	goto f
al:
	r = 0
	if l3 == r {
		aa = r
		I = r
		ab = r
		O = r
		ac = r
		ad = r
		ae = r
		af = r
		goto j
	}
	cq = r
	goto w
am:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+aK))))
	if U == 255 {
		ai = aK
		aj = 0
		goto i
	}
	cl = 1
	if h+cl == l3 {
		cq = cl
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if V == p&255 {
		ah = 1
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+V))))
	if G == 255 {
		ai = V
		aj = 1
		goto i
	}
	cm = 2
	aL = h + cm
	if aL == l3 {
		aR = 0
		goto p
	}
	o = l2 + l3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if ao != p&255 {
		goto ay
	}
	aM = o - (q + 2)
	if h+3 == l3 {
		aR = aM
		goto p
	}
	cn = p & 255
	ap = 3
aA:
	aN = q + ap
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ej != cn {
		H = aL
		goto e
	}
	co = aN + 1
	if co == o {
		aR = aM
		goto p
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if ek != cn {
		H = aL
		goto e
	}
	if ap != -1 {
		goto aB
	}
	ah = 0
	goto l
aC:
	aa = V
	I = 2
	ab = U
	O = aM
	ac = 0
	ad = 0
	ae = G
	af = G
	goto j
aB:
	cp = 2
	if aN+cp != o {
		ap = ap + cp
		goto aA
	}
	goto aC
az:
	cr = 3
	cs = 0
	W = h + cr
	if W == l3 {
		L = 0
		N = cs
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if ar != p&255 {
		goto aD
	}
	X = o - (q + 3)
	if h+4 == l3 {
		L = X
		N = cs
		goto g
	}
	as = p & 255
	at = 4
aE:
	Y = q + at
	el = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if el != as {
		H = W
		goto e
	}
	if at != 0 {
		goto aF
	}
	ah = 0
	goto l
aD:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+ar))))
	if aO != 255 {
		goto aG
	}
	ai = ar
	aj = 3
	goto i
aF:
	au = 0
	ct = Y + 1
	if ct == o {
		L = X
		N = au
		goto g
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if em != as {
		H = W
		goto e
	}
	cu = Y + 2
	if cu == o {
		L = X
		N = au
		goto g
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if en != as {
		H = W
		goto e
	}
	cv = Y + 3
	if cv == o {
		L = X
		N = au
		goto g
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if eo != as {
		H = W
		goto e
	}
	cw = 4
	if Y+cw == o {
		L = X
		N = au
		goto g
	}
	at = at + cw
	goto aE
aG:
	cx = 4
	if h+cx == l3 {
		Z = 0
		goto k
	}
	cy = q + 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if aP != p&255 {
		goto aH
	}
	av = o - cy
	cz = 5
	if h+cz == l3 {
		Z = av
		goto k
	}
	aQ = p & 255
	aw = cz
aI:
	ax = q + aw
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ep != aQ {
		goto q
	}
	cA = ax + 1
	if cA == o {
		Z = av
		goto k
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if eq != aQ {
		goto q
	}
	cB = ax + 2
	if cB == o {
		Z = av
		goto k
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if er != aQ {
		goto q
	}
	if aw != -2 {
		goto aJ
	}
	ah = 0
	goto l
q:
	H = h + 4
	goto e
aH:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b+aP))))
	if es != 255 {
		goto aK
	}
	ai = aP
	aj = 4
	goto i
aJ:
	cC = 3
	if ax+cC == o {
		Z = av
		goto k
	}
	aw = aw + cC
	goto aI
aK:
	cD = 4
	et = m.G0
	A = et - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cD
	d7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d7 | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d7 | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19624240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if O == 0 {
		goto v
	}
	aU = 3
	goto s
ar:
	if (I+O)&3 == 0 {
		goto v
	}
	aU = 3
	goto s
au:
	C = base.I64_extend_i32_u(af)<<16 | base.I64_extend_i32_u(h+I+-1)<<32 | base.I64_extend_i32_u(aa)<<8 | 2
	goto f
av:
	cL = i - P
	if uint32(i) < uint32(cL) {
		goto aL
	}
	aT = cL
aM:
	if aT == 1 {
		goto h
	}
	ev = int32(uint32(cG) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s+cK))) = uint8(ev)
	cM = 2
	cN = P + cM
	if aS != cM {
		goto aN
	}
	ag = cN
	goto o
aL:
	aT = 0
	goto aM
aN:
	if aT == 2 {
		goto h
	}
	ew = int32(uint32(cE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(s+cN))) = uint8(ew)
	ag = P + 3
	goto o
aw:
	cO = i
	goto ax
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aD | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aD | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	ea = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ea | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ea | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	d9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = d9 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = d9 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eE, eF, b, eG, eH, bt, eI, eJ, B, bu, bv, eK, eL, eM, eN, bw int32
	var t, eO, eP, bx, eQ, eR, eS, by, eT, eU, C, bz, bA, eV, eW, eX int32
	var eY, bB, eZ, N, e0, e1, e2, bC, e3, e4, D, bD, bE, e5, e6, e7 int32
	var e8, bF, e9, fa, x, fb, fc, fd, bG, fe, ff, E, bH, bI, fg, fh int32
	var fi, fj, a5, l, bJ, fk, d, fl, bK, as, fm, at, fn, fo, fp, au int32
	var fq, bL, bM, bN, fr, fs, ft, fu, bO, fv, fw, F, bP, bQ, fx, fy int32
	var fz, fA, bR, fB, p, fC, fD, bS, av, fE, fF, fG, fH, O, bT, bU int32
	var fI, fJ, fK, fL, aw, bV, fM, bW, j, fN, fO, fP, fQ, P, ax, bX int32
	var ay, k, fR, A, fS, fT, bY, bZ, az, b0, b1, b2, a6, G, aA, a7 int32
	var a8, fU, b3, b4, fV, fW, Q, a9, b5, fX, b6, b7, b8, b9, ca, fY int32
	var fZ, cb, cc, cd, ce, f0, ba, H, I, f1, f2, f3, cf, f4, f5, J int32
	var cg, ch, f6, f7, f8, f9, bb, u, ci, ga, n, gb, cj, aB, gc, gd int32
	var ge, aC, R, Z, gf, o, S, gg, ck, cl, f, gh, gi, gj, cm, gk int32
	var gl, K, cn, co, gm, gn, gp, gq, cp, q, gr, cq, gs, g, cr, aD int32
	var gt, aE, gu, gv, gw, gx, aF, gy, gz, cs, ct, cu, gA, cv, cw, aa int32
	var cx, cy, cz, cA, gB, gC, gD, T, gE, gF, bc, bd, cB, gG, ab, gH int32
	var gI, U, gJ, gK, cC, gL, V, gM, gN, c, gO, gP, cD, gQ, cE, gR int32
	var cF, gS, gT, gU, aG, cG, cH, cI, e, gV, cJ, cK, cL, be, aH, gW int32
	var gX, cM, cN, cO, gY, ac, gZ, g0, cP, cQ, cR, bf, g1, y, g2, g3 int32
	var W, g4, g5, cS, cT, g6, z, g7, cU, g8, g9, bg, ad, ha, hb, cV int32
	var cW, cX, cY, cZ, bh, aI, hc, hd, c0, c1, c2, he, ae, hf, hg, c3 int32
	var c4, hh, aJ, hi, c5, c6, c7, af, c8, v, bi, bj, hj, ag, c9, hk int32
	var da, bk, db, hl, hm, aK, hn, ah, ho, hp, dc, dd, de, df, dg, bl int32
	var aL, hq, hr, dh, di, dj, hs, ai, ht, hu, dk, dl, hv, aM, hw, dm int32
	var dn, do, aj, dp, w, bm, aN, hx, L, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, bn, ak, hH, hI, dq, dr, ds, dt, du, bo, aO, hJ, hK, dv int32
	var dw, dx, hL, al, hM, hN, dy, dz, hO, aP, hP, dA, dB, dC, hQ, r int32
	var hR, hS, X, hT, hU, dD, hV, dE, hW, h, dF, aQ, hX, aR, hY, hZ int32
	var h0, h1, aS, h2, h3, dG, dH, dI, h4, am, h5, h6, dJ, dK, dL, dM int32
	var dN, bp, aT, h7, h8, dO, dP, dQ, h9, an, ia, ib, dR, dS, ic, aU int32
	var id, dT, dU, dV, dW, dX, s, ie, ig, Y, ih, ii, dY, ij, dZ, ik int32
	var i, d0, aV, il, aW, im, in, io, ip, aX, iq, ir, d1, d2, d3, is int32
	var ao, it, iu, d4, d5, d6, d7, d8, bq, aY, iv, iw, d9, ea, eb, ix int32
	var ap, iy, iz, ec, ed, iA, aZ, iB, ee, ef, eg, eh, iC, ei, ej, ek int32
	var a0, el, em, en, eo, ep, a1, eq, er, a2, aq, es, ar, et, eu, br int32
	var a3, bs, ev, ew, ex, ey, ez, eA, eB, a4, eC, eD int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int64
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int64
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int64
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eQ, e0, fb, fs, f1, gh, gC, gH, gM, g2, hR, ie
	eE = 0
	eF = m.G0
	b = eF - 528
	m.G0 = b
	iD = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = iD
	eG = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if eG == 2 {
		bw = 20512220
		goto aq
	}
	eH = 20512216
	bt = b + 144
	eI = 0
	eJ = m.G0
	B = eJ - 32
	m.G0 = B
	bu = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eI
	bv = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bu
	eK = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = eK
	iE = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = iE
	eL = *(*int32)(unsafe.Add(a, _consts[40]))
	if eL != 2 {
		goto ar
	}
	Fn4273(m, bv)
	a = m.M
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bu
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eN == eM {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = B + 32
	bw = 20512220
aq:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(bw)))
	Fn9338(m, b+24, t, eO)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eP != 1 {
		goto as
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 528
	return
ar:
	Fn8670(m, eH, B+8)
	a = m.M
	goto O
as:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	eQ = 0
	iJ = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = iJ
	eR = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if eR == 2 {
		bB = 20512396
		goto at
	}
	eS = 20512392
	by = b + 144
	eT = 0
	eU = m.G0
	C = eU - 32
	m.G0 = C
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = eT
	bA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bz
	eV = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = eV
	iK = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = iK
	eW = *(*int32)(unsafe.Add(a, _consts[42]))
	if eW != 2 {
		goto au
	}
	Fn4273(m, bA)
	a = m.M
	eX = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bz
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if eY == eX {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = C + 32
	bB = 20512396
at:
	Fn9345(m, b+24, t, bB)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eZ != 1 {
		goto av
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a4 == 0 {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		goto c
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		goto c
	}
	Fn2144(m, a4)
	a = m.M
	goto c
au:
	Fn8670(m, eS, C+8)
	a = m.M
	goto P
av:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e0 = 0
	iP = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = iP
	e1 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if e1 == 2 {
		bF = 20512236
		goto aw
	}
	e2 = 20512232
	bC = b + 144
	e3 = 0
	e4 = m.G0
	D = e4 - 32
	m.G0 = D
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = e3
	bE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bD
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = e5
	iQ = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = iQ
	e6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if e6 != 2 {
		goto ax
	}
	Fn4273(m, bE)
	a = m.M
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bD
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if e8 == e7 {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = D + 32
	bF = 20512236
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	Fn10080(m, b+24, t, e9)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fa != 1 {
		goto ay
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto d
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto d
	}
	Fn2144(m, N)
	a = m.M
	goto d
ax:
	Fn8670(m, e2, D+8)
	a = m.M
	goto Q
ay:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fb = 0
	iV = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = iV
	fc = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 527
	if fc == 2 {
		a5 = 20512252
		goto az
	}
	fd = 20512248
	bG = b + 24
	fe = 0
	ff = m.G0
	E = ff - 32
	m.G0 = E
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fe
	bI = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bH
	fg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fg
	iW = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = iW
	fh = *(*int32)(unsafe.Add(a, _consts[46]))
	if fh != 2 {
		goto aA
	}
	Fn4273(m, bI)
	a = m.M
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bH
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if fj == fi {
		goto R
	}
	Fn8563(m)
	a = m.M
R:
	m.G0 = E + 32
	a5 = 20512252
az:
	l = b + 144
	bJ = 0
	fk = m.G0
	d = fk - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	fl = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
	bK = Fn1799(m, t, fl, d+8)
	a = m.M
	if bK < bJ {
		goto aB
	}
	if bK == 0 {
		goto aC
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8810(m, d+8, as)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fm == 0 {
		goto aD
	}
	iX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = i0
	bL = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bN
	if bN != 0 {
		goto g
	}
	Fn2144(m, as)
	a = m.M
g:
	m.G0 = d + 96
	fr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fr != 1 {
		goto aF
	}
	fs = 0
	i6 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i6
	ft = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b + 527
	if ft == 2 {
		bR = 20512268
		goto aG
	}
	fu = 20512264
	bO = b + 468
	fv = 0
	fw = m.G0
	F = fw - 32
	m.G0 = F
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fv
	bQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bP
	fx = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = fx
	i7 = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = i7
	fy = *(*int32)(unsafe.Add(a, _consts[58]))
	if fy != 2 {
		goto aH
	}
	Fn4273(m, bQ)
	a = m.M
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bP
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if fA == fz {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = F + 32
	bR = 20512268
aG:
	fB = *(*int32)(unsafe.Add(a, uint32(bR)))
	p = Fn2167(m, N, fB)
	a = m.M
	if p != 0 {
		goto aI
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = fD + 88
	av = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = fC
	if av == 0 {
		goto aJ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fF = *(*int32)(unsafe.Add(a, _consts[22]))
	if fF == 2 {
		goto aK
	}
	fG = 0
	fH = m.G0
	O = fH - 16
	m.G0 = O
	bT = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = fG
	bU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 527
	fI = *(*int32)(unsafe.Add(a, _consts[22]))
	if fI != 2 {
		goto aL
	}
	Fn4273(m, bU)
	a = m.M
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bT
	fK = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if fK == fJ {
		goto T
	}
	Fn8563(m)
	a = m.M
T:
	m.G0 = O + 16
aK:
	fL = *(*int32)(unsafe.Add(a, _consts[25]))
	if fE == fL {
		goto aM
	}
	aw = b + 488
	bV = 0
	fM = m.G0
	bW = 48
	j = fM - bW
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bV)
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(fN)
	Fn11411(m, j+36, j+47)
	a = m.M
	i8 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(aw))) = jb
	m.G0 = j + bW
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ay = b + 488
	jc = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jf
w:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fV != 1 {
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fW == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+176))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a9 == 0 {
		goto aO
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b5 == 0 {
		goto aP
	}
	m.T0[b5].(func(*base.Module, int32))(m, a9)
	a = m.M
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if fX != 0 {
		Fn12726(m, a9)
		a = m.M
	}
b:
	if x == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cd {
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ce
	if ce == 0 {
		goto U
	}
	goto a
aA:
	Fn8670(m, fd, E+8)
	a = m.M
	goto R
aQ:
	Fn8570(m, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fq
	i5 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = i5
	bL = 0
	goto aE
aC:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(d+4)
	Fn9433(m, b+152, 16780778, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto g
aB:
	at = Fn4125(m)
	a = m.M
	if at == 0 {
		goto aR
	}
	fn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fo = *(*int32)(unsafe.Add(a, _consts[22]))
	if fo == 2 {
		goto aS
	}
	Fn8564(m, d+95)
	a = m.M
aS:
	fp = *(*int32)(unsafe.Add(a, _consts[25]))
	if fn == fp {
		goto aQ
	}
	Fn8565(m, d+56, at)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	au = d + 56
	i1 = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = i4
	goto g
aR:
	Fn8566(m, d+56)
	a = m.M
	goto aT
U:
	Fn2144(m, x)
	a = m.M
	goto a
x:
	f1 = 0
	jo = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = jo
	f2 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 527
	if f2 == 2 {
		bb = 20512284
		goto aU
	}
	f3 = 20512280
	cf = b + 144
	f4 = 0
	f5 = m.G0
	J = f5 - 32
	m.G0 = J
	cg = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = f4
	ch = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ch
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = cg
	f6 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = f6
	jp = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = jp
	f7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if f7 != 2 {
		goto aV
	}
	Fn4273(m, ch)
	a = m.M
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cg
	f9 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if f9 == f8 {
		goto V
	}
	Fn8563(m)
	a = m.M
V:
	m.G0 = J + 32
	bb = 20512284
aU:
	u = b + 24
	ci = 0
	ga = m.G0
	n = ga - 64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bb
	gb = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ci
	cj = Fn1799(m, t, gb, n+8)
	a = m.M
	if cj < ci {
		goto aW
	}
	if cj != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(n+4)
	Fn9433(m, b+32, 16780778, n+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
e:
	m.G0 = n + 64
	gf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gf != 1 {
		goto aY
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
y:
	if I != 0 {
		Fn12726(m, H)
		a = m.M
	}
W:
	if x == 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ey {
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ez != 0 {
		goto a
	}
	goto U
z:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if f0 == 0 {
		ba = b6
		H = b7
		I = b8
		goto x
	}
	Fn9397(m, b+144)
	a = m.M
	ba = b6
	H = b7
	I = b8
	goto x
aM:
	Fn8570(m, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[23]))
	if fY < fZ {
		goto aZ
	}
	Fn8601(m, Q)
	a = m.M
	goto b
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		goto z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		goto z
	}
	Fn2144(m, p)
	a = m.M
	goto z
aI:
	k = b + 24
	fR = m.G0
	A = fR - 48
	m.G0 = A
	fS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+87)))
	if fT&16 != 0 {
		goto a1
	}
	bY = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bY + 1
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ + 1
a3:
	az = Fn12722(m, 8)
	a = m.M
	if az == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(az))) = p
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = az
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(b0)
	a8 = b1
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	m.G0 = A + 48
	fU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fU != 1 {
		goto a0
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jn
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto w
	}
	Fn2144(m, p)
	a = m.M
	goto w
aJ:
	P = b + 488
	ax = Fn12722(m, 8)
	a = m.M
	if ax != 0 {
		goto a5
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ba = fO
	H = fP
	I = fQ
	goto x
aH:
	Fn8670(m, fu, F+8)
	a = m.M
	goto S
aL:
	Fn11406(m, O+4)
	a = m.M
	goto T
a5:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ax))) = 19765396
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bX)
	goto aN
a6:
	Fn8633(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 0
	b2 = Fn3114(m, p, A+44)
	a = m.M
	if b2 == 0 {
		Fn8616(m, A+8)
		a = m.M
		jg = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = jg
		a6 = A + 16
		jh = *(*int64)(unsafe.Add(a, uint32(a6)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = jh
		ji = *(*int64)(unsafe.Add(a, uint32(a6)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = ji
		jj = *(*int64)(unsafe.Add(a, uint32(a6)+16))
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = jj
		a8 = 1
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if G != 0 {
		goto a7
	}
	a7 = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	a8 = 0
	goto X
a7:
	aA = Fn12722(m, G)
	a = m.M
	if aA == 0 {
		goto a6
	}
	if G == 0 {
		a7 = aA
		goto Y
	}
	base.MemoryCopy(m, aA, b2, G)
	a7 = aA
	goto Y
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc
	if cc != 0 {
		goto b
	}
	Fn2144(m, Q)
	a = m.M
	goto b
aV:
	Fn8670(m, f3, J+8)
	a = m.M
	goto V
a8:
	Fn8570(m, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if Z < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	goto e
aW:
	aB = Fn4125(m)
	a = m.M
	if aB == 0 {
		goto ba
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gd = *(*int32)(unsafe.Add(a, _consts[22]))
	if gd == 2 {
		goto bb
	}
	Fn8564(m, n+63)
	a = m.M
bb:
	ge = *(*int32)(unsafe.Add(a, _consts[25]))
	if gc == ge {
		goto a8
	}
	Fn8565(m, n+24, aB)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	aC = n + 24
	jq = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = jt
	goto e
ba:
	Fn8566(m, n+24)
	a = m.M
	goto bc
a9:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = Z + 1
	if Z == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, R)
	a = m.M
	goto e
bd:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	gh = 0
	jC = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = jC
	gi = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 527
	if gi == 2 {
		cp = 20512300
		goto be
	}
	gj = 20512296
	cm = b + 24
	gk = 0
	gl = m.G0
	K = gl - 32
	m.G0 = K
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = gk
	co = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cn
	gm = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = gm
	jD = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = jD
	gn = *(*int32)(unsafe.Add(a, _consts[50]))
	if gn != 2 {
		goto bf
	}
	Fn4273(m, co)
	a = m.M
	gp = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cn
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if gq == gp {
		goto Z
	}
	Fn8563(m)
	a = m.M
Z:
	m.G0 = K + 32
	cp = 20512300
be:
	q = b + 184
	gr = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = 0
	gs = m.G0
	g = gs - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cq
	cr = Fn1799(m, t, gr, g+44)
	a = m.M
	if cr < cq {
		goto bg
	}
	if cr == 0 {
		goto bh
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, aD)
	a = m.M
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gt == 0 {
		goto bi
	}
	jE = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = jH
	cs = 1
bj:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cu
	if cu != 0 {
		goto h
	}
	Fn2144(m, aD)
	a = m.M
h:
	m.G0 = g + 96
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if gA != 1 {
		goto bk
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jP
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cw + -1
	if cw != cv {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn9752(m, aa+8)
	a = m.M
	if aa == -1 {
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cx + -1
	if cx != 1 {
		goto A
	}
	Fn12725(m, aa)
	a = m.M
A:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto aa
	}
	Fn2144(m, o)
	a = m.M
aa:
	ex = 1
bl:
	if I != 0 {
		Fn12726(m, H)
		a = m.M
	}
	if ex == 0 {
		goto d
	}
	goto W
aY:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if bx != 0 {
		goto bm
	}
	S = 0
bn:
	Fn9804(m, b+24, b+12, S, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gg != 1 {
		goto bd
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto y
	}
	Fn2144(m, o)
	a = m.M
	goto y
bm:
	S = b + 8
	goto bn
bf:
	Fn8670(m, gj, K+8)
	a = m.M
	goto Z
bo:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(gz)
	cs = 0
	goto bj
bh:
	gy = 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gy)
	goto h
bg:
	aE = Fn4125(m)
	a = m.M
	if aE == 0 {
		goto bp
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gv = *(*int32)(unsafe.Add(a, _consts[22]))
	if gv == 2 {
		goto bq
	}
	Fn8564(m, g+95)
	a = m.M
bq:
	gw = *(*int32)(unsafe.Add(a, _consts[25]))
	if gu == gw {
		goto bo
	}
	Fn8565(m, g+56, aE)
	a = m.M
br:
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gx)
	aF = g + 56
	jI = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = jL
	goto h
bp:
	Fn8566(m, g+56)
	a = m.M
	goto br
bk:
	cA = 0
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if gB&1 == cA {
		ab = cA
		goto ab
	}
	gC = 20512304
	gD = m.G0
	T = gD - 16
	m.G0 = T
	jQ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = jQ
	gE = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(T))) = T + 15
	if gE != 2 {
		goto bs
	}
	bc = 20512316
bt:
	m.G0 = T + 16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	cB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cB {
		ab = bd
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cB + 1
	gG = *(*int32)(unsafe.Add(a, uint32(bc)))
	ab = gG
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	gH = 20512320
	gI = m.G0
	U = gI - 16
	m.G0 = U
	jR = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = jR
	gJ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(U))) = U + 15
	if gJ != 2 {
		goto bu
	}
	cC = 20512332
bv:
	m.G0 = U + 16
	Fn10088(m, b+224, t, cC)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gL == 0 {
		goto bw
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
bx:
	ac = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if ac == 0 {
		goto i
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[23]))
	if gZ < g0 {
		goto by
	}
	Fn8601(m, ac)
	a = m.M
bz:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + -1
	bf = 1
	if cR == bf {
		goto bA
	}
	a3 = 1
	bs = bf
ac:
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ev {
		goto ad
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		goto ad
	}
	Fn2144(m, o)
	a = m.M
ad:
	if bs != 0 {
		ex = a3
		goto bl
	}
	if a3 == 0 {
		goto d
	}
	goto W
bs:
	gF = Fn8648(m, 20512312, T)
	a = m.M
	bc = gF
	goto bt
bu:
	gK = Fn8648(m, 20512328, U)
	a = m.M
	cC = gK
	goto bv
B:
	a3 = 0
	bs = br
	goto ac
f:
	if v == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto C
	}
	Fn2144(m, v)
	a = m.M
C:
	br = ar
	goto B
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b+132)))
	Fn9752(m, aq+8)
	a = m.M
	if aq == -1 {
		goto ae
	}
	es = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = es + -1
	if es != 1 {
		goto ae
	}
	Fn12725(m, aq)
	a = m.M
ae:
	ar = a2
	goto f
af:
	aN = b + 344
	hx = m.G0
	L = hx - 16
	m.G0 = L
	if w == 0 {
		goto ag
	}
	switch bm + -5 {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	case 13:
		goto bD
	}
D:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(L)
	Fn9351(m, b+352, 16779815, L+8)
	a = m.M
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(hE)
E:
	m.G0 = L + 16
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if hG == 0 {
		goto bE
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kr
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	ak = *(*int32)(unsafe.Add(a, uint32(b+468)))
	if ak == 0 {
		goto k
	}
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[23]))
	if hH < hI {
		goto bF
	}
	Fn8601(m, ak)
	a = m.M
bG:
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dt == 0 {
		goto bH
	}
	du = dt
	bo = ds
bI:
	aO = *(*int32)(unsafe.Add(a, uint32(bo)))
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[23]))
	if hJ < hK {
		goto bJ
	}
	Fn8601(m, aO)
	a = m.M
F:
	dx = du + -1
	if dx != 0 {
		du = dx
		bo = bo + 4
		goto bI
	}
bH:
	hL = *(*int32)(unsafe.Add(a, uint32(e)))
	if hL == 0 {
		goto bK
	}
	Fn12725(m, ds)
	a = m.M
bK:
	al = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if al == 0 {
		goto l
	}
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[23]))
	if hM < hN {
		goto bL
	}
	Fn8601(m, al)
	a = m.M
bM:
	hO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b+136)))
	hP = *(*int32)(unsafe.Add(a, _consts[23]))
	if hO < hP {
		goto bN
	}
	Fn8601(m, aP)
	a = m.M
bO:
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dC + -1
	if dC == 1 {
		a2 = bn
		goto j
	}
	ar = bn
	goto f
bA:
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn9752(m, aj+8)
	a = m.M
	if aj == -1 {
		goto ah
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dp + -1
	if dp != 1 {
		goto ah
	}
	Fn12725(m, aj)
	a = m.M
ah:
	a3 = 1
	bs = bf
	goto ac
bP:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ab
	y = b + 144
	g2 = 20512336
	g3 = m.G0
	W = g3 - 16
	m.G0 = W
	j9 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = j9
	g4 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(W))) = W + 15
	if g4 != 2 {
		goto bQ
	}
	cS = 20512348
bR:
	m.G0 = W + 16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	g6 = m.G0
	z = g6 - 48
	m.G0 = z
	Fn9339(m, z+8, t, cT)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if g7 != 1 {
		goto bS
	}
	ka = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = kd
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
G:
	m.G0 = z + 48
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if g9 != 1 {
		goto bT
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kh
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg
	ad = *(*int32)(unsafe.Add(a, uint32(b+468)))
	if ad == 0 {
		goto m
	}
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[23]))
	if ha < hb {
		goto bU
	}
	Fn8601(m, ad)
	a = m.M
bV:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cY == 0 {
		goto bW
	}
	cZ = cY
	bh = cX
bX:
	aI = *(*int32)(unsafe.Add(a, uint32(bh)))
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[23]))
	if hc < hd {
		goto bY
	}
	Fn8601(m, aI)
	a = m.M
H:
	c2 = cZ + -1
	if c2 != 0 {
		cZ = c2
		bh = bh + 4
		goto bX
	}
bW:
	he = *(*int32)(unsafe.Add(a, uint32(e)))
	if he == 0 {
		goto bZ
	}
	Fn12725(m, cX)
	a = m.M
bZ:
	ae = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if ae == 0 {
		goto n
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[23]))
	if hf < hg {
		goto b0
	}
	Fn8601(m, ae)
	a = m.M
b1:
	hh = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b+136)))
	hi = *(*int32)(unsafe.Add(a, _consts[23]))
	if hh < hi {
		goto b2
	}
	Fn8601(m, aJ)
	a = m.M
b3:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c7 + -1
	if c7 != 1 {
		br = bg
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+132)))
	Fn9752(m, af+8)
	a = m.M
	if af == -1 {
		goto ai
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = c8 + -1
	if c8 != 1 {
		goto ai
	}
	Fn12725(m, af)
	a = m.M
ai:
	br = bg
	goto B
bw:
	V = b + 264
	gM = 0
	gN = m.G0
	c = gN - 96
	m.G0 = c
	jW = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = jW
	gO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if gO == 2 {
		cD = 20506260
		goto b4
	}
	gP = Fn8648(m, 20506256, c+48)
	a = m.M
	cD = gP
b4:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Fn9349(m, c+48, gQ, cE)
	a = m.M
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if gR != 1 {
		goto b5
	}
	jX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j0
b6:
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = j4
	cI = 1
b7:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cI)
	m.G0 = c + 96
	e = b + 224 | 4
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if gV != 1 {
		goto bP
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 0 {
		goto b8
	}
	cL = cK
	be = cJ
b9:
	aH = *(*int32)(unsafe.Add(a, uint32(be)))
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[23]))
	if gW < gX {
		goto ca
	}
	Fn8601(m, aH)
	a = m.M
I:
	cO = cL + -1
	if cO != 0 {
		cL = cO
		be = be + 4
		goto b9
	}
b8:
	gY = *(*int32)(unsafe.Add(a, uint32(e)))
	if gY == 0 {
		goto cb
	}
	Fn12725(m, cJ)
	a = m.M
cb:
	goto bx
b5:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if cF != 2 {
		aG = cF
		goto aj
	}
	if S == 0 {
		aG = 2
		goto aj
	}
	gS = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn9349(m, c+8, gS, cE)
	a = m.M
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gT != 0 {
		goto b6
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aG = gU
aj:
	cG = 0
	if aG&255 == 2 {
		goto cc
	}
	cH = aG
cd:
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(cH)
	cI = cG
	goto b7
cc:
	cH = cG
	goto cd
ca:
	cM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cN
	if cN != 0 {
		goto I
	}
	Fn2144(m, aH)
	a = m.M
	goto I
i:
	goto bz
by:
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto i
	}
	Fn2144(m, ac)
	a = m.M
	goto i
bQ:
	g5 = Fn8648(m, 20512344, W)
	a = m.M
	cS = g5
	goto bR
bS:
	cU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cU != 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		*(*int32)(unsafe.Add(a, uint32(y)+4)) = cU
		goto G
	}
	if S != 0 {
		g8 = *(*int32)(unsafe.Add(a, uint32(S)))
		Fn9339(m, y, g8, cT)
		a = m.M
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	goto G
bT:
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if v != 0 {
		goto ce
	}
	w = 0
	bm = eE
	goto af
m:
	goto bV
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto m
	}
	Fn2144(m, ad)
	a = m.M
	goto m
bY:
	c0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c1
	if c1 != 0 {
		goto H
	}
	Fn2144(m, aI)
	a = m.M
	goto H
n:
	goto b1
b0:
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto n
	}
	Fn2144(m, ae)
	a = m.M
	goto n
b2:
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c6
	if c6 != 0 {
		goto ak
	}
	Fn2144(m, aJ)
	a = m.M
ak:
	goto b3
ce:
	bi = b + 304
	bj = 0
	hj = m.G0
	ag = hj - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bj
	c9 = Fn3114(m, v, ag+12)
	a = m.M
	if c9 == bj {
		goto cf
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = c9
	da = bj
cg:
	*(*int32)(unsafe.Add(a, uint32(bi))) = da
	m.G0 = ag + 16
	bk = 1
	db = *(*int32)(unsafe.Add(a, uint32(b)+312))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if hl&bk != 0 {
		goto ch
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+308))
	w = hm
	bm = db
	goto af
cf:
	Fn8616(m, b+312)
	a = m.M
	da = 1
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aK = b + 316
	hn = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hn
	ki = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kk
	ah = *(*int32)(unsafe.Add(a, uint32(b+468)))
	if ah == 0 {
		goto o
	}
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[23]))
	if ho < hp {
		goto ci
	}
	Fn8601(m, ah)
	a = m.M
cj:
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if df == 0 {
		goto ck
	}
	dg = df
	bl = de
cl:
	aL = *(*int32)(unsafe.Add(a, uint32(bl)))
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[23]))
	if hq < hr {
		goto cm
	}
	Fn8601(m, aL)
	a = m.M
J:
	dj = dg + -1
	if dj != 0 {
		dg = dj
		bl = bl + 4
		goto cl
	}
ck:
	hs = *(*int32)(unsafe.Add(a, uint32(e)))
	if hs == 0 {
		goto cn
	}
	Fn12725(m, de)
	a = m.M
cn:
	ai = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if ai == 0 {
		goto p
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[23]))
	if ht < hu {
		goto co
	}
	Fn8601(m, ai)
	a = m.M
cp:
	hv = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b+136)))
	hw = *(*int32)(unsafe.Add(a, _consts[23]))
	if hv < hw {
		goto cq
	}
	Fn8601(m, aM)
	a = m.M
cr:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = do + -1
	if do != 1 {
		ar = bk
		goto f
	}
	a2 = bk
	goto j
o:
	goto cj
ci:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto o
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dd
	if dd != 0 {
		goto o
	}
	Fn2144(m, ah)
	a = m.M
	goto o
cm:
	dh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = di
	if di != 0 {
		goto J
	}
	Fn2144(m, aL)
	a = m.M
	goto J
p:
	goto cp
co:
	dk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dk {
		goto p
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dl
	if dl != 0 {
		goto p
	}
	Fn2144(m, ai)
	a = m.M
	goto p
cq:
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto al
	}
	Fn2144(m, aM)
	a = m.M
al:
	goto cr
cs:
	hF = 512
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(hF)
	goto E
bD:
	kl = *(*int64)(unsafe.Add(a, uint32(w)))
	km = *(*int64)(unsafe.Add(a, uint32(w+8)))
	kn = int64(*(*uint16)(unsafe.Add(a, uint32(w+16))))
	if kl^8319100054835197299|(km^7164771209973754157)|(kn^29541) == 0 {
		goto cs
	}
	goto D
ag:
	hD = 256
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(hD)
	goto E
bB:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if hB^1702258030|(hC^114) != 0 {
		goto D
	}
	goto ag
bC:
	hy = *(*int32)(unsafe.Add(a, uint32(w)))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(w+4))))
	if hy^1635216481|(hz^29561) != 0 {
		goto D
	}
	hA = 0
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(hA)
	goto E
bE:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	r = b + 384
	hR = 20512352
	hS = m.G0
	X = hS - 16
	m.G0 = X
	ks = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = ks
	hT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(X))) = X + 15
	if hT != 2 {
		goto ct
	}
	dD = 20512364
cu:
	m.G0 = X + 16
	hV = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = 0
	hW = m.G0
	h = hW - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = dE
	dF = Fn1799(m, t, hV, h+44)
	a = m.M
	if dF < dE {
		goto cv
	}
	if dF == 0 {
		goto cw
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, aQ)
	a = m.M
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if hX == 0 {
		goto cx
	}
	kt = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kw
	dG = 1
cy:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dI
	if dI != 0 {
		goto q
	}
	Fn2144(m, aQ)
	a = m.M
q:
	m.G0 = h + 96
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if h4 != 1 {
		goto cz
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if I != 0 {
		Fn12726(m, H)
		a = m.M
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+468)))
	if am == 0 {
		goto r
	}
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if h5 < h6 {
		goto cA
	}
	Fn8601(m, am)
	a = m.M
cB:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM == 0 {
		goto cC
	}
	dN = dM
	bp = dL
cD:
	aT = *(*int32)(unsafe.Add(a, uint32(bp)))
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[23]))
	if h7 < h8 {
		goto cE
	}
	Fn8601(m, aT)
	a = m.M
K:
	dQ = dN + -1
	if dQ != 0 {
		dN = dQ
		bp = bp + 4
		goto cD
	}
cC:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h9 == 0 {
		goto cF
	}
	Fn12725(m, dL)
	a = m.M
cF:
	an = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if an == 0 {
		goto s
	}
	ia = 0
	ib = *(*int32)(unsafe.Add(a, _consts[23]))
	if ia < ib {
		goto cG
	}
	Fn8601(m, an)
	a = m.M
cH:
	ic = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b+136)))
	id = *(*int32)(unsafe.Add(a, _consts[23]))
	if ic < id {
		goto cI
	}
	Fn8601(m, aU)
	a = m.M
cJ:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dV + -1
	dW = 0
	if dV == 1 {
		a2 = dW
		goto j
	}
	ar = dW
	goto f
k:
	goto bG
bF:
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto k
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto k
	}
	Fn2144(m, ak)
	a = m.M
	goto k
bJ:
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dw
	if dw != 0 {
		goto F
	}
	Fn2144(m, aO)
	a = m.M
	goto F
l:
	goto bM
bL:
	dy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dz
	if dz != 0 {
		goto l
	}
	Fn2144(m, al)
	a = m.M
	goto l
bN:
	dA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dB
	if dB != 0 {
		goto am
	}
	Fn2144(m, aP)
	a = m.M
am:
	goto bO
ct:
	hU = Fn8648(m, 20512360, X)
	a = m.M
	dD = hU
	goto cu
cK:
	Fn8570(m, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(h3)
	dG = 0
	goto cy
cw:
	h2 = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(h2)
	goto q
cv:
	aR = Fn4125(m)
	a = m.M
	if aR == 0 {
		goto cL
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if hZ == 2 {
		goto cM
	}
	Fn8564(m, h+95)
	a = m.M
cM:
	h0 = *(*int32)(unsafe.Add(a, _consts[25]))
	if hY == h0 {
		goto cK
	}
	Fn8565(m, h+56, aR)
	a = m.M
cN:
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(h1)
	aS = h + 56
	kx = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = kA
	goto q
cL:
	Fn8566(m, h+56)
	a = m.M
	goto cN
cz:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	s = b + 424
	ie = 20512368
	ig = m.G0
	Y = ig - 16
	m.G0 = Y
	kF = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = kF
	ih = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Y + 15
	if ih != 2 {
		goto cO
	}
	dY = 20512380
cP:
	m.G0 = Y + 16
	ij = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = 0
	ik = m.G0
	i = ik - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = dZ
	d0 = Fn1799(m, t, ij, i+44)
	a = m.M
	if d0 < dZ {
		goto cQ
	}
	if d0 == 0 {
		goto cR
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, aV)
	a = m.M
	il = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if il == 0 {
		goto cS
	}
	kG = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = kJ
	d1 = 1
cT:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d3
	if d3 != 0 {
		goto t
	}
	Fn2144(m, aV)
	a = m.M
t:
	m.G0 = i + 96
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if is != 1 {
		goto cU
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if I != 0 {
		Fn12726(m, H)
		a = m.M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+468)))
	if ao == 0 {
		goto u
	}
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[23]))
	if it < iu {
		goto cV
	}
	Fn8601(m, ao)
	a = m.M
cW:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d7 == 0 {
		goto cX
	}
	d8 = d7
	bq = d6
cY:
	aY = *(*int32)(unsafe.Add(a, uint32(bq)))
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[23]))
	if iv < iw {
		goto cZ
	}
	Fn8601(m, aY)
	a = m.M
L:
	eb = d8 + -1
	if eb != 0 {
		d8 = eb
		bq = bq + 4
		goto cY
	}
cX:
	ix = *(*int32)(unsafe.Add(a, uint32(e)))
	if ix == 0 {
		goto c0
	}
	Fn12725(m, d6)
	a = m.M
c0:
	ap = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if ap == 0 {
		goto v
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[23]))
	if iy < iz {
		goto c1
	}
	Fn8601(m, ap)
	a = m.M
c2:
	iA = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b+136)))
	iB = *(*int32)(unsafe.Add(a, _consts[23]))
	if iA < iB {
		goto c3
	}
	Fn8601(m, aZ)
	a = m.M
c4:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eg + -1
	eh = 0
	if eg == 1 {
		a2 = eh
		goto j
	}
	ar = eh
	goto f
r:
	goto cB
cA:
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto r
	}
	Fn2144(m, am)
	a = m.M
	goto r
cE:
	dO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dP
	if dP != 0 {
		goto K
	}
	Fn2144(m, aT)
	a = m.M
	goto K
s:
	goto cH
cG:
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dS
	if dS != 0 {
		goto s
	}
	Fn2144(m, an)
	a = m.M
	goto s
cI:
	dT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dU
	if dU != 0 {
		goto an
	}
	Fn2144(m, aU)
	a = m.M
an:
	goto cJ
cO:
	ii = Fn8648(m, 20512376, Y)
	a = m.M
	dY = ii
	goto cP
c5:
	Fn8570(m, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(ir)
	d1 = 0
	goto cT
cR:
	iq = 512
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(iq)
	goto t
cQ:
	aW = Fn4125(m)
	a = m.M
	if aW == 0 {
		goto c6
	}
	im = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	in = *(*int32)(unsafe.Add(a, _consts[22]))
	if in == 2 {
		goto c7
	}
	Fn8564(m, i+95)
	a = m.M
c7:
	io = *(*int32)(unsafe.Add(a, _consts[25]))
	if im == io {
		goto c5
	}
	Fn8565(m, i+56, aW)
	a = m.M
c8:
	ip = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ip)
	aX = i + 56
	kK = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = kN
	goto t
c6:
	Fn8566(m, i+56)
	a = m.M
	goto c8
cU:
	kS = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = kS
	iC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iC
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(hQ)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	if ei == 2 {
		goto c9
	}
	ej = ei
da:
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ej)
	if dX&255 == 2 {
		goto db
	}
	ek = dX
dc:
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10
	a0 = Fn12722(m, 112)
	a = m.M
	if a0 != 0 {
		goto dd
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto cW
cV:
	d4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d4 {
		goto u
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5
	if d5 != 0 {
		goto u
	}
	Fn2144(m, ao)
	a = m.M
	goto u
cZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ea
	if ea != 0 {
		goto L
	}
	Fn2144(m, aY)
	a = m.M
	goto L
v:
	goto c2
c1:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ec {
		goto v
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ed
	if ed != 0 {
		goto v
	}
	Fn2144(m, ap)
	a = m.M
	goto v
c3:
	ee = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ee {
		goto ao
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ef
	if ef != 0 {
		goto ao
	}
	Fn2144(m, aZ)
	a = m.M
ao:
	goto c4
c9:
	ej = 0
	goto da
db:
	ek = 0
	goto dc
de:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	if v == el {
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < em {
		goto M
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		goto M
	}
	Fn2144(m, v)
	a = m.M
M:
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto ap
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ep
	if ep != 0 {
		goto ap
	}
	Fn2144(m, o)
	a = m.M
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 == 0 {
		goto N
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eq {
		goto N
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = er
	if er != 0 {
		goto N
	}
	Fn2144(m, a1)
	a = m.M
N:
	goto c
dd:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 4294967297
	base.MemoryCopy(m, a0+8, b+24, int32(104))
	goto de
}
func Fn10247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, cV, b, c, k, bi, bj, aq, ar, N, O, as, P, Q, at, R int32
	var S, au, av, aw, cW, cX, bk, ax, A, ay, bl, bm, az, aA, o, T int32
	var aB, e, B, bn, cY, d, bo, U, cZ, V, c0, t, c1, bp, aC, bq int32
	var br, f, W, aD, bs, c2, bt, bu, c3, c4, c5, c6, bv, bw, c7, c8 int32
	var c9, bx, by, da, C, db, dc, bz, dd, X, Y, Z, aa, aE, de, p int32
	var aF, bA, df, bB, aG, aH, dg, dh, di, dj, aI, ab, dk, ac, bC, bD int32
	var bE, bF, dl, dm, dn, do, dp, D, dq, dr, aJ, bG, ad, ds, dt, du int32
	var dv, dw, ae, dx, dy, dz, dA, dB, bH, aK, bI, af, ag, aL, aM, u int32
	var ah, aN, ai, aO, dC, dD, dE, dF, E, dG, dH, aP, bJ, dI, dJ, dK int32
	var dL, F, dM, dN, aQ, bK, aR, bL, dO, q, aS, bM, dP, bN, aT, aU int32
	var dQ, dR, dS, dT, aV, g, bO, bP, dU, G, dV, dW, bQ, dX, aj, aW int32
	var aX, dY, aY, ak, dZ, aZ, a0, a1, d0, bR, bS, H, I, bT, d1, a2 int32
	var d2, a3, al, d3, a4, a5, a6, d4, bU, bV, v, w, d5, a7, am, d6 int32
	var a8, a9, ba, d7, bW, bX, J, K, d8, bY, bZ, d9, h, b0, bb, b1 int32
	var b2, b3, ea, eb, ec, b4, b5, b6, b7, b8, ed, r, b9, ee, ef, x int32
	var bc, ca, cb, cc, eg, eh, ei, cd, ce, cf, ej, ek, cg, ch, el, an int32
	var em, ci, y, bd, cj, ck, cl, en, eo, ep, cm, cn, be, co, eq, er int32
	var cp, cq, cr, i, bf, cs, ct, cu, l, cv, es, L, cw, et, eu, cx int32
	var ev, ew, cy, ex, ey, ez, cz, cA, n, cB, eA, j, cC, bg, cD, cE int32
	var cF, eB, eC, eD, cG, cH, cI, eE, eF, cJ, cK, eG, cL, cM, s, cN int32
	var eH, eI, z, bh, cO, cP, cQ, eJ, eK, eL, cR, cS, cT, eM, cU int32
	var ao, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5 int64
	_, _, _, _, _, _ = dZ, d0, d3, d4, d6, d7
	ap = 0
	cV = m.G0
	b = cV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	if l2 == ap {
		goto t
	}
	c = ap
Q:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	bi = k + -9
	if 23 < uint32(bi) {
		goto R
	}
	if int32(1)<<(uint(bi)%32)&8388627 != 0 {
		goto S
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	switch k + -91 {
	case 0:
		goto T
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto U
	case 11:
		goto V
	case 19:
		goto W
	case 25:
		goto X
	case 32:
		goto Y
	default:
	}
	if k == 34 {
		goto Z
	}
U:
	Fn11262(m, b+104, l1, l2, c, k, 1)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq != -3 {
		goto aa
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	if uint32((k+-48)&255) < 10 {
		goto k
	}
	switch k + -73 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto ab
	default:
	}
	if k == 45 {
		goto k
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 47244640257
	ae = b + 84
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch dx + -1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d8 == 0 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	if bY == bZ {
		goto ae
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = d9
	b0 = bY
af:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if bb < 0 {
		goto ag
	}
	b1 = 3
ah:
	switch b1 {
	case 0, 1, 2, 4:
		goto c
	case 3:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	default:
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3 + -1
	if b3 != 1 {
		goto c
	}
	Fn9646(m, h+4)
	a = m.M
c:
	b6 = b0 + -1
	if b6 != 0 {
		h = h + 16
		b0 = b6
		goto af
	}
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	if b7 == b8 {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = ed
	b9 = b7
al:
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(ee < 1) {
		ef = *(*int32)(unsafe.Add(a, uint32(r+4)))
		Fn12726(m, ef)
		a = m.M
	}
	x = r + 16
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if bc < 0 {
		goto am
	}
	ca = 3
an:
	switch ca {
	case 0, 1, 2, 4:
		goto d
	case 3:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	default:
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc + -1
	if cc != 1 {
		goto d
	}
	Fn9646(m, r+20)
	a = m.M
d:
	cf = b9 + -1
	if cf != 0 {
		r = r + 32
		b9 = cf
		goto al
	}
u:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ej != 1 {
		goto ar
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ek
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
l:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eq != 0 {
		er = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, er)
		a = m.M
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cq == 0 {
		goto as
	}
	cr = cq
	i = cp + 4
at:
	bf = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if bf < 0 {
		goto au
	}
	cs = 3
av:
	switch cs {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	default:
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu + -1
	if cu != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cv == 0 {
		goto az
	}
	es = *(*int32)(unsafe.Add(a, uint32(l)+12))
	L = es
	cw = cv
aA:
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	if et < 1 {
		goto aB
	}
	eu = *(*int32)(unsafe.Add(a, uint32(L+4)))
	Fn12725(m, eu)
	a = m.M
aB:
	Fn11349(m, L+16)
	a = m.M
	cx = cw + -1
	if cx != 0 {
		L = L + 32
		cw = cx
		goto aA
	}
az:
	ev = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ev == 0 {
		goto aC
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn12725(m, ew)
	a = m.M
aC:
	if l == -1 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cy + -1
	if cy != 1 {
		goto b
	}
	Fn12725(m, l)
	a = m.M
b:
	cK = cr + -1
	if cK != 0 {
		cr = cK
		i = i + 16
		goto at
	}
as:
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	if eG != 0 {
		Fn12726(m, cp)
		a = m.M
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cM == 0 {
		goto aD
	}
	s = cL
	cN = cM
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(eH < 1) {
		eI = *(*int32)(unsafe.Add(a, uint32(s+4)))
		Fn12726(m, eI)
		a = m.M
	}
	z = s + 16
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if bh < 0 {
		goto aF
	}
	cO = 3
aG:
	switch cO {
	case 0, 1, 2, 4:
		goto e
	case 3:
		goto aH
	case 5:
		goto aI
	case 6:
		goto aJ
	default:
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ + -1
	if cQ != 1 {
		goto e
	}
	Fn9646(m, s+20)
	a = m.M
e:
	cT = cN + -1
	if cT != 0 {
		s = s + 32
		cN = cT
		goto aE
	}
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eM != 0 {
		Fn12726(m, cL)
		a = m.M
	}
	m.G0 = b + 128
	return
v:
	if uint32(l2) <= uint32(N) {
		goto w
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	if d5 != 114 {
		J = N
		K = 10
		goto i
	}
	a7 = c + 2
	if uint32(l2) <= uint32(a7) {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a7))))
	d6 = base.B2i32(am != 117)
	if am != 117 {
		goto aK
	}
	a8 = 6
aL:
	if am != 117 {
		goto aM
	}
	a9 = l2
aN:
	if uint32(l2) <= uint32(O) {
		J = a9
		K = a8
		goto i
	}
	if am != 117 {
		J = a9
		K = a8
		goto i
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	d7 = base.B2i32(ba == 101)
	if ba == 101 {
		goto aO
	}
	bW = 10
aP:
	if ba == 101 {
		goto aQ
	}
	bX = O
aR:
	J = bX
	K = bW
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
x:
	if uint32(l2) <= uint32(P) {
		goto m
	}
	bT = 10
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+P))))
	if d1 != 97 {
		v = P
		w = bT
		goto h
	}
	a2 = c + 2
	if uint32(l2) <= uint32(a2) {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a2))))
	if d2 != 108 {
		v = a2
		w = bT
		goto h
	}
	a3 = c + 3
	if uint32(l2) <= uint32(a3) {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a3))))
	d3 = base.B2i32(al != 115)
	if al != 115 {
		goto aS
	}
	a4 = 6
aT:
	if al != 115 {
		goto aU
	}
	a5 = l2
aV:
	if uint32(l2) <= uint32(Q) {
		v = a5
		w = a4
		goto h
	}
	if al != 115 {
		v = a5
		w = a4
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	d4 = base.B2i32(a6 == 101)
	if a6 == 101 {
		goto aW
	}
	bU = 10
aX:
	if a6 == 101 {
		goto aY
	}
	bV = Q
aZ:
	v = bV
	w = bU
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
y:
	if uint32(l2) <= uint32(R) {
		goto z
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	if dY != 117 {
		H = R
		I = 10
		goto j
	}
	aY = c + 2
	if uint32(l2) <= uint32(aY) {
		goto z
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aY))))
	dZ = base.B2i32(ak != 108)
	if ak != 108 {
		goto a0
	}
	aZ = 6
a1:
	if ak != 108 {
		goto a2
	}
	a0 = l2
a3:
	if uint32(l2) <= uint32(S) {
		H = a0
		I = aZ
		goto j
	}
	if ak != 108 {
		H = a0
		I = aZ
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+S))))
	d0 = base.B2i32(a1 == 108)
	if a1 == 108 {
		goto a4
	}
	bR = 10
a5:
	if a1 == 108 {
		goto a6
	}
	bS = S
a7:
	H = bS
	I = bR
j:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
A:
	bP = 1
	if bO&bP == 0 {
		goto a8
	}
	aW = aV
	aX = -1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	aR = 8
	bL = 16
	dO = m.G0
	q = dO - bL
	m.G0 = q
	aS = 4
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = bM << 1
	if uint32(aR) < uint32(bN) {
		goto bb
	}
	aT = aR
bc:
	if uint32(aT) < uint32(aS) {
		goto bd
	}
	aU = aT
be:
	Fn11339(m, q+aS, bM, dP, aU, aR, bL)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dQ != 1 {
		goto bf
	}
	dR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dR, dS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if dI == 3 {
		goto D
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	switch dJ {
	default:
	case 2:
		goto bg
	case 3:
		goto D
	}
	dK = 0
	dL = 2
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(dL)
	F = Fn12722(m, 20)
	a = m.M
	if F == dK {
		goto bh
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dM
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[67])) = F
	dN = 3
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(dN)
D:
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bK + 1
	if -1 < bK {
		goto a9
	}
	goto n
E:
	if ay != 93 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 1
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
p:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if dC == 3 {
		goto F
	}
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	switch dD {
	default:
	case 2:
		goto bi
	case 3:
		goto F
	}
	dE = 0
	dF = 2
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(dF)
	E = Fn12722(m, 20)
	a = m.M
	if E == dE {
		goto bj
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dG
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[69])) = E
	dH = 3
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(dH)
F:
	aP = *(*int32)(unsafe.Add(a, _consts[69]))
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ + 1
	if bJ <= -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aN != 0 {
		goto a
	}
	switch aO + -1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
		goto a
	}
bm:
	if 9 < uint32(u) {
		goto o
	}
	if int32(1)<<(uint(u)%32)&888 == 0 {
		goto o
	}
	ah = af
	aN = 0
	ai = ag
	aO = u
	goto p
bn:
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + cU
	ah = l1
	aN = cU
	ai = 2
	aO = -1
	goto p
q:
	if l3&255 != 0 {
		goto bm
	}
	goto o
G:
	if T == 125 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	af = l1
	ag = l2
	aL = o
	aM = T
	u = 17
	goto q
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	af = l1
	ag = l2
	aL = aK
	aM = bI
	u = 4
	goto q
I:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11351(m, b+104, bC, b+68, b+36, b+24, l3, b)
	a = m.M
	goto a
bo:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 25769803777
	goto l
S:
	bH = c + 1
	if l2 != bH {
		c = bH
		goto Q
	}
	goto t
k:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	eY = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
aa:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dw
	switch aq + 2 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
br:
	bx = 2
	if aD != bx {
		goto bs
	}
	ah = W
	aN = 1
	ai = bx
	aO = br
	goto p
bt:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
bu:
	bw = l1 + R
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+2))))
	if c7|c8<<16 != 7105653 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if c6 != 1702063201 {
		goto x
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	goto a
bw:
	bu = l1 + N
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+2))))
	if c3|c4<<16 != 6649202 {
		goto v
	}
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
Y:
	aA = c + 1
	if uint32(l2) <= uint32(aA) {
		aK = aA
		bI = k
		goto H
	}
	o = aA
bx:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	aB = T + -9
	if 25 < uint32(aB) {
		goto G
	}
	if int32(1)<<(uint(aB)%32)&8388627 != 0 {
		goto by
	}
	if aB != 25 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	e = b + 104
	B = b + 36
	bn = 24
	cY = m.G0
	d = cY - 48
	m.G0 = d
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn11299(m, d+bn, bo, U, cZ, b+bn, 0)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eP
	V = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c0 != 1 {
		goto bz
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = eR
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
J:
	m.G0 = d + 48
	br = -1
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bs == br {
		goto br
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	af = W
	ag = aD
	aL = c2
	aM = f
	u = bs
	goto q
T:
	ax = c + 1
	if uint32(l2) <= uint32(ax) {
		az = ax
		goto bA
	}
	A = ax
bB:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	bl = ay + -9
	if 23 < uint32(bl) {
		goto E
	}
	if int32(1)<<(uint(bl)%32)&8388627 == 0 {
		goto E
	}
	bm = A + 1
	if l2 != bm {
		A = bm
		goto bB
	}
	az = l2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if l3&255 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 12884901889
	goto a
Z:
	Fn11299(m, b+104, l1, l2, c, b+24, base.B2i32(l3&255 == 2))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	aV = av
	g = au
	bO = aw
	goto A
W:
	at = c + 4
	R = c + 1
	S = c + 3
	if uint32(S) < uint32(l2) {
		goto bu
	}
	goto y
V:
	as = c + 5
	P = c + 1
	Q = c + 4
	if uint32(Q) < uint32(l2) {
		goto bv
	}
	goto x
X:
	ar = c + 4
	N = c + 1
	O = c + 3
	if uint32(O) < uint32(l2) {
		goto bw
	}
	goto v
bC:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw != -1 {
		goto bt
	}
	aV = au
	g = bk
	bO = av
	goto A
bD:
	aK = l2
	bI = T
	goto H
by:
	bt = o + 1
	if l2 != bt {
		o = bt
		goto bx
	}
	goto bD
bz:
	eS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eT
	if uint32(U) <= uint32(V) {
		aC = V
		goto K
	}
	t = V
bE:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bo+t))))
	switch c1 + -9 {
	case 0, 1, 4, 23:
		goto bF
	default:
	case 49:
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	bq = t
bH:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bq
	goto J
bG:
	eU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t + 1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	bq = aC
	goto bH
bI:
	aC = U
	goto K
bF:
	bp = t + 1
	if U != bp {
		t = bp
		goto bE
	}
	goto bI
bs:
	by = 1
	if aD&by == 0 {
		goto bJ
	}
	Y = W
	Z = -1
L:
	aa = b + 12
	aE = 8
	de = m.G0
	p = de - 16
	m.G0 = p
	aF = 4
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bB = bA << 1
	if uint32(aE) < uint32(bB) {
		goto bK
	}
	aG = aE
bL:
	if uint32(aG) < uint32(aF) {
		goto bM
	}
	aH = aG
bN:
	Fn11339(m, p+aF, bA, df, aH, aE, 32)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dg != 1 {
		goto bO
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	di = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, dh, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	if f == 0 {
		Y = by
		Z = 0
		goto L
	}
	da = m.G0
	C = da - 16
	m.G0 = C
	if 1 <= uint32(f) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	db = Fn12730(m, C+12, 4, f)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if db != 0 {
		goto bQ
	}
	bz = dc
bR:
	X = bz
bS:
	m.G0 = C + 16
	if X == 0 {
		goto bo
	}
	if f == 0 {
		goto bT
	}
	base.MemoryCopy(m, X, W, f)
bT:
	Y = X
	Z = f
	goto L
bP:
	dd = Fn12722(m, f)
	a = m.M
	X = dd
	goto bS
bQ:
	bz = 0
	goto bR
bU:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(aI) < uint32(ab) {
		goto bV
	}
	bF = aI
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 6
	if l3&255 != 0 {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	eW = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
bY:
	if 4294967293 < uint32(Z+-1) {
		goto a
	}
	Fn12726(m, Y)
	a = m.M
	goto a
bK:
	aG = bB
	goto bL
bM:
	aH = aF
	goto bN
bO:
	dj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dj
	m.G0 = p + 16
	goto bU
bV:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = aI
bZ:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dk+ac))))
	bD = bC + -9
	if 23 < uint32(bD) {
		goto I
	}
	if int32(1)<<(uint(bD)%32)&8388627 == 0 {
		goto I
	}
	bE = ac + 1
	if ab != bE {
		ac = bE
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	bF = ab
	goto bW
bX:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if dm == 3 {
		goto M
	}
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	switch dn {
	default:
	case 2:
		goto b0
	case 3:
		goto M
	}
	do = 0
	dp = 2
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(dp)
	D = Fn12722(m, 20)
	a = m.M
	if D == do {
		goto b1
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dq
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[69])) = D
	dr = 3
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(dr)
M:
	aJ = *(*int32)(unsafe.Add(a, _consts[69]))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bG + 1
	if bG <= -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ad = b + 84
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch ds + -1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
r:
	goto bY
b0:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	Fn12725(m, dv)
	a = m.M
	goto r
b3:
	du = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if du != 0 {
		goto N
	}
	goto r
b2:
	dt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if dt == 0 {
		goto r
	}
	goto N
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483644
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
O:
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	Fn12725(m, dA)
	a = m.M
	goto a
ad:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if dz != 0 {
		goto O
	}
	goto a
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if dy == 0 {
		goto a
	}
	goto O
bi:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if ai == 0 {
		goto a
	}
	Fn12726(m, ah)
	a = m.M
	goto a
bk:
	if ai == 0 {
		goto a
	}
	Fn12726(m, ah)
	a = m.M
	goto a
bg:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967294
	Fn11351(m, b+104, ay, b+84, b+36, b+24, l3, b)
	a = m.M
	goto a
bb:
	aT = bN
	goto bc
bd:
	aU = aS
	goto be
bf:
	dT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	m.G0 = q + 16
	goto b4
b5:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if g == 0 {
		aW = bP
		aX = 0
		goto B
	}
	dU = m.G0
	G = dU - 16
	m.G0 = G
	if 1 <= uint32(g) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	dV = Fn12730(m, G+12, 4, g)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dV != 0 {
		goto b7
	}
	bQ = dW
b8:
	aj = bQ
b9:
	m.G0 = G + 16
	if aj == 0 {
		goto b5
	}
	if g == 0 {
		goto ca
	}
	base.MemoryCopy(m, aj, aV, g)
ca:
	aW = aj
	aX = g
	goto B
b6:
	dX = Fn12722(m, g)
	a = m.M
	aj = dX
	goto b9
b7:
	bQ = 0
	goto b8
z:
	H = l2
	I = 6
	goto j
a0:
	aZ = 10
	goto a1
a2:
	a0 = aY
	goto a3
a4:
	bR = 6
	goto a5
a6:
	bS = at
	goto a7
m:
	v = l2
	w = 6
	goto h
aS:
	a4 = 10
	goto aT
aU:
	a5 = a3
	goto aV
aW:
	bU = 6
	goto aX
aY:
	bV = as
	goto aZ
w:
	J = l2
	K = 6
	goto i
aK:
	a8 = 10
	goto aL
aM:
	a9 = a7
	goto aN
aO:
	bW = 6
	goto aP
aQ:
	bX = ar
	goto aR
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5 + -1
	if b5 != 1 {
		goto c
	}
	Fn9647(m, h+4)
	a = m.M
	goto c
aj:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eb < 1 {
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn12725(m, ec)
	a = m.M
	goto c
ai:
	if bb == 0 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12725(m, ea)
	a = m.M
	goto c
ag:
	b1 = bb ^ -2147483648
	goto ah
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce + -1
	if ce != 1 {
		goto d
	}
	Fn9647(m, r+20)
	a = m.M
	goto d
ap:
	eh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eh < 1 {
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn12725(m, ei)
	a = m.M
	goto d
ao:
	if bc == 0 {
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn12725(m, eg)
	a = m.M
	goto d
am:
	ca = bc ^ -2147483648
	goto an
ar:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	if l3&255 != 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(ch) <= uint32(cg) {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = cg
cb:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+an))))
	ci = em + -9
	if 23 < uint32(ci) {
		goto cc
	}
	if int32(1)<<(uint(ci)%32)&8388627 != 0 {
		goto cd
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = 85899345921
	y = b + 48
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if bd < 0 {
		goto ce
	}
	cj = 3
cf:
	switch cj {
	case 0, 1, 2, 4:
		goto f
	case 3:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	default:
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl + -1
	if cl != 1 {
		goto f
	}
	Fn9646(m, b+52)
	a = m.M
f:
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	co = b + 112
	e4 = *(*int64)(unsafe.Add(a, uint32(co)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	goto l
cd:
	be = an + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	if ch != be {
		an = be
		goto cb
	}
	goto s
ci:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn + -1
	if cn != 1 {
		goto f
	}
	Fn9647(m, b+52)
	a = m.M
	goto f
ch:
	eo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eo < 1 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Fn12725(m, ep)
	a = m.M
	goto f
cg:
	if bd == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn12725(m, en)
	a = m.M
	goto f
ce:
	cj = bd ^ -2147483648
	goto cf
ay:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA + -1
	if cA != 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cB == 0 {
		goto cj
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = eA + 4
	cC = cB
ck:
	bg = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if bg < 0 {
		goto cl
	}
	cD = 3
cm:
	switch cD {
	case 0, 1, 2, 4:
		goto g
	case 3:
		goto cn
	case 5:
		goto co
	case 6:
		goto cp
	default:
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF + -1
	if cF != 1 {
		goto g
	}
	Fn9646(m, j)
	a = m.M
g:
	cI = cC + -1
	if cI != 0 {
		j = j + 16
		cC = cI
		goto ck
	}
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eE == 0 {
		goto cq
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn12725(m, eF)
	a = m.M
cq:
	if n == -1 {
		goto P
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cJ + -1
	if cJ != 1 {
		goto P
	}
	Fn12725(m, n)
	a = m.M
P:
	goto b
ax:
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if ey < 1 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn12726(m, ez)
	a = m.M
	goto b
aw:
	if bf == 0 {
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn12726(m, ex)
	a = m.M
	goto b
au:
	cs = bf ^ -2147483648
	goto av
cp:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH + -1
	if cH != 1 {
		goto g
	}
	Fn9647(m, j)
	a = m.M
	goto g
co:
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if eC < 1 {
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn12725(m, eD)
	a = m.M
	goto g
cn:
	if bg == 0 {
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn12725(m, eB)
	a = m.M
	goto g
cl:
	cD = bg ^ -2147483648
	goto cm
aJ:
	cR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS + -1
	if cS != 1 {
		goto e
	}
	Fn9647(m, s+20)
	a = m.M
	goto e
aI:
	eK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eK < 1 {
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Fn12725(m, eL)
	a = m.M
	goto e
aH:
	if bh == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn12725(m, eJ)
	a = m.M
	goto e
aF:
	cO = bh ^ -2147483648
	goto aG
}
func Fn11279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cc, eY, b, a2, eZ, ap, aq, B, ar, W, C, e0, as, at, D, au int32
	var X, E, e1, Y, av, F, Z, aa, r, e2, e3, e4, e5, e6, a3, cd int32
	var a4, e7, e8, a5, aw, ce, e9, K, a6, cf, cg, a7, fa, fb, ax, ay int32
	var fc, fd, ch, s, ci, cj, ck, cl, cm, a8, cn, fe, co, ff, t, cp int32
	var fg, a9, az, c, cq, L, cr, ab, g, fh, d, cs, aA, fi, aB, fj int32
	var N, fk, ct, ba, cu, cv, aC, cw, aD, bb, cx, aE, n, cy, bc, cz int32
	var fl, cA, cB, fm, cC, fn, cD, fo, cE, fp, cF, fq, cG, fr, cH, fs int32
	var cI, ft, cJ, bd, h, cK, fu, be, u, cL, bf, bg, cM, bh, bi, aF int32
	var bj, bk, cN, fv, fw, fx, fy, ac, cO, fz, bl, fA, aG, cP, cQ, cR int32
	var cS, cT, cU, cV, e, fB, o, bm, O, cW, P, cX, bn, v, cY, bo int32
	var fC, fD, cZ, bp, bq, c0, c1, aH, c2, br, c3, aI, p, c4, bs, c5 int32
	var fE, c6, c7, fF, c8, fG, c9, fH, da, fI, db, fJ, dc, fK, dd, fL int32
	var de, fM, df, bt, i, dg, fN, bu, w, bv, bw, bx, by, aJ, bz, bA int32
	var dh, fO, fP, fQ, fR, ad, di, fS, bB, fT, aK, dj, dk, dl, dm, dn int32
	var do, fU, fV, dp, dq, fW, fX, dr, fY, ds, dt, du, dv, aL, aM, fZ int32
	var f0, dw, G, dx, dy, dz, dA, bC, dB, f1, dC, f2, bD, dD, dE, dF int32
	var dG, aN, aO, aP, aQ, aR, dH, dI, ae, af, ag, ah, ai, dJ, dK, aS int32
	var bE, bF, dL, dM, dN, x, y, z, A, j, f3, dO, dP, dQ, dR, dS int32
	var dT, dU, f4, f5, dV, bG, dW, f6, q, aT, dX, f7, bH, f8, dY, f9 int32
	var ga, bI, dZ, d0, gb, bJ, d1, d2, d3, Q, bK, R, d4, S, d5, bL int32
	var aU, d6, aj, ak, d7, bM, d8, gc, gd, d9, ea, ge, eb, ec, gf, ed int32
	var aV, ee, gg, bN, gh, gi, gj, ef, bO, eg, gk, bP, eh, H, I, J int32
	var aW, T, aX, gl, gm, ei, bQ, bR, ej, bS, ek, el, em, en, eo, bT int32
	var ep, bU, eq, er, es, aY, gn, gp, gq, gr, gs, aZ, gt, et, gu, f int32
	var gv, gw, gx, gy, eu, k, ev, ew, a0, ex, bV, ey, gz, ez, eA, gA int32
	var eB, gB, eC, gC, eD, gD, eE, gE, eF, gF, eG, gG, eH, gH, eI, bW int32
	var l, eJ, gI, bX, eK, bY, bZ, gJ, b0, gK, b1, gL, b2, gM, eL, eM int32
	var U, V, b3, eN, gN, b4, gO, b5, gP, eO, eP, al, am, b6, eQ, gQ int32
	var b7, gR, b8, gS, eR, eS, an, ao int32
	var b9, eT, gT, gU, gV, gW, gX, gY, gZ, g0, eU, eV, g1, g2, g3, g4 int64
	var ca, eW, eX, cb, g5, g6, a1, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = e0, e1, e2, gM, gP, gS
	cc = 0
	b9 = 0
	eY = m.G0
	b = eY - 160
	m.G0 = b
	a2 = l2 & 255
	switch a2 + -91 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Z
	case 11:
		goto aa
	case 19:
		goto ab
	case 25:
		goto ac
	case 32:
		goto ad
	default:
	}
	if a2 == 34 {
		goto ae
	}
Z:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11298(m, l0, l1+12, l2, eZ)
	a = m.M
a:
	m.G0 = b + 160
	return
l:
	if uint32(B) < uint32(C) {
		goto af
	}
	b6 = B
ag:
	if uint32(C) <= uint32(B) {
		goto w
	}
	eQ = 10
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+B))))
	if gQ != 117 {
		an = eQ
		ao = B
		goto i
	}
	b7 = ap + 2
	if uint32(C) <= uint32(b7) {
		goto w
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b7))))
	if gR != 108 {
		an = eQ
		ao = b7
		goto i
	}
	if uint32(C) <= uint32(W) {
		an = 6
		ao = b6
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gS = base.B2i32(b8 == 108)
	if b8 == 108 {
		goto ah
	}
	eR = 10
ai:
	if b8 == 108 {
		goto aj
	}
	eS = W
ak:
	an = eR
	ao = eS
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto a
m:
	if uint32(D) < uint32(E) {
		goto al
	}
	b3 = D
am:
	if uint32(E) <= uint32(D) {
		goto x
	}
	eN = 10
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(au+D))))
	if gN != 114 {
		al = eN
		am = D
		goto j
	}
	b4 = as + 2
	if uint32(E) <= uint32(b4) {
		goto x
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(au+b4))))
	if gO != 117 {
		al = eN
		am = b4
		goto j
	}
	if uint32(E) <= uint32(X) {
		al = 6
		am = b3
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+X))))
	gP = base.B2i32(b5 == 101)
	if b5 == 101 {
		goto an
	}
	eO = 10
ao:
	if b5 == 101 {
		goto ap
	}
	eP = X
aq:
	al = eO
	am = eP
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto a
n:
	if uint32(F) < uint32(r) {
		goto ar
	}
	bY = F
as:
	if uint32(r) <= uint32(F) {
		goto o
	}
	bZ = 10
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+F))))
	if gJ != 97 {
		U = bZ
		V = F
		goto h
	}
	b0 = Y + 2
	if uint32(r) <= uint32(b0) {
		goto o
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b0))))
	if gK != 108 {
		U = bZ
		V = b0
		goto h
	}
	b1 = Y + 3
	if uint32(r) <= uint32(b1) {
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b1))))
	if gL != 115 {
		U = bZ
		V = b1
		goto h
	}
	if uint32(r) <= uint32(aa) {
		U = 6
		V = bY
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aa))))
	gM = base.B2i32(b2 == 101)
	if b2 == 101 {
		goto at
	}
	eL = 10
au:
	if b2 == 101 {
		goto av
	}
	eM = aa
aw:
	U = eL
	V = eM
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto a
y:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	ev = l1 + 24
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k+-2) < 62 {
		goto ax
	}
	if ew&1 != 0 {
		goto ay
	}
	ex = Fn3049(m, a0, k)
	a = m.M
	if ex != 0 {
		bX = ex
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if a6 != 93 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + 1
	dQ = 0
	dR = Fn1558(m, dQ)
	a = m.M
	if dR == dQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
b:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f3 == 0 {
		goto A
	}
	if 9 < uint32(j) {
		goto A
	}
	if int32(1)<<(uint(j)%32)&888 != 0 {
		goto k
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
B:
	x = dL
	y = dM
	z = base.I32_wrap_i64(int64(uint64(cb) >> 32))
	A = base.I32_wrap_i64(cb)
	j = dN
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS
	dL = aS
	dM = bE
	cb = b9
	dN = bF
	goto B
C:
	if cr != 125 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	goto k
r:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		x = ae
		y = af
		z = ag
		A = ah
		j = ai
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		x = ae
		y = af
		z = ag
		A = ah
		j = ai
		goto b
	}
	Fn2144(m, u)
	a = m.M
	x = ae
	y = af
	z = ag
	A = ah
	j = ai
	goto b
D:
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		x = aN
		y = aO
		z = aP
		A = aQ
		j = aR
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		x = aN
		y = aO
		z = aP
		A = aQ
		j = aR
		goto b
	}
	Fn2144(m, w)
	a = m.M
	x = aN
	y = aO
	z = aP
	A = aQ
	j = aR
	goto b
E:
	aN = dD
	aO = dE
	aP = dF
	aQ = dG
	aR = 6
	goto D
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	du = 0
	dv = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
	if aM == dv {
		goto aF
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70]))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71]))) = f0 + -1
	Fn2197(m, aM)
	a = m.M
	G = aM
aG:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+3836)))
	dz = dy + 4
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bC = G + -8
	*(*int32)(unsafe.Add(a, uint32(dA))) = bC
	dB = G + -4
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA | f1&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = du
	*(*int32)(unsafe.Add(a, uint32(G+8))) = du
	dC = dx + 3824
	f2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dy
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC
	bD = G
aH:
	if bD == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD
	goto a
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dt
	eX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dt
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	goto a
aJ:
	fY = *(*int32)(unsafe.Add(a, uint32(Z+F)))
	if fY != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	ds = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < ds {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ds + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aL:
	dq = au + D
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if fW|fX<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at
	dr = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dr {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dr + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aN:
	do = ar + B
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(do+2))))
	if fU|fV<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aq
	dp = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ad:
	fb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	if ay == fb {
		goto aP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33]))) = fd + -1
	Fn2197(m, ay)
	a = m.M
	s = ay
aQ:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+3836)))
	cl = ck + 4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a8 = s + -8
	*(*int32)(unsafe.Add(a, uint32(cm))) = a8
	cn = s + -4
	fe = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm | fe&3
	*(*int32)(unsafe.Add(a, uint32(s+28))) = ci
	*(*int32)(unsafe.Add(a, uint32(s+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(s+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ci
	co = cj + 3824
	ff = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ff + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ck
	*(*int32)(unsafe.Add(a, uint32(cl))) = a8
	t = s
aR:
	if t == 0 {
		goto aD
	}
	cp = 4
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = fg + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(az) <= uint32(a9) {
		aS = a9
		bE = a2
		bF = cp
		goto q
	}
	c = l1 + 12
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	L = a9
aS:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+L))))
	ab = cr + -9
	if 25 < uint32(ab) {
		goto C
	}
	if int32(1)<<(uint(ab)%32)&8388627 != 0 {
		goto aT
	}
	if ab != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	g = b + 96
	fh = m.G0
	d = fh - 48
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cs, aA, fi, l1, 0)
	a = m.M
	gT = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gU
	aB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fj != 1 {
		goto aU
	}
	gV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = gW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
F:
	m.G0 = d + 48
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cw != -1 {
		dL = cv
		dM = aC
		cb = eU
		dN = cw
		goto B
	}
	if aC == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = l1 + 24
	bb = b + 16
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	n = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(n+-2) < 62 {
		goto aV
	}
	if cx&1 != 0 {
		goto aW
	}
	cy = Fn3049(m, aE, n)
	a = m.M
	if cy != 0 {
		be = cy
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = e8 + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aw) <= uint32(a5) {
		a7 = a5
		goto aX
	}
	ce = b + 148
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = a5
aY:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+K))))
	cf = a6 + -9
	if 23 < uint32(cf) {
		goto z
	}
	if int32(1)<<(uint(cf)%32)&8388627 == 0 {
		goto z
	}
	cg = K + 1
	if aw != cg {
		K = cg
		goto aY
	}
	a7 = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fa != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+96, e3, e4, e5, l1, base.B2i32(e6 == 2))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e7 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	eu = cd
	goto y
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = Y + 5
	F = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = Y + 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e2 = base.B2i32(uint32(r) <= uint32(aa))
	if uint32(r) <= uint32(aa) {
		goto n
	}
	if uint32(F) <= uint32(av) {
		goto aJ
	}
	goto n
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = as + 4
	D = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = as + 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e1 = base.B2i32(uint32(E) <= uint32(X))
	if uint32(E) <= uint32(X) {
		goto m
	}
	if uint32(D) <= uint32(at) {
		goto aL
	}
	goto m
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = ap + 4
	B = ap + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = ap + 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e0 = base.B2i32(uint32(C) <= uint32(W))
	if uint32(C) <= uint32(W) {
		goto l
	}
	if uint32(B) <= uint32(aq) {
		goto aN
	}
	goto l
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eT
	if a4 != -1 {
		goto aI
	}
	eu = a3
	goto y
aP:
	ch = Fn4220(m, 20190240)
	a = m.M
	if ch != 0 {
		s = ch
		goto aQ
	}
	Fn1777(m, 20193444)
	a = m.M
	t = 0
	goto aR
a0:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bf
a1:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bi))))
	bj = aF + -9
	if 23 < uint32(bj) {
		goto a2
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto a3
	}
a2:
	bk = b + 96
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cN == 0 {
		goto a4
	}
	fv = cN + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fv)
	Fn11279(m, bk, l1, aF)
	a = m.M
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fx = fw + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fx)
a5:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cO == -1 {
		goto a6
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = fz
	af = ac
	ag = base.I32_wrap_i64(int64(uint64(eV) >> 32))
	ah = base.I32_wrap_i64(eV)
	ai = cO
	goto r
a7:
	aS = az
	bE = ab
	bF = cp
	goto q
aT:
	cM = L + 1
	if az != cM {
		L = cM
		goto aS
	}
	goto a7
aU:
	gX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gY
	if uint32(aA) <= uint32(aB) {
		ba = aB
		goto G
	}
	N = aB
a8:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cs+N))))
	switch fk + -9 {
	case 0, 1, 4, 23:
		goto a9
	default:
	case 49:
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	cu = N
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	goto F
ba:
	gZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	cu = ba
	goto bb
bc:
	ba = aA
	goto G
a9:
	ct = N + 1
	if aA != ct {
		N = ct
		goto a8
	}
	goto bc
H:
	cL = 6
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bf) < uint32(bg) {
		goto a0
	}
	ae = bf
	af = aC
	ag = az
	ah = cq
	ai = cL
	goto r
bd:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = be
	goto H
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cB != 0 {
		cK = cB
		goto be
	}
	fm = 0
	cC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fm
	if cC != 0 {
		h = cC
		goto c
	}
	fn = 0
	cD = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fn
	if cD != 0 {
		h = cD
		goto c
	}
	fo = 0
	cE = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fo
	if cE != 0 {
		h = cE
		goto c
	}
	fp = 0
	cF = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fp
	if cF != 0 {
		h = cF
		goto c
	}
	fq = 0
	cG = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fq
	if cG != 0 {
		h = cG
		goto c
	}
	fr = 0
	cH = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fr
	if cH != 0 {
		h = cH
		goto c
	}
	fs = 0
	cI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fs
	if cI != 0 {
		h = cI
		goto c
	}
	ft = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ft
	if cJ != 0 {
		h = cJ
		goto c
	}
	bd = Fn12722(m, 40)
	a = m.M
	if bd == 0 {
		goto bd
	}
	Fn11346(m, bd)
	a = m.M
	h = bd
c:
	*(*int32)(unsafe.Add(a, uint32(aD))) = h
	cK = h
be:
	fu = Fn11347(m, cK, aE, n, cx&1)
	a = m.M
	be = fu
	goto s
aW:
	if uint32(n) < 2 {
		goto bf
	}
	bc = Fn3042(m, n, 127)
	a = m.M
	if bc == 0 {
		goto bg
	}
	cz = Fn3222(m, bc)
	a = m.M
	if n == 0 {
		goto bh
	}
	base.MemoryCopy(m, cz, aE, n)
bh:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+n))) = uint8(fl)
	u = bc
	goto H
bg:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	cA = Fn3049(m, aE, n)
	a = m.M
	if cA != 0 {
		be = cA
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fA = m.G0
	aG = fA - 16
	m.G0 = aG
	cP = Fn1807(m, t, u, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cP
	if cP == -1 {
		goto bi
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cQ {
		goto I
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR
	if cR != 0 {
		goto I
	}
	Fn2144(m, ac)
	a = m.M
I:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto J
	}
	Fn2144(m, u)
	a = m.M
J:
	m.G0 = aG + 16
	cU = bh
	cV = aF
bj:
	e = b + 96
	fB = m.G0
	o = fB - 32
	m.G0 = o
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(bm) {
		c0 = bm
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bm
bk:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+P))))
	switch cX + -9 {
	case 0, 1, 4, 23:
		goto bl
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bm
	case 35:
		goto bn
	default:
	}
	if cX == 125 {
		goto bo
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
f:
	m.G0 = o + 32
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 == -1 {
		goto bp
	}
	x = c1
	y = aH
	z = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	A = base.I32_wrap_i64(ca)
	j = c2
	goto b
bq:
	ae = bg
	af = bj
	ag = bh
	ah = aF
	ai = cL
	goto r
a3:
	bl = bi + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bl
	if bg != bl {
		bi = bl
		goto a1
	}
	goto bq
a4:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 22
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = fy
	goto a5
bi:
	Fn11345(m, aG+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if cY == 125 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto f
bs:
	c0 = O
	goto K
bl:
	bq = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	if O != bq {
		P = bq
		goto bk
	}
	goto bs
bo:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	goto f
bn:
	bn = P + 1
	if uint32(O) <= uint32(bn) {
		bp = bn
		goto M
	}
	v = bn
bt:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW+v))))
	bo = cY + -9
	if 25 < uint32(bo) {
		goto L
	}
	if int32(1)<<(uint(bo)%32)&8388627 != 0 {
		goto bu
	}
	if bo != 25 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	Fn11300(m, o+12, c, l1)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fC != -1 {
		fD = *(*int32)(unsafe.Add(a, uint32(o)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = fD
		g1 = *(*int64)(unsafe.Add(a, uint32(o)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = g1
		g2 = *(*int64)(unsafe.Add(a, uint32(o)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = g2
		goto f
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	goto f
bv:
	bp = O
	goto M
bu:
	cZ = v + 1
	if uint32(cZ) < uint32(O) {
		v = cZ
		goto bt
	}
	goto bv
br:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto f
bp:
	if aH == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	br = b + 56
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	p = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(p+-2) < 62 {
		goto bw
	}
	if c3&1 != 0 {
		goto bx
	}
	c4 = Fn3049(m, aI, p)
	a = m.M
	if c4 != 0 {
		bu = c4
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) < uint32(bw) {
		goto by
	}
	dD = bv
	dE = aH
	dF = cU
	dG = cV
	goto E
bz:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	w = bu
	goto N
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c7 != 0 {
		dg = c7
		goto bA
	}
	fF = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fF
	if c8 != 0 {
		i = c8
		goto d
	}
	fG = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fG
	if c9 != 0 {
		i = c9
		goto d
	}
	fH = 0
	da = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fH
	if da != 0 {
		i = da
		goto d
	}
	fI = 0
	db = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fI
	if db != 0 {
		i = db
		goto d
	}
	fJ = 0
	dc = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fJ
	if dc != 0 {
		i = dc
		goto d
	}
	fK = 0
	dd = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fK
	if dd != 0 {
		i = dd
		goto d
	}
	fL = 0
	de = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fL
	if de != 0 {
		i = de
		goto d
	}
	fM = 0
	df = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fM
	if df != 0 {
		i = df
		goto d
	}
	bt = Fn12722(m, 40)
	a = m.M
	if bt == 0 {
		goto bz
	}
	Fn11346(m, bt)
	a = m.M
	i = bt
d:
	*(*int32)(unsafe.Add(a, uint32(aD))) = i
	dg = i
bA:
	fN = Fn11347(m, dg, aI, p, c3&1)
	a = m.M
	bu = fN
	goto t
bx:
	if uint32(p) < 2 {
		goto bB
	}
	bs = Fn3042(m, p, 127)
	a = m.M
	if bs == 0 {
		goto bC
	}
	c5 = Fn3222(m, bs)
	a = m.M
	if p == 0 {
		goto bD
	}
	base.MemoryCopy(m, c5, aI, p)
bD:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(c5+p))) = uint8(fE)
	w = bs
	goto N
bC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	c6 = Fn3049(m, aI, p)
	a = m.M
	if c6 != 0 {
		bu = c6
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = bv
bE:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx+by))))
	bz = aJ + -9
	if 23 < uint32(bz) {
		goto bF
	}
	if int32(1)<<(uint(bz)%32)&8388627 != 0 {
		goto bG
	}
bF:
	bA = b + 96
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dh == 0 {
		goto bH
	}
	fO = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fO)
	Fn11279(m, bA, l1, aJ)
	a = m.M
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fQ = fP + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fQ)
bI:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if di != -1 {
		eW = *(*int64)(unsafe.Add(a, uint32(b)+104))
		fS = *(*int32)(unsafe.Add(a, uint32(b)+112))
		aN = fS
		aO = ad
		aP = base.I32_wrap_i64(int64(uint64(eW) >> 32))
		aQ = base.I32_wrap_i64(eW)
		aR = di
		goto D
	}
	fT = m.G0
	aK = fT - 16
	m.G0 = aK
	dj = Fn1807(m, t, w, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dj
	if dj == -1 {
		goto bJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto O
	}
	Fn2144(m, ad)
	a = m.M
O:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto P
	}
	Fn2144(m, w)
	a = m.M
P:
	m.G0 = aK + 16
	cU = bx
	cV = aJ
	goto bj
bK:
	dD = bw
	dE = bz
	dF = bx
	dG = aJ
	goto E
bG:
	bB = by + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bB
	if bw != bB {
		by = bB
		goto bE
	}
	goto bK
bH:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 22
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = fR
	goto bI
bJ:
	Fn11345(m, aK+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	bD = dv
	goto aH
aF:
	dw = Fn4220(m, 20187664)
	a = m.M
	if dw == 0 {
		goto bL
	}
	G = dw
	goto aG
aB:
	aS = L
	bE = ab
	bF = 17
	goto q
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dT != 0 {
		goto bM
	}
	aW = K
	T = 22
	aX = aw
	a1 = b9
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gl == 0 {
		goto Q
	}
	if 9 < uint32(T) {
		goto Q
	}
	if int32(1)<<(uint(T)%32)&888 != 0 {
		goto bN
	}
Q:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gm
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	ei = b + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	if 8 < uint32(bQ) {
		goto bO
	}
	if bQ == 0 {
		goto R
	}
	bR = b + 20
	ej = bQ
bP:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ek = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = el
	if el != 0 {
		goto S
	}
	Fn2144(m, bS)
	a = m.M
S:
	em = ej + -1
	if em != 0 {
		bR = bR + 4
		ej = em
		goto bP
	}
R:
	goto a
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hd
	Fn11309(m, b+56, b+96)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gs == 0 {
		goto bQ
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hh
	aZ = b + 140
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = 0
	gu = m.G0
	f = gu - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	gv = Fn8814(m, b+96, f+12)
	a = m.M
	if gv == et {
		goto bR
	}
	Fn8600(m, 20089860, 55, f+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	dU = -1
	f4 = dT + dU
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(f4)
	Fn11279(m, b+96, l1, a6)
	a = m.M
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dV = f5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dV)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dW != dU {
		f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
		g5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		aW = f6
		T = dW
		aX = bG
		a1 = g5
		goto u
	}
	q = b + 16
	aT = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if uint32(aT) < 9 {
		goto bS
	}
	dX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dX != aT {
		bH = dX
		goto bT
	}
	Fn11307(m, q)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = f7
bT:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bH + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f8+bH<<2))) = bG
bU:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bJ) < uint32(d1) {
		goto bV
	}
	H = bJ
	I = 3
	J = cc
g:
	aW = H
	T = I
	aX = J&255<<8 | 1
	a1 = b9
	goto u
bS:
	dY = b + 20
	if aT == 8 {
		goto bW
	}
	bI = b + 52
	dZ = aT
	d0 = dY
bX:
	*(*int32)(unsafe.Add(a, uint32(d0+dZ<<2))) = bG
	gb = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = gb + 1
	goto bU
bW:
	Fn11307(m, q)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = dY
	dZ = f9
	d0 = ga
	goto bX
bV:
	d2 = b + 20
	d3 = bJ
	Q = d1
	bK = dV
	R = cc
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = d3
bZ:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+S))))
	switch d5 + -9 {
	case 0, 1, 4, 23:
		goto b0
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b1
	case 35:
		goto b2
	default:
	}
	if d5 == 93 {
		goto b3
	}
b1:
	H = S
	I = 8
	J = R
	goto g
b4:
	H = bP
	I = 3
	J = ak
	goto g
U:
	if ak != 93 {
		goto b5
	}
	H = aj
	I = 19
	J = R
	goto g
b3:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = S + 1
	goto T
b2:
	aU = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	d6 = 6
	if uint32(Q) <= uint32(aU) {
		H = aU
		I = d6
		J = R
		goto g
	}
	aj = aU
b6:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d4+aj))))
	d7 = ak + -9
	if 23 < uint32(d7) {
		goto U
	}
	if int32(1)<<(uint(d7)%32)&8388627 == 0 {
		goto U
	}
	bM = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if Q != bM {
		aj = bM
		goto b6
	}
	H = Q
	I = d6
	J = R
	goto g
b7:
	H = Q
	I = 3
	J = R
	goto g
b0:
	bL = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bL
	if Q != bL {
		S = bL
		goto bZ
	}
	goto b7
b5:
	if bK&255 != 0 {
		goto b8
	}
	eb = aj
	ec = 22
b9:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aW = eb
	T = ec
	aX = gf
	a1 = g6
	goto u
ca:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aV) < 9 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ee != aV {
		bN = ee
		goto cc
	}
	Fn11307(m, b+16)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = gg
cc:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(gh+bN<<2))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN + 1
cd:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bP) < uint32(eh) {
		d3 = bP
		Q = eh
		bK = d9
		R = ak
		goto bY
	}
	goto b4
b8:
	d8 = -1
	gc = bK + d8
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gc)
	Fn11279(m, b+96, l1, ak)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	d9 = gd + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ea == d8 {
		goto ca
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eb = ge
	ec = ea
	goto b9
cb:
	if aV != 8 {
		ef = aV
		bO = b + 52
		eg = d2
		goto ce
	}
	Fn11307(m, b+16)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = gi
	bO = d2
	eg = gj
ce:
	*(*int32)(unsafe.Add(a, uint32(eg+ef<<2))) = ed
	gk = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = gk + 1
	goto cd
bN:
	aY = b + 96
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	switch gn + -1 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	}
v:
	goto T
bO:
	en = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if eo == 0 {
		goto ch
	}
	bT = en
	ep = eo
ci:
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eq {
		goto V
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = er
	if er != 0 {
		goto V
	}
	Fn2144(m, bU)
	a = m.M
V:
	es = ep + -1
	if es != 0 {
		bT = bT + 4
		ep = es
		goto ci
	}
ch:
	Fn12725(m, en)
	a = m.M
	goto R
W:
	gr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Fn12725(m, gr)
	a = m.M
	goto v
cg:
	gq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gq != 0 {
		goto W
	}
	goto v
cf:
	gp = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gp == 0 {
		goto v
	}
	goto W
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gy
	goto a
cj:
	Fn9035(m, b+96)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	gx = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gx
	goto a
bR:
	gw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = gw
	hi = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 2
	m.G0 = f + 32
	goto cj
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	goto a
ck:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eK = bX
	goto X
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if eA != 0 {
		eJ = eA
		goto cl
	}
	gA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = gA
	if eB != 0 {
		l = eB
		goto e
	}
	gB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = gB
	if eC != 0 {
		l = eC
		goto e
	}
	gC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = gC
	if eD != 0 {
		l = eD
		goto e
	}
	gD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = gD
	if eE != 0 {
		l = eE
		goto e
	}
	gE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = gE
	if eF != 0 {
		l = eF
		goto e
	}
	gF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gF
	if eG != 0 {
		l = eG
		goto e
	}
	gG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = gG
	if eH != 0 {
		l = eH
		goto e
	}
	gH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = gH
	if eI != 0 {
		l = eI
		goto e
	}
	bW = Fn12722(m, 40)
	a = m.M
	if bW == 0 {
		goto ck
	}
	Fn11346(m, bW)
	a = m.M
	l = bW
e:
	*(*int32)(unsafe.Add(a, uint32(ev))) = l
	eJ = l
cl:
	gI = Fn11347(m, eJ, a0, k, ew&1)
	a = m.M
	bX = gI
	goto p
ay:
	if uint32(k) < 2 {
		goto cm
	}
	bV = Fn3042(m, k, 127)
	a = m.M
	if bV == 0 {
		goto cn
	}
	ey = Fn3222(m, bV)
	a = m.M
	if k == 0 {
		goto co
	}
	base.MemoryCopy(m, ey, a0, k)
co:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(ey+k))) = uint8(gz)
	eK = bV
	goto X
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ez = Fn3049(m, a0, k)
	a = m.M
	if ez != 0 {
		bX = ez
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bY = r
	goto as
o:
	U = 6
	V = bY
	goto h
at:
	eL = 6
	goto au
av:
	eM = av
	goto aw
al:
	b3 = E
	goto am
x:
	al = 6
	am = b3
	goto j
an:
	eO = 6
	goto ao
ap:
	eP = at
	goto aq
af:
	b6 = C
	goto ag
w:
	an = 6
	ao = b6
	goto i
ah:
	eR = 6
	goto ai
aj:
	eS = aq
	goto ak
}
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cc, eY, b, a2, eZ, ap, aq, B, ar, W, C, e0, as, at, D, au int32
	var X, E, e1, Y, av, F, Z, aa, r, e2, e3, e4, e5, e6, a3, cd int32
	var a4, e7, e8, a5, aw, ce, e9, K, a6, cf, cg, a7, fa, fb, ax, ay int32
	var fc, fd, ch, s, ci, cj, ck, cl, cm, a8, cn, fe, co, ff, t, cp int32
	var fg, a9, az, c, cq, L, cr, ab, g, fh, d, cs, aA, fi, aB, fj int32
	var N, fk, ct, ba, cu, cv, aC, cw, aD, bb, cx, aE, n, cy, bc, cz int32
	var fl, cA, cB, fm, cC, fn, cD, fo, cE, fp, cF, fq, cG, fr, cH, fs int32
	var cI, ft, cJ, bd, h, cK, fu, be, u, cL, bf, bg, cM, bh, bi, aF int32
	var bj, bk, cN, fv, fw, fx, fy, ac, cO, fz, bl, fA, aG, cP, cQ, cR int32
	var cS, cT, cU, cV, e, fB, o, bm, O, cW, P, cX, bn, v, cY, bo int32
	var fC, fD, cZ, bp, bq, c0, c1, aH, c2, br, c3, aI, p, c4, bs, c5 int32
	var fE, c6, c7, fF, c8, fG, c9, fH, da, fI, db, fJ, dc, fK, dd, fL int32
	var de, fM, df, bt, i, dg, fN, bu, w, bv, bw, bx, by, aJ, bz, bA int32
	var dh, fO, fP, fQ, fR, ad, di, fS, bB, fT, aK, dj, dk, dl, dm, dn int32
	var do, fU, fV, dp, dq, fW, fX, dr, fY, ds, dt, du, dv, aL, aM, fZ int32
	var f0, dw, G, dx, dy, dz, dA, bC, dB, f1, dC, f2, bD, dD, dE, dF int32
	var dG, aN, aO, aP, aQ, aR, dH, dI, ae, af, ag, ah, ai, dJ, dK, aS int32
	var bE, bF, dL, dM, dN, x, y, z, A, j, f3, dO, dP, dQ, dR, dS int32
	var dT, dU, f4, f5, dV, bG, dW, f6, q, aT, dX, f7, bH, f8, dY, f9 int32
	var ga, bI, dZ, d0, gb, bJ, d1, d2, d3, Q, bK, R, d4, S, d5, bL int32
	var aU, d6, aj, ak, d7, bM, d8, gc, gd, d9, ea, ge, eb, ec, gf, ed int32
	var aV, ee, gg, bN, gh, gi, gj, ef, bO, eg, gk, bP, eh, H, I, J int32
	var aW, T, aX, gl, gm, ei, bQ, bR, ej, bS, ek, el, em, en, eo, bT int32
	var ep, bU, eq, er, es, aY, gn, gp, gq, gr, gs, aZ, gt, et, gu, f int32
	var gv, gw, gx, gy, eu, k, ev, ew, a0, ex, bV, ey, gz, ez, eA, gA int32
	var eB, gB, eC, gC, eD, gD, eE, gE, eF, gF, eG, gG, eH, gH, eI, bW int32
	var l, eJ, gI, bX, eK, bY, bZ, gJ, b0, gK, b1, gL, b2, gM, eL, eM int32
	var U, V, b3, eN, gN, b4, gO, b5, gP, eO, eP, al, am, b6, eQ, gQ int32
	var b7, gR, b8, gS, eR, eS, an, ao int32
	var b9, eT, gT, gU, gV, gW, gX, gY, gZ, g0, eU, eV, g1, g2, g3, g4 int64
	var ca, eW, eX, cb, g5, g6, a1, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = e0, e1, e2, gM, gP, gS
	cc = 0
	b9 = 0
	eY = m.G0
	b = eY - 160
	m.G0 = b
	a2 = l2 & 255
	switch a2 + -91 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Z
	case 11:
		goto aa
	case 19:
		goto ab
	case 25:
		goto ac
	case 32:
		goto ad
	default:
	}
	if a2 == 34 {
		goto ae
	}
Z:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11311(m, l0, l1+12, l2, eZ)
	a = m.M
a:
	m.G0 = b + 160
	return
l:
	if uint32(B) < uint32(C) {
		goto af
	}
	b6 = B
ag:
	if uint32(C) <= uint32(B) {
		goto w
	}
	eQ = 10
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+B))))
	if gQ != 117 {
		an = eQ
		ao = B
		goto i
	}
	b7 = ap + 2
	if uint32(C) <= uint32(b7) {
		goto w
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b7))))
	if gR != 108 {
		an = eQ
		ao = b7
		goto i
	}
	if uint32(C) <= uint32(W) {
		an = 6
		ao = b6
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gS = base.B2i32(b8 == 108)
	if b8 == 108 {
		goto ah
	}
	eR = 10
ai:
	if b8 == 108 {
		goto aj
	}
	eS = W
ak:
	an = eR
	ao = eS
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto a
m:
	if uint32(D) < uint32(E) {
		goto al
	}
	b3 = D
am:
	if uint32(E) <= uint32(D) {
		goto x
	}
	eN = 10
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(au+D))))
	if gN != 114 {
		al = eN
		am = D
		goto j
	}
	b4 = as + 2
	if uint32(E) <= uint32(b4) {
		goto x
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(au+b4))))
	if gO != 117 {
		al = eN
		am = b4
		goto j
	}
	if uint32(E) <= uint32(X) {
		al = 6
		am = b3
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+X))))
	gP = base.B2i32(b5 == 101)
	if b5 == 101 {
		goto an
	}
	eO = 10
ao:
	if b5 == 101 {
		goto ap
	}
	eP = X
aq:
	al = eO
	am = eP
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto a
n:
	if uint32(F) < uint32(r) {
		goto ar
	}
	bY = F
as:
	if uint32(r) <= uint32(F) {
		goto o
	}
	bZ = 10
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+F))))
	if gJ != 97 {
		U = bZ
		V = F
		goto h
	}
	b0 = Y + 2
	if uint32(r) <= uint32(b0) {
		goto o
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b0))))
	if gK != 108 {
		U = bZ
		V = b0
		goto h
	}
	b1 = Y + 3
	if uint32(r) <= uint32(b1) {
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b1))))
	if gL != 115 {
		U = bZ
		V = b1
		goto h
	}
	if uint32(r) <= uint32(aa) {
		U = 6
		V = bY
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aa))))
	gM = base.B2i32(b2 == 101)
	if b2 == 101 {
		goto at
	}
	eL = 10
au:
	if b2 == 101 {
		goto av
	}
	eM = aa
aw:
	U = eL
	V = eM
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto a
y:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	ev = l1 + 24
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k+-2) < 62 {
		goto ax
	}
	if ew&1 != 0 {
		goto ay
	}
	ex = Fn3049(m, a0, k)
	a = m.M
	if ex != 0 {
		bX = ex
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if a6 != 93 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + 1
	dQ = 0
	dR = Fn1558(m, dQ)
	a = m.M
	if dR == dQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
b:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f3 == 0 {
		goto A
	}
	if 9 < uint32(j) {
		goto A
	}
	if int32(1)<<(uint(j)%32)&888 != 0 {
		goto k
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
B:
	x = dL
	y = dM
	z = base.I32_wrap_i64(int64(uint64(cb) >> 32))
	A = base.I32_wrap_i64(cb)
	j = dN
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS
	dL = aS
	dM = bE
	cb = b9
	dN = bF
	goto B
C:
	if cr != 125 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	goto k
r:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		x = ae
		y = af
		z = ag
		A = ah
		j = ai
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		x = ae
		y = af
		z = ag
		A = ah
		j = ai
		goto b
	}
	Fn2144(m, u)
	a = m.M
	x = ae
	y = af
	z = ag
	A = ah
	j = ai
	goto b
D:
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		x = aN
		y = aO
		z = aP
		A = aQ
		j = aR
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		x = aN
		y = aO
		z = aP
		A = aQ
		j = aR
		goto b
	}
	Fn2144(m, w)
	a = m.M
	x = aN
	y = aO
	z = aP
	A = aQ
	j = aR
	goto b
E:
	aN = dD
	aO = dE
	aP = dF
	aQ = dG
	aR = 6
	goto D
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	du = 0
	dv = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
	if aM == dv {
		goto aF
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70]))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71]))) = f0 + -1
	Fn2197(m, aM)
	a = m.M
	G = aM
aG:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+3836)))
	dz = dy + 4
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bC = G + -8
	*(*int32)(unsafe.Add(a, uint32(dA))) = bC
	dB = G + -4
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA | f1&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = du
	*(*int32)(unsafe.Add(a, uint32(G+8))) = du
	dC = dx + 3824
	f2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dy
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC
	bD = G
aH:
	if bD == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD
	goto a
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dt
	eX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dt
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	goto a
aJ:
	fY = *(*int32)(unsafe.Add(a, uint32(Z+F)))
	if fY != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	ds = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < ds {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ds + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aL:
	dq = au + D
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if fW|fX<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at
	dr = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dr {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dr + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aN:
	do = ar + B
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(do+2))))
	if fU|fV<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aq
	dp = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ad:
	fb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	if ay == fb {
		goto aP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33]))) = fd + -1
	Fn2197(m, ay)
	a = m.M
	s = ay
aQ:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+3836)))
	cl = ck + 4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a8 = s + -8
	*(*int32)(unsafe.Add(a, uint32(cm))) = a8
	cn = s + -4
	fe = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm | fe&3
	*(*int32)(unsafe.Add(a, uint32(s+28))) = ci
	*(*int32)(unsafe.Add(a, uint32(s+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(s+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ci
	co = cj + 3824
	ff = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ff + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ck
	*(*int32)(unsafe.Add(a, uint32(cl))) = a8
	t = s
aR:
	if t == 0 {
		goto aD
	}
	cp = 4
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = fg + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(az) <= uint32(a9) {
		aS = a9
		bE = a2
		bF = cp
		goto q
	}
	c = l1 + 12
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	L = a9
aS:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+L))))
	ab = cr + -9
	if 25 < uint32(ab) {
		goto C
	}
	if int32(1)<<(uint(ab)%32)&8388627 != 0 {
		goto aT
	}
	if ab != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	g = b + 96
	fh = m.G0
	d = fh - 48
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cs, aA, fi, l1, 0)
	a = m.M
	gT = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gU
	aB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fj != 1 {
		goto aU
	}
	gV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = gW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
F:
	m.G0 = d + 48
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cw != -1 {
		dL = cv
		dM = aC
		cb = eU
		dN = cw
		goto B
	}
	if aC == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = l1 + 24
	bb = b + 16
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	n = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(n+-2) < 62 {
		goto aV
	}
	if cx&1 != 0 {
		goto aW
	}
	cy = Fn3049(m, aE, n)
	a = m.M
	if cy != 0 {
		be = cy
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = e8 + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aw) <= uint32(a5) {
		a7 = a5
		goto aX
	}
	ce = b + 148
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = a5
aY:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+K))))
	cf = a6 + -9
	if 23 < uint32(cf) {
		goto z
	}
	if int32(1)<<(uint(cf)%32)&8388627 == 0 {
		goto z
	}
	cg = K + 1
	if aw != cg {
		K = cg
		goto aY
	}
	a7 = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fa != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+96, e3, e4, e5, l1, base.B2i32(e6 == 2))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e7 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	eu = cd
	goto y
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = Y + 5
	F = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = Y + 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e2 = base.B2i32(uint32(r) <= uint32(aa))
	if uint32(r) <= uint32(aa) {
		goto n
	}
	if uint32(F) <= uint32(av) {
		goto aJ
	}
	goto n
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = as + 4
	D = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = as + 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e1 = base.B2i32(uint32(E) <= uint32(X))
	if uint32(E) <= uint32(X) {
		goto m
	}
	if uint32(D) <= uint32(at) {
		goto aL
	}
	goto m
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = ap + 4
	B = ap + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = ap + 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e0 = base.B2i32(uint32(C) <= uint32(W))
	if uint32(C) <= uint32(W) {
		goto l
	}
	if uint32(B) <= uint32(aq) {
		goto aN
	}
	goto l
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eT
	if a4 != -1 {
		goto aI
	}
	eu = a3
	goto y
aP:
	ch = Fn4220(m, 20190240)
	a = m.M
	if ch != 0 {
		s = ch
		goto aQ
	}
	Fn1777(m, 20193444)
	a = m.M
	t = 0
	goto aR
a0:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bf
a1:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bi))))
	bj = aF + -9
	if 23 < uint32(bj) {
		goto a2
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto a3
	}
a2:
	bk = b + 96
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cN == 0 {
		goto a4
	}
	fv = cN + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fv)
	Fn11280(m, bk, l1, aF)
	a = m.M
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fx = fw + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fx)
a5:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cO == -1 {
		goto a6
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = fz
	af = ac
	ag = base.I32_wrap_i64(int64(uint64(eV) >> 32))
	ah = base.I32_wrap_i64(eV)
	ai = cO
	goto r
a7:
	aS = az
	bE = ab
	bF = cp
	goto q
aT:
	cM = L + 1
	if az != cM {
		L = cM
		goto aS
	}
	goto a7
aU:
	gX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gY
	if uint32(aA) <= uint32(aB) {
		ba = aB
		goto G
	}
	N = aB
a8:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cs+N))))
	switch fk + -9 {
	case 0, 1, 4, 23:
		goto a9
	default:
	case 49:
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	cu = N
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	goto F
ba:
	gZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	cu = ba
	goto bb
bc:
	ba = aA
	goto G
a9:
	ct = N + 1
	if aA != ct {
		N = ct
		goto a8
	}
	goto bc
H:
	cL = 6
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bf) < uint32(bg) {
		goto a0
	}
	ae = bf
	af = aC
	ag = az
	ah = cq
	ai = cL
	goto r
bd:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = be
	goto H
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cB != 0 {
		cK = cB
		goto be
	}
	fm = 0
	cC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fm
	if cC != 0 {
		h = cC
		goto c
	}
	fn = 0
	cD = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fn
	if cD != 0 {
		h = cD
		goto c
	}
	fo = 0
	cE = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fo
	if cE != 0 {
		h = cE
		goto c
	}
	fp = 0
	cF = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fp
	if cF != 0 {
		h = cF
		goto c
	}
	fq = 0
	cG = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fq
	if cG != 0 {
		h = cG
		goto c
	}
	fr = 0
	cH = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fr
	if cH != 0 {
		h = cH
		goto c
	}
	fs = 0
	cI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fs
	if cI != 0 {
		h = cI
		goto c
	}
	ft = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ft
	if cJ != 0 {
		h = cJ
		goto c
	}
	bd = Fn12722(m, 40)
	a = m.M
	if bd == 0 {
		goto bd
	}
	Fn11346(m, bd)
	a = m.M
	h = bd
c:
	*(*int32)(unsafe.Add(a, uint32(aD))) = h
	cK = h
be:
	fu = Fn11347(m, cK, aE, n, cx&1)
	a = m.M
	be = fu
	goto s
aW:
	if uint32(n) < 2 {
		goto bf
	}
	bc = Fn3042(m, n, 127)
	a = m.M
	if bc == 0 {
		goto bg
	}
	cz = Fn3222(m, bc)
	a = m.M
	if n == 0 {
		goto bh
	}
	base.MemoryCopy(m, cz, aE, n)
bh:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+n))) = uint8(fl)
	u = bc
	goto H
bg:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	cA = Fn3049(m, aE, n)
	a = m.M
	if cA != 0 {
		be = cA
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fA = m.G0
	aG = fA - 16
	m.G0 = aG
	cP = Fn1807(m, t, u, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cP
	if cP == -1 {
		goto bi
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cQ {
		goto I
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR
	if cR != 0 {
		goto I
	}
	Fn2144(m, ac)
	a = m.M
I:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto J
	}
	Fn2144(m, u)
	a = m.M
J:
	m.G0 = aG + 16
	cU = bh
	cV = aF
bj:
	e = b + 96
	fB = m.G0
	o = fB - 32
	m.G0 = o
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(bm) {
		c0 = bm
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bm
bk:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+P))))
	switch cX + -9 {
	case 0, 1, 4, 23:
		goto bl
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bm
	case 35:
		goto bn
	default:
	}
	if cX == 125 {
		goto bo
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
f:
	m.G0 = o + 32
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 == -1 {
		goto bp
	}
	x = c1
	y = aH
	z = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	A = base.I32_wrap_i64(ca)
	j = c2
	goto b
bq:
	ae = bg
	af = bj
	ag = bh
	ah = aF
	ai = cL
	goto r
a3:
	bl = bi + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bl
	if bg != bl {
		bi = bl
		goto a1
	}
	goto bq
a4:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 22
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = fy
	goto a5
bi:
	Fn11345(m, aG+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if cY == 125 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto f
bs:
	c0 = O
	goto K
bl:
	bq = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	if O != bq {
		P = bq
		goto bk
	}
	goto bs
bo:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	goto f
bn:
	bn = P + 1
	if uint32(O) <= uint32(bn) {
		bp = bn
		goto M
	}
	v = bn
bt:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW+v))))
	bo = cY + -9
	if 25 < uint32(bo) {
		goto L
	}
	if int32(1)<<(uint(bo)%32)&8388627 != 0 {
		goto bu
	}
	if bo != 25 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	Fn11300(m, o+12, c, l1)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fC != -1 {
		fD = *(*int32)(unsafe.Add(a, uint32(o)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = fD
		g1 = *(*int64)(unsafe.Add(a, uint32(o)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = g1
		g2 = *(*int64)(unsafe.Add(a, uint32(o)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = g2
		goto f
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	goto f
bv:
	bp = O
	goto M
bu:
	cZ = v + 1
	if uint32(cZ) < uint32(O) {
		v = cZ
		goto bt
	}
	goto bv
br:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto f
bp:
	if aH == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	br = b + 56
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	p = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(p+-2) < 62 {
		goto bw
	}
	if c3&1 != 0 {
		goto bx
	}
	c4 = Fn3049(m, aI, p)
	a = m.M
	if c4 != 0 {
		bu = c4
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) < uint32(bw) {
		goto by
	}
	dD = bv
	dE = aH
	dF = cU
	dG = cV
	goto E
bz:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	w = bu
	goto N
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c7 != 0 {
		dg = c7
		goto bA
	}
	fF = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fF
	if c8 != 0 {
		i = c8
		goto d
	}
	fG = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fG
	if c9 != 0 {
		i = c9
		goto d
	}
	fH = 0
	da = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fH
	if da != 0 {
		i = da
		goto d
	}
	fI = 0
	db = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fI
	if db != 0 {
		i = db
		goto d
	}
	fJ = 0
	dc = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fJ
	if dc != 0 {
		i = dc
		goto d
	}
	fK = 0
	dd = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fK
	if dd != 0 {
		i = dd
		goto d
	}
	fL = 0
	de = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fL
	if de != 0 {
		i = de
		goto d
	}
	fM = 0
	df = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fM
	if df != 0 {
		i = df
		goto d
	}
	bt = Fn12722(m, 40)
	a = m.M
	if bt == 0 {
		goto bz
	}
	Fn11346(m, bt)
	a = m.M
	i = bt
d:
	*(*int32)(unsafe.Add(a, uint32(aD))) = i
	dg = i
bA:
	fN = Fn11347(m, dg, aI, p, c3&1)
	a = m.M
	bu = fN
	goto t
bx:
	if uint32(p) < 2 {
		goto bB
	}
	bs = Fn3042(m, p, 127)
	a = m.M
	if bs == 0 {
		goto bC
	}
	c5 = Fn3222(m, bs)
	a = m.M
	if p == 0 {
		goto bD
	}
	base.MemoryCopy(m, c5, aI, p)
bD:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(c5+p))) = uint8(fE)
	w = bs
	goto N
bC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	c6 = Fn3049(m, aI, p)
	a = m.M
	if c6 != 0 {
		bu = c6
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = bv
bE:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx+by))))
	bz = aJ + -9
	if 23 < uint32(bz) {
		goto bF
	}
	if int32(1)<<(uint(bz)%32)&8388627 != 0 {
		goto bG
	}
bF:
	bA = b + 96
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dh == 0 {
		goto bH
	}
	fO = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fO)
	Fn11280(m, bA, l1, aJ)
	a = m.M
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fQ = fP + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fQ)
bI:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if di != -1 {
		eW = *(*int64)(unsafe.Add(a, uint32(b)+104))
		fS = *(*int32)(unsafe.Add(a, uint32(b)+112))
		aN = fS
		aO = ad
		aP = base.I32_wrap_i64(int64(uint64(eW) >> 32))
		aQ = base.I32_wrap_i64(eW)
		aR = di
		goto D
	}
	fT = m.G0
	aK = fT - 16
	m.G0 = aK
	dj = Fn1807(m, t, w, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dj
	if dj == -1 {
		goto bJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto O
	}
	Fn2144(m, ad)
	a = m.M
O:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto P
	}
	Fn2144(m, w)
	a = m.M
P:
	m.G0 = aK + 16
	cU = bx
	cV = aJ
	goto bj
bK:
	dD = bw
	dE = bz
	dF = bx
	dG = aJ
	goto E
bG:
	bB = by + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bB
	if bw != bB {
		by = bB
		goto bE
	}
	goto bK
bH:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 22
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = fR
	goto bI
bJ:
	Fn11345(m, aK+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	bD = dv
	goto aH
aF:
	dw = Fn4220(m, 20187664)
	a = m.M
	if dw == 0 {
		goto bL
	}
	G = dw
	goto aG
aB:
	aS = L
	bE = ab
	bF = 17
	goto q
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dT != 0 {
		goto bM
	}
	aW = K
	T = 22
	aX = aw
	a1 = b9
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gl == 0 {
		goto Q
	}
	if 9 < uint32(T) {
		goto Q
	}
	if int32(1)<<(uint(T)%32)&888 != 0 {
		goto bN
	}
Q:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gm
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	ei = b + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	if 8 < uint32(bQ) {
		goto bO
	}
	if bQ == 0 {
		goto R
	}
	bR = b + 20
	ej = bQ
bP:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ek = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = el
	if el != 0 {
		goto S
	}
	Fn2144(m, bS)
	a = m.M
S:
	em = ej + -1
	if em != 0 {
		bR = bR + 4
		ej = em
		goto bP
	}
R:
	goto a
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hd
	Fn11309(m, b+56, b+96)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gs == 0 {
		goto bQ
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hh
	aZ = b + 140
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = 0
	gu = m.G0
	f = gu - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	gv = Fn8814(m, b+96, f+12)
	a = m.M
	if gv == et {
		goto bR
	}
	Fn8600(m, 20089860, 55, f+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	dU = -1
	f4 = dT + dU
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(f4)
	Fn11280(m, b+96, l1, a6)
	a = m.M
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dV = f5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dV)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dW != dU {
		f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
		g5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		aW = f6
		T = dW
		aX = bG
		a1 = g5
		goto u
	}
	q = b + 16
	aT = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if uint32(aT) < 9 {
		goto bS
	}
	dX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dX != aT {
		bH = dX
		goto bT
	}
	Fn11307(m, q)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = f7
bT:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bH + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f8+bH<<2))) = bG
bU:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bJ) < uint32(d1) {
		goto bV
	}
	H = bJ
	I = 3
	J = cc
g:
	aW = H
	T = I
	aX = J&255<<8 | 1
	a1 = b9
	goto u
bS:
	dY = b + 20
	if aT == 8 {
		goto bW
	}
	bI = b + 52
	dZ = aT
	d0 = dY
bX:
	*(*int32)(unsafe.Add(a, uint32(d0+dZ<<2))) = bG
	gb = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = gb + 1
	goto bU
bW:
	Fn11307(m, q)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = dY
	dZ = f9
	d0 = ga
	goto bX
bV:
	d2 = b + 20
	d3 = bJ
	Q = d1
	bK = dV
	R = cc
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = d3
bZ:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+S))))
	switch d5 + -9 {
	case 0, 1, 4, 23:
		goto b0
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b1
	case 35:
		goto b2
	default:
	}
	if d5 == 93 {
		goto b3
	}
b1:
	H = S
	I = 8
	J = R
	goto g
b4:
	H = bP
	I = 3
	J = ak
	goto g
U:
	if ak != 93 {
		goto b5
	}
	H = aj
	I = 19
	J = R
	goto g
b3:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = S + 1
	goto T
b2:
	aU = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	d6 = 6
	if uint32(Q) <= uint32(aU) {
		H = aU
		I = d6
		J = R
		goto g
	}
	aj = aU
b6:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d4+aj))))
	d7 = ak + -9
	if 23 < uint32(d7) {
		goto U
	}
	if int32(1)<<(uint(d7)%32)&8388627 == 0 {
		goto U
	}
	bM = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if Q != bM {
		aj = bM
		goto b6
	}
	H = Q
	I = d6
	J = R
	goto g
b7:
	H = Q
	I = 3
	J = R
	goto g
b0:
	bL = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bL
	if Q != bL {
		S = bL
		goto bZ
	}
	goto b7
b5:
	if bK&255 != 0 {
		goto b8
	}
	eb = aj
	ec = 22
b9:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aW = eb
	T = ec
	aX = gf
	a1 = g6
	goto u
ca:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aV) < 9 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ee != aV {
		bN = ee
		goto cc
	}
	Fn11307(m, b+16)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = gg
cc:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(gh+bN<<2))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN + 1
cd:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bP) < uint32(eh) {
		d3 = bP
		Q = eh
		bK = d9
		R = ak
		goto bY
	}
	goto b4
b8:
	d8 = -1
	gc = bK + d8
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gc)
	Fn11280(m, b+96, l1, ak)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	d9 = gd + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ea == d8 {
		goto ca
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eb = ge
	ec = ea
	goto b9
cb:
	if aV != 8 {
		ef = aV
		bO = b + 52
		eg = d2
		goto ce
	}
	Fn11307(m, b+16)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = gi
	bO = d2
	eg = gj
ce:
	*(*int32)(unsafe.Add(a, uint32(eg+ef<<2))) = ed
	gk = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = gk + 1
	goto cd
bN:
	aY = b + 96
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	switch gn + -1 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	}
v:
	goto T
bO:
	en = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if eo == 0 {
		goto ch
	}
	bT = en
	ep = eo
ci:
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eq {
		goto V
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = er
	if er != 0 {
		goto V
	}
	Fn2144(m, bU)
	a = m.M
V:
	es = ep + -1
	if es != 0 {
		bT = bT + 4
		ep = es
		goto ci
	}
ch:
	Fn12725(m, en)
	a = m.M
	goto R
W:
	gr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Fn12725(m, gr)
	a = m.M
	goto v
cg:
	gq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gq != 0 {
		goto W
	}
	goto v
cf:
	gp = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gp == 0 {
		goto v
	}
	goto W
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gy
	goto a
cj:
	Fn9035(m, b+96)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	gx = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gx
	goto a
bR:
	gw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = gw
	hi = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 2
	m.G0 = f + 32
	goto cj
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	goto a
ck:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eK = bX
	goto X
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if eA != 0 {
		eJ = eA
		goto cl
	}
	gA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = gA
	if eB != 0 {
		l = eB
		goto e
	}
	gB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = gB
	if eC != 0 {
		l = eC
		goto e
	}
	gC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = gC
	if eD != 0 {
		l = eD
		goto e
	}
	gD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = gD
	if eE != 0 {
		l = eE
		goto e
	}
	gE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = gE
	if eF != 0 {
		l = eF
		goto e
	}
	gF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gF
	if eG != 0 {
		l = eG
		goto e
	}
	gG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = gG
	if eH != 0 {
		l = eH
		goto e
	}
	gH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = gH
	if eI != 0 {
		l = eI
		goto e
	}
	bW = Fn12722(m, 40)
	a = m.M
	if bW == 0 {
		goto ck
	}
	Fn11346(m, bW)
	a = m.M
	l = bW
e:
	*(*int32)(unsafe.Add(a, uint32(ev))) = l
	eJ = l
cl:
	gI = Fn11347(m, eJ, a0, k, ew&1)
	a = m.M
	bX = gI
	goto p
ay:
	if uint32(k) < 2 {
		goto cm
	}
	bV = Fn3042(m, k, 127)
	a = m.M
	if bV == 0 {
		goto cn
	}
	ey = Fn3222(m, bV)
	a = m.M
	if k == 0 {
		goto co
	}
	base.MemoryCopy(m, ey, a0, k)
co:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(ey+k))) = uint8(gz)
	eK = bV
	goto X
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ez = Fn3049(m, a0, k)
	a = m.M
	if ez != 0 {
		bX = ez
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bY = r
	goto as
o:
	U = 6
	V = bY
	goto h
at:
	eL = 6
	goto au
av:
	eM = av
	goto aw
al:
	b3 = E
	goto am
x:
	al = 6
	am = b3
	goto j
an:
	eO = 6
	goto ao
ap:
	eP = at
	goto aq
af:
	b6 = C
	goto ag
w:
	an = 6
	ao = b6
	goto i
ah:
	eR = 6
	goto ai
aj:
	eS = aq
	goto ak
}
func Fn11281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cc, eY, b, a2, eZ, ap, aq, B, ar, W, C, e0, as, at, D, au int32
	var X, E, e1, Y, av, F, Z, aa, r, e2, e3, e4, e5, e6, a3, cd int32
	var a4, e7, e8, a5, aw, ce, e9, K, a6, cf, cg, a7, fa, fb, ax, ay int32
	var fc, fd, ch, s, ci, cj, ck, cl, cm, a8, cn, fe, co, ff, t, cp int32
	var fg, a9, az, c, cq, L, cr, ab, g, fh, d, cs, aA, fi, aB, fj int32
	var N, fk, ct, ba, cu, cv, aC, cw, aD, bb, cx, aE, n, cy, bc, cz int32
	var fl, cA, cB, fm, cC, fn, cD, fo, cE, fp, cF, fq, cG, fr, cH, fs int32
	var cI, ft, cJ, bd, h, cK, fu, be, u, cL, bf, bg, cM, bh, bi, aF int32
	var bj, bk, cN, fv, fw, fx, fy, ac, cO, fz, bl, fA, aG, cP, cQ, cR int32
	var cS, cT, cU, cV, e, fB, o, bm, O, cW, P, cX, bn, v, cY, bo int32
	var fC, fD, cZ, bp, bq, c0, c1, aH, c2, br, c3, aI, p, c4, bs, c5 int32
	var fE, c6, c7, fF, c8, fG, c9, fH, da, fI, db, fJ, dc, fK, dd, fL int32
	var de, fM, df, bt, i, dg, fN, bu, w, bv, bw, bx, by, aJ, bz, bA int32
	var dh, fO, fP, fQ, fR, ad, di, fS, bB, fT, aK, dj, dk, dl, dm, dn int32
	var do, fU, fV, dp, dq, fW, fX, dr, fY, ds, dt, du, dv, aL, aM, fZ int32
	var f0, dw, G, dx, dy, dz, dA, bC, dB, f1, dC, f2, bD, dD, dE, dF int32
	var dG, aN, aO, aP, aQ, aR, dH, dI, ae, af, ag, ah, ai, dJ, dK, aS int32
	var bE, bF, dL, dM, dN, x, y, z, A, j, f3, dO, dP, dQ, dR, dS int32
	var dT, dU, f4, f5, dV, bG, dW, f6, q, aT, dX, f7, bH, f8, dY, f9 int32
	var ga, bI, dZ, d0, gb, bJ, d1, d2, d3, Q, bK, R, d4, S, d5, bL int32
	var aU, d6, aj, ak, d7, bM, d8, gc, gd, d9, ea, ge, eb, ec, gf, ed int32
	var aV, ee, gg, bN, gh, gi, gj, ef, bO, eg, gk, bP, eh, H, I, J int32
	var aW, T, aX, gl, gm, ei, bQ, bR, ej, bS, ek, el, em, en, eo, bT int32
	var ep, bU, eq, er, es, aY, gn, gp, gq, gr, gs, aZ, gt, et, gu, f int32
	var gv, gw, gx, gy, eu, k, ev, ew, a0, ex, bV, ey, gz, ez, eA, gA int32
	var eB, gB, eC, gC, eD, gD, eE, gE, eF, gF, eG, gG, eH, gH, eI, bW int32
	var l, eJ, gI, bX, eK, bY, bZ, gJ, b0, gK, b1, gL, b2, gM, eL, eM int32
	var U, V, b3, eN, gN, b4, gO, b5, gP, eO, eP, al, am, b6, eQ, gQ int32
	var b7, gR, b8, gS, eR, eS, an, ao int32
	var b9, eT, gT, gU, gV, gW, gX, gY, gZ, g0, eU, eV, g1, g2, g3, g4 int64
	var ca, eW, eX, cb, g5, g6, a1, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = e0, e1, e2, gM, gP, gS
	cc = 0
	b9 = 0
	eY = m.G0
	b = eY - 160
	m.G0 = b
	a2 = l2 & 255
	switch a2 + -91 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Z
	case 11:
		goto aa
	case 19:
		goto ab
	case 25:
		goto ac
	case 32:
		goto ad
	default:
	}
	if a2 == 34 {
		goto ae
	}
Z:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11313(m, l0, l1+12, l2, eZ)
	a = m.M
a:
	m.G0 = b + 160
	return
l:
	if uint32(B) < uint32(C) {
		goto af
	}
	b6 = B
ag:
	if uint32(C) <= uint32(B) {
		goto w
	}
	eQ = 10
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+B))))
	if gQ != 117 {
		an = eQ
		ao = B
		goto i
	}
	b7 = ap + 2
	if uint32(C) <= uint32(b7) {
		goto w
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b7))))
	if gR != 108 {
		an = eQ
		ao = b7
		goto i
	}
	if uint32(C) <= uint32(W) {
		an = 6
		ao = b6
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gS = base.B2i32(b8 == 108)
	if b8 == 108 {
		goto ah
	}
	eR = 10
ai:
	if b8 == 108 {
		goto aj
	}
	eS = W
ak:
	an = eR
	ao = eS
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto a
m:
	if uint32(D) < uint32(E) {
		goto al
	}
	b3 = D
am:
	if uint32(E) <= uint32(D) {
		goto x
	}
	eN = 10
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(au+D))))
	if gN != 114 {
		al = eN
		am = D
		goto j
	}
	b4 = as + 2
	if uint32(E) <= uint32(b4) {
		goto x
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(au+b4))))
	if gO != 117 {
		al = eN
		am = b4
		goto j
	}
	if uint32(E) <= uint32(X) {
		al = 6
		am = b3
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+X))))
	gP = base.B2i32(b5 == 101)
	if b5 == 101 {
		goto an
	}
	eO = 10
ao:
	if b5 == 101 {
		goto ap
	}
	eP = X
aq:
	al = eO
	am = eP
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto a
n:
	if uint32(F) < uint32(r) {
		goto ar
	}
	bY = F
as:
	if uint32(r) <= uint32(F) {
		goto o
	}
	bZ = 10
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+F))))
	if gJ != 97 {
		U = bZ
		V = F
		goto h
	}
	b0 = Y + 2
	if uint32(r) <= uint32(b0) {
		goto o
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b0))))
	if gK != 108 {
		U = bZ
		V = b0
		goto h
	}
	b1 = Y + 3
	if uint32(r) <= uint32(b1) {
		goto o
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b1))))
	if gL != 115 {
		U = bZ
		V = b1
		goto h
	}
	if uint32(r) <= uint32(aa) {
		U = 6
		V = bY
		goto h
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aa))))
	gM = base.B2i32(b2 == 101)
	if b2 == 101 {
		goto at
	}
	eL = 10
au:
	if b2 == 101 {
		goto av
	}
	eM = aa
aw:
	U = eL
	V = eM
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto a
y:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	ev = l1 + 24
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k+-2) < 62 {
		goto ax
	}
	if ew&1 != 0 {
		goto ay
	}
	ex = Fn3049(m, a0, k)
	a = m.M
	if ex != 0 {
		bX = ex
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if a6 != 93 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + 1
	dQ = 0
	dR = Fn1558(m, dQ)
	a = m.M
	if dR == dQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
b:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f3 == 0 {
		goto A
	}
	if 9 < uint32(j) {
		goto A
	}
	if int32(1)<<(uint(j)%32)&888 != 0 {
		goto k
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
B:
	x = dL
	y = dM
	z = base.I32_wrap_i64(int64(uint64(cb) >> 32))
	A = base.I32_wrap_i64(cb)
	j = dN
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS
	dL = aS
	dM = bE
	cb = b9
	dN = bF
	goto B
C:
	if cr != 125 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	goto k
r:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		x = ae
		y = af
		z = ag
		A = ah
		j = ai
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		x = ae
		y = af
		z = ag
		A = ah
		j = ai
		goto b
	}
	Fn2144(m, u)
	a = m.M
	x = ae
	y = af
	z = ag
	A = ah
	j = ai
	goto b
D:
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		x = aN
		y = aO
		z = aP
		A = aQ
		j = aR
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		x = aN
		y = aO
		z = aP
		A = aQ
		j = aR
		goto b
	}
	Fn2144(m, w)
	a = m.M
	x = aN
	y = aO
	z = aP
	A = aQ
	j = aR
	goto b
E:
	aN = dD
	aO = dE
	aP = dF
	aQ = dG
	aR = 6
	goto D
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	du = 0
	dv = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
	if aM == dv {
		goto aF
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70]))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71]))) = f0 + -1
	Fn2197(m, aM)
	a = m.M
	G = aM
aG:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+3836)))
	dz = dy + 4
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bC = G + -8
	*(*int32)(unsafe.Add(a, uint32(dA))) = bC
	dB = G + -4
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA | f1&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = du
	*(*int32)(unsafe.Add(a, uint32(G+8))) = du
	dC = dx + 3824
	f2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dy
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC
	bD = G
aH:
	if bD == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD
	goto a
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dt
	eX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dt
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	goto a
aJ:
	fY = *(*int32)(unsafe.Add(a, uint32(Z+F)))
	if fY != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av
	ds = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < ds {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ds + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aL:
	dq = au + D
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if fW|fX<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at
	dr = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dr {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dr + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aN:
	do = ar + B
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(do+2))))
	if fU|fV<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aq
	dp = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ad:
	fb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	if ay == fb {
		goto aP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33]))) = fd + -1
	Fn2197(m, ay)
	a = m.M
	s = ay
aQ:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+3836)))
	cl = ck + 4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a8 = s + -8
	*(*int32)(unsafe.Add(a, uint32(cm))) = a8
	cn = s + -4
	fe = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm | fe&3
	*(*int32)(unsafe.Add(a, uint32(s+28))) = ci
	*(*int32)(unsafe.Add(a, uint32(s+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(s+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ci
	co = cj + 3824
	ff = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ff + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ck
	*(*int32)(unsafe.Add(a, uint32(cl))) = a8
	t = s
aR:
	if t == 0 {
		goto aD
	}
	cp = 4
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = fg + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(az) <= uint32(a9) {
		aS = a9
		bE = a2
		bF = cp
		goto q
	}
	c = l1 + 12
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	L = a9
aS:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+L))))
	ab = cr + -9
	if 25 < uint32(ab) {
		goto C
	}
	if int32(1)<<(uint(ab)%32)&8388627 != 0 {
		goto aT
	}
	if ab != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	g = b + 96
	fh = m.G0
	d = fh - 48
	m.G0 = d
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cs, aA, fi, l1, 0)
	a = m.M
	gT = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gU
	aB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fj != 1 {
		goto aU
	}
	gV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = gW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
F:
	m.G0 = d + 48
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cw != -1 {
		dL = cv
		dM = aC
		cb = eU
		dN = cw
		goto B
	}
	if aC == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = l1 + 24
	bb = b + 16
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	n = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(n+-2) < 62 {
		goto aV
	}
	if cx&1 != 0 {
		goto aW
	}
	cy = Fn3049(m, aE, n)
	a = m.M
	if cy != 0 {
		be = cy
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = e8 + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aw) <= uint32(a5) {
		a7 = a5
		goto aX
	}
	ce = b + 148
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = a5
aY:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+K))))
	cf = a6 + -9
	if 23 < uint32(cf) {
		goto z
	}
	if int32(1)<<(uint(cf)%32)&8388627 == 0 {
		goto z
	}
	cg = K + 1
	if aw != cg {
		K = cg
		goto aY
	}
	a7 = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fa != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+96, e3, e4, e5, l1, base.B2i32(e6 == 2))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e7 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	eu = cd
	goto y
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = Y + 5
	F = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = Y + 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e2 = base.B2i32(uint32(r) <= uint32(aa))
	if uint32(r) <= uint32(aa) {
		goto n
	}
	if uint32(F) <= uint32(av) {
		goto aJ
	}
	goto n
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = as + 4
	D = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = as + 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e1 = base.B2i32(uint32(E) <= uint32(X))
	if uint32(E) <= uint32(X) {
		goto m
	}
	if uint32(D) <= uint32(at) {
		goto aL
	}
	goto m
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = ap + 4
	B = ap + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = ap + 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e0 = base.B2i32(uint32(C) <= uint32(W))
	if uint32(C) <= uint32(W) {
		goto l
	}
	if uint32(B) <= uint32(aq) {
		goto aN
	}
	goto l
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eT
	if a4 != -1 {
		goto aI
	}
	eu = a3
	goto y
aP:
	ch = Fn4220(m, 20190240)
	a = m.M
	if ch != 0 {
		s = ch
		goto aQ
	}
	Fn1777(m, 20193444)
	a = m.M
	t = 0
	goto aR
a0:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bf
a1:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bi))))
	bj = aF + -9
	if 23 < uint32(bj) {
		goto a2
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto a3
	}
a2:
	bk = b + 96
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cN == 0 {
		goto a4
	}
	fv = cN + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fv)
	Fn11281(m, bk, l1, aF)
	a = m.M
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fx = fw + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fx)
a5:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cO == -1 {
		goto a6
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = fz
	af = ac
	ag = base.I32_wrap_i64(int64(uint64(eV) >> 32))
	ah = base.I32_wrap_i64(eV)
	ai = cO
	goto r
a7:
	aS = az
	bE = ab
	bF = cp
	goto q
aT:
	cM = L + 1
	if az != cM {
		L = cM
		goto aS
	}
	goto a7
aU:
	gX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gY
	if uint32(aA) <= uint32(aB) {
		ba = aB
		goto G
	}
	N = aB
a8:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cs+N))))
	switch fk + -9 {
	case 0, 1, 4, 23:
		goto a9
	default:
	case 49:
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	cu = N
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	goto F
ba:
	gZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	cu = ba
	goto bb
bc:
	ba = aA
	goto G
a9:
	ct = N + 1
	if aA != ct {
		N = ct
		goto a8
	}
	goto bc
H:
	cL = 6
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bf) < uint32(bg) {
		goto a0
	}
	ae = bf
	af = aC
	ag = az
	ah = cq
	ai = cL
	goto r
bd:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = be
	goto H
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cB != 0 {
		cK = cB
		goto be
	}
	fm = 0
	cC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fm
	if cC != 0 {
		h = cC
		goto c
	}
	fn = 0
	cD = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fn
	if cD != 0 {
		h = cD
		goto c
	}
	fo = 0
	cE = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fo
	if cE != 0 {
		h = cE
		goto c
	}
	fp = 0
	cF = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fp
	if cF != 0 {
		h = cF
		goto c
	}
	fq = 0
	cG = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fq
	if cG != 0 {
		h = cG
		goto c
	}
	fr = 0
	cH = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fr
	if cH != 0 {
		h = cH
		goto c
	}
	fs = 0
	cI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fs
	if cI != 0 {
		h = cI
		goto c
	}
	ft = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ft
	if cJ != 0 {
		h = cJ
		goto c
	}
	bd = Fn12722(m, 40)
	a = m.M
	if bd == 0 {
		goto bd
	}
	Fn11346(m, bd)
	a = m.M
	h = bd
c:
	*(*int32)(unsafe.Add(a, uint32(aD))) = h
	cK = h
be:
	fu = Fn11347(m, cK, aE, n, cx&1)
	a = m.M
	be = fu
	goto s
aW:
	if uint32(n) < 2 {
		goto bf
	}
	bc = Fn3042(m, n, 127)
	a = m.M
	if bc == 0 {
		goto bg
	}
	cz = Fn3222(m, bc)
	a = m.M
	if n == 0 {
		goto bh
	}
	base.MemoryCopy(m, cz, aE, n)
bh:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+n))) = uint8(fl)
	u = bc
	goto H
bg:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	cA = Fn3049(m, aE, n)
	a = m.M
	if cA != 0 {
		be = cA
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fA = m.G0
	aG = fA - 16
	m.G0 = aG
	cP = Fn1807(m, t, u, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cP
	if cP == -1 {
		goto bi
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cQ {
		goto I
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cR
	if cR != 0 {
		goto I
	}
	Fn2144(m, ac)
	a = m.M
I:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto J
	}
	Fn2144(m, u)
	a = m.M
J:
	m.G0 = aG + 16
	cU = bh
	cV = aF
bj:
	e = b + 96
	fB = m.G0
	o = fB - 32
	m.G0 = o
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(bm) {
		c0 = bm
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bm
bk:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+P))))
	switch cX + -9 {
	case 0, 1, 4, 23:
		goto bl
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bm
	case 35:
		goto bn
	default:
	}
	if cX == 125 {
		goto bo
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
f:
	m.G0 = o + 32
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c2 == -1 {
		goto bp
	}
	x = c1
	y = aH
	z = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	A = base.I32_wrap_i64(ca)
	j = c2
	goto b
bq:
	ae = bg
	af = bj
	ag = bh
	ah = aF
	ai = cL
	goto r
a3:
	bl = bi + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bl
	if bg != bl {
		bi = bl
		goto a1
	}
	goto bq
a4:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 22
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = fy
	goto a5
bi:
	Fn11345(m, aG+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if cY == 125 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto f
bs:
	c0 = O
	goto K
bl:
	bq = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	if O != bq {
		P = bq
		goto bk
	}
	goto bs
bo:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	goto f
bn:
	bn = P + 1
	if uint32(O) <= uint32(bn) {
		bp = bn
		goto M
	}
	v = bn
bt:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW+v))))
	bo = cY + -9
	if 25 < uint32(bo) {
		goto L
	}
	if int32(1)<<(uint(bo)%32)&8388627 != 0 {
		goto bu
	}
	if bo != 25 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	Fn11300(m, o+12, c, l1)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fC != -1 {
		fD = *(*int32)(unsafe.Add(a, uint32(o)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = fD
		g1 = *(*int64)(unsafe.Add(a, uint32(o)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = g1
		g2 = *(*int64)(unsafe.Add(a, uint32(o)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = g2
		goto f
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	goto f
bv:
	bp = O
	goto M
bu:
	cZ = v + 1
	if uint32(cZ) < uint32(O) {
		v = cZ
		goto bt
	}
	goto bv
br:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto f
bp:
	if aH == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	br = b + 56
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(br)+4))
	p = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(p+-2) < 62 {
		goto bw
	}
	if c3&1 != 0 {
		goto bx
	}
	c4 = Fn3049(m, aI, p)
	a = m.M
	if c4 != 0 {
		bu = c4
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) < uint32(bw) {
		goto by
	}
	dD = bv
	dE = aH
	dF = cU
	dG = cV
	goto E
bz:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	w = bu
	goto N
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c7 != 0 {
		dg = c7
		goto bA
	}
	fF = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fF
	if c8 != 0 {
		i = c8
		goto d
	}
	fG = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fG
	if c9 != 0 {
		i = c9
		goto d
	}
	fH = 0
	da = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fH
	if da != 0 {
		i = da
		goto d
	}
	fI = 0
	db = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fI
	if db != 0 {
		i = db
		goto d
	}
	fJ = 0
	dc = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fJ
	if dc != 0 {
		i = dc
		goto d
	}
	fK = 0
	dd = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fK
	if dd != 0 {
		i = dd
		goto d
	}
	fL = 0
	de = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fL
	if de != 0 {
		i = de
		goto d
	}
	fM = 0
	df = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fM
	if df != 0 {
		i = df
		goto d
	}
	bt = Fn12722(m, 40)
	a = m.M
	if bt == 0 {
		goto bz
	}
	Fn11346(m, bt)
	a = m.M
	i = bt
d:
	*(*int32)(unsafe.Add(a, uint32(aD))) = i
	dg = i
bA:
	fN = Fn11347(m, dg, aI, p, c3&1)
	a = m.M
	bu = fN
	goto t
bx:
	if uint32(p) < 2 {
		goto bB
	}
	bs = Fn3042(m, p, 127)
	a = m.M
	if bs == 0 {
		goto bC
	}
	c5 = Fn3222(m, bs)
	a = m.M
	if p == 0 {
		goto bD
	}
	base.MemoryCopy(m, c5, aI, p)
bD:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(c5+p))) = uint8(fE)
	w = bs
	goto N
bC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	c6 = Fn3049(m, aI, p)
	a = m.M
	if c6 != 0 {
		bu = c6
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = bv
bE:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bx+by))))
	bz = aJ + -9
	if 23 < uint32(bz) {
		goto bF
	}
	if int32(1)<<(uint(bz)%32)&8388627 != 0 {
		goto bG
	}
bF:
	bA = b + 96
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dh == 0 {
		goto bH
	}
	fO = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fO)
	Fn11281(m, bA, l1, aJ)
	a = m.M
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fQ = fP + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fQ)
bI:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if di != -1 {
		eW = *(*int64)(unsafe.Add(a, uint32(b)+104))
		fS = *(*int32)(unsafe.Add(a, uint32(b)+112))
		aN = fS
		aO = ad
		aP = base.I32_wrap_i64(int64(uint64(eW) >> 32))
		aQ = base.I32_wrap_i64(eW)
		aR = di
		goto D
	}
	fT = m.G0
	aK = fT - 16
	m.G0 = aK
	dj = Fn1807(m, t, w, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dj
	if dj == -1 {
		goto bJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto O
	}
	Fn2144(m, ad)
	a = m.M
O:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto P
	}
	Fn2144(m, w)
	a = m.M
P:
	m.G0 = aK + 16
	cU = bx
	cV = aJ
	goto bj
bK:
	dD = bw
	dE = bz
	dF = bx
	dG = aJ
	goto E
bG:
	bB = by + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bB
	if bw != bB {
		by = bB
		goto bE
	}
	goto bK
bH:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 22
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = fR
	goto bI
bJ:
	Fn11345(m, aK+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	bD = dv
	goto aH
aF:
	dw = Fn4220(m, 20187664)
	a = m.M
	if dw == 0 {
		goto bL
	}
	G = dw
	goto aG
aB:
	aS = L
	bE = ab
	bF = 17
	goto q
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dT != 0 {
		goto bM
	}
	aW = K
	T = 22
	aX = aw
	a1 = b9
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gl == 0 {
		goto Q
	}
	if 9 < uint32(T) {
		goto Q
	}
	if int32(1)<<(uint(T)%32)&888 != 0 {
		goto bN
	}
Q:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gm
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	ei = b + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	if 8 < uint32(bQ) {
		goto bO
	}
	if bQ == 0 {
		goto R
	}
	bR = b + 20
	ej = bQ
bP:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ek = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = el
	if el != 0 {
		goto S
	}
	Fn2144(m, bS)
	a = m.M
S:
	em = ej + -1
	if em != 0 {
		bR = bR + 4
		ej = em
		goto bP
	}
R:
	goto a
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hd
	Fn11309(m, b+56, b+96)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gs == 0 {
		goto bQ
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hh
	aZ = b + 140
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = 0
	gu = m.G0
	f = gu - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	gv = Fn8814(m, b+96, f+12)
	a = m.M
	if gv == et {
		goto bR
	}
	Fn8600(m, 20089860, 55, f+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	dU = -1
	f4 = dT + dU
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(f4)
	Fn11281(m, b+96, l1, a6)
	a = m.M
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dV = f5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dV)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dW != dU {
		f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
		g5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		aW = f6
		T = dW
		aX = bG
		a1 = g5
		goto u
	}
	q = b + 16
	aT = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if uint32(aT) < 9 {
		goto bS
	}
	dX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dX != aT {
		bH = dX
		goto bT
	}
	Fn11307(m, q)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = f7
bT:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bH + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f8+bH<<2))) = bG
bU:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bJ) < uint32(d1) {
		goto bV
	}
	H = bJ
	I = 3
	J = cc
g:
	aW = H
	T = I
	aX = J&255<<8 | 1
	a1 = b9
	goto u
bS:
	dY = b + 20
	if aT == 8 {
		goto bW
	}
	bI = b + 52
	dZ = aT
	d0 = dY
bX:
	*(*int32)(unsafe.Add(a, uint32(d0+dZ<<2))) = bG
	gb = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = gb + 1
	goto bU
bW:
	Fn11307(m, q)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = dY
	dZ = f9
	d0 = ga
	goto bX
bV:
	d2 = b + 20
	d3 = bJ
	Q = d1
	bK = dV
	R = cc
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = d3
bZ:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+S))))
	switch d5 + -9 {
	case 0, 1, 4, 23:
		goto b0
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b1
	case 35:
		goto b2
	default:
	}
	if d5 == 93 {
		goto b3
	}
b1:
	H = S
	I = 8
	J = R
	goto g
b4:
	H = bP
	I = 3
	J = ak
	goto g
U:
	if ak != 93 {
		goto b5
	}
	H = aj
	I = 19
	J = R
	goto g
b3:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = S + 1
	goto T
b2:
	aU = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	d6 = 6
	if uint32(Q) <= uint32(aU) {
		H = aU
		I = d6
		J = R
		goto g
	}
	aj = aU
b6:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d4+aj))))
	d7 = ak + -9
	if 23 < uint32(d7) {
		goto U
	}
	if int32(1)<<(uint(d7)%32)&8388627 == 0 {
		goto U
	}
	bM = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if Q != bM {
		aj = bM
		goto b6
	}
	H = Q
	I = d6
	J = R
	goto g
b7:
	H = Q
	I = 3
	J = R
	goto g
b0:
	bL = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bL
	if Q != bL {
		S = bL
		goto bZ
	}
	goto b7
b5:
	if bK&255 != 0 {
		goto b8
	}
	eb = aj
	ec = 22
b9:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aW = eb
	T = ec
	aX = gf
	a1 = g6
	goto u
ca:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aV) < 9 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ee != aV {
		bN = ee
		goto cc
	}
	Fn11307(m, b+16)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = gg
cc:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(gh+bN<<2))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN + 1
cd:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bP) < uint32(eh) {
		d3 = bP
		Q = eh
		bK = d9
		R = ak
		goto bY
	}
	goto b4
b8:
	d8 = -1
	gc = bK + d8
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(gc)
	Fn11281(m, b+96, l1, ak)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	d9 = gd + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ea == d8 {
		goto ca
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eb = ge
	ec = ea
	goto b9
cb:
	if aV != 8 {
		ef = aV
		bO = b + 52
		eg = d2
		goto ce
	}
	Fn11307(m, b+16)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = gi
	bO = d2
	eg = gj
ce:
	*(*int32)(unsafe.Add(a, uint32(eg+ef<<2))) = ed
	gk = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = gk + 1
	goto cd
bN:
	aY = b + 96
	gn = *(*int32)(unsafe.Add(a, uint32(aY)))
	switch gn + -1 {
	case 0:
		goto cf
	case 1:
		goto cg
	default:
	}
v:
	goto T
bO:
	en = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if eo == 0 {
		goto ch
	}
	bT = en
	ep = eo
ci:
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eq {
		goto V
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = er
	if er != 0 {
		goto V
	}
	Fn2144(m, bU)
	a = m.M
V:
	es = ep + -1
	if es != 0 {
		bT = bT + 4
		ep = es
		goto ci
	}
ch:
	Fn12725(m, en)
	a = m.M
	goto R
W:
	gr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Fn12725(m, gr)
	a = m.M
	goto v
cg:
	gq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gq != 0 {
		goto W
	}
	goto v
cf:
	gp = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if gp == 0 {
		goto v
	}
	goto W
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gy
	goto a
cj:
	Fn9035(m, b+96)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	gx = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gx
	goto a
bR:
	gw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = gw
	hi = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 2
	m.G0 = f + 32
	goto cj
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	goto a
ck:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eK = bX
	goto X
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if eA != 0 {
		eJ = eA
		goto cl
	}
	gA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = gA
	if eB != 0 {
		l = eB
		goto e
	}
	gB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = gB
	if eC != 0 {
		l = eC
		goto e
	}
	gC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = gC
	if eD != 0 {
		l = eD
		goto e
	}
	gD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = gD
	if eE != 0 {
		l = eE
		goto e
	}
	gE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = gE
	if eF != 0 {
		l = eF
		goto e
	}
	gF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = gF
	if eG != 0 {
		l = eG
		goto e
	}
	gG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = gG
	if eH != 0 {
		l = eH
		goto e
	}
	gH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = gH
	if eI != 0 {
		l = eI
		goto e
	}
	bW = Fn12722(m, 40)
	a = m.M
	if bW == 0 {
		goto ck
	}
	Fn11346(m, bW)
	a = m.M
	l = bW
e:
	*(*int32)(unsafe.Add(a, uint32(ev))) = l
	eJ = l
cl:
	gI = Fn11347(m, eJ, a0, k, ew&1)
	a = m.M
	bX = gI
	goto p
ay:
	if uint32(k) < 2 {
		goto cm
	}
	bV = Fn3042(m, k, 127)
	a = m.M
	if bV == 0 {
		goto cn
	}
	ey = Fn3222(m, bV)
	a = m.M
	if k == 0 {
		goto co
	}
	base.MemoryCopy(m, ey, a0, k)
co:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(ey+k))) = uint8(gz)
	eK = bV
	goto X
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ez = Fn3049(m, a0, k)
	a = m.M
	if ez != 0 {
		bX = ez
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bY = r
	goto as
o:
	U = 6
	V = bY
	goto h
at:
	eL = 6
	goto au
av:
	eM = av
	goto aw
al:
	b3 = E
	goto am
x:
	al = 6
	am = b3
	goto j
an:
	eO = 6
	goto ao
ap:
	eP = at
	goto aq
af:
	b6 = C
	goto ag
w:
	an = 6
	ao = b6
	goto i
ah:
	eR = 6
	goto ai
aj:
	eS = aq
	goto ak
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cb, eO, b, a6, eP, as, at, B, au, X, C, eQ, av, aw, D, ax int32
	var Y, E, eR, Z, ay, F, aa, ab, q, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, cc, cd, ce, cf, e2, e3, a7, az, cg, e4, K, a8, ch int32
	var ci, a9, e5, e6, aA, aB, e7, e8, cj, r, ck, cl, cm, cn, co, ba int32
	var cp, e9, cq, fa, s, cr, fb, bb, aC, c, cs, L, ct, ac, i, fc int32
	var d, cu, aD, fd, aE, fe, N, ff, cv, bc, cw, cx, aF, cy, aG, cz int32
	var aH, n, cA, bd, cB, fg, cC, cD, fh, cE, fi, cF, fj, cG, fk, cH int32
	var fl, cI, fm, cJ, fn, cK, fo, cL, be, j, cM, fp, bf, t, cN, bg int32
	var bh, cO, bi, bj, aI, bk, bl, cP, fq, fr, fs, ft, ad, cQ, fu, bm int32
	var fv, aJ, cR, cS, cT, cU, cV, cW, cX, e, fw, o, bn, O, cY, P int32
	var cZ, bo, u, c0, bp, fx, fy, c1, bq, br, c2, c3, aK, c4, bs, c5 int32
	var aL, p, c6, bt, c7, fz, c8, c9, fA, da, fB, db, fC, dc, fD, dd int32
	var fE, de, fF, df, fG, dg, fH, dh, bu, k, di, fI, bv, v, bw, bx int32
	var by, bz, aM, bA, bB, dj, fJ, fK, fL, fM, ae, dk, fN, bC, fO, aN int32
	var dl, dm, dn, do, dp, dq, fP, fQ, dr, ds, fR, fS, dt, fT, du, dv int32
	var dw, aO, aP, fU, fV, dx, G, dy, dz, dA, dB, bD, dC, fW, dD, fX int32
	var bE, dE, dF, dG, dH, aQ, aR, aS, aT, aU, dI, dJ, af, ag, ah, ai int32
	var aj, dK, dL, aV, bF, bG, dM, dN, dO, w, x, y, z, l, fY, dP int32
	var dQ, dR, dS, dT, dU, dV, fZ, f0, dW, bH, dX, f1, aW, dY, f2, bI int32
	var f3, dZ, f4, f5, bJ, d0, d1, f6, bK, d2, d3, d4, Q, bL, R, d5 int32
	var S, d6, bM, aX, d7, ak, al, d8, bN, d9, f7, f8, ea, eb, f9, ec int32
	var ed, ga, ee, aY, ef, gb, bO, gc, gd, ge, eg, bP, eh, gf, bQ, ei int32
	var H, I, J, aZ, T, a0, gg, gh, bR, bS, ej, bT, ek, el, em, en int32
	var eo, bU, ep, bV, eq, er, es, a1, gi, gj, gk, gl, gm, a2, gn, et int32
	var gp, g, gq, gr, gs, gt, f, eu, U, gu, gv, ev, gw, gx, gy, am int32
	var ew, gz, gA, gB, A, gC, ex, ey, gD, gE, h, gF, ez, a3, gG, gH int32
	var gI, gJ, gK, eA, eB, gL, a4, gM, gN, gO, eC, gP, gQ, gR, an, bW int32
	var bX, bY, gS, bZ, gT, b0, gU, b1, gV, eD, eE, V, W, b2, eF, gW int32
	var b3, gX, b4, gY, eG, eH, ao, ap, b5, eI, gZ, b6, g0, b7, g1, eJ int32
	var eK, aq, ar int32
	var b8, g2, g3, g4, g5, g6, g7, g8, g9, eL, eM, ha, hb, hc, hd, b9 int64
	var eN, ca, he, hf, a5, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht int64
	_, _, _, _, _, _, _ = eQ, eR, eS, gK, gV, gY, g1
	cb = 0
	b8 = 0
	eO = m.G0
	b = eO - 144
	m.G0 = b
	a6 = l2 & 255
	switch a6 + -91 {
	case 0:
		goto aa
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto ab
	case 11:
		goto ac
	case 19:
		goto ad
	case 25:
		goto ae
	case 32:
		goto af
	default:
	}
	if a6 == 34 {
		goto ag
	}
ab:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11298(m, l0, l1+12, l2, eP)
	a = m.M
a:
	m.G0 = b + 144
	return
l:
	if uint32(B) < uint32(C) {
		goto ah
	}
	b5 = B
ai:
	if uint32(C) <= uint32(B) {
		goto y
	}
	eI = 10
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au+B))))
	if gZ != 117 {
		aq = eI
		ar = B
		goto h
	}
	b6 = as + 2
	if uint32(C) <= uint32(b6) {
		goto y
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(au+b6))))
	if g0 != 108 {
		aq = eI
		ar = b6
		goto h
	}
	if uint32(C) <= uint32(X) {
		aq = 6
		ar = b5
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(au+X))))
	g1 = base.B2i32(b7 == 108)
	if b7 == 108 {
		goto aj
	}
	eJ = 10
ak:
	if b7 == 108 {
		goto al
	}
	eK = X
am:
	aq = eJ
	ar = eK
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	goto a
m:
	if uint32(D) < uint32(E) {
		goto an
	}
	b2 = D
ao:
	if uint32(E) <= uint32(D) {
		goto z
	}
	eF = 10
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ax+D))))
	if gW != 114 {
		ao = eF
		ap = D
		goto i
	}
	b3 = av + 2
	if uint32(E) <= uint32(b3) {
		goto z
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ax+b3))))
	if gX != 117 {
		ao = eF
		ap = b3
		goto i
	}
	if uint32(E) <= uint32(Y) {
		ao = 6
		ap = b2
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+Y))))
	gY = base.B2i32(b4 == 101)
	if b4 == 101 {
		goto ap
	}
	eG = 10
aq:
	if b4 == 101 {
		goto ar
	}
	eH = Y
as:
	ao = eG
	ap = eH
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
n:
	if uint32(F) < uint32(q) {
		goto at
	}
	bX = F
au:
	if uint32(q) <= uint32(F) {
		goto o
	}
	bY = 10
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aa+F))))
	if gS != 97 {
		V = bY
		W = F
		goto g
	}
	bZ = Z + 2
	if uint32(q) <= uint32(bZ) {
		goto o
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aa+bZ))))
	if gT != 108 {
		V = bY
		W = bZ
		goto g
	}
	b0 = Z + 3
	if uint32(q) <= uint32(b0) {
		goto o
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b0))))
	if gU != 115 {
		V = bY
		W = b0
		goto g
	}
	if uint32(q) <= uint32(ab) {
		V = 6
		W = bX
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ab))))
	gV = base.B2i32(b1 == 101)
	if b1 == 101 {
		goto av
	}
	eD = 10
aw:
	if b1 == 101 {
		goto ax
	}
	eE = ab
ay:
	V = eD
	W = eE
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto a
A:
	if eu&1 != 0 {
		goto az
	}
	if -1 < f {
		goto aA
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gv, 16907809)
	a = m.M
	am = gu
p:
	if am != 0 {
		bW = am
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if a8 != 93 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + 1
	dR = 0
	dS = Fn1558(m, dR)
	a = m.M
	if dS == dR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dS
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto a
b:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fY == 0 {
		goto C
	}
	if 9 < uint32(l) {
		goto C
	}
	if int32(1)<<(uint(l)%32)&888 != 0 {
		goto j
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
	goto a
D:
	w = dM
	x = dN
	y = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	z = base.I32_wrap_i64(ca)
	l = dO
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aV
	dM = aV
	dN = bF
	dO = bG
	ca = b8
	goto D
E:
	if ct != 125 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	goto j
s:
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		w = af
		x = ag
		y = ah
		z = ai
		l = aj
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		w = af
		x = ag
		y = ah
		z = ai
		l = aj
		goto b
	}
	Fn2144(m, t)
	a = m.M
	w = af
	x = ag
	y = ah
	z = ai
	l = aj
	goto b
F:
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		w = aQ
		x = aR
		y = aS
		z = aT
		l = aU
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		w = aQ
		x = aR
		y = aS
		z = aT
		l = aU
		goto b
	}
	Fn2144(m, v)
	a = m.M
	w = aQ
	x = aR
	y = aS
	z = aT
	l = aU
	goto b
G:
	aQ = dE
	aR = dF
	aS = dG
	aT = dH
	aU = 6
	goto F
aE:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dv = 0
	dw = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70])))
	if aP == dw {
		goto aH
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70]))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71]))) = fV + -1
	Fn2197(m, aP)
	a = m.M
	G = aP
aI:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+3836)))
	dA = dz + 4
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bD = G + -8
	*(*int32)(unsafe.Add(a, uint32(dB))) = bD
	dC = G + -4
	fW = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB | fW&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(G+8))) = dv
	dD = dy + 3824
	fX = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fX + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dz
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	bE = G
aJ:
	if bE == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	goto a
aK:
	fT = *(*int32)(unsafe.Add(a, uint32(aa+F)))
	if fT != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	du = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < du {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = du + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aM:
	ds = ax + D
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ds+2))))
	if fR|fS<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	dt = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aO:
	dq = au + B
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if fP|fQ<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at
	dr = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dr {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dr + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
af:
	e6 = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	if aB == e6 {
		goto aQ
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32]))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33]))) = e8 + -1
	Fn2197(m, aB)
	a = m.M
	r = aB
aR:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+3836)))
	cn = cm + 4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ba = r + -8
	*(*int32)(unsafe.Add(a, uint32(co))) = ba
	cp = r + -4
	e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = co | e9&3
	*(*int32)(unsafe.Add(a, uint32(r+28))) = ck
	*(*int32)(unsafe.Add(a, uint32(r+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ck
	cq = cl + 3824
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn))) = ba
	s = r
aS:
	if s == 0 {
		goto aF
	}
	cr = 4
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = fb + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aC) <= uint32(bb) {
		aV = bb
		bF = a6
		bG = cr
		goto r
	}
	c = l1 + 12
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bb
aT:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+L))))
	ac = ct + -9
	if 25 < uint32(ac) {
		goto E
	}
	if int32(1)<<(uint(ac)%32)&8388627 != 0 {
		goto aU
	}
	if ac != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	i = b + 80
	fc = m.G0
	d = fc - 48
	m.G0 = d
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cu, aD, fd, l1, 0)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g3
	aE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fe != 1 {
		goto aV
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = g5
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aE
H:
	m.G0 = d + 48
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != -1 {
		dM = cx
		dN = aF
		dO = cy
		ca = eL
		goto D
	}
	if aF == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = l1 + 24
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(n+-2) < 62 {
		goto aW
	}
	if cz&1 != 0 {
		goto aX
	}
	cA = Fn3049(m, aH, n)
	a = m.M
	if cA != 0 {
		bf = cA
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a7 = e3 + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(az) <= uint32(a7) {
		a9 = a7
		goto aY
	}
	cg = b + 132
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = a7
aZ:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+K))))
	ch = a8 + -9
	if 23 < uint32(ch) {
		goto B
	}
	if int32(1)<<(uint(ch)%32)&8388627 == 0 {
		goto B
	}
	ci = K + 1
	if az != ci {
		K = ci
		goto aZ
	}
	a9 = az
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if e5 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+80, eT, eU, eV, l1, base.B2i32(eW == 2))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eX != 0 {
		goto a0
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e1
	f = eZ
	eu = eY
	U = e0
	goto A
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = Z + 5
	F = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = Z + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eS = base.B2i32(uint32(q) <= uint32(ab))
	if uint32(q) <= uint32(ab) {
		goto n
	}
	if uint32(F) <= uint32(ay) {
		goto aK
	}
	goto n
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = av + 4
	D = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = av + 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eR = base.B2i32(uint32(E) <= uint32(Y))
	if uint32(E) <= uint32(Y) {
		goto m
	}
	if uint32(D) <= uint32(aw) {
		goto aM
	}
	goto m
ad:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = as + 4
	B = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = as + 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eQ = base.B2i32(uint32(C) <= uint32(X))
	if uint32(C) <= uint32(X) {
		goto l
	}
	if uint32(B) <= uint32(at) {
		goto aO
	}
	goto l
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cf == -1 {
		f = cd
		eu = cc
		U = ce
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	goto a
aQ:
	cj = Fn4220(m, 20190240)
	a = m.M
	if cj != 0 {
		r = cj
		goto aR
	}
	Fn1777(m, 20193444)
	a = m.M
	s = 0
	goto aS
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = bg
a2:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	bk = aI + -9
	if 23 < uint32(bk) {
		goto a3
	}
	if int32(1)<<(uint(bk)%32)&8388627 != 0 {
		goto a4
	}
a3:
	bl = b + 80
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cP == 0 {
		goto a5
	}
	fq = cP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fq)
	Fn11285(m, bl, l1, aI)
	a = m.M
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fs = fr + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fs)
a6:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cQ == -1 {
		goto a7
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	af = fu
	ag = ad
	ah = base.I32_wrap_i64(int64(uint64(eM) >> 32))
	ai = base.I32_wrap_i64(eM)
	aj = cQ
	goto s
a8:
	aV = aC
	bF = ac
	bG = cr
	goto r
aU:
	cO = L + 1
	if aC != cO {
		L = cO
		goto aT
	}
	goto a8
aV:
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g7
	if uint32(aD) <= uint32(aE) {
		bc = aE
		goto I
	}
	N = aE
a9:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cu+N))))
	switch ff + -9 {
	case 0, 1, 4, 23:
		goto ba
	default:
	case 49:
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	cw = N
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw
	goto H
bb:
	g8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	cw = bc
	goto bc
bd:
	bc = aD
	goto I
ba:
	cv = N + 1
	if aD != cv {
		N = cv
		goto a9
	}
	goto bd
J:
	cN = 6
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bg) < uint32(bh) {
		goto a1
	}
	af = bg
	ag = aF
	ah = aC
	ai = cs
	aj = cN
	goto s
be:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = bf
	goto J
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cD != 0 {
		cM = cD
		goto bf
	}
	fh = 0
	cE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fh
	if cE != 0 {
		j = cE
		goto c
	}
	fi = 0
	cF = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fi
	if cF != 0 {
		j = cF
		goto c
	}
	fj = 0
	cG = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fj
	if cG != 0 {
		j = cG
		goto c
	}
	fk = 0
	cH = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fk
	if cH != 0 {
		j = cH
		goto c
	}
	fl = 0
	cI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fl
	if cI != 0 {
		j = cI
		goto c
	}
	fm = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fm
	if cJ != 0 {
		j = cJ
		goto c
	}
	fn = 0
	cK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fn
	if cK != 0 {
		j = cK
		goto c
	}
	fo = 0
	cL = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fo
	if cL != 0 {
		j = cL
		goto c
	}
	be = Fn12722(m, 40)
	a = m.M
	if be == 0 {
		goto be
	}
	Fn11346(m, be)
	a = m.M
	j = be
c:
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	cM = j
bf:
	fp = Fn11347(m, cM, aH, n, cz&1)
	a = m.M
	bf = fp
	goto t
aX:
	if uint32(n) < 2 {
		goto bg
	}
	bd = Fn3042(m, n, 127)
	a = m.M
	if bd == 0 {
		goto bh
	}
	cB = Fn3222(m, bd)
	a = m.M
	if n == 0 {
		goto bi
	}
	base.MemoryCopy(m, cB, aH, n)
bi:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(cB+n))) = uint8(fg)
	t = bd
	goto J
bh:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cC = Fn3049(m, aH, n)
	a = m.M
	if cC != 0 {
		bf = cC
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fv = m.G0
	aJ = fv - 16
	m.G0 = aJ
	cR = Fn1807(m, s, t, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cR
	if cR == -1 {
		goto bj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto K
	}
	Fn2144(m, ad)
	a = m.M
K:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto L
	}
	Fn2144(m, t)
	a = m.M
L:
	m.G0 = aJ + 16
	cW = bi
	cX = aI
bk:
	e = b + 80
	fw = m.G0
	o = fw - 32
	m.G0 = o
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(bn) {
		c2 = bn
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bn
bl:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+P))))
	switch cZ + -9 {
	case 0, 1, 4, 23:
		goto bm
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bn
	case 35:
		goto bo
	default:
	}
	if cZ == 125 {
		goto bp
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
e:
	m.G0 = o + 32
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c4 == -1 {
		goto bq
	}
	w = c3
	x = aK
	y = base.I32_wrap_i64(int64(uint64(b9) >> 32))
	z = base.I32_wrap_i64(b9)
	l = c4
	goto b
br:
	af = bh
	ag = bk
	ah = bi
	ai = aI
	aj = cN
	goto s
a4:
	bm = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bm
	if bh != bm {
		bj = bm
		goto a2
	}
	goto br
a5:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 22
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = ft
	goto a6
bj:
	Fn11345(m, aJ+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if c0 == 125 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto e
bt:
	c2 = O
	goto M
bm:
	br = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	if O != br {
		P = br
		goto bl
	}
	goto bt
bp:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	goto e
bo:
	bo = P + 1
	if uint32(O) <= uint32(bo) {
		bq = bo
		goto O
	}
	u = bo
bu:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+u))))
	bp = c0 + -9
	if 25 < uint32(bp) {
		goto N
	}
	if int32(1)<<(uint(bp)%32)&8388627 != 0 {
		goto bv
	}
	if bp != 25 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	Fn11300(m, o+12, c, l1)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fx != -1 {
		fy = *(*int32)(unsafe.Add(a, uint32(o)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = fy
		ha = *(*int64)(unsafe.Add(a, uint32(o)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(o)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = hb
		goto e
	}
	hc = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	goto e
bw:
	bq = O
	goto O
bv:
	c1 = u + 1
	if uint32(c1) < uint32(O) {
		u = c1
		goto bu
	}
	goto bw
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto e
bq:
	if aK == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	bs = b + 40
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uint32(p+-2) < 62 {
		goto bx
	}
	if c5&1 != 0 {
		goto by
	}
	c6 = Fn3049(m, aL, p)
	a = m.M
	if c6 != 0 {
		bv = c6
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bw) < uint32(bx) {
		goto bz
	}
	dE = bw
	dF = aK
	dG = cW
	dH = cX
	goto G
bA:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = bv
	goto P
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 != 0 {
		di = c9
		goto bB
	}
	fA = 0
	da = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fA
	if da != 0 {
		k = da
		goto d
	}
	fB = 0
	db = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fB
	if db != 0 {
		k = db
		goto d
	}
	fC = 0
	dc = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fC
	if dc != 0 {
		k = dc
		goto d
	}
	fD = 0
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fD
	if dd != 0 {
		k = dd
		goto d
	}
	fE = 0
	de = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fE
	if de != 0 {
		k = de
		goto d
	}
	fF = 0
	df = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fF
	if df != 0 {
		k = df
		goto d
	}
	fG = 0
	dg = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fG
	if dg != 0 {
		k = dg
		goto d
	}
	fH = 0
	dh = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fH
	if dh != 0 {
		k = dh
		goto d
	}
	bu = Fn12722(m, 40)
	a = m.M
	if bu == 0 {
		goto bA
	}
	Fn11346(m, bu)
	a = m.M
	k = bu
d:
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	di = k
bB:
	fI = Fn11347(m, di, aL, p, c5&1)
	a = m.M
	bv = fI
	goto u
by:
	if uint32(p) < 2 {
		goto bC
	}
	bt = Fn3042(m, p, 127)
	a = m.M
	if bt == 0 {
		goto bD
	}
	c7 = Fn3222(m, bt)
	a = m.M
	if p == 0 {
		goto bE
	}
	base.MemoryCopy(m, c7, aL, p)
bE:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+p))) = uint8(fz)
	v = bt
	goto P
bD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c8 = Fn3049(m, aL, p)
	a = m.M
	if c8 != 0 {
		bv = c8
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = bw
bF:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(by+bz))))
	bA = aM + -9
	if 23 < uint32(bA) {
		goto bG
	}
	if int32(1)<<(uint(bA)%32)&8388627 != 0 {
		goto bH
	}
bG:
	bB = b + 80
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dj == 0 {
		goto bI
	}
	fJ = dj + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fJ)
	Fn11285(m, bB, l1, aM)
	a = m.M
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fL = fK + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fL)
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dk != -1 {
		eN = *(*int64)(unsafe.Add(a, uint32(b)+88))
		fN = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aQ = fN
		aR = ae
		aS = base.I32_wrap_i64(int64(uint64(eN) >> 32))
		aT = base.I32_wrap_i64(eN)
		aU = dk
		goto F
	}
	fO = m.G0
	aN = fO - 16
	m.G0 = aN
	dl = Fn1807(m, s, v, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dl
	if dl == -1 {
		goto bK
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto Q
	}
	Fn2144(m, ae)
	a = m.M
Q:
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto R
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		goto R
	}
	Fn2144(m, v)
	a = m.M
R:
	m.G0 = aN + 16
	cW = by
	cX = aM
	goto bk
bL:
	dE = bx
	dF = bA
	dG = by
	dH = aM
	goto G
bH:
	bC = bz + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bx != bC {
		bz = bC
		goto bF
	}
	goto bL
bI:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = fM
	goto bJ
bK:
	Fn11345(m, aN+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bE = dw
	goto aJ
aH:
	dx = Fn4220(m, 20187664)
	a = m.M
	if dx == 0 {
		goto bM
	}
	G = dx
	goto aI
aD:
	aV = L
	bF = ac
	bG = 17
	goto r
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dU != 0 {
		goto bN
	}
	aZ = K
	T = 22
	a0 = az
	a5 = b8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gg == 0 {
		goto S
	}
	if 9 < uint32(T) {
		goto S
	}
	if int32(1)<<(uint(T)%32)&888 != 0 {
		goto bO
	}
S:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gh
	hg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hh
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(bR) {
		goto bP
	}
	if bR == 0 {
		goto T
	}
	bS = b + 4
	ej = bR
bQ:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ek = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = el
	if el != 0 {
		goto U
	}
	Fn2144(m, bT)
	a = m.M
U:
	em = ej + -1
	if em != 0 {
		bS = bS + 4
		ej = em
		goto bQ
	}
T:
	goto a
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hm
	Fn11309(m, b+40, b+80)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gm == 0 {
		goto bR
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	a2 = b + 124
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = 0
	gp = m.G0
	g = gp - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	gq = Fn8814(m, b+80, g+12)
	a = m.M
	if gq == et {
		goto bS
	}
	Fn8600(m, 20089860, 55, g+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dV = -1
	fZ = dU + dV
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fZ)
	Fn11285(m, b+80, l1, a8)
	a = m.M
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dW = f0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dW)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dX != dV {
		f1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		he = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aZ = f1
		T = dX
		a0 = bH
		a5 = he
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aW) < 9 {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dY != aW {
		bI = dY
		goto bU
	}
	Fn11307(m, b)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = f2
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f3+bI<<2))) = bH
bV:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bK) < uint32(d2) {
		goto bW
	}
	H = bK
	I = 3
	J = cb
f:
	aZ = H
	T = I
	a0 = J&255<<8 | 1
	a5 = b8
	goto v
bT:
	dZ = b + 4
	if aW == 8 {
		goto bX
	}
	bJ = b + 36
	d0 = aW
	d1 = dZ
bY:
	*(*int32)(unsafe.Add(a, uint32(d1+d0<<2))) = bH
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f6 + 1
	goto bV
bX:
	Fn11307(m, b)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = dZ
	d0 = f4
	d1 = f5
	goto bY
bW:
	d3 = b + 4
	d4 = bK
	Q = d2
	bL = dW
	R = cb
bZ:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = d4
b0:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+S))))
	switch d6 + -9 {
	case 0, 1, 4, 23:
		goto b1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b2
	case 35:
		goto b3
	default:
	}
	if d6 == 93 {
		goto b4
	}
b2:
	H = S
	I = 8
	J = R
	goto f
b5:
	H = bQ
	I = 3
	J = al
	goto f
W:
	if al != 93 {
		goto b6
	}
	H = ak
	I = 19
	J = R
	goto f
b4:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = S + 1
	goto V
b3:
	aX = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aX
	d7 = 6
	if uint32(Q) <= uint32(aX) {
		H = aX
		I = d7
		J = R
		goto f
	}
	ak = aX
b7:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d5+ak))))
	d8 = al + -9
	if 23 < uint32(d8) {
		goto W
	}
	if int32(1)<<(uint(d8)%32)&8388627 == 0 {
		goto W
	}
	bN = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bN
	if Q != bN {
		ak = bN
		goto b7
	}
	H = Q
	I = d7
	J = R
	goto f
b8:
	H = Q
	I = 3
	J = R
	goto f
b1:
	bM = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if Q != bM {
		S = bM
		goto b0
	}
	goto b8
b6:
	if bL&255 != 0 {
		goto b9
	}
	ec = ak
	ed = 22
ca:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = ec
	T = ed
	a0 = ga
	a5 = hf
	goto v
cb:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aY) < 9 {
		goto cc
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ef != aY {
		bO = ef
		goto cd
	}
	Fn11307(m, b)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = gb
cd:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gc+bO<<2))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO + 1
ce:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) < uint32(ei) {
		d4 = bQ
		Q = ei
		bL = ea
		R = al
		goto bZ
	}
	goto b5
b9:
	d9 = -1
	f7 = bL + d9
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(f7)
	Fn11285(m, b+80, l1, al)
	a = m.M
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	ea = f8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eb == d9 {
		goto cb
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = f9
	ed = eb
	goto ca
cc:
	if aY != 8 {
		eg = aY
		bP = b + 36
		eh = d3
		goto cf
	}
	Fn11307(m, b)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = gd
	bP = d3
	eh = ge
cf:
	*(*int32)(unsafe.Add(a, uint32(eh+eg<<2))) = ee
	gf = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = gf + 1
	goto ce
bO:
	a1 = b + 80
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	switch gi + -1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
w:
	goto V
bP:
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eo == 0 {
		goto ci
	}
	bU = en
	ep = eo
cj:
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	eq = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eq {
		goto X
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = er
	if er != 0 {
		goto X
	}
	Fn2144(m, bV)
	a = m.M
X:
	es = ep + -1
	if es != 0 {
		bU = bU + 4
		ep = es
		goto cj
	}
ci:
	Fn12725(m, en)
	a = m.M
	goto T
Y:
	gl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	Fn12725(m, gl)
	a = m.M
	goto w
ch:
	gk = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gk != 0 {
		goto Y
	}
	goto w
cg:
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gj == 0 {
		goto w
	}
	goto Y
bR:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gt
	goto a
ck:
	Fn9035(m, b+80)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	gs = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gs
	goto a
bS:
	gr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = gr
	hr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(a2))) = 2
	m.G0 = g + 32
	goto ck
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bW
	goto a
az:
	if uint32(f) < 2 {
		goto cl
	}
	if f != 0 {
		goto cm
	}
	h = 20275416
k:
	if h == 0 {
		goto cn
	}
	gF = m.G0
	ez = 16
	a3 = gF - ez
	m.G0 = a3
	gG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+87))))
	if gH&ez != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[5]))
	gK = Fn4103(m, gJ, 16977036, a3)
	a = m.M
	a4 = gI
Z:
	m.G0 = a3 + 16
	if f == 0 {
		goto cp
	}
	base.MemoryCopy(m, a4, U, f)
cp:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+f))) = uint8(gM)
	bW = h
	goto q
aA:
	if U != 0 {
		ev = 0
		gw = Fn3050(m, U, f, 1, ev, ev)
		a = m.M
		am = gw
		goto p
	}
	if f == 0 {
		am = 20275416
		goto p
	}
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gy, 16907861)
	a = m.M
	am = gx
	goto p
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	if -1 < f {
		goto cq
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gO, 16907809)
	a = m.M
	an = gN
x:
	if an != 0 {
		bW = an
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ew = 1
	if !(-1 < f) {
		gz = 0
		gA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, gA, 16786371)
		a = m.M
		h = gz
		goto k
	}
	if !(uint32(f) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ew))%32)))) {
		gB = Fn4137(m)
		a = m.M
		h = gB
		goto k
	}
	A = Fn2372(m, 20+ew*(f+1))
	a = m.M
	if A == 0 {
		gC = Fn4137(m)
		a = m.M
		h = gC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20225472
	ex = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < ex {
		goto cr
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ex + 1
cr:
	Fn2197(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = f
	ey = A + 16
	gD = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = gD&-256 | 4 | 64 | 32
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(A+20+f))) = uint8(gE)
	h = A
	goto k
co:
	eA = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if eA&32 == 0 {
		goto cs
	}
	if eA&64 != 0 {
		goto ct
	}
	eB = 28
cu:
	a4 = h + eB
	goto Z
cs:
	gL = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a4 = gL
	goto Z
ct:
	eB = 20
	goto cu
cq:
	if U != 0 {
		eC = 0
		gP = Fn3050(m, U, f, 1, eC, eC)
		a = m.M
		an = gP
		goto x
	}
	if f == 0 {
		an = 20275416
		goto x
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gR, 16907861)
	a = m.M
	an = gQ
	goto x
at:
	bX = q
	goto au
o:
	V = 6
	W = bX
	goto g
av:
	eD = 6
	goto aw
ax:
	eE = ay
	goto ay
an:
	b2 = E
	goto ao
z:
	ao = 6
	ap = b2
	goto i
ap:
	eG = 6
	goto aq
ar:
	eH = aw
	goto as
ah:
	b5 = C
	goto ai
y:
	aq = 6
	ar = b5
	goto h
aj:
	eJ = 6
	goto ak
al:
	eK = at
	goto am
}
func Fn11286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cb, eO, b, a6, eP, as, at, B, au, X, C, eQ, av, aw, D, ax int32
	var Y, E, eR, Z, ay, F, aa, ab, q, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, cc, cd, ce, cf, e2, e3, a7, az, cg, e4, K, a8, ch int32
	var ci, a9, e5, e6, aA, aB, e7, e8, cj, r, ck, cl, cm, cn, co, ba int32
	var cp, e9, cq, fa, s, cr, fb, bb, aC, c, cs, L, ct, ac, i, fc int32
	var d, cu, aD, fd, aE, fe, N, ff, cv, bc, cw, cx, aF, cy, aG, cz int32
	var aH, n, cA, bd, cB, fg, cC, cD, fh, cE, fi, cF, fj, cG, fk, cH int32
	var fl, cI, fm, cJ, fn, cK, fo, cL, be, j, cM, fp, bf, t, cN, bg int32
	var bh, cO, bi, bj, aI, bk, bl, cP, fq, fr, fs, ft, ad, cQ, fu, bm int32
	var fv, aJ, cR, cS, cT, cU, cV, cW, cX, e, fw, o, bn, O, cY, P int32
	var cZ, bo, u, c0, bp, fx, fy, c1, bq, br, c2, c3, aK, c4, bs, c5 int32
	var aL, p, c6, bt, c7, fz, c8, c9, fA, da, fB, db, fC, dc, fD, dd int32
	var fE, de, fF, df, fG, dg, fH, dh, bu, k, di, fI, bv, v, bw, bx int32
	var by, bz, aM, bA, bB, dj, fJ, fK, fL, fM, ae, dk, fN, bC, fO, aN int32
	var dl, dm, dn, do, dp, dq, fP, fQ, dr, ds, fR, fS, dt, fT, du, dv int32
	var dw, aO, aP, fU, fV, dx, G, dy, dz, dA, dB, bD, dC, fW, dD, fX int32
	var bE, dE, dF, dG, dH, aQ, aR, aS, aT, aU, dI, dJ, af, ag, ah, ai int32
	var aj, dK, dL, aV, bF, bG, dM, dN, dO, w, x, y, z, l, fY, dP int32
	var dQ, dR, dS, dT, dU, dV, fZ, f0, dW, bH, dX, f1, aW, dY, f2, bI int32
	var f3, dZ, f4, f5, bJ, d0, d1, f6, bK, d2, d3, d4, Q, bL, R, d5 int32
	var S, d6, bM, aX, d7, ak, al, d8, bN, d9, f7, f8, ea, eb, f9, ec int32
	var ed, ga, ee, aY, ef, gb, bO, gc, gd, ge, eg, bP, eh, gf, bQ, ei int32
	var H, I, J, aZ, T, a0, gg, gh, bR, bS, ej, bT, ek, el, em, en int32
	var eo, bU, ep, bV, eq, er, es, a1, gi, gj, gk, gl, gm, a2, gn, et int32
	var gp, g, gq, gr, gs, gt, f, eu, U, gu, gv, ev, gw, gx, gy, am int32
	var ew, gz, gA, gB, A, gC, ex, ey, gD, gE, h, gF, ez, a3, gG, gH int32
	var gI, gJ, gK, eA, eB, gL, a4, gM, gN, gO, eC, gP, gQ, gR, an, bW int32
	var bX, bY, gS, bZ, gT, b0, gU, b1, gV, eD, eE, V, W, b2, eF, gW int32
	var b3, gX, b4, gY, eG, eH, ao, ap, b5, eI, gZ, b6, g0, b7, g1, eJ int32
	var eK, aq, ar int32
	var b8, g2, g3, g4, g5, g6, g7, g8, g9, eL, eM, ha, hb, hc, hd, b9 int64
	var eN, ca, he, hf, a5, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht int64
	_, _, _, _, _, _, _ = eQ, eR, eS, gK, gV, gY, g1
	cb = 0
	b8 = 0
	eO = m.G0
	b = eO - 144
	m.G0 = b
	a6 = l2 & 255
	switch a6 + -91 {
	case 0:
		goto aa
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto ab
	case 11:
		goto ac
	case 19:
		goto ad
	case 25:
		goto ae
	case 32:
		goto af
	default:
	}
	if a6 == 34 {
		goto ag
	}
ab:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11311(m, l0, l1+12, l2, eP)
	a = m.M
a:
	m.G0 = b + 144
	return
l:
	if uint32(B) < uint32(C) {
		goto ah
	}
	b5 = B
ai:
	if uint32(C) <= uint32(B) {
		goto y
	}
	eI = 10
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au+B))))
	if gZ != 117 {
		aq = eI
		ar = B
		goto h
	}
	b6 = as + 2
	if uint32(C) <= uint32(b6) {
		goto y
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(au+b6))))
	if g0 != 108 {
		aq = eI
		ar = b6
		goto h
	}
	if uint32(C) <= uint32(X) {
		aq = 6
		ar = b5
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(au+X))))
	g1 = base.B2i32(b7 == 108)
	if b7 == 108 {
		goto aj
	}
	eJ = 10
ak:
	if b7 == 108 {
		goto al
	}
	eK = X
am:
	aq = eJ
	ar = eK
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	goto a
m:
	if uint32(D) < uint32(E) {
		goto an
	}
	b2 = D
ao:
	if uint32(E) <= uint32(D) {
		goto z
	}
	eF = 10
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ax+D))))
	if gW != 114 {
		ao = eF
		ap = D
		goto i
	}
	b3 = av + 2
	if uint32(E) <= uint32(b3) {
		goto z
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ax+b3))))
	if gX != 117 {
		ao = eF
		ap = b3
		goto i
	}
	if uint32(E) <= uint32(Y) {
		ao = 6
		ap = b2
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+Y))))
	gY = base.B2i32(b4 == 101)
	if b4 == 101 {
		goto ap
	}
	eG = 10
aq:
	if b4 == 101 {
		goto ar
	}
	eH = Y
as:
	ao = eG
	ap = eH
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
n:
	if uint32(F) < uint32(q) {
		goto at
	}
	bX = F
au:
	if uint32(q) <= uint32(F) {
		goto o
	}
	bY = 10
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aa+F))))
	if gS != 97 {
		V = bY
		W = F
		goto g
	}
	bZ = Z + 2
	if uint32(q) <= uint32(bZ) {
		goto o
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aa+bZ))))
	if gT != 108 {
		V = bY
		W = bZ
		goto g
	}
	b0 = Z + 3
	if uint32(q) <= uint32(b0) {
		goto o
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b0))))
	if gU != 115 {
		V = bY
		W = b0
		goto g
	}
	if uint32(q) <= uint32(ab) {
		V = 6
		W = bX
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ab))))
	gV = base.B2i32(b1 == 101)
	if b1 == 101 {
		goto av
	}
	eD = 10
aw:
	if b1 == 101 {
		goto ax
	}
	eE = ab
ay:
	V = eD
	W = eE
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto a
A:
	if eu&1 != 0 {
		goto az
	}
	if -1 < f {
		goto aA
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gv, 16907809)
	a = m.M
	am = gu
p:
	if am != 0 {
		bW = am
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if a8 != 93 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + 1
	dR = 0
	dS = Fn1558(m, dR)
	a = m.M
	if dS == dR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dS
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto a
b:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fY == 0 {
		goto C
	}
	if 9 < uint32(l) {
		goto C
	}
	if int32(1)<<(uint(l)%32)&888 != 0 {
		goto j
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
	goto a
D:
	w = dM
	x = dN
	y = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	z = base.I32_wrap_i64(ca)
	l = dO
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aV
	dM = aV
	dN = bF
	dO = bG
	ca = b8
	goto D
E:
	if ct != 125 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	goto j
s:
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		w = af
		x = ag
		y = ah
		z = ai
		l = aj
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		w = af
		x = ag
		y = ah
		z = ai
		l = aj
		goto b
	}
	Fn2144(m, t)
	a = m.M
	w = af
	x = ag
	y = ah
	z = ai
	l = aj
	goto b
F:
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		w = aQ
		x = aR
		y = aS
		z = aT
		l = aU
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		w = aQ
		x = aR
		y = aS
		z = aT
		l = aU
		goto b
	}
	Fn2144(m, v)
	a = m.M
	w = aQ
	x = aR
	y = aS
	z = aT
	l = aU
	goto b
G:
	aQ = dE
	aR = dF
	aS = dG
	aT = dH
	aU = 6
	goto F
aE:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dv = 0
	dw = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70])))
	if aP == dw {
		goto aH
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70]))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71]))) = fV + -1
	Fn2197(m, aP)
	a = m.M
	G = aP
aI:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+3836)))
	dA = dz + 4
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bD = G + -8
	*(*int32)(unsafe.Add(a, uint32(dB))) = bD
	dC = G + -4
	fW = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB | fW&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(G+8))) = dv
	dD = dy + 3824
	fX = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fX + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dz
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	bE = G
aJ:
	if bE == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	goto a
aK:
	fT = *(*int32)(unsafe.Add(a, uint32(aa+F)))
	if fT != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	du = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < du {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = du + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aM:
	ds = ax + D
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ds+2))))
	if fR|fS<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	dt = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aO:
	dq = au + B
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if fP|fQ<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at
	dr = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dr {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dr + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
af:
	e6 = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	if aB == e6 {
		goto aQ
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32]))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33]))) = e8 + -1
	Fn2197(m, aB)
	a = m.M
	r = aB
aR:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+3836)))
	cn = cm + 4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ba = r + -8
	*(*int32)(unsafe.Add(a, uint32(co))) = ba
	cp = r + -4
	e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = co | e9&3
	*(*int32)(unsafe.Add(a, uint32(r+28))) = ck
	*(*int32)(unsafe.Add(a, uint32(r+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ck
	cq = cl + 3824
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn))) = ba
	s = r
aS:
	if s == 0 {
		goto aF
	}
	cr = 4
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = fb + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aC) <= uint32(bb) {
		aV = bb
		bF = a6
		bG = cr
		goto r
	}
	c = l1 + 12
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bb
aT:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+L))))
	ac = ct + -9
	if 25 < uint32(ac) {
		goto E
	}
	if int32(1)<<(uint(ac)%32)&8388627 != 0 {
		goto aU
	}
	if ac != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	i = b + 80
	fc = m.G0
	d = fc - 48
	m.G0 = d
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cu, aD, fd, l1, 0)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g3
	aE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fe != 1 {
		goto aV
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = g5
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aE
H:
	m.G0 = d + 48
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != -1 {
		dM = cx
		dN = aF
		dO = cy
		ca = eL
		goto D
	}
	if aF == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = l1 + 24
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(n+-2) < 62 {
		goto aW
	}
	if cz&1 != 0 {
		goto aX
	}
	cA = Fn3049(m, aH, n)
	a = m.M
	if cA != 0 {
		bf = cA
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a7 = e3 + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(az) <= uint32(a7) {
		a9 = a7
		goto aY
	}
	cg = b + 132
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = a7
aZ:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+K))))
	ch = a8 + -9
	if 23 < uint32(ch) {
		goto B
	}
	if int32(1)<<(uint(ch)%32)&8388627 == 0 {
		goto B
	}
	ci = K + 1
	if az != ci {
		K = ci
		goto aZ
	}
	a9 = az
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if e5 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+80, eT, eU, eV, l1, base.B2i32(eW == 2))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eX != 0 {
		goto a0
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e1
	f = eZ
	eu = eY
	U = e0
	goto A
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = Z + 5
	F = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = Z + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eS = base.B2i32(uint32(q) <= uint32(ab))
	if uint32(q) <= uint32(ab) {
		goto n
	}
	if uint32(F) <= uint32(ay) {
		goto aK
	}
	goto n
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = av + 4
	D = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = av + 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eR = base.B2i32(uint32(E) <= uint32(Y))
	if uint32(E) <= uint32(Y) {
		goto m
	}
	if uint32(D) <= uint32(aw) {
		goto aM
	}
	goto m
ad:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = as + 4
	B = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = as + 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eQ = base.B2i32(uint32(C) <= uint32(X))
	if uint32(C) <= uint32(X) {
		goto l
	}
	if uint32(B) <= uint32(at) {
		goto aO
	}
	goto l
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cf == -1 {
		f = cd
		eu = cc
		U = ce
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	goto a
aQ:
	cj = Fn4220(m, 20190240)
	a = m.M
	if cj != 0 {
		r = cj
		goto aR
	}
	Fn1777(m, 20193444)
	a = m.M
	s = 0
	goto aS
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = bg
a2:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	bk = aI + -9
	if 23 < uint32(bk) {
		goto a3
	}
	if int32(1)<<(uint(bk)%32)&8388627 != 0 {
		goto a4
	}
a3:
	bl = b + 80
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cP == 0 {
		goto a5
	}
	fq = cP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fq)
	Fn11286(m, bl, l1, aI)
	a = m.M
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fs = fr + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fs)
a6:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cQ == -1 {
		goto a7
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	af = fu
	ag = ad
	ah = base.I32_wrap_i64(int64(uint64(eM) >> 32))
	ai = base.I32_wrap_i64(eM)
	aj = cQ
	goto s
a8:
	aV = aC
	bF = ac
	bG = cr
	goto r
aU:
	cO = L + 1
	if aC != cO {
		L = cO
		goto aT
	}
	goto a8
aV:
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g7
	if uint32(aD) <= uint32(aE) {
		bc = aE
		goto I
	}
	N = aE
a9:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cu+N))))
	switch ff + -9 {
	case 0, 1, 4, 23:
		goto ba
	default:
	case 49:
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	cw = N
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw
	goto H
bb:
	g8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	cw = bc
	goto bc
bd:
	bc = aD
	goto I
ba:
	cv = N + 1
	if aD != cv {
		N = cv
		goto a9
	}
	goto bd
J:
	cN = 6
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bg) < uint32(bh) {
		goto a1
	}
	af = bg
	ag = aF
	ah = aC
	ai = cs
	aj = cN
	goto s
be:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = bf
	goto J
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cD != 0 {
		cM = cD
		goto bf
	}
	fh = 0
	cE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fh
	if cE != 0 {
		j = cE
		goto c
	}
	fi = 0
	cF = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fi
	if cF != 0 {
		j = cF
		goto c
	}
	fj = 0
	cG = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fj
	if cG != 0 {
		j = cG
		goto c
	}
	fk = 0
	cH = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fk
	if cH != 0 {
		j = cH
		goto c
	}
	fl = 0
	cI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fl
	if cI != 0 {
		j = cI
		goto c
	}
	fm = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fm
	if cJ != 0 {
		j = cJ
		goto c
	}
	fn = 0
	cK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fn
	if cK != 0 {
		j = cK
		goto c
	}
	fo = 0
	cL = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fo
	if cL != 0 {
		j = cL
		goto c
	}
	be = Fn12722(m, 40)
	a = m.M
	if be == 0 {
		goto be
	}
	Fn11346(m, be)
	a = m.M
	j = be
c:
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	cM = j
bf:
	fp = Fn11347(m, cM, aH, n, cz&1)
	a = m.M
	bf = fp
	goto t
aX:
	if uint32(n) < 2 {
		goto bg
	}
	bd = Fn3042(m, n, 127)
	a = m.M
	if bd == 0 {
		goto bh
	}
	cB = Fn3222(m, bd)
	a = m.M
	if n == 0 {
		goto bi
	}
	base.MemoryCopy(m, cB, aH, n)
bi:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(cB+n))) = uint8(fg)
	t = bd
	goto J
bh:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cC = Fn3049(m, aH, n)
	a = m.M
	if cC != 0 {
		bf = cC
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fv = m.G0
	aJ = fv - 16
	m.G0 = aJ
	cR = Fn1807(m, s, t, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cR
	if cR == -1 {
		goto bj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto K
	}
	Fn2144(m, ad)
	a = m.M
K:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto L
	}
	Fn2144(m, t)
	a = m.M
L:
	m.G0 = aJ + 16
	cW = bi
	cX = aI
bk:
	e = b + 80
	fw = m.G0
	o = fw - 32
	m.G0 = o
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(bn) {
		c2 = bn
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bn
bl:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+P))))
	switch cZ + -9 {
	case 0, 1, 4, 23:
		goto bm
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bn
	case 35:
		goto bo
	default:
	}
	if cZ == 125 {
		goto bp
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
e:
	m.G0 = o + 32
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c4 == -1 {
		goto bq
	}
	w = c3
	x = aK
	y = base.I32_wrap_i64(int64(uint64(b9) >> 32))
	z = base.I32_wrap_i64(b9)
	l = c4
	goto b
br:
	af = bh
	ag = bk
	ah = bi
	ai = aI
	aj = cN
	goto s
a4:
	bm = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bm
	if bh != bm {
		bj = bm
		goto a2
	}
	goto br
a5:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 22
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = ft
	goto a6
bj:
	Fn11345(m, aJ+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if c0 == 125 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto e
bt:
	c2 = O
	goto M
bm:
	br = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	if O != br {
		P = br
		goto bl
	}
	goto bt
bp:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	goto e
bo:
	bo = P + 1
	if uint32(O) <= uint32(bo) {
		bq = bo
		goto O
	}
	u = bo
bu:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+u))))
	bp = c0 + -9
	if 25 < uint32(bp) {
		goto N
	}
	if int32(1)<<(uint(bp)%32)&8388627 != 0 {
		goto bv
	}
	if bp != 25 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	Fn11300(m, o+12, c, l1)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fx != -1 {
		fy = *(*int32)(unsafe.Add(a, uint32(o)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = fy
		ha = *(*int64)(unsafe.Add(a, uint32(o)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(o)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = hb
		goto e
	}
	hc = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	goto e
bw:
	bq = O
	goto O
bv:
	c1 = u + 1
	if uint32(c1) < uint32(O) {
		u = c1
		goto bu
	}
	goto bw
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto e
bq:
	if aK == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	bs = b + 40
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uint32(p+-2) < 62 {
		goto bx
	}
	if c5&1 != 0 {
		goto by
	}
	c6 = Fn3049(m, aL, p)
	a = m.M
	if c6 != 0 {
		bv = c6
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bw) < uint32(bx) {
		goto bz
	}
	dE = bw
	dF = aK
	dG = cW
	dH = cX
	goto G
bA:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = bv
	goto P
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 != 0 {
		di = c9
		goto bB
	}
	fA = 0
	da = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fA
	if da != 0 {
		k = da
		goto d
	}
	fB = 0
	db = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fB
	if db != 0 {
		k = db
		goto d
	}
	fC = 0
	dc = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fC
	if dc != 0 {
		k = dc
		goto d
	}
	fD = 0
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fD
	if dd != 0 {
		k = dd
		goto d
	}
	fE = 0
	de = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fE
	if de != 0 {
		k = de
		goto d
	}
	fF = 0
	df = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fF
	if df != 0 {
		k = df
		goto d
	}
	fG = 0
	dg = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fG
	if dg != 0 {
		k = dg
		goto d
	}
	fH = 0
	dh = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fH
	if dh != 0 {
		k = dh
		goto d
	}
	bu = Fn12722(m, 40)
	a = m.M
	if bu == 0 {
		goto bA
	}
	Fn11346(m, bu)
	a = m.M
	k = bu
d:
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	di = k
bB:
	fI = Fn11347(m, di, aL, p, c5&1)
	a = m.M
	bv = fI
	goto u
by:
	if uint32(p) < 2 {
		goto bC
	}
	bt = Fn3042(m, p, 127)
	a = m.M
	if bt == 0 {
		goto bD
	}
	c7 = Fn3222(m, bt)
	a = m.M
	if p == 0 {
		goto bE
	}
	base.MemoryCopy(m, c7, aL, p)
bE:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+p))) = uint8(fz)
	v = bt
	goto P
bD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c8 = Fn3049(m, aL, p)
	a = m.M
	if c8 != 0 {
		bv = c8
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = bw
bF:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(by+bz))))
	bA = aM + -9
	if 23 < uint32(bA) {
		goto bG
	}
	if int32(1)<<(uint(bA)%32)&8388627 != 0 {
		goto bH
	}
bG:
	bB = b + 80
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dj == 0 {
		goto bI
	}
	fJ = dj + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fJ)
	Fn11286(m, bB, l1, aM)
	a = m.M
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fL = fK + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fL)
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dk != -1 {
		eN = *(*int64)(unsafe.Add(a, uint32(b)+88))
		fN = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aQ = fN
		aR = ae
		aS = base.I32_wrap_i64(int64(uint64(eN) >> 32))
		aT = base.I32_wrap_i64(eN)
		aU = dk
		goto F
	}
	fO = m.G0
	aN = fO - 16
	m.G0 = aN
	dl = Fn1807(m, s, v, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dl
	if dl == -1 {
		goto bK
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto Q
	}
	Fn2144(m, ae)
	a = m.M
Q:
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto R
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		goto R
	}
	Fn2144(m, v)
	a = m.M
R:
	m.G0 = aN + 16
	cW = by
	cX = aM
	goto bk
bL:
	dE = bx
	dF = bA
	dG = by
	dH = aM
	goto G
bH:
	bC = bz + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bx != bC {
		bz = bC
		goto bF
	}
	goto bL
bI:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = fM
	goto bJ
bK:
	Fn11345(m, aN+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bE = dw
	goto aJ
aH:
	dx = Fn4220(m, 20187664)
	a = m.M
	if dx == 0 {
		goto bM
	}
	G = dx
	goto aI
aD:
	aV = L
	bF = ac
	bG = 17
	goto r
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dU != 0 {
		goto bN
	}
	aZ = K
	T = 22
	a0 = az
	a5 = b8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gg == 0 {
		goto S
	}
	if 9 < uint32(T) {
		goto S
	}
	if int32(1)<<(uint(T)%32)&888 != 0 {
		goto bO
	}
S:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gh
	hg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hh
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(bR) {
		goto bP
	}
	if bR == 0 {
		goto T
	}
	bS = b + 4
	ej = bR
bQ:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ek = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = el
	if el != 0 {
		goto U
	}
	Fn2144(m, bT)
	a = m.M
U:
	em = ej + -1
	if em != 0 {
		bS = bS + 4
		ej = em
		goto bQ
	}
T:
	goto a
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hm
	Fn11309(m, b+40, b+80)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gm == 0 {
		goto bR
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	a2 = b + 124
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = 0
	gp = m.G0
	g = gp - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	gq = Fn8814(m, b+80, g+12)
	a = m.M
	if gq == et {
		goto bS
	}
	Fn8600(m, 20089860, 55, g+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dV = -1
	fZ = dU + dV
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fZ)
	Fn11286(m, b+80, l1, a8)
	a = m.M
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dW = f0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dW)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dX != dV {
		f1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		he = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aZ = f1
		T = dX
		a0 = bH
		a5 = he
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aW) < 9 {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dY != aW {
		bI = dY
		goto bU
	}
	Fn11307(m, b)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = f2
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f3+bI<<2))) = bH
bV:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bK) < uint32(d2) {
		goto bW
	}
	H = bK
	I = 3
	J = cb
f:
	aZ = H
	T = I
	a0 = J&255<<8 | 1
	a5 = b8
	goto v
bT:
	dZ = b + 4
	if aW == 8 {
		goto bX
	}
	bJ = b + 36
	d0 = aW
	d1 = dZ
bY:
	*(*int32)(unsafe.Add(a, uint32(d1+d0<<2))) = bH
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f6 + 1
	goto bV
bX:
	Fn11307(m, b)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = dZ
	d0 = f4
	d1 = f5
	goto bY
bW:
	d3 = b + 4
	d4 = bK
	Q = d2
	bL = dW
	R = cb
bZ:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = d4
b0:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+S))))
	switch d6 + -9 {
	case 0, 1, 4, 23:
		goto b1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b2
	case 35:
		goto b3
	default:
	}
	if d6 == 93 {
		goto b4
	}
b2:
	H = S
	I = 8
	J = R
	goto f
b5:
	H = bQ
	I = 3
	J = al
	goto f
W:
	if al != 93 {
		goto b6
	}
	H = ak
	I = 19
	J = R
	goto f
b4:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = S + 1
	goto V
b3:
	aX = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aX
	d7 = 6
	if uint32(Q) <= uint32(aX) {
		H = aX
		I = d7
		J = R
		goto f
	}
	ak = aX
b7:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d5+ak))))
	d8 = al + -9
	if 23 < uint32(d8) {
		goto W
	}
	if int32(1)<<(uint(d8)%32)&8388627 == 0 {
		goto W
	}
	bN = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bN
	if Q != bN {
		ak = bN
		goto b7
	}
	H = Q
	I = d7
	J = R
	goto f
b8:
	H = Q
	I = 3
	J = R
	goto f
b1:
	bM = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if Q != bM {
		S = bM
		goto b0
	}
	goto b8
b6:
	if bL&255 != 0 {
		goto b9
	}
	ec = ak
	ed = 22
ca:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = ec
	T = ed
	a0 = ga
	a5 = hf
	goto v
cb:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aY) < 9 {
		goto cc
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ef != aY {
		bO = ef
		goto cd
	}
	Fn11307(m, b)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = gb
cd:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gc+bO<<2))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO + 1
ce:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) < uint32(ei) {
		d4 = bQ
		Q = ei
		bL = ea
		R = al
		goto bZ
	}
	goto b5
b9:
	d9 = -1
	f7 = bL + d9
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(f7)
	Fn11286(m, b+80, l1, al)
	a = m.M
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	ea = f8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eb == d9 {
		goto cb
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = f9
	ed = eb
	goto ca
cc:
	if aY != 8 {
		eg = aY
		bP = b + 36
		eh = d3
		goto cf
	}
	Fn11307(m, b)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = gd
	bP = d3
	eh = ge
cf:
	*(*int32)(unsafe.Add(a, uint32(eh+eg<<2))) = ee
	gf = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = gf + 1
	goto ce
bO:
	a1 = b + 80
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	switch gi + -1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
w:
	goto V
bP:
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eo == 0 {
		goto ci
	}
	bU = en
	ep = eo
cj:
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	eq = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eq {
		goto X
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = er
	if er != 0 {
		goto X
	}
	Fn2144(m, bV)
	a = m.M
X:
	es = ep + -1
	if es != 0 {
		bU = bU + 4
		ep = es
		goto cj
	}
ci:
	Fn12725(m, en)
	a = m.M
	goto T
Y:
	gl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	Fn12725(m, gl)
	a = m.M
	goto w
ch:
	gk = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gk != 0 {
		goto Y
	}
	goto w
cg:
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gj == 0 {
		goto w
	}
	goto Y
bR:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gt
	goto a
ck:
	Fn9035(m, b+80)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	gs = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gs
	goto a
bS:
	gr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = gr
	hr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(a2))) = 2
	m.G0 = g + 32
	goto ck
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bW
	goto a
az:
	if uint32(f) < 2 {
		goto cl
	}
	if f != 0 {
		goto cm
	}
	h = 20275416
k:
	if h == 0 {
		goto cn
	}
	gF = m.G0
	ez = 16
	a3 = gF - ez
	m.G0 = a3
	gG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+87))))
	if gH&ez != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[5]))
	gK = Fn4103(m, gJ, 16977036, a3)
	a = m.M
	a4 = gI
Z:
	m.G0 = a3 + 16
	if f == 0 {
		goto cp
	}
	base.MemoryCopy(m, a4, U, f)
cp:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+f))) = uint8(gM)
	bW = h
	goto q
aA:
	if U != 0 {
		ev = 0
		gw = Fn3050(m, U, f, 1, ev, ev)
		a = m.M
		am = gw
		goto p
	}
	if f == 0 {
		am = 20275416
		goto p
	}
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gy, 16907861)
	a = m.M
	am = gx
	goto p
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	if -1 < f {
		goto cq
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gO, 16907809)
	a = m.M
	an = gN
x:
	if an != 0 {
		bW = an
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ew = 1
	if !(-1 < f) {
		gz = 0
		gA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, gA, 16786371)
		a = m.M
		h = gz
		goto k
	}
	if !(uint32(f) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ew))%32)))) {
		gB = Fn4137(m)
		a = m.M
		h = gB
		goto k
	}
	A = Fn2372(m, 20+ew*(f+1))
	a = m.M
	if A == 0 {
		gC = Fn4137(m)
		a = m.M
		h = gC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20225472
	ex = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < ex {
		goto cr
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ex + 1
cr:
	Fn2197(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = f
	ey = A + 16
	gD = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = gD&-256 | 4 | 64 | 32
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(A+20+f))) = uint8(gE)
	h = A
	goto k
co:
	eA = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if eA&32 == 0 {
		goto cs
	}
	if eA&64 != 0 {
		goto ct
	}
	eB = 28
cu:
	a4 = h + eB
	goto Z
cs:
	gL = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a4 = gL
	goto Z
ct:
	eB = 20
	goto cu
cq:
	if U != 0 {
		eC = 0
		gP = Fn3050(m, U, f, 1, eC, eC)
		a = m.M
		an = gP
		goto x
	}
	if f == 0 {
		an = 20275416
		goto x
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gR, 16907861)
	a = m.M
	an = gQ
	goto x
at:
	bX = q
	goto au
o:
	V = 6
	W = bX
	goto g
av:
	eD = 6
	goto aw
ax:
	eE = ay
	goto ay
an:
	b2 = E
	goto ao
z:
	ao = 6
	ap = b2
	goto i
ap:
	eG = 6
	goto aq
ar:
	eH = aw
	goto as
ah:
	b5 = C
	goto ai
y:
	aq = 6
	ar = b5
	goto h
aj:
	eJ = 6
	goto ak
al:
	eK = at
	goto am
}
func Fn11287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cb, eO, b, a6, eP, as, at, B, au, X, C, eQ, av, aw, D, ax int32
	var Y, E, eR, Z, ay, F, aa, ab, q, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, cc, cd, ce, cf, e2, e3, a7, az, cg, e4, K, a8, ch int32
	var ci, a9, e5, e6, aA, aB, e7, e8, cj, r, ck, cl, cm, cn, co, ba int32
	var cp, e9, cq, fa, s, cr, fb, bb, aC, c, cs, L, ct, ac, i, fc int32
	var d, cu, aD, fd, aE, fe, N, ff, cv, bc, cw, cx, aF, cy, aG, cz int32
	var aH, n, cA, bd, cB, fg, cC, cD, fh, cE, fi, cF, fj, cG, fk, cH int32
	var fl, cI, fm, cJ, fn, cK, fo, cL, be, j, cM, fp, bf, t, cN, bg int32
	var bh, cO, bi, bj, aI, bk, bl, cP, fq, fr, fs, ft, ad, cQ, fu, bm int32
	var fv, aJ, cR, cS, cT, cU, cV, cW, cX, e, fw, o, bn, O, cY, P int32
	var cZ, bo, u, c0, bp, fx, fy, c1, bq, br, c2, c3, aK, c4, bs, c5 int32
	var aL, p, c6, bt, c7, fz, c8, c9, fA, da, fB, db, fC, dc, fD, dd int32
	var fE, de, fF, df, fG, dg, fH, dh, bu, k, di, fI, bv, v, bw, bx int32
	var by, bz, aM, bA, bB, dj, fJ, fK, fL, fM, ae, dk, fN, bC, fO, aN int32
	var dl, dm, dn, do, dp, dq, fP, fQ, dr, ds, fR, fS, dt, fT, du, dv int32
	var dw, aO, aP, fU, fV, dx, G, dy, dz, dA, dB, bD, dC, fW, dD, fX int32
	var bE, dE, dF, dG, dH, aQ, aR, aS, aT, aU, dI, dJ, af, ag, ah, ai int32
	var aj, dK, dL, aV, bF, bG, dM, dN, dO, w, x, y, z, l, fY, dP int32
	var dQ, dR, dS, dT, dU, dV, fZ, f0, dW, bH, dX, f1, aW, dY, f2, bI int32
	var f3, dZ, f4, f5, bJ, d0, d1, f6, bK, d2, d3, d4, Q, bL, R, d5 int32
	var S, d6, bM, aX, d7, ak, al, d8, bN, d9, f7, f8, ea, eb, f9, ec int32
	var ed, ga, ee, aY, ef, gb, bO, gc, gd, ge, eg, bP, eh, gf, bQ, ei int32
	var H, I, J, aZ, T, a0, gg, gh, bR, bS, ej, bT, ek, el, em, en int32
	var eo, bU, ep, bV, eq, er, es, a1, gi, gj, gk, gl, gm, a2, gn, et int32
	var gp, g, gq, gr, gs, gt, f, eu, U, gu, gv, ev, gw, gx, gy, am int32
	var ew, gz, gA, gB, A, gC, ex, ey, gD, gE, h, gF, ez, a3, gG, gH int32
	var gI, gJ, gK, eA, eB, gL, a4, gM, gN, gO, eC, gP, gQ, gR, an, bW int32
	var bX, bY, gS, bZ, gT, b0, gU, b1, gV, eD, eE, V, W, b2, eF, gW int32
	var b3, gX, b4, gY, eG, eH, ao, ap, b5, eI, gZ, b6, g0, b7, g1, eJ int32
	var eK, aq, ar int32
	var b8, g2, g3, g4, g5, g6, g7, g8, g9, eL, eM, ha, hb, hc, hd, b9 int64
	var eN, ca, he, hf, a5, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht int64
	_, _, _, _, _, _, _ = eQ, eR, eS, gK, gV, gY, g1
	cb = 0
	b8 = 0
	eO = m.G0
	b = eO - 144
	m.G0 = b
	a6 = l2 & 255
	switch a6 + -91 {
	case 0:
		goto aa
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto ab
	case 11:
		goto ac
	case 19:
		goto ad
	case 25:
		goto ae
	case 32:
		goto af
	default:
	}
	if a6 == 34 {
		goto ag
	}
ab:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11313(m, l0, l1+12, l2, eP)
	a = m.M
a:
	m.G0 = b + 144
	return
l:
	if uint32(B) < uint32(C) {
		goto ah
	}
	b5 = B
ai:
	if uint32(C) <= uint32(B) {
		goto y
	}
	eI = 10
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au+B))))
	if gZ != 117 {
		aq = eI
		ar = B
		goto h
	}
	b6 = as + 2
	if uint32(C) <= uint32(b6) {
		goto y
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(au+b6))))
	if g0 != 108 {
		aq = eI
		ar = b6
		goto h
	}
	if uint32(C) <= uint32(X) {
		aq = 6
		ar = b5
		goto h
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(au+X))))
	g1 = base.B2i32(b7 == 108)
	if b7 == 108 {
		goto aj
	}
	eJ = 10
ak:
	if b7 == 108 {
		goto al
	}
	eK = X
am:
	aq = eJ
	ar = eK
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	goto a
m:
	if uint32(D) < uint32(E) {
		goto an
	}
	b2 = D
ao:
	if uint32(E) <= uint32(D) {
		goto z
	}
	eF = 10
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ax+D))))
	if gW != 114 {
		ao = eF
		ap = D
		goto i
	}
	b3 = av + 2
	if uint32(E) <= uint32(b3) {
		goto z
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ax+b3))))
	if gX != 117 {
		ao = eF
		ap = b3
		goto i
	}
	if uint32(E) <= uint32(Y) {
		ao = 6
		ap = b2
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+Y))))
	gY = base.B2i32(b4 == 101)
	if b4 == 101 {
		goto ap
	}
	eG = 10
aq:
	if b4 == 101 {
		goto ar
	}
	eH = Y
as:
	ao = eG
	ap = eH
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
n:
	if uint32(F) < uint32(q) {
		goto at
	}
	bX = F
au:
	if uint32(q) <= uint32(F) {
		goto o
	}
	bY = 10
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aa+F))))
	if gS != 97 {
		V = bY
		W = F
		goto g
	}
	bZ = Z + 2
	if uint32(q) <= uint32(bZ) {
		goto o
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aa+bZ))))
	if gT != 108 {
		V = bY
		W = bZ
		goto g
	}
	b0 = Z + 3
	if uint32(q) <= uint32(b0) {
		goto o
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b0))))
	if gU != 115 {
		V = bY
		W = b0
		goto g
	}
	if uint32(q) <= uint32(ab) {
		V = 6
		W = bX
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ab))))
	gV = base.B2i32(b1 == 101)
	if b1 == 101 {
		goto av
	}
	eD = 10
aw:
	if b1 == 101 {
		goto ax
	}
	eE = ab
ay:
	V = eD
	W = eE
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto a
A:
	if eu&1 != 0 {
		goto az
	}
	if -1 < f {
		goto aA
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gv, 16907809)
	a = m.M
	am = gu
p:
	if am != 0 {
		bW = am
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if a8 != 93 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + 1
	dR = 0
	dS = Fn1558(m, dR)
	a = m.M
	if dS == dR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dS
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto a
b:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fY == 0 {
		goto C
	}
	if 9 < uint32(l) {
		goto C
	}
	if int32(1)<<(uint(l)%32)&888 != 0 {
		goto j
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
	goto a
D:
	w = dM
	x = dN
	y = base.I32_wrap_i64(int64(uint64(ca) >> 32))
	z = base.I32_wrap_i64(ca)
	l = dO
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aV
	dM = aV
	dN = bF
	dO = bG
	ca = b8
	goto D
E:
	if ct != 125 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	goto j
s:
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		w = af
		x = ag
		y = ah
		z = ai
		l = aj
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		w = af
		x = ag
		y = ah
		z = ai
		l = aj
		goto b
	}
	Fn2144(m, t)
	a = m.M
	w = af
	x = ag
	y = ah
	z = ai
	l = aj
	goto b
F:
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		w = aQ
		x = aR
		y = aS
		z = aT
		l = aU
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		w = aQ
		x = aR
		y = aS
		z = aT
		l = aU
		goto b
	}
	Fn2144(m, v)
	a = m.M
	w = aQ
	x = aR
	y = aS
	z = aT
	l = aU
	goto b
G:
	aQ = dE
	aR = dF
	aS = dG
	aT = dH
	aU = 6
	goto F
aE:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dv = 0
	dw = 0
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70])))
	if aP == dw {
		goto aH
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[70]))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71]))) = fV + -1
	Fn2197(m, aP)
	a = m.M
	G = aP
aI:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+3836)))
	dA = dz + 4
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bD = G + -8
	*(*int32)(unsafe.Add(a, uint32(dB))) = bD
	dC = G + -4
	fW = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB | fW&3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(G+8))) = dv
	dD = dy + 3824
	fX = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fX + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dz
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	bE = G
aJ:
	if bE == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	goto a
aK:
	fT = *(*int32)(unsafe.Add(a, uint32(aa+F)))
	if fT != 1702063201 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay
	du = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < du {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = du + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aM:
	ds = ax + D
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ds+2))))
	if fR|fS<<16 != 6649202 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	dt = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aO:
	dq = au + B
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if fP|fQ<<16 != 7105653 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at
	dr = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < dr {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = dr + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
af:
	e6 = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	if aB == e6 {
		goto aQ
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32]))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33]))) = e8 + -1
	Fn2197(m, aB)
	a = m.M
	r = aB
aR:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+3836)))
	cn = cm + 4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ba = r + -8
	*(*int32)(unsafe.Add(a, uint32(co))) = ba
	cp = r + -4
	e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = co | e9&3
	*(*int32)(unsafe.Add(a, uint32(r+28))) = ck
	*(*int32)(unsafe.Add(a, uint32(r+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ck
	cq = cl + 3824
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn))) = ba
	s = r
aS:
	if s == 0 {
		goto aF
	}
	cr = 4
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = fb + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aC) <= uint32(bb) {
		aV = bb
		bF = a6
		bG = cr
		goto r
	}
	c = l1 + 12
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bb
aT:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+L))))
	ac = ct + -9
	if 25 < uint32(ac) {
		goto E
	}
	if int32(1)<<(uint(ac)%32)&8388627 != 0 {
		goto aU
	}
	if ac != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	i = b + 80
	fc = m.G0
	d = fc - 48
	m.G0 = d
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cu, aD, fd, l1, 0)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g3
	aE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if fe != 1 {
		goto aV
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = g5
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aE
H:
	m.G0 = d + 48
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != -1 {
		dM = cx
		dN = aF
		dO = cy
		ca = eL
		goto D
	}
	if aF == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = l1 + 24
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(n+-2) < 62 {
		goto aW
	}
	if cz&1 != 0 {
		goto aX
	}
	cA = Fn3049(m, aH, n)
	a = m.M
	if cA != 0 {
		bf = cA
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a7 = e3 + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(az) <= uint32(a7) {
		a9 = a7
		goto aY
	}
	cg = b + 132
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = a7
aZ:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+K))))
	ch = a8 + -9
	if 23 < uint32(ch) {
		goto B
	}
	if int32(1)<<(uint(ch)%32)&8388627 == 0 {
		goto B
	}
	ci = K + 1
	if az != ci {
		K = ci
		goto aZ
	}
	a9 = az
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a9
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if e5 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+80, eT, eU, eV, l1, base.B2i32(eW == 2))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eX != 0 {
		goto a0
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e1
	f = eZ
	eu = eY
	U = e0
	goto A
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = Z + 5
	F = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = Z + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eS = base.B2i32(uint32(q) <= uint32(ab))
	if uint32(q) <= uint32(ab) {
		goto n
	}
	if uint32(F) <= uint32(ay) {
		goto aK
	}
	goto n
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = av + 4
	D = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = av + 3
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eR = base.B2i32(uint32(E) <= uint32(Y))
	if uint32(E) <= uint32(Y) {
		goto m
	}
	if uint32(D) <= uint32(aw) {
		goto aM
	}
	goto m
ad:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = as + 4
	B = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = as + 3
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eQ = base.B2i32(uint32(C) <= uint32(X))
	if uint32(C) <= uint32(X) {
		goto l
	}
	if uint32(B) <= uint32(at) {
		goto aO
	}
	goto l
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cf == -1 {
		f = cd
		eu = cc
		U = ce
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	goto a
aQ:
	cj = Fn4220(m, 20190240)
	a = m.M
	if cj != 0 {
		r = cj
		goto aR
	}
	Fn1777(m, 20193444)
	a = m.M
	s = 0
	goto aS
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = bg
a2:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	bk = aI + -9
	if 23 < uint32(bk) {
		goto a3
	}
	if int32(1)<<(uint(bk)%32)&8388627 != 0 {
		goto a4
	}
a3:
	bl = b + 80
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cP == 0 {
		goto a5
	}
	fq = cP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fq)
	Fn11287(m, bl, l1, aI)
	a = m.M
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fs = fr + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fs)
a6:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cQ == -1 {
		goto a7
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	af = fu
	ag = ad
	ah = base.I32_wrap_i64(int64(uint64(eM) >> 32))
	ai = base.I32_wrap_i64(eM)
	aj = cQ
	goto s
a8:
	aV = aC
	bF = ac
	bG = cr
	goto r
aU:
	cO = L + 1
	if aC != cO {
		L = cO
		goto aT
	}
	goto a8
aV:
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g7
	if uint32(aD) <= uint32(aE) {
		bc = aE
		goto I
	}
	N = aE
a9:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cu+N))))
	switch ff + -9 {
	case 0, 1, 4, 23:
		goto ba
	default:
	case 49:
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	cw = N
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw
	goto H
bb:
	g8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	cw = bc
	goto bc
bd:
	bc = aD
	goto I
ba:
	cv = N + 1
	if aD != cv {
		N = cv
		goto a9
	}
	goto bd
J:
	cN = 6
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bg) < uint32(bh) {
		goto a1
	}
	af = bg
	ag = aF
	ah = aC
	ai = cs
	aj = cN
	goto s
be:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = bf
	goto J
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cD != 0 {
		cM = cD
		goto bf
	}
	fh = 0
	cE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fh
	if cE != 0 {
		j = cE
		goto c
	}
	fi = 0
	cF = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fi
	if cF != 0 {
		j = cF
		goto c
	}
	fj = 0
	cG = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fj
	if cG != 0 {
		j = cG
		goto c
	}
	fk = 0
	cH = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fk
	if cH != 0 {
		j = cH
		goto c
	}
	fl = 0
	cI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fl
	if cI != 0 {
		j = cI
		goto c
	}
	fm = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fm
	if cJ != 0 {
		j = cJ
		goto c
	}
	fn = 0
	cK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fn
	if cK != 0 {
		j = cK
		goto c
	}
	fo = 0
	cL = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fo
	if cL != 0 {
		j = cL
		goto c
	}
	be = Fn12722(m, 40)
	a = m.M
	if be == 0 {
		goto be
	}
	Fn11346(m, be)
	a = m.M
	j = be
c:
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	cM = j
bf:
	fp = Fn11347(m, cM, aH, n, cz&1)
	a = m.M
	bf = fp
	goto t
aX:
	if uint32(n) < 2 {
		goto bg
	}
	bd = Fn3042(m, n, 127)
	a = m.M
	if bd == 0 {
		goto bh
	}
	cB = Fn3222(m, bd)
	a = m.M
	if n == 0 {
		goto bi
	}
	base.MemoryCopy(m, cB, aH, n)
bi:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(cB+n))) = uint8(fg)
	t = bd
	goto J
bh:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cC = Fn3049(m, aH, n)
	a = m.M
	if cC != 0 {
		bf = cC
		goto t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fv = m.G0
	aJ = fv - 16
	m.G0 = aJ
	cR = Fn1807(m, s, t, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cR
	if cR == -1 {
		goto bj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cT
	if cT != 0 {
		goto K
	}
	Fn2144(m, ad)
	a = m.M
K:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto L
	}
	Fn2144(m, t)
	a = m.M
L:
	m.G0 = aJ + 16
	cW = bi
	cX = aI
bk:
	e = b + 80
	fw = m.G0
	o = fw - 32
	m.G0 = o
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(bn) {
		c2 = bn
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bn
bl:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+P))))
	switch cZ + -9 {
	case 0, 1, 4, 23:
		goto bm
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bn
	case 35:
		goto bo
	default:
	}
	if cZ == 125 {
		goto bp
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
e:
	m.G0 = o + 32
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c4 == -1 {
		goto bq
	}
	w = c3
	x = aK
	y = base.I32_wrap_i64(int64(uint64(b9) >> 32))
	z = base.I32_wrap_i64(b9)
	l = c4
	goto b
br:
	af = bh
	ag = bk
	ah = bi
	ai = aI
	aj = cN
	goto s
a4:
	bm = bj + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bm
	if bh != bm {
		bj = bm
		goto a2
	}
	goto br
a5:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 22
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = ft
	goto a6
bj:
	Fn11345(m, aJ+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if c0 == 125 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto e
bt:
	c2 = O
	goto M
bm:
	br = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	if O != br {
		P = br
		goto bl
	}
	goto bt
bp:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	goto e
bo:
	bo = P + 1
	if uint32(O) <= uint32(bo) {
		bq = bo
		goto O
	}
	u = bo
bu:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+u))))
	bp = c0 + -9
	if 25 < uint32(bp) {
		goto N
	}
	if int32(1)<<(uint(bp)%32)&8388627 != 0 {
		goto bv
	}
	if bp != 25 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	Fn11300(m, o+12, c, l1)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fx != -1 {
		fy = *(*int32)(unsafe.Add(a, uint32(o)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = fy
		ha = *(*int64)(unsafe.Add(a, uint32(o)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(o)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = hb
		goto e
	}
	hc = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	goto e
bw:
	bq = O
	goto O
bv:
	c1 = u + 1
	if uint32(c1) < uint32(O) {
		u = c1
		goto bu
	}
	goto bw
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto e
bq:
	if aK == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	bs = b + 40
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uint32(p+-2) < 62 {
		goto bx
	}
	if c5&1 != 0 {
		goto by
	}
	c6 = Fn3049(m, aL, p)
	a = m.M
	if c6 != 0 {
		bv = c6
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bw) < uint32(bx) {
		goto bz
	}
	dE = bw
	dF = aK
	dG = cW
	dH = cX
	goto G
bA:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = bv
	goto P
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 != 0 {
		di = c9
		goto bB
	}
	fA = 0
	da = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = fA
	if da != 0 {
		k = da
		goto d
	}
	fB = 0
	db = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fB
	if db != 0 {
		k = db
		goto d
	}
	fC = 0
	dc = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fC
	if dc != 0 {
		k = dc
		goto d
	}
	fD = 0
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fD
	if dd != 0 {
		k = dd
		goto d
	}
	fE = 0
	de = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = fE
	if de != 0 {
		k = de
		goto d
	}
	fF = 0
	df = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = fF
	if df != 0 {
		k = df
		goto d
	}
	fG = 0
	dg = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fG
	if dg != 0 {
		k = dg
		goto d
	}
	fH = 0
	dh = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fH
	if dh != 0 {
		k = dh
		goto d
	}
	bu = Fn12722(m, 40)
	a = m.M
	if bu == 0 {
		goto bA
	}
	Fn11346(m, bu)
	a = m.M
	k = bu
d:
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	di = k
bB:
	fI = Fn11347(m, di, aL, p, c5&1)
	a = m.M
	bv = fI
	goto u
by:
	if uint32(p) < 2 {
		goto bC
	}
	bt = Fn3042(m, p, 127)
	a = m.M
	if bt == 0 {
		goto bD
	}
	c7 = Fn3222(m, bt)
	a = m.M
	if p == 0 {
		goto bE
	}
	base.MemoryCopy(m, c7, aL, p)
bE:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+p))) = uint8(fz)
	v = bt
	goto P
bD:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c8 = Fn3049(m, aL, p)
	a = m.M
	if c8 != 0 {
		bv = c8
		goto u
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = bw
bF:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(by+bz))))
	bA = aM + -9
	if 23 < uint32(bA) {
		goto bG
	}
	if int32(1)<<(uint(bA)%32)&8388627 != 0 {
		goto bH
	}
bG:
	bB = b + 80
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dj == 0 {
		goto bI
	}
	fJ = dj + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fJ)
	Fn11287(m, bB, l1, aM)
	a = m.M
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fL = fK + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fL)
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dk != -1 {
		eN = *(*int64)(unsafe.Add(a, uint32(b)+88))
		fN = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aQ = fN
		aR = ae
		aS = base.I32_wrap_i64(int64(uint64(eN) >> 32))
		aT = base.I32_wrap_i64(eN)
		aU = dk
		goto F
	}
	fO = m.G0
	aN = fO - 16
	m.G0 = aN
	dl = Fn1807(m, s, v, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dl
	if dl == -1 {
		goto bK
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto Q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto Q
	}
	Fn2144(m, ae)
	a = m.M
Q:
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto R
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		goto R
	}
	Fn2144(m, v)
	a = m.M
R:
	m.G0 = aN + 16
	cW = by
	cX = aM
	goto bk
bL:
	dE = bx
	dF = bA
	dG = by
	dH = aM
	goto G
bH:
	bC = bz + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bx != bC {
		bz = bC
		goto bF
	}
	goto bL
bI:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = fM
	goto bJ
bK:
	Fn11345(m, aN+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bE = dw
	goto aJ
aH:
	dx = Fn4220(m, 20187664)
	a = m.M
	if dx == 0 {
		goto bM
	}
	G = dx
	goto aI
aD:
	aV = L
	bF = ac
	bG = 17
	goto r
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dU != 0 {
		goto bN
	}
	aZ = K
	T = 22
	a0 = az
	a5 = b8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if gg == 0 {
		goto S
	}
	if 9 < uint32(T) {
		goto S
	}
	if int32(1)<<(uint(T)%32)&888 != 0 {
		goto bO
	}
S:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gh
	hg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hh
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(bR) {
		goto bP
	}
	if bR == 0 {
		goto T
	}
	bS = b + 4
	ej = bR
bQ:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ek = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = el
	if el != 0 {
		goto U
	}
	Fn2144(m, bT)
	a = m.M
U:
	em = ej + -1
	if em != 0 {
		bS = bS + 4
		ej = em
		goto bQ
	}
T:
	goto a
aC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hm
	Fn11309(m, b+40, b+80)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gm == 0 {
		goto bR
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	a2 = b + 124
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = 0
	gp = m.G0
	g = gp - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	gq = Fn8814(m, b+80, g+12)
	a = m.M
	if gq == et {
		goto bS
	}
	Fn8600(m, 20089860, 55, g+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dV = -1
	fZ = dU + dV
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fZ)
	Fn11287(m, b+80, l1, a8)
	a = m.M
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dW = f0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dW)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dX != dV {
		f1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		he = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aZ = f1
		T = dX
		a0 = bH
		a5 = he
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aW) < 9 {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dY != aW {
		bI = dY
		goto bU
	}
	Fn11307(m, b)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = f2
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f3+bI<<2))) = bH
bV:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bK) < uint32(d2) {
		goto bW
	}
	H = bK
	I = 3
	J = cb
f:
	aZ = H
	T = I
	a0 = J&255<<8 | 1
	a5 = b8
	goto v
bT:
	dZ = b + 4
	if aW == 8 {
		goto bX
	}
	bJ = b + 36
	d0 = aW
	d1 = dZ
bY:
	*(*int32)(unsafe.Add(a, uint32(d1+d0<<2))) = bH
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f6 + 1
	goto bV
bX:
	Fn11307(m, b)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = dZ
	d0 = f4
	d1 = f5
	goto bY
bW:
	d3 = b + 4
	d4 = bK
	Q = d2
	bL = dW
	R = cb
bZ:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = d4
b0:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+S))))
	switch d6 + -9 {
	case 0, 1, 4, 23:
		goto b1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto b2
	case 35:
		goto b3
	default:
	}
	if d6 == 93 {
		goto b4
	}
b2:
	H = S
	I = 8
	J = R
	goto f
b5:
	H = bQ
	I = 3
	J = al
	goto f
W:
	if al != 93 {
		goto b6
	}
	H = ak
	I = 19
	J = R
	goto f
b4:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = S + 1
	goto V
b3:
	aX = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aX
	d7 = 6
	if uint32(Q) <= uint32(aX) {
		H = aX
		I = d7
		J = R
		goto f
	}
	ak = aX
b7:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d5+ak))))
	d8 = al + -9
	if 23 < uint32(d8) {
		goto W
	}
	if int32(1)<<(uint(d8)%32)&8388627 == 0 {
		goto W
	}
	bN = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bN
	if Q != bN {
		ak = bN
		goto b7
	}
	H = Q
	I = d7
	J = R
	goto f
b8:
	H = Q
	I = 3
	J = R
	goto f
b1:
	bM = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if Q != bM {
		S = bM
		goto b0
	}
	goto b8
b6:
	if bL&255 != 0 {
		goto b9
	}
	ec = ak
	ed = 22
ca:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = ec
	T = ed
	a0 = ga
	a5 = hf
	goto v
cb:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aY) < 9 {
		goto cc
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ef != aY {
		bO = ef
		goto cd
	}
	Fn11307(m, b)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = gb
cd:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gc+bO<<2))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO + 1
ce:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bQ) < uint32(ei) {
		d4 = bQ
		Q = ei
		bL = ea
		R = al
		goto bZ
	}
	goto b5
b9:
	d9 = -1
	f7 = bL + d9
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(f7)
	Fn11287(m, b+80, l1, al)
	a = m.M
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	ea = f8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eb == d9 {
		goto cb
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = f9
	ed = eb
	goto ca
cc:
	if aY != 8 {
		eg = aY
		bP = b + 36
		eh = d3
		goto cf
	}
	Fn11307(m, b)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = gd
	bP = d3
	eh = ge
cf:
	*(*int32)(unsafe.Add(a, uint32(eh+eg<<2))) = ee
	gf = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = gf + 1
	goto ce
bO:
	a1 = b + 80
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	switch gi + -1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
w:
	goto V
bP:
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eo == 0 {
		goto ci
	}
	bU = en
	ep = eo
cj:
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	eq = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eq {
		goto X
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = er
	if er != 0 {
		goto X
	}
	Fn2144(m, bV)
	a = m.M
X:
	es = ep + -1
	if es != 0 {
		bU = bU + 4
		ep = es
		goto cj
	}
ci:
	Fn12725(m, en)
	a = m.M
	goto T
Y:
	gl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	Fn12725(m, gl)
	a = m.M
	goto w
ch:
	gk = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gk != 0 {
		goto Y
	}
	goto w
cg:
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if gj == 0 {
		goto w
	}
	goto Y
bR:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gt
	goto a
ck:
	Fn9035(m, b+80)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	gs = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gs
	goto a
bS:
	gr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = gr
	hr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(a2))) = 2
	m.G0 = g + 32
	goto ck
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bW
	goto a
az:
	if uint32(f) < 2 {
		goto cl
	}
	if f != 0 {
		goto cm
	}
	h = 20275416
k:
	if h == 0 {
		goto cn
	}
	gF = m.G0
	ez = 16
	a3 = gF - ez
	m.G0 = a3
	gG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+87))))
	if gH&ez != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[5]))
	gK = Fn4103(m, gJ, 16977036, a3)
	a = m.M
	a4 = gI
Z:
	m.G0 = a3 + 16
	if f == 0 {
		goto cp
	}
	base.MemoryCopy(m, a4, U, f)
cp:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+f))) = uint8(gM)
	bW = h
	goto q
aA:
	if U != 0 {
		ev = 0
		gw = Fn3050(m, U, f, 1, ev, ev)
		a = m.M
		am = gw
		goto p
	}
	if f == 0 {
		am = 20275416
		goto p
	}
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gy, 16907861)
	a = m.M
	am = gx
	goto p
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	if -1 < f {
		goto cq
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gO, 16907809)
	a = m.M
	an = gN
x:
	if an != 0 {
		bW = an
		goto q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ew = 1
	if !(-1 < f) {
		gz = 0
		gA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, gA, 16786371)
		a = m.M
		h = gz
		goto k
	}
	if !(uint32(f) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ew))%32)))) {
		gB = Fn4137(m)
		a = m.M
		h = gB
		goto k
	}
	A = Fn2372(m, 20+ew*(f+1))
	a = m.M
	if A == 0 {
		gC = Fn4137(m)
		a = m.M
		h = gC
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20225472
	ex = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < ex {
		goto cr
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ex + 1
cr:
	Fn2197(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = f
	ey = A + 16
	gD = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = gD&-256 | 4 | 64 | 32
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(A+20+f))) = uint8(gE)
	h = A
	goto k
co:
	eA = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if eA&32 == 0 {
		goto cs
	}
	if eA&64 != 0 {
		goto ct
	}
	eB = 28
cu:
	a4 = h + eB
	goto Z
cs:
	gL = *(*int32)(unsafe.Add(a, uint32(h+28)))
	a4 = gL
	goto Z
ct:
	eB = 20
	goto cu
cq:
	if U != 0 {
		eC = 0
		gP = Fn3050(m, U, f, 1, eC, eC)
		a = m.M
		an = gP
		goto x
	}
	if f == 0 {
		an = 20275416
		goto x
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gR, 16907861)
	a = m.M
	an = gQ
	goto x
at:
	bX = q
	goto au
o:
	V = 6
	W = bX
	goto g
av:
	eD = 6
	goto aw
ax:
	eE = ay
	goto ay
an:
	b2 = E
	goto ao
z:
	ao = 6
	ap = b2
	goto i
ap:
	eG = 6
	goto aq
ar:
	eH = aw
	goto as
ah:
	b5 = C
	goto ai
y:
	aq = 6
	ar = b5
	goto h
aj:
	eJ = 6
	goto ak
al:
	eK = at
	goto am
}
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b4, el, b, a1, em, aq, ar, x, as, V, y, en, at, au, z, av int32
	var W, A, eo, X, aw, B, Y, Z, o, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, b5, b6, b7, b8, ez, eA, a2, ax, b9, eB, I, a3, ca int32
	var cb, a4, eC, eD, ay, az, eE, eF, cc, p, cd, ce, cf, cg, ch, a5 int32
	var ci, eG, cj, eH, q, ck, eI, a6, aA, c, cl, J, cm, aa, i, eJ int32
	var d, cn, aB, eK, aC, eL, K, eM, co, a7, cp, cq, aD, cr, C, a8 int32
	var eN, cs, a9, ct, eO, cu, k, cv, ba, bb, cw, bc, bd, aE, be, bf int32
	var cx, eP, eQ, eR, eS, ab, cy, eT, bg, eU, aF, cz, cA, cB, cC, cD int32
	var cE, cF, e, eV, l, bh, L, cG, N, cH, bi, r, cI, bj, eW, eX int32
	var cJ, bk, bl, cK, cL, aG, cM, bm, D, bn, eY, cN, bo, cO, eZ, cP int32
	var n, bp, bq, br, bs, aH, bt, bu, cQ, e0, e1, e2, e3, ac, cR, e4 int32
	var bv, e5, aI, cS, cT, cU, cV, cW, cX, e6, e7, cY, cZ, e8, e9, c0 int32
	var fa, c1, c2, c3, aJ, aK, fb, fc, c4, E, c5, c6, c7, c8, bw, c9 int32
	var fd, da, fe, bx, db, dc, dd, de, aL, aM, aN, aO, aP, df, dg, ad int32
	var ae, af, ag, ah, dh, di, aQ, by, bz, dj, dk, dl, s, t, u, v int32
	var j, ff, dm, dn, do, dp, dq, dr, ds, fg, fh, dt, bA, du, fi, aR int32
	var dv, fj, bB, fk, dw, fl, fm, bC, dx, dy, fn, bD, dz, dA, dB, O int32
	var bE, P, dC, Q, dD, bF, aS, dE, ai, aj, dF, bG, dG, fo, fp, dH int32
	var dI, fq, dJ, dK, fr, dL, aT, dM, fs, bH, ft, fu, fv, dN, bI, dO int32
	var fw, bJ, dP, F, G, H, aU, R, aV, fx, fy, bK, bL, dQ, bM, dR int32
	var dS, dT, dU, dV, bN, dW, bO, dX, dY, dZ, aW, fz, fA, fB, fC, fD int32
	var aX, fE, d0, fF, g, fG, fH, fI, fJ, f, d1, S, fK, fL, d2, fM int32
	var fN, fO, ak, d3, fP, fQ, fR, w, fS, d4, d5, fT, fU, h, fV, d6 int32
	var aY, fW, fX, fY, fZ, f0, d7, d8, f1, aZ, f2, f3, f4, d9, f5, f6 int32
	var f7, al, bP, bQ, bR, f8, bS, f9, bT, ga, bU, gb, ea, eb, T, U int32
	var bV, ec, gc, bW, gd, bX, ge, ed, ee, am, an, bY, ef, gf, bZ, gg int32
	var b0, gh, eg, eh, ao, ap int32
	var b1, gi, gj, gk, gl, gm, gn, gp, gq, ei, ej, gr, gs, gt, gu, b2 int64
	var ek, b3, gv, gw, a0, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK int64
	_, _, _, _, _, _, _ = en, eo, ep, f0, gb, ge, gh
	b4 = 0
	b1 = 0
	el = m.G0
	b = el - 144
	m.G0 = b
	a1 = l2 & 255
	switch a1 + -91 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto X
	case 11:
		goto Y
	case 19:
		goto Z
	case 25:
		goto aa
	case 32:
		goto ab
	default:
	}
	if a1 == 34 {
		goto ac
	}
X:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11298(m, l0, l1+12, l2, em)
	a = m.M
a:
	m.G0 = b + 144
	return
j:
	if uint32(x) < uint32(y) {
		goto ad
	}
	bY = x
ae:
	if uint32(y) <= uint32(x) {
		goto w
	}
	ef = 10
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(as+x))))
	if gf != 117 {
		ao = ef
		ap = x
		goto f
	}
	bZ = aq + 2
	if uint32(y) <= uint32(bZ) {
		goto w
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(as+bZ))))
	if gg != 108 {
		ao = ef
		ap = bZ
		goto f
	}
	if uint32(y) <= uint32(V) {
		ao = 6
		ap = bY
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+V))))
	gh = base.B2i32(b0 == 108)
	if b0 == 108 {
		goto af
	}
	eg = 10
ag:
	if b0 == 108 {
		goto ah
	}
	eh = V
ai:
	ao = eg
	ap = eh
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
k:
	if uint32(z) < uint32(A) {
		goto aj
	}
	bV = z
ak:
	if uint32(A) <= uint32(z) {
		goto x
	}
	ec = 10
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(av+z))))
	if gc != 114 {
		am = ec
		an = z
		goto g
	}
	bW = at + 2
	if uint32(A) <= uint32(bW) {
		goto x
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(av+bW))))
	if gd != 117 {
		am = ec
		an = bW
		goto g
	}
	if uint32(A) <= uint32(W) {
		am = 6
		an = bV
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av+W))))
	ge = base.B2i32(bX == 101)
	if bX == 101 {
		goto al
	}
	ed = 10
am:
	if bX == 101 {
		goto an
	}
	ee = W
ao:
	am = ed
	an = ee
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	goto a
l:
	if uint32(B) < uint32(o) {
		goto ap
	}
	bQ = B
aq:
	if uint32(o) <= uint32(B) {
		goto m
	}
	bR = 10
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+B))))
	if f8 != 97 {
		T = bR
		U = B
		goto e
	}
	bS = X + 2
	if uint32(o) <= uint32(bS) {
		goto m
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bS))))
	if f9 != 108 {
		T = bR
		U = bS
		goto e
	}
	bT = X + 3
	if uint32(o) <= uint32(bT) {
		goto m
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bT))))
	if ga != 115 {
		T = bR
		U = bT
		goto e
	}
	if uint32(o) <= uint32(Z) {
		T = 6
		U = bQ
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Y+Z))))
	gb = base.B2i32(bU == 101)
	if bU == 101 {
		goto ar
	}
	ea = 10
as:
	if bU == 101 {
		goto at
	}
	eb = Z
au:
	T = ea
	U = eb
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
y:
	if d1&1 != 0 {
		goto av
	}
	if -1 < f {
		goto aw
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fL, 16907809)
	a = m.M
	ak = fK
n:
	if ak != 0 {
		bP = ak
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if a3 != 93 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I + 1
	do = 0
	dp = Fn1558(m, do)
	a = m.M
	if dp == do {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
b:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ff == 0 {
		goto A
	}
	if 9 < uint32(j) {
		goto A
	}
	if int32(1)<<(uint(j)%32)&888 != 0 {
		goto h
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
B:
	s = dj
	t = dk
	u = base.I32_wrap_i64(int64(uint64(b3) >> 32))
	v = base.I32_wrap_i64(b3)
	j = dl
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aQ
	dj = aQ
	dk = by
	dl = bz
	b3 = b1
	goto B
C:
	if cm != 125 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J + 1
	goto h
q:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		s = ad
		t = ae
		u = af
		v = ag
		j = ah
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		s = ad
		t = ae
		u = af
		v = ag
		j = ah
		goto b
	}
	Fn2144(m, k)
	a = m.M
	s = ad
	t = ae
	u = af
	v = ag
	j = ah
	goto b
D:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		s = aL
		t = aM
		u = aN
		v = aO
		j = aP
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		s = aL
		t = aM
		u = aN
		v = aO
		j = aP
		goto b
	}
	Fn2144(m, n)
	a = m.M
	s = aL
	t = aM
	u = aN
	v = aO
	j = aP
	goto b
E:
	aL = db
	aM = dc
	aN = dd
	aO = de
	aP = 6
	goto D
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = 0
	c3 = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70])))
	if aK == c3 {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70]))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71]))) = fc + -1
	Fn2197(m, aK)
	a = m.M
	E = aK
aE:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+3836)))
	c7 = c6 + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bw = E + -8
	*(*int32)(unsafe.Add(a, uint32(c8))) = bw
	c9 = E + -4
	fd = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 | fd&3
	*(*int32)(unsafe.Add(a, uint32(E+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(E+8))) = c2
	da = c5 + 3824
	fe = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = fe + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7))) = bw
	bx = E
aF:
	if bx == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	goto a
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(Y+B)))
	if fa != 1702063201 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	c1 = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < c1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = c1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aI:
	cZ = av + z
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+2))))
	if e8|e9<<16 != 6649202 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au
	c0 = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < c0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = c0 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aK:
	cX = as + x
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+2))))
	if e6|e7<<16 != 7105653 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < cY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cY + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ab:
	eD = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	if az == eD {
		goto aM
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32]))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33]))) = eF + -1
	Fn2197(m, az)
	a = m.M
	p = az
aN:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+3836)))
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	a5 = p + -8
	*(*int32)(unsafe.Add(a, uint32(ch))) = a5
	ci = p + -4
	eG = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch | eG&3
	*(*int32)(unsafe.Add(a, uint32(p+28))) = cd
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cd
	cj = ce + 3824
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eH + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg))) = a5
	q = p
aO:
	if q == 0 {
		goto aB
	}
	ck = 4
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = eI + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aA) <= uint32(a6) {
		aQ = a6
		by = a1
		bz = ck
		goto p
	}
	c = l1 + 12
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	J = a6
aP:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+J))))
	aa = cm + -9
	if 25 < uint32(aa) {
		goto C
	}
	if int32(1)<<(uint(aa)%32)&8388627 != 0 {
		goto aQ
	}
	if aa != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J
	i = b + 80
	eJ = m.G0
	d = eJ - 48
	m.G0 = d
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cn, aB, eK, l1, 0)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gj
	aC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eL != 1 {
		goto aR
	}
	gk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = gl
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aC
F:
	m.G0 = d + 48
	cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cr != -1 {
		dj = cq
		dk = aD
		dl = cr
		b3 = ei
		goto B
	}
	if aD == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eN != 0 {
		goto aS
	}
	cs = Fn3049(m, a8, C)
	a = m.M
	if cs != 0 {
		k = cs
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a2 = eA + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ax) <= uint32(a2) {
		a4 = a2
		goto aT
	}
	b9 = b + 132
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = a2
aU:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(eB+I))))
	ca = a3 + -9
	if 23 < uint32(ca) {
		goto z
	}
	if int32(1)<<(uint(ca)%32)&8388627 == 0 {
		goto z
	}
	cb = I + 1
	if ax != cb {
		I = cb
		goto aU
	}
	a4 = ax
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a4
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eC != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ac:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+80, eq, er, es, l1, base.B2i32(et == 2))
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eu != 0 {
		goto aV
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ey
	f = ew
	d1 = ev
	S = ex
	goto y
Y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = X + 5
	B = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = X + 4
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ep = base.B2i32(uint32(o) <= uint32(Z))
	if uint32(o) <= uint32(Z) {
		goto l
	}
	if uint32(B) <= uint32(aw) {
		goto aG
	}
	goto l
aa:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	au = at + 4
	z = at + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = at + 3
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eo = base.B2i32(uint32(A) <= uint32(W))
	if uint32(A) <= uint32(W) {
		goto k
	}
	if uint32(z) <= uint32(au) {
		goto aI
	}
	goto k
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = aq + 4
	x = aq + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = aq + 3
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	en = base.B2i32(uint32(y) <= uint32(V))
	if uint32(y) <= uint32(V) {
		goto j
	}
	if uint32(x) <= uint32(ar) {
		goto aK
	}
	goto j
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == -1 {
		f = b6
		d1 = b5
		S = b7
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8
	goto a
aM:
	cc = Fn4220(m, 20190240)
	a = m.M
	if cc != 0 {
		p = cc
		goto aN
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto aO
aW:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = ba
aX:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bd))))
	be = aE + -9
	if 23 < uint32(be) {
		goto aY
	}
	if int32(1)<<(uint(be)%32)&8388627 != 0 {
		goto aZ
	}
aY:
	bf = b + 80
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cx == 0 {
		goto a0
	}
	eP = cx + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eP)
	Fn11291(m, bf, l1, aE)
	a = m.M
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eR = eQ + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eR)
a1:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy == -1 {
		goto a2
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ad = eT
	ae = ab
	af = base.I32_wrap_i64(int64(uint64(ej) >> 32))
	ag = base.I32_wrap_i64(ej)
	ah = cy
	goto q
a3:
	aQ = aA
	by = aa
	bz = ck
	goto p
aQ:
	cw = J + 1
	if aA != cw {
		J = cw
		goto aP
	}
	goto a3
aR:
	gm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gn
	if uint32(aB) <= uint32(aC) {
		a7 = aC
		goto G
	}
	K = aC
a4:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cn+K))))
	switch eM + -9 {
	case 0, 1, 4, 23:
		goto a5
	default:
	case 49:
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	cp = K
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	goto F
a6:
	gp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = gq
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	cp = a7
	goto a7
a8:
	a7 = aB
	goto G
a5:
	co = K + 1
	if aB != co {
		K = co
		goto a4
	}
	goto a8
a9:
	cv = 6
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ba) < uint32(bb) {
		goto aW
	}
	ad = ba
	ae = aD
	af = aA
	ag = cl
	ah = cv
	goto q
r:
	goto a9
aS:
	if uint32(C) < 2 {
		goto ba
	}
	a9 = Fn3042(m, C, 127)
	a = m.M
	if a9 == 0 {
		goto bb
	}
	ct = Fn3222(m, a9)
	a = m.M
	if C == 0 {
		goto bc
	}
	base.MemoryCopy(m, ct, a8, C)
bc:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(ct+C))) = uint8(eO)
	k = a9
	goto r
bb:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cu = Fn3049(m, a8, C)
	a = m.M
	if cu != 0 {
		k = cu
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	eU = m.G0
	aF = eU - 16
	m.G0 = aF
	cz = Fn1807(m, q, k, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cz
	if cz == -1 {
		goto bd
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto H
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto H
	}
	Fn2144(m, ab)
	a = m.M
H:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto I
	}
	Fn2144(m, k)
	a = m.M
I:
	m.G0 = aF + 16
	cE = bc
	cF = aE
be:
	e = b + 80
	eV = m.G0
	l = eV - 32
	m.G0 = l
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(L) <= uint32(bh) {
		cK = bh
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bh
bf:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+N))))
	switch cH + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cH == 125 {
		goto bj
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = l + 32
	cL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM == -1 {
		goto bk
	}
	s = cL
	t = aG
	u = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	v = base.I32_wrap_i64(b2)
	j = cM
	goto b
bl:
	ad = bb
	ae = be
	af = bc
	ag = aE
	ah = cv
	goto q
aZ:
	bg = bd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg
	if bb != bg {
		bd = bg
		goto aX
	}
	goto bl
a0:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 22
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = eS
	goto a1
bd:
	Fn11345(m, aF+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if cI == 125 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
bn:
	cK = L
	goto J
bg:
	bl = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	if L != bl {
		N = bl
		goto bf
	}
	goto bn
bj:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto c
bi:
	bi = N + 1
	if uint32(L) <= uint32(bi) {
		bk = bi
		goto L
	}
	r = bi
bo:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+r))))
	bj = cI + -9
	if 25 < uint32(bj) {
		goto K
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto bp
	}
	if bj != 25 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	Fn11300(m, l+12, c, l1)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eW != -1 {
		eX = *(*int32)(unsafe.Add(a, uint32(l)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = eX
		gr = *(*int64)(unsafe.Add(a, uint32(l)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = gr
		gs = *(*int64)(unsafe.Add(a, uint32(l)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = gs
		goto c
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	goto c
bq:
	bk = L
	goto L
bp:
	cJ = r + 1
	if uint32(cJ) < uint32(L) {
		r = cJ
		goto bo
	}
	goto bq
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	goto c
bk:
	if aG == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	bm = b + 40
	D = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+12)))
	if eY != 0 {
		goto br
	}
	cN = Fn3049(m, bn, D)
	a = m.M
	if cN != 0 {
		n = cN
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bp) < uint32(bq) {
		goto bt
	}
	db = bp
	dc = aG
	dd = cE
	de = cF
	goto E
s:
	goto bs
br:
	if uint32(D) < 2 {
		goto bu
	}
	bo = Fn3042(m, D, 127)
	a = m.M
	if bo == 0 {
		goto bv
	}
	cO = Fn3222(m, bo)
	a = m.M
	if D == 0 {
		goto bw
	}
	base.MemoryCopy(m, cO, bn, D)
bw:
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cO+D))) = uint8(eZ)
	n = bo
	goto s
bv:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cP = Fn3049(m, bn, D)
	a = m.M
	if cP != 0 {
		n = cP
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = bp
bx:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(br+bs))))
	bt = aH + -9
	if 23 < uint32(bt) {
		goto by
	}
	if int32(1)<<(uint(bt)%32)&8388627 != 0 {
		goto bz
	}
by:
	bu = b + 80
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cQ == 0 {
		goto bA
	}
	e0 = cQ + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e0)
	Fn11291(m, bu, l1, aH)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e2 = e1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e2)
bB:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cR != -1 {
		ek = *(*int64)(unsafe.Add(a, uint32(b)+88))
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aL = e4
		aM = ac
		aN = base.I32_wrap_i64(int64(uint64(ek) >> 32))
		aO = base.I32_wrap_i64(ek)
		aP = cR
		goto D
	}
	e5 = m.G0
	aI = e5 - 16
	m.G0 = aI
	cS = Fn1807(m, q, n, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cS
	if cS == -1 {
		goto bC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto M
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto M
	}
	Fn2144(m, ac)
	a = m.M
M:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto N
	}
	Fn2144(m, n)
	a = m.M
N:
	m.G0 = aI + 16
	cE = br
	cF = aH
	goto be
bD:
	db = bq
	dc = bt
	dd = br
	de = aH
	goto E
bz:
	bv = bs + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	if bq != bv {
		bs = bv
		goto bx
	}
	goto bD
bA:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 22
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = e3
	goto bB
bC:
	Fn11345(m, aI+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bx = c3
	goto aF
aD:
	c4 = Fn4220(m, 20187664)
	a = m.M
	if c4 == 0 {
		goto bE
	}
	E = c4
	goto aE
az:
	aQ = J
	by = aa
	bz = 17
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dr != 0 {
		goto bF
	}
	aU = I
	R = 22
	aV = ax
	a0 = b1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fx == 0 {
		goto O
	}
	if 9 < uint32(R) {
		goto O
	}
	if int32(1)<<(uint(R)%32)&888 != 0 {
		goto bG
	}
O:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fy
	gx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gy
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(bK) {
		goto bH
	}
	if bK == 0 {
		goto P
	}
	bL = b + 4
	dQ = bK
bI:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	dR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dS
	if dS != 0 {
		goto Q
	}
	Fn2144(m, bM)
	a = m.M
Q:
	dT = dQ + -1
	if dT != 0 {
		bL = bL + 4
		dQ = dT
		goto bI
	}
P:
	goto a
ay:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	Fn11309(m, b+40, b+80)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fD == 0 {
		goto bJ
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gH
	aX = b + 124
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d0 = 0
	fF = m.G0
	g = fF - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	fG = Fn8814(m, b+80, g+12)
	a = m.M
	if fG == d0 {
		goto bK
	}
	Fn8600(m, 20089860, 55, g+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ds = -1
	fg = dr + ds
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fg)
	Fn11291(m, b+80, l1, a3)
	a = m.M
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dt = fh + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dt)
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	du = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if du != ds {
		fi = *(*int32)(unsafe.Add(a, uint32(b)+96))
		gv = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aU = fi
		R = du
		aV = bA
		a0 = gv
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aR) < 9 {
		goto bL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dv != aR {
		bB = dv
		goto bM
	}
	Fn11307(m, b)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = fj
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fk+bB<<2))) = bA
bN:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bD) < uint32(dz) {
		goto bO
	}
	F = bD
	G = 3
	H = b4
d:
	aU = F
	R = G
	aV = H&255<<8 | 1
	a0 = b1
	goto t
bL:
	dw = b + 4
	if aR == 8 {
		goto bP
	}
	bC = b + 36
	dx = aR
	dy = dw
bQ:
	*(*int32)(unsafe.Add(a, uint32(dy+dx<<2))) = bA
	fn = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fn + 1
	goto bN
bP:
	Fn11307(m, b)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = dw
	dx = fl
	dy = fm
	goto bQ
bO:
	dA = b + 4
	dB = bD
	O = dz
	bE = dt
	P = b4
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = dB
bS:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+Q))))
	switch dD + -9 {
	case 0, 1, 4, 23:
		goto bT
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bU
	case 35:
		goto bV
	default:
	}
	if dD == 93 {
		goto bW
	}
bU:
	F = Q
	G = 8
	H = P
	goto d
bX:
	F = bJ
	G = 3
	H = aj
	goto d
S:
	if aj != 93 {
		goto bY
	}
	F = ai
	G = 19
	H = P
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + 1
	goto R
bV:
	aS = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS
	dE = 6
	if uint32(O) <= uint32(aS) {
		F = aS
		G = dE
		H = P
		goto d
	}
	ai = aS
bZ:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(dC+ai))))
	dF = aj + -9
	if 23 < uint32(dF) {
		goto S
	}
	if int32(1)<<(uint(dF)%32)&8388627 == 0 {
		goto S
	}
	bG = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bG
	if O != bG {
		ai = bG
		goto bZ
	}
	F = O
	G = dE
	H = P
	goto d
b0:
	F = O
	G = 3
	H = P
	goto d
bT:
	bF = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bF
	if O != bF {
		Q = bF
		goto bS
	}
	goto b0
bY:
	if bE&255 != 0 {
		goto b1
	}
	dJ = ai
	dK = 22
b2:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aU = dJ
	R = dK
	aV = fr
	a0 = gw
	goto t
b3:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aT) < 9 {
		goto b4
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dM != aT {
		bH = dM
		goto b5
	}
	Fn11307(m, b)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = fs
b5:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ft+bH<<2))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH + 1
b6:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bJ) < uint32(dP) {
		dB = bJ
		O = dP
		bE = dH
		P = aj
		goto bR
	}
	goto bX
b1:
	dG = -1
	fo = bE + dG
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fo)
	Fn11291(m, b+80, l1, aj)
	a = m.M
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dH = fp + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dI == dG {
		goto b3
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dJ = fq
	dK = dI
	goto b2
b4:
	if aT != 8 {
		dN = aT
		bI = b + 36
		dO = dA
		goto b7
	}
	Fn11307(m, b)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dN = fu
	bI = dA
	dO = fv
b7:
	*(*int32)(unsafe.Add(a, uint32(dO+dN<<2))) = dL
	fw = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fw + 1
	goto b6
bG:
	aW = b + 80
	fz = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch fz + -1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
u:
	goto R
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dV == 0 {
		goto ca
	}
	bN = dU
	dW = dV
cb:
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dY
	if dY != 0 {
		goto T
	}
	Fn2144(m, bO)
	a = m.M
T:
	dZ = dW + -1
	if dZ != 0 {
		bN = bN + 4
		dW = dZ
		goto cb
	}
ca:
	Fn12725(m, dU)
	a = m.M
	goto P
U:
	fC = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	Fn12725(m, fC)
	a = m.M
	goto u
b9:
	fB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if fB != 0 {
		goto U
	}
	goto u
b8:
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if fA == 0 {
		goto u
	}
	goto U
bJ:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fJ
	goto a
cc:
	Fn9035(m, b+80)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	fI = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fI
	goto a
bK:
	fH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fH
	gI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	m.G0 = g + 32
	goto cc
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bP
	goto a
av:
	if uint32(f) < 2 {
		goto cd
	}
	if f != 0 {
		goto ce
	}
	h = 20275416
i:
	if h == 0 {
		goto cf
	}
	fV = m.G0
	d6 = 16
	aY = fV - d6
	m.G0 = aY
	fW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if fX&d6 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = h
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
	f0 = Fn4103(m, fZ, 16977036, aY)
	a = m.M
	aZ = fY
V:
	m.G0 = aY + 16
	if f == 0 {
		goto ch
	}
	base.MemoryCopy(m, aZ, S, f)
ch:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+f))) = uint8(f2)
	bP = h
	goto o
aw:
	if S != 0 {
		d2 = 0
		fM = Fn3050(m, S, f, 1, d2, d2)
		a = m.M
		ak = fM
		goto n
	}
	if f == 0 {
		ak = 20275416
		goto n
	}
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fO, 16907861)
	a = m.M
	ak = fN
	goto n
cf:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if -1 < f {
		goto ci
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f4, 16907809)
	a = m.M
	al = f3
v:
	if al != 0 {
		bP = al
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	d3 = 1
	if !(-1 < f) {
		fP = 0
		fQ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fQ, 16786371)
		a = m.M
		h = fP
		goto i
	}
	if !(uint32(f) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(d3))%32)))) {
		fR = Fn4137(m)
		a = m.M
		h = fR
		goto i
	}
	w = Fn2372(m, 20+d3*(f+1))
	a = m.M
	if w == 0 {
		fS = Fn4137(m)
		a = m.M
		h = fS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20225472
	d4 = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d4 + 1
cj:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = f
	d5 = w + 16
	fT = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = fT&-256 | 4 | 64 | 32
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+f))) = uint8(fU)
	h = w
	goto i
cg:
	d7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d7&32 == 0 {
		goto ck
	}
	if d7&64 != 0 {
		goto cl
	}
	d8 = 28
cm:
	aZ = h + d8
	goto V
ck:
	f1 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aZ = f1
	goto V
cl:
	d8 = 20
	goto cm
ci:
	if S != 0 {
		d9 = 0
		f5 = Fn3050(m, S, f, 1, d9, d9)
		a = m.M
		al = f5
		goto v
	}
	if f == 0 {
		al = 20275416
		goto v
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f7, 16907861)
	a = m.M
	al = f6
	goto v
ap:
	bQ = o
	goto aq
m:
	T = 6
	U = bQ
	goto e
ar:
	ea = 6
	goto as
at:
	eb = aw
	goto au
aj:
	bV = A
	goto ak
x:
	am = 6
	an = bV
	goto g
al:
	ed = 6
	goto am
an:
	ee = au
	goto ao
ad:
	bY = y
	goto ae
w:
	ao = 6
	ap = bY
	goto f
af:
	eg = 6
	goto ag
ah:
	eh = ar
	goto ai
}
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b4, el, b, a1, em, aq, ar, x, as, V, y, en, at, au, z, av int32
	var W, A, eo, X, aw, B, Y, Z, o, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, b5, b6, b7, b8, ez, eA, a2, ax, b9, eB, I, a3, ca int32
	var cb, a4, eC, eD, ay, az, eE, eF, cc, p, cd, ce, cf, cg, ch, a5 int32
	var ci, eG, cj, eH, q, ck, eI, a6, aA, c, cl, J, cm, aa, i, eJ int32
	var d, cn, aB, eK, aC, eL, K, eM, co, a7, cp, cq, aD, cr, C, a8 int32
	var eN, cs, a9, ct, eO, cu, k, cv, ba, bb, cw, bc, bd, aE, be, bf int32
	var cx, eP, eQ, eR, eS, ab, cy, eT, bg, eU, aF, cz, cA, cB, cC, cD int32
	var cE, cF, e, eV, l, bh, L, cG, N, cH, bi, r, cI, bj, eW, eX int32
	var cJ, bk, bl, cK, cL, aG, cM, bm, D, bn, eY, cN, bo, cO, eZ, cP int32
	var n, bp, bq, br, bs, aH, bt, bu, cQ, e0, e1, e2, e3, ac, cR, e4 int32
	var bv, e5, aI, cS, cT, cU, cV, cW, cX, e6, e7, cY, cZ, e8, e9, c0 int32
	var fa, c1, c2, c3, aJ, aK, fb, fc, c4, E, c5, c6, c7, c8, bw, c9 int32
	var fd, da, fe, bx, db, dc, dd, de, aL, aM, aN, aO, aP, df, dg, ad int32
	var ae, af, ag, ah, dh, di, aQ, by, bz, dj, dk, dl, s, t, u, v int32
	var j, ff, dm, dn, do, dp, dq, dr, ds, fg, fh, dt, bA, du, fi, aR int32
	var dv, fj, bB, fk, dw, fl, fm, bC, dx, dy, fn, bD, dz, dA, dB, O int32
	var bE, P, dC, Q, dD, bF, aS, dE, ai, aj, dF, bG, dG, fo, fp, dH int32
	var dI, fq, dJ, dK, fr, dL, aT, dM, fs, bH, ft, fu, fv, dN, bI, dO int32
	var fw, bJ, dP, F, G, H, aU, R, aV, fx, fy, bK, bL, dQ, bM, dR int32
	var dS, dT, dU, dV, bN, dW, bO, dX, dY, dZ, aW, fz, fA, fB, fC, fD int32
	var aX, fE, d0, fF, g, fG, fH, fI, fJ, f, d1, S, fK, fL, d2, fM int32
	var fN, fO, ak, d3, fP, fQ, fR, w, fS, d4, d5, fT, fU, h, fV, d6 int32
	var aY, fW, fX, fY, fZ, f0, d7, d8, f1, aZ, f2, f3, f4, d9, f5, f6 int32
	var f7, al, bP, bQ, bR, f8, bS, f9, bT, ga, bU, gb, ea, eb, T, U int32
	var bV, ec, gc, bW, gd, bX, ge, ed, ee, am, an, bY, ef, gf, bZ, gg int32
	var b0, gh, eg, eh, ao, ap int32
	var b1, gi, gj, gk, gl, gm, gn, gp, gq, ei, ej, gr, gs, gt, gu, b2 int64
	var ek, b3, gv, gw, a0, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK int64
	_, _, _, _, _, _, _ = en, eo, ep, f0, gb, ge, gh
	b4 = 0
	b1 = 0
	el = m.G0
	b = el - 144
	m.G0 = b
	a1 = l2 & 255
	switch a1 + -91 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto X
	case 11:
		goto Y
	case 19:
		goto Z
	case 25:
		goto aa
	case 32:
		goto ab
	default:
	}
	if a1 == 34 {
		goto ac
	}
X:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11311(m, l0, l1+12, l2, em)
	a = m.M
a:
	m.G0 = b + 144
	return
j:
	if uint32(x) < uint32(y) {
		goto ad
	}
	bY = x
ae:
	if uint32(y) <= uint32(x) {
		goto w
	}
	ef = 10
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(as+x))))
	if gf != 117 {
		ao = ef
		ap = x
		goto f
	}
	bZ = aq + 2
	if uint32(y) <= uint32(bZ) {
		goto w
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(as+bZ))))
	if gg != 108 {
		ao = ef
		ap = bZ
		goto f
	}
	if uint32(y) <= uint32(V) {
		ao = 6
		ap = bY
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+V))))
	gh = base.B2i32(b0 == 108)
	if b0 == 108 {
		goto af
	}
	eg = 10
ag:
	if b0 == 108 {
		goto ah
	}
	eh = V
ai:
	ao = eg
	ap = eh
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
k:
	if uint32(z) < uint32(A) {
		goto aj
	}
	bV = z
ak:
	if uint32(A) <= uint32(z) {
		goto x
	}
	ec = 10
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(av+z))))
	if gc != 114 {
		am = ec
		an = z
		goto g
	}
	bW = at + 2
	if uint32(A) <= uint32(bW) {
		goto x
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(av+bW))))
	if gd != 117 {
		am = ec
		an = bW
		goto g
	}
	if uint32(A) <= uint32(W) {
		am = 6
		an = bV
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av+W))))
	ge = base.B2i32(bX == 101)
	if bX == 101 {
		goto al
	}
	ed = 10
am:
	if bX == 101 {
		goto an
	}
	ee = W
ao:
	am = ed
	an = ee
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	goto a
l:
	if uint32(B) < uint32(o) {
		goto ap
	}
	bQ = B
aq:
	if uint32(o) <= uint32(B) {
		goto m
	}
	bR = 10
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+B))))
	if f8 != 97 {
		T = bR
		U = B
		goto e
	}
	bS = X + 2
	if uint32(o) <= uint32(bS) {
		goto m
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bS))))
	if f9 != 108 {
		T = bR
		U = bS
		goto e
	}
	bT = X + 3
	if uint32(o) <= uint32(bT) {
		goto m
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bT))))
	if ga != 115 {
		T = bR
		U = bT
		goto e
	}
	if uint32(o) <= uint32(Z) {
		T = 6
		U = bQ
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Y+Z))))
	gb = base.B2i32(bU == 101)
	if bU == 101 {
		goto ar
	}
	ea = 10
as:
	if bU == 101 {
		goto at
	}
	eb = Z
au:
	T = ea
	U = eb
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
y:
	if d1&1 != 0 {
		goto av
	}
	if -1 < f {
		goto aw
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fL, 16907809)
	a = m.M
	ak = fK
n:
	if ak != 0 {
		bP = ak
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if a3 != 93 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I + 1
	do = 0
	dp = Fn1558(m, do)
	a = m.M
	if dp == do {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
b:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ff == 0 {
		goto A
	}
	if 9 < uint32(j) {
		goto A
	}
	if int32(1)<<(uint(j)%32)&888 != 0 {
		goto h
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
B:
	s = dj
	t = dk
	u = base.I32_wrap_i64(int64(uint64(b3) >> 32))
	v = base.I32_wrap_i64(b3)
	j = dl
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aQ
	dj = aQ
	dk = by
	dl = bz
	b3 = b1
	goto B
C:
	if cm != 125 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J + 1
	goto h
q:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		s = ad
		t = ae
		u = af
		v = ag
		j = ah
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		s = ad
		t = ae
		u = af
		v = ag
		j = ah
		goto b
	}
	Fn2144(m, k)
	a = m.M
	s = ad
	t = ae
	u = af
	v = ag
	j = ah
	goto b
D:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		s = aL
		t = aM
		u = aN
		v = aO
		j = aP
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		s = aL
		t = aM
		u = aN
		v = aO
		j = aP
		goto b
	}
	Fn2144(m, n)
	a = m.M
	s = aL
	t = aM
	u = aN
	v = aO
	j = aP
	goto b
E:
	aL = db
	aM = dc
	aN = dd
	aO = de
	aP = 6
	goto D
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = 0
	c3 = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70])))
	if aK == c3 {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70]))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71]))) = fc + -1
	Fn2197(m, aK)
	a = m.M
	E = aK
aE:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+3836)))
	c7 = c6 + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bw = E + -8
	*(*int32)(unsafe.Add(a, uint32(c8))) = bw
	c9 = E + -4
	fd = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 | fd&3
	*(*int32)(unsafe.Add(a, uint32(E+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(E+8))) = c2
	da = c5 + 3824
	fe = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = fe + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7))) = bw
	bx = E
aF:
	if bx == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	goto a
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(Y+B)))
	if fa != 1702063201 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	c1 = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < c1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = c1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aI:
	cZ = av + z
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+2))))
	if e8|e9<<16 != 6649202 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au
	c0 = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < c0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = c0 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aK:
	cX = as + x
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+2))))
	if e6|e7<<16 != 7105653 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < cY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cY + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ab:
	eD = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	if az == eD {
		goto aM
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32]))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33]))) = eF + -1
	Fn2197(m, az)
	a = m.M
	p = az
aN:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+3836)))
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	a5 = p + -8
	*(*int32)(unsafe.Add(a, uint32(ch))) = a5
	ci = p + -4
	eG = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch | eG&3
	*(*int32)(unsafe.Add(a, uint32(p+28))) = cd
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cd
	cj = ce + 3824
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eH + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg))) = a5
	q = p
aO:
	if q == 0 {
		goto aB
	}
	ck = 4
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = eI + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aA) <= uint32(a6) {
		aQ = a6
		by = a1
		bz = ck
		goto p
	}
	c = l1 + 12
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	J = a6
aP:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+J))))
	aa = cm + -9
	if 25 < uint32(aa) {
		goto C
	}
	if int32(1)<<(uint(aa)%32)&8388627 != 0 {
		goto aQ
	}
	if aa != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J
	i = b + 80
	eJ = m.G0
	d = eJ - 48
	m.G0 = d
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cn, aB, eK, l1, 0)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gj
	aC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eL != 1 {
		goto aR
	}
	gk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = gl
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aC
F:
	m.G0 = d + 48
	cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cr != -1 {
		dj = cq
		dk = aD
		dl = cr
		b3 = ei
		goto B
	}
	if aD == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eN != 0 {
		goto aS
	}
	cs = Fn3049(m, a8, C)
	a = m.M
	if cs != 0 {
		k = cs
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a2 = eA + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ax) <= uint32(a2) {
		a4 = a2
		goto aT
	}
	b9 = b + 132
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = a2
aU:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(eB+I))))
	ca = a3 + -9
	if 23 < uint32(ca) {
		goto z
	}
	if int32(1)<<(uint(ca)%32)&8388627 == 0 {
		goto z
	}
	cb = I + 1
	if ax != cb {
		I = cb
		goto aU
	}
	a4 = ax
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a4
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eC != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ac:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+80, eq, er, es, l1, base.B2i32(et == 2))
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eu != 0 {
		goto aV
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ey
	f = ew
	d1 = ev
	S = ex
	goto y
Y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = X + 5
	B = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = X + 4
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ep = base.B2i32(uint32(o) <= uint32(Z))
	if uint32(o) <= uint32(Z) {
		goto l
	}
	if uint32(B) <= uint32(aw) {
		goto aG
	}
	goto l
aa:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	au = at + 4
	z = at + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = at + 3
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eo = base.B2i32(uint32(A) <= uint32(W))
	if uint32(A) <= uint32(W) {
		goto k
	}
	if uint32(z) <= uint32(au) {
		goto aI
	}
	goto k
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = aq + 4
	x = aq + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = aq + 3
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	en = base.B2i32(uint32(y) <= uint32(V))
	if uint32(y) <= uint32(V) {
		goto j
	}
	if uint32(x) <= uint32(ar) {
		goto aK
	}
	goto j
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == -1 {
		f = b6
		d1 = b5
		S = b7
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8
	goto a
aM:
	cc = Fn4220(m, 20190240)
	a = m.M
	if cc != 0 {
		p = cc
		goto aN
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto aO
aW:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = ba
aX:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bd))))
	be = aE + -9
	if 23 < uint32(be) {
		goto aY
	}
	if int32(1)<<(uint(be)%32)&8388627 != 0 {
		goto aZ
	}
aY:
	bf = b + 80
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cx == 0 {
		goto a0
	}
	eP = cx + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eP)
	Fn11292(m, bf, l1, aE)
	a = m.M
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eR = eQ + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eR)
a1:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy == -1 {
		goto a2
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ad = eT
	ae = ab
	af = base.I32_wrap_i64(int64(uint64(ej) >> 32))
	ag = base.I32_wrap_i64(ej)
	ah = cy
	goto q
a3:
	aQ = aA
	by = aa
	bz = ck
	goto p
aQ:
	cw = J + 1
	if aA != cw {
		J = cw
		goto aP
	}
	goto a3
aR:
	gm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gn
	if uint32(aB) <= uint32(aC) {
		a7 = aC
		goto G
	}
	K = aC
a4:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cn+K))))
	switch eM + -9 {
	case 0, 1, 4, 23:
		goto a5
	default:
	case 49:
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	cp = K
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	goto F
a6:
	gp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = gq
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	cp = a7
	goto a7
a8:
	a7 = aB
	goto G
a5:
	co = K + 1
	if aB != co {
		K = co
		goto a4
	}
	goto a8
a9:
	cv = 6
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ba) < uint32(bb) {
		goto aW
	}
	ad = ba
	ae = aD
	af = aA
	ag = cl
	ah = cv
	goto q
r:
	goto a9
aS:
	if uint32(C) < 2 {
		goto ba
	}
	a9 = Fn3042(m, C, 127)
	a = m.M
	if a9 == 0 {
		goto bb
	}
	ct = Fn3222(m, a9)
	a = m.M
	if C == 0 {
		goto bc
	}
	base.MemoryCopy(m, ct, a8, C)
bc:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(ct+C))) = uint8(eO)
	k = a9
	goto r
bb:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cu = Fn3049(m, a8, C)
	a = m.M
	if cu != 0 {
		k = cu
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	eU = m.G0
	aF = eU - 16
	m.G0 = aF
	cz = Fn1807(m, q, k, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cz
	if cz == -1 {
		goto bd
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto H
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto H
	}
	Fn2144(m, ab)
	a = m.M
H:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto I
	}
	Fn2144(m, k)
	a = m.M
I:
	m.G0 = aF + 16
	cE = bc
	cF = aE
be:
	e = b + 80
	eV = m.G0
	l = eV - 32
	m.G0 = l
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(L) <= uint32(bh) {
		cK = bh
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bh
bf:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+N))))
	switch cH + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cH == 125 {
		goto bj
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = l + 32
	cL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM == -1 {
		goto bk
	}
	s = cL
	t = aG
	u = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	v = base.I32_wrap_i64(b2)
	j = cM
	goto b
bl:
	ad = bb
	ae = be
	af = bc
	ag = aE
	ah = cv
	goto q
aZ:
	bg = bd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg
	if bb != bg {
		bd = bg
		goto aX
	}
	goto bl
a0:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 22
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = eS
	goto a1
bd:
	Fn11345(m, aF+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if cI == 125 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
bn:
	cK = L
	goto J
bg:
	bl = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	if L != bl {
		N = bl
		goto bf
	}
	goto bn
bj:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto c
bi:
	bi = N + 1
	if uint32(L) <= uint32(bi) {
		bk = bi
		goto L
	}
	r = bi
bo:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+r))))
	bj = cI + -9
	if 25 < uint32(bj) {
		goto K
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto bp
	}
	if bj != 25 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	Fn11300(m, l+12, c, l1)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eW != -1 {
		eX = *(*int32)(unsafe.Add(a, uint32(l)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = eX
		gr = *(*int64)(unsafe.Add(a, uint32(l)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = gr
		gs = *(*int64)(unsafe.Add(a, uint32(l)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = gs
		goto c
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	goto c
bq:
	bk = L
	goto L
bp:
	cJ = r + 1
	if uint32(cJ) < uint32(L) {
		r = cJ
		goto bo
	}
	goto bq
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	goto c
bk:
	if aG == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	bm = b + 40
	D = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+12)))
	if eY != 0 {
		goto br
	}
	cN = Fn3049(m, bn, D)
	a = m.M
	if cN != 0 {
		n = cN
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bp) < uint32(bq) {
		goto bt
	}
	db = bp
	dc = aG
	dd = cE
	de = cF
	goto E
s:
	goto bs
br:
	if uint32(D) < 2 {
		goto bu
	}
	bo = Fn3042(m, D, 127)
	a = m.M
	if bo == 0 {
		goto bv
	}
	cO = Fn3222(m, bo)
	a = m.M
	if D == 0 {
		goto bw
	}
	base.MemoryCopy(m, cO, bn, D)
bw:
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cO+D))) = uint8(eZ)
	n = bo
	goto s
bv:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cP = Fn3049(m, bn, D)
	a = m.M
	if cP != 0 {
		n = cP
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = bp
bx:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(br+bs))))
	bt = aH + -9
	if 23 < uint32(bt) {
		goto by
	}
	if int32(1)<<(uint(bt)%32)&8388627 != 0 {
		goto bz
	}
by:
	bu = b + 80
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cQ == 0 {
		goto bA
	}
	e0 = cQ + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e0)
	Fn11292(m, bu, l1, aH)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e2 = e1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e2)
bB:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cR != -1 {
		ek = *(*int64)(unsafe.Add(a, uint32(b)+88))
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aL = e4
		aM = ac
		aN = base.I32_wrap_i64(int64(uint64(ek) >> 32))
		aO = base.I32_wrap_i64(ek)
		aP = cR
		goto D
	}
	e5 = m.G0
	aI = e5 - 16
	m.G0 = aI
	cS = Fn1807(m, q, n, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cS
	if cS == -1 {
		goto bC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto M
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto M
	}
	Fn2144(m, ac)
	a = m.M
M:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto N
	}
	Fn2144(m, n)
	a = m.M
N:
	m.G0 = aI + 16
	cE = br
	cF = aH
	goto be
bD:
	db = bq
	dc = bt
	dd = br
	de = aH
	goto E
bz:
	bv = bs + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	if bq != bv {
		bs = bv
		goto bx
	}
	goto bD
bA:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 22
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = e3
	goto bB
bC:
	Fn11345(m, aI+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bx = c3
	goto aF
aD:
	c4 = Fn4220(m, 20187664)
	a = m.M
	if c4 == 0 {
		goto bE
	}
	E = c4
	goto aE
az:
	aQ = J
	by = aa
	bz = 17
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dr != 0 {
		goto bF
	}
	aU = I
	R = 22
	aV = ax
	a0 = b1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fx == 0 {
		goto O
	}
	if 9 < uint32(R) {
		goto O
	}
	if int32(1)<<(uint(R)%32)&888 != 0 {
		goto bG
	}
O:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fy
	gx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gy
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(bK) {
		goto bH
	}
	if bK == 0 {
		goto P
	}
	bL = b + 4
	dQ = bK
bI:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	dR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dS
	if dS != 0 {
		goto Q
	}
	Fn2144(m, bM)
	a = m.M
Q:
	dT = dQ + -1
	if dT != 0 {
		bL = bL + 4
		dQ = dT
		goto bI
	}
P:
	goto a
ay:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	Fn11309(m, b+40, b+80)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fD == 0 {
		goto bJ
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gH
	aX = b + 124
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d0 = 0
	fF = m.G0
	g = fF - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	fG = Fn8814(m, b+80, g+12)
	a = m.M
	if fG == d0 {
		goto bK
	}
	Fn8600(m, 20089860, 55, g+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ds = -1
	fg = dr + ds
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fg)
	Fn11292(m, b+80, l1, a3)
	a = m.M
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dt = fh + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dt)
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	du = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if du != ds {
		fi = *(*int32)(unsafe.Add(a, uint32(b)+96))
		gv = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aU = fi
		R = du
		aV = bA
		a0 = gv
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aR) < 9 {
		goto bL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dv != aR {
		bB = dv
		goto bM
	}
	Fn11307(m, b)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = fj
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fk+bB<<2))) = bA
bN:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bD) < uint32(dz) {
		goto bO
	}
	F = bD
	G = 3
	H = b4
d:
	aU = F
	R = G
	aV = H&255<<8 | 1
	a0 = b1
	goto t
bL:
	dw = b + 4
	if aR == 8 {
		goto bP
	}
	bC = b + 36
	dx = aR
	dy = dw
bQ:
	*(*int32)(unsafe.Add(a, uint32(dy+dx<<2))) = bA
	fn = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fn + 1
	goto bN
bP:
	Fn11307(m, b)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = dw
	dx = fl
	dy = fm
	goto bQ
bO:
	dA = b + 4
	dB = bD
	O = dz
	bE = dt
	P = b4
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = dB
bS:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+Q))))
	switch dD + -9 {
	case 0, 1, 4, 23:
		goto bT
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bU
	case 35:
		goto bV
	default:
	}
	if dD == 93 {
		goto bW
	}
bU:
	F = Q
	G = 8
	H = P
	goto d
bX:
	F = bJ
	G = 3
	H = aj
	goto d
S:
	if aj != 93 {
		goto bY
	}
	F = ai
	G = 19
	H = P
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + 1
	goto R
bV:
	aS = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS
	dE = 6
	if uint32(O) <= uint32(aS) {
		F = aS
		G = dE
		H = P
		goto d
	}
	ai = aS
bZ:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(dC+ai))))
	dF = aj + -9
	if 23 < uint32(dF) {
		goto S
	}
	if int32(1)<<(uint(dF)%32)&8388627 == 0 {
		goto S
	}
	bG = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bG
	if O != bG {
		ai = bG
		goto bZ
	}
	F = O
	G = dE
	H = P
	goto d
b0:
	F = O
	G = 3
	H = P
	goto d
bT:
	bF = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bF
	if O != bF {
		Q = bF
		goto bS
	}
	goto b0
bY:
	if bE&255 != 0 {
		goto b1
	}
	dJ = ai
	dK = 22
b2:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aU = dJ
	R = dK
	aV = fr
	a0 = gw
	goto t
b3:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aT) < 9 {
		goto b4
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dM != aT {
		bH = dM
		goto b5
	}
	Fn11307(m, b)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = fs
b5:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ft+bH<<2))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH + 1
b6:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bJ) < uint32(dP) {
		dB = bJ
		O = dP
		bE = dH
		P = aj
		goto bR
	}
	goto bX
b1:
	dG = -1
	fo = bE + dG
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fo)
	Fn11292(m, b+80, l1, aj)
	a = m.M
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dH = fp + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dI == dG {
		goto b3
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dJ = fq
	dK = dI
	goto b2
b4:
	if aT != 8 {
		dN = aT
		bI = b + 36
		dO = dA
		goto b7
	}
	Fn11307(m, b)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dN = fu
	bI = dA
	dO = fv
b7:
	*(*int32)(unsafe.Add(a, uint32(dO+dN<<2))) = dL
	fw = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fw + 1
	goto b6
bG:
	aW = b + 80
	fz = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch fz + -1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
u:
	goto R
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dV == 0 {
		goto ca
	}
	bN = dU
	dW = dV
cb:
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dY
	if dY != 0 {
		goto T
	}
	Fn2144(m, bO)
	a = m.M
T:
	dZ = dW + -1
	if dZ != 0 {
		bN = bN + 4
		dW = dZ
		goto cb
	}
ca:
	Fn12725(m, dU)
	a = m.M
	goto P
U:
	fC = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	Fn12725(m, fC)
	a = m.M
	goto u
b9:
	fB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if fB != 0 {
		goto U
	}
	goto u
b8:
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if fA == 0 {
		goto u
	}
	goto U
bJ:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fJ
	goto a
cc:
	Fn9035(m, b+80)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	fI = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fI
	goto a
bK:
	fH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fH
	gI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	m.G0 = g + 32
	goto cc
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bP
	goto a
av:
	if uint32(f) < 2 {
		goto cd
	}
	if f != 0 {
		goto ce
	}
	h = 20275416
i:
	if h == 0 {
		goto cf
	}
	fV = m.G0
	d6 = 16
	aY = fV - d6
	m.G0 = aY
	fW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if fX&d6 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = h
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
	f0 = Fn4103(m, fZ, 16977036, aY)
	a = m.M
	aZ = fY
V:
	m.G0 = aY + 16
	if f == 0 {
		goto ch
	}
	base.MemoryCopy(m, aZ, S, f)
ch:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+f))) = uint8(f2)
	bP = h
	goto o
aw:
	if S != 0 {
		d2 = 0
		fM = Fn3050(m, S, f, 1, d2, d2)
		a = m.M
		ak = fM
		goto n
	}
	if f == 0 {
		ak = 20275416
		goto n
	}
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fO, 16907861)
	a = m.M
	ak = fN
	goto n
cf:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if -1 < f {
		goto ci
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f4, 16907809)
	a = m.M
	al = f3
v:
	if al != 0 {
		bP = al
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	d3 = 1
	if !(-1 < f) {
		fP = 0
		fQ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fQ, 16786371)
		a = m.M
		h = fP
		goto i
	}
	if !(uint32(f) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(d3))%32)))) {
		fR = Fn4137(m)
		a = m.M
		h = fR
		goto i
	}
	w = Fn2372(m, 20+d3*(f+1))
	a = m.M
	if w == 0 {
		fS = Fn4137(m)
		a = m.M
		h = fS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20225472
	d4 = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d4 + 1
cj:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = f
	d5 = w + 16
	fT = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = fT&-256 | 4 | 64 | 32
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+f))) = uint8(fU)
	h = w
	goto i
cg:
	d7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d7&32 == 0 {
		goto ck
	}
	if d7&64 != 0 {
		goto cl
	}
	d8 = 28
cm:
	aZ = h + d8
	goto V
ck:
	f1 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aZ = f1
	goto V
cl:
	d8 = 20
	goto cm
ci:
	if S != 0 {
		d9 = 0
		f5 = Fn3050(m, S, f, 1, d9, d9)
		a = m.M
		al = f5
		goto v
	}
	if f == 0 {
		al = 20275416
		goto v
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f7, 16907861)
	a = m.M
	al = f6
	goto v
ap:
	bQ = o
	goto aq
m:
	T = 6
	U = bQ
	goto e
ar:
	ea = 6
	goto as
at:
	eb = aw
	goto au
aj:
	bV = A
	goto ak
x:
	am = 6
	an = bV
	goto g
al:
	ed = 6
	goto am
an:
	ee = au
	goto ao
ad:
	bY = y
	goto ae
w:
	ao = 6
	ap = bY
	goto f
af:
	eg = 6
	goto ag
ah:
	eh = ar
	goto ai
}
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b4, el, b, a1, em, aq, ar, x, as, V, y, en, at, au, z, av int32
	var W, A, eo, X, aw, B, Y, Z, o, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, b5, b6, b7, b8, ez, eA, a2, ax, b9, eB, I, a3, ca int32
	var cb, a4, eC, eD, ay, az, eE, eF, cc, p, cd, ce, cf, cg, ch, a5 int32
	var ci, eG, cj, eH, q, ck, eI, a6, aA, c, cl, J, cm, aa, i, eJ int32
	var d, cn, aB, eK, aC, eL, K, eM, co, a7, cp, cq, aD, cr, C, a8 int32
	var eN, cs, a9, ct, eO, cu, k, cv, ba, bb, cw, bc, bd, aE, be, bf int32
	var cx, eP, eQ, eR, eS, ab, cy, eT, bg, eU, aF, cz, cA, cB, cC, cD int32
	var cE, cF, e, eV, l, bh, L, cG, N, cH, bi, r, cI, bj, eW, eX int32
	var cJ, bk, bl, cK, cL, aG, cM, bm, D, bn, eY, cN, bo, cO, eZ, cP int32
	var n, bp, bq, br, bs, aH, bt, bu, cQ, e0, e1, e2, e3, ac, cR, e4 int32
	var bv, e5, aI, cS, cT, cU, cV, cW, cX, e6, e7, cY, cZ, e8, e9, c0 int32
	var fa, c1, c2, c3, aJ, aK, fb, fc, c4, E, c5, c6, c7, c8, bw, c9 int32
	var fd, da, fe, bx, db, dc, dd, de, aL, aM, aN, aO, aP, df, dg, ad int32
	var ae, af, ag, ah, dh, di, aQ, by, bz, dj, dk, dl, s, t, u, v int32
	var j, ff, dm, dn, do, dp, dq, dr, ds, fg, fh, dt, bA, du, fi, aR int32
	var dv, fj, bB, fk, dw, fl, fm, bC, dx, dy, fn, bD, dz, dA, dB, O int32
	var bE, P, dC, Q, dD, bF, aS, dE, ai, aj, dF, bG, dG, fo, fp, dH int32
	var dI, fq, dJ, dK, fr, dL, aT, dM, fs, bH, ft, fu, fv, dN, bI, dO int32
	var fw, bJ, dP, F, G, H, aU, R, aV, fx, fy, bK, bL, dQ, bM, dR int32
	var dS, dT, dU, dV, bN, dW, bO, dX, dY, dZ, aW, fz, fA, fB, fC, fD int32
	var aX, fE, d0, fF, g, fG, fH, fI, fJ, f, d1, S, fK, fL, d2, fM int32
	var fN, fO, ak, d3, fP, fQ, fR, w, fS, d4, d5, fT, fU, h, fV, d6 int32
	var aY, fW, fX, fY, fZ, f0, d7, d8, f1, aZ, f2, f3, f4, d9, f5, f6 int32
	var f7, al, bP, bQ, bR, f8, bS, f9, bT, ga, bU, gb, ea, eb, T, U int32
	var bV, ec, gc, bW, gd, bX, ge, ed, ee, am, an, bY, ef, gf, bZ, gg int32
	var b0, gh, eg, eh, ao, ap int32
	var b1, gi, gj, gk, gl, gm, gn, gp, gq, ei, ej, gr, gs, gt, gu, b2 int64
	var ek, b3, gv, gw, a0, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK int64
	_, _, _, _, _, _, _ = en, eo, ep, f0, gb, ge, gh
	b4 = 0
	b1 = 0
	el = m.G0
	b = el - 144
	m.G0 = b
	a1 = l2 & 255
	switch a1 + -91 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto X
	case 11:
		goto Y
	case 19:
		goto Z
	case 25:
		goto aa
	case 32:
		goto ab
	default:
	}
	if a1 == 34 {
		goto ac
	}
X:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn11313(m, l0, l1+12, l2, em)
	a = m.M
a:
	m.G0 = b + 144
	return
j:
	if uint32(x) < uint32(y) {
		goto ad
	}
	bY = x
ae:
	if uint32(y) <= uint32(x) {
		goto w
	}
	ef = 10
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(as+x))))
	if gf != 117 {
		ao = ef
		ap = x
		goto f
	}
	bZ = aq + 2
	if uint32(y) <= uint32(bZ) {
		goto w
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(as+bZ))))
	if gg != 108 {
		ao = ef
		ap = bZ
		goto f
	}
	if uint32(y) <= uint32(V) {
		ao = 6
		ap = bY
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+V))))
	gh = base.B2i32(b0 == 108)
	if b0 == 108 {
		goto af
	}
	eg = 10
ag:
	if b0 == 108 {
		goto ah
	}
	eh = V
ai:
	ao = eg
	ap = eh
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
k:
	if uint32(z) < uint32(A) {
		goto aj
	}
	bV = z
ak:
	if uint32(A) <= uint32(z) {
		goto x
	}
	ec = 10
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(av+z))))
	if gc != 114 {
		am = ec
		an = z
		goto g
	}
	bW = at + 2
	if uint32(A) <= uint32(bW) {
		goto x
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(av+bW))))
	if gd != 117 {
		am = ec
		an = bW
		goto g
	}
	if uint32(A) <= uint32(W) {
		am = 6
		an = bV
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av+W))))
	ge = base.B2i32(bX == 101)
	if bX == 101 {
		goto al
	}
	ed = 10
am:
	if bX == 101 {
		goto an
	}
	ee = W
ao:
	am = ed
	an = ee
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	goto a
l:
	if uint32(B) < uint32(o) {
		goto ap
	}
	bQ = B
aq:
	if uint32(o) <= uint32(B) {
		goto m
	}
	bR = 10
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+B))))
	if f8 != 97 {
		T = bR
		U = B
		goto e
	}
	bS = X + 2
	if uint32(o) <= uint32(bS) {
		goto m
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bS))))
	if f9 != 108 {
		T = bR
		U = bS
		goto e
	}
	bT = X + 3
	if uint32(o) <= uint32(bT) {
		goto m
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bT))))
	if ga != 115 {
		T = bR
		U = bT
		goto e
	}
	if uint32(o) <= uint32(Z) {
		T = 6
		U = bQ
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Y+Z))))
	gb = base.B2i32(bU == 101)
	if bU == 101 {
		goto ar
	}
	ea = 10
as:
	if bU == 101 {
		goto at
	}
	eb = Z
au:
	T = ea
	U = eb
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
y:
	if d1&1 != 0 {
		goto av
	}
	if -1 < f {
		goto aw
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fL, 16907809)
	a = m.M
	ak = fK
n:
	if ak != 0 {
		bP = ak
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if a3 != 93 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I + 1
	do = 0
	dp = Fn1558(m, do)
	a = m.M
	if dp == do {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto a
b:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ff == 0 {
		goto A
	}
	if 9 < uint32(j) {
		goto A
	}
	if int32(1)<<(uint(j)%32)&888 != 0 {
		goto h
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
B:
	s = dj
	t = dk
	u = base.I32_wrap_i64(int64(uint64(b3) >> 32))
	v = base.I32_wrap_i64(b3)
	j = dl
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aQ
	dj = aQ
	dk = by
	dl = bz
	b3 = b1
	goto B
C:
	if cm != 125 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J + 1
	goto h
q:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		s = ad
		t = ae
		u = af
		v = ag
		j = ah
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		s = ad
		t = ae
		u = af
		v = ag
		j = ah
		goto b
	}
	Fn2144(m, k)
	a = m.M
	s = ad
	t = ae
	u = af
	v = ag
	j = ah
	goto b
D:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		s = aL
		t = aM
		u = aN
		v = aO
		j = aP
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		s = aL
		t = aM
		u = aN
		v = aO
		j = aP
		goto b
	}
	Fn2144(m, n)
	a = m.M
	s = aL
	t = aM
	u = aN
	v = aO
	j = aP
	goto b
E:
	aL = db
	aM = dc
	aN = dd
	aO = de
	aP = 6
	goto D
aA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = 0
	c3 = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70])))
	if aK == c3 {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70]))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71]))) = fc + -1
	Fn2197(m, aK)
	a = m.M
	E = aK
aE:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+3836)))
	c7 = c6 + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bw = E + -8
	*(*int32)(unsafe.Add(a, uint32(c8))) = bw
	c9 = E + -4
	fd = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 | fd&3
	*(*int32)(unsafe.Add(a, uint32(E+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(E+8))) = c2
	da = c5 + 3824
	fe = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = fe + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7))) = bw
	bx = E
aF:
	if bx == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	goto a
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(Y+B)))
	if fa != 1702063201 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	c1 = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < c1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = c1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150632
	goto a
aI:
	cZ = av + z
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+2))))
	if e8|e9<<16 != 6649202 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au
	c0 = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < c0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = c0 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20150616
	goto a
aK:
	cX = as + x
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+2))))
	if e6|e7<<16 != 7105653 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < cY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cY + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto a
ab:
	eD = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	if az == eD {
		goto aM
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32]))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33]))) = eF + -1
	Fn2197(m, az)
	a = m.M
	p = az
aN:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+3836)))
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	a5 = p + -8
	*(*int32)(unsafe.Add(a, uint32(ch))) = a5
	ci = p + -4
	eG = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch | eG&3
	*(*int32)(unsafe.Add(a, uint32(p+28))) = cd
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cd
	cj = ce + 3824
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eH + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg))) = a5
	q = p
aO:
	if q == 0 {
		goto aB
	}
	ck = 4
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = eI + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aA) <= uint32(a6) {
		aQ = a6
		by = a1
		bz = ck
		goto p
	}
	c = l1 + 12
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	J = a6
aP:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+J))))
	aa = cm + -9
	if 25 < uint32(aa) {
		goto C
	}
	if int32(1)<<(uint(aa)%32)&8388627 != 0 {
		goto aQ
	}
	if aa != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J
	i = b + 80
	eJ = m.G0
	d = eJ - 48
	m.G0 = d
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11299(m, d+24, cn, aB, eK, l1, 0)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gj
	aC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eL != 1 {
		goto aR
	}
	gk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = gl
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aC
F:
	m.G0 = d + 48
	cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cr != -1 {
		dj = cq
		dk = aD
		dl = cr
		b3 = ei
		goto B
	}
	if aD == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eN != 0 {
		goto aS
	}
	cs = Fn3049(m, a8, C)
	a = m.M
	if cs != 0 {
		k = cs
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a2 = eA + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ax) <= uint32(a2) {
		a4 = a2
		goto aT
	}
	b9 = b + 132
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = a2
aU:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(eB+I))))
	ca = a3 + -9
	if 23 < uint32(ca) {
		goto z
	}
	if int32(1)<<(uint(ca)%32)&8388627 == 0 {
		goto z
	}
	cb = I + 1
	if ax != cb {
		I = cb
		goto aU
	}
	a4 = ax
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a4
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eC != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
ac:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn11299(m, b+80, eq, er, es, l1, base.B2i32(et == 2))
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eu != 0 {
		goto aV
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ey
	f = ew
	d1 = ev
	S = ex
	goto y
Y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = X + 5
	B = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = X + 4
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ep = base.B2i32(uint32(o) <= uint32(Z))
	if uint32(o) <= uint32(Z) {
		goto l
	}
	if uint32(B) <= uint32(aw) {
		goto aG
	}
	goto l
aa:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	au = at + 4
	z = at + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = at + 3
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eo = base.B2i32(uint32(A) <= uint32(W))
	if uint32(A) <= uint32(W) {
		goto k
	}
	if uint32(z) <= uint32(au) {
		goto aI
	}
	goto k
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = aq + 4
	x = aq + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = aq + 3
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	en = base.B2i32(uint32(y) <= uint32(V))
	if uint32(y) <= uint32(V) {
		goto j
	}
	if uint32(x) <= uint32(ar) {
		goto aK
	}
	goto j
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == -1 {
		f = b6
		d1 = b5
		S = b7
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8
	goto a
aM:
	cc = Fn4220(m, 20190240)
	a = m.M
	if cc != 0 {
		p = cc
		goto aN
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto aO
aW:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = ba
aX:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bd))))
	be = aE + -9
	if 23 < uint32(be) {
		goto aY
	}
	if int32(1)<<(uint(be)%32)&8388627 != 0 {
		goto aZ
	}
aY:
	bf = b + 80
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cx == 0 {
		goto a0
	}
	eP = cx + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eP)
	Fn11293(m, bf, l1, aE)
	a = m.M
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eR = eQ + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eR)
a1:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy == -1 {
		goto a2
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ad = eT
	ae = ab
	af = base.I32_wrap_i64(int64(uint64(ej) >> 32))
	ag = base.I32_wrap_i64(ej)
	ah = cy
	goto q
a3:
	aQ = aA
	by = aa
	bz = ck
	goto p
aQ:
	cw = J + 1
	if aA != cw {
		J = cw
		goto aP
	}
	goto a3
aR:
	gm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gn
	if uint32(aB) <= uint32(aC) {
		a7 = aC
		goto G
	}
	K = aC
a4:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cn+K))))
	switch eM + -9 {
	case 0, 1, 4, 23:
		goto a5
	default:
	case 49:
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	cp = K
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	goto F
a6:
	gp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = gq
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	cp = a7
	goto a7
a8:
	a7 = aB
	goto G
a5:
	co = K + 1
	if aB != co {
		K = co
		goto a4
	}
	goto a8
a9:
	cv = 6
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ba) < uint32(bb) {
		goto aW
	}
	ad = ba
	ae = aD
	af = aA
	ag = cl
	ah = cv
	goto q
r:
	goto a9
aS:
	if uint32(C) < 2 {
		goto ba
	}
	a9 = Fn3042(m, C, 127)
	a = m.M
	if a9 == 0 {
		goto bb
	}
	ct = Fn3222(m, a9)
	a = m.M
	if C == 0 {
		goto bc
	}
	base.MemoryCopy(m, ct, a8, C)
bc:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(ct+C))) = uint8(eO)
	k = a9
	goto r
bb:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cu = Fn3049(m, a8, C)
	a = m.M
	if cu != 0 {
		k = cu
		goto r
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	eU = m.G0
	aF = eU - 16
	m.G0 = aF
	cz = Fn1807(m, q, k, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cz
	if cz == -1 {
		goto bd
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto H
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto H
	}
	Fn2144(m, ab)
	a = m.M
H:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto I
	}
	Fn2144(m, k)
	a = m.M
I:
	m.G0 = aF + 16
	cE = bc
	cF = aE
be:
	e = b + 80
	eV = m.G0
	l = eV - 32
	m.G0 = l
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(L) <= uint32(bh) {
		cK = bh
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bh
bf:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+N))))
	switch cH + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cH == 125 {
		goto bj
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = l + 32
	cL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM == -1 {
		goto bk
	}
	s = cL
	t = aG
	u = base.I32_wrap_i64(int64(uint64(b2) >> 32))
	v = base.I32_wrap_i64(b2)
	j = cM
	goto b
bl:
	ad = bb
	ae = be
	af = bc
	ag = aE
	ah = cv
	goto q
aZ:
	bg = bd + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg
	if bb != bg {
		bd = bg
		goto aX
	}
	goto bl
a0:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 22
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = eS
	goto a1
bd:
	Fn11345(m, aF+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if cI == 125 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
bn:
	cK = L
	goto J
bg:
	bl = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	if L != bl {
		N = bl
		goto bf
	}
	goto bn
bj:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	goto c
bi:
	bi = N + 1
	if uint32(L) <= uint32(bi) {
		bk = bi
		goto L
	}
	r = bi
bo:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+r))))
	bj = cI + -9
	if 25 < uint32(bj) {
		goto K
	}
	if int32(1)<<(uint(bj)%32)&8388627 != 0 {
		goto bp
	}
	if bj != 25 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	Fn11300(m, l+12, c, l1)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if eW != -1 {
		eX = *(*int32)(unsafe.Add(a, uint32(l)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = eX
		gr = *(*int64)(unsafe.Add(a, uint32(l)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = gr
		gs = *(*int64)(unsafe.Add(a, uint32(l)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = gs
		goto c
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	goto c
bq:
	bk = L
	goto L
bp:
	cJ = r + 1
	if uint32(cJ) < uint32(L) {
		r = cJ
		goto bo
	}
	goto bq
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	goto c
bk:
	if aG == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	bm = b + 40
	D = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+12)))
	if eY != 0 {
		goto br
	}
	cN = Fn3049(m, bn, D)
	a = m.M
	if cN != 0 {
		n = cN
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bp) < uint32(bq) {
		goto bt
	}
	db = bp
	dc = aG
	dd = cE
	de = cF
	goto E
s:
	goto bs
br:
	if uint32(D) < 2 {
		goto bu
	}
	bo = Fn3042(m, D, 127)
	a = m.M
	if bo == 0 {
		goto bv
	}
	cO = Fn3222(m, bo)
	a = m.M
	if D == 0 {
		goto bw
	}
	base.MemoryCopy(m, cO, bn, D)
bw:
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cO+D))) = uint8(eZ)
	n = bo
	goto s
bv:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cP = Fn3049(m, bn, D)
	a = m.M
	if cP != 0 {
		n = cP
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = bp
bx:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(br+bs))))
	bt = aH + -9
	if 23 < uint32(bt) {
		goto by
	}
	if int32(1)<<(uint(bt)%32)&8388627 != 0 {
		goto bz
	}
by:
	bu = b + 80
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cQ == 0 {
		goto bA
	}
	e0 = cQ + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e0)
	Fn11293(m, bu, l1, aH)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e2 = e1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e2)
bB:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cR != -1 {
		ek = *(*int64)(unsafe.Add(a, uint32(b)+88))
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aL = e4
		aM = ac
		aN = base.I32_wrap_i64(int64(uint64(ek) >> 32))
		aO = base.I32_wrap_i64(ek)
		aP = cR
		goto D
	}
	e5 = m.G0
	aI = e5 - 16
	m.G0 = aI
	cS = Fn1807(m, q, n, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cS
	if cS == -1 {
		goto bC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto M
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto M
	}
	Fn2144(m, ac)
	a = m.M
M:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto N
	}
	Fn2144(m, n)
	a = m.M
N:
	m.G0 = aI + 16
	cE = br
	cF = aH
	goto be
bD:
	db = bq
	dc = bt
	dd = br
	de = aH
	goto E
bz:
	bv = bs + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv
	if bq != bv {
		bs = bv
		goto bx
	}
	goto bD
bA:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 22
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = e3
	goto bB
bC:
	Fn11345(m, aI+12, 20087304, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bx = c3
	goto aF
aD:
	c4 = Fn4220(m, 20187664)
	a = m.M
	if c4 == 0 {
		goto bE
	}
	E = c4
	goto aE
az:
	aQ = J
	by = aa
	bz = 17
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dr != 0 {
		goto bF
	}
	aU = I
	R = 22
	aV = ax
	a0 = b1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fx == 0 {
		goto O
	}
	if 9 < uint32(R) {
		goto O
	}
	if int32(1)<<(uint(R)%32)&888 != 0 {
		goto bG
	}
O:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fy
	gx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gy
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(bK) {
		goto bH
	}
	if bK == 0 {
		goto P
	}
	bL = b + 4
	dQ = bK
bI:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	dR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dS
	if dS != 0 {
		goto Q
	}
	Fn2144(m, bM)
	a = m.M
Q:
	dT = dQ + -1
	if dT != 0 {
		bL = bL + 4
		dQ = dT
		goto bI
	}
P:
	goto a
ay:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	Fn11309(m, b+40, b+80)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fD == 0 {
		goto bJ
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gH
	aX = b + 124
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d0 = 0
	fF = m.G0
	g = fF - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g
	fG = Fn8814(m, b+80, g+12)
	a = m.M
	if fG == d0 {
		goto bK
	}
	Fn8600(m, 20089860, 55, g+31, 19761144, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ds = -1
	fg = dr + ds
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fg)
	Fn11293(m, b+80, l1, a3)
	a = m.M
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dt = fh + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dt)
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	du = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if du != ds {
		fi = *(*int32)(unsafe.Add(a, uint32(b)+96))
		gv = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aU = fi
		R = du
		aV = bA
		a0 = gv
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aR) < 9 {
		goto bL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dv != aR {
		bB = dv
		goto bM
	}
	Fn11307(m, b)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = fj
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fk+bB<<2))) = bA
bN:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bD) < uint32(dz) {
		goto bO
	}
	F = bD
	G = 3
	H = b4
d:
	aU = F
	R = G
	aV = H&255<<8 | 1
	a0 = b1
	goto t
bL:
	dw = b + 4
	if aR == 8 {
		goto bP
	}
	bC = b + 36
	dx = aR
	dy = dw
bQ:
	*(*int32)(unsafe.Add(a, uint32(dy+dx<<2))) = bA
	fn = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fn + 1
	goto bN
bP:
	Fn11307(m, b)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = dw
	dx = fl
	dy = fm
	goto bQ
bO:
	dA = b + 4
	dB = bD
	O = dz
	bE = dt
	P = b4
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = dB
bS:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+Q))))
	switch dD + -9 {
	case 0, 1, 4, 23:
		goto bT
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bU
	case 35:
		goto bV
	default:
	}
	if dD == 93 {
		goto bW
	}
bU:
	F = Q
	G = 8
	H = P
	goto d
bX:
	F = bJ
	G = 3
	H = aj
	goto d
S:
	if aj != 93 {
		goto bY
	}
	F = ai
	G = 19
	H = P
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + 1
	goto R
bV:
	aS = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS
	dE = 6
	if uint32(O) <= uint32(aS) {
		F = aS
		G = dE
		H = P
		goto d
	}
	ai = aS
bZ:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(dC+ai))))
	dF = aj + -9
	if 23 < uint32(dF) {
		goto S
	}
	if int32(1)<<(uint(dF)%32)&8388627 == 0 {
		goto S
	}
	bG = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bG
	if O != bG {
		ai = bG
		goto bZ
	}
	F = O
	G = dE
	H = P
	goto d
b0:
	F = O
	G = 3
	H = P
	goto d
bT:
	bF = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bF
	if O != bF {
		Q = bF
		goto bS
	}
	goto b0
bY:
	if bE&255 != 0 {
		goto b1
	}
	dJ = ai
	dK = 22
b2:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aU = dJ
	R = dK
	aV = fr
	a0 = gw
	goto t
b3:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aT) < 9 {
		goto b4
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dM != aT {
		bH = dM
		goto b5
	}
	Fn11307(m, b)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = fs
b5:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ft+bH<<2))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH + 1
b6:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bJ) < uint32(dP) {
		dB = bJ
		O = dP
		bE = dH
		P = aj
		goto bR
	}
	goto bX
b1:
	dG = -1
	fo = bE + dG
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fo)
	Fn11293(m, b+80, l1, aj)
	a = m.M
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dH = fp + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dI == dG {
		goto b3
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dJ = fq
	dK = dI
	goto b2
b4:
	if aT != 8 {
		dN = aT
		bI = b + 36
		dO = dA
		goto b7
	}
	Fn11307(m, b)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dN = fu
	bI = dA
	dO = fv
b7:
	*(*int32)(unsafe.Add(a, uint32(dO+dN<<2))) = dL
	fw = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fw + 1
	goto b6
bG:
	aW = b + 80
	fz = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch fz + -1 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
u:
	goto R
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dV == 0 {
		goto ca
	}
	bN = dU
	dW = dV
cb:
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dY
	if dY != 0 {
		goto T
	}
	Fn2144(m, bO)
	a = m.M
T:
	dZ = dW + -1
	if dZ != 0 {
		bN = bN + 4
		dW = dZ
		goto cb
	}
ca:
	Fn12725(m, dU)
	a = m.M
	goto P
U:
	fC = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	Fn12725(m, fC)
	a = m.M
	goto u
b9:
	fB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if fB != 0 {
		goto U
	}
	goto u
b8:
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if fA == 0 {
		goto u
	}
	goto U
bJ:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fJ
	goto a
cc:
	Fn9035(m, b+80)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	fI = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fI
	goto a
bK:
	fH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fH
	gI = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	m.G0 = g + 32
	goto cc
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bP
	goto a
av:
	if uint32(f) < 2 {
		goto cd
	}
	if f != 0 {
		goto ce
	}
	h = 20275416
i:
	if h == 0 {
		goto cf
	}
	fV = m.G0
	d6 = 16
	aY = fV - d6
	m.G0 = aY
	fW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if fX&d6 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = h
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
	f0 = Fn4103(m, fZ, 16977036, aY)
	a = m.M
	aZ = fY
V:
	m.G0 = aY + 16
	if f == 0 {
		goto ch
	}
	base.MemoryCopy(m, aZ, S, f)
ch:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+f))) = uint8(f2)
	bP = h
	goto o
aw:
	if S != 0 {
		d2 = 0
		fM = Fn3050(m, S, f, 1, d2, d2)
		a = m.M
		ak = fM
		goto n
	}
	if f == 0 {
		ak = 20275416
		goto n
	}
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fO, 16907861)
	a = m.M
	ak = fN
	goto n
cf:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if -1 < f {
		goto ci
	}
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f4, 16907809)
	a = m.M
	al = f3
v:
	if al != 0 {
		bP = al
		goto o
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	d3 = 1
	if !(-1 < f) {
		fP = 0
		fQ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fQ, 16786371)
		a = m.M
		h = fP
		goto i
	}
	if !(uint32(f) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(d3))%32)))) {
		fR = Fn4137(m)
		a = m.M
		h = fR
		goto i
	}
	w = Fn2372(m, 20+d3*(f+1))
	a = m.M
	if w == 0 {
		fS = Fn4137(m)
		a = m.M
		h = fS
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20225472
	d4 = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d4 + 1
cj:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = f
	d5 = w + 16
	fT = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = fT&-256 | 4 | 64 | 32
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(w+20+f))) = uint8(fU)
	h = w
	goto i
cg:
	d7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d7&32 == 0 {
		goto ck
	}
	if d7&64 != 0 {
		goto cl
	}
	d8 = 28
cm:
	aZ = h + d8
	goto V
ck:
	f1 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aZ = f1
	goto V
cl:
	d8 = 20
	goto cm
ci:
	if S != 0 {
		d9 = 0
		f5 = Fn3050(m, S, f, 1, d9, d9)
		a = m.M
		al = f5
		goto v
	}
	if f == 0 {
		al = 20275416
		goto v
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, f7, 16907861)
	a = m.M
	al = f6
	goto v
ap:
	bQ = o
	goto aq
m:
	T = 6
	U = bQ
	goto e
ar:
	ea = 6
	goto as
at:
	eb = aw
	goto au
aj:
	bV = A
	goto ak
x:
	am = 6
	an = bV
	goto g
al:
	ed = 6
	goto am
an:
	ee = au
	goto ao
ad:
	bY = y
	goto ae
w:
	ao = 6
	ap = bY
	goto f
af:
	eg = 6
	goto ag
ah:
	eh = ar
	goto ai
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11279(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11280(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11281(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11285(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11286(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11287(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11291(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11292(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn11293(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn11948(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l1 == 0)
}
