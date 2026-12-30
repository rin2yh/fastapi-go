//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p19"
	"unsafe"
)

func Fn206(m *base.Module, l0 int32) int32 {
	a := m.M
	var d1, c, av, aw, o, w, ax, ay, d2, az, aA, aB, aC, d3, d4, d5 int32
	var E, F, G, d6, p, x, aD, aE, d7, aF, aG, aH, aI, d8, d9, aJ int32
	var f, ea, eb, ec, H, ed, aK, ee, aL, g, aM, aN, ef, eg, eh, I int32
	var ei, aO, ej, aP, aQ, aR, ek, el, aS, aT, em, aU, en, J, aV, aW int32
	var aX, aY, eo, aZ, ep, a0, eq, a1, er, a2, a3, es, et, eu, a4, a5 int32
	var a6, ev, a7, K, a8, ew, ex, a9, ey, ez, eA, L, eB, ba, eC, bb int32
	var h, bc, eD, eE, bd, be, eF, bf, eG, N, bg, bh, bi, bj, eH, bk int32
	var eI, bl, eJ, bm, bn, eK, bo, bp, eL, eM, eN, bq, br, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, bs, eZ, e0, e1, bt, bu, e2, e3 int32
	var bv, e4, bw, bx, by, O, e5, e6, e7, bz, i, bA, e8, bB, bC, e9 int32
	var fa, bD, fb, bE, P, bF, fc, fd, fe, Q, ff, fg, fh, bG, fi, fj int32
	var fk, R, fl, fm, b, bH, fn, bI, fo, fp, bJ, bK, fq, bL, fr, S int32
	var bM, bN, bO, bP, fs, bQ, ft, bR, fu, bS, fv, fw, bT, fx, fy, fz int32
	var T, fA, bU, fB, bV, y, fC, bW, bX, fD, fE, fF, U, fG, fH, fI int32
	var fJ, bY, bZ, fK, fL, fM, V, fN, b0, fO, b1, z, b2, fP, fQ, b3 int32
	var b4, fR, b5, fS, W, b6, b7, b8, b9, fT, ca, fU, cb, fV, cc, cd int32
	var fW, ce, cf, fX, fY, fZ, cg, ch, f0, f1, f2, ci, f3, f4, f5, cj int32
	var f6, f7, f8, X, f9, ck, ga, cl, cm, cn, co, gb, gc, gd, cp, cq int32
	var cr, ge, cs, Y, ct, gf, gg, cu, gh, gi, gj, Z, gk, cv, gl, cw int32
	var j, cx, gm, gn, cy, cz, gp, cA, gq, aa, cB, cC, cD, cE, gr, cF int32
	var gs, cG, gt, cH, gu, gv, cI, gw, gx, gy, ab, gz, cJ, gA, cK, cL int32
	var cM, gB, gC, gD, ac, gE, cN, gF, cO, k, cP, gG, gH, cQ, cR, gI int32
	var cS, gJ, ad, cT, cU, cV, cW, gK, cX, gL, cY, gM, cZ, c0, gN, c1 int32
	var gO, c2, gP, ae, q, A, c3, c4, gQ, c5, c6, c7, c8, gR, gS, c9 int32
	var d, da, db, gT, gU, gV, dc, dd, af, gW, gX, gY, gZ, g0, ag, g1 int32
	var g2, g3, g4, l, de, g5, df, dg, g6, dh, di, g7, g8, dj, g9, dk int32
	var dl, dm, dn, ha, hb, ah, hc, hd, he, do, dp, hf, hg, ai, hh, hi int32
	var e, dq, hj, dr, hk, ds, dt, hl, du, hm, hn, ho, hp, hq, dv, aj int32
	var hr, dw, dx, dy, dz, hs, B, ht, hu, dA, ak, hv, dB, hw, hx, r int32
	var dC, al, am, dD, hy, C, hz, hA, hB, dE, dF, hC, hD, an, dG, hE int32
	var dH, hF, dI, hG, hH, dJ, dK, dL, hI, s, hJ, hK, hL, hM, t, hN int32
	var dM, hO, dN, hP, dO, hQ, hR, ao, ap, hS, dP, hT, dQ, hU, dR, D int32
	var aq, hV, dS, hW, dT, hX, dU, hY, dV, u, ar, hZ, dW, h0, dX, h1 int32
	var dY, h2, v, h3, n, h4, dZ, d0, as, at, au int32
	_, _, _, _, _, _, _, _ = eo, eH, fs, fT, gr, gK, hv, hC
	d1 = m.G0
	c = d1 - 16
	m.G0 = c
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto X
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d4 == 0 {
		goto Y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	as = d5
C:
	at = 0
	au = as
D:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = au + -1
	m.G0 = c + 16
	return at
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d3, 16891482)
	a = m.M
	goto B
X:
	w = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(w) {
		aC = 0
		goto Z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if d2 != 0 {
		aA = 1
		aB = ax
		goto aa
	}
	Fn4007(m, o)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aA = base.B2i32(uint32(w) <= uint32(az+ay))
	aB = az
aa:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(w))
Z:
	m.G0 = w
	if aC == 0 {
		goto B
	}
	goto A
Y:
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if d6 == 0 {
		ae = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto F
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p != 0 {
		goto ab
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	as = d0
	goto C
h:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	dZ = h4 + -1
	if n != 0 {
		at = n
		au = dZ
		goto D
	}
	d0 = dZ
	goto G
i:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	at = v
	au = h3 + -1
	goto D
a:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d0 = h2 + -1
	goto G
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	hY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hY != 0 {
		goto a
	}
	dV = Fn391(m, l0)
	a = m.M
	if dV == 0 {
		goto a
	}
	u = 0
	ar = Fn122(m, l0, u, u, u, u, dV)
	a = m.M
	if ar == u {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hZ == 0 {
		v = ar
		goto i
	}
ad:
	dW = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[1]))
	dX = *(*int32)(unsafe.Add(a, uint32(h0+88)))
	if dX == dW {
		dY = dW
		goto ae
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	dY = h1
ae:
	if dY == 0 {
		n = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
af:
	D = 0
	aq = Fn122(m, l0, D, D, D, du, hm)
	a = m.M
	if aq == D {
		goto ag
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hV == 0 {
		v = aq
		goto i
	}
ag:
	dS = 0
	hW = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = *(*int32)(unsafe.Add(a, uint32(hW+88)))
	if dT == dS {
		dU = dS
		goto ah
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	dU = hX
ah:
	if dU == 0 {
		n = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ai:
	hQ = Fn391(m, l0)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hR == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto a
ak:
	hG = Fn391(m, l0)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hH == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto a
am:
	hp = Fn391(m, l0)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hq == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto a
H:
	ho = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	as = ho
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	if ae == 4000 {
		goto I
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto ao
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d9 != 0 {
		goto b
	}
	aJ = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ea = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != ea {
		H = f
		goto ap
	}
	eb = Fn64(m, l0)
	a = m.M
	if eb < 0 {
		goto aq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = ec
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(ed+H<<2)))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ee != 17 {
		aL = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aL = aK
ar:
	g = aL
as:
	if g == 0 {
		goto K
	}
	aM = 12
	aN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ef = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	if aN != ef {
		I = aN
		goto at
	}
	eg = Fn64(m, l0)
	a = m.M
	if eg < 0 {
		goto au
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = eh
at:
	ei = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(ei+I<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ej != aM {
		aP = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	aP = aO
av:
	aQ = aP
aw:
	if aQ == 0 {
		goto K
	}
	aR = 0
	ek = *(*int32)(unsafe.Add(a, _consts[2]))
	el = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aS = 16
	aT = *(*int32)(unsafe.Add(a, uint32(g+aS)))
	em = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(g+24)))
	en = m.G0
	J = en - aS
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aR
	aV = -5
	if aT == aV {
		goto ax
	}
	aW = aT + 1
ay:
	aX = -5
	if aU == aX {
		goto az
	}
	aY = aU + 1
aA:
	eo = Fn89(m, l0, ek, el, aW, em, aY, 16984825, aR)
	a = m.M
	m.G0 = J + 16
	aZ = 0
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*int32)(unsafe.Add(a, uint32(ep+88)))
	if a0 == aZ {
		a1 = aZ
		goto aB
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = eq
aB:
	if a1 != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	c1 = l0 + 88
	gO = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	gP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gP != 0 {
		goto H
	}
	ae = c2
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d8, 16891482)
	a = m.M
	goto J
ab:
	x = m.G0
	aD = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aE = 8192
	if uint32(aD+aE) < uint32(x) {
		aI = 0
		goto aC
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if d7 != 0 {
		aG = 1
		aH = aD
		goto aD
	}
	Fn4007(m, p)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aG = base.B2i32(uint32(x) <= uint32(aF+aE))
	aH = aF
aD:
	aI = aG & base.B2i32(uint32(aH+-16384) <= uint32(x))
aC:
	m.G0 = x
	if aI == 0 {
		goto J
	}
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
	c0 = l0 + 88
	gN = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gN + -1
	goto H
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	er = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if er != 0 {
		goto b
	}
	a2 = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + 1
	if a3 == 4000 {
		goto aE
	}
	es = Fn5331(m)
	a = m.M
	et = Fn4006(m, es, 1)
	a = m.M
	if et == 0 {
		goto aF
	}
aE:
	Fn95(m, l0)
	a = m.M
aF:
	eu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eu != 0 {
		goto L
	}
	a4 = l0 + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn381(m, l0)
	a = m.M
	if a6 != 0 {
		K = a6
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	ev = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ev != 0 {
		goto L
	}
	a7 = Fn389(m, l0)
	a = m.M
	if a7 != 0 {
		K = a7
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a5
L:
	K = 0
M:
	a8 = l0 + 88
	ew = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ew + -1
	if K == 0 {
		goto r
	}
	ex = Fn380(m, l0)
	a = m.M
	if ex == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a9 != ey {
		L = a9
		goto aG
	}
	ez = Fn64(m, l0)
	a = m.M
	if ez < 0 {
		goto aH
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = eA
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(eB+L<<2)))
	eC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eC != 17 {
		bb = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	bb = ba
aI:
	h = bb
aJ:
	if h == 0 {
		goto r
	}
	bc = 0
	eD = *(*int32)(unsafe.Add(a, _consts[2]))
	eE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bd = 16
	be = *(*int32)(unsafe.Add(a, uint32(h+bd)))
	eF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bf = *(*int32)(unsafe.Add(a, uint32(h+24)))
	eG = m.G0
	N = eG - bd
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bc
	bg = -5
	if be == bg {
		goto aK
	}
	bh = be + 1
aL:
	bi = -5
	if bf == bi {
		goto aM
	}
	bj = bf + 1
aN:
	eH = Fn89(m, l0, eD, eE, bh, eF, bj, 16911781, bc)
	a = m.M
	m.G0 = N + 16
	bk = 0
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(eI+88)))
	if bl == bk {
		bm = bk
		goto aO
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = eJ
aO:
	if bm == 0 {
		goto c
	}
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = 0
	goto aw
ax:
	aW = aV
	goto ay
az:
	aY = aX
	goto aA
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bn = l0 + 60
	eK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if eK != 0 {
		goto b
	}
	bo = l0 + 88
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp + 1
	if bp == 4000 {
		goto aP
	}
	eL = Fn5331(m)
	a = m.M
	eM = Fn4006(m, eL, 1)
	a = m.M
	if eM == 0 {
		goto aQ
	}
aP:
	Fn95(m, l0)
	a = m.M
aQ:
	eN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eN != 0 {
		goto d
	}
	bq = l0 + 8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	eO = Fn385(m, l0)
	a = m.M
	if eO == 0 {
		goto s
	}
	eP = Fn70(m, l0, 17)
	a = m.M
	if eP == 0 {
		goto s
	}
	eQ = Fn70(m, l0, 12)
	a = m.M
	if eQ == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eR == 0 {
		goto d
	}
	eS = Fn4469(m)
	a = m.M
	if eS == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	bs = l0 + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = eZ + -1
	e0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if e0 != 0 {
		goto b
	}
	e1 = Fn382(m, l0)
	a = m.M
	if e1 == 0 {
		goto t
	}
	bt = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu + 1
	if bu == 4000 {
		goto aR
	}
	e2 = Fn5331(m)
	a = m.M
	e3 = Fn4006(m, e2, 1)
	a = m.M
	if e3 == 0 {
		goto aS
	}
aR:
	Fn95(m, l0)
	a = m.M
aS:
	bv = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e4 != 0 {
		i = bv
		goto j
	}
	bw = l0 + 8
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = Fn389(m, l0)
	a = m.M
	if by == 0 {
		goto aT
	}
	O = Fn97(m, l0, by)
	a = m.M
	if O == 0 {
		goto aU
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e5 == 0 {
		i = O
		goto j
	}
aU:
	e6 = Fn4469(m)
	a = m.M
	if e6 == 0 {
		i = O
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aV:
	i = 0
j:
	bA = l0 + 88
	e8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = e8 + -1
	if i == 0 {
		goto t
	}
	bB = l0 + 88
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC + 1
	if bC == 4000 {
		goto aW
	}
	e9 = Fn5331(m)
	a = m.M
	fa = Fn4006(m, e9, 1)
	a = m.M
	if fa == 0 {
		goto aX
	}
aW:
	Fn95(m, l0)
	a = m.M
aX:
	bD = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fb != 0 {
		b = bD
		goto f
	}
	bE = l0 + 8
	P = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = Fn395(m, l0)
	a = m.M
	if bF == 0 {
		goto N
	}
	fc = Fn70(m, l0, 12)
	a = m.M
	if fc == 0 {
		goto N
	}
	fd = Fn70(m, l0, 57)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fe == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
u:
	b = 0
f:
	bH = l0 + 88
	fn = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = fn + -1
	if b == 0 {
		goto t
	}
	bI = 0
	fo = *(*int32)(unsafe.Add(a, _consts[2]))
	fp = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bJ = 16
	bK = *(*int32)(unsafe.Add(a, uint32(b+bJ)))
	fq = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bL = *(*int32)(unsafe.Add(a, uint32(b+24)))
	fr = m.G0
	S = fr - bJ
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bI
	bM = -5
	if bK == bM {
		goto aZ
	}
	bN = bK + 1
a0:
	bO = -5
	if bL == bO {
		goto a1
	}
	bP = bL + 1
a2:
	fs = Fn89(m, l0, fo, fp, bN, fq, bP, 16792070, bI)
	a = m.M
	m.G0 = S + 16
	bQ = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(ft+88)))
	if bR == bQ {
		bS = bQ
		goto a3
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = fu
a3:
	if bS == 0 {
		goto c
	}
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto aJ
aK:
	bh = bg
	goto aL
aM:
	bj = bi
	goto aN
s:
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	eT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eT != 0 {
		goto d
	}
	eU = Fn385(m, l0)
	a = m.M
	if eU == 0 {
		goto v
	}
	eV = Fn70(m, l0, 17)
	a = m.M
	if eV == 0 {
		goto v
	}
	eW = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if eW == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eX == 0 {
		goto d
	}
	eY = Fn4469(m)
	a = m.M
	if eY == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = br
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	fv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fv != 0 {
		goto b
	}
	fw = Fn382(m, l0)
	a = m.M
	if fw == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bT != fx {
		T = bT
		goto a4
	}
	fy = Fn64(m, l0)
	a = m.M
	if fy < 0 {
		goto a5
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = fz
a4:
	fA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(fA+T<<2)))
	fB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if fB != 7 {
		bV = 0
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T + 1
	bV = bU
a6:
	y = bV
a7:
	if y == 0 {
		goto l
	}
	fC = Fn385(m, l0)
	a = m.M
	if fC == 0 {
		goto l
	}
	bW = 12
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fD = *(*int32)(unsafe.Add(a, uint32(l0+bW)))
	if bX != fD {
		U = bX
		goto a8
	}
	fE = Fn64(m, l0)
	a = m.M
	if fE < 0 {
		goto a9
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = fF
a8:
	fG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+U<<2)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI != bW {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
O:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fJ != 0 {
		goto b
	}
	bY = 8
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+bY)))
	fK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bZ != fK {
		V = bZ
		goto ba
	}
	fL = Fn64(m, l0)
	a = m.M
	if fL < 0 {
		goto bb
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = fM
ba:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(fN+V<<2)))
	fO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if fO != bY {
		b1 = 0
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	b1 = b0
bc:
	z = b1
bd:
	if z == 0 {
		goto l
	}
	b2 = 0
	fP = *(*int32)(unsafe.Add(a, _consts[2]))
	fQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	b3 = 16
	b4 = *(*int32)(unsafe.Add(a, uint32(y+b3)))
	fR = *(*int32)(unsafe.Add(a, uint32(z+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	fS = m.G0
	W = fS - b3
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b2
	b6 = -5
	if b4 == b6 {
		goto be
	}
	b7 = b4 + 1
bf:
	b8 = -5
	if b5 == b8 {
		goto bg
	}
	b9 = b5 + 1
bh:
	fT = Fn89(m, l0, fP, fQ, b7, fR, b9, 16923561, b2)
	a = m.M
	m.G0 = W + 16
	ca = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*int32)(unsafe.Add(a, uint32(fU+88)))
	if cb == ca {
		cc = ca
		goto bi
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	cc = fV
bi:
	if cc == 0 {
		goto c
	}
	goto e
aT:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e7 != 0 {
		i = bv
		goto j
	}
	bz = Fn390(m, l0)
	a = m.M
	if bz != 0 {
		i = bz
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bx
	goto aV
N:
	*(*int32)(unsafe.Add(a, uint32(bE))) = P
	fh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fh != 0 {
		b = bD
		goto f
	}
	bG = Fn395(m, l0)
	a = m.M
	if bG == 0 {
		goto w
	}
	fi = Fn70(m, l0, 57)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fj != 0 {
		goto w
	}
	fk = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if fk == 0 {
		goto w
	}
	R = Fn118(m, l0, bG, fi)
	a = m.M
	if R == 0 {
		goto bj
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fl == 0 {
		b = R
		goto f
	}
bj:
	fm = Fn4469(m)
	a = m.M
	if fm == 0 {
		b = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto u
aY:
	Q = Fn118(m, l0, bF, fd)
	a = m.M
	if Q == 0 {
		goto bk
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ff == 0 {
		b = Q
		goto f
	}
bk:
	fg = Fn4469(m)
	a = m.M
	if fg == 0 {
		b = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
	goto u
aZ:
	bN = bM
	goto a0
a1:
	bP = bO
	goto a2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	cd = l0 + 60
	fW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fW != 0 {
		goto b
	}
	ce = l0 + 88
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf + 1
	if cf == 4000 {
		goto bl
	}
	fX = Fn5331(m)
	a = m.M
	fY = Fn4006(m, fX, 1)
	a = m.M
	if fY == 0 {
		goto bm
	}
bl:
	Fn95(m, l0)
	a = m.M
bm:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fZ != 0 {
		goto m
	}
	cg = l0 + 8
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f0 = Fn381(m, l0)
	a = m.M
	if f0 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f1 != 0 {
		goto m
	}
	f2 = Fn389(m, l0)
	a = m.M
	if f2 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ch
m:
	ci = l0 + 88
	f3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = f3 + -1
	f4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if f4 != 0 {
		goto b
	}
	f5 = Fn380(m, l0)
	a = m.M
	if f5 == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cj != f6 {
		X = cj
		goto bn
	}
	f7 = Fn64(m, l0)
	a = m.M
	if f7 < 0 {
		goto bo
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = f8
bn:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(f9+X<<2)))
	ga = *(*int32)(unsafe.Add(a, uint32(ck)))
	if ga != 16 {
		cl = 0
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	cl = ck
bp:
	cm = cl
bq:
	if cm == 0 {
		goto k
	}
	cn = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co + 1
	if co == 4000 {
		goto br
	}
	gb = Fn5331(m)
	a = m.M
	gc = Fn4006(m, gb, 1)
	a = m.M
	if gc == 0 {
		goto bs
	}
br:
	Fn95(m, l0)
	a = m.M
bs:
	gd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gd != 0 {
		goto P
	}
	cp = l0 + 8
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn70(m, l0, 12)
	a = m.M
	if cr != 0 {
		Y = cr
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	ge = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ge != 0 {
		goto P
	}
	cs = Fn384(m, l0)
	a = m.M
	if cs != 0 {
		Y = cs
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cq
P:
	Y = 0
Q:
	ct = l0 + 88
	gf = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = gf + -1
	if Y == 0 {
		goto k
	}
	gg = Fn380(m, l0)
	a = m.M
	if gg == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cu != gh {
		Z = cu
		goto bt
	}
	gi = Fn64(m, l0)
	a = m.M
	if gi < 0 {
		goto bu
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = gj
bt:
	gk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(gk+Z<<2)))
	gl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if gl != 17 {
		cw = 0
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	cw = cv
bv:
	j = cw
bw:
	if j == 0 {
		goto k
	}
	cx = 0
	gm = *(*int32)(unsafe.Add(a, _consts[2]))
	gn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cy = 16
	cz = *(*int32)(unsafe.Add(a, uint32(j+cy)))
	gp = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cA = *(*int32)(unsafe.Add(a, uint32(j+24)))
	gq = m.G0
	aa = gq - cy
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cx
	cB = -5
	if cz == cB {
		goto bx
	}
	cC = cz + 1
by:
	cD = -5
	if cA == cD {
		goto bz
	}
	cE = cA + 1
bA:
	gr = Fn89(m, l0, gm, gn, cC, gp, cE, 17003129, cx)
	a = m.M
	m.G0 = aa + 16
	cF = 0
	gs = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, uint32(gs+88)))
	if cG == cF {
		cH = cF
		goto bB
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = gt
bB:
	if cH == 0 {
		goto c
	}
	goto e
a5:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = 0
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto O
bb:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto bd
be:
	b7 = b6
	goto bf
bg:
	b9 = b8
	goto bh
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	gu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gu != 0 {
		goto b
	}
	gv = Fn387(m, l0)
	a = m.M
	if gv == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cI != gw {
		ab = cI
		goto bC
	}
	gx = Fn64(m, l0)
	a = m.M
	if gx < 0 {
		goto bD
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = gy
bC:
	gz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(gz+ab<<2)))
	gA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if gA != 17 {
		cK = 0
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	cK = cJ
bE:
	cL = cK
bF:
	if cL == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cM != gB {
		ac = cM
		goto bG
	}
	gC = Fn64(m, l0)
	a = m.M
	if gC < 0 {
		goto bH
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = gD
bG:
	gE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(gE+ac<<2)))
	gF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gF != 16 {
		cO = 0
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	cO = cN
bI:
	k = cO
bJ:
	if k == 0 {
		goto c
	}
	cP = 0
	gG = *(*int32)(unsafe.Add(a, _consts[2]))
	gH = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cQ = 16
	cR = *(*int32)(unsafe.Add(a, uint32(k+cQ)))
	gI = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cS = *(*int32)(unsafe.Add(a, uint32(k+24)))
	gJ = m.G0
	ad = gJ - cQ
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cP
	cT = -5
	if cR == cT {
		goto bK
	}
	cU = cR + 1
bL:
	cV = -5
	if cS == cV {
		goto bM
	}
	cW = cS + 1
bN:
	gK = Fn89(m, l0, gG, gH, cU, gI, cW, 17003186, cP)
	a = m.M
	m.G0 = ad + 16
	cX = 0
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*int32)(unsafe.Add(a, uint32(gL+88)))
	if cY == cX {
		cZ = cX
		goto bO
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	cZ = gM
bO:
	if cZ == 0 {
		goto c
	}
	goto e
bo:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cm = 0
	goto bq
bu:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto bw
bx:
	cC = cB
	goto by
bz:
	cE = cD
	goto bA
bD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cL = 0
	goto bF
bH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto bJ
bK:
	cU = cT
	goto bL
bM:
	cW = cV
	goto bN
R:
	gS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gS != 0 {
		goto a
	}
	c9 = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = l0 + 88
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = db + 1
	if db == 4000 {
		goto bP
	}
	gT = Fn5331(m)
	a = m.M
	gU = Fn4006(m, gT, 1)
	a = m.M
	if gU == 0 {
		goto bQ
	}
bP:
	Fn95(m, l0)
	a = m.M
bQ:
	gV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gV != 0 {
		goto n
	}
	dc = l0 + 8
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	af = Fn385(m, l0)
	a = m.M
	if af == 0 {
		goto x
	}
	gW = Fn70(m, l0, 17)
	a = m.M
	if gW == 0 {
		goto x
	}
	gX = Fn70(m, l0, 12)
	a = m.M
	if gX == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gY == 0 {
		l = af
		goto o
	}
	gZ = Fn4469(m)
	a = m.M
	if gZ == 0 {
		l = af
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
n:
	l = 0
o:
	de = l0 + 88
	g5 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = g5 + -1
	if l == 0 {
		goto S
	}
	df = Fn382(m, l0)
	a = m.M
	if df == 0 {
		goto S
	}
	dg = Fn388(m, l0)
	a = m.M
	if dg != 0 {
		goto am
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c9))) = d
	g6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g6 != 0 {
		goto a
	}
	dh = l0 + 88
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di + 1
	if di == 4000 {
		goto bR
	}
	g7 = Fn5331(m)
	a = m.M
	g8 = Fn4006(m, g7, 1)
	a = m.M
	if g8 == 0 {
		goto bS
	}
bR:
	Fn95(m, l0)
	a = m.M
bS:
	dj = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g9 != 0 {
		e = dj
		goto g
	}
	dk = l0 + 8
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = Fn382(m, l0)
	a = m.M
	if dm == 0 {
		goto p
	}
	dn = Fn390(m, l0)
	a = m.M
	if dn == 0 {
		goto p
	}
	ha = Fn70(m, l0, 17)
	a = m.M
	if ha == 0 {
		goto p
	}
	hb = Fn70(m, l0, 12)
	a = m.M
	if hb == 0 {
		goto p
	}
	ah = Fn119(m, l0, dm, dn)
	a = m.M
	if ah == 0 {
		goto bT
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hc == 0 {
		e = ah
		goto g
	}
bT:
	hd = Fn4469(m)
	a = m.M
	if hd == 0 {
		e = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
T:
	e = 0
g:
	dq = l0 + 88
	hj = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = hj + -1
	if e == 0 {
		goto bU
	}
	dr = Fn388(m, l0)
	a = m.M
	if dr != 0 {
		goto ak
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	hk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hk != 0 {
		goto a
	}
	ds = Fn385(m, l0)
	a = m.M
	if ds == 0 {
		goto bV
	}
	dt = Fn388(m, l0)
	a = m.M
	if dt != 0 {
		goto ai
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	hl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hl != 0 {
		goto a
	}
	du = Fn390(m, l0)
	a = m.M
	if du == 0 {
		goto ac
	}
	hm = Fn391(m, l0)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hn == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gR, 16891482)
	a = m.M
	goto R
ao:
	A = m.G0
	c3 = *(*int32)(unsafe.Add(a, uint32(q+788)))
	c4 = 8192
	if uint32(c3+c4) < uint32(A) {
		c8 = 0
		goto bW
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if gQ != 0 {
		c6 = 1
		c7 = c3
		goto bX
	}
	Fn4007(m, q)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(q+788)))
	c6 = base.B2i32(uint32(A) <= uint32(c5+c4))
	c7 = c5
bX:
	c8 = c6 & base.B2i32(uint32(c7+-16384) <= uint32(A))
bW:
	m.G0 = A
	if c8 == 0 {
		goto R
	}
	goto I
x:
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g0 != 0 {
		goto n
	}
	ag = Fn385(m, l0)
	a = m.M
	if ag == 0 {
		goto y
	}
	g1 = Fn70(m, l0, 17)
	a = m.M
	if g1 == 0 {
		goto y
	}
	g2 = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if g2 == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g3 == 0 {
		l = ag
		goto o
	}
	g4 = Fn4469(m)
	a = m.M
	if g4 == 0 {
		l = ag
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dd
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	he = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if he != 0 {
		e = dj
		goto g
	}
	do = Fn382(m, l0)
	a = m.M
	if do == 0 {
		goto q
	}
	dp = Fn390(m, l0)
	a = m.M
	if dp == 0 {
		goto q
	}
	hf = Fn70(m, l0, 17)
	a = m.M
	if hf == 0 {
		goto q
	}
	hg = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if hg == 0 {
		goto q
	}
	ai = Fn119(m, l0, do, dp)
	a = m.M
	if ai == 0 {
		goto bY
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hh == 0 {
		e = ai
		goto g
	}
bY:
	hi = Fn4469(m)
	a = m.M
	if hi == 0 {
		e = ai
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto T
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dl
	goto T
an:
	dv = 0
	aj = Fn122(m, l0, l, dv, df, dg, hp)
	a = m.M
	if aj != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = dv
U:
	dG = 0
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = *(*int32)(unsafe.Add(a, uint32(hE+88)))
	if dH == dG {
		dI = dG
		goto b0
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	dI = hF
b0:
	if dI == 0 {
		n = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bZ:
	hr = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 7 < hr {
		goto b1
	}
	dw = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(dw))) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 16893068
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	dz = 16842889
	hs = m.G0
	B = hs - 16
	m.G0 = B
	ht = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ht == dx {
		goto b2
	}
	hu = Fn4469(m)
	a = m.M
	if hu != 0 {
		goto V
	}
b2:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dA != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	ak = 0
	hv = Fn89(m, l0, dy, ak, ak, ak, -1, dz, c)
	a = m.M
V:
	m.G0 = B + 16
	an = dx
	goto U
b1:
	hD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hD == 0 {
		v = aj
		goto i
	}
	an = aj
	goto U
b3:
	dB = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if dB != 0 {
		r = dB
		goto b4
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+(dA+-1)<<2)))
	r = hx
b4:
	dC = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if dC != -1 {
		goto b5
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != dD {
		goto b6
	}
	C = 0
z:
	hz = *(*int32)(unsafe.Add(a, uint32(r+24)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	hA = *(*int32)(unsafe.Add(a, uint32(r+12)))
	hB = *(*int32)(unsafe.Add(a, uint32(r+20)))
	dE = hz + 1
	if dE != 0 {
		goto b7
	}
	dF = -1
b8:
	hC = Fn89(m, l0, dy, hA, C, hB, dF, dz, c)
	a = m.M
	goto V
b5:
	C = dC + 1
	goto z
b6:
	if dD == 0 {
		C = am - 0
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(al+2708)))
	C = am - hy
	goto z
b7:
	dF = dE
	goto b8
al:
	dJ = 8
	dK = 0
	dL = Fn122(m, l0, dK, e, dK, dr, hG)
	a = m.M
	hI = m.G0
	s = hI - 16
	m.G0 = s
	if dL != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
W:
	m.G0 = s + 16
	if t == 0 {
		goto ca
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hN == 0 {
		v = t
		goto i
	}
ca:
	dM = 0
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = *(*int32)(unsafe.Add(a, uint32(hO+88)))
	if dN == dM {
		dO = dM
		goto cb
	}
	hP = *(*int32)(unsafe.Add(a, uint32(dN+4)))
	dO = hP
cb:
	if dO == 0 {
		n = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
b9:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if dJ <= hJ {
		t = dL
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = 16893068
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dJ
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[2]))
	hM = Fn88(m, l0, hL, hK, 16842889, s)
	a = m.M
	t = hM
	goto W
aj:
	ao = 0
	ap = Fn122(m, l0, ao, ao, ds, dt, hQ)
	a = m.M
	if ap == ao {
		goto cc
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hS == 0 {
		v = ap
		goto i
	}
cc:
	dP = 0
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = *(*int32)(unsafe.Add(a, uint32(hT+88)))
	if dQ == dP {
		dR = dP
		goto cd
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	dR = hU
cd:
	if dR == 0 {
		n = ap
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
}
func Fn219(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, ao, n, w, ap, aq, dI, ar, as, at, au, dJ, dK, dL, C, D int32
	var E, dM, o, x, av, aw, dN, ax, ay, az, aA, dO, dP, aB, b, dQ int32
	var dR, dS, F, dT, aC, dU, aD, f, aE, aF, dV, dW, dX, G, dY, aG int32
	var dZ, aH, aI, aJ, d0, d1, aK, aL, d2, aM, d3, H, aN, aO, aP, aQ int32
	var d4, aR, d5, aS, d6, aT, d7, aU, aV, d8, d9, ea, aW, aX, aY, eb int32
	var aZ, I, a0, ec, ed, a1, ee, ef, eg, J, eh, a2, ei, a3, g, a4 int32
	var ej, ek, a5, a6, el, a7, em, K, a8, a9, ba, bb, en, bc, eo, bd int32
	var ep, be, bf, eq, bg, bh, er, es, et, bi, bj, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, bk, eF, eG, eH, bl, bm, eI, eJ, bn, eK int32
	var bo, bp, bq, L, eL, eM, eN, br, h, bs, eO, bt, bu, eP, eQ, eR int32
	var bv, bw, N, eS, eT, eU, eV, O, eW, eX, eY, c, bx, eZ, by, e0 int32
	var e1, bz, bA, e2, bB, e3, P, bC, bD, bE, bF, e4, bG, e5, bH, e6 int32
	var bI, e7, e8, bJ, e9, fa, fb, Q, fc, bK, fd, bL, y, fe, bM, bN int32
	var ff, fg, fh, R, fi, fj, fk, fl, bO, bP, fm, fn, fo, S, fp, bQ int32
	var fq, bR, z, bS, fr, fs, bT, bU, ft, bV, fu, T, bW, bX, bY, bZ int32
	var fv, b0, fw, b1, fx, b2, b3, fy, b4, b5, fz, fA, fB, b6, b7, fC int32
	var fD, fE, b8, fF, fG, fH, b9, fI, fJ, fK, U, fL, ca, fM, cb, cc int32
	var cd, ce, fN, fO, fP, cf, cg, ch, fQ, ci, V, cj, fR, fS, ck, fT int32
	var fU, fV, W, fW, cl, fX, cm, i, cn, fY, fZ, co, cp, f0, cq, f1 int32
	var X, cr, cs, ct, cu, f2, cv, f3, cw, f4, cx, f5, f6, cy, f7, f8 int32
	var f9, Y, ga, cz, gb, cA, cB, cC, gc, gd, ge, Z, gf, cD, gg, cE int32
	var j, cF, gh, gi, cG, cH, gj, cI, gk, aa, cJ, cK, cL, cM, gl, cN int32
	var gm, cO, gn, cP, cQ, gp, cR, gq, cS, gr, gs, ab, p, A, cT, cU int32
	var gt, cV, cW, cX, cY, gu, gv, cZ, d, c0, c1, gw, gx, gy, c2, c3 int32
	var ac, gz, gA, gB, gC, gD, ad, gE, gF, gG, gH, k, c4, gI, c5, c6 int32
	var gJ, gK, c7, c8, gL, q, gM, gN, gO, gP, r, gQ, c9, gR, da, gS int32
	var db, gT, dc, dd, gU, gV, de, gW, df, dg, dh, di, gX, gY, ae, gZ int32
	var g0, g1, dj, dk, g2, g3, af, g4, g5, e, dl, g6, dm, g7, g8, dn int32
	var do, dp, g9, s, ha, hb, hc, hd, t, he, dq, hf, dr, hg, ds, hh int32
	var dt, du, hi, hj, ag, ah, hk, dv, hl, dw, hm, dx, hn, dy, ho, hp int32
	var B, ai, hq, dz, hr, dA, hs, dB, ht, dC, u, aj, hu, dD, hv, dE int32
	var hw, dF, v, hx, l, hy, dG, hz, dH, ak, al, am int32
	_, _, _, _, _, _ = d4, en, e4, fv, f2, gl
	an = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + 1
	if ao == 4000 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto U
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dK == 0 {
		goto V
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ak = dL
A:
	al = 0
	am = ak
B:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = am + -1
	return al
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dJ, 16891482)
	a = m.M
	goto z
U:
	w = m.G0
	ap = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aq = 8192
	if uint32(ap+aq) < uint32(w) {
		au = 0
		goto W
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if dI != 0 {
		as = 1
		at = ap
		goto X
	}
	Fn4007(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n+788)))
	as = base.B2i32(uint32(w) <= uint32(ar+aq))
	at = ar
X:
	au = as & base.B2i32(uint32(at+-16384) <= uint32(w))
W:
	m.G0 = w
	if au == 0 {
		goto z
	}
	goto y
V:
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dM == 0 {
		ab = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto Y
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
	if ab == 4000 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p != 0 {
		goto Z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dP != 0 {
		goto a
	}
	aB = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(aB)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != dQ {
		F = b
		goto aa
	}
	dR = Fn64(m, l0)
	a = m.M
	if dR < 0 {
		goto ab
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = dS
aa:
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(dT+F<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dU != 17 {
		aD = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	aD = aC
ac:
	f = aD
ad:
	if f == 0 {
		goto G
	}
	aE = 12
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dV = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	if aF != dV {
		G = aF
		goto ae
	}
	dW = Fn64(m, l0)
	a = m.M
	if dW < 0 {
		goto af
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = dX
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(dY+G<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dZ != aE {
		aH = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aH = aG
ag:
	aI = aH
ah:
	if aI == 0 {
		goto G
	}
	aJ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[2]))
	d1 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aK = 16
	aL = *(*int32)(unsafe.Add(a, uint32(f+aK)))
	d2 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(f+24)))
	d3 = m.G0
	H = d3 - aK
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aJ
	aN = -5
	if aL == aN {
		goto ai
	}
	aO = aL + 1
aj:
	aP = -5
	if aM == aP {
		goto ak
	}
	aQ = aM + 1
al:
	d4 = Fn89(m, l0, d0, d1, aO, d2, aQ, 16984825, aJ)
	a = m.M
	m.G0 = H + 16
	aR = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(d5+88)))
	if aS == aR {
		aT = aR
		goto am
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = d6
am:
	if aT == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	cQ = l0 + 88
	gp = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gp + -1
an:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ak = gs
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dO, 16891482)
	a = m.M
	goto F
Y:
	x = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aw = 8192
	if uint32(av+aw) < uint32(x) {
		aA = 0
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if dN != 0 {
		ay = 1
		az = av
		goto ap
	}
	Fn4007(m, o)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ay = base.B2i32(uint32(x) <= uint32(ax+aw))
	az = ax
ap:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(x))
ao:
	m.G0 = x
	if aA == 0 {
		goto F
	}
	goto D
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	cR = l0 + 88
	gq = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	gr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gr == 0 {
		ab = cS
		goto C
	}
	goto an
G:
	*(*int32)(unsafe.Add(a, uint32(aB))) = b
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d7 != 0 {
		goto a
	}
	aU = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 1
	if aV == 4000 {
		goto aq
	}
	d8 = Fn5331(m)
	a = m.M
	d9 = Fn4006(m, d8, 1)
	a = m.M
	if d9 == 0 {
		goto ar
	}
aq:
	Fn95(m, l0)
	a = m.M
ar:
	ea = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ea != 0 {
		goto H
	}
	aW = l0 + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn333(m, l0)
	a = m.M
	if aY != 0 {
		I = aY
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	eb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eb != 0 {
		goto H
	}
	aZ = Fn342(m, l0)
	a = m.M
	if aZ != 0 {
		I = aZ
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aX
H:
	I = 0
I:
	a0 = l0 + 88
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ec + -1
	if I == 0 {
		goto r
	}
	ed = Fn332(m, l0)
	a = m.M
	if ed == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a1 != ee {
		J = a1
		goto as
	}
	ef = Fn64(m, l0)
	a = m.M
	if ef < 0 {
		goto at
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = eg
as:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(eh+J<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ei != 17 {
		a3 = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	a3 = a2
au:
	g = a3
av:
	if g == 0 {
		goto r
	}
	a4 = 0
	ej = *(*int32)(unsafe.Add(a, _consts[2]))
	ek = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a5 = 16
	a6 = *(*int32)(unsafe.Add(a, uint32(g+a5)))
	el = *(*int32)(unsafe.Add(a, uint32(g+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	em = m.G0
	K = em - a5
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a4
	a8 = -5
	if a6 == a8 {
		goto aw
	}
	a9 = a6 + 1
ax:
	ba = -5
	if a7 == ba {
		goto ay
	}
	bb = a7 + 1
az:
	en = Fn89(m, l0, ej, ek, a9, el, bb, 16911781, a4)
	a = m.M
	m.G0 = K + 16
	bc = 0
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = *(*int32)(unsafe.Add(a, uint32(eo+88)))
	if bd == bc {
		be = bc
		goto aA
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = ep
aA:
	if be == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = 0
	goto ah
ai:
	aO = aN
	goto aj
ak:
	aQ = aP
	goto al
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	bf = l0 + 60
	eq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if eq != 0 {
		goto a
	}
	bg = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + 1
	if bh == 4000 {
		goto aB
	}
	er = Fn5331(m)
	a = m.M
	es = Fn4006(m, er, 1)
	a = m.M
	if es == 0 {
		goto aC
	}
aB:
	Fn95(m, l0)
	a = m.M
aC:
	et = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if et != 0 {
		goto d
	}
	bi = l0 + 8
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	eu = Fn343(m, l0)
	a = m.M
	if eu == 0 {
		goto s
	}
	ev = Fn70(m, l0, 17)
	a = m.M
	if ev == 0 {
		goto s
	}
	ew = Fn70(m, l0, 12)
	a = m.M
	if ew == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex == 0 {
		goto d
	}
	ey = Fn4469(m)
	a = m.M
	if ey == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	bk = l0 + 88
	eF = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = eF + -1
	eG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if eG == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto av
aw:
	a9 = a8
	goto ax
ay:
	bb = ba
	goto az
s:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	ez = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ez != 0 {
		goto d
	}
	eA = Fn343(m, l0)
	a = m.M
	if eA == 0 {
		goto t
	}
	eB = Fn70(m, l0, 17)
	a = m.M
	if eB == 0 {
		goto t
	}
	eC = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if eC == 0 {
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eD == 0 {
		goto d
	}
	eE = Fn4469(m)
	a = m.M
	if eE == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bj
	goto d
aD:
	eH = Fn334(m, l0)
	a = m.M
	if eH == 0 {
		goto u
	}
	bl = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm + 1
	if bm == 4000 {
		goto aE
	}
	eI = Fn5331(m)
	a = m.M
	eJ = Fn4006(m, eI, 1)
	a = m.M
	if eJ == 0 {
		goto aF
	}
aE:
	Fn95(m, l0)
	a = m.M
aF:
	bn = 0
	eK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eK != 0 {
		h = bn
		goto f
	}
	bo = l0 + 8
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn342(m, l0)
	a = m.M
	if bq == 0 {
		goto aG
	}
	L = Fn97(m, l0, bq)
	a = m.M
	if L == 0 {
		goto aH
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eL == 0 {
		h = L
		goto f
	}
aH:
	eM = Fn4469(m)
	a = m.M
	if eM == 0 {
		h = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aI:
	h = 0
f:
	bs = l0 + 88
	eO = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = eO + -1
	if h == 0 {
		goto u
	}
	bt = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu + 1
	if bu == 4000 {
		goto aJ
	}
	eP = Fn5331(m)
	a = m.M
	eQ = Fn4006(m, eP, 1)
	a = m.M
	if eQ == 0 {
		goto aK
	}
aJ:
	Fn95(m, l0)
	a = m.M
aK:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eR != 0 {
		goto j
	}
	bv = l0 + 8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	N = Fn372(m, l0)
	a = m.M
	if N == 0 {
		goto J
	}
	eS = Fn70(m, l0, 12)
	a = m.M
	if eS == 0 {
		goto J
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eT == 0 {
		c = N
		goto k
	}
	eU = Fn4469(m)
	a = m.M
	if eU == 0 {
		c = N
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	c = 0
k:
	bx = l0 + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = eZ + -1
	if c == 0 {
		goto u
	}
	by = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[2]))
	e1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bz = 16
	bA = *(*int32)(unsafe.Add(a, uint32(c+bz)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = *(*int32)(unsafe.Add(a, uint32(c+24)))
	e3 = m.G0
	P = e3 - bz
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = by
	bC = -5
	if bA == bC {
		goto aL
	}
	bD = bA + 1
aM:
	bE = -5
	if bB == bE {
		goto aN
	}
	bF = bB + 1
aO:
	e4 = Fn89(m, l0, e0, e1, bD, e2, bF, 16792070, by)
	a = m.M
	m.G0 = P + 16
	bG = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(e5+88)))
	if bH == bG {
		bI = bG
		goto aP
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	bI = e6
aP:
	if bI == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e7 != 0 {
		goto a
	}
	e8 = Fn334(m, l0)
	a = m.M
	if e8 == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != e9 {
		Q = bJ
		goto aQ
	}
	fa = Fn64(m, l0)
	a = m.M
	if fa < 0 {
		goto aR
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = fb
aQ:
	fc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(fc+Q<<2)))
	fd = *(*int32)(unsafe.Add(a, uint32(bK)))
	if fd != 7 {
		bL = 0
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	bL = bK
aS:
	y = bL
aT:
	if y == 0 {
		goto l
	}
	fe = Fn337(m, l0)
	a = m.M
	if fe == 0 {
		goto l
	}
	bM = 12
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	if bN != ff {
		R = bN
		goto aU
	}
	fg = Fn64(m, l0)
	a = m.M
	if fg < 0 {
		goto aV
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = fh
aU:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+R<<2)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fk != bM {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
K:
	fl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fl == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	eN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eN != 0 {
		h = bn
		goto f
	}
	br = Fn344(m, l0)
	a = m.M
	if br != 0 {
		h = br
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bp
	goto aI
J:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	eV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eV != 0 {
		goto j
	}
	O = Fn372(m, l0)
	a = m.M
	if O == 0 {
		goto L
	}
	eW = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if eW == 0 {
		goto L
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eX == 0 {
		c = O
		goto k
	}
	eY = Fn4469(m)
	a = m.M
	if eY == 0 {
		c = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bw
	goto j
aL:
	bD = bC
	goto aM
aN:
	bF = bE
	goto aO
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	b3 = l0 + 60
	fy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if fy != 0 {
		goto a
	}
	b4 = l0 + 88
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5 + 1
	if b5 == 4000 {
		goto aX
	}
	fz = Fn5331(m)
	a = m.M
	fA = Fn4006(m, fz, 1)
	a = m.M
	if fA == 0 {
		goto aY
	}
aX:
	Fn95(m, l0)
	a = m.M
aY:
	fB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fB != 0 {
		goto m
	}
	b6 = l0 + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	fC = Fn333(m, l0)
	a = m.M
	if fC != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	fD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fD != 0 {
		goto m
	}
	fE = Fn342(m, l0)
	a = m.M
	if fE != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b7
m:
	b8 = l0 + 88
	fF = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = fF + -1
	fG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if fG == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = 0
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto K
aW:
	bO = 8
	bP = *(*int32)(unsafe.Add(a, uint32(l0+bO)))
	fm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bP != fm {
		S = bP
		goto a0
	}
	fn = Fn64(m, l0)
	a = m.M
	if fn < 0 {
		goto a1
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = fo
a0:
	fp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(fp+S<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if fq != bO {
		bR = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	bR = bQ
a2:
	z = bR
a3:
	if z == 0 {
		goto l
	}
	bS = 0
	fr = *(*int32)(unsafe.Add(a, _consts[2]))
	fs = *(*int32)(unsafe.Add(a, uint32(y+12)))
	bT = 16
	bU = *(*int32)(unsafe.Add(a, uint32(y+bT)))
	ft = *(*int32)(unsafe.Add(a, uint32(z+20)))
	bV = *(*int32)(unsafe.Add(a, uint32(z+24)))
	fu = m.G0
	T = fu - bT
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bS
	bW = -5
	if bU == bW {
		goto a4
	}
	bX = bU + 1
a5:
	bY = -5
	if bV == bY {
		goto a6
	}
	bZ = bV + 1
a7:
	fv = Fn89(m, l0, fr, fs, bX, ft, bZ, 16923605, bS)
	a = m.M
	m.G0 = T + 16
	b0 = 0
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*int32)(unsafe.Add(a, uint32(fw+88)))
	if b1 == b0 {
		b2 = b0
		goto a8
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	b2 = fx
a8:
	if b2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto a3
a4:
	bX = bW
	goto a5
a6:
	bZ = bY
	goto a7
aZ:
	fH = Fn332(m, l0)
	a = m.M
	if fH == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b9 != fI {
		U = b9
		goto a9
	}
	fJ = Fn64(m, l0)
	a = m.M
	if fJ < 0 {
		goto ba
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = fK
a9:
	fL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(fL+U<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if fM != 16 {
		cb = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	cb = ca
bb:
	cc = cb
bc:
	if cc == 0 {
		goto g
	}
	cd = l0 + 88
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce + 1
	if ce == 4000 {
		goto bd
	}
	fN = Fn5331(m)
	a = m.M
	fO = Fn4006(m, fN, 1)
	a = m.M
	if fO == 0 {
		goto be
	}
bd:
	Fn95(m, l0)
	a = m.M
be:
	fP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fP != 0 {
		goto M
	}
	cf = l0 + 8
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = Fn70(m, l0, 12)
	a = m.M
	if ch != 0 {
		V = ch
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fQ != 0 {
		goto M
	}
	ci = Fn336(m, l0)
	a = m.M
	if ci != 0 {
		V = ci
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cg
M:
	V = 0
N:
	cj = l0 + 88
	fR = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = fR + -1
	if V == 0 {
		goto g
	}
	fS = Fn332(m, l0)
	a = m.M
	if fS == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ck != fT {
		W = ck
		goto bf
	}
	fU = Fn64(m, l0)
	a = m.M
	if fU < 0 {
		goto bg
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = fV
bf:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(fW+W<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fX != 17 {
		cm = 0
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	cm = cl
bh:
	i = cm
bi:
	if i == 0 {
		goto g
	}
	cn = 0
	fY = *(*int32)(unsafe.Add(a, _consts[2]))
	fZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	co = 16
	cp = *(*int32)(unsafe.Add(a, uint32(i+co)))
	f0 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cq = *(*int32)(unsafe.Add(a, uint32(i+24)))
	f1 = m.G0
	X = f1 - co
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cn
	cr = -5
	if cp == cr {
		goto bj
	}
	cs = cp + 1
bk:
	ct = -5
	if cq == ct {
		goto bl
	}
	cu = cq + 1
bm:
	f2 = Fn89(m, l0, fY, fZ, cs, f0, cu, 17003129, cn)
	a = m.M
	m.G0 = X + 16
	cv = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(f3+88)))
	if cw == cv {
		cx = cv
		goto bn
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	cx = f4
bn:
	if cx == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f5 != 0 {
		goto a
	}
	f6 = Fn339(m, l0)
	a = m.M
	if f6 == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cy != f7 {
		Y = cy
		goto bo
	}
	f8 = Fn64(m, l0)
	a = m.M
	if f8 < 0 {
		goto bp
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = f9
bo:
	ga = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(ga+Y<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(cz)))
	if gb != 17 {
		cA = 0
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	cA = cz
bq:
	cB = cA
br:
	if cB == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cC != gc {
		Z = cC
		goto bs
	}
	gd = Fn64(m, l0)
	a = m.M
	if gd < 0 {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = ge
bs:
	gf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(gf+Z<<2)))
	gg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if gg != 16 {
		cE = 0
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	cE = cD
bu:
	j = cE
bv:
	if j == 0 {
		goto c
	}
	cF = 0
	gh = *(*int32)(unsafe.Add(a, _consts[2]))
	gi = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cG = 16
	cH = *(*int32)(unsafe.Add(a, uint32(j+cG)))
	gj = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cI = *(*int32)(unsafe.Add(a, uint32(j+24)))
	gk = m.G0
	aa = gk - cG
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cF
	cJ = -5
	if cH == cJ {
		goto bw
	}
	cK = cH + 1
bx:
	cL = -5
	if cI == cL {
		goto by
	}
	cM = cI + 1
bz:
	gl = Fn89(m, l0, gh, gi, cK, gj, cM, 17003186, cF)
	a = m.M
	m.G0 = aa + 16
	cN = 0
	gm = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*int32)(unsafe.Add(a, uint32(gm+88)))
	if cO == cN {
		cP = cN
		goto bA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	cP = gn
bA:
	if cP == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cc = 0
	goto bc
bg:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto bi
bj:
	cs = cr
	goto bk
bl:
	cu = ct
	goto bm
bp:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cB = 0
	goto br
bt:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto bv
bw:
	cK = cJ
	goto bx
by:
	cM = cL
	goto bz
O:
	gv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gv != 0 {
		goto b
	}
	cZ = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = l0 + 88
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1 + 1
	if c1 == 4000 {
		goto bB
	}
	gw = Fn5331(m)
	a = m.M
	gx = Fn4006(m, gw, 1)
	a = m.M
	if gx == 0 {
		goto bC
	}
bB:
	Fn95(m, l0)
	a = m.M
bC:
	gy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gy != 0 {
		goto n
	}
	c2 = l0 + 8
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ac = Fn343(m, l0)
	a = m.M
	if ac == 0 {
		goto v
	}
	gz = Fn70(m, l0, 17)
	a = m.M
	if gz == 0 {
		goto v
	}
	gA = Fn70(m, l0, 12)
	a = m.M
	if gA == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gB == 0 {
		k = ac
		goto o
	}
	gC = Fn4469(m)
	a = m.M
	if gC == 0 {
		k = ac
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
n:
	k = 0
o:
	c4 = l0 + 88
	gI = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = gI + -1
	if k == 0 {
		goto w
	}
	c5 = Fn334(m, l0)
	a = m.M
	if c5 == 0 {
		goto w
	}
	c6 = Fn340(m, l0)
	a = m.M
	if c6 == 0 {
		goto w
	}
	gJ = Fn341(m, l0)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gK == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
b:
	hz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	dH = hz + -1
bE:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	ak = dH
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gu, 16891482)
	a = m.M
	goto O
Z:
	A = m.G0
	cT = *(*int32)(unsafe.Add(a, uint32(p+788)))
	cU = 8192
	if uint32(cT+cU) < uint32(A) {
		cY = 0
		goto bF
	}
	gt = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if gt != 0 {
		cW = 1
		cX = cT
		goto bG
	}
	Fn4007(m, p)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(p+788)))
	cW = base.B2i32(uint32(A) <= uint32(cV+cU))
	cX = cV
bG:
	cY = cW & base.B2i32(uint32(cX+-16384) <= uint32(A))
bF:
	m.G0 = A
	if cY == 0 {
		goto O
	}
	goto E
h:
	hy = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	dG = hy + -1
	if l != 0 {
		al = l
		am = dG
		goto B
	}
	dH = dG
	goto bE
i:
	hx = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	al = v
	am = hx + -1
	goto B
w:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = d
	gT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gT != 0 {
		goto b
	}
	dc = l0 + 88
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd + 1
	if dd == 4000 {
		goto bH
	}
	gU = Fn5331(m)
	a = m.M
	gV = Fn4006(m, gU, 1)
	a = m.M
	if gV == 0 {
		goto bI
	}
bH:
	Fn95(m, l0)
	a = m.M
bI:
	de = 0
	gW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gW != 0 {
		e = de
		goto e
	}
	df = l0 + 8
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = Fn334(m, l0)
	a = m.M
	if dh == 0 {
		goto p
	}
	di = Fn344(m, l0)
	a = m.M
	if di == 0 {
		goto p
	}
	gX = Fn70(m, l0, 17)
	a = m.M
	if gX == 0 {
		goto p
	}
	gY = Fn70(m, l0, 12)
	a = m.M
	if gY == 0 {
		goto p
	}
	ae = Fn119(m, l0, dh, di)
	a = m.M
	if ae == 0 {
		goto bJ
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gZ == 0 {
		e = ae
		goto e
	}
bJ:
	g0 = Fn4469(m)
	a = m.M
	if g0 == 0 {
		e = ae
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
P:
	e = 0
e:
	dl = l0 + 88
	g6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = g6 + -1
	if e == 0 {
		goto Q
	}
	dm = Fn340(m, l0)
	a = m.M
	if dm == 0 {
		goto Q
	}
	g7 = Fn341(m, l0)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g8 == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	gD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gD != 0 {
		goto n
	}
	ad = Fn343(m, l0)
	a = m.M
	if ad == 0 {
		goto x
	}
	gE = Fn70(m, l0, 17)
	a = m.M
	if gE == 0 {
		goto x
	}
	gF = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if gF == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gG == 0 {
		k = ad
		goto o
	}
	gH = Fn4469(m)
	a = m.M
	if gH == 0 {
		k = ad
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c3
	goto n
bD:
	c7 = 8
	c8 = Fn122(m, l0, k, 0, c5, c6, gJ)
	a = m.M
	gL = m.G0
	q = gL - 16
	m.G0 = q
	if c8 != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
R:
	m.G0 = q + 16
	if r == 0 {
		goto bM
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gQ == 0 {
		v = r
		goto i
	}
bM:
	c9 = 0
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*int32)(unsafe.Add(a, uint32(gR+88)))
	if da == c9 {
		db = c9
		goto bN
	}
	gS = *(*int32)(unsafe.Add(a, uint32(da+4)))
	db = gS
bN:
	if db == 0 {
		l = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
bL:
	gM = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if c7 <= gM {
		r = c8
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = 16893068
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c7
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[2]))
	gP = Fn88(m, l0, gO, gN, 16842889, q)
	a = m.M
	r = gP
	goto R
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	hh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hh != 0 {
		goto b
	}
	dt = Fn343(m, l0)
	a = m.M
	if dt == 0 {
		goto S
	}
	du = Fn340(m, l0)
	a = m.M
	if du == 0 {
		goto S
	}
	hi = Fn341(m, l0)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hj == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g1 != 0 {
		e = de
		goto e
	}
	dj = Fn334(m, l0)
	a = m.M
	if dj == 0 {
		goto q
	}
	dk = Fn344(m, l0)
	a = m.M
	if dk == 0 {
		goto q
	}
	g2 = Fn70(m, l0, 17)
	a = m.M
	if g2 == 0 {
		goto q
	}
	g3 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if g3 == 0 {
		goto q
	}
	af = Fn119(m, l0, dj, dk)
	a = m.M
	if af == 0 {
		goto bP
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g4 == 0 {
		e = af
		goto e
	}
bP:
	g5 = Fn4469(m)
	a = m.M
	if g5 == 0 {
		e = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dg
	goto P
bK:
	dn = 8
	do = 0
	dp = Fn122(m, l0, do, e, do, dm, g7)
	a = m.M
	g9 = m.G0
	s = g9 - 16
	m.G0 = s
	if dp != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
T:
	m.G0 = s + 16
	if t == 0 {
		goto bR
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if he == 0 {
		v = t
		goto i
	}
bR:
	dq = 0
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*int32)(unsafe.Add(a, uint32(hf+88)))
	if dr == dq {
		ds = dq
		goto bS
	}
	hg = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	ds = hg
bS:
	if ds == 0 {
		l = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
bQ:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if dn <= ha {
		t = dp
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = 16893068
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dn
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[2]))
	hd = Fn88(m, l0, hc, hb, 16842889, s)
	a = m.M
	t = hd
	goto T
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	hn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hn != 0 {
		goto b
	}
	dy = Fn344(m, l0)
	a = m.M
	if dy == 0 {
		goto bT
	}
	ho = Fn341(m, l0)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hp == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
bO:
	ag = 0
	ah = Fn122(m, l0, ag, ag, dt, du, hi)
	a = m.M
	if ah == ag {
		goto bV
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hk == 0 {
		v = ah
		goto i
	}
bV:
	dv = 0
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*int32)(unsafe.Add(a, uint32(hl+88)))
	if dw == dv {
		dx = dv
		goto bW
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	dx = hm
bW:
	if dx == 0 {
		l = ah
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	ht = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ht != 0 {
		goto b
	}
	dC = Fn341(m, l0)
	a = m.M
	if dC == 0 {
		goto b
	}
	u = 0
	aj = Fn122(m, l0, u, u, u, u, dC)
	a = m.M
	if aj == u {
		goto bX
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hu == 0 {
		v = aj
		goto i
	}
bX:
	dD = 0
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = *(*int32)(unsafe.Add(a, uint32(hv+88)))
	if dE == dD {
		dF = dD
		goto bY
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	dF = hw
bY:
	if dF == 0 {
		l = aj
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
bU:
	B = 0
	ai = Fn122(m, l0, B, B, B, dy, ho)
	a = m.M
	if ai == B {
		goto bZ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hq == 0 {
		v = ai
		goto i
	}
bZ:
	dz = 0
	hr = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = *(*int32)(unsafe.Add(a, uint32(hr+88)))
	if dA == dz {
		dB = dz
		goto b0
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dA+4)))
	dB = hs
b0:
	if dB == 0 {
		l = ai
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
}
func Fn252(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, aP, t, H, aQ, aR, dX, aS, aT, aU, aV, dY, dZ, d0, aW, aX int32
	var n, u, I, aY, aZ, d1, a0, a1, a2, a3, d2, d3, X, d4, d5, d6 int32
	var d7, a4, a5, a6, a7, a8, d8, d9, ea, Y, eb, a9, ec, ba, bb, bc int32
	var bd, ed, ee, ef, be, eg, bf, eh, bg, Z, ei, ej, o, bh, ek, bi int32
	var bj, el, em, en, aa, eo, bk, ep, bl, bm, bn, ab, eq, ac, bo, ad int32
	var bp, bq, v, br, er, bs, es, et, eu, ev, ew, c, w, ex, bt, ey int32
	var bu, ez, bv, eA, bw, eB, eC, eD, ae, eE, bx, eF, by, bz, bA, eG int32
	var eH, eI, af, eJ, bB, eK, bC, bD, ag, bE, bF, eL, eM, eN, ah, eO int32
	var bG, eP, bH, bI, bJ, ai, eQ, aj, bK, ak, bL, bM, x, bN, eR, eS int32
	var eT, eU, eV, d, y, eW, bO, eX, bP, eY, bQ, al, bR, eZ, bS, e0 int32
	var J, e1, z, K, bT, bU, e2, bV, bW, bX, bY, e3, e4, am, e5, e6 int32
	var e7, e8, bZ, e9, b0, fa, b1, fb, fc, fd, an, fe, b2, ff, b3, b4 int32
	var b5, b6, fg, fh, L, fi, N, fj, fk, fl, fm, b7, b8, fn, fo, fp int32
	var b9, ao, ca, fq, fr, fs, ap, ft, fu, fv, cb, e, cc, fw, cd, ce int32
	var fx, fy, fz, aq, fA, cf, fB, cg, ch, ci, ar, fC, as, cj, at, ck int32
	var cl, A, cm, fD, fE, fF, fG, fH, g, p, fI, cn, fJ, fK, fL, fM int32
	var co, fN, cp, fO, cq, fP, cr, cs, fQ, ct, fR, cu, O, fS, B, P int32
	var cv, cw, fT, cx, cy, cz, cA, fU, fV, fW, au, fX, fY, fZ, f0, f1 int32
	var f2, cB, f3, cC, f4, cD, f5, f6, f7, av, f8, cE, f9, cF, cG, cH int32
	var cI, C, Q, cJ, cK, ga, cL, cM, cN, cO, gb, gc, gd, cP, ge, i int32
	var cQ, cR, gf, gg, gh, aw, gi, gj, gk, cS, gl, cT, gm, cU, gn, cV int32
	var gp, cW, gq, gr, gs, ax, gt, cX, gu, cY, cZ, c0, ay, gv, az, c1 int32
	var aA, c2, c3, D, gw, gx, gy, gz, q, gA, E, c4, c5, c6, c7, R int32
	var c8, S, c9, T, gB, gC, da, db, gD, gE, dc, gF, gG, gH, gI, aB int32
	var dd, de, aC, aD, df, gJ, gK, dg, dh, gL, r, gM, F, di, dj, dk int32
	var dl, U, dm, V, dn, W, gN, s, gO, do, gP, gQ, dp, gR, gS, gT int32
	var gU, aE, dq, dr, aF, aG, ds, gV, aH, gW, dt, gX, b, gY, du, gZ int32
	var dv, g0, dw, g1, dx, g2, g3, g4, dy, g5, g6, g7, aI, g8, dz, g9 int32
	var dA, dB, dC, dD, ha, hb, dE, hc, dF, aJ, hd, he, hf, dG, dH, hg int32
	var hh, hi, dI, hj, dJ, hk, hl, hm, dK, hn, ho, hp, G, hq, dL, hr int32
	var hs, ht, hu, hv, hw, dM, hx, hy, f, dN, dO, hz, dP, dQ, hA, dR int32
	var dS, hB, hC, aK, hD, aL, hE, hF, hG, hH, dT, hI, hJ, hK, dU, hL int32
	var aM, dV, hM, hN, hO, aN, hP, hQ, j, dW, hR, h, hS, hT, k, l int32
	aO = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + 1
	if aP == 4000 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t != 0 {
		goto Z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dZ == 0 {
		goto aa
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = d0
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = k + -1
	return l
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, dY, 16891482)
	a = m.M
	goto s
Z:
	H = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aR = 8192
	if uint32(aQ+aR) < uint32(H) {
		aV = 0
		goto ab
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if dX != 0 {
		aT = 1
		aU = aQ
		goto ac
	}
	Fn4007(m, t)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aT = base.B2i32(uint32(H) <= uint32(aS+aR))
	aU = aS
ac:
	aV = aT & base.B2i32(uint32(aU+-16384) <= uint32(H))
ab:
	m.G0 = H
	if aV == 0 {
		goto s
	}
	goto r
aa:
	aW = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aX == 4000 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if u != 0 {
		goto ad
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != d4 {
		goto ae
	}
	d5 = Fn64(m, l0)
	a = m.M
	if d5 < 0 {
		goto v
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d6 != 0 {
		goto a
	}
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d7+X<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	a6 = 12
	a7 = *(*int32)(unsafe.Add(a, uint32(a4+a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	if a8 != d8 {
		Y = a8
		goto af
	}
	d9 = Fn64(m, l0)
	a = m.M
	if d9 < 0 {
		goto ag
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = ea
af:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(eb+Y<<2)))
	ec = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ec != 25 {
		ba = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	ba = a9
ah:
	bb = ba
ai:
	if bb == 0 {
		goto i
	}
	bc = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd + 1
	if bd == 4000 {
		goto aj
	}
	ed = Fn5331(m)
	a = m.M
	ee = Fn4006(m, ed, 1)
	a = m.M
	if ee == 0 {
		goto ak
	}
aj:
	Fn95(m, l0)
	a = m.M
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ef != 0 {
		o = 0
		goto l
	}
	be = l0 + 8
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = Fn165(m, l0)
	a = m.M
	if bf == 0 {
		goto m
	}
	eh = Fn70(m, l0, 11)
	a = m.M
	if eh == 0 {
		goto m
	}
	bg = Fn165(m, l0)
	a = m.M
	if bg == 0 {
		goto m
	}
	Z = Fn111(m, l0, bf, bg)
	a = m.M
	if Z == 0 {
		goto al
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ei == 0 {
		o = Z
		goto l
	}
al:
	ej = Fn4469(m)
	a = m.M
	if ej == 0 {
		o = Z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	o = 0
l:
	bh = l0 + 88
	ek = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ek + -1
	if o == 0 {
		goto i
	}
	bi = Fn242(m, l0)
	a = m.M
	if bi == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	el = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != el {
		aa = bj
		goto an
	}
	em = Fn64(m, l0)
	a = m.M
	if em < 0 {
		goto ao
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = en
an:
	eo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(eo+aa<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ep != 26 {
		bl = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	bl = bk
ap:
	bm = bl
aq:
	if bm == 0 {
		goto i
	}
	bn = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ab+-1 < bn {
		v = bn
		goto w
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = ab<<2 + eq + -4
	bo = ab
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bp+-4) < 3 {
		goto as
	}
	if bp != 0 {
		v = ad
		goto w
	}
as:
	bq = bo + -1
	if 0 < bq {
		ac = ac + -4
		bo = bq
		goto ar
	}
	v = ad
w:
	if v == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	er = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bs = 20
	es = *(*int32)(unsafe.Add(a, uint32(v+bs)))
	et = *(*int32)(unsafe.Add(a, uint32(v+24)))
	eu = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	if br != 0 {
		goto at
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ew, 16849810)
	a = m.M
	w = ev
x:
	if w == 0 {
		goto au
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex == 0 {
		cr = w
		goto y
	}
au:
	bt = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*int32)(unsafe.Add(a, uint32(ey+88)))
	if bu == bt {
		bv = bt
		goto av
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	bv = ez
av:
	if bv == 0 {
		al = w
		goto z
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	hT = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = hT + -1
	l = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d2, 16891482)
	a = m.M
	goto u
ad:
	I = m.G0
	aY = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aZ = 8192
	if uint32(aY+aZ) < uint32(I) {
		a3 = 0
		goto aw
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if d1 != 0 {
		a1 = 1
		a2 = aY
		goto ax
	}
	Fn4007(m, u)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	a1 = base.B2i32(uint32(I) <= uint32(a0+aZ))
	a2 = a0
ax:
	a3 = a1 & base.B2i32(uint32(a2+-16384) <= uint32(I))
aw:
	m.G0 = I
	if a3 == 0 {
		goto u
	}
	goto t
c:
	hS = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = hS
	l = h
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	fS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fS == 0 {
		goto ay
	}
	k = O
	l = 0
	goto e
az:
	ct = l0 + 88
	fR = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if p != 0 {
		h = p
		goto c
	}
	O = cu
	goto A
y:
	cs = l0 + 88
	fQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fQ + -1
	h = cr
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e1 == 0 {
		goto aA
	}
	k = J
	l = 0
	goto e
a:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	J = e0 + -1
	goto B
z:
	bR = l0 + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if al == 0 {
		J = bS
		goto B
	}
	h = al
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bw != eB {
		ae = bw
		goto aB
	}
	eC = Fn64(m, l0)
	a = m.M
	if eC < 0 {
		goto aC
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = eD
aB:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(eE+ae<<2)))
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eF != 25 {
		by = 0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	by = bx
aD:
	bz = by
aE:
	if bz == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bA != eG {
		af = bA
		goto aF
	}
	eH = Fn64(m, l0)
	a = m.M
	if eH < 0 {
		goto aG
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = eI
aF:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(eJ+af<<2)))
	eK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if eK != 35 {
		bC = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	bC = bB
aH:
	bD = bC
aI:
	if bD == 0 {
		goto a
	}
	ag = Fn165(m, l0)
	a = m.M
	if ag == 0 {
		goto a
	}
	bE = Fn242(m, l0)
	a = m.M
	if bE == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != eL {
		ah = bF
		goto aJ
	}
	eM = Fn64(m, l0)
	a = m.M
	if eM < 0 {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = eN
aJ:
	eO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(eO+ah<<2)))
	eP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if eP != 26 {
		bH = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah + 1
	bH = bG
aL:
	bI = bH
aM:
	if bI == 0 {
		goto a
	}
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ai+-1 < bJ {
		x = bJ
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = ai<<2 + eQ + -4
	bK = ai
aN:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bL+-4) < 3 {
		goto aO
	}
	if bL != 0 {
		x = ak
		goto C
	}
aO:
	bM = bK + -1
	if 0 < bM {
		aj = aj + -4
		bK = bM
		goto aN
	}
	x = ak
C:
	if x == 0 {
		goto a
	}
	bN = 20
	eR = *(*int32)(unsafe.Add(a, uint32(x+bN)))
	eS = *(*int32)(unsafe.Add(a, uint32(x+24)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0+bN)))
	if ag != 0 {
		goto aP
	}
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, eV, 16849810)
	a = m.M
	y = eU
D:
	if y == 0 {
		goto aQ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eW == 0 {
		cr = y
		goto y
	}
aQ:
	bO = 0
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = *(*int32)(unsafe.Add(a, uint32(eX+88)))
	if bP == bO {
		bQ = bO
		goto aR
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = eY
aR:
	if bQ != 0 {
		goto v
	}
	al = y
	goto z
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = 0
	goto ai
m:
	*(*int32)(unsafe.Add(a, uint32(be))) = eg
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = 0
	goto aq
at:
	c = Fn5197(m, eu, 36)
	a = m.M
	if c == 0 {
		w = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+32))) = et
	*(*int32)(unsafe.Add(a, uint32(c+28))) = es
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+8))) = er
	*(*int32)(unsafe.Add(a, uint32(c+4))) = br
	w = c
	goto x
aC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = 0
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto aM
aP:
	d = Fn5197(m, eT, 36)
	a = m.M
	if d == 0 {
		y = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	*(*int32)(unsafe.Add(a, uint32(d+32))) = eS
	*(*int32)(unsafe.Add(a, uint32(d+28))) = eR
	*(*int32)(unsafe.Add(a, uint32(d+24))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a7
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bE
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ag
	y = d
	goto D
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = J + 1
	if J == 4000 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z != 0 {
		goto aS
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e4 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != e5 {
		goto aT
	}
	e6 = Fn64(m, l0)
	a = m.M
	if e6 < 0 {
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e7 != 0 {
		goto f
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e8+am<<2)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	b0 = 12
	fa = *(*int32)(unsafe.Add(a, uint32(bZ+b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+b0)))
	if b1 != fb {
		an = b1
		goto aU
	}
	fc = Fn64(m, l0)
	a = m.M
	if fc < 0 {
		goto aV
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = fd
aU:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(fe+an<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ff != 25 {
		b3 = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an + 1
	b3 = b2
aW:
	b4 = b3
aX:
	if b4 == 0 {
		goto j
	}
	b5 = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	if b6 == 4000 {
		goto aY
	}
	fg = Fn5331(m)
	a = m.M
	fh = Fn4006(m, fg, 1)
	a = m.M
	if fh == 0 {
		goto aZ
	}
aY:
	Fn95(m, l0)
	a = m.M
aZ:
	L = 0
	fi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fi != 0 {
		e = L
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != fj {
		goto H
	}
	fk = Fn64(m, l0)
	a = m.M
	if -1 < fk {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
I:
	e = 0
d:
	cc = l0 + 88
	fw = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fw + -1
	if e == 0 {
		goto j
	}
	cd = Fn242(m, l0)
	a = m.M
	if cd == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ce != fx {
		aq = ce
		goto a1
	}
	fy = Fn64(m, l0)
	a = m.M
	if fy < 0 {
		goto a2
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = fz
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(fA+aq<<2)))
	fB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fB != 26 {
		cg = 0
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq + 1
	cg = cf
a3:
	ch = cg
a4:
	if ch == 0 {
		goto j
	}
	ci = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar+-1 < ci {
		A = ci
		goto J
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = ar<<2 + fC + -4
	cj = ar
a5:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	ck = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ck+-4) < 3 {
		goto a6
	}
	if ck != 0 {
		A = at
		goto J
	}
a6:
	cl = cj + -1
	if 0 < cl {
		as = as + -4
		cj = cl
		goto a5
	}
	A = at
J:
	if A == 0 {
		goto f
	}
	cm = 20
	fD = *(*int32)(unsafe.Add(a, uint32(A+cm)))
	fE = *(*int32)(unsafe.Add(a, uint32(A+24)))
	fF = *(*int32)(unsafe.Add(a, uint32(l0+cm)))
	if e != 0 {
		goto a7
	}
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, fH, 16849732)
	a = m.M
	p = fG
K:
	if p == 0 {
		goto L
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fI != 0 {
		goto L
	}
	cn = l0 + 88
	fJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fJ + -1
	h = p
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, e3, 16891482)
	a = m.M
	goto F
aS:
	K = m.G0
	bT = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bU = 8192
	if uint32(bT+bU) < uint32(K) {
		bY = 0
		goto a8
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if e2 != 0 {
		bW = 1
		bX = bT
		goto a9
	}
	Fn4007(m, z)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bW = base.B2i32(uint32(K) <= uint32(bV+bU))
	bX = bV
a9:
	bY = bW & base.B2i32(uint32(bX+-16384) <= uint32(K))
a8:
	m.G0 = K
	if bY == 0 {
		goto F
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	fP = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = fP + -1
	l = 0
	goto e
L:
	co = 0
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = *(*int32)(unsafe.Add(a, uint32(fN+88)))
	if cp == co {
		cq = co
		goto ba
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	cq = fO
ba:
	if cq == 0 {
		goto az
	}
	goto G
f:
	fM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	O = fM + -1
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	fK = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if fK == 0 {
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fL != 0 {
		goto f
	}
	Fn243(m, l0)
	a = m.M
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b4 = 0
	goto aX
H:
	fm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(fm+N<<2)))
	b8 = 16
	fn = *(*int32)(unsafe.Add(a, uint32(b7+b8)))
	fo = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	fp = Fn70(m, l0, b8)
	a = m.M
	if fp == 0 {
		goto M
	}
	b9 = Fn210(m, l0)
	a = m.M
	if b9 == 0 {
		goto M
	}
	ao = Fn76(m, l0)
	a = m.M
	if ao == 0 {
		e = L
		goto d
	}
	ca = 20
	fq = *(*int32)(unsafe.Add(a, uint32(ao+ca)))
	fr = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	fs = *(*int32)(unsafe.Add(a, uint32(l0+ca)))
	ap = Fn3794(m, b9, 1, fo, fn, fq, fr, fs)
	a = m.M
	if ap == 0 {
		goto bb
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ft == 0 {
		e = ap
		goto d
	}
bb:
	fu = Fn4469(m)
	a = m.M
	if fu == 0 {
		e = ap
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto I
a0:
	fl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fl != 0 {
		e = L
		goto d
	}
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	fv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fv != 0 {
		e = L
		goto d
	}
	cb = Fn171(m, l0)
	a = m.M
	if cb != 0 {
		e = cb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto I
a2:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ch = 0
	goto a4
a7:
	g = Fn5197(m, fF, 36)
	a = m.M
	if g == 0 {
		p = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 10
	*(*int32)(unsafe.Add(a, uint32(g+32))) = fE
	*(*int32)(unsafe.Add(a, uint32(g+28))) = fD
	*(*int32)(unsafe.Add(a, uint32(g+24))) = e9
	*(*int32)(unsafe.Add(a, uint32(g+20))) = fa
	*(*int32)(unsafe.Add(a, uint32(g+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(g+4))) = e
	p = g
	goto K
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = O + 1
	if O == 4000 {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B != 0 {
		goto bc
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fV == 0 {
		goto bd
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = fW
b:
	dN = f + -1
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = dN
	dQ = dN
be:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	hA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hA != 0 {
		k = dQ
		l = 0
		goto e
	}
	dR = l0 + 88
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS + 1
	if dS == 4000 {
		goto bf
	}
	hB = Fn5331(m)
	a = m.M
	hC = Fn4006(m, hB, 1)
	a = m.M
	if hC == 0 {
		goto bg
	}
bf:
	Fn95(m, l0)
	a = m.M
bg:
	aK = 0
	hD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hD != 0 {
		j = aK
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != hE {
		goto P
	}
	hF = Fn64(m, l0)
	a = m.M
	if -1 < hF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
Q:
	j = 0
g:
	dW = l0 + 88
	hR = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = hR + -1
	if j != 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	h = 0
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, fU, 16891482)
	a = m.M
	goto O
bc:
	P = m.G0
	cv = *(*int32)(unsafe.Add(a, uint32(B+788)))
	cw = 8192
	if uint32(cv+cw) < uint32(P) {
		cA = 0
		goto bi
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if fT != 0 {
		cy = 1
		cz = cv
		goto bj
	}
	Fn4007(m, B)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(B+788)))
	cy = base.B2i32(uint32(P) <= uint32(cx+cw))
	cz = cx
bj:
	cA = cy & base.B2i32(uint32(cz+-16384) <= uint32(P))
bi:
	m.G0 = P
	if cA == 0 {
		goto O
	}
	goto N
bk:
	dO = l0 + 88
	hz = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = hz + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if b != 0 {
		h = b
		goto c
	}
	dQ = dP
	goto be
bd:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != fX {
		goto R
	}
	fY = Fn64(m, l0)
	a = m.M
	if -1 < fY {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = fZ
	goto b
R:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(f2+au<<2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cB+16)))
	cC = 12
	f4 = *(*int32)(unsafe.Add(a, uint32(cB+cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	if cD != f5 {
		av = cD
		goto bm
	}
	f6 = Fn64(m, l0)
	a = m.M
	if f6 < 0 {
		goto bn
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = f7
bm:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(f8+av<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if f9 != 25 {
		cF = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = av + 1
	cF = cE
bo:
	cG = cF
bp:
	if cG == 0 {
		goto S
	}
	cH = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI + 1
	if cI == 4000 {
		goto T
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C != 0 {
		goto bq
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f0 == 0 {
		goto R
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = f1
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g3 == 0 {
		goto br
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = g4
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cG = 0
	goto bp
U:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc == 0 {
		goto bs
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = gd + -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, gb, 16891482)
	a = m.M
	goto U
bq:
	Q = m.G0
	cJ = *(*int32)(unsafe.Add(a, uint32(C+788)))
	cK = 8192
	if uint32(cJ+cK) < uint32(Q) {
		cO = 0
		goto bt
	}
	ga = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if ga != 0 {
		cM = 1
		cN = cJ
		goto bu
	}
	Fn4007(m, C)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(C+788)))
	cM = base.B2i32(uint32(Q) <= uint32(cL+cK))
	cN = cL
bu:
	cO = cM & base.B2i32(uint32(cN+-16384) <= uint32(Q))
bt:
	m.G0 = Q
	if cO == 0 {
		goto U
	}
	goto T
bs:
	cP = l0 + 8
	ge = *(*int32)(unsafe.Add(a, uint32(cP)))
	i = Fn289(m, l0)
	a = m.M
	if i == 0 {
		goto bv
	}
	cQ = 12
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gf = *(*int32)(unsafe.Add(a, uint32(l0+cQ)))
	if cR != gf {
		aw = cR
		goto bw
	}
	gg = Fn64(m, l0)
	a = m.M
	if gg < 0 {
		goto bx
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = gh
bw:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi+aw<<2)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if gk != cQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aw + 1
V:
	cS = l0 + 88
	gl = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gl + -1
	gm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gm != 0 {
		f = cT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
by:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cW != gq {
		ax = cW
		goto bz
	}
	gr = Fn64(m, l0)
	a = m.M
	if gr < 0 {
		goto bA
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = gs
bz:
	gt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(gt+ax<<2)))
	gu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if gu != 26 {
		cY = 0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	cY = cX
bB:
	cZ = cY
bC:
	if cZ == 0 {
		goto S
	}
	c0 = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ay+-1 < c0 {
		D = c0
		goto W
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = ay<<2 + gv + -4
	c1 = ay
bD:
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(c2+-4) < 3 {
		goto bE
	}
	if c2 != 0 {
		D = aA
		goto W
	}
bE:
	c3 = c1 + -1
	if 0 < c3 {
		az = az + -4
		c1 = c3
		goto bD
	}
	D = aA
W:
	if D != 0 {
		goto bF
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = gw
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(cP))) = ge
	cU = l0 + 88
	gn = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = gn + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	gp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gp != 0 {
		f = cV
		goto b
	}
	goto by
bx:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto V
bA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cZ = 0
	goto bC
bF:
	gx = *(*int32)(unsafe.Add(a, uint32(D+24)))
	gy = *(*int32)(unsafe.Add(a, uint32(D+20)))
	if i != 0 {
		goto bG
	}
	q = 0
bH:
	gA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = Fn3727(m, q, gA)
	a = m.M
	if E == 0 {
		goto n
	}
	if q < 1 {
		goto n
	}
	c4 = q & 3
	c5 = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(i+c5)))
	if uint32(q) < uint32(c5) {
		dd = 0
		goto bI
	}
	c7 = 0
	R = c7
	c8 = c7
bJ:
	S = E + R
	c9 = 8
	T = c6 + R
	gB = *(*int32)(unsafe.Add(a, uint32(T)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(S+c9))) = gC
	da = 12
	db = 4
	gD = *(*int32)(unsafe.Add(a, uint32(T+db)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(S+da))) = gE
	dc = 16
	gF = *(*int32)(unsafe.Add(a, uint32(T+c9)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(S+dc))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(T+da)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(S+20))) = gI
	aB = c8 + db
	if q&2147483644 != aB {
		R = R + dc
		c8 = aB
		goto bJ
	}
	if c4 == 0 {
		goto n
	}
	dd = aB
bI:
	de = dd << 2
	aC = de + E + 8
	aD = c6 + de
	df = c4
bK:
	gJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = gK
	dg = 4
	dh = df + -1
	if dh != 0 {
		aC = aC + dg
		aD = aD + dg
		df = dh
		goto bK
	}
n:
	if E != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bL:
	if i != 0 {
		goto bM
	}
	r = 0
bN:
	gM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn3727(m, r, gM)
	a = m.M
	if F == 0 {
		goto o
	}
	if r < 1 {
		goto o
	}
	di = r & 3
	dj = 4
	dk = *(*int32)(unsafe.Add(a, uint32(i+dj)))
	if uint32(r) < uint32(dj) {
		dq = 0
		goto bO
	}
	dl = 0
	U = dl
	dm = dl
bP:
	V = F + U
	dn = 8
	W = dk + U
	gN = *(*int32)(unsafe.Add(a, uint32(W)))
	s = 4
	gO = *(*int32)(unsafe.Add(a, uint32(gN+s)))
	*(*int32)(unsafe.Add(a, uint32(V+dn))) = gO
	do = 12
	gP = *(*int32)(unsafe.Add(a, uint32(W+s)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+s)))
	*(*int32)(unsafe.Add(a, uint32(V+do))) = gQ
	dp = 16
	gR = *(*int32)(unsafe.Add(a, uint32(W+dn)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+s)))
	*(*int32)(unsafe.Add(a, uint32(V+dp))) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(W+do)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+s)))
	*(*int32)(unsafe.Add(a, uint32(V+20))) = gU
	aE = dm + s
	if r&2147483644 != aE {
		U = U + dp
		dm = aE
		goto bP
	}
	if di == 0 {
		goto o
	}
	dq = aE
bO:
	dr = dq << 2
	aF = dr + F + 8
	aG = dk + dr
	ds = di
bQ:
	gV = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = 4
	gW = *(*int32)(unsafe.Add(a, uint32(gV+aH)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = gW
	dt = ds + -1
	if dt != 0 {
		aF = aF + aH
		aG = aG + aH
		ds = dt
		goto bQ
	}
o:
	if F != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bR:
	gX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn5197(m, gX, 36)
	a = m.M
	if b == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = gx
	*(*int32)(unsafe.Add(a, uint32(b+28))) = gy
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f4
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	*(*int32)(unsafe.Add(a, uint32(b+4))) = E
bS:
	if b == 0 {
		goto X
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gY != 0 {
		goto X
	}
	du = l0 + 88
	gZ = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = gZ + -1
	h = b
	goto c
bG:
	gz = *(*int32)(unsafe.Add(a, uint32(i)))
	q = gz
	goto bH
bM:
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	r = gL
	goto bN
X:
	dv = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*int32)(unsafe.Add(a, uint32(g0+88)))
	if dw == dv {
		dx = dv
		goto bT
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	dx = g1
bT:
	if dx == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = g2
	goto b
br:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dy != g5 {
		aI = dy
		goto bU
	}
	g6 = Fn64(m, l0)
	a = m.M
	if g6 < 0 {
		goto bV
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = g7
bU:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(g8+aI<<2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if g9 != 25 {
		dA = 0
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI + 1
	dA = dz
bW:
	dB = dA
bX:
	if dB == 0 {
		goto bY
	}
	dC = l0 + 88
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD + 1
	if dD == 4000 {
		goto bZ
	}
	ha = Fn5331(m)
	a = m.M
	hb = Fn4006(m, ha, 1)
	a = m.M
	if hb == 0 {
		goto b0
	}
bZ:
	Fn95(m, l0)
	a = m.M
b0:
	dE = l0 + 60
	hc = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hc != 0 {
		goto h
	}
	dF = l0 + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	Fn308(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF))) = aJ
	hd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hd != 0 {
		goto h
	}
	he = Fn289(m, l0)
	a = m.M
	if he == 0 {
		goto Y
	}
	hf = Fn70(m, l0, 12)
	a = m.M
	if hf == 0 {
		goto Y
	}
	dG = l0 + 88
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH + 1
	if dH == 4000 {
		goto b1
	}
	hg = Fn5331(m)
	a = m.M
	hh = Fn4006(m, hg, 1)
	a = m.M
	if hh == 0 {
		goto b2
	}
b1:
	Fn95(m, l0)
	a = m.M
b2:
	hi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hi != 0 {
		goto k
	}
	dI = l0 + 92
	hj = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hj == 0 {
		goto k
	}
	dJ = l0 + 8
	hk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Fn309(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hl == 0 {
		goto k
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hm != 0 {
		goto k
	}
	Fn308(m, l0)
	a = m.M
k:
	dK = l0 + 88
	hn = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = hn + -1
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	ho = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ho != 0 {
		goto h
	}
	hp = Fn165(m, l0)
	a = m.M
	if hp == 0 {
		goto p
	}
	G = Fn70(m, l0, 11)
	a = m.M
	if G == 0 {
		goto p
	}
	hq = Fn66(m, 1, 23, l0)
	a = m.M
	if hq == 0 {
		goto p
	}
	dL = 0
	hr = *(*int32)(unsafe.Add(a, _consts[2]))
	hs = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ht = *(*int32)(unsafe.Add(a, uint32(G+16)))
	hu = *(*int32)(unsafe.Add(a, uint32(G+20)))
	hv = *(*int32)(unsafe.Add(a, uint32(G+24)))
	Fn198(m, l0, hr, hs, ht, hu, hv, 17030818, dL)
	a = m.M
	hw = Fn4469(m)
	a = m.M
	if hw == dL {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	dM = l0 + 88
	hx = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = hx + -1
bY:
	hy = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = hy
	goto b
bV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dB = 0
	goto bX
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	goto h
P:
	hH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(hH+aL<<2)))
	hI = *(*int32)(unsafe.Add(a, uint32(dT+16)))
	hJ = *(*int32)(unsafe.Add(a, uint32(dT+12)))
	hK = Fn70(m, l0, 25)
	a = m.M
	if hK == 0 {
		goto q
	}
	dU = Fn307(m, l0)
	a = m.M
	if dU == 0 {
		goto q
	}
	hL = Fn70(m, l0, 26)
	a = m.M
	if hL == 0 {
		goto q
	}
	aM = Fn76(m, l0)
	a = m.M
	if aM == 0 {
		j = aK
		goto g
	}
	dV = 20
	hM = *(*int32)(unsafe.Add(a, uint32(aM+dV)))
	hN = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	hO = *(*int32)(unsafe.Add(a, uint32(l0+dV)))
	aN = Fn3777(m, dU, hJ, hI, hM, hN, hO)
	a = m.M
	if aN == 0 {
		goto b3
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hP == 0 {
		j = aN
		goto g
	}
b3:
	hQ = Fn4469(m)
	a = m.M
	if hQ == 0 {
		j = aN
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto Q
bh:
	hG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hG != 0 {
		j = aK
		goto g
	}
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL
	goto Q
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, a9, ap, o, p, ba, aq, j, D, E, F, G, bb, bc, bd int32
	var H, I, q, J, K, g, ar, L, be, as, bf, c, bg, bh, bi, at int32
	var N, bj, au, O, bk, av, P, bl, aw, Q, bm, ax, R, bn, ay, S int32
	var bo, az, T, bp, aA, U, bq, aB, V, br, aC, W, bs, aD, X, bt int32
	var aE, Y, bu, aF, e, aG, aH, bv, bw, bx, by, k, aI, d, bz, r int32
	var bA, s, bB, aJ, t, bC, Z, i, aK, aL, aM, aN, aa, aO, aP, aQ int32
	var ab, aR, aS, bD, l, n, u, bE, bF, bG, f, ac, ad, v, ae, af int32
	var ag, w, aT, x, y, bH, bI, bJ, bK, aU, ah, z, aV, ai, aj, ak int32
	var A, aW, B, C, bL, aX, al, bM, bN, aY, aZ, a0, am, a1, a2, an int32
	var a3, bO, ao, a4, a5, h int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, a6, a7 int64
	_, _ = bh, bF
	a8 = m.G0
	b = a8 - 32
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+2704)))
	if a9 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2+2692))) = 2
f:
	h = 1
c:
	m.G0 = b + 32
	return h
r:
	ap = 0
	o = l1 + -6
	if o < 1 {
		j = ap
		goto j
	}
	p = ap
s:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	switch ba + -9 {
	case 0, 3, 23:
		goto t
	default:
	case 26:
		j = p
		goto j
	}
g:
	a2 = 1
	if l1 < a2 {
		h = a2
		goto c
	}
	an = l0
	a3 = l1
u:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = bO + -9
	if 26 < uint32(ao) {
		goto v
	}
	if int32(1)<<(uint(ao)%32)&8388617 != 0 {
		goto w
	}
	if int32(1)<<(uint(ao)%32)&67108882 != 0 {
		goto f
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2+2692))) = 2
	goto f
j:
	if o <= j {
		goto g
	}
	D = j
	E = j + 7
	F = 0
x:
	G = l0 + D
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(G+4))))
	if bb^1768189795|(bc^26478) != 0 {
		goto k
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	switch bd + -58 {
	case 0, 3:
		goto y
	default:
	}
k:
	am = 1
	a1 = D + am
	if a1 != o {
		D = a1
		E = E + am
		F = F + am
		goto x
	}
	goto g
t:
	aq = p + 1
	if o != aq {
		p = aq
		goto s
	}
	goto g
y:
	H = F
	I = E
z:
	q = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J == 9 {
		goto l
	}
	if J == 32 {
		goto l
	}
	K = H
	g = 0
	ar = J
A:
	L = ar & 255
	be = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[4])))
	if be&7 != 0 {
		goto m
	}
	if uint32(L+-45) < 2 {
		goto m
	}
	if L != 95 {
		goto B
	}
m:
	as = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j+l0+8+K))))
	K = K + as
	g = g + as
	ar = bf
	goto A
l:
	a0 = 1
	H = H + a0
	I = I + a0
	goto z
B:
	if uint32(q+g) <= uint32(q) {
		goto k
	}
	c = Fn2579(m, g+1)
	a = m.M
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+32))) = 15
		bg = *(*int32)(unsafe.Add(a, _consts[1]))
		bh = Fn1228(m, bg)
		a = m.M
		h = 0
		goto c
	}
	if g == 0 {
		goto C
	}
	base.MemoryCopy(m, c, q, g)
C:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(bi)
	at = b + 23
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 0 {
		goto D
	}
	e = b + 19
a:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	aH = 16980459
	bv = *(*int32)(unsafe.Add(a, uint32(b)+19))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bv^761689205|(bw^56) == aG {
		d = aH
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+19))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+23))))
	if bx^761689205|(by^11576) == 0 {
		d = aH
		goto b
	}
	k = 16983278
	bP = *(*int64)(unsafe.Add(a, uint32(b)+19))
	if bP == 13842226097709420 {
		d = k
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bR = *(*int64)(unsafe.Add(a, uint32(b+22)))
	if bQ^4122262847859159913|(bR^13841997588084781) == 0 {
		d = k
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(b+27))))
	if bS^7598805588527510377|(bT^3222894) == 0 {
		d = k
		goto b
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+19))
	if bU == 3256433957804466540 {
		d = k
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bW = *(*int64)(unsafe.Add(a, uint32(b+22)))
	if bV^4122262847859159913|(bW^3256433729294841901) == 0 {
		d = k
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+19))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b+27))))
	if bX^7598805588527510377|(bY^758197614) == 0 {
		goto E
	}
	aI = c
F:
	d = aI
b:
	if c == d {
		f = c
		goto n
	}
	Fn2582(m, c)
	a = m.M
	if d&3 == 0 {
		i = d
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bz != 0 {
		goto G
	}
	n = d - d
H:
	u = Fn2579(m, n+1)
	a = m.M
	if u != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2+32))) = 15
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = Fn1228(m, bE)
	a = m.M
	h = 0
	goto c
D:
	if N == 95 {
		au = 45
		goto J
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[5]))))
	au = bj
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(au)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if O == 0 {
		e = b + 20
		goto a
	}
	if O == 95 {
		av = 45
		goto K
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[5]))))
	av = bk
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(av)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if P == 0 {
		e = b + 21
		goto a
	}
	if P == 95 {
		aw = 45
		goto L
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	aw = bl
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(aw)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if Q == 0 {
		e = b + 22
		goto a
	}
	if Q == 95 {
		ax = 45
		goto M
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))))
	ax = bm
M:
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(ax)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if R == 0 {
		e = at
		goto a
	}
	if R == 95 {
		ay = 45
		goto N
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))))
	ay = bn
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(ay)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if S == 0 {
		e = b + 24
		goto a
	}
	if S == 95 {
		az = 45
		goto O
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))))
	az = bo
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(az)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if T == 0 {
		e = b + 25
		goto a
	}
	if T == 95 {
		aA = 45
		goto P
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))))
	aA = bp
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aA)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if U == 0 {
		e = b + 26
		goto a
	}
	if U == 95 {
		aB = 45
		goto Q
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[5]))))
	aB = bq
Q:
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(aB)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if V == 0 {
		e = b + 27
		goto a
	}
	if V == 95 {
		aC = 45
		goto R
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))))
	aC = br
R:
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aC)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if W == 0 {
		e = b + 28
		goto a
	}
	if W == 95 {
		aD = 45
		goto S
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[5]))))
	aD = bs
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aD)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	if X == 0 {
		e = b + 29
		goto a
	}
	if X == 95 {
		aE = 45
		goto T
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))))
	aE = bt
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aE)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if Y == 0 {
		e = b + 30
		goto a
	}
	if Y == 95 {
		aF = 45
		goto U
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	aF = bu
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aF)
	e = b + 31
	goto a
E:
	aI = 16983278
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(l2+2692))) = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l2+2700)))
	if ac != 0 {
		goto V
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v == 0 {
		x = ad
		y = v
		goto h
	}
	if v != ad&255 {
		x = ad
		y = v
		goto h
	}
	ae = f + 1
	af = 16980460
W:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if w == 0 {
		x = ag
		y = w
		goto h
	}
	aT = 1
	if w == ag&255 {
		ae = ae + aT
		af = af + aT
		goto W
	}
	x = ag
	y = w
h:
	if y-x&255 == 0 {
		goto o
	}
	bH = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, f)
	a = m.M
	if bH != 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2+2284)))
	Fn490(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+2696))) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if bJ != 0 {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2+2724)))
	if bK == 0 {
		goto p
	}
X:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == 0 {
		goto p
	}
	Fn2582(m, aU)
	a = m.M
p:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = a6
	Fn2582(m, f)
	a = m.M
	h = 0
	goto c
I:
	if n == 0 {
		goto Y
	}
	base.MemoryCopy(m, u, d, n)
Y:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(u+n))) = uint8(bG)
	f = u
	goto n
e:
	n = l - d
	goto H
d:
	aK = i + -5
	aL = i + -4
Z:
	aM = 4
	aN = aK + aM
	aa = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = aa
		goto Z
	}
	aQ = aN
	ab = aa
aa:
	aR = 1
	aS = aQ + aR
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bD != 0 {
		aQ = aS
		ab = ab + aR
		goto aa
	}
	l = aS
	goto e
G:
	r = d + 1
	if r&3 == 0 {
		i = r
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bA == 0 {
		l = r
		goto e
	}
	s = d + 2
	if s&3 == 0 {
		i = s
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bB == 0 {
		l = s
		goto e
	}
	aJ = 3
	t = d + aJ
	if t&aJ == 0 {
		i = t
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bC == 0 {
		l = t
		goto e
	}
	Z = d + 4
	if Z&3 != 0 {
		l = Z
		goto e
	}
	i = Z
	goto d
V:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if z == 0 {
		B = ah
		C = z
		goto i
	}
	if z != ah&255 {
		B = ah
		C = z
		goto i
	}
	aV = 1
	ai = ac + aV
	aj = f + aV
ab:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if A == 0 {
		B = ak
		C = A
		goto i
	}
	aW = 1
	if A == ak&255 {
		ai = ai + aW
		aj = aj + aW
		goto ab
	}
	B = ak
	C = A
i:
	if C-B&255 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+2708))) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bL = m.G0
	aX = 16
	al = bL - aX
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b
	Fn485(m, l2, 16964831, 0, l1, b)
	a = m.M
	m.G0 = al + aX
	Fn2582(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+2696))) = 1
	bM = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if bM != 0 {
		goto ad
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2+2724)))
	if bN == 0 {
		goto q
	}
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY == 0 {
		goto q
	}
	Fn2582(m, aY)
	a = m.M
q:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = a7
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l2+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = a7
	h = aZ
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l2+2700))) = f
	goto f
ac:
	Fn2582(m, f)
	a = m.M
	goto f
w:
	a4 = 1
	a5 = a3 + -1
	if a5 != 0 {
		an = an + a4
		a3 = a5
		goto u
	}
	h = a4
	goto c
}
func Fn730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bE, s, F, bF, ao, ap, aq, bG, bH, bI, ar, as, B, at, au, bJ int32
	var bK, bL, bM, G, l, H, av, aw, N, ax, ay, az, aA, n, aB, aC int32
	var x, b, h, o, aD, bN, O, d, aE, bO, bP, aF, P, i, aG, bQ int32
	var bR, bS, aH, e, I, bT, aI, bU, Q, aJ, aK, aL, bV, C, bW, aM int32
	var R, t, aN, S, J, bX, bY, bZ, aO, f, K, b0, b1, aP, b2, T int32
	var aQ, aR, D, aS, aT, aU, aV, b3, U, V, aW, aX, W, aY, c, g int32
	var k, aZ, j, a0, b4, b5, b6, b7, u, a1, b8, a2, a3, a4, v, X int32
	var a5, a6, a7, y, a8, b9, a9, ba, Y, Z, ca, bb, bc, bd, z, aa int32
	var ab, cb, be, ac, cc, bf, bg, ad, cd, bh, bi, bj, ae, bk, bl, ce int32
	var A, bm, af, ag, cf, bn, ah, cg, bo, ai, bp, bq, br, bs, ch, ci int32
	var cj, bt, bu, bv, ck, E, aj, bw, bx, cl, cm, cn, co, cp, p, q int32
	var r, by, bz, ak, al, bA, bB, am, an, w, bC, bD, L, cq int32
	_, _, _ = bP, cb, cp
	bE = m.G0
	s = bE - 464
	m.G0 = s
	F = l0 + 24
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bF + 1
	if l1 != 0 {
		goto v
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if aq == ao {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bG != 0 {
		x = ao
		goto c
	}
w:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, ap, bI, 16896653)
	a = m.M
	b = bH
g:
	if b != 0 {
		goto x
	}
	L = 0
h:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cq + -1
	m.G0 = s + 464
	return L
x:
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h != 0 {
		goto y
	}
	o = Fn2328(m, 19573120)
	a = m.M
	if o != 0 {
		goto z
	}
	w = 0
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bC {
		L = w
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	if bD != 0 {
		L = w
		goto h
	}
	Fn2323(m, b)
	a = m.M
	L = w
	goto h
c:
	b = x
	goto g
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ar == 19608672 {
		goto A
	}
	if ar != 19637168 {
		goto B
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < as {
		x = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = as + 1
	b = l1
	goto g
B:
	B = Fn591(m, l1)
	a = m.M
	if B != 0 {
		goto C
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, _consts[8]))
	bK = Fn4473(m, au, bJ)
	a = m.M
	if bK == at {
		x = at
		goto c
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, au, bM, 16903895)
	a = m.M
	b = bL
	goto g
C:
	G = 0
	l = Fn1692(m, G)
	a = m.M
	if l == G {
		n = G
		goto d
	}
	H = Fn1709(m, l, B)
	a = m.M
	if H != 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		n = G
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	N = 0
	if aw == N {
		az = N
		aA = l
		goto k
	}
	n = N
d:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		x = n
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		x = n
		goto c
	}
	Fn2323(m, B)
	a = m.M
	x = n
	goto c
k:
	Fn2323(m, aA)
	a = m.M
	n = az
	goto d
D:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(ax <= 1073741823) {
		n = l
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		n = l
		goto d
	}
	az = l
	aA = H
	goto k
y:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 11 {
		goto E
	}
	if 48806446 < uint32(h) {
		goto F
	}
	aE = Fn2579(m, h*44)
	a = m.M
	if aE != 0 {
		i = aE
		goto l
	}
F:
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = Fn1228(m, bO)
	a = m.M
	w = 0
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(o+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+28))) = 19690960
	aD = 19690976
	*(*int32)(unsafe.Add(a, uint32(o+20))) = aD
	*(*int32)(unsafe.Add(a, uint32(o+16))) = aD
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bN
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	w = o
	goto e
m:
	if an == s+16 {
		w = am
		goto e
	}
	Fn2582(m, an)
	a = m.M
	w = am
	goto e
n:
	al = ak
	bA = by
G:
	Fn519(m, al)
	a = m.M
	bB = bA + -1
	if bB != 0 {
		al = al + 44
		bA = bB
		goto G
	}
	am = bz
	an = ak
	goto m
b:
	if p <= 0 {
		am = q
		an = r
		goto m
	}
	by = p
	bz = q
	ak = r
	goto n
o:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto p
	}
	Fn2323(m, E)
	a = m.M
p:
	cl = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	cp = Fn4454(m, co, 16920725, s)
	a = m.M
	p = aj
	q = cn
	r = i
	goto b
q:
	ck = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn4467(m, ck, bu)
	a = m.M
	by = bt
	bz = 0
	ak = i
	goto n
H:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cj, 16883941)
	a = m.M
	p = h
	q = ci
	r = i
	goto b
r:
	j = Fn2328(m, 19573120)
	a = m.M
	if j != 0 {
		goto I
	}
	p = c
	q = 0
	r = g
	goto b
l:
	aG = b + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&2 == 0 {
		aH = aG
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aH = bS
J:
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bT == 19575216 {
		goto K
	}
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
L:
	aI = 0
	bU = Fn524(m, e, i, aI)
	a = m.M
	if bU == aI {
		goto M
	}
	E = e
	aj = 0
	goto o
E:
	aF = s + 16
	if 1 <= h {
		i = aF
		goto l
	}
	P = 0
	c = P
	g = aF
	k = P
	aZ = P
	goto r
f:
	bW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == bW {
		goto N
	}
	bt = 1
	bu = 16857207
	bv = 19583328
	goto q
K:
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(i))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	aL = 8
	bV = *(*int32)(unsafe.Add(a, uint32(e+aL)))
	*(*int32)(unsafe.Add(a, uint32(i+aL))) = bV
	C = 1
	goto f
M:
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		C = Q
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		C = Q
		goto f
	}
	Fn2323(m, e)
	a = m.M
	C = Q
	goto f
N:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if h == 1 {
		W = aM
		aY = C
		goto s
	}
	R = aM
	t = i
	aN = C
	S = 4
	J = 1
P:
	bX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if bY&2 == 0 {
		aO = aG
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aO = bZ
Q:
	f = *(*int32)(unsafe.Add(a, uint32(aO+S)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b0 != 19575216 {
		goto R
	}
	if 1073741823 < K {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
S:
	*(*int32)(unsafe.Add(a, uint32(t+44))) = f + 16
	*(*int32)(unsafe.Add(a, uint32(t+48))) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(t+52))) = b1
	D = aN
i:
	aS = 16876232
	aT = 19583620
	aU = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if R^2147483647 < aU {
		U = aS
		V = aT
		goto t
	}
	aV = aU + R
	if aV^2147483647 < d {
		U = aS
		V = aT
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == b3 {
		goto T
	}
	U = 16857207
	V = 19583328
t:
	bt = J + 1
	bu = U
	bv = V
	goto q
s:
	if W <= -1 {
		goto H
	}
	c = h
	g = i
	k = W
	aZ = base.B2i32(aY == 0)
	goto r
U:
	W = aW
	aY = D
	goto s
R:
	if 1073741823 < K {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
V:
	aP = 0
	b2 = Fn524(m, f, t+44, aP)
	a = m.M
	if b2 != aP {
		E = f
		aj = J
		goto o
	}
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		D = T
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		D = T
		goto i
	}
	Fn2323(m, f)
	a = m.M
	D = T
	goto i
T:
	aW = aV + d
	aX = J + 1
	if h != aX {
		R = aW
		t = t + 44
		aN = D
		S = S + 4
		J = aX
		goto P
	}
	goto U
I:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(j+24))) = a0
	if -1 < k {
		goto W
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b5, 16883995)
	a = m.M
	v = b4
j:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = v
	if v != 0 {
		goto X
	}
	X = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		p = c
		q = X
		r = g
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		p = c
		q = X
		r = g
		goto b
	}
	Fn2323(m, j)
	a = m.M
	p = c
	q = X
	r = g
	goto b
W:
	if k == 0 {
		v = 19690960
		goto j
	}
	if !(uint32(k) < 2147483631) {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, b7, 16905618)
		a = m.M
		v = b6
		goto j
	}
	u = Fn2589(m, k+17)
	a = m.M
	if u == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19575216
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = a1 + 1
Z:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = k
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+k+16))) = uint8(b8)
	a3 = u
aa:
	a4 = a3
ab:
	v = a4
	goto j
Y:
	a2 = Fn4493(m)
	a = m.M
	if a2 != 0 {
		a3 = a2
		goto aa
	}
	a4 = 0
	goto ab
X:
	a7 = 16
	y = v + a7
	*(*int32)(unsafe.Add(a, uint32(j+20))) = y
	*(*int32)(unsafe.Add(a, uint32(j+a7))) = y
	a8 = 8
	b9 = *(*int32)(unsafe.Add(a, uint32(v+a8)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b9
	*(*int32)(unsafe.Add(a, uint32(j+a8))) = k
	a9 = base.B2i32(uint32(k) < 1048576) | aZ
	if a9&1 != 0 {
		Y = a0
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, ba)
	a = m.M
	Y = ba
ac:
	if d == 0 {
		goto ad
	}
	if c < 1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if Z == 0 {
		goto ae
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, y, ca, Z)
ae:
	bb = 1
	if c == bb {
		goto a
	}
	bc = y + Z
	if c == 2 {
		bj = bb
		ae = bc
		goto af
	}
	bd = c + -1
	z = g + 96
	aa = 0
	ab = bc
ag:
	cb = base.B2i32(d == 0)
	if d == 0 {
		goto ah
	}
	base.MemoryCopy(m, ab, O, d)
ah:
	be = ab + d
	ac = *(*int32)(unsafe.Add(a, uint32(z+-44)))
	if ac == 0 {
		goto ai
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z+-52)))
	base.MemoryCopy(m, be, cc, ac)
ai:
	bf = be + ac
	if d == 0 {
		goto aj
	}
	base.MemoryCopy(m, bf, O, d)
aj:
	bg = bf + d
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z+-8)))
	base.MemoryCopy(m, bg, cd, ad)
ak:
	bh = bg + ad
	bi = aa + 2
	if bd&-2 != bi {
		z = z + 88
		aa = bi
		ab = bh
		goto ag
	}
	if bd&1 == 0 {
		goto a
	}
	bj = aa + 3
	ae = bh
af:
	if d == 0 {
		goto al
	}
	base.MemoryCopy(m, ae, O, d)
al:
	bk = g + bj*44
	bl = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if bl == 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	base.MemoryCopy(m, ae+d, ce, bl)
a:
	if a9&1 != 0 {
		goto u
	}
	if Y != 0 {
		goto am
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if c < 1 {
		goto a
	}
	if c == 1 {
		bp = 0
		bq = y
		goto an
	}
	A = g
	bm = 0
	af = y
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ag == 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, af, cf, ag)
ap:
	bn = af + ag
	ah = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if ah == 0 {
		goto aq
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A+44)))
	base.MemoryCopy(m, bn, cg, ah)
aq:
	bo = bn + ah
	ai = bm + 2
	if c&2147483646 != ai {
		A = A + 88
		bm = ai
		af = bo
		goto ao
	}
	if c&1 == 0 {
		goto a
	}
	bp = ai
	bq = bo
an:
	br = g + bp*44
	bs = *(*int32)(unsafe.Add(a, uint32(br+8)))
	if bs == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(br)))
	base.MemoryCopy(m, bq, ch, bs)
	goto a
u:
	p = c
	q = j
	r = g
	goto b
am:
	Fn5299(m, Y)
	a = m.M
	goto u
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cH, b, cI, cJ, cK, cL, cM, cN, W, cO, aM, cP, aN, cQ, aO, aP int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aQ, c2, c3, aR, aS int32
	var j, A, c4, aT, aU, aV, aW, aX, c5, X, Y, aY, c6, B, aZ, a0 int32
	var C, a1, a2, d, c7, c8, k, c9, da, db, a3, g, dc, a4, a5, a6 int32
	var dd, Z, h, l, aa, de, a7, a8, ab, ac, a9, ba, bb, ad, bc, bd int32
	var be, D, bf, df, bg, dg, bh, bi, bj, dh, bk, bl, ae, af, di, bm int32
	var ag, ah, E, ai, dj, dk, aj, n, ak, dl, bn, bo, al, am, bp, bq int32
	var br, an, bs, bt, bu, F, bv, dm, bw, dn, bx, by, bz, do, bA, bB int32
	var ao, ap, dp, bC, aq, ar, bD, G, s, bE, as, bF, H, at, bG, I int32
	var au, bH, J, av, bI, K, aw, bJ, bK, L, ax, bL, ay, bM, az, bN int32
	var aA, dq, dr, N, bO, ds, dt, bP, v, O, P, o, du, bQ, bR, bS int32
	var dv, bT, bU, dw, bV, bW, p, q, r, bX, Q, bY, bZ, b0, b1, t int32
	var b2, b3, dx, R, dy, dz, dA, aB, aC, b4, b5, aD, b6, b7, dB, b8 int32
	var b9, S, ca, dC, cb, cc, dD, aE, w, aF, dE, cd, ce, T, cf, cg int32
	var u, ch, ci, U, cj, ck, aG, cl, cm, dF, cn, dG, dH, aH, co, dI int32
	var cp, dJ, cq, x, dK, dL, cr, V, cs, ct, cu, cv, dM, cw, cx, cy int32
	var dN, dO, c int32
	var y, cz, e, f, z, aI, aJ, cA, cB, cC, cD, cE, cF, i, aK, aL int64
	var cG int64
	_, _, _, _, _, _, _ = cL, cT, cW, c0, db, dr, dv
	cH = m.G0
	b = cH - 96
	m.G0 = b
	if l1 != 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	cK = *(*int32)(unsafe.Add(a, _consts[12]))
	cL = Fn4454(m, cK, 16926044, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 96
	return c
C:
	cM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cM != 19610276 {
		cN = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, cN, 16845910)
		a = m.M
		c = -1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(W+38))))
	if cO != 1 {
		aN = 0
		goto D
	}
	aM = -1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(W+aM))))
	aN = base.B2i32(uint32((cP+aM)&255) < 3)
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	switch aP {
	case 0:
		goto G
	case 1, 3, 5, 7, 8, 9, 18:
		goto H
	case 2, 6, 11, 12, 13, 14, 17:
		goto I
	case 4, 16:
		goto J
	default:
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, c1, 16893424)
	a = m.M
	c = -1
	goto a
E:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if -1 < aP {
		goto F
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	cT = Fn4454(m, cS, 16855731, cR)
	a = m.M
	c = -1
	goto a
H:
	aQ = b + 68
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	if l1 != 0 {
		goto K
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	d = -1
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c7 == 0 {
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c8, 16906583)
	a = m.M
	c = -1
	goto a
I:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = Fn4454(m, cZ, 16788317, cY)
	a = m.M
	c = -1
	goto a
J:
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cX, 16868829)
	a = m.M
	c = -1
	goto a
G:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	cW = Fn4454(m, cV, 16897466, cU)
	a = m.M
	c = -1
	goto a
K:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+84)))
	aR = c3 & 16777216
	if aR != 0 {
		j = l1
		goto p
	}
	aS = Fn509(m, l1)
	a = m.M
	if aS != 0 {
		j = aS
		goto p
	}
	d = -1
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(A) {
		goto M
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	C = c4 * (1 - A&3)
e:
	if aR != 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	d = C
	goto o
M:
	aT = 3
	aU = int32(uint32(A) >> (uint(aT) % 32))
	aV = A & aT
	aW = 1 - aV
	aX = aU<<2 + j
	c5 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	X = c5
	Y = aX + 4
	aY = aU + -1
N:
	if 4 <= uint32(X) {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	B = c6 | X<<30
	aZ = aY + -1
	if 0 < aZ {
		X = B
		Y = Y + -4
		aY = aZ
		goto N
	}
	if B < 0 {
		goto O
	}
	C = B * aW
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aW
	C = -1
	goto e
O:
	if uint32(aV) < 2 {
		goto g
	}
	a0 = -2147483648
	if B == a0 {
		C = a0
		goto e
	}
	goto g
L:
	k = cQ & -2
	c9 = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if !(c9 <= d) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		da = *(*int32)(unsafe.Add(a, _consts[3]))
		db = Fn4454(m, da, 16871681, b+16)
		a = m.M
		c = -1
		goto a
	}
	a3 = 8
	g = *(*int32)(unsafe.Add(a, uint32(k+a3)))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+80))) = -1
	dc = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = dc
	a4 = 92
	a5 = *(*int32)(unsafe.Add(a, uint32(k+a4)))
	a6 = a5 + 16
	*(*int32)(unsafe.Add(a, uint32(b+88))) = a6
	dd = *(*int32)(unsafe.Add(a, uint32(a5+a3)))
	*(*int32)(unsafe.Add(a, uint32(b+a4))) = a6 + dd
	if 536870911 < uint32(g) {
		goto q
	}
	Z = g << 2
	h = Fn2579(m, Z)
	a = m.M
	if h == 0 {
		goto q
	}
	if g == 0 {
		goto r
	}
	if Z == 0 {
		goto r
	}
	base.MemoryFill(m, h, int32(255), Z)
r:
	l = *(*int32)(unsafe.Add(a, uint32(b+88)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if uint32(aa) <= uint32(l) {
		ah = 0
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch int32(uint32(de)>>3)&15 + -11 {
	case 0:
		D = 1
		goto i
	case 1:
		goto P
	case 2, 3:
		goto Q
	default:
	}
	D = 0
i:
	bf = b + 84
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = df + D
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bh = b + 76
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bi
	if uint32(dg) < 248 {
		goto R
	}
	bj = -1
S:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bj
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bk = b + 88
	bl = 1
	ae = l + bl
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + dh<<(uint(bl)%32)&14 + 2
	if uint32(aa) <= uint32(ae) {
		goto s
	}
	af = ae
T:
	di = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if di <= -1 {
		goto s
	}
	bm = 1
	ag = af + bm
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	if uint32(aa) <= uint32(ag) {
		ah = bm
		goto h
	}
	af = ag
	goto T
U:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ds = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	dt = *(*int32)(unsafe.Add(a, uint32(bO)))
	y = *(*int64)(unsafe.Add(a, uint32((ds-dt&1073741822)<<2+N+-512)))
	cz = y + 2
	bP = -1
	v = 0
	O = bP
	P = 16896842
	e = -1
	o = bP
V:
	du = *(*int32)(unsafe.Add(a, uint32(h+v<<2)))
	if du != aA {
		p = O
		q = P
		i = e
		r = o
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(N+v<<3)))
	if f|y < 0 {
		goto d
	}
	z = y
W:
	if f < z {
		z = z >> 3
		goto W
	}
	if z == 0 {
		cD = f
		goto X
	}
	aI = f
	aJ = z
Y:
	bQ = 7
	bR = base.I32_wrap_i64(aJ) & bQ
	bS = base.I32_wrap_i64(aI) & bQ
	switch bS {
	case 0:
		goto d
	default:
	case 3:
		goto Z
	case 4:
		goto t
	}
	if bR != bS {
		goto d
	}
t:
	cA = 3
	cB = aI >> (uint(cA) % 64)
	cC = aJ >> (uint(cA) % 64)
	if cC != 0 {
		aI = cB
		aJ = cC
		goto Y
	}
	cD = cB
X:
	if cD != 0 {
		goto d
	}
	dv = base.B2i32(e < f)
	if e < f {
		goto aa
	}
	cE = e
ab:
	if e < f {
		goto ac
	}
	bT = o
ad:
	p = 0
	q = P
	i = cE
	r = bT
c:
	bX = v + 1
	if bX != g {
		v = bX
		O = p
		P = q
		e = i
		o = r
		goto V
	}
	Fn2582(m, N)
	a = m.M
	Fn2582(m, h)
	a = m.M
	if p != 0 {
		goto ae
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if Q < 1 {
		goto j
	}
	bY = Q & 3
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b0 = 0
	if uint32(Q) < 4 {
		b4 = b0
		b5 = b0
		goto af
	}
	b1 = 0
	t = bZ + 52
	b2 = b1
	b3 = b1
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(t+-12)))
	R = 1
	dy = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	dz = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = b2 + base.B2i32(dx == R) + base.B2i32(dy == R) + base.B2i32(dz == R) + base.B2i32(dA == R)
	aC = b3 + 4
	if Q&2147483644 != aC {
		t = t + 16
		b2 = aB
		b3 = aC
		goto ag
	}
	if bY == 0 {
		S = aB
		goto ah
	}
	b4 = aB
	b5 = aC
af:
	aD = b5<<2 + bZ + 40
	b6 = b4
	b7 = bY
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	b8 = b6 + base.B2i32(dB == 1)
	b9 = b7 + -1
	if b9 != 0 {
		aD = aD + 4
		b6 = b8
		b7 = b9
		goto ai
	}
	S = b8
ah:
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	if S == 1 {
		goto aj
	}
	ca = 16835006
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	dC = 0
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	cc = b + 48
	dD = m.G0
	aE = dD - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cc
	w = Fn3324(m, 16832261, cc)
	a = m.M
	if w != 0 {
		goto al
	}
	U = -1
k:
	m.G0 = aE + 16
	if U != 0 {
		c = -1
		goto a
	}
	cj = k + 48
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck < 1 {
		goto j
	}
	aG = 40
	cl = 0
	cm = ck
am:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cn = dF + aG
	dG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dG != 1 {
		aH = cm
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 19619645
	dH = *(*int32)(unsafe.Add(a, uint32(cj)))
	aH = dH
an:
	co = cl + 1
	if co < aH {
		aG = aG + 4
		cl = co
		cm = aH
		goto am
	}
j:
	if aN != 0 {
		goto ao
	}
	aK = y
ap:
	if aK <= i {
		goto aq
	}
	aL = aK
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cp = dI + 32
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = dJ + -4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	if aL&7 != 2 {
		goto as
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(dL+92)))
	V = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = x & -2
	if cs == 19619644 {
		goto at
	}
	ct = cs
au:
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct
	if V == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto b
	}
	Fn2323(m, V)
	a = m.M
b:
	cG = int64(uint64(aL) >> 3)
	if i < cG {
		aL = cG
		goto ar
	}
aq:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dN = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy+28))) = dN&-2 + r<<1 + 128
	c = cx
	goto a
u:
	Fn2582(m, h)
	a = m.M
	c = -1
	goto a
av:
	N = Fn1554(m, k, g)
	a = m.M
	if N != 0 {
		goto U
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	dq = *(*int32)(unsafe.Add(a, _consts[3]))
	dr = Fn4454(m, dq, 16871638, b+32)
	a = m.M
	goto u
w:
	if uint32(aA) <= 2147483646 {
		goto av
	}
	goto v
x:
	L = bJ
	ax = h + bK<<2
	bL = bD
aw:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay < L {
		goto ax
	}
	bM = L
ay:
	if ay < d {
		goto az
	}
	az = bM
aA:
	bN = bL + -1
	if bN != 0 {
		L = az
		ax = ax + 4
		bL = bN
		goto aw
	}
	aA = az
	goto w
aB:
	if bD == 0 {
		aA = K
		goto w
	}
	bJ = K
	bK = aw
	goto x
q:
	c = -1
	goto a
y:
	if g == 0 {
		goto v
	}
	bD = g & 3
	if 4 <= uint32(g) {
		goto aC
	}
	bJ = 2147483647
	bK = 0
	goto x
aD:
	if ah == 0 {
		goto y
	}
	E = -1
aE:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == E {
		aj = E
		goto z
	}
	if ai == -1 {
		aj = E
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(h+dj<<1&-4))) = ai
	dk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = dk
z:
	n = *(*int32)(unsafe.Add(a, uint32(b+88)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if uint32(ak) <= uint32(n) {
		ar = 0
		goto l
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch int32(uint32(dl)>>3)&15 + -11 {
	case 0:
		F = 1
		goto m
	case 1:
		goto aF
	case 2, 3:
		goto aG
	default:
	}
	F = 0
m:
	bv = b + 84
	dm = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dm + F
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bx = b + 76
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = by
	if uint32(dn) < 248 {
		goto aH
	}
	bz = -1
aI:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bz
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bA = b + 88
	bB = 1
	ao = n + bB
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao
	*(*int32)(unsafe.Add(a, uint32(bx))) = by + do<<(uint(bB)%32)&14 + 2
	if uint32(ak) <= uint32(ao) {
		goto A
	}
	ap = ao
aJ:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if dp <= -1 {
		goto A
	}
	bC = 1
	aq = ap + bC
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq
	if uint32(ak) <= uint32(aq) {
		ar = bC
		goto l
	}
	ap = aq
	goto aJ
h:
	goto aD
P:
	D = 2
	goto i
Q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	a8 = a7 & 63
	if a7&64 == 0 {
		ad = a8
		goto aK
	}
	ab = 6
	ac = l + 2
	a9 = a8
aL:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bb = int32(int64(ba&63<<(uint(ab)%32)) | int64(a9))
	if ba&64 != 0 {
		ab = ab + 6
		ac = ac + 1
		a9 = bb
		goto aL
	}
	ad = bb
aK:
	bc = 1
	bd = int32(uint32(ad) >> (uint(bc) % 32))
	if ad&bc != 0 {
		goto aM
	}
	be = bd
aN:
	D = be
	goto i
aM:
	be = 0 - bd
	goto aN
R:
	bj = bg
	goto S
s:
	ah = 1
	goto h
aO:
	if ar != 0 {
		E = aj
		goto aE
	}
	goto y
l:
	goto aO
aF:
	F = 2
	goto m
aG:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bo = bn & 63
	if bn&64 == 0 {
		an = bo
		goto aP
	}
	al = 6
	am = n + 2
	bp = bo
aQ:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	br = int32(int64(bq&63<<(uint(al)%32)) | int64(bp))
	if bq&64 != 0 {
		al = al + 6
		am = am + 1
		bp = br
		goto aQ
	}
	an = br
aP:
	bs = 1
	bt = int32(uint32(an) >> (uint(bs) % 32))
	if an&bs != 0 {
		goto aR
	}
	bu = bt
aS:
	F = bu
	goto m
aR:
	bu = 0 - bt
	goto aS
aH:
	bz = bw
	goto aI
A:
	ar = 1
	goto l
aC:
	G = 2147483647
	s = h
	bE = 0
aT:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as < G {
		goto aU
	}
	bF = G
aV:
	if as < d {
		goto aW
	}
	H = bF
aX:
	at = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if at < H {
		goto aY
	}
	bG = H
aZ:
	if at < d {
		goto a0
	}
	I = bG
a1:
	au = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if au < I {
		goto a2
	}
	bH = I
a3:
	if au < d {
		goto a4
	}
	J = bH
a5:
	av = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if av < J {
		goto a6
	}
	bI = J
a7:
	if av < d {
		goto a8
	}
	K = bI
a9:
	aw = bE + 4
	if g&536870908 != aw {
		G = K
		s = s + 16
		bE = aw
		goto aT
	}
	goto aB
aU:
	bF = as
	goto aV
aW:
	H = G
	goto aX
aY:
	bG = at
	goto aZ
a0:
	I = H
	goto a1
a2:
	bH = au
	goto a3
a4:
	J = I
	goto a5
a6:
	bI = av
	goto a7
a8:
	K = J
	goto a9
ax:
	bM = ay
	goto ay
az:
	az = L
	goto aA
d:
	if -1 < O {
		p = O
		q = P
		i = e
		r = o
		goto c
	}
	if 1 < uint64(cz) {
		goto ba
	}
	bU = -1
	switch base.I32_wrap_i64(cz) {
	default:
	case 1:
		p = bU
		q = 16883083
		i = e
		r = o
		goto c
	}
	p = bU
	q = 16911498
	i = e
	r = o
	goto c
Z:
	if bR == 4 {
		goto d
	}
	goto t
aa:
	cE = f
	goto ab
ac:
	bT = v
	goto ad
ba:
	cF = f + 2
	if 1 < uint64(cF) {
		goto bb
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1:
		bV = 16883108
		goto B
	}
	bW = 16904921
bc:
	p = 1
	q = bW
	i = e
	r = o
	goto c
B:
	bW = bV
	goto bc
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&7<<2)+uint32(_consts[14])))
	bV = dw
	goto B
ae:
	dO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dO, q)
	a = m.M
	c = -1
	goto a
aj:
	ca = 17038680
	goto ak
al:
	aF = 0
	dE = *(*int32)(unsafe.Add(a, _consts[13]))
	if cb != 0 {
		goto bd
	}
	cd = dE
be:
	ce = 0
	T = Fn3700(m, w, cd, dC, ce, ce)
	a = m.M
	if T != 0 {
		goto bf
	}
	u = -1
n:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		U = u
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		U = u
		goto k
	}
	Fn2323(m, w)
	a = m.M
	U = u
	goto k
bf:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		u = aF
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		u = aF
		goto n
	}
	Fn2323(m, T)
	a = m.M
	u = aF
	goto n
bd:
	cd = cb
	goto be
ao:
	aK = y >> 3
	goto ap
as:
	if x&1 != 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	cw = dM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto b
	}
	Fn2323(m, x)
	a = m.M
	goto b
at:
	ct = dK
	goto au
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, bI, bJ, bK, bL, ai, j, bM, bN, bO, A, aj, k, d, e, ak int32
	var bP, bQ, B, b, bR, bS, bT, al, bU, bV, C, bW, bX, D, am, bY int32
	var E, bZ, b0, F, l, an, b1, b2, b3, f, b4, ao, ap, b5, b6, i int32
	var b7, b8, b9, aq, ar, G, as, H, n, I, at, o, au, av, ca, aw int32
	var ax, ay, cb, az, c, J, aA, aB, cc, aC, cd, aD, aE, ce, K, aF int32
	var L, aG, N, p, O, aH, q, aI, aJ, cf, aK, aL, aM, P, aN, aO int32
	var cg, aP, ch, aQ, aR, ci, Q, aS, R, aT, S, r, T, aU, s, aV int32
	var aW, cj, aX, aY, aZ, U, a0, a1, ck, a2, cl, a3, a4, cm, V, a5 int32
	var W, a6, X, t, Y, a7, u, a8, a9, ba, bb, bc, bd, cn, be, co int32
	var bf, cp, bg, v, bh, bi, bj, bk, bl, w, bm, cq, bn, bo, bp, bq int32
	var cr, x, br, cs, bs, bt, bu, bv, ct, y, bw, cu, bx, by, bz, bA int32
	var cv, bB, g, h, bC, cw, cx, bD int32
	var z, bE, cy, Z, aa, bF, cz, ab, ac, bG, cA, ad, ae, bH, cB, af int64
	var ag int64
	_, _ = bK, bO
	if l0 == 0 {
		goto o
	}
	ah = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if bJ&ah != 0 {
		goto p
	}
o:
	bK = 0
	bL = m.G0
	ai = 16
	j = bL - ai
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j))) = 16937622
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 2350
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	bO = Fn4459(m, bM, bN, 16855515, j)
	a = m.M
	m.G0 = j + ai
	return -1
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = 3
	k = A & aj
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[15]))))
	e = int32(uint32(A) >> (uint(aj) % 32))
	if e == 0 {
		B = ah
		goto q
	}
	if 572662311 < uint32(A) {
		goto r
	}
	ak = 2
	bP = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ak)%32)+l0+8)))
	bQ = base.I32_div_u_s(e*30+d-base.I32_clz(bP)+1, d)
	B = bQ + base.B2i32(k == ak)
q:
	z = base.I64_extend_i32_u(d)
	if l2 != 0 {
		goto s
	}
	b = B
t:
	if l4 == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bR) < 120 {
		goto v
	}
	if b == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if bS-bT < b {
		goto d
	}
c:
	if l5 == 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aq = b9
x:
	ar = aq + b
	if e == 0 {
		goto y
	}
	G = 0
	as = ar
	H = G
	n = G
	bE = 0
z:
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+n<<2))))
	I = H + 30
	at = as
	Z = cy<<(uint(base.I64_extend_i32_u(H))%64) | bE
A:
	o = at + -1
	au = base.I32_wrap_i64(Z & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(au) < 10 {
		goto B
	}
	av = 87
C:
	ca = av + au
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ca)
	aw = I - d
	aa = int64(uint64(Z) >> (uint(z) % 64))
	if n < e+-1 {
		goto D
	}
	ax = base.B2i32(aa != 0)
E:
	if ax != 0 {
		I = aw
		at = o
		Z = aa
		goto A
	}
	ay = n + 1
	if ay != e {
		as = o
		H = aw
		n = ay
		bE = aa
		goto z
	}
	y = o
F:
	if l2 != 0 {
		goto G
	}
	bz = y
H:
	bA = 0
	if k != 2 {
		g = bA
		h = bA
		goto a
	}
	cv = 45
	*(*uint8)(unsafe.Add(a, uint32(bz+-1))) = uint8(cv)
	bB = 0
	g = bB
	h = bB
a:
	if l4 == 0 {
		goto I
	}
	bC = l4 + 20
	cw = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cw + b
e:
	bD = 0
J:
	return bD
f:
	if l2 != 0 {
		goto K
	}
	bu = x
L:
	bv = 1
	if k != 2 {
		g = bv
		h = c
		goto a
	}
	ct = 45
	*(*uint8)(unsafe.Add(a, uint32(bu+-1))) = uint8(ct)
	g = bv
	h = c
	goto a
g:
	if l2 != 0 {
		goto M
	}
	bp = w
N:
	bq = 1
	if k != 2 {
		g = bq
		h = c
		goto a
	}
	cr = 45
	*(*uint16)(unsafe.Add(a, uint32(bp+-2))) = uint16(cr)
	g = bq
	h = c
	goto a
h:
	if l2 != 0 {
		goto O
	}
	bk = v
P:
	bl = 1
	if k != 2 {
		g = bl
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk+-4))) = 45
	g = bl
	h = c
	goto a
Q:
	bg = a5 + -4
	*(*int32)(unsafe.Add(a, uint32(bg))) = 48
	v = bg
	goto h
R:
	bf = aS + -2
	cp = 48
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(cp)
	w = bf
	goto g
S:
	be = aF + -1
	co = 48
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(co)
	x = be
	goto f
y:
	bd = ar + -1
	cn = 48
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cn)
	y = bd
	goto F
i:
	switch az + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	if l4 == 0 {
		goto V
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if a0&32 == 0 {
		goto W
	}
	if a0&64 != 0 {
		goto X
	}
	a1 = 28
Y:
	a2 = U + a1
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	V = a2 + cl<<2
j:
	a5 = V + b<<2
	if e == 0 {
		goto Q
	}
	W = 0
	a6 = a5
	X = W
	t = W
	bH = 0
aa:
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+t<<2))))
	Y = X + 30
	a7 = a6
	af = cB<<(uint(base.I64_extend_i32_u(X))%64) | bH
ab:
	u = a7 + -4
	a8 = base.I32_wrap_i64(af & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(a8) < 10 {
		goto ac
	}
	a9 = 87
ad:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_extend8_s(a9 + a8)
	ba = Y - d
	ag = int64(uint64(af) >> (uint(z) % 64))
	if t < e+-1 {
		goto ae
	}
	bb = base.B2i32(ag != 0)
af:
	if bb != 0 {
		Y = ba
		a7 = u
		af = ag
		goto ab
	}
	bc = t + 1
	if bc != e {
		a6 = u
		X = ba
		t = bc
		bH = ag
		goto aa
	}
	v = u
	goto h
w:
	cb = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	az = cb
	c = 0
	goto i
r:
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, b8, 16800341)
	a = m.M
	return -1
s:
	b = B + 2
	goto t
u:
	if l5 == 0 {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = *(*int32)(unsafe.Add(a, uint32(l5+256)))
	if C == 0 {
		D = l5
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l5+264)))
	if bW == 0 {
		goto ah
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C+20)))
	D = bX
k:
	am = 0
	bY = Fn778(m, l5, b)
	a = m.M
	if bY < am {
		l = am
		goto ai
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5+256)))
	if E == 0 {
		F = l5
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l5+264)))
	if bZ == 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = b0
l:
	l = F + (bV - D)
ai:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	if l != 0 {
		aq = l
		goto x
	}
	return -1
d:
	al = -1
	bU = Fn3247(m, l4, b, 120)
	a = m.M
	if bU != al {
		goto c
	}
	bD = al
	goto J
v:
	if b == 0 {
		goto c
	}
	goto d
ag:
	if b != 0 {
		goto ak
	}
	i = 19697544
b:
	if i != 0 {
		goto al
	}
	return -1
ah:
	D = C + 16
	goto k
aj:
	F = E + 16
	goto l
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	az = int32(uint32(b7)>>2) & 7
	c = i
	goto i
ak:
	an = 1
	if !(-1 < b) {
		b1 = 0
		b2 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, b2, 16782917)
		a = m.M
		i = b1
		goto b
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(an))%32)))) {
		b3 = Fn4493(m)
		a = m.M
		i = b3
		goto b
	}
	f = Fn2589(m, 20+an*(b+1))
	a = m.M
	if f == 0 {
		b4 = Fn4493(m)
		a = m.M
		i = b4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19646544
	ao = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ao {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ao + 1
am:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	ap = f + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5&-256 | 4 | 64 | 32
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+20+b))) = uint8(b6)
	i = f
	goto b
B:
	av = 48
	goto C
D:
	ax = base.B2i32(d <= G-d+I)
	goto E
U:
	if l4 == 0 {
		goto an
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	aN = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if aN&32 == 0 {
		goto ao
	}
	if aN&64 != 0 {
		goto ap
	}
	aO = 28
aq:
	aP = P + aO
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	Q = aP + ch<<1
m:
	aS = Q + b<<1
	if e == 0 {
		goto R
	}
	R = 0
	aT = aS
	S = R
	r = R
	bG = 0
as:
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+r<<2))))
	T = S + 30
	aU = aT
	ad = cA<<(uint(base.I64_extend_i32_u(S))%64) | bG
at:
	s = aU + -2
	aV = base.I32_wrap_i64(ad & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(aV) < 10 {
		goto au
	}
	aW = 87
av:
	cj = base.I32_extend8_s(aW + aV)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(cj)
	aX = T - d
	ae = int64(uint64(ad) >> (uint(z) % 64))
	if r < e+-1 {
		goto aw
	}
	aY = base.B2i32(ae != 0)
ax:
	if aY != 0 {
		T = aX
		aU = s
		ad = ae
		goto at
	}
	aZ = r + 1
	if aZ != e {
		aT = s
		S = aX
		r = aZ
		bG = ae
		goto as
	}
	w = s
	goto g
T:
	if l4 == 0 {
		goto ay
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	aA = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if aA&32 == 0 {
		goto az
	}
	if aA&64 != 0 {
		goto aA
	}
	aB = 28
aB:
	aC = J + aB
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	K = aC + cd
n:
	aF = K + b
	if e == 0 {
		goto S
	}
	L = 0
	aG = aF
	N = L
	p = L
	bF = 0
aD:
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+p<<2))))
	O = N + 30
	aH = aG
	ab = cz<<(uint(base.I64_extend_i32_u(N))%64) | bF
aE:
	q = aH + -1
	aI = base.I32_wrap_i64(ab & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(aI) < 10 {
		goto aF
	}
	aJ = 87
aG:
	cf = aJ + aI
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cf)
	aK = O - d
	ac = int64(uint64(ab) >> (uint(z) % 64))
	if p < e+-1 {
		goto aH
	}
	aL = base.B2i32(ac != 0)
aI:
	if aL != 0 {
		O = aK
		aH = q
		ab = ac
		goto aE
	}
	aM = p + 1
	if aM != e {
		aG = q
		N = aK
		p = aM
		bF = ac
		goto aD
	}
	x = q
	goto f
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aD&32 == 0 {
		goto aJ
	}
	if aD&64 != 0 {
		goto aK
	}
	aE = 28
aL:
	K = c + aE
	goto n
az:
	cc = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aC = cc
	goto aC
aA:
	aB = 20
	goto aB
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = ce
	goto n
aK:
	aE = 20
	goto aL
aF:
	aJ = 48
	goto aG
aH:
	aL = base.B2i32(d <= L-d+O)
	goto aI
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ&32 == 0 {
		goto aM
	}
	if aQ&64 != 0 {
		goto aN
	}
	aR = 28
aO:
	Q = c + aR
	goto m
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aP = cg
	goto ar
ap:
	aO = 20
	goto aq
aM:
	ci = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Q = ci
	goto m
aN:
	aR = 20
	goto aO
au:
	aW = 48
	goto av
aw:
	aY = base.B2i32(d <= R-d+T)
	goto ax
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a3&32 == 0 {
		goto aP
	}
	if a3&64 != 0 {
		goto aQ
	}
	a4 = 28
aR:
	V = c + a4
	goto j
W:
	ck = *(*int32)(unsafe.Add(a, uint32(U+28)))
	a2 = ck
	goto Z
X:
	a1 = 20
	goto Y
aP:
	cm = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = cm
	goto j
aQ:
	a4 = 20
	goto aR
ac:
	a9 = 48
	goto ad
ae:
	bb = base.B2i32(d <= W-d+Y)
	goto af
O:
	bh = v + -8
	*(*int32)(unsafe.Add(a, uint32(bh))) = 48
	if l1 == 8 {
		goto aS
	}
	bi = 98
aT:
	if l1 == 16 {
		goto aU
	}
	bj = bi
aV:
	*(*int32)(unsafe.Add(a, uint32(v+-4))) = bj
	bk = bh
	goto P
aS:
	bi = 111
	goto aT
aU:
	bj = 120
	goto aV
M:
	bm = w + -4
	cq = 48
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(cq)
	if l1 == 8 {
		goto aW
	}
	bn = 98
aX:
	if l1 == 16 {
		goto aY
	}
	bo = bn
aZ:
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(bo)
	bp = bm
	goto N
aW:
	bn = 111
	goto aX
aY:
	bo = 120
	goto aZ
K:
	br = x + -2
	cs = 48
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(cs)
	if l1 == 8 {
		goto a0
	}
	bs = 98
a1:
	if l1 == 16 {
		goto a2
	}
	bt = bs
a3:
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(bt)
	bu = br
	goto L
a0:
	bs = 111
	goto a1
a2:
	bt = 120
	goto a3
G:
	bw = y + -2
	cu = 48
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cu)
	if l1 == 8 {
		goto a4
	}
	bx = 98
a5:
	if l1 == 16 {
		goto a6
	}
	by = bx
a7:
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(by)
	bz = bw
	goto H
a4:
	bx = 111
	goto a5
a6:
	by = 120
	goto a7
I:
	if g == 0 {
		cx = *(*int32)(unsafe.Add(a, uint32(l6)))
		*(*int32)(unsafe.Add(a, uint32(l6))) = cx + b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto e
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, d, w, dP, a2, ab, ac, a3, a4, a5, ad, a6, dQ, a7, ae, af int32
	var dR, ag, dS, ah, x, a8, ai, dT, dU, a9, dV, ba, aj, dW, dX, bb int32
	var bc, dY, ak, al, dZ, d0, d1, d2, bd, am, o, d3, d4, be, bf, d5 int32
	var an, bg, d6, ao, bh, bi, bj, L, bk, ap, bl, bm, bn, bo, bp, g int32
	var aq, d7, bq, N, d8, O, br, P, bs, bt, Q, bu, bv, bw, R, bx int32
	var S, by, bz, T, bA, bB, bC, d9, ea, U, bD, eb, bE, ec, C, ed int32
	var ee, ef, bF, bG, bH, eg, eh, ei, ej, ar, bI, bJ, bK, bL, as, ek int32
	var el, k, at, au, em, bM, en, bN, eo, bO, bP, bQ, ep, D, V, av int32
	var eq, bR, er, W, aw, bS, bT, bU, E, ax, bV, bW, es, ay, az, aA int32
	var aB, et, bX, p, bY, l, bZ, h, b0, b1, b2, eu, b3, b4, ev, aC int32
	var b5, b6, aD, b7, b8, b9, ca, ew, X, cb, cc, cd, ex, ey, ez, ce int32
	var eA, eB, cf, t, f, cg, ch, aE, b, eC, u, eD, ci, cj, y, eE int32
	var ck, cl, eF, cm, eG, cn, co, eH, cp, aF, cq, cr, cs, eI, v, ct int32
	var cu, cv, aG, cw, z, cx, cy, i, cz, cA, eJ, F, eK, cB, cC, A int32
	var eL, cD, cE, eM, cF, eN, cG, cH, eO, cI, cJ, cK, cL, cM, aH, cN int32
	var aI, eP, eQ, eR, G, cO, cP, cQ, cR, cS, e, j, cT, cU, eS, H int32
	var eT, cV, cW, B, eU, cX, cY, eV, cZ, eW, c0, c1, eX, c2, c3, c4 int32
	var c5, c6, aJ, c7, aK, eY, eZ, e0, I, c8, c9, da, db, dc, dd, de int32
	var aL, e1, df, e2, dg, dh, Y, di, dj, dk, aM, dl, dm, aN, dn, do int32
	var dp, dq, dr, ds, aO, e3, e4, n, aP, aQ, e5, dt, e6, du, e7, dv int32
	var dw, dx, e8, J, Z, aR, e9, dy, fa, aa, aS, dz, dA, dB, K, aT int32
	var dC, dD, fb, aU, aV, aW, aX, fc, dE, q, dF, r, aY, dG, dH, s int32
	var aZ, dI, fd, dJ, a0, fe, a1, ff, fg, dK, dL, dM, dN, fh, fi, c int32
	_, _, _, _, _ = dY, d3, eH, eO, eX
	dO = m.G0
	d = dO - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 19614240 {
		ag = w
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if dP&536870912 != 0 {
		ag = w
		goto w
	}
	a2 = 19614240
	ab = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if ab != 0 {
		goto ab
	}
	ac = w
ac:
	if ac != a2 {
		goto ad
	}
	af = 1
x:
	if af == 0 {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ag = dR
w:
	dS = *(*int32)(unsafe.Add(a, uint32(ag+108)))
	if dS != 797 {
		goto y
	}
	ah = 0
	if l1 == l0 {
		c = ah
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if x == 0 {
		c = ah
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a8 != 0 {
		C = l2
		goto d
	}
	ai = 1
	dT = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if dT != 0 {
		C = ai
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if dU != 0 {
		C = ai
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	dV = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	if x != dV {
		C = ai
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+4))))
	if ba == 3 {
		goto ae
	}
	aj = 1
	dW = base.I32_div_s(aj<<(uint(ba)%32), int32(2))
	dX = base.I32_div_s(dW<<(uint(aj)%32), int32(3))
	if x <= dX {
		C = aj
		goto d
	}
ae:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if bb == 0 {
		goto af
	}
	Fn1942(m, bb, 3, l0, l1, 0)
	a = m.M
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bc == 19614240 {
		goto ag
	}
	dY = Fn2866(m, bc, 19614240)
	a = m.M
ag:
	ak = l1 + 24
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(al+5))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(al+4))))
	d1 = base.I32_div_u_s(int32(2)<<(uint(d0)%32), int32(3))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(al+6))))
	if d2 != 0 {
		goto ah
	}
	bd = 12
ai:
	am = int32(int64(int32(1)<<(uint(dZ)%32))+int64(d1*bd)) + 20
	o = Fn2579(m, am)
	a = m.M
	if o != 0 {
		goto aj
	}
	d3 = Fn4493(m)
	a = m.M
ak:
	if o != 0 {
		goto al
	}
	c = -1
a:
	m.G0 = d + 32
	return c
i:
	c = -1
	goto a
z:
	fi = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, fi, 16891189)
	a = m.M
	goto i
A:
	dp = d + 24
	dq = d + 16
	dr = d + 12
	ds = d + 20
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aO == 19614240 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if e3&536870912 != 0 {
		goto j
	}
	e4 = Fn2866(m, aO, 19614240)
	a = m.M
	if e4 != 0 {
		goto j
	}
	dF = 0
am:
	if dF != 0 {
		goto an
	}
	c = 0
	goto a
y:
	X = -1
	if l1 != 0 {
		goto ao
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if cd == cb {
		goto ap
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	if ex != 0 {
		cf = cb
		goto B
	}
ap:
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, cc, ez, 16896653)
	a = m.M
	t = ey
C:
	if t == 0 {
		c = X
		goto a
	}
	f = Fn591(m, t)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto D
	}
	Fn2323(m, t)
	a = m.M
D:
	if f == 0 {
		c = X
		goto a
	}
	aE = Fn592(m, f)
	a = m.M
	if aE == 0 {
		goto E
	}
	if l2 == 1 {
		goto aq
	}
	b = aE
ar:
	eC = m.G0
	u = eC - 16
	m.G0 = u
	eD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eD != 19646544 {
		goto as
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ci != -1 {
		cr = ci
		goto F
	}
as:
	cj = Fn2347(m, b)
	a = m.M
	if cj != -1 {
		cr = cj
		goto F
	}
	y = Fn4477(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	if eE == ck {
		goto at
	}
	Fn4456(m, y)
	a = m.M
	v = -1
e:
	m.G0 = u + 16
	if v == 0 {
		goto au
	}
	if v < 1 {
		goto av
	}
	if l3 != 0 {
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	if cu != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	cS = Fn592(m, f)
	a = m.M
	if cS != 0 {
		b = cS
		goto ar
	}
E:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto G
	}
	Fn2323(m, f)
	a = m.M
G:
	aL = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*int32)(unsafe.Add(a, uint32(e1+88)))
	if df == aL {
		dg = aL
		goto ax
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(df+4)))
	dg = e2
ax:
	if dg != 0 {
		goto ay
	}
	dh = aL
az:
	c = dh
	goto a
l:
	af = ae
	goto x
ab:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if a5 < 1 {
		ae = a4
		goto l
	}
	ad = ab + 16
	a6 = a5
aA:
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dQ == a2 {
		goto aB
	}
	a7 = a6 + -1
	if a7 == 0 {
		ae = a4
		goto l
	}
	ad = ad + 4
	a6 = a7
	goto aA
aC:
	ae = 0
	goto l
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac+128)))
	if a3 != 0 {
		ac = a3
		goto ac
	}
	goto aC
aB:
	af = 1
	goto x
d:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+4))))
	ef = base.I32_div_s(int32(2)<<(uint(ee)%32), int32(3))
	if x <= ef {
		ar = x
		goto aD
	}
	bF = base.I32_div_s((a8+x)*3+1, int32(2))
	bG = 8
	if bG < bF {
		goto aE
	}
	bH = bG
aF:
	eg = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+6))))
	ei = Fn1988(m, l0, (32-base.I32_clz(bH+-1))&255, base.B2i32(eh != 0))
	a = m.M
	if ei != 0 {
		c = -1
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = ej
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	if C == 1 {
		goto A
	}
aG:
	bI = d + 24
	bJ = d + 16
	bK = d + 12
	bL = d + 20
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if as == 19614240 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if ek&536870912 != 0 {
		goto m
	}
	el = Fn2866(m, as, 19614240)
	a = m.M
	if el != 0 {
		goto m
	}
	bY = 0
aH:
	if bY != 0 {
		goto aI
	}
	c = 0
	goto a
al:
	bp = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + -1
	if aq != 1 {
		goto n
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	bq = int32(1) << (uint(d7) % 32)
	N = *(*int32)(unsafe.Add(a, uint32(g+16)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if d8 == 0 {
		goto aJ
	}
	if N < 1 {
		goto o
	}
	O = int32(int64(bq)+int64(g)) + 24
	br = N
aK:
	P = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	if P == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto p
	}
	Fn2323(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if Q == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto q
	}
	Fn2323(m, Q)
	a = m.M
q:
	bw = br + -1
	if bw != 0 {
		O = O + 8
		br = bw
		goto aK
	}
o:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if d9 != 3 {
		goto r
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if ea != 1 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	if 79 < uint32(bD) {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19]))) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20]))) = g
aL:
	*(*int32)(unsafe.Add(a, uint32(bp))) = o
	bE = 8
	ec = *(*int32)(unsafe.Add(a, uint32(l1+bE)))
	*(*int32)(unsafe.Add(a, uint32(l0+bE))) = ec
	c = ah
	goto a
aj:
	if am == 0 {
		goto aM
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	base.MemoryCopy(m, o, d4, am)
aM:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if bf < 1 {
		goto aN
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	an = int32(int64(o) + int64(int32(1)<<(uint(d5)%32)))
	bg = an + 24
	d6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d6+6))))
	if ao != 0 {
		goto aO
	}
	bh = an + 28
aP:
	if ao != 0 {
		goto aQ
	}
	bi = bg
aR:
	if ao != 0 {
		goto aS
	}
	bj = 3
aT:
	L = be
	bk = bf
aU:
	ap = *(*int32)(unsafe.Add(a, uint32(bh+L)))
	if ap == 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(bi+L)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn + 1
H:
	bo = bk + -1
	if bo != 0 {
		L = L + bj<<2
		bk = bo
		goto aU
	}
aN:
	goto ak
ah:
	bd = 8
	goto ai
aO:
	bh = bg
	goto aP
aQ:
	bi = an + 20
	goto aR
aS:
	bj = 2
	goto aT
n:
	goto aL
aJ:
	if N < 1 {
		goto o
	}
	R = int32(int64(bq)+int64(g)) + 28
	bx = N
aW:
	S = *(*int32)(unsafe.Add(a, uint32(R+-4)))
	if S == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto s
	}
	Fn2323(m, S)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if T == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto t
	}
	Fn2323(m, T)
	a = m.M
t:
	bC = bx + -1
	if bC != 0 {
		R = R + 12
		bx = bC
		goto aW
	}
	goto o
r:
	Fn2582(m, g)
	a = m.M
	goto n
aE:
	bH = bF
	goto aF
aI:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ + 1
aX:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 + 1
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b2 = Fn1934(m, l0, l, b1, d+28)
	a = m.M
	if b2 != -3 {
		goto aZ
	}
	aD = 0
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto J
	}
	Fn2323(m, h)
	a = m.M
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto K
	}
	Fn2323(m, l)
	a = m.M
K:
	if aD == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ar == ew {
		goto aG
	}
	goto z
m:
	k = *(*int32)(unsafe.Add(a, uint32(bI)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if at == 0 {
		goto a0
	}
	au = 0
	if k < au {
		p = au
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if em <= k {
		p = au
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bM+5))))
	bN = at + 4
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bO = 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bN+eo<<(uint(bO)%32)+k))))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(int64(bM)+int64(int32(1)<<(uint(en)%32)))+bP<<3+20)))
	ep = *(*int32)(unsafe.Add(a, uint32(bN+bP<<(uint(bO)%32))))
	ay = bQ + 12
	az = k
	aA = ep
	aB = bQ
L:
	et = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = az + 1
	if bJ == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aB
a1:
	if bK == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = aA
a2:
	bX = 1
	if bL == 0 {
		p = bX
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = et
	p = bX
b:
	bY = p
	goto aH
a0:
	D = 0
	if k < D {
		p = D
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	av = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if av <= k {
		p = D
		goto b
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	bR = int32(int64(V)+int64(int32(1)<<(uint(eq)%32))) + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(V+6))))
	if er == 0 {
		goto a3
	}
	W = bR + k<<3
	aw = k
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bS != 0 {
		goto a5
	}
	bT = aw + 1
	if av != bT {
		W = W + 8
		aw = bT
		goto a4
	}
	p = D
	goto b
a3:
	E = bR + k*12
	ax = k
a6:
	bV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if bV != 0 {
		goto a7
	}
	bW = ax + 1
	if av != bW {
		E = E + 12
		ax = bW
		goto a6
	}
	p = D
	goto b
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	ay = bU + 12
	az = aw
	aA = bS
	aB = bU
	goto L
a7:
	es = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ay = E
	az = ax
	aA = bV
	aB = es
	goto L
aZ:
	if b2 == -1 {
		goto a8
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if eu != 0 {
		goto a9
	}
a8:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b4 + 1
bb:
	ev = Fn1962(m, l0, l, b1, h)
	a = m.M
	aD = base.B2i32(ev == 0)
	goto I
a9:
	if l3 == 0 {
		aD = 1
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	aC = -2
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		c = aC
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		c = aC
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = aC
	goto a
B:
	t = cf
	goto C
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ce == 19611248 {
		goto bc
	}
	if ce != 19614240 {
		goto bd
	}
bc:
	eA = Fn1993(m, l1)
	a = m.M
	t = eA
	goto C
bd:
	eB = Fn610(m, l1, 19715004)
	a = m.M
	cf = eB
	goto B
M:
	Fn2323(m, f)
	a = m.M
	c = do
	goto a
N:
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dm {
		c = X
		goto a
	}
	aN = -1
	dn = dm + aN
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	if dn != 0 {
		c = aN
		goto a
	}
	do = aN
	goto M
O:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto P
	}
	Fn2323(m, f)
	a = m.M
P:
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		c = X
		goto a
	}
	aM = -1
	dl = dk + aM
	*(*int32)(unsafe.Add(a, uint32(Y))) = dl
	if dl != 0 {
		c = aM
		goto a
	}
	Fn2323(m, Y)
	a = m.M
	c = aM
	goto a
aq:
	e = aE
be:
	j = Fn506(m, l1, e)
	a = m.M
	if j == 0 {
		Y = e
		goto O
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cT + 1
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cU + 1
bg:
	eS = m.G0
	H = eS - 16
	m.G0 = H
	eT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if eT != 19646544 {
		goto bh
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cV != -1 {
		aK = cV
		goto Q
	}
bh:
	cW = Fn2347(m, e)
	a = m.M
	if cW != -1 {
		aK = cW
		goto Q
	}
	B = Fn4477(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(B+4)))
	cX = *(*int32)(unsafe.Add(a, _consts[8]))
	if eU == cX {
		goto bi
	}
	Fn4456(m, B)
	a = m.M
u:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto R
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto R
	}
	Fn2323(m, e)
	a = m.M
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		I = -1
		goto f
	}
	aJ = -1
	c7 = c6 + aJ
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		I = aJ
		goto f
	}
	Fn2323(m, j)
	a = m.M
	I = aJ
f:
	m.G0 = H + 16
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c8 {
		goto S
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c9
	if c9 != 0 {
		goto S
	}
	Fn2323(m, e)
	a = m.M
S:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto T
	}
	Fn2323(m, j)
	a = m.M
T:
	if I < 0 {
		goto N
	}
	dc = Fn592(m, f)
	a = m.M
	if dc != 0 {
		e = dc
		goto be
	}
	goto E
au:
	i = Fn506(m, l1, b)
	a = m.M
	if i == 0 {
		Y = b
		goto O
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cz + 1
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bk:
	eJ = m.G0
	F = eJ - 16
	m.G0 = F
	eK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if eK != 19646544 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cB != -1 {
		aI = cB
		goto U
	}
bl:
	cC = Fn2347(m, b)
	a = m.M
	if cC != -1 {
		aI = cC
		goto U
	}
	A = Fn4477(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	if eL == cD {
		goto bm
	}
	Fn4456(m, A)
	a = m.M
v:
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	if cL != 0 {
		goto V
	}
	Fn2323(m, b)
	a = m.M
V:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		G = -1
		goto g
	}
	aH = -1
	cN = cM + aH
	*(*int32)(unsafe.Add(a, uint32(i))) = cN
	if cN != 0 {
		G = aH
		goto g
	}
	Fn2323(m, i)
	a = m.M
	G = aH
g:
	m.G0 = F + 16
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cO {
		goto W
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	if cP != 0 {
		goto W
	}
	Fn2323(m, b)
	a = m.M
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto X
	}
	Fn2323(m, i)
	a = m.M
X:
	if G <= -1 {
		goto N
	}
	goto k
F:
	cs = Fn1934(m, l0, b, cr, u+12)
	a = m.M
	if cs == -3 {
		v = -1
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = base.B2i32(cs != -1) & base.B2i32(eI != 0)
	goto e
at:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cl != 19614240 {
		goto bn
	}
	cn = 17017318
	co = ck
bo:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = y
	eH = Fn4454(m, co, cn, u)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		v = -1
		goto e
	}
	aF = -1
	cq = cp + aF
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		v = aF
		goto e
	}
	Fn2323(m, y)
	a = m.M
	v = aF
	goto e
bn:
	eF = Fn2866(m, cl, 19614240)
	a = m.M
	if eF != 0 {
		goto bp
	}
	cm = 17017359
bq:
	eG = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = cm
	co = eG
	goto bo
bp:
	cm = 17017318
	goto bq
h:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		c = z
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy == 0 {
		do = z
		goto M
	}
	c = z
	goto a
av:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cv {
		z = -1
		goto h
	}
	aG = -1
	cw = cv + aG
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	if cw != 0 {
		z = aG
		goto h
	}
	Fn2323(m, b)
	a = m.M
	z = aG
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	z = -2
	goto h
U:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if eP != 19614452 {
		goto br
	}
	eQ = Fn1961(m, l0, b, aI, i)
	a = m.M
	G = eQ
	goto g
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cE != 19614240 {
		goto bs
	}
	cG = 17017318
	cH = cD
bt:
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = A
	eO = Fn4454(m, cH, cG, F)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	if cJ != 0 {
		goto v
	}
	Fn2323(m, A)
	a = m.M
	goto v
bs:
	eM = Fn2866(m, cE, 19614240)
	a = m.M
	if eM != 0 {
		goto bu
	}
	cF = 17017359
bv:
	eN = *(*int32)(unsafe.Add(a, _consts[8]))
	cG = cF
	cH = eN
	goto bt
bu:
	cF = 17017318
	goto bv
br:
	eR = Fn1962(m, l0, b, aI, i)
	a = m.M
	G = eR
	goto g
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if eY != 19614452 {
		goto bw
	}
	eZ = Fn1961(m, l0, e, aK, j)
	a = m.M
	I = eZ
	goto f
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cY != 19614240 {
		goto bx
	}
	c0 = 17017318
	c1 = cX
by:
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = B
	eX = Fn4454(m, c1, c0, H)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto u
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto u
	}
	Fn2323(m, B)
	a = m.M
	goto u
bx:
	eV = Fn2866(m, cY, 19614240)
	a = m.M
	if eV != 0 {
		goto bz
	}
	cZ = 17017359
bA:
	eW = *(*int32)(unsafe.Add(a, _consts[8]))
	c0 = cZ
	c1 = eW
	goto by
bz:
	cZ = 17017318
	goto bA
bw:
	e0 = Fn1962(m, l0, e, aK, j)
	a = m.M
	I = e0
	goto f
ay:
	dh = -1
	goto az
an:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		dH = aY
		goto bB
	}
	dG = aY + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	dH = dG
bB:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		dJ = aZ
		a0 = dH
		goto bC
	}
	dI = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dI
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	dJ = dI
	a0 = fd
bC:
	if 1073741823 < a0 {
		a1 = dJ
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = fe
bD:
	if 1073741823 < a1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
bE:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fg = Fn1962(m, l0, r, ff, s)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto Y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto Y
	}
	Fn2323(m, s)
	a = m.M
Y:
	dM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dN
	if dN != 0 {
		goto Z
	}
	Fn2323(m, r)
	a = m.M
Z:
	if fg != 0 {
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ar == fh {
		goto A
	}
	goto z
j:
	n = *(*int32)(unsafe.Add(a, uint32(dp)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aP == 0 {
		goto bF
	}
	aQ = 0
	if n < aQ {
		q = aQ
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e5 <= n {
		q = aQ
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(dt+5))))
	du = aP + 4
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	dv = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(du+e7<<(uint(dv)%32)+n))))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(int64(dt)+int64(int32(1)<<(uint(e6)%32)))+dw<<3+20)))
	e8 = *(*int32)(unsafe.Add(a, uint32(du+dw<<(uint(dv)%32))))
	aU = dx + 12
	aV = n
	aW = e8
	aX = dx
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aV + 1
	if dq == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = aX
bG:
	if dr == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = aW
bH:
	dE = 1
	if ds == 0 {
		q = dE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fc
	q = dE
c:
	dF = q
	goto am
bF:
	J = 0
	if n < J {
		q = J
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if aR <= n {
		q = J
		goto c
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+5))))
	dy = int32(int64(Z)+int64(int32(1)<<(uint(e9)%32))) + 20
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	if fa == 0 {
		goto bI
	}
	aa = dy + n<<3
	aS = n
bJ:
	dz = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if dz != 0 {
		goto bK
	}
	dA = aS + 1
	if aR != dA {
		aa = aa + 8
		aS = dA
		goto bJ
	}
	q = J
	goto c
bI:
	K = dy + n*12
	aT = n
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if dC != 0 {
		goto bM
	}
	dD = aT + 1
	if aR != dD {
		K = K + 12
		aT = dD
		goto bL
	}
	q = J
	goto c
bK:
	dB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = dB + 12
	aV = aS
	aW = dz
	aX = dB
	goto aa
bM:
	fb = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aU = K
	aV = aT
	aW = dC
	aX = fb
	goto aa
}
func Fn2525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, c, dB, aX, aY, aZ, q, a0, a1, a2, Y, Z, aa, a3, h, a4 int32
	var J, ab, B, a5, ac, dC, dD, a6, a7, u, C, r, K, v, dE, dF int32
	var dG, a8, a9, d, s, g, D, L, N, ad, ba, dH, dI, t, dJ, bb int32
	var dK, bc, bd, be, ae, w, bf, bg, i, dL, bh, bi, bj, O, bk, bl int32
	var af, bm, dM, ag, dN, dO, ah, dP, bn, ai, bo, x, bp, bq, dQ, br int32
	var P, dR, bs, f, dS, bt, dT, bu, bv, dU, bw, j, dV, dW, dX, dY int32
	var dZ, aj, d0, bx, d1, d2, by, d3, d4, ak, Q, E, bz, al, bA, am int32
	var d5, d6, R, an, bB, ao, bC, ap, bD, S, d7, T, bE, aq, ar, bF int32
	var U, d8, as, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, bG, bH, bI, bJ, bK, bL, bM, bN, at, au, av, aw, bO int32
	var bP, bQ, bR, bS, bT, k, bU, bV, l, bW, bX, bY, bZ, b0, b1, b2 int32
	var n, b3, b4, o, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, ax, ay, az, cn, co, cp, cq, cr, cs, ct int32
	var cu, aA, aB, aC, cv, cw, cx, cy, cz, cA, cB, aD, aE, aF, cC, cD int32
	var cE, cF, cG, cH, aG, aH, aI, cI, cJ, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, cK, cL, cM, cN, cO, cP, eB, cQ, cR, cS, cT int32
	var cU, cV, eC, cW, eD, aJ, cX, aK, aL, cY, y, eE, aM, cZ, eF, c0 int32
	var c1, c2, b, aN, eG, aO, eH, eI, eJ, aP, aQ, eK, c3, c4, eL, c5 int32
	var c6, F, e, c7, eM, c8, G, c9, da, aR, eN, db, dc, eO, dd, eP int32
	var eQ, eR, eS, eT, z, A, eU, de, df, eV, dg, eW, eX, eY, dh, eZ int32
	var di, e0, p, dj, dk, aS, aT, dl, dm, e1, e2, dn, do, aU, dp, e3 int32
	var dq, dr, e4, ds, dt, du, e5, e6, dv, dw, dx, dy, e7, H, e8, e9 int32
	var fa, I, fb, fc, fd, V int32
	var fe, aV, ff, W, X, dz, fg, aW, fh int64
	_, _, _, _, _, _ = dB, dN, eW, eZ, e1, e2
	dA = m.G0
	c = dA - 32
	m.G0 = c
	dB = base.B2i32(262144 < uint32(l1))
	if 262144 < uint32(l1) {
		goto y
	}
	aX = 32767
z:
	if 262144 < uint32(l1) {
		goto A
	}
	aY = -32768
B:
	aZ = (aX + l1) & aY
	q = int32(uint32(aZ) >> 15)
	if uint32(aZ) < 65536 {
		Y = q
		goto k
	}
	a0 = q + -1
	a1 = base.I32_clz(a0)
	a2 = a1 ^ 31
	if uint32(a2) < 3 {
		Y = q
		goto k
	}
	Y = int32(uint32(a0)>>(uint(29-a1)%32)) | -4 + a2<<2
k:
	Z = l3 + Y*12
	aa = l3 + 420
	if uint32(aa) < uint32(Z) {
		goto h
	}
	a3 = 1
	if uint32(a3) < uint32(q) {
		goto C
	}
	h = a3
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a4 == 0 {
		goto E
	}
	J = Z
F:
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if ab == 0 {
		goto G
	}
	B = ab
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a5) < uint32(h) {
		goto l
	}
	ac = (B + -1) & -4194304
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dC != 6 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if dD == a4 {
		d = B
		s = a5
		g = ac
		D = J
		L = ab
		goto c
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if a6 != 0 {
		B = a6
		goto H
	}
G:
	a7 = J + 12
	if uint32(a7) <= uint32(aa) {
		J = a7
		goto F
	}
h:
	dO = *(*int32)(unsafe.Add(a, _consts[21]))
	if dO != 0 {
		goto I
	}
	Fn2428(m, 19627100)
	a = m.M
I:
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	if ah < 1 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l3+432)))
	bn = 0
	if bn < ah {
		goto J
	}
	ai = bn
K:
	bo = 1024
	if ai < bo {
		goto L
	}
	x = bo
M:
	if uint32(dP) < uint32(x) {
		goto a
	}
	if uint32(x) < 2 {
		goto a
	}
	if 4 < uint32(x) {
		goto N
	}
	bp = x
O:
	bq = 0
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3+432)))
	if uint32(dQ) < uint32(bp) {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+1600)))
	if br == 0 {
		goto a
	}
	P = br
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if uint32(dR) < 2097153 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if bs != 0 {
		P = bs
		goto Q
	}
a:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d4 != 0 {
		goto S
	}
	Fn2428(m, 19626820)
	a = m.M
S:
	ak = *(*int32)(unsafe.Add(a, _consts[24]))
	if ak < 1 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3+452)))
	E = *(*int32)(unsafe.Add(a, uint32(Q)))
	if E == 0 {
		goto d
	}
	bz = 0
	if bz < ak {
		goto T
	}
	al = bz
U:
	bA = 100
	if al < bA {
		goto V
	}
	am = bA
W:
	if uint32(E) < 10001 {
		goto X
	}
	d5 = base.I32_div_u_s(E, int32(100))
	R = d5 * am
Y:
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	bB = 1
	if uint32(bB) < uint32(R) {
		goto Z
	}
	ao = bB
aa:
	bC = 1024
	if uint32(ao) < uint32(bC) {
		goto ab
	}
	ap = bC
ac:
	if uint32(R) < 8 {
		goto ad
	}
	bD = ap
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	d7 = 0
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l0 == d7 {
		goto af
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aq == 0 {
		goto ag
	}
	if aq < 1 {
		goto ah
	}
	ar = aq + -1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	aK = ar + 1
	aL = 0
m:
	if 8 < uint32(E) {
		goto aj
	}
	cY = ap
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	y = cY
b:
	eE = *(*int32)(unsafe.Add(a, _consts[21]))
	if eE != 0 {
		goto al
	}
	Fn2428(m, 19627100)
	a = m.M
al:
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	if aM < 1 {
		goto am
	}
	cZ = 1
	eF = *(*int32)(unsafe.Add(a, uint32(l3+432)))
	c0 = 1024
	if uint32(aM) < uint32(c0) {
		goto an
	}
	c1 = c0
ao:
	if uint32(c1) <= uint32(eF) {
		H = cZ
		goto e
	}
	if 1 <= y {
		goto n
	}
	H = cZ
e:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if e8 != 1 {
		goto ap
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e9+12))) = 0
ap:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if fa != 1 {
		goto aq
	}
	V = 0
i:
	m.G0 = c + 32
	return V
y:
	aX = 262143
	goto z
A:
	aY = -262144
	goto B
o:
	fd = Fn2525(m, l0, l1, l2, l3)
	a = m.M
	V = fd
	goto i
d:
	I = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fc = Fn2526(m, I, I, fb, l3, I)
	a = m.M
	if fc == I {
		V = I
		goto i
	}
	goto o
f:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cX
	aK = cX
	aL = S
	goto m
ar:
	Fn2489(m, (ag+-1)&-4194304, 0)
	a = m.M
	V = ag
	goto i
C:
	h = q
	goto D
c:
	N = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if ad == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad+48))) = N
as:
	if d != L {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N
at:
	if N == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N+52))) = ad
au:
	ba = D + 4
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if d != dH {
		goto av
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+52)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = dI
av:
	*(*int64)(unsafe.Add(a, uint32(d+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 1
	if uint32(h) < uint32(s) {
		goto aw
	}
	bm = s
ax:
	dM = base.I32_div_s(d-g+-124, int32(60))
	ag = Fn2527(m, g, dM, bm)
	a = m.M
	if ag != 0 {
		goto ar
	}
	dN = Fn2518(m, d, l3)
	a = m.M
	goto h
E:
	u = Z
ay:
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if C == 0 {
		goto az
	}
	r = C
aA:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(K) < uint32(h) {
		goto aB
	}
	v = (r + -1) & -4194304
	dE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if dE != 6 {
		d = r
		s = K
		g = v
		D = u
		L = C
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dF == 0 {
		d = r
		s = K
		g = v
		D = u
		L = C
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if dG&1 == 0 {
		d = r
		s = K
		g = v
		D = u
		L = C
		goto c
	}
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if a8 != 0 {
		r = a8
		goto aA
	}
az:
	a9 = u + 12
	if uint32(a9) <= uint32(aa) {
		u = a9
		goto ay
	}
	goto h
aw:
	t = s - h
	dJ = *(*int32)(unsafe.Add(a, uint32(g+112)))
	if dJ == 1 {
		w = 0
		goto p
	}
	bb = 0
	dK = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if dK == bb {
		w = bb
		goto p
	}
	if uint32(t) < 2 {
		ae = t
		goto q
	}
	bc = t + -1
	bd = base.I32_clz(bc)
	be = bd ^ 31
	if uint32(be) < 3 {
		ae = t
		goto q
	}
	ae = int32(uint32(bc)>>(uint(29-bd)%32)) | -4 + be<<2
q:
	w = l3 + ae*12
p:
	bf = g + 124
	bg = bf + (d - g + -124)
	i = bg + h*60
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	if uint32(t) < 2 {
		goto aC
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g+116)))
	bh = 60
	bi = bf + dL*bh
	bj = bg + s*bh + -60
	if uint32(bi) < uint32(bj) {
		goto aD
	}
	O = bj
aE:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	*(*int32)(unsafe.Add(a, uint32(O+32))) = bk
	*(*int32)(unsafe.Add(a, uint32(O+4))) = t*60 + -60
aC:
	if w == 0 {
		goto r
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(i+52))) = bl
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(i+48))) = af
	if af == bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(af+52))) = i
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(i+32))) = 0
	bm = h
	goto ax
aD:
	O = bi
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = i
	goto r
J:
	ai = ah
	goto K
L:
	x = ai
	goto M
N:
	bp = int32(uint32(x*3) >> 2)
	goto O
R:
	f = (P + -1) & -4194304
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+77)) = uint8(dS)
	bt = f | 124
	dT = *(*int32)(unsafe.Add(a, uint32(f)+124))
	bu = 60
	bv = bt + dT*bu
	dU = *(*int32)(unsafe.Add(a, uint32(f)+116))
	bw = bt + dU*bu
	if uint32(bw) <= uint32(bv) {
		goto s
	}
	j = bv
aG:
	dV = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if dV == 0 {
		aj = j
		goto t
	}
	Fn2436(m, j, 0)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(f+88)))
	dX = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if dW != dX+1 {
		goto aH
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(f+77))) = uint8(dY)
	Fn2512(m, j)
	a = m.M
u:
	by = bq + 1
	if by != 64 {
		bq = by
		goto P
	}
	goto a
s:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+77))) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if d2 != 0 {
		goto aI
	}
	Fn2487(m, f, l3)
	a = m.M
	goto u
t:
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bx = aj + d0*60
	if uint32(bx) < uint32(bw) {
		j = bx
		goto aG
	}
	goto s
aH:
	Fn2512(m, j)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aj = j - dZ
	goto t
aI:
	Fn2489(m, f, 0)
	a = m.M
	goto u
T:
	al = ak
	goto U
V:
	am = al
	goto W
X:
	d6 = base.I32_div_u_s(E*am, int32(100))
	R = d6
	goto Y
Z:
	ao = R
	goto aa
ab:
	ap = ao
	goto ac
ad:
	bD = 8
	goto ae
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	aK = aJ + T
	aL = S
	goto m
ag:
	if uint32(bE) <= uint32(S) {
		goto f
	}
	if T == 0 {
		goto f
	}
	bF = l0 + 28
	U = l0 + 156
	d8 = *(*int32)(unsafe.Add(a, uint32(U)))
	as = d8
aJ:
	if 0 < as {
		cS = as
		goto aK
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ea = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	eb = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	ec = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	ed = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	ef = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	eg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	eh = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ei = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ej = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	el = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	em = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	en = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = d9
	bH = ea
	bI = eb
	bJ = ec
	bK = ed
	bL = ee
	bM = ef
	bN = eg
	at = eh
	au = ei
	av = ej
	aw = ek
	bO = el
	bP = em
	bQ = en
	bR = eo
	bS = -2
aL:
	bT = bO + at
	k = 16
	bU = base.I32_rotl(bG^bT, k)
	bV = bU + bK
	l = 12
	bW = base.I32_rotl(bV^at, l)
	bX = bW + bT
	bY = bR + aw
	bZ = base.I32_rotl(bJ^bY, k)
	b0 = bZ + bN
	b1 = base.I32_rotl(b0^aw, l)
	b2 = b1 + bY
	n = 8
	b3 = base.I32_rotl(b2^bZ, n)
	b4 = b3 + b0
	o = 7
	b5 = base.I32_rotl(b4^b1, o)
	b6 = bX + b5
	b7 = bP + au
	b8 = base.I32_rotl(bH^b7, k)
	b9 = b8 + bL
	ca = base.I32_rotl(b9^au, l)
	cb = ca + b7
	cc = base.I32_rotl(cb^b8, n)
	cd = base.I32_rotl(b6^cc, k)
	ce = bQ + av
	cf = base.I32_rotl(bI^ce, k)
	cg = cf + bM
	ch = base.I32_rotl(cg^av, l)
	ci = ch + ce
	cj = base.I32_rotl(ci^cf, n)
	ck = cj + cg
	cl = cd + ck
	cm = base.I32_rotl(cl^b5, l)
	ax = cm + b6
	ay = base.I32_rotl(ax^cd, n)
	az = ay + cl
	cn = base.I32_rotl(az^cm, o)
	co = base.I32_rotl(bX^bU, n)
	cp = co + bV
	cq = base.I32_rotl(cp^bW, o)
	cr = cq + cb
	cs = base.I32_rotl(cr^cj, k)
	ct = cs + b4
	cu = base.I32_rotl(ct^cq, l)
	aA = cu + cr
	aB = base.I32_rotl(aA^cs, n)
	aC = aB + ct
	cv = base.I32_rotl(aC^cu, o)
	cw = cc + b9
	cx = base.I32_rotl(cw^ca, o)
	cy = cx + ci
	cz = base.I32_rotl(cy^b3, k)
	cA = cp + cz
	cB = base.I32_rotl(cA^cx, l)
	aD = cB + cy
	aE = base.I32_rotl(aD^cz, n)
	aF = aE + cA
	cC = base.I32_rotl(aF^cB, o)
	cD = base.I32_rotl(ck^ch, o)
	cE = cD + b2
	cF = base.I32_rotl(co^cE, k)
	cG = cF + cw
	cH = base.I32_rotl(cG^cD, l)
	aG = cH + cE
	aH = base.I32_rotl(aG^cF, n)
	aI = aH + cG
	cI = base.I32_rotl(aI^cH, o)
	cJ = bS + 2
	if uint32(cJ) < 18 {
		bG = aH
		bH = ay
		bI = aB
		bJ = aE
		bK = aF
		bL = aI
		bM = az
		bN = aC
		at = cv
		au = cC
		av = cI
		aw = cn
		bO = ax
		bP = aA
		bQ = aD
		bR = aG
		bS = cJ
		goto aL
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = ep + aG
	eq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = eq + aD
	er = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = er + aA
	es = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = es + ax
	et = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = et + cn
	eu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = eu + cI
	ev = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = ev + cC
	ew = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = ew + cv
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = ex + aC
	ey = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = ey + az
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
	ez = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = ez + aI
	eA = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = eA + aF
	cK = l0 + 76
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = cL + aE
	cN = l0 + 80
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = cO + aB
	cP = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = cP + ay
	eB = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = eB + aH
	if cM != 0 {
		goto w
	}
	cQ = cO + 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cQ
	if cQ != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = cP + 1
w:
	cR = 16
	*(*int32)(unsafe.Add(a, uint32(U))) = cR
	cS = cR
aK:
	cT = l0 + 92 + (16-cS)<<2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	cW = eC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cU == cV {
		as = cW
		goto aJ
	}
	eD = base.I32_rem_u_s(cU, T)
	aJ = eD
	goto v
af:
	if uint32(bE) <= uint32(S) {
		goto f
	}
	if T != 0 {
		aJ = an
		goto v
	}
	goto f
ah:
	ar = 132
	goto ai
aj:
	cY = bD
	goto ak
n:
	b = Fn2449(m, c+8)
	a = m.M
	if b != 0 {
		goto aM
	}
	H = 1
	goto e
am:
	c2 = 1
	if y < c2 {
		H = c2
		goto e
	}
	goto n
an:
	c1 = aM
	goto ao
aM:
	aN = b + 84
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eH != 6 {
		goto aN
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aP = base.B2i32(eI == aO) | base.B2i32(aO == 0)&(eJ^1)
aO:
	aQ = b + 124
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c3 = 60
	c4 = aQ + eK*c3
	eL = *(*int32)(unsafe.Add(a, uint32(b+116)))
	c5 = aQ + eL*c3
	if uint32(c5) <= uint32(c4) {
		df = 0
		goto aP
	}
	c6 = b + 80
	F = 0
	e = c4
aQ:
	c7 = e + 32
	eM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eM == 0 {
		goto aR
	}
	Fn2436(m, e, 0)
	a = m.M
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e+24))))
	if c8 != 0 {
		goto aS
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	c9 = G + 120
	if uint32(c9) < 19620544 {
		goto x
	}
	if 19624704 <= uint32(c9) {
		goto x
	}
	da = G + 136
	fe = *(*int64)(unsafe.Add(a, uint32(da)))
	aV = fe + -1
	*(*int64)(unsafe.Add(a, uint32(da))) = aV
	aR = G + 128
	ff = *(*int64)(unsafe.Add(a, uint32(aR)))
	W = ff
aT:
	if aV <= W {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(aR)))
	eN = base.B2i32(X == W)
	if X == W {
		goto aU
	}
	dz = X
aV:
	*(*int64)(unsafe.Add(a, uint32(aR))) = dz
	if eN == 0 {
		W = X
		goto aT
	}
j:
	eO = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = eO + -1
	dd = Fn2486(m, e, l3)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(dd)))
	z = base.B2i32(uint32(q) <= uint32(eP)) | F
	A = dd
g:
	eU = *(*int32)(unsafe.Add(a, uint32(A)))
	de = A + eU*60
	if uint32(de) < uint32(c5) {
		F = z
		e = de
		goto aQ
	}
	df = z
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if eV != 0 {
		goto aW
	}
	dg = 0
	eW = Fn2520(m, b, l0, dg, dg, l3)
	a = m.M
	y = y + -1
	goto b
aN:
	aP = base.B2i32(aO == 0)
	goto aO
aR:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	z = base.B2i32(uint32(q) <= uint32(eT)) | F
	A = e
	goto g
aS:
	eQ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eQ != l2 {
		z = F
		A = e
		goto g
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e+12))))
	if uint32(eR) <= uint32(c8) {
		goto aX
	}
	z = 1
	A = e
	goto g
x:
	db = G + 136
	fg = *(*int64)(unsafe.Add(a, uint32(db)))
	aW = fg + -1
	*(*int64)(unsafe.Add(a, uint32(db))) = aW
	dc = G + 128
	fh = *(*int64)(unsafe.Add(a, uint32(dc)))
	if aW <= fh {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(dc))) = aW
	goto j
aU:
	dz = aV
	goto aV
aX:
	eS = *(*int32)(unsafe.Add(a, uint32(e+40)))
	z = base.B2i32(3 < uint32(eS)) | F
	A = e
	goto g
aW:
	if df&1&aP == 1 {
		eX = Fn2520(m, b, l0, l2, c+7, l3)
		a = m.M
		H = base.B2i32(eX == 0)
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(3 < uint32(eY))&aP == 1 {
		dh = 0
		eZ = Fn2520(m, b, l0, dh, dh, l3)
		a = m.M
		y = y + -1
		goto b
	}
	di = 0
	Fn2489(m, b, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+120))) = di
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e0 == 6 {
		goto aY
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dj = p + 8
	dk = 10000
	aS = 0
aZ:
	aT = *(*int32)(unsafe.Add(a, uint32(dj)))
	if aT != 0 {
		goto a0
	}
	dl = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl
	if aT == 0 {
		goto a2
	}
	dm = aS + -1
	if uint32(aS) < 2 {
		goto a3
	}
	e1 = Fn9168(m)
	a = m.M
a4:
	if uint32(dm) < 100 {
		goto a5
	}
	dn = 100
a6:
	do = dk + -1
	if do != 0 {
		dk = do
		aS = dn
		goto aZ
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if aU == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU+96))) = b
a8:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = aU
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dp
	*(*int32)(unsafe.Add(a, uint32(p+20))) = b
	*(*int32)(unsafe.Add(a, uint32(p+8))) = dp
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3 + dq
	dr = p + 4
	e4 = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = e4 + dq
	goto b
aY:
	ds = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dt < 1 {
		goto a9
	}
	du = dt + -1
ba:
	e5 = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[26])))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+100)))
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	dw = e6 + int32(uint32(dv)>>3)&536870908
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = int32(1) << (uint(dv) % 32)
	*(*int32)(unsafe.Add(a, uint32(dw))) = int32(int64(dx) | int64(dy))
	if dx&dy != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = e7 + 1
	goto b
a0:
	dl = aT
	goto a1
a3:
	e2 = Fn9187(m, 0)
	a = m.M
	goto a4
a5:
	dn = dm
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(p+16))) = b
	goto a8
a9:
	du = 132
	goto ba
aq:
	if H == 0 {
		goto o
	}
	goto d
	goto d
}
func Fn2558(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, j, y, aj, k, l, n, o, h, ak, p, al, q, am, r, an int32
	var s, f, ao, ap, z, aq, A, B, C, ar, as, at, D, E, F, G int32
	var au, H, I, J, K, av, b, L, aw, N, O, P, Q, t, u, v int32
	var w, x, R, S, T, U, V, W, X, ax, i, ay, Y, Z, aa, g int32
	var c, az, ab int32
	var aA, aB, aC, aD, aE, aF, ac, ad, ae, af, ag, ah, d, e int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ai, aj, ak, al, am, an, ao, aq, ar, as, at, av, ax, ay, az
	ai = 968
	j = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if j != 0 {
		goto f
	}
	y = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(y)
	if j != 0 {
		aj = Fn5057(m, 19666136, -1, 1)
		a = m.M
	}
	switch l0 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3, 4:
		goto j
	default:
		X = -1
	case 7, 8:
		goto k
	}
l:
	ax = 968
	i = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	ay = base.B2i32(i == 1)
	if i == 1 {
		goto m
	}
	Y = i
n:
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Y)
	if i == 1 {
		goto c
	}
	Z = 19666136
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if aa&1 == 0 {
		goto d
	}
	g = aa
o:
	if g&2 == 0 {
		goto p
	}
	Fn5157(m, Z, 1905, Z)
	a = m.M
c:
	return X
f:
	y = j
	goto g
a:
	X = 0
	goto l
e:
	*(*int32)(unsafe.Add(a, _consts[28])) = W
	*(*int32)(unsafe.Add(a, _consts[29])) = R
	*(*int32)(unsafe.Add(a, _consts[30])) = T
	*(*int32)(unsafe.Add(a, _consts[31])) = U
	*(*int32)(unsafe.Add(a, _consts[32])) = V
	*(*int32)(unsafe.Add(a, _consts[33])) = S
	goto a
b:
	R = t
	S = u
	T = v
	U = w
	V = x
	W = 1
	goto e
j:
	av = 0
	b = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[35])) = b
	d = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[37])) = d
	e = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[39])) = e
	*(*int64)(unsafe.Add(a, _consts[40])) = e
	*(*int64)(unsafe.Add(a, _consts[41])) = d
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int64)(unsafe.Add(a, _consts[33])) = e
	*(*int64)(unsafe.Add(a, _consts[31])) = d
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	L = 4
	*(*int32)(unsafe.Add(a, _consts[28])) = base.B2i32(l0 == L)
	if l0 != L {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 998
	aw = 1000
	*(*int32)(unsafe.Add(a, _consts[43])) = aw
	*(*int32)(unsafe.Add(a, _consts[37])) = 999
	*(*int32)(unsafe.Add(a, _consts[44])) = 1001
	N = 1005
	*(*int32)(unsafe.Add(a, _consts[42])) = N
	O = 1003
	P = 1004
	*(*int32)(unsafe.Add(a, _consts[45])) = O
	*(*int32)(unsafe.Add(a, _consts[41])) = P
	Q = 1002
	*(*int32)(unsafe.Add(a, _consts[46])) = Q
	*(*int32)(unsafe.Add(a, _consts[47])) = b
	*(*int64)(unsafe.Add(a, _consts[48])) = d
	*(*int64)(unsafe.Add(a, _consts[49])) = e
	*(*int32)(unsafe.Add(a, _consts[39])) = 19666200
	*(*int64)(unsafe.Add(a, _consts[50])) = e
	*(*int64)(unsafe.Add(a, _consts[51])) = d
	*(*int32)(unsafe.Add(a, _consts[52])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = 19666224
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	*(*int64)(unsafe.Add(a, _consts[54])) = d
	*(*int64)(unsafe.Add(a, _consts[55])) = e
	t = N
	u = 19666248
	v = O
	w = P
	x = Q
	goto b
k:
	at = 0
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[35])) = D
	ac = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[37])) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[39])) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[40])) = ae
	af = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, _consts[41])) = af
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[42])) = E
	ag = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[33])) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[31])) = ah
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[29])) = F
	G = 8
	*(*int32)(unsafe.Add(a, _consts[28])) = base.B2i32(l0 == G)
	if l0 != G {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 998
	au = 1000
	*(*int32)(unsafe.Add(a, _consts[43])) = au
	*(*int32)(unsafe.Add(a, _consts[37])) = 999
	*(*int32)(unsafe.Add(a, _consts[44])) = 1001
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	*(*int64)(unsafe.Add(a, _consts[48])) = ac
	*(*int64)(unsafe.Add(a, _consts[49])) = ad
	*(*int32)(unsafe.Add(a, _consts[39])) = 19666200
	*(*int64)(unsafe.Add(a, _consts[50])) = ae
	*(*int64)(unsafe.Add(a, _consts[51])) = af
	*(*int32)(unsafe.Add(a, _consts[52])) = E
	H = 1005
	*(*int32)(unsafe.Add(a, _consts[42])) = H
	I = 1003
	J = 1004
	*(*int32)(unsafe.Add(a, _consts[45])) = I
	*(*int32)(unsafe.Add(a, _consts[41])) = J
	K = 1002
	*(*int32)(unsafe.Add(a, _consts[46])) = K
	*(*int32)(unsafe.Add(a, _consts[40])) = 19666224
	*(*int64)(unsafe.Add(a, _consts[55])) = ag
	*(*int64)(unsafe.Add(a, _consts[54])) = ah
	*(*int32)(unsafe.Add(a, _consts[53])) = F
	t = H
	u = 19666248
	v = I
	w = J
	x = K
	goto b
i:
	ak = 984
	p = 995
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	al = 980
	q = 996
	*(*int32)(unsafe.Add(a, _consts[37])) = q
	am = 976
	r = 997
	*(*int32)(unsafe.Add(a, _consts[44])) = r
	an = 972
	s = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = s
	*(*int32)(unsafe.Add(a, _consts[35])) = 998
	f = 994
	*(*int32)(unsafe.Add(a, _consts[47])) = f
	*(*int32)(unsafe.Add(a, _consts[46])) = r
	ao = 992
	*(*int32)(unsafe.Add(a, _consts[40])) = s
	aA = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = 999
	ap = 1000
	*(*int32)(unsafe.Add(a, _consts[43])) = ap
	aB = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[44])) = 1001
	*(*int32)(unsafe.Add(a, _consts[39])) = 19666200
	*(*int64)(unsafe.Add(a, _consts[49])) = aB
	*(*int64)(unsafe.Add(a, _consts[48])) = aA
	z = 1004
	*(*int32)(unsafe.Add(a, _consts[45])) = p
	*(*int32)(unsafe.Add(a, _consts[41])) = q
	aq = 1008
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	*(*int32)(unsafe.Add(a, _consts[52])) = f
	aC = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[51])) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[50])) = aD
	A = 1002
	*(*int32)(unsafe.Add(a, _consts[46])) = A
	*(*int32)(unsafe.Add(a, _consts[40])) = 19666224
	B = 1003
	*(*int32)(unsafe.Add(a, _consts[45])) = B
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	C = 1005
	*(*int32)(unsafe.Add(a, _consts[42])) = C
	*(*int32)(unsafe.Add(a, _consts[32])) = r
	ar = 1012
	*(*int32)(unsafe.Add(a, _consts[33])) = s
	*(*int32)(unsafe.Add(a, _consts[30])) = p
	as = 1020
	*(*int32)(unsafe.Add(a, _consts[31])) = q
	*(*int32)(unsafe.Add(a, _consts[29])) = f
	*(*int32)(unsafe.Add(a, _consts[53])) = f
	aE = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, _consts[54])) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[55])) = aF
	t = C
	u = 19666248
	v = B
	w = z
	x = A
	goto b
h:
	k = 994
	*(*int32)(unsafe.Add(a, _consts[42])) = k
	l = 995
	*(*int32)(unsafe.Add(a, _consts[45])) = l
	n = 996
	*(*int32)(unsafe.Add(a, _consts[41])) = n
	o = 997
	*(*int32)(unsafe.Add(a, _consts[46])) = o
	h = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = h
	*(*int32)(unsafe.Add(a, _consts[35])) = k
	*(*int32)(unsafe.Add(a, _consts[43])) = l
	*(*int32)(unsafe.Add(a, _consts[37])) = n
	*(*int32)(unsafe.Add(a, _consts[44])) = o
	*(*int32)(unsafe.Add(a, _consts[39])) = h
	R = k
	S = h
	T = l
	U = n
	V = o
	W = h
	goto e
m:
	Y = 0
	goto n
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto d
p:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	az = base.B2i32(c == g&255)
	if c == g&255 {
		goto r
	}
	ab = c
s:
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ab)
	if c == g&255 {
		goto c
	}
	if c&1 != 0 {
		g = c
		goto o
	}
	goto q
r:
	ab = 0
	goto s
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cV, b, u, cW, D, Z, aa, z, aF, ab, aG, cX, p, q, cY, cZ int32
	var c0, aH, ac, aI, aJ, c1, aK, c2, c3, E, ad, c4, r, ae, c5, c6 int32
	var c7, aL, aM, F, v, c8, aN, aO, c9, aP, da, aQ, aR, db, aS, aT int32
	var aU, dc, dd, h, af, de, aV, df, aW, dg, dh, di, dj, aX, dk, dl int32
	var dm, G, dn, aY, aZ, a0, a1, do, ag, ah, a2, dp, H, a3, a4, dq int32
	var a5, k, dr, ds, dt, a6, ai, a7, a8, du, a9, dv, dw, I, aj, dx int32
	var s, ak, dy, dz, dA, ba, bb, J, w, dB, bc, bd, dC, be, dD, bf int32
	var bg, dE, bh, bi, bj, dF, dG, i, bk, dH, bl, dI, bm, dJ, dK, dL int32
	var dM, bn, dN, dO, dP, K, dQ, bo, bp, bq, br, dR, al, am, bs, dS int32
	var L, bt, bu, dT, bv, g, dU, dV, dW, bw, an, bx, by, dX, bz, dY int32
	var dZ, N, ao, d0, t, ap, d1, d2, d3, bA, bB, O, x, d4, bC, bD int32
	var d5, bE, d6, bF, bG, d7, bH, bI, bJ, d8, d9, j, bK, ea, bL, eb int32
	var bM, ec, ed, ee, ef, eg, eh, ei, P, ej, bN, bO, bP, bQ, ek, aq int32
	var ar, bR, el, Q, bS, bT, em, bU, R, bV, bW, bX, en, eo, ep, bY int32
	var bZ, A, b0, b1, eq, er, es, et, S, l, T, b2, b3, as, b4, b5 int32
	var b6, b7, n, b8, b9, y, d, eu, ev, ew, at, ex, ey, ca, cb, f int32
	var ez, au, eA, eB, cc, cd, eC, av, eD, eE, ce, cf, eF, aw, eG, eH int32
	var cg, ch, eI, o, eJ, ci, eK, eL, eM, eN, eO, ax, U, eP, cj, eQ int32
	var eR, eS, eT, eU, ay, ck, B, cl, e, cm, V, cn, eV, eW, eX, co int32
	var az, cp, cq, cr, cs, eY, ct, aA, aB, cu, W, eZ, e0, cv, C, e1 int32
	var cw, cx, cy, cz, cA, cB, cC, cD, aC, X, cE, e2, e3, e4, e5, cF int32
	var cG, cH, cI, aD, Y, cJ, cK, cL, cM, cN, cO, cP, cQ, aE, cR, e6 int32
	var cS, e7, cT, cU, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = db, dc, dj, dE, dF, dM, d7, d8, ef, ey, eB, eE, eH, eO, eU, e5
	cV = m.G0
	b = cV - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	Z = l1 + 16
	aa = cW + u
p:
	z = 0
	aF = Fn4625(m, Z, u, l2, z, 19636368, 1, 2, z, z, b+116)
	a = m.M
	if aF == z {
		c = z
		goto a
	}
	ab = aF
	aG = aa
K:
	if aG == 1 {
		p = 0
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	p = cX
L:
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if cY&2 == 0 {
		goto M
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[18]))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	aH = c0 + -1
	ac = cZ + aH*28
	aI = ac + 91548
	if 10 < uint32(aH) {
		goto N
	}
	aJ = ac + 97240
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[65])))
	if c1 == l0 {
		goto P
	}
	aK = aJ
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	E = c2
R:
	ad = 19716980
	c4 = m.G0
	r = c4 - 16
	m.G0 = r
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ae == 19614240 {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae+84)))
	if c5&536870912 != 0 {
		goto i
	}
	c6 = Fn2866(m, ae, 19614240)
	a = m.M
	if c6 != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	h = 0
d:
	m.G0 = r + 16
	if h != 0 {
		goto S
	}
	af = 0
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, uint32(de+88)))
	if aV == af {
		aW = af
		goto T
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	aW = df
T:
	if aW != 0 {
		c = af
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 19716980
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	dj = Fn4454(m, di, 16834592, b)
	a = m.M
	c = dh
a:
	m.G0 = b + 128
	return c
J:
	D = l1 + 16
	if D == 0 {
		Z = D
		aa = u
		goto p
	}
	if 2 <= uint32(u+-1) {
		Z = D
		aa = u
		goto p
	}
	ab = D
	aG = u
	goto K
S:
	aX = 0
	if h != 0 {
		goto U
	}
	Fn4503(m, 16937622, 714)
	a = m.M
q:
	a5 = -1
V:
	k = a5
r:
	if k < 0 {
		c = aX
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if dr&2 == 0 {
		goto W
	}
	ds = *(*int32)(unsafe.Add(a, _consts[18]))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	a6 = dt + -1
	ai = ds + a6*28
	a7 = ai + 91548
	if 10 < uint32(a6) {
		goto X
	}
	a8 = ai + 97240
Y:
	du = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	if du == l0 {
		goto Z
	}
	a9 = a8
aa:
	dv = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	I = dv
ab:
	aj = 19716948
	dx = m.G0
	s = dx - 16
	m.G0 = s
	ak = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ak == 19614240 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dy&536870912 != 0 {
		goto j
	}
	dz = Fn2866(m, ak, 19614240)
	a = m.M
	if dz != 0 {
		goto j
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	i = 0
e:
	m.G0 = s + 16
	if i != 0 {
		goto ac
	}
	bk = 0
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if bl == bk {
		bm = bk
		goto ad
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = dI
ad:
	if bm != 0 {
		c = aX
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19716948
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[8]))
	dM = Fn4454(m, dL, 16834592, b+16)
	a = m.M
	c = dK
	goto a
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	E = c3
	goto R
N:
	aJ = aI
	goto O
P:
	aK = aI
	goto Q
i:
	c7 = *(*int32)(unsafe.Add(a, _consts[66]))
	if c7 != 19646544 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, _consts[67]))
	if aL != -1 {
		aU = aL
		goto s
	}
ae:
	aM = Fn2347(m, ad)
	a = m.M
	if aM != -1 {
		aU = aM
		goto s
	}
	F = 0
	v = Fn4477(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	if c8 == aN {
		goto af
	}
	Fn4456(m, v)
	a = m.M
	h = F
	goto d
s:
	dc = Fn1934(m, E, ad, aU, r+12)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = dd
	goto d
af:
	aO = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if aO != 19614240 {
		goto ag
	}
	aQ = 17017318
	aR = aN
ah:
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	db = Fn4454(m, aR, aQ, r)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		h = F
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		h = F
		goto d
	}
	Fn2323(m, v)
	a = m.M
	h = F
	goto d
ag:
	c9 = Fn2866(m, aO, 19614240)
	a = m.M
	if c9 != 0 {
		goto ai
	}
	aP = 17017359
aj:
	da = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = aP
	aR = da
	goto ah
ai:
	aP = 17017318
	goto aj
U:
	dk = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+87))))
	if dl&1 == 0 {
		dm = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, dm, 16928100)
		a = m.M
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if !(15 < uint32(G)) {
		dn = *(*int32)(unsafe.Add(a, uint32(h+12)))
		k = dn * (1 - G&3)
		goto r
	}
	aY = 3
	aZ = int32(uint32(G) >> (uint(aY) % 32))
	a0 = G & aY
	a1 = aZ<<2 + h
	do = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ag = do
	ah = a1 + 4
	a2 = aZ + -1
ak:
	if 3 < uint32(ag) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ah)))
	H = dp | ag<<30
	a3 = a2 + -1
	if 0 < a3 {
		ag = H
		ah = ah + -4
		a2 = a3
		goto ak
	}
	if H < 0 {
		goto al
	}
	k = H * (1 - a0)
	goto r
k:
	dq = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dq, 16800745)
	a = m.M
	goto q
al:
	if uint32(a0) < 2 {
		goto k
	}
	a4 = -2147483648
	if H == a4 {
		a5 = a4
		goto V
	}
	goto k
ac:
	bn = 0
	if i != 0 {
		goto am
	}
	Fn4503(m, 16937622, 714)
	a = m.M
t:
	bv = -1
an:
	g = bv
u:
	if g < 0 {
		c = bn
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if dU&2 == 0 {
		goto ao
	}
	dV = *(*int32)(unsafe.Add(a, _consts[18]))
	dW = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	bw = dW + -1
	an = dV + bw*28
	bx = an + 91548
	if 10 < uint32(bw) {
		goto ap
	}
	by = an + 97240
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[65])))
	if dX == l0 {
		goto ar
	}
	bz = by
as:
	dY = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	N = dY
at:
	ao = 19717020
	d0 = m.G0
	t = d0 - 16
	m.G0 = t
	ap = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if ap == 19614240 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap+84)))
	if d1&536870912 != 0 {
		goto l
	}
	d2 = Fn2866(m, ap, 19614240)
	a = m.M
	if d2 != 0 {
		goto l
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	j = 0
f:
	m.G0 = t + 16
	if j != 0 {
		goto au
	}
	bK = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*int32)(unsafe.Add(a, uint32(ea+88)))
	if bL == bK {
		bM = bK
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = eb
av:
	if bM != 0 {
		c = bn
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19717020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[8]))
	ef = Fn4454(m, ee, 16834592, b+32)
	a = m.M
	c = ed
	goto a
W:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	I = dw
	goto ab
X:
	a8 = a7
	goto Y
Z:
	a9 = a7
	goto aa
j:
	dA = *(*int32)(unsafe.Add(a, _consts[68]))
	if dA != 19646544 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, _consts[69]))
	if ba != -1 {
		bj = ba
		goto v
	}
aw:
	bb = Fn2347(m, aj)
	a = m.M
	if bb != -1 {
		bj = bb
		goto v
	}
	J = 0
	w = Fn4477(m)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	if dB == bc {
		goto ax
	}
	Fn4456(m, w)
	a = m.M
	i = J
	goto e
v:
	dF = Fn1934(m, I, aj, bj, s+12)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = dG
	goto e
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bd != 19614240 {
		goto ay
	}
	bf = 17017318
	bg = bc
az:
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	dE = Fn4454(m, bg, bf, s)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		i = J
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		i = J
		goto e
	}
	Fn2323(m, w)
	a = m.M
	i = J
	goto e
ay:
	dC = Fn2866(m, bd, 19614240)
	a = m.M
	if dC != 0 {
		goto aA
	}
	be = 17017359
aB:
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = be
	bg = dD
	goto az
aA:
	be = 17017318
	goto aB
am:
	dN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+87))))
	if dO&1 == 0 {
		dP = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, dP, 16928100)
		a = m.M
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if !(15 < uint32(K)) {
		dQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
		g = dQ * (1 - K&3)
		goto u
	}
	bo = 3
	bp = int32(uint32(K) >> (uint(bo) % 32))
	bq = K & bo
	br = bp<<2 + i
	dR = *(*int32)(unsafe.Add(a, uint32(br+8)))
	al = dR
	am = br + 4
	bs = bp + -1
aC:
	if 3 < uint32(al) {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	L = dS | al<<30
	bt = bs + -1
	if 0 < bt {
		al = L
		am = am + -4
		bs = bt
		goto aC
	}
	if L < 0 {
		goto aD
	}
	g = L * (1 - bq)
	goto u
m:
	dT = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dT, 16800745)
	a = m.M
	goto t
aD:
	if uint32(bq) < 2 {
		goto m
	}
	bu = -2147483648
	if L == bu {
		bv = bu
		goto an
	}
	goto m
au:
	if j != 0 {
		goto aE
	}
	Fn4503(m, 16937622, 714)
	a = m.M
w:
	bU = -1
aF:
	R = bU
x:
	if 0 <= R {
		goto aG
	}
	c = 0
	goto a
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	N = dZ
	goto at
ap:
	by = bx
	goto aq
ar:
	bz = bx
	goto as
l:
	d3 = *(*int32)(unsafe.Add(a, _consts[70]))
	if d3 != 19646544 {
		goto aH
	}
	bA = *(*int32)(unsafe.Add(a, _consts[71]))
	if bA != -1 {
		bJ = bA
		goto y
	}
aH:
	bB = Fn2347(m, ao)
	a = m.M
	if bB != -1 {
		bJ = bB
		goto y
	}
	O = 0
	x = Fn4477(m)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if d4 == bC {
		goto aI
	}
	Fn4456(m, x)
	a = m.M
	j = O
	goto f
y:
	d8 = Fn1934(m, N, ao, bJ, t+12)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = d9
	goto f
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bD != 19614240 {
		goto aJ
	}
	bF = 17017318
	bG = bC
aK:
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	d7 = Fn4454(m, bG, bF, t)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		j = O
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		j = O
		goto f
	}
	Fn2323(m, x)
	a = m.M
	j = O
	goto f
aJ:
	d5 = Fn2866(m, bD, 19614240)
	a = m.M
	if d5 != 0 {
		goto aL
	}
	bE = 17017359
aM:
	d6 = *(*int32)(unsafe.Add(a, _consts[8]))
	bF = bE
	bG = d6
	goto aK
aL:
	bE = 17017318
	goto aM
aG:
	if q != 0 {
		goto aN
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+88)))
	if bX == bV {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	if en != 0 {
		y = bV
		goto c
	}
aO:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, bW, ep, 16896653)
	a = m.M
	d = eo
n:
	if d != 0 {
		goto aP
	}
	c = 0
	goto a
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+87))))
	if eh&1 == 0 {
		ei = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ei, 16928100)
		a = m.M
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if !(15 < uint32(P)) {
		ej = *(*int32)(unsafe.Add(a, uint32(j+12)))
		R = ej * (1 - P&3)
		goto x
	}
	bN = 3
	bO = int32(uint32(P) >> (uint(bN) % 32))
	bP = P & bN
	bQ = bO<<2 + j
	ek = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	aq = ek
	ar = bQ + 4
	bR = bO + -1
aQ:
	if 3 < uint32(aq) {
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	Q = el | aq<<30
	bS = bR + -1
	if 0 < bS {
		aq = Q
		ar = ar + -4
		bR = bS
		goto aQ
	}
	if Q < 0 {
		goto aR
	}
	R = Q * (1 - bP)
	goto x
o:
	em = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, em, 16800745)
	a = m.M
	goto w
aR:
	if uint32(bP) < 2 {
		goto o
	}
	bT = -2147483648
	if Q == bT {
		bU = bT
		goto aF
	}
	goto o
aP:
	if p == 0 {
		goto z
	}
	eu = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+87))))
	if ev&32 != 0 {
		goto z
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ew
	at = 0
	ex = *(*int32)(unsafe.Add(a, _consts[8]))
	ey = Fn4454(m, ex, 16779624, b+112)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		c = at
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		c = at
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = at
	goto a
c:
	d = y
	goto n
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bY == 19608672 {
		goto aS
	}
	if bY != 19637168 {
		goto aT
	}
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		y = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
	d = q
	goto n
aT:
	A = Fn591(m, q)
	a = m.M
	if A != 0 {
		goto aU
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = *(*int32)(unsafe.Add(a, _consts[8]))
	er = Fn4473(m, b1, eq)
	a = m.M
	if er == b0 {
		y = b0
		goto c
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, b1, et, 16912342)
	a = m.M
	d = es
	goto n
aU:
	S = 0
	l = Fn1692(m, S)
	a = m.M
	if l == S {
		n = S
		goto g
	}
	T = Fn1709(m, l, A)
	a = m.M
	if T != 0 {
		goto aV
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		n = S
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	as = 0
	if b3 == as {
		b6 = as
		b7 = l
		goto A
	}
	n = as
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		y = n
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		y = n
		goto c
	}
	Fn2323(m, A)
	a = m.M
	y = n
	goto c
A:
	Fn2323(m, b7)
	a = m.M
	n = b6
	goto g
aV:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if !(b4 <= 1073741823) {
		n = l
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		n = l
		goto g
	}
	b6 = l
	b7 = T
	goto A
z:
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if k == g {
		goto aW
	}
	if k <= f {
		goto aX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	au = 0
	eA = *(*int32)(unsafe.Add(a, _consts[8]))
	eB = Fn4454(m, eA, 17010044, b+80)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		c = au
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		c = au
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = au
	goto a
B:
	eI = m.G0
	o = eI - 32
	m.G0 = o
	eJ = Fn2836(m, l0)
	a = m.M
	ci = Fn1956(m, eJ, 19716948)
	a = m.M
	if ci != 0 {
		goto aY
	}
	eK = Fn4469(m)
	a = m.M
	if eK != 0 {
		e = 0
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eL
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[8]))
	eO = Fn4454(m, eN, 16834592, o)
	a = m.M
	e = eM
b:
	m.G0 = o + 32
	if e == 0 {
		goto aZ
	}
	if f == 0 {
		goto a0
	}
	cm = 16
	V = 0
	cn = f
a1:
	eV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV+87))))
	if eW&2 == 0 {
		co = d + cm
		goto a2
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	co = eX
a2:
	az = *(*int32)(unsafe.Add(a, uint32(co+V)))
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(e+cm+V))) = az
	cq = cn + -1
	if cq != 0 {
		V = V + 4
		cn = cq
		goto a1
	}
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto C
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto C
	}
	Fn2323(m, d)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if eY < 1 {
		goto D
	}
	if g <= f {
		goto E
	}
	ct = 20
	aA = f*ct - R*ct
	aB = f<<2 + e + 16
	cu = g - f
	W = 0
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+aA)))
	cv = b + 124
	C = Fn3310(m, e0)
	a = m.M
	if C != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cy = -1
a6:
	if -1 < cy {
		goto a7
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto F
	}
	Fn2323(m, e)
	a = m.M
F:
	c = 0
	goto a
aW:
	if f == k {
		goto B
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aw = 0
	eG = *(*int32)(unsafe.Add(a, _consts[8]))
	eH = Fn4454(m, eG, 17010105, b+64)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		c = aw
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		c = aw
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = aw
	goto a
aX:
	if uint32(f) <= uint32(g) {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	av = 0
	eD = *(*int32)(unsafe.Add(a, _consts[8]))
	eE = Fn4454(m, eD, 17009984, b+96)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		c = av
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		c = av
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = av
	goto a
aZ:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if cT <= 1073741823 {
		goto a8
	}
	c = 0
	goto a
aY:
	ax = 0
	U = Fn1792(m, ci)
	a = m.M
	if U < ax {
		e = ax
		goto b
	}
	eP = Fn2836(m, l0)
	a = m.M
	cj = Fn1956(m, eP, 19716980)
	a = m.M
	if cj != 0 {
		goto a9
	}
	eQ = Fn4469(m)
	a = m.M
	if eQ != 0 {
		e = ax
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eR
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[8]))
	eU = Fn4454(m, eT, 16834592, o+16)
	a = m.M
	e = eS
	goto b
a9:
	ay = 0
	ck = Fn1792(m, cj)
	a = m.M
	if ck < ay {
		e = ay
		goto b
	}
	B = Fn4590(m, l0, U)
	a = m.M
	if B == 0 {
		e = ay
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ck
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	if U == 0 {
		goto G
	}
	cl = U << 2
	if cl == 0 {
		goto G
	}
	base.MemoryFill(m, B+16, int32(0), cl)
G:
	e = B
	goto b
h:
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+3836)))
	cP = cO + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aE = e + -8
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aE
	cR = e + -4
	e6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ | e6&3
	cS = cN + 3824
	e7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP))) = aE
	c = e
	goto a
D:
	if g <= f {
		goto h
	}
	cH = 1
	if (g-f)&cH == 0 {
		aD = f
		goto ba
	}
	cI = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < cI {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = cI + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(e+16+f<<2))) = 19619644
	aD = f + 1
ba:
	if g == f+cH {
		goto h
	}
	Y = aD<<2 + e + 20
	cJ = g - aD
bc:
	cK = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = cK + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(Y+-4))) = 19619644
	cL = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < cL {
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = cL + 1
be:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 19619644
	cM = cJ + -2
	if cM != 0 {
		Y = Y + 8
		cJ = cM
		goto bc
	}
	goto h
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int32)(unsafe.Add(a, _consts[8]))
	e5 = Fn4454(m, e4, 17007713, b+48)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if cF <= 1073741823 {
		goto bf
	}
	c = 0
	goto a
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if e2 <= X {
		goto h
	}
	goto E
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cB != 0 {
		goto bh
	}
	cC = 19619644
	cD = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < cD {
		aC = cC
		X = W
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = cD + 1
	aC = cC
	X = W
H:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	cE = cu + -1
	if cE != 0 {
		aA = aA + 20
		aB = aB + 4
		cu = cE
		W = X
		goto a4
	}
	goto bg
a5:
	e1 = Fn1954(m, p, C, cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto I
	}
	Fn2323(m, C)
	a = m.M
I:
	cy = e1
	goto a6
bh:
	aC = cB
	X = W + 1
	goto H
bf:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		c = 0
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = 0
	goto a
a8:
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		c = 0
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = 0
	goto a
}
func Fn2899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, aj, g, ak, h, al, i, am, j, an, k, ao, l, ap int32
	var n, aq, o, ar, p, as, q, at, r, au, s, av, t, aw, u, ax int32
	var v, ay, w, az, x, aA, y, aB, z, aC, A, aD, B, aE, C, aF int32
	var D, aG, E, aH, F, aI, G, aJ, H, aK, I, aL, J, aM, K, aN int32
	var L, aO, N, aP, O, aQ, P, aR, Q, aS, R, aT, S, aU, T, aV int32
	var U, aW, V, aX, W, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, X, br, Y, bs, Z, bt, aa, bu, ab, bv, bw, ac, bx, by int32
	var bz, bA, ad, bB, ae, bC, af, bD, ag, bE, ah, c, bF, b, bG, bH int32
	var bI, ai, bJ, bK int32
	_, _, _ = bI, bJ, bK
	d = 65535
	e = l1 & d
	if uint32(e+-5) < 79 {
		goto b
	}
	switch e {
	case 0, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 107, 108:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
		ah = d
	}
h:
	c = ah & 65535
	bF = m.G0
	b = bF - 48
	m.G0 = b
	if 110 < uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16787291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	bI = Fn4454(m, bH, 17008072, b)
	a = m.M
g:
	m.G0 = b + 48
a:
	return 0
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ag == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	return bE
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if af == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af+8)))
	return bD
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if ae == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	return bC
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if ad == 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	return bB
b:
	switch l1&65535 + -5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 21:
		goto E
	case 22:
		goto F
	case 23:
		goto G
	case 24:
		goto H
	case 25:
		goto I
	case 26:
		goto J
	case 27:
		goto K
	case 28:
		goto L
	case 29:
		goto M
	case 30:
		goto N
	case 31:
		goto O
	case 32:
		goto P
	case 33:
		goto Q
	case 34:
		goto R
	case 35:
		goto S
	case 36:
		goto T
	case 37:
		goto U
	case 38:
		goto V
	case 39:
		goto W
	case 40:
		goto X
	case 41:
		goto Y
	case 42:
		goto Z
	case 43:
		goto aa
	case 44:
		goto ab
	case 45:
		goto ac
	case 46:
		goto ad
	case 47:
		goto ae
	case 48:
		goto af
	case 49:
		goto ag
	case 50:
		goto ah
	case 51:
		goto ai
	case 52:
		goto aj
	case 53:
		goto ak
	case 54:
		goto al
	case 55:
		goto am
	case 56:
		goto an
	case 57:
		goto ao
	case 58:
		goto ap
	case 59:
		goto aq
	case 60:
		goto ar
	case 61:
		goto as
	case 62:
		goto at
	case 63:
		goto au
	case 64:
		goto av
	case 65:
		goto aw
	case 66:
		goto ax
	case 67:
		goto ay
	case 68:
		goto az
	case 69:
		goto aA
	case 70:
		goto aB
	case 71:
		goto aC
	case 72:
		goto aD
	case 73:
		goto aE
	case 74:
		goto aF
	case 75:
		goto aG
	case 76:
		goto aH
	case 77:
		goto aI
	case 78:
	default:
		ah = l1
		goto h
	case 83:
		goto c
	case 84:
		goto d
	case 85:
		goto e
	case 86:
		goto f
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if bz&2 == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	return bA
aI:
	by = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	return by
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ac == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	return bx
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	return bw
aF:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ab == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	return bv
aE:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aa == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	return bu
aD:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if Z == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	return bt
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Y == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y+140)))
	return bs
aB:
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if X == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(X+136)))
	return br
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	return bq
az:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	return bp
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	return bo
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	return bn
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	return bm
av:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	return bl
au:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	return bk
at:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	return bj
as:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return bi
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	return bh
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	return bg
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	return bf
ao:
	be = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	return be
an:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	return bd
am:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	return bc
al:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	return bb
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	return ba
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	return a9
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	return a8
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	return a7
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	return a6
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+188)))
	return a5
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	return a4
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	return a3
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	return a2
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	return a1
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	return a0
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	return aZ
Y:
	W = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if W == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(W+8)))
	return aY
X:
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if V == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	return aX
W:
	U = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if U == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(U+12)))
	return aW
V:
	T = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if T == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(T+36)))
	return aV
U:
	S = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if S == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S+32)))
	return aU
T:
	R = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if R == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	return aT
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if Q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	return aS
R:
	P = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if P == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P+20)))
	return aR
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if O == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O+56)))
	return aQ
P:
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if N == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N+120)))
	return aP
O:
	L = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if L == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	return aO
N:
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if K == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K+48)))
	return aN
M:
	J = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if J == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J+12)))
	return aM
L:
	I = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if I == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I+20)))
	return aL
K:
	H = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if H == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H+28)))
	return aK
J:
	G = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if G == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G+60)))
	return aJ
I:
	F = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if F == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F+24)))
	return aI
H:
	E = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if E == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E+8)))
	return aH
G:
	D = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D+44)))
	return aG
F:
	C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if C == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C+40)))
	return aF
E:
	B = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if B == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B+64)))
	return aE
D:
	A = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A+108)))
	return aD
C:
	z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z+128)))
	return aC
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if y == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y+80)))
	return aB
A:
	x = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if x == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x+100)))
	return aA
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if w == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(w+88)))
	return az
y:
	v = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if v == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v+92)))
	return ay
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if u == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u+112)))
	return ax
w:
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if t == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t+84)))
	return aw
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if s == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s+96)))
	return av
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if r == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(r+124)))
	return au
t:
	q = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if q == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q+104)))
	return at
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if p == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(p+76)))
	return as
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if o == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o+132)))
	return ar
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if n == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+116)))
	return aq
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+72)))
	return ap
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if k == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+16)))
	return ao
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if j == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j+36)))
	return an
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i+52)))
	return am
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if h == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	return al
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if g == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+32)))
	return ak
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if f == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	return aj
i:
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	if c == 65535 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
		bJ = Fn4454(m, ai, 17004149, b+16)
		a = m.M
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16787291
	bK = Fn4454(m, ai, 16783658, b+32)
	a = m.M
	goto g
}
func Fn2955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, d, Y, bL, bM, bN, bO, bP, Z, r, bQ, aa, bR, ab, bS, A int32
	var bT, ac, B, ad, bU, ae, bV, C, af, bW, n, ag, ah, ai, D, aj int32
	var c, k, bX, bY, bZ, ak, E, al, am, b0, an, ao, F, G, H, I int32
	var b1, i, J, b2, b3, b4, ap, aq, l, b5, ar, as, b6, at, b7, au int32
	var av, b8, aw, ax, ay, b9, o, az, aA, aB, s, t, K, u, aC, aD int32
	var ca, aE, cb, cc, cd, ce, L, aF, aG, aH, aI, cf, aJ, cg, aK, aL int32
	var p, aM, aN, aO, ch, q, aP, ci, cj, ck, N, aQ, aR, aS, aT, aU int32
	var b, aV, v, cl, cm, O, cn, P, co, aW, cp, aX, aY, aZ, a0, cq int32
	var cr, cs, ct, cu, cv, cw, w, x, cx, cy, a1, h, a2, a3, a4, a5 int32
	var a6, Q, a7, cz, a8, cA, e, a9, ba, R, bb, bc, bd, S, T, be int32
	var cB, g, bf, cC, bg, bh, y, bi, bj, U, cD, cE, cF, bk, bl, cG int32
	var V, bm, bn, W, bo, bp, cH, cI, cJ, cK, bq, br, bs, bt, bu, bv int32
	var bw, cL, bx, by, bz, bA, bB, bC, bD, X, bE, bF, z, bG, bH, j int32
	var bI, bJ, f int32
	_, _, _, _, _ = bP, b8, ce, cu, cK
	bK = m.G0
	d = bK - 48
	m.G0 = d
	if l1 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	if bL == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bM
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = Fn4454(m, bO, 16806064, d+32)
	a = m.M
	f = bN
a:
	m.G0 = d + 48
	return f
m:
	Z = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(r+144)))
	if bQ == 0 {
		n = Z
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if aa&4 == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ab = l0 + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	if bS == 0 {
		goto F
	}
	A = 1
	bT = *(*int32)(unsafe.Add(a, uint32(r+444)))
	ac = *(*int32)(unsafe.Add(a, uint32(bT+16)))
	if ac < A {
		n = A
		goto c
	}
	B = ab + 4
	ad = ac
G:
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if bU != 0 {
		goto H
	}
	ae = ad + -1
	if ae == 0 {
		n = A
		goto c
	}
	B = B + 4
	ad = ae
	goto G
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if bX&2 == 0 {
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, _consts[18]))
	bZ = *(*int32)(unsafe.Add(a, uint32(k+180)))
	ak = bZ + -1
	E = bY + ak*28
	al = E + 91548
	if 10 < uint32(ak) {
		goto J
	}
	am = E + 97240
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	if b0 == k {
		goto L
	}
	an = am
M:
	ao = an + 16
N:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = 19703616
	I = d + 36
	b1 = m.G0
	i = b1 - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if J == 19614240 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if b2&536870912 != 0 {
		goto h
	}
	b3 = Fn2866(m, J, 19614240)
	a = m.M
	if b3 != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	K = -1
n:
	m.G0 = i + 16
	if K < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if u == 0 {
		goto O
	}
	aC = 19619644
	if u == aC {
		b = aC
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if ca&2 != 0 {
		b = u
		goto d
	}
	aE = 12
	cb = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	cc = *(*int32)(unsafe.Add(a, uint32(k+aE)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cb
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = Fn4454(m, cd, 16825911, d+16)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG == 0 {
		aS = L
		goto o
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		f = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		f = F
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = F
	goto a
P:
	D = 0
	aj = Fn2060(m, l0, D)
	a = m.M
	if aj == D {
		f = D
		goto a
	}
	c = aj
	goto g
p:
	if ag == 0 {
		goto P
	}
	ah = 19619644
	ai = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < ai {
		c = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ai + 1
	c = ah
	goto g
c:
	ag = n
	goto p
i:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if af == 0 {
		n = Z
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af+8)))
	n = base.B2i32(bW == 0)
	goto c
E:
	if aa&16 == 0 {
		goto Q
	}
	C = l0 + -12
	goto i
F:
	C = l0 + -12
	goto i
H:
	ag = 0
	goto p
Q:
	bV = Fn2363(m, l0)
	a = m.M
	C = bV
	goto i
I:
	ao = k + 132
	goto N
J:
	am = al
	goto K
L:
	an = al
	goto M
d:
	if l1 == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[74]))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(v+144)))
	if cl == 0 {
		O = aV
		goto R
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v+84)))
	O = int32(uint32(cm^-1)>>2)&4 + aV
R:
	cn = *(*int32)(unsafe.Add(a, uint32(v+104)))
	if 0 < cn {
		goto S
	}
	P = O
T:
	if b == 19619644 {
		aW = P
		goto U
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aW = co<<2 + P
U:
	cp = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if cp <= aW {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto r
	}
	Fn2323(m, b)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto s
	}
	Fn2323(m, c)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	cu = Fn4454(m, ct, 16798906, d)
	a = m.M
	f = cs
	goto a
h:
	b4 = *(*int32)(unsafe.Add(a, _consts[75]))
	if b4 != 19646544 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, _consts[76]))
	if ap != -1 {
		ay = ap
		goto t
	}
V:
	aq = Fn2347(m, H)
	a = m.M
	if aq != -1 {
		ay = aq
		goto t
	}
	l = Fn4477(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	if b5 == ar {
		goto W
	}
	Fn4456(m, l)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	K = -1
	goto n
t:
	b9 = Fn1934(m, G, H, ay, i+12)
	a = m.M
	if b9 != -3 {
		goto X
	}
	s = 0
	t = -1
k:
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	K = t
	goto n
W:
	as = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if as != 19614240 {
		goto Y
	}
	au = 17017318
	av = ar
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	b8 = Fn4454(m, av, au, i)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
	goto j
Y:
	b6 = Fn2866(m, as, 19614240)
	a = m.M
	if b6 != 0 {
		goto aa
	}
	at = 17017359
ab:
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	au = at
	av = b7
	goto Z
aa:
	at = 17017318
	goto ab
X:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		az = 0
		s = az
		t = az
		goto k
	}
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		s = o
		t = aA
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	s = o
	t = aA
	goto k
o:
	Fn2323(m, aS)
	a = m.M
	goto b
O:
	aH = Fn4741(m, 19709484)
	a = m.M
	if aH != 0 {
		p = aH
		goto ac
	}
	aI = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if aJ == aI {
		aK = aI
		goto ad
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cg
ad:
	if aK != 0 {
		goto b
	}
	aL = Fn4799(m, 19709484)
	a = m.M
	if aL == 0 {
		goto b
	}
	p = aL
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	aM = Fn920(m, 19705588, d+40, -2147483646, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		q = aM
		goto ae
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto af
	}
	Fn2323(m, p)
	a = m.M
af:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+36))
	q = ch
ae:
	if q == 0 {
		goto b
	}
	aP = 19619644
	if q == aP {
		b = aP
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&2 != 0 {
		b = q
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ck, 16895383)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	if aR != 0 {
		goto b
	}
	aS = N
	goto o
q:
	if b != 19619644 {
		goto ag
	}
	j = c
e:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		f = j
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		f = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = j
	goto a
S:
	P = O + 4
	goto T
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(1 <= cv) {
		j = c
		goto e
	}
	cw = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	if x == cw {
		goto ah
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78]))) = cy + -1
	Fn2386(m, x)
	a = m.M
	h = x
ai:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Q = h + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q
	a7 = h + -4
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | cz&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = a2
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a2
	a8 = a3 + 3824
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cA + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	e = h
aj:
	if e != 0 {
		goto ak
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto u
	}
	Fn2323(m, b)
	a = m.M
u:
	R = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		f = R
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		f = R
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = R
	goto a
ak:
	bd = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(bd)))
	if S < 1 {
		goto v
	}
	T = 0
	be = S
al:
	cB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = *(*int32)(unsafe.Add(a, uint32(cB+T)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
am:
	cC = Fn2340(m, l0, g, d+40)
	a = m.M
	if -1 < cC {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto w
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto w
	}
	Fn2323(m, b)
	a = m.M
w:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto x
	}
	Fn2323(m, e)
	a = m.M
x:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto y
	}
	Fn2323(m, c)
	a = m.M
y:
	f = 0
	goto a
ah:
	a1 = Fn4588(m, 19611248)
	a = m.M
	if a1 != 0 {
		h = a1
		goto ai
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto aj
v:
	cL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 1 <= cL {
		goto ao
	}
	z = c
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		j = z
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		j = z
		goto e
	}
	Fn2323(m, e)
	a = m.M
	j = z
	goto e
aq:
	bw = be + -1
	if bw != 0 {
		T = T + 4
		be = bw
		goto al
	}
	goto v
an:
	y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if y != 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if S == cH {
		goto aq
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[17]))
	cK = Fn4454(m, cJ, 16857246, cI)
	a = m.M
	goto f
ar:
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if cD&32 != 0 {
		goto as
	}
	if U == 19614240 {
		goto at
	}
	cE = Fn2866(m, U, 19614240)
	a = m.M
	if cE == 0 {
		goto au
	}
at:
	cF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cF, 16789825)
	a = m.M
	V = -1
z:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto A
	}
	Fn2323(m, g)
	a = m.M
A:
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	if bp != 0 {
		goto B
	}
	Fn2323(m, W)
	a = m.M
B:
	if V != 0 {
		goto f
	}
	goto l
as:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
av:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bl + 1
aw:
	cG = Fn1946(m, e, g, y)
	a = m.M
	V = cG
	goto z
au:
	Fn4503(m, 16937485, 2799)
	a = m.M
	V = -1
	goto z
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
ax:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by + 1
ay:
	bz = Fn2800(m, c, e)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto C
	}
	Fn2323(m, c)
	a = m.M
C:
	if bz != 0 {
		z = bz
		goto ap
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bC {
		goto D
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	if bD != 0 {
		goto D
	}
	Fn2323(m, b)
	a = m.M
D:
	X = 0
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		f = X
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		f = X
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = X
	goto a
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, cm, cn, co, cp, cq, cr, g, aw, cs, ax, E, ct, cu int32
	var ay, az, cv, aA, cw, cx, cy, cz, F, aB, G, u, aC, cA, H, aD int32
	var I, aE, cB, aF, J, aG, K, aH, aI, i, aJ, cC, n, d, aK, cD int32
	var cE, aL, L, aM, N, cF, aN, aO, cG, cH, cI, aP, cJ, cK, cL, aQ int32
	var aR, aS, v, w, cM, cN, aT, o, aU, aV, aW, aX, O, aY, cO, aZ int32
	var cP, e, cQ, a0, a1, cR, a2, P, a3, a4, x, j, f, k, a5, Q int32
	var a6, cS, cT, cU, a7, R, a8, a9, cV, ba, bb, bc, r, cW, cX, cY int32
	var bd, S, be, bf, cZ, bg, bh, bi, bj, T, bk, U, V, bl, bm, bn int32
	var bo, W, X, l, Y, bp, bq, c0, br, Z, y, bs, z, A, c1, aa int32
	var bt, c2, bu, bv, bw, s, ab, c3, B, c4, ac, ad, bx, by, c5, c6 int32
	var c7, c8, ae, bz, c9, C, af, bA, da, bB, bC, bD, bE, ag, ah, bF int32
	var db, D, ai, dc, aj, bG, dd, de, df, t, dg, bH, bI, p, q, dh int32
	var di, bJ, dj, dk, dl, dm, dn, do, bK, bL, ak, bM, bN, bO, al, am int32
	var dp, dq, bP, bQ, bR, bS, dr, ds, h, bT, dt, du, bU, an, bV, ao int32
	var dv, bW, bX, dw, dx, dy, bY, dz, dA, dB, ap, bZ, b0, b1, dC, dD int32
	var dE, b2, b3, dF, dG, dH, b4, aq, b5, ar, dI, b6, b7, dJ, dK, dL int32
	var b8, dM, dN, dO, b9, ca, cb, as, cc, cd, ce, cf, at, cg, au, av int32
	var dP, ch, dQ, dR, ci, cj, dS, dT, dU, dV, c int32
	_, _, _, _, _, _ = cn, cr, cz, c7, dE, dV
	ck = m.G0
	b = ck - 176
	m.G0 = b
	if l1 != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16941531
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = Fn4454(m, cm, 17026985, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 176
	return c
D:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if co&1 != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16941531
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
		cq = *(*int32)(unsafe.Add(a, _consts[8]))
		cr = Fn4454(m, cq, 17027074, b+96)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 16941531
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	g = -1
	aw = b + 80
	cs = m.G0
	ax = 16
	E = cs - ax
	m.G0 = E
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aw
	cu = Fn5582(m, ct, 16941618, 16963158, aw)
	a = m.M
	m.G0 = E + ax
	if cu < 0 {
		c = g
		goto a
	}
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(l1+ay)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if cv&ay == 0 {
		aA = 12
		cw = *(*int32)(unsafe.Add(a, uint32(az+aA)))
		cx = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw
		cy = *(*int32)(unsafe.Add(a, _consts[8]))
		cz = Fn4454(m, cy, 16833572, b+16)
		a = m.M
		c = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if F == 0 {
		goto E
	}
	if F < 1 {
		goto j
	}
	aB = l1 + 16
	if l0 == 19638760 {
		goto F
	}
	G = 0
G:
	u = *(*int32)(unsafe.Add(a, uint32(aB+G<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(aC+84)))
	if 0 <= cA {
		ci = aC
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if H == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aD < 1 {
		goto l
	}
	I = H + 16
	aE = aD
I:
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if cB == l0 {
		goto c
	}
	aF = aE + -1
	if aF == 0 {
		goto l
	}
	I = I + 4
	aE = aF
	goto I
k:
	cj = 12
	dS = *(*int32)(unsafe.Add(a, uint32(ci+cj)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+cj)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dU = *(*int32)(unsafe.Add(a, _consts[8]))
	dV = Fn4454(m, dU, 17026142, b+48)
	a = m.M
	c = g
	goto a
c:
	dR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, dR, 16902560)
	a = m.M
	c = g
	goto a
F:
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = *(*int32)(unsafe.Add(a, uint32(dP+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ch+84)))
	if -1 < dQ {
		ci = ch
		goto k
	}
	goto c
f:
	Fn2323(m, av)
	a = m.M
	c = au
	goto a
d:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if dF != l1 {
		goto J
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if dG&2 == 0 {
		goto m
	}
	dH = Fn4585(m, d)
	a = m.M
	if dH == 0 {
		goto n
	}
	b4 = d + -8
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if aq == 0 {
		goto n
	}
	b5 = -4
	ar = d + b5
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	b6 = dI & b5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq
	b7 = aq + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dJ&3 | b6
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = dK
	dL = *(*int32)(unsafe.Add(a, _consts[18]))
	b8 = dL + 3824
	dM = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = dM + -1
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dN & 1
n:
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dO {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1342177280
m:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	if ca != 0 {
		goto o
	}
	Fn2323(m, l1)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		c = g
		goto a
	}
	as = -1
	cc = cb + as
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc == 0 {
		au = as
		av = i
		goto f
	}
	c = as
	goto a
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
	goto d
E:
	dC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	dE = Fn4454(m, dD, 17021320, b+32)
	a = m.M
	c = g
	goto a
j:
	i = Fn2884(m, l1)
	a = m.M
	if i == 0 {
		c = g
		goto a
	}
	aJ = 0
	cC = Fn3009(m, l0, i, 16941531, aJ)
	a = m.M
	if cC == aJ {
		c = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aK {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK + 1
K:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if cD&2 == 0 {
		goto q
	}
	cE = Fn4585(m, l1)
	a = m.M
	if cE == 0 {
		goto r
	}
	aL = l1 + -8
	L = *(*int32)(unsafe.Add(a, uint32(aL)))
	if L == 0 {
		goto r
	}
	aM = -4
	N = l1 + aM
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	aN = cF & aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	aO = L + 4
	cG = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG&3 | aN
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH
	cI = *(*int32)(unsafe.Add(a, _consts[18]))
	aP = cI + 3824
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ + -1
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cK & 1
r:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1342177280
q:
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = l1
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = i
	aR = 0
	aS = 0
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	if w == aS {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79]))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))) = cN + -1
	Fn2386(m, w)
	a = m.M
	o = w
N:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	O = o + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = O
	aY = o + -4
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | cO&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aR
	aZ = aU + 3824
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cP + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	e = o
O:
	if e == 0 {
		goto d
	}
	cQ = Fn3010(m, l0, e)
	a = m.M
	if cQ < 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if cR != l1 {
		C = 0
		goto Q
	}
	Fn2931(m, l0, d)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a2 < 1 {
		bq = 0
		goto R
	}
	P = l1 + 16
	a3 = 0
	a4 = a2
S:
	x = -1
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Fn1809(m, l0)
	a = m.M
	if f == 0 {
		l = x
		goto b
	}
	k = Fn3643(m, l0, 0)
	a = m.M
	if k != 0 {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		l = x
		goto b
	}
	Q = -1
	a6 = a5 + Q
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 == 0 {
		W = Q
		X = f
		goto g
	}
	l = Q
b:
	if -1 < l {
		goto U
	}
	Y = x
V:
	bp = a4 + -1
	if bp != 0 {
		P = P + 4
		a3 = Y
		a4 = bp
		goto S
	}
	bq = Y
R:
	c0 = 0
	br = *(*int32)(unsafe.Add(a, _consts[81]))
	if br == c0 {
		goto W
	}
	Z = 19639200
	y = br
X:
	bs = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if y != 0 {
		goto Y
	}
	bu = b + 128
Z:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bw == bv {
		ae = y
		goto t
	}
	s = bw
	ab = b + 128
aa:
	if uint32(s) <= 19639200 {
		ad = s
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	B = s
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(B+-24)))
	if c4 != c3 {
		ad = B
		goto u
	}
	ac = B + -28
	if 19639200 < uint32(ac) {
		B = ac
		goto ab
	}
	ad = ac
u:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	bx = ab + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by != 0 {
		s = by
		ab = bx
		goto aa
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c5 == 0 {
		ae = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 128
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	c7 = Fn2995(m, l0, bs, b+120)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, _consts[81]))
	ae = c8
t:
	bz = Z + 28
	c9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c9 != 0 {
		Z = bz
		y = ae
		goto X
	}
W:
	Fn2854(m, l0)
	a = m.M
	C = bq
Q:
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if af != 0 {
		goto ac
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	goto j
v:
	aI = G + 1
	if aI != F {
		G = aI
		goto G
	}
	goto ad
l:
	K = u
ae:
	if K == l0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K+128)))
	if aH != 0 {
		K = aH
		goto ae
	}
	goto v
H:
	J = u
af:
	if J == l0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if aG != 0 {
		J = aG
		goto af
	}
	goto v
ag:
	e = aS
	goto O
M:
	aT = Fn4588(m, 19608672)
	a = m.M
	if aT == 0 {
		goto ag
	}
	o = aT
	goto N
P:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag+-1 < 0 {
		goto p
	}
	ah = ag<<2 + -4
	bF = ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(e+12)))
	D = *(*int32)(unsafe.Add(a, uint32(db+ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	ai = b + 64
	dc = m.G0
	aj = dc - 16
	m.G0 = aj
	bG = 4
	dd = *(*int32)(unsafe.Add(a, uint32(D+bG)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+87))))
	if de&bG != 0 {
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, df, 16900653)
	a = m.M
e:
	m.G0 = aj + 16
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = bR + 172
	dr = *(*int32)(unsafe.Add(a, uint32(bS)))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dr != ds {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bT + 1
aj:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bR+84))))
	if dt&2 == 0 {
		goto i
	}
	du = Fn4585(m, h)
	a = m.M
	if du == 0 {
		goto w
	}
	bU = h + -8
	an = *(*int32)(unsafe.Add(a, uint32(bU)))
	if an == 0 {
		goto w
	}
	bV = -4
	ao = h + bV
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	bW = dv & bV
	*(*int32)(unsafe.Add(a, uint32(bW))) = an
	bX = an + 4
	dw = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dw&3 | bW
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = dx
	dy = *(*int32)(unsafe.Add(a, _consts[18]))
	bY = dy + 3824
	dz = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dz + -1
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA & 1
w:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1342177280
i:
	*(*int32)(unsafe.Add(a, uint32(bS))) = h
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b0
	if b0 != 0 {
		goto h
	}
	Fn2323(m, ap)
	a = m.M
h:
	b1 = bF + -1
	if 0 < b1 {
		ah = ah + -4
		bF = b1
		goto ah
	}
	goto p
g:
	Fn2323(m, X)
	a = m.M
	l = W
	goto b
T:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if cS&2 == 0 {
		goto ak
	}
	cT = *(*int32)(unsafe.Add(a, _consts[18]))
	cU = *(*int32)(unsafe.Add(a, uint32(j+180)))
	a7 = cU + -1
	R = cT + a7*28
	a8 = R + 91548
	if 10 < uint32(a7) {
		goto al
	}
	a9 = R + 97240
am:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[65])))
	if cV == j {
		goto an
	}
	ba = a9
ao:
	bb = ba + 20
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		U = bc
		goto x
	}
	r = Fn1927(m)
	a = m.M
	if r == 0 {
		goto aq
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if cW&2 == 0 {
		goto ar
	}
	cX = *(*int32)(unsafe.Add(a, _consts[18]))
	cY = *(*int32)(unsafe.Add(a, uint32(j+180)))
	bd = cY + -1
	S = cX + bd*28
	be = S + 91548
	if 10 < uint32(bd) {
		goto as
	}
	bf = S + 97240
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	if cZ == j {
		goto au
	}
	bg = bf
av:
	*(*int32)(unsafe.Add(a, uint32(bg+20))) = r
	U = r
x:
	V = Fn1964(m, U, f, k)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto y
	}
	Fn2323(m, k)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		l = V
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		l = V
		goto b
	}
	W = V
	X = f
	goto g
ak:
	bb = j + 180
	goto ap
al:
	a9 = a8
	goto am
an:
	ba = a8
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(j+180))) = r
	U = r
	goto x
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto z
	}
	Fn2323(m, f)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		l = x
		goto b
	}
	T = -1
	bk = bj + T
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk == 0 {
		W = T
		X = k
		goto g
	}
	l = T
	goto b
as:
	bf = be
	goto at
au:
	bg = be
	goto av
U:
	Y = a3
	goto V
Y:
	z = 19639200
	A = b + 128
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if c1 != bs {
		aa = A
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	aa = A + 4
ax:
	bt = z + 28
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if c2 != 0 {
		z = bt
		A = aa
		goto aw
	}
	bu = aa
	goto Z
A:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto B
	}
	Fn2323(m, d)
	a = m.M
B:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		c = C
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE == 0 {
		au = C
		av = n
		goto f
	}
	c = C
	goto a
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[82]))))
	if bA == 255 {
		goto A
	}
	da = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[82]))) = uint8(da)
	goto A
ai:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	t = *(*int32)(unsafe.Add(a, uint32(D+8)))
	dg = Fn4626(m, 17038680, t, 2, 3)
	a = m.M
	if dg == 0 {
		goto e
	}
	if t < 1 {
		goto e
	}
	bH = t & 3
	if uint32(t) < 4 {
		bM = 0
		bN = ai
		goto ay
	}
	bI = 0
	p = D + 28
	q = ai
az:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	di = *(*int32)(unsafe.Add(a, uint32(p+-12)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	bJ = 4
	dj = *(*int32)(unsafe.Add(a, uint32(q+bJ)))
	dk = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	bK = 16
	bL = q + bK
	ak = bI + bJ
	if t&2147483644 != ak {
		bI = ak
		p = p + bK
		q = bL
		goto az
	}
	if bH == 0 {
		goto e
	}
	bM = ak
	bN = bL
ay:
	bO = bH
	al = bM<<2 + D + 16
	am = bN
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	bP = 4
	bQ = bO + -1
	if bQ != 0 {
		bO = bQ
		al = al + bP
		am = am + bP
		goto aA
	}
	goto e
J:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto C
	}
	Fn2323(m, d)
	a = m.M
C:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		c = g
		goto a
	}
	at = -1
	cg = cf + at
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		c = at
		goto a
	}
	au = at
	av = n
	goto f
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dX, b, i, z, bw, bx, by, bz, bA, aC, dY, dZ, bB, d0, d1, d2 int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, d3, bM, bN, d4, d5, bO int32
	var bP, bQ, d6, bR, d7, d8, bS, bT, d9, bU, ea, bV, P, bW, bX, bY int32
	var bZ, eb, o, b0, Q, ec, aD, ed, ee, ad, b1, ef, R, b2, b3, eg int32
	var b4, eh, b5, ei, b6, b7, ej, S, b8, b9, ek, el, ca, em, cb, en int32
	var cc, eo, aE, ep, aF, cd, ce, aG, aH, cf, aI, aJ, aK, ae, aL, aM int32
	var T, af, eq, aN, aO, c, cg, d, er, ag, es, ah, et, ch, ai, eu int32
	var aP, G, ci, cj, ck, cl, aQ, cm, cn, co, aR, cp, cq, ev, U, g int32
	var ew, aj, ex, ak, ey, cr, al, ez, aS, H, cs, ct, cu, cv, aT, cw int32
	var cx, cy, aU, cz, cA, eA, V, h, cB, cC, cD, W, cE, cF, eB, cG int32
	var e, cH, cI, cJ, X, cK, cL, eC, cM, f, Y, aV, cN, eD, eE, eF int32
	var cO, eG, eH, eI, cP, eJ, eK, eL, A, Z, aW, cQ, eM, eN, eO, cR int32
	var eP, eQ, eR, cS, eS, eT, eU, B, p, cT, aX, cU, eV, l, aY, am int32
	var eW, eX, cV, aZ, a0, eY, eZ, cW, a1, a2, e0, e1, cX, I, e2, e3 int32
	var e4, a3, cY, cZ, q, an, e5, e6, c0, a4, a5, e7, e8, c1, a6, a7 int32
	var e9, fa, c2, J, r, c3, a8, c4, fb, n, a9, ao, fc, fd, c5, ba int32
	var bb, fe, ff, c6, bc, bd, fg, fh, c7, K, fi, fj, fk, be, c8, c9 int32
	var s, ap, fl, fm, da, bf, bg, fn, fo, db, bh, bi, fp, fq, dc, L int32
	var fr, N, dd, aa, fs, de, df, dg, dh, ft, di, fu, fv, bj, fw, fx int32
	var dj, dk, fy, dl, dm, dn, do, fz, fA, C, aq, dp, dq, dr, fB, fC int32
	var fD, ds, dt, du, fE, fF, fG, dv, dw, D, bk, dx, t, fH, y, bl int32
	var bm, dy, dz, bn, fI, fJ, fK, dA, fL, u, bo, bp, fM, fN, fO, fP int32
	var dB, fQ, dC, ab, fR, fS, fT, bq, dD, ar, fU, dE, as, fV, dF, ac int32
	var fW, fX, fY, br, dG, E, fZ, f0, f1, bs, dH, f2, f3, f4, dI, f5 int32
	var bt, at, au, av, dJ, v, w, j, k, x, dK, dL, dM, dN, aw, dO int32
	var dP, ax, dQ, dR, ay, dS, dT, f6, F int32
	var f7, f8, f9, ga, gb, dU int64
	var gc, bu, gd, az, O, ge, bv, gf, dV, aA, aB, dW float64
	_, _, _, _ = eq, fw, f5, gf
	dX = m.G0
	b = dX - 256
	m.G0 = b
	if l3 != l4 {
		goto Z
	}
	i = Fn2333(m, l1)
	a = m.M
	if i != 0 {
		goto aa
	}
	F = -1
c:
	m.G0 = b + 256
	return F
Z:
	bY = -1
	bZ = 0
	eb = Fn3231(m, l1, l2, l3, l4, b+16, bZ, 62)
	a = m.M
	if eb == bZ {
		F = bY
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch o + -69 {
	case 0, 1, 2, 32, 33, 34, 41:
		goto ab
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40:
		goto A
	default:
	}
	if o != 0 {
		goto A
	}
ab:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 127
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dU
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q != 48 {
		goto ac
	}
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ec, 16844710)
	a = m.M
	bt = b0
B:
	at = 0
	au = bt
	av = -1
o:
	dJ = 0
	v = at
	w = au
	j = dJ
	k = dJ
	x = av
a:
	Fn2582(m, v)
	a = m.M
	Fn2582(m, w)
	a = m.M
	if k == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto p
	}
	Fn2323(m, k)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		goto q
	}
	Fn2323(m, j)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	if dP != 0 {
		goto r
	}
	Fn2323(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto s
	}
	Fn2323(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto t
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto t
	}
	Fn2323(m, ay)
	a = m.M
t:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2582(m, f6)
	a = m.M
	F = x
	goto c
aa:
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z != 0 {
		goto ad
	}
	P = 0
C:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		F = P
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		F = P
		goto c
	}
	Fn2323(m, i)
	a = m.M
	F = P
	goto c
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if bw&64 != 0 {
		aC = 127
		goto ae
	}
	bx = 2
	by = int32(uint32(bw)>>(uint(bx)%32)) & 7
	if by == bx {
		goto af
	}
	bz = 1114111
ag:
	if by == 1 {
		goto ah
	}
	bA = bz
ai:
	aC = bA
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dY) < uint32(aC) {
		goto aj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if z <= dZ-bB {
		bS = bB
		goto D
	}
aj:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d0 != 0 {
		goto E
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if d1 != 0 {
		goto E
	}
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(d2)
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	bD = i + 16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE&64 != 0 {
		bJ = 127
		goto al
	}
	bF = 2
	bG = int32(uint32(bE)>>(uint(bF)%32)) & 7
	if bG == bF {
		goto am
	}
	bH = 1114111
an:
	if bG == 1 {
		goto ao
	}
	bI = bH
ap:
	bJ = bI
al:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bK&32 == 0 {
		goto aq
	}
	if bK&64 != 0 {
		goto ar
	}
	bL = 28
as:
	bM = i + bL
at:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = bM
	bN = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d4 != 0 {
		bO = bN
		bP = bN
		goto au
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bO = int32(uint32(d5)>>2) & 7
	bP = z
au:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bO
	bQ = l0 + 20
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d6 + z
	P = 0
	goto C
af:
	bz = 65535
	goto ag
ah:
	bA = 255
	goto ai
F:
	P = bV
	goto C
D:
	bT = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, d9, bS, i, bT, z)
	a = m.M
	bU = l0 + 20
	ea = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ea + z
	bV = bT
	goto F
E:
	bR = -1
	d7 = Fn3247(m, l0, z, aC)
	a = m.M
	if d7 == bR {
		bV = bR
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bS = d8
	goto D
am:
	bH = 65535
	goto an
ao:
	bI = 255
	goto ap
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bM = d3
	goto at
ar:
	bL = 20
	goto as
G:
	bt = 0
	goto B
A:
	f2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(o+-33) < 95 {
		goto av
	}
	dI = 17024867
aw:
	f5 = Fn4454(m, f4, dI, b)
	a = m.M
	F = bY
	goto c
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aD == 61 {
		ed = 0
		ee = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ee, 16844766)
		a = m.M
		bt = ed
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b1 == 19579228 {
		goto ax
	}
	ef = Fn2866(m, b1, 19579228)
	a = m.M
	if ef == 0 {
		goto ay
	}
ax:
	gc = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	O = gc
H:
	if base.F64_ne(O, float64(-1)) != 0 {
		goto az
	}
	b4 = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(eh+88)))
	if b5 == b4 {
		b6 = b4
		goto aA
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	b6 = ei
aA:
	if b6 != 0 {
		goto G
	}
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b7 == 19579228 {
		goto aB
	}
	ej = Fn2866(m, b7, 19579228)
	a = m.M
	if ej == 0 {
		goto aC
	}
aB:
	ge = *(*float64)(unsafe.Add(a, uint32(l1+16)))
	aB = ge
I:
	if base.F64_ne(aB, float64(-1)) != 0 {
		goto aD
	}
	ca = 0
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*int32)(unsafe.Add(a, uint32(em+88)))
	if cb == ca {
		cc = ca
		goto aE
	}
	en = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	cc = en
aE:
	if cc != 0 {
		goto G
	}
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eo != 0 {
		goto aF
	}
	aE = 0
aG:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ep != 0 {
		goto aH
	}
	aF = aE
aI:
	cd = 6
	ce = 103
	if o != 110 {
		goto aJ
	}
	aG = 1
	aJ = cd
	aK = ce
	ae = aG
	aL = 103
	aM = aG
	T = aG
J:
	af = -1
	eq = base.B2i32(ad < 0)
	if ad < 0 {
		goto aK
	}
	aN = aK
aL:
	if ad < 0 {
		goto aM
	}
	aO = ad
aN:
	c = Fn5795(m, O, aN, aO, aF, b+80)
	a = m.M
	if c != 0 {
		goto aO
	}
	cg = 0
	at = cg
	au = cg
	av = af
	goto o
ay:
	R = Fn1056(m, l1)
	a = m.M
	if R == 0 {
		goto aP
	}
	bu = *(*float64)(unsafe.Add(a, uint32(R+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		az = bu
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		az = bu
		goto j
	}
	Fn2323(m, R)
	a = m.M
	O = bu
	goto H
j:
	O = az
	goto H
aP:
	eg = Fn4469(m)
	a = m.M
	if eg != 0 {
		az = float64(-1)
		goto j
	}
	gd = Fn1450(m, l1)
	a = m.M
	az = gd
	goto j
aC:
	S = Fn1056(m, l1)
	a = m.M
	if S == 0 {
		goto aQ
	}
	bv = *(*float64)(unsafe.Add(a, uint32(S+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		aA = bv
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		aA = bv
		goto k
	}
	Fn2323(m, S)
	a = m.M
	aB = bv
	goto I
k:
	aB = aA
	goto I
aQ:
	ek = Fn4469(m)
	a = m.M
	if ek != 0 {
		aA = float64(-1)
		goto k
	}
	gf = Fn1450(m, l1)
	a = m.M
	el = Fn4469(m)
	a = m.M
	if el != 0 {
		goto aR
	}
	dV = float64(0)
aS:
	aA = dV
	goto k
aR:
	dV = float64(-1)
	goto aS
aF:
	aE = 4
	goto aG
aH:
	aF = aE | 8
	goto aI
aJ:
	if o != 0 {
		goto aT
	}
	dW = float64(1)
	aH = base.F64_eq(O, float64(0)) & base.F64_eq(base.F64_copysign(dW, O), dW)
	if aH != 0 {
		goto aU
	}
	cf = 3
aV:
	aJ = 0
	aK = ce
	ae = aH
	aL = 114
	aM = cf
	T = aH ^ 1
	goto J
aT:
	aI = 1
	aJ = cd
	aK = o
	ae = aI
	aL = o
	aM = aI
	T = aI
	goto J
aU:
	cf = 1
	goto aV
aO:
	d = Fn5795(m, aB, aN, aO, aF, b+76)
	a = m.M
	if d != 0 {
		goto aW
	}
	at = c
	au = 0
	av = af
	goto o
aK:
	aN = aL
	goto aL
aM:
	aO = aJ
	goto aN
aW:
	if c&3 == 0 {
		G = c
		goto d
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if er != 0 {
		goto aX
	}
	g = c - c
aY:
	if d&3 == 0 {
		H = d
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ew != 0 {
		goto aZ
	}
	h = d - d
a0:
	if g != 1 {
		goto a1
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cC = cB & 255
	if cB < 0 {
		goto a2
	}
	cD = cC*24 + 19724404
a3:
	e = cD
K:
	if e == 0 {
		at = c
		au = d
		av = af
		goto o
	}
	if h != 1 {
		goto a4
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cI = cH & 255
	if cH < 0 {
		goto a5
	}
	cJ = cI*24 + 19724404
a6:
	f = cJ
L:
	if f != 0 {
		goto a7
	}
	v = c
	w = d
	j = 0
	k = e
	x = af
	goto a
f:
	g = U - c
	goto aY
d:
	ci = G + -5
	cj = G + -4
a8:
	ck = 4
	cl = ci + ck
	aQ = cj + ck
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cn = -2139062144
	if (16843008-cm|cm)&cn == cn {
		ci = cl
		cj = aQ
		goto a8
	}
	co = cl
	aR = aQ
a9:
	cp = 1
	cq = co + cp
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ev != 0 {
		co = cq
		aR = aR + cp
		goto a9
	}
	U = cq
	goto f
aX:
	ag = c + 1
	if ag&3 == 0 {
		G = ag
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if es == 0 {
		U = ag
		goto f
	}
	ah = c + 2
	if ah&3 == 0 {
		G = ah
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if et == 0 {
		U = ah
		goto f
	}
	ch = 3
	ai = c + ch
	if ai&ch == 0 {
		G = ai
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if eu == 0 {
		U = ai
		goto f
	}
	aP = c + 4
	if aP&3 != 0 {
		U = aP
		goto f
	}
	G = aP
	goto d
g:
	h = V - d
	goto a0
e:
	cs = H + -5
	ct = H + -4
ba:
	cu = 4
	cv = cs + cu
	aT = ct + cu
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	cx = -2139062144
	if (16843008-cw|cw)&cx == cx {
		cs = cv
		ct = aT
		goto ba
	}
	cy = cv
	aU = aT
bb:
	cz = 1
	cA = cy + cz
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if eA != 0 {
		cy = cA
		aU = aU + cz
		goto bb
	}
	V = cA
	goto g
aZ:
	aj = d + 1
	if aj&3 == 0 {
		H = aj
		goto e
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ex == 0 {
		V = aj
		goto g
	}
	ak = d + 2
	if ak&3 == 0 {
		H = ak
		goto e
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ey == 0 {
		V = ak
		goto g
	}
	cr = 3
	al = d + cr
	if al&cr == 0 {
		H = al
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ez == 0 {
		V = al
		goto g
	}
	aS = d + 4
	if aS&3 != 0 {
		V = aS
		goto g
	}
	H = aS
	goto e
a1:
	W = Fn3297(m, g, 127)
	a = m.M
	if W != 0 {
		goto bc
	}
	e = 0
	goto K
a2:
	cD = cC<<5 + 19723380
	goto a3
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if cE&32 == 0 {
		goto bd
	}
	if cE&64 != 0 {
		goto be
	}
	cF = 28
bf:
	cG = W + cF
bg:
	if g == 0 {
		goto bh
	}
	base.MemoryCopy(m, cG, c, g)
bh:
	e = W
	goto K
bd:
	eB = *(*int32)(unsafe.Add(a, uint32(W+28)))
	cG = eB
	goto bg
be:
	cF = 20
	goto bf
a7:
	Y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = Y & 32
	switch int32(uint32(Y)>>2)&7 + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	if aV == 0 {
		goto bk
	}
	if Y&64 != 0 {
		goto bl
	}
	cP = 28
bm:
	eJ = *(*int32)(unsafe.Add(a, uint32(e+cP)))
	A = eJ
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aW = Z & 32
	switch int32(uint32(Z)>>2)&7 + -1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	if aW == 0 {
		goto bp
	}
	if Z&64 != 0 {
		goto bq
	}
	cS = 28
br:
	eS = *(*int32)(unsafe.Add(a, uint32(f+cS)))
	B = eS
i:
	p = base.B2i32(A == 45)
	cT = b + 196
	aX = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aX&32 == 0 {
		goto bs
	}
	if aX&64 != 0 {
		goto bt
	}
	cU = 28
bu:
	l = e + cU
bv:
	aY = int32(uint32(aX)>>2) & 7
	if g <= p {
		cZ = p
		goto M
	}
	switch aY + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	a1 = l + p<<2
	a2 = p
by:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0<<2)+uint32(_consts[4]))))
	if e1&4 == 0 {
		I = a2
		goto u
	}
	cX = a2 + 1
	if g == cX {
		goto v
	}
	a1 = a1 + 4
	a2 = cX
	goto by
a4:
	X = Fn3297(m, h, 127)
	a = m.M
	if X != 0 {
		goto bz
	}
	f = 0
	goto L
a5:
	cJ = cI<<5 + 19723380
	goto a6
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if cK&32 == 0 {
		goto bA
	}
	if cK&64 != 0 {
		goto bB
	}
	cL = 28
bC:
	cM = X + cL
bD:
	if h == 0 {
		goto bE
	}
	base.MemoryCopy(m, cM, d, h)
bE:
	f = X
	goto L
bA:
	eC = *(*int32)(unsafe.Add(a, uint32(X+28)))
	cM = eC
	goto bD
bB:
	cL = 20
	goto bC
bj:
	if aV == 0 {
		goto bF
	}
	if Y&64 != 0 {
		goto bG
	}
	cO = 28
bH:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(e+cO))))
	A = eG
	goto h
bi:
	if aV == 0 {
		goto bI
	}
	if Y&64 != 0 {
		goto bJ
	}
	cN = 28
bK:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e+cN))))
	A = eD
	goto h
bI:
	eE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	A = eF
	goto h
bJ:
	cN = 20
	goto bK
bF:
	eH = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	A = eI
	goto h
bG:
	cO = 20
	goto bH
bk:
	eK = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	A = eL
	goto h
bl:
	cP = 20
	goto bm
bo:
	if aW == 0 {
		goto bL
	}
	if Z&64 != 0 {
		goto bM
	}
	cR = 28
bN:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(f+cR))))
	B = eP
	goto i
bn:
	if aW == 0 {
		goto bO
	}
	if Z&64 != 0 {
		goto bP
	}
	cQ = 28
bQ:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(f+cQ))))
	B = eM
	goto i
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(f+28)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	B = eO
	goto i
bP:
	cQ = 20
	goto bQ
bL:
	eQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	B = eR
	goto i
bM:
	cR = 20
	goto bN
bp:
	eT = *(*int32)(unsafe.Add(a, uint32(f+28)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	B = eU
	goto i
bq:
	cS = 20
	goto br
bR:
	r = base.B2i32(B == 45)
	c3 = b + 192
	a8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if a8&32 == 0 {
		goto bS
	}
	if a8&64 != 0 {
		goto bT
	}
	c4 = 28
bU:
	n = f + c4
bV:
	a9 = int32(uint32(a8)>>2) & 7
	if h <= r {
		c9 = r
		goto N
	}
	switch a9 + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	bc = n + r<<2
	bd = r
bY:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg<<2)+uint32(_consts[4]))))
	if fh&4 == 0 {
		K = bd
		goto w
	}
	c7 = bd + 1
	if h == c7 {
		goto x
	}
	bc = bc + 4
	bd = c7
	goto bY
bs:
	eV = *(*int32)(unsafe.Add(a, uint32(e+28)))
	l = eV
	goto bv
bt:
	cU = 20
	goto bu
O:
	if g <= q {
		J = q
		goto l
	}
	switch aY + -1 {
	case 0:
		goto bZ
	case 1:
		goto b0
	default:
	}
	a6 = q
	a7 = l + q<<2
b1:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9<<2)+uint32(_consts[4]))))
	if fa&4 == 0 {
		J = a6
		goto l
	}
	c2 = a6 + 1
	if g != c2 {
		a6 = c2
		a7 = a7 + 4
		goto b1
	}
P:
	J = g
l:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = J - q
	*(*int32)(unsafe.Add(a, uint32(b+212))) = g - J
	goto bR
M:
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	q = cZ
	goto O
v:
	cZ = g
	goto M
u:
	switch aY + -1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l+I<<2)))
	a3 = e4
Q:
	cY = base.B2i32(a3 == 46)
	*(*int32)(unsafe.Add(a, uint32(cT))) = cY
	q = I + cY
	goto O
bx:
	aZ = l + p<<1
	a0 = p
b4:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY<<2)+uint32(_consts[4]))))
	if eZ&4 == 0 {
		I = a0
		goto u
	}
	cW = a0 + 1
	if g != cW {
		aZ = aZ + 2
		a0 = cW
		goto b4
	}
	goto v
bw:
	am = p
b5:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l+am))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW<<2)+uint32(_consts[4]))))
	if eX&4 == 0 {
		I = am
		goto u
	}
	cV = am + 1
	if g != cV {
		am = cV
		goto b5
	}
	goto v
b3:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(l+I<<1))))
	a3 = e3
	goto Q
b2:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+I))))
	a3 = e2
	goto Q
b0:
	a4 = q
	a5 = l + q<<1
b6:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[4]))))
	if e8&4 == 0 {
		J = a4
		goto l
	}
	c1 = a4 + 1
	if g != c1 {
		a4 = c1
		a5 = a5 + 2
		goto b6
	}
	goto P
bZ:
	an = q
b7:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+an))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5<<2)+uint32(_consts[4]))))
	if e6&4 == 0 {
		J = an
		goto l
	}
	c0 = an + 1
	if g != c0 {
		an = c0
		goto b7
	}
	goto P
b8:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 110 {
		goto b9
	}
	N = fr
ca:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aa = b + 56
	switch N + -95 {
	case 0, 1:
		goto cb
	case 2:
		goto cc
	default:
	}
	if N == 0 {
		goto cd
	}
	if N != 44 {
		goto m
	}
cb:
	fs = Fn3335(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = fs
	de = 44
	if N == de {
		goto ce
	}
	df = 95
cf:
	dg = Fn3335(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = dg
	dh = -1
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ft == 0 {
		C = dh
		goto b
	}
	if dg == 0 {
		C = dh
		goto b
	}
	if N == 96 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 17038679
m:
	if dd == 0 {
		goto ch
	}
	dl = 44
	if dd == dl {
		goto ci
	}
	dm = 95
cj:
	dn = Fn3335(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = dn
	if dn != 0 {
		goto ck
	}
	aq = -1
y:
	if aq == -1 {
		v = c
		w = d
		j = f
		k = e
		x = -1
		goto a
	}
	dp = -1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 257698037760
	dq = 0
	if A == 45 {
		goto cl
	}
	dr = dq
cm:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ds = Fn3236(m, b+140, dq, dr, p, g, fB, fC, fD, b+56, b+216, b+84)
	a = m.M
	if ds == -1 {
		v = c
		w = d
		j = f
		k = e
		x = dp
		goto a
	}
	if B == 45 {
		goto cn
	}
	dt = 0
co:
	if T == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 43
cp:
	du = -1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dv = Fn3236(m, b+88, 0, dt, r, h, fE, fF, fG, b+56, b+216, b+84)
	a = m.M
	if dv == du {
		v = c
		w = d
		j = f
		k = e
		x = du
		goto a
	}
	if T != 0 {
		goto cq
	}
	dw = 0
cr:
	D = dw + aM + dv
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bk < D {
		goto cs
	}
	dx = bk
ct:
	if bk < 0 {
		goto cu
	}
	t = dx
cv:
	if aD == 94 {
		goto cw
	}
	if aD != 62 {
		goto cx
	}
	y = t - D
R:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(Q) < uint32(bl) {
		goto cy
	}
	bm = Q
cz:
	dy = y + D
	if t != dy {
		goto cA
	}
	dz = bl
cB:
	if y != 0 {
		goto cC
	}
	bn = dz
cD:
	fI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(fI) < uint32(bn) {
		goto cE
	}
	if t == 0 {
		goto z
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	fK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if fJ-fK < t {
		goto S
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = t - dy
	if y == 0 {
		goto cF
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn3438(m, fM, fN, y, Q)
	a = m.M
cF:
	if bp == 0 {
		goto cG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	fP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn3438(m, fO, y+D+fP, bp, Q)
	a = m.M
cG:
	dB = l0 + 20
	fQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = fQ + y
	if ae != 0 {
		goto cH
	}
	dC = l0 + 20
	ab = *(*int32)(unsafe.Add(a, uint32(dC)))
	switch bo + -1 {
	case 0:
		goto cI
	case 1:
		goto cJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+ab<<2))) = 40
	bq = ab
T:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bq + 1
cH:
	if T == 0 {
		goto cK
	}
	dD = -1
	ar = 0
	fU = Fn3237(m, l0, b+140, e, p, ar, ar, ar, b+56, ar)
	a = m.M
	if fU == dD {
		v = c
		w = d
		j = f
		k = e
		x = dD
		goto a
	}
cK:
	dE = -1
	as = 0
	fV = Fn3237(m, l0, b+88, f, r, as, as, as, b+56, as)
	a = m.M
	if fV == dE {
		v = c
		w = d
		j = f
		k = e
		x = dE
		goto a
	}
	dF = l0 + 20
	ac = *(*int32)(unsafe.Add(a, uint32(dF)))
	switch bo + -1 {
	case 0:
		goto cL
	case 1:
		goto cM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+ac<<2))) = 106
	br = ac
U:
	dG = l0 + 20
	E = br + 1
	*(*int32)(unsafe.Add(a, uint32(dG))) = E
	if ae != 0 {
		dH = E
		goto cN
	}
	switch bo + -1 {
	case 0:
		goto cO
	case 1:
		goto cP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+E<<2))) = 41
	bs = E
V:
	dH = bs + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH + bp
	v = c
	w = d
	j = f
	k = e
	x = 0
	goto a
bS:
	fb = *(*int32)(unsafe.Add(a, uint32(f+28)))
	n = fb
	goto bV
bT:
	c4 = 20
	goto bU
W:
	if h <= s {
		L = s
		goto n
	}
	switch a9 + -1 {
	case 0:
		goto cQ
	case 1:
		goto cR
	default:
	}
	bh = s
	bi = n + s<<2
cS:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[4]))))
	if fq&4 == 0 {
		L = bh
		goto n
	}
	dc = bh + 1
	if h != dc {
		bh = dc
		bi = bi + 4
		goto cS
	}
X:
	L = h
n:
	*(*int32)(unsafe.Add(a, uint32(b+200))) = L - s
	*(*int32)(unsafe.Add(a, uint32(b+208))) = h - L
	goto b8
N:
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	s = c9
	goto W
x:
	c9 = h
	goto N
w:
	switch a9 + -1 {
	case 0:
		goto cT
	case 1:
		goto cU
	default:
	}
	fk = *(*int32)(unsafe.Add(a, uint32(n+K<<2)))
	be = fk
Y:
	c8 = base.B2i32(be == 46)
	*(*int32)(unsafe.Add(a, uint32(c3))) = c8
	s = K + c8
	goto W
bX:
	ba = n + r<<1
	bb = r
cV:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe<<2)+uint32(_consts[4]))))
	if ff&4 == 0 {
		K = bb
		goto w
	}
	c6 = bb + 1
	if h != c6 {
		ba = ba + 2
		bb = c6
		goto cV
	}
	goto x
bW:
	ao = r
cW:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(n+ao))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc<<2)+uint32(_consts[4]))))
	if fd&4 == 0 {
		K = ao
		goto w
	}
	c5 = ao + 1
	if h != c5 {
		ao = c5
		goto cW
	}
	goto x
cU:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(n+K<<1))))
	be = fj
	goto Y
cT:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(n+K))))
	be = fi
	goto Y
cR:
	bf = s
	bg = n + s<<1
cX:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn<<2)+uint32(_consts[4]))))
	if fo&4 == 0 {
		L = bf
		goto n
	}
	db = bf + 1
	if h != db {
		bf = db
		bg = bg + 2
		goto cX
	}
	goto X
cQ:
	ap = s
cY:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(n+ap))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl<<2)+uint32(_consts[4]))))
	if fm&4 == 0 {
		L = ap
		goto n
	}
	da = ap + 1
	if h != da {
		ap = da
		goto cY
	}
	goto X
b9:
	N = 97
	goto ca
b:
	aq = C
	goto y
cd:
	fx = Fn3335(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	dj = Fn2414(m, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+60))) = dj
	dk = -1
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fy == 0 {
		C = dk
		goto b
	}
	if dj == 0 {
		C = dk
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 17111357
	goto m
cg:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 17038677
	goto m
cc:
	di = Fn9400(m)
	a = m.M
	fu = Fn5858(m, di, aa, b+60)
	a = m.M
	if fu < 0 {
		C = -1
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(di+8)))
	bj = Fn2585(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bj
	if bj != 0 {
		goto cZ
	}
	fw = Fn4493(m)
	a = m.M
	aq = -1
	goto y
ce:
	df = de
	goto cf
cZ:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = bj
	goto m
ch:
	fA = Fn2414(m, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = fA
	C = 0
	goto b
ci:
	dm = dl
	goto cj
ck:
	do = b + 68
	fz = *(*int32)(unsafe.Add(a, uint32(do)))
	if fz != 17111357 {
		C = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = 17038679
	aq = 0
	goto y
cl:
	dr = 45
	goto cm
cn:
	dt = 45
	goto co
cq:
	dw = ds
	goto cr
cs:
	dx = D
	goto ct
cu:
	t = D
	goto cv
cx:
	y = 0
	goto R
cw:
	fH = base.I32_div_s(t-D, int32(2))
	y = fH
	goto R
S:
	dA = -1
	fL = Fn3247(m, l0, t, bn)
	a = m.M
	if fL == dA {
		v = c
		w = d
		j = f
		k = e
		x = dA
		goto a
	}
	goto z
cE:
	if t == 0 {
		goto z
	}
	goto S
cy:
	bm = bl
	goto cz
cA:
	dz = bm
	goto cB
cC:
	bn = bm
	goto cD
cJ:
	fT = 40
	*(*uint16)(unsafe.Add(a, uint32(u+ab<<1))) = uint16(fT)
	bq = ab
	goto T
cI:
	fR = 40
	*(*uint8)(unsafe.Add(a, uint32(u+ab))) = uint8(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(dC)))
	bq = fS
	goto T
cM:
	fY = 106
	*(*uint16)(unsafe.Add(a, uint32(u+ac<<1))) = uint16(fY)
	br = ac
	goto U
cL:
	fW = 106
	*(*uint8)(unsafe.Add(a, uint32(u+ac))) = uint8(fW)
	fX = *(*int32)(unsafe.Add(a, uint32(dF)))
	br = fX
	goto U
cP:
	f1 = 41
	*(*uint16)(unsafe.Add(a, uint32(u+E<<1))) = uint16(f1)
	bs = E
	goto V
cO:
	fZ = 41
	*(*uint8)(unsafe.Add(a, uint32(u+E))) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bs = f0
	goto V
av:
	dI = 17024922
	goto aw
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b2, g, f, O, P, ar, as, q, h, B, C, k, r, at, b3, au int32
	var b4, av, b5, aw, b6, ax, b7, ay, b8, az, aA, s, aB, aC, b9, ca int32
	var aD, cb, aE, cc, aF, cd, aG, ce, aH, cf, aI, cg, Q, aJ, ch, i int32
	var u, ci, aK, aL, v, aM, cj, ck, aN, aO, aP, aQ, R, cl, S, aR int32
	var aS, cm, cn, T, co, cp, U, aT, aU, d, aV, aW, aX, aY, aZ, c int32
	var a0, a1, cq, cr, cs, ct, cu, cv, cw, a2, V, p, a3, w, a4, W int32
	var x, y, X, a5, cx, a6, cy, a7, cz, a8, cA, a9, cB, ba, cC, Y int32
	var Z, cD, aa, cE, bb, ab, bc, cF, bd, cG, l, be, cH, cI, cJ, cK int32
	var cL, cM, cN, D, bf, bg, ac, bh, cO, cP, bi, bj, b, cQ, cR, cS int32
	var cT, E, bk, cU, cV, cW, cX, cY, z, cZ, ad, c0, bl, j, c1, bm int32
	var c2, bn, F, G, c3, bo, c4, bp, bq, A, br, c5, c6, ae, c7, af int32
	var bs, t, bt, ag, bu, ah, c8, c9, bv, bw, da, db, H, bx, dc, dd int32
	var de, df, dg, by, dh, di, ai, bz, bA, I, aj, bB, dj, J, bC, ak int32
	var dk, dl, bD, bE, al, dm, dn, bF, bG, am, do, dp, bH, dq, an, bI int32
	var bJ, bK, bL, bM, dr, bN, ao, bO, K, bP, ds, n, bQ, dt, du, dv int32
	var dw, dx, dy, dz, L, bR, bS, ap, bT, dA, dB, bU, dC, bV, dD, o int32
	var bW, dE, dF, dG, dH, dI, dJ, dK, N, bX, bY, bZ, aq, b0, dL, dM int32
	var b1, e int32
	_, _, _, _, _ = cp, cE, cX, dg, dr
	b2 = m.G0
	g = b2 - 64
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = f + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P <= O {
		c = O
		goto d
	}
	ar = l2 + 48
	as = 2
	q = l0 + 28
	h = O
	B = f<<1 + as
	C = f<<(uint(as)%32) + 4
C:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = k & 32
	at = int32(uint32(k)>>2) & 7
	b3 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b3 != 19647344 {
		goto D
	}
	switch at + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if r == 0 {
		goto G
	}
	if k&64 != 0 {
		goto H
	}
	ay = 28
I:
	az = l0 + ay
J:
	aA = *(*int32)(unsafe.Add(a, uint32(az+C)))
	if 65535 < uint32(aA) {
		goto c
	}
	s = aA
r:
	if s == 0 {
		c = h
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8+int32(uint32(s)>>11)))))
	if aB == 255 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ar+aB<<4+int32(uint32(s)>>7)&15))))
	if aC == 255 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b9<<4+aC<<7+s&127))))
	if ca == 0 {
		goto c
	}
	c = h
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a0 != 0 {
		a3 = a0
		goto K
	}
	a1 = 1
	if l6 == 0 {
		V = a1
		goto n
	}
	cq = Fn9534(m, l6, 16795051)
	a = m.M
	if cq == 0 {
		V = a1
		goto n
	}
	cr = Fn9534(m, l6, 16895008)
	a = m.M
	if cr != 0 {
		goto L
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	a3 = p
K:
	w = -1
	switch a3 + w {
	case 0:
		goto M
	default:
	case 2:
		goto N
	case 3:
		goto f
	case 6:
		goto O
	}
	b = Fn3365(m, l6, l5, 16850297, 16979273, l0, l3, f, c, g+16)
	a = m.M
	if b == 0 {
		e = w
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+87))))
	if cR&8 == 0 {
		goto P
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l7+260)))
	cT = m.G0
	E = cT - 16
	m.G0 = E
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if cU&8 != 0 {
		goto Q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	cX = Fn4454(m, cW, 16920993, E)
	a = m.M
	z = -1
R:
	m.G0 = E + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(l8)))
	ad = z + cZ
	if ad <= cS {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l7+260)))
	bl = c0 << 1
	if bl < ad {
		goto S
	}
	j = bl
T:
	if -1 < j {
		goto U
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c1, 16984571)
	a = m.M
	t = -1
g:
	if t == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bt {
		e = w
		goto a
	}
	ag = -1
	bu = bt + ag
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if bu == 0 {
		K = ag
		goto l
	}
	e = ag
a:
	m.G0 = g + 64
	return e
h:
	e = -1
	goto a
V:
	c = P
	goto d
c:
	aZ = h + 1
	if P != aZ {
		h = aZ
		B = B + 2
		C = C + 4
		goto C
	}
	goto V
D:
	switch at + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	if r == 0 {
		goto Y
	}
	if k&64 != 0 {
		goto Z
	}
	aH = 28
aa:
	aI = l0 + aH
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(aI+C)))
	Q = cg
t:
	aJ = 16
	ch = m.G0
	i = ch - aJ
	m.G0 = i
	u = Fn1784(m, Q)
	a = m.M
	if u != 0 {
		goto ac
	}
	d = 0
b:
	m.G0 = i + 16
	if d == 0 {
		goto h
	}
	if d == 19619644 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		c = h
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		c = h
		goto d
	}
	Fn2323(m, d)
	a = m.M
	c = h
	goto d
F:
	if r == 0 {
		goto ae
	}
	if k&64 != 0 {
		goto af
	}
	aw = 28
ag:
	ax = l0 + aw
ah:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ax+B))))
	s = b7
	goto r
E:
	if r == 0 {
		goto ai
	}
	if k&64 != 0 {
		goto aj
	}
	au = 28
ak:
	av = l0 + au
al:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(av+h))))
	s = b5
	goto r
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	av = b4
	goto al
aj:
	au = 20
	goto ak
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = b6
	goto ah
af:
	aw = 20
	goto ag
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	az = b8
	goto J
H:
	ay = 20
	goto I
X:
	if r == 0 {
		goto am
	}
	if k&64 != 0 {
		goto an
	}
	aF = 28
ao:
	aG = l0 + aF
ap:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aG+B))))
	Q = ce
	goto t
W:
	if r == 0 {
		goto aq
	}
	if k&64 != 0 {
		goto ar
	}
	aD = 28
as:
	aE = l0 + aD
at:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aE+h))))
	Q = cc
	goto t
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = cb
	goto at
ar:
	aD = 20
	goto as
am:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = cd
	goto ap
an:
	aF = 20
	goto ao
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = cf
	goto ab
Z:
	aH = 20
	goto aa
ac:
	ci = Fn510(m, l2, u, i+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto u
	}
	Fn2323(m, u)
	a = m.M
u:
	if ci == 0 {
		d = 19619644
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if v != 0 {
		goto au
	}
	aM = 0
	cj = *(*int32)(unsafe.Add(a, _consts[83]))
	ck = Fn4474(m, cj)
	a = m.M
	if ck == aM {
		d = aM
		goto b
	}
	Fn4479(m)
	a = m.M
	d = 19619644
	goto b
au:
	aN = 19619644
	if v == aN {
		d = aN
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if aP&16777216 == 0 {
		goto av
	}
	aQ = Fn1790(m, v)
	a = m.M
	if uint32(aQ) < 256 {
		goto aw
	}
	R = 0
	cl = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cl, 17018504)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aR {
		d = R
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aS
	if aS != 0 {
		d = R
		goto b
	}
	Fn2323(m, S)
	a = m.M
	d = R
	goto b
av:
	if aP&134217728 != 0 {
		d = v
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	T = 0
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	cp = Fn4454(m, co, 16823712, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aT {
		d = T
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aU
	if aU != 0 {
		d = T
		goto b
	}
	Fn2323(m, U)
	a = m.M
	d = T
	goto b
aw:
	*(*uint8)(unsafe.Add(a, uint32(g+aJ))) = uint8(aQ)
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = cm
	goto b
ad:
	aX = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, _consts[72])) = aY
	if aY != 0 {
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
	goto c
n:
	p = V
	goto e
L:
	cs = Fn9534(m, l6, 16913575)
	a = m.M
	if cs == 0 {
		p = 3
		goto e
	}
	ct = Fn9534(m, l6, 16892375)
	a = m.M
	if ct == 0 {
		p = 4
		goto e
	}
	cu = Fn9534(m, l6, 16913536)
	a = m.M
	if cu == 0 {
		p = 5
		goto e
	}
	cv = Fn9534(m, l6, 16806747)
	a = m.M
	if cv == 0 {
		p = 6
		goto e
	}
	cw = Fn9534(m, l6, 16913553)
	a = m.M
	if cw != 0 {
		goto ax
	}
	a2 = 7
ay:
	V = a2
	goto n
ax:
	a2 = 8
	goto ay
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 0
	goto a
N:
	if c <= f {
		goto f
	}
	bU = c
az:
	dC = Fn3416(m, 63, l2, l7, l8)
	a = m.M
	switch dC + -1 {
	case 0:
		goto aA
	case 1:
		goto h
	default:
	}
	b1 = bU + -1
	if f != b1 {
		bU = b1
		goto az
	}
	goto f
M:
	bP = 16979273
	ds = m.G0
	n = ds - 32
	m.G0 = n
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bQ != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(n))) = 16850297
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	dt = *(*int32)(unsafe.Add(a, _consts[84]))
	du = Fn909(m, dt, 16811062, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = du
i:
	m.G0 = n + 32
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ap == 0 {
		e = w
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if dA&64 == 0 {
		goto aC
	}
	Fn4462(m, bT, ap)
	a = m.M
aD:
	e = w
	goto a
O:
	if c <= f {
		goto f
	}
	a4 = 16
	W = l0 + 28
	x = f
aE:
	y = *(*int32)(unsafe.Add(a, uint32(l0+a4)))
	X = y & 32
	switch int32(uint32(y)>>2)&7 + -1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	if X == 0 {
		goto aH
	}
	if y&64 != 0 {
		goto aI
	}
	a9 = 28
aJ:
	ba = l0 + a9
aK:
	cC = *(*int32)(unsafe.Add(a, uint32(ba+x<<2)))
	Y = cC
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	Z = 16
	cD = m.G0
	aa = cD - Z
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	cE = Fn9518(m, g+Z, 16980152, g)
	a = m.M
	m.G0 = aa + Z
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bb == 0 {
		goto aL
	}
	ab = g + a4 | 1
	bc = bb
aM:
	cF = Fn3416(m, base.I32_extend8_s(bc), l2, l7, l8)
	a = m.M
	switch cF + -1 {
	case 0:
		goto aN
	case 1:
		goto h
	default:
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bi != 0 {
		ab = ab + 1
		bc = bi
		goto aM
	}
aL:
	bj = x + 1
	if bj != c {
		x = bj
		goto aE
	}
	goto f
aG:
	if X == 0 {
		goto aO
	}
	if y&64 != 0 {
		goto aP
	}
	a7 = 28
aQ:
	a8 = l0 + a7
aR:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(a8+x<<1))))
	Y = cA
	goto v
aF:
	if X == 0 {
		goto aS
	}
	if y&64 != 0 {
		goto aT
	}
	a5 = 28
aU:
	a6 = l0 + a5
aV:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a6+x))))
	Y = cy
	goto v
aS:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = cx
	goto aV
aT:
	a5 = 20
	goto aU
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	a8 = cz
	goto aR
aP:
	a7 = 20
	goto aQ
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(W)))
	ba = cB
	goto aK
aI:
	a9 = 20
	goto aJ
aN:
	bd = 16979273
	cG = m.G0
	l = cG - 32
	m.G0 = l
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if be != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(l))) = 16850297
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	cH = *(*int32)(unsafe.Add(a, _consts[84]))
	cI = Fn909(m, cH, 16811062, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = cI
j:
	m.G0 = l + 32
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if cO&64 == 0 {
		goto aX
	}
	Fn4462(m, bh, ac)
	a = m.M
aY:
	e = -1
	goto a
aW:
	cJ = Fn1211(m, be, f)
	a = m.M
	if cJ != 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	cL = Fn1217(m, cK, c)
	a = m.M
	if cL != 0 {
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	cN = Fn1223(m, cM, bd)
	a = m.M
	if cN == 0 {
		goto j
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto j
	}
	Fn2323(m, D)
	a = m.M
	goto j
aX:
	cP = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cP, 16912834)
	a = m.M
	goto aY
l:
	Fn2323(m, b)
	a = m.M
	e = K
	goto a
P:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aj&32 == 0 {
		goto aZ
	}
	if aj&64 != 0 {
		goto a0
	}
	bB = 28
a1:
	J = b + bB
a2:
	if I < 1 {
		goto o
	}
	switch int32(uint32(aj)>>2)&7 + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	bG = I
	am = J
a5:
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	dp = Fn3416(m, do, l2, l7, l8)
	a = m.M
	switch dp + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bH = bG + -1
	if bH != 0 {
		bG = bH
		am = am + 4
		goto a5
	}
o:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dq
	an = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		e = an
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		e = an
		goto a
	}
	K = an
	goto l
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l7+256)))
	if ah == 0 {
		bv = l7
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if c8 == 0 {
		goto a6
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bw = c9
a7:
	da = *(*int32)(unsafe.Add(a, uint32(l8)))
	db = m.G0
	H = db - 16
	m.G0 = H
	bx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if dc&8 != 0 {
		goto a8
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[8]))
	dg = Fn4454(m, df, 16920993, H)
	a = m.M
	by = de
a9:
	m.G0 = H + 16
	if z == 0 {
		goto ba
	}
	base.MemoryCopy(m, bw+da, by, z)
ba:
	dh = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = dh + z
	di = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = di
	ai = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bz {
		e = ai
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA == 0 {
		K = ai
		goto l
	}
	e = ai
	goto a
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = cY
	goto R
S:
	j = ad
	goto T
U:
	bm = l7 + 260
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if j <= c2 {
		goto m
	}
	bn = 256
	F = l7 + bn
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		bo = bn
		goto bb
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bo = c3
bb:
	if j <= bo {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l7+268)))
	if c4 == 0 {
		A = j
		goto bc
	}
	bp = int32(uint32(j) >> 2)
	if uint32(bp^2147483647) < uint32(j) {
		goto bd
	}
	bq = bp
be:
	A = bq + j
bc:
	br = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if G == 0 {
		goto bf
	}
	if br == 0 {
		goto bg
	}
	c5 = Fn673(m, G, A)
	a = m.M
	if c5 != 0 {
		t = -1
		goto g
	}
m:
	*(*int32)(unsafe.Add(a, uint32(bm))) = j
	t = 0
	goto g
bd:
	bq = 0
	goto be
bf:
	if br == 0 {
		goto bh
	}
	ae = Fn670(m, 0, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	if ae != 0 {
		goto bi
	}
	t = -1
	goto g
bg:
	c6 = Fn816(m, F, A)
	a = m.M
	if c6 == 0 {
		goto m
	}
	t = -1
	goto g
y:
	base.MemoryCopy(m, bs, l7, int32(256))
	goto m
bh:
	af = Fn770(m, 0, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	if af != 0 {
		goto bj
	}
	t = -1
	goto g
bi:
	c7 = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	bs = c7
	goto y
bj:
	bs = af + 16
	goto y
x:
	bw = bv
	goto a7
a6:
	bv = ah + 16
	goto x
a8:
	by = b + 16
	goto a9
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	J = dj
	goto a2
a0:
	bB = 20
	goto a1
q:
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		e = -1
		goto a
	}
	ao = -1
	bO = bN + ao
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	if bO != 0 {
		e = ao
		goto a
	}
	K = ao
	goto l
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL != 0 {
		goto z
	}
	Fn2323(m, b)
	a = m.M
z:
	Fn3366(m, l3, 16850297, l0, f, c, 16979273)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bM == 0 {
		goto bk
	}
	dr = Fn4126(m, bM)
	a = m.M
bk:
	goto h
a4:
	bE = I
	al = J
bl:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	dn = Fn3416(m, dm, l2, l7, l8)
	a = m.M
	switch dn + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bF = bE + -1
	if bF == 0 {
		goto o
	}
	bE = bF
	al = al + 2
	goto bl
a3:
	bC = I
	ak = J
bm:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dl = Fn3416(m, dk, l2, l7, l8)
	a = m.M
	switch dl + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bD = bC + -1
	if bD != 0 {
		bC = bD
		ak = ak + 1
		goto bm
	}
	goto o
aB:
	dv = Fn1211(m, bQ, f)
	a = m.M
	if dv != 0 {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	dx = Fn1217(m, dw, c)
	a = m.M
	if dx != 0 {
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	dz = Fn1223(m, dy, bP)
	a = m.M
	if dz == 0 {
		goto i
	}
A:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bS
	if bS != 0 {
		goto i
	}
	Fn2323(m, L)
	a = m.M
	goto i
aC:
	dB = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, dB, 16912834)
	a = m.M
	goto aD
aA:
	bV = 16979273
	dD = m.G0
	o = dD - 32
	m.G0 = o
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bW != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bV
	*(*int32)(unsafe.Add(a, uint32(o))) = 16850297
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	dE = *(*int32)(unsafe.Add(a, _consts[84]))
	dF = Fn909(m, dE, 16811062, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = dF
k:
	m.G0 = o + 32
	bZ = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aq == 0 {
		e = bZ
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if dL&64 == 0 {
		goto bo
	}
	Fn4462(m, b0, aq)
	a = m.M
bp:
	e = bZ
	goto a
bn:
	dG = Fn1211(m, bW, f)
	a = m.M
	if dG != 0 {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	dI = Fn1217(m, dH, c)
	a = m.M
	if dI != 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	dK = Fn1223(m, dJ, bV)
	a = m.M
	if dK == 0 {
		goto k
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bY
	if bY != 0 {
		goto k
	}
	Fn2323(m, N)
	a = m.M
	goto k
bo:
	dM = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, dM, 16912834)
	a = m.M
	goto bp
}
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dp, b, dq, dr, H, ds, a2, dt, a3, a4, a5, I, y, du, dv, dw int32
	var aC, J, dx, dy, a6, a7, a8, a9, ba, bb, X, bc, bd, aD, dz, be int32
	var dA, bf, bg, dB, dC, bh, dD, bi, dE, aE, dF, dG, dH, K, dI, dJ int32
	var dK, dL, dM, aF, k, l, Y, Z, dN, aG, dO, dP, bj, L, aa, dQ int32
	var bk, bl, bm, bn, bo, z, bp, bq, dR, br, bs, bt, dS, bu, dT, ab int32
	var n, h, dU, dV, dW, bv, bw, bx, by, bz, dX, bA, dY, dZ, bB, c int32
	var bC, d0, o, p, ac, ad, d1, aH, d2, d3, bD, N, ae, d4, bE, bF int32
	var bG, bH, bI, A, bJ, bK, d5, bL, bM, bN, d6, bO, d7, af, q, O int32
	var aI, bP, bQ, f, r, s, ag, ah, d8, aJ, d9, ea, bR, P, ai, eb int32
	var bS, bT, bU, bV, bW, B, bX, bY, ec, bZ, b0, b1, ed, b2, ee, aj int32
	var t, Q, aK, b3, b4, b5, b6, ef, b7, eg, aL, eh, ei, ak, al, ej int32
	var ek, R, el, b8, am, b9, ca, C, em, cb, cc, aM, aN, cd, i, aO int32
	var ce, cf, e, cg, ch, en, aP, u, eo, D, ci, cj, ep, aQ, ck, cl int32
	var S, cm, cn, eq, er, es, an, co, cp, j, ao, et, ap, aR, aS, aT int32
	var aq, ar, eu, ev, ew, ex, v, w, as, at, ey, aU, ez, eA, cq, T int32
	var au, eB, cr, cs, ct, cu, cv, E, cw, cx, eC, cy, cz, cA, eD, cB int32
	var eE, av, F, eF, G, d, aw, x, cC, cD, cE, cF, cG, aV, eG, eH int32
	var cH, eI, eJ, eK, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, eL, cS int32
	var cT, eM, eN, cU, cV, cW, eO, cX, eP, eQ, cY, cZ, eR, c0, eS, c1 int32
	var aW, U, c2, c3, c4, c5, V, ax, aX, aY, W, ay, c6, c7, c8, c9 int32
	var da, db, dc, aZ, g, a0, dd, de, eT, df, eU, eV, dg, dh, di, dj int32
	var eW, az, dk, dl, dm, aA, dn, do, a1 int32
	var aB, eX int64
	_, _, _, _, _, _ = dU, dZ, el, em, eq, er
	dp = m.G0
	b = dp - 192
	m.G0 = b
	if l3 != 0 {
		goto W
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dr, 16931535)
	a = m.M
	a1 = dq
w:
	m.G0 = b + 192
	return a1
W:
	H = b + 36
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(H))) = aB
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 127
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ds)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	a3 = 100
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt + a3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	eX = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eX
	a4 = Fn3589(m, b+120, b+a3, b+112, b+88, b+76, b+72, b+116)
	a = m.M
	if a4 != 2 {
		dc = a4
		goto x
	}
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == y {
		goto Y
	}
	if a5 != 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if du != dv {
		goto y
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(dw)
y:
	aC = b + 36
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y != 0 {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if I != dx {
		goto z
	}
	dy = Fn3254(m, aC, J)
	a = m.M
	aE = dy
A:
	if aE < 0 {
		goto a
	}
Y:
	if a5 == 0 {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dF != dG {
		goto Z
	}
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(dH)
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dM = Fn3590(m, dJ, dK, dL, b+164, b+160, b+144, l4)
	a = m.M
	if dM == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aF != -1 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if k != 0 {
		goto ab
	}
	h = 19619644
ac:
	if l2 != 0 {
		goto ad
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[85]))
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, dW, dV, h)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	dm = b + 36
	aA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aA == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = do
	if do != 0 {
		goto o
	}
	Fn2323(m, aA)
	a = m.M
o:
	a1 = 0
	goto w
c:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	if dc == 0 {
		goto a
	}
	aZ = b + 36
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if a0 != 0 {
		goto ae
	}
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dd {
		goto p
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		goto p
	}
	Fn2323(m, g)
	a = m.M
p:
	eT = Fn3290(m)
	a = m.M
	az = eT
q:
	a1 = az
	goto w
af:
	dc = db
	goto x
z:
	if I == y {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if a6&64 != 0 {
		bb = 127
		goto ag
	}
	a7 = 2
	a8 = int32(uint32(a6)>>(uint(a7)%32)) & 7
	if a8 == a7 {
		goto ah
	}
	a9 = 1114111
ai:
	if a8 == 1 {
		goto aj
	}
	ba = a9
ak:
	bb = ba
ag:
	X = I - y
	bc = b + 48
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(bb) <= uint32(bd) {
		be = bd
		goto al
	}
	aD = Fn3319(m, J, y, I)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(dz) < uint32(aD) {
		bg = aD
		goto am
	}
	be = aD
al:
	dA = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if X <= dA-bf {
		bh = bf
		goto D
	}
	bg = be
am:
	dB = Fn3247(m, aC, X, bg)
	a = m.M
	if 0 <= dB {
		goto an
	}
	aE = -1
	goto A
C:
	aE = 0
	goto A
ah:
	a9 = 65535
	goto ai
aj:
	ba = 255
	goto ak
D:
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn3299(m, dD, bh, J, y, X)
	a = m.M
	bi = b + 56
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dE + X
	goto C
an:
	dC = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bh = dC
	goto D
B:
	db = Fn3589(m, b+120, b+100, b+112, b+88, b+76, b+72, b+116)
	a = m.M
	if db == 2 {
		goto X
	}
	goto af
E:
	c = bB
r:
	bC = Fn3591(m, b+144, b+188, b+160, b+176)
	a = m.M
	if bC == 2 {
		goto ao
	}
	if bC == 1 {
		goto ap
	}
	goto c
aa:
	if l1 != 0 {
		goto aq
	}
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dX, 16821897)
	a = m.M
	goto a
ab:
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if l != 0 {
		goto F
	}
	if Y < Z {
		goto F
	}
	dN = Fn3457(m, k)
	a = m.M
	n = dN
d:
	if n == 0 {
		goto a
	}
	h = n
	goto ac
F:
	if l < 0 {
		goto ar
	}
	if Y < Z {
		goto as
	}
	aG = Z
at:
	if -1 < aG {
		goto au
	}
ar:
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, dP, 16906276)
	a = m.M
	n = dO
	goto d
au:
	bj = 19697544
	if Y < l {
		ab = bj
		goto i
	}
	if Z <= l {
		ab = bj
		goto i
	}
	L = aG - l
	aa = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aa&64 == 0 {
		goto av
	}
	if aa&32 == 0 {
		goto aw
	}
	bk = k + 20
ax:
	bl = bk + l
	if L != 1 {
		goto ay
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	bn = bm & 255
	if bm < 0 {
		goto az
	}
	bo = bn*24 + 19724404
aA:
	n = bo
	goto d
as:
	aG = Y
	goto at
i:
	n = ab
	goto d
av:
	bs = k + 28
	bt = int32(uint32(aa)>>2) & 7
	if aa&32 != 0 {
		bu = bs
		goto aB
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = dS
aB:
	dT = Fn3316(m, bt, bu+bt*l, L)
	a = m.M
	ab = dT
	goto i
aw:
	dQ = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bk = dQ
	goto ax
ay:
	z = Fn3297(m, L, 127)
	a = m.M
	if z != 0 {
		goto aC
	}
	n = 0
	goto d
az:
	bo = bn<<5 + 19723380
	goto aA
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if bp&32 == 0 {
		goto aD
	}
	if bp&64 != 0 {
		goto aE
	}
	bq = 28
aF:
	br = z + bq
aG:
	if L == 0 {
		ab = z
		goto i
	}
	base.MemoryCopy(m, br, bl, L)
	n = z
	goto d
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(z+28)))
	br = dR
	goto aG
aE:
	bq = 20
	goto aF
ad:
	bx = Fn506(m, l2, h)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto G
	}
	Fn2323(m, h)
	a = m.M
G:
	if bx == 0 {
		goto a
	}
	bB = bx
	goto E
aq:
	bA = Fn508(m, l1, aF)
	a = m.M
	if bA != 0 {
		bB = bA
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	dY = *(*int32)(unsafe.Add(a, _consts[86]))
	dZ = Fn4454(m, dY, 16900199, b+32)
	a = m.M
	goto a
ap:
	switch K + -97 {
	case 0:
		goto aH
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto aI
	case 17:
		goto aJ
	case 18:
		goto aK
	default:
	}
	if K == 0 {
		j = c
		goto H
	}
aI:
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	if 93 < uint32(K+-33) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	eq = Fn4454(m, cn, 16938366, b)
	a = m.M
	ax = c
s:
	aX = 0
	aY = ax
I:
	W = aX
	ay = aY
	c6 = 1
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto J
	}
	Fn2323(m, ay)
	a = m.M
J:
	if W == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = da
	if da != 0 {
		goto t
	}
	Fn2323(m, W)
	a = m.M
t:
	if c6 != 0 {
		goto a
	}
	goto B
ao:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d0 == 0 {
		goto aN
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o != 0 {
		goto aO
	}
	O = 19619644
aP:
	aI = Fn2349(m, c, O)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		e = aI
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		e = aI
		goto b
	}
	Fn2323(m, O)
	a = m.M
	e = aI
b:
	if e == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		c = e
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		c = e
		goto r
	}
	Fn2323(m, c)
	a = m.M
	c = e
	goto r
aN:
	f = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if f != -1 {
		goto aQ
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if r != 0 {
		goto aR
	}
	Q = 19619644
aS:
	aK = Fn506(m, c, Q)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		e = aK
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		e = aK
		goto b
	}
	Fn2323(m, Q)
	a = m.M
	e = aK
	goto b
aO:
	p = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ad = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p != 0 {
		goto K
	}
	if ac < ad {
		goto K
	}
	d1 = Fn3457(m, o)
	a = m.M
	q = d1
e:
	if q == 0 {
		goto c
	}
	O = q
	goto aP
K:
	if p < 0 {
		goto aT
	}
	if ac < ad {
		goto aU
	}
	aH = ad
aV:
	if -1 < aH {
		goto aW
	}
aT:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, d3, 16906276)
	a = m.M
	q = d2
	goto e
aW:
	bD = 19697544
	if ac < p {
		af = bD
		goto j
	}
	if ad <= p {
		af = bD
		goto j
	}
	N = aH - p
	ae = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ae&64 == 0 {
		goto aX
	}
	if ae&32 == 0 {
		goto aY
	}
	bE = o + 20
aZ:
	bF = bE + p
	if N != 1 {
		goto a0
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	bH = bG & 255
	if bG < 0 {
		goto a1
	}
	bI = bH*24 + 19724404
a2:
	q = bI
	goto e
aU:
	aH = ac
	goto aV
j:
	q = af
	goto e
aX:
	bM = o + 28
	bN = int32(uint32(ae)>>2) & 7
	if ae&32 != 0 {
		bO = bM
		goto a3
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = d6
a3:
	d7 = Fn3316(m, bN, bO+bN*p, N)
	a = m.M
	af = d7
	goto j
aY:
	d4 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bE = d4
	goto aZ
a0:
	A = Fn3297(m, N, 127)
	a = m.M
	if A != 0 {
		goto a4
	}
	q = 0
	goto e
a1:
	bI = bH<<5 + 19723380
	goto a2
a4:
	bJ = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bJ&32 == 0 {
		goto a5
	}
	if bJ&64 != 0 {
		goto a6
	}
	bK = 28
a7:
	bL = A + bK
a8:
	if N == 0 {
		af = A
		goto j
	}
	base.MemoryCopy(m, bL, bF, N)
	q = A
	goto e
a5:
	d5 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	bL = d5
	goto a8
a6:
	bK = 20
	goto a7
aQ:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if ef&32 != 0 {
		aL = b5
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if b7 == 0 {
		aL = b5
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	aL = base.B2i32(eg != 0)
L:
	if aL == 0 {
		goto a9
	}
	eh = Fn508(m, c, f)
	a = m.M
	e = eh
	goto b
aR:
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if s != 0 {
		goto M
	}
	if ag < ah {
		goto M
	}
	d8 = Fn3457(m, r)
	a = m.M
	t = d8
f:
	if t == 0 {
		goto c
	}
	Q = t
	goto aS
M:
	if s < 0 {
		goto ba
	}
	if ag < ah {
		goto bb
	}
	aJ = ah
bc:
	if -1 < aJ {
		goto bd
	}
ba:
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, ea, 16906276)
	a = m.M
	t = d9
	goto f
bd:
	bR = 19697544
	if ag < s {
		aj = bR
		goto k
	}
	if ah <= s {
		aj = bR
		goto k
	}
	P = aJ - s
	ai = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if ai&64 == 0 {
		goto be
	}
	if ai&32 == 0 {
		goto bf
	}
	bS = r + 20
bg:
	bT = bS + s
	if P != 1 {
		goto bh
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	bV = bU & 255
	if bU < 0 {
		goto bi
	}
	bW = bV*24 + 19724404
bj:
	t = bW
	goto f
bb:
	aJ = ag
	goto bc
k:
	t = aj
	goto f
be:
	b0 = r + 28
	b1 = int32(uint32(ai)>>2) & 7
	if ai&32 != 0 {
		b2 = b0
		goto bk
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = ed
bk:
	ee = Fn3316(m, b1, b2+b1*s, P)
	a = m.M
	aj = ee
	goto k
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(r+28)))
	bS = eb
	goto bg
bh:
	B = Fn3297(m, P, 127)
	a = m.M
	if B != 0 {
		goto bl
	}
	t = 0
	goto f
bi:
	bW = bV<<5 + 19723380
	goto bj
bl:
	bX = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if bX&32 == 0 {
		goto bm
	}
	if bX&64 != 0 {
		goto bn
	}
	bY = 28
bo:
	bZ = B + bY
bp:
	if P == 0 {
		aj = B
		goto k
	}
	base.MemoryCopy(m, bZ, bT, P)
	t = B
	goto f
bm:
	ec = *(*int32)(unsafe.Add(a, uint32(B+28)))
	bZ = ec
	goto bp
bn:
	bY = 20
	goto bo
a9:
	if 1029 < uint32(f+5) {
		goto bq
	}
	i = f<<4 + 19674560
l:
	if i == 0 {
		goto c
	}
	aO = Fn506(m, c, i)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		e = aO
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		e = aO
		goto b
	}
	Fn2323(m, i)
	a = m.M
	e = aO
	goto b
bq:
	if 2147483646 < uint32(f+1073741823) {
		goto br
	}
	ei = 0
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87])))
	if al == ei {
		goto bs
	}
	ej = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[88]))) = ek + -1
	Fn2386(m, al)
	a = m.M
	am = al
bt:
	b9 = f >> 31
	*(*int32)(unsafe.Add(a, uint32(am+12))) = f ^ b9 - b9
	ca = 8
	*(*int32)(unsafe.Add(a, uint32(am+ca))) = int32(uint32(f)>>30)&2 | ca
	i = am
	goto l
br:
	C = Fn2589(m, 20)
	a = m.M
	if C != 0 {
		goto bu
	}
	em = Fn4493(m)
	a = m.M
	i = 0
	goto l
bs:
	R = Fn2589(m, 16)
	a = m.M
	if R == 0 {
		el = Fn4493(m)
		a = m.M
		i = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R+4))) = 19610276
	b8 = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = b8 + 1
bv:
	Fn2386(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 1
	am = R
	goto bt
bu:
	cb = f >> 31
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19610276
	cc = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < cc {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = cc + 1
bw:
	Fn2386(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = int32(uint32(f)>>30)&2 | 16
	aM = C + 12
	aN = f ^ cb - cb
bx:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN & 1073741823
	cd = int32(uint32(aN) >> 30)
	if cd != 0 {
		aM = aM + 4
		aN = cd
		goto bx
	}
	i = C
	goto l
H:
	if dI != 0 {
		goto by
	}
	ap = 0
	aR = b + 80
	aS = b + 84
	aT = b + 76
bz:
	aq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aq != 19646544 {
		goto bA
	}
	ar = 1421
u:
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	ex = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+36, j, eu, ev, ew)
	a = m.M
	V = base.B2i32(ex == 0)
m:
	if V == 0 {
		aX = ap
		aY = j
		goto I
	}
	W = ap
	ay = j
	c6 = 0
	goto aM
v:
	if an == 0 {
		ax = c
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto N
	}
	Fn2323(m, c)
	a = m.M
N:
	j = an
	goto H
aJ:
	es = Fn2334(m, c)
	a = m.M
	an = es
	goto v
aH:
	aP = 0
	u = Fn2334(m, c)
	a = m.M
	if u == aP {
		S = aP
		goto g
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if eo&64 == 0 {
		goto bB
	}
	cm = u
bC:
	an = cm
	goto v
aK:
	en = Fn2333(m, c)
	a = m.M
	an = en
	goto v
g:
	cm = S
	goto bC
bB:
	D = Fn3367(m, u, 16913536)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto O
	}
	Fn2323(m, u)
	a = m.M
O:
	if D == 0 {
		S = aP
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aQ = Fn3342(m, D+16, ep, 0)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		S = aQ
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		S = aQ
		goto g
	}
	Fn2323(m, D)
	a = m.M
	S = aQ
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	er = Fn4454(m, cn, 16782299, b+16)
	a = m.M
	ax = c
	goto s
by:
	ao = Fn3581(m, b+76, l1, l2, l3+-1, l4)
	a = m.M
	if ao == 0 {
		ax = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	et = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = et
	ap = ao
	aR = b + 136
	aS = b + 132
	aT = b + 140
	goto bz
bD:
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	if v == 0 {
		goto bE
	}
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	as = *(*int32)(unsafe.Add(a, uint32(aS)))
	at = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if w != 0 {
		goto P
	}
	if as < at {
		goto P
	}
	ey = Fn3457(m, v)
	a = m.M
	F = ey
h:
	G = F
bF:
	if G == 0 {
		aX = ap
		aY = j
		goto I
	}
	d = Fn537(m, j, G)
	a = m.M
	if d != 0 {
		goto bG
	}
	U = 0
bH:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto Q
	}
	Fn2323(m, G)
	a = m.M
Q:
	if d == 0 {
		V = U
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		V = U
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		V = U
		goto m
	}
	Fn2323(m, d)
	a = m.M
	V = U
	goto m
bA:
	if aq == 19610276 {
		ar = 1422
		goto u
	}
	if aq == 19603868 {
		ar = 1423
		goto u
	}
	if aq != 19579228 {
		goto bD
	}
	ar = 1424
	goto u
bE:
	eF = *(*int32)(unsafe.Add(a, _consts[90]))
	G = eF
	goto bF
P:
	if w < 0 {
		goto bI
	}
	if as < at {
		goto bJ
	}
	aU = at
bK:
	if -1 < aU {
		goto bL
	}
bI:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, eA, 16906276)
	a = m.M
	F = ez
	goto h
bL:
	cq = 19697544
	if as < w {
		av = cq
		goto n
	}
	if at <= w {
		av = cq
		goto n
	}
	T = aU - w
	au = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if au&64 == 0 {
		goto bM
	}
	if au&32 == 0 {
		goto bN
	}
	cr = v + 20
bO:
	cs = cr + w
	if T != 1 {
		goto bP
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	cu = ct & 255
	if ct < 0 {
		goto bQ
	}
	cv = cu*24 + 19724404
bR:
	F = cv
	goto h
bJ:
	aU = as
	goto bK
n:
	F = av
	goto h
bM:
	cz = v + 28
	cA = int32(uint32(au)>>2) & 7
	if au&32 != 0 {
		cB = cz
		goto bS
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = eD
bS:
	eE = Fn3316(m, cA, cB+cA*w, T)
	a = m.M
	av = eE
	goto n
bN:
	eB = *(*int32)(unsafe.Add(a, uint32(v+28)))
	cr = eB
	goto bO
bP:
	E = Fn3297(m, T, 127)
	a = m.M
	if E != 0 {
		goto bT
	}
	F = 0
	goto h
bQ:
	cv = cu<<5 + 19723380
	goto bR
bT:
	cw = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if cw&32 == 0 {
		goto bU
	}
	if cw&64 != 0 {
		goto bV
	}
	cx = 28
bW:
	cy = E + cx
bX:
	if T == 0 {
		av = E
		goto n
	}
	base.MemoryCopy(m, cy, cs, T)
	F = E
	goto h
bU:
	eC = *(*int32)(unsafe.Add(a, uint32(E+28)))
	cy = eC
	goto bX
bV:
	cx = 20
	goto bW
bG:
	aw = b + 36
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if x != 0 {
		goto bY
	}
	aW = 0
R:
	U = base.B2i32(aW != -1)
	goto bH
bY:
	cC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cC&64 != 0 {
		aV = 127
		goto bZ
	}
	cD = 2
	cE = int32(uint32(cC)>>(uint(cD)%32)) & 7
	if cE == cD {
		goto b0
	}
	cF = 1114111
b1:
	if cE == 1 {
		goto b2
	}
	cG = cF
b3:
	aV = cG
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if uint32(eG) < uint32(aV) {
		goto b4
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+52)))
	cH = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if x <= eH-cH {
		cY = cH
		goto S
	}
b4:
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eI != 0 {
		goto T
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+68))))
	if eJ != 0 {
		goto T
	}
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(b+69))) = uint8(eK)
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(aw))) = d
	cJ = d + 16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK&64 != 0 {
		cP = 127
		goto b6
	}
	cL = 2
	cM = int32(uint32(cK)>>(uint(cL)%32)) & 7
	if cM == cL {
		goto b7
	}
	cN = 1114111
b8:
	if cM == 1 {
		goto b9
	}
	cO = cN
ca:
	cP = cO
b6:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cQ&32 == 0 {
		goto cb
	}
	if cQ&64 != 0 {
		goto cc
	}
	cR = 28
cd:
	cS = d + cR
ce:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = cS
	cT = 0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b+69))))
	if eM != 0 {
		cU = cT
		cV = cT
		goto cf
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cU = int32(uint32(eN)>>2) & 7
	cV = x
cf:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = cV
	*(*int32)(unsafe.Add(a, uint32(b+44))) = cU
	cW = b + 56
	eO = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = eO + x
	aW = 0
	goto R
b0:
	cF = 65535
	goto b1
b2:
	cG = 255
	goto b3
U:
	aW = c1
	goto R
S:
	cZ = 0
	eR = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn3299(m, eR, cY, d, cZ, x)
	a = m.M
	c0 = b + 56
	eS = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = eS + x
	c1 = cZ
	goto U
T:
	cX = -1
	eP = Fn3247(m, aw, x, aV)
	a = m.M
	if eP == cX {
		c1 = cX
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cY = eQ
	goto S
b7:
	cN = 65535
	goto b8
b9:
	cO = 255
	goto ca
cb:
	eL = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cS = eL
	goto ce
cc:
	cR = 20
	goto cd
ae:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b+69))))
	if eU != df {
		az = g
		goto q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if eV != a0 {
		goto cg
	}
	dj = g
ch:
	eW = Fn3295(m, dj)
	a = m.M
	az = eW
	goto q
cg:
	dg = Fn3296(m, g, a0)
	a = m.M
	if dg != 0 {
		dj = dg
		goto ch
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto V
	}
	Fn2323(m, g)
	a = m.M
V:
	az = 0
	goto q
}
func Fn3887(m *base.Module, l0 int32) int32 {
	a := m.M
	var b5, b, b6, c, aF, b7, aG, b8, aH, aI, b9, aJ, ca, aK, P, e int32
	var cb, cc, aL, cd, aM, ce, aN, cf, cg, ch, ci, cj, ck, cl, p, n int32
	var aO, cm, q, Q, cn, co, aP, aQ, aj, cp, aR, aS, x, ak, aT, aU int32
	var r, cq, cr, aV, aW, aX, al, cs, f, R, ct, cu, cv, g, aY, cw int32
	var cx, aZ, cy, l, a0, a1, y, cz, a2, a3, i, j, a4, a5, a6, a7 int32
	var a8, a9, ba, cA, cB, cC, S, bb, cD, am, cE, cF, bc, cG, cH, cI int32
	var T, d, bd, cJ, U, V, W, an, z, be, ao, X, cK, cL, bf, cM int32
	var ap, cN, bg, A, cO, cP, bh, bi, bj, bk, k, aq, ar, bl, bm, bn int32
	var bo, as, Y, B, Z, aa, ab, bp, s, at, cQ, au, bq, br, av, ac int32
	var bs, bt, bu, cR, aw, cS, t, C, cT, ad, D, bv, cU, ax, bw, bx int32
	var ay, ae, by, bz, bA, cV, az, cW, bB, cX, bC, bD, E, cY, bE, bF int32
	var aA, cZ, F, bG, c0, bH, bI, G, H, I, u, bJ, bK, bL, c1, c2 int32
	var c3, aB, bM, c4, c5, bN, c6, bO, bP, c7, bQ, bR, c8, aC, bS, bT int32
	var bU, c9, bV, da, db, bW, bX, bY, af, bZ, b0, v, J, K, L, N int32
	var O, b1, b2, aD, dc, h, ag, dd, de, df, ah, w, o, ai, b3, b4 int32
	var aE int32
	_ = cj
	b5 = m.G0
	b = b5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn451(m, b6, b+64)
	a = m.M
	if c != 67 {
		goto B
	}
	aF = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aG == aF {
		aH = aF
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = b8
C:
	if aH != 0 {
		goto a
	}
	aI = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aJ == aI {
		aK = aI
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = ca
D:
	if aK != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e+32)))
	switch cb + -11 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		p = P
		n = 16865570
		goto c
	default:
	case 4:
		goto G
	case 7:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 14:
		goto K
	}
	p = P
	n = 16838149
c:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = Fn3308(m, aO, aO^-1+cm, 0, 16913575, 0)
	a = m.M
	if q == 0 {
		goto a
	}
	Q = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = cn - co
	aQ = -1
	aj = Fn3381(m, q)
	a = m.M
	if aj == Q {
		r = aQ
		goto f
	}
	cp = Fn9540(m, aj)
	a = m.M
	aR = cp + 1
	if aP < aR {
		goto L
	}
	aS = aR
M:
	x = Fn3391(m, aj, aS, 16913575)
	a = m.M
	if x == 0 {
		r = aQ
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		r = ak
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		r = ak
		goto f
	}
	Fn2323(m, x)
	a = m.M
	r = ak
f:
	if r != -1 {
		goto N
	}
	i = 0
	j = Q
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto s
	}
	Fn2323(m, q)
	a = m.M
s:
	if i == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	if j == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
a:
	af = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if af == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		goto h
	}
	Fn2323(m, af)
	a = m.M
h:
	aE = 0
t:
	m.G0 = b + 96
	return aE
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if ai == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4
	if b4 != 0 {
		goto i
	}
	Fn2323(m, ai)
	a = m.M
i:
	if w != 0 {
		aE = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	aE = o
	goto t
e:
	b1 = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+56))) = k
	*(*int32)(unsafe.Add(a, uint32(b+52))) = O
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	b2 = 17018017
	aD = 0
	dc = m.G0
	h = dc - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b2
	ag = Fn5126(m, b2, aD)
	a = m.M
	if ag < aD {
		ah = aD
		goto j
	}
	if ag != 0 {
		goto O
	}
	ah = 19619644
j:
	m.G0 = h + 16
	w = v
	o = ah
	goto b
E:
	Fn4467(m, P, 16790403)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(e+2284)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+464)))
	da = *(*int32)(unsafe.Add(a, uint32(e+8)))
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = da - db
	bX = 0
	if bX < bW {
		goto P
	}
	bY = bX
Q:
	Fn4518(m, c9, bV, bY, bV, -1)
	a = m.M
	goto a
B:
	ba = l0 + 12
	cA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cA == 0 {
		goto R
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn4467(m, cC, 16968578)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	w = c
	o = cB
	goto b
K:
	p = P
	n = 16842392
	goto c
I:
	cl = *(*int32)(unsafe.Add(a, _consts[92]))
	p = cl
	n = 16856766
	goto c
H:
	ck = *(*int32)(unsafe.Add(a, _consts[93]))
	p = ck
	n = 16856715
	goto c
G:
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = Fn1228(m, ci)
	a = m.M
	goto a
F:
	aL = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(cd+88)))
	if aM == aL {
		aN = aL
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = ce
S:
	if aN != 0 {
		goto a
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[94]))
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, ch, cg, cf)
	a = m.M
	goto a
J:
	cc = *(*int32)(unsafe.Add(a, _consts[92]))
	p = cc
	n = 16869272
	goto c
N:
	cq = *(*int32)(unsafe.Add(a, uint32(e+2284)))
	cr = *(*int32)(unsafe.Add(a, uint32(e+464)))
	aV = 19619644
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	aW = 16
	*(*int32)(unsafe.Add(a, uint32(b+aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	aX = 17017978
	al = 0
	cs = m.G0
	f = cs - aW
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aX
	R = Fn5126(m, aX, al)
	a = m.M
	if R < al {
		g = al
		goto k
	}
	if R != 0 {
		goto T
	}
	g = 19619644
k:
	m.G0 = f + 16
	if g != 0 {
		goto U
	}
	i = 0
	j = Q
	goto d
L:
	aS = aP
	goto M
U:
	aY = Fn9540(m, n)
	a = m.M
	if -1 < aY {
		goto V
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cx, 16876201)
	a = m.M
	l = cw
W:
	if l == 0 {
		i = g
		j = Q
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
Y:
	y = Fn2800(m, l, g)
	a = m.M
	if y != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4458(m, cz, p, y)
		a = m.M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		i = g
		j = y
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		i = g
		j = y
		goto d
	}
	Fn2323(m, l)
	a = m.M
	i = g
	j = y
	goto d
T:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ct
	if R == 1 {
		cu = Fn5127(m, f+8, f+4)
		a = m.M
		g = cu
		goto k
	}
	cv = Fn5128(m, f+8, f+4, 0, R)
	a = m.M
	g = cv
	goto k
V:
	aZ = 0
	cy = Fn3308(m, n, aY, 1, aZ, aZ)
	a = m.M
	l = cy
	goto W
R:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bb != 0 {
		goto aa
	}
Z:
	cD = *(*int32)(unsafe.Add(a, _consts[90]))
	d = cD
ab:
	if d != 0 {
		goto ac
	}
	w = c
	o = 0
	goto b
aa:
	am = bb - S
	if -1 < am {
		goto ad
	}
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cF, 16884045)
	a = m.M
	T = cE
l:
	d = T
	goto ab
ad:
	if S != 0 {
		bc = 0
		cG = Fn3308(m, S, am, 1, bc, bc)
		a = m.M
		T = cG
		goto l
	}
	if am == 0 {
		T = 19697544
		goto l
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cI, 16884097)
	a = m.M
	T = cH
	goto l
ac:
	switch c {
	case 0:
		goto u
	default:
		U = 0
	case 6:
		goto ae
	}
af:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch c + -60 {
	case 0, 3:
		goto ag
	case 1, 2:
		W = V
		an = U
		goto m
	default:
	}
	if c != 3 {
		W = V
		an = U
		goto m
	}
ag:
	z = V
	be = V + 2712
	ao = U
ah:
	X = *(*int32)(unsafe.Add(a, uint32(be)))
	if ao == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	if cK == 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, _consts[90]))
	k = cL
	aq = 0
w:
	if k != 0 {
		goto ai
	}
	ar = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		w = c
		o = ar
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		w = c
		o = ar
		goto b
	}
	Fn2323(m, d)
	a = m.M
	w = c
	o = ar
	goto b
m:
	z = W
	be = W + 2708
	ao = an
	goto ah
u:
	U = 1
	goto af
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd+32)))
	if cJ != 11 {
		W = bd
		an = 0
		goto m
	}
	goto u
v:
	bf = 1
	cM = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ap = cM - X
	if ap < bf {
		bg = ap
		goto aj
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	bg = ap - base.B2i32(cN != 0)
aj:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(z+464)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cO == cP {
		k = A
		aq = bf
		goto w
	}
	if A == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	Fn2323(m, A)
	a = m.M
n:
	bj = 0
	bk = Fn3308(m, X, bg, 0, 16913575, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bk
	k = bk
	aq = bj
	goto w
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = 468
	switch c + -60 {
	case 0, 3:
		as = bo
		goto x
	case 1, 2:
		goto ak
	default:
	}
	if c == 3 {
		as = bo
		goto x
	}
ak:
	as = 464
x:
	Y = *(*int32)(unsafe.Add(a, uint32(bn+464)))
	B = *(*int32)(unsafe.Add(a, uint32(bn+as)))
	Z = -1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		t = Z
		C = Z
		goto o
	}
	bp = -1
	if uint32(ab) < uint32(X) {
		t = bp
		C = bp
		goto o
	}
	s = ab - X
	if aq != 0 {
		goto al
	}
	at = 0
	cQ = Fn3381(m, k)
	a = m.M
	if s <= at {
		bu = at
		goto am
	}
	au = at
	bq = 0
an:
	br = int32(*(*int8)(unsafe.Add(a, uint32(cQ+au))))
	if -1 < br {
		ac = 1
		goto p
	}
	av = br & 255
	if av&224 != 192 {
		goto ao
	}
	ac = 2
p:
	bs = bq + 1
	bt = au + ac
	if bt < s {
		au = bt
		bq = bs
		goto an
	}
	bu = bs
am:
	aw = bu
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = s - aw
	t = aw
	C = s
o:
	if aa == 0 {
		F = Z
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(cT+2708)))
	if uint32(aa) < uint32(ad) {
		F = Z
		goto q
	}
	D = aa - ad
	if B != Y {
		goto aq
	}
	bv = l0 + 28
	cU = Fn3381(m, k)
	a = m.M
	if D <= C {
		bA = 0
		goto ar
	}
	ax = C
	bw = 0
as:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(cU+ax))))
	if -1 < bx {
		ae = 1
		goto r
	}
	ay = bx & 255
	if ay&224 != 192 {
		goto at
	}
	ae = 2
r:
	by = bw + 1
	bz = ax + ae
	if bz < D {
		ax = bz
		bw = by
		goto as
	}
	bA = by
ar:
	az = bA
au:
	cW = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa - (az + ab) + cW
	F = az + t
q:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = B
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[95])))
	if c0 == 0 {
		v = c
		J = d
		K = B
		L = t
		N = Y
		O = F
		goto e
	}
	if ao == 0 {
		G = B
		H = t
		I = Y
		u = F
		goto av
	}
	bH = 0
	bI = B + 1
	G = bI
	H = bH
	I = bI
	u = bH
av:
	if 48 <= uint32(c+-7) {
		goto aw
	}
	v = 55
	J = d
	K = G
	L = H
	N = I
	O = u
	goto e
al:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = s - cS
	C = s
	goto o
ax:
	cR = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cR, 16912558)
	a = m.M
	aw = -1
	goto ap
ao:
	if av&240 == 224 {
		ac = 3
		goto p
	}
	if av&248 != 240 {
		goto ax
	}
	ac = 4
	goto p
aq:
	bB = l0 + 28
	cX = Fn9540(m, ad)
	a = m.M
	bC = cX + 1
	if D < bC {
		goto ay
	}
	bD = bC
az:
	E = Fn3391(m, ad, bD, 16913575)
	a = m.M
	if E != 0 {
		goto aA
	}
	aA = -1
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = D - aA + cZ
	F = aA
	goto q
aC:
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cV, 16912558)
	a = m.M
	az = -1
	goto au
at:
	if ay&240 == 224 {
		ae = 3
		goto r
	}
	if ay&248 != 240 {
		goto aC
	}
	ae = 4
	goto r
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto y
	}
	Fn2323(m, E)
	a = m.M
y:
	aA = cY
	goto aB
ay:
	bD = D
	goto az
aw:
	if c == 66 {
		goto aD
	}
	if c != 4 {
		v = c
		J = d
		K = G
		L = H
		N = I
		O = u
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto z
	}
	Fn2323(m, d)
	a = m.M
z:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	if c1 != 0 {
		bP = d
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if c3 == 13 {
		goto aF
	}
	aB = 17038673
aG:
	bM = Fn9540(m, aB)
	a = m.M
	if -1 < bM {
		goto aH
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, c5, 16876201)
	a = m.M
	bO = c4
aI:
	bP = bO
aE:
	aC = bP
	bS = u + 1
aJ:
	if aC != 0 {
		v = c
		J = aC
		K = G
		L = H
		N = I
		O = bS
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto a
	}
	Fn2323(m, k)
	a = m.M
	goto a
aD:
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[96])))
	if c7 != 0 {
		goto aK
	}
	v = 66
	J = d
	K = G
	L = H
	N = I
	O = u
	goto e
aF:
	aB = 17038572
	goto aG
aH:
	bN = 0
	c6 = Fn3308(m, aB, bM, 1, bN, bN)
	a = m.M
	bO = c6
	goto aI
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto A
	}
	Fn2323(m, d)
	a = m.M
A:
	c8 = *(*int32)(unsafe.Add(a, _consts[90]))
	aC = c8
	bS = u
	goto aJ
P:
	bY = bW
	goto Q
O:
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dd
	if ag == 1 {
		de = Fn5127(m, h+8, h+4)
		a = m.M
		ah = de
		goto j
	}
	df = Fn5128(m, h+8, h+4, 0, ag)
	a = m.M
	ah = df
	goto j
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cE, cF, b, cG, cH, a9, cI, cJ, cK, cL, ba, cM, cN, bb, cO, cP int32
	var cQ, bc, bd, be, ag, p, ah, n, ai, s, aj, bf, q, ak, D, al int32
	var am, an, ao, E, ap, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bg, bh int32
	var bi, bj, bk, bl, bm, bn, f, c0, t, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, bo, aq, bp, bq, br, bs, bt, bu, bv, bw, bx, F int32
	var by, ar, c, dc, d, bz, dd, bA, de, bB, G, bC, df, dg, bD, dh int32
	var bE, di, dj, bF, bG, dk, dl, dm, bH, bI, dn, bJ, do, dp, H, bK int32
	var I, as, dq, dr, at, bL, au, av, ds, bM, dt, bN, u, r, bO, du int32
	var dv, aw, J, ax, ay, az, K, bP, L, N, dw, dx, bQ, bR, dy, O int32
	var P, dz, dA, dB, bS, aA, bT, dC, dD, bU, dE, aB, bV, v, bW, aC int32
	var aD, o, Q, dF, R, aE, aF, aG, bX, aH, S, bY, bZ, T, b0, b1 int32
	var b2, aI, U, aJ, aK, aL, V, b3, w, x, b4, aM, W, aN, aO, aP int32
	var X, b5, y, z, b6, dG, Y, b7, Z, aQ, dH, dI, aR, b8, aS, aT int32
	var dJ, b9, dK, ca, A, B, aU, cb, aV, aW, cc, dL, cd, dM, g, dN int32
	var aa, dO, ab, ce, ac, aX, dP, dQ, aY, cf, aZ, a0, dR, cg, dS, ch int32
	var C, e, dT, a1, dU, dV, dW, dX, dY, dZ, d0, h, ci, cj, ad, d1 int32
	var d2, ck, a2, a3, d3, cl, d4, a4, cm, d5, cn, d6, co, d7, d8, cp int32
	var d9, cq, ea, eb, cr, ec, cs, ed, ee, ef, a5, eg, eh, ei, ej, ek int32
	var el, ct, ae, a6, em, af, cu, en, eo, ep, i, j, k, l, eq, er int32
	var cv, a7, cw, cx, es, et, cy, eu, ev, ew, cz, a8, cA, ex, ey, cB int32
	var ez, eA int32
	var cC, eB, eC, eD, eE, eF, cD int64
	_, _, _, _, _, _, _, _, _ = cR, d8, eb, ee, ef, eg, ek, el, eq
	cE = 0
	cF = m.G0
	b = cF - 48
	m.G0 = b
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cG == cE {
		goto L
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a9 == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
h:
	m.G0 = b + 48
	return
L:
	cH = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(cH)
	Fn5269(m, b, 19665168)
	a = m.M
	goto M
N:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cL != 1 {
		goto r
	}
	ba = l1 + 8
	cM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if -1 < cM {
		goto O
	}
	cN = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cN
O:
	bb = l1 + 12
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if -1 < cO {
		goto P
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.B2i32(cQ == cP)
P:
	bc = *(*int32)(unsafe.Add(a, _consts[100]))
	if bc < 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = bc
r:
	bd = 0
	be = Fn9404(m, bd, bd)
	a = m.M
	if be == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16905239
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16932800
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto h
	}
	ag = Fn2584(m, be)
	a = m.M
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16932800
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto h
	}
	p = l1 + 36
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	n = l1 + 24
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	s = l1 + 32
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = 0
	q = l1 + 12
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	D = l1 + 8
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	am = l1 + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = l1 + 16
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if ap == bf {
		bg = ah
		bh = ai
		bi = aj
		bj = bf
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto Q
	}
	cR = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	cT = *(*int32)(unsafe.Add(a, uint32(n)))
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = cS
	bh = cT
	bi = cU
	bj = cV
	bk = cW
	bl = cX
	bm = cY
	bn = cZ
Q:
	f = l1 + 20
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	t = l1 + 28
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	c2 = *(*int32)(unsafe.Add(a, _consts[101]))
	c3 = *(*int32)(unsafe.Add(a, _consts[102]))
	c4 = *(*int32)(unsafe.Add(a, _consts[103]))
	c5 = *(*int32)(unsafe.Add(a, _consts[104]))
	c6 = *(*int32)(unsafe.Add(a, _consts[105]))
	c7 = *(*int32)(unsafe.Add(a, _consts[106]))
	c8 = *(*int32)(unsafe.Add(a, _consts[107]))
	c9 = *(*int32)(unsafe.Add(a, _consts[108]))
	da = *(*int32)(unsafe.Add(a, _consts[109]))
	db = *(*int32)(unsafe.Add(a, _consts[110]))
	bo = 0
	eB = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b))) = eE
	aq = b + 8
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bm
	bw = bn
	bx = c0
	F = c1
	by = bo
	ar = bo
R:
	*(*int32)(unsafe.Add(a, _consts[105])) = br
	*(*int32)(unsafe.Add(a, _consts[106])) = bs
	*(*int32)(unsafe.Add(a, _consts[107])) = bt
	*(*int32)(unsafe.Add(a, _consts[108])) = bu
	*(*int32)(unsafe.Add(a, _consts[109])) = bv
	*(*int32)(unsafe.Add(a, _consts[110])) = bw
	*(*int32)(unsafe.Add(a, _consts[101])) = bp
	*(*int32)(unsafe.Add(a, _consts[102])) = F
	*(*int32)(unsafe.Add(a, _consts[103])) = bq
	*(*int32)(unsafe.Add(a, _consts[104])) = bx
	if l2 == 0 {
		goto S
	}
	c = b + 32
	dc = m.G0
	d = dc - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if dd == 0 {
		goto T
	}
	bA = Fn2575(m, bz<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bA
	if bA == 0 {
		goto U
	}
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	if de < 1 {
		goto s
	}
	bB = 0
	G = bB
	bC = bB
V:
	df = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+G)))
	bD = Fn5823(m, dg, d+4)
	a = m.M
	if bD != 0 {
		goto W
	}
	Fn4869(m, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dh == -2 {
		goto X
	}
	bE = 16929571
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
i:
	m.G0 = d + 16
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bH != 0 {
		cu = bH
		goto t
	}
S:
	Fn5181(m, b+32, b, l1)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bI != 0 {
		cu = bI
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if dp != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < dD {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bU < 1 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = dE
	bV = bU
ac:
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	bW = v + -4
ad:
	aC = bW + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto ae
	}
	if aD != 61 {
		bW = aC
		goto ad
	}
ae:
	if aD != 0 {
		goto af
	}
	o = 0
ag:
	if o == 0 {
		goto ah
	}
	R = (o - v) >> 2
ai:
	aE = 0
	if R == aE {
		T = aE
		goto j
	}
	aF = v
	aG = 17276664
	bX = R
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	S = *(*int32)(unsafe.Add(a, uint32(aF)))
	if S == 0 {
		goto w
	}
	if S != aH {
		goto w
	}
	bY = 4
	bZ = bX + -1
	if bZ != 0 {
		aF = aF + bY
		aG = aG + bY
		bX = bZ
		goto aj
	}
	T = aE
j:
	if T != 0 {
		goto ak
	}
	if R&1073741823 == 4 {
		goto al
	}
ak:
	b0 = bV + -1
	if b0 != 0 {
		aB = aB + 4
		bV = b0
		goto ac
	}
v:
	b6 = 1
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if dG == 0 {
		g = b6
		goto a
	}
	Y = 16980336
	Fn9261(m)
	a = m.M
	b7 = Fn9533(m, Y, 61)
	a = m.M
	if b7 != Y {
		goto am
	}
	B = 0
an:
	if B == 0 {
		g = b6
		goto a
	}
	aU = 1
	cb = 0
	aV = 16888174
	aW = 16910510
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch cc + -48 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if cc == 0 {
		g = 1
		goto a
	}
	i = aU
	j = cb
	k = aV
	l = aW
c:
	eq = Fn9404(m, 0, ag)
	a = m.M
	Fn2578(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[105])) = c6
	*(*int32)(unsafe.Add(a, _consts[106])) = c7
	*(*int32)(unsafe.Add(a, _consts[107])) = c8
	*(*int32)(unsafe.Add(a, _consts[108])) = c9
	*(*int32)(unsafe.Add(a, _consts[109])) = da
	*(*int32)(unsafe.Add(a, _consts[110])) = db
	*(*int32)(unsafe.Add(a, _consts[101])) = c2
	*(*int32)(unsafe.Add(a, _consts[102])) = c3
	*(*int32)(unsafe.Add(a, _consts[103])) = c4
	*(*int32)(unsafe.Add(a, _consts[104])) = c5
	er = *(*int32)(unsafe.Add(a, uint32(b)))
	if er < 1 {
		goto aq
	}
	cv = 0
	a7 = cv
	cw = cv
ar:
	cx = 4
	es = *(*int32)(unsafe.Add(a, uint32(b+cx)))
	et = *(*int32)(unsafe.Add(a, uint32(es+a7)))
	Fn2578(m, et)
	a = m.M
	cy = cw + 1
	eu = *(*int32)(unsafe.Add(a, uint32(b)))
	if cy < eu {
		a7 = a7 + cx
		cw = cy
		goto ar
	}
aq:
	ev = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn2578(m, ev)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ew < 1 {
		goto as
	}
	cz = 0
	a8 = cz
	cA = cz
at:
	ex = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+a8)))
	Fn2578(m, ey)
	a = m.M
	cB = cA + 1
	ez = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cB < ez {
		a8 = a8 + 4
		cA = cB
		goto at
	}
as:
	eA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn2578(m, eA)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto h
t:
	en = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = cu
	j = en
	k = eo
	l = ep
	goto c
x:
	af = 0
	i = af
	j = af
	k = af
	l = af
	goto c
au:
	i = 1
	j = 0
	k = 16837821
	l = 16837796
	goto c
av:
	i = a6
	j = 0
	k = 16856841
	l = 16932800
	goto c
y:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(c))) = cD
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
	dl = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	dm = Fn4870(m, b, d+8)
	a = m.M
	if -1 < dm {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto i
s:
	Fn4869(m, b)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = eF
	goto y
W:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(di+G))) = bD
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dj + bF
	bG = bC + bF
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG < dk {
		G = G + 4
		bC = bG
		goto V
	}
	goto s
X:
	bE = 16804358
	goto Y
Z:
	if bJ == 0 {
		goto b
	}
	H = 16971505
	Fn9261(m)
	a = m.M
	bK = Fn9533(m, H, 61)
	a = m.M
	if bK != H {
		goto aw
	}
	r = 0
ax:
	if r == 0 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bO == 0 {
		goto b
	}
	if bO != 48 {
		goto z
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if du != 0 {
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < dv {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bQ < 0 {
		goto ay
	}
	if bQ != 1 {
		goto az
	}
ay:
	bR = Fn9306(m, 16965623)
	a = m.M
	if bR == 0 {
		goto A
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if dy == 0 {
		goto A
	}
	aA = 0
B:
	if aA != 0 {
		goto aA
	}
	bT = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
az:
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < dC {
		goto ab
	}
	goto aa
aw:
	I = 0
	as = bK - H
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[115]))))
	if dq != 0 {
		u = I
		goto e
	}
	dr = 0
	at = *(*int32)(unsafe.Add(a, _consts[116]))
	if at == dr {
		u = I
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if bL == 0 {
		u = I
		goto e
	}
	au = bL
	av = at + 4
aC:
	ds = Fn9542(m, H, au, as)
	a = m.M
	if ds != 0 {
		goto aD
	}
	bM = au + as
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if dt == 61 {
		goto aE
	}
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if bN != 0 {
		au = bN
		av = av + 4
		goto aC
	}
	u = I
e:
	r = u
	goto ax
aE:
	u = bM + 1
	goto e
z:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if J == 0 {
		L = aw
		N = J
		goto k
	}
	if J != aw&255 {
		L = aw
		N = J
		goto k
	}
	ax = r + 1
	ay = 16853136
aF:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if K == 0 {
		L = az
		N = K
		goto k
	}
	bP = 1
	if K == az&255 {
		ax = ax + bP
		ay = ay + bP
		goto aF
	}
	L = az
	N = K
k:
	if N-L&255 != 0 {
		goto aG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < dw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto b
aG:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < dx {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
A:
	O = 0
	P = Fn9404(m, O, O)
	a = m.M
	if P == O {
		bS = O
		goto C
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dz != 67 {
		goto D
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if dA != 0 {
		goto D
	}
	aA = 1
	goto B
C:
	aA = bS
	goto B
D:
	dB = Fn9534(m, P, 16945009)
	a = m.M
	bS = base.B2i32(dB == 0)
	goto C
aA:
	bT = 2
	goto aB
u:
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if dN != 0 {
		goto l
	}
	aa = 0
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if dO == aa {
		ad = aa
		goto m
	}
	ab = 16973945
	Fn9261(m)
	a = m.M
	ce = Fn9533(m, ab, 61)
	a = m.M
	if ce != ab {
		goto aH
	}
	e = 0
aI:
	if e == 0 {
		ad = aa
		goto m
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dT == 0 {
		ad = aa
		goto m
	}
	a1 = 1
	if e == 0 {
		h = a1
		goto d
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dU == 0 {
		h = a1
		goto d
	}
	dV = Fn9534(m, e, 16792123)
	a = m.M
	if dV == 0 {
		h = a1
		goto d
	}
	dW = Fn9534(m, e, 16875761)
	a = m.M
	if dW != 0 {
		goto aJ
	}
	h = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	ci = 0
aK:
	if ci < 0 {
		goto au
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	ad = base.B2i32(cj != 0)
m:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d1 == 0 {
		goto l
	}
	if ad != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = 0
	a2 = base.B2i32(d2 == ck) | base.B2i32(ar != ck)
	if a2 != 0 {
		ct = ar
		goto aL
	}
	a3 = 0
	d3 = m.G0
	cl = d3 - 16
	m.G0 = cl
	d4 = Fn9404(m, a3, a3)
	a = m.M
	a4 = Fn2584(m, d4)
	a = m.M
	if a4 == a3 {
		goto aM
	}
	cm = Fn9306(m, 16965623)
	a = m.M
	if cm == 0 {
		goto aN
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if d5 != 0 {
		goto n
	}
aN:
	cn = 0
	d6 = Fn9404(m, cn, 16980465)
	a = m.M
	if d6 == cn {
		goto E
	}
	co = Fn9399(m, 14)
	a = m.M
	if co == 0 {
		goto F
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if d7 == 0 {
		goto F
	}
	a5 = 17278240
G:
	eg = Fn9404(m, 6, 17038680)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn5821(m)
	a = m.M
	ei = Fn9309(m, 16970470, eh, 1)
	a = m.M
	if ei == 0 {
		goto aO
	}
	ej = *(*int32)(unsafe.Add(a, _consts[118]))
	ek = Fn9501(m, 17034142, 51, 1, ej)
	a = m.M
H:
	Fn2578(m, a4)
	a = m.M
aM:
	m.G0 = cl + 16
	ct = 1
aL:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != -1 {
		goto aP
	}
	if a2&base.B2i32(ae != 1) == 0 {
		goto o
	}
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	goto u
al:
	if v == 0 {
		goto v
	}
	b1 = 1
	if o == 0 {
		g = b1
		goto a
	}
	b2 = o + 4
	aI = *(*int32)(unsafe.Add(a, _consts[119]))
	U = *(*int32)(unsafe.Add(a, uint32(b2)))
	if U == 0 {
		w = aI
		x = U
		goto p
	}
	if U != aI {
		w = aI
		x = U
		goto p
	}
	aJ = o + 8
	aK = 17276688
aQ:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if V == 0 {
		w = aL
		x = V
		goto p
	}
	b3 = 4
	if V == aL {
		aJ = aJ + b3
		aK = aK + b3
		goto aQ
	}
	w = aL
	x = V
p:
	if base.B2i32(w < x)-base.B2i32(x < w) == 0 {
		g = b1
		goto a
	}
	b4 = 0
	aM = *(*int32)(unsafe.Add(a, _consts[120]))
	W = *(*int32)(unsafe.Add(a, uint32(b2)))
	if W == b4 {
		y = aM
		z = W
		goto q
	}
	if W != aM {
		y = aM
		z = W
		goto q
	}
	aN = o + 8
	aO = 17276696
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	if X == 0 {
		y = aP
		z = X
		goto q
	}
	b5 = 4
	if X == aP {
		aN = aN + b5
		aO = aO + b5
		goto aR
	}
	y = aP
	z = X
q:
	if base.B2i32(y < z)-base.B2i32(z < y) == 0 {
		g = b4
		goto a
	}
	i = 1
	j = 0
	k = 16887889
	l = 16910510
	goto c
ah:
	Q = 0
aS:
	dF = *(*int32)(unsafe.Add(a, uint32(v+Q)))
	if dF != 0 {
		Q = Q + 4
		goto aS
	}
	R = (Q + 0) >> 2
	goto ai
af:
	o = aC
	goto ag
w:
	if S < aH {
		T = -1
		goto j
	}
	T = base.B2i32(aH < S)
	goto j
am:
	Z = 0
	aQ = b7 - Y
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121]))))
	if dH != 0 {
		A = Z
		goto f
	}
	dI = 0
	aR = *(*int32)(unsafe.Add(a, _consts[116]))
	if aR == dI {
		A = Z
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b8 == 0 {
		A = Z
		goto f
	}
	aS = b8
	aT = aR + 4
aT:
	dJ = Fn9542(m, Y, aS, aQ)
	a = m.M
	if dJ != 0 {
		goto aU
	}
	b9 = aS + aQ
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if dK == 61 {
		goto aV
	}
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ca != 0 {
		aS = ca
		aT = aT + 4
		goto aT
	}
	A = Z
f:
	B = A
	goto an
aV:
	A = b9 + 1
	goto f
ao:
	cd = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dM != 0 {
		i = aU
		j = cd
		k = aV
		l = aW
		goto c
	}
	g = cd
	goto a
ap:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dL == 0 {
		g = 1
		goto a
	}
	i = aU
	j = cb
	k = aV
	l = aW
	goto c
aH:
	ac = 0
	aX = ce - ab
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[122]))))
	if dP != 0 {
		C = ac
		goto g
	}
	dQ = 0
	aY = *(*int32)(unsafe.Add(a, _consts[116]))
	if aY == dQ {
		C = ac
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cf == 0 {
		C = ac
		goto g
	}
	aZ = cf
	a0 = aY + 4
aW:
	dR = Fn9542(m, ab, aZ, aX)
	a = m.M
	if dR != 0 {
		goto aX
	}
	cg = aZ + aX
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if dS == 61 {
		goto aY
	}
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ch != 0 {
		aZ = ch
		a0 = a0 + 4
		goto aW
	}
	C = ac
g:
	e = C
	goto aI
aY:
	C = cg + 1
	goto g
aJ:
	dX = Fn9534(m, e, 16935594)
	a = m.M
	if dX == 0 {
		h = 7
		goto d
	}
	dY = Fn9534(m, e, 16875752)
	a = m.M
	if dY == 0 {
		h = 8
		goto d
	}
	dZ = Fn9534(m, e, 16935662)
	a = m.M
	if dZ == 0 {
		h = 3
		goto d
	}
	d0 = Fn9534(m, e, 16875754)
	a = m.M
	if d0 != 0 {
		ci = -1
		goto aK
	}
	h = 4
	goto d
n:
	ef = Fn9404(m, 0, a4)
	a = m.M
	goto H
E:
	cp = 0
	d9 = Fn9404(m, cp, 16980308)
	a = m.M
	if d9 == cp {
		goto I
	}
	cq = Fn9399(m, 14)
	a = m.M
	if cq == 0 {
		goto J
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if ea == 0 {
		goto J
	}
	a5 = 17278244
	goto G
F:
	d8 = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto E
I:
	cr = 0
	ec = Fn9404(m, cr, 16980467)
	a = m.M
	if ec == cr {
		goto n
	}
	cs = Fn9399(m, 14)
	a = m.M
	if cs == 0 {
		goto K
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ed == 0 {
		goto K
	}
	a5 = 17278248
	goto G
J:
	eb = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto I
K:
	ee = Fn9404(m, 0, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto n
aO:
	el = Fn9404(m, 6, 17038680)
	a = m.M
	Fn5821(m)
	a = m.M
	goto H
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	a6 = 1
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if by&a6 == 0 {
		bp = ah
		bq = ai
		br = aj
		bs = ap
		bt = ak
		bu = al
		bv = an
		bw = ao
		bx = em
		F = ae
		by = a6
		ar = ct
		goto R
	}
	goto av
aP:
	if a2&base.B2i32(ae == F) != 0 {
		goto x
	}
	goto o
	goto o
}
func Fn5397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fa, f, A, bq, br, fb, d, fc, am, fd, fe, ff, fg, fh, bs, fi int32
	var bt, fj, fk, bu, fl, fm, g, bv, fn, bw, an, bx, by, bz, j, bA int32
	var fo, fp, bB, fq, fr, fs, ft, fu, bC, bD, bE, bF, aG, bG, fv, bH int32
	var fw, fx, aH, bI, fy, bJ, ao, bK, bL, bM, bN, bO, bP, fz, fA, k int32
	var bQ, l, bR, fB, bS, ap, bT, bU, bV, aI, fC, B, aJ, fD, fE, fF int32
	var fG, bW, bX, C, fH, bY, fI, bZ, aK, b0, b1, fJ, D, b2, b3, b4 int32
	var b5, fK, b6, aq, b7, b8, aL, aM, b9, ca, fL, aN, fM, fN, fO, fP int32
	var R, E, cb, cc, fQ, n, cd, S, fR, fS, ce, cf, cg, ch, aO, aP int32
	var aQ, ci, cj, fT, aR, fU, fV, fW, fX, T, ar, ck, cl, cm, cn, U int32
	var o, fY, fZ, co, f0, cp, V, aS, cq, cr, F, cs, f1, f2, ct, f3 int32
	var cu, W, aT, cv, cw, G, cx, cy, f4, cz, X, aU, cA, cB, H, cC int32
	var cD, cE, f5, f6, f7, h, cF, f8, cG, cH, cI, as, cJ, cK, cL, f9 int32
	var cM, at, cN, cO, aV, cP, cQ, aW, cR, cS, cT, cU, I, ga, J, cV int32
	var gb, gc, p, cW, cX, gd, aX, q, Y, cY, cZ, c0, au, c1, c2, c3 int32
	var c4, aY, c5, c6, v, aZ, av, c7, c8, c, a0, w, ge, c9, a1, a2 int32
	var gf, aw, gg, da, gh, Z, db, dc, aa, ax, dd, de, df, a3, dg, gi int32
	var gj, dh, di, gk, ab, gl, gm, gn, gp, gq, r, ay, b, gr, gs, dj int32
	var dk, dl, gt, dm, az, dn, do, dp, gu, dq, ac, a4, dr, ds, K, dt int32
	var du, dv, gv, dw, a5, dx, dy, a6, dz, dA, gw, dB, dC, gx, dD, gy int32
	var a7, dE, dF, dG, gz, dH, a8, dI, dJ, a9, dK, dL, gA, dM, dN, gB int32
	var dO, gC, ba, dP, gD, bb, s, ad, dQ, dR, dS, aA, dT, dU, dV, dW int32
	var bc, dX, dY, x, bd, dZ, d0, d1, gE, d2, ae, be, d3, d4, L, d5 int32
	var d6, d7, gF, aB, d8, d9, ea, eb, gG, ec, i, gH, gI, ed, ee, ef int32
	var gJ, eg, aC, eh, ei, ej, gK, ek, af, bf, el, em, N, en, gL, bg int32
	var t, ag, eo, ep, eq, aD, er, es, et, eu, bh, ev, ew, y, bi, ex int32
	var ey, e, ez, gM, eA, aE, eB, eC, eD, gN, eE, ah, bj, eF, eG, O int32
	var eH, gO, gP, gQ, gR, gS, gT, eI, eJ, gU, eK, ai, bk, eL, eM, P int32
	var eN, eO, eP, gV, bl, u, aj, eQ, eR, eS, aF, eT, eU, eV, eW, bm int32
	var eX, eY, z, bn, eZ, e0, bo, e1, gW, e2, ak, bp, e3, e4, Q, e5 int32
	var e6, e7, e8, e9, al int32
	_, _, _, _, _ = fh, fl, fI, f6, gS
	fa = m.G0
	f = fa - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, uint32(A+788)))
	if uint32(bq) <= uint32(f) {
		goto M
	}
	if uint32(f) < uint32(bq+-16384) {
		goto M
	}
	br = 16885412
	fb = m.G0
	d = fb - 112
	m.G0 = d
	fc = *(*int32)(unsafe.Add(a, uint32(A+792)))
	if uint32(d) < uint32(fc) {
		goto aB
	}
	am = A + 44
	fd = *(*int32)(unsafe.Add(a, uint32(am)))
	if fd != 0 {
		bt = 0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	fe = *(*int32)(unsafe.Add(a, uint32(A+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = br
	ff = base.I32_div_s(fe-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ff
	fg = *(*int32)(unsafe.Add(a, _consts[123]))
	fh = Fn4459(m, A, fg, 16832682, d+16)
	a = m.M
	bs = -1
	fi = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = fi + bs
	bt = bs
aC:
	m.G0 = d + 112
	if bt != 0 {
		goto c
	}
M:
	fm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fm == 0 {
		goto b
	}
	g = Fn1785(m, l1)
	a = m.M
	if g != 0 {
		goto aD
	}
	bv = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = fn + 88
	an = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv
	if an == bv {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = by
	if by != 0 {
		goto b
	}
	Fn2323(m, an)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	fY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+87))))
	if fZ&64 != 0 {
		goto aE
	}
	co = Fn4469(m)
	a = m.M
	if o != 0 {
		goto aF
	}
	if co != 0 {
		F = -1
		goto j
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, f0, 16878815)
	a = m.M
	cs = -1
aG:
	if cs < 0 {
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+12)))
	ct = Fn4469(m)
	a = m.M
	if o != 0 {
		goto aH
	}
	if ct != 0 {
		G = -1
		goto k
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, f3, 16878815)
	a = m.M
	cx = -1
aI:
	if cx < 0 {
		goto c
	}
	cy = Fn4469(m)
	a = m.M
	if o != 0 {
		goto aJ
	}
	if cy != 0 {
		H = -1
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, f4, 16878815)
	a = m.M
	cC = -1
aK:
	if cC <= -1 {
		goto c
	}
	al = 0
t:
	m.G0 = f + 16
	return al
c:
	al = -1
	goto t
aB:
	fj = *(*int32)(unsafe.Add(a, uint32(A+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = br
	fk = base.I32_div_s(fj-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = fk
	bu = d + 32
	fl = Fn9512(m, bu, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bz = 4
	j = *(*int32)(unsafe.Add(a, uint32(l0+bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(j+bz)))
	if bA == 19634640 {
		goto aL
	}
	fo = Fn2866(m, bA, 19634640)
	a = m.M
	if fo == 0 {
		goto aM
	}
aL:
	fp = Fn2691(m, j, g)
	a = m.M
	aH = fp
N:
	if aH != -1 {
		goto aN
	}
	bI = 0
	fy = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = fy + 88
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	if ao == bI {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto A
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto A
	}
	Fn2323(m, ao)
	a = m.M
A:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
	goto b
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	Fn2323(m, g)
	a = m.M
O:
	fz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+87))))
	if fA&64 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if k == 0 {
		goto P
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ + 1
P:
	if k == 0 {
		goto aO
	}
	l = Fn1785(m, k)
	a = m.M
	if l != 0 {
		goto aP
	}
	bR = 0
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = fB + 88
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	if ap == bR {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto B
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU
	if bU != 0 {
		goto B
	}
	Fn2323(m, ap)
	a = m.M
B:
	E = 0
C:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		U = E
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc == 0 {
		cm = E
		cn = k
		goto Q
	}
	U = E
u:
	if U < 0 {
		goto c
	}
	goto b
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bB == 19635216 {
		goto aQ
	}
	fq = Fn2866(m, bB, 19635216)
	a = m.M
	if fq == 0 {
		goto R
	}
aQ:
	fr = *(*int32)(unsafe.Add(a, uint32(j)))
	if fr != 1 {
		goto R
	}
	fs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if fs != 19635216 {
		goto D
	}
	ft = Fn4594(m, j)
	a = m.M
	if ft != 0 {
		goto D
	}
	fu = Fn4594(m, g)
	a = m.M
	if fu == 0 {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, _consts[18]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+3836)))
	bE = bD + 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aG = j + -8
	*(*int32)(unsafe.Add(a, uint32(bF))) = aG
	bG = j + -4
	fv = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | fv&3
	bH = bC + 3824
	fw = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = fw + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE))) = aG
D:
	fx = Fn2691(m, j, g)
	a = m.M
	aH = fx
	goto N
R:
	Fn4503(m, 16937459, 3121)
	a = m.M
	aH = -1
	goto N
Q:
	Fn2323(m, cn)
	a = m.M
	U = cm
	goto u
aO:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+32))))
	if fQ != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if n == 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cd + 1
S:
	if n == 0 {
		goto b
	}
	S = Fn1809(m, n)
	a = m.M
	if S != 0 {
		goto aR
	}
	Fn4479(m)
	a = m.M
	aO = 1
T:
	if aO != 0 {
		ar = 0
		goto aS
	}
	aP = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+788)))
	if uint32(cj) <= uint32(aP) {
		goto U
	}
	if uint32(aP) < uint32(cj+-16384) {
		goto U
	}
	fT = Fn4010(m, ci, 16928861)
	a = m.M
	if fT != 0 {
		T = -1
		goto v
	}
U:
	aR = -1
	fU = Fn5397(m, l0, n)
	a = m.M
	if fU < 0 {
		T = aR
		goto v
	}
	fV = Fn1424(m, 17038673, aQ)
	a = m.M
	if fV < 0 {
		T = aR
		goto v
	}
	fW = Fn1424(m, 17460752, aQ)
	a = m.M
	if fW < 0 {
		T = aR
		goto v
	}
	fX = Fn1424(m, 17038673, aQ)
	a = m.M
	T = fX >> 31
v:
	m.G0 = aP
	ar = T
aS:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		U = ar
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		U = ar
		goto u
	}
	cm = ar
	cn = n
	goto Q
aP:
	bV = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l0+bV)))
	fC = m.G0
	B = fC - 16
	m.G0 = B
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+bV)))
	if aJ == 19634640 {
		goto w
	}
	if aJ == 19635216 {
		goto w
	}
	fD = Fn2866(m, aJ, 19634640)
	a = m.M
	if fD != 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	fF = Fn2866(m, fE, 19635216)
	a = m.M
	if fF != 0 {
		goto w
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	D = -1
s:
	m.G0 = B + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto V
	}
	Fn2323(m, l)
	a = m.M
V:
	b4 = 0
	switch D + 1 {
	case 0:
		goto aT
	default:
	case 2:
		E = b4
		goto C
	}
	aL = m.G0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+788)))
	if uint32(ca) <= uint32(aL) {
		goto W
	}
	if uint32(aL) < uint32(ca+-16384) {
		goto W
	}
	fL = Fn4010(m, b9, 16928861)
	a = m.M
	if fL != 0 {
		R = -1
		goto x
	}
W:
	aN = -1
	fM = Fn5397(m, l0, k)
	a = m.M
	if fM < 0 {
		R = aN
		goto x
	}
	fN = Fn1424(m, 17038673, aM)
	a = m.M
	if fN < 0 {
		R = aN
		goto x
	}
	fO = Fn1424(m, 17460672, aM)
	a = m.M
	if fO < 0 {
		R = aN
		goto x
	}
	fP = Fn1424(m, 17038673, aM)
	a = m.M
	R = fP >> 31
x:
	m.G0 = aL
	E = R
	goto C
w:
	fG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if fG != 19646544 {
		goto aU
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bW != -1 {
		b1 = bW
		goto X
	}
aU:
	bX = Fn2347(m, l)
	a = m.M
	if bX != -1 {
		b1 = bX
		goto X
	}
	C = Fn4477(m)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	if fH == bY {
		goto aV
	}
	Fn4456(m, C)
	a = m.M
	D = -1
	goto s
X:
	fJ = Fn2663(m, aI, l, b1, B+12)
	a = m.M
	D = fJ
	goto s
aV:
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	fI = Fn4454(m, bY, 17017394, B)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		D = -1
		goto s
	}
	aK = -1
	b0 = bZ + aK
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		D = aK
		goto s
	}
	Fn2323(m, C)
	a = m.M
	D = aK
	goto s
aT:
	b5 = 0
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = fK + 88
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	if aq == b5 {
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8
	if b8 != 0 {
		goto E
	}
	Fn2323(m, aq)
	a = m.M
E:
	E = b4
	goto C
aR:
	fR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fS = Fn2687(m, fR, S)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto Y
	}
	Fn2323(m, S)
	a = m.M
Y:
	cg = 1
	switch fS + cg {
	case 0:
		goto aW
	default:
	case 2:
		ch = cg
		goto aX
	}
	ch = 0
aX:
	aO = ch
	goto T
aW:
	Fn4479(m)
	a = m.M
	aO = 1
	goto T
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cD + 1
aY:
	cE = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[124]))
	f6 = Fn9475(m, f5)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h == cE {
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cF + 1
Z:
	if h == 0 {
		goto aa
	}
	if h == 19619644 {
		goto aa
	}
	f8 = Fn5735(m, h, 17036313, f7)
	a = m.M
	cG = int32(uint32(f8) >> 31)
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto ab
	}
	Fn2323(m, h)
	a = m.M
ab:
	if cG != 0 {
		goto a
	}
a0:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = Fn2340(m, l1, 19719056, f+12)
	a = m.M
	if 0 < cK {
		goto a1
	}
	if -1 < cK {
		goto e
	}
	cL = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = f9 + 88
	at = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL
	if at == cL {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cO
	if cO != 0 {
		goto e
	}
	Fn2323(m, at)
	a = m.M
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == a0 {
		r = a0
		goto d
	}
	if w == 0 {
		r = a0
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(w+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ge+84)))
	if c9&67108864 == 0 {
		goto a2
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	gf = Fn4006(m, a2, 2)
	a = m.M
	if gf == a1 {
		goto a3
	}
	aw = a2 + 88
	gg = *(*int32)(unsafe.Add(a, uint32(aw)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = da
	gh = *(*int32)(unsafe.Add(a, _consts[123]))
	Z = Fn3310(m, 16900528)
	a = m.M
	if Z == da {
		goto F
	}
	Fn4458(m, a2, gh, Z)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dc
	if dc != 0 {
		goto F
	}
	Fn2323(m, Z)
	a = m.M
F:
	aa = 0
	Fn4471(m, 16900479, aa)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = gg
	if ax == aa {
		r = aa
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		r = aa
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = de
	if de != 0 {
		r = aa
		goto d
	}
	Fn2323(m, ax)
	a = m.M
	ay = 0
G:
	if ay != 0 {
		goto a
	}
	b = Fn2349(m, as, 19702064)
	a = m.M
	if b == 0 {
		goto H
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+87))))
	if gs&16 != 0 {
		goto a4
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dj {
		goto H
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	if dk != 0 {
		goto H
	}
	Fn2323(m, b)
	a = m.M
H:
	dl = 0
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = gt + 88
	az = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl
	if az == dl {
		goto I
	}
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto I
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto I
	}
	Fn2323(m, az)
	a = m.M
I:
	dp = Fn4469(m)
	a = m.M
	if c != 0 {
		goto a5
	}
	if dp != 0 {
		K = -1
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gu, 16878815)
	a = m.M
	dt = -1
a6:
	if dt < 0 {
		goto a
	}
y:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(as+85))))
	if gF&2 == 0 {
		goto a7
	}
	aB = *(*int32)(unsafe.Add(a, uint32(as+440)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d8 {
		ec = aB
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8 + 1
	i = aB
a8:
	if i == 0 {
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+87))))
	if gI&16 != 0 {
		goto a9
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto J
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto J
	}
	Fn2323(m, i)
	a = m.M
J:
	ef = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[1]))
	eg = gJ + 88
	aC = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ef
	if aC == ef {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei
	if ei != 0 {
		goto K
	}
	Fn2323(m, aC)
	a = m.M
K:
	ej = Fn4469(m)
	a = m.M
	if c != 0 {
		goto ba
	}
	if ej != 0 {
		N = -1
		goto n
	}
	gK = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gK, 16878815)
	a = m.M
	en = -1
bb:
	if en < 0 {
		goto a
	}
bc:
	if l1 == 19619644 {
		goto ad
	}
	e = Fn2333(m, l1)
	a = m.M
	if e != 0 {
		goto bd
	}
	ez = 0
	gM = *(*int32)(unsafe.Add(a, _consts[1]))
	eA = gM + 88
	aE = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ez
	if aE == ez {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eC
	if eC != 0 {
		goto L
	}
	Fn2323(m, aE)
	a = m.M
L:
	eD = Fn4469(m)
	a = m.M
	if c != 0 {
		goto be
	}
	if eD != 0 {
		O = -1
		goto o
	}
	gN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gN, 16878815)
	a = m.M
	eH = -1
bf:
	if eH < 0 {
		goto a
	}
ad:
	bo = 0
	e1 = Fn4469(m)
	a = m.M
	if o != 0 {
		goto bg
	}
	if e1 != 0 {
		Q = -1
		goto p
	}
	gW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gW, 16878815)
	a = m.M
	e5 = -1
bh:
	if e5 < 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e6 {
		al = bo
		goto t
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7
	if e7 != 0 {
		al = bo
		goto t
	}
	Fn2323(m, l1)
	a = m.M
	al = bo
	goto t
j:
	cs = F
	goto aG
aF:
	cp = -1
	if co != 0 {
		F = cp
		goto j
	}
	V = Fn3310(m, 17032399)
	a = m.M
	if V == 0 {
		F = cp
		goto j
	}
	aS = Fn1423(m, V, o, 1)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		F = aS
		goto j
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cr
	if cr != 0 {
		F = aS
		goto j
	}
	Fn2323(m, V)
	a = m.M
	F = aS
	goto j
k:
	cx = G
	goto aI
aH:
	cu = -1
	if ct != 0 {
		G = cu
		goto k
	}
	W = Fn3310(m, f2)
	a = m.M
	if W == 0 {
		G = cu
		goto k
	}
	aT = Fn1423(m, W, o, 1)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		G = aT
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		G = aT
		goto k
	}
	Fn2323(m, W)
	a = m.M
	G = aT
	goto k
l:
	cC = H
	goto aK
aJ:
	cz = -1
	if cy != 0 {
		H = cz
		goto l
	}
	X = Fn3310(m, 17035079)
	a = m.M
	if X == 0 {
		H = cz
		goto l
	}
	aU = Fn1423(m, X, o, 1)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		H = aU
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		H = aU
		goto l
	}
	Fn2323(m, X)
	a = m.M
	H = aU
	goto l
a:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e8 {
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e9
	if e9 != 0 {
		goto c
	}
	Fn2323(m, l1)
	a = m.M
	goto c
aa:
	if h == 0 {
		goto a0
	}
	cG = cE
	goto aZ
a1:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ
	if cQ != 0 {
		goto ae
	}
	Fn2323(m, aV)
	a = m.M
ae:
	aW = Fn2349(m, l1, 19711952)
	a = m.M
	if aW == 0 {
		goto a
	}
	if aW != 19619644 {
		I = aW
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < cR {
		goto ag
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, _consts[72])) = cS
	if cS != 0 {
		goto ag
	}
	Fn2323(m, 19619644)
	a = m.M
ag:
	cT = 19697344
	cU = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < cU {
		I = cT
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = cU + 1
	I = cT
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	ga = m.G0
	J = ga - 48
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	cV = J + 12
	Fn3245(m, cV)
	a = m.M
	gb = Fn3325(m, cV, 17034957, f)
	a = m.M
	if -1 < gb {
		goto bi
	}
	Fn3249(m, J+12)
	a = m.M
	p = 0
bj:
	m.G0 = J + 48
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto ah
	}
	Fn2323(m, I)
	a = m.M
ah:
	if p == 0 {
		goto a
	}
	if cJ != 0 {
		goto bk
	}
	gd = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gd, 16902401)
	a = m.M
	aZ = -1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < aZ {
		goto bl
	}
	if 1073741823 < av {
		goto a
	}
	c7 = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
	goto a
bi:
	gc = Fn3264(m, J+12)
	a = m.M
	p = gc
	goto bj
bk:
	aX = -1
	q = Fn2349(m, cJ, 19724252)
	a = m.M
	if q == 0 {
		v = aX
		goto f
	}
	Y = Fn2333(m, p)
	a = m.M
	if Y != 0 {
		goto bm
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		v = aX
		goto f
	}
	cZ = -1
	c0 = cY + cZ
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		v = cZ
		goto f
	}
	Fn2323(m, q)
	a = m.M
	aZ = -1
	goto ai
f:
	aZ = v
	goto ai
bm:
	au = Fn903(m, q, Y)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto aj
	}
	Fn2323(m, Y)
	a = m.M
aj:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto ak
	}
	Fn2323(m, q)
	a = m.M
ak:
	if au == 0 {
		v = aX
		goto f
	}
	aY = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		v = aY
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c6
	if c6 != 0 {
		v = aY
		goto f
	}
	Fn2323(m, au)
	a = m.M
	v = aY
	goto f
bl:
	if 1073741823 < av {
		goto e
	}
	c8 = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
	goto e
d:
	ay = r
	goto G
a2:
	di = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(di+87))))
	if gk&64 != 0 {
		goto bn
	}
	ab = l1
bo:
	gl = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+84)))
	if -1 < gm {
		goto z
	}
	if -1 < c9 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if gn&1073741824 == 0 {
		goto z
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if gp&64 == 0 {
		goto z
	}
	gq = Fn2866(m, ab, w)
	a = m.M
	ay = gq
	goto G
a3:
	df = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if df < 1 {
		r = a1
		goto d
	}
	a3 = w + 16
	dg = df
bp:
	gi = *(*int32)(unsafe.Add(a, uint32(a3)))
	gj = Fn4470(m, l1, gi)
	a = m.M
	if gj != 0 {
		goto bq
	}
	dh = dg + -1
	if dh == 0 {
		r = a1
		goto d
	}
	a3 = a3 + 4
	dg = dh
	goto bp
bq:
	ay = 1
	goto G
z:
	r = base.B2i32(ab == w)
	goto d
bn:
	ab = di
	goto bo
a4:
	du = 19707264
	if b != du {
		goto br
	}
	dE = 1
bs:
	if dE != 0 {
		goto al
	}
	dF = 19701904
	if b != dF {
		goto bt
	}
	dP = 1
bu:
	if dP != 0 {
		goto al
	}
	if c != 0 {
		goto bv
	}
	gD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gD, 16902401)
	a = m.M
	bd = -1
am:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	if d0 != 0 {
		goto an
	}
	Fn2323(m, b)
	a = m.M
an:
	if bd < 0 {
		goto a
	}
	d1 = Fn4469(m)
	a = m.M
	if c != 0 {
		goto bw
	}
	if d1 != 0 {
		L = -1
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gE, 16878815)
	a = m.M
	d5 = -1
bx:
	if -1 < d5 {
		goto y
	}
	goto a
m:
	dt = K
	goto a6
a5:
	dq = -1
	if dp != 0 {
		K = dq
		goto m
	}
	ac = Fn3310(m, 17000452)
	a = m.M
	if ac == 0 {
		K = dq
		goto m
	}
	a4 = Fn1423(m, ac, c, 1)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		K = a4
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		K = a4
		goto m
	}
	Fn2323(m, ac)
	a = m.M
	K = a4
	goto m
al:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d6 {
		goto y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	if d7 != 0 {
		goto y
	}
	Fn2323(m, b)
	a = m.M
	goto y
br:
	dv = 0
	gv = *(*int32)(unsafe.Add(a, _consts[126]))
	dw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if gv != dw {
		a7 = dv
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[127]))
	dx = 2
	dy = 7
	a6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dz = int32(uint32(a6)>>(uint(dx)%32)) & dy
	if int32(uint32(a5)>>(uint(dx)%32))&dy != dz {
		a7 = dv
		goto ao
	}
	if a6&32 == 0 {
		goto by
	}
	if a6&64 != 0 {
		goto bz
	}
	dA = 28
bA:
	dB = b + dA
bB:
	if a5&32 == 0 {
		goto bC
	}
	if a5&64 != 0 {
		goto bD
	}
	dC = 28
bE:
	dD = du + dC
bF:
	gy = Fn9530(m, dB, dD, dz*dw)
	a = m.M
	a7 = base.B2i32(gy == 0)
ao:
	dE = a7
	goto bs
by:
	gw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dB = gw
	goto bB
bz:
	dA = 20
	goto bA
bC:
	gx = *(*int32)(unsafe.Add(a, _consts[128]))
	dD = gx
	goto bF
bD:
	dC = 20
	goto bE
bt:
	dG = 0
	gz = *(*int32)(unsafe.Add(a, _consts[129]))
	dH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if gz != dH {
		ba = dG
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[130]))
	dI = 2
	dJ = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dK = int32(uint32(a9)>>(uint(dI)%32)) & dJ
	if int32(uint32(a8)>>(uint(dI)%32))&dJ != dK {
		ba = dG
		goto ap
	}
	if a9&32 == 0 {
		goto bG
	}
	if a9&64 != 0 {
		goto bH
	}
	dL = 28
bI:
	dM = b + dL
bJ:
	if a8&32 == 0 {
		goto bK
	}
	if a8&64 != 0 {
		goto bL
	}
	dN = 28
bM:
	dO = dF + dN
bN:
	gC = Fn9530(m, dM, dO, dK*dH)
	a = m.M
	ba = base.B2i32(gC == 0)
ap:
	dP = ba
	goto bu
bG:
	gA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dM = gA
	goto bJ
bH:
	dL = 20
	goto bI
bK:
	gB = *(*int32)(unsafe.Add(a, _consts[131]))
	dO = gB
	goto bN
bL:
	dN = 20
	goto bM
bv:
	bb = -1
	s = Fn2349(m, c, 19724252)
	a = m.M
	if s == 0 {
		x = bb
		goto g
	}
	ad = Fn2333(m, b)
	a = m.M
	if ad != 0 {
		goto bO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		x = bb
		goto g
	}
	dR = -1
	dS = dQ + dR
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		x = dR
		goto g
	}
	Fn2323(m, s)
	a = m.M
	bd = -1
	goto am
g:
	bd = x
	goto am
bO:
	aA = Fn903(m, s, ad)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU
	if dU != 0 {
		goto aq
	}
	Fn2323(m, ad)
	a = m.M
aq:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto ar
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto ar
	}
	Fn2323(m, s)
	a = m.M
ar:
	if aA == 0 {
		x = bb
		goto g
	}
	bc = 0
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		x = bc
		goto g
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dY
	if dY != 0 {
		x = bc
		goto g
	}
	Fn2323(m, aA)
	a = m.M
	x = bc
	goto g
q:
	d5 = L
	goto bx
bw:
	d2 = -1
	if d1 != 0 {
		L = d2
		goto q
	}
	ae = Fn3310(m, 17002941)
	a = m.M
	if ae == 0 {
		L = d2
		goto q
	}
	be = Fn1423(m, ae, c, 1)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d3 {
		L = be
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4
	if d4 != 0 {
		L = be
		goto q
	}
	Fn2323(m, ae)
	a = m.M
	L = be
	goto q
a9:
	if c != 0 {
		goto bP
	}
	gL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gL, 16902401)
	a = m.M
	bi = -1
as:
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto at
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto at
	}
	Fn2323(m, i)
	a = m.M
at:
	if bi < 0 {
		goto a
	}
	goto bc
ac:
	i = ec
	goto a8
a7:
	d9 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	ea = Fn9547(m, d9, 46)
	a = m.M
	if ea != 0 {
		goto bQ
	}
	eb = d9
bR:
	gG = Fn3310(m, eb)
	a = m.M
	ec = gG
	goto ac
bQ:
	eb = ea + 1
	goto bR
n:
	en = N
	goto bb
ba:
	ek = -1
	if ej != 0 {
		N = ek
		goto n
	}
	af = Fn3310(m, 16978976)
	a = m.M
	if af == 0 {
		N = ek
		goto n
	}
	bf = Fn1423(m, af, c, 1)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		N = bf
		goto n
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		N = bf
		goto n
	}
	Fn2323(m, af)
	a = m.M
	N = bf
	goto n
bP:
	bg = -1
	t = Fn2349(m, c, 19724252)
	a = m.M
	if t == 0 {
		y = bg
		goto h
	}
	ag = Fn2333(m, i)
	a = m.M
	if ag != 0 {
		goto bS
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		y = bg
		goto h
	}
	ep = -1
	eq = eo + ep
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		y = ep
		goto h
	}
	Fn2323(m, t)
	a = m.M
	bi = -1
	goto as
h:
	bi = y
	goto as
bS:
	aD = Fn903(m, t, ag)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = es
	if es != 0 {
		goto au
	}
	Fn2323(m, ag)
	a = m.M
au:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto av
	}
	Fn2323(m, t)
	a = m.M
av:
	if aD == 0 {
		y = bg
		goto h
	}
	bh = 0
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		y = bh
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		y = bh
		goto h
	}
	Fn2323(m, aD)
	a = m.M
	y = bh
	goto h
bd:
	gO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO+87))))
	if gP&16 == 0 {
		goto bT
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+87))))
	if gR&16 != 0 {
		goto bU
	}
	gS = Fn4492(m)
	a = m.M
	eI = -1
bV:
	if eI == 0 {
		goto aw
	}
bT:
	eJ = Fn4469(m)
	a = m.M
	if c != 0 {
		goto bW
	}
	if eJ != 0 {
		P = -1
		goto r
	}
	gU = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gU, 16878815)
	a = m.M
	eN = -1
bX:
	if -1 < eN {
		goto aw
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eO {
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eP
	if eP != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
o:
	eH = O
	goto bf
be:
	eE = -1
	if eD != 0 {
		O = eE
		goto o
	}
	ah = Fn3310(m, 16979324)
	a = m.M
	if ah == 0 {
		O = eE
		goto o
	}
	bj = Fn1423(m, ah, c, 1)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		O = bj
		goto o
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		O = bj
		goto o
	}
	Fn2323(m, ah)
	a = m.M
	O = bj
	goto o
aw:
	if c != 0 {
		goto bY
	}
	gV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, gV, 16902401)
	a = m.M
	bn = -1
ax:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eZ {
		goto ay
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e0
	if e0 != 0 {
		goto ay
	}
	Fn2323(m, e)
	a = m.M
ay:
	if bn < 0 {
		goto a
	}
	goto ad
bU:
	gT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	eI = gT
	goto bV
r:
	eN = P
	goto bX
bW:
	eK = -1
	if eJ != 0 {
		P = eK
		goto r
	}
	ai = Fn3310(m, 17032206)
	a = m.M
	if ai == 0 {
		P = eK
		goto r
	}
	bk = Fn1423(m, ai, c, 1)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eL {
		P = bk
		goto r
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		P = bk
		goto r
	}
	Fn2323(m, ai)
	a = m.M
	P = bk
	goto r
bY:
	bl = -1
	u = Fn2349(m, c, 19724252)
	a = m.M
	if u == 0 {
		z = bl
		goto i
	}
	aj = Fn2333(m, e)
	a = m.M
	if aj != 0 {
		goto bZ
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eQ {
		z = bl
		goto i
	}
	eR = -1
	eS = eQ + eR
	*(*int32)(unsafe.Add(a, uint32(u))) = eS
	if eS != 0 {
		z = eR
		goto i
	}
	Fn2323(m, u)
	a = m.M
	bn = -1
	goto ax
i:
	bn = z
	goto ax
bZ:
	aF = Fn903(m, u, aj)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eU
	if eU != 0 {
		goto az
	}
	Fn2323(m, aj)
	a = m.M
az:
	eV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eV {
		goto aA
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eW
	if eW != 0 {
		goto aA
	}
	Fn2323(m, u)
	a = m.M
aA:
	if aF == 0 {
		z = bl
		goto i
	}
	bm = 0
	eX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eX {
		z = bm
		goto i
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eY
	if eY != 0 {
		z = bm
		goto i
	}
	Fn2323(m, aF)
	a = m.M
	z = bm
	goto i
p:
	e5 = Q
	goto bh
bg:
	e2 = -1
	if e1 != 0 {
		Q = e2
		goto p
	}
	ak = Fn3310(m, 17038673)
	a = m.M
	if ak == 0 {
		Q = e2
		goto p
	}
	bp = Fn1423(m, ak, o, 1)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e3 {
		Q = bp
		goto p
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e4
	if e4 != 0 {
		Q = bp
		goto p
	}
	Fn2323(m, ak)
	a = m.M
	Q = bp
	goto p
}
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dh, h, Z, di, dj, aC, dk, dl, dm, c, dn, aa, do, dp, dq, dr int32
	var ds, w, ab, dt, du, aD, dv, aE, dw, aF, dx, aG, i, ac, dy, aH int32
	var aI, x, aJ, aK, y, aL, aM, aN, dz, z, ad, dA, dB, aO, dC, aP int32
	var dD, aQ, dE, aR, j, ae, dF, aS, aT, A, aU, aV, B, aW, aX, aY int32
	var dG, C, af, dH, dI, aZ, dJ, a0, dK, a1, dL, a2, k, ag, dM, a3 int32
	var a4, D, a5, a6, E, a7, a8, a9, dN, F, ah, dO, dP, ba, dQ, bb int32
	var dR, bc, dS, bd, l, ai, dT, be, bf, G, bg, bh, H, bi, bj, bk int32
	var dU, I, bl, dV, dW, bm, dX, bn, dY, bo, d, dZ, d0, J, bp, d1 int32
	var d2, bq, br, aj, bs, d3, bt, d4, bu, bv, n, ak, d5, bw, bx, K int32
	var by, bz, L, bA, bB, bC, d6, d7, d8, bD, o, d9, ea, al, bE, am int32
	var bF, an, eb, bG, bH, ec, ao, ap, bI, bJ, bK, bL, ed, bM, ee, bN int32
	var ef, N, bO, eg, eh, bP, ei, bQ, ej, bR, e, ek, el, O, bS, em int32
	var en, bT, bU, aq, bV, eo, bW, ep, bX, bY, p, ar, eq, bZ, b0, P int32
	var b1, b2, Q, b3, b4, b5, er, es, et, b6, q, eu, ev, as, b7, at int32
	var b8, au, ew, b9, ca, ex, av, aw, cb, cc, cd, ce, ey, cf, ez, cg int32
	var eA, eB, eC, R, eD, ch, ci, cj, ck, eE, ax, ay, cl, eF, S, cm int32
	var cn, eG, co, T, cp, eH, cq, eI, cr, cs, eJ, ct, eK, cu, cv, eL int32
	var cw, eM, cx, r, cy, eN, eO, cz, eP, eQ, eR, eS, eT, s, cA, cB int32
	var eU, eV, t, eW, eX, cC, cD, g, cE, eY, cF, az, eZ, cG, cH, cI int32
	var cJ, e0, cK, e1, cL, cM, f, e2, e3, U, cN, e4, e5, cO, cP, aA int32
	var cQ, e6, cR, e7, cS, cT, u, aB, e8, cU, cV, V, cW, cX, W, cY int32
	var cZ, c0, e9, X, fa, fb, fc, c1, c2, fd, c3, c4, c5, fe, c6, c7 int32
	var c8, ff, c9, fg, da, fh, fi, fj, fk, db, dc, b int32
	var dd, de float64
	var fl, df, Y, fm, dg, v int64
	_ = fj
	dh = m.G0
	h = dh - 16
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Z&8 == 0 {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, di, 16949229)
	a = m.M
	b = -1
a:
	m.G0 = h + 16
	return b
P:
	dj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = l0 + dj
	if Z&16 == 0 {
		c = aC
		goto Q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+20)))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aC + (dl*dm+3)&-4
Q:
	if Z&1 != 0 {
		dn = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, dn, 16888912)
		a = m.M
		b = -1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l2 != 0 {
		goto R
	}
	switch aa + -6 {
	case 0, 10:
		goto r
	default:
	}
	do = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, do, 16889013)
	a = m.M
	b = -1
	goto a
b:
	b = 0
	goto a
c:
	if r == 0 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto d
	}
	Fn2323(m, r)
	a = m.M
d:
	goto b
S:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fk)
	goto b
T:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	fj = Fn4454(m, fi, 16834082, h)
	a = m.M
	b = -1
	goto a
U:
	cM = -1
	f = Fn509(m, l2)
	a = m.M
	if f == 0 {
		b = cM
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if e2&3 != 2 {
		goto V
	}
	e3 = m.G0
	U = e3 - 16
	m.G0 = U
	cN = Fn1789(m, f, U+12)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if e4 == 0 {
		goto W
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, e5, 16876685)
	a = m.M
W:
	m.G0 = U + 16
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto s
	}
	Fn2323(m, f)
	a = m.M
s:
	aA = -1
	if cN != aA {
		goto X
	}
	cQ = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*int32)(unsafe.Add(a, uint32(e6+88)))
	if cR == cQ {
		cS = cQ
		goto Y
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	cS = e7
Y:
	if cS != 0 {
		b = aA
		goto a
	}
X:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(cN)
	cT = *(*int32)(unsafe.Add(a, _consts[13]))
	u = Fn3310(m, 16922379)
	a = m.M
	if u != 0 {
		goto Z
	}
	c0 = -1
aa:
	if -1 < c0 {
		goto b
	}
	b = aA
	goto a
ab:
	eV = m.G0
	t = eV - 16
	m.G0 = t
	if l2 != 0 {
		goto ac
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	Y = -1
t:
	m.G0 = t + 16
	if Y != -1 {
		goto u
	}
	cJ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, uint32(e0+88)))
	if cK == cJ {
		cL = cJ
		goto ad
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = e1
ad:
	if cL == 0 {
		goto u
	}
	b = -1
	goto a
ae:
	eU = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, eU, 16888912)
	a = m.M
	b = -1
	goto a
af:
	cz = Fn3380(m, l2, h+12)
	a = m.M
	if cz == 0 {
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eP != 1 {
		goto v
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eQ)
	goto b
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 == 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cy {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	goto c
R:
	switch aa {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
	case 5, 13:
		goto ae
	case 6, 16:
		goto r
	case 7:
		goto af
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
	case 14:
		goto ar
	default:
		goto T
	case 17:
		goto ab
	case 18:
		goto U
	case 19:
		goto as
	}
	de = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(de, float64(-1)) != 0 {
		goto w
	}
	cv = 0
	eL = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(eL+88)))
	if cw == cv {
		cx = cv
		goto at
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	cx = eM
at:
	if cx == 0 {
		goto w
	}
	b = -1
	goto a
al:
	dd = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(dd, float64(-1)) != 0 {
		goto x
	}
	cs = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if ct == cs {
		cu = cs
		goto au
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	cu = eK
au:
	if cu == 0 {
		goto x
	}
	b = -1
	goto a
as:
	if l2 != 0 {
		goto av
	}
	Fn4503(m, 16937622, 714)
	a = m.M
y:
	co = -1
aw:
	T = co
z:
	if T != -1 {
		goto ax
	}
	cp = 0
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	cq = *(*int32)(unsafe.Add(a, uint32(eH+88)))
	if cq == cp {
		cr = cp
		goto ay
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	cr = eI
ay:
	if cr != 0 {
		b = -1
		goto a
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto b
aq:
	e = Fn509(m, l2)
	a = m.M
	if e != 0 {
		goto az
	}
	b = -1
	goto a
ak:
	ef = m.G0
	N = ef - 16
	m.G0 = N
	bO = Fn1789(m, l2, N+12)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if eg == 0 {
		goto aA
	}
	eh = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, eh, 16876685)
	a = m.M
aA:
	m.G0 = N + 16
	if bO != -1 {
		goto aB
	}
	bP = 0
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*int32)(unsafe.Add(a, uint32(ei+88)))
	if bQ == bP {
		bR = bP
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = ej
aC:
	if bR != 0 {
		b = -1
		goto a
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	goto b
ap:
	d = Fn509(m, l2)
	a = m.M
	if d != 0 {
		goto aD
	}
	b = -1
	goto a
aj:
	dU = m.G0
	I = dU - 16
	m.G0 = I
	bl = Fn1789(m, l2, I+12)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dV == 0 {
		goto aE
	}
	dW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dW, 16876685)
	a = m.M
aE:
	m.G0 = I + 16
	if bl != -1 {
		goto aF
	}
	bm = 0
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*int32)(unsafe.Add(a, uint32(dX+88)))
	if bn == bm {
		bo = bm
		goto aG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = dY
aG:
	if bo != 0 {
		b = -1
		goto a
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	goto b
ao:
	dN = m.G0
	F = dN - 16
	m.G0 = F
	ah = Fn1789(m, l2, F+12)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dO == 0 {
		goto aH
	}
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dP, 16876685)
	a = m.M
aH:
	m.G0 = F + 16
	if ah != -1 {
		goto aI
	}
	ba = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*int32)(unsafe.Add(a, uint32(dQ+88)))
	if bb == ba {
		bc = ba
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = dR
aJ:
	if bc != 0 {
		b = -1
		goto a
	}
	dS = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dS)
aK:
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	l = Fn3310(m, 16786238)
	a = m.M
	if l != 0 {
		goto aL
	}
	bk = -1
aM:
	if 0 <= bk {
		goto b
	}
	b = -1
	goto a
ai:
	dG = m.G0
	C = dG - 16
	m.G0 = C
	af = Fn1789(m, l2, C+12)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dH == 0 {
		goto aN
	}
	dI = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dI, 16876685)
	a = m.M
aN:
	m.G0 = C + 16
	if af != -1 {
		goto aO
	}
	aZ = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if a0 == aZ {
		a1 = aZ
		goto aP
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = dK
aP:
	if a1 != 0 {
		b = -1
		goto a
	}
	dL = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dL)
	goto b
an:
	dz = m.G0
	z = dz - 16
	m.G0 = z
	ad = Fn1789(m, l2, z+12)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dA == 0 {
		goto aQ
	}
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, dB, 16876685)
	a = m.M
aQ:
	m.G0 = z + 16
	if ad != -1 {
		goto aR
	}
	aO = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*int32)(unsafe.Add(a, uint32(dC+88)))
	if aP == aO {
		aQ = aO
		goto aS
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = dD
aS:
	if aQ != 0 {
		b = -1
		goto a
	}
	dE = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dE)
aT:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	j = Fn3310(m, 16848089)
	a = m.M
	if j != 0 {
		goto aU
	}
	aY = -1
aV:
	if 0 <= aY {
		goto b
	}
	b = -1
	goto a
am:
	ds = m.G0
	w = ds - 16
	m.G0 = w
	ab = Fn1789(m, l2, w+12)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dt == 0 {
		goto aW
	}
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, du, 16876685)
	a = m.M
aW:
	m.G0 = w + 16
	if ab != -1 {
		goto aX
	}
	aD = 0
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if aE == aD {
		aF = aD
		goto aY
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = dw
aY:
	if aF != 0 {
		b = -1
		goto a
	}
	dx = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dx)
	goto b
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if dp != 19571784 {
		dq = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, dq, 16868251)
		a = m.M
		b = -1
		goto a
	}
	if l2 != 19571608 {
		goto S
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dr)
	goto b
aX:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ab)
	if 4294967039 < uint32(ab+-128) {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	i = Fn3310(m, 16848048)
	a = m.M
	if i != 0 {
		goto aZ
	}
	aN = -1
a0:
	if 0 <= aN {
		goto b
	}
	b = -1
	goto a
aZ:
	ac = 0
	dy = *(*int32)(unsafe.Add(a, _consts[13]))
	if aG != 0 {
		goto a1
	}
	aH = dy
a2:
	aI = 0
	x = Fn3700(m, i, aH, 1, aI, aI)
	a = m.M
	if x != 0 {
		goto a3
	}
	y = -1
e:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto A
	}
	Fn2323(m, i)
	a = m.M
A:
	aN = y
	goto a0
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		y = ac
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		y = ac
		goto e
	}
	Fn2323(m, x)
	a = m.M
	y = ac
	goto e
a1:
	aH = aG
	goto a2
aR:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	if uint32(ad) < 256 {
		goto b
	}
	goto aT
aU:
	ae = 0
	dF = *(*int32)(unsafe.Add(a, _consts[13]))
	if aR != 0 {
		goto a4
	}
	aS = dF
a5:
	aT = 0
	A = Fn3700(m, j, aS, 1, aT, aT)
	a = m.M
	if A != 0 {
		goto a6
	}
	B = -1
f:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto B
	}
	Fn2323(m, j)
	a = m.M
B:
	aY = B
	goto aV
a6:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		B = ae
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		B = ae
		goto f
	}
	Fn2323(m, A)
	a = m.M
	B = ae
	goto f
a4:
	aS = aR
	goto a5
aO:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(af)
	if 4294901759 < uint32(af+-32768) {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[13]))
	k = Fn3310(m, 16786186)
	a = m.M
	if k != 0 {
		goto a7
	}
	a9 = -1
a8:
	if 0 <= a9 {
		goto b
	}
	b = -1
	goto a
a7:
	ag = 0
	dM = *(*int32)(unsafe.Add(a, _consts[13]))
	if a2 != 0 {
		goto a9
	}
	a3 = dM
ba:
	a4 = 0
	D = Fn3700(m, k, a3, 1, a4, a4)
	a = m.M
	if D != 0 {
		goto bb
	}
	E = -1
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto C
	}
	Fn2323(m, k)
	a = m.M
C:
	a9 = E
	goto a8
bb:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		E = ag
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		E = ag
		goto g
	}
	Fn2323(m, D)
	a = m.M
	E = ag
	goto g
a9:
	a3 = a2
	goto ba
aI:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ah)
	if uint32(ah) < 65536 {
		goto b
	}
	goto aK
aL:
	ai = 0
	dT = *(*int32)(unsafe.Add(a, _consts[13]))
	if bd != 0 {
		goto bc
	}
	be = dT
bd:
	bf = 0
	G = Fn3700(m, l, be, 1, bf, bf)
	a = m.M
	if G != 0 {
		goto be
	}
	H = -1
h:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto D
	}
	Fn2323(m, l)
	a = m.M
D:
	bk = H
	goto aM
be:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		H = ai
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		H = ai
		goto h
	}
	Fn2323(m, G)
	a = m.M
	H = ai
	goto h
bc:
	be = bd
	goto bd
aD:
	dZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dZ&3 != 2 {
		goto bf
	}
	d0 = m.G0
	J = d0 - 16
	m.G0 = J
	bp = Fn1789(m, d, J+12)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if d1 == 0 {
		goto bg
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, d2, 16876685)
	a = m.M
bg:
	m.G0 = J + 16
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto E
	}
	Fn2323(m, d)
	a = m.M
E:
	aj = -1
	if bp != aj {
		goto bh
	}
	bs = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = *(*int32)(unsafe.Add(a, uint32(d3+88)))
	if bt == bs {
		bu = bs
		goto bi
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = d4
bi:
	if bu != 0 {
		b = aj
		goto a
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	n = Fn3310(m, 16922379)
	a = m.M
	if n != 0 {
		goto bj
	}
	bC = -1
bk:
	if -1 < bC {
		goto b
	}
	b = aj
	goto a
bf:
	if d != 0 {
		goto bl
	}
	Fn4503(m, 16937622, 763)
	a = m.M
i:
	ao = -1
F:
	ap = ao
bm:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto G
	}
	Fn2323(m, d)
	a = m.M
G:
	bK = -1
	if ap != bK {
		goto bn
	}
	bL = 0
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*int32)(unsafe.Add(a, uint32(ed+88)))
	if bM == bL {
		bN = bL
		goto bo
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	bN = ee
bo:
	if bN != 0 {
		b = bK
		goto a
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	goto b
bj:
	ak = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[13]))
	if bv != 0 {
		goto bp
	}
	bw = d5
bq:
	bx = 0
	K = Fn3700(m, n, bw, 1, bx, bx)
	a = m.M
	if K != 0 {
		goto br
	}
	L = -1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto H
	}
	Fn2323(m, n)
	a = m.M
H:
	bC = L
	goto bk
br:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		L = ak
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		L = ak
		goto j
	}
	Fn2323(m, K)
	a = m.M
	L = ak
	goto j
bp:
	bw = bv
	goto bq
bl:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+87))))
	if d7&1 == 0 {
		d8 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, d8, 16928100)
		a = m.M
		goto i
	}
	bD = 8
	o = *(*int32)(unsafe.Add(a, uint32(d+bD)))
	if !(uint32(bD) < uint32(o&-5)) {
		d9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ap = d9 * (1 - o&3)
		goto bm
	}
	if o&3 == 2 {
		ea = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ea, 16788142)
		a = m.M
		goto i
	}
	al = int32(uint32(o) >> 3)
	bE = *(*int32)(unsafe.Add(a, uint32(d+al<<2+8)))
	if uint32(o) < 16 {
		ao = bE
		goto F
	}
	am = al<<2 + d + 4
	bF = al + -1
	an = bE
bs:
	if 3 < uint32(an) {
		goto bt
	}
	eb = *(*int32)(unsafe.Add(a, uint32(am)))
	bG = eb | an<<30
	bH = bF + -1
	if 0 < bH {
		am = am + -4
		bF = bH
		an = bG
		goto bs
	}
	ao = bG
	goto F
bt:
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ec, 16876634)
	a = m.M
	goto i
az:
	ek = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ek&3 != 2 {
		goto bu
	}
	el = m.G0
	O = el - 16
	m.G0 = O
	bS = Fn1789(m, e, O+12)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if em == 0 {
		goto bv
	}
	en = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, en, 16876685)
	a = m.M
bv:
	m.G0 = O + 16
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto I
	}
	Fn2323(m, e)
	a = m.M
I:
	aq = -1
	if bS != aq {
		goto bw
	}
	bV = 0
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(eo+88)))
	if bW == bV {
		bX = bV
		goto bx
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	bX = ep
bx:
	if bX != 0 {
		b = aq
		goto a
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	bY = *(*int32)(unsafe.Add(a, _consts[13]))
	p = Fn3310(m, 16922379)
	a = m.M
	if p != 0 {
		goto by
	}
	b5 = -1
bz:
	if -1 < b5 {
		goto b
	}
	b = aq
	goto a
bu:
	if e != 0 {
		goto bA
	}
	Fn4503(m, 16937622, 763)
	a = m.M
k:
	av = -1
J:
	aw = av
bB:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto K
	}
	Fn2323(m, e)
	a = m.M
K:
	cd = -1
	if aw != cd {
		goto bC
	}
	ce = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*int32)(unsafe.Add(a, uint32(ey+88)))
	if cf == ce {
		cg = ce
		goto bD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	cg = ez
bD:
	if cg != 0 {
		b = cd
		goto a
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto b
by:
	ar = 0
	eq = *(*int32)(unsafe.Add(a, _consts[13]))
	if bY != 0 {
		goto bE
	}
	bZ = eq
bF:
	b0 = 0
	P = Fn3700(m, p, bZ, 1, b0, b0)
	a = m.M
	if P != 0 {
		goto bG
	}
	Q = -1
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto L
	}
	Fn2323(m, p)
	a = m.M
L:
	b5 = Q
	goto bz
bG:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		Q = ar
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		Q = ar
		goto l
	}
	Fn2323(m, P)
	a = m.M
	Q = ar
	goto l
bE:
	bZ = bY
	goto bF
bA:
	er = *(*int32)(unsafe.Add(a, uint32(e+4)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if es&1 == 0 {
		et = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, et, 16928100)
		a = m.M
		goto k
	}
	b6 = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+b6)))
	if !(uint32(b6) < uint32(q&-5)) {
		eu = *(*int32)(unsafe.Add(a, uint32(e+12)))
		aw = eu * (1 - q&3)
		goto bB
	}
	if q&3 == 2 {
		ev = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ev, 16788142)
		a = m.M
		goto k
	}
	as = int32(uint32(q) >> 3)
	b7 = *(*int32)(unsafe.Add(a, uint32(e+as<<2+8)))
	if uint32(q) < 16 {
		av = b7
		goto J
	}
	at = as<<2 + e + 4
	b8 = as + -1
	au = b7
bH:
	if 3 < uint32(au) {
		goto bI
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	b9 = ew | au<<30
	ca = b8 + -1
	if 0 < ca {
		at = at + -4
		b8 = ca
		au = b9
		goto bH
	}
	av = b9
	goto J
bI:
	ex = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ex, 16876634)
	a = m.M
	goto k
av:
	eA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA+87))))
	if eB&1 == 0 {
		eC = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, eC, 16928100)
		a = m.M
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if !(15 < uint32(R)) {
		eD = *(*int32)(unsafe.Add(a, uint32(l2+12)))
		T = eD * (1 - R&3)
		goto z
	}
	ch = 3
	ci = int32(uint32(R) >> (uint(ch) % 32))
	cj = R & ch
	ck = ci<<2 + l2
	eE = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	ax = eE
	ay = ck + 4
	cl = ci + -1
bJ:
	if 3 < uint32(ax) {
		goto m
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ay)))
	S = eF | ax<<30
	cm = cl + -1
	if 0 < cm {
		ax = S
		ay = ay + -4
		cl = cm
		goto bJ
	}
	if S < 0 {
		goto bK
	}
	T = S * (1 - cj)
	goto z
m:
	eG = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, eG, 16800745)
	a = m.M
	goto y
bK:
	if uint32(cj) < 2 {
		goto m
	}
	cn = -2147483648
	if S == cn {
		co = cn
		goto aw
	}
	goto m
x:
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_demote_f64(dd)
	goto b
w:
	*(*float64)(unsafe.Add(a, uint32(c))) = de
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if r != 0 {
		goto c
	}
	if aa != 16 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[12]))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn4467(m, eN, eO)
	a = m.M
	b = -1
	goto a
v:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[8]))
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn3310(m, 16861263)
	a = m.M
	if s == eR {
		goto n
	}
	Fn4458(m, eT, eS, s)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto n
	}
	Fn2323(m, s)
	a = m.M
n:
	b = -1
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	goto b
ac:
	eW = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+84)))
	cC = eX & 16777216
	if cC != 0 {
		g = l2
		goto M
	}
	cD = Fn509(m, l2)
	a = m.M
	if cD != 0 {
		g = cD
		goto M
	}
	Y = -1
	goto t
M:
	cE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(cE) {
		goto bL
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_s(eY * (1 - cE&3))
	cG = 0
bM:
	if cC != 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	fl = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if cG != 0 {
		goto bN
	}
	df = fl
bO:
	Y = df
	goto t
bL:
	cF = 8
	az = 1
	eZ = Fn1805(m, g, t+cF, cF, az, az, az)
	a = m.M
	cG = int32(uint32(eZ) >> 31)
	goto bM
bN:
	df = -1
	goto bO
V:
	e9 = m.G0
	X = e9 - 16
	m.G0 = X
	if f != 0 {
		goto bP
	}
	Fn4503(m, 16937622, 1635)
	a = m.M
	v = -1
p:
	m.G0 = X + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto N
	}
	Fn2323(m, f)
	a = m.M
N:
	if v != -1 {
		goto bQ
	}
	c8 = 0
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = *(*int32)(unsafe.Add(a, uint32(ff+88)))
	if c9 == c8 {
		da = c8
		goto bR
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = fg
bR:
	if da != 0 {
		b = cM
		goto a
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	goto b
Z:
	aB = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[13]))
	if cT != 0 {
		goto bS
	}
	cU = e8
bT:
	cV = 0
	V = Fn3700(m, u, cU, 1, cV, cV)
	a = m.M
	if V != 0 {
		goto bU
	}
	W = -1
q:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto O
	}
	Fn2323(m, u)
	a = m.M
O:
	c0 = W
	goto aa
bU:
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		W = aB
		goto q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		W = aB
		goto q
	}
	Fn2323(m, V)
	a = m.M
	W = aB
	goto q
bS:
	cU = cT
	goto bT
bP:
	fa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+87))))
	if fb&1 == 0 {
		fc = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, fc, 16928100)
		a = m.M
		v = -1
		goto p
	}
	c1 = 8
	c2 = *(*int32)(unsafe.Add(a, uint32(f+c1)))
	if !(uint32(c1) < uint32(c2&-5)) {
		fd = *(*int32)(unsafe.Add(a, uint32(f+12)))
		v = base.I64_extend_i32_u(fd * (1 - c2&3))
		goto p
	}
	c3 = 8
	c4 = 1
	c5 = 0
	fe = Fn1805(m, f, X+c3, c3, c4, c5, c4)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if fe < c5 {
		goto bV
	}
	dg = fm
bW:
	v = dg
	goto p
bV:
	dg = -1
	goto bW
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bV, l, bW, bX, g, c, bY, bZ, b0, az, aA, b1, b2, b3, Z, b4 int32
	var aB, aC, n, aD, aE, aF, o, aG, aH, aI, p, aJ, aK, aL, q, aM int32
	var aN, aO, r, aP, aQ, aR, s, aS, aT, aU, t, aV, aW, aX, aY, b5 int32
	var b6, aZ, b7, aa, a0, a1, a2, a3, b8, b9, ca, a4, a5, k, a6, a7 int32
	var cb, cc, cd, ce, u, h, v, a8, a9, ab, ba, bb, bc, bd, i, be int32
	var bf, j, d, bg, bh, bi, bj, w, bk, x, ac, bl, cf, cg, ch, bm int32
	var b, ci, bn, cj, e, bo, bp, bq, ck, cl, ad, y, ae, af, ag, z int32
	var br, A, B, C, bs, bt, bu, ah, D, ai, aj, ak, E, bv, F, G int32
	var H, bw, bx, by, al, I, am, an, ao, J, bz, K, L, N, bA, bB int32
	var bC, cm, cn, co, ap, O, aq, ar, as, P, bD, Q, R, bE, S, bF int32
	var bG, bH, cp, cq, cr, at, T, au, av, aw, U, bI, V, W, X, bJ int32
	var bK, bL, cs, ct, cu, cv, cw, cx, bM, Y, bN, bO, bP, cy, cz, cA int32
	var ax, cB, cC, bQ, bR, ay, bS, bT, bU, f int32
	_, _ = cl, cC
	bV = m.G0
	l = bV - 16
	m.G0 = l
	if uint32(l2+-1) < 2 {
		goto w
	}
	bW = Fn4626(m, 16802613, l2, 1, 2)
	a = m.M
	if bW != 0 {
		goto w
	}
	f = 0
a:
	m.G0 = l + 16
	return f
w:
	if l2 < 2 {
		g = 19619644
		goto A
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = bX
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		bY = 0
		bZ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, bZ, 16929156)
		a = m.M
		f = bY
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = 60
	aA = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA+az)))
	if b0 != b1 {
		b2 = 0
		b3 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, b3, 16805952)
		a = m.M
		f = b2
		goto a
	}
	Z = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = Fn2348(m, b4, 16921600)
	a = m.M
	if aB == Z {
		f = Z
		goto a
	}
	aC = c + 48
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if n == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	aF = c + 52
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
f:
	aI = c + 56
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	aL = c + 60
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
h:
	aO = c + 64
	r = *(*int32)(unsafe.Add(a, uint32(aO)))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto i
	}
	Fn2323(m, r)
	a = m.M
i:
	aR = c + 68
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto j
	}
	Fn2323(m, s)
	a = m.M
j:
	aU = c + 72
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto k
	}
	Fn2323(m, t)
	a = m.M
k:
	if g != 19619644 {
		goto B
	}
	aX = 16921673
	aY = Fn9540(m, aX)
	a = m.M
	if -1 < aY {
		goto C
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, b6, 16876201)
	a = m.M
	aa = b5
D:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = aa
	if aa != 0 {
		goto E
	}
	a0 = 0
F:
	f = a0
	goto a
B:
	if g != 0 {
		goto G
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if a3 == a1 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if b8 != 0 {
		j = a1
		goto c
	}
H:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, a2, ca, 16896653)
	a = m.M
	d = b9
l:
	if d == 0 {
		f = Z
		goto a
	}
	bg = 0
	bh = c + 52
	bi = c + 56
	bj = c + 60
	w = aA + 72
	bk = c + 68
	x = bg
	ac = bg
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+87))))
	if cg&2 != 0 {
		goto J
	}
	if x < bl {
		bm = d + 16
		goto x
	}
K:
	ay = 19619644
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		f = ay
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		f = ay
		goto a
	}
	bU = ay
L:
	Fn2323(m, d)
	a = m.M
	f = bU
	goto a
C:
	aZ = 0
	b7 = Fn3308(m, aX, aY, 1, aZ, aZ)
	a = m.M
	aa = b7
	goto D
E:
	a0 = 19619644
	goto F
c:
	d = j
	goto l
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a4 == 19608672 {
		goto M
	}
	if a4 != 19637168 {
		goto N
	}
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a5 + 1
	d = g
	goto l
N:
	k = Fn591(m, g)
	a = m.M
	if k != 0 {
		goto O
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = Fn4473(m, a7, cb)
	a = m.M
	if cc == a6 {
		j = a6
		goto c
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, a7, ce, 16912484)
	a = m.M
	d = cd
	goto l
O:
	u = 0
	h = Fn1692(m, u)
	a = m.M
	if h == u {
		i = u
		goto d
	}
	v = Fn1709(m, h, k)
	a = m.M
	if v != 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		i = u
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ab = 0
	if a9 == ab {
		bc = ab
		bd = h
		goto y
	}
	i = ab
d:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		j = i
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		j = i
		goto c
	}
	Fn2323(m, k)
	a = m.M
	j = i
	goto c
y:
	Fn2323(m, bd)
	a = m.M
	i = bc
	goto d
P:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(ba <= 1073741823) {
		i = h
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		i = h
		goto d
	}
	bc = h
	bd = v
	goto y
Q:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	ax = 0
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = Fn4454(m, cB, 17026531, l)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		f = ax
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		f = ax
		goto a
	}
	bU = ax
	goto L
x:
	b = *(*int32)(unsafe.Add(a, uint32(bm+ac)))
	ci = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(ci+84)))
	if bn&268435456 == 0 {
		goto R
	}
	cj = Fn3380(m, b, 0)
	a = m.M
	e = cj
S:
	if e != 0 {
		goto T
	}
U:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto z
	}
	Fn2323(m, d)
	a = m.M
z:
	bq = 0
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	cl = Fn4454(m, ck, 16912084, bq)
	a = m.M
	f = bq
	goto a
J:
	if bl <= x {
		goto K
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bm = ch
	goto x
T:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y == 0 {
		A = ad
		B = y
		goto m
	}
	if y != ad&255 {
		A = ad
		B = y
		goto m
	}
	ae = e + 1
	af = 16786709
V:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if z == 0 {
		A = ag
		B = z
		goto m
	}
	br = 1
	if z == ag&255 {
		ae = ae + br
		af = af + br
		goto V
	}
	A = ag
	B = z
m:
	if B-A&255 != 0 {
		goto W
	}
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bs {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bs + 1
X:
	*(*int32)(unsafe.Add(a, uint32(bh))) = b
	if C == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto b
	}
	Fn2323(m, C)
	a = m.M
b:
	x = x + 1
	ac = ac + 4
	goto I
R:
	if bn&134217728 == 0 {
		goto U
	}
	e = b + 16
	goto S
n:
	goto Q
W:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == 0 {
		F = ah
		G = D
		goto o
	}
	if D != ah&255 {
		F = ah
		G = D
		goto o
	}
	ai = e + 1
	aj = 16921674
Y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if E == 0 {
		F = ak
		G = E
		goto o
	}
	bv = 1
	if E == ak&255 {
		ai = ai + bv
		aj = aj + bv
		goto Y
	}
	F = ak
	G = E
o:
	if G-F&255 != 0 {
		goto Z
	}
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(bi))) = b
	if H == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto b
	}
	Fn2323(m, H)
	a = m.M
	goto b
Z:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I == 0 {
		K = al
		L = I
		goto p
	}
	if I != al&255 {
		K = al
		L = I
		goto p
	}
	am = e + 1
	an = 16811370
ab:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if J == 0 {
		K = ao
		L = J
		goto p
	}
	bz = 1
	if J == ao&255 {
		am = am + bz
		an = an + bz
		goto ab
	}
	K = ao
	L = J
p:
	if L-K&255 != 0 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(bj))) = b
	if N == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto q
	}
	Fn2323(m, N)
	a = m.M
q:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+64)))
	m.T0[co].(func(*base.Module, int32, int32, int32))(m, cm, 2981, 2982)
	a = m.M
	goto b
ac:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if O == 0 {
		Q = ap
		R = O
		goto r
	}
	if O != ap&255 {
		Q = ap
		R = O
		goto r
	}
	aq = e + 1
	ar = 16811379
ae:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if P == 0 {
		Q = as
		R = P
		goto r
	}
	bD = 1
	if P == as&255 {
		aq = aq + bD
		ar = ar + bD
		goto ae
	}
	Q = as
	R = P
r:
	if R-Q&255 != 0 {
		goto af
	}
	bE = c + 64
	S = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(bE))) = b
	if S == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto s
	}
	Fn2323(m, S)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+64)))
	m.T0[cr].(func(*base.Module, int32, int32, int32))(m, cp, 2981, 2982)
	a = m.M
	goto b
af:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if T == 0 {
		V = at
		W = T
		goto t
	}
	if T != at&255 {
		V = at
		W = T
		goto t
	}
	au = e + 1
	av = 16790216
ah:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if U == 0 {
		V = aw
		W = U
		goto t
	}
	bI = 1
	if U == aw&255 {
		au = au + bI
		av = av + bI
		goto ah
	}
	V = aw
	W = U
t:
	if W-V&255 != 0 {
		goto ai
	}
	X = *(*int32)(unsafe.Add(a, uint32(bk)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(bk))) = b
	if X == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto u
	}
	Fn2323(m, X)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+52)))
	m.T0[cu].(func(*base.Module, int32, int32))(m, cs, 2987)
	a = m.M
	goto b
ai:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cv != 112 {
		goto n
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cw != 105 {
		goto n
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cx != 0 {
		goto n
	}
	bM = c + 72
	Y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(bM))) = b
	if Y == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	if bP != 0 {
		goto v
	}
	Fn2323(m, Y)
	a = m.M
v:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+68)))
	m.T0[cA].(func(*base.Module, int32, int32))(m, cy, 2988)
	a = m.M
	goto b
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, E, e, h, f, g, F, bG, bH, aM, bI, bJ, n, Z, bK, bL int32
	var aa, aN, bM, aO, bN, bO, W, aP, aQ, j, aR, aS, bP, bQ, aT, bR int32
	var aU, G, aV, H, ab, aW, aX, bS, bT, aY, bU, aZ, bV, X, a0, bW int32
	var bX, bY, bZ, b0, Y, a1, o, I, a2, b1, b2, ac, ad, a3, a4, b3 int32
	var b4, b5, b6, a5, J, b7, b8, a6, b9, ca, p, ae, cb, cc, af, a7 int32
	var ag, c, cd, ce, a8, cf, cg, q, ah, ch, ci, ai, a9, cj, ck, ba int32
	var cl, cm, r, aj, cn, co, ak, bb, K, cp, cq, bc, cr, cs, s, al int32
	var ct, cu, am, bd, L, cv, cw, be, cx, cy, t, an, cz, cA, ao, bf int32
	var N, cB, cC, bg, cD, cE, u, ap, cF, cG, aq, bh, O, cH, cI, bi int32
	var cJ, cK, v, ar, cL, cM, as, bj, w, cN, cO, bk, cP, cQ, x, at int32
	var cR, cS, au, bl, cT, P, cU, cV, bm, cW, cX, y, av, cY, cZ, aw int32
	var bn, c0, c1, c2, c3, c4, c5, c6, c7, c8, bo, c9, da, db, Q, dc int32
	var dd, bp, de, df, z, ax, dg, dh, ay, bq, di, br, az, dj, dk, bs int32
	var dl, dm, A, aA, dn, do, aB, bt, dp, dq, bu, dr, ds, bv, aC, aD int32
	var R, bw, dt, du, d, dv, dw, dx, bx, dy, dz, B, aE, dA, dB, aF int32
	var by, dC, dD, bz, dE, dF, C, aG, dG, dH, aH, bA, S, aI, aJ, dI int32
	var dJ, bB, dK, dL, D, bC, T, bD, dM, dN, dO, U, V, aK, dP, dQ int32
	var aL, dR, bE, i, k, bF, b int32
	if !(1 <= l3) {
		return 0
	}
	l = l0 + 4
	E = l4 + 20
	e = l3
	h = 0
S:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F&2 == 0 {
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bG) < uint32(g) {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bH-aM {
		n = aM
		goto i
	}
U:
	bI = Fn3247(m, l4, 1, g)
	a = m.M
	if 0 <= bI {
		goto V
	}
	aN = -1
W:
	if 0 <= aN {
		goto X
	}
	return -4
a:
	return b
Y:
	b = 1
	goto a
b:
	bF = 0
	if bF < i {
		e = i
		h = k
		goto S
	}
	b = bF
	goto a
T:
	switch g + -10 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	case 5:
		goto ab
	case 17:
		goto ac
	}
	if uint32(g) < 32 {
		goto e
	}
	br = 1
	if base.I32_extend8_s(g) < 0 {
		b = br
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F&1))))
	if az != 66 {
		goto ad
	}
e:
	dj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dj) < uint32(g) {
		goto ae
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dk-bs {
		A = bs
		goto j
	}
ae:
	dl = Fn3247(m, l4, 1, g)
	a = m.M
	if 0 <= dl {
		goto af
	}
	bt = -1
ag:
	if 0 <= bt {
		goto ah
	}
	return -4
X:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bM + 1
	aO = e + -1
	if 26 < uint32((g+-64)&255) {
		i = aO
		k = h
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bO = bN & 253
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bO)
	i = aO
	k = h
	goto b
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bK + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Z+n<<2))) = g
	aa = n
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aa + 1
	aN = 0
	goto W
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bJ
	goto i
aj:
	*(*uint16)(unsafe.Add(a, uint32(Z+n<<1))) = uint16(g)
	aa = n
	goto k
ai:
	*(*uint8)(unsafe.Add(a, uint32(Z+n))) = uint8(g)
	bL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aa = bL
	goto k
ad:
	if h == 0 {
		goto ak
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dq == az {
		R = h
		goto al
	}
ak:
	bu = 4
	dr = *(*int32)(unsafe.Add(a, uint32(l1+bu)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bu)))
	bv = ds + -16
am:
	aC = bv + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == az {
		goto an
	}
	if aD != 0 {
		bv = aC
		goto am
	}
an:
	if aD == 0 {
		b = br
		goto a
	}
	R = aC
al:
	bw = R + 2
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if uint32(dt) <= uint32(e) {
		goto ao
	}
	return -2
Z:
	db = F & 252
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(db)
	Q = 10
	dc = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dc) < uint32(Q) {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dd-bp {
		z = bp
		goto l
	}
ap:
	de = Fn3247(m, l4, 1, Q)
	a = m.M
	if 0 <= de {
		goto aq
	}
	bq = -1
ar:
	if 0 <= bq {
		goto as
	}
	return -4
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if c8&1 != 0 {
		goto e
	}
	bo = 1
	c9 = F | bo
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + bo
	i = e + -1
	k = h
	goto b
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if c4&1 != 0 {
		goto e
	}
	c5 = F & 252
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
	i = e + -1
	k = h
	goto b
ac:
	if e == 1 {
		return -2
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aP = W + -36
	aQ = aP & 255
	if 10 < uint32(aQ) {
		goto m
	}
	if int32(base.Ui32(int32(1077))>>(uint(aQ)%32))&1 == 0 {
		goto m
	}
	j = 1
at:
	if j < e {
		goto au
	}
	return -2
m:
	if W != 78 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5&2 == 0 {
		goto n
	}
	if uint32(e) < 3 {
		b = -2
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	switch b6 + -65 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
		b = -3
		goto a
	case 5:
		goto ax
	}
ay:
	H = j + 1
	switch H {
	case 0:
		goto Y
	default:
		b = H
		goto a
	case 3:
		goto az
	case 4:
		goto aA
	case 6:
		goto aB
	}
au:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if uint32((aR+-64)&255) < 27 {
		goto ay
	}
	aS = 4
	bP = *(*int32)(unsafe.Add(a, uint32(l1+aS)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if bQ&aS != 0 {
		goto aC
	}
	G = j
f:
	aV = 1
	if G < 15 {
		j = G + aV
		goto at
	}
	b = aV
	goto a
aC:
	aT = j + 1
	if !(aT < e) {
		G = j
		goto f
	}
	if aR&255 != 38 {
		G = j
		goto f
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aT))))
	if bR == 64 {
		goto aD
	}
	aU = j
aE:
	G = aU
	goto f
aD:
	aU = j + 2
	goto aE
o:
	*(*uint8)(unsafe.Add(a, uint32(l0+a4))) = uint8(a3)
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3 + H
	i = e - H
	k = h
	goto b
d:
	a2 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+a2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+a2)))
	ac = b2
aF:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == 0 {
		goto aG
	}
	if ad != o&255 {
		ac = ac + 16
		goto aF
	}
aG:
	if ad == 0 {
		b = H
		goto a
	}
	a3 = o
	a4 = I
	goto o
g:
	a1 = 66
	if ab&255 == a1 {
		a3 = a1
		a4 = Y
		goto o
	}
	o = ab
	I = Y
	goto d
aH:
	Y = 1
	goto g
aB:
	X = 6
	a0 = 4
	bW = *(*int32)(unsafe.Add(a, uint32(l1+a0)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bX&a0 == 0 {
		b = X
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if bY != 27 {
		b = X
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if bZ != 36 {
		b = X
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if b0 != 66 {
		b = X
		goto a
	}
	o = 194
	I = 0
	goto d
aA:
	aY = 4
	if W != 36 {
		b = aY
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	aZ = bU | -128
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	switch bV + -40 {
	case 0:
		o = aZ
		I = 0
		goto d
	case 1:
		goto aI
	default:
		b = aY
		goto a
	}
az:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	switch aP {
	case 0:
		goto aJ
	default:
	case 4:
		Y = 0
		goto g
	case 5:
		goto aH
	}
	aW = 3
	if W != 46 {
		b = aW
		goto a
	}
	aX = 2
	bS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT&aX != 0 {
		Y = aX
		goto g
	}
	b = aW
	goto a
aJ:
	o = ab | -128
	I = 0
	goto d
aI:
	o = aZ
	I = 1
	goto d
n:
	P = 27
	cU = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cU) < uint32(P) {
		goto aK
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cV-bm {
		y = bm
		goto p
	}
aK:
	cW = Fn3247(m, l4, 1, P)
	a = m.M
	if 0 <= cW {
		goto aL
	}
	bn = -1
aM:
	if 0 <= bn {
		goto aN
	}
	return -4
c:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cT + 3
	i = e + -3
	k = h
	goto b
aw:
	w = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if 0 <= w {
		goto aO
	}
	return 3
ax:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	c = (ag ^ -128) & 255
	if 159 < uint32(c) {
		goto aP
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cd) < uint32(c) {
		goto aQ
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ce-a8 {
		q = a8
		goto q
	}
aQ:
	cf = Fn3247(m, l4, 1, c)
	a = m.M
	if 0 <= cf {
		goto aR
	}
	a9 = -1
aS:
	if 0 <= a9 {
		goto c
	}
	return -4
av:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if !(0 <= a5) {
		return 3
	}
	J = (a5 | 128) & 255
	b7 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(b7) < uint32(J) {
		goto aT
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < b8-a6 {
		p = a6
		goto r
	}
aT:
	b9 = Fn3247(m, l4, 1, J)
	a = m.M
	if 0 <= b9 {
		goto aU
	}
	a7 = -1
aV:
	if 0 <= a7 {
		goto c
	}
	return -4
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cb + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ae+p<<2))) = J
	af = p
s:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = af + 1
	a7 = 0
	goto aV
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = ca
	goto r
aX:
	*(*uint16)(unsafe.Add(a, uint32(ae+p<<1))) = uint16(J)
	af = p
	goto s
aW:
	*(*uint8)(unsafe.Add(a, uint32(ae+p))) = uint8(J)
	cc = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	af = cc
	goto s
aP:
	if 191 < uint32(c) {
		goto t
	}
	if int32(1)<<(uint(c+-160)%32)&680475593 == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cj) < uint32(c) {
		goto aY
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ck-ba {
		r = ba
		goto u
	}
aY:
	cl = Fn3247(m, l4, 1, c)
	a = m.M
	if 0 <= cl {
		goto aZ
	}
	bb = -1
a0:
	if 0 <= bb {
		goto c
	}
	return -4
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ch + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah+q<<2))) = c
	ai = q
v:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ai + 1
	a9 = 0
	goto aS
aR:
	cg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	q = cg
	goto q
a2:
	*(*uint16)(unsafe.Add(a, uint32(ah+q<<1))) = uint16(c)
	ai = q
	goto v
a1:
	*(*uint8)(unsafe.Add(a, uint32(ah+q))) = uint8(c)
	ci = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ai = ci
	goto v
t:
	if ag == 127 {
		goto h
	}
	if uint32(c) < 180 {
		goto h
	}
	if 211 < uint32(c) {
		goto a3
	}
	if int32(1)<<(uint(c+-180)%32)&-1073742473 == 0 {
		goto h
	}
a3:
	K = c + 720
	cp = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cp) < uint32(K) {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cq-bc {
		s = bc
		goto w
	}
a4:
	cr = Fn3247(m, l4, 1, K)
	a = m.M
	if 0 <= cr {
		goto a5
	}
	bd = -1
a6:
	if 0 <= bd {
		goto c
	}
	return -4
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cn + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aj+r<<2))) = c
	ak = r
x:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ak + 1
	bb = 0
	goto a0
aZ:
	cm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	r = cm
	goto u
a8:
	*(*uint16)(unsafe.Add(a, uint32(aj+r<<1))) = uint16(c)
	ak = r
	goto x
a7:
	*(*uint8)(unsafe.Add(a, uint32(aj+r))) = uint8(c)
	co = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ak = co
	goto x
h:
	switch ag + -33 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
		b = 3
		goto a
	case 14:
		goto bb
	}
w:
	al = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ct + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(al+s<<2))) = K
	am = s
y:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = am + 1
	bd = 0
	goto a6
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = cs
	goto w
bd:
	*(*uint16)(unsafe.Add(a, uint32(al+s<<1))) = uint16(K)
	am = s
	goto y
bc:
	*(*uint8)(unsafe.Add(a, uint32(al+s))) = uint8(K)
	cu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	am = cu
	goto y
bb:
	O = 8213
	cH = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cH) < uint32(O) {
		goto be
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cI-bi {
		v = bi
		goto z
	}
be:
	cJ = Fn3247(m, l4, 1, O)
	a = m.M
	if 0 <= cJ {
		goto bf
	}
	bj = -1
bg:
	if 0 <= bj {
		goto c
	}
	return -4
ba:
	N = 8217
	cB = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cB) < uint32(N) {
		goto bh
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cC-bg {
		u = bg
		goto A
	}
bh:
	cD = Fn3247(m, l4, 1, N)
	a = m.M
	if 0 <= cD {
		goto bi
	}
	bh = -1
bj:
	if 0 <= bh {
		goto c
	}
	return -4
a9:
	L = 8216
	cv = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cv) < uint32(L) {
		goto bk
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	be = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cw-be {
		t = be
		goto B
	}
bk:
	cx = Fn3247(m, l4, 1, L)
	a = m.M
	if 0 <= cx {
		goto bl
	}
	bf = -1
bm:
	if 0 <= bf {
		goto c
	}
	return -4
B:
	an = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cz + -1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(an+t<<2))) = L
	ao = t
C:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ao + 1
	bf = 0
	goto bm
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = cy
	goto B
bo:
	*(*uint16)(unsafe.Add(a, uint32(an+t<<1))) = uint16(L)
	ao = t
	goto C
bn:
	*(*uint8)(unsafe.Add(a, uint32(an+t))) = uint8(L)
	cA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ao = cA
	goto C
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cF + -1 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ap+u<<2))) = N
	aq = u
D:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aq + 1
	bh = 0
	goto bj
bi:
	cE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = cE
	goto A
bq:
	*(*uint16)(unsafe.Add(a, uint32(ap+u<<1))) = uint16(N)
	aq = u
	goto D
bp:
	*(*uint8)(unsafe.Add(a, uint32(ap+u))) = uint8(N)
	cG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aq = cG
	goto D
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cL + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ar+v<<2))) = O
	as = v
E:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = as + 1
	bj = 0
	goto bg
bf:
	cK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	v = cK
	goto z
bs:
	*(*uint16)(unsafe.Add(a, uint32(ar+v<<1))) = uint16(O)
	as = v
	goto E
br:
	*(*uint8)(unsafe.Add(a, uint32(ar+v))) = uint8(O)
	cM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	as = cM
	goto E
aO:
	cN = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cN) < uint32(w) {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cO-bk {
		x = bk
		goto F
	}
bt:
	cP = Fn3247(m, l4, 1, w)
	a = m.M
	if 0 <= cP {
		goto bu
	}
	bl = -1
bv:
	if 0 <= bl {
		goto c
	}
	return -4
F:
	at = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cR + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(at+x<<2))) = w
	au = x
G:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = au + 1
	bl = 0
	goto bv
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = cQ
	goto F
bx:
	*(*uint16)(unsafe.Add(a, uint32(at+x<<1))) = uint16(w)
	au = x
	goto G
bw:
	*(*uint8)(unsafe.Add(a, uint32(at+x))) = uint8(w)
	cS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	au = cS
	goto G
aN:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c1 = c0 | 2
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c2 + 1
	i = e + -1
	k = h
	goto b
p:
	av = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cY + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(av+y<<2))) = P
	aw = y
H:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aw + 1
	bn = 0
	goto aM
aL:
	cX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	y = cX
	goto p
bz:
	*(*uint16)(unsafe.Add(a, uint32(av+y<<1))) = uint16(P)
	aw = y
	goto H
by:
	*(*uint8)(unsafe.Add(a, uint32(av+y))) = uint8(P)
	cZ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aw = cZ
	goto H
as:
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
	i = e + -1
	k = h
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dg + -1 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ax+z<<2))) = Q
	ay = z
I:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ay + 1
	bq = 0
	goto ar
aq:
	df = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = df
	goto l
bB:
	*(*uint16)(unsafe.Add(a, uint32(ax+z<<1))) = uint16(Q)
	ay = z
	goto I
bA:
	*(*uint8)(unsafe.Add(a, uint32(ax+z))) = uint8(Q)
	dh = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ay = dh
	goto I
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dp + 1
	i = e + -1
	k = h
	goto b
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dn + -1 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA+A<<2))) = g
	aB = A
J:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aB + 1
	bt = 0
	goto ag
af:
	dm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	A = dm
	goto j
bD:
	*(*uint16)(unsafe.Add(a, uint32(aA+A<<1))) = uint16(g)
	aB = A
	goto J
bC:
	*(*uint8)(unsafe.Add(a, uint32(aA+A))) = uint8(g)
	do = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aB = do
	goto J
ao:
	du = *(*int32)(unsafe.Add(a, uint32(R+8)))
	d = m.T0[du].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	if d == 65535 {
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
		return dv
	}
	if 65535 < uint32(d) {
		goto bE
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dw) < uint32(d) {
		goto bF
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dx-bx {
		B = bx
		goto K
	}
bF:
	dy = Fn3247(m, l4, 1, d)
	a = m.M
	if 0 <= dy {
		goto bG
	}
	by = -1
bH:
	if !(0 <= by) {
		return -4
	}
L:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dR + bE
	i = e - bE
	k = R
	goto b
bE:
	if 196607 < uint32(d) {
		goto bI
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dC) < uint32(d) {
		goto bJ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dD-bz {
		C = bz
		goto M
	}
bJ:
	dE = Fn3247(m, l4, 1, d)
	a = m.M
	if 0 <= dE {
		goto bK
	}
	bA = -1
bL:
	if 0 <= bA {
		goto L
	}
	return -4
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dA = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dA + -1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+B<<2))) = d
	aF = B
N:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aF + 1
	by = 0
	goto bH
bG:
	dz = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	B = dz
	goto K
bN:
	*(*uint16)(unsafe.Add(a, uint32(aE+B<<1))) = uint16(d)
	aF = B
	goto N
bM:
	*(*uint8)(unsafe.Add(a, uint32(aE+B))) = uint8(d)
	dB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aF = dB
	goto N
bI:
	S = int32(uint32(d) >> 16)
	aI = d & 65535
	if uint32(aI) < uint32(S) {
		goto bO
	}
	aJ = aI
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dI) < uint32(aJ) {
		goto bQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1 < dJ-bB {
		D = bB
		goto O
	}
bQ:
	dK = Fn3247(m, l4, 2, aJ)
	a = m.M
	if 0 <= dK {
		goto bR
	}
	return -4
M:
	aG = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dG + -1 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aG+C<<2))) = d
	aH = C
P:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aH + 1
	bA = 0
	goto bL
bK:
	dF = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	C = dF
	goto M
bT:
	*(*uint16)(unsafe.Add(a, uint32(aG+C<<1))) = uint16(d)
	aH = C
	goto P
bS:
	*(*uint8)(unsafe.Add(a, uint32(aG+C))) = uint8(d)
	dH = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aH = dH
	goto P
O:
	bC = l4 + 4
	T = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = l4 + 8
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	switch dM + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(T+D<<2))) = S
	U = D
	V = T
Q:
	aK = U + 1
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	switch dP + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+aK<<2))) = aI
	aL = U
R:
	*(*int32)(unsafe.Add(a, uint32(E))) = aL + 2
	goto L
bO:
	aJ = S
	goto bP
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	D = dL
	goto O
bV:
	*(*uint16)(unsafe.Add(a, uint32(T+D<<1))) = uint16(S)
	U = D
	V = T
	goto Q
bU:
	*(*uint8)(unsafe.Add(a, uint32(T+D))) = uint8(S)
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	dO = *(*int32)(unsafe.Add(a, uint32(bC)))
	U = dN
	V = dO
	goto Q
bX:
	*(*uint16)(unsafe.Add(a, uint32(V+aK<<1))) = uint16(d)
	aL = U
	goto R
bW:
	*(*uint8)(unsafe.Add(a, uint32(V+aK))) = uint8(d)
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	aL = dQ
	goto R
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, v, cQ, B, S, t, aF, aG, aH, cR, T, C, U, aI, cS, D int32
	var aJ, cT, aK, aL, aM, V, n, d, w, aN, E, F, cU, cV, aO, o int32
	var aP, aQ, aR, aS, W, aT, cW, aU, cX, b, aV, aW, cY, cZ, c0, c1 int32
	var aX, aY, aZ, X, a0, a1, c2, c3, c4, c5, a2, a3, a4, Y, a5, a6 int32
	var Z, c6, aa, a7, a8, ab, p, a9, ac, c7, ad, c8, G, H, i, ba int32
	var bb, bc, I, bd, c9, be, da, bf, bg, bh, db, ae, bi, bj, bk, af int32
	var bl, bm, x, bn, bo, bp, ag, q, bq, ah, dc, ai, dd, J, K, j int32
	var br, bs, bt, L, bu, de, bv, df, bw, bx, by, dg, aj, bz, bA, dh int32
	var ak, al, bB, di, bC, bD, am, an, bE, ao, r, bF, ap, dj, aq, dk int32
	var N, O, k, bG, bH, bI, P, bJ, dl, bK, dm, bL, bM, bN, dn, ar int32
	var bO, bP, as, do, s, Q, dp, bQ, bR, y, u, dq, bS, bT, bU, at int32
	var bV, bW, au, h, bX, bY, bZ, b0, av, b1, dr, b2, ds, c, b3, dt int32
	var b4, b5, aw, b6, du, f, dv, dw, dx, dy, b7, dz, dA, b8, dB, dC int32
	var dD, dE, dF, b9, ca, cb, cc, ax, cd, dG, ce, dH, dI, ay, cf, z int32
	var cg, ch, dJ, A, ci, dK, dL, R, cj, ck, dM, cl, az, aA, cm, cn int32
	var dN, g, co, dO, dP, cp, dQ, dR, dS, dT, dU, cq, cr, cs, ct, aB int32
	var cu, dV, cv, dW, dX, aC, cw, cx, cy, cz, cA, cB, aD, cC, cD, cE int32
	var cF, cG, dY, cH, cI, cJ, cK, cL, cM, aE, cN, cO, l, e int32
	_, _, _, _, _, _ = da, df, di, dm, dp, dq
	cP = m.G0
	v = cP - 16
	m.G0 = v
	if l3 == 0 {
		goto O
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	S = cQ
h:
	t = 0
	aF = Fn4625(m, l1, l2, t, l3, 19887072, t, 1, t, t, v+8)
	a = m.M
	if aF == t {
		e = t
		goto a
	}
	aG = aF
	aH = S
P:
	if l2 != 0-aH {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = cR
R:
	aI = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(cS+804)))
	if D == aI {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ < 1073741824 {
		aL = aJ
		aM = U
		V = D
		goto i
	}
	n = U
	d = D
j:
	w = 0
	aN = 0
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	if F == aN {
		goto T
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79]))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80]))) = cV + -1
	Fn2386(m, F)
	a = m.M
	o = F
U:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+3836)))
	aR = aQ + 4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	W = o + -8
	*(*int32)(unsafe.Add(a, uint32(aS))) = W
	aT = o + -4
	cW = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | cW&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = w
	*(*int32)(unsafe.Add(a, uint32(o+8))) = w
	aU = aP + 3824
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	b = o
V:
	if b != 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		e = w
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW == 0 {
		l = w
		goto b
	}
	e = w
a:
	m.G0 = v + 16
	return e
O:
	B = 0
	if l1 == B {
		S = B
		goto h
	}
	if uint32(l2) < 2 {
		aG = l1
		aH = B
		goto P
	}
	S = B
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
	n = aM
	d = V
	goto j
X:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		n = T
		d = C
		goto j
	}
	aL = aK
	aM = T
	V = C
	goto i
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if C != 19619644 {
		goto X
	}
	U = T
	goto R
S:
	cT = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, cT, 16849406)
	a = m.M
	e = aI
	goto a
b:
	Fn2323(m, d)
	a = m.M
	e = l
	goto a
W:
	cY = *(*int32)(unsafe.Add(a, uint32(n+28)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&2 != 0 {
		goto Y
	}
	Fn4503(m, 16937432, 1563)
	a = m.M
	aX = -1
Z:
	if -1 < aX {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	X = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = X
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 == 0 {
		l = X
		goto b
	}
	e = X
	goto a
ab:
	b = aN
	goto V
T:
	aO = Fn4588(m, 19608672)
	a = m.M
	if aO == 0 {
		goto ab
	}
	o = aO
	goto U
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&2 != 0 {
		goto ac
	}
	Fn4503(m, 16937432, 1563)
	a = m.M
	a2 = -1
ad:
	if -1 < a2 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	if a4 != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	Y = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		e = Y
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 == 0 {
		l = Y
		goto b
	}
	e = Y
	goto a
Y:
	c1 = Fn1710(m, b, cY)
	a = m.M
	aX = c1
	goto Z
ae:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*int32)(unsafe.Add(a, uint32(Z+804)))
	if c6 != d {
		goto af
	}
	aa = Z + 816
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a7 == aa {
		goto m
	}
	a8 = b + 8
	ab = a7
ag:
	p = ab + -80
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac < 1 {
		goto n
	}
	if 1073741823 < uint32(ac) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if c7 <= ad {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c8+ad<<2))) = p
n:
	if a9 != aa {
		ab = a9
		goto ag
	}
m:
	au = 0
	h = Fn2863(m, 19634640, au)
	a = m.M
	if h == au {
		c = au
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(h+20))) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 0
	bX = *(*int32)(unsafe.Add(a, _consts[18]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+3836)))
	bZ = bY + 4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	av = h + -8
	*(*int32)(unsafe.Add(a, uint32(b0))) = av
	b1 = h + -4
	dr = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 | dr&3
	b2 = bX + 3824
	ds = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ds + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ))) = av
	c = h
aj:
	if c == 0 {
		goto ak
	}
	b3 = b + 8
	dt = *(*int32)(unsafe.Add(a, uint32(b3)))
	if dt < 1 {
		goto al
	}
	b4 = 0
	b5 = b4
	aw = b4
am:
	b6 = 12
	du = *(*int32)(unsafe.Add(a, uint32(b+b6)))
	f = *(*int32)(unsafe.Add(a, uint32(du+aw)))
	dv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(n+b6)))
	if dv != dw {
		goto an
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if dx != 0 {
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dy != d {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b7 == 19634640 {
		goto ao
	}
	dz = Fn2866(m, b7, 19634640)
	a = m.M
	if dz == 0 {
		goto ap
	}
ao:
	dA = Fn2691(m, c, f)
	a = m.M
	ay = dA
o:
	if ay < 0 {
		goto d
	}
c:
	cG = b5 + 1
	dY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if cG < dY {
		b5 = cG
		aw = aw + 4
		goto am
	}
al:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		e = c
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		e = c
		goto a
	}
	l = c
	goto b
ac:
	c5 = Fn1710(m, b, c2)
	a = m.M
	a2 = c5
	goto ad
af:
	x = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	bn = x + 5672
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
	if bo == bn {
		goto aq
	}
	bp = b + 8
	ag = bo
ar:
	q = ag + -80
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah < 1 {
		goto q
	}
	if 1073741823 < uint32(ah) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
as:
	dc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dc <= ai {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai + 1
	dd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dd+ai<<2))) = q
q:
	if bq != bn {
		ag = bq
		goto ar
	}
aq:
	bA = 1
	dh = *(*int32)(unsafe.Add(a, uint32(x+3720)))
	ak = dh + 920
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al != 0 {
		goto au
	}
	bB = bA
av:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bB)
	if al == 0 {
		goto aw
	}
	di = Fn5057(m, ak, -1, 0)
	a = m.M
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(x+3696)))
	if bC == 0 {
		as = bA
		goto r
	}
	bD = b + 8
	am = bC
ax:
	an = am + 816
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if bE == an {
		goto ay
	}
	ao = bE
az:
	r = ao + -80
	bF = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if ap < 1 {
		goto s
	}
	if 1073741823 < uint32(ap) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
aA:
	dj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dj <= aq {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq + 1
	dk = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dk+aq<<2))) = r
s:
	if bF != an {
		ao = bF
		goto az
	}
ay:
	bP = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bP != 0 {
		am = bP
		goto ax
	}
	as = 1
r:
	do = *(*int32)(unsafe.Add(a, uint32(x+3720)))
	s = do + 920
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dp = base.B2i32(Q == 1)
	if Q == 1 {
		goto aC
	}
	bQ = Q
aD:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bQ)
	if Q == 1 {
		goto t
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bR&1 == 0 {
		goto u
	}
	y = bR
aE:
	if y&2 == 0 {
		goto aF
	}
	Fn5157(m, s, 1905, s)
	a = m.M
t:
	if as != 0 {
		goto m
	}
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	if bU != 0 {
		goto v
	}
	Fn2323(m, b)
	a = m.M
v:
	at = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		e = at
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		l = at
		goto b
	}
	e = at
	goto a
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk != 0 {
		goto w
	}
	Fn2323(m, b)
	a = m.M
w:
	af = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		e = af
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		l = af
		goto b
	}
	e = af
	goto a
ai:
	G = *(*int32)(unsafe.Add(a, uint32(b+16)))
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = H + 1
	if G < i {
		goto x
	}
	if G < 33 {
		goto aI
	}
	if i < G>>1 {
		goto x
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
y:
	db = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(db+H<<2))) = p
	ae = 0
z:
	bi = ae
aJ:
	if bi < 0 {
		goto aH
	}
	goto n
x:
	ba = -4
	bb = (H + i>>3 + 7) & ba
	if bb-i < 1 {
		goto aK
	}
	bc = bb
aL:
	if i != 0 {
		goto aM
	}
	I = 0
aN:
	if 536870911 < uint32(I) {
		goto aO
	}
	bd = b + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = Fn2581(m, c9, I<<2)
	a = m.M
	if be != 0 {
		goto aP
	}
aO:
	if G <= i {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	goto y
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = I
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	goto y
aK:
	bc = H&ba + 4
	goto aL
aM:
	I = bc
	goto aN
aQ:
	da = Fn4493(m)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		ae = -1
		goto z
	}
	bg = -1
	bh = bf + bg
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		ae = bg
		goto z
	}
	Fn2323(m, p)
	a = m.M
	bi = -1
	goto aJ
at:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = K + 1
	if J < j {
		goto A
	}
	if J < 33 {
		goto aR
	}
	if j < J>>1 {
		goto A
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
B:
	dg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dg+K<<2))) = q
	aj = 0
C:
	bz = aj
aS:
	if -1 < bz {
		goto q
	}
	goto aG
A:
	br = -4
	bs = (K + j>>3 + 7) & br
	if bs-j < 1 {
		goto aT
	}
	bt = bs
aU:
	if j != 0 {
		goto aV
	}
	L = 0
aW:
	if 536870911 < uint32(L) {
		goto aX
	}
	bu = b + 12
	de = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = Fn2581(m, de, L<<2)
	a = m.M
	if bv != 0 {
		goto aY
	}
aX:
	if J <= j {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	goto B
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = L
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	goto B
aT:
	bt = K&br + 4
	goto aU
aV:
	L = bt
	goto aW
aZ:
	df = Fn4493(m)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		aj = -1
		goto C
	}
	bx = -1
	by = bw + bx
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		aj = bx
		goto C
	}
	Fn2323(m, q)
	a = m.M
	bz = -1
	goto aS
au:
	bB = al
	goto av
aB:
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	O = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = O + 1
	if N < k {
		goto D
	}
	if N < 33 {
		goto a0
	}
	if k < N>>1 {
		goto D
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
E:
	dn = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dn+O<<2))) = r
	ar = 0
F:
	bO = ar
a1:
	if bO < 0 {
		as = 0
		goto r
	}
	goto s
D:
	bG = -4
	bH = (O + k>>3 + 7) & bG
	if bH-k < 1 {
		goto a2
	}
	bI = bH
a3:
	if k != 0 {
		goto a4
	}
	P = 0
a5:
	if 536870911 < uint32(P) {
		goto a6
	}
	bJ = b + 12
	dl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = Fn2581(m, dl, P<<2)
	a = m.M
	if bK != 0 {
		goto a7
	}
a6:
	if N <= k {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	goto E
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = P
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	goto E
a2:
	bI = O&bG + 4
	goto a3
a4:
	P = bI
	goto a5
a8:
	dm = Fn4493(m)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		ar = -1
		goto F
	}
	bM = -1
	bN = bL + bM
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		ar = bM
		goto F
	}
	Fn2323(m, r)
	a = m.M
	bO = -1
	goto a1
aC:
	bQ = 0
	goto aD
u:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	goto u
aF:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dq = base.B2i32(u == y&255)
	if u == y&255 {
		goto ba
	}
	bS = u
bb:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bS)
	if u == y&255 {
		goto t
	}
	if u&1 != 0 {
		y = u
		goto aE
	}
	goto a9
ba:
	bS = 0
	goto bb
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto G
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	if cM != 0 {
		goto G
	}
	Fn2323(m, b)
	a = m.M
G:
	aE = 0
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		e = aE
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		e = aE
		goto a
	}
	l = aE
	goto b
H:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
d:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto I
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto I
	}
	Fn2323(m, c)
	a = m.M
I:
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cA {
		goto J
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	if cB != 0 {
		goto J
	}
	Fn2323(m, b)
	a = m.M
J:
	aD = 0
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		e = aD
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD == 0 {
		l = aD
		goto b
	}
	e = aD
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	cf = 0
	z = Fn920(m, 19710504, v+12, -2147483647, cf)
	a = m.M
	if z == cf {
		goto d
	}
	if z == 19571608 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto K
	}
	Fn2323(m, z)
	a = m.M
K:
	dJ = m.G0
	A = dJ - 16
	m.G0 = A
	ci = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ci == dK {
		goto bc
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ci != dL {
		goto bd
	}
bc:
	R = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		g = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	g = R
e:
	m.G0 = A + 16
	if g == 0 {
		goto d
	}
	if g != d {
		goto H
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if co == 19634640 {
		goto be
	}
	dO = Fn2866(m, co, 19634640)
	a = m.M
	if dO == 0 {
		goto bf
	}
be:
	dP = Fn2691(m, c, f)
	a = m.M
	aC = dP
L:
	if -1 < aC {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
	goto d
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b8 == 19635216 {
		goto bg
	}
	dB = Fn2866(m, b8, 19635216)
	a = m.M
	if dB == 0 {
		goto M
	}
bg:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if dC != 1 {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dD != 19635216 {
		goto f
	}
	dE = Fn4594(m, c)
	a = m.M
	if dE != 0 {
		goto f
	}
	dF = Fn4594(m, f)
	a = m.M
	if dF == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+3836)))
	cb = ca + 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ax = c + -8
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = c + -4
	dG = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc | dG&3
	ce = b9 + 3824
	dH = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = dH + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ca
	*(*int32)(unsafe.Add(a, uint32(cb))) = ax
f:
	dI = Fn2691(m, c, f)
	a = m.M
	ay = dI
	goto o
M:
	Fn4503(m, 16937459, 3121)
	a = m.M
	ay = -1
	goto o
bd:
	ck = 0
	dM = Fn2340(m, f, 19712900, A+12)
	a = m.M
	if dM < ck {
		g = ck
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cl == 0 {
		goto bh
	}
	az = Fn888(m, cl)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		g = az
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		g = az
		goto e
	}
	Fn2323(m, aA)
	a = m.M
	g = az
	goto e
bh:
	dN = Fn2349(m, f, 19705384)
	a = m.M
	g = dN
	goto e
bf:
	cp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cp == 19635216 {
		goto bi
	}
	dQ = Fn2866(m, cp, 19635216)
	a = m.M
	if dQ == 0 {
		goto N
	}
bi:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if dR != 1 {
		goto N
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dS != 19635216 {
		goto g
	}
	dT = Fn4594(m, c)
	a = m.M
	if dT != 0 {
		goto g
	}
	dU = Fn4594(m, f)
	a = m.M
	if dU == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, _consts[18]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+3836)))
	cs = cr + 4
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aB = c + -8
	*(*int32)(unsafe.Add(a, uint32(ct))) = aB
	cu = c + -4
	dV = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct | dV&3
	cv = cq + 3824
	dW = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = dW + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr
	*(*int32)(unsafe.Add(a, uint32(cs))) = aB
g:
	dX = Fn2691(m, c, f)
	a = m.M
	aC = dX
	goto L
N:
	Fn4503(m, 16937459, 3121)
	a = m.M
	aC = -1
	goto L
}
func Fn8042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, cy, b, cz, cA, cB, aJ, cC, cD, cE, cF, o, cG, cH, cI, cJ int32
	var cK, cL, cM, aK, aL, aM, cN, cO, aN, aO, cP, aP, af, cQ, ag, cR int32
	var cS, cT, ah, cU, cV, aQ, cW, cX, aR, cY, cZ, aS, c0, ai, aT, c1 int32
	var c2, s, aj, aU, aV, t, K, c3, c4, c5, c6, L, aW, aX, c7, c8 int32
	var c9, ak, da, aY, db, p, dc, aZ, a0, al, dd, a1, am, de, df, u int32
	var an, dg, a2, a3, a4, dh, e, di, dj, a5, h, ao, n, dk, a6, ap int32
	var aq, dl, N, dm, a7, dn, v, a8, a9, w, O, ba, bb, bc, ar, bd int32
	var do, dp, be, bf, dq, x, dr, ds, dt, du, dv, i, P, dw, dx, bg int32
	var Q, bh, bi, dy, dz, bj, R, bk, bl, dA, as, at, bm, bn, bo, bp int32
	var dB, dC, bq, y, dD, dE, br, bs, dF, dG, q, dH, dI, z, dJ, bt int32
	var bu, bv, au, bw, dK, bx, S, by, bz, bA, dL, dM, dN, bB, bC, bD int32
	var bE, dO, dP, dQ, j, k, A, bF, bG, dR, B, bH, bI, bJ, bK, dS int32
	var bL, bM, dT, dU, dV, bN, dW, f, g, dX, dY, dZ, av, aw, d0, d1 int32
	var bO, d2, bP, bQ, d3, bR, T, bS, bT, d4, d5, d6, d7, bU, ax, d8 int32
	var C, ay, d9, ea, bV, bW, bX, D, az, bY, eb, ec, ed, ee, ef, eg int32
	var aA, bZ, eh, b0, U, b1, b2, b3, ei, ej, ek, b4, b5, d, el, V int32
	var W, em, en, E, eo, b6, X, b7, b8, r, ep, b9, ca, aB, aC, cb int32
	var F, c, cc, aD, Y, eq, cd, G, er int32
	var H, es, et, eu, ce, ev, Z, ew, ex, aa, cf, I, cg, ey, ch, ci int64
	var cj, ck, cl, cm, aE, cn, ez, eA, co, aF, eB, cp, eC, cq, aG, eD int64
	var cr, eE, eF, eG, cs, eH, eI, ct, eJ, eK, eL, aH, cu, cv, J, ab int64
	var aI, l, eM, ac, cw, ad, cx int64
	_, _, _, _, _, _, _ = cK, cN, cU, dV, eo, ep, eq
	ae = 0
	H = 0
	cy = m.G0
	b = cy - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	cz = Fn524(m, l1, b+16, ae)
	a = m.M
	if cz != 0 {
		G = ae
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < cA {
		goto L
	}
	cB = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cC == cB {
		goto M
	}
	Fn4467(m, aJ, 16930740)
	a = m.M
	G = 0
e:
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if er == 0 {
		goto N
	}
	Fn519(m, b+16)
	a = m.M
N:
	m.G0 = b + 64
	return G
L:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	es = Fn5433(m, 0)
	a = m.M
	cE = Fn5057(m, cD, es, 0)
	a = m.M
	if cE != 0 {
		goto w
	}
	cF = m.G0
	o = cF - 32
	m.G0 = o
	cG = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	cH = Fn5698(m)
	a = m.M
	if cG != cH {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[17]))
	cK = Fn4454(m, cJ, 16961528, o)
	a = m.M
	af = cI
x:
	m.G0 = o + 32
	if af != 0 {
		goto w
	}
	G = 0
	goto e
M:
	Fn4467(m, aJ, 16798682)
	a = m.M
	G = 0
	goto e
w:
	cQ = m.G0
	ag = cQ - 16
	m.G0 = ag
	cR = *(*int32)(unsafe.Add(a, _consts[138]))
	if cR != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 1
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if cS != 0 {
		goto P
	}
	cT = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(cT)
P:
	ah = 19666336
	cU = Fn9331(m, ah)
	a = m.M
	cV = Fn9332(m, ah, 19551284)
	a = m.M
	if cV != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = ah
y:
	aQ = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aQ
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aQ
	cW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if cW == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cX == 0 {
		goto R
	}
	aR = 8
	cY = *(*int32)(unsafe.Add(a, uint32(l0+aR)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+aR)))
	t = int32(uint32(cZ) >> 31)
j:
	K = 0
	if t < K {
		c = K
		goto a
	}
	if t == 0 {
		goto S
	}
Q:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, c4, 16902139)
	a = m.M
	c = c3
a:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cc
	aD = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	eq = base.B2i32(Y == 1)
	if Y == 1 {
		goto T
	}
	cd = Y
U:
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cd)
	if Y == 1 {
		goto V
	}
	Fn5083(m, aD)
	a = m.M
V:
	G = c
	goto e
O:
	cL = *(*int32)(unsafe.Add(a, _consts[18]))
	cM = Fn5246(m, cL)
	a = m.M
	aK = Fn4657(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if cM == 0 {
		aM = 1
		cN = Fn5715(m, aL, aM)
		a = m.M
		Fn4658(m, aK)
		a = m.M
		af = aM
		goto x
	}
	cO = Fn5713(m, aL, 1000000, 0)
	a = m.M
	Fn4658(m, aK)
	a = m.M
	aN = 1
	if cO == aN {
		af = aN
		goto x
	}
	aO = Fn2336(m, l0)
	a = m.M
	if aO == 0 {
		aP = 16979303
		goto W
	}
	cP = Fn3381(m, aO)
	a = m.M
	aP = cP
W:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aP
	Fn5249(m, 16778512, 16822115, o+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c5 == 0 {
		goto X
	}
	et = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if et != -1 {
		goto z
	}
X:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c6 == 0 {
		goto Y
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if eu != -1 {
		goto z
	}
Y:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = ce
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ce
z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if aW <= L {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aW-aX < L {
		goto A
	}
	if L == 0 {
		goto Z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, c7+aX, c8, L)
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c9 != 0 {
		goto aa
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	aa = ev
B:
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = aa
	cf = aa
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = cf + base.I64_extend_i32_s(ak)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = I
	da = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if da == 0 {
		goto k
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cg == -1 {
		goto k
	}
	if I <= cg {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = I
k:
	aY = l0 + 88
	ey = *(*int64)(unsafe.Add(a, uint32(aY)))
	if I <= ey {
		d = ak
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(aY))) = I
	d = ak
l:
	if 1029 < uint32(d+5) {
		goto ac
	}
	F = d<<4 + 19674560
f:
	c = F
	goto a
R:
	aS = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS < c0 {
		goto ad
	}
	ai = 0
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c1 == ai {
		goto ae
	}
	Fn4467(m, aT, 16930740)
	a = m.M
	c = ai
	goto a
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2349(m, c2, 19708364)
	a = m.M
	if s == 0 {
		c = aS
		goto a
	}
	aj = Fn2345(m, s)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		t = aj
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		t = aj
		goto j
	}
	Fn2323(m, s)
	a = m.M
	t = aj
	goto j
ae:
	Fn4467(m, aT, 16798682)
	a = m.M
	c = ai
	goto a
A:
	db = m.G0
	p = db - 16
	m.G0 = p
	dc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dc == 0 {
		goto g
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ch == -1 {
		goto g
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if ci == ch {
		goto g
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ck = 0
	aZ = l0 + 64
	cl = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if cl < ck {
		goto af
	}
	cm = cl - cj
ag:
	aE = cj - ci + cm
	if aE == 0 {
		goto C
	}
	cn = 0
	ez = Fn8014(m, l0, cn-aE, 1)
	a = m.M
	if cn <= ez {
		goto ah
	}
	e = 0
c:
	m.G0 = p + 16
	if e != 0 {
		goto ai
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = dj + 88
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = di
	if h == 0 {
		goto aj
	}
	ao = 0
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	if h == ao {
		i = ao
		goto b
	}
	if n == 0 {
		i = ao
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk+84)))
	if a6&67108864 == 0 {
		goto ak
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = Fn4006(m, aq, 2)
	a = m.M
	if dl == ap {
		goto al
	}
	N = aq + 88
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	dn = *(*int32)(unsafe.Add(a, _consts[123]))
	v = Fn3310(m, 16900528)
	a = m.M
	if v == a7 {
		goto m
	}
	Fn4458(m, aq, dn, v)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto m
	}
	Fn2323(m, v)
	a = m.M
m:
	w = 0
	Fn4471(m, 16900479, w)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if O == w {
		i = w
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		i = w
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		i = w
		goto b
	}
	Fn2323(m, O)
	a = m.M
	P = 0
n:
	if P != 0 {
		goto am
	}
aj:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = dx + 88
	Q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = h
	if Q == dw {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto o
	}
	Fn2323(m, Q)
	a = m.M
o:
	c = K
	goto a
aa:
	Z = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ew = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ew == -1 {
		aa = Z
		goto B
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if ex <= Z {
		cf = Z
		goto ab
	}
	aa = Z
	goto B
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto D
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto D
	}
	Fn2323(m, e)
	a = m.M
D:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dO == 0 {
		goto an
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if eK != -1 {
		goto ao
	}
an:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dP == 0 {
		goto h
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if eL == -1 {
		goto h
	}
ao:
	aH = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if aH < 0 {
		goto h
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if aH == cu {
		goto h
	}
	cv = aH - cu
	dQ = m.G0
	j = dQ - 32
	m.G0 = j
	J = -1
	k = Fn1811(m, 0-cv)
	a = m.M
	if k == 0 {
		l = J
		goto d
	}
	A = Fn1784(m, 1)
	a = m.M
	if A != 0 {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		l = J
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		l = J
		goto d
	}
	Fn2323(m, k)
	a = m.M
	l = J
d:
	m.G0 = j + 32
	if l < 0 {
		c = K
		goto a
	}
	bN = l0 + 64
	eM = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bN))) = eM - cv
h:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	g = dW
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if g < dX {
		goto E
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = Fn8015(m, l0, dY+f, dZ-f)
	a = m.M
	switch av + 2 {
	case 0:
		goto ar
	case 1:
		c = 0
		goto a
	default:
	}
	bX = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	az = D + 12
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if bY&16 == bX {
		goto as
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = eb & -17
	Fn4587(m, D)
	a = m.M
as:
	if bY&8 == 0 {
		goto F
	}
	ec = Fn4669(m, D)
	a = m.M
	if 0 <= ec {
		goto F
	}
	aA = -1
G:
	if 0 <= aA {
		f = av + f
		g = g - av
		goto aq
	}
	c = bX
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	e = 19619644
	goto c
C:
	al = l0 + 80
at:
	co = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	aF = *(*int64)(unsafe.Add(a, uint32(al)))
	if co <= aF {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = Fn8015(m, l0, dd+base.I32_wrap_i64(aF), base.I32_wrap_i64(co-aF))
	a = m.M
	switch a1 + 2 {
	case 0:
		goto au
	case 1:
		e = 0
		goto c
	default:
	}
	eB = *(*int64)(unsafe.Add(a, uint32(al)))
	cp = eB + base.I64_extend_i32_u(a1)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = cp
	*(*int64)(unsafe.Add(a, uint32(al))) = cp
	a4 = 0
	dh = Fn7545(m)
	a = m.M
	if a4 <= dh {
		goto at
	}
	e = a4
	goto c
af:
	cm = ck
	goto ag
ah:
	a0 = l0 + 64
	eA = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = eA - aE
	goto C
au:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16880008
	am = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	de = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	df = *(*int32)(unsafe.Add(a, _consts[141]))
	u = Fn909(m, df, 16852402, p)
	a = m.M
	if u == am {
		e = am
		goto c
	}
	an = 0
	dg = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn4462(m, dg, u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		e = an
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		e = an
		goto c
	}
	Fn2323(m, u)
	a = m.M
	e = an
	goto c
am:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dz + 88
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = h
	if R == dy {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto p
	}
	Fn2323(m, R)
	a = m.M
p:
	if h != -52 {
		goto av
	}
	c = 0
	goto a
b:
	P = i
	goto n
ak:
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if dq&64 != 0 {
		goto aw
	}
	x = h
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+84)))
	if -1 < ds {
		goto i
	}
	if -1 < a6 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if dt&1073741824 == 0 {
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if du&64 == 0 {
		goto i
	}
	dv = Fn2866(m, x, n)
	a = m.M
	P = dv
	goto n
al:
	bc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bc < 1 {
		i = ap
		goto b
	}
	ar = n + 16
	bd = bc
ay:
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	dp = Fn4470(m, h, do)
	a = m.M
	if dp != 0 {
		goto az
	}
	be = bd + -1
	if be == 0 {
		i = ap
		goto b
	}
	ar = ar + 4
	bd = be
	goto ay
az:
	P = 1
	goto n
i:
	i = base.B2i32(x == n)
	goto b
aw:
	x = bf
	goto ax
av:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if dA == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
aA:
	as = l0 + 88
	eC = *(*int64)(unsafe.Add(a, uint32(as)))
	at = l0 + 80
	cq = *(*int64)(unsafe.Add(a, uint32(at)))
	bm = base.I32_wrap_i64(eC - cq)
	if bm == 0 {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	base.MemoryCopy(m, bn, bn+base.I32_wrap_i64(cq), bm)
aB:
	aG = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	eD = *(*int64)(unsafe.Add(a, uint32(as)))
	cr = eD - aG
	*(*int64)(unsafe.Add(a, uint32(as))) = cr
	bo = l0 + 64
	eE = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = eE - aG
	bp = l0 + 56
	eF = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = eF - aG
	dB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	bq = base.I32_wrap_i64(cr)
	y = dC - bq
	if dB <= y {
		goto aC
	}
	if y == 0 {
		goto aD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, dD+bq, dE, y)
aD:
	br = l0 + 88
	eG = *(*int64)(unsafe.Add(a, uint32(br)))
	cs = base.I64_extend_i32_s(y)
	*(*int64)(unsafe.Add(a, uint32(br))) = eG + cs
	bs = l0 + 56
	eH = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = eH + cs
	dF = 0
	dG = m.G0
	q = dG - 16
	m.G0 = q
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16880008
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	dH = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[141]))
	z = Fn909(m, dI, 16852402, q)
	a = m.M
	if z == dF {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn4462(m, dJ, z)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto q
	}
	Fn2323(m, z)
	a = m.M
q:
	m.G0 = q + 16
	c = 0
	goto a
aC:
	bv = 88
	au = l0 + bv
	bw = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = dK + bv
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	if S == bw {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto r
	}
	Fn2323(m, S)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bA == 0 {
		goto aE
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, dL+dM, dN, bA)
aE:
	eI = *(*int64)(unsafe.Add(a, uint32(au)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = base.I64_extend_i32_s(bB)
	*(*int64)(unsafe.Add(a, uint32(au))) = eI + ct
	bC = l0 + 56
	eJ = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = eJ + ct
	d = bB
	goto l
ap:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = k
	B = Fn921(m, dR, 19720692, j+16)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto H
	}
	Fn2323(m, k)
	a = m.M
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto I
	}
	Fn2323(m, A)
	a = m.M
I:
	if B == 0 {
		l = J
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn7886(m, B, dS)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto J
	}
	Fn2323(m, B)
	a = m.M
J:
	aI = -1
	if aI < ab {
		goto aF
	}
	dT = Fn4469(m)
	a = m.M
	if dT != 0 {
		l = aI
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = ab
	dU = *(*int32)(unsafe.Add(a, _consts[143]))
	dV = Fn4454(m, dU, 16922022, j)
	a = m.M
	l = aI
	goto d
aF:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = ab
	l = ab
	goto d
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b3 == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
aG:
	if g < 1 {
		b4 = f
		b5 = b3
		goto aH
	}
	if g == 0 {
		goto aI
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, ei, ej+f, g)
aI:
	ek = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b4 = f + g
	b5 = ek
aH:
	ad = base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = ad
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ad
	if b5 == 0 {
		goto s
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cx == -1 {
		goto s
	}
	if ad <= cx {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ad
s:
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = 0
	d = b4
	goto l
aJ:
	bZ = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = eh + 88
	U = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	if U == bZ {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto t
	}
	Fn2323(m, U)
	a = m.M
t:
	goto E
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if g <= aw {
		goto aJ
	}
	if aw == 0 {
		goto aK
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, d0, d1+f, aw)
aK:
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ac = base.I64_extend_i32_s(bO)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = ac
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d2 == 0 {
		goto u
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cw == -1 {
		goto u
	}
	if ac <= cw {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ac
u:
	bP = 88
	*(*int64)(unsafe.Add(a, uint32(l0+bP))) = ac
	bQ = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = d3 + bP
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ
	if T == bQ {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto v
	}
	Fn2323(m, T)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16880008
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO + f
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	d6 = *(*int32)(unsafe.Add(a, _consts[141]))
	d7 = m.G0
	bU = 16
	ax = d7 - bU
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn910(m, d8, d6, 16852402, b)
	a = m.M
	m.G0 = ax + bU
	if C == 0 {
		c = d4
		goto a
	}
	ay = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[141]))
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, ea, d9, C)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		c = ay
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		c = ay
		goto a
	}
	Fn2323(m, C)
	a = m.M
	c = ay
	goto a
F:
	ed = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ee = Fn5362(m)
	a = m.M
	if ee == 0 {
		goto K
	}
	ef = Fn5336(m)
	a = m.M
	if ed != ef {
		goto K
	}
	eg = Fn7546(m, D)
	a = m.M
	if !(0 <= eg) {
		aA = -1
		goto G
	}
K:
	aA = 0
	goto G
ac:
	if 2147483646 < uint32(d+1073741823) {
		goto aL
	}
	el = 0
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	if W == el {
		goto aM
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88]))) = en + -1
	Fn2386(m, W)
	a = m.M
	X = W
aN:
	b7 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(X+12))) = d ^ b7 - b7
	b8 = 8
	*(*int32)(unsafe.Add(a, uint32(X+b8))) = int32(uint32(d)>>30)&2 | b8
	F = X
	goto f
aL:
	r = Fn2589(m, 20)
	a = m.M
	if r != 0 {
		goto aO
	}
	ep = Fn4493(m)
	a = m.M
	F = 0
	goto f
aM:
	E = Fn2589(m, 16)
	a = m.M
	if E == 0 {
		eo = Fn4493(m)
		a = m.M
		F = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19610276
	b6 = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = b6 + 1
aP:
	Fn2386(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1
	X = E
	goto aN
aO:
	b9 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	ca = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < ca {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = ca + 1
aQ:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = int32(uint32(d)>>30)&2 | 16
	aB = r + 12
	aC = d ^ b9 - b9
aR:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC & 1073741823
	cb = int32(uint32(aC) >> 30)
	if cb != 0 {
		aB = aB + 4
		aC = cb
		goto aR
	}
	F = r
	goto f
T:
	cd = cc
	goto U
}
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, h, cb, F, p, z, am, P, an, aJ, aK, G, ao, ap, aL, Q int32
	var aq, R, aM, aN, ar, S, T, U, V, aO, cc, i, j, q, r, A int32
	var aP, cd, ce, cf, cg, ch, aQ, ci, cj, ck, cl, cm, aR, B, C, aS int32
	var aT, aU, cn, co, cp, cq, cr, cs, k, ct, aV, cu, as, cv, cw, cx int32
	var cy, cz, W, X, H, I, Y, Z, J, aW, cA, cB, cC, s, f, D int32
	var t, u, v, o, l, cD, cE, aa, aX, cF, cG, aY, cH, aZ, cI, a0 int32
	var a1, a2, cJ, cK, ab, a3, cL, cM, a4, cN, a5, cO, a6, a7, a8, ac int32
	var cP, ad, ae, a9, ba, af, at, K, cQ, cR, L, bb, ag, cS, cT, bc int32
	var bd, cU, E, be, cV, cW, bf, bg, bh, bi, bj, ah, cX, au, bk, bl int32
	var av, bm, cY, bn, cZ, bo, c0, aw, c1, ai, ax, c2, c3, ay, c4, c5 int32
	var aj, c6, c7, az, bp, aA, bq, c, e, br, aB, bs, bt, bu, bv, aC int32
	var bw, bx, by, bz, N, c8, w, g, c9, da, bA, bB, bC, bD, aD, bE int32
	var bF, bG, bH, db, dc, dd, d, bI, bJ, aE, bK, bL, de, df, bM, bN int32
	var bO, bP, aF, bQ, bR, bS, bT, bU, aG, bV, bW, bX, aH, bY, bZ, ak int32
	var dg, x, dh, di, dj, y, dk, b0, dl, b1, O, b2, b3, b4, b5, b6 int32
	var b7, aI, dm, al, b8, b9, n, b int32
	_, _, _, _, _, _ = ch, cm, cr, cz, c6, dd
	ca = m.G0
	h = ca - 96
	m.G0 = h
	if l3 == 0 {
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = cb + l2
k:
	p = 0
	z = Fn4625(m, l1, l2, p, l3, 19911272, p, p, p, p, h+64)
	a = m.M
	if z == p {
		b = p
		goto a
	}
	if F == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am != 0 {
		goto J
	}
	G = 19619644
	ao = F
K:
	ap = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ap != 0 {
		goto L
	}
	Q = 19619644
	aq = ao
M:
	R = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if R == 0 {
		aN = aq
		goto m
	}
	aM = aq + -1
	if aM != 0 {
		aN = aM
		goto m
	}
	S = Q
	T = G
	U = 19619644
	V = R
e:
	i = S
	j = T
	q = U
	r = 19619644
	A = V
N:
	if j == 19619644 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if cd&16 != 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = Fn4454(m, cg, 16833449, h)
	a = m.M
	b = cf
a:
	m.G0 = h + 96
	return b
d:
	if u != 19619644 {
		goto O
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(l0+48))))
	a1 = cD
P:
	a2 = base.B2i32(a1 != 0)
Q:
	if v != 19619644 {
		goto R
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+49))))
	a7 = cJ
S:
	a8 = base.B2i32(a7 != 0)
T:
	ac = 0
	cP = m.G0
	ad = cP - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = l0
	ae = Fn920(m, 19712252, ad+12, -2147483647, ac)
	a = m.M
	if ae != 0 {
		goto U
	}
	af = -1
f:
	m.G0 = ad + 16
	if 0 <= af {
		goto V
	}
	b = 0
	goto a
o:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	Fn4467(m, cC, 16932677)
	a = m.M
	b = 0
	goto a
g:
	aW = 0
	if H|(I|J) != 1 {
		s = W
		f = X
		D = H
		t = I
		u = Y
		v = Z
		o = J
		l = aW
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if cA == 0 {
		s = W
		f = X
		D = H
		t = I
		u = Y
		v = Z
		o = J
		l = aW
		goto d
	}
	goto o
p:
	cc = *(*int32)(unsafe.Add(a, uint32(z+16)))
	i = Q
	j = G
	q = aO
	r = cc
	A = R
	goto N
J:
	aJ = F + -1
	if aJ != 0 {
		G = am
		ao = aJ
		goto K
	}
	aK = 19619644
	S = aK
	T = am
	U = aK
	V = 0
	goto e
l:
	P = 19619644
	an = 0
	W = P
	X = P
	H = an
	I = an
	Y = P
	Z = P
	J = an
	goto g
I:
	if l1 == 0 {
		F = l2
		goto k
	}
	if l2 == 0 {
		goto l
	}
	F = l2
	goto k
L:
	aL = ao + -1
	if aL != 0 {
		Q = ap
		aq = aL
		goto M
	}
	S = ap
	T = G
	U = 19619644
	V = 0
	goto e
m:
	ar = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ar == 0 {
		aO = 19619644
		goto p
	}
	if 2 <= uint32(aN) {
		aO = ar
		goto p
	}
	S = Q
	T = G
	U = ar
	V = R
	goto e
n:
	if i == 19619644 {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if ci&16 == 0 {
		cj = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = cj
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[8]))
		cm = Fn4454(m, cl, 16833389, h+16)
		a = m.M
		b = ck
		goto a
	}
W:
	aR = 19619644
	B = base.B2i32(j != aR)
	C = base.B2i32(i != aR)
	aS = 0
	aT = base.B2i32(A != aS)
	if A == aS {
		W = i
		X = j
		H = aT
		I = B
		Y = q
		Z = r
		J = C
		goto g
	}
	if A == 19619644 {
		W = i
		X = j
		H = aT
		I = B
		Y = q
		Z = r
		J = C
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if cn&16 == 0 {
		co = *(*int32)(unsafe.Add(a, uint32(aU+12)))
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = co
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[8]))
		cr = Fn4454(m, cq, 16833511, h+32)
		a = m.M
		b = cp
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if cs != 0 {
		goto o
	}
	k = Fn3380(m, A, 0)
	a = m.M
	if k == 0 {
		b = 0
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ct {
	case 0:
		s = i
		f = j
		D = 1
		t = B
		u = q
		v = r
		o = C
		l = k
		goto d
	default:
	case 10:
		goto X
	case 13:
		goto Y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = k
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = Fn4454(m, cy, 16834924, h+48)
	a = m.M
	b = cx
	goto a
Y:
	as = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k+as))))
	switch cv {
	case 0:
		s = i
		f = j
		D = as
		t = B
		u = q
		v = r
		o = C
		l = k
		goto d
	default:
		goto h
	case 10:
		goto Z
	}
X:
	aV = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV))))
	if cu != 0 {
		goto h
	}
	s = i
	f = j
	D = aV
	t = B
	u = q
	v = r
	o = C
	l = k
	goto d
Z:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if cw == 0 {
		s = i
		f = j
		D = as
		t = B
		u = q
		v = r
		o = C
		l = k
		goto d
	}
	goto h
O:
	cE = m.G0
	aa = cE - 16
	m.G0 = aa
	aX = Fn1789(m, u, aa+12)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if cF == 0 {
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cG, 16876685)
	a = m.M
aa:
	m.G0 = aa + 16
	if aX != -1 {
		a1 = aX
		goto P
	}
	aY = 0
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if aZ == aY {
		a0 = aY
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = cI
ab:
	if a0 != 0 {
		b = 0
		goto a
	}
	a2 = 1
	goto Q
R:
	cK = m.G0
	ab = cK - 16
	m.G0 = ab
	a3 = Fn1789(m, v, ab+12)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cL == 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cM, 16876685)
	a = m.M
ac:
	m.G0 = ab + 16
	if a3 != -1 {
		a7 = a3
		goto S
	}
	a4 = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cN+88)))
	if a5 == a4 {
		a6 = a4
		goto ad
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = cO
ad:
	if a6 != 0 {
		b = 0
		goto a
	}
	a8 = 1
	goto T
V:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = 0
	if D == 0 {
		goto ae
	}
	at = l0 + 36
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	if l != 0 {
		goto af
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(cQ)
	cR = 257
	*(*uint16)(unsafe.Add(a, uint32(l0+50))) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 0
ah:
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	Fn2323(m, K)
	a = m.M
i:
	bj = 0
ai:
	if 0 <= bj {
		goto q
	}
	b = 0
	goto a
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		af = ac
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if ba != 0 {
		af = ac
		goto f
	}
	Fn2323(m, ae)
	a = m.M
	af = ac
	goto f
r:
	*(*uint8)(unsafe.Add(a, uint32(l0+49))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l0+48))) = uint8(a2)
	b = 19619644
	goto a
q:
	if t != 0 {
		goto aj
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if o != 0 {
		au = s
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	au = cX
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bk {
		c = au
		e = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk + 1
	c = au
	e = ah
s:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
al:
	aB = Fn3380(m, e, 0)
	a = m.M
	if aB != 0 {
		goto am
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto t
	}
	Fn2323(m, e)
	a = m.M
t:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu <= 1073741823 {
		goto an
	}
	b = 0
	goto a
ae:
	if t|o != 1 {
		goto r
	}
	goto q
af:
	L = Fn3310(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = L
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = K
		bj = -1
		goto ai
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+51))) = uint8(ag)
	cS = base.B2i32(bb == ag)
	*(*uint8)(unsafe.Add(a, uint32(l0+50))) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(base.B2i32(cT != ag))
	if bb == ag {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if bc&32 == 0 {
		goto ao
	}
	if bc&64 != 0 {
		goto ap
	}
	bd = 28
aq:
	E = L + bd
ar:
	be = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(be))) = E
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cV != 10 {
		bg = E
		goto as
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cW != 0 {
		goto at
	}
	bf = 0
au:
	bg = bf
as:
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	goto ah
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	E = cU
	goto ar
ap:
	bd = 20
	goto aq
at:
	bf = E
	goto au
aj:
	bl = 16905258
	av = 0
	bm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bm&64 == av {
		aw = av
		goto u
	}
	cY = Fn9540(m, bl)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if cY != bn {
		aw = av
		goto u
	}
	if bm&32 == 0 {
		goto av
	}
	bo = f + 20
aw:
	c0 = Fn9530(m, bo, bl, bn)
	a = m.M
	aw = base.B2i32(c0 == 0)
u:
	if aw == 0 {
		goto ax
	}
	c1 = m.G0
	ai = c1 - 16
	m.G0 = ai
	ax = Fn9399(m, 14)
	a = m.M
	if ax == 0 {
		goto ay
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c2 != 0 {
		goto az
	}
ay:
	c3 = Fn2583(m, 17480116)
	a = m.M
	aj = c3
aA:
	if aj != 0 {
		goto aB
	}
aC:
	c6 = Fn4493(m)
	a = m.M
	az = 0
aD:
	m.G0 = ai + 16
	if az != 0 {
		aA = az
		goto j
	}
	b = 0
	goto a
j:
	if o != 0 {
		goto aE
	}
	bq = 19722160
aF:
	c = bq
	e = aA
	goto s
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		aA = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
	aA = f
	goto j
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bo = cZ
	goto aw
aB:
	c7 = Fn3305(m, aj, -1)
	a = m.M
	Fn2578(m, aj)
	a = m.M
	az = c7
	goto aD
az:
	ay = 0
	c4 = Fn5818(m, ax, ai+12, ay, ay, 2)
	a = m.M
	if c4 < ay {
		goto aC
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = c5
	goto aA
aE:
	bq = s
	goto aF
aG:
	N = 0
	c8 = m.G0
	w = c8 - 32
	m.G0 = w
	g = Fn4105(m, aB)
	a = m.M
	if g == N {
		d = N
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if c9 != 19637168 {
		goto aH
	}
	d = g
b:
	m.G0 = w + 32
	if d != 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto v
	}
	Fn2323(m, e)
	a = m.M
v:
	aE = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		b = aE
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		b = aE
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = aE
	goto a
w:
	Fn2323(m, c)
	a = m.M
	b = 0
	goto a
am:
	aC = Fn3380(m, c, 0)
	a = m.M
	if aC != 0 {
		goto aG
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto x
	}
	Fn2323(m, e)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aJ
	}
	b = 0
	goto a
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		goto w
	}
	b = 0
	goto a
aJ:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz == 0 {
		goto w
	}
	b = 0
	goto a
aI:
	de = Fn8089(m, l0, d, aC)
	a = m.M
	if de != 0 {
		goto aK
	}
	df = Fn8090(m, l0, d, aC)
	a = m.M
	if df == 0 {
		goto aL
	}
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto y
	}
	Fn2323(m, d)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto z
	}
	Fn2323(m, e)
	a = m.M
z:
	aF = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		b = aF
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		b = aF
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = aF
	goto a
aH:
	da = Fn2340(m, g, 19705204, w+28)
	a = m.M
	if -1 < da {
		goto aM
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = N
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = N
		goto b
	}
	Fn2323(m, g)
	a = m.M
	d = N
	goto b
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bC == 0 {
		d = g
		goto b
	}
	bD = Fn2345(m, bC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bF
	if bF != 0 {
		goto A
	}
	Fn2323(m, aD)
	a = m.M
A:
	if !(bD <= 0) {
		d = g
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto B
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto B
	}
	Fn2323(m, g)
	a = m.M
B:
	if bD != 0 {
		d = 0
		goto b
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	dd = Fn4454(m, dc, 16880572, w)
	a = m.M
	d = db
	goto b
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto C
	}
	Fn2323(m, d)
	a = m.M
C:
	bU = l0 + 24
	aG = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bV {
		goto D
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW
	if bW != 0 {
		goto D
	}
	Fn2323(m, aG)
	a = m.M
D:
	bX = l0 + 40
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = c
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ
	if bZ != 0 {
		goto E
	}
	Fn2323(m, aH)
	a = m.M
E:
	ak = 0
	dg = m.G0
	x = dg - 16
	m.G0 = x
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if dh == ak {
		n = ak
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if di == 0 {
		n = ak
		goto c
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(dj)
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y != 0 {
		goto aN
	}
	dk = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dk < dl {
		goto aO
	}
	Fn4467(m, b0, 16798682)
	a = m.M
	n = -1
c:
	m.G0 = x + 16
	if n < 0 {
		b = ak
		goto a
	}
	goto r
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	O = Fn920(m, 19722660, x+4, -2147483647, 0)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto F
	}
	Fn2323(m, y)
	a = m.M
F:
	if O != 0 {
		goto aQ
	}
	n = -1
	goto c
aO:
	Fn4467(m, b0, 16930704)
	a = m.M
	n = -1
	goto c
aQ:
	b4 = Fn2344(m, O, 19674560, 2)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto G
	}
	Fn2323(m, O)
	a = m.M
G:
	b7 = 0
	if !(b7 <= b4) {
		n = -1
		goto c
	}
	if b4 != 0 {
		n = b7
		goto c
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(aI)
	dm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19674560
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dm
	al = Fn920(m, 19721116, x+8, -2147483646, aI)
	a = m.M
	if al == aI {
		n = -1
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b9
	if b9 != 0 {
		goto H
	}
	Fn2323(m, al)
	a = m.M
H:
	n = 0
	goto c
}
func Fn8099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b3, f, b4, b5, b6, j, b7, b8, b9, aj, ca, ak, cb, cc, cd, ce int32
	var cf, cg, ch, ci, al, cj, k, ck, cl, am, r, an, ao, ap, aq, ar int32
	var as, at, cm, cn, co, s, au, cp, av, P, aw, ax, cq, cr, ay, az int32
	var aA, cs, ct, cu, aB, d, cv, cw, cx, x, Q, aC, aD, aE, R, aF int32
	var S, aG, aH, cy, aI, aJ, aK, aL, aM, cz, aN, aO, aP, cA, cB, t int32
	var y, aQ, cC, cD, cE, l, cF, cG, cH, cI, cJ, cK, cL, z, aR, aS int32
	var n, aT, aU, aV, cM, T, o, aW, aX, aY, U, aZ, V, a0, a1, cN int32
	var a2, a3, a4, a5, a6, cO, W, X, a7, cP, cQ, e, Y, a8, u, cR int32
	var cS, cT, a9, cU, Z, cV, cW, cX, b, ba, bb, g, bc, cY, cZ, aa int32
	var c0, c1, bd, be, ab, c2, c3, c4, bf, bg, bh, p, c5, ac, bi, A int32
	var B, c6, c7, bj, h, bk, bl, bm, c8, bn, bo, bp, bq, br, ad, bs int32
	var c9, bt, da, C, bu, bv, bw, bx, db, dc, dd, by, de, bz, ae, df int32
	var dg, af, D, bA, bB, bC, dh, bD, bE, bF, di, dj, dk, i, dl, bG int32
	var dm, bH, E, dn, F, G, bI, bJ, H, bK, bL, bM, bN, do, bO, bP int32
	var I, bQ, bR, J, bS, bT, bU, ag, K, bV, bW, dp, L, N, dq, dr int32
	var v, ds, bX, O, bY, bZ, q, dt, b0, b1, ah, ai, b2, w, c int32
	_, _, _, _, _ = ca, cK, c1, ds, dt
	b3 = m.G0
	f = b3 - 32
	m.G0 = f
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+87))))
	if b5&16 != 0 {
		goto G
	}
	b6 = m.G0
	j = b6 - 16
	m.G0 = j
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 19619644 {
		goto H
	}
	aj = 16896318
I:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(j))) = 16889865
	ca = Fn4454(m, b7, 16823403, j)
	a = m.M
	m.G0 = j + 16
	c = 0
a:
	m.G0 = f + 32
	return c
G:
	ak = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak < cb {
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cc, 16798682)
	a = m.M
	c = ak
	goto a
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aj = b9
	goto I
J:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cd != 0 {
		ce = 0
		cf = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, cf, 16930704)
		a = m.M
		c = ce
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+60)))
	if cg != ci {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if al == 0 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, uint32(al+8)))
	at = int32(uint32(cj) >> 31)
M:
	if !(at < 1) {
		cm = 0
		cn = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, cn, 16996673)
		a = m.M
		c = cm
		goto a
	}
N:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if cs != 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	Fn4467(m, cu, 16903563)
	a = m.M
	c = 0
	goto a
K:
	co = m.G0
	s = co - 16
	m.G0 = s
	au = Fn2340(m, l0, 19708364, s+12)
	a = m.M
	if au < 1 {
		ay = au
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = Fn2345(m, cp)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	if ax != 0 {
		goto m
	}
	Fn2323(m, P)
	a = m.M
m:
	if av < 1 {
		ay = av
		goto l
	}
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, cr, 16996673)
	a = m.M
	aA = cq
P:
	m.G0 = s + 16
	if aA != 0 {
		goto N
	}
	c = 0
	goto a
L:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k == 0 {
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, cl, 16930704)
		a = m.M
		c = ck
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
Q:
	r = Fn2349(m, k, 19708364)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto n
	}
	Fn2323(m, k)
	a = m.M
n:
	if r == 0 {
		c = 0
		goto a
	}
	ap = Fn2345(m, r)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto o
	}
	Fn2323(m, r)
	a = m.M
o:
	as = 0
	if ap < as {
		c = as
		goto a
	}
	at = ap
	goto M
l:
	if ay != 0 {
		goto R
	}
	az = 19619644
S:
	aA = az
	goto P
R:
	az = 0
	goto S
O:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB + 1
T:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52))))
	if cv == 0 {
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if cw != 0 {
		goto V
	}
U:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	if cx == 0 {
		goto W
	}
V:
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q < d {
		R = Q
		goto p
	}
	if d <= -1 {
		goto X
	}
	R = d
p:
	aF = R - x
	if 1 <= aF {
		goto Y
	}
	aM = -1
Z:
	if aM == -1 {
		goto aa
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52))))
	if cz == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if aN == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 17038673
	aO = 16
	aP = f + aO
	cA = 0
	cB = m.G0
	t = cB - aO
	m.G0 = t
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == cA {
		goto ab
	}
	l = Fn2349(m, l1, 19720036)
	a = m.M
	if l != 0 {
		goto ac
	}
	n = 0
b:
	m.G0 = t + 16
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	if aU != 0 {
		goto r
	}
	Fn2323(m, l1)
	a = m.M
r:
	if n != 0 {
		a7 = n
		goto s
	}
	c = 0
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if u == 0 {
		goto ad
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cR&64 == 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cT < cS {
		goto f
	}
	if u == 3921 {
		goto u
	}
	if u == 3922 {
		goto u
	}
	if u != 3923 {
		goto f
	}
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		Z = e
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
	Z = e
v:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(cV)
	b = Z
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto w
	}
	Fn2323(m, e)
	a = m.M
w:
	g = 0
	if b == g {
		c = g
		goto a
	}
	if b == e {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if cY&8 != 0 {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	aa = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	c1 = Fn4454(m, c0, 17023326, f)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		c = aa
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		c = aa
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = aa
	goto a
s:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+49))))
	e = a7
	Y = base.B2i32(cP != 0)
	a8 = cQ
	goto t
q:
	a7 = l1
	goto s
g:
	e = l1
	Y = W
	a8 = X
	goto t
W:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+49))))
	W = 0
	X = cO
	goto g
aa:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+49))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
	if cM == 0 {
		W = x
		X = aV
		goto g
	}
	T = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o < o {
		U = o
		goto y
	}
	if o <= -1 {
		goto af
	}
	U = o
y:
	aZ = U - T
	if 1 <= aZ {
		goto ag
	}
	a6 = -1
ah:
	W = base.B2i32(a6 != -1)
	X = aV
	goto g
X:
	aC = Q + d
	aD = 0
	if aD < aC {
		goto ai
	}
	aE = aD
aj:
	R = aE
	goto p
ai:
	aE = aC
	goto aj
Y:
	S = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aG = int32(uint32(S)>>2) & 7
	if S&32 == 0 {
		goto ak
	}
	if S&64 != 0 {
		goto al
	}
	aH = 28
am:
	aI = l1 + aH
an:
	aJ = -1
	aK = Fn3378(m, aI+aG*x, aG, aF, 10, 1)
	a = m.M
	if aK == aJ {
		goto ao
	}
	aL = aK + x
ap:
	aM = aL
	goto Z
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aI = cy
	goto an
al:
	aH = 20
	goto am
ao:
	aL = aJ
	goto ap
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if aQ == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if cC != 0 {
		n = 0
		goto b
	}
aq:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, y, cE, 16896653)
	a = m.M
	n = cD
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aP
	cF = Fn2373(m, l)
	a = m.M
	if cF != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[8]))
	cK = Fn4459(m, y, cJ, 16904163, t)
	a = m.M
	z = cI
as:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		n = z
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		n = z
		goto b
	}
	Fn2323(m, l)
	a = m.M
	n = z
	goto b
ar:
	cL = Fn910(m, y, l, 16807334, aP)
	a = m.M
	z = cL
	goto as
af:
	aW = o + o
	aX = 0
	if aX < aW {
		goto at
	}
	aY = aX
au:
	U = aY
	goto y
at:
	aY = aW
	goto au
ag:
	V = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	a0 = int32(uint32(V)>>2) & 7
	if V&32 == 0 {
		goto av
	}
	if V&64 != 0 {
		goto aw
	}
	a1 = 28
ax:
	a2 = l1 + a1
ay:
	a3 = -1
	a4 = Fn3378(m, a2+a0*T, a0, aZ, 13, 1)
	a = m.M
	if a4 == a3 {
		goto az
	}
	a5 = a4 + T
aA:
	a6 = a5
	goto ah
av:
	cN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a2 = cN
	goto ay
aw:
	a1 = 20
	goto ax
az:
	a5 = a3
	goto aA
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cW
	cX = Fn920(m, 19710796, f+24, -2147483646, 0)
	a = m.M
	b = cX
	goto ae
f:
	cU = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	Z = cU
	goto v
x:
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ab < c2 {
		goto z
	}
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if c3 == 0 {
		goto z
	}
	c4 = Fn8092(m, l0)
	a = m.M
	if -1 < c4 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		c = g
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	if bg != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
z:
	if ab < 1 {
		goto aC
	}
	bh = l0 + 76
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	if p != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b
c:
	bC = l0 + 80
	dh = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dh + ab
h:
	bF = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Y|(base.B2i32(a8&255 != bF)|base.B2i32(dj <= di)) != 1 {
		goto aE
	}
	dk = Fn8092(m, l0)
	a = m.M
	if dk < 0 {
		c = bF
		goto a
	}
aE:
	if Y == 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 0 {
		goto aF
	}
	dl = 0
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dl < dm {
		goto aG
	}
	Fn4467(m, bG, 16798682)
	a = m.M
B:
	if i != 0 {
		goto aH
	}
	c = 0
	goto a
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	if bE != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
	goto h
aD:
	c5 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if c5 == 19608672 {
		goto aI
	}
	ac = 2
	bi = 0
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	if B == bi {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79]))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80]))) = c7 + -1
	Fn2386(m, B)
	a = m.M
	h = B
aK:
	bk = Fn2580(m, ac, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bk
	if bk != 0 {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto C
	}
	Fn2323(m, h)
	a = m.M
C:
	c8 = Fn4493(m)
	a = m.M
	bn = c8
aM:
	C = bn
aN:
	if C != 0 {
		goto aO
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		c = g
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
aI:
	if b == 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+84)))
	if dd&33554432 == 0 {
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 1
aP:
	de = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bz = p + 8
	ae = *(*int32)(unsafe.Add(a, uint32(bz)))
	if de <= ae {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ae + 1
	df = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(df+ae<<2))) = b
	af = 0
E:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < af {
		goto aR
	}
	if 1073741823 < D {
		c = g
		goto a
	}
	bA = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bx = l0 + 76
	db = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = db
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = b
	*(*int32)(unsafe.Add(a, uint32(bx))) = C
	goto c
aL:
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ad = h + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = ad
	bs = h + -4
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | c9&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ac
	bt = bo + 3824
	da = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = da + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad
	C = h
	goto aN
aJ:
	bj = Fn4588(m, 19608672)
	a = m.M
	if bj == 0 {
		bn = bi
		goto aM
	}
	h = bj
	goto aK
D:
	Fn4503(m, 16937432, 569)
	a = m.M
	af = -1
	goto E
aQ:
	dg = Fn1700(m, p, b)
	a = m.M
	af = dg
	goto E
aR:
	if 1073741823 < D {
		goto c
	}
	bB = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
	goto c
A:
	bN = l0 + 84
	do = *(*int32)(unsafe.Add(a, uint32(bN)))
	if do == 0 {
		goto d
	}
	bO = 0
	bP = l0 + 68
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	if I == bO {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		goto i
	}
	Fn2323(m, I)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(bN)))
	if J == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto d
	}
	Fn2323(m, J)
	a = m.M
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bU == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bU
	ag = 0
	K = Fn920(m, 19720188, f+24, -2147483647, ag)
	a = m.M
	if K == ag {
		c = ag
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto j
	}
	Fn2323(m, K)
	a = m.M
j:
	if 1029 < uint32(d+5) {
		goto aS
	}
	w = d<<4 + 19674560
e:
	c = w
	goto a
aH:
	E = 0
	dn = m.G0
	F = dn - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	G = Fn920(m, 19712252, F+12, -2147483647, E)
	a = m.M
	if G != 0 {
		goto aT
	}
	H = -1
k:
	m.G0 = F + 16
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto F
	}
	Fn2323(m, i)
	a = m.M
F:
	bM = 0
	if H < bM {
		c = bM
		goto a
	}
	goto A
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
aU:
	goto B
aG:
	Fn4467(m, bG, 16930704)
	a = m.M
	goto B
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		H = E
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		H = E
		goto k
	}
	Fn2323(m, G)
	a = m.M
	H = E
	goto k
aS:
	if 2147483646 < uint32(d+1073741823) {
		goto aV
	}
	dp = 0
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	if N == dp {
		goto aW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87]))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88]))) = dr + -1
	Fn2386(m, N)
	a = m.M
	O = N
aX:
	bY = d >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = d ^ bY - bY
	bZ = 8
	*(*int32)(unsafe.Add(a, uint32(O+bZ))) = int32(uint32(d)>>30)&2 | bZ
	w = O
	goto e
aV:
	q = Fn2589(m, 20)
	a = m.M
	if q != 0 {
		goto aY
	}
	dt = Fn4493(m)
	a = m.M
	w = 0
	goto e
aW:
	v = Fn2589(m, 16)
	a = m.M
	if v == 0 {
		ds = Fn4493(m)
		a = m.M
		w = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19610276
	bX = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = bX + 1
aZ:
	Fn2386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	O = v
	goto aX
aY:
	b0 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19610276
	b1 = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < b1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = b1 + 1
a0:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = int32(uint32(d)>>30)&2 | 16
	ah = q + 12
	ai = d ^ b0 - b0
a1:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai & 1073741823
	b2 = int32(uint32(ai) >> 30)
	if b2 != 0 {
		ah = ah + 4
		ai = b2
		goto a1
	}
	w = q
	goto e
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bz, c, b, am, bA, an, ao, ap, aq, T, R, j, y, ar, as, bB int32
	var at, q, bC, bD, r, U, bE, e, V, au, bF, bG, bH, t, z, W int32
	var bI, bJ, av, aw, ax, ay, bK, bL, bM, bN, bO, bP, az, H, aA, aB int32
	var bQ, aC, bR, aD, bS, aE, bT, I, A, J, aF, aG, aH, aI, B, K int32
	var aJ, aK, aL, k, i, l, aM, bU, aN, bV, bW, X, L, aO, aP, aQ int32
	var aR, aS, bX, bY, f, Y, aT, bZ, b0, b1, u, C, Z, b2, b3, aU int32
	var aV, aW, aX, b4, b5, n, b6, b7, b8, b9, aY, N, aZ, a0, a1, ca int32
	var a2, a3, cb, a4, a5, cc, a6, a7, cd, O, o, p, a8, a9, ba, aa int32
	var ce, cf, cg, g, ab, bb, ch, ci, cj, v, D, ac, ck, cl, bc, bd int32
	var be, bf, cm, cn, bg, co, cp, cq, bh, cr, bi, ad, cs, ct, ae, bj int32
	var cu, af, cv, cw, cx, bk, ag, cy, bl, bm, bn, bo, S, P, bp, w int32
	var E, F, cz, cA, h, ah, bq, cB, cC, cD, x, G, ai, cE, cF, br int32
	var bs, bt, bu, cG, cH, bv, cI, cJ, bw int32
	var aj, d, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, s int64
	var ak, cX, cY, cZ, Q, c0, c1, c2, c3, bx, by, al int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bA, bJ, bL, b3, b5, cl, cn, cs, cv, cy, cF, cH
	bz = m.G0
	c = bz - 48
	m.G0 = c
	aj = base.I64_extend_i32_u(l2)
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(d^-1) < uint64(aj) {
		bw = 3
		goto U
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	am = (b + -8) & 255
	if 6 <= uint32(am) {
		goto V
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[144]))))
	cL = base.I64_rem_u_s(d, cK)
	bA = base.B2i32(d == 0)
	if d == 0 {
		goto k
	}
	if cL != 0 {
		goto k
	}
	an = 144
	switch b + -8 {
	default:
		T = 136
	case 1:
		j = an
		y = an
		goto d
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	}
Z:
	switch b + -8 {
	default:
	case 1:
		j = T
		y = 144
		goto d
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	}
	R = 136
j:
	j = T
	y = R
d:
	if uint32(y-j) < uint32(l2) {
		goto ad
	}
	ar = (b + -8) & 255
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	cP = base.I64_rem_u_s(d, cO)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto l
	}
	if cP != 0 {
		goto l
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[144]))))
	at = bB
ae:
	if l2 == 0 {
		goto af
	}
	base.MemoryCopy(m, as+at, l1, l2)
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	al = d + aj
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	bw = 0
U:
	m.G0 = c + 48
	return bw
c:
	cz = base.I32_div_u_s(w, E)
	cA = m.G0
	h = cA - 288
	m.G0 = h
	ah = b + -8
	bq = ah & 255
	if 6 <= uint32(bq) {
		goto ag
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[144]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	cD = base.I32_div_u_s(cz*cB, cC)
	x = 0
	G = l1
	ai = l1
ah:
	if uint32(cD) <= uint32(x) {
		goto ai
	}
	base.MemoryFill(m, h+32, int32(0), int32(256))
	switch ah {
	case 0, 5:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(h))) = 16938329
	cE = *(*int32)(unsafe.Add(a, _consts[118]))
	cF = Fn9489(m, cE, 17035231, h)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = S * P
	w = bp
	E = P
	F = l1 + bp
	goto c
n:
	S = bo
	P = 144
	goto i
o:
	S = bn
	P = 104
	goto i
p:
	S = bm
	P = 72
	goto i
q:
	S = bl
	P = 168
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938329
	cw = *(*int32)(unsafe.Add(a, _consts[118]))
	cx = m.G0
	bk = 16
	ag = cx - bk
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c
	cy = Fn9572(m, cw, 17035231, c)
	a = m.M
	m.G0 = ag + bk
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16938329
	ct = *(*int32)(unsafe.Add(a, _consts[118]))
	ae = 16
	bj = c + ae
	cu = m.G0
	af = cu - ae
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bj
	cv = Fn9572(m, ct, 17035231, bj)
	a = m.M
	m.G0 = af + ae
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16938329
	cq = *(*int32)(unsafe.Add(a, _consts[118]))
	bh = c + 32
	cr = m.G0
	bi = 16
	ad = cr - bi
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bh
	cs = Fn9572(m, cq, 17035231, bh)
	a = m.M
	m.G0 = ad + bi
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	cN = base.I64_rem_u_s(d, cM)
	T = base.I32_wrap_i64(cN)
	goto Z
Y:
	aq = 168
	j = aq
	y = aq
	goto d
X:
	ap = 72
	j = ap
	y = ap
	goto d
W:
	ao = 104
	j = ao
	y = ao
	goto d
ac:
	R = 168
	goto j
ab:
	R = 72
	goto j
aa:
	R = 104
	goto j
ad:
	q = l0 + 1
	if j != 0 {
		goto aq
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(bD)
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	cU = base.I64_rem_u_s(d, cT)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto ar
	}
	if cU == 0 {
		goto as
	}
ar:
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	cW = base.I64_rem_u_s(d, cV)
	if cW == 0 {
		goto r
	}
as:
	bE = m.G0
	e = bE - 288
	m.G0 = e
	V = b + -8
	au = V & 255
	if 6 <= uint32(au) {
		goto at
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[144]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	bH = base.I32_div_u_s(1*bF, bG)
	t = 0
	z = r
	W = r
au:
	if uint32(bH) <= uint32(t) {
		goto av
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch V {
	case 0, 5:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938329
	bI = *(*int32)(unsafe.Add(a, _consts[118]))
	bJ = Fn9489(m, bI, 17035231, e)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[144]))))
	cS = base.I64_rem_u_s(d, cR)
	at = base.I32_wrap_i64(cS)
	goto ae
aq:
	aF = b + -8
	switch aF {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	}
	B = 136 - j
	K = l1 + B
	switch aF {
	default:
	case 1:
		s = 144
		k = B
		i = K
		goto b
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		aK = B
		aL = K
		goto s
	}
	s = 136
	k = B
	i = K
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	cX = base.I64_rem_u_s(d, s)
	aM = (b + -8) & 255
	if d == 0 {
		goto t
	}
	if cX != 0 {
		goto t
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[144]))))
	aN = bU
aH:
	if k == 0 {
		goto aI
	}
	base.MemoryCopy(m, l+aN, l1, k)
aI:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	Q = d + base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(bW)
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	c1 = base.I64_rem_u_s(Q, c0)
	X = base.I32_wrap_i64(int64(uint64(ak) >> 32))
	L = base.I32_wrap_i64(ak)
	if Q == 0 {
		goto aJ
	}
	if c1 == 0 {
		goto aK
	}
aJ:
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	c3 = base.I64_rem_u_s(Q, c2)
	if c3 == 0 {
		goto u
	}
aK:
	aO = L + -8
	if 6 <= uint32(aO&255) {
		goto ap
	}
	aP = 255
	aQ = L & aP
	bx = 150256350695560
	aR = 3
	by = 248
	aS = 248
	bX = base.I32_div_u_s(base.I32_wrap_i64(int64(uint64(bx)>>(uint(base.I64_extend_i32_u(b<<(uint(aR)%32)+-64)&by)%64)))&aS, base.I32_wrap_i64(int64(uint64(bx)>>(uint(base.I64_extend_i32_u(aO<<(uint(aR)%32))&by)%64)))&aS)
	bY = m.G0
	f = bY - 288
	m.G0 = f
	Y = aQ + -8
	aT = Y & aP
	if 6 <= uint32(aT) {
		goto aL
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[144]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[145]))))
	b1 = base.I32_div_u_s(bX*bZ, b0)
	u = 0
	C = l
	Z = l
aM:
	if uint32(b1) <= uint32(u) {
		goto aN
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch Y {
	case 0, 5:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	b2 = *(*int32)(unsafe.Add(a, _consts[118]))
	b3 = Fn9489(m, b2, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	bN = base.I32_rem_u_s(l2, bM)
	if bN != 0 {
		goto aT
	}
	switch b + -8 {
	default:
		az = 136
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	}
aY:
	H = l2 - az
	aA = b + -8
	switch aA {
	default:
	case 1:
		aB = H
		goto v
	case 2:
		aC = H
		goto w
	case 3:
		aD = H
		goto x
	case 4:
		aE = H
		goto y
	}
	I = base.I32_div_u_s(H, int32(136))
	switch aA {
	default:
	case 1:
		bo = I
		goto n
	case 2:
		bn = I
		goto o
	case 3:
		bm = I
		goto p
	case 4:
		bl = I
		goto q
	}
	A = I * 136
	J = l1 + A
	switch b + -8 {
	default:
	case 1:
		w = A
		E = 144
		F = J
		goto c
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	}
	w = A
	E = 136
	F = J
	goto c
av:
	m.G0 = e + 288
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16938329
	bK = *(*int32)(unsafe.Add(a, _consts[118]))
	bL = Fn9489(m, bK, 17035231, e+16)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8797(m, e+32, U)
	a = m.M
	t = t + 1
	z = z + 136
	W = W + 144
	goto au
a2:
	base.MemoryCopy(m, e+32, z, int32(136))
	goto e
z:
	base.MemoryCopy(m, e+32, ay, int32(168))
	goto e
aA:
	ay = r + t*168
	goto z
A:
	base.MemoryCopy(m, e+32, ax, int32(72))
	goto e
az:
	ax = r + t*72
	goto A
B:
	base.MemoryCopy(m, e+32, aw, int32(104))
	goto e
ay:
	aw = r + t*104
	goto B
C:
	base.MemoryCopy(m, e+32, av, int32(144))
	goto e
ax:
	av = W
	goto C
aw:
	switch V {
	default:
		goto a2
	case 1:
		av = r + t*136
		goto C
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
	}
	ay = z
	goto z
a4:
	ax = z
	goto A
a3:
	aw = z
	goto B
y:
	bT = base.I32_div_u_s(aE, int32(168))
	bl = bT
	goto q
aX:
	aE = l2 + -168
	goto y
x:
	bS = base.I32_div_u_s(aD, int32(72))
	bm = bS
	goto p
aW:
	aD = l2 + -72
	goto x
w:
	bR = base.I32_div_u_s(aC, int32(104))
	bn = bR
	goto o
aV:
	aC = l2 + -104
	goto w
v:
	bQ = base.I32_div_u_s(aB, int32(144))
	bo = bQ
	goto n
aU:
	aB = l2 + -144
	goto v
aT:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	bP = base.I32_rem_u_s(l2, bO)
	az = bP
	goto aY
a1:
	w = A
	E = 168
	F = J
	goto c
a0:
	w = A
	E = 72
	F = J
	goto c
aZ:
	w = A
	E = 104
	F = J
	goto c
s:
	s = 168
	k = aK
	i = aL
	goto b
aE:
	aJ = 168 - j
	aK = aJ
	aL = l1 + aJ
	goto s
aD:
	aI = 72 - j
	s = 72
	k = aI
	i = l1 + aI
	goto b
aC:
	aH = 104 - j
	s = 104
	k = aH
	i = l1 + aH
	goto b
aB:
	aG = 144 - j
	s = 144
	k = aG
	i = l1 + aG
	goto b
aG:
	s = 72
	k = B
	i = K
	goto b
aF:
	s = 104
	k = B
	i = K
	goto b
t:
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[144]))))
	cZ = base.I64_rem_u_s(d, cY)
	aN = base.I32_wrap_i64(cZ)
	goto aH
u:
	n = l2 - k
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	b7 = base.I32_rem_u_s(n, b6)
	if b7 != 0 {
		goto D
	}
	if l2 == k {
		goto D
	}
	switch b + -8 {
	default:
		aY = 136
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	}
a9:
	N = n - aY
	aZ = b + -8
	switch aZ {
	default:
	case 1:
		a0 = N
		goto E
	case 2:
		a2 = N
		goto F
	case 3:
		a4 = N
		goto G
	case 4:
		a6 = N
		goto H
	}
	O = base.I32_div_u_s(N, int32(136))
	switch aZ {
	default:
	case 1:
		o = 144
		p = O
		goto a
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	}
	o = 136
	p = O
a:
	a8 = (L + -8) & 255
	if 6 <= uint32(a8) {
		goto ao
	}
	a9 = 255
	ba = L & a9
	aa = o * p
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[144]))))
	cf = base.I32_div_u_s(aa, ce)
	cg = m.G0
	g = cg - 288
	m.G0 = g
	ab = ba + -8
	bb = ab & a9
	if 6 <= uint32(bb) {
		goto bd
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[144]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[145]))))
	cj = base.I32_div_u_s(cf*ch, ci)
	v = 0
	D = i
	ac = i
be:
	if uint32(cj) <= uint32(v) {
		goto bf
	}
	base.MemoryFill(m, g+32, int32(0), int32(256))
	switch ab {
	case 0, 5:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	case 3:
		goto bj
	case 4:
		goto bk
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(g))) = 16938329
	ck = *(*int32)(unsafe.Add(a, _consts[118]))
	cl = Fn9489(m, ck, 17035231, g)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	goto u
aN:
	m.G0 = f + 288
	goto bl
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16938329
	b4 = *(*int32)(unsafe.Add(a, _consts[118]))
	b5 = Fn9489(m, b4, 17035231, f+16)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8797(m, f+32, X)
	a = m.M
	u = u + 1
	C = C + 136
	Z = Z + 144
	goto aM
bm:
	base.MemoryCopy(m, f+32, C, int32(136))
	goto f
I:
	base.MemoryCopy(m, f+32, aX, int32(168))
	goto f
aS:
	aX = l + u*168
	goto I
J:
	base.MemoryCopy(m, f+32, aW, int32(72))
	goto f
aR:
	aW = l + u*72
	goto J
K:
	base.MemoryCopy(m, f+32, aV, int32(104))
	goto f
aQ:
	aV = l + u*104
	goto K
L:
	base.MemoryCopy(m, f+32, aU, int32(144))
	goto f
aP:
	aU = Z
	goto L
aO:
	switch Y {
	default:
		goto bm
	case 1:
		aU = l + u*136
		goto L
	case 2:
		goto bn
	case 3:
		goto bo
	case 4:
	}
	aX = C
	goto I
bo:
	aW = C
	goto J
bn:
	aV = C
	goto K
H:
	a7 = 168
	cd = base.I32_div_u_s(a6, a7)
	o = a7
	p = cd
	goto a
a8:
	a6 = n + -168
	goto H
G:
	a5 = 72
	cc = base.I32_div_u_s(a4, a5)
	o = a5
	p = cc
	goto a
a7:
	a4 = n + -72
	goto G
F:
	a3 = 104
	cb = base.I32_div_u_s(a2, a3)
	o = a3
	p = cb
	goto a
a6:
	a2 = n + -104
	goto F
E:
	a1 = 144
	ca = base.I32_div_u_s(a0, a1)
	o = a1
	p = ca
	goto a
a5:
	a0 = n + -144
	goto E
D:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))))
	b9 = base.I32_rem_u_s(n, b8)
	aY = b9
	goto a9
bc:
	o = 168
	p = O
	goto a
bb:
	o = 72
	p = O
	goto a
ba:
	o = 104
	p = O
	goto a
bp:
	bg = n - aa
	if bg == 0 {
		goto bq
	}
	base.MemoryCopy(m, l, i+aa, bg)
bq:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(cp)
	al = Q + base.I64_extend_i32_u(n)
	goto m
bf:
	m.G0 = g + 288
	goto bp
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16938329
	cm = *(*int32)(unsafe.Add(a, _consts[118]))
	cn = Fn9489(m, cm, 17035231, g+16)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8797(m, g+32, X)
	a = m.M
	v = v + 1
	D = D + 136
	ac = ac + 144
	goto be
br:
	base.MemoryCopy(m, g+32, D, int32(136))
	goto g
M:
	base.MemoryCopy(m, g+32, bf, int32(168))
	goto g
bk:
	bf = i + v*168
	goto M
N:
	base.MemoryCopy(m, g+32, be, int32(72))
	goto g
bj:
	be = i + v*72
	goto N
O:
	base.MemoryCopy(m, g+32, bd, int32(104))
	goto g
bi:
	bd = i + v*104
	goto O
P:
	base.MemoryCopy(m, g+32, bc, int32(144))
	goto g
bh:
	bc = ac
	goto P
bg:
	switch ab {
	default:
		goto br
	case 1:
		bc = i + v*136
		goto P
	case 2:
		goto bs
	case 3:
		goto bt
	case 4:
	}
	bf = D
	goto M
bt:
	be = D
	goto N
bs:
	bd = D
	goto O
bu:
	bv = l2 - w
	if bv == 0 {
		goto bv
	}
	base.MemoryCopy(m, r, F, bv)
bv:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(cJ)
	al = d + aj
	goto m
ai:
	m.G0 = h + 288
	goto bu
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 206
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 16938329
	cG = *(*int32)(unsafe.Add(a, _consts[118]))
	cH = Fn9489(m, cG, 17035231, h+16)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8797(m, h+32, U)
	a = m.M
	x = x + 1
	G = G + 136
	ai = ai + 144
	goto ah
bw:
	base.MemoryCopy(m, h+32, G, int32(136))
	goto h
Q:
	base.MemoryCopy(m, h+32, bu, int32(168))
	goto h
an:
	bu = l1 + x*168
	goto Q
R:
	base.MemoryCopy(m, h+32, bt, int32(72))
	goto h
am:
	bt = l1 + x*72
	goto R
S:
	base.MemoryCopy(m, h+32, bs, int32(104))
	goto h
al:
	bs = l1 + x*104
	goto S
T:
	base.MemoryCopy(m, h+32, br, int32(144))
	goto h
ak:
	br = ai
	goto T
aj:
	switch ah {
	default:
		goto bw
	case 1:
		br = l1 + x*136
		goto T
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
	}
	bu = G
	goto Q
by:
	bt = G
	goto R
bx:
	bs = G
	goto S
}
func Fn8986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aN, b, q, aO, F, G, g, r, s, t, H, k, u, I, h, v int32
	var c, J, K, aP, L, N, O, P, Q, R, e, S, T, U, V, W int32
	var X, Y, Z, aa, w, aQ, j, i, ab, ac, aR, x, aS, aT, y, aU int32
	var f, ad, l, aV, aW, aX, ae, z, aY, aZ, af, ag, ah, ai, n, a0 int32
	var a1, a2, a3, a4, a5, aj, a6, ak, a7, a8, a9, ba, o, bb, bc, bd int32
	var al, be, am, an, bf, ao, bg, bh, bi, ap, A, bj, bk, aq, ar, as int32
	var bl, bm, bn, bo, bp, bq, at, br, au, bs, bt, bu, bv, bw, bx, by int32
	var B, bz, av, bA, bB, bC, bD, bE, bF, aw, bG, ax, bH, bI, bJ, bK int32
	var ay, C, bL, bM, az, aA, aB, bN, bO, bP, bQ, bR, bS, aC, bT, aD int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aE, b5, b6, aF, b7 int32
	var b8, aG, d int32
	var aH, aI, aJ, D, aK, b9, E, p int64
	var aL, ca, aM float32
	_ = aU
	aN = m.G0
	b = aN - 64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	aO = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != aO {
		goto g
	}
	F = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	g = F
	r = l0 + 312
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	s = l0 + 312
	t = l0 + 308
	H = l0 + 80
	k = l0 + 100
	u = l1 + 68
	I = l0 + 164
	h = l0 + 64
	v = l1 + 56
	c = l0 + 636
	J = l0 + 320
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	aP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = m.T0[aP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, K, l3, b+48)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = 1
	Q = L + 4
	if base.B2i32(uint32(Q) < 5)&int32(base.Ui32(int32(29))>>(uint(Q&255)%32)) != 0 {
		j = P
		goto c
	}
	if l6 == 2 {
		j = P
		goto c
	}
	R = -1
	e = l0
j:
	S = R + 1
	T = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if T != 0 {
		R = S
		e = T
		goto j
	}
	U = 0
	V = base.B2i32(l6 == U) & base.B2i32(l0 == e)
	if V != 0 {
		goto k
	}
	W = 568
l:
	aH = *(*int64)(unsafe.Add(a, uint32(e+W)))
	X = O - N
	aI = base.I64_extend_i32_s(X)
	if uint64(aI^-1) < uint64(aH) {
		j = U
		goto c
	}
	Y = e + 560
	Z = e + 568
	if V != 0 {
		goto m
	}
	aa = Z
n:
	*(*int64)(unsafe.Add(a, uint32(aa))) = aH + aI
	aJ = *(*int64)(unsafe.Add(a, uint32(Z)))
	D = *(*int64)(unsafe.Add(a, uint32(Y)))
	aK = aJ + D
	if D == 0 {
		goto o
	}
	aL = base.F32_div(base.F32_convert_i64_u(aK), base.F32_convert_i64_u(D))
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(e+584)))
	if uint64(aK) < uint64(b9) {
		w = 1
		goto q
	}
	ca = *(*float32)(unsafe.Add(a, uint32(e+580)))
	w = base.F32_le(aL, ca)
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+576)))
	if uint32(aQ) < 2 {
		j = w
		goto c
	}
	Fn8972(m, e, 17038680)
	a = m.M
	Fn8973(m, e, S, N, O, X, 4873, l6)
	a = m.M
	j = w
c:
	if j != 0 {
		goto r
	}
	i = l0
s:
	ab = *(*int32)(unsafe.Add(a, uint32(i+516)))
	if ab != 0 {
		i = ab
		goto s
	}
	ac = 43
	aR = *(*int32)(unsafe.Add(a, uint32(i+576)))
	if aR == 0 {
		d = ac
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(i+568)))
	p = *(*int64)(unsafe.Add(a, uint32(i+560)))
	if p == 0 {
		goto t
	}
	aM = base.F32_div(base.F32_convert_i64_u(E+p), base.F32_convert_i64_u(p))
u:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(aM)
	x = 16
	*(*int64)(unsafe.Add(a, uint32(b+x))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aS = *(*int32)(unsafe.Add(a, _consts[118]))
	aT = m.G0
	y = aT - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	aU = Fn9572(m, aS, 16832426, b)
	a = m.M
	m.G0 = y + x
	d = ac
a:
	m.G0 = b + 64
	return d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	g = G
	r = G + 4
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	d = 4
	goto a
r:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	switch L + 4 {
	case 0, 3:
		goto w
	default:
	case 2:
		goto x
	case 4:
		goto v
	case 10:
		goto y
	case 11:
		goto z
	case 44:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	d = 23
	goto a
k:
	W = 560
	goto l
m:
	aa = Y
	goto n
o:
	aL = base.F32_div(base.F32_convert_i64_u(aJ+22), float32(22))
	goto p
t:
	aM = base.F32_div(base.F32_convert_i64_u(E+22), float32(22))
	goto u
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch b6 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
E:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	goto i
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, b4, aE, f-aE)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + -1
	goto b
w:
	if l5 != 0 {
		goto G
	}
	d = 20
	goto a
x:
	if l5 != 0 {
		goto H
	}
	d = 6
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(H)))
	if B == 0 {
		goto I
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bz != 0 {
		goto F
	}
	av = f
J:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+52, av, b+60, bB)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + aw
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, bG, ax, bH-ax)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + -1
	if uint32(bD) <= uint32(aw) {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	av = bK
	goto J
z:
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if an == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + ao
	bg = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, bh, b+60, ao)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + -1
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if ad == 0 {
		goto L
	}
	l = l0 + 636
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ad].(func(*base.Module, int32))(m, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + -1
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	*(*int32)(unsafe.Add(a, uint32(l4))) = al
	be = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if be == 2 {
		goto M
	}
	am = 0
N:
	d = am
	goto a
L:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if ae == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if aY != 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 == aZ {
		ag = s
		ah = t
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	ag = af + 4
	ah = af
P:
	ai = l0 + 64
	n = l0 + 636
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, f, b+56, a1)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5 + aj
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[a8].(func(*base.Module, int32, int32, int32))(m, a6, ak, a7-ak)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ba + -1
	if uint32(aj) < uint32(a3) {
		goto Q
	}
	goto d
O:
	o = l0 + 636
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ae].(func(*base.Module, int32, int32, int32))(m, bc, z, f-z)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bd + -1
	goto d
M:
	am = 35
	goto N
K:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bj != 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if l1 == bk {
		ar = t
		as = s
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	ar = aq
	as = aq + 4
e:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, f, b+56, bm)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(as))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + at
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, br, au, bs-au)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + -1
	if uint32(at) < uint32(bo) {
		goto e
	}
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, bx, A, f-A)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = by + -1
	goto b
I:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bL != 0 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if l1 == bM {
		aA = t
		aB = s
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = az
	aB = az + 4
f:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, f, b+56, bO)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + aC
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, bT, aD, bU-aD)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + -1
	if uint32(aC) < uint32(bQ) {
		goto f
	}
	goto b
S:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, bZ, C, f-C)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + -1
	goto b
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b1
	d = 0
	goto a
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b2
	d = 0
	goto a
B:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if b8 == 0 {
		goto E
	}
	d = 23
	goto a
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	d = 35
	goto a
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
	d = 0
	goto a
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, i, aB, aC, aD, aE, Y, H, aF, w, I, Z, J, aG, aH, aI int32
	var aa, ab, q, K, aJ, x, aK, ac, ad, ae, s, y, aL, af, L, ag int32
	var ah, r, aM, aN, ai, aO, aj, N, ak, aP, aQ, al, z, aR, aS, aT int32
	var aU, aV, am, aW, aX, aY, aZ, a0, a1, an, a2, a3, a4, a5, a6, a7 int32
	var ao, a8, a9, ba, bb, h, j, ap, aq, ar, as, at, au, av, aw, b int32
	var c, A, bc, bd, d, B, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, C, e, D, t, bs, bt, ax, ay, az, g, E, u int32
	var bu, bv, k, O, P, bw, bx, by, bz, l, Q, R, bA, bB, bC, bD int32
	var n, S, T, bE, bF, bG, bH, U, V, f, W, X, o, p, aA, F int32
	var G int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	v = 18
	i = l0 + 72
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i+aB))))
	switch aC + -2 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 7:
		goto E
	case 8, 19:
		goto r
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 17:
		goto I
	case 18:
		goto J
	case 20, 22:
		h = v
		j = 1
		goto b
	case 21, 23, 24, 25:
		goto K
	case 28:
		goto L
	case 29:
		goto M
	case 30:
		goto N
	case 33:
		goto O
	case 34:
		goto P
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	return 15
b:
	ap = l1 + j
	aq = l2 - ap
	if aq < 1 {
		F = h
		goto g
	}
	ar = l0 + 352
	as = l0 + 328
	at = l0 + 356
	au = l0 + 332
	av = l0 + 360
	aw = l0 + 336
	b = ap
	c = h
	A = aq
Q:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+bc))))
	switch bd + -5 {
	case 0:
		k = b
		O = c
		P = A
		goto j
	case 1:
		l = b
		Q = c
		R = A
		goto k
	case 2:
		n = b
		S = c
		T = A
		goto l
	default:
		f = b
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		U = b
		V = c
		goto m
	case 10:
		goto R
	case 17, 19, 20, 21, 22:
		W = b
		X = c
		goto n
	case 18:
		goto S
	case 28:
		goto T
	case 29:
		goto U
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
K:
	h = 19
	j = 1
	goto b
D:
	if 4 <= l2-l1 {
		goto V
	}
	return -2
C:
	if 3 <= l2-l1 {
		goto W
	}
	return -2
B:
	if 2 <= l2-l1 {
		goto X
	}
	return -2
I:
	aT = Fn9075(m, l0, l1+1, l2, l3)
	a = m.M
	return aT
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 17
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 21
N:
	al = 1
	z = l1 + al
	if al <= l2-z {
		goto Y
	}
	return -24
M:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 23
A:
	aj = 1
	N = l1 + aj
	ak = l2 - N
	if aj <= ak {
		goto Z
	}
	return -26
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 25
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 38
L:
	aO = Fn9074(m, l0, l1+1, l2, l3)
	a = m.M
	return aO
r:
	af = 1
	L = l1 + af
	ag = l2 - L
	if ag < af {
		G = L
		goto f
	}
	ah = ag
	r = L
aa:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i+aM))))
	switch aN + -9 {
	case 0:
		goto ab
	case 1, 12:
		goto s
	default:
		G = r
		goto f
	}
E:
	if l1+1 != l2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	return -15
z:
	Y = 1
	H = l1 + Y
	if Y <= l2-H {
		goto ac
	}
	return -1
H:
	aE = Fn9071(m, 13, l0, l1+1, l2, l3)
	a = m.M
	return aE
G:
	aD = Fn9071(m, 12, l0, l1+1, l2, l3)
	a = m.M
	return aD
ac:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+aF))))
	if 29 < uint32(w) {
		goto t
	}
	if int32(1)<<(uint(w)%32)&557842656 != 0 {
		goto ad
	}
	if w == 15 {
		goto ae
	}
	if w != 16 {
		goto t
	}
	I = l1 + 2
	Z = -1
	if l2-I < 1 {
		s = Z
		goto h
	}
	J = l0 + 72
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J+aG))))
	switch aH + -20 {
	case 0:
		goto af
	default:
	case 2, 4:
		goto ag
	case 7:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
ai:
	s = 0
h:
	y = s
o:
	return y
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	return 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 29
ae:
	aL = Fn9073(m, l0, l1+2, l2, l3)
	a = m.M
	return aL
ag:
	aa = l1 + 3
	ab = l2 - aa
	if ab < 1 {
		s = Z
		goto h
	}
	q = aa
	K = ab
aj:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(J+aJ))))
	if 30 < uint32(x) {
		goto p
	}
	if int32(1)<<(uint(x)%32)&20971520 != 0 {
		goto ak
	}
	if int32(1)<<(uint(x)%32)&2098688 != 0 {
		goto u
	}
	if x != 30 {
		goto p
	}
	if K == 1 {
		s = -1
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(J+aK))))
	if 30 < uint32(ac) {
		goto u
	}
	if int32(1)<<(uint(ac)%32)&1075840512 != 0 {
		goto p
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	y = 16
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 3
	y = 33
	goto o
ah:
	aI = Fn9077(m, l0, l1+3, l2, l3)
	a = m.M
	y = aI
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	goto ai
ak:
	ad = -1
	ae = K + ad
	if 0 < ae {
		q = q + 1
		K = ae
		goto aj
	}
	s = ad
	goto h
al:
	G = l2
	goto f
s:
	ai = ah + -1
	if 0 < ai {
		ah = ai
		r = r + 1
		goto aa
	}
	goto al
ab:
	if r+1 == l2 {
		G = r
		goto f
	}
	goto s
Z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aP != 93 {
		goto v
	}
	if ak != 1 {
		goto am
	}
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	return 26
am:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if aQ != 62 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 3
	return 34
Y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+aR))))
	switch aS + -9 {
	case 0, 1, 2, 12, 23, 26, 27:
		goto an
	default:
	case 6:
		goto ao
	case 24:
		goto ap
	case 25:
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	return 0
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	return 24
aq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 37
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 35
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 36
X:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aV != 0 {
		goto c
	}
	am = 2
	aW = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aX != 0 {
		h = v
		j = am
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aZ == 0 {
		goto c
	}
	h = 19
	j = am
	goto b
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if a1 != 0 {
		goto c
	}
	an = 3
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if a3 != 0 {
		h = v
		j = an
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if a5 == 0 {
		goto c
	}
	h = 19
	j = an
	goto b
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if a7 != 0 {
		goto c
	}
	ao = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if a9 != 0 {
		h = v
		j = ao
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bb == 0 {
		goto c
	}
	h = 19
	j = ao
	goto b
g:
	return 0 - F
ar:
	F = p
	goto g
d:
	aA = l2 - o
	if 0 < aA {
		b = o
		c = p
		A = aA
		goto Q
	}
	goto ar
n:
	o = W + 1
	p = X
	goto d
as:
	o = g + 1
	p = 19
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	return V
l:
	if 4 <= uint32(T) {
		goto at
	}
	return -2
k:
	if 3 <= uint32(R) {
		goto au
	}
	return -2
j:
	if P != 1 {
		goto av
	}
	return -2
q:
	E = l2 - g
	if 0 < E {
		goto aw
	}
	F = 19
	goto g
ax:
	g = e + 1
	goto q
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = az + 1
	return 30
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay + 1
	return 31
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax + 1
	return 32
i:
	e = b + C
	D = l2 - e
	if 0 < D {
		goto ay
	}
	F = 41
	goto g
R:
	if c == 19 {
		f = b
		goto a
	}
	az = b
	goto w
T:
	if c == 19 {
		f = b
		goto a
	}
	ay = b
	goto x
U:
	if c == 19 {
		f = b
		goto a
	}
	ax = b
	goto y
S:
	d = b + 1
	if c == 18 {
		goto az
	}
	if c != 41 {
		o = d
		p = c
		goto d
	}
	g = d
	goto q
az:
	B = l2 - d
	if !(1 <= B) {
		return -1
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(i+be))))
	switch bf + -5 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
		g = d
		goto q
	case 17, 19, 20, 21, 22:
		C = 2
		goto i
	case 24:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return 0
aC:
	if 4 <= uint32(B) {
		goto aD
	}
	return -2
aB:
	if 3 <= uint32(B) {
		goto aE
	}
	return -2
aA:
	if B == 1 {
		return -2
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bh != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bj == 0 {
		goto e
	}
	C = 3
	goto i
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(at)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bl != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bn == 0 {
		goto e
	}
	C = 4
	goto i
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bp != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw)))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if br == 0 {
		goto e
	}
	C = 5
	goto i
ay:
	t = 41
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i+bs))))
	switch bt + -5 {
	case 0:
		k = e
		O = t
		P = D
		goto j
	case 1:
		l = e
		Q = t
		R = D
		goto k
	case 2:
		n = e
		S = t
		T = D
		goto l
	default:
		f = e
		goto a
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		U = e
		V = t
		goto m
	case 10:
		az = e
		goto w
	case 17, 19, 20, 21, 22:
		W = e
		X = t
		goto n
	case 18:
		goto ax
	case 28:
		ay = e
		goto x
	case 29:
		ax = e
		goto y
	}
aw:
	u = 19
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(i+bu))))
	switch bv + -5 {
	case 0:
		k = g
		O = u
		P = E
		goto j
	case 1:
		l = g
		Q = u
		R = E
		goto k
	case 2:
		n = g
		S = u
		T = E
		goto l
	default:
		f = g
		goto a
	case 4, 5, 6, 15, 16, 25, 27, 30, 31:
		U = g
		V = u
		goto m
	case 17, 19, 20, 21, 22:
		W = g
		X = u
		goto n
	case 18:
		goto as
	}
av:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if bx != 0 {
		f = k
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if bz == 0 {
		f = k
		goto a
	}
	o = k + 2
	p = O
	goto d
au:
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if bB != 0 {
		f = l
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if bD == 0 {
		f = l
		goto a
	}
	o = l + 3
	p = Q
	goto d
at:
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if bF != 0 {
		f = n
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aw)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if bH == 0 {
		f = n
		goto a
	}
	o = n + 4
	p = S
	goto d
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, n, L, a4, a5, a6, a7, ak, a8, al, am, an, N, b, O, A int32
	var P, a9, ba, bb, bc, ao, bd, ap, x, Q, R, be, aq, ar, as, d int32
	var B, S, bf, bg, bh, bi, at, bj, bk, au, av, aw, C, ax, T, bl int32
	var bm, ay, e, bn, bo, az, bp, aA, bq, D, E, aB, aC, aD, i, U int32
	var t, V, br, aE, aF, bs, F, bt, bu, aG, aH, y, W, j, X, bv int32
	var aI, aJ, aK, aL, r, aM, bw, bx, by, aN, aO, G, bz, bA, aP, Y int32
	var k, l, bB, aQ, H, aR, bC, bD, bE, aS, Z, aT, I, z, s, bF int32
	var bG, aU, aV, c, aa, aW, bH, bI, bJ, bK, aX, J, bL, bM, ab, bN int32
	var u, aY, ac, bO, aZ, a0, o, p, v, ad, K, h, bP, bQ, ae, bR int32
	var bS, af, bT, bU, ag, bV, bW, ah, bX, bY, ai, bZ, aj, b0, a1, a2 int32
	var f, g, a3, q int32
	_, _ = bO, b0
	w = -1
	n = l2 - l1
	if !(2 <= n) {
		return -1
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch L + -216 {
	case 0, 1, 2, 3:
		goto r
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto m
	case 39:
		goto F
	default:
	}
	if L == 0 {
		goto G
	}
m:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[146]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7<<5|int32(uint32(ak)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(a8)>>(uint(ak)%32))&1 == 0 {
		goto f
	}
H:
	al = 2
	am = l1 + al
	an = l2 - am
	if an < al {
		q = w
		goto e
	}
	N = l0 + 72
	b = am
	O = an
	A = 0
I:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch P + -216 {
	case 0, 1, 2, 3:
		goto s
	case 4, 5, 6, 7:
		e = b
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto n
	case 39:
		goto J
	default:
	}
	if P == 0 {
		goto K
	}
n:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[148]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<5|int32(uint32(ao)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bd)>>(uint(ao)%32))&1 == 0 {
		e = b
		goto a
	}
	D = 2
	E = A
o:
	aB = b + D
	aC = l2 - aB
	if 1 < aC {
		b = aB
		O = aC
		A = E
		goto I
	}
	q = w
e:
	return q
h:
	q = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto h
L:
	if n != 2 {
		goto f
	}
	return -2
r:
	if 4 <= uint32(n) {
		goto f
	}
	return -2
M:
	aQ = 2
	H = l1 + aQ
	if l2-H < aQ {
		q = -1
		goto e
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if aR != 0 {
		goto N
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bC+72))))
	aT = bD
O:
	switch aT&255 + -20 {
	case 0:
		goto P
	default:
	case 7:
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	goto h
R:
	bB = Fn9110(m, l0, l1+2, l2, l3)
	a = m.M
	return bB
S:
	aD = 2
	i = l1 + aD
	U = l2 - i
	if aD <= U {
		goto T
	}
	return -1
G:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a5+72))))
	switch a6 + -5 {
	default:
		goto f
	case 1:
		goto L
	case 2:
		goto r
	case 10:
		goto R
	case 11:
		goto M
	case 12:
		goto S
	case 17, 19:
		goto H
	case 24:
		goto m
	}
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(a4) <= 253 {
		goto m
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	goto h
t:
	if 4 <= uint32(Q) {
		goto g
	}
	return -2
U:
	if Q != 2 {
		goto g
	}
	return -2
j:
	az = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[146]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<5|int32(uint32(aA)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bq)>>(uint(aA)%32))&az == 0 {
		goto g
	}
	D = 4
	E = az
	goto o
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N+bn))))
	switch bo + -5 {
	default:
		goto g
	case 1:
		goto U
	case 2:
		goto t
	case 17, 19:
		D = 4
		E = 1
		goto o
	case 24:
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto h
u:
	ax = 2
	T = C + ax
	if l2-T < ax {
		q = -1
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	if bl != 0 {
		goto W
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bm == 62 {
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	goto h
v:
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = av + aw
	return aw
Y:
	aq = 2
	ar = b + aq
	as = l2 - ar
	if as < aq {
		q = w
		goto e
	}
	d = ar
	B = as
Z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if S == 0 {
		goto aa
	}
	switch S + -216 {
	case 0, 1, 2, 3:
		goto w
	case 4, 5, 6, 7:
		e = d
		goto a
	default:
	case 39:
		goto ab
	}
x:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[146]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<5|int32(uint32(at)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bj)>>(uint(at)%32))&1 == 0 {
		e = d
		goto a
	}
ac:
	bk = Fn9132(m, l0, d+2, l2, l3)
	a = m.M
	return bk
ad:
	if A != 0 {
		e = b
		goto a
	}
	ap = 2
	x = b + ap
	Q = l2 - x
	if Q < ap {
		q = w
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	switch R + -216 {
	case 0, 1, 2, 3:
		goto t
	case 4, 5, 6, 7:
		goto g
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto ae
	default:
	}
	if R == 0 {
		goto V
	}
	goto j
s:
	if 4 <= uint32(O) {
		e = b
		goto a
	}
	return -2
af:
	if O != 2 {
		e = b
		goto a
	}
	return -2
K:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(N+ba))))
	switch bb + -5 {
	default:
		e = b
		goto a
	case 1:
		goto af
	case 2:
		goto s
	case 4, 5, 16:
		goto Y
	case 6:
		av = b
		goto v
	case 12:
		C = b
		goto u
	case 17, 19, 20, 21, 22:
		D = 2
		E = A
		goto o
	case 18:
		goto ad
	case 24:
		goto n
	}
J:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(a9) <= 253 {
		goto n
	}
	e = b
	goto a
ae:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(be) <= 253 {
		goto j
	}
	goto g
ag:
	au = B + -2
	if 1 < au {
		d = d + 2
		B = au
		goto Z
	}
	q = w
	goto e
w:
	if 4 <= uint32(B) {
		e = d
		goto a
	}
	return -2
ah:
	if B != 2 {
		e = d
		goto a
	}
	return -2
ab:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 253 < uint32(bh) {
		e = d
		goto a
	}
	goto x
aa:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N+bf))))
	switch bg + -5 {
	default:
		e = d
		goto a
	case 1:
		goto ah
	case 2:
		goto w
	case 4, 5, 16:
		goto ag
	case 6:
		av = d
		goto v
	case 12:
		C = d
		goto u
	case 17, 19:
		goto ac
	case 24:
		goto x
	}
X:
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = C + ay
	return ay
T:
	t = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch V + -216 {
	case 0, 1, 2, 3:
		goto y
	case 4, 5, 6, 7:
		k = i
		l = t
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto ai
	case 39:
		goto aj
	default:
	}
	if V == 0 {
		goto ak
	}
ai:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = br
z:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[146]))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<5|int32(uint32(F)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bu)>>(uint(F)%32))&1 == 0 {
		k = i
		l = t
		goto c
	}
al:
	aG = -4
	if 2 <= n+aG {
		goto am
	}
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return l
an:
	if U != 2 {
		k = i
		l = t
		goto c
	}
	return -2
y:
	if 4 <= uint32(U) {
		k = i
		l = t
		goto c
	}
	return -2
ak:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aF+72))))
	switch bs + -6 {
	case 0:
		goto an
	case 1:
		goto y
	default:
		k = i
		l = t
		goto c
	case 16, 18:
		goto al
	case 23:
		F = aF
		goto z
	}
aj:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 253 < uint32(aE) {
		k = i
		l = t
		goto c
	}
	F = aE
	goto z
am:
	aH = l0 + 72
	y = 0
	W = aG
ao:
	j = l1 + y
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	switch X + -216 {
	case 0, 1, 2, 3:
		goto A
	case 4, 5, 6, 7:
		goto k
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto ap
	case 39:
		goto aq
	default:
	}
	if X == 0 {
		goto ar
	}
ap:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	G = bv
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[148]))))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<5|int32(uint32(G)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bA)>>(uint(G)%32))&1 == 0 {
		goto k
	}
as:
	aP = W + -2
	if 1 < n+aP {
		y = y + 2
		W = aP
		goto ao
	}
	return -1
p:
	k = Y
	l = 0
	goto c
k:
	Y = j + 4
	goto p
aq:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if 253 < uint32(aO) {
		goto k
	}
	G = aO
	goto B
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 6
	return 5
au:
	aK = n - y + -6
	if 2 <= aK {
		goto av
	}
	return -1
A:
	if uint32(n+W) < 4 {
		goto aw
	}
	Y = j + 4
	goto p
ar:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH+aI))))
	if uint32(aJ+-22) < 6 {
		goto as
	}
	switch aJ + -6 {
	case 0:
	case 1:
		goto A
	default:
		goto k
	case 3, 4, 15:
		goto au
	case 5:
		goto at
	case 23:
		G = aI
		goto B
	}
	if n+-6 != y {
		Y = j + 4
		goto p
	}
	return -2
aw:
	return -2
av:
	aL = aK
	r = j + 6
ax:
	aM = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if bw != 0 {
		k = r
		l = aM
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH+bx))))
	switch by + -9 {
	case 0, 1, 12:
		goto ay
	case 2:
		goto az
	default:
		k = r
		l = aM
		goto c
	}
aA:
	return -1
ay:
	aN = aL + -2
	if 1 < aN {
		aL = aN
		r = r + 2
		goto ax
	}
	goto aA
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 2
	return 5
N:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	switch aR + 40 {
	case 0, 1, 2, 3:
		aS = 7
		goto aB
	case 4, 5, 6, 7:
		goto aC
	default:
	case 39:
		goto aD
	}
aE:
	aS = 29
aB:
	Z = aS
C:
	aT = Z
	goto O
aD:
	if uint32(bE) <= 4294967293 {
		goto aE
	}
	Z = 0
	goto C
aC:
	Z = 8
	goto C
P:
	K = l1 + 4
	if l2-K < 12 {
		a3 = -1
		goto aF
	}
	h = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if bP != 0 {
		f = K
		g = h
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bQ != 67 {
		f = K
		g = h
		goto b
	}
	ae = l1 + 6
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if bR == 0 {
		goto aG
	}
	f = ae
	g = h
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	a3 = g
aF:
	return a3
Q:
	I = l1 + 4
	z = -1
	if l2-I < 2 {
		v = z
		goto i
	}
	s = 0
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if bF != 0 {
		o = I
		p = s
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bG != 45 {
		o = I
		p = s
		goto d
	}
	aU = l1 + 6
	aV = l2 - aU
	if aV < 2 {
		v = z
		goto i
	}
	c = aU
	aa = aV
aH:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch aW + -216 {
	case 0, 1, 2, 3:
		goto D
	case 4, 5, 6, 7:
		o = c
		p = s
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto q
	case 39:
		goto aI
	default:
	}
	if aW != 0 {
		goto q
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+bI))))
	switch bJ {
	case 0, 1, 8:
		o = c
		p = s
		goto d
	default:
	case 6:
		goto aJ
	case 7:
		goto D
	case 27:
		goto aK
	}
q:
	u = c + 2
l:
	aY = l2 - u
	if 1 < aY {
		c = u
		aa = aY
		goto aH
	}
	v = z
i:
	ad = v
E:
	return ad
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	v = p
	goto i
aL:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bO = base.B2i32(ac == 62)
	if ac == 62 {
		goto aM
	}
	aZ = ab
aN:
	if ac == 62 {
		goto aO
	}
	a0 = 0
aP:
	o = aZ
	p = a0
	goto d
aK:
	aX = 2
	J = c + aX
	if l2-J < aX {
		v = z
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if bL != 0 {
		u = J
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bM != 45 {
		u = J
		goto l
	}
	ab = c + 4
	if l2-ab < 2 {
		v = z
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if bN == 0 {
		goto aL
	}
	o = ab
	p = s
	goto d
D:
	if 4 <= uint32(aa) {
		goto aQ
	}
	ad = -2
	goto E
aI:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(bH) <= 253 {
		goto q
	}
	o = c
	p = s
	goto d
aJ:
	if aa == 2 {
		ad = -2
		goto E
	}
	u = c + 3
	goto l
aQ:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if bK&252 != 220 {
		o = c
		p = s
		goto d
	}
	u = c + 4
	goto l
aM:
	aZ = c + 6
	goto aN
aO:
	a0 = 13
	goto aP
aG:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bS != 68 {
		f = ae
		g = h
		goto b
	}
	af = l1 + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	if bT != 0 {
		f = af
		g = h
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bU != 65 {
		f = af
		g = h
		goto b
	}
	ag = l1 + 10
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	if bV != 0 {
		f = ag
		g = h
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bW != 84 {
		f = ag
		g = h
		goto b
	}
	ah = l1 + 12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	if bX != 0 {
		f = ah
		g = h
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bY != 65 {
		f = ah
		g = h
		goto b
	}
	ai = l1 + 14
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	if bZ != 0 {
		f = ai
		g = h
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	b0 = base.B2i32(aj == 91)
	if aj == 91 {
		goto aR
	}
	a1 = 0
aS:
	if aj == 91 {
		goto aT
	}
	a2 = ai
aU:
	f = a2
	g = a1
	goto b
aR:
	a1 = 8
	goto aS
aT:
	a2 = l1 + 16
	goto aU
}
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, l, K, a8, a9, ba, bb, ak, al, bc, am, an, ao, L, b, N int32
	var z, O, bd, be, bf, bg, ap, aq, bh, ar, P, Q, R, bi, as, at int32
	var au, d, A, S, bj, bk, bl, bm, av, aw, bn, bo, ax, ay, az, B int32
	var aA, T, bp, bq, aB, e, br, bs, aC, bt, aD, aE, bu, C, D, aF int32
	var aG, aH, n, U, t, V, bv, aI, aJ, bw, E, bx, by, aK, aL, x int32
	var W, i, X, bz, aM, aN, aO, aP, r, aQ, bA, bB, bC, aR, aS, F int32
	var bD, bE, aT, Y, j, k, bF, aU, Z, aV, bG, bH, bI, aW, aa, aX int32
	var G, y, s, bJ, bK, aY, aZ, c, ab, a0, bL, bM, bN, bO, a1, H int32
	var bP, bQ, I, bR, u, a2, ac, bS, a3, a4, o, p, v, ad, J, h int32
	var bT, bU, ae, bV, bW, af, bX, bY, ag, bZ, b0, ah, b1, b2, ai, b3 int32
	var aj, b4, a5, a6, f, g, a7, q int32
	_, _ = bS, b4
	w = -1
	l = l2 - l1
	if !(2 <= l) {
		return -1
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch K + -216 {
	case 0, 1, 2, 3:
		goto r
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto m
	case 39:
		goto F
	default:
	}
	if K == 0 {
		goto G
	}
m:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[146]))))
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	bc = *(*int32)(unsafe.Add(a, uint32(bb<<5|int32(uint32(al)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bc)>>(uint(al)%32))&ak == 0 {
		goto f
	}
H:
	am = 2
	an = l1 + am
	ao = l2 - an
	if ao < am {
		q = w
		goto e
	}
	L = l0 + 72
	b = an
	N = ao
	z = 0
I:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch O + -216 {
	case 0, 1, 2, 3:
		goto s
	case 4, 5, 6, 7:
		e = b
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto n
	case 39:
		goto J
	default:
	}
	if O == 0 {
		goto K
	}
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[148]))))
	ap = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+ap))))
	bh = *(*int32)(unsafe.Add(a, uint32(bg<<5|int32(uint32(aq)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bh)>>(uint(aq)%32))&ap == 0 {
		e = b
		goto a
	}
	C = 2
	D = z
o:
	aF = b + C
	aG = l2 - aF
	if 1 < aG {
		b = aF
		N = aG
		z = D
		goto I
	}
	q = w
e:
	return q
h:
	q = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	goto h
L:
	if l != 2 {
		goto f
	}
	return -2
r:
	if 4 <= uint32(l) {
		goto f
	}
	return -2
M:
	aU = 2
	Z = l1 + aU
	if l2-Z < aU {
		q = -1
		goto e
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if aV != 0 {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bG+72))))
	aX = bH
O:
	switch aX&255 + -20 {
	case 0:
		goto P
	default:
	case 7:
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	goto h
R:
	bF = Fn9138(m, l0, l1+2, l2, l3)
	a = m.M
	return bF
S:
	aH = 2
	n = l1 + aH
	U = l2 - n
	if aH <= U {
		goto T
	}
	return -1
G:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a9+72))))
	switch ba + -5 {
	default:
		goto f
	case 1:
		goto L
	case 2:
		goto r
	case 10:
		goto R
	case 11:
		goto M
	case 12:
		goto S
	case 17, 19:
		goto H
	case 24:
		goto m
	}
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(a8) <= 253 {
		goto m
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	goto h
t:
	if 4 <= uint32(Q) {
		goto g
	}
	return -2
U:
	if Q != 2 {
		goto g
	}
	return -2
j:
	aC = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[146]))))
	aD = 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+aD))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<5|int32(uint32(aE)>>(uint(aD)%32))&28)+uint32(_consts[147])))
	if int32(uint32(bu)>>(uint(aE)%32))&aC == 0 {
		goto g
	}
	C = 4
	D = aC
	goto o
V:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L+br))))
	switch bs + -5 {
	default:
		goto g
	case 1:
		goto U
	case 2:
		goto t
	case 17, 19:
		C = 4
		D = 1
		goto o
	case 24:
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto h
u:
	aA = 2
	T = B + aA
	if l2-T < aA {
		q = -1
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bp != 0 {
		goto W
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	if bq == 62 {
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	goto h
v:
	az = 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay + az
	return az
Y:
	as = 2
	at = b + as
	au = l2 - at
	if au < as {
		q = w
		goto e
	}
	d = at
	A = au
Z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if S == 0 {
		goto aa
	}
	switch S + -216 {
	case 0, 1, 2, 3:
		goto w
	case 4, 5, 6, 7:
		e = d
		goto a
	default:
	case 39:
		goto ab
	}
x:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[146]))))
	av = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+av))))
	bn = *(*int32)(unsafe.Add(a, uint32(bm<<5|int32(uint32(aw)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bn)>>(uint(aw)%32))&av == 0 {
		e = d
		goto a
	}
ac:
	bo = Fn9160(m, l0, d+2, l2, l3)
	a = m.M
	return bo
ad:
	if z != 0 {
		e = b
		goto a
	}
	ar = 2
	P = b + ar
	Q = l2 - P
	if Q < ar {
		q = w
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch R + -216 {
	case 0, 1, 2, 3:
		goto t
	case 4, 5, 6, 7:
		goto g
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto ae
	default:
	}
	if R == 0 {
		goto V
	}
	goto j
s:
	if 4 <= uint32(N) {
		e = b
		goto a
	}
	return -2
af:
	if N != 2 {
		e = b
		goto a
	}
	return -2
K:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(L+be))))
	switch bf + -5 {
	default:
		e = b
		goto a
	case 1:
		goto af
	case 2:
		goto s
	case 4, 5, 16:
		goto Y
	case 6:
		ay = b
		goto v
	case 12:
		B = b
		goto u
	case 17, 19, 20, 21, 22:
		C = 2
		D = z
		goto o
	case 18:
		goto ad
	case 24:
		goto n
	}
J:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(bd) <= 253 {
		goto n
	}
	e = b
	goto a
ae:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if uint32(bi) <= 253 {
		goto j
	}
	goto g
ag:
	ax = A + -2
	if 1 < ax {
		d = d + 2
		A = ax
		goto Z
	}
	q = w
	goto e
w:
	if 4 <= uint32(A) {
		e = d
		goto a
	}
	return -2
ah:
	if A != 2 {
		e = d
		goto a
	}
	return -2
ab:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if 253 < uint32(bl) {
		e = d
		goto a
	}
	goto x
aa:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L+bj))))
	switch bk + -5 {
	default:
		e = d
		goto a
	case 1:
		goto ah
	case 2:
		goto w
	case 4, 5, 16:
		goto ag
	case 6:
		ay = d
		goto v
	case 12:
		B = d
		goto u
	case 17, 19:
		goto ac
	case 24:
		goto x
	}
X:
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + aB
	return aB
T:
	t = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch V + -216 {
	case 0, 1, 2, 3:
		goto y
	case 4, 5, 6, 7:
		j = n
		k = t
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto ai
	case 39:
		goto aj
	default:
	}
	if V == 0 {
		goto ak
	}
ai:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	E = bv
z:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[146]))))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<5|int32(uint32(E)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(by)>>(uint(E)%32))&1 == 0 {
		j = n
		k = t
		goto c
	}
al:
	aK = -4
	if 2 <= l+aK {
		goto am
	}
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	return k
an:
	if U != 2 {
		j = n
		k = t
		goto c
	}
	return -2
y:
	if 4 <= uint32(U) {
		j = n
		k = t
		goto c
	}
	return -2
ak:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aJ+72))))
	switch bw + -6 {
	case 0:
		goto an
	case 1:
		goto y
	default:
		j = n
		k = t
		goto c
	case 16, 18:
		goto al
	case 23:
		E = aJ
		goto z
	}
aj:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if 253 < uint32(aI) {
		j = n
		k = t
		goto c
	}
	E = aI
	goto z
am:
	aL = l0 + 72
	x = 0
	W = aK
ao:
	i = l1 + x
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	switch X + -216 {
	case 0, 1, 2, 3:
		goto A
	case 4, 5, 6, 7:
		goto k
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto ap
	case 39:
		goto aq
	default:
	}
	if X == 0 {
		goto ar
	}
ap:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	F = bz
B:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[148]))))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<5|int32(uint32(F)>>3)&28)+uint32(_consts[147])))
	if int32(uint32(bE)>>(uint(F)%32))&1 == 0 {
		goto k
	}
as:
	aT = W + -2
	if 1 < l+aT {
		x = x + 2
		W = aT
		goto ao
	}
	return -1
p:
	j = Y
	k = 0
	goto c
k:
	Y = i + 4
	goto p
aq:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if 253 < uint32(aS) {
		goto k
	}
	F = aS
	goto B
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 6
	return 5
au:
	aO = l - x + -6
	if 2 <= aO {
		goto av
	}
	return -1
A:
	if uint32(l+W) < 4 {
		goto aw
	}
	Y = i + 4
	goto p
ar:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aM))))
	if uint32(aN+-22) < 6 {
		goto as
	}
	switch aN + -6 {
	case 0:
	case 1:
		goto A
	default:
		goto k
	case 3, 4, 15:
		goto au
	case 5:
		goto at
	case 23:
		F = aM
		goto B
	}
	if l+-6 != x {
		Y = i + 4
		goto p
	}
	return -2
aw:
	return -2
av:
	aP = aO
	r = i + 6
ax:
	aQ = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bA != 0 {
		j = r
		k = aQ
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aL+bB))))
	switch bC + -9 {
	case 0, 1, 12:
		goto ay
	case 2:
		goto az
	default:
		j = r
		k = aQ
		goto c
	}
aA:
	return -1
ay:
	aR = aP + -2
	if 1 < aR {
		aP = aR
		r = r + 2
		goto ax
	}
	goto aA
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 2
	return 5
N:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch aV + 40 {
	case 0, 1, 2, 3:
		aW = 7
		goto aB
	case 4, 5, 6, 7:
		goto aC
	default:
	case 39:
		goto aD
	}
aE:
	aW = 29
aB:
	aa = aW
C:
	aX = aa
	goto O
aD:
	if uint32(bI) <= 4294967293 {
		goto aE
	}
	aa = 0
	goto C
aC:
	aa = 8
	goto C
P:
	J = l1 + 4
	if l2-J < 12 {
		a7 = -1
		goto aF
	}
	h = 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT != 0 {
		f = J
		g = h
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if bU != 67 {
		f = J
		g = h
		goto b
	}
	ae = l1 + 6
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bV == 0 {
		goto aG
	}
	f = ae
	g = h
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	a7 = g
aF:
	return a7
Q:
	G = l1 + 4
	y = -1
	if l2-G < 2 {
		v = y
		goto i
	}
	s = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bJ != 0 {
		o = G
		p = s
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if bK != 45 {
		o = G
		p = s
		goto d
	}
	aY = l1 + 6
	aZ = l2 - aY
	if aZ < 2 {
		v = y
		goto i
	}
	c = aY
	ab = aZ
aH:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a0 + -216 {
	case 0, 1, 2, 3:
		goto D
	case 4, 5, 6, 7:
		o = c
		p = s
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto q
	case 39:
		goto aI
	default:
	}
	if a0 != 0 {
		goto q
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+bM))))
	switch bN {
	case 0, 1, 8:
		o = c
		p = s
		goto d
	default:
	case 6:
		goto aJ
	case 7:
		goto D
	case 27:
		goto aK
	}
q:
	u = c + 2
l:
	a2 = l2 - u
	if 1 < a2 {
		c = u
		ab = a2
		goto aH
	}
	v = y
i:
	ad = v
E:
	return ad
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	v = p
	goto i
aL:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bS = base.B2i32(ac == 62)
	if ac == 62 {
		goto aM
	}
	a3 = I
aN:
	if ac == 62 {
		goto aO
	}
	a4 = 0
aP:
	o = a3
	p = a4
	goto d
aK:
	a1 = 2
	H = c + a1
	if l2-H < a1 {
		v = y
		goto i
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bP != 0 {
		u = H
		goto l
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if bQ != 45 {
		u = H
		goto l
	}
	I = c + 4
	if l2-I < 2 {
		v = y
		goto i
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bR == 0 {
		goto aL
	}
	o = I
	p = s
	goto d
D:
	if 4 <= uint32(ab) {
		goto aQ
	}
	ad = -2
	goto E
aI:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if uint32(bL) <= 253 {
		goto q
	}
	o = c
	p = s
	goto d
aJ:
	if ab == 2 {
		ad = -2
		goto E
	}
	u = c + 3
	goto l
aQ:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if bO&252 != 220 {
		o = c
		p = s
		goto d
	}
	u = c + 4
	goto l
aM:
	a3 = c + 6
	goto aN
aO:
	a4 = 13
	goto aP
aG:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if bW != 68 {
		f = ae
		g = h
		goto b
	}
	af = l1 + 8
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bX != 0 {
		f = af
		g = h
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	if bY != 65 {
		f = af
		g = h
		goto b
	}
	ag = l1 + 10
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bZ != 0 {
		f = ag
		g = h
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	if b0 != 84 {
		f = ag
		g = h
		goto b
	}
	ah = l1 + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b1 != 0 {
		f = ah
		g = h
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	if b2 != 65 {
		f = ah
		g = h
		goto b
	}
	ai = l1 + 14
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if b3 != 0 {
		f = ai
		g = h
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	b4 = base.B2i32(aj == 91)
	if aj == 91 {
		goto aR
	}
	a5 = 0
aS:
	if aj == 91 {
		goto aT
	}
	a6 = ai
aU:
	f = a6
	g = a5
	goto b
aR:
	a5 = 8
	goto aS
aT:
	a6 = l1 + 16
	goto aU
}
func Fn9193(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_sizes_get(m, l0, l1)
	return a & 65535
}
