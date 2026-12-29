//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55"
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, d3, 16915269)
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
	Fn3722(m, o)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4734(m, 16797950, 17037819)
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
	eo = Fn89(m, l0, ek, el, aW, em, aY, 17003667, aR)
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
	Fn4116(m, d8, 16915269)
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
	Fn3722(m, p)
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
	es = Fn4805(m)
	a = m.M
	et = Fn3721(m, es, 1)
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
	eH = Fn89(m, l0, eD, eE, bh, eF, bj, 16934878, bc)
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
	eL = Fn4805(m)
	a = m.M
	eM = Fn3721(m, eL, 1)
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
	eS = Fn4117(m)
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
	e2 = Fn4805(m)
	a = m.M
	e3 = Fn3721(m, e2, 1)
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
	e6 = Fn4117(m)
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
	e9 = Fn4805(m)
	a = m.M
	fa = Fn3721(m, e9, 1)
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
	fs = Fn89(m, l0, fo, fp, bN, fq, bP, 16795184, bI)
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
	eW = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if eW == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eX == 0 {
		goto d
	}
	eY = Fn4117(m)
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
	fT = Fn89(m, l0, fP, fQ, b7, fR, b9, 16946809, b2)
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
	fk = Fn68(m, 1, 6, l0, 8)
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
	fm = Fn4117(m)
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
	fg = Fn4117(m)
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
	fX = Fn4805(m)
	a = m.M
	fY = Fn3721(m, fX, 1)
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
	gb = Fn4805(m)
	a = m.M
	gc = Fn3721(m, gb, 1)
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
	gr = Fn89(m, l0, gm, gn, cC, gp, cE, 17022604, cx)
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
	gK = Fn89(m, l0, gG, gH, cU, gI, cW, 17022661, cP)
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
	gT = Fn4805(m)
	a = m.M
	gU = Fn3721(m, gT, 1)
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
	gZ = Fn4117(m)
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
	g7 = Fn4805(m)
	a = m.M
	g8 = Fn3721(m, g7, 1)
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
	hd = Fn4117(m)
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
	Fn4116(m, gR, 16915269)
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
	Fn3722(m, q)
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
	g2 = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if g2 == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g3 == 0 {
		l = ag
		goto o
	}
	g4 = Fn4117(m)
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
	hg = Fn68(m, 1, 6, l0, 8)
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
	hi = Fn4117(m)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16916820
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	dz = 16867267
	hs = m.G0
	B = hs - 16
	m.G0 = B
	ht = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ht == dx {
		goto b2
	}
	hu = Fn4117(m)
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
	*(*int32)(unsafe.Add(a, uint32(s))) = 16916820
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dJ
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[2]))
	hM = Fn88(m, l0, hL, hK, 16867267, s)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, dJ, 16915269)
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
	Fn3722(m, n)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4734(m, 16797950, 17037819)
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
	d4 = Fn89(m, l0, d0, d1, aO, d2, aQ, 17003667, aJ)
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
	Fn4116(m, dO, 16915269)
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
	Fn3722(m, o)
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
	d8 = Fn4805(m)
	a = m.M
	d9 = Fn3721(m, d8, 1)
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
	en = Fn89(m, l0, ej, ek, a9, el, bb, 16934878, a4)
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
	er = Fn4805(m)
	a = m.M
	es = Fn3721(m, er, 1)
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
	ey = Fn4117(m)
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
	eC = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if eC == 0 {
		goto t
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eD == 0 {
		goto d
	}
	eE = Fn4117(m)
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
	eI = Fn4805(m)
	a = m.M
	eJ = Fn3721(m, eI, 1)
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
	eM = Fn4117(m)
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
	eP = Fn4805(m)
	a = m.M
	eQ = Fn3721(m, eP, 1)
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
	eU = Fn4117(m)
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
	e4 = Fn89(m, l0, e0, e1, bD, e2, bF, 16795184, by)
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
	eW = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if eW == 0 {
		goto L
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eX == 0 {
		c = O
		goto k
	}
	eY = Fn4117(m)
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
	fz = Fn4805(m)
	a = m.M
	fA = Fn3721(m, fz, 1)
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
	fv = Fn89(m, l0, fr, fs, bX, ft, bZ, 16946853, bS)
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
	fN = Fn4805(m)
	a = m.M
	fO = Fn3721(m, fN, 1)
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
	f2 = Fn89(m, l0, fY, fZ, cs, f0, cu, 17022604, cn)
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
	gl = Fn89(m, l0, gh, gi, cK, gj, cM, 17022661, cF)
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
	gw = Fn4805(m)
	a = m.M
	gx = Fn3721(m, gw, 1)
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
	gC = Fn4117(m)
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
	Fn4116(m, gu, 16915269)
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
	Fn3722(m, p)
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
	gU = Fn4805(m)
	a = m.M
	gV = Fn3721(m, gU, 1)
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
	g0 = Fn4117(m)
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
	gF = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if gF == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gG == 0 {
		k = ad
		goto o
	}
	gH = Fn4117(m)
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 16916820
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c7
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[2]))
	gP = Fn88(m, l0, gO, gN, 16867267, q)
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
	g3 = Fn68(m, 1, 6, l0, 11)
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
	g5 = Fn4117(m)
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
	*(*int32)(unsafe.Add(a, uint32(s))) = 16916820
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dn
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[2]))
	hd = Fn88(m, l0, hc, hb, 16867267, s)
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
func Fn1696(m *base.Module, l0 int32) float64 {
	a := m.M
	var aY, k, aZ, a0, J, i, a1, a2, a3, a4, a5, a6, K, a7, L, N int32
	var a8, b, t, d, O, u, a9, P, ba, Q, R, l, S, n, T, U int32
	var v, V, W, X, g, c, Y, w, Z, aa, ab, o, ac, ad, p, ae int32
	var x, af, ag, ah, ai, aj, ak, al, am, an, bb, y, ao, bc, ap, bd int32
	var e, aq, z, be, q, bf, ar, A, as, at, au, av, bg, aw, B, h int32
	var ax, bh, bi, ay, bj, bk, az, aA, bl int32
	var f, aB, aC, C, aD, bm, aE, aF, bn, aG, aH, D, aI, bo, aJ, aK int64
	var E, aL, r, aM, bp, aN, bq, br, aO, bs, bt, aP, bu, aQ int64
	var F, aR, aS, G, aT, s, aU, H, aV, I, aW, aX, bv, j float64
	_, _ = aZ, a3
	aY = m.G0
	k = aY - 16
	m.G0 = k
	if l0 != 0 {
		goto d
	}
	aZ = 0
	a0 = m.G0
	J = 16
	i = a0 - J
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = 16960771
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3573
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	a3 = Fn4108(m, a1, a2, 16879944, i)
	a = m.M
	m.G0 = i + J
	j = float64(-1)
a:
	m.G0 = k + 16
	return j
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&1 == 0 {
		a6 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, a6, 16951298)
		a = m.M
		j = float64(-1)
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(K)) {
		a7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		j = base.F64_convert_i32_s(a7 * (1 - K&3))
		goto a
	}
	L = 8
	N = k + L
	a8 = m.G0
	b = a8 - 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	d = int32(uint32(t) >> 3)
	if d != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	aX = float64(0)
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if aQ < 1025 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bl, 16802109)
	a = m.M
	j = float64(-1)
	goto a
e:
	O = d + -1
	u = l0 + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(u+O<<2)))
	f = base.I64_extend_i32_u(O)*30 + base.I64_extend_i32_u(32-base.I32_clz(a9))
	if 55 < uint64(f) {
		goto h
	}
	aB = 25
	if uint64(aB) < uint64(f) {
		goto i
	}
	aC = aB
j:
	C = aC - f
	P = 0
	ba = base.B2i32(uint64(f) < 26)
	if uint64(f) < 26 {
		goto k
	}
	Q = P
l:
	R = b | Q
	if d == 1 {
		V = P
		aI = 0
		goto m
	}
	l = l0 + 16
	S = 0
	aD = 0
	n = R
n:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(l+-4))))
	aE = 4294967295
	aF = bm<<(uint(C)%64) | aD&aE
	T = 1073741823
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(aF) & T
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aG = 30
	aH = bn<<(uint(C)%64) | int64(uint64(aF)>>(uint(aG)%64))&aE
	*(*int32)(unsafe.Add(a, uint32(n+4))) = base.I32_wrap_i64(aH) & T
	D = int64(uint64(aH) >> (uint(aG) % 64))
	U = 8
	v = S + 2
	if d&536870910 != v {
		l = l + U
		S = v
		aD = D
		n = n + U
		goto n
	}
	if t&8 == 0 {
		aK = D
		goto o
	}
	V = v
	aI = D
m:
	W = V << 2
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(u+W))))
	aJ = bo<<(uint(C)%64) | aI&4294967295
	*(*int32)(unsafe.Add(a, uint32(R+W))) = base.I32_wrap_i64(aJ) & 1073741823
	aK = int64(uint64(aJ) >> 30)
o:
	X = d + ba
	*(*uint32)(unsafe.Add(a, uint32(b+X<<2))) = uint32(aK)
	e = X + 1
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 2
	be = *(*int32)(unsafe.Add(a, uint32(aq&7<<(uint(z)%32))+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be + aq
	q = e + -1
	bf = *(*int32)(unsafe.Add(a, uint32(b+q<<(uint(z)%32))))
	F = base.F64_convert_i32_u(bf)
	if e < z {
		H = F
		goto c
	}
	ar = q & 3
	if ar == 0 {
		B = q
		G = F
		goto p
	}
	A = e<<2 + b + -8
	as = ar
	at = q
	aR = F
q:
	au = -1
	av = at + au
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = base.F64_add(base.F64_mul(aR, float64(1.073741824e+09)), base.F64_convert_i32_u(bg))
	aw = as + au
	if aw != 0 {
		A = A + -4
		as = aw
		at = av
		aR = aS
		goto q
	}
	B = av
	G = aS
p:
	if uint32(e+-2) < 3 {
		H = G
		goto c
	}
	h = B<<2 + b + -16
	ax = B + 4
	aT = G
r:
	s = float64(1.073741824e+09)
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ay = 4
	bj = *(*int32)(unsafe.Add(a, uint32(h+ay)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aT, s), base.F64_convert_i32_u(bh)), s), base.F64_convert_i32_u(bi)), s), base.F64_convert_i32_u(bj)), s), base.F64_convert_i32_u(bk))
	az = ax + -4
	if ay < az {
		h = h + -16
		ax = az
		aT = aU
		goto r
	}
	H = aU
c:
	aV = base.F64_mul(H, float64(2.7755575615628914e-17))
	aA = base.F64_eq(aV, float64(1))
	*(*int64)(unsafe.Add(a, uint32(N))) = f + base.I64_extend_i32_u(aA)
	if aA != 0 {
		goto s
	}
	I = aV
t:
	if t&3 == 2 {
		goto u
	}
	aW = I
v:
	aX = aW
	goto f
h:
	E = f + -55
	aL = base.I64_div_u_s(E, int64(30))
	g = base.I32_wrap_i64(aL)
	c = d - g
	if c < 1 {
		goto w
	}
	Y = -1
	r = E - aL*30
	w = int32(int64(Y<<(uint(base.I32_wrap_i64(r))%32)) ^ int64(Y))
	if d == g+1 {
		aj = 0
		ak = c
		goto x
	}
	Z = 2
	aa = d << (uint(Z) % 32)
	ab = c & 2147483646
	o = aa - g<<(uint(Z)%32) + b + -8
	ac = 0
	ad = c
	p = aa + l0 + 4
y:
	ae = 4
	aM = 30
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(p+ae))))
	aN = base.I64_extend_i32_u(ac)<<(uint(aM)%64) | bp
	bq = int64(uint64(aN) >> (uint(r) % 64))
	*(*uint32)(unsafe.Add(a, uint32(o+ae))) = uint32(bq)
	br = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	aO = base.I64_extend_i32_u(base.I32_wrap_i64(aN)&w)<<(uint(aM)%64) | br
	bs = int64(uint64(aO) >> (uint(r) % 64))
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(bs)
	x = base.I32_wrap_i64(aO) & w
	af = -8
	ag = -2
	ah = ad + ag
	ai = ab + ag
	if ai != 0 {
		ab = ai
		o = o + af
		ac = x
		ad = ah
		p = p + af
		goto y
	}
	if c&1 == 0 {
		an = x
		goto z
	}
	aj = x
	ak = ah
x:
	al = 2
	am = ak<<(uint(al)%32) + -4
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(u+g<<(uint(al)%32)+am))))
	aP = base.I64_extend_i32_u(aj)<<30 | bt
	bu = int64(uint64(aP) >> (uint(r) % 64))
	*(*uint32)(unsafe.Add(a, uint32(b+am))) = uint32(bu)
	an = base.I32_wrap_i64(aP) & w
z:
	if an != 0 {
		goto A
	}
w:
	if uint64(E) < 30 {
		e = c
		goto b
	}
	y = g<<2 + l0 + 8
	ao = g + 1
B:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if bc != 0 {
		goto C
	}
	ap = ao + -1
	if ap < 2 {
		e = c
		goto b
	}
	y = y + -4
	ao = ap
	goto B
i:
	aC = 55
	goto j
k:
	Q = 4
	goto l
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb | 1
	e = c
	goto b
C:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd | 1
	e = c
	goto b
s:
	I = float64(0.5)
	goto t
u:
	aW = base.F64_neg(I)
	goto v
g:
	bv = Fn12596(m, aX, base.I32_wrap_i64(aQ))
	a = m.M
	j = bv
	goto a
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, s, ap, h, f, cF, cG, cH, cI, t, u, cJ, cK, aq, n, cL int32
	var ar, O, c, b, cM, cN, cO, cP, v, w, cQ, cR, as, o, cS, at int32
	var P, d, au, av, aw, ax, i, cT, x, j, ay, y, z, az, aA, aB int32
	var aC, Q, aD, aE, k, aF, A, B, aG, aH, aI, aJ, R, aK, aL, aM int32
	var aN, cU, cV, aO, S, g, cW, cX, cY, cZ, C, D, c0, c1, aP, p int32
	var c2, aQ, T, e, aR, aS, aT, aU, aV, aW, aX, E, aY, aZ, a0, a1 int32
	var a2, a3, F, a4, a5, c3, q, U, a6, c4, c5, c6, c7, c8, c9, V int32
	var a7, a8, a9, ba, bb, bc, l, W, X, G, bd, be, r, bf, Y, H int32
	var bg, bh, bi, bj, bk, da, bl, bm, bn, bo, db, Z, aa, bp, bq, br int32
	var bs, dc, bt, bu, ab, I, bv, bw, bx, by, bz, dd, bA, bB, de, bC int32
	var bD, bE, df, bF, dg, bG, bH, ac, bI, bJ, bK, bL, dh, di, ad, bM int32
	var bN, bO, bP, bQ, J, bR, bS, K, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, ae, b5, af, b6, b7, ag, L, dj, b8, b9, ca, ah int32
	var cb, cc, ai, N, dk, cd, ce, cf int32
	var aj, cg, dl, ch, ci, dm, cj, ck, cl, cm, dn, ak, cn, do, co, cp int64
	var dp, cq, cr, al, cs, dq, ct, cu, dr, cv, ds, cw, cx, dt, am, du int64
	var cy, cz, dv, cA, dw, cB, an, cC, dx, cD, dy, dz, cE, dA, dB, dC int64
	_, _, _, _, _, _ = cH, cL, cO, cS, cY, c2
	ao = 8
	s = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	h = int32(uint32(ap) >> 3)
	f = h + 1
	if f < 536870909 {
		goto w
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cG, 16870112)
	a = m.M
	c = cF
b:
	if c == 0 {
		goto a
	}
	b = int32(uint32(s) >> 3)
	if b < 536870909 {
		goto x
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cN, 16870112)
	a = m.M
	d = cM
c:
	if d != 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf
	return cf
w:
	cH = base.B2i32(1 < uint32(f))
	if 1 < uint32(f) {
		goto d
	}
	cI = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	if u == cI {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = cK + -1
	Fn2197(m, u)
	a = m.M
	O = u
z:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = f<<3 | base.B2i32(f == 0)
	c = O
	goto b
d:
	if 1 < uint32(f) {
		goto A
	}
	aq = 1
B:
	n = Fn2372(m, aq<<2+12)
	a = m.M
	if n == 0 {
		cL = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = ar + 1
C:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	O = n
	goto z
A:
	aq = f
	goto B
y:
	aw = 12
	ax = l1 + aw
	i = b + -1
	cT = *(*int32)(unsafe.Add(a, uint32(ax+i<<2)))
	x = base.I32_clz(cT) + -2
	j = d + aw
	if b == 0 {
		goto e
	}
	aj = base.I64_extend_i32_u(x)
	if i != 0 {
		goto D
	}
	cm = 0
	aD = 0
E:
	aE = aD << 2
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(ax+aE))))
	*(*int32)(unsafe.Add(a, uint32(j+aE))) = base.I32_wrap_i64(dn<<(uint(aj)%64)|cm) & 1073741823
e:
	k = c + 12
	if h == 0 {
		goto F
	}
	ak = base.I64_extend_i32_u(x)
	if h != 1 {
		goto G
	}
	cs = 0
	aK = 0
H:
	aL = aK << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+aL))))
	ct = dq<<(uint(ak)%64) | cs&4294967295
	*(*int32)(unsafe.Add(a, uint32(k+aL))) = base.I32_wrap_i64(ct) & 1073741823
	cu = int64(uint64(ct) >> 30)
I:
	aM = base.I32_wrap_i64(cu)
	if aM != 0 {
		aO = aM
		goto f
	}
F:
	aN = 2
	cU = *(*int32)(unsafe.Add(a, uint32(k+h<<(uint(aN)%32)+-4)))
	cV = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(aN)%32))))
	if uint32(cV) <= uint32(cU) {
		aO = 0
		goto f
	}
	S = h
J:
	g = S - b
	if g < 536870909 {
		goto K
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cX, 16870112)
	a = m.M
	e = cW
g:
	if e != 0 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	cO = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto i
	}
	cP = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if w == cP {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = cR + -1
	Fn2197(m, w)
	a = m.M
	P = w
M:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = b<<3 | base.B2i32(b == 0)
	d = P
	goto c
i:
	if 1 < uint32(b) {
		goto N
	}
	as = 1
O:
	o = Fn2372(m, as<<2+12)
	a = m.M
	if o == 0 {
		cS = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = at + 1
P:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	P = o
	goto M
N:
	as = b
	goto O
D:
	ay = 16
	y = l1 + ay
	z = d + ay
	cg = 0
	az = 0
Q:
	aA = -4
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(y+aA))))
	ch = 4294967295
	ci = dl<<(uint(aj)%64) | cg&ch
	aB = 1073741823
	*(*int32)(unsafe.Add(a, uint32(z+aA))) = base.I32_wrap_i64(ci) & aB
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	cj = 30
	ck = dm<<(uint(aj)%64) | int64(uint64(ci)>>(uint(cj)%64))&ch
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_wrap_i64(ck) & aB
	cl = int64(uint64(ck) >> (uint(cj) % 64))
	aC = 8
	Q = az + 2
	if b&536870910 != Q {
		y = y + aC
		z = z + aC
		cg = cl
		az = Q
		goto Q
	}
	if s&8 == 0 {
		goto e
	}
	cm = cl
	aD = Q
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(k+h<<2))) = aO
	S = f
	goto J
G:
	aF = 16
	A = l0 + aF
	B = c + aF
	cn = 0
	aG = 0
R:
	aH = -4
	do = int64(*(*uint32)(unsafe.Add(a, uint32(A+aH))))
	co = 4294967295
	cp = do<<(uint(ak)%64) | cn&co
	aI = 1073741823
	*(*int32)(unsafe.Add(a, uint32(B+aH))) = base.I32_wrap_i64(cp) & aI
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	cq = 30
	cr = dp<<(uint(ak)%64) | int64(uint64(cp)>>(uint(cq)%64))&co
	*(*int32)(unsafe.Add(a, uint32(B))) = base.I32_wrap_i64(cr) & aI
	al = int64(uint64(cr) >> (uint(cq) % 64))
	aJ = 8
	R = aG + 2
	if h&536870910 != R {
		A = A + aJ
		B = B + aJ
		cn = al
		aG = R
		goto R
	}
	if ap&8 == 0 {
		cu = al
		goto I
	}
	cs = al
	aK = R
	goto H
L:
	aV = e + 12
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = g << 2
	aX = k + aW
	if uint32(aX) <= uint32(k) {
		goto j
	}
	E = 2
	aY = b << (uint(E) % 32)
	aZ = s & 8
	a0 = b & 536870910
	a1 = (b + -2) << (uint(E) % 32)
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(j+a1))))
	a2 = i << (uint(E) % 32)
	a3 = *(*int32)(unsafe.Add(a, uint32(j+a2)))
	cv = base.I64_extend_i32_u(a3)
	F = c + (S<<(uint(E)%32) - aY)
	a4 = aX
	a5 = aV + aW
S:
	c3 = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	U = q + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a6&16 == c3 {
		goto T
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 & -17
	Fn4219(m, q)
	a = m.M
T:
	if a6&8 == 0 {
		goto k
	}
	c5 = Fn4282(m, q)
	a = m.M
	if 0 <= c5 {
		goto k
	}
	V = -1
l:
	if V == 0 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
K:
	cY = base.B2i32(1 < uint32(g))
	if 1 < uint32(g) {
		goto o
	}
	cZ = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	if D == cZ {
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = c1 + -1
	Fn2197(m, D)
	a = m.M
	T = D
V:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = g<<3 | base.B2i32(g == 0)
	e = T
	goto g
o:
	if 1 < uint32(g) {
		goto W
	}
	aP = 1
X:
	p = Fn2372(m, aP<<2+12)
	a = m.M
	if p == 0 {
		c2 = Fn4137(m)
		a = m.M
		e = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < aQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = aQ + 1
Y:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	T = p
	goto V
W:
	aP = g
	goto X
j:
	if b == 0 {
		goto p
	}
	an = base.I64_extend_i32_u(x)
	if i != 0 {
		goto Z
	}
	b0 = b
	b1 = 0
aa:
	b2 = b0<<2 + -4
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(k+b2))))
	dC = int64(uint64(base.I64_extend_i32_u(b1)<<30|dB) >> (uint(an) % 64))
	*(*uint32)(unsafe.Add(a, uint32(j+b2))) = uint32(dC)
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	ae = d + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = int32(uint32(b5) >> 3)
	if af == 0 {
		goto r
	}
	b6 = 3
	b7 = af << 2
	ag = af<<(uint(b6)%32) | b5&b6
	L = 0
ab:
	dj = *(*int32)(unsafe.Add(a, uint32(ae+b7+L)))
	if dj != 0 {
		goto ac
	}
	b8 = L + -4
	if b7+b8 != 0 {
		ag = ag + -8
		L = b8
		goto ab
	}
	b9 = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	ca = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = int32(uint32(ca) >> 3)
	if ah == 0 {
		goto s
	}
	cb = 3
	cc = ah<<2 + 8
	ai = ah<<(uint(cb)%32) | ca&cb
	N = 0
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(e+cc+N)))
	if dk != 0 {
		goto af
	}
	cd = N + -4
	if cc+cd != 8 {
		ai = ai + -8
		N = cd
		goto ae
	}
	ce = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ce
s:
	return e
U:
	l = a4 + -4
	W = *(*int32)(unsafe.Add(a, uint32(l+aY)))
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l+a2))))
	cw = base.I64_extend_i32_u(W)<<30 | ds
	cx = base.I64_div_u_s(cw, cv)
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l+a1))))
	X = base.I32_wrap_i64(cw - cx*cv)
	G = base.I32_wrap_i64(cx)
ah:
	if uint64(base.I64_extend_i32_u(G)*dr) <= uint64(base.I64_extend_i32_u(X)<<30|dt) {
		r = G
		goto ai
	}
	bd = G + -1
	be = X + a3
	if uint32(be) < 1073741824 {
		X = be
		G = bd
		goto ah
	}
	r = bd
ai:
	if b == 0 {
		goto aj
	}
	am = base.I64_extend_i32_u(r)
	if i != 0 {
		goto ak
	}
	bf = 0
	bp = bf
	bq = bf
al:
	br = bq << 2
	bs = l + br
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(j+br))))
	cB = base.I64_extend_i32_s(dc+bp) - dw*am
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.I32_wrap_i64(cB) & 1073741823
	bt = base.I32_wrap_i64(int64(uint64(cB) >> 30))
am:
	if -1 < W+bt {
		ad = r
		goto t
	}
	if i != 0 {
		goto an
	}
	bu = 0
	bI = bu
	bJ = bu
ao:
	bK = bI << 2
	bL = l + bK
	dh = *(*int32)(unsafe.Add(a, uint32(bL)))
	di = *(*int32)(unsafe.Add(a, uint32(j+bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = (dh + bJ + di) & 1073741823
u:
	ad = r + -1
t:
	bM = -4
	bN = a5 + bM
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	if uint32(k) < uint32(l) {
		F = F + bM
		a4 = l
		a5 = bN
		goto S
	}
	goto j
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	c7 = Fn4829(m)
	a = m.M
	if c7 == 0 {
		goto v
	}
	c8 = Fn4809(m)
	a = m.M
	if c6 != c8 {
		goto v
	}
	c9 = Fn6924(m, q)
	a = m.M
	if !(0 <= c9) {
		V = -1
		goto l
	}
v:
	V = 0
	goto l
an:
	ab = 0
	I = ab
	bv = ab
	bw = ab
ap:
	bx = F + I
	by = 8
	bz = bx + by
	dd = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = d + I
	bB = 12
	de = *(*int32)(unsafe.Add(a, uint32(bA+bB)))
	bC = dd + bw + de
	bD = 1073741823
	*(*int32)(unsafe.Add(a, uint32(bz))) = bC & bD
	bE = bx + bB
	df = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = 30
	dg = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	bG = df + int32(uint32(bC)>>(uint(bF)%32)) + dg
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG & bD
	bH = int32(uint32(bG) >> (uint(bF) % 32))
	ac = bv + 2
	if a0 != ac {
		I = I + by
		bv = ac
		bw = bH
		goto ap
	}
	if aZ == 0 {
		goto u
	}
	bI = ac
	bJ = bH
	goto ao
aj:
	if W < 0 {
		goto u
	}
	ad = r
	goto t
ak:
	Y = 0
	H = Y
	bg = Y
	bh = Y
aq:
	bi = F + H
	bj = 8
	bk = bi + bj
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = d + H
	bm = 12
	du = int64(*(*uint32)(unsafe.Add(a, uint32(bl+bm))))
	cy = base.I64_extend_i32_s(da+bg) - du*am
	bn = 1073741823
	*(*int32)(unsafe.Add(a, uint32(bk))) = base.I32_wrap_i64(cy) & bn
	bo = bi + bm
	db = *(*int32)(unsafe.Add(a, uint32(bo)))
	cz = 30
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(bl+16))))
	cA = base.I64_extend_i32_s(db+base.I32_wrap_i64(int64(uint64(cy)>>(uint(cz)%64)))) - dv*am
	*(*int32)(unsafe.Add(a, uint32(bo))) = base.I32_wrap_i64(cA) & bn
	Z = base.I32_wrap_i64(int64(uint64(cA) >> (uint(cz) % 64)))
	aa = bh + 2
	if a0 != aa {
		H = H + bj
		bg = Z
		bh = aa
		goto aq
	}
	if aZ == 0 {
		bt = Z
		goto am
	}
	bp = Z
	bq = aa
	goto al
Z:
	bO = -1
	bP = int32(int64(bO<<(uint(x)%32)) ^ int64(bO))
	bQ = b<<2 + 4
	J = d + bQ
	bR = b & 536870910
	bS = b
	K = c + bQ
	bT = 0
ar:
	bU = 4
	cC = 30
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(K+bU))))
	cD = base.I64_extend_i32_u(bT)<<(uint(cC)%64) | dx
	dy = int64(uint64(cD) >> (uint(an) % 64))
	*(*uint32)(unsafe.Add(a, uint32(J+bU))) = uint32(dy)
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	cE = base.I64_extend_i32_u(base.I32_wrap_i64(cD)&bP)<<(uint(cC)%64) | dz
	dA = int64(uint64(cE) >> (uint(an) % 64))
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(dA)
	bV = base.I32_wrap_i64(cE) & bP
	bW = -8
	bX = -2
	bY = bS + bX
	bZ = bR + bX
	if bZ != 0 {
		J = J + bW
		bR = bZ
		bS = bY
		K = K + bW
		bT = bV
		goto ar
	}
	if s&8 == 0 {
		goto p
	}
	b0 = bY
	b1 = bV
	goto aa
ac:
	if L == 0 {
		goto r
	}
	b9 = ag
	goto ad
af:
	if N == 0 {
		goto s
	}
	ce = ai
	goto ag
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if w == 20193232 {
		ag = w
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if dP&536870912 != 0 {
		ag = w
		goto w
	}
	a2 = 20193232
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
	if dS != 796 {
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
	Fn1789(m, bb, 3, l0, l1, 0)
	a = m.M
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bc == 20193232 {
		goto ag
	}
	dY = Fn2627(m, bc, 20193232)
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
	o = Fn2362(m, am)
	a = m.M
	if o != 0 {
		goto aj
	}
	d3 = Fn4137(m)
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
	fi = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, fi, 16914976)
	a = m.M
	goto i
A:
	dp = d + 24
	dq = d + 16
	dr = d + 12
	ds = d + 20
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aO == 20193232 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if e3&536870912 != 0 {
		goto j
	}
	e4 = Fn2627(m, aO, 20193232)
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
	ez = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, cc, ez, 16920368)
	a = m.M
	t = ey
C:
	if t == 0 {
		c = X
		goto a
	}
	f = Fn571(m, t)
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
	Fn2144(m, t)
	a = m.M
D:
	if f == 0 {
		c = X
		goto a
	}
	aE = Fn572(m, f)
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
	if eD != 20225472 {
		goto as
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ci != -1 {
		cr = ci
		goto F
	}
as:
	cj = Fn2165(m, b)
	a = m.M
	if cj != -1 {
		cr = cj
		goto F
	}
	y = Fn4125(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	if eE == ck {
		goto at
	}
	Fn4105(m, y)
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
	Fn2144(m, b)
	a = m.M
k:
	cS = Fn572(m, f)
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
	Fn2144(m, f)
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
	ei = Fn1830(m, l0, (32-base.I32_clz(bH+-1))&255, base.B2i32(eh != 0))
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
	if as == 20193232 {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if ek&536870912 != 0 {
		goto m
	}
	el = Fn2627(m, as, 20193232)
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
	Fn2144(m, P)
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
	Fn2144(m, Q)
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
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	if 79 < uint32(bD) {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12]))) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))) = g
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
	Fn2144(m, S)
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
	Fn2144(m, T)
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
	Fn2365(m, g)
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
	b2 = Fn1781(m, l0, l, b1, d+28)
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
	Fn2144(m, h)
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
	Fn2144(m, l)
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
	ev = Fn1806(m, l0, l, b1, h)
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
	Fn2144(m, h)
	a = m.M
	c = aC
	goto a
B:
	t = cf
	goto C
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ce == 20190240 {
		goto bc
	}
	if ce != 20193232 {
		goto bd
	}
bc:
	eA = Fn1835(m, l1)
	a = m.M
	t = eA
	goto C
bd:
	eB = Fn583(m, l1, 20292876)
	a = m.M
	cf = eB
	goto B
M:
	Fn2144(m, f)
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
	Fn2144(m, f)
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
	Fn2144(m, Y)
	a = m.M
	c = aM
	goto a
aq:
	e = aE
be:
	j = Fn504(m, l1, e)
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
	if eT != 20225472 {
		goto bh
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cV != -1 {
		aK = cV
		goto Q
	}
bh:
	cW = Fn2165(m, e)
	a = m.M
	if cW != -1 {
		aK = cW
		goto Q
	}
	B = Fn4125(m)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(B+4)))
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	if eU == cX {
		goto bi
	}
	Fn4105(m, B)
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
	Fn2144(m, e)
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
	Fn2144(m, j)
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
	Fn2144(m, e)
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
	Fn2144(m, j)
	a = m.M
T:
	if I < 0 {
		goto N
	}
	dc = Fn572(m, f)
	a = m.M
	if dc != 0 {
		e = dc
		goto be
	}
	goto E
au:
	i = Fn504(m, l1, b)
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
	if eK != 20225472 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cB != -1 {
		aI = cB
		goto U
	}
bl:
	cC = Fn2165(m, b)
	a = m.M
	if cC != -1 {
		aI = cC
		goto U
	}
	A = Fn4125(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	if eL == cD {
		goto bm
	}
	Fn4105(m, A)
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
	Fn2144(m, b)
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
	Fn2144(m, i)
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
	Fn2144(m, b)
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
	Fn2144(m, i)
	a = m.M
X:
	if G <= -1 {
		goto N
	}
	goto k
F:
	cs = Fn1781(m, l0, b, cr, u+12)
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
	if cl != 20193232 {
		goto bn
	}
	cn = 17036955
	co = ck
bo:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = y
	eH = Fn4103(m, co, cn, u)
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
	Fn2144(m, y)
	a = m.M
	v = aF
	goto e
bn:
	eF = Fn2627(m, cl, 20193232)
	a = m.M
	if eF != 0 {
		goto bp
	}
	cm = 17036996
bq:
	eG = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = cm
	co = eG
	goto bo
bp:
	cm = 17036955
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
	Fn2144(m, b)
	a = m.M
	z = aG
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	z = -2
	goto h
U:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if eP != 20193444 {
		goto br
	}
	eQ = Fn1805(m, l0, b, aI, i)
	a = m.M
	G = eQ
	goto g
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cE != 20193232 {
		goto bs
	}
	cG = 17036955
	cH = cD
bt:
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = A
	eO = Fn4103(m, cH, cG, F)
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
	Fn2144(m, A)
	a = m.M
	goto v
bs:
	eM = Fn2627(m, cE, 20193232)
	a = m.M
	if eM != 0 {
		goto bu
	}
	cF = 17036996
bv:
	eN = *(*int32)(unsafe.Add(a, _consts[4]))
	cG = cF
	cH = eN
	goto bt
bu:
	cF = 17036955
	goto bv
br:
	eR = Fn1806(m, l0, b, aI, i)
	a = m.M
	G = eR
	goto g
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if eY != 20193444 {
		goto bw
	}
	eZ = Fn1805(m, l0, e, aK, j)
	a = m.M
	I = eZ
	goto f
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cY != 20193232 {
		goto bx
	}
	c0 = 17036955
	c1 = cX
by:
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = B
	eX = Fn4103(m, c1, c0, H)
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
	Fn2144(m, B)
	a = m.M
	goto u
bx:
	eV = Fn2627(m, cY, 20193232)
	a = m.M
	if eV != 0 {
		goto bz
	}
	cZ = 17036996
bA:
	eW = *(*int32)(unsafe.Add(a, _consts[4]))
	c0 = cZ
	c1 = eW
	goto by
bz:
	cZ = 17036955
	goto bA
bw:
	e0 = Fn1806(m, l0, e, aK, j)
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
	fg = Fn1806(m, l0, r, ff, s)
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
	Fn2144(m, s)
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
	Fn2144(m, r)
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
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dO = *(*int32)(unsafe.Add(a, _consts[14]))
	if dO != 0 {
		goto I
	}
	Fn2216(m, 20206044)
	a = m.M
I:
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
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
	d4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d4 != 0 {
		goto S
	}
	Fn2216(m, 20205764)
	a = m.M
S:
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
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
	T = *(*int32)(unsafe.Add(a, _consts[18]))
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
	eE = *(*int32)(unsafe.Add(a, _consts[14]))
	if eE != 0 {
		goto al
	}
	Fn2216(m, 20206044)
	a = m.M
al:
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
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
	fd = Fn2313(m, l0, l1, l2, l3)
	a = m.M
	V = fd
	goto i
d:
	I = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fc = Fn2314(m, I, I, fb, l3, I)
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
	Fn2277(m, (ag+-1)&-4194304, 0)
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
	ag = Fn2315(m, g, dM, bm)
	a = m.M
	if ag != 0 {
		goto ar
	}
	dN = Fn2306(m, d, l3)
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
	Fn2224(m, j, 0)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(f+88)))
	dX = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if dW != dX+1 {
		goto aH
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(f+77))) = uint8(dY)
	Fn2300(m, j)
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
	Fn2275(m, f, l3)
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
	Fn2300(m, j)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aj = j - dZ
	goto t
aI:
	Fn2277(m, f, 0)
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
	b = Fn2237(m, c+8)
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
	Fn2224(m, e, 0)
	a = m.M
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e+24))))
	if c8 != 0 {
		goto aS
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	c9 = G + 120
	if uint32(c9) < 20199488 {
		goto x
	}
	if 20203648 <= uint32(c9) {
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
	dd = Fn2274(m, e, l3)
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
	eW = Fn2308(m, b, l0, dg, dg, l3)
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
		eX = Fn2308(m, b, l0, l2, c+7, l3)
		a = m.M
		H = base.B2i32(eX == 0)
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(3 < uint32(eY))&aP == 1 {
		dh = 0
		eZ = Fn2308(m, b, l0, dh, dh, l3)
		a = m.M
		y = y + -1
		goto b
	}
	di = 0
	Fn2277(m, b, di)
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
	e1 = Fn12314(m)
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
	Fn2215(m, 21, 17058115, 0)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[19])))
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
	e2 = Fn12334(m, 0)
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
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn2152(m, l1)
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
	eb = Fn2980(m, l1, l2, l3, l4, b+16, bZ, 62)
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
	ec = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, ec, 16869088)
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
	Fn2365(m, v)
	a = m.M
	Fn2365(m, w)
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
	Fn2144(m, k)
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
	Fn2144(m, j)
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
	Fn2144(m, aw)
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
	Fn2144(m, ax)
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
	Fn2144(m, ay)
	a = m.M
t:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2365(m, f6)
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
	Fn2144(m, i)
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
	Fn3044(m, d9, bS, i, bT, z)
	a = m.M
	bU = l0 + 20
	ea = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ea + z
	bV = bT
	goto F
E:
	bR = -1
	d7 = Fn2996(m, l0, z, aC)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(o+-33) < 95 {
		goto av
	}
	dI = 17044872
aw:
	f5 = Fn4103(m, f4, dI, b)
	a = m.M
	F = bY
	goto c
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aD == 61 {
		ed = 0
		ee = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, ee, 16869144)
		a = m.M
		bt = ed
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b1 == 20158236 {
		goto ax
	}
	ef = Fn2627(m, b1, 20158236)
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
	if b7 == 20158236 {
		goto aB
	}
	ej = Fn2627(m, b7, 20158236)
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
	c = Fn5197(m, O, aN, aO, aF, b+80)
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
	R = Fn974(m, l1)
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
	Fn2144(m, R)
	a = m.M
	O = bu
	goto H
j:
	O = az
	goto H
aP:
	eg = Fn4117(m)
	a = m.M
	if eg != 0 {
		az = float64(-1)
		goto j
	}
	gd = Fn1341(m, l1)
	a = m.M
	az = gd
	goto j
aC:
	S = Fn974(m, l1)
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
	Fn2144(m, S)
	a = m.M
	aB = bv
	goto I
k:
	aB = aA
	goto I
aQ:
	ek = Fn4117(m)
	a = m.M
	if ek != 0 {
		aA = float64(-1)
		goto k
	}
	gf = Fn1341(m, l1)
	a = m.M
	el = Fn4117(m)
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
	d = Fn5197(m, aB, aN, aO, aF, b+76)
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
	cD = cC*24 + 20302276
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
	cJ = cI*24 + 20302276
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
	W = Fn3042(m, g, 127)
	a = m.M
	if W != 0 {
		goto bc
	}
	e = 0
	goto K
a2:
	cD = cC<<5 + 20301252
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
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0<<2)+uint32(_consts[21]))))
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
	X = Fn3042(m, h, 127)
	a = m.M
	if X != 0 {
		goto bz
	}
	f = 0
	goto L
a5:
	cJ = cI<<5 + 20301252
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
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg<<2)+uint32(_consts[21]))))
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9<<2)+uint32(_consts[21]))))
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
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY<<2)+uint32(_consts[21]))))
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
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW<<2)+uint32(_consts[21]))))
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
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[21]))))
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
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5<<2)+uint32(_consts[21]))))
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
	fs = Fn3075(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = fs
	de = 44
	if N == de {
		goto ce
	}
	df = 95
cf:
	dg = Fn3075(m, df)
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
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 17063711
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
	dn = Fn3075(m, dm)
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
	ds = Fn2985(m, b+140, dq, dr, p, g, fB, fC, fD, b+56, b+216, b+84)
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
	dv = Fn2985(m, b+88, 0, dt, r, h, fE, fF, fG, b+56, b+216, b+84)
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
	Fn3164(m, fM, fN, y, Q)
	a = m.M
cF:
	if bp == 0 {
		goto cG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	fP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Fn3164(m, fO, y+D+fP, bp, Q)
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
	fU = Fn2986(m, l0, b+140, e, p, ar, ar, ar, b+56, ar)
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
	fV = Fn2986(m, l0, b+88, f, r, as, as, as, b+56, as)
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
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[21]))))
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
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe<<2)+uint32(_consts[21]))))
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
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc<<2)+uint32(_consts[21]))))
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
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn<<2)+uint32(_consts[21]))))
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
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl<<2)+uint32(_consts[21]))))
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
	fx = Fn3075(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	dj = Fn2208(m, 7)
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
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 17136061
	goto m
cg:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 17063709
	goto m
cc:
	di = Fn12546(m)
	a = m.M
	fu = Fn5255(m, di, aa, b+60)
	a = m.M
	if fu < 0 {
		C = -1
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(di+8)))
	bj = Fn2368(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bj
	if bj != 0 {
		goto cZ
	}
	fw = Fn4137(m)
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
	fA = Fn2208(m, 7)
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
	if fz != 17136061 {
		C = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = 17063711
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
	fL = Fn2996(m, l0, t, bn)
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
	dI = 17044927
	goto aw
}
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, dQ, i, ad, bC, dR, dS, dT, bD, dU, dV, v, bE, dW, dX, bF int32
	var aG, bG, aH, dY, bH, aI, dZ, ae, aJ, d0, aK, bI, d1, bJ, d2, I int32
	var aL, bK, d3, bL, d4, bM, d5, w, bN, d6, d7, bO, d8, d9, g, ea int32
	var bP, J, eb, ec, aM, ed, aN, af, ee, bQ, ef, aO, eg, bR, K, eh int32
	var ei, aP, ej, aQ, ag, ek, bS, el, bT, bU, em, bV, L, en, eo, aR int32
	var ep, aS, ah, eq, bW, er, bX, bY, es, bZ, et, b0, eu, x, b1, ev int32
	var ew, b2, ex, b3, ey, ai, aT, ez, eA, b4, eB, n, eC, c, eD, b5 int32
	var eE, b6, b7, N, eF, eG, b8, eH, eI, y, aU, eJ, eK, aV, b9, aj int32
	var ak, e, l, ca, cb, cc, aW, eL, O, cd, eM, ce, eN, cf, o, aX int32
	var eO, al, aY, eP, eQ, cg, eR, p, eS, b, am, j, eT, aZ, f, eU int32
	var eV, ch, t, eW, eX, eY, ci, eZ, e0, z, a0, e1, e2, a1, a2, cj int32
	var ck, P, e3, A, cl, a3, a4, a5, cm, cn, co, a6, cp, e4, cq, a7 int32
	var a8, q, cr, e5, e6, Q, e7, cs, ct, an, cu, cv, e8, e9, fa, R int32
	var fb, cw, cx, ao, fc, cy, a9, ba, bb, cz, cA, cB, bc, cC, fd, cD int32
	var bd, be, fe, ff, cE, bf, bg, bh, cF, cG, cH, bi, cI, fg, cJ, bj int32
	var bk, r, cK, fh, fi, S, fj, cL, cM, ap, cN, cO, fk, fl, fm, T int32
	var fn, cP, cQ, aq, fo, B, cR, bl, bm, bn, cS, cT, cU, bo, cV, fp int32
	var cW, bp, bq, s, cX, fq, fr, U, fs, cY, cZ, ar, c0, c1, ft, fu int32
	var fv, V, fw, c2, c3, as, u, fx, fy, fz, c4, fA, fB, C, br, fC int32
	var fD, bs, bt, c5, c6, c7, c8, fE, at, fF, fG, h, D, E, c9, da int32
	var db, dc, au, dd, de, av, fH, fI, d, df, dg, dh, di, fJ, dj, dk int32
	var dl, dm, dn, fK, fL, W, fM, do, dp, aw, ax, dq, dr, ds, dt, X int32
	var fN, fO, du, fP, fQ, F, bu, fR, fS, bv, dv, dw, dx, dy, fT, fU int32
	var Y, fV, dz, dA, ay, dB, dC, dD, Z, fW, fX, dE, fY, fZ, G, bw int32
	var f0, f1, bx, dF, f2, dG, aa, f3, f4, by, f5, bz, az, f6, dH, f7 int32
	var dI, dJ, f8, aA, f9, ga, ab, gb, dK, ac, gc, gd, bA, ge, bB, aB int32
	var gf, dL, gg, dM, dN, aC, dO, dP, aD, gh, gi, k int32
	var aE, aF int64
	_, _, _, _, _, _ = ef, el, er, eT, f7, gg
	H = 0
	dQ = m.G0
	i = dQ - 48
	m.G0 = i
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = ad + 41388
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[22]))))
	if dR == 4 {
		goto at
	}
	dS = Fn4604(m, bC, 1588, bC)
	a = m.M
	if dS < 0 {
		k = H
		goto c
	}
at:
	if l1 != 0 {
		goto au
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = 12
	dU = *(*int32)(unsafe.Add(a, uint32(dT+bD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	dV = m.G0
	v = dV - 48
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	bE = v + bD
	Fn2994(m, bE)
	a = m.M
	dW = Fn3065(m, bE, 17038878, i)
	a = m.M
	if -1 < dW {
		goto av
	}
	Fn2998(m, v+12)
	a = m.M
	bF = 0
aw:
	m.G0 = v + 48
	k = bF
c:
	m.G0 = i + 48
	return k
au:
	aG = Fn4796(m)
	a = m.M
	if aG != 0 {
		goto ax
	}
	aL = 0
ay:
	if aL == 0 {
		goto az
	}
	bK = 0
	if aL < bK {
		k = bK
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bL = 12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+bL)))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d4
	bM = i + 32
	d5 = m.G0
	w = d5 - 48
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bM
	bN = w + bL
	Fn2994(m, bN)
	a = m.M
	d6 = Fn3065(m, bN, 17038878, bM)
	a = m.M
	if -1 < d6 {
		goto aA
	}
	Fn2998(m, w+12)
	a = m.M
	bO = 0
aB:
	m.G0 = w + 48
	k = bO
	goto c
av:
	dX = Fn3011(m, v+12)
	a = m.M
	bF = dX
	goto aw
az:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	g = Fn2167(m, d8, d9)
	a = m.M
	if g != 0 {
		goto aC
	}
	ea = Fn4125(m)
	a = m.M
	bP = Fn4796(m)
	a = m.M
	if bP == 0 {
		goto d
	}
	J = Fn1801(m, bP, 20276392)
	a = m.M
	if J == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+87))))
	if ec&2 == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aM+-1 < 0 {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aN = aM<<2 + ed + -4
	af = aM
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ee == l0 {
		goto aE
	}
	bQ = af + -1
	if bQ < 1 {
		goto d
	}
	aN = aN + -4
	af = bQ
	goto aD
ax:
	bG = Fn1801(m, aG, 20276392)
	a = m.M
	if bG != 0 {
		ae = bG
		goto aF
	}
	aH = -1
	dY = Fn4117(m)
	a = m.M
	if dY != 0 {
		I = aH
		goto k
	}
	bH = 0
	aI = Fn1558(m, bH)
	a = m.M
	if aI == bH {
		I = aH
		goto k
	}
	dZ = Fn1804(m, aG, 20276392, aI)
	a = m.M
	if dZ < 0 {
		I = aH
		goto k
	}
	ae = aI
aF:
	aJ = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if aJ+-1 < 0 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	aK = aJ<<2 + d0 + -4
	bI = aJ
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if d1 == l0 {
		I = 1
		goto k
	}
	bJ = bI + -1
	if 1 <= bJ {
		aK = aK + -4
		bI = bJ
		goto aH
	}
aG:
	d2 = Fn1567(m, ae, l0)
	a = m.M
	I = d2 >> 31
k:
	aL = I
	goto ay
aA:
	d7 = Fn3011(m, w+12)
	a = m.M
	bO = d7
	goto aB
aC:
	aO = Fn565(m, g)
	a = m.M
	if -1 < aO {
		goto aI
	}
	eg = Fn4125(m)
	a = m.M
	bR = Fn4796(m)
	a = m.M
	if bR == 0 {
		goto e
	}
	K = Fn1801(m, bR, 20276392)
	a = m.M
	if K == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+87))))
	if ei&2 == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aP+-1 < 0 {
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aQ = aP<<2 + ej + -4
	ag = aP
aJ:
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ek == l0 {
		goto aK
	}
	bS = ag + -1
	if bS < 1 {
		goto e
	}
	aQ = aQ + -4
	ag = bS
	goto aJ
aL:
	k = H
	goto c
d:
	Fn4105(m, ea)
	a = m.M
	goto aL
aE:
	ef = Fn1573(m, J, af+-1, af, 0)
	a = m.M
	goto d
aI:
	if aO != 0 {
		goto aM
	}
	em = Fn4125(m)
	a = m.M
	bV = Fn4796(m)
	a = m.M
	if bV == 0 {
		goto f
	}
	L = Fn1801(m, bV, 20276392)
	a = m.M
	if L == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en+87))))
	if eo&2 == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aR+-1 < 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aS = aR<<2 + ep + -4
	ah = aR
aN:
	eq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eq == l0 {
		goto aO
	}
	bW = ah + -1
	if bW < 1 {
		goto f
	}
	aS = aS + -4
	ah = bW
	goto aN
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		k = H
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		k = H
		goto c
	}
	Fn2144(m, g)
	a = m.M
	k = H
	goto c
e:
	Fn4105(m, eg)
	a = m.M
	goto aP
aK:
	el = Fn1573(m, K, ag+-1, ag, 0)
	a = m.M
	goto e
aM:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	ey = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	if aT == ey {
		goto aQ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24]))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[25]))) = eA + -1
	n = aT
aR:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(n))) = aE
	*(*int32)(unsafe.Add(a, uint32(n+28))) = 127
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(n+32))) = uint8(eC)
	c = n
aS:
	if c == 0 {
		goto a
	}
	eD = Fn12685(m, b3)
	a = m.M
	b5 = c + 20
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = 0
	b7 = Fn3124(m, c, b3, eD, 1, b6, b6)
	a = m.M
	if -1 < b7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eE
aT:
	if b7 < 0 {
		goto a
	}
	N = 40
	eF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(eF) < uint32(N) {
		goto aU
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < eG-b8 {
		y = b8
		goto D
	}
aU:
	eH = Fn2996(m, c, 1, N)
	a = m.M
	if 0 <= eH {
		goto aV
	}
	b9 = -1
aW:
	if b9 < 0 {
		goto a
	}
	aj = l1 + -1
	ak = 0
aX:
	e = Fn506(m, g, ak)
	a = m.M
	if e == 0 {
		goto a
	}
	l = Fn2167(m, l0, e)
	a = m.M
	if l != 0 {
		goto aY
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb == 0 {
		ab = e
		goto i
	}
a:
	gb = Fn4125(m)
	a = m.M
	dK = Fn4796(m)
	a = m.M
	if dK == 0 {
		goto g
	}
	ac = Fn1801(m, dK, 20276392)
	a = m.M
	if ac == 0 {
		goto g
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc+87))))
	if gd&2 == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if bA+-1 < 0 {
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bB = bA<<2 + ge + -4
	aB = bA
aZ:
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gf == l0 {
		goto a0
	}
	dL = aB + -1
	if dL < 1 {
		goto g
	}
	bB = bB + -4
	aB = dL
	goto aZ
a1:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
E:
	es = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = 12
	et = *(*int32)(unsafe.Add(a, uint32(es+bZ)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = et
	b0 = i + 16
	eu = m.G0
	x = eu - 48
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b0
	b1 = x + bZ
	Fn2994(m, b1)
	a = m.M
	ev = Fn3065(m, b1, 17039327, b0)
	a = m.M
	if -1 < ev {
		goto a2
	}
	Fn2998(m, x+12)
	a = m.M
	b2 = 0
a3:
	m.G0 = x + 48
	k = b2
	goto c
f:
	Fn4105(m, em)
	a = m.M
	goto a1
aO:
	er = Fn1573(m, L, ah+-1, ah, 0)
	a = m.M
	goto f
a2:
	ew = Fn3011(m, x+12)
	a = m.M
	b2 = ew
	goto a3
aQ:
	b4 = Fn2362(m, 36)
	a = m.M
	if b4 != 0 {
		n = b4
		goto aR
	}
	eB = Fn4137(m)
	a = m.M
	c = eB
	goto aS
D:
	aU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch eJ + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aU+y<<2))) = N
	aV = y
F:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aV + 1
	b9 = 0
	goto aW
aV:
	eI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = eI
	goto D
a5:
	*(*uint16)(unsafe.Add(a, uint32(aU+y<<1))) = uint16(N)
	aV = y
	goto F
a4:
	*(*uint8)(unsafe.Add(a, uint32(aU+y))) = uint8(N)
	eK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aV = eK
	goto F
i:
	Fn2144(m, ab)
	a = m.M
	goto a
a6:
	Z = 41
	fW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(fW) < uint32(Z) {
		goto a7
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < fX-dE {
		G = dE
		goto G
	}
a7:
	fY = Fn2996(m, c, 1, Z)
	a = m.M
	if 0 <= fY {
		goto a8
	}
	dF = -1
a9:
	if dF < 0 {
		goto a
	}
	f2 = Fn4125(m)
	a = m.M
	dG = Fn4796(m)
	a = m.M
	if dG == 0 {
		goto h
	}
	aa = Fn1801(m, dG, 20276392)
	a = m.M
	if aa == 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+87))))
	if f4&2 == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if by+-1 < 0 {
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	bz = by<<2 + f5 + -4
	az = by
ba:
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if f6 == l0 {
		goto bb
	}
	dH = az + -1
	if dH < 1 {
		goto h
	}
	bz = bz + -4
	az = dH
	goto ba
aY:
	cc = l + 4
	aW = *(*int32)(unsafe.Add(a, uint32(cc)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if eL&6 == 0 {
		goto bc
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	cd = O + 41388
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[22]))))
	if eM == 4 {
		goto bd
	}
	ce = 0
	eN = Fn4604(m, cd, 1588, cd)
	a = m.M
	if eN < ce {
		d = ce
		goto j
	}
bd:
	cf = 0
	o = Fn565(m, l)
	a = m.M
	if o < cf {
		d = cf
		goto j
	}
	if o == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	aX = 0
	eO = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	if aY == eO {
		goto be
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25]))) = eQ + -1
	p = aY
bf:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(p))) = aF
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 127
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(p+32))) = uint8(eS)
	b = p
bg:
	if b == 0 {
		D = aX
		E = aX
		goto I
	}
	am = 0
	j = Fn506(m, l, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
	if j == am {
		D = am
		E = am
		goto I
	}
	eT = base.B2i32(o == 1)
	if o == 1 {
		f = 0
		goto J
	}
	aZ = Fn506(m, l, o+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = aZ
	if aZ != 0 {
		f = aZ
		goto J
	}
	h = 0
b:
	D = h
	E = j
I:
	if E == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto m
	}
	Fn2144(m, E)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto n
	}
	Fn2144(m, D)
	a = m.M
n:
	if b == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dd {
		goto o
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = de
	if de != 0 {
		goto o
	}
	Fn2144(m, au)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[25])))
	if fH != 0 {
		goto bh
	}
	fI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[25]))) = 1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24]))) = b
bi:
	d = aX
j:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto L
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto L
	}
	Fn2144(m, l)
	a = m.M
L:
	if d != 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di == 0 {
		ab = e
		goto i
	}
	goto a
l:
	if ch != 0 {
		goto bk
	}
	u = 41
bl:
	if uint32(u) < 1114112 {
		goto bm
	}
	fx = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, fx, 17038760)
	a = m.M
	bt = -1
M:
	if bt < 0 {
		h = f
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto N
	}
	Fn2144(m, j)
	a = m.M
N:
	if f == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	fE = Fn3011(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[25])))
	if fF != 0 {
		goto bn
	}
	fG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[25]))) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24]))) = b
bo:
	d = fE
	goto j
bp:
	cE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	bg = *(*int32)(unsafe.Add(a, uint32(cE+172)))
	if bg != 0 {
		goto bq
	}
	bh = cE
br:
	if bh != bf {
		goto bs
	}
	bk = 1
O:
	if bk == 0 {
		goto bt
	}
	r = Fn3555(m, j, aj)
	a = m.M
	if r == 0 {
		h = f
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cK != 20225472 {
		goto bu
	}
	fh = Fn3003(m, b, r)
	a = m.M
	ap = fh
q:
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	if cO != 0 {
		goto P
	}
	Fn2144(m, r)
	a = m.M
P:
	if ap <= -1 {
		h = f
		goto b
	}
bv:
	if o == 1 {
		goto l
	}
	fo = Fn3006(m, b, 17053331, 2)
	a = m.M
	if fo < 0 {
		h = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	bm = *(*int32)(unsafe.Add(a, uint32(cR+172)))
	if bm != 0 {
		goto bw
	}
	bn = cR
bx:
	if bn != bl {
		goto by
	}
	bq = 1
Q:
	if bq == 0 {
		goto bz
	}
	s = Fn3555(m, B, aj)
	a = m.M
	if s == 0 {
		h = f
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cX != 20225472 {
		goto bA
	}
	fq = Fn3003(m, b, s)
	a = m.M
	ar = fq
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto R
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto R
	}
	Fn2144(m, s)
	a = m.M
R:
	if ar <= -1 {
		h = f
		goto b
	}
	goto l
H:
	ff = Fn2153(m, l)
	a = m.M
	d = ff
	goto j
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26])))
	ba = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if ba != 0 {
		goto bB
	}
	bb = aW
bC:
	if bb != a9 {
		goto bD
	}
	be = 1
S:
	if be == 0 {
		goto H
	}
	fe = Fn3555(m, l, aj)
	a = m.M
	d = fe
	goto j
be:
	cg = Fn2362(m, 36)
	a = m.M
	if cg != 0 {
		p = cg
		goto bf
	}
	eR = Fn4137(m)
	a = m.M
	b = eR
	goto bg
J:
	eU = *(*int32)(unsafe.Add(a, uint32(cc)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+84)))
	ch = eV & 33554432
	if ch != 0 {
		goto bE
	}
	t = 40
bF:
	if uint32(t) < 1114112 {
		goto bG
	}
	eW = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, eW, 17038760)
	a = m.M
	a2 = -1
T:
	if a2 < 0 {
		h = f
		goto b
	}
	if uint32(o) < 3 {
		goto bp
	}
	cj = 2
	if uint32(o) < uint32(cj) {
		goto bH
	}
	ck = cj
bI:
	P = 0
bJ:
	if P == 0 {
		goto bK
	}
	e3 = Fn3006(m, b, 17053331, 2)
	a = m.M
	if e3 < 0 {
		h = f
		goto b
	}
bK:
	A = *(*int32)(unsafe.Add(a, uint32(i+40+P)))
	cl = *(*int32)(unsafe.Add(a, uint32(A+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cl+172)))
	if a4 != 0 {
		goto bL
	}
	a5 = cl
bM:
	if a5 != a3 {
		goto bN
	}
	a8 = 1
U:
	if a8 == 0 {
		goto bO
	}
	q = Fn3555(m, A, aj)
	a = m.M
	if q == 0 {
		h = f
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cr != 20225472 {
		goto bP
	}
	e5 = Fn3003(m, b, q)
	a = m.M
	an = e5
s:
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto V
	}
	Fn2144(m, q)
	a = m.M
V:
	if an <= -1 {
		h = f
		goto b
	}
bQ:
	if P != 0 {
		goto bR
	}
	fc = Fn3006(m, b, 17019355, 5)
	a = m.M
	if fc < 0 {
		h = f
		goto b
	}
bR:
	cy = P + 4
	if ck<<2 != cy {
		P = cy
		goto bJ
	}
	goto l
bE:
	t = 91
	goto bF
bG:
	eX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(eX) < uint32(t) {
		goto bS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < eY-ci {
		z = ci
		goto W
	}
bS:
	eZ = Fn2996(m, b, 1, t)
	a = m.M
	if 0 <= eZ {
		goto bT
	}
	a2 = -1
	goto T
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch e1 + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a0+z<<2))) = t
	a1 = z
X:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a1 + 1
	a2 = 0
	goto T
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	z = e0
	goto W
bV:
	*(*uint16)(unsafe.Add(a, uint32(a0+z<<1))) = uint16(t)
	a1 = z
	goto X
bU:
	*(*uint8)(unsafe.Add(a, uint32(a0+z))) = uint8(t)
	e2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a1 = e2
	goto X
bH:
	ck = o
	goto bI
bO:
	if A != 0 {
		goto bW
	}
	e8 = Fn3006(m, b, 16998968, 6)
	a = m.M
	ao = e8
t:
	if ao < 0 {
		h = f
		goto b
	}
	goto bQ
u:
	a8 = a7
	goto U
bL:
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if co < 1 {
		a7 = cn
		goto u
	}
	a6 = a4 + 16
	cp = co
bX:
	e4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e4 == a3 {
		goto bY
	}
	cq = cp + -1
	if cq == 0 {
		a7 = cn
		goto u
	}
	a6 = a6 + 4
	cp = cq
	goto bX
bZ:
	a7 = base.B2i32(a3 == 20217688)
	goto u
bN:
	cm = *(*int32)(unsafe.Add(a, uint32(a5+128)))
	if cm != 0 {
		a5 = cm
		goto bM
	}
	goto bZ
bY:
	a8 = 1
	goto U
bP:
	if cr == 20189268 {
		e6 = Fn1684(m, b, q, 10, 0)
		a = m.M
		an = e6
		goto s
	}
	Q = Fn2152(m, q)
	a = m.M
	if Q == 0 {
		an = -1
		goto s
	}
	e7 = Fn3003(m, b, Q)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto Y
	}
	Fn2144(m, Q)
	a = m.M
Y:
	an = e7
	goto s
bW:
	e9 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if e9 == 20189268 {
		fa = Fn1684(m, b, A, 10, 0)
		a = m.M
		ao = fa
		goto t
	}
	R = Fn2153(m, A)
	a = m.M
	if R == 0 {
		ao = -1
		goto t
	}
	fb = Fn3003(m, b, R)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto Z
	}
	Fn2144(m, R)
	a = m.M
Z:
	ao = fb
	goto t
v:
	be = bd
	goto S
bB:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if cB < 1 {
		bd = cA
		goto v
	}
	bc = ba + 16
	cC = cB
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fd == a9 {
		goto b1
	}
	cD = cC + -1
	if cD == 0 {
		bd = cA
		goto v
	}
	bc = bc + 4
	cC = cD
	goto b0
b2:
	bd = base.B2i32(a9 == 20217688)
	goto v
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(bb+128)))
	if cz != 0 {
		bb = cz
		goto bC
	}
	goto b2
b1:
	be = 1
	goto S
bt:
	if j != 0 {
		goto b3
	}
	fk = Fn3006(m, b, 16998968, 6)
	a = m.M
	aq = fk
w:
	if aq < 0 {
		h = f
		goto b
	}
	goto bv
x:
	bk = bj
	goto O
bq:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if cH < 1 {
		bj = cG
		goto x
	}
	bi = bg + 16
	cI = cH
b4:
	fg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fg == bf {
		goto b5
	}
	cJ = cI + -1
	if cJ == 0 {
		bj = cG
		goto x
	}
	bi = bi + 4
	cI = cJ
	goto b4
b6:
	bj = base.B2i32(bf == 20217688)
	goto x
bs:
	cF = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if cF != 0 {
		bh = cF
		goto br
	}
	goto b6
b5:
	bk = 1
	goto O
bu:
	if cK == 20189268 {
		fi = Fn1684(m, b, r, 10, 0)
		a = m.M
		ap = fi
		goto q
	}
	S = Fn2152(m, r)
	a = m.M
	if S == 0 {
		ap = -1
		goto q
	}
	fj = Fn3003(m, b, S)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto aa
	}
	Fn2144(m, S)
	a = m.M
aa:
	ap = fj
	goto q
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if fl == 20189268 {
		fm = Fn1684(m, b, j, 10, 0)
		a = m.M
		aq = fm
		goto w
	}
	T = Fn2153(m, j)
	a = m.M
	if T == 0 {
		aq = -1
		goto w
	}
	fn = Fn3003(m, b, T)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto ab
	}
	Fn2144(m, T)
	a = m.M
ab:
	aq = fn
	goto w
bz:
	if B != 0 {
		goto b7
	}
	ft = Fn3006(m, b, 16998968, 6)
	a = m.M
	as = ft
y:
	if as < 0 {
		h = f
		goto b
	}
	goto l
z:
	bq = bp
	goto Q
bw:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if cU < 1 {
		bp = cT
		goto z
	}
	bo = bm + 16
	cV = cU
b8:
	fp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fp == bl {
		goto b9
	}
	cW = cV + -1
	if cW == 0 {
		bp = cT
		goto z
	}
	bo = bo + 4
	cV = cW
	goto b8
ca:
	bp = base.B2i32(bl == 20217688)
	goto z
by:
	cS = *(*int32)(unsafe.Add(a, uint32(bn+128)))
	if cS != 0 {
		bn = cS
		goto bx
	}
	goto ca
b9:
	bq = 1
	goto Q
bA:
	if cX == 20189268 {
		fr = Fn1684(m, b, s, 10, 0)
		a = m.M
		ar = fr
		goto r
	}
	U = Fn2152(m, s)
	a = m.M
	if U == 0 {
		ar = -1
		goto r
	}
	fs = Fn3003(m, b, U)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto ac
	}
	Fn2144(m, U)
	a = m.M
ac:
	ar = fs
	goto r
b7:
	fu = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if fu == 20189268 {
		fv = Fn1684(m, b, B, 10, 0)
		a = m.M
		as = fv
		goto y
	}
	V = Fn2153(m, B)
	a = m.M
	if V == 0 {
		as = -1
		goto y
	}
	fw = Fn3003(m, b, V)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto ad
	}
	Fn2144(m, V)
	a = m.M
ad:
	as = fw
	goto y
bk:
	u = 93
	goto bl
bm:
	fy = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(fy) < uint32(u) {
		goto cb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < fz-c4 {
		C = c4
		goto ae
	}
cb:
	fA = Fn2996(m, b, 1, u)
	a = m.M
	if 0 <= fA {
		goto cc
	}
	bt = -1
	goto M
ae:
	br = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch fC + -1 {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(br+C<<2))) = u
	bs = C
af:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bs + 1
	bt = 0
	goto M
cc:
	fB = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = fB
	goto ae
ce:
	*(*uint16)(unsafe.Add(a, uint32(br+C<<1))) = uint16(u)
	bs = C
	goto af
cd:
	*(*uint8)(unsafe.Add(a, uint32(br+C))) = uint8(u)
	fD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bs = fD
	goto af
bn:
	Fn2365(m, b)
	a = m.M
	goto bo
K:
	goto bi
bh:
	Fn2365(m, b)
	a = m.M
	goto K
bj:
	if ak == 0 {
		goto ag
	}
	fJ = Fn3006(m, c, 17053331, 2)
	a = m.M
	if -1 < fJ {
		goto ag
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ah
	}
	Fn2144(m, e)
	a = m.M
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto a
	}
	ab = d
	goto i
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dn != 20225472 {
		goto cf
	}
	fK = Fn3003(m, c, e)
	a = m.M
	aw = fK
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < aw {
		goto cg
	}
	if 1073741823 < ax {
		goto ai
	}
	dq = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto ai
	}
	Fn2144(m, e)
	a = m.M
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds == 0 {
		ab = d
		goto i
	}
	goto a
cf:
	if dn == 20189268 {
		fL = Fn1684(m, c, e, 10, 0)
		a = m.M
		aw = fL
		goto A
	}
	W = Fn2152(m, e)
	a = m.M
	if W == 0 {
		aw = -1
		goto A
	}
	fM = Fn3003(m, c, W)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dp
	if dp != 0 {
		goto aj
	}
	Fn2144(m, W)
	a = m.M
aj:
	aw = fM
	goto A
cg:
	if 1073741823 < ax {
		goto ak
	}
	dt = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ak
	}
	Fn2144(m, e)
	a = m.M
ak:
	X = 61
	fN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(fN) < uint32(X) {
		goto ch
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	du = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if 0 < fO-du {
		F = du
		goto al
	}
ch:
	fP = Fn2996(m, c, 1, X)
	a = m.M
	if 0 <= fP {
		goto ci
	}
	dv = -1
cj:
	if -1 < dv {
		goto ck
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx == 0 {
		ab = d
		goto i
	}
	goto a
ck:
	dy = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dy != 20225472 {
		goto cl
	}
	fT = Fn3003(m, c, d)
	a = m.M
	ay = fT
B:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto am
	}
	Fn2144(m, d)
	a = m.M
am:
	if ay < 0 {
		goto a
	}
	dD = ak + 1
	if dD != aO {
		ak = dD
		goto aX
	}
	goto a6
al:
	bu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch fR + -1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bu+F<<2))) = X
	bv = F
an:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bv + 1
	dv = 0
	goto cj
ci:
	fQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	F = fQ
	goto al
cn:
	*(*uint16)(unsafe.Add(a, uint32(bu+F<<1))) = uint16(X)
	bv = F
	goto an
cm:
	*(*uint8)(unsafe.Add(a, uint32(bu+F))) = uint8(X)
	fS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bv = fS
	goto an
cl:
	if dy == 20189268 {
		fU = Fn1684(m, c, d, 10, 0)
		a = m.M
		ay = fU
		goto B
	}
	Y = Fn2152(m, d)
	a = m.M
	if Y == 0 {
		ay = -1
		goto B
	}
	fV = Fn3003(m, c, Y)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto ao
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	if dA != 0 {
		goto ao
	}
	Fn2144(m, Y)
	a = m.M
ao:
	ay = fV
	goto B
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch f0 + -1 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+G<<2))) = Z
	bx = G
ap:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bx + 1
	dF = 0
	goto a9
a8:
	fZ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = fZ
	goto G
cp:
	*(*uint16)(unsafe.Add(a, uint32(bw+G<<1))) = uint16(Z)
	bx = G
	goto ap
co:
	*(*uint8)(unsafe.Add(a, uint32(bw+G))) = uint8(Z)
	f1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bx = f1
	goto ap
cq:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto aq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto aq
	}
	Fn2144(m, g)
	a = m.M
aq:
	f8 = Fn3011(m, c)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	f9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	if f9 != 0 {
		goto cr
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24]))) = c
cs:
	k = f8
	goto c
h:
	Fn4105(m, f2)
	a = m.M
	goto cq
bb:
	f7 = Fn1573(m, aa, az+-1, az, 0)
	a = m.M
	goto h
cr:
	Fn2365(m, c)
	a = m.M
	goto cs
ct:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ar
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ar
	}
	Fn2144(m, g)
	a = m.M
ar:
	if c == 0 {
		goto as
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dP
	if dP != 0 {
		goto C
	}
	Fn2144(m, aC)
	a = m.M
C:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	gh = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[25])))
	if gh != 0 {
		goto cu
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c))) = gi
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[25]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24]))) = c
cv:
	k = 0
	goto c
g:
	Fn4105(m, gb)
	a = m.M
	goto ct
a0:
	gg = Fn1573(m, ac, aB+-1, aB, 0)
	a = m.M
	goto g
as:
	goto cv
cu:
	Fn2365(m, c)
	a = m.M
	goto as
}
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, a0, f, v, ab, a1, N, ac, a2, a3, a4, a5, a6, Y, a7 int32
	var a8, ad, a9, ba, O, bb, r, bc, w, bd, be, ae, af, P, bf, x int32
	var ag, k, ah, bg, bh, ai, aj, Q, bi, s, bj, y, bk, bl, ak, al int32
	var R, bm, h, bn, z, bo, bp, am, an, bq, A, br, bs, ao, ap, aq int32
	var l, ar, bt, bu, as, at, S, bv, e, bw, B, bx, by, au, av, bz int32
	var C, bA, bB, aw, ax, bC, D, bD, bE, ay, az, bF, E, bG, bH, aA int32
	var aB, T, bI, F, aC, n, aD, bJ, bK, aE, aF, U, bL, i, bM, G int32
	var bN, bO, aG, aH, aI, o, aJ, bP, bQ, aK, aL, V, bR, t, bS, H int32
	var bT, bU, aM, aN, p, q, b, bV, I, bW, bX, aO, aP, bY, J, bZ int32
	var b0, aQ, aR, b1, K, b2, b3, aS, aT, b4, L, b5, b6, aU, aV, c int32
	var d, aW, aX, g, j, u, W, aY, aZ, X int32
	_, _ = a5, a9
	if l1 == 0 {
		return 20198636
	}
	Z = 16879720
	aa = 0
	a0 = m.G0
	f = a0 - 112
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(v+788)))
	if uint32(ab) <= uint32(f) {
		Y = aa
		goto h
	}
	if uint32(f) < uint32(ab+-16384) {
		Y = aa
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if uint32(f) < uint32(a1) {
		goto s
	}
	N = v + 44
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if ac != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(v+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Z
	a3 = base.I32_div_s(a2-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	a5 = Fn4108(m, v, a4, 16857192, f+16)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a6 + -1
t:
	Y = base.B2i32(ac == 0)
h:
	m.G0 = f + 112
	if Y != 0 {
		return 0
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ba + -1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	default:
		b = 0
	}
b:
	bV = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	I = Fn1648(m, bV)
	a = m.M
	if I == 0 {
		g = b
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	bX = Fn2171(m, b, bW, I)
	a = m.M
	if bX < 0 {
		c = b
		d = I
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	if aP != 0 {
		goto i
	}
	Fn2144(m, I)
	a = m.M
i:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	J = Fn1648(m, bY)
	a = m.M
	if J == 0 {
		g = b
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	b0 = Fn2171(m, b, bZ, J)
	a = m.M
	if b0 < 0 {
		c = b
		d = J
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		goto j
	}
	Fn2144(m, J)
	a = m.M
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	K = Fn1648(m, b1)
	a = m.M
	if K == 0 {
		g = b
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	b3 = Fn2171(m, b, b2, K)
	a = m.M
	if b3 < 0 {
		c = b
		d = K
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	if aT != 0 {
		goto k
	}
	Fn2144(m, K)
	a = m.M
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	L = Fn1648(m, b4)
	a = m.M
	if L == 0 {
		g = b
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	b6 = Fn2171(m, b, b5, L)
	a = m.M
	if b6 < 0 {
		c = b
		d = L
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	if aV != 0 {
		goto l
	}
	Fn2144(m, L)
	a = m.M
l:
	X = b
g:
	return X
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(v+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	a8 = base.I32_div_s(a7-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	ad = f + 32
	a9 = Fn12657(m, ad, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = 0
	if u == W {
		X = W
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		X = W
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		X = W
		goto g
	}
	Fn2144(m, u)
	a = m.M
	return 0
d:
	u = j
	goto f
c:
	j = g
	goto d
a:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		u = c
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		u = c
		goto f
	}
	Fn2144(m, d)
	a = m.M
	u = c
	goto f
e:
	Fn2144(m, q)
	a = m.M
	b = p
	goto b
B:
	V = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	t = Fn2626(m, bR, V, V)
	a = m.M
	if t == V {
		j = V
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = Fn3539(m, l0, bS, 1601)
	a = m.M
	if H == 0 {
		g = t
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bU = Fn2171(m, t, bT, H)
	a = m.M
	if bU == -1 {
		c = t
		d = H
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		b = t
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		b = t
		goto b
	}
	p = t
	q = H
	goto e
A:
	U = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	i = Fn2626(m, bL, U, U)
	a = m.M
	if i == U {
		j = U
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = Fn3577(m, l0, bM)
	a = m.M
	if G == 0 {
		g = i
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+884)))
	bO = Fn2171(m, i, bN, G)
	a = m.M
	if bO == -1 {
		c = i
		d = G
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	if aH != 0 {
		goto m
	}
	Fn2144(m, G)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aI != 0 {
		goto C
	}
	o = 20198636
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
E:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	bQ = Fn2171(m, i, bP, o)
	a = m.M
	if bQ == -1 {
		c = i
		d = o
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		b = i
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL == 0 {
		p = i
		q = o
		goto e
	}
	b = i
	goto b
z:
	T = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	F = Fn2626(m, bI, T, T)
	a = m.M
	if F == T {
		j = T
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 0 {
		goto F
	}
	n = 20198636
G:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	bK = Fn2171(m, F, bJ, n)
	a = m.M
	if bK == -1 {
		c = F
		d = n
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		b = F
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF == 0 {
		p = F
		q = n
		goto e
	}
	b = F
	goto b
y:
	S = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	e = Fn2626(m, bv, S, S)
	a = m.M
	if e == S {
		j = S
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = Fn3540(m, l0, bw)
	a = m.M
	if B == 0 {
		g = e
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+656)))
	by = Fn2171(m, e, bx, B)
	a = m.M
	if by == -1 {
		c = e
		d = B
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto n
	}
	Fn2144(m, B)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	C = Fn3539(m, l0, bz, 1601)
	a = m.M
	if C == 0 {
		g = e
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bB = Fn2171(m, e, bA, C)
	a = m.M
	if bB == -1 {
		c = e
		d = C
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto o
	}
	Fn2144(m, C)
	a = m.M
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	D = Fn3539(m, l0, bC, 1598)
	a = m.M
	if D == 0 {
		g = e
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+808)))
	bE = Fn2171(m, e, bD, D)
	a = m.M
	if bE == -1 {
		c = e
		d = D
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		goto p
	}
	Fn2144(m, D)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	E = Fn3539(m, l0, bF, 1601)
	a = m.M
	if E == 0 {
		g = e
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+812)))
	bH = Fn2171(m, e, bG, E)
	a = m.M
	if bH == -1 {
		c = e
		d = E
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		b = e
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB == 0 {
		p = e
		q = E
		goto e
	}
	b = e
	goto b
x:
	R = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	h = Fn2626(m, bm, R, R)
	a = m.M
	if h == R {
		j = R
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = Fn3539(m, l0, bn, 1591)
	a = m.M
	if z == 0 {
		g = h
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	bp = Fn2171(m, h, bo, z)
	a = m.M
	if bp == -1 {
		c = h
		d = z
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto q
	}
	Fn2144(m, z)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	A = Fn3539(m, l0, bq, 1601)
	a = m.M
	if A == 0 {
		g = h
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bs = Fn2171(m, h, br, A)
	a = m.M
	if bs == -1 {
		c = h
		d = A
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	if ap != 0 {
		goto r
	}
	Fn2144(m, A)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aq != 0 {
		goto I
	}
	l = 20198636
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar + 1
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+900)))
	bu = Fn2171(m, h, bt, l)
	a = m.M
	if bu == -1 {
		c = h
		d = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		b = h
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at == 0 {
		p = h
		q = l
		goto e
	}
	b = h
	goto b
w:
	Q = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	s = Fn2626(m, bi, Q, Q)
	a = m.M
	if s == Q {
		j = Q
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = Fn3539(m, l0, bj, 1601)
	a = m.M
	if y == 0 {
		g = s
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+892)))
	bl = Fn2171(m, s, bk, y)
	a = m.M
	if bl == -1 {
		c = s
		d = y
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ak {
		b = s
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al == 0 {
		p = s
		q = y
		goto e
	}
	b = s
	goto b
v:
	P = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	x = Fn2626(m, bf, P, P)
	a = m.M
	if x == P {
		j = P
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ag != 0 {
		goto L
	}
	k = 20198636
M:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
N:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	bh = Fn2171(m, x, bg, k)
	a = m.M
	if bh == -1 {
		c = x
		d = k
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		b = x
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj == 0 {
		p = x
		q = k
		goto e
	}
	b = x
	goto b
u:
	O = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	r = Fn2626(m, bb, O, O)
	a = m.M
	if r == O {
		j = O
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = Fn3540(m, l0, bc)
	a = m.M
	if w == 0 {
		g = r
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	be = Fn2171(m, r, bd, w)
	a = m.M
	if be == -1 {
		c = r
		d = w
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		b = r
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af == 0 {
		p = r
		q = w
		goto e
	}
	b = r
	goto b
L:
	k = ag
	goto M
I:
	l = aq
	goto J
F:
	n = aC
	goto G
C:
	o = aI
	goto D
}
func Fn4050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, et, b, t, eu, bx, aQ, aR, ev, aj, ew, by, ex, N, bz, bA int32
	var O, ak, bB, bC, bD, aS, bE, ey, ez, bF, bG, eA, P, eB, eC, eD int32
	var eE, eF, o, al, bH, bI, bJ, bK, bL, l, eG, y, eH, am, bM, bN int32
	var bO, bP, eI, bQ, z, aT, d, bR, eJ, an, eK, ao, eL, bS, ap, eM int32
	var aU, A, bT, bU, bV, bW, aV, bX, bY, bZ, aW, b0, b1, eN, Q, b2 int32
	var eO, eP, aX, eQ, eR, eS, R, b3, b4, eT, b5, eU, aq, b6, b7, b8 int32
	var b9, eV, ca, B, aY, e, cb, eW, ar, eX, as, eY, cc, at, eZ, aZ int32
	var C, cd, ce, cf, cg, a0, ch, ci, cj, a1, ck, cl, e0, S, cm, e1 int32
	var e2, a2, e3, e4, e5, T, cn, co, e6, cp, U, a3, f, cq, e7, au int32
	var e8, av, e9, cr, aw, fa, a4, D, cs, ct, cu, cv, a5, cw, cx, cy int32
	var a6, cz, cA, fb, V, cB, fc, fd, a7, fe, ff, fg, W, cC, cD, fh int32
	var cE, X, a8, g, cF, fi, ax, fj, ay, fk, cG, az, fl, a9, E, cH int32
	var cI, cJ, cK, ba, cL, cM, cN, bb, cO, cP, fm, Y, cQ, fn, fo, bc int32
	var fp, fq, fr, Z, cR, cS, fs, cT, bd, u, aa, cU, cV, be, ab, bf int32
	var cW, cX, F, cY, cZ, c0, c1, c2, i, p, c3, c4, c5, ft, ac, fu int32
	var aA, aB, fv, fw, c6, v, c7, bg, c8, c9, da, aC, fx, fy, bh, db int32
	var dc, dd, de, df, dg, bi, dh, fz, di, fA, j, fB, aD, aE, fC, fD int32
	var dj, q, dk, dl, dm, dn, do, bj, dp, fE, dq, fF, c, fG, fH, G int32
	var dr, fI, bk, fJ, fK, fL, bl, ds, dt, fM, ad, bm, du, dv, aF, fN int32
	var fO, H, dw, fP, bn, fQ, fR, fS, bo, dx, dy, fT, ae, bp, dz, dA int32
	var aG, fU, I, dB, dC, dD, dE, dF, dG, J, fV, af, aH, dH, fW, fX int32
	var fY, w, fZ, f0, f1, f2, f3, f4, f5, aI, dI, dJ, k, r, f6, f7 int32
	var f8, dK, f9, ga, dL, dM, K, dN, dO, aJ, bq, h, dP, gb, aK, gc int32
	var aL, gd, dQ, aM, ge, br, L, dR, dS, dT, dU, bs, dV, dW, dX, bt int32
	var dY, dZ, gf, ag, d0, gg, gh, d1, d2, d3, d4, d5, d6, d7, gi, d8 int32
	var aN, d9, ea, bu, gj, gk, gl, gm, n, ah, eb, ec, ed, gn, gp, x int32
	var ee, ef, gq, eg, eh, ei, gr, ej, aO, ek, el, s, em, en, eo, ep int32
	var eq, ai int32
	var er, bv, es, bw int64
	_, _, _, _, _, _, _, _, _, _, _ = eR, eS, e4, e5, ff, fg, fq, fr, f4, gk, gl
	aP = 0
	et = m.G0
	b = et - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == aP {
		o = aP
		goto a
	}
	if t == 0 {
		o = aP
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(eu+84)))
	if bx&67108864 == 0 {
		goto V
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = Fn3721(m, aR, 2)
	a = m.M
	if ev == aQ {
		goto W
	}
	aj = aR + 88
	ew = *(*int32)(unsafe.Add(a, uint32(aj)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = by
	ex = *(*int32)(unsafe.Add(a, _consts[27]))
	N = Fn3052(m, 16924155)
	a = m.M
	if N == by {
		goto u
	}
	Fn4107(m, aR, ex, N)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto u
	}
	Fn2144(m, N)
	a = m.M
u:
	O = 0
	Fn4119(m, 16924106, O)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ak == O {
		o = O
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bB {
		o = O
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bC
	if bC != 0 {
		o = O
		goto a
	}
	Fn2144(m, ak)
	a = m.M
	al = 0
v:
	if al == 0 {
		goto X
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bH == 0 {
		goto Y
	}
	Fn2361(m, bH)
	a = m.M
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bI == 0 {
		goto Z
	}
	Fn2361(m, bI)
	a = m.M
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ == 0 {
		goto aa
	}
	Fn2361(m, bJ)
	a = m.M
aa:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	*(*int64)(unsafe.Add(a, uint32(l0))) = er
	bK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bK == 0 {
		goto ab
	}
	Fn2361(m, bK)
	a = m.M
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bL == 0 {
		goto ac
	}
	Fn2361(m, bL)
	a = m.M
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	ai = 0
r:
	m.G0 = b + 16
	return ai
X:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(l+84)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG << 30 >> 31 & l
	y = 16790470
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if eH&2 == 0 {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(l+432)))
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bM {
		bQ = am
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bM + 1
	z = am
ae:
	if z == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	aT = 0
	d = Fn3114(m, z, b+12)
	a = m.M
	if d == aT {
		R = aT
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&3 == 0 {
		A = d
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eJ != 0 {
		goto af
	}
	b2 = d - d
ag:
	if bR == b2 {
		goto ah
	}
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, eP, 16867209)
	a = m.M
	R = eO
w:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = R
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b3 {
		b5 = R
		goto ai
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b4
	if b4 != 0 {
		goto aj
	}
	Fn2144(m, z)
	a = m.M
aj:
	eT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b5 = eT
ai:
	if b5 == 0 {
		s = y
		goto b
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if eU&2 == 0 {
		goto ak
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l+440)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		ca = aq
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b6 + 1
	B = aq
al:
	if B == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	aY = 0
	e = Fn3114(m, B, b+12)
	a = m.M
	if e == aY {
		T = aY
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&3 == 0 {
		C = e
		goto d
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eW != 0 {
		goto am
	}
	cm = e - e
an:
	if cb == cm {
		goto ao
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, e2, 16867209)
	a = m.M
	T = e1
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		cp = T
		goto ap
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto aq
	}
	Fn2144(m, B)
	a = m.M
aq:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cp = e6
ap:
	if cp == 0 {
		s = y
		goto b
	}
	U = Fn2621(m, l)
	a = m.M
	if U == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	a3 = 0
	f = Fn3114(m, U, b+12)
	a = m.M
	if f == a3 {
		W = a3
		goto y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f&3 == 0 {
		D = f
		goto e
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e7 != 0 {
		goto ar
	}
	cB = f - f
as:
	if cq == cB {
		goto at
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, fd, 16867209)
	a = m.M
	W = fc
y:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = W
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		cE = W
		goto au
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto av
	}
	Fn2144(m, U)
	a = m.M
av:
	fh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cE = fh
au:
	if cE == 0 {
		s = y
		goto b
	}
	X = Fn2152(m, l1)
	a = m.M
	if X != 0 {
		goto aw
	}
	s = 16878805
b:
	em = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if em == 0 {
		goto ax
	}
	Fn2361(m, em)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if en == 0 {
		goto ay
	}
	Fn2361(m, en)
	a = m.M
ay:
	eo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eo == 0 {
		goto az
	}
	Fn2361(m, eo)
	a = m.M
az:
	es = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	*(*int64)(unsafe.Add(a, uint32(l0))) = es
	ep = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ep == 0 {
		goto aA
	}
	Fn2361(m, ep)
	a = m.M
aA:
	eq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if eq == 0 {
		goto aB
	}
	Fn2361(m, eq)
	a = m.M
aB:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	ai = s
	goto r
a:
	al = o
	goto v
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if eA&64 != 0 {
		goto aC
	}
	P = l1
aD:
	eB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+84)))
	if -1 < eC {
		goto s
	}
	if -1 < bx {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if eD&1073741824 == 0 {
		goto s
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if eE&64 == 0 {
		goto s
	}
	eF = Fn2627(m, P, t)
	a = m.M
	al = eF
	goto v
W:
	bD = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bD < 1 {
		o = aQ
		goto a
	}
	aS = t + 16
	bE = bD
aE:
	ey = *(*int32)(unsafe.Add(a, uint32(aS)))
	ez = Fn4118(m, l1, ey)
	a = m.M
	if ez != 0 {
		goto aF
	}
	bF = bE + -1
	if bF == 0 {
		o = aQ
		goto a
	}
	aS = aS + 4
	bE = bF
	goto aE
aF:
	al = 1
	goto v
s:
	o = base.B2i32(P == t)
	goto a
aC:
	P = bG
	goto aD
G:
	z = bQ
	goto ae
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bO = Fn12692(m, bN, 46)
	a = m.M
	if bO != 0 {
		goto aG
	}
	bP = bN
aH:
	eI = Fn3052(m, bP)
	a = m.M
	bQ = eI
	goto G
aG:
	bP = bO + 1
	goto aH
ah:
	aX = Fn2358(m, bR+1)
	a = m.M
	if aX != 0 {
		goto aI
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = Fn1132(m, eQ)
	a = m.M
	R = aT
	goto w
f:
	b2 = Q - d
	goto ag
c:
	bT = A + -5
	bU = A + -4
aJ:
	bV = 4
	bW = bT + bV
	aV = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aV)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aV
		goto aJ
	}
	bZ = bW
	aW = aV
aK:
	b0 = 1
	b1 = bZ + b0
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eN != 0 {
		bZ = b1
		aW = aW + b0
		goto aK
	}
	Q = b1
	goto f
af:
	an = d + 1
	if an&3 == 0 {
		A = an
		goto c
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eK == 0 {
		Q = an
		goto f
	}
	ao = d + 2
	if ao&3 == 0 {
		A = ao
		goto c
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eL == 0 {
		Q = ao
		goto f
	}
	bS = 3
	ap = d + bS
	if ap&bS == 0 {
		A = ap
		goto c
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eM == 0 {
		Q = ap
		goto f
	}
	aU = d + 4
	if aU&3 != 0 {
		Q = aU
		goto f
	}
	A = aU
	goto c
aI:
	eS = Fn12680(m, aX, d)
	a = m.M
	R = aX
	goto w
H:
	B = ca
	goto al
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	b8 = Fn12692(m, b7, 46)
	a = m.M
	if b8 != 0 {
		goto aL
	}
	b9 = b7
aM:
	eV = Fn3052(m, b9)
	a = m.M
	ca = eV
	goto H
aL:
	b9 = b8 + 1
	goto aM
ao:
	a2 = Fn2358(m, cb+1)
	a = m.M
	if a2 != 0 {
		goto aN
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = Fn1132(m, e3)
	a = m.M
	T = aY
	goto x
g:
	cm = S - e
	goto an
d:
	cd = C + -5
	ce = C + -4
aO:
	cf = 4
	cg = cd + cf
	a0 = ce + cf
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	ci = -2139062144
	if (16843008-ch|ch)&ci == ci {
		cd = cg
		ce = a0
		goto aO
	}
	cj = cg
	a1 = a0
aP:
	ck = 1
	cl = cj + ck
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if e0 != 0 {
		cj = cl
		a1 = a1 + ck
		goto aP
	}
	S = cl
	goto g
am:
	ar = e + 1
	if ar&3 == 0 {
		C = ar
		goto d
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if eX == 0 {
		S = ar
		goto g
	}
	as = e + 2
	if as&3 == 0 {
		C = as
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eY == 0 {
		S = as
		goto g
	}
	cc = 3
	at = e + cc
	if at&cc == 0 {
		C = at
		goto d
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if eZ == 0 {
		S = at
		goto g
	}
	aZ = e + 4
	if aZ&3 != 0 {
		S = aZ
		goto g
	}
	C = aZ
	goto d
aN:
	e5 = Fn12680(m, a2, e)
	a = m.M
	T = a2
	goto x
at:
	a7 = Fn2358(m, cq+1)
	a = m.M
	if a7 != 0 {
		goto aQ
	}
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	ff = Fn1132(m, fe)
	a = m.M
	W = a3
	goto y
h:
	cB = V - f
	goto as
e:
	cs = D + -5
	ct = D + -4
aR:
	cu = 4
	cv = cs + cu
	a5 = ct + cu
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	cx = -2139062144
	if (16843008-cw|cw)&cx == cx {
		cs = cv
		ct = a5
		goto aR
	}
	cy = cv
	a6 = a5
aS:
	cz = 1
	cA = cy + cz
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if fb != 0 {
		cy = cA
		a6 = a6 + cz
		goto aS
	}
	V = cA
	goto h
ar:
	au = f + 1
	if au&3 == 0 {
		D = au
		goto e
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if e8 == 0 {
		V = au
		goto h
	}
	av = f + 2
	if av&3 == 0 {
		D = av
		goto e
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if e9 == 0 {
		V = av
		goto h
	}
	cr = 3
	aw = f + cr
	if aw&cr == 0 {
		D = aw
		goto e
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if fa == 0 {
		V = aw
		goto h
	}
	a4 = f + 4
	if a4&3 != 0 {
		V = a4
		goto h
	}
	D = a4
	goto e
aQ:
	fg = Fn12680(m, a7, f)
	a = m.M
	W = a7
	goto y
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	a8 = 0
	g = Fn3114(m, X, b+12)
	a = m.M
	if g == a8 {
		Z = a8
		goto z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g&3 == 0 {
		E = g
		goto i
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fi != 0 {
		goto aT
	}
	cQ = g - g
aU:
	if cF == cQ {
		goto aV
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, fo, 16867209)
	a = m.M
	Z = fn
z:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Z
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		cT = Z
		goto aW
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto aX
	}
	Fn2144(m, X)
	a = m.M
aX:
	fs = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cT = fs
aW:
	if cT != 0 {
		goto aY
	}
	s = 16930236
	goto b
aV:
	bc = Fn2358(m, cF+1)
	a = m.M
	if bc != 0 {
		goto aZ
	}
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	fq = Fn1132(m, fp)
	a = m.M
	Z = a8
	goto z
j:
	cQ = Y - g
	goto aU
i:
	cH = E + -5
	cI = E + -4
a0:
	cJ = 4
	cK = cH + cJ
	ba = cI + cJ
	cL = *(*int32)(unsafe.Add(a, uint32(ba)))
	cM = -2139062144
	if (16843008-cL|cL)&cM == cM {
		cH = cK
		cI = ba
		goto a0
	}
	cN = cK
	bb = ba
a1:
	cO = 1
	cP = cN + cO
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fm != 0 {
		cN = cP
		bb = bb + cO
		goto a1
	}
	Y = cP
	goto j
aT:
	ax = g + 1
	if ax&3 == 0 {
		E = ax
		goto i
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if fj == 0 {
		Y = ax
		goto j
	}
	ay = g + 2
	if ay&3 == 0 {
		E = ay
		goto i
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if fk == 0 {
		Y = ay
		goto j
	}
	cG = 3
	az = g + cG
	if az&cG == 0 {
		E = az
		goto i
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if fl == 0 {
		Y = az
		goto j
	}
	a9 = g + 4
	if a9&3 != 0 {
		Y = a9
		goto j
	}
	E = a9
	goto i
aZ:
	fr = Fn12680(m, bc, g)
	a = m.M
	Z = bc
	goto z
aY:
	bd = 0
	u = Fn3052(m, 16897477)
	a = m.M
	if u == bd {
		i = bd
		goto k
	}
	aa = Fn3052(m, 16879078)
	a = m.M
	if aa != 0 {
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		i = bd
		goto k
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	be = 0
	if cV == be {
		c2 = be
		goto I
	}
	i = be
k:
	if i == 0 {
		goto l
	}
	p = Fn2166(m, i, 16878148)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto J
	}
	Fn2144(m, i)
	a = m.M
J:
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c5 = 1
	ft = m.G0
	ac = ft - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b
	fu = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	if aB == fu {
		goto a3
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28]))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29]))) = fw + -1
	Fn2197(m, aB)
	a = m.M
	v = aB
a4:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	c7 = c5
	bg = v + 16
	c8 = 0
a5:
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c9 + 4
	da = 1
	aC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if c8&da != 0 {
		bh = da
		goto a6
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx+85))))
	bh = int32(uint32(fy&64) >> 6)
a6:
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < db {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = db + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(bg))) = aC
	dc = c7 + -1
	if dc != 0 {
		c7 = dc
		bg = bg + 4
		c8 = bh
		goto a5
	}
	if bh == 0 {
		j = v
		goto K
	}
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	de = *(*int32)(unsafe.Add(a, uint32(dd+3836)))
	df = de + 4
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bi = v + -8
	*(*int32)(unsafe.Add(a, uint32(dg))) = bi
	dh = v + -4
	fz = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dg | fz&3
	di = dd + 3824
	fA = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = fA + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = de
	*(*int32)(unsafe.Add(a, uint32(df))) = bi
	j = v
K:
	m.G0 = ac + 16
	if j == 0 {
		goto m
	}
	fB = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[30])))
	if aE == fB {
		goto a8
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[30]))) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[31]))) = fD + -1
	Fn2197(m, aE)
	a = m.M
	q = aE
a9:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[7]))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+3836)))
	dn = dm + 4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bj = q + -8
	*(*int32)(unsafe.Add(a, uint32(do))) = bj
	dp = q + -4
	fE = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = do | fE&3
	*(*int32)(unsafe.Add(a, uint32(q+28))) = dk
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = dk
	dq = dl + 3824
	fF = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = fF + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dm
	*(*int32)(unsafe.Add(a, uint32(dn))) = bj
	c = q
ba:
	if c == 0 {
		goto t
	}
	fG = 20150632
	fH = m.G0
	G = fH - 16
	m.G0 = G
	dr = Fn3052(m, 16917087)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dr
	if dr != 0 {
		goto bb
	}
	aF = -1
A:
	m.G0 = G + 16
	if aF < 0 {
		goto t
	}
	fN = 20150632
	fO = m.G0
	H = fO - 16
	m.G0 = H
	dw = Fn3052(m, 16844031)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dw
	if dw != 0 {
		goto bc
	}
	aG = -1
B:
	m.G0 = H + 16
	if aG < 0 {
		goto t
	}
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn860(m, fU, p, j, c)
	a = m.M
	if I == 0 {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		goto L
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		goto L
	}
	Fn2144(m, j)
	a = m.M
L:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto M
	}
	Fn2144(m, c)
	a = m.M
M:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto N
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto N
	}
	Fn2144(m, p)
	a = m.M
N:
	J = 0
	fV = m.G0
	af = fV - 16
	m.G0 = af
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == J {
		goto bd
	}
	w = Fn2166(m, I, 16803053)
	a = m.M
	if w != 0 {
		goto be
	}
	k = 0
n:
	m.G0 = af + 16
	if k == 0 {
		x = J
		goto o
	}
	r = Fn574(m, k, 16927446)
	a = m.M
	if r != 0 {
		goto bf
	}
	K = 0
bg:
	dN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dN {
		goto O
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dO
	if dO != 0 {
		goto O
	}
	Fn2144(m, k)
	a = m.M
O:
	if K == 0 {
		x = J
		goto o
	}
	aJ = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	bq = 0
	h = Fn3114(m, K, b+12)
	a = m.M
	if h == bq {
		n = bq
		ah = aJ
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h&3 == 0 {
		L = h
		goto p
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gb != 0 {
		goto bh
	}
	d0 = h - h
bi:
	if dP == d0 {
		goto bj
	}
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, gh, 16867209)
	a = m.M
	n = gg
	ah = aJ
C:
	eb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eb {
		goto P
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ec
	if ec != 0 {
		goto P
	}
	Fn2144(m, K)
	a = m.M
P:
	if n == 0 {
		x = n
		goto o
	}
	if ah == 0 {
		x = n
		goto o
	}
	ed = n + ah + -1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if gn != 10 {
		x = n
		goto o
	}
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(gp)
	x = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = x
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ee {
		eg = x
		goto bk
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ef
	if ef != 0 {
		goto bl
	}
	Fn2144(m, I)
	a = m.M
bl:
	gq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eg = gq
bk:
	eh = 0
	if eg != 0 {
		ai = eh
		goto r
	}
	ei = 0
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	ej = gr + 88
	aO = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei
	if aO == ei {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = el
	if el != 0 {
		goto D
	}
	Fn2144(m, aO)
	a = m.M
D:
	ai = eh
	goto r
bj:
	bu = Fn2358(m, dP+1)
	a = m.M
	if bu != 0 {
		goto bm
	}
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	gk = Fn1132(m, gj)
	a = m.M
	n = bq
	ah = aJ
	goto C
l:
	d7 = 0
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = gi + 88
	aN = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	if aN == d7 {
		goto E
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto E
	}
	Fn2144(m, aN)
	a = m.M
E:
	ai = 0
	goto r
I:
	Fn2144(m, u)
	a = m.M
	i = c2
	goto k
a2:
	ab = Fn4396(m, u)
	a = m.M
	if ab != 0 {
		goto bn
	}
	F = 0
F:
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto Q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto Q
	}
	Fn2144(m, aa)
	a = m.M
Q:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		i = F
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		i = F
		goto k
	}
	c2 = F
	goto I
bn:
	bf = Fn2167(m, ab, aa)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cW {
		F = bf
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX
	if cX != 0 {
		F = bf
		goto F
	}
	Fn2144(m, ab)
	a = m.M
	F = bf
	goto F
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
	goto l
bo:
	j = 0
	goto K
a3:
	c6 = Fn4222(m, 20216096, c5)
	a = m.M
	if c6 != 0 {
		v = c6
		goto a4
	}
	goto bo
t:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto R
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	if d2 != 0 {
		goto R
	}
	Fn2144(m, j)
	a = m.M
R:
	if c == 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
	goto m
a8:
	dj = Fn4220(m, 20190240)
	a = m.M
	if dj != 0 {
		q = dj
		goto a9
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto ba
bb:
	fI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, fI, G+12)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if fJ&32 != 0 {
		goto bp
	}
	if bk == 20193232 {
		goto bq
	}
	fK = Fn2627(m, bk, 20193232)
	a = m.M
	if fK == 0 {
		goto br
	}
bq:
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fL, 16792923)
	a = m.M
	ad = -1
S:
	bm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < du {
		aF = ad
		goto A
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dv
	if dv != 0 {
		aF = ad
		goto A
	}
	Fn2144(m, bm)
	a = m.M
	aF = ad
	goto A
bp:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ds {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ds + 1
bs:
	dt = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < dt {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = dt + 1
bt:
	fM = Fn1792(m, c, bl, fG)
	a = m.M
	ad = fM
	goto S
br:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ad = -1
	goto S
bc:
	fP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, fP, H+12)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if fQ&32 != 0 {
		goto bu
	}
	if bn == 20193232 {
		goto bv
	}
	fR = Fn2627(m, bn, 20193232)
	a = m.M
	if fR == 0 {
		goto bw
	}
bv:
	fS = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fS, 16792923)
	a = m.M
	ae = -1
T:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dz {
		aG = ae
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA
	if dA != 0 {
		aG = ae
		goto B
	}
	Fn2144(m, bp)
	a = m.M
	aG = ae
	goto B
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dx {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dx + 1
bx:
	dy = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < dy {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = dy + 1
by:
	fT = Fn1792(m, c, bo, fN)
	a = m.M
	ae = fT
	goto T
bw:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ae = -1
	goto T
bd:
	dH = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if dH == 0 {
		goto bz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	if fW != 0 {
		k = 0
		goto n
	}
bz:
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, aH, fY, 16920368)
	a = m.M
	k = fX
	goto n
be:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = J
	fZ = Fn2184(m, w)
	a = m.M
	if fZ != 0 {
		goto bA
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+12)))
	*(*int32)(unsafe.Add(a, uint32(af))) = f1
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[4]))
	f4 = Fn4108(m, aH, f3, 16927714, af)
	a = m.M
	aI = f2
bB:
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dI {
		k = aI
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dJ
	if dJ != 0 {
		k = aI
		goto n
	}
	Fn2144(m, w)
	a = m.M
	k = aI
	goto n
bA:
	f5 = Fn868(m, aH, w, J, J)
	a = m.M
	aI = f5
	goto bB
bf:
	f6 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+87))))
	if f7&2 == 0 {
		goto bC
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	dK = f8
bD:
	f9 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ga = Fn3163(m, 20275416, dK, f9)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto U
	}
	Fn2144(m, r)
	a = m.M
U:
	K = ga
	goto bg
bC:
	dK = r + 16
	goto bD
q:
	d0 = ag - h
	goto bi
p:
	dR = L + -5
	dS = L + -4
bE:
	dT = 4
	dU = dR + dT
	bs = dS + dT
	dV = *(*int32)(unsafe.Add(a, uint32(bs)))
	dW = -2139062144
	if (16843008-dV|dV)&dW == dW {
		dR = dU
		dS = bs
		goto bE
	}
	dX = dU
	bt = bs
bF:
	dY = 1
	dZ = dX + dY
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if gf != 0 {
		dX = dZ
		bt = bt + dY
		goto bF
	}
	ag = dZ
	goto q
bh:
	aK = h + 1
	if aK&3 == 0 {
		L = aK
		goto p
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gc == 0 {
		ag = aK
		goto q
	}
	aL = h + 2
	if aL&3 == 0 {
		L = aL
		goto p
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gd == 0 {
		ag = aL
		goto q
	}
	dQ = 3
	aM = h + dQ
	if aM&dQ == 0 {
		L = aM
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ge == 0 {
		ag = aM
		goto q
	}
	br = h + 4
	if br&3 != 0 {
		ag = br
		goto q
	}
	L = br
	goto p
bm:
	gl = Fn12680(m, bu, h)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = bu
	ah = gm
	goto C
}
func Fn4120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, bO, b, h, an, ao, D, w, Z, ap, y, aq, aa, ar, o, as int32
	var bP, bQ, at, bR, au, av, aw, z, ax, E, k, ay, bS, bT, bU, p int32
	var az, F, aA, G, aB, aC, aD, aE, aF, e, bV, bW, bX, aG, H, aH int32
	var aI, aJ, bY, A, aK, bZ, b0, ab, x, b1, aL, I, aM, aN, d, J int32
	var i, f, ac, b2, l, b3, aO, b4, b5, b6, b7, b8, ad, K, b9, aP int32
	var ca, cb, cc, cd, ce, ae, aQ, B, aR, c, L, aS, N, aT, O, aU int32
	var P, aV, Q, aW, aX, cf, aY, aZ, a0, af, cg, a1, R, ch, ci, cj int32
	var ck, cl, cm, cn, co, a2, cp, ag, ah, ai, a3, a4, a5, a6, a7, cq int32
	var a8, aj, cr, ak, al, a9, ba, bb, bc, bd, S, be, bf, bg, bh, cs int32
	var j, g, bi, ct, cu, bj, cv, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, C, bu, bv, T, bw, U, bx, am, by, q, n, r, s, t, cw int32
	var cx, u, v, bz, bA, V, bB, bC, W, bD, bE, bF, bG, X, bH, bI int32
	var bJ, Y, bK, bL, bM, cy, cz int32
	_, _, _, _ = b8, ce, cl, cw
	bN = 0
	bO = m.G0
	b = bO - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == bN {
		goto C
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = h + 88
	D = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D != 0 {
		goto D
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	q = w
	n = w
	r = l2
	s = w
	t = w
d:
	cw = Fn4154(m, h, t, q, s, n, r)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = n
	v = cx
h:
	if v == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto j
	}
	Fn2144(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	if bE != 0 {
		goto k
	}
	Fn2144(m, W)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto l
	}
	Fn2144(m, u)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto m
	}
	Fn2144(m, X)
	a = m.M
m:
	bJ = h + 88
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if Y == bK {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto n
	}
	Fn2144(m, Y)
	a = m.M
n:
	m.G0 = b + 32
	return
C:
	cy = *(*int32)(unsafe.Add(a, _consts[33]))
	cz = Fn12625(m, cy)
	a = m.M
	Fn4723(m, cz, 1, 16786758, 17037819, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	y = *(*int32)(unsafe.Add(a, uint32(D+20)))
	if y == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if y != 0 {
		goto f
	}
	aa = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if ar == aa {
		E = aa
		goto o
	}
	o = ar
F:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < as {
		goto G
	}
	if as == 1 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	at = bQ & -2
	bR = *(*int32)(unsafe.Add(a, uint32(at+120)))
	if uint32(at+bR<<1+128) <= uint32(bP) {
		goto u
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if au != 0 {
		o = au
		goto F
	}
	E = aa
o:
	k = E
H:
	if k == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	bT = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	bU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bU == 20184124 {
		goto I
	}
	Fn4147(m, 16961259, 86)
	a = m.M
	F = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if F != 0 {
		goto g
	}
	aA = h + 88
	G = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if G == aB {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto g
	}
	Fn2144(m, G)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	Fn4123(m, h, b+24, b+20, b+16)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto b
	}
	if e == 20198636 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bV != 20429180 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = Fn1100(m, bW, e)
	a = m.M
	if -1 < bX {
		goto b
	}
	aG = h + 88
	H = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if H == aH {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		goto b
	}
	Fn2144(m, H)
	a = m.M
b:
	if l0 != 0 {
		goto J
	}
	d = 0
e:
	J = 16806501
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = 20536832
	b2 = m.G0
	l = b2 - 32
	m.G0 = l
	b3 = Fn2608(m, ac)
	a = m.M
	aO = Fn1801(m, b3, 20294820)
	a = m.M
	if aO != 0 {
		goto K
	}
	b4 = Fn4117(m)
	a = m.M
	if b4 != 0 {
		c = 0
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b5
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	b8 = Fn4103(m, b7, 16858998, l)
	a = m.M
	c = b6
c:
	m.G0 = l + 32
	if c == 0 {
		j = l2
		g = J
		goto a
	}
	if f != 0 {
		goto L
	}
	L = 20198636
M:
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = L
	if i != 0 {
		goto O
	}
	N = 20198636
P:
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	if e != 0 {
		goto R
	}
	O = 20198636
S:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = O
	if d != 0 {
		goto U
	}
	P = 20198636
V:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aV + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = P
	if l2 != 0 {
		goto X
	}
	Q = 20198636
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = Q
	aX = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if aX == 0 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if cf == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		j = l2
		g = J
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		j = l2
		g = J
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = l2
	g = J
a:
	bi = Fn12685(m, g)
	a = m.M
	if -1 < bi {
		goto aa
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cu, 16900328)
	a = m.M
	bk = ct
ab:
	if d == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto r
	}
	Fn2144(m, i)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto s
	}
	Fn2144(m, e)
	a = m.M
s:
	bt = h + 88
	C = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C != 0 {
		goto ac
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	am = bv
	by = bu
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	q = C
	n = bk
	r = j
	s = am
	t = by
	goto d
u:
	av = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if av != 0 {
		z = av
		goto ae
	}
	aw = Fn4187(m, o)
	a = m.M
	if aw == 0 {
		goto af
	}
	z = aw
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		E = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
	k = z
	goto H
af:
	Fn4127(m)
	a = m.M
	E = 0
	goto o
I:
	p = Fn4220(m, 20429180)
	a = m.M
	if p == 0 {
		F = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+16))) = bT - bS&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(p+12))) = k
	Fn4215(m, p)
	a = m.M
	F = p
	goto v
J:
	bY = m.G0
	A = bY - 48
	m.G0 = A
	aK = A + 12
	Fn2994(m, aK)
	a = m.M
	bZ = Fn3065(m, aK, l0, l1)
	a = m.M
	if -1 < bZ {
		goto ah
	}
	Fn2998(m, A+12)
	a = m.M
	ab = 0
ai:
	m.G0 = A + 48
	if ab != 0 {
		d = ab
		goto e
	}
	x = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = b1 + 88
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = x
	if I == x {
		d = x
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aM {
		d = x
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	if aN != 0 {
		d = x
		goto e
	}
	Fn2144(m, I)
	a = m.M
	d = x
	goto e
ah:
	b0 = Fn3011(m, A+12)
	a = m.M
	ab = b0
	goto ai
K:
	ad = 0
	K = Fn1656(m, aO)
	a = m.M
	if K < ad {
		c = ad
		goto c
	}
	b9 = Fn2608(m, ac)
	a = m.M
	aP = Fn1801(m, b9, 20294852)
	a = m.M
	if aP != 0 {
		goto aj
	}
	ca = Fn4117(m)
	a = m.M
	if ca != 0 {
		c = ad
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	ce = Fn4103(m, cd, 16858998, l+16)
	a = m.M
	c = cc
	goto c
aj:
	ae = 0
	aQ = Fn1656(m, aP)
	a = m.M
	if aQ < ae {
		c = ae
		goto c
	}
	B = Fn4222(m, ac, K)
	a = m.M
	if B == 0 {
		c = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	if K == 0 {
		goto x
	}
	aR = K << 2
	if aR == 0 {
		goto x
	}
	base.MemoryFill(m, B+16, int32(0), aR)
x:
	c = B
	goto c
L:
	L = f
	goto M
O:
	N = i
	goto P
R:
	O = e
	goto S
U:
	P = d
	goto V
X:
	Q = l2
	goto Y
w:
	a0 = 20301496
	af = b + 28
	cg = m.G0
	a1 = 16
	R = cg - a1
	m.G0 = R
	ch = *(*int32)(unsafe.Add(a, _consts[35]))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch+87))))
	if ci&a1 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	cl = Fn4103(m, ck, 17050044, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	ag = -1
y:
	m.G0 = R + 16
	if -1 < ag {
		goto al
	}
	ah = 0
	ai = 16895657
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		j = ah
		g = ai
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		j = ah
		g = ai
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = ah
	g = ai
	goto a
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a5 != 0 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto an
	}
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
ak:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(co+3840)))
	if a2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = cm
		goto y
	}
	cp = Fn1799(m, a2, a0, af)
	a = m.M
	ag = cp
	goto y
ao:
	S = Fn862(m, bb, c)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto z
	}
	Fn2144(m, c)
	a = m.M
z:
	if S == 0 {
		goto ap
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if bg <= 1073741823 {
		goto aq
	}
	u = d
	v = f
	goto h
A:
	Fn2144(m, c)
	a = m.M
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	cq = m.G0
	a8 = 16
	aj = cq - a8
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b
	cr = Fn5018(m, h, 16895678, 16984738, b)
	a = m.M
	m.G0 = aj + a8
	if -1 < cr {
		goto ar
	}
	ak = 0
	al = 16895738
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		j = ak
		g = al
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		j = ak
		g = al
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = ak
	g = al
	goto a
an:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 == 0 {
		goto A
	}
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb != 20198636 {
		goto ao
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bc <= 1073741823) {
		q = i
		n = d
		r = l2
		s = e
		t = f
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		goto A
	}
	q = i
	n = d
	r = l2
	s = e
	t = f
	goto d
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = cs
	g = 16895657
	goto a
aq:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	if bh != 0 {
		u = d
		v = f
		goto h
	}
	Fn2144(m, S)
	a = m.M
	u = d
	v = f
	goto h
aa:
	bj = 0
	cv = Fn3050(m, g, bi, 1, bj, bj)
	a = m.M
	bk = cv
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bw + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if U == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bx + 1
B:
	am = U
	by = T
	goto ad
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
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
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(cH)
	Fn4754(m, b, 20243040)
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
	cN = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cN
O:
	bb = l1 + 12
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if -1 < cO {
		goto P
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.B2i32(cQ == cP)
P:
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	if bc < 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = bc
r:
	bd = 0
	be = Fn12550(m, bd, bd)
	a = m.M
	if be == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16928587
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16956183
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto h
	}
	ag = Fn2367(m, be)
	a = m.M
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16956183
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
	cR = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[40]))
	c3 = *(*int32)(unsafe.Add(a, _consts[41]))
	c4 = *(*int32)(unsafe.Add(a, _consts[42]))
	c5 = *(*int32)(unsafe.Add(a, _consts[43]))
	c6 = *(*int32)(unsafe.Add(a, _consts[44]))
	c7 = *(*int32)(unsafe.Add(a, _consts[45]))
	c8 = *(*int32)(unsafe.Add(a, _consts[46]))
	c9 = *(*int32)(unsafe.Add(a, _consts[47]))
	da = *(*int32)(unsafe.Add(a, _consts[48]))
	db = *(*int32)(unsafe.Add(a, _consts[49]))
	bo = 0
	eB = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[53]))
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
	*(*int32)(unsafe.Add(a, _consts[44])) = br
	*(*int32)(unsafe.Add(a, _consts[45])) = bs
	*(*int32)(unsafe.Add(a, _consts[46])) = bt
	*(*int32)(unsafe.Add(a, _consts[47])) = bu
	*(*int32)(unsafe.Add(a, _consts[48])) = bv
	*(*int32)(unsafe.Add(a, _consts[49])) = bw
	*(*int32)(unsafe.Add(a, _consts[40])) = bp
	*(*int32)(unsafe.Add(a, _consts[41])) = F
	*(*int32)(unsafe.Add(a, _consts[42])) = bq
	*(*int32)(unsafe.Add(a, _consts[43])) = bx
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
	bA = Fn2358(m, bz<<2)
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
	bD = Fn5225(m, dg, d+4)
	a = m.M
	if bD != 0 {
		goto W
	}
	Fn4460(m, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16788578
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dh == -2 {
		goto X
	}
	bE = 16952822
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
	Fn4685(m, b+32, b, l1)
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
	aG = 17300908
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
	Y = 16999464
	Fn12408(m)
	a = m.M
	b7 = Fn12678(m, Y, 61)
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
	aV = 16911944
	aW = 16933699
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
	eq = Fn12550(m, 0, ag)
	a = m.M
	Fn2361(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = c6
	*(*int32)(unsafe.Add(a, _consts[45])) = c7
	*(*int32)(unsafe.Add(a, _consts[46])) = c8
	*(*int32)(unsafe.Add(a, _consts[47])) = c9
	*(*int32)(unsafe.Add(a, _consts[48])) = da
	*(*int32)(unsafe.Add(a, _consts[49])) = db
	*(*int32)(unsafe.Add(a, _consts[40])) = c2
	*(*int32)(unsafe.Add(a, _consts[41])) = c3
	*(*int32)(unsafe.Add(a, _consts[42])) = c4
	*(*int32)(unsafe.Add(a, _consts[43])) = c5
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
	Fn2361(m, et)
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
	Fn2361(m, ev)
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
	Fn2361(m, ey)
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
	Fn2361(m, eA)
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
	k = 16862183
	l = 16862158
	goto c
av:
	i = a6
	j = 0
	k = 16881296
	l = 16956183
	goto c
y:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(c))) = cD
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16788578
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
	dl = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	dm = Fn4461(m, b, d+8)
	a = m.M
	if -1 < dm {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16788578
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto i
s:
	Fn4460(m, b)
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
	bE = 16806782
	goto Y
Z:
	if bJ == 0 {
		goto b
	}
	H = 16991227
	Fn12408(m)
	a = m.M
	bK = Fn12678(m, H, 61)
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
	bR = Fn12453(m, 16986634)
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
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[54]))))
	if dq != 0 {
		u = I
		goto e
	}
	dr = 0
	at = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ds = Fn12687(m, H, au, as)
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
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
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
	ay = 16877614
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
	P = Fn12550(m, O, O)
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
	dB = Fn12679(m, P, 16968948)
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
	ab = 16993102
	Fn12408(m)
	a = m.M
	ce = Fn12678(m, ab, 61)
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
	dV = Fn12679(m, e, 16795237)
	a = m.M
	if dV == 0 {
		h = a1
		goto d
	}
	dW = Fn12679(m, e, 16899888)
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
	d4 = Fn12550(m, a3, a3)
	a = m.M
	a4 = Fn2367(m, d4)
	a = m.M
	if a4 == a3 {
		goto aM
	}
	cm = Fn12453(m, 16986634)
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
	d6 = Fn12550(m, cn, 16999572)
	a = m.M
	if d6 == cn {
		goto E
	}
	co = Fn12545(m, 14)
	a = m.M
	if co == 0 {
		goto F
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if d7 == 0 {
		goto F
	}
	a5 = 17302480
G:
	eg = Fn12550(m, 6, 17063712)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn5223(m)
	a = m.M
	ei = Fn12456(m, 16990529, eh, 1)
	a = m.M
	if ei == 0 {
		goto aO
	}
	ej = *(*int32)(unsafe.Add(a, _consts[33]))
	ek = Fn12646(m, 17054971, 51, 1, ej)
	a = m.M
H:
	Fn2361(m, a4)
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
	aI = *(*int32)(unsafe.Add(a, _consts[57]))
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
	aK = 17300932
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
	aM = *(*int32)(unsafe.Add(a, _consts[58]))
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
	aO = 17300940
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
	k = 16911659
	l = 16933699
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
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[59]))))
	if dH != 0 {
		A = Z
		goto f
	}
	dI = 0
	aR = *(*int32)(unsafe.Add(a, _consts[55]))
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
	dJ = Fn12687(m, Y, aS, aQ)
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
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[60]))))
	if dP != 0 {
		C = ac
		goto g
	}
	dQ = 0
	aY = *(*int32)(unsafe.Add(a, _consts[55]))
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
	dR = Fn12687(m, ab, aZ, aX)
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
	dX = Fn12679(m, e, 16958743)
	a = m.M
	if dX == 0 {
		h = 7
		goto d
	}
	dY = Fn12679(m, e, 16899879)
	a = m.M
	if dY == 0 {
		h = 8
		goto d
	}
	dZ = Fn12679(m, e, 16958811)
	a = m.M
	if dZ == 0 {
		h = 3
		goto d
	}
	d0 = Fn12679(m, e, 16899881)
	a = m.M
	if d0 != 0 {
		ci = -1
		goto aK
	}
	h = 4
	goto d
n:
	ef = Fn12550(m, 0, a4)
	a = m.M
	goto H
E:
	cp = 0
	d9 = Fn12550(m, cp, 16999436)
	a = m.M
	if d9 == cp {
		goto I
	}
	cq = Fn12545(m, 14)
	a = m.M
	if cq == 0 {
		goto J
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if ea == 0 {
		goto J
	}
	a5 = 17302484
	goto G
F:
	d8 = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	goto E
I:
	cr = 0
	ec = Fn12550(m, cr, 16999574)
	a = m.M
	if ec == cr {
		goto n
	}
	cs = Fn12545(m, 14)
	a = m.M
	if cs == 0 {
		goto K
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ed == 0 {
		goto K
	}
	a5 = 17302488
	goto G
J:
	eb = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	goto I
K:
	ee = Fn12550(m, 0, 17063712)
	a = m.M
	Fn5223(m)
	a = m.M
	goto n
aO:
	el = Fn12550(m, 6, 17063712)
	a = m.M
	Fn5223(m)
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
func Fn4850(m *base.Module, l0 int32, l1 int32) int32 {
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
	br = 16909120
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
	fg = *(*int32)(unsafe.Add(a, _consts[27]))
	fh = Fn4108(m, A, fg, 16857192, d+16)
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
	g = Fn1649(m, l1)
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
	Fn2144(m, an)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	fY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+87))))
	if fZ&64 != 0 {
		goto aE
	}
	co = Fn4117(m)
	a = m.M
	if o != 0 {
		goto aF
	}
	if co != 0 {
		F = -1
		goto j
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, f0, 16902938)
	a = m.M
	cs = -1
aG:
	if cs < 0 {
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+12)))
	ct = Fn4117(m)
	a = m.M
	if o != 0 {
		goto aH
	}
	if ct != 0 {
		G = -1
		goto k
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, f3, 16902938)
	a = m.M
	cx = -1
aI:
	if cx < 0 {
		goto c
	}
	cy = Fn4117(m)
	a = m.M
	if o != 0 {
		goto aJ
	}
	if cy != 0 {
		H = -1
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, f4, 16902938)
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
	fl = Fn12657(m, bu, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bz = 4
	j = *(*int32)(unsafe.Add(a, uint32(l0+bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(j+bz)))
	if bA == 20213584 {
		goto aL
	}
	fo = Fn2627(m, bA, 20213584)
	a = m.M
	if fo == 0 {
		goto aM
	}
aL:
	fp = Fn2470(m, j, g)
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
	Fn2144(m, ao)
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
	Fn2144(m, g)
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
	Fn2144(m, g)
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
	l = Fn1649(m, k)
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
	Fn2144(m, ap)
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
	if bB == 20214160 {
		goto aQ
	}
	fq = Fn2627(m, bB, 20214160)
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
	if fs != 20214160 {
		goto D
	}
	ft = Fn4225(m, j)
	a = m.M
	if ft != 0 {
		goto D
	}
	fu = Fn4225(m, g)
	a = m.M
	if fu == 0 {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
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
	fx = Fn2470(m, j, g)
	a = m.M
	aH = fx
	goto N
R:
	Fn4147(m, 16960608, 3121)
	a = m.M
	aH = -1
	goto N
Q:
	Fn2144(m, cn)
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
	S = Fn1667(m, n)
	a = m.M
	if S != 0 {
		goto aR
	}
	Fn4127(m)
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
	fT = Fn3723(m, ci, 16952059)
	a = m.M
	if fT != 0 {
		T = -1
		goto v
	}
U:
	aR = -1
	fU = Fn4850(m, l0, n)
	a = m.M
	if fU < 0 {
		T = aR
		goto v
	}
	fV = Fn1321(m, 17063705, aQ)
	a = m.M
	if fV < 0 {
		T = aR
		goto v
	}
	fW = Fn1321(m, 17484992, aQ)
	a = m.M
	if fW < 0 {
		T = aR
		goto v
	}
	fX = Fn1321(m, 17063705, aQ)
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
	if aJ == 20213584 {
		goto w
	}
	if aJ == 20214160 {
		goto w
	}
	fD = Fn2627(m, aJ, 20213584)
	a = m.M
	if fD != 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	fF = Fn2627(m, fE, 20214160)
	a = m.M
	if fF != 0 {
		goto w
	}
	Fn4147(m, 16960608, 3069)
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
	Fn2144(m, l)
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
	fL = Fn3723(m, b9, 16952059)
	a = m.M
	if fL != 0 {
		R = -1
		goto x
	}
W:
	aN = -1
	fM = Fn4850(m, l0, k)
	a = m.M
	if fM < 0 {
		R = aN
		goto x
	}
	fN = Fn1321(m, 17063705, aM)
	a = m.M
	if fN < 0 {
		R = aN
		goto x
	}
	fO = Fn1321(m, 17484912, aM)
	a = m.M
	if fO < 0 {
		R = aN
		goto x
	}
	fP = Fn1321(m, 17063705, aM)
	a = m.M
	R = fP >> 31
x:
	m.G0 = aL
	E = R
	goto C
w:
	fG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if fG != 20225472 {
		goto aU
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bW != -1 {
		b1 = bW
		goto X
	}
aU:
	bX = Fn2165(m, l)
	a = m.M
	if bX != -1 {
		b1 = bX
		goto X
	}
	C = Fn4125(m)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	if fH == bY {
		goto aV
	}
	Fn4105(m, C)
	a = m.M
	D = -1
	goto s
X:
	fJ = Fn2442(m, aI, l, b1, B+12)
	a = m.M
	D = fJ
	goto s
aV:
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	fI = Fn4103(m, bY, 17037031, B)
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
	Fn2144(m, C)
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
	Fn2144(m, aq)
	a = m.M
E:
	E = b4
	goto C
aR:
	fR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fS = Fn2466(m, fR, S)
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
	Fn2144(m, S)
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
	Fn4127(m)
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
	f5 = *(*int32)(unsafe.Add(a, _consts[61]))
	f6 = Fn12620(m, f5)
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
	if h == 20198636 {
		goto aa
	}
	f8 = Fn5140(m, h, 17056760, f7)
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
	Fn2144(m, h)
	a = m.M
ab:
	if cG != 0 {
		goto a
	}
a0:
	as = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = Fn2158(m, l1, 20296928, f+12)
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
	Fn2144(m, at)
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
	gf = Fn3721(m, a2, 2)
	a = m.M
	if gf == a1 {
		goto a3
	}
	aw = a2 + 88
	gg = *(*int32)(unsafe.Add(a, uint32(aw)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = da
	gh = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = Fn3052(m, 16924155)
	a = m.M
	if Z == da {
		goto F
	}
	Fn4107(m, a2, gh, Z)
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
	Fn2144(m, Z)
	a = m.M
F:
	aa = 0
	Fn4119(m, 16924106, aa)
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
	Fn2144(m, ax)
	a = m.M
	ay = 0
G:
	if ay != 0 {
		goto a
	}
	b = Fn2167(m, as, 20279936)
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
	Fn2144(m, b)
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
	Fn2144(m, az)
	a = m.M
I:
	dp = Fn4117(m)
	a = m.M
	if c != 0 {
		goto a5
	}
	if dp != 0 {
		K = -1
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gu, 16902938)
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
	Fn2144(m, i)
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
	Fn2144(m, aC)
	a = m.M
K:
	ej = Fn4117(m)
	a = m.M
	if c != 0 {
		goto ba
	}
	if ej != 0 {
		N = -1
		goto n
	}
	gK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gK, 16902938)
	a = m.M
	en = -1
bb:
	if en < 0 {
		goto a
	}
bc:
	if l1 == 20198636 {
		goto ad
	}
	e = Fn2152(m, l1)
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
	Fn2144(m, aE)
	a = m.M
L:
	eD = Fn4117(m)
	a = m.M
	if c != 0 {
		goto be
	}
	if eD != 0 {
		O = -1
		goto o
	}
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gN, 16902938)
	a = m.M
	eH = -1
bf:
	if eH < 0 {
		goto a
	}
ad:
	bo = 0
	e1 = Fn4117(m)
	a = m.M
	if o != 0 {
		goto bg
	}
	if e1 != 0 {
		Q = -1
		goto p
	}
	gW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gW, 16902938)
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
	Fn2144(m, l1)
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
	V = Fn3052(m, 17053266)
	a = m.M
	if V == 0 {
		F = cp
		goto j
	}
	aS = Fn1320(m, V, o, 1)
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
	Fn2144(m, V)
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
	W = Fn3052(m, f2)
	a = m.M
	if W == 0 {
		G = cu
		goto k
	}
	aT = Fn1320(m, W, o, 1)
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
	Fn2144(m, W)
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
	X = Fn3052(m, 17055610)
	a = m.M
	if X == 0 {
		H = cz
		goto l
	}
	aU = Fn1320(m, X, o, 1)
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
	Fn2144(m, X)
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
	Fn2144(m, l1)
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
	Fn2144(m, aV)
	a = m.M
ae:
	aW = Fn2167(m, l1, 20289824)
	a = m.M
	if aW == 0 {
		goto a
	}
	if aW != 20198636 {
		I = aW
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < cR {
		goto ag
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, _consts[62])) = cS
	if cS != 0 {
		goto ag
	}
	Fn2144(m, 20198636)
	a = m.M
ag:
	cT = 20275216
	cU = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < cU {
		I = cT
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = cU + 1
	I = cT
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	ga = m.G0
	J = ga - 48
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	cV = J + 12
	Fn2994(m, cV)
	a = m.M
	gb = Fn3065(m, cV, 17055488, f)
	a = m.M
	if -1 < gb {
		goto bi
	}
	Fn2998(m, J+12)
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
	Fn2144(m, I)
	a = m.M
ah:
	if p == 0 {
		goto a
	}
	if cJ != 0 {
		goto bk
	}
	gd = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gd, 16925952)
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
	Fn2144(m, p)
	a = m.M
	goto a
bi:
	gc = Fn3011(m, J+12)
	a = m.M
	p = gc
	goto bj
bk:
	aX = -1
	q = Fn2167(m, cJ, 20302124)
	a = m.M
	if q == 0 {
		v = aX
		goto f
	}
	Y = Fn2152(m, p)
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
	Fn2144(m, q)
	a = m.M
	aZ = -1
	goto ai
f:
	aZ = v
	goto ai
bm:
	au = Fn862(m, q, Y)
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
	Fn2144(m, Y)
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
	Fn2144(m, q)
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
	Fn2144(m, au)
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
	Fn2144(m, p)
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
	gq = Fn2627(m, ab, w)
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
	gj = Fn4118(m, l1, gi)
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
	du = 20285136
	if b != du {
		goto br
	}
	dE = 1
bs:
	if dE != 0 {
		goto al
	}
	dF = 20279776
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
	gD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gD, 16925952)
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
	Fn2144(m, b)
	a = m.M
an:
	if bd < 0 {
		goto a
	}
	d1 = Fn4117(m)
	a = m.M
	if c != 0 {
		goto bw
	}
	if d1 != 0 {
		L = -1
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gE, 16902938)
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
	ac = Fn3052(m, 17019197)
	a = m.M
	if ac == 0 {
		K = dq
		goto m
	}
	a4 = Fn1320(m, ac, c, 1)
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
	Fn2144(m, ac)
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
	Fn2144(m, b)
	a = m.M
	goto y
br:
	dv = 0
	gv = *(*int32)(unsafe.Add(a, _consts[64]))
	dw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if gv != dw {
		a7 = dv
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[65]))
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
	gy = Fn12675(m, dB, dD, dz*dw)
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
	gx = *(*int32)(unsafe.Add(a, _consts[66]))
	dD = gx
	goto bF
bD:
	dC = 20
	goto bE
bt:
	dG = 0
	gz = *(*int32)(unsafe.Add(a, _consts[67]))
	dH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if gz != dH {
		ba = dG
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[68]))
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
	gC = Fn12675(m, dM, dO, dK*dH)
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
	gB = *(*int32)(unsafe.Add(a, _consts[69]))
	dO = gB
	goto bN
bL:
	dN = 20
	goto bM
bv:
	bb = -1
	s = Fn2167(m, c, 20302124)
	a = m.M
	if s == 0 {
		x = bb
		goto g
	}
	ad = Fn2152(m, b)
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
	Fn2144(m, s)
	a = m.M
	bd = -1
	goto am
g:
	bd = x
	goto am
bO:
	aA = Fn862(m, s, ad)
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
	Fn2144(m, ad)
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
	Fn2144(m, s)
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
	Fn2144(m, aA)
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
	ae = Fn3052(m, 17022416)
	a = m.M
	if ae == 0 {
		L = d2
		goto q
	}
	be = Fn1320(m, ae, c, 1)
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
	Fn2144(m, ae)
	a = m.M
	L = be
	goto q
a9:
	if c != 0 {
		goto bP
	}
	gL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gL, 16925952)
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
	Fn2144(m, i)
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
	ea = Fn12692(m, d9, 46)
	a = m.M
	if ea != 0 {
		goto bQ
	}
	eb = d9
bR:
	gG = Fn3052(m, eb)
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
	af = Fn3052(m, 16998158)
	a = m.M
	if af == 0 {
		N = ek
		goto n
	}
	bf = Fn1320(m, af, c, 1)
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
	Fn2144(m, af)
	a = m.M
	N = bf
	goto n
bP:
	bg = -1
	t = Fn2167(m, c, 20302124)
	a = m.M
	if t == 0 {
		y = bg
		goto h
	}
	ag = Fn2152(m, i)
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
	Fn2144(m, t)
	a = m.M
	bi = -1
	goto as
h:
	bi = y
	goto as
bS:
	aD = Fn862(m, t, ag)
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
	Fn2144(m, ag)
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
	Fn2144(m, t)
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
	Fn2144(m, aD)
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
	gS = Fn4136(m)
	a = m.M
	eI = -1
bV:
	if eI == 0 {
		goto aw
	}
bT:
	eJ = Fn4117(m)
	a = m.M
	if c != 0 {
		goto bW
	}
	if eJ != 0 {
		P = -1
		goto r
	}
	gU = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gU, 16902938)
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
	Fn2144(m, e)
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
	ah = Fn3052(m, 16998463)
	a = m.M
	if ah == 0 {
		O = eE
		goto o
	}
	bj = Fn1320(m, ah, c, 1)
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
	Fn2144(m, ah)
	a = m.M
	O = bj
	goto o
aw:
	if c != 0 {
		goto bY
	}
	gV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gV, 16925952)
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
	Fn2144(m, e)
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
	ai = Fn3052(m, 17053073)
	a = m.M
	if ai == 0 {
		P = eK
		goto r
	}
	bk = Fn1320(m, ai, c, 1)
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
	Fn2144(m, ai)
	a = m.M
	P = bk
	goto r
bY:
	bl = -1
	u = Fn2167(m, c, 20302124)
	a = m.M
	if u == 0 {
		z = bl
		goto i
	}
	aj = Fn2152(m, e)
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
	Fn2144(m, u)
	a = m.M
	bn = -1
	goto ax
i:
	bn = z
	goto ax
bZ:
	aF = Fn862(m, u, aj)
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
	Fn2144(m, aj)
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
	Fn2144(m, u)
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
	Fn2144(m, aF)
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
	ak = Fn3052(m, 17063705)
	a = m.M
	if ak == 0 {
		Q = e2
		goto p
	}
	bp = Fn1320(m, ak, o, 1)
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
	Fn2144(m, ak)
	a = m.M
	Q = bp
	goto p
}
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = Fn4244(m, l1, l2, t, l3, 20464944, t, 1, t, t, v+8)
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
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	if F == aN {
		goto T
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71]))) = cV + -1
	Fn2197(m, F)
	a = m.M
	o = F
U:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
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
	if C != 20198636 {
		goto X
	}
	U = T
	goto R
S:
	cT = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, cT, 16873912)
	a = m.M
	e = aI
	goto a
b:
	Fn2144(m, d)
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
	Fn4147(m, 16960581, 1563)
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
	Fn2144(m, b)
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
	aO = Fn4220(m, 20187664)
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
	Fn4147(m, 16960581, 1563)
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
	Fn2144(m, b)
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
	c1 = Fn1576(m, b, cY)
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
	h = Fn2624(m, 20213584, au)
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
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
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
	if b7 == 20213584 {
		goto ao
	}
	dz = Fn2627(m, b7, 20213584)
	a = m.M
	if dz == 0 {
		goto ap
	}
ao:
	dA = Fn2470(m, c, f)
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
	Fn2144(m, b)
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
	c5 = Fn1576(m, b, c2)
	a = m.M
	a2 = c5
	goto ad
af:
	x = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	bn = x + 5672
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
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
	di = Fn4595(m, ak, -1, 0)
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
	Fn4674(m, s, 1904, s)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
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
	be = Fn2364(m, c9, I<<2)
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
	da = Fn4137(m)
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
	Fn2144(m, p)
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
	bv = Fn2364(m, de, L<<2)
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
	df = Fn4137(m)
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
	Fn2144(m, q)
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
	bK = Fn2364(m, dl, P<<2)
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
	dm = Fn4137(m)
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
	Fn2144(m, r)
	a = m.M
	bO = -1
	goto a1
aC:
	bQ = 0
	goto aD
u:
	Fn4734(m, 16895877, 16953874)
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
	Fn2144(m, b)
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
	Fn2144(m, g)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	z = Fn873(m, 20288376, v+12, -2147483647, cf)
	a = m.M
	if z == cf {
		goto d
	}
	if z == 20150616 {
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
	Fn2144(m, z)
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
	if co == 20213584 {
		goto be
	}
	dO = Fn2627(m, co, 20213584)
	a = m.M
	if dO == 0 {
		goto bf
	}
be:
	dP = Fn2470(m, c, f)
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
	Fn2144(m, g)
	a = m.M
	goto d
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b8 == 20214160 {
		goto bg
	}
	dB = Fn2627(m, b8, 20214160)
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
	if dD != 20214160 {
		goto f
	}
	dE = Fn4225(m, c)
	a = m.M
	if dE != 0 {
		goto f
	}
	dF = Fn4225(m, f)
	a = m.M
	if dF == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	dI = Fn2470(m, c, f)
	a = m.M
	ay = dI
	goto o
M:
	Fn4147(m, 16960608, 3121)
	a = m.M
	ay = -1
	goto o
bd:
	ck = 0
	dM = Fn2158(m, f, 20290772, A+12)
	a = m.M
	if dM < ck {
		g = ck
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cl == 0 {
		goto bh
	}
	az = Fn849(m, cl)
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
	Fn2144(m, aA)
	a = m.M
	g = az
	goto e
bh:
	dN = Fn2167(m, f, 20283256)
	a = m.M
	g = dN
	goto e
bf:
	cp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cp == 20214160 {
		goto bi
	}
	dQ = Fn2627(m, cp, 20214160)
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
	if dS != 20214160 {
		goto g
	}
	dT = Fn4225(m, c)
	a = m.M
	if dT != 0 {
		goto g
	}
	dU = Fn4225(m, f)
	a = m.M
	if dU == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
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
	dX = Fn2470(m, c, f)
	a = m.M
	aC = dX
	goto L
N:
	Fn4147(m, 16960608, 3121)
	a = m.M
	aC = -1
	goto L
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e3, b, e4, e5, bD, bE, bF, aN, bG, bH, bI, ak, e6, bJ, al, e7 int32
	var e8, e9, bK, fa, bL, bM, bN, fb, aO, fc, fd, fe, ff, fg, bO, fh int32
	var bP, bQ, fi, g, j, fj, bR, fk, X, bS, bT, Y, fl, Z, bU, bV int32
	var aa, fm, ab, bW, bX, bY, ac, fn, bZ, v, k, l, fo, am, aP, fp int32
	var b0, b1, b2, aQ, aR, an, E, F, ao, b3, fq, b4, b5, aS, aT, b6 int32
	var b7, b8, aU, b9, aV, ca, cb, fr, cc, cd, ce, cf, cg, ch, fs, ci int32
	var ap, cj, ck, aW, ft, cl, cm, cn, fu, co, s, cp, G, cq, aq, cr int32
	var cs, H, ad, ct, fv, fw, fx, cu, fy, fz, fA, fB, fC, I, cv, cw int32
	var cx, cy, J, cz, fD, fE, aX, fF, fG, cA, cB, e, fH, aY, cC, cD int32
	var cE, d, K, L, N, cF, fI, w, cG, cH, fJ, cI, cJ, ar, cK, cL int32
	var fK, fL, aZ, fM, as, a0, a1, cM, cN, fN, at, cO, fO, a2, cP, cQ int32
	var cR, cS, au, av, fP, fQ, cT, y, cU, cV, cW, cX, a3, cY, fR, cZ int32
	var fS, c, c0, c1, c2, fT, aw, c3, c4, c5, c6, c7, fU, a4, c8, c9 int32
	var a5, da, db, dc, dd, a6, de, ax, df, f, a7, dg, dh, fV, di, dj int32
	var fW, dk, fX, dl, fY, fZ, f0, f1, a8, dm, a9, f2, z, f3, f4, f5 int32
	var dn, ay, t, f6, f7, f8, f9, ga, A, do, gb, dp, ae, ba, O, az int32
	var gc, bb, gd, ge, dq, af, aA, gf, dr, ds, dt, du, dv, P, dw, dx int32
	var gg, dy, dz, dA, gh, dB, gi, aB, Q, bc, q, gj, gk, dC, gl, dD int32
	var bd, gm, gn, be, dE, dF, R, gp, gq, bf, dG, dH, dI, n, gr, gs int32
	var dJ, gt, dK, bg, gu, gv, bh, dL, dM, gw, dN, gx, ag, h, bi, B int32
	var gy, gz, gA, gB, dO, aC, u, gC, gD, gE, gF, gG, C, dP, gH, dQ int32
	var ah, bj, S, aD, gI, bk, gJ, gK, dR, ai, aE, gL, dS, dT, dU, dV int32
	var dW, T, dX, dY, gM, dZ, d0, d1, gN, d2, gO, aF, U, bl, r, gP int32
	var gQ, d3, gR, d4, bm, gS, gT, bn, d5, d6, d7, gU, aG, d8, d9, ea int32
	var eb, ec, gV, bo, ed, ee, bp, ef, eg, eh, ei, bq, ej, ek, el, gW int32
	var gX, gY, gZ, em, D, aH, g0, br, g1, g2, aj, aI, g3, en, eo, ep int32
	var eq, er, V, es, et, g4, eu, ev, ew, g5, ex, g6, bs, W, bt, bu int32
	var ey, ez, g7, eA, eB, eC, g8, aJ, eD, eE, eF, eG, eH, g9, bv, eI int32
	var eJ, bw, eK, eL, eM, eN, bx, eO, by, eP, eQ, eR, o, ha, eS, eT int32
	var hb, hc, aK, hd, he, hf, hg, hh, hi, bz, x, hj, hk, hl, eU, hm int32
	var hn, eV, eW, eX, bA, eY, eZ, e0, e1, bB, e2, bC, ho, p, aL, hp int32
	var hq, hr, aM, i int32
	_, _, _, _, _ = fg, fG, fJ, fZ, hh
	e3 = m.G0
	b = e3 - 208
	m.G0 = b
	if l2 != 0 {
		goto ao
	}
	bD = 0
ap:
	if bD == 0 {
		goto aq
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF <= 1073741823 {
		goto ar
	}
	d = l2
	K = bE
	L = 0
e:
	N = 0
	cF = 2147483647
	fI = m.G0
	w = fI - 16
	m.G0 = w
	base.MemoryFill(m, b+76, N, int32(132))
	cG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cG&1879048192 != 0 {
		goto as
	}
	cH = Fn2362(m, cG<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+176))) = cH
	if cH != 0 {
		goto at
	}
as:
	fJ = Fn4137(m)
	a = m.M
p:
	cN = b + 176
	fN = *(*int32)(unsafe.Add(a, uint32(cN)))
	Fn2365(m, fN)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = at
	cO = b + 96
	fO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fO == at {
		a2 = at
		goto E
	}
	Fn515(m, cO)
	a = m.M
	a2 = at
E:
	m.G0 = w + 16
	if a2 != 0 {
		goto au
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		i = N
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ == 0 {
		eR = N
		goto F
	}
	i = N
a:
	m.G0 = b + 208
	return i
aq:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	bG = b + 72
	bH = b + 68
	bI = b + 64
	ak = b + 20
	e6 = m.G0
	bJ = 16
	al = e6 - bJ
	m.G0 = al
	e7 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+87))))
	if e8&bJ == aN {
		goto av
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = e9
	bK = l2 + 16
	fa = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = int32(uint32(fa)>>2) & 7
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bM&32 == bL {
		goto aw
	}
	if bM&64 != 0 {
		goto ax
	}
	bN = 28
ay:
	g = l2 + bN
m:
	m.G0 = al + 16
	if g == 0 {
		goto az
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fj != 1 {
		goto aA
	}
	bR = 0
	if g&3 == bR {
		goto G
	}
	if j == 0 {
		goto G
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fk != 92 {
		goto aB
	}
	E = g
	F = j
f:
	ao = E
	b3 = F
aC:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fq != 92 {
		goto aD
	}
	b5 = ao
aE:
	aW = base.B2i32(b5 == 0)
H:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ft == 0 {
		goto aF
	}
	Fn515(m, b+20)
	a = m.M
aF:
	if aW == 0 {
		goto aG
	}
	cl = 0
	cm = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cn {
		d = l2
		K = cm
		L = cl
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn + 1
	d = l2
	K = cm
	L = cl
	goto e
ao:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+64)))
	bD = base.B2i32(e5 != 0)
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF + 1
	d = l2
	K = bE
	L = 0
	goto e
az:
	ch = 0
	fs = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = fs + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	if ap == ch {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto q
	}
	Fn2144(m, ap)
	a = m.M
q:
	aW = aN
	goto H
av:
	aO = 0
	fc = Fn516(m, l2, ak, aO)
	a = m.M
	if fc == aO {
		goto aH
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fe
	ff = *(*int32)(unsafe.Add(a, _consts[4]))
	fg = Fn4103(m, ff, 17044730, al)
	a = m.M
	g = aO
	goto m
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	g = fb
	goto m
ax:
	bN = 20
	goto ay
aH:
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bO
	*(*int32)(unsafe.Add(a, uint32(bH))) = bO
	fh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = fh
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bP != 0 {
		g = bP
		goto m
	}
	bQ = 0
	fi = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, fi, 16986343)
	a = m.M
	Fn515(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak))) = bQ
	g = bQ
	goto m
aA:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aT < j {
		aU = aT
		goto I
	}
	if j <= -1 {
		goto aI
	}
	aU = j
I:
	b9 = aU - aS
	if 1 <= b9 {
		goto aJ
	}
	cg = -1
aK:
	aW = base.B2i32(cg == -1)
	goto H
r:
	b5 = 0
	goto aE
d:
	if v == 0 {
		goto r
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fo == 92 {
		aR = k
		an = l
		goto J
	}
	if uint32(l) < 4 {
		aR = k
		an = l
		goto J
	}
	am = k
	aP = l
aL:
	fp = *(*int32)(unsafe.Add(a, uint32(am)))
	b0 = fp ^ 1549556828
	b1 = -2139062144
	if (16843008-b0|b0)&b1 != b1 {
		E = am
		F = aP
		goto f
	}
	b2 = am + 4
	aQ = aP + -4
	if 3 < uint32(aQ) {
		am = b2
		aP = aQ
		goto aL
	}
	aR = b2
	an = aQ
J:
	if an == 0 {
		goto r
	}
	E = aR
	F = an
	goto f
G:
	v = base.B2i32(j != bR)
	k = g
	l = j
	goto d
aB:
	X = j + -1
	bS = 0
	bT = base.B2i32(X != bS)
	Y = g + 1
	if Y&3 == bS {
		v = bT
		k = Y
		l = X
		goto d
	}
	if X == 0 {
		v = bT
		k = Y
		l = X
		goto d
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fl == 92 {
		E = Y
		F = X
		goto f
	}
	Z = j + -2
	bU = 0
	bV = base.B2i32(Z != bU)
	aa = g + 2
	if aa&3 == bU {
		v = bV
		k = aa
		l = Z
		goto d
	}
	if Z == 0 {
		v = bV
		k = aa
		l = Z
		goto d
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if fm == 92 {
		E = aa
		F = Z
		goto f
	}
	ab = j + -3
	bW = 0
	bX = base.B2i32(ab != bW)
	bY = 3
	ac = g + bY
	if ac&bY == bW {
		v = bX
		k = ac
		l = ab
		goto d
	}
	if ab == 0 {
		v = bX
		k = ac
		l = ab
		goto d
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fn == 92 {
		E = ac
		F = ab
		goto f
	}
	bZ = j + -4
	v = base.B2i32(bZ != 0)
	k = g + 4
	l = bZ
	goto d
aD:
	b4 = b3 + -1
	if b4 != 0 {
		ao = ao + 1
		b3 = b4
		goto aC
	}
	goto r
aI:
	b6 = aT + j
	b7 = 0
	if b7 < b6 {
		goto aM
	}
	b8 = b7
aN:
	aU = b8
	goto I
aM:
	b8 = b6
	goto aN
aJ:
	aV = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ca = int32(uint32(aV)>>2) & 7
	if aV&32 == 0 {
		goto aO
	}
	if aV&64 != 0 {
		goto aP
	}
	cb = 28
aQ:
	cc = l2 + cb
aR:
	cd = -1
	ce = Fn3112(m, cc+ca*aS, ca, b9, 92, 1)
	a = m.M
	if ce == cd {
		goto aS
	}
	cf = ce + aS
aT:
	cg = cf
	goto aK
aO:
	fr = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	cc = fr
	goto aR
aP:
	cb = 20
	goto aQ
aS:
	cf = cd
	goto aT
aG:
	fu = m.G0
	co = 16
	s = fu - co
	m.G0 = s
	cp = *(*int32)(unsafe.Add(a, uint32(l0+co)))
	if cp != 0 {
		H = cp
		goto g
	}
	G = Fn4415(m, 16917040, 16914661)
	a = m.M
	if G != 0 {
		goto aU
	}
	e = 0
c:
	m.G0 = s + 16
	if e == 0 {
		i = 0
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if fH == 0 {
		goto aV
	}
	d = e
	K = 0
	L = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l1
	ad = 0
	ct = Fn859(m, H, s+8, 2, ad)
	a = m.M
	if ct != 0 {
		J = ct
		goto aW
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[4]))
	fx = Fn4122(m, fw)
	a = m.M
	if fx == fv {
		e = ad
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cu == 20225472 {
		goto K
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cu+84)))
	if fy&268435456 == 0 {
		goto K
	}
	Fn4127(m)
	a = m.M
	fz = Fn3060(m, l2)
	a = m.M
	I = fz
aX:
	if I == 0 {
		e = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = I
	cv = 0
	cw = Fn859(m, H, s+8, 2, cv)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto L
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	if cy != 0 {
		goto L
	}
	Fn2144(m, I)
	a = m.M
L:
	if cw == 0 {
		e = cv
		goto c
	}
	J = cw
aW:
	cz = *(*int32)(unsafe.Add(a, uint32(J+4)))
	fD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cz != fD {
		goto aY
	}
	e = J
	goto c
aU:
	cq = l0 + 16
	aq = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = G
	if aq == 0 {
		H = G
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		H = G
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		H = G
		goto g
	}
	Fn2144(m, aq)
	a = m.M
	H = G
	goto g
K:
	fA = Fn514(m, l2)
	a = m.M
	if fA == 0 {
		e = ad
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if fB == 20154224 {
		e = ad
		goto c
	}
	Fn4127(m)
	a = m.M
	fC = Fn767(m, l2)
	a = m.M
	I = fC
	goto aX
aY:
	fE = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	aX = 0
	fF = *(*int32)(unsafe.Add(a, _consts[11]))
	fG = Fn4103(m, fF, 16851275, s)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		e = aX
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		e = aX
		goto c
	}
	Fn2144(m, J)
	a = m.M
	e = aX
	goto c
aV:
	aY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cC + 1
aZ:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto M
	}
	Fn2144(m, e)
	a = m.M
M:
	d = aY
	K = 1
	L = 0
	goto e
s:
	ha = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ha != 0 {
		goto a0
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto N
	}
	Fn2144(m, c)
	a = m.M
N:
	bB = o
a1:
	if l5 == 0 {
		i = bB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	e2 = 16890631
	bC = 0
	ho = m.G0
	p = ho - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e2
	aL = Fn4648(m, e2, bC)
	a = m.M
	if aL < bC {
		aM = bC
		goto t
	}
	if aL != 0 {
		goto a2
	}
	aM = 20198636
t:
	m.G0 = p + 16
	i = aM
	goto a
F:
	Fn2144(m, d)
	a = m.M
	i = eR
	goto a
au:
	cR = 0
	cS = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
	if av == cS {
		goto a3
	}
	fP = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70]))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71]))) = fQ + -1
	Fn2197(m, av)
	a = m.M
	y = av
a4:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = 0
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+3836)))
	cW = cV + 4
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a3 = y + -8
	*(*int32)(unsafe.Add(a, uint32(cX))) = a3
	cY = y + -4
	fR = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX | fR&3
	*(*int32)(unsafe.Add(a, uint32(y+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(y+8))) = cR
	cZ = cU + 3824
	fS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fS + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3
	c = y
a5:
	if c != 0 {
		goto a6
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto O
	}
	Fn2144(m, d)
	a = m.M
O:
	c2 = b + 96
	fT = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fT == 0 {
		goto a7
	}
	Fn515(m, c2)
	a = m.M
a7:
	aw = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aw == 0 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c3 {
		goto u
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c4
	if c4 != 0 {
		goto u
	}
	Fn2144(m, aw)
	a = m.M
u:
	c5 = b + 180
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == 0 {
		goto a8
	}
	Fn2365(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
a8:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 0
	c7 = b + 176
	fU = *(*int32)(unsafe.Add(a, uint32(c7)))
	Fn2365(m, fU)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = a4
	c8 = b + 196
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a4
	if c9 == a4 {
		goto a9
	}
	a5 = c9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	Fn2365(m, a5)
	a = m.M
	if da != 0 {
		a5 = da
		goto ba
	}
a9:
	db = b + 200
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = dd
	if dc == dd {
		goto bb
	}
	a6 = dc
bc:
	de = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	Fn2365(m, a6)
	a = m.M
	if de != 0 {
		a6 = de
		goto bc
	}
bb:
	i = 0
	goto a
at:
	cI = b + 96
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b+168))) = -1
	ar = Fn7645(m, l3, w+12, w+8, w+4, cI)
	a = m.M
	if ar == cJ {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cL == 0 {
		goto bd
	}
	if cK == 0 {
		fK = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fK, 16800646)
		a = m.M
		goto p
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = cL
	*(*int64)(unsafe.Add(a, uint32(b+156))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b+152))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ar
	fM = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = int32(uint32(fM)>>7) & 1
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cF < as {
		goto bf
	}
	a0 = as
bg:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = ar + aZ*a0
	if N < as {
		goto bh
	}
	a1 = as
bi:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ar + aZ*a1
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cM + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = a0
	*(*int32)(unsafe.Add(a, uint32(b+140))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+92))) = l3
	a2 = l3
	goto E
bd:
	if cK < 1 {
		goto be
	}
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fL, 16800697)
	a = m.M
	goto p
bf:
	a0 = cF
	goto bg
bh:
	a1 = N
	goto bi
a6:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if l4 < ax {
		h = ax
		bi = ax
		goto v
	}
	df = 0
	f = df
	a7 = df
P:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -1
	dh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dh == dg {
		goto bk
	}
	Fn2365(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	di = Fn7670(m, b+76, l1+44)
	a = m.M
	dj = 0
	fW = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = *(*int32)(unsafe.Add(a, uint32(fW+88)))
	if dk == dj {
		dl = dj
		goto bl
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	dl = fX
bl:
	if dl != 0 {
		goto b
	}
	if 0 < di {
		goto bm
	}
	switch di + 10 {
	case 0:
		goto b
	case 1:
		goto bn
	default:
	case 7:
		goto bo
	case 10:
		h = f
		bi = a7
		goto v
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, f0, 16920629)
	a = m.M
b:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eA {
		goto Q
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eB
	if eB != 0 {
		goto Q
	}
	Fn2144(m, c)
	a = m.M
Q:
	eC = b + 96
	g8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if g8 == 0 {
		goto bp
	}
	Fn515(m, eC)
	a = m.M
bp:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aJ == 0 {
		goto w
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto w
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto w
	}
	Fn2144(m, aJ)
	a = m.M
w:
	eF = b + 180
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if eG == 0 {
		goto bq
	}
	Fn2365(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
bq:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 0
	eH = b + 176
	g9 = *(*int32)(unsafe.Add(a, uint32(eH)))
	Fn2365(m, g9)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(eH))) = bv
	eI = b + 196
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bv
	if eJ == bv {
		goto br
	}
	bw = eJ
bs:
	eK = *(*int32)(unsafe.Add(a, uint32(bw+20)))
	Fn2365(m, bw)
	a = m.M
	if eK != 0 {
		bw = eK
		goto bs
	}
br:
	eL = b + 200
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN
	if eM == eN {
		goto bt
	}
	bx = eM
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(bx+20)))
	Fn2365(m, bx)
	a = m.M
	if eO != 0 {
		bx = eO
		goto bu
	}
bt:
	by = 0
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		i = by
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		i = by
		goto a
	}
	eR = by
	goto F
bv:
	c = cS
	goto a5
a3:
	cT = Fn4220(m, 20187664)
	a = m.M
	if cT == 0 {
		goto bv
	}
	y = cT
	goto a4
bo:
	g7 = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4116(m, g7, 16954829)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B <= h {
		goto bw
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if gy == 0 {
		goto bx
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h != 0 {
		goto x
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if gA != 20154224 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if B != gB {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dO {
		r = l3
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dO + 1
	r = l3
R:
	if r == 0 {
		goto S
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+84)))
	if gQ&33554432 == 0 {
		goto S
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d3 + 1
by:
	gR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d4 = c + 8
	bm = *(*int32)(unsafe.Add(a, uint32(d4)))
	if gR <= bm {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
	gS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(gS+bm<<2))) = r
	bn = 0
T:
	d5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d6
	if d6 != 0 {
		goto U
	}
	Fn2144(m, r)
	a = m.M
U:
	if bn < 0 {
		goto b
	}
bw:
	d7 = b + 96
	gU = *(*int32)(unsafe.Add(a, uint32(d7)))
	if gU == 0 {
		goto bA
	}
	Fn515(m, d7)
	a = m.M
bA:
	aG = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aG == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		goto y
	}
	Fn2144(m, aG)
	a = m.M
y:
	ea = b + 180
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb == 0 {
		goto bB
	}
	Fn2365(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
bB:
	*(*int64)(unsafe.Add(a, uint32(b+184))) = 0
	ec = b + 176
	gV = *(*int32)(unsafe.Add(a, uint32(ec)))
	Fn2365(m, gV)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = bo
	ed = b + 196
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bo
	if ee == bo {
		goto bC
	}
	bp = ee
bD:
	ef = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	Fn2365(m, bp)
	a = m.M
	if ef != 0 {
		bp = ef
		goto bD
	}
bC:
	eg = b + 200
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei
	if eh == ei {
		goto bE
	}
	bq = eh
bF:
	ej = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	Fn2365(m, bq)
	a = m.M
	if ej != 0 {
		bq = ej
		goto bF
	}
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto V
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto V
	}
	Fn2144(m, d)
	a = m.M
V:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if gW == 0 {
		goto bG
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gY = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if gY != 20154224 {
		goto W
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if gZ != 0 {
		goto W
	}
	em = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < em {
		o = l3
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = em + 1
	o = l3
	goto s
bH:
	h = a9
	bi = ag
	goto v
bm:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a9 = base.I32_div_s(f1-a8, dm)
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = base.I32_div_s(f2-a8, dm)
	if z <= f {
		goto bI
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f3 == 0 {
		goto bJ
	}
	if f != 0 {
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if f4 != 20154224 {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if z != f5 {
		goto z
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dn {
		q = l3
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dn + 1
	q = l3
X:
	if q == 0 {
		goto Y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+84)))
	if gk&33554432 == 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dC + 1
bK:
	gl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dD = c + 8
	bd = *(*int32)(unsafe.Add(a, uint32(dD)))
	if gl <= bd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = bd + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(gm+bd<<2))) = q
	be = 0
Z:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto aa
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aa
	}
	Fn2144(m, q)
	a = m.M
aa:
	if be < 0 {
		goto b
	}
bI:
	if K != 0 {
		goto bM
	}
	R = Fn7666(m, l0, l1, b+76, 1)
	a = m.M
	if R == 0 {
		goto b
	}
	if L == 0 {
		goto bN
	}
	gp = Fn7692(m, d, R)
	a = m.M
	bf = gp
bO:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ab
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ab
	}
	Fn2144(m, R)
	a = m.M
ab:
	if bf != 0 {
		n = bf
		goto A
	}
	goto b
bn:
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	fZ = Fn1132(m, fY)
	a = m.M
	goto b
ac:
	if bc == 0 {
		goto b
	}
	q = bc
	goto X
bJ:
	az = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if f != 0 {
		goto ad
	}
	if z < az {
		goto ad
	}
	gc = Fn3182(m, l3)
	a = m.M
	Q = gc
h:
	bc = Q
	goto ac
z:
	ay = a8 + f
	t = z - f
	if -1 < t {
		goto bP
	}
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, f7, 16907759)
	a = m.M
	O = f6
i:
	bc = O
	goto ac
bP:
	if ay == 0 {
		goto bQ
	}
	if t == 1 {
		f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
		O = f8*24 + 20268852
		goto i
	}
bQ:
	if t == 0 {
		O = 20268832
		goto i
	}
	if !(uint32(t) < 2147483631) {
		f9 = 0
		ga = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ga, 16928966)
		a = m.M
		O = f9
		goto i
	}
	A = Fn2372(m, t+17)
	a = m.M
	if A == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20154224
	do = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < do {
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = do + 1
bS:
	Fn2197(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = t
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(A+t+16))) = uint8(gb)
	ae = A
bT:
	if ay == 0 {
		ba = ae
		goto B
	}
	if t == 0 {
		ba = ae
		goto B
	}
	base.MemoryCopy(m, ae+16, ay, t)
	O = ae
	goto i
B:
	O = ba
	goto i
bR:
	dp = Fn4137(m)
	a = m.M
	if dp != 0 {
		ae = dp
		goto bT
	}
	ba = 0
	goto B
ad:
	if f < 0 {
		goto bU
	}
	if z < az {
		goto bV
	}
	bb = az
bW:
	if -1 < bb {
		goto bX
	}
bU:
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, ge, 16929449)
	a = m.M
	Q = gd
	goto h
bX:
	dq = 20275416
	if z < f {
		aB = dq
		goto n
	}
	if az <= f {
		aB = dq
		goto n
	}
	af = bb - f
	aA = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aA&64 == 0 {
		goto bY
	}
	if aA&32 == 0 {
		goto bZ
	}
	dr = l3 + 20
b0:
	ds = dr + f
	if af != 1 {
		goto b1
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	du = dt & 255
	if dt < 0 {
		goto b2
	}
	dv = du*24 + 20302276
b3:
	Q = dv
	goto h
bV:
	bb = z
	goto bW
n:
	Q = aB
	goto h
bY:
	dz = l3 + 28
	dA = int32(uint32(aA)>>2) & 7
	if aA&32 != 0 {
		dB = dz
		goto b4
	}
	gh = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = gh
b4:
	gi = Fn3056(m, dA, dB+dA*f, af)
	a = m.M
	aB = gi
	goto n
bZ:
	gf = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	dr = gf
	goto b0
b1:
	P = Fn3042(m, af, 127)
	a = m.M
	if P != 0 {
		goto b5
	}
	Q = 0
	goto h
b2:
	dv = du<<5 + 20301252
	goto b3
b5:
	dw = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if dw&32 == 0 {
		goto b6
	}
	if dw&64 != 0 {
		goto b7
	}
	dx = 28
b8:
	dy = P + dx
b9:
	if af == 0 {
		aB = P
		goto n
	}
	base.MemoryCopy(m, dy, ds, af)
	Q = P
	goto h
b6:
	gg = *(*int32)(unsafe.Add(a, uint32(P+28)))
	dy = gg
	goto b9
b7:
	dx = 20
	goto b8
Y:
	Fn4147(m, 16960581, 569)
	a = m.M
	be = -1
	goto Z
bL:
	gn = Fn1566(m, c, q)
	a = m.M
	be = gn
	goto Z
A:
	if n == 20198636 {
		goto ca
	}
	if n == 0 {
		goto ae
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+84)))
	if gs&33554432 == 0 {
		goto ae
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ + 1
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dK = c + 8
	bg = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gt <= bg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = bg + 1
	gu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(gu+bg<<2))) = n
	bh = 0
af:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto ag
	}
	Fn2144(m, n)
	a = m.M
ag:
	if bh < 0 {
		goto b
	}
ca:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dN
	gx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = gx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = base.B2i32(dN == gw)
	if l4 == 0 {
		f = a9
		a7 = ag
		goto P
	}
	if ag < l4 {
		f = a9
		a7 = ag
		goto P
	}
	goto bH
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		n = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dI + 1
	n = d
	goto A
bN:
	gq = Fn862(m, d, R)
	a = m.M
	bf = gq
	goto bO
ae:
	Fn4147(m, 16960581, 569)
	a = m.M
	bh = -1
	goto af
cc:
	gv = Fn1566(m, c, n)
	a = m.M
	bh = gv
	goto af
ah:
	if bl == 0 {
		goto b
	}
	r = bl
	goto R
bx:
	aD = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if h != 0 {
		goto ai
	}
	if B < aD {
		goto ai
	}
	gI = Fn3182(m, l3)
	a = m.M
	U = gI
j:
	bl = U
	goto ah
x:
	aC = gz + h
	u = B - h
	if -1 < u {
		goto cd
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, gD, 16907759)
	a = m.M
	S = gC
k:
	bl = S
	goto ah
cd:
	if aC == 0 {
		goto ce
	}
	if u == 1 {
		gE = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
		S = gE*24 + 20268852
		goto k
	}
ce:
	if u == 0 {
		S = 20268832
		goto k
	}
	if !(uint32(u) < 2147483631) {
		gF = 0
		gG = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, gG, 16928966)
		a = m.M
		S = gF
		goto k
	}
	C = Fn2372(m, u+17)
	a = m.M
	if C == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20154224
	dP = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < dP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = dP + 1
cg:
	Fn2197(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(C+8))) = u
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(C+u+16))) = uint8(gH)
	ah = C
ch:
	if aC == 0 {
		bj = ah
		goto C
	}
	if u == 0 {
		bj = ah
		goto C
	}
	base.MemoryCopy(m, ah+16, aC, u)
	S = ah
	goto k
C:
	S = bj
	goto k
cf:
	dQ = Fn4137(m)
	a = m.M
	if dQ != 0 {
		ah = dQ
		goto ch
	}
	bj = 0
	goto C
ai:
	if h < 0 {
		goto ci
	}
	if B < aD {
		goto cj
	}
	bk = aD
ck:
	if -1 < bk {
		goto cl
	}
ci:
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn4116(m, gK, 16929449)
	a = m.M
	U = gJ
	goto j
cl:
	dR = 20275416
	if B < h {
		aF = dR
		goto o
	}
	if aD <= h {
		aF = dR
		goto o
	}
	ai = bk - h
	aE = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aE&64 == 0 {
		goto cm
	}
	if aE&32 == 0 {
		goto cn
	}
	dS = l3 + 20
co:
	dT = dS + h
	if ai != 1 {
		goto cp
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	dV = dU & 255
	if dU < 0 {
		goto cq
	}
	dW = dV*24 + 20302276
cr:
	U = dW
	goto j
cj:
	bk = B
	goto ck
o:
	U = aF
	goto j
cm:
	d0 = l3 + 28
	d1 = int32(uint32(aE)>>2) & 7
	if aE&32 != 0 {
		d2 = d0
		goto cs
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = gN
cs:
	gO = Fn3056(m, d1, d2+d1*h, ai)
	a = m.M
	aF = gO
	goto o
cn:
	gL = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	dS = gL
	goto co
cp:
	T = Fn3042(m, ai, 127)
	a = m.M
	if T != 0 {
		goto ct
	}
	U = 0
	goto j
cq:
	dW = dV<<5 + 20301252
	goto cr
ct:
	dX = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if dX&32 == 0 {
		goto cu
	}
	if dX&64 != 0 {
		goto cv
	}
	dY = 28
cw:
	dZ = T + dY
cx:
	if ai == 0 {
		aF = T
		goto o
	}
	base.MemoryCopy(m, dZ, dT, ai)
	U = T
	goto j
cu:
	gM = *(*int32)(unsafe.Add(a, uint32(T+28)))
	dZ = gM
	goto cx
cv:
	dY = 20
	goto cw
S:
	Fn4147(m, 16960581, 569)
	a = m.M
	bn = -1
	goto T
bz:
	gT = Fn1566(m, c, r)
	a = m.M
	bn = gT
	goto T
aj:
	if bt != 0 {
		o = bt
		goto s
	}
	bu = 0
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		i = bu
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		i = bu
		goto a
	}
	Fn2144(m, c)
	a = m.M
	i = bu
	goto a
bG:
	D = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if D < aH {
		goto cy
	}
	g0 = Fn3182(m, l3)
	a = m.M
	W = g0
l:
	bt = W
	goto aj
W:
	if gX != 0 {
	}
	bt = 20268832
	goto aj
cy:
	if D < aH {
		goto cz
	}
	br = aH
cA:
	if !(-1 < br) {
		g1 = 0
		g2 = *(*int32)(unsafe.Add(a, _consts[74]))
		Fn4116(m, g2, 16929449)
		a = m.M
		W = g1
		goto l
	}
	if aH <= D {
		bs = 20275416
		goto D
	}
	aj = br - D
	aI = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	if aI&64 == 0 {
		goto cB
	}
	if aI&32 == 0 {
		goto cC
	}
	en = l3 + 20
cD:
	eo = en + D
	if aj != 1 {
		goto cE
	}
	ep = int32(*(*int8)(unsafe.Add(a, uint32(eo))))
	eq = ep & 255
	if ep < 0 {
		goto cF
	}
	er = eq*24 + 20302276
cG:
	W = er
	goto l
cz:
	br = D
	goto cA
D:
	W = bs
	goto l
cB:
	ev = l3 + 28
	ew = int32(uint32(aI)>>2) & 7
	if aI&32 != 0 {
		ex = ev
		goto cH
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = g5
cH:
	g6 = Fn3056(m, ew, ex+ew*D, aj)
	a = m.M
	bs = g6
	goto D
cC:
	g3 = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	en = g3
	goto cD
cE:
	V = Fn3042(m, aj, 127)
	a = m.M
	if V != 0 {
		goto cI
	}
	W = 0
	goto l
cF:
	er = eq<<5 + 20301252
	goto cG
cI:
	es = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if es&32 == 0 {
		goto cJ
	}
	if es&64 != 0 {
		goto cK
	}
	et = 28
cL:
	eu = V + et
cM:
	if aj == 0 {
		bs = V
		goto D
	}
	base.MemoryCopy(m, eu, eo, aj)
	W = V
	goto l
cJ:
	g4 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	eu = g4
	goto cM
cK:
	et = 20
	goto cL
a0:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hb == 0 {
		goto cN
	}
	hc = m.G0
	aK = hc - 16
	m.G0 = aK
	if o != 0 {
		goto cO
	}
	Fn4147(m, 16960689, 1998)
	a = m.M
	bz = 0
ak:
	m.G0 = aK + 16
	bA = bz
cP:
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eZ
	if eZ != 0 {
		goto al
	}
	Fn2144(m, o)
	a = m.M
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	if e1 != 0 {
		goto am
	}
	Fn2144(m, c)
	a = m.M
am:
	if bA != 0 {
		bB = bA
		goto a1
	}
	i = 0
	goto a
cN:
	x = Fn574(m, c, 16927446)
	a = m.M
	if x != 0 {
		goto cQ
	}
	eX = 0
cR:
	bA = eX
	goto cP
cO:
	hd = *(*int32)(unsafe.Add(a, uint32(o+4)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+87))))
	if he&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(aK))) = o
		hf = 0
		hg = *(*int32)(unsafe.Add(a, _consts[4]))
		hh = Fn4103(m, hg, 16977008, aK)
		a = m.M
		bz = hf
		goto ak
	}
	hi = Fn765(m, o, c)
	a = m.M
	bz = hi
	goto ak
cQ:
	hj = *(*int32)(unsafe.Add(a, uint32(x+4)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+87))))
	if hk&2 == 0 {
		goto cS
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x+12)))
	eU = hl
cT:
	hm = *(*int32)(unsafe.Add(a, uint32(x+8)))
	hn = Fn3163(m, o, eU, hm)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto an
	}
	Fn2144(m, x)
	a = m.M
an:
	eX = hn
	goto cR
cS:
	eU = x + 16
	goto cT
a2:
	hp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hp
	if aL == 1 {
		hq = Fn4649(m, p+8, p+4)
		a = m.M
		aM = hq
		goto t
	}
	hr = Fn4650(m, p+8, p+4, 0, aL)
	a = m.M
	aM = hr
	goto t
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = Fn8448(m, l0, l1+1, l2, l3)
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
	aO = Fn8447(m, l0, l1+1, l2, l3)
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
	aE = Fn8444(m, 13, l0, l1+1, l2, l3)
	a = m.M
	return aE
G:
	aD = Fn8444(m, 12, l0, l1+1, l2, l3)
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
	aL = Fn8446(m, l0, l1+2, l2, l3)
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
	aI = Fn8450(m, l0, l1+3, l2, l3)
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
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[75]))))
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	bc = *(*int32)(unsafe.Add(a, uint32(bb<<5|int32(uint32(al)>>3)&28)+uint32(_consts[76])))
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[77]))))
	ap = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+ap))))
	bh = *(*int32)(unsafe.Add(a, uint32(bg<<5|int32(uint32(aq)>>3)&28)+uint32(_consts[76])))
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
	bF = Fn8511(m, l0, l1+2, l2, l3)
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
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[75]))))
	aD = 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+aD))))
	bu = *(*int32)(unsafe.Add(a, uint32(bt<<5|int32(uint32(aE)>>(uint(aD)%32))&28)+uint32(_consts[76])))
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
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[75]))))
	av = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+av))))
	bn = *(*int32)(unsafe.Add(a, uint32(bm<<5|int32(uint32(aw)>>3)&28)+uint32(_consts[76])))
	if int32(uint32(bn)>>(uint(aw)%32))&av == 0 {
		e = d
		goto a
	}
ac:
	bo = Fn8533(m, l0, d+2, l2, l3)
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
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[75]))))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<5|int32(uint32(E)>>3)&28)+uint32(_consts[76])))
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
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[77]))))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<5|int32(uint32(F)>>3)&28)+uint32(_consts[76])))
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
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bE, bF, b, bG, bH, aw, bI, bJ, s, ax, ay, bK, bL, bM, bN, az int32
	var H, bO, o, bP, bQ, aA, L, bR, bS, bT, bU, x, aB, aC, bV, bW int32
	var bX, bY, N, aD, bZ, aE, g, b0, y, O, aF, P, b1, b2, b3, b4 int32
	var b5, aG, aH, b6, b7, b8, aI, b9, ca, t, aJ, aK, cb, cc, cd, ce int32
	var aL, cf, p, cg, ch, aM, Q, ci, cj, ck, cl, z, aN, aO, cm, cn int32
	var co, cp, R, aP, cq, aQ, h, cr, A, S, aR, T, j, cs, d, U int32
	var V, ct, cu, cv, I, an, cw, cx, W, cy, aS, aT, ao, cz, cA, cB int32
	var cC, cD, aU, cE, cF, u, aV, aW, cG, cH, cI, cJ, aX, cK, q, cL int32
	var cM, aY, X, cN, cO, cP, cQ, B, aZ, a0, cR, cS, cT, cU, Y, a1 int32
	var cV, a2, i, cW, C, Z, a3, aa, k, cX, e, ab, ac, cY, cZ, c0 int32
	var J, ap, c1, c2, ad, c3, a4, a5, aq, c4, c5, c6, c7, c8, a6, c9 int32
	var da, v, a7, a8, db, dc, dd, de, a9, df, r, dg, ar, ae, dh, di int32
	var dj, D, af, ba, l, dk, f, ag, ah, dl, dm, dn, K, as, do, dp int32
	var ai, dq, bb, bc, at, dr, ds, E, dt, du, F, dv, dw, bd, dx, dy int32
	var G, be, aj, dz, dA, dB, ak, bf, dC, bg, n, w, dD, c, dE, dF int32
	var al, dG, bh, bi, au, dH, am, bj, bk, bl, bm, bn, bo, bp, bq, dI int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, bD, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, av, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	_, _, _, _ = b6, cB, c6, dt
	bE = 0
	bF = m.G0
	b = bF - 368
	m.G0 = b
	dJ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = dJ
	bG = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if bG == 2 {
		az = 20507828
		goto y
	}
	bH = 20507824
	aw = b + 320
	bI = 0
	bJ = m.G0
	s = bJ - 32
	m.G0 = s
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = bI
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ax
	bK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bK
	dK = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dK
	bL = *(*int32)(unsafe.Add(a, _consts[79]))
	if bL != 2 {
		goto z
	}
	Fn4273(m, ay)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = ax
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bN == bM {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = s + 32
	az = 20507828
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	o = Fn2167(m, H, bO)
	a = m.M
	if o != 0 {
		goto A
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = bQ + 88
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP
	if L == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bS = *(*int32)(unsafe.Add(a, _consts[90]))
	if bS == 2 {
		goto C
	}
	bT = 0
	bU = m.G0
	x = bU - 16
	m.G0 = x
	aB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = bT
	aC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b + 367
	bV = *(*int32)(unsafe.Add(a, _consts[90]))
	if bV != 2 {
		goto D
	}
	Fn4273(m, aC)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aB
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if bX == bW {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = x + 16
C:
	bY = *(*int32)(unsafe.Add(a, _consts[91]))
	if bR == bY {
		goto E
	}
	N = b + 176
	aD = 0
	bZ = m.G0
	aE = 48
	g = bZ - aE
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aD)
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(b0)
	Fn11411(m, g+36, g+47)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = dO
	m.G0 = g + aE
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = b + 176
	dP = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
a:
	m.G0 = b + 368
	return
z:
	Fn8670(m, bH, s+8)
	a = m.M
	goto f
h:
	Fn2144(m, o)
	a = m.M
	goto a
b:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto a
	}
	goto h
G:
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if o != 20198636 {
		goto I
	}
	aG = 0
	aH = bE
J:
	b6 = 0
	dW = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = dW
	b7 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if b7 == 2 {
		aL = 20507892
		goto K
	}
	b8 = 20507888
	aI = b + 320
	b9 = 0
	ca = m.G0
	t = ca - 32
	m.G0 = t
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = b9
	aK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aJ
	cb = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cb
	dX = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dX
	cc = *(*int32)(unsafe.Add(a, _consts[83]))
	if cc != 2 {
		goto L
	}
	Fn4273(m, aK)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aJ
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if ce == cd {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = t + 32
	aL = 20507892
K:
	cf = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = Fn2167(m, H, cf)
	a = m.M
	if p != 0 {
		goto M
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = ch + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cg
	if Q == 0 {
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cj = *(*int32)(unsafe.Add(a, _consts[90]))
	if cj == 2 {
		goto O
	}
	ck = 0
	cl = m.G0
	z = cl - 16
	m.G0 = z
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ck
	aO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b + 367
	cm = *(*int32)(unsafe.Add(a, _consts[90]))
	if cm != 2 {
		goto P
	}
	Fn4273(m, aO)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aN
	co = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if co == cn {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = z + 16
O:
	cp = *(*int32)(unsafe.Add(a, _consts[91]))
	if ci == cp {
		goto H
	}
	R = b + 216
	aP = 0
	cq = m.G0
	aQ = 48
	h = cq - aQ
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aP)
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cr)
	Fn11411(m, h+36, h+47)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = d1
	m.G0 = h + aQ
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	T = b + 216
	d2 = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	goto b
B:
	y = b + 176
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11406(m, x+4)
	a = m.M
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aF)
	goto F
I:
	Fn9190(m, b+320, b+4, l2)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if b1 == 1 {
		dT = *(*int64)(unsafe.Add(a, uint32(b)+332))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(b)+340))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(b)+348))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dV
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b2
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aG = b5
	aH = b4
	goto J
L:
	Fn8670(m, b8, t+8)
	a = m.M
	goto i
M:
	j = b + 48
	cs = m.G0
	d = cs - 96
	m.G0 = d
	U = Fn1654(m, p)
	a = m.M
	if U != -1 {
		goto S
	}
	V = Fn4125(m)
	a = m.M
	if V != 0 {
		goto T
	}
	an = 19642038
k:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 64
	cw = Fn8815(m, d+76, an, 38)
	a = m.M
	if cw != 0 {
		goto U
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cx
	ea = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ea
	W = Fn12722(m, 12)
	a = m.M
	if W == 0 {
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cy
	eb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = eb
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = W
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aS)
	ao = aT
l:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ao)
	m.G0 = d + 96
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cz != 1 {
		goto W
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
N:
	A = b + 216
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, z+4)
	a = m.M
	goto j
X:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aR)
	goto Q
V:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8600(m, 20089860, 55, d+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(U)
	ao = 0
	goto l
Z:
	Fn8570(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if 0 <= U {
		goto aa
	}
	an = 19642038
	goto k
T:
	ct = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cu = *(*int32)(unsafe.Add(a, _consts[90]))
	if cu == 2 {
		goto ab
	}
	Fn8564(m, d+95)
	a = m.M
ab:
	cv = *(*int32)(unsafe.Add(a, _consts[91]))
	if ct == cv {
		goto Z
	}
	I = d + 32
	Fn8565(m, I, V)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d9
	ao = 1
	goto l
aa:
	if uint32(U) <= 255 {
		goto Y
	}
	an = 19642000
	goto k
ac:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto m
	}
	Fn2144(m, w)
	a = m.M
m:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto n
	}
	Fn2144(m, r)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto o
	}
	Fn2144(m, q)
	a = m.M
o:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto a
	}
	goto h
W:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	cB = 0
	eg = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = eg
	cC = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if cC == 2 {
		aX = 20507844
		goto ad
	}
	cD = 20507840
	aU = b + 320
	cE = 0
	cF = m.G0
	u = cF - 32
	m.G0 = u
	aV = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cE
	aW = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aV
	cG = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cG
	eh = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eh
	cH = *(*int32)(unsafe.Add(a, _consts[85]))
	if cH != 2 {
		goto ae
	}
	Fn4273(m, aW)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aV
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cJ == cI {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = u + 32
	aX = 20507844
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	q = Fn2167(m, H, cK)
	a = m.M
	if q != 0 {
		goto af
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = cM + 88
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cL
	if X == 0 {
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cO = *(*int32)(unsafe.Add(a, _consts[90]))
	if cO == 2 {
		goto ah
	}
	cP = 0
	cQ = m.G0
	B = cQ - 16
	m.G0 = B
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cP
	a0 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b + 367
	cR = *(*int32)(unsafe.Add(a, _consts[90]))
	if cR != 2 {
		goto ai
	}
	Fn4273(m, a0)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aZ
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cT == cS {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = B + 16
ah:
	cU = *(*int32)(unsafe.Add(a, _consts[91]))
	if cN == cU {
		goto G
	}
	Y = b + 256
	a1 = 0
	cV = m.G0
	a2 = 48
	i = cV - a2
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(a1)
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(cW)
	Fn11411(m, i+36, i+47)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(Y))) = el
	m.G0 = i + a2
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aa = b + 256
	em = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	goto c
ae:
	Fn8670(m, cD, u+8)
	a = m.M
	goto q
af:
	k = b + 88
	cX = m.G0
	e = cX - 96
	m.G0 = e
	ab = Fn1654(m, q)
	a = m.M
	if ab != -1 {
		goto ak
	}
	ac = Fn4125(m)
	a = m.M
	if ac != 0 {
		goto al
	}
	ap = 19642038
s:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = e + 64
	c1 = Fn8815(m, e+76, ap, 38)
	a = m.M
	if c1 != 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c2
	eu = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eu
	ad = Fn12722(m, 12)
	a = m.M
	if ad == 0 {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c3
	ev = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(ad))) = ev
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ad
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(a4)
	aq = a5
t:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aq)
	m.G0 = e + 96
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if c4 != 1 {
		goto ao
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bo
	if bo != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
ag:
	C = b + 256
	Z = Fn12722(m, 8)
	a = m.M
	if Z != 0 {
		goto ap
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11406(m, B+4)
	a = m.M
	goto r
ap:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Z))) = 19765396
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a3)
	goto aj
an:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8600(m, 20089860, 55, e+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(ab)
	aq = 0
	goto t
ar:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if 0 <= ab {
		goto as
	}
	ap = 19642038
	goto s
al:
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if cZ == 2 {
		goto at
	}
	Fn8564(m, e+95)
	a = m.M
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[91]))
	if cY == c0 {
		goto ar
	}
	J = e + 32
	Fn8565(m, J, ac)
	a = m.M
	eq = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = et
	aq = 1
	goto t
as:
	if uint32(ab) <= 255 {
		goto aq
	}
	ap = 19642000
	goto s
ao:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	c6 = 0
	eA = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = eA
	c7 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if c7 == 2 {
		a9 = 20507860
		goto au
	}
	c8 = 20507856
	a6 = b + 320
	c9 = 0
	da = m.G0
	v = da - 32
	m.G0 = v
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = c9
	a8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = a7
	db = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = db
	eB = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eB
	dc = *(*int32)(unsafe.Add(a, _consts[87]))
	if dc != 2 {
		goto av
	}
	Fn4273(m, a8)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = a7
	de = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if de == dd {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = v + 32
	a9 = 20507860
au:
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = Fn2167(m, H, df)
	a = m.M
	if r != 0 {
		goto aw
	}
	dg = m.G0
	ar = dg - 16
	m.G0 = ar
	ae = Fn4125(m)
	a = m.M
	if ae == 0 {
		bD = 0
		goto ax
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	di = *(*int32)(unsafe.Add(a, _consts[90]))
	if di == 2 {
		goto ay
	}
	Fn8564(m, ar+15)
	a = m.M
ay:
	dj = *(*int32)(unsafe.Add(a, _consts[91]))
	if dh == dj {
		goto az
	}
	Fn8565(m, b+328, ae)
	a = m.M
	bD = 1
ax:
	*(*int64)(unsafe.Add(a, uint32(b+320))) = bD
	m.G0 = ar + 16
	eC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if eC != 1 {
		goto aA
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eG
aB:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
av:
	Fn8670(m, c8, v+8)
	a = m.M
	goto u
aw:
	l = b + 128
	dk = m.G0
	f = dk - 96
	m.G0 = f
	ag = Fn1654(m, r)
	a = m.M
	if ag != -1 {
		goto aC
	}
	ah = Fn4125(m)
	a = m.M
	if ah != 0 {
		goto aD
	}
	as = 19642038
v:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = f + 64
	do = Fn8815(m, f+76, as, 38)
	a = m.M
	if do != 0 {
		goto aE
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dp
	eP = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eP
	ai = Fn12722(m, 12)
	a = m.M
	if ai == 0 {
		goto aF
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dq
	eQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = eQ
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ai
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bb)
	at = bc
w:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(at)
	m.G0 = f + 96
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if dr != 1 {
		goto aG
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
	goto d
az:
	Fn8570(m, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	D = b + 288
	af = Fn12722(m, 8)
	a = m.M
	if af != 0 {
		goto aH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	goto aB
aH:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(af))) = 19765396
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+28)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ba)
	goto aI
aF:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8600(m, 20089860, 55, f+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ag)
	at = 0
	goto w
aK:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if 0 <= ag {
		goto aL
	}
	as = 19642038
	goto v
aD:
	dl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dm = *(*int32)(unsafe.Add(a, _consts[90]))
	if dm == 2 {
		goto aM
	}
	Fn8564(m, f+95)
	a = m.M
aM:
	dn = *(*int32)(unsafe.Add(a, _consts[91]))
	if dl == dn {
		goto aK
	}
	K = f + 32
	Fn8565(m, K, ah)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eO
	at = 1
	goto w
aL:
	if uint32(ag) <= 255 {
		goto aJ
	}
	as = 19642000
	goto v
aG:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	E = b + 320
	dt = 20507864
	du = m.G0
	F = du - 16
	m.G0 = F
	eV = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = eV
	dv = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 15
	if dv != 2 {
		goto aN
	}
	bd = 20507876
aO:
	m.G0 = F + 16
	dx = *(*int32)(unsafe.Add(a, uint32(bd)))
	dy = m.G0
	G = dy - 48
	m.G0 = G
	be = Fn2167(m, H, dx)
	a = m.M
	if be == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = be
	bf = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	m.G0 = G + 48
	dC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dC != 1 {
		goto aR
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
aN:
	dw = Fn8648(m, 20507872, F)
	a = m.M
	bd = dw
	goto aO
aP:
	aj = Fn4125(m)
	a = m.M
	if aj == 0 {
		goto aS
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dA = *(*int32)(unsafe.Add(a, _consts[90]))
	if dA == 2 {
		goto aT
	}
	Fn8564(m, G+47)
	a = m.M
aT:
	dB = *(*int32)(unsafe.Add(a, _consts[91]))
	if dz == dB {
		goto aU
	}
	Fn8565(m, G+8, aj)
	a = m.M
aV:
	ak = G + 8
	eW = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eZ
	bf = 1
	goto aQ
aU:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8566(m, G+8)
	a = m.M
	goto aV
aR:
	bg = 8
	n = b + bg
	w = *(*int32)(unsafe.Add(a, uint32(b)+324))
	dD = m.G0
	c = dD - 80
	m.G0 = c
	Fn9706(m, c+bg, w)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if e4 != 1 {
		goto aW
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = e7
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = av
	au = 1
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	m.G0 = c + 80
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dH != 1 {
		goto ac
	}
	am = l0 + 8
	fa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(am))) = fd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
	goto e
aX:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if !(4294967295 < uint64(av)) {
		*(*uint32)(unsafe.Add(a, uint32(n)+4)) = uint32(av)
		au = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	dE = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if dE != 0 {
		goto aY
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dF
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e8
	al = Fn12722(m, 12)
	a = m.M
	if al == 0 {
		goto aX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = dG
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(al))) = e9
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = al
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bh)
	au = bi
	goto x
}
func Fn9515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dI, b, bg, bw, d, P, cf, cg, bU, ch, Q, dJ, bh, dK, dL, ci int32
	var cj, ck, U, cl, bx, cm, R, dM, dN, dO, bV, cn, co, cp, cq, V int32
	var i, dP, dQ, bi, cr, bW, bX, cs, ct, cu, cv, bY, bZ, cw, cx, cy int32
	var e, z, cz, cA, by, cB, cC, cD, cE, b0, cF, b1, b2, cG, cH, dR int32
	var bz, cI, b3, cJ, cK, cL, cM, cN, b4, cO, c, cP, b5, b6, cQ, b7 int32
	var cR, cS, cT, cU, cV, j, b8, dS, cW, cX, W, f, A, cY, cZ, bA int32
	var c0, c1, c2, b9, bj, c3, ca, cb, c4, c5, dT, bk, c6, dU, c7, X int32
	var c8, c9, da, db, bl, dV, B, dW int32
	var dX, dY, dc, dZ, d0, d1, d2, dd, cc, d3, de, df, bB, cd, dg, dh int64
	var d4, d5, d6, d7, bC, bD, bm, bn, Y, Z, aa, ab, ac, ad, ae, bo int64
	var bp, C, d8, d9, ea, k, af, ag, ah, ai, aj, ak, al, eb, ec, l int64
	var D, ed, di, ee, n, am, an, ao, ap, aq, ar, as, dj, ef, o, E int64
	var dk, dl, eg, p, at, au, av, aw, ax, ay, az, eh, q, F, dm, S int64
	var bq, bE, bF, bG, bH, bI, bJ, bK, G, r, aA, aB, aC, aD, aE, aF int64
	var aG, g, H, ei, dn, ej, do, dp, ek, el, em, dq, dr, ds, dt, du int64
	var dv, dw, en, eo, ep, eq, dx, ce, dy, dz, er, es, et, eu, bL, bM int64
	var br, bs, aH, aI, aJ, aK, aL, aM, aN, bt, bu, I, ev, ew, ex, s int64
	var aO, aP, aQ, aR, aS, aT, aU, ey, ez, t, J, eA, dA, eB, u, aV int64
	var aW, aX, aY, aZ, a0, a1, dB, eC, v, K, dC, dD, eD, w, a2, a3 int64
	var a4, a5, a6, a7, a8, eE, x, L, dE, T, bv, bN, bO, bP, bQ, bR int64
	var bS, bT, N, y, a9, ba, bb, bc, bd, be, bf, h, O, eF, dF, eG int64
	var dG, dH, eH, eI, eJ, eK, eL, eM, eN int64
	_ = dK
	dI = m.G0
	b = dI - 32
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = bg + 1
	if bw == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = d + 1
	cf = int32(uint32(P) >> 3)
	cg = cf * 7
	if uint32(d) < 8 {
		goto j
	}
	bU = cg
k:
	if uint32(bw) <= uint32(int32(uint32(bU)>>1)) {
		goto l
	}
	ch = bU + 1
	if uint32(ch) < uint32(bw) {
		goto m
	}
	Q = ch
n:
	dJ = m.G0
	bh = dJ - 16
	m.G0 = bh
	if Q != 0 {
		goto o
	}
	dK = 0
	dX = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
p:
	m.G0 = bh + 16
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bl = V
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = dQ
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dP - bg
	b4 = -1
	if d == 0 {
		bl = b4
		goto a
	}
	cO = (d<<4 + 23) & -16
	if d+cO == -9 {
		bl = b4
		goto a
	}
	Fn12726(m, cN-cO)
	a = m.M
	bl = b4
a:
	m.G0 = b + 32
	return bl
i:
	dV = m.G0
	B = dV - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19643026
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dW)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn11145(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if P != 0 {
		goto s
	}
	db = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db - bg
	bl = -1
	goto a
j:
	bU = d
	goto k
m:
	Q = bw
	goto n
o:
	if uint32(Q) < 15 {
		goto u
	}
	if 536870911 < uint32(Q) {
		goto v
	}
	dL = base.I32_div_u_s(Q<<3, int32(7))
	U = int32(1) << (uint(32-base.I32_clz(dL+-1)) % 32)
w:
	dc = base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(U)
	if base.I32_wrap_i64(int64(uint64(dc)>>32)) != 0 {
		goto b
	}
	cl = base.I32_wrap_i64(dc)
	if 4294967288 < uint32(cl) {
		goto b
	}
	bx = U + 8
	cm = (cl + 7) & -8
	R = bx + cm
	if uint32(R) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(R) {
		goto b
	}
	if R != 0 {
		goto x
	}
	cn = 8
y:
	co = cn + cm
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, co, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cp = U + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	if uint32(U) < 9 {
		goto A
	}
	cq = int32(uint32(U)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ci = 4
	cj = 8
	if uint32(Q) < uint32(ci) {
		goto C
	}
	ck = Q&cj + cj
D:
	U = ck
	goto w
C:
	ck = ci
	goto D
x:
	if 7 < uint32(R) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dM = Fn12730(m, bh+12, 8, R)
	a = m.M
	if dM != 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bV = dN
G:
	if bV != 0 {
		cn = bV
		goto y
	}
F:
	Fn8571(m, 8, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dO = Fn12722(m, R)
	a = m.M
	bV = dO
	goto G
A:
	cq = cp
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bi)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cr = bg
	bW = 0
	bX = bi
	cc = (dZ ^ -1) & -9187201950435737472
H:
	if cc != 0 {
		bZ = bW
		cw = bX
		bB = cc
		goto I
	}
	cs = bW
	ct = bX
J:
	cu = 8
	cv = cs + cu
	bY = ct + cu
	d3 = *(*int64)(unsafe.Add(a, uint32(bY)))
	de = -9187201950435737472
	df = d3 & de
	if df == de {
		cs = cv
		ct = bY
		goto J
	}
	bZ = cv
	cw = bY
	bB = df ^ -9187201950435737472
I:
	cx = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3) + bZ
	cy = bi - cx<<4
	e = *(*int32)(unsafe.Add(a, uint32(cy+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(cy+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	cd = (dd + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto K
	}
	if 1 < uint32(e) {
		goto L
	}
	dg = 0
	if e != 1 {
		bC = dg
		bD = dg
		goto c
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = dh
	bD = dh
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	bn = bm ^ bC
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bp = bo ^ bD
	C = (bn<<(uint(Y)%64) | bn&Z<<(uint(aa)%64) | (bn&ab<<(uint(ac)%64) | bn&ad<<(uint(ae)%64)) | (int64(uint64(bm)>>(uint(ae)%64))&ad | int64(uint64(bm)>>(uint(ac)%64))&ab | (int64(uint64(bm)>>(uint(aa)%64))&Z | int64(uint64(bm)>>(uint(Y)%64))))) * (bp ^ -1)
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(C<<(uint(Y)%64)|C&Z<<(uint(aa)%64)|(C&ab<<(uint(ac)%64)|C&ad<<(uint(ae)%64))|(int64(uint64(C)>>(uint(ae)%64))&ad|int64(uint64(C)>>(uint(ac)%64))&ab|(int64(uint64(C)>>(uint(aa)%64))&Z|int64(uint64(C)>>(uint(Y)%64))))^(d8+cd)^(bp<<(uint(Y)%64)|bp&Z<<(uint(aa)%64)|(bp&ab<<(uint(ac)%64)|bp&ad<<(uint(ae)%64))|(int64(uint64(bo)>>(uint(ae)%64))&ad|int64(uint64(bo)>>(uint(ac)%64))&ab|(int64(uint64(bo)>>(uint(aa)%64))&Z|int64(uint64(bo)>>(uint(Y)%64)))))*bn, int64(23))
e:
	bq = S ^ 255
	bE = 56
	bF = 65280
	bG = 40
	bH = 16711680
	bI = 24
	bJ = 4278190080
	bK = 8
	G = (bq<<(uint(bE)%64) | bq&bF<<(uint(bG)%64) | (bq&bH<<(uint(bI)%64) | bq&bJ<<(uint(bK)%64)) | (int64(uint64(S)>>(uint(bK)%64))&bJ | int64(uint64(S)>>(uint(bI)%64))&bH | (int64(uint64(S)>>(uint(bG)%64))&bF | int64(uint64(S)>>(uint(bE)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(bE)%64) | G&bF<<(uint(bG)%64) | (G&bH<<(uint(bI)%64) | G&bJ<<(uint(bK)%64)) | (int64(uint64(G)>>(uint(bK)%64))&bJ | int64(uint64(G)>>(uint(bI)%64))&bH | (int64(uint64(G)>>(uint(bG)%64))&bF | int64(uint64(G)>>(uint(bE)%64)))) ^ bq*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = (g<<(uint(aA)%64) | g&aB<<(uint(aC)%64) | (g&aD<<(uint(aE)%64) | g&aF<<(uint(aG)%64)) | (int64(uint64(g)>>(uint(aG)%64))&aF | int64(uint64(g)>>(uint(aE)%64))&aD | (int64(uint64(g)>>(uint(aC)%64))&aB | int64(uint64(g)>>(uint(aA)%64))))) * (r ^ -1)
	cE = base.I32_wrap_i64(base.I64_rotl((r<<(uint(aA)%64)|r&aB<<(uint(aC)%64)|(r&aD<<(uint(aE)%64)|r&aF<<(uint(aG)%64))|(int64(uint64(r)>>(uint(aG)%64))&aF|int64(uint64(r)>>(uint(aE)%64))&aD|(int64(uint64(r)>>(uint(aC)%64))&aB|int64(uint64(r)>>(uint(aA)%64)))))*g^(H<<(uint(aA)%64)|H&aB<<(uint(aC)%64)|(H&aD<<(uint(aE)%64)|H&aF<<(uint(aG)%64))|(int64(uint64(H)>>(uint(aG)%64))&aF|int64(uint64(H)>>(uint(aE)%64))&aD|(int64(uint64(H)>>(uint(aC)%64))&aB|int64(uint64(H)>>(uint(aA)%64))))), g))
	b0 = V & cE
	ei = *(*int64)(unsafe.Add(a, uint32(i+b0)))
	dn = ei & -9187201950435737472
	if dn != 0 {
		dp = dn
		cG = b0
		goto M
	}
	cF = b0
	b1 = 8
N:
	b2 = (cF + b1) & V
	ej = *(*int64)(unsafe.Add(a, uint32(i+b2)))
	do = ej & -9187201950435737472
	if do == 0 {
		cF = b2
		b1 = b1 + 8
		goto N
	}
	dp = do
	cG = b2
M:
	cH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dp)))>>3) + cG) & V
	dR = int32(*(*int8)(unsafe.Add(a, uint32(i+cH))))
	if dR < 0 {
		bz = cH
		goto O
	}
	ek = *(*int64)(unsafe.Add(a, uint32(i)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ek&-9187201950435737472))) >> 3)
O:
	cI = int32(uint32(cE) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bz))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(i+(bz+-8)&V+8))) = uint8(cI)
	b3 = -1
	cJ = 4
	cK = i + (bz^b3)<<(uint(cJ)%32)
	cL = bi + (cx^b3)<<(uint(cJ)%32)
	el = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = em
	cM = cr + b3
	if cM != 0 {
		cr = cM
		bW = bZ
		bX = cw
		cc = (bB + -1) & bB
		goto H
	}
	cN = bi
	goto r
K:
	if 16 < uint32(e) {
		goto P
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)))
	ea = *(*int64)(unsafe.Add(a, uint32(z)))
	k = d9 ^ ea
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	eb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = eb ^ ec
	D = (k<<(uint(af)%64) | k&ag<<(uint(ah)%64) | (k&ai<<(uint(aj)%64) | k&ak<<(uint(al)%64)) | (int64(uint64(k)>>(uint(al)%64))&ak | int64(uint64(k)>>(uint(aj)%64))&ai | (int64(uint64(k)>>(uint(ah)%64))&ag | int64(uint64(k)>>(uint(af)%64))))) * (l ^ -1)
	ed = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(D<<(uint(af)%64)|D&ag<<(uint(ah)%64)|(D&ai<<(uint(aj)%64)|D&ak<<(uint(al)%64))|(int64(uint64(D)>>(uint(al)%64))&ak|int64(uint64(D)>>(uint(aj)%64))&ai|(int64(uint64(D)>>(uint(ah)%64))&ag|int64(uint64(D)>>(uint(af)%64))))^(ed+cd)^(l<<(uint(af)%64)|l&ag<<(uint(ah)%64)|(l&ai<<(uint(aj)%64)|l&ak<<(uint(al)%64))|(int64(uint64(l)>>(uint(al)%64))&ak|int64(uint64(l)>>(uint(aj)%64))&ai|(int64(uint64(l)>>(uint(ah)%64))&ag|int64(uint64(l)>>(uint(af)%64)))))*k, int64(23))
	goto e
L:
	cz = z + e
	if !(3 < uint32(e)) {
		d4 = int64(*(*uint8)(unsafe.Add(a, uint32(cz+-1))))
		d5 = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bC = d5
		bD = d4
		goto c
	}
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(cz+-4))))
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bC = d7
	bD = d6
	goto c
P:
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	cA = z + e + -16
	ee = *(*int64)(unsafe.Add(a, uint32(cA)))
	n = di ^ ee
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	o = dj ^ ef
	E = (n<<(uint(am)%64) | n&an<<(uint(ao)%64) | (n&ap<<(uint(aq)%64) | n&ar<<(uint(as)%64)) | (int64(uint64(n)>>(uint(as)%64))&ar | int64(uint64(n)>>(uint(aq)%64))&ap | (int64(uint64(n)>>(uint(ao)%64))&an | int64(uint64(n)>>(uint(am)%64))))) * (o ^ -1)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	by = z
	cB = e
	dl = base.I64_rotl(E<<(uint(am)%64)|E&an<<(uint(ao)%64)|(E&ap<<(uint(aq)%64)|E&ar<<(uint(as)%64))|(int64(uint64(E)>>(uint(as)%64))&ar|int64(uint64(E)>>(uint(aq)%64))&ap|(int64(uint64(E)>>(uint(ao)%64))&an|int64(uint64(E)>>(uint(am)%64))))^(dk+cd)^(o<<(uint(am)%64)|o&an<<(uint(ao)%64)|(o&ap<<(uint(aq)%64)|o&ar<<(uint(as)%64))|(int64(uint64(o)>>(uint(as)%64))&ar|int64(uint64(o)>>(uint(aq)%64))&ap|(int64(uint64(o)>>(uint(ao)%64))&an|int64(uint64(o)>>(uint(am)%64)))))*n, int64(23))
Q:
	eg = *(*int64)(unsafe.Add(a, uint32(by)))
	p = di ^ eg
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	eh = *(*int64)(unsafe.Add(a, uint32(by)+8))
	q = dj ^ eh
	F = (p<<(uint(at)%64) | p&au<<(uint(av)%64) | (p&aw<<(uint(ax)%64) | p&ay<<(uint(az)%64)) | (int64(uint64(p)>>(uint(az)%64))&ay | int64(uint64(p)>>(uint(ax)%64))&aw | (int64(uint64(p)>>(uint(av)%64))&au | int64(uint64(p)>>(uint(at)%64))))) * (q ^ -1)
	dm = base.I64_rotl(F<<(uint(at)%64)|F&au<<(uint(av)%64)|(F&aw<<(uint(ax)%64)|F&ay<<(uint(az)%64))|(int64(uint64(F)>>(uint(az)%64))&ay|int64(uint64(F)>>(uint(ax)%64))&aw|(int64(uint64(F)>>(uint(av)%64))&au|int64(uint64(F)>>(uint(at)%64))))^(dl+dk)^(q<<(uint(at)%64)|q&au<<(uint(av)%64)|(q&aw<<(uint(ax)%64)|q&ay<<(uint(az)%64))|(int64(uint64(q)>>(uint(az)%64))&ay|int64(uint64(q)>>(uint(ax)%64))&aw|(int64(uint64(q)>>(uint(av)%64))&au|int64(uint64(q)>>(uint(at)%64)))))*p, int64(23))
	cC = 16
	cD = cB + -16
	if uint32(cC) < uint32(cD) {
		by = by + cC
		cB = cD
		dl = dm
		goto Q
	}
	S = dm
	goto e
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = 0
	b5 = cf + base.B2i32(P&7 != cP)
	if b5 == 1 {
		cU = cP
		goto R
	}
	b6 = 0
	cQ = b5 & 1073741822
S:
	b7 = c + b6
	dq = *(*int64)(unsafe.Add(a, uint32(b7)))
	dr = -1
	ds = 7
	dt = 72340172838076673
	du = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b7))) = int64(uint64(dq^dr)>>(uint(ds)%64))&dt + (dq | du)
	cR = b7 + 8
	dv = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = int64(uint64(dv^dr)>>(uint(ds)%64))&dt + (dv | du)
	cS = b6 + 16
	cT = cQ + -2
	if cT != 0 {
		b6 = cS
		cQ = cT
		goto S
	}
	if b5&1 == 0 {
		goto T
	}
	cU = cS
R:
	cV = c + cU
	dw = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = int64(uint64(dw^-1)>>7)&72340172838076673 + (dw | 9187201950435737471)
T:
	if uint32(P) < 8 {
		goto U
	}
	en = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = en
f:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
V:
	b8 = c + j
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if dS != 128 {
		goto g
	}
	cW = 4
	cX = c - j<<(uint(cW)%32)
	W = c + (j^-1)<<(uint(cW)%32)
W:
	f = *(*int32)(unsafe.Add(a, uint32(cX+-8)))
	A = *(*int32)(unsafe.Add(a, uint32(cX+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	ce = (dx + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto X
	}
	if 1 < uint32(f) {
		goto Y
	}
	dy = 0
	if f != 1 {
		bL = dy
		bM = dy
		goto d
	}
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bL = dz
	bM = dz
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = br ^ bL
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = bt ^ bM
	I = (bs<<(uint(aH)%64) | bs&aI<<(uint(aJ)%64) | (bs&aK<<(uint(aL)%64) | bs&aM<<(uint(aN)%64)) | (int64(uint64(br)>>(uint(aN)%64))&aM | int64(uint64(br)>>(uint(aL)%64))&aK | (int64(uint64(br)>>(uint(aJ)%64))&aI | int64(uint64(br)>>(uint(aH)%64))))) * (bu ^ -1)
	ev = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(I<<(uint(aH)%64)|I&aI<<(uint(aJ)%64)|(I&aK<<(uint(aL)%64)|I&aM<<(uint(aN)%64))|(int64(uint64(I)>>(uint(aN)%64))&aM|int64(uint64(I)>>(uint(aL)%64))&aK|(int64(uint64(I)>>(uint(aJ)%64))&aI|int64(uint64(I)>>(uint(aH)%64))))^(ev+ce)^(bu<<(uint(aH)%64)|bu&aI<<(uint(aJ)%64)|(bu&aK<<(uint(aL)%64)|bu&aM<<(uint(aN)%64))|(int64(uint64(bt)>>(uint(aN)%64))&aM|int64(uint64(bt)>>(uint(aL)%64))&aK|(int64(uint64(bt)>>(uint(aJ)%64))&aI|int64(uint64(bt)>>(uint(aH)%64)))))*bs, int64(23))
h:
	bv = T ^ 255
	bN = 56
	bO = 65280
	bP = 40
	bQ = 16711680
	bR = 24
	bS = 4278190080
	bT = 8
	N = (bv<<(uint(bN)%64) | bv&bO<<(uint(bP)%64) | (bv&bQ<<(uint(bR)%64) | bv&bS<<(uint(bT)%64)) | (int64(uint64(T)>>(uint(bT)%64))&bS | int64(uint64(T)>>(uint(bR)%64))&bQ | (int64(uint64(T)>>(uint(bP)%64))&bO | int64(uint64(T)>>(uint(bN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N<<(uint(bN)%64) | N&bO<<(uint(bP)%64) | (N&bQ<<(uint(bR)%64) | N&bS<<(uint(bT)%64)) | (int64(uint64(N)>>(uint(bT)%64))&bS | int64(uint64(N)>>(uint(bR)%64))&bQ | (int64(uint64(N)>>(uint(bP)%64))&bO | int64(uint64(N)>>(uint(bN)%64)))) ^ bv*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = (h<<(uint(a9)%64) | h&ba<<(uint(bb)%64) | (h&bc<<(uint(bd)%64) | h&be<<(uint(bf)%64)) | (int64(uint64(h)>>(uint(bf)%64))&be | int64(uint64(h)>>(uint(bd)%64))&bc | (int64(uint64(h)>>(uint(bb)%64))&ba | int64(uint64(h)>>(uint(a9)%64))))) * (y ^ -1)
	b9 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a9)%64)|y&ba<<(uint(bb)%64)|(y&bc<<(uint(bd)%64)|y&be<<(uint(bf)%64))|(int64(uint64(y)>>(uint(bf)%64))&be|int64(uint64(y)>>(uint(bd)%64))&bc|(int64(uint64(y)>>(uint(bb)%64))&ba|int64(uint64(y)>>(uint(a9)%64)))))*h^(O<<(uint(a9)%64)|O&ba<<(uint(bb)%64)|(O&bc<<(uint(bd)%64)|O&be<<(uint(bf)%64))|(int64(uint64(O)>>(uint(bf)%64))&be|int64(uint64(O)>>(uint(bd)%64))&bc|(int64(uint64(O)>>(uint(bb)%64))&ba|int64(uint64(O)>>(uint(a9)%64))))), h))
	bj = d & b9
	eF = *(*int64)(unsafe.Add(a, uint32(c+bj)))
	dF = eF & -9187201950435737472
	if dF != 0 {
		c4 = bj
		dH = dF
		goto Z
	}
	c3 = bj
	ca = 8
aa:
	cb = (c3 + ca) & d
	eG = *(*int64)(unsafe.Add(a, uint32(c+cb)))
	dG = eG & -9187201950435737472
	if dG == 0 {
		c3 = cb
		ca = ca + 8
		goto aa
	}
	c4 = cb
	dH = dG
Z:
	c5 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dH)))>>3) + c4) & d
	dT = int32(*(*int8)(unsafe.Add(a, uint32(c+c5))))
	if dT < 0 {
		bk = c5
		goto ab
	}
	eH = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eH&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(j-bj))&d) < 8 {
		goto ac
	}
	c6 = c + bk
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(c+(bk+-8)&d+8))) = uint8(c7)
	X = c + (bk^-1)<<4
	if dU != 255 {
		goto ad
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c8)
	eI = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = eJ
g:
	if j != d {
		j = j + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ae
	}
	da = cg
af:
	db = da
	goto t
U:
	if P == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, P)
	goto f
ac:
	c9 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c9)
	goto g
X:
	if 16 < uint32(f) {
		goto ag
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)))
	ex = *(*int64)(unsafe.Add(a, uint32(A)))
	s = ew ^ ex
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	ey = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(A+f+-8)))
	t = ey ^ ez
	J = (s<<(uint(aO)%64) | s&aP<<(uint(aQ)%64) | (s&aR<<(uint(aS)%64) | s&aT<<(uint(aU)%64)) | (int64(uint64(s)>>(uint(aU)%64))&aT | int64(uint64(s)>>(uint(aS)%64))&aR | (int64(uint64(s)>>(uint(aQ)%64))&aP | int64(uint64(s)>>(uint(aO)%64))))) * (t ^ -1)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(J<<(uint(aO)%64)|J&aP<<(uint(aQ)%64)|(J&aR<<(uint(aS)%64)|J&aT<<(uint(aU)%64))|(int64(uint64(J)>>(uint(aU)%64))&aT|int64(uint64(J)>>(uint(aS)%64))&aR|(int64(uint64(J)>>(uint(aQ)%64))&aP|int64(uint64(J)>>(uint(aO)%64))))^(eA+ce)^(t<<(uint(aO)%64)|t&aP<<(uint(aQ)%64)|(t&aR<<(uint(aS)%64)|t&aT<<(uint(aU)%64))|(int64(uint64(t)>>(uint(aU)%64))&aT|int64(uint64(t)>>(uint(aS)%64))&aR|(int64(uint64(t)>>(uint(aQ)%64))&aP|int64(uint64(t)>>(uint(aO)%64)))))*s, int64(23))
	goto h
Y:
	cY = A + f
	if !(3 < uint32(f)) {
		er = int64(*(*uint8)(unsafe.Add(a, uint32(cY+-1))))
		es = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bL = es
		bM = er
		goto d
	}
	et = int64(*(*uint32)(unsafe.Add(a, uint32(cY+-4))))
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bL = eu
	bM = et
	goto d
ag:
	dA = *(*int64)(unsafe.Add(a, uint32(b)))
	cZ = A + f + -16
	eB = *(*int64)(unsafe.Add(a, uint32(cZ)))
	u = dA ^ eB
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	v = dB ^ eC
	K = (u<<(uint(aV)%64) | u&aW<<(uint(aX)%64) | (u&aY<<(uint(aZ)%64) | u&a0<<(uint(a1)%64)) | (int64(uint64(u)>>(uint(a1)%64))&a0 | int64(uint64(u)>>(uint(aZ)%64))&aY | (int64(uint64(u)>>(uint(aX)%64))&aW | int64(uint64(u)>>(uint(aV)%64))))) * (v ^ -1)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = A
	c0 = f
	dD = base.I64_rotl(K<<(uint(aV)%64)|K&aW<<(uint(aX)%64)|(K&aY<<(uint(aZ)%64)|K&a0<<(uint(a1)%64))|(int64(uint64(K)>>(uint(a1)%64))&a0|int64(uint64(K)>>(uint(aZ)%64))&aY|(int64(uint64(K)>>(uint(aX)%64))&aW|int64(uint64(K)>>(uint(aV)%64))))^(dC+ce)^(v<<(uint(aV)%64)|v&aW<<(uint(aX)%64)|(v&aY<<(uint(aZ)%64)|v&a0<<(uint(a1)%64))|(int64(uint64(v)>>(uint(a1)%64))&a0|int64(uint64(v)>>(uint(aZ)%64))&aY|(int64(uint64(v)>>(uint(aX)%64))&aW|int64(uint64(v)>>(uint(aV)%64)))))*u, int64(23))
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(bA)))
	w = dA ^ eD
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	eE = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	x = dB ^ eE
	L = (w<<(uint(a2)%64) | w&a3<<(uint(a4)%64) | (w&a5<<(uint(a6)%64) | w&a7<<(uint(a8)%64)) | (int64(uint64(w)>>(uint(a8)%64))&a7 | int64(uint64(w)>>(uint(a6)%64))&a5 | (int64(uint64(w)>>(uint(a4)%64))&a3 | int64(uint64(w)>>(uint(a2)%64))))) * (x ^ -1)
	dE = base.I64_rotl(L<<(uint(a2)%64)|L&a3<<(uint(a4)%64)|(L&a5<<(uint(a6)%64)|L&a7<<(uint(a8)%64))|(int64(uint64(L)>>(uint(a8)%64))&a7|int64(uint64(L)>>(uint(a6)%64))&a5|(int64(uint64(L)>>(uint(a4)%64))&a3|int64(uint64(L)>>(uint(a2)%64))))^(dD+dC)^(x<<(uint(a2)%64)|x&a3<<(uint(a4)%64)|(x&a5<<(uint(a6)%64)|x&a7<<(uint(a8)%64))|(int64(uint64(x)>>(uint(a8)%64))&a7|int64(uint64(x)>>(uint(a6)%64))&a5|(int64(uint64(x)>>(uint(a4)%64))&a3|int64(uint64(x)>>(uint(a2)%64)))))*w, int64(23))
	c1 = 16
	c2 = c0 + -16
	if uint32(c1) < uint32(c2) {
		bA = bA + c1
		c0 = c2
		dD = dE
		goto ah
	}
	T = dE
	goto h
ad:
	eK = *(*int64)(unsafe.Add(a, uint32(W)))
	eL = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(W))) = eL
	*(*int64)(unsafe.Add(a, uint32(X))) = eK
	eM = *(*int64)(unsafe.Add(a, uint32(W)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = eM
	goto W
ae:
	da = d
	goto af
}
func Fn9586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cd, b, am, ce, cf, cg, ch, y, an, aA, ci, aB, aC, aD, aE, aF int32
	var aG, cj, ao, ap, aH, aI, aJ, ck, cl, cm, cn, aq, aK, aL, aM, q int32
	var f, co, c, cp, cq, z, cr, aN, aO, ar, cs, ct, r, as, aP, cu int32
	var cv, cw, aQ, aR, cx, cy, cz, cA, A, B, aS, aT, C, cB, aU, aV int32
	var D, cC, cD, cE, cF, aW, cG, aX, cH, t, E, F, G, cI, cJ, aY int32
	var aZ, a0, cK, cL, H, cM, cN, at, cO, k, cP, cQ, j, a1, a2, cR int32
	var cS, cT, cU, u, I, a3, a4, J, a5, a6, cV, K, L, a7, a8, a9 int32
	var ba, cW, cX, cY, v, N, bb, bc, O, bd, be, cZ, P, Q, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, c0, bp, c1, c2, c3, c4, l, R int32
	var S, T, c5, c6, bq, br, U, V, bs, bt, bu, bv, w, d, bw, bx int32
	var by, au, bz, c7, c8, av, bA, c9, W, bB, bC, X, bD, bE, Y, Z int32
	var bF, bG, bH, bI, da, db, aa, bJ, bK, ab, bL, bM, n, o, p, ac int32
	var ad, bN, bO, bP, bQ, dc, dd, de, g, h, i, e, bR, bS, bT, aw int32
	var bU, df, dg, ax, bV, dh, ae, bW, bX, af, bY, bZ, ag, ah, b0, b1 int32
	var b2, b3, di, dj, ai, b4, b5, aj, b6, b7, x, ak, ay, dk, dl, b8 int32
	var al, b9, ca, dm, s, dn, do, cb, dp, dq int32
	var dr, az, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, cc, dC int64
	_, _ = ci, dp
	cd = m.G0
	b = cd - 368
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, _consts[80]))
	if am <= -1 {
		goto N
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = am + 1
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cf == ce {
		goto O
	}
	cg = 0
	ch = m.G0
	y = ch - 16
	m.G0 = y
	an = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if an == 1 {
		goto P
	}
	aA = an
Q:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aA)
	if an != 1 {
		goto i
	}
	ci = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	aC = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(aB)
	if aB == aC {
		goto R
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[95]))
	if aE == aD {
		goto S
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[96]))
	cj = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, _consts[97])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[95])) = aF
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aF)
	ao = aD
T:
	ap = *(*int32)(unsafe.Add(a, uint32(aG+ao)))
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aH {
		goto G
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aI
	if aI != 0 {
		goto G
	}
	Fn2144(m, ap)
	a = m.M
G:
	aJ = ao + 4
	if aE<<2 != aJ {
		ao = aJ
		goto T
	}
	if cj == 0 {
		goto i
	}
	Fn12725(m, aG)
	a = m.M
i:
	m.G0 = y + 16
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn8609(m, b+16, 19595764, l1, l2, b, 2)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if dr != 1 {
		goto U
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = cl
	ak = cm
	ay = cn
H:
	if ay != 1 {
		goto V
	}
	if ak != 0 {
		goto W
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = dl + 88
	al = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = x
	if al == dk {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ca
	if ca != 0 {
		goto e
	}
	Fn2144(m, al)
	a = m.M
e:
	cb = 0
X:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = dq + -1
	m.G0 = b + 368
	return cb
a:
	e = b + 16
	bR = *(*int32)(unsafe.Add(a, uint32(e)+148))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if bS == 0 {
		goto Y
	}
	bT = bS
	aw = bR
Z:
	Fn8798(m, aw)
	a = m.M
	bU = bT + -1
	if bU != 0 {
		bT = bU
		aw = aw + 36
		goto Z
	}
Y:
	df = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if df == 0 {
		goto aa
	}
	Fn12725(m, bR)
	a = m.M
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if dg == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ax == 0 {
		goto j
	}
	bV = ax << 3
	if bV+ax == -17 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, dh-bV+-8)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if ae == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX
	if bX != 0 {
		goto k
	}
	Fn2144(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if af == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto l
	}
	Fn2144(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+164))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if ah == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto m
	}
	Fn2144(m, ah)
	a = m.M
m:
	if ag == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3
	if b3 != 0 {
		goto n
	}
	Fn2144(m, ag)
	a = m.M
n:
	di = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if di < 1 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+172))
	Fn12725(m, dj)
	a = m.M
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if ai == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b5
	if b5 != 0 {
		goto o
	}
	Fn2144(m, ai)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aj == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto p
	}
	Fn2144(m, aj)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	x = g
	ak = h
	ay = i
	goto H
I:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+340))
	de = *(*int32)(unsafe.Add(a, uint32(b)+336))
	g = dc
	h = dd
	i = de
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	ad = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	if ad == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		goto q
	}
	Fn2144(m, ad)
	a = m.M
q:
	if ac == 0 {
		g = n
		h = o
		i = p
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bP {
		g = n
		h = o
		i = p
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bQ
	if bQ != 0 {
		g = n
		h = o
		i = p
		goto a
	}
	Fn2144(m, ac)
	a = m.M
	g = n
	h = o
	i = p
	goto a
c:
	d = b + 16
	bw = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if bx == 0 {
		goto ac
	}
	by = bx
	au = bw
ad:
	Fn8798(m, au)
	a = m.M
	bz = by + -1
	if bz != 0 {
		by = bz
		au = au + 36
		goto ad
	}
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if c7 == 0 {
		goto ae
	}
	Fn12725(m, bw)
	a = m.M
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c8 == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av == 0 {
		goto r
	}
	bA = av << 3
	if bA+av == -17 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, c9-bA+-8)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if W == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bC
	if bC != 0 {
		goto s
	}
	Fn2144(m, W)
	a = m.M
s:
	X = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if X == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		goto t
	}
	Fn2144(m, X)
	a = m.M
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+164))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if Z == 0 {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bF {
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG
	if bG != 0 {
		goto u
	}
	Fn2144(m, Z)
	a = m.M
u:
	if Y == 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto v
	}
	Fn2144(m, Y)
	a = m.M
v:
	da = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if da < 1 {
		goto af
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+172))
	Fn12725(m, db)
	a = m.M
af:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if aa == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK
	if bK != 0 {
		goto w
	}
	Fn2144(m, aa)
	a = m.M
w:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ab == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		goto x
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM
	if bM != 0 {
		goto x
	}
	Fn2144(m, ab)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	cb = w
	goto X
J:
	bm = 1
	if bk&bm != 0 {
		goto ag
	}
	g = 19583416
	h = bm
	i = 1
	goto a
y:
	if A == 0 {
		goto K
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l0 + 228
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a2
	Fn8790(m, b+312, b+280, cA)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cR != 1 {
		goto ah
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+344))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+340))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+336))
	u = b + 280
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I == 0 {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto z
	}
	Fn2144(m, I)
	a = m.M
z:
	J = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if J == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto A
	}
	Fn2144(m, J)
	a = m.M
A:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if cV == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+28))
	L = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if L == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto B
	}
	Fn2144(m, L)
	a = m.M
B:
	if K == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto f
	}
	Fn2144(m, K)
	a = m.M
f:
	g = cS
	h = cT
	i = cU
	goto a
ai:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cQ = m.G0
	j = cQ - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 367
	cc = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cc)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cc)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(B))) = aS + 1
	goto y
am:
	cO = m.G0
	k = cO - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19759420
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cN = m.G0
	at = cN - 16
	m.G0 = at
	if am != -1 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, at+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aA = cg
	goto Q
S:
	ck = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(ck)
	goto i
R:
	Fn10203(m, y+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if aq != 0 {
		goto ao
	}
	aK = -1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if aq != 0 {
		goto aq
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if aL == 0 {
		goto am
	}
	aM = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto L
	}
	if q == 20198636 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	Fn8895(m, b+16, aM)
	a = m.M
	f = b + 240
	co = m.G0
	c = co - 80
	m.G0 = c
	Fn9706(m, c+8, q)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ds = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ds != 1 {
		goto ar
	}
	dt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = az
	ar = 1
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	m.G0 = c + 80
	cs = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cs == 0 {
		goto as
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ct == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+272))
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if as == 0 {
		goto at
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP == 0 {
		goto au
	}
	m.T0[aP].(func(*base.Module, int32))(m, as)
	a = m.M
au:
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cu != 0 {
		Fn12726(m, as)
		a = m.M
	}
d:
	cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+87)))
	if cy&17 == 0 {
		goto av
	}
	Fn8830(m, b+312, b+12, b+16)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cz == 0 {
		goto aw
	}
	goto I
ao:
	aK = aq
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 312
	a0 = 16
	cK = Fn8815(m, b+a0, 19766309, a0)
	a = m.M
	if cK != 0 {
		goto aj
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cL
	dA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dA
	H = Fn12723(m, 12)
	a = m.M
	if H == 0 {
		goto ai
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cM
	dB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(H))) = dB
	x = 19765380
	ak = H
	ay = 1
	goto H
L:
	aW = b + 16
	Fn8895(m, aW, aM)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aX = 8
	Fn8828(m, b+312, cG+aX, b+aX, aW)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cH != 0 {
		goto I
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn8697(m, b+312, b+160)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if dz != 1 {
		w = t
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+344))
	F = *(*int32)(unsafe.Add(a, uint32(b)+340))
	G = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[80]))
	if cI < cJ {
		goto ax
	}
	Fn8601(m, t)
	a = m.M
	g = E
	h = F
	i = G
	goto a
ay:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if !(4294967295 < uint64(az)) {
		*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(az)
		ar = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	cp = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if cp != 0 {
		goto az
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq
	dw = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dw
	z = Fn12722(m, 12)
	a = m.M
	if z == 0 {
		goto ay
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cr
	dx = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(z))) = dx
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aN)
	ar = aO
	goto M
aw:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bj = cD
	bk = cF
	bl = cE
	goto J
av:
	aT = b + 312
	Fn8725(m, aT, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(aT)
	Fn8591(m, b+352, 17051054, b+240)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	switch cB + 1 {
	case 0:
		goto aA
	case 1:
		goto g
	default:
	}
	Fn12726(m, C)
	a = m.M
g:
	D = Fn12723(m, 12)
	a = m.M
	if D == 0 {
		goto ak
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cC
	dy = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(D))) = dy
	g = 19577000
	h = D
	i = 1
	goto a
as:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	A = *(*int32)(unsafe.Add(a, uint32(b)+180))
	B = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if B == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if aS < 1073741824 {
		goto al
	}
	goto y
at:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[80]))
	if !(cv < cw) {
		Fn8601(m, r)
		a = m.M
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
	goto d
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
	goto g
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		g = E
		h = F
		i = G
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		g = E
		h = F
		i = G
		goto a
	}
	Fn2144(m, t)
	a = m.M
	g = E
	h = F
	i = G
	goto a
an:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	v = b + 280
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto C
	}
	Fn2144(m, N)
	a = m.M
C:
	O = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if O == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		goto D
	}
	Fn2144(m, O)
	a = m.M
D:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if cZ == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if Q == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto E
	}
	Fn2144(m, Q)
	a = m.M
E:
	if P == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto h
	}
	Fn2144(m, P)
	a = m.M
h:
	bj = cW
	bk = cY
	bl = cX
	goto J
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bj
	bo = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bp = 8
	Fn8828(m, b+312, c0+bp, b+bp, b+16)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c1 == 1 {
		c2 = *(*int32)(unsafe.Add(a, uint32(b)+344))
		c3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
		c4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
		n = c2
		o = c3
		p = c4
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn8697(m, b+312, b+160)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if dC != 1 {
		goto aB
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+344))
	S = *(*int32)(unsafe.Add(a, uint32(b)+340))
	T = *(*int32)(unsafe.Add(a, uint32(b)+336))
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c5 < c6 {
		goto aC
	}
	Fn8601(m, l)
	a = m.M
	n = R
	o = S
	p = T
	goto b
aB:
	U = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	if U == 0 {
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto F
	}
	Fn2144(m, U)
	a = m.M
F:
	if V == 0 {
		w = l
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		w = l
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		w = l
		goto c
	}
	Fn2144(m, V)
	a = m.M
	w = l
	goto c
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		n = R
		o = S
		p = T
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		n = R
		o = S
		p = T
		goto b
	}
	Fn2144(m, l)
	a = m.M
	n = R
	o = S
	p = T
	goto b
W:
	dn = *(*int32)(unsafe.Add(a, uint32(x+4)))
	do = *(*int32)(unsafe.Add(a, uint32(x+12)))
	Fn8567(m, ak, dn, do)
	a = m.M
	goto e
V:
	dm = m.G0
	s = dm - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(s))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(s)
	Fn8594(m, 16780778, s+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bU, b, B, ai, bV, p, aj, bW, bX, bY, av, aw, r, bZ, ax, ay int32
	var b0, az, b1, aA, aB, b2, aC, aD, aE, b3, C, aF, aG, aH, G, H int32
	var I, s, aI, ak, b4, D, J, K, b5, aJ, aK, aL, b6, b7, aM, L int32
	var b8, b9, ca, cb, t, aN, aO, cc, cd, ce, cf, N, aP, cg, aQ, d int32
	var ch, u, O, aR, P, i, ci, cj, aS, aT, ck, aU, cl, al, cm, l int32
	var cn, aV, co, cp, g, aW, aX, cq, aY, cr, aZ, cs, a0, ct, a1, cu int32
	var cv, a2, am, a3, a4, Q, a5, a6, cw, cx, a7, R, cy, cz, cA, cB int32
	var v, a8, a9, cC, cD, cE, cF, S, ba, cG, bb, e, cH, cI, j, w int32
	var T, bc, U, cJ, x, an, bd, cK, E, cL, be, bf, k, V, bg, bh int32
	var W, o, cM, cN, bi, X, cO, cP, cQ, cR, y, bj, bk, cS, cT, cU int32
	var cV, Y, bl, cW, bm, f, cX, z, Z, bn, aa, ab, bo, F, ao, bp int32
	var n, bq, cY, c, br, ac, cZ, c0, c1, c2, ad, c3, bs, bt, bu, bv int32
	var h, c4, c5, bw, A, bx, ae, by, bz, bA, bB, bC, ap, aq, bD, af int32
	var c6, c7, bE, bF, bG, bH, c8, ag, c9, q, ar, bI, da, bJ, as, bK int32
	var db, dc, dd, de, df, at, bL, bM, bN, ah, bO, au, dg, bP, bQ, bR int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, bS, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bT, dY, dZ, d0 int64
	var d1 int64
	_ = b2
	bU = m.G0
	b = bU - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ai = b + 144
	bV = m.G0
	p = bV - 16
	m.G0 = p
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aj == 20193232 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aj+84)))
	if bW&536870912 != 0 {
		goto d
	}
	bX = Fn2627(m, aj, 20193232)
	a = m.M
	if bX != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	I = -1
k:
	m.G0 = p + 16
	if I < 0 {
		goto z
	}
	if I != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+12)
	s = l0 + 8
	aI = 16780778
	ak = b + 144
	b4 = m.G0
	D = b4 - 16
	m.G0 = D
	if ak&1 == 0 {
		goto B
	}
	J = Fn12722(m, 8)
	a = m.M
	if J == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = int32(uint32(ak) >> 1)
	aJ = 19578040
	aK = J
D:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aL)
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 272
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
c:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	bP = 1
	goto l
e:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dg == 0 {
		goto c
	}
	Fn12726(m, au)
	a = m.M
	goto c
E:
	ah = Fn12723(m, 8)
	a = m.M
	if ah == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19761020
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bO)
	goto c
G:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	if cj&16 != 0 {
		goto E
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if ck&32 != 0 {
		al = aS
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT+52)))
	if aU == 0 {
		al = aS
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	al = base.B2i32(cl != 0)
m:
	if al != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 19759549
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 19759534
	cm = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 271
	if cm != 2 {
		goto I
	}
	a2 = 20539712
J:
	am = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
L:
	Q = Fn12723(m, 8)
	a = m.M
	if Q == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(a5)
	goto c
z:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = b7 + 88
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6
	if L == 0 {
		goto N
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b9 = *(*int32)(unsafe.Add(a, _consts[90]))
	if b9 == 2 {
		goto O
	}
	ca = 0
	cb = m.G0
	t = cb - 16
	m.G0 = t
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ca
	aO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 271
	cc = *(*int32)(unsafe.Add(a, _consts[90]))
	if cc != 2 {
		goto P
	}
	Fn4273(m, aO)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aN
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if ce == cd {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = t + 16
O:
	cf = *(*int32)(unsafe.Add(a, _consts[91]))
	if b8 == cf {
		goto G
	}
	N = b + 24
	aP = 0
	cg = m.G0
	aQ = 48
	d = cg - aQ
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aP)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ch)
	Fn11411(m, d+36, d+47)
	a = m.M
	di = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = dl
	m.G0 = d + aQ
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = b + 24
	dm = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	goto b
d:
	bY = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bY != 20225472 {
		goto R
	}
	av = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if av != -1 {
		aE = av
		goto o
	}
R:
	aw = Fn2165(m, B)
	a = m.M
	if aw != -1 {
		aE = aw
		goto o
	}
	r = Fn4125(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	if bZ == ax {
		goto S
	}
	Fn4105(m, r)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	I = -1
	goto k
o:
	b3 = Fn1781(m, l1, B, aE, p+12)
	a = m.M
	if b3 != -3 {
		goto T
	}
	G = 0
	H = -1
g:
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	I = H
	goto k
S:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ay != 20193232 {
		goto U
	}
	aA = 17036955
	aB = ax
V:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	b2 = Fn4103(m, aB, aA, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
	goto f
U:
	b0 = Fn2627(m, ay, 20193232)
	a = m.M
	if b0 != 0 {
		goto W
	}
	az = 17036996
X:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = az
	aB = b1
	goto V
W:
	az = 17036955
	goto X
T:
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if C == 0 {
		aF = 0
		G = aF
		H = aF
		goto g
	}
	aG = 1
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		G = C
		H = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
	G = C
	H = aG
	goto g
Y:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8591(m, D+4, aI, ak)
	a = m.M
	K = Fn12722(m, 12)
	a = m.M
	if K == 0 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b5
	dh = *(*int64)(unsafe.Add(a, uint32(D)+4))
	*(*int64)(unsafe.Add(a, uint32(K))) = dh
	aJ = 19578056
	aK = K
	goto D
N:
	u = b + 24
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto Z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, t+4)
	a = m.M
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(O))) = 19765396
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aR)
	goto Q
aa:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if 1073741823 < uint32(k) {
		goto p
	}
	V = k << 2
	if 2147483645 <= uint32(V) {
		goto p
	}
	if V != 0 {
		goto ab
	}
	bh = 0
	W = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	o = Fn571(m, i)
	a = m.M
	if o != 0 {
		goto ad
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = cN + 88
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cM
	if X == 0 {
		goto ae
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cP = *(*int32)(unsafe.Add(a, _consts[90]))
	if cP == 2 {
		goto af
	}
	cQ = 0
	cR = m.G0
	y = cR - 16
	m.G0 = y
	bj = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cQ
	bk = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 271
	cS = *(*int32)(unsafe.Add(a, _consts[90]))
	if cS != 2 {
		goto ag
	}
	Fn4273(m, bk)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bj
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cU == cT {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = y + 16
af:
	cV = *(*int32)(unsafe.Add(a, _consts[91]))
	if cO == cV {
		goto ah
	}
	Y = b + 232
	bl = 0
	cW = m.G0
	bm = 48
	f = cW - bm
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bl)
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cX)
	Fn11411(m, f+36, f+47)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(Y))) = dH
	m.G0 = f + bm
ai:
	aa = b + 232
	dI = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	au = W
	goto e
r:
	U = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cJ == U {
		k = U
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+216))
	an = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if an == 0 {
		goto aj
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if bd == 0 {
		goto ak
	}
	m.T0[bd].(func(*base.Module, int32))(m, an)
	a = m.M
ak:
	cK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cK == 0 {
		k = U
		goto a
	}
	Fn12726(m, an)
	a = m.M
	k = U
	goto a
al:
	w = b + 192
	T = Fn12722(m, 8)
	a = m.M
	if T != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	cI = m.G0
	j = cI - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 96
	bS = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bS)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bS)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19759576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a6 = Fn501(m, i)
	a = m.M
	if -1 < a6 {
		k = a6
		goto a
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = cx + 88
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cw
	if R == 0 {
		goto al
	}
	cy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cz = *(*int32)(unsafe.Add(a, _consts[90]))
	if cz == 2 {
		goto ao
	}
	cA = 0
	cB = m.G0
	v = cB - 16
	m.G0 = v
	a8 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cA
	a9 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 271
	cC = *(*int32)(unsafe.Add(a, _consts[90]))
	if cC != 2 {
		goto ap
	}
	Fn4273(m, a9)
	a = m.M
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = a8
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cE == cD {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = v + 16
ao:
	cF = *(*int32)(unsafe.Add(a, _consts[91]))
	if cy == cF {
		goto aa
	}
	S = b + 192
	ba = 0
	cG = m.G0
	bb = 48
	e = cG - bb
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ba)
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cH)
	Fn11411(m, e+36, e+47)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(S))) = dz
	m.G0 = e + bb
	goto r
I:
	l = b + 144
	cn = 20539708
	aV = b + 96
	co = 0
	cp = m.G0
	g = cp - 64
	m.G0 = g
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = co
	aX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aW
	dq = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dq
	cq = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cq
	aY = 20539712
	cr = *(*int32)(unsafe.Add(a, _consts[98]))
	if cr != 2 {
		goto aq
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aY
	Fn4273(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[80])) = aW
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cs == aZ {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = g + 64
	cu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cu != 0 {
		goto an
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a2 = cv
	goto J
aq:
	Fn9145(m, g+24, cn, g)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if dr == 1 {
		ds = *(*int64)(unsafe.Add(a, uint32(g)+56))
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(g)+48))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = dv
		*(*int32)(unsafe.Add(a, uint32(l))) = 1
		goto h
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	ct = *(*int32)(unsafe.Add(a, _consts[99]))
	if ct != 0 {
		goto ar
	}
	a1 = a0
as:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a1
	goto h
ar:
	a1 = aY
	goto as
ap:
	Fn11406(m, v+4)
	a = m.M
	goto s
am:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(T))) = 19765396
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+28)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bc)
	goto r
aj:
	E = 0
	cL = *(*int32)(unsafe.Add(a, _consts[80]))
	if !(E < cL) {
		Fn8601(m, x)
		a = m.M
		k = E
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		k = E
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		k = E
		goto a
	}
	Fn2144(m, x)
	a = m.M
	k = E
	goto a
p:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8571(m, 4, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bg = Fn12723(m, V)
	a = m.M
	if bg == 0 {
		goto at
	}
	bh = k
	W = bg
	goto ac
ah:
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ab = b + 64
	bo = 0
	F = bo
	ao = bo
	bp = W
au:
	n = b + 56
	bq = 0
	cY = m.G0
	c = cY - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	br = Fn597(m, o, c+8)
	a = m.M
	if br < bq {
		goto av
	}
	if br != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
t:
	m.G0 = c + 96
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == 2 {
		goto ax
	}
	if bs&1 == 0 {
		goto ay
	}
	dU = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dX
i:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto u
	}
	Fn2144(m, o)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		au = ap
		goto e
	}
	aq = ap
	bD = F
az:
	af = *(*int32)(unsafe.Add(a, uint32(aq)))
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c6 < c7 {
		goto aA
	}
	Fn8601(m, af)
	a = m.M
j:
	bG = bD + -1
	if bG != 0 {
		aq = aq + 4
		bD = bG
		goto az
	}
	au = ap
	goto e
ae:
	z = b + 232
	Z = Fn12722(m, 8)
	a = m.M
	if Z != 0 {
		goto aB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn11406(m, y+4)
	a = m.M
	goto q
aB:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Z))) = 19765396
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bn)
	goto ai
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ad = c + 56
	dM = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = dT
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = c3
	goto t
aC:
	Fn8566(m, c+56)
	a = m.M
	goto v
aD:
	Fn8565(m, c+56, ac)
	a = m.M
	goto v
aw:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto t
av:
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto aC
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if c0 == 2 {
		goto aE
	}
	Fn8564(m, c+95)
	a = m.M
aE:
	c1 = *(*int32)(unsafe.Add(a, _consts[91]))
	if cZ != c1 {
		goto aD
	}
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bH + 1
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F != c8 {
		at = bp
		goto w
	}
	ag = b + 96
	c9 = m.G0
	q = c9 - 16
	m.G0 = q
	ar = 4
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	da = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bJ = bI << 1
	if uint32(ar) < uint32(bJ) {
		goto aH
	}
	as = ar
aI:
	bK = 4
	Fn8635(m, q+ar, bI, da, as, bK, bK)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if db != 1 {
		goto aJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dc, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+87)))
	if c5&16 != 0 {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < bw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bw + 1
aK:
	A = b + 152
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
aL:
	ae = Fn12722(m, 8)
	a = m.M
	if ae != 0 {
		goto aM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto x
	}
	Fn2144(m, o)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	bT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bT
	bP = 0
	goto l
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(by)
	goto aN
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bF
	if bF != 0 {
		goto j
	}
	Fn2144(m, af)
	a = m.M
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(at+ao))) = h
	bL = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto y
	}
	Fn2144(m, h)
	a = m.M
y:
	F = bL
	ao = ao + 4
	bp = at
	goto au
aO:
	df = *(*int32)(unsafe.Add(a, uint32(b)+100))
	at = df
	goto w
aH:
	as = bJ
	goto aI
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = as
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = de
	m.G0 = q + 16
	goto aO
F:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dJ, b, bg, bw, d, R, cf, cg, bU, ch, S, dK, bh, dL, dM, ci int32
	var cj, ck, W, cl, bx, cm, T, dN, dO, dP, bV, cn, co, cp, cq, X int32
	var i, dQ, dR, bi, cr, bW, bX, cs, ct, cu, cv, bY, bZ, cw, cx, cy int32
	var cz, z, e, cA, cB, by, cC, cD, cE, cF, b0, cG, b1, b2, cH, cI int32
	var dS, bz, cJ, b3, cK, cL, cM, dT, cN, cO, b4, cP, c, cQ, b5, b6 int32
	var cR, b7, cS, cT, cU, cV, cW, j, b8, dU, cX, A, cY, B, f, cZ int32
	var c0, bA, c1, c2, c3, b9, bj, c4, ca, cb, c5, c6, dV, bk, c7, dW int32
	var c8, C, c9, dX, dY, dZ, d0, d1, d2, d3, da, db, dc, bl, d4, D int32
	var d5 int32
	var d6, d7, dd, d8, d9, ea, eb, de, cc, ec, df, dg, bB, cd, dh, di int64
	var ed, ee, ef, eg, bC, bD, bm, bn, Y, Z, aa, ab, ac, ad, ae, bo int64
	var bp, E, eh, ei, ej, k, af, ag, ah, ai, aj, ak, al, ek, el, l int64
	var F, em, dj, en, n, am, an, ao, ap, aq, ar, as, dk, eo, o, G int64
	var dl, dm, ep, p, at, au, av, aw, ax, ay, az, eq, q, H, dn, U int64
	var bq, bE, bF, bG, bH, bI, bJ, bK, I, r, aA, aB, aC, aD, aE, aF int64
	var aG, g, J, er, do, es, dp, dq, et, eu, dr, ds, dt, du, dv, dw int64
	var dx, ev, ew, ex, ey, dy, ce, dz, dA, ez, eA, eB, eC, bL, bM, br int64
	var bs, aH, aI, aJ, aK, aL, aM, aN, bt, bu, K, eD, eE, eF, s, aO int64
	var aP, aQ, aR, aS, aT, aU, eG, eH, t, L, eI, dB, eJ, u, aV, aW int64
	var aX, aY, aZ, a0, a1, dC, eK, v, N, dD, dE, eL, w, a2, a3, a4 int64
	var a5, a6, a7, a8, eM, x, O, dF, V, bv, bN, bO, bP, bQ, bR, bS int64
	var bT, P, y, a9, ba, bb, bc, bd, be, bf, h, Q, eN, dG, eO, dH int64
	var dI, eP, eQ int64
	_ = dL
	dJ = m.G0
	b = dJ - 32
	m.G0 = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = bg + 1
	if bw == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = d + 1
	cf = int32(uint32(R) >> 3)
	cg = cf * 7
	if uint32(d) < 8 {
		goto j
	}
	bU = cg
k:
	if uint32(bw) <= uint32(int32(uint32(bU)>>1)) {
		goto l
	}
	ch = bU + 1
	if uint32(ch) < uint32(bw) {
		goto m
	}
	S = ch
n:
	dK = m.G0
	bh = dK - 16
	m.G0 = bh
	if S != 0 {
		goto o
	}
	dL = 0
	d6 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b))) = d7
p:
	m.G0 = bh + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bl = X
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != 0 {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = dR
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dQ - bg
	b4 = -1
	if d == 0 {
		bl = b4
		goto a
	}
	cP = (d*12 + 19) & -8
	if d+cP == -9 {
		bl = b4
		goto a
	}
	Fn12726(m, cO-cP)
	a = m.M
	bl = b4
a:
	m.G0 = b + 32
	return bl
i:
	d4 = m.G0
	D = d4 - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(d5)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if R != 0 {
		goto s
	}
	dc = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dc - bg
	bl = -1
	goto a
j:
	bU = d
	goto k
m:
	S = bw
	goto n
o:
	if uint32(S) < 15 {
		goto u
	}
	if 536870911 < uint32(S) {
		goto v
	}
	dM = base.I32_div_u_s(S<<3, int32(7))
	W = int32(1) << (uint(32-base.I32_clz(dM+-1)) % 32)
w:
	dd = base.I64_extend_i32_u(int32(12)) * base.I64_extend_i32_u(W)
	if base.I32_wrap_i64(int64(uint64(dd)>>32)) != 0 {
		goto b
	}
	cl = base.I32_wrap_i64(dd)
	if 4294967288 < uint32(cl) {
		goto b
	}
	bx = W + 8
	cm = (cl + 7) & -8
	T = bx + cm
	if uint32(T) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(T) {
		goto b
	}
	if T != 0 {
		goto x
	}
	cn = 8
y:
	co = cn + cm
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, co, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cp = W + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	if uint32(W) < 9 {
		goto A
	}
	cq = int32(uint32(W)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ci = 4
	cj = 8
	if uint32(S) < uint32(ci) {
		goto C
	}
	ck = S&cj + cj
D:
	W = ck
	goto w
C:
	ck = ci
	goto D
x:
	if 7 < uint32(T) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dN = Fn12730(m, bh+12, 8, T)
	a = m.M
	if dN != 0 {
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bV = dO
G:
	if bV != 0 {
		cn = bV
		goto y
	}
F:
	Fn8571(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dP = Fn12722(m, T)
	a = m.M
	bV = dP
	goto G
A:
	cq = cp
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int64)(unsafe.Add(a, uint32(bi)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cr = bg
	bW = 0
	bX = bi
	cc = (d8 ^ -1) & -9187201950435737472
H:
	if cc != 0 {
		bZ = bW
		cw = bX
		bB = cc
		goto I
	}
	cs = bW
	ct = bX
J:
	cu = 8
	cv = cs + cu
	bY = ct + cu
	ec = *(*int64)(unsafe.Add(a, uint32(bY)))
	df = -9187201950435737472
	dg = ec & df
	if dg == df {
		cs = cv
		ct = bY
		goto J
	}
	bZ = cv
	cw = bY
	bB = dg ^ -9187201950435737472
I:
	cx = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3) + bZ
	cy = 12
	cz = *(*int32)(unsafe.Add(a, uint32(bi+(0-cx)*cy+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	z = *(*int32)(unsafe.Add(a, uint32(cz+cy)))
	e = *(*int32)(unsafe.Add(a, uint32(cz+16)))
	cd = (de + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto K
	}
	if 1 < uint32(e) {
		goto L
	}
	dh = 0
	if e != 1 {
		bC = dh
		bD = dh
		goto c
	}
	di = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = di
	bD = di
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	bn = bm ^ bC
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bp = bo ^ bD
	E = (bn<<(uint(Y)%64) | bn&Z<<(uint(aa)%64) | (bn&ab<<(uint(ac)%64) | bn&ad<<(uint(ae)%64)) | (int64(uint64(bm)>>(uint(ae)%64))&ad | int64(uint64(bm)>>(uint(ac)%64))&ab | (int64(uint64(bm)>>(uint(aa)%64))&Z | int64(uint64(bm)>>(uint(Y)%64))))) * (bp ^ -1)
	eh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(E<<(uint(Y)%64)|E&Z<<(uint(aa)%64)|(E&ab<<(uint(ac)%64)|E&ad<<(uint(ae)%64))|(int64(uint64(E)>>(uint(ae)%64))&ad|int64(uint64(E)>>(uint(ac)%64))&ab|(int64(uint64(E)>>(uint(aa)%64))&Z|int64(uint64(E)>>(uint(Y)%64))))^(eh+cd)^(bp<<(uint(Y)%64)|bp&Z<<(uint(aa)%64)|(bp&ab<<(uint(ac)%64)|bp&ad<<(uint(ae)%64))|(int64(uint64(bo)>>(uint(ae)%64))&ad|int64(uint64(bo)>>(uint(ac)%64))&ab|(int64(uint64(bo)>>(uint(aa)%64))&Z|int64(uint64(bo)>>(uint(Y)%64)))))*bn, int64(23))
e:
	bq = U ^ 255
	bE = 56
	bF = 65280
	bG = 40
	bH = 16711680
	bI = 24
	bJ = 4278190080
	bK = 8
	I = (bq<<(uint(bE)%64) | bq&bF<<(uint(bG)%64) | (bq&bH<<(uint(bI)%64) | bq&bJ<<(uint(bK)%64)) | (int64(uint64(U)>>(uint(bK)%64))&bJ | int64(uint64(U)>>(uint(bI)%64))&bH | (int64(uint64(U)>>(uint(bG)%64))&bF | int64(uint64(U)>>(uint(bE)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bE)%64) | I&bF<<(uint(bG)%64) | (I&bH<<(uint(bI)%64) | I&bJ<<(uint(bK)%64)) | (int64(uint64(I)>>(uint(bK)%64))&bJ | int64(uint64(I)>>(uint(bI)%64))&bH | (int64(uint64(I)>>(uint(bG)%64))&bF | int64(uint64(I)>>(uint(bE)%64)))) ^ bq*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (g<<(uint(aA)%64) | g&aB<<(uint(aC)%64) | (g&aD<<(uint(aE)%64) | g&aF<<(uint(aG)%64)) | (int64(uint64(g)>>(uint(aG)%64))&aF | int64(uint64(g)>>(uint(aE)%64))&aD | (int64(uint64(g)>>(uint(aC)%64))&aB | int64(uint64(g)>>(uint(aA)%64))))) * (r ^ -1)
	cF = base.I32_wrap_i64(base.I64_rotl((r<<(uint(aA)%64)|r&aB<<(uint(aC)%64)|(r&aD<<(uint(aE)%64)|r&aF<<(uint(aG)%64))|(int64(uint64(r)>>(uint(aG)%64))&aF|int64(uint64(r)>>(uint(aE)%64))&aD|(int64(uint64(r)>>(uint(aC)%64))&aB|int64(uint64(r)>>(uint(aA)%64)))))*g^(J<<(uint(aA)%64)|J&aB<<(uint(aC)%64)|(J&aD<<(uint(aE)%64)|J&aF<<(uint(aG)%64))|(int64(uint64(J)>>(uint(aG)%64))&aF|int64(uint64(J)>>(uint(aE)%64))&aD|(int64(uint64(J)>>(uint(aC)%64))&aB|int64(uint64(J)>>(uint(aA)%64))))), g))
	b0 = X & cF
	er = *(*int64)(unsafe.Add(a, uint32(i+b0)))
	do = er & -9187201950435737472
	if do != 0 {
		dq = do
		cH = b0
		goto M
	}
	cG = b0
	b1 = 8
N:
	b2 = (cG + b1) & X
	es = *(*int64)(unsafe.Add(a, uint32(i+b2)))
	dp = es & -9187201950435737472
	if dp == 0 {
		cG = b2
		b1 = b1 + 8
		goto N
	}
	dq = dp
	cH = b2
M:
	cI = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dq)))>>3) + cH) & X
	dS = int32(*(*int8)(unsafe.Add(a, uint32(i+cI))))
	if dS < 0 {
		bz = cI
		goto O
	}
	et = *(*int64)(unsafe.Add(a, uint32(i)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(et&-9187201950435737472))) >> 3)
O:
	cJ = int32(uint32(cF) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bz))) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(i+(bz+-8)&X+8))) = uint8(cJ)
	b3 = -1
	cK = 12
	cL = i + (bz^b3)*cK
	cM = bi + (cx^b3)*cK
	dT = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = dT
	eu = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = eu
	cN = cr + b3
	if cN != 0 {
		cr = cN
		bW = bZ
		bX = cw
		cc = (bB + -1) & bB
		goto H
	}
	cO = bi
	goto r
K:
	if 16 < uint32(e) {
		goto P
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)))
	ej = *(*int64)(unsafe.Add(a, uint32(z)))
	k = ei ^ ej
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	ek = *(*int64)(unsafe.Add(a, uint32(b)+8))
	el = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = ek ^ el
	F = (k<<(uint(af)%64) | k&ag<<(uint(ah)%64) | (k&ai<<(uint(aj)%64) | k&ak<<(uint(al)%64)) | (int64(uint64(k)>>(uint(al)%64))&ak | int64(uint64(k)>>(uint(aj)%64))&ai | (int64(uint64(k)>>(uint(ah)%64))&ag | int64(uint64(k)>>(uint(af)%64))))) * (l ^ -1)
	em = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = base.I64_rotl(F<<(uint(af)%64)|F&ag<<(uint(ah)%64)|(F&ai<<(uint(aj)%64)|F&ak<<(uint(al)%64))|(int64(uint64(F)>>(uint(al)%64))&ak|int64(uint64(F)>>(uint(aj)%64))&ai|(int64(uint64(F)>>(uint(ah)%64))&ag|int64(uint64(F)>>(uint(af)%64))))^(em+cd)^(l<<(uint(af)%64)|l&ag<<(uint(ah)%64)|(l&ai<<(uint(aj)%64)|l&ak<<(uint(al)%64))|(int64(uint64(l)>>(uint(al)%64))&ak|int64(uint64(l)>>(uint(aj)%64))&ai|(int64(uint64(l)>>(uint(ah)%64))&ag|int64(uint64(l)>>(uint(af)%64)))))*k, int64(23))
	goto e
L:
	cA = z + e
	if !(3 < uint32(e)) {
		ed = int64(*(*uint8)(unsafe.Add(a, uint32(cA+-1))))
		ee = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bC = ee
		bD = ed
		goto c
	}
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(cA+-4))))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bC = eg
	bD = ef
	goto c
P:
	dj = *(*int64)(unsafe.Add(a, uint32(b)))
	cB = z + e + -16
	en = *(*int64)(unsafe.Add(a, uint32(cB)))
	n = dj ^ en
	am = 56
	an = 65280
	ao = 40
	ap = 16711680
	aq = 24
	ar = 4278190080
	as = 8
	dk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	o = dk ^ eo
	G = (n<<(uint(am)%64) | n&an<<(uint(ao)%64) | (n&ap<<(uint(aq)%64) | n&ar<<(uint(as)%64)) | (int64(uint64(n)>>(uint(as)%64))&ar | int64(uint64(n)>>(uint(aq)%64))&ap | (int64(uint64(n)>>(uint(ao)%64))&an | int64(uint64(n)>>(uint(am)%64))))) * (o ^ -1)
	dl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	by = z
	cC = e
	dm = base.I64_rotl(G<<(uint(am)%64)|G&an<<(uint(ao)%64)|(G&ap<<(uint(aq)%64)|G&ar<<(uint(as)%64))|(int64(uint64(G)>>(uint(as)%64))&ar|int64(uint64(G)>>(uint(aq)%64))&ap|(int64(uint64(G)>>(uint(ao)%64))&an|int64(uint64(G)>>(uint(am)%64))))^(dl+cd)^(o<<(uint(am)%64)|o&an<<(uint(ao)%64)|(o&ap<<(uint(aq)%64)|o&ar<<(uint(as)%64))|(int64(uint64(o)>>(uint(as)%64))&ar|int64(uint64(o)>>(uint(aq)%64))&ap|(int64(uint64(o)>>(uint(ao)%64))&an|int64(uint64(o)>>(uint(am)%64)))))*n, int64(23))
Q:
	ep = *(*int64)(unsafe.Add(a, uint32(by)))
	p = dj ^ ep
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	eq = *(*int64)(unsafe.Add(a, uint32(by)+8))
	q = dk ^ eq
	H = (p<<(uint(at)%64) | p&au<<(uint(av)%64) | (p&aw<<(uint(ax)%64) | p&ay<<(uint(az)%64)) | (int64(uint64(p)>>(uint(az)%64))&ay | int64(uint64(p)>>(uint(ax)%64))&aw | (int64(uint64(p)>>(uint(av)%64))&au | int64(uint64(p)>>(uint(at)%64))))) * (q ^ -1)
	dn = base.I64_rotl(H<<(uint(at)%64)|H&au<<(uint(av)%64)|(H&aw<<(uint(ax)%64)|H&ay<<(uint(az)%64))|(int64(uint64(H)>>(uint(az)%64))&ay|int64(uint64(H)>>(uint(ax)%64))&aw|(int64(uint64(H)>>(uint(av)%64))&au|int64(uint64(H)>>(uint(at)%64))))^(dm+dl)^(q<<(uint(at)%64)|q&au<<(uint(av)%64)|(q&aw<<(uint(ax)%64)|q&ay<<(uint(az)%64))|(int64(uint64(q)>>(uint(az)%64))&ay|int64(uint64(q)>>(uint(ax)%64))&aw|(int64(uint64(q)>>(uint(av)%64))&au|int64(uint64(q)>>(uint(at)%64)))))*p, int64(23))
	cD = 16
	cE = cC + -16
	if uint32(cD) < uint32(cE) {
		by = by + cD
		cC = cE
		dm = dn
		goto Q
	}
	U = dn
	goto e
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = 0
	b5 = cf + base.B2i32(R&7 != cQ)
	if b5 == 1 {
		cV = cQ
		goto R
	}
	b6 = 0
	cR = b5 & 1073741822
S:
	b7 = c + b6
	dr = *(*int64)(unsafe.Add(a, uint32(b7)))
	ds = -1
	dt = 7
	du = 72340172838076673
	dv = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b7))) = int64(uint64(dr^ds)>>(uint(dt)%64))&du + (dr | dv)
	cS = b7 + 8
	dw = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = int64(uint64(dw^ds)>>(uint(dt)%64))&du + (dw | dv)
	cT = b6 + 16
	cU = cR + -2
	if cU != 0 {
		b6 = cT
		cR = cU
		goto S
	}
	if b5&1 == 0 {
		goto T
	}
	cV = cT
R:
	cW = c + cV
	dx = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(cW))) = int64(uint64(dx^-1)>>7)&72340172838076673 + (dx | 9187201950435737471)
T:
	if uint32(R) < 8 {
		goto U
	}
	ev = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = ev
f:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
V:
	b8 = c + j
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if dU != 128 {
		goto g
	}
	cX = 12
	A = c + (j^-1)*cX
W:
	cY = *(*int32)(unsafe.Add(a, uint32(c+(0-j)*cX+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(b))) = ex
	B = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	f = *(*int32)(unsafe.Add(a, uint32(cY+16)))
	ce = (dy + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto X
	}
	if 1 < uint32(f) {
		goto Y
	}
	dz = 0
	if f != 1 {
		bL = dz
		bM = dz
		goto d
	}
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bL = dA
	bM = dA
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = br ^ bL
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = bt ^ bM
	K = (bs<<(uint(aH)%64) | bs&aI<<(uint(aJ)%64) | (bs&aK<<(uint(aL)%64) | bs&aM<<(uint(aN)%64)) | (int64(uint64(br)>>(uint(aN)%64))&aM | int64(uint64(br)>>(uint(aL)%64))&aK | (int64(uint64(br)>>(uint(aJ)%64))&aI | int64(uint64(br)>>(uint(aH)%64))))) * (bu ^ -1)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(K<<(uint(aH)%64)|K&aI<<(uint(aJ)%64)|(K&aK<<(uint(aL)%64)|K&aM<<(uint(aN)%64))|(int64(uint64(K)>>(uint(aN)%64))&aM|int64(uint64(K)>>(uint(aL)%64))&aK|(int64(uint64(K)>>(uint(aJ)%64))&aI|int64(uint64(K)>>(uint(aH)%64))))^(eD+ce)^(bu<<(uint(aH)%64)|bu&aI<<(uint(aJ)%64)|(bu&aK<<(uint(aL)%64)|bu&aM<<(uint(aN)%64))|(int64(uint64(bt)>>(uint(aN)%64))&aM|int64(uint64(bt)>>(uint(aL)%64))&aK|(int64(uint64(bt)>>(uint(aJ)%64))&aI|int64(uint64(bt)>>(uint(aH)%64)))))*bs, int64(23))
h:
	bv = V ^ 255
	bN = 56
	bO = 65280
	bP = 40
	bQ = 16711680
	bR = 24
	bS = 4278190080
	bT = 8
	P = (bv<<(uint(bN)%64) | bv&bO<<(uint(bP)%64) | (bv&bQ<<(uint(bR)%64) | bv&bS<<(uint(bT)%64)) | (int64(uint64(V)>>(uint(bT)%64))&bS | int64(uint64(V)>>(uint(bR)%64))&bQ | (int64(uint64(V)>>(uint(bP)%64))&bO | int64(uint64(V)>>(uint(bN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bN)%64) | P&bO<<(uint(bP)%64) | (P&bQ<<(uint(bR)%64) | P&bS<<(uint(bT)%64)) | (int64(uint64(P)>>(uint(bT)%64))&bS | int64(uint64(P)>>(uint(bR)%64))&bQ | (int64(uint64(P)>>(uint(bP)%64))&bO | int64(uint64(P)>>(uint(bN)%64)))) ^ bv*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a9 = 56
	ba = 65280
	bb = 40
	bc = 16711680
	bd = 24
	be = 4278190080
	bf = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (h<<(uint(a9)%64) | h&ba<<(uint(bb)%64) | (h&bc<<(uint(bd)%64) | h&be<<(uint(bf)%64)) | (int64(uint64(h)>>(uint(bf)%64))&be | int64(uint64(h)>>(uint(bd)%64))&bc | (int64(uint64(h)>>(uint(bb)%64))&ba | int64(uint64(h)>>(uint(a9)%64))))) * (y ^ -1)
	b9 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a9)%64)|y&ba<<(uint(bb)%64)|(y&bc<<(uint(bd)%64)|y&be<<(uint(bf)%64))|(int64(uint64(y)>>(uint(bf)%64))&be|int64(uint64(y)>>(uint(bd)%64))&bc|(int64(uint64(y)>>(uint(bb)%64))&ba|int64(uint64(y)>>(uint(a9)%64)))))*h^(Q<<(uint(a9)%64)|Q&ba<<(uint(bb)%64)|(Q&bc<<(uint(bd)%64)|Q&be<<(uint(bf)%64))|(int64(uint64(Q)>>(uint(bf)%64))&be|int64(uint64(Q)>>(uint(bd)%64))&bc|(int64(uint64(Q)>>(uint(bb)%64))&ba|int64(uint64(Q)>>(uint(a9)%64))))), h))
	bj = d & b9
	eN = *(*int64)(unsafe.Add(a, uint32(c+bj)))
	dG = eN & -9187201950435737472
	if dG != 0 {
		c5 = bj
		dI = dG
		goto Z
	}
	c4 = bj
	ca = 8
aa:
	cb = (c4 + ca) & d
	eO = *(*int64)(unsafe.Add(a, uint32(c+cb)))
	dH = eO & -9187201950435737472
	if dH == 0 {
		c4 = cb
		ca = ca + 8
		goto aa
	}
	c5 = cb
	dI = dH
Z:
	c6 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dI)))>>3) + c5) & d
	dV = int32(*(*int8)(unsafe.Add(a, uint32(c+c6))))
	if dV < 0 {
		bk = c6
		goto ab
	}
	eP = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eP&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(j-bj))&d) < 8 {
		goto ac
	}
	c7 = c + bk
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	c8 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(c+(bk+-8)&d+8))) = uint8(c8)
	C = c + (bk^-1)*12
	if dW != 255 {
		goto ad
	}
	c9 = 255
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c9)
	dX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dX
	eQ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(C))) = eQ
g:
	if j != d {
		j = j + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ae
	}
	db = cg
af:
	dc = db
	goto t
U:
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, R)
	goto f
ac:
	da = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(da)
	goto g
X:
	if 16 < uint32(f) {
		goto ag
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)))
	eF = *(*int64)(unsafe.Add(a, uint32(B)))
	s = eE ^ eF
	aO = 56
	aP = 65280
	aQ = 40
	aR = 16711680
	aS = 24
	aT = 4278190080
	aU = 8
	eG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eH = *(*int64)(unsafe.Add(a, uint32(B+f+-8)))
	t = eG ^ eH
	L = (s<<(uint(aO)%64) | s&aP<<(uint(aQ)%64) | (s&aR<<(uint(aS)%64) | s&aT<<(uint(aU)%64)) | (int64(uint64(s)>>(uint(aU)%64))&aT | int64(uint64(s)>>(uint(aS)%64))&aR | (int64(uint64(s)>>(uint(aQ)%64))&aP | int64(uint64(s)>>(uint(aO)%64))))) * (t ^ -1)
	eI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = base.I64_rotl(L<<(uint(aO)%64)|L&aP<<(uint(aQ)%64)|(L&aR<<(uint(aS)%64)|L&aT<<(uint(aU)%64))|(int64(uint64(L)>>(uint(aU)%64))&aT|int64(uint64(L)>>(uint(aS)%64))&aR|(int64(uint64(L)>>(uint(aQ)%64))&aP|int64(uint64(L)>>(uint(aO)%64))))^(eI+ce)^(t<<(uint(aO)%64)|t&aP<<(uint(aQ)%64)|(t&aR<<(uint(aS)%64)|t&aT<<(uint(aU)%64))|(int64(uint64(t)>>(uint(aU)%64))&aT|int64(uint64(t)>>(uint(aS)%64))&aR|(int64(uint64(t)>>(uint(aQ)%64))&aP|int64(uint64(t)>>(uint(aO)%64)))))*s, int64(23))
	goto h
Y:
	cZ = B + f
	if !(3 < uint32(f)) {
		ez = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+-1))))
		eA = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bL = eA
		bM = ez
		goto d
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(cZ+-4))))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bL = eC
	bM = eB
	goto d
ag:
	dB = *(*int64)(unsafe.Add(a, uint32(b)))
	c0 = B + f + -16
	eJ = *(*int64)(unsafe.Add(a, uint32(c0)))
	u = dB ^ eJ
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	dC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	v = dC ^ eK
	N = (u<<(uint(aV)%64) | u&aW<<(uint(aX)%64) | (u&aY<<(uint(aZ)%64) | u&a0<<(uint(a1)%64)) | (int64(uint64(u)>>(uint(a1)%64))&a0 | int64(uint64(u)>>(uint(aZ)%64))&aY | (int64(uint64(u)>>(uint(aX)%64))&aW | int64(uint64(u)>>(uint(aV)%64))))) * (v ^ -1)
	dD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = B
	c1 = f
	dE = base.I64_rotl(N<<(uint(aV)%64)|N&aW<<(uint(aX)%64)|(N&aY<<(uint(aZ)%64)|N&a0<<(uint(a1)%64))|(int64(uint64(N)>>(uint(a1)%64))&a0|int64(uint64(N)>>(uint(aZ)%64))&aY|(int64(uint64(N)>>(uint(aX)%64))&aW|int64(uint64(N)>>(uint(aV)%64))))^(dD+ce)^(v<<(uint(aV)%64)|v&aW<<(uint(aX)%64)|(v&aY<<(uint(aZ)%64)|v&a0<<(uint(a1)%64))|(int64(uint64(v)>>(uint(a1)%64))&a0|int64(uint64(v)>>(uint(aZ)%64))&aY|(int64(uint64(v)>>(uint(aX)%64))&aW|int64(uint64(v)>>(uint(aV)%64)))))*u, int64(23))
ah:
	eL = *(*int64)(unsafe.Add(a, uint32(bA)))
	w = dB ^ eL
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	eM = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	x = dC ^ eM
	O = (w<<(uint(a2)%64) | w&a3<<(uint(a4)%64) | (w&a5<<(uint(a6)%64) | w&a7<<(uint(a8)%64)) | (int64(uint64(w)>>(uint(a8)%64))&a7 | int64(uint64(w)>>(uint(a6)%64))&a5 | (int64(uint64(w)>>(uint(a4)%64))&a3 | int64(uint64(w)>>(uint(a2)%64))))) * (x ^ -1)
	dF = base.I64_rotl(O<<(uint(a2)%64)|O&a3<<(uint(a4)%64)|(O&a5<<(uint(a6)%64)|O&a7<<(uint(a8)%64))|(int64(uint64(O)>>(uint(a8)%64))&a7|int64(uint64(O)>>(uint(a6)%64))&a5|(int64(uint64(O)>>(uint(a4)%64))&a3|int64(uint64(O)>>(uint(a2)%64))))^(dE+dD)^(x<<(uint(a2)%64)|x&a3<<(uint(a4)%64)|(x&a5<<(uint(a6)%64)|x&a7<<(uint(a8)%64))|(int64(uint64(x)>>(uint(a8)%64))&a7|int64(uint64(x)>>(uint(a6)%64))&a5|(int64(uint64(x)>>(uint(a4)%64))&a3|int64(uint64(x)>>(uint(a2)%64)))))*w, int64(23))
	c2 = 16
	c3 = c1 + -16
	if uint32(c2) < uint32(c3) {
		bA = bA + c2
		c1 = c3
		dE = dF
		goto ah
	}
	V = dF
	goto h
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(A)))
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dZ
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	d0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d0
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d2
	goto W
ae:
	db = d
	goto af
}
func Fn10217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dI, b, U, bw, d, P, cf, cg, bU, ch, Q, dJ, bh, dK, dL, ci int32
	var cj, ck, V, cl, bx, cm, R, dM, dN, dO, bV, cn, co, cp, cq, W int32
	var i, dP, dQ, bi, bW, cr, bX, cs, ct, cu, cv, bY, bZ, cw, cx, cy int32
	var e, z, cz, cA, by, cB, cC, cD, cE, b0, cF, b1, b2, cG, cH, dR int32
	var bz, cI, b3, cJ, cK, cL, cM, cN, b4, cO, c, cP, b5, b6, cQ, b7 int32
	var cR, cS, cT, cU, cV, j, b8, dS, cW, cX, X, f, A, cY, cZ, bA int32
	var c0, c1, c2, b9, bj, c3, ca, cb, c4, c5, dT, bk, c6, dU, c7, Y int32
	var c8, c9, da, db, bl, dV, B, dW int32
	var dX, dY, dc, dZ, d0, d1, d2, dd, cc, d3, de, df, bB, cd, dg, dh int64
	var d4, d5, d6, d7, bC, bD, bm, bn, Z, aa, ab, ac, ad, ae, af, bo int64
	var bp, C, d8, d9, ea, k, ag, ah, ai, aj, ak, al, am, eb, ec, l int64
	var D, ed, di, ee, n, an, ao, ap, aq, ar, as, at, dj, ef, o, E int64
	var dk, dl, eg, p, au, av, aw, ax, ay, az, aA, eh, q, F, dm, S int64
	var bq, bE, bF, bG, bH, bI, bJ, bK, G, r, aB, aC, aD, aE, aF, aG int64
	var aH, g, H, ei, dn, ej, do, dp, ek, el, em, dq, dr, ds, dt, du int64
	var dv, dw, en, eo, ep, eq, dx, ce, dy, dz, er, es, et, eu, bL, bM int64
	var br, bs, aI, aJ, aK, aL, aM, aN, aO, bt, bu, I, ev, ew, ex, s int64
	var aP, aQ, aR, aS, aT, aU, aV, ey, ez, t, J, eA, dA, eB, u, aW int64
	var aX, aY, aZ, a0, a1, a2, dB, eC, v, K, dC, dD, eD, w, a3, a4 int64
	var a5, a6, a7, a8, a9, eE, x, L, dE, T, bv, bN, bO, bP, bQ, bR int64
	var bS, bT, N, y, ba, bb, bc, bd, be, bf, bg, h, O, eF, dF, eG int64
	var dG, dH, eH, eI, eJ, eK, eL, eM, eN int64
	_ = dK
	dI = m.G0
	b = dI - 32
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = U + l1
	if uint32(bw) < uint32(U) {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = d + 1
	cf = int32(uint32(P) >> 3)
	cg = cf * 7
	if uint32(d) < 8 {
		goto j
	}
	bU = cg
k:
	if uint32(bw) <= uint32(int32(uint32(bU)>>1)) {
		goto l
	}
	ch = bU + 1
	if uint32(ch) < uint32(bw) {
		goto m
	}
	Q = ch
n:
	dJ = m.G0
	bh = dJ - 16
	m.G0 = bh
	if Q != 0 {
		goto o
	}
	dK = 0
	dX = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
p:
	m.G0 = bh + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bl = W
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = dQ
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dP - U
	b4 = -1
	if d == 0 {
		bl = b4
		goto a
	}
	cO = (d<<4 + 23) & -16
	if d+cO == -9 {
		bl = b4
		goto a
	}
	Fn12726(m, cN-cO)
	a = m.M
	bl = b4
a:
	m.G0 = b + 32
	return bl
i:
	dV = m.G0
	B = dV - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19643026
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dW)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn11145(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if P != 0 {
		goto s
	}
	db = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db - U
	bl = -1
	goto a
j:
	bU = d
	goto k
m:
	Q = bw
	goto n
o:
	if uint32(Q) < 15 {
		goto u
	}
	if 536870911 < uint32(Q) {
		goto v
	}
	dL = base.I32_div_u_s(Q<<3, int32(7))
	V = int32(1) << (uint(32-base.I32_clz(dL+-1)) % 32)
w:
	dc = base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(V)
	if base.I32_wrap_i64(int64(uint64(dc)>>32)) != 0 {
		goto b
	}
	cl = base.I32_wrap_i64(dc)
	if 4294967288 < uint32(cl) {
		goto b
	}
	bx = V + 8
	cm = (cl + 7) & -8
	R = bx + cm
	if uint32(R) < uint32(bx) {
		goto b
	}
	if 2147483640 < uint32(R) {
		goto b
	}
	if R != 0 {
		goto x
	}
	cn = 8
y:
	co = cn + cm
	if bx == 0 {
		goto z
	}
	base.MemoryFill(m, co, int32(255), bx)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cp = V + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	if uint32(V) < 9 {
		goto A
	}
	cq = int32(uint32(V)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ci = 4
	cj = 8
	if uint32(Q) < uint32(ci) {
		goto C
	}
	ck = Q&cj + cj
D:
	V = ck
	goto w
C:
	ck = ci
	goto D
x:
	if 7 < uint32(R) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	dM = Fn12730(m, bh+12, 8, R)
	a = m.M
	if dM != 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bV = dN
G:
	if bV != 0 {
		cn = bV
		goto y
	}
F:
	Fn8571(m, 8, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dO = Fn12722(m, R)
	a = m.M
	bV = dO
	goto G
A:
	cq = cp
	goto B
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bi)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = 0
	cr = U
	bX = bi
	cc = (dZ ^ -1) & -9187201950435737472
H:
	if cc != 0 {
		bZ = bW
		cw = bX
		bB = cc
		goto I
	}
	cs = bW
	ct = bX
J:
	cu = 8
	cv = cs + cu
	bY = ct + cu
	d3 = *(*int64)(unsafe.Add(a, uint32(bY)))
	de = -9187201950435737472
	df = d3 & de
	if df == de {
		cs = cv
		ct = bY
		goto J
	}
	bZ = cv
	cw = bY
	bB = df ^ -9187201950435737472
I:
	cx = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bB)))>>3) + bZ
	cy = bi - cx<<4
	e = *(*int32)(unsafe.Add(a, uint32(cy+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(cy+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	cd = (dd + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto K
	}
	if 1 < uint32(e) {
		goto L
	}
	dg = 0
	if e != 1 {
		bC = dg
		bD = dg
		goto c
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = dh
	bD = dh
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	bn = bm ^ bC
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bp = bo ^ bD
	C = (bn<<(uint(Z)%64) | bn&aa<<(uint(ab)%64) | (bn&ac<<(uint(ad)%64) | bn&ae<<(uint(af)%64)) | (int64(uint64(bm)>>(uint(af)%64))&ae | int64(uint64(bm)>>(uint(ad)%64))&ac | (int64(uint64(bm)>>(uint(ab)%64))&aa | int64(uint64(bm)>>(uint(Z)%64))))) * (bp ^ -1)
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(C<<(uint(Z)%64)|C&aa<<(uint(ab)%64)|(C&ac<<(uint(ad)%64)|C&ae<<(uint(af)%64))|(int64(uint64(C)>>(uint(af)%64))&ae|int64(uint64(C)>>(uint(ad)%64))&ac|(int64(uint64(C)>>(uint(ab)%64))&aa|int64(uint64(C)>>(uint(Z)%64))))^(d8+cd)^(bp<<(uint(Z)%64)|bp&aa<<(uint(ab)%64)|(bp&ac<<(uint(ad)%64)|bp&ae<<(uint(af)%64))|(int64(uint64(bo)>>(uint(af)%64))&ae|int64(uint64(bo)>>(uint(ad)%64))&ac|(int64(uint64(bo)>>(uint(ab)%64))&aa|int64(uint64(bo)>>(uint(Z)%64)))))*bn, int64(23))
e:
	bq = S ^ 255
	bE = 56
	bF = 65280
	bG = 40
	bH = 16711680
	bI = 24
	bJ = 4278190080
	bK = 8
	G = (bq<<(uint(bE)%64) | bq&bF<<(uint(bG)%64) | (bq&bH<<(uint(bI)%64) | bq&bJ<<(uint(bK)%64)) | (int64(uint64(S)>>(uint(bK)%64))&bJ | int64(uint64(S)>>(uint(bI)%64))&bH | (int64(uint64(S)>>(uint(bG)%64))&bF | int64(uint64(S)>>(uint(bE)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(bE)%64) | G&bF<<(uint(bG)%64) | (G&bH<<(uint(bI)%64) | G&bJ<<(uint(bK)%64)) | (int64(uint64(G)>>(uint(bK)%64))&bJ | int64(uint64(G)>>(uint(bI)%64))&bH | (int64(uint64(G)>>(uint(bG)%64))&bF | int64(uint64(G)>>(uint(bE)%64)))) ^ bq*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aB = 56
	aC = 65280
	aD = 40
	aE = 16711680
	aF = 24
	aG = 4278190080
	aH = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = (g<<(uint(aB)%64) | g&aC<<(uint(aD)%64) | (g&aE<<(uint(aF)%64) | g&aG<<(uint(aH)%64)) | (int64(uint64(g)>>(uint(aH)%64))&aG | int64(uint64(g)>>(uint(aF)%64))&aE | (int64(uint64(g)>>(uint(aD)%64))&aC | int64(uint64(g)>>(uint(aB)%64))))) * (r ^ -1)
	cE = base.I32_wrap_i64(base.I64_rotl((r<<(uint(aB)%64)|r&aC<<(uint(aD)%64)|(r&aE<<(uint(aF)%64)|r&aG<<(uint(aH)%64))|(int64(uint64(r)>>(uint(aH)%64))&aG|int64(uint64(r)>>(uint(aF)%64))&aE|(int64(uint64(r)>>(uint(aD)%64))&aC|int64(uint64(r)>>(uint(aB)%64)))))*g^(H<<(uint(aB)%64)|H&aC<<(uint(aD)%64)|(H&aE<<(uint(aF)%64)|H&aG<<(uint(aH)%64))|(int64(uint64(H)>>(uint(aH)%64))&aG|int64(uint64(H)>>(uint(aF)%64))&aE|(int64(uint64(H)>>(uint(aD)%64))&aC|int64(uint64(H)>>(uint(aB)%64))))), g))
	b0 = W & cE
	ei = *(*int64)(unsafe.Add(a, uint32(i+b0)))
	dn = ei & -9187201950435737472
	if dn != 0 {
		dp = dn
		cG = b0
		goto M
	}
	cF = b0
	b1 = 8
N:
	b2 = (cF + b1) & W
	ej = *(*int64)(unsafe.Add(a, uint32(i+b2)))
	do = ej & -9187201950435737472
	if do == 0 {
		cF = b2
		b1 = b1 + 8
		goto N
	}
	dp = do
	cG = b2
M:
	cH = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dp)))>>3) + cG) & W
	dR = int32(*(*int8)(unsafe.Add(a, uint32(i+cH))))
	if dR < 0 {
		bz = cH
		goto O
	}
	ek = *(*int64)(unsafe.Add(a, uint32(i)))
	bz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ek&-9187201950435737472))) >> 3)
O:
	cI = int32(uint32(cE) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bz))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(i+(bz+-8)&W+8))) = uint8(cI)
	b3 = -1
	cJ = 4
	cK = i + (bz^b3)<<(uint(cJ)%32)
	cL = bi + (cx^b3)<<(uint(cJ)%32)
	el = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = em
	cM = cr + b3
	if cM != 0 {
		bW = bZ
		cr = cM
		bX = cw
		cc = (bB + -1) & bB
		goto H
	}
	cN = bi
	goto r
K:
	if 16 < uint32(e) {
		goto P
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)))
	ea = *(*int64)(unsafe.Add(a, uint32(z)))
	k = d9 ^ ea
	ag = 56
	ah = 65280
	ai = 40
	aj = 16711680
	ak = 24
	al = 4278190080
	am = 8
	eb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = eb ^ ec
	D = (k<<(uint(ag)%64) | k&ah<<(uint(ai)%64) | (k&aj<<(uint(ak)%64) | k&al<<(uint(am)%64)) | (int64(uint64(k)>>(uint(am)%64))&al | int64(uint64(k)>>(uint(ak)%64))&aj | (int64(uint64(k)>>(uint(ai)%64))&ah | int64(uint64(k)>>(uint(ag)%64))))) * (l ^ -1)
	ed = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(D<<(uint(ag)%64)|D&ah<<(uint(ai)%64)|(D&aj<<(uint(ak)%64)|D&al<<(uint(am)%64))|(int64(uint64(D)>>(uint(am)%64))&al|int64(uint64(D)>>(uint(ak)%64))&aj|(int64(uint64(D)>>(uint(ai)%64))&ah|int64(uint64(D)>>(uint(ag)%64))))^(ed+cd)^(l<<(uint(ag)%64)|l&ah<<(uint(ai)%64)|(l&aj<<(uint(ak)%64)|l&al<<(uint(am)%64))|(int64(uint64(l)>>(uint(am)%64))&al|int64(uint64(l)>>(uint(ak)%64))&aj|(int64(uint64(l)>>(uint(ai)%64))&ah|int64(uint64(l)>>(uint(ag)%64)))))*k, int64(23))
	goto e
L:
	cz = z + e
	if !(3 < uint32(e)) {
		d4 = int64(*(*uint8)(unsafe.Add(a, uint32(cz+-1))))
		d5 = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bC = d5
		bD = d4
		goto c
	}
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(cz+-4))))
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bC = d7
	bD = d6
	goto c
P:
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	cA = z + e + -16
	ee = *(*int64)(unsafe.Add(a, uint32(cA)))
	n = di ^ ee
	an = 56
	ao = 65280
	ap = 40
	aq = 16711680
	ar = 24
	as = 4278190080
	at = 8
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	o = dj ^ ef
	E = (n<<(uint(an)%64) | n&ao<<(uint(ap)%64) | (n&aq<<(uint(ar)%64) | n&as<<(uint(at)%64)) | (int64(uint64(n)>>(uint(at)%64))&as | int64(uint64(n)>>(uint(ar)%64))&aq | (int64(uint64(n)>>(uint(ap)%64))&ao | int64(uint64(n)>>(uint(an)%64))))) * (o ^ -1)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	by = z
	cB = e
	dl = base.I64_rotl(E<<(uint(an)%64)|E&ao<<(uint(ap)%64)|(E&aq<<(uint(ar)%64)|E&as<<(uint(at)%64))|(int64(uint64(E)>>(uint(at)%64))&as|int64(uint64(E)>>(uint(ar)%64))&aq|(int64(uint64(E)>>(uint(ap)%64))&ao|int64(uint64(E)>>(uint(an)%64))))^(dk+cd)^(o<<(uint(an)%64)|o&ao<<(uint(ap)%64)|(o&aq<<(uint(ar)%64)|o&as<<(uint(at)%64))|(int64(uint64(o)>>(uint(at)%64))&as|int64(uint64(o)>>(uint(ar)%64))&aq|(int64(uint64(o)>>(uint(ap)%64))&ao|int64(uint64(o)>>(uint(an)%64)))))*n, int64(23))
Q:
	eg = *(*int64)(unsafe.Add(a, uint32(by)))
	p = di ^ eg
	au = 56
	av = 65280
	aw = 40
	ax = 16711680
	ay = 24
	az = 4278190080
	aA = 8
	eh = *(*int64)(unsafe.Add(a, uint32(by)+8))
	q = dj ^ eh
	F = (p<<(uint(au)%64) | p&av<<(uint(aw)%64) | (p&ax<<(uint(ay)%64) | p&az<<(uint(aA)%64)) | (int64(uint64(p)>>(uint(aA)%64))&az | int64(uint64(p)>>(uint(ay)%64))&ax | (int64(uint64(p)>>(uint(aw)%64))&av | int64(uint64(p)>>(uint(au)%64))))) * (q ^ -1)
	dm = base.I64_rotl(F<<(uint(au)%64)|F&av<<(uint(aw)%64)|(F&ax<<(uint(ay)%64)|F&az<<(uint(aA)%64))|(int64(uint64(F)>>(uint(aA)%64))&az|int64(uint64(F)>>(uint(ay)%64))&ax|(int64(uint64(F)>>(uint(aw)%64))&av|int64(uint64(F)>>(uint(au)%64))))^(dl+dk)^(q<<(uint(au)%64)|q&av<<(uint(aw)%64)|(q&ax<<(uint(ay)%64)|q&az<<(uint(aA)%64))|(int64(uint64(q)>>(uint(aA)%64))&az|int64(uint64(q)>>(uint(ay)%64))&ax|(int64(uint64(q)>>(uint(aw)%64))&av|int64(uint64(q)>>(uint(au)%64)))))*p, int64(23))
	cC = 16
	cD = cB + -16
	if uint32(cC) < uint32(cD) {
		by = by + cC
		cB = cD
		dl = dm
		goto Q
	}
	S = dm
	goto e
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = 0
	b5 = cf + base.B2i32(P&7 != cP)
	if b5 == 1 {
		cU = cP
		goto R
	}
	b6 = 0
	cQ = b5 & 1073741822
S:
	b7 = c + b6
	dq = *(*int64)(unsafe.Add(a, uint32(b7)))
	dr = -1
	ds = 7
	dt = 72340172838076673
	du = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b7))) = int64(uint64(dq^dr)>>(uint(ds)%64))&dt + (dq | du)
	cR = b7 + 8
	dv = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = int64(uint64(dv^dr)>>(uint(ds)%64))&dt + (dv | du)
	cS = b6 + 16
	cT = cQ + -2
	if cT != 0 {
		b6 = cS
		cQ = cT
		goto S
	}
	if b5&1 == 0 {
		goto T
	}
	cU = cS
R:
	cV = c + cU
	dw = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = int64(uint64(dw^-1)>>7)&72340172838076673 + (dw | 9187201950435737471)
T:
	if uint32(P) < 8 {
		goto U
	}
	en = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = en
f:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = 0
V:
	b8 = c + j
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if dS != 128 {
		goto g
	}
	cW = 4
	cX = c - j<<(uint(cW)%32)
	X = c + (j^-1)<<(uint(cW)%32)
W:
	f = *(*int32)(unsafe.Add(a, uint32(cX+-8)))
	A = *(*int32)(unsafe.Add(a, uint32(cX+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	ce = (dx + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto X
	}
	if 1 < uint32(f) {
		goto Y
	}
	dy = 0
	if f != 1 {
		bL = dy
		bM = dy
		goto d
	}
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bL = dz
	bM = dz
d:
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = br ^ bL
	aI = 56
	aJ = 65280
	aK = 40
	aL = 16711680
	aM = 24
	aN = 4278190080
	aO = 8
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bu = bt ^ bM
	I = (bs<<(uint(aI)%64) | bs&aJ<<(uint(aK)%64) | (bs&aL<<(uint(aM)%64) | bs&aN<<(uint(aO)%64)) | (int64(uint64(br)>>(uint(aO)%64))&aN | int64(uint64(br)>>(uint(aM)%64))&aL | (int64(uint64(br)>>(uint(aK)%64))&aJ | int64(uint64(br)>>(uint(aI)%64))))) * (bu ^ -1)
	ev = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(I<<(uint(aI)%64)|I&aJ<<(uint(aK)%64)|(I&aL<<(uint(aM)%64)|I&aN<<(uint(aO)%64))|(int64(uint64(I)>>(uint(aO)%64))&aN|int64(uint64(I)>>(uint(aM)%64))&aL|(int64(uint64(I)>>(uint(aK)%64))&aJ|int64(uint64(I)>>(uint(aI)%64))))^(ev+ce)^(bu<<(uint(aI)%64)|bu&aJ<<(uint(aK)%64)|(bu&aL<<(uint(aM)%64)|bu&aN<<(uint(aO)%64))|(int64(uint64(bt)>>(uint(aO)%64))&aN|int64(uint64(bt)>>(uint(aM)%64))&aL|(int64(uint64(bt)>>(uint(aK)%64))&aJ|int64(uint64(bt)>>(uint(aI)%64)))))*bs, int64(23))
h:
	bv = T ^ 255
	bN = 56
	bO = 65280
	bP = 40
	bQ = 16711680
	bR = 24
	bS = 4278190080
	bT = 8
	N = (bv<<(uint(bN)%64) | bv&bO<<(uint(bP)%64) | (bv&bQ<<(uint(bR)%64) | bv&bS<<(uint(bT)%64)) | (int64(uint64(T)>>(uint(bT)%64))&bS | int64(uint64(T)>>(uint(bR)%64))&bQ | (int64(uint64(T)>>(uint(bP)%64))&bO | int64(uint64(T)>>(uint(bN)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N<<(uint(bN)%64) | N&bO<<(uint(bP)%64) | (N&bQ<<(uint(bR)%64) | N&bS<<(uint(bT)%64)) | (int64(uint64(N)>>(uint(bT)%64))&bS | int64(uint64(N)>>(uint(bR)%64))&bQ | (int64(uint64(N)>>(uint(bP)%64))&bO | int64(uint64(N)>>(uint(bN)%64)))) ^ bv*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ba = 56
	bb = 65280
	bc = 40
	bd = 16711680
	be = 24
	bf = 4278190080
	bg = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = (h<<(uint(ba)%64) | h&bb<<(uint(bc)%64) | (h&bd<<(uint(be)%64) | h&bf<<(uint(bg)%64)) | (int64(uint64(h)>>(uint(bg)%64))&bf | int64(uint64(h)>>(uint(be)%64))&bd | (int64(uint64(h)>>(uint(bc)%64))&bb | int64(uint64(h)>>(uint(ba)%64))))) * (y ^ -1)
	b9 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(ba)%64)|y&bb<<(uint(bc)%64)|(y&bd<<(uint(be)%64)|y&bf<<(uint(bg)%64))|(int64(uint64(y)>>(uint(bg)%64))&bf|int64(uint64(y)>>(uint(be)%64))&bd|(int64(uint64(y)>>(uint(bc)%64))&bb|int64(uint64(y)>>(uint(ba)%64)))))*h^(O<<(uint(ba)%64)|O&bb<<(uint(bc)%64)|(O&bd<<(uint(be)%64)|O&bf<<(uint(bg)%64))|(int64(uint64(O)>>(uint(bg)%64))&bf|int64(uint64(O)>>(uint(be)%64))&bd|(int64(uint64(O)>>(uint(bc)%64))&bb|int64(uint64(O)>>(uint(ba)%64))))), h))
	bj = d & b9
	eF = *(*int64)(unsafe.Add(a, uint32(c+bj)))
	dF = eF & -9187201950435737472
	if dF != 0 {
		c4 = bj
		dH = dF
		goto Z
	}
	c3 = bj
	ca = 8
aa:
	cb = (c3 + ca) & d
	eG = *(*int64)(unsafe.Add(a, uint32(c+cb)))
	dG = eG & -9187201950435737472
	if dG == 0 {
		c3 = cb
		ca = ca + 8
		goto aa
	}
	c4 = cb
	dH = dG
Z:
	c5 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dH)))>>3) + c4) & d
	dT = int32(*(*int8)(unsafe.Add(a, uint32(c+c5))))
	if dT < 0 {
		bk = c5
		goto ab
	}
	eH = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eH&-9187201950435737472))) >> 3)
ab:
	if uint32((bk-bj^(j-bj))&d) < 8 {
		goto ac
	}
	c6 = c + bk
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(c+(bk+-8)&d+8))) = uint8(c7)
	Y = c + (bk^-1)<<4
	if dU != 255 {
		goto ad
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c8)
	eI = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = eJ
g:
	if j != d {
		j = j + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ae
	}
	da = cg
af:
	db = da
	goto t
U:
	if P == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, P)
	goto f
ac:
	c9 = int32(uint32(b9) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c9)
	goto g
X:
	if 16 < uint32(f) {
		goto ag
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)))
	ex = *(*int64)(unsafe.Add(a, uint32(A)))
	s = ew ^ ex
	aP = 56
	aQ = 65280
	aR = 40
	aS = 16711680
	aT = 24
	aU = 4278190080
	aV = 8
	ey = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(A+f+-8)))
	t = ey ^ ez
	J = (s<<(uint(aP)%64) | s&aQ<<(uint(aR)%64) | (s&aS<<(uint(aT)%64) | s&aU<<(uint(aV)%64)) | (int64(uint64(s)>>(uint(aV)%64))&aU | int64(uint64(s)>>(uint(aT)%64))&aS | (int64(uint64(s)>>(uint(aR)%64))&aQ | int64(uint64(s)>>(uint(aP)%64))))) * (t ^ -1)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(J<<(uint(aP)%64)|J&aQ<<(uint(aR)%64)|(J&aS<<(uint(aT)%64)|J&aU<<(uint(aV)%64))|(int64(uint64(J)>>(uint(aV)%64))&aU|int64(uint64(J)>>(uint(aT)%64))&aS|(int64(uint64(J)>>(uint(aR)%64))&aQ|int64(uint64(J)>>(uint(aP)%64))))^(eA+ce)^(t<<(uint(aP)%64)|t&aQ<<(uint(aR)%64)|(t&aS<<(uint(aT)%64)|t&aU<<(uint(aV)%64))|(int64(uint64(t)>>(uint(aV)%64))&aU|int64(uint64(t)>>(uint(aT)%64))&aS|(int64(uint64(t)>>(uint(aR)%64))&aQ|int64(uint64(t)>>(uint(aP)%64)))))*s, int64(23))
	goto h
Y:
	cY = A + f
	if !(3 < uint32(f)) {
		er = int64(*(*uint8)(unsafe.Add(a, uint32(cY+-1))))
		es = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bL = es
		bM = er
		goto d
	}
	et = int64(*(*uint32)(unsafe.Add(a, uint32(cY+-4))))
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bL = eu
	bM = et
	goto d
ag:
	dA = *(*int64)(unsafe.Add(a, uint32(b)))
	cZ = A + f + -16
	eB = *(*int64)(unsafe.Add(a, uint32(cZ)))
	u = dA ^ eB
	aW = 56
	aX = 65280
	aY = 40
	aZ = 16711680
	a0 = 24
	a1 = 4278190080
	a2 = 8
	dB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	v = dB ^ eC
	K = (u<<(uint(aW)%64) | u&aX<<(uint(aY)%64) | (u&aZ<<(uint(a0)%64) | u&a1<<(uint(a2)%64)) | (int64(uint64(u)>>(uint(a2)%64))&a1 | int64(uint64(u)>>(uint(a0)%64))&aZ | (int64(uint64(u)>>(uint(aY)%64))&aX | int64(uint64(u)>>(uint(aW)%64))))) * (v ^ -1)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = A
	c0 = f
	dD = base.I64_rotl(K<<(uint(aW)%64)|K&aX<<(uint(aY)%64)|(K&aZ<<(uint(a0)%64)|K&a1<<(uint(a2)%64))|(int64(uint64(K)>>(uint(a2)%64))&a1|int64(uint64(K)>>(uint(a0)%64))&aZ|(int64(uint64(K)>>(uint(aY)%64))&aX|int64(uint64(K)>>(uint(aW)%64))))^(dC+ce)^(v<<(uint(aW)%64)|v&aX<<(uint(aY)%64)|(v&aZ<<(uint(a0)%64)|v&a1<<(uint(a2)%64))|(int64(uint64(v)>>(uint(a2)%64))&a1|int64(uint64(v)>>(uint(a0)%64))&aZ|(int64(uint64(v)>>(uint(aY)%64))&aX|int64(uint64(v)>>(uint(aW)%64)))))*u, int64(23))
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(bA)))
	w = dA ^ eD
	a3 = 56
	a4 = 65280
	a5 = 40
	a6 = 16711680
	a7 = 24
	a8 = 4278190080
	a9 = 8
	eE = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	x = dB ^ eE
	L = (w<<(uint(a3)%64) | w&a4<<(uint(a5)%64) | (w&a6<<(uint(a7)%64) | w&a8<<(uint(a9)%64)) | (int64(uint64(w)>>(uint(a9)%64))&a8 | int64(uint64(w)>>(uint(a7)%64))&a6 | (int64(uint64(w)>>(uint(a5)%64))&a4 | int64(uint64(w)>>(uint(a3)%64))))) * (x ^ -1)
	dE = base.I64_rotl(L<<(uint(a3)%64)|L&a4<<(uint(a5)%64)|(L&a6<<(uint(a7)%64)|L&a8<<(uint(a9)%64))|(int64(uint64(L)>>(uint(a9)%64))&a8|int64(uint64(L)>>(uint(a7)%64))&a6|(int64(uint64(L)>>(uint(a5)%64))&a4|int64(uint64(L)>>(uint(a3)%64))))^(dD+dC)^(x<<(uint(a3)%64)|x&a4<<(uint(a5)%64)|(x&a6<<(uint(a7)%64)|x&a8<<(uint(a9)%64))|(int64(uint64(x)>>(uint(a9)%64))&a8|int64(uint64(x)>>(uint(a7)%64))&a6|(int64(uint64(x)>>(uint(a5)%64))&a4|int64(uint64(x)>>(uint(a3)%64)))))*w, int64(23))
	c1 = 16
	c2 = c0 + -16
	if uint32(c1) < uint32(c2) {
		bA = bA + c1
		c0 = c2
		dD = dE
		goto ah
	}
	T = dE
	goto h
ad:
	eK = *(*int64)(unsafe.Add(a, uint32(X)))
	eL = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X))) = eL
	*(*int64)(unsafe.Add(a, uint32(Y))) = eK
	eM = *(*int64)(unsafe.Add(a, uint32(X)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = eM
	goto W
ae:
	da = d
	goto af
}
func Fn10280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a2, b, a3, U, V, F, W, a4, a5, X, j, k, Y, a6, Z, aa int32
	var ab, ac, a7, G, a8, H, a9, ad, ba, ae, bb, af, bc, v, bd, l int32
	var be, n, bf, bg, ag, bh, o, I, ah, ai, J, e, aj, ak, p, bi int32
	var w, x, K, bj, bk, al, am, L, f, an, ao, q, bl, y, z, N int32
	var bm, bn, ap, aq, O, g, ar, as, r, bo, A, B, P, bp, bq, at int32
	var au, av, s, Q, br, h, c, aw, ax, ay, bs, bt, t, bu, C, D int32
	var R, bv, bw, az, aA, aB, u, S, bx, i, d, aC, aD, aE, by, bz int32
	var bA, aF, E, bB, bC, bD, bE, aG, aH, aI int32
	var bF, bG, bH, bI, T, bJ, bK, bL, bM, bN, bO, bP, bQ, aJ, bR, bS int64
	var bT, aK, bU, bV, bW, aL, bX, bY, bZ, aM, b0, aN, aO, aP, aQ, aR int64
	var b1, b2, b3, aS, b4, aT, aU, aV, aW, aX, aY, aZ, a0, a1, b5, b6 int64
	var b7, b8 int64
	a2 = m.G0
	b = a2 - 176
	m.G0 = b
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if U == 2 {
		goto h
	}
	V = U
i:
	Fn10190(m, b+96, l2, V&3)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == -1 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a4
	bF = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
a:
	m.G0 = b + 176
	return
h:
	V = a3
	goto i
j:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch a5 {
	default:
	case 1:
		goto k
	case 2:
		X = F
		goto d
	}
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10191(m, b+24, b+104)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == -1 {
		goto l
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bM
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
f:
	if k < 0 {
		goto m
	}
	aG = 2
n:
	switch aG {
	case 0, 1:
		goto a
	case 2:
		goto o
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(X)
	goto e
k:
	if F&255 != 0 {
		goto e
	}
	X = 0
	goto d
l:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z == -2 {
		goto p
	}
	aa = b + 136
	Fn10382(m, aa, b+8, l1)
	a = m.M
	ab = Fn10098(m, aa, 19766104)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ab&255 != 0 {
		goto q
	}
	if !(ac < 1) {
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, a7)
		a = m.M
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G == -2 {
		goto r
	}
	a8 = Fn10098(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(a8) {
		goto s
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if H == -2 {
		goto t
	}
	a9 = Fn10098(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(a9) {
		goto u
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ad == -2 {
		goto v
	}
	ba = Fn10098(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(ba) < 0 {
		goto w
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ae == -2 {
		goto x
	}
	bb = Fn10098(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(bb) < 1 {
		goto y
	}
x:
	if k < 0 {
		goto z
	}
	af = 2
A:
	switch af {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		E = j
		goto c
	}
	aF = Fn1669(m, T)
	a = m.M
	if aF == 0 {
		goto D
	}
	E = aF
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bB < 1 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bC)
	a = m.M
	goto a
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bD < 1 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bE)
	a = m.M
	goto f
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8571(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a1
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = a0
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aZ
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aY
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
	by = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bz < aE {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bA)
	a = m.M
	goto a
y:
	if ae == -1 {
		goto J
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	t = b + 136
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if C != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 17179869184
L:
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	az = bv
	aA = bw
	aS = b1<<32 | b2
M:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	u = b + 136
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = m.G0
	i = bx - 48
	m.G0 = i
	d = Fn12722(m, 72)
	a = m.M
	if d == aB {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	aD = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	b4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b4
	aT = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = i + 48
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	Fn8835(m, b+136, b+64)
	a = m.M
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bs != 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E = bt
	goto c
B:
	ay = Fn1650(m, T)
	a = m.M
	if ay == 0 {
		goto P
	}
	E = ay
	goto c
w:
	if ad == -1 {
		goto Q
	}
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	r = b + 136
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if A != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 17179869184
S:
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	at = bp
	au = bq
	aM = bX<<32 | bY
T:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = au
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	s = b + 136
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = m.G0
	h = br - 48
	m.G0 = h
	c = Fn12722(m, 72)
	a = m.M
	if c == av {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	ax = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	b0 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = h + 48
	goto b
u:
	if H == -1 {
		goto W
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	q = b + 136
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if y != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 17179869184
Y:
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ap = bm
	aq = bn
	aL = bU<<32 | bV
Z:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
aa:
	as = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
s:
	if G == -1 {
		goto ab
	}
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	p = b + 136
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 17179869184
ad:
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	al = bj
	am = bk
	aK = bR<<32 | bS
ae:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
af:
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	if !(ac < 1) {
		bc = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, bc)
		a = m.M
	}
	if Z == -1 {
		goto ag
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto ah
	}
	I = 4
g:
	ah = v
	ai = I
	aJ = bP<<32 | base.I64_extend_i32_u(v)
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
aj:
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	af = k ^ -2147483648
	goto A
ag:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = -2147483648
	ai = ab
	aJ = bQ
	goto ai
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = v << 2
	be = m.G0
	n = be - 16
	m.G0 = n
	if 4 <= uint32(l) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	bf = Fn12730(m, n+12, 4, l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bf != 0 {
		goto al
	}
	ag = bg
am:
	o = ag
an:
	m.G0 = n + 16
	if o == 0 {
		goto H
	}
	if l == 0 {
		I = o
		goto g
	}
	base.MemoryCopy(m, o, bd, l)
	I = o
	goto g
ak:
	bh = Fn12722(m, l)
	a = m.M
	o = bh
	goto an
al:
	ag = 0
	goto am
ab:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	al = G
	am = -2147483648
	aK = bT
	goto ae
ac:
	x = w << 2
	K = Fn12722(m, x)
	a = m.M
	if K == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	if x == 0 {
		goto ap
	}
	base.MemoryCopy(m, K, bi, x)
ap:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	goto ad
ao:
	Fn8633(m, 4, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ap = H
	aq = -2147483648
	aL = bW
	goto Z
X:
	z = y << 2
	N = Fn12722(m, z)
	a = m.M
	if N == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	if z == 0 {
		goto ar
	}
	base.MemoryCopy(m, N, bl, z)
ar:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	goto Y
aq:
	Fn8633(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	at = l1
	au = -2147483648
	aM = bZ
	goto T
R:
	B = A << 2
	P = Fn12722(m, B)
	a = m.M
	if P == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	if B == 0 {
		goto at
	}
	base.MemoryCopy(m, P, bo, B)
at:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	goto S
as:
	Fn8633(m, 4, B)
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
P:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	az = l1
	aA = -2147483648
	aS = b3
	goto M
K:
	D = C << 2
	R = Fn12722(m, D)
	a = m.M
	if R == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	if D == 0 {
		goto av
	}
	base.MemoryCopy(m, R, bu, D)
av:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	goto L
au:
	Fn8633(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if k == 0 {
		goto a
	}
	Fn12726(m, j)
	a = m.M
	goto a
m:
	aG = k ^ -2147483648
	goto n
}
func Fn10345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dH, b, U, bu, d, P, cf, cg, bS, ch, Q, dI, bf, dJ, dK, ci int32
	var cj, ck, V, cl, bv, cm, R, dL, dM, dN, bT, cn, co, cp, cq, W int32
	var i, dO, dP, bg, bU, cr, bV, cs, ct, cu, cv, bW, bX, cw, cx, cy int32
	var cz, e, z, cA, cB, bw, cC, cD, cE, cF, bY, cG, bZ, b0, cH, cI int32
	var dQ, bx, cJ, b1, cK, cL, cM, b2, cN, c, cO, b3, b4, cP, b5, cQ int32
	var cR, cS, cT, cU, j, b6, dR, cV, cW, b7, f, A, cX, cY, by, cZ int32
	var c0, c1, b8, bh, c2, b9, ca, c3, c4, dS, bi, c5, dT, c6, cb, c7 int32
	var c8, c9, da, bj, dU, B, dV int32
	var dW, dX, db, dY, dZ, d0, d1, dc, cc, d2, dd, de, bz, cd, df, dg int64
	var d3, d4, d5, d6, bA, bB, bk, bl, X, Y, Z, aa, ab, ac, ad, bm int64
	var bn, C, d7, d8, d9, k, ae, af, ag, ah, ai, aj, ak, ea, eb, l int64
	var D, ec, dh, ed, n, al, am, an, ao, ap, aq, ar, di, ee, o, E int64
	var dj, dk, ef, p, as, at, au, av, aw, ax, ay, eg, q, F, dl, S int64
	var bo, bC, bD, bE, bF, bG, bH, bI, G, r, az, aA, aB, aC, aD, aE int64
	var aF, g, H, eh, dm, ei, dn, do, ej, ek, dp, dq, dr, ds, dt, du int64
	var dv, el, em, en, eo, dw, ce, dx, dy, ep, eq, er, es, bJ, bK, bp int64
	var bq, aG, aH, aI, aJ, aK, aL, aM, br, bs, I, et, eu, ev, s, aN int64
	var aO, aP, aQ, aR, aS, aT, ew, ex, t, J, ey, dz, ez, u, aU, aV int64
	var aW, aX, aY, aZ, a0, dA, eA, v, K, dB, dC, eB, w, a1, a2, a3 int64
	var a4, a5, a6, a7, eC, x, L, dD, T, bt, bL, bM, bN, bO, bP, bQ int64
	var bR, N, y, a8, a9, ba, bb, bc, bd, be, h, O, eD, dE, eE, dF int64
	var dG, eF, eG, eH, eI int64
	_ = dJ
	dH = m.G0
	b = dH - 32
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = U + l1
	if uint32(bu) < uint32(U) {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = d + 1
	cf = int32(uint32(P) >> 3)
	cg = cf * 7
	if uint32(d) < 8 {
		goto j
	}
	bS = cg
k:
	if uint32(bu) <= uint32(int32(uint32(bS)>>1)) {
		goto l
	}
	ch = bS + 1
	if uint32(ch) < uint32(bu) {
		goto m
	}
	Q = ch
n:
	dI = m.G0
	bf = dI - 16
	m.G0 = bf
	if Q != 0 {
		goto o
	}
	dJ = 0
	dW = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b))) = dX
p:
	m.G0 = bf + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bj = W
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = dP
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dO - U
	b2 = -1
	if d == 0 {
		bj = b2
		goto a
	}
	cN = (d<<3 + 15) & -8
	if d+cN == -9 {
		bj = b2
		goto a
	}
	Fn12726(m, cM-cN)
	a = m.M
	bj = b2
a:
	m.G0 = b + 32
	return bj
i:
	dU = m.G0
	B = dU - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 19643026
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn11145(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if P != 0 {
		goto s
	}
	da = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da - U
	bj = -1
	goto a
j:
	bS = d
	goto k
m:
	Q = bu
	goto n
o:
	if uint32(Q) < 15 {
		goto u
	}
	if 536870911 < uint32(Q) {
		goto v
	}
	dK = base.I32_div_u_s(Q<<3, int32(7))
	V = int32(1) << (uint(32-base.I32_clz(dK+-1)) % 32)
w:
	db = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(V)
	if base.I32_wrap_i64(int64(uint64(db)>>32)) != 0 {
		goto b
	}
	cl = base.I32_wrap_i64(db)
	if 4294967288 < uint32(cl) {
		goto b
	}
	bv = V + 8
	cm = (cl + 7) & -8
	R = bv + cm
	if uint32(R) < uint32(bv) {
		goto b
	}
	if 2147483640 < uint32(R) {
		goto b
	}
	if R != 0 {
		goto x
	}
	cn = 8
y:
	co = cn + cm
	if bv == 0 {
		goto z
	}
	base.MemoryFill(m, co, int32(255), bv)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cp = V + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	if uint32(V) < 9 {
		goto A
	}
	cq = int32(uint32(V)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ci = 4
	cj = 8
	if uint32(Q) < uint32(ci) {
		goto C
	}
	ck = Q&cj + cj
D:
	V = ck
	goto w
C:
	ck = ci
	goto D
x:
	if 7 < uint32(R) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 0
	dL = Fn12730(m, bf+12, 8, R)
	a = m.M
	if dL != 0 {
		goto F
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bT = dM
G:
	if bT != 0 {
		cn = bT
		goto y
	}
F:
	Fn8571(m, 8, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dN = Fn12722(m, R)
	a = m.M
	bT = dN
	goto G
A:
	cq = cp
	goto B
q:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dY = *(*int64)(unsafe.Add(a, uint32(bg)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = 0
	cr = U
	bV = bg
	cc = (dY ^ -1) & -9187201950435737472
H:
	if cc != 0 {
		bX = bU
		cw = bV
		bz = cc
		goto I
	}
	cs = bU
	ct = bV
J:
	cu = 8
	cv = cs + cu
	bW = ct + cu
	d2 = *(*int64)(unsafe.Add(a, uint32(bW)))
	dd = -9187201950435737472
	de = d2 & dd
	if de == dd {
		cs = cv
		ct = bW
		goto J
	}
	bX = cv
	cw = bW
	bz = de ^ -9187201950435737472
I:
	cx = 3
	cy = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bz)))>>(uint(cx)%32)) + bX
	cz = bg - cy<<(uint(cx)%32)
	e = *(*int32)(unsafe.Add(a, uint32(cz+-4)))
	z = *(*int32)(unsafe.Add(a, uint32(cz+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b))) = d0
	cd = (dc + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto K
	}
	if 1 < uint32(e) {
		goto L
	}
	df = 0
	if e != 1 {
		bA = df
		bB = df
		goto c
	}
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bA = dg
	bB = dg
c:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = bk ^ bA
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = bm ^ bB
	C = (bl<<(uint(X)%64) | bl&Y<<(uint(Z)%64) | (bl&aa<<(uint(ab)%64) | bl&ac<<(uint(ad)%64)) | (int64(uint64(bk)>>(uint(ad)%64))&ac | int64(uint64(bk)>>(uint(ab)%64))&aa | (int64(uint64(bk)>>(uint(Z)%64))&Y | int64(uint64(bk)>>(uint(X)%64))))) * (bn ^ -1)
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(C<<(uint(X)%64)|C&Y<<(uint(Z)%64)|(C&aa<<(uint(ab)%64)|C&ac<<(uint(ad)%64))|(int64(uint64(C)>>(uint(ad)%64))&ac|int64(uint64(C)>>(uint(ab)%64))&aa|(int64(uint64(C)>>(uint(Z)%64))&Y|int64(uint64(C)>>(uint(X)%64))))^(d7+cd)^(bn<<(uint(X)%64)|bn&Y<<(uint(Z)%64)|(bn&aa<<(uint(ab)%64)|bn&ac<<(uint(ad)%64))|(int64(uint64(bm)>>(uint(ad)%64))&ac|int64(uint64(bm)>>(uint(ab)%64))&aa|(int64(uint64(bm)>>(uint(Z)%64))&Y|int64(uint64(bm)>>(uint(X)%64)))))*bl, int64(23))
e:
	bo = S ^ 255
	bC = 56
	bD = 65280
	bE = 40
	bF = 16711680
	bG = 24
	bH = 4278190080
	bI = 8
	G = (bo<<(uint(bC)%64) | bo&bD<<(uint(bE)%64) | (bo&bF<<(uint(bG)%64) | bo&bH<<(uint(bI)%64)) | (int64(uint64(S)>>(uint(bI)%64))&bH | int64(uint64(S)>>(uint(bG)%64))&bF | (int64(uint64(S)>>(uint(bE)%64))&bD | int64(uint64(S)>>(uint(bC)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(bC)%64) | G&bD<<(uint(bE)%64) | (G&bF<<(uint(bG)%64) | G&bH<<(uint(bI)%64)) | (int64(uint64(G)>>(uint(bI)%64))&bH | int64(uint64(G)>>(uint(bG)%64))&bF | (int64(uint64(G)>>(uint(bE)%64))&bD | int64(uint64(G)>>(uint(bC)%64)))) ^ bo*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	az = 56
	aA = 65280
	aB = 40
	aC = 16711680
	aD = 24
	aE = 4278190080
	aF = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = (g<<(uint(az)%64) | g&aA<<(uint(aB)%64) | (g&aC<<(uint(aD)%64) | g&aE<<(uint(aF)%64)) | (int64(uint64(g)>>(uint(aF)%64))&aE | int64(uint64(g)>>(uint(aD)%64))&aC | (int64(uint64(g)>>(uint(aB)%64))&aA | int64(uint64(g)>>(uint(az)%64))))) * (r ^ -1)
	cF = base.I32_wrap_i64(base.I64_rotl((r<<(uint(az)%64)|r&aA<<(uint(aB)%64)|(r&aC<<(uint(aD)%64)|r&aE<<(uint(aF)%64))|(int64(uint64(r)>>(uint(aF)%64))&aE|int64(uint64(r)>>(uint(aD)%64))&aC|(int64(uint64(r)>>(uint(aB)%64))&aA|int64(uint64(r)>>(uint(az)%64)))))*g^(H<<(uint(az)%64)|H&aA<<(uint(aB)%64)|(H&aC<<(uint(aD)%64)|H&aE<<(uint(aF)%64))|(int64(uint64(H)>>(uint(aF)%64))&aE|int64(uint64(H)>>(uint(aD)%64))&aC|(int64(uint64(H)>>(uint(aB)%64))&aA|int64(uint64(H)>>(uint(az)%64))))), g))
	bY = W & cF
	eh = *(*int64)(unsafe.Add(a, uint32(i+bY)))
	dm = eh & -9187201950435737472
	if dm != 0 {
		do = dm
		cH = bY
		goto M
	}
	cG = bY
	bZ = 8
N:
	b0 = (cG + bZ) & W
	ei = *(*int64)(unsafe.Add(a, uint32(i+b0)))
	dn = ei & -9187201950435737472
	if dn == 0 {
		cG = b0
		bZ = bZ + 8
		goto N
	}
	do = dn
	cH = b0
M:
	cI = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(do)))>>3) + cH) & W
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(i+cI))))
	if dQ < 0 {
		bx = cI
		goto O
	}
	ej = *(*int64)(unsafe.Add(a, uint32(i)))
	bx = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ej&-9187201950435737472))) >> 3)
O:
	cJ = int32(uint32(cF) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bx))) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(i+(bx+-8)&W+8))) = uint8(cJ)
	b1 = -1
	cK = 3
	ek = *(*int64)(unsafe.Add(a, uint32(bg+(cy^b1)<<(uint(cK)%32))))
	*(*int64)(unsafe.Add(a, uint32(i+(bx^b1)<<(uint(cK)%32)))) = ek
	cL = cr + b1
	if cL != 0 {
		bU = bX
		cr = cL
		bV = cw
		cc = (bz + -1) & bz
		goto H
	}
	cM = bg
	goto r
K:
	if 16 < uint32(e) {
		goto P
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	d9 = *(*int64)(unsafe.Add(a, uint32(z)))
	k = d8 ^ d9
	ae = 56
	af = 65280
	ag = 40
	ah = 16711680
	ai = 24
	aj = 4278190080
	ak = 8
	ea = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = ea ^ eb
	D = (k<<(uint(ae)%64) | k&af<<(uint(ag)%64) | (k&ah<<(uint(ai)%64) | k&aj<<(uint(ak)%64)) | (int64(uint64(k)>>(uint(ak)%64))&aj | int64(uint64(k)>>(uint(ai)%64))&ah | (int64(uint64(k)>>(uint(ag)%64))&af | int64(uint64(k)>>(uint(ae)%64))))) * (l ^ -1)
	ec = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(D<<(uint(ae)%64)|D&af<<(uint(ag)%64)|(D&ah<<(uint(ai)%64)|D&aj<<(uint(ak)%64))|(int64(uint64(D)>>(uint(ak)%64))&aj|int64(uint64(D)>>(uint(ai)%64))&ah|(int64(uint64(D)>>(uint(ag)%64))&af|int64(uint64(D)>>(uint(ae)%64))))^(ec+cd)^(l<<(uint(ae)%64)|l&af<<(uint(ag)%64)|(l&ah<<(uint(ai)%64)|l&aj<<(uint(ak)%64))|(int64(uint64(l)>>(uint(ak)%64))&aj|int64(uint64(l)>>(uint(ai)%64))&ah|(int64(uint64(l)>>(uint(ag)%64))&af|int64(uint64(l)>>(uint(ae)%64)))))*k, int64(23))
	goto e
L:
	cA = z + e
	if !(3 < uint32(e)) {
		d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cA+-1))))
		d4 = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bA = d4
		bB = d3
		goto c
	}
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(cA+-4))))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bA = d6
	bB = d5
	goto c
P:
	dh = *(*int64)(unsafe.Add(a, uint32(b)))
	cB = z + e + -16
	ed = *(*int64)(unsafe.Add(a, uint32(cB)))
	n = dh ^ ed
	al = 56
	am = 65280
	an = 40
	ao = 16711680
	ap = 24
	aq = 4278190080
	ar = 8
	di = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	o = di ^ ee
	E = (n<<(uint(al)%64) | n&am<<(uint(an)%64) | (n&ao<<(uint(ap)%64) | n&aq<<(uint(ar)%64)) | (int64(uint64(n)>>(uint(ar)%64))&aq | int64(uint64(n)>>(uint(ap)%64))&ao | (int64(uint64(n)>>(uint(an)%64))&am | int64(uint64(n)>>(uint(al)%64))))) * (o ^ -1)
	dj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bw = z
	cC = e
	dk = base.I64_rotl(E<<(uint(al)%64)|E&am<<(uint(an)%64)|(E&ao<<(uint(ap)%64)|E&aq<<(uint(ar)%64))|(int64(uint64(E)>>(uint(ar)%64))&aq|int64(uint64(E)>>(uint(ap)%64))&ao|(int64(uint64(E)>>(uint(an)%64))&am|int64(uint64(E)>>(uint(al)%64))))^(dj+cd)^(o<<(uint(al)%64)|o&am<<(uint(an)%64)|(o&ao<<(uint(ap)%64)|o&aq<<(uint(ar)%64))|(int64(uint64(o)>>(uint(ar)%64))&aq|int64(uint64(o)>>(uint(ap)%64))&ao|(int64(uint64(o)>>(uint(an)%64))&am|int64(uint64(o)>>(uint(al)%64)))))*n, int64(23))
Q:
	ef = *(*int64)(unsafe.Add(a, uint32(bw)))
	p = dh ^ ef
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	eg = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	q = di ^ eg
	F = (p<<(uint(as)%64) | p&at<<(uint(au)%64) | (p&av<<(uint(aw)%64) | p&ax<<(uint(ay)%64)) | (int64(uint64(p)>>(uint(ay)%64))&ax | int64(uint64(p)>>(uint(aw)%64))&av | (int64(uint64(p)>>(uint(au)%64))&at | int64(uint64(p)>>(uint(as)%64))))) * (q ^ -1)
	dl = base.I64_rotl(F<<(uint(as)%64)|F&at<<(uint(au)%64)|(F&av<<(uint(aw)%64)|F&ax<<(uint(ay)%64))|(int64(uint64(F)>>(uint(ay)%64))&ax|int64(uint64(F)>>(uint(aw)%64))&av|(int64(uint64(F)>>(uint(au)%64))&at|int64(uint64(F)>>(uint(as)%64))))^(dk+dj)^(q<<(uint(as)%64)|q&at<<(uint(au)%64)|(q&av<<(uint(aw)%64)|q&ax<<(uint(ay)%64))|(int64(uint64(q)>>(uint(ay)%64))&ax|int64(uint64(q)>>(uint(aw)%64))&av|(int64(uint64(q)>>(uint(au)%64))&at|int64(uint64(q)>>(uint(as)%64)))))*p, int64(23))
	cD = 16
	cE = cC + -16
	if uint32(cD) < uint32(cE) {
		bw = bw + cD
		cC = cE
		dk = dl
		goto Q
	}
	S = dl
	goto e
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = 0
	b3 = cf + base.B2i32(P&7 != cO)
	if b3 == 1 {
		cT = cO
		goto R
	}
	b4 = 0
	cP = b3 & 1073741822
S:
	b5 = c + b4
	dp = *(*int64)(unsafe.Add(a, uint32(b5)))
	dq = -1
	dr = 7
	ds = 72340172838076673
	dt = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b5))) = int64(uint64(dp^dq)>>(uint(dr)%64))&ds + (dp | dt)
	cQ = b5 + 8
	du = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = int64(uint64(du^dq)>>(uint(dr)%64))&ds + (du | dt)
	cR = b4 + 16
	cS = cP + -2
	if cS != 0 {
		b4 = cR
		cP = cS
		goto S
	}
	if b3&1 == 0 {
		goto T
	}
	cT = cR
R:
	cU = c + cT
	dv = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = int64(uint64(dv^-1)>>7)&72340172838076673 + (dv | 9187201950435737471)
T:
	if uint32(P) < 8 {
		goto U
	}
	el = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = el
f:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	en = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = 0
V:
	b6 = c + j
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if dR != 128 {
		goto g
	}
	cV = 3
	cW = c - j<<(uint(cV)%32)
	b7 = c + (j^-1)<<(uint(cV)%32)
W:
	f = *(*int32)(unsafe.Add(a, uint32(cW+-4)))
	A = *(*int32)(unsafe.Add(a, uint32(cW+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	ce = (dw + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto X
	}
	if 1 < uint32(f) {
		goto Y
	}
	dx = 0
	if f != 1 {
		bJ = dx
		bK = dx
		goto d
	}
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bJ = dy
	bK = dy
d:
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = bp ^ bJ
	aG = 56
	aH = 65280
	aI = 40
	aJ = 16711680
	aK = 24
	aL = 4278190080
	aM = 8
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bs = br ^ bK
	I = (bq<<(uint(aG)%64) | bq&aH<<(uint(aI)%64) | (bq&aJ<<(uint(aK)%64) | bq&aL<<(uint(aM)%64)) | (int64(uint64(bp)>>(uint(aM)%64))&aL | int64(uint64(bp)>>(uint(aK)%64))&aJ | (int64(uint64(bp)>>(uint(aI)%64))&aH | int64(uint64(bp)>>(uint(aG)%64))))) * (bs ^ -1)
	et = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(I<<(uint(aG)%64)|I&aH<<(uint(aI)%64)|(I&aJ<<(uint(aK)%64)|I&aL<<(uint(aM)%64))|(int64(uint64(I)>>(uint(aM)%64))&aL|int64(uint64(I)>>(uint(aK)%64))&aJ|(int64(uint64(I)>>(uint(aI)%64))&aH|int64(uint64(I)>>(uint(aG)%64))))^(et+ce)^(bs<<(uint(aG)%64)|bs&aH<<(uint(aI)%64)|(bs&aJ<<(uint(aK)%64)|bs&aL<<(uint(aM)%64))|(int64(uint64(br)>>(uint(aM)%64))&aL|int64(uint64(br)>>(uint(aK)%64))&aJ|(int64(uint64(br)>>(uint(aI)%64))&aH|int64(uint64(br)>>(uint(aG)%64)))))*bq, int64(23))
h:
	bt = T ^ 255
	bL = 56
	bM = 65280
	bN = 40
	bO = 16711680
	bP = 24
	bQ = 4278190080
	bR = 8
	N = (bt<<(uint(bL)%64) | bt&bM<<(uint(bN)%64) | (bt&bO<<(uint(bP)%64) | bt&bQ<<(uint(bR)%64)) | (int64(uint64(T)>>(uint(bR)%64))&bQ | int64(uint64(T)>>(uint(bP)%64))&bO | (int64(uint64(T)>>(uint(bN)%64))&bM | int64(uint64(T)>>(uint(bL)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N<<(uint(bL)%64) | N&bM<<(uint(bN)%64) | (N&bO<<(uint(bP)%64) | N&bQ<<(uint(bR)%64)) | (int64(uint64(N)>>(uint(bR)%64))&bQ | int64(uint64(N)>>(uint(bP)%64))&bO | (int64(uint64(N)>>(uint(bN)%64))&bM | int64(uint64(N)>>(uint(bL)%64)))) ^ bt*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a8 = 56
	a9 = 65280
	ba = 40
	bb = 16711680
	bc = 24
	bd = 4278190080
	be = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = (h<<(uint(a8)%64) | h&a9<<(uint(ba)%64) | (h&bb<<(uint(bc)%64) | h&bd<<(uint(be)%64)) | (int64(uint64(h)>>(uint(be)%64))&bd | int64(uint64(h)>>(uint(bc)%64))&bb | (int64(uint64(h)>>(uint(ba)%64))&a9 | int64(uint64(h)>>(uint(a8)%64))))) * (y ^ -1)
	b8 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a8)%64)|y&a9<<(uint(ba)%64)|(y&bb<<(uint(bc)%64)|y&bd<<(uint(be)%64))|(int64(uint64(y)>>(uint(be)%64))&bd|int64(uint64(y)>>(uint(bc)%64))&bb|(int64(uint64(y)>>(uint(ba)%64))&a9|int64(uint64(y)>>(uint(a8)%64)))))*h^(O<<(uint(a8)%64)|O&a9<<(uint(ba)%64)|(O&bb<<(uint(bc)%64)|O&bd<<(uint(be)%64))|(int64(uint64(O)>>(uint(be)%64))&bd|int64(uint64(O)>>(uint(bc)%64))&bb|(int64(uint64(O)>>(uint(ba)%64))&a9|int64(uint64(O)>>(uint(a8)%64))))), h))
	bh = d & b8
	eD = *(*int64)(unsafe.Add(a, uint32(c+bh)))
	dE = eD & -9187201950435737472
	if dE != 0 {
		c3 = bh
		dG = dE
		goto Z
	}
	c2 = bh
	b9 = 8
aa:
	ca = (c2 + b9) & d
	eE = *(*int64)(unsafe.Add(a, uint32(c+ca)))
	dF = eE & -9187201950435737472
	if dF == 0 {
		c2 = ca
		b9 = b9 + 8
		goto aa
	}
	c3 = ca
	dG = dF
Z:
	c4 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dG)))>>3) + c3) & d
	dS = int32(*(*int8)(unsafe.Add(a, uint32(c+c4))))
	if dS < 0 {
		bi = c4
		goto ab
	}
	eF = *(*int64)(unsafe.Add(a, uint32(c)))
	bi = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eF&-9187201950435737472))) >> 3)
ab:
	if uint32((bi-bh^(j-bh))&d) < 8 {
		goto ac
	}
	c5 = c + bi
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	c6 = int32(uint32(b8) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(c+(bi+-8)&d+8))) = uint8(c6)
	cb = c + (bi^-1)<<3
	if dT != 255 {
		goto ad
	}
	c7 = 255
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c7)
	eG = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = eG
g:
	if j != d {
		j = j + 1
		goto V
	}
	if uint32(d) < 8 {
		goto ae
	}
	c9 = cg
af:
	da = c9
	goto t
U:
	if P == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, P)
	goto f
ac:
	c8 = int32(uint32(b8) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(c8)
	goto g
X:
	if 16 < uint32(f) {
		goto ag
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)))
	ev = *(*int64)(unsafe.Add(a, uint32(A)))
	s = eu ^ ev
	aN = 56
	aO = 65280
	aP = 40
	aQ = 16711680
	aR = 24
	aS = 4278190080
	aT = 8
	ew = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ex = *(*int64)(unsafe.Add(a, uint32(A+f+-8)))
	t = ew ^ ex
	J = (s<<(uint(aN)%64) | s&aO<<(uint(aP)%64) | (s&aQ<<(uint(aR)%64) | s&aS<<(uint(aT)%64)) | (int64(uint64(s)>>(uint(aT)%64))&aS | int64(uint64(s)>>(uint(aR)%64))&aQ | (int64(uint64(s)>>(uint(aP)%64))&aO | int64(uint64(s)>>(uint(aN)%64))))) * (t ^ -1)
	ey = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(J<<(uint(aN)%64)|J&aO<<(uint(aP)%64)|(J&aQ<<(uint(aR)%64)|J&aS<<(uint(aT)%64))|(int64(uint64(J)>>(uint(aT)%64))&aS|int64(uint64(J)>>(uint(aR)%64))&aQ|(int64(uint64(J)>>(uint(aP)%64))&aO|int64(uint64(J)>>(uint(aN)%64))))^(ey+ce)^(t<<(uint(aN)%64)|t&aO<<(uint(aP)%64)|(t&aQ<<(uint(aR)%64)|t&aS<<(uint(aT)%64))|(int64(uint64(t)>>(uint(aT)%64))&aS|int64(uint64(t)>>(uint(aR)%64))&aQ|(int64(uint64(t)>>(uint(aP)%64))&aO|int64(uint64(t)>>(uint(aN)%64)))))*s, int64(23))
	goto h
Y:
	cX = A + f
	if !(3 < uint32(f)) {
		ep = int64(*(*uint8)(unsafe.Add(a, uint32(cX+-1))))
		eq = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bJ = eq
		bK = ep
		goto d
	}
	er = int64(*(*uint32)(unsafe.Add(a, uint32(cX+-4))))
	es = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bJ = es
	bK = er
	goto d
ag:
	dz = *(*int64)(unsafe.Add(a, uint32(b)))
	cY = A + f + -16
	ez = *(*int64)(unsafe.Add(a, uint32(cY)))
	u = dz ^ ez
	aU = 56
	aV = 65280
	aW = 40
	aX = 16711680
	aY = 24
	aZ = 4278190080
	a0 = 8
	dA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eA = *(*int64)(unsafe.Add(a, uint32(cY)+8))
	v = dA ^ eA
	K = (u<<(uint(aU)%64) | u&aV<<(uint(aW)%64) | (u&aX<<(uint(aY)%64) | u&aZ<<(uint(a0)%64)) | (int64(uint64(u)>>(uint(a0)%64))&aZ | int64(uint64(u)>>(uint(aY)%64))&aX | (int64(uint64(u)>>(uint(aW)%64))&aV | int64(uint64(u)>>(uint(aU)%64))))) * (v ^ -1)
	dB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	by = A
	cZ = f
	dC = base.I64_rotl(K<<(uint(aU)%64)|K&aV<<(uint(aW)%64)|(K&aX<<(uint(aY)%64)|K&aZ<<(uint(a0)%64))|(int64(uint64(K)>>(uint(a0)%64))&aZ|int64(uint64(K)>>(uint(aY)%64))&aX|(int64(uint64(K)>>(uint(aW)%64))&aV|int64(uint64(K)>>(uint(aU)%64))))^(dB+ce)^(v<<(uint(aU)%64)|v&aV<<(uint(aW)%64)|(v&aX<<(uint(aY)%64)|v&aZ<<(uint(a0)%64))|(int64(uint64(v)>>(uint(a0)%64))&aZ|int64(uint64(v)>>(uint(aY)%64))&aX|(int64(uint64(v)>>(uint(aW)%64))&aV|int64(uint64(v)>>(uint(aU)%64)))))*u, int64(23))
ah:
	eB = *(*int64)(unsafe.Add(a, uint32(by)))
	w = dz ^ eB
	a1 = 56
	a2 = 65280
	a3 = 40
	a4 = 16711680
	a5 = 24
	a6 = 4278190080
	a7 = 8
	eC = *(*int64)(unsafe.Add(a, uint32(by)+8))
	x = dA ^ eC
	L = (w<<(uint(a1)%64) | w&a2<<(uint(a3)%64) | (w&a4<<(uint(a5)%64) | w&a6<<(uint(a7)%64)) | (int64(uint64(w)>>(uint(a7)%64))&a6 | int64(uint64(w)>>(uint(a5)%64))&a4 | (int64(uint64(w)>>(uint(a3)%64))&a2 | int64(uint64(w)>>(uint(a1)%64))))) * (x ^ -1)
	dD = base.I64_rotl(L<<(uint(a1)%64)|L&a2<<(uint(a3)%64)|(L&a4<<(uint(a5)%64)|L&a6<<(uint(a7)%64))|(int64(uint64(L)>>(uint(a7)%64))&a6|int64(uint64(L)>>(uint(a5)%64))&a4|(int64(uint64(L)>>(uint(a3)%64))&a2|int64(uint64(L)>>(uint(a1)%64))))^(dC+dB)^(x<<(uint(a1)%64)|x&a2<<(uint(a3)%64)|(x&a4<<(uint(a5)%64)|x&a6<<(uint(a7)%64))|(int64(uint64(x)>>(uint(a7)%64))&a6|int64(uint64(x)>>(uint(a5)%64))&a4|(int64(uint64(x)>>(uint(a3)%64))&a2|int64(uint64(x)>>(uint(a1)%64)))))*w, int64(23))
	c0 = 16
	c1 = cZ + -16
	if uint32(c0) < uint32(c1) {
		by = by + c0
		cZ = c1
		dC = dD
		goto ah
	}
	T = dD
	goto h
ad:
	eH = *(*int64)(unsafe.Add(a, uint32(b7)))
	eI = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = eI
	*(*int64)(unsafe.Add(a, uint32(cb))) = eH
	goto W
ae:
	c9 = d
	goto af
}
func Fn10507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bx, b, by, aw, ax, Q, ay, bz, bA, az, h, i, aA, bB, aB, aC int32
	var aD, aE, bC, R, bD, S, bE, aF, bF, aG, bG, aH, bH, w, bI, n int32
	var bJ, o, bK, bL, aI, bM, p, T, aJ, aK, U, c, aL, aM, bN, bO int32
	var x, bP, y, z, V, aN, j, aO, bQ, W, X, Y, Z, aP, aa, aQ int32
	var aR, q, bR, A, B, ab, bS, bT, aS, aT, ac, d, aU, aV, bU, bV int32
	var C, bW, D, E, ad, aW, k, aX, bX, ae, af, ag, ah, aY, ai, aZ int32
	var a0, r, bY, F, G, aj, bZ, b0, a1, a2, ak, e, a3, a4, b1, b2 int32
	var H, b3, I, J, al, a5, l, a6, b4, am, an, ao, ap, a7, aq, a8 int32
	var a9, s, b5, K, L, ar, b6, b7, ba, bb, t, b8, f, as, bc, bd int32
	var be, b9, ca, u, cb, N, O, at, cc, cd, bf, bg, v, ce, g, au int32
	var bh, bi, bj, cf, cg, ch, bk, P, ci, cj, ck, cl, bl, bm, bn int32
	var cm, cn, co, cp, av, cq, cr, cs, ct, cu, cv, cw, cx, bo, cy, cz int64
	var cA, cB, bp, cC, cD, cE, cF, bq, cG, cH, cI, cJ, br, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, bs, cS, cT, cU, cV, cW, bt, bu, bv, bw, cX int64
	var cY, cZ, c0 int64
	var c1, c2, c3 float64
	bx = m.G0
	b = bx - 208
	m.G0 = b
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aw == 2 {
		goto t
	}
	ax = aw
u:
	Fn10581(m, b+96, l2, ax&3)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == -1 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bz
	cm = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cp
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
a:
	m.G0 = b + 208
	return
t:
	ax = by
	goto u
v:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bA {
	default:
	case 1:
		goto w
	case 2:
		az = Q
		goto g
	}
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10191(m, b+24, b+104)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == -1 {
		goto x
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ct
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
i:
	if i < 0 {
		goto y
	}
	bl = 2
z:
	switch bl {
	case 0, 1:
		goto a
	case 2:
		goto A
	default:
	}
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
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(az)
	goto h
w:
	if Q&255 != 0 {
		goto h
	}
	az = 0
	goto g
x:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB == -2 {
		goto B
	}
	aC = b + 136
	Fn10382(m, aC, b+8, l1)
	a = m.M
	aD = Fn10098(m, aC, 19766104)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD&255 != 0 {
		goto C
	}
	if !(aE < 1) {
		bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, bC)
		a = m.M
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R == -2 {
		goto D
	}
	bD = Fn10098(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(bD) {
		goto E
	}
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S == -2 {
		goto F
	}
	bE = Fn10098(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(bE) {
		goto G
	}
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aF == -2 {
		goto H
	}
	bF = Fn10098(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(bF) < 0 {
		goto I
	}
H:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aG == -2 {
		goto J
	}
	bG = Fn10098(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(bG) < 1 {
		goto K
	}
J:
	if i < 0 {
		goto L
	}
	aH = 2
M:
	switch aH {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		P = h
		goto f
	}
	bk = Fn1669(m, av)
	a = m.M
	if bk == 0 {
		goto P
	}
	P = bk
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ci < 1 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, cj)
	a = m.M
	goto a
e:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ck < 1 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, cl)
	a = m.M
	goto i
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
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
	Fn8571(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bw
	cX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bv
	cY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bu
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bt
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cg < bj {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, ch)
	a = m.M
	goto a
K:
	if aG == -1 {
		goto V
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	u = b + 136
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if N != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 17179869184
X:
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bf = cc
	bg = cd
	bs = cP<<32 | cQ
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	v = b + 136
	ce = m.G0
	g = ce - 96
	m.G0 = g
	au = Fn12722(m, 72)
	a = m.M
	if au != 0 {
		goto Z
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	Fn8835(m, b+136, b+64)
	a = m.M
	if i != 0 {
		Fn12726(m, h)
		a = m.M
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b9 != 0 {
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+140))
	P = ca
	goto f
N:
	be = Fn1650(m, av)
	a = m.M
	if be == 0 {
		goto aa
	}
	P = be
	goto f
I:
	if aF == -1 {
		goto ab
	}
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	s = b + 136
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if K != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 17179869184
ad:
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ba = b6
	bb = b7
	br = cH<<32 | cI
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	t = b + 136
	b8 = m.G0
	f = b8 - 96
	m.G0 = f
	as = Fn12722(m, 72)
	a = m.M
	if as != 0 {
		goto af
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if S == -1 {
		goto ag
	}
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	r = b + 136
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if F != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 17179869184
ai:
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a1 = bZ
	a2 = b0
	bq = cD<<32 | cE
aj:
	ak = Fn12723(m, 72)
	a = m.M
	if ak == 0 {
		goto Q
	}
	e = b + 64
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3 < 0 {
		goto ak
	}
	a4 = 3
al:
	switch a4 {
	default:
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
b:
	a9 = b + 136
	Fn10560(m, a9, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483627
	base.MemoryCopy(m, ak, a9, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
E:
	if R == -1 {
		goto at
	}
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	q = b + 136
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 17179869184
av:
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aS = bS
	aT = bT
	bp = cz<<32 | cA
aw:
	ac = Fn12723(m, 72)
	a = m.M
	if ac == 0 {
		goto R
	}
	d = b + 64
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU < 0 {
		goto ax
	}
	aV = 3
ay:
	switch aV {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	case 6:
		goto aE
	case 7:
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	a0 = b + 136
	Fn10560(m, a0, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483626
	base.MemoryCopy(m, ac, a0, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
C:
	if !(aE < 1) {
		bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, bH)
		a = m.M
	}
	if aB == -1 {
		goto aG
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto aH
	}
	T = 4
j:
	aJ = w
	aK = T
	bo = cw<<32 | base.I64_extend_i32_u(w)
aI:
	U = Fn12723(m, 72)
	a = m.M
	if U == 0 {
		goto S
	}
	c = b + 64
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL < 0 {
		goto aJ
	}
	aM = 3
aK:
	switch aM {
	default:
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	aR = b + 136
	Fn10560(m, aR, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483625
	base.MemoryCopy(m, U, aR, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
L:
	aH = i ^ -2147483648
	goto M
aG:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = -2147483648
	aK = aD
	bo = cx
	goto aI
aH:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = w << 2
	bJ = m.G0
	o = bJ - 16
	m.G0 = o
	if 4 <= uint32(n) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	bK = Fn12730(m, o+12, 4, n)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bK != 0 {
		goto aT
	}
	aI = bL
aU:
	p = aI
aV:
	m.G0 = o + 16
	if p == 0 {
		goto T
	}
	if n == 0 {
		T = p
		goto j
	}
	base.MemoryCopy(m, p, bI, n)
	T = p
	goto j
aS:
	bM = Fn12722(m, n)
	a = m.M
	p = bM
	goto aV
aT:
	aI = 0
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	goto d
k:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8633(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aQ + 1
	if aQ < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	goto d
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
	if 0 <= aP {
		goto aW
	}
	goto k
aP:
	aN = -1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bQ != aN {
		goto aZ
	}
	X = aO
	Y = aN
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = c1
	goto d
aN:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 0 {
		goto a0
	}
	V = 4
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bN)
	goto d
aJ:
	aM = aL ^ -2147483648
	goto aK
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = x << 2
	z = Fn12722(m, y)
	a = m.M
	if z == 0 {
		goto aY
	}
	if y == 0 {
		V = z
		goto m
	}
	base.MemoryCopy(m, z, bP, y)
	V = z
	goto m
aZ:
	if j == 0 {
		X = 1
		Y = 0
		goto l
	}
	W = Fn12722(m, j)
	a = m.M
	if W == 0 {
		goto aX
	}
	if j == 0 {
		goto a1
	}
	base.MemoryCopy(m, W, aO, j)
a1:
	X = W
	Y = j
	goto l
at:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aS = R
	aT = -2147483648
	bp = cB
	goto aw
au:
	B = A << 2
	ab = Fn12722(m, B)
	a = m.M
	if ab == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if B == 0 {
		goto a3
	}
	base.MemoryCopy(m, ab, bR, B)
a3:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	goto av
a2:
	Fn8633(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	goto c
n:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8633(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
	if aZ < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	goto c
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
	if 0 <= aY {
		goto a4
	}
	goto n
aD:
	aW = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bX != aW {
		goto a7
	}
	af = aX
	ag = aW
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c2
	goto c
aB:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto a8
	}
	ad = 4
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cC
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bU)
	goto c
ax:
	aV = aU ^ -2147483648
	goto ay
a8:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = C << 2
	E = Fn12722(m, D)
	a = m.M
	if E == 0 {
		goto a6
	}
	if D == 0 {
		ad = E
		goto p
	}
	base.MemoryCopy(m, E, bW, D)
	ad = E
	goto p
a7:
	if k == 0 {
		af = 1
		ag = 0
		goto o
	}
	ae = Fn12722(m, k)
	a = m.M
	if ae == 0 {
		goto a5
	}
	if k == 0 {
		goto a9
	}
	base.MemoryCopy(m, ae, aX, k)
a9:
	af = ae
	ag = k
	goto o
ag:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	a1 = S
	a2 = -2147483648
	bq = cF
	goto aj
ah:
	G = F << 2
	aj = Fn12722(m, G)
	a = m.M
	if aj == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	if G == 0 {
		goto bb
	}
	base.MemoryCopy(m, aj, bY, G)
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	goto ai
ba:
	Fn8633(m, 4, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	goto b
q:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn8633(m, 4, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a8 + 1
	if a8 < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	goto b
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
	if 0 <= a7 {
		goto bc
	}
	goto q
aq:
	a5 = -1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b4 != a5 {
		goto bf
	}
	an = a6
	ao = a5
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c3
	goto b
ao:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 0 {
		goto bg
	}
	al = 4
s:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cG
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(b1)
	goto b
ak:
	a4 = a3 ^ -2147483648
	goto al
bg:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = H << 2
	J = Fn12722(m, I)
	a = m.M
	if J == 0 {
		goto be
	}
	if I == 0 {
		al = J
		goto s
	}
	base.MemoryCopy(m, J, b3, I)
	al = J
	goto s
bf:
	if l == 0 {
		an = 1
		ao = 0
		goto r
	}
	am = Fn12722(m, l)
	a = m.M
	if am == 0 {
		goto bd
	}
	if l == 0 {
		goto bh
	}
	base.MemoryCopy(m, am, a6, l)
bh:
	an = am
	ao = l
	goto r
ab:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ba = l1
	bb = -2147483648
	br = cJ
	goto ae
ac:
	L = K << 2
	ar = Fn12722(m, L)
	a = m.M
	if ar == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if L == 0 {
		goto bj
	}
	base.MemoryCopy(m, ar, b5, L)
bj:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	goto ad
bi:
	Fn8633(m, 4, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	goto e
af:
	bc = f + 80
	Fn10559(m, bc, l2)
	a = m.M
	bd = f + 8
	Fn10560(m, bd, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = -1
	cK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cO
	base.MemoryCopy(m, as, bd, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = f + 96
	goto bk
aa:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	bf = l1
	bg = -2147483648
	bs = cR
	goto Y
W:
	O = N << 2
	at = Fn12722(m, O)
	a = m.M
	if at == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	if O == 0 {
		goto bm
	}
	base.MemoryCopy(m, at, cb, O)
bm:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = N
	goto X
bl:
	Fn8633(m, 4, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	goto e
Z:
	bh = g + 80
	Fn10559(m, bh, l2)
	a = m.M
	bi = g + 8
	Fn10560(m, bi, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = -1
	cS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = cW
	base.MemoryCopy(m, au, bi, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = g + 96
	goto bn
P:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if i == 0 {
		goto a
	}
	Fn12726(m, h)
	a = m.M
	goto a
y:
	bl = i ^ -2147483648
	goto z
}
func Fn10508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bZ, b, av, aw, p, ax, ay, az, H, c, aA, aB, b0, b1, q, b2 int32
	var r, s, I, aC, k, aD, b3, J, K, L, N, aE, O, aF, aG, b4 int32
	var aH, b5, P, t, Q, b6, aI, R, b7, b8, j, S, aJ, aK, b9, ca int32
	var cb, cc, cd, ce, T, aL, U, aM, V, aN, aO, aP, d, aQ, aR, cf int32
	var cg, u, ch, v, w, W, aS, l, aT, ci, X, Y, Z, aa, aU, ab int32
	var aV, aW, cj, g, ck, aX, x, ac, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, ad, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, ae, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, af, bB, bC, ag, e, bD, bE, cl, cm, y, cn, z, A, ah, bF int32
	var n, bG, co, ai, aj, ak, al, bH, am, bI, bJ, cp, cq, i, h, cr int32
	var B, bK, an, f, bL, bM, cs, ct, C, cu, D, E, ao, bN, o, bO int32
	var cv, ap, aq, ar, as, bP, at, bQ, bR, cw, F, G, bS, bT, bU, bV int32
	var bW, bX, au int32
	var bY, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2 int64
	var c3, c4, c5, c6, c7 float64
	_ = b7
	bZ = m.G0
	b = bZ - 176
	m.G0 = b
	av = 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aw == av {
		goto x
	}
	p = aw
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax < 0 {
		goto z
	}
	ay = 3
A:
	switch ay + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	case 3:
		goto D
	case 4:
		goto E
	}
h:
	an = Fn12723(m, 72)
	a = m.M
	if an == 0 {
		goto F
	}
	f = b + 8
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bL < 0 {
		goto G
	}
	bM = 3
H:
	switch bM {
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
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
c:
	bR = b + 88
	Fn10560(m, bR, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	cw = 0
	cV = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cX
	cY = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	base.MemoryCopy(m, an, bR, int32(72))
	F = an
	G = cw
i:
	bS = 1
	bT = bS
	bU = bS
	bV = 0
	bW = F
	bX = G
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	au = b + 64
	c0 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bV<<8 | bT&255
Q:
	m.G0 = b + 176
	return
x:
	p = l1
	goto y
F:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cr {
	default:
	case 1:
		goto T
	case 2:
		goto j
	}
k:
	if i&1 != 0 {
		goto U
	}
	B = 20150632
V:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bK + 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto Q
B:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	i = cq
	h = av
	goto b
E:
	if p&1 != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch ck + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	default:
	}
a:
	ag = Fn12723(m, 72)
	a = m.M
	if ag == 0 {
		goto R
	}
	e = b + 8
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bD < 0 {
		goto ac
	}
	bE = 3
ad:
	switch bE {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
d:
	bJ = b + 88
	Fn10560(m, bJ, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	cp = 0
	cP = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	base.MemoryCopy(m, ag, bJ, int32(72))
	F = ag
	G = cp
	goto i
D:
	if p&1 != 0 {
		goto h
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	Fn10582(m, b+8, l2, c4)
	a = m.M
	aH = -1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b5 == aH {
		goto al
	}
	P = Fn12723(m, 72)
	a = m.M
	if P != 0 {
		goto am
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if p&1 != 0 {
		goto h
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bY) {
		goto an
	}
	az = 0
	switch base.I32_wrap_i64(bY) {
	default:
		i = az
		h = az
		goto b
	case 1:
		goto ao
	}
z:
	ay = ax ^ -2147483648
	goto A
an:
	H = Fn12723(m, 72)
	a = m.M
	if H == 0 {
		goto S
	}
	c = b + 8
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA < 0 {
		goto ap
	}
	aB = 3
aq:
	switch aB {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
e:
	aG = b + 88
	Fn10560(m, aG, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	b4 = 0
	cy = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	cA = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	base.MemoryCopy(m, H, aG, int32(72))
	F = H
	G = b4
	goto i
ao:
	i = 1
	h = 0
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	goto e
l:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8633(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
	if aF < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	goto e
aw:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
	if 0 <= aE {
		goto ay
	}
	goto l
av:
	aC = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b3 != aC {
		goto aB
	}
	K = aD
	L = aC
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = c3
	goto e
at:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		goto aC
	}
	I = 4
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cx
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b0)
	goto e
ap:
	aB = aA ^ -2147483648
	goto aq
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = q << 2
	s = Fn12722(m, r)
	a = m.M
	if s == 0 {
		goto aA
	}
	if r == 0 {
		I = s
		goto n
	}
	base.MemoryCopy(m, s, b2, r)
	I = s
	goto n
aB:
	if k == 0 {
		K = 1
		L = 0
		goto m
	}
	J = Fn12722(m, k)
	a = m.M
	if J == 0 {
		goto az
	}
	if k == 0 {
		goto aD
	}
	base.MemoryCopy(m, J, aD, k)
aD:
	K = J
	L = k
	goto m
am:
	d = b + 160
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ < 0 {
		goto aE
	}
	aR = 3
aF:
	switch aR {
	default:
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	case 7:
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
f:
	aW = b + 88
	Fn10560(m, aW, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	cj = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	base.MemoryCopy(m, P, aW, int32(72))
	Fn9637(m, b+8)
	a = m.M
	F = P
	G = cj
	goto i
al:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = Fn10176(m, b+16)
	a = m.M
	aI = b6 & 255
	if aI == 2 {
		goto aN
	}
	T = aI
	aL = l2
	U = 0
	aM = p
	V = aH
aO:
	if Q < 0 {
		goto aP
	}
	aN = 2
aQ:
	switch aN {
	case 0, 1:
		goto g
	case 2:
		goto aR
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
g:
	if V != -1 {
		bT = T
		bU = aL
		bV = U
		bW = aM
		bX = V
		goto P
	}
	i = T
	h = U
	goto b
aN:
	R = b + 48
	b7 = 19579200
	b8 = m.G0
	j = b8 - 96
	m.G0 = j
	S = Fn12722(m, 72)
	a = m.M
	if S != 0 {
		goto aS
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = cd
	aL = cb
	U = b9 | ca<<16
	aM = cc
	V = ce
	goto aO
aS:
	aJ = j + 80
	Fn10559(m, aJ, l2)
	a = m.M
	aK = j + 8
	Fn10560(m, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = -1
	cD = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cF
	cG = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = cH
	base.MemoryCopy(m, S, aK, int32(72))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967296
	m.G0 = j + 96
	goto aT
aR:
	if Q == 0 {
		goto g
	}
	Fn12726(m, t)
	a = m.M
	goto g
aP:
	aN = Q ^ -2147483648
	goto aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	goto f
o:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn8633(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
	if aV < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	goto f
aL:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
	if 0 <= aU {
		goto aU
	}
	goto o
aK:
	aS = -1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ci != aS {
		goto aX
	}
	Y = aT
	Z = aS
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c5
	goto f
aI:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 0 {
		goto aY
	}
	W = 4
q:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	goto f
aH:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cI
	goto f
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cf)
	goto f
aE:
	aR = aQ ^ -2147483648
	goto aF
aY:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = u << 2
	w = Fn12722(m, v)
	a = m.M
	if w == 0 {
		goto aW
	}
	if v == 0 {
		W = w
		goto q
	}
	base.MemoryCopy(m, w, ch, v)
	W = w
	goto q
aX:
	if l == 0 {
		Y = 1
		Z = 0
		goto p
	}
	X = Fn12722(m, l)
	a = m.M
	if X == 0 {
		goto aV
	}
	if l == 0 {
		goto aZ
	}
	base.MemoryCopy(m, X, aT, l)
aZ:
	Y = X
	Z = l
	goto p
a0:
	af = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((bB+-65)&255) < 26 {
		goto a1
	}
	bC = af
a2:
	if (bC|bB)&255 == 111 {
		i = af
		h = af
		goto b
	}
	goto a
aa:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((bs+-65)&255) < 26 {
		goto a3
	}
	bt = 0
a4:
	if (bt|bs)&255 != 116 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((bu+-65)&255) < 26 {
		goto a5
	}
	bv = 0
a6:
	if (bv|bu)&255 != 114 {
		goto a
	}
	bw = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((bx+-65)&255) < 26 {
		goto a7
	}
	by = bw
a8:
	if (by|bx)&255 != 117 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((bz+-65)&255) < 26 {
		goto a9
	}
	bA = 0
ba:
	if (bA|bz)&255 != 101 {
		goto a
	}
	i = 1
	h = bw
	goto b
bb:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((bn+-65)&255) < 26 {
		goto bc
	}
	bo = 0
bd:
	if (bo|bn)&255 != 101 {
		goto a
	}
	bp = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((bq+-65)&255) < 26 {
		goto be
	}
	br = bp
bf:
	if (br|bq)&255 != 115 {
		goto a
	}
	i = 1
	h = bp
	goto b
bg:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((bl+-65)&255) < 26 {
		goto bh
	}
	bm = 0
bi:
	if (bm|bl)&255 != 110 {
		goto a
	}
	i = 1
	h = a0
	goto b
bj:
	bj = 1
	bk = 0
	if x == 49 {
		i = bj
		h = bk
		goto b
	}
	switch aZ + -116 {
	case 0, 5:
		i = bj
		h = bk
		goto b
	default:
		goto a
	}
ab:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((a9+-65)&255) < 26 {
		goto bk
	}
	ba = 0
bl:
	if (ba|a9)&255 != 102 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((bb+-65)&255) < 26 {
		goto bm
	}
	bc = 0
bn:
	if (bc|bb)&255 != 97 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((bd+-65)&255) < 26 {
		goto bo
	}
	be = 0
bp:
	if (be|bd)&255 != 108 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((bf+-65)&255) < 26 {
		goto bq
	}
	bg = 0
br:
	if (bg|bf)&255 != 115 {
		goto a
	}
	ae = 0
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32((bh+-65)&255) < 26 {
		goto bs
	}
	bi = ae
bt:
	if (bi|bh)&255 != 101 {
		goto a
	}
	i = ae
	h = ae
	goto b
Z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((a3+-65)&255) < 26 {
		goto bu
	}
	a4 = 0
bv:
	switch (a4|a3)&255 + -111 {
	case 0:
		goto bw
	default:
		goto a
	case 10:
		goto bb
	}
Y:
	a0 = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((a1+-65)&255) < 26 {
		goto bx
	}
	a2 = a0
by:
	switch (a2|a1)&255 + -110 {
	case 0:
		goto a0
	case 1:
		goto bg
	default:
		goto a
	}
X:
	aX = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 48 {
		i = aX
		h = aX
		goto b
	}
	ac = 0
	if uint32((x+-65)&255) < 26 {
		goto bz
	}
	aY = ac
bA:
	aZ = aY | x
	switch aZ + -102 {
	case 0, 8:
		i = ac
		h = ac
		goto b
	default:
		goto bj
	}
bz:
	aY = 32
	goto bA
bx:
	a2 = 32
	goto by
bw:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((a5+-65)&255) < 26 {
		goto bB
	}
	a6 = 0
bC:
	if (a6|a5)&255 != 102 {
		goto a
	}
	ad = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((a7+-65)&255) < 26 {
		goto bD
	}
	a8 = ad
bE:
	if (a8|a7)&255 != 102 {
		goto a
	}
	i = ad
	h = ad
	goto b
bu:
	a4 = 32
	goto bv
bB:
	a6 = 32
	goto bC
bD:
	a8 = 32
	goto bE
bk:
	ba = 32
	goto bl
bm:
	bc = 32
	goto bn
bo:
	be = 32
	goto bp
bq:
	bg = 32
	goto br
bs:
	bi = 32
	goto bt
bh:
	bm = 32
	goto bi
bc:
	bo = 32
	goto bd
be:
	br = 32
	goto bf
a3:
	bt = 32
	goto a4
a5:
	bv = 32
	goto a6
a7:
	by = 32
	goto a8
a9:
	bA = 32
	goto ba
a1:
	bC = 32
	goto a2
bF:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	goto d
r:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn8633(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bI + 1
	if bI < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	goto d
aj:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bH + 1
	if 0 <= bH {
		goto bF
	}
	goto r
ai:
	bF = -1
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if co != bF {
		goto bI
	}
	aj = bG
	ak = bF
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c6
	goto d
ag:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y != 0 {
		goto bJ
	}
	ah = 4
t:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cO
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cl)
	goto d
ac:
	bE = bD ^ -2147483648
	goto ad
bJ:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = y << 2
	A = Fn12722(m, z)
	a = m.M
	if A == 0 {
		goto bH
	}
	if z == 0 {
		ah = A
		goto t
	}
	base.MemoryCopy(m, A, cn, z)
	ah = A
	goto t
bI:
	if n == 0 {
		aj = 1
		ak = 0
		goto s
	}
	ai = Fn12722(m, n)
	a = m.M
	if ai == 0 {
		goto bG
	}
	if n == 0 {
		goto bK
	}
	base.MemoryCopy(m, ai, bG, n)
bK:
	aj = ai
	ak = n
	goto s
j:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(h)
	goto k
T:
	if h&255 != 0 {
		goto k
	}
	goto j
U:
	B = 20150616
	goto V
bL:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	goto c
u:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8633(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ + 1
	if bQ < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	goto c
N:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	if 0 <= bP {
		goto bL
	}
	goto u
M:
	bN = -1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cv != bN {
		goto bO
	}
	aq = bO
	ar = bN
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = c7
	goto c
K:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto bP
	}
	ao = 4
w:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cU
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cs)
	goto c
G:
	bM = bL ^ -2147483648
	goto H
bP:
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = C << 2
	E = Fn12722(m, D)
	a = m.M
	if E == 0 {
		goto bN
	}
	if D == 0 {
		ao = E
		goto w
	}
	base.MemoryCopy(m, E, cu, D)
	ao = E
	goto w
bO:
	if o == 0 {
		aq = 1
		ar = 0
		goto v
	}
	ap = Fn12722(m, o)
	a = m.M
	if ap == 0 {
		goto bM
	}
	if o == 0 {
		goto bQ
	}
	base.MemoryCopy(m, ap, bO, o)
bQ:
	aq = ap
	ar = o
	goto v
}
func Fn10532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bT, b, bU, aD, ac, bV, bW, bX, ad, F, bY, l, ae, n, bZ, G int32
	var af, ag, d, aE, aF, b0, b1, H, b2, I, J, ah, aG, o, aH, b3 int32
	var ai, aj, ak, al, aI, am, aJ, aK, b4, K, an, b5, b6, L, b7, aL int32
	var B, h, ao, b8, p, ap, b9, ca, cb, aM, aN, t, cc, aO, aP, cd int32
	var aQ, ce, aR, aS, cf, aT, aU, aV, cg, C, aW, aX, aY, N, O, D int32
	var ch, ci, aZ, E, cj, ck, cl, cm, u, a0, a1, cn, co, cp, cq, a2 int32
	var P, a3, cr, a4, e, cs, v, Q, a5, q, a6, a7, g, ct, c, cu int32
	var cv, R, cw, a8, a9, aq, cx, ar, ba, cy, bb, bc, bd, be, bf, as int32
	var bg, bh, bi, bj, bk, cz, cA, cB, S, T, cC, cD, bl, U, cE, cF int32
	var cG, cH, w, bm, bn, cI, cJ, cK, cL, V, bo, cM, bp, f, cN, x int32
	var W, bq, X, cO, i, cP, j, br, bs, bt, k, y, bu, cQ, cR, cS int32
	var cT, bv, cU, z, bw, cV, bx, by, bz, bA, cW, A, at, cX, r, cY int32
	var Y, au, av, bB, bC, cZ, c0, Z, c1, aa, ab, aw, bD, s, bE, c2 int32
	var ax, ay, az, aA, bF, aB, bG, bH, bI, bJ, c3, c4, c5, bK, bL int32
	var c6, c7, c8, bM, c9 float64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, aC, dn, do int64
	var dp, dq, dr, ds, bN, bO, bP, bQ, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, bR, bS, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR int64
	_ = cf
	bT = m.G0
	b = bT - 240
	m.G0 = b
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aD == 2 {
		goto G
	}
	ac = aD
H:
	if ac&1 == 0 {
		goto I
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if bV&255 == 0 {
		goto J
	}
I:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((bW+-1)&255) {
		goto K
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bX)
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+136))
	if F == 0 {
		goto b
	}
	Fn10583(m, b, l2, ac&1)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if bY != -1 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 1 {
		goto M
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bM = c6
N:
	b4 = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	an = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	if an == b4 {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112]))) = b6 + -1
	B = an
i:
	Fn2197(m, B)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B+8))) = bM
	h = B
P:
	if h == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ao = b + 84
	b8 = m.G0
	p = b8 - 16
	m.G0 = p
	ap = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ap == 20193232 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap+84)))
	if b9&536870912 != 0 {
		goto e
	}
	ca = Fn2627(m, ap, 20193232)
	a = m.M
	if ca != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	D = -1
j:
	m.G0 = p + 16
	if D < 0 {
		goto R
	}
	if D != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	q = 0
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	if D < 0 {
		goto T
	}
	if q == 0 {
		goto m
	}
	g = b + 160
	ct = m.G0
	c = ct - 80
	m.G0 = c
	Fn9706(m, c+8, q)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if dn != 1 {
		goto U
	}
	do = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dq
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aC
	aq = 1
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	m.G0 = c + 80
	cx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cx == 1 {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+120))
	if uint32(ba) <= uint32(ar) {
		goto W
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+116))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto o
	}
	Fn2144(m, q)
	a = m.M
o:
	bd = cy + ar<<2
	if ae == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(bd)))
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		bi = as
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bh == 0 {
		goto b
	}
	bi = bh
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
a:
	m.G0 = b + 240
	return
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8571(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
q:
	if T != 0 {
		goto aa
	}
	k = b + 48
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bu + 1
ab:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if cQ == 3 {
		goto ac
	}
	cR = Fn8991(m, k)
	a = m.M
	bv = cR
ad:
	cU = *(*int32)(unsafe.Add(a, uint32(bv)))
	z = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
ae:
	cV = Fn4118(m, z, y)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto r
	}
	Fn2144(m, z)
	a = m.M
r:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	if cV != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dJ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dQ
	cW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cW
	goto a
ag:
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cP = m.G0
	j = cP - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar
	bS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bS | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bS | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19575972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	cO = m.G0
	i = cO - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	bR = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bR)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bR)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19575988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10563(m, b+160, l2)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cz == 0 {
		goto ah
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bQ
	dt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bP
	du = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bO
	dv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bN
	dw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dw
	cA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
	goto a
Q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8571(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn9637(m, b)
	a = m.M
	goto b
M:
	c8 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	bM = c8
	goto N
J:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n != 0 {
		goto ak
	}
	af = 1
t:
	ag = Fn12723(m, 72)
	a = m.M
	if ag == 0 {
		goto ai
	}
	d = b + 40
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aE < 0 {
		goto al
	}
	aF = 3
am:
	switch aF {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	case 7:
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	aK = b + 160
	Fn10560(m, aK, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -2147483564
	base.MemoryCopy(m, ag, aK, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
G:
	ac = bU
	goto H
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = Fn12723(m, n)
	a = m.M
	if G == 0 {
		goto aj
	}
	if n == 0 {
		af = G
		goto t
	}
	base.MemoryCopy(m, G, bZ, n)
	af = G
	goto t
au:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al
	goto c
u:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8633(m, 4, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
	if aJ < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	goto c
as:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
	if 0 <= aI {
		goto au
	}
	goto u
ar:
	aG = -1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b3 != aG {
		goto ax
	}
	aj = aH
	ak = aG
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c7
	goto c
ap:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 0 {
		goto ay
	}
	ah = 4
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = da
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b0)
	goto c
al:
	aF = aE ^ -2147483648
	goto am
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = H << 2
	J = Fn12722(m, I)
	a = m.M
	if J == 0 {
		goto aw
	}
	if I == 0 {
		ah = J
		goto w
	}
	base.MemoryCopy(m, J, b2, I)
	ah = J
	goto w
ax:
	if o == 0 {
		aj = 1
		ak = 0
		goto v
	}
	ai = Fn12722(m, o)
	a = m.M
	if ai == 0 {
		goto av
	}
	if o == 0 {
		goto az
	}
	base.MemoryCopy(m, ai, aH, o)
az:
	aj = ai
	ak = o
	goto v
O:
	L = Fn2372(m, 16)
	a = m.M
	if L == 0 {
		b7 = Fn4137(m)
		a = m.M
		h = b7
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20182860
	aL = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < aL {
		B = L
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = aL + 1
	B = L
	goto i
x:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = E
	goto k
aA:
	v = b + 88
	Q = Fn12722(m, 8)
	a = m.M
	if Q != 0 {
		goto aB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	P = b + 168
	a3 = 0
	cr = m.G0
	a4 = 48
	e = cr - a4
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a3)
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cs)
	Fn11411(m, e+36, e+47)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = de
	m.G0 = e + a4
	df = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	goto x
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	q = a2
	goto k
R:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = ci + 88
	E = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ch
	if E == 0 {
		goto aA
	}
	cj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ck = *(*int32)(unsafe.Add(a, _consts[90]))
	if ck == 2 {
		goto aD
	}
	cl = 0
	cm = m.G0
	u = cm - 16
	m.G0 = u
	a0 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cl
	a1 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 239
	cn = *(*int32)(unsafe.Add(a, _consts[90]))
	if cn != 2 {
		goto aE
	}
	Fn4273(m, a1)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = a0
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cp == co {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = u + 16
aD:
	cq = *(*int32)(unsafe.Add(a, _consts[91]))
	if cj != cq {
		goto aC
	}
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if cb != 20225472 {
		goto aF
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM != -1 {
		aV = aM
		goto z
	}
aF:
	aN = Fn2165(m, h)
	a = m.M
	if aN != -1 {
		aV = aN
		goto z
	}
	t = Fn4125(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	if cc == aO {
		goto aG
	}
	Fn4105(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	D = -1
	goto j
z:
	cg = Fn1781(m, F, h, aV, p+12)
	a = m.M
	if cg != -3 {
		goto aH
	}
	N = 0
	O = -1
h:
	*(*int32)(unsafe.Add(a, uint32(ao))) = N
	D = O
	goto j
aG:
	aP = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if aP != 20193232 {
		goto aI
	}
	aR = 17036955
	aS = aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	cf = Fn4103(m, aS, aR, p)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
	goto g
aI:
	cd = Fn2627(m, aP, 20193232)
	a = m.M
	if cd != 0 {
		goto aK
	}
	aQ = 17036996
aL:
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = aQ
	aS = ce
	goto aJ
aK:
	aQ = 17036955
	goto aL
aH:
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if C == 0 {
		aW = 0
		N = aW
		O = aW
		goto h
	}
	aX = 1
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		N = C
		O = aX
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	N = C
	O = aX
	goto h
aE:
	Fn11406(m, u+4)
	a = m.M
	goto y
aB:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765396
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a5)
	goto x
m:
	if ae == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
T:
	Fn8988(m, b+40)
	a = m.M
	goto m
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
U:
	if !(4294967295 < uint64(aC)) {
		*(*uint32)(unsafe.Add(a, uint32(g)+4)) = uint32(aC)
		aq = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	cu = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if cu != 0 {
		goto aN
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cv
	dr = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dr
	R = Fn12722(m, 12)
	a = m.M
	if R == 0 {
		goto aM
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cw
	ds = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(R))) = ds
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = R
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a8)
	aq = a9
	goto n
ah:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	T = Fn862(m, cB, S)
	a = m.M
	if T != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
		br = 0
		goto p
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = cD + 88
	U = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cC
	if U == 0 {
		goto aO
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cF = *(*int32)(unsafe.Add(a, _consts[90]))
	if cF == 2 {
		goto aP
	}
	cG = 0
	cH = m.G0
	w = cH - 16
	m.G0 = w
	bm = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cG
	bn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 239
	cI = *(*int32)(unsafe.Add(a, _consts[90]))
	if cI != 2 {
		goto aQ
	}
	Fn4273(m, bn)
	a = m.M
	cJ = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bm
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cK == cJ {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = w + 16
aP:
	cL = *(*int32)(unsafe.Add(a, _consts[91]))
	if cE == cL {
		goto ag
	}
	V = b + 128
	bo = 0
	cM = m.G0
	bp = 48
	f = cM - bp
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bo)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cN)
	Fn11411(m, f+36, f+47)
	a = m.M
	dx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = dA
	m.G0 = f + bp
aR:
	X = b + 128
	dB = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	br = 1
	goto p
aO:
	x = b + 128
	W = Fn12722(m, 8)
	a = m.M
	if W != 0 {
		goto aS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn11406(m, w+4)
	a = m.M
	goto A
aS:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(W))) = 19765396
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bq)
	goto aR
af:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto aT
	}
	au = 1
B:
	av = Fn12723(m, 72)
	a = m.M
	if av == 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bB < 0 {
		goto aU
	}
	bC = 3
aV:
	switch bC {
	default:
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	case 4:
		goto aZ
	case 5:
		goto a0
	case 6:
		goto a1
	case 7:
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
d:
	bH = b + 160
	Fn10560(m, bH, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -2147483613
	base.MemoryCopy(m, av, bH, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if cX == bI {
		goto a
	}
	if at == 0 {
		goto a3
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if bJ == 0 {
		goto a4
	}
	m.T0[bJ].(func(*base.Module, int32))(m, at)
	a = m.M
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if c3 == 0 {
		goto a
	}
	Fn12726(m, at)
	a = m.M
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	goto a
C:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cS != 1 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cT != 0 {
		goto C
	}
	bv = b + 72
	goto ad
aT:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = Fn12723(m, r)
	a = m.M
	if Y == 0 {
		goto Z
	}
	if r == 0 {
		au = Y
		goto B
	}
	base.MemoryCopy(m, Y, cY, r)
	au = Y
	goto B
a5:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	goto d
D:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8633(m, 4, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
	if bG < 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	goto d
a1:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bF + 1
	if 0 <= bF {
		goto a5
	}
	goto D
a0:
	bD = -1
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c2 != bD {
		goto a8
	}
	ay = bE
	az = bD
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto d
aZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c9
	goto d
aY:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 0 {
		goto a9
	}
	aw = 4
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	goto d
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	goto d
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cZ)
	goto d
aU:
	bC = bB ^ -2147483648
	goto aV
a9:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = Z << 2
	ab = Fn12722(m, aa)
	a = m.M
	if ab == 0 {
		goto a7
	}
	if aa == 0 {
		aw = ab
		goto F
	}
	base.MemoryCopy(m, ab, c1, aa)
	aw = ab
	goto F
a8:
	if s == 0 {
		ay = 1
		az = 0
		goto E
	}
	ax = Fn12722(m, s)
	a = m.M
	if ax == 0 {
		goto a6
	}
	if s == 0 {
		goto ba
	}
	base.MemoryCopy(m, ax, bE, s)
ba:
	ay = ax
	az = s
	goto E
a3:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[80]))
	if !(c4 < c5) {
		Fn8601(m, A)
		a = m.M
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto a
	}
	Fn2144(m, A)
	a = m.M
	goto a
}
func Fn10667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aR, b, K, aa, aS, aT, ab, h, i, ac, aU, ad, ae, L, N, aV int32
	var O, af, aW, ag, aX, ah, aY, ai, aZ, aj, a0, w, a1, j, a2, k int32
	var a3, a4, ak, a5, l, P, al, am, c, x, Q, n, a6, y, z, R int32
	var a7, a8, an, ao, d, a9, o, ba, bb, ap, bc, p, S, q, bd, A int32
	var B, T, be, bf, aq, ar, as, r, e, C, U, at, s, bg, D, E int32
	var V, bh, bi, au, av, aw, t, f, F, W, ax, ay, bj, bk, u, bl int32
	var G, H, X, bm, bn, az, aA, aB, v, g, I, Y, aC, aD, bo, bp int32
	var bq, aE, J, br, bs, bt, bu, aF, aG, aH int32
	var bv, bw, bx, by, Z, bz, bA, bB, bC, bD, bE, bF, bG, aI, bH, bI int64
	var bJ, aJ, bK, bL, bM, aK, bN, bO, bP, bQ, bR, bS, bT, bU, aL, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, aM, b3, b4, b5, b6, b7, aN, aO, aP int64
	var aQ, b8, b9, ca, cb int64
	aR = m.G0
	b = aR - 176
	m.G0 = b
	Fn10724(m, b+96, l2, l3)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == -1 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS
	bv = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
a:
	m.G0 = b + 176
	return
n:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aT {
	default:
	case 1:
		goto o
	case 2:
		ab = K
		goto d
	}
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10191(m, b+24, b+104)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac == -1 {
		goto p
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bC
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
f:
	if i < 0 {
		goto q
	}
	aF = 2
r:
	switch aF {
	case 0, 1:
		goto a
	case 2:
		goto s
	default:
	}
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
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ab)
	goto e
o:
	if K&255 != 0 {
		goto e
	}
	ab = 0
	goto d
p:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == -2 {
		O = 0
		goto g
	}
	ae = b + 136
	Fn10382(m, ae, b+8, l1)
	a = m.M
	L = Fn10098(m, ae, 19766104)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if L&255 != 0 {
		goto t
	}
	if N < 1 {
		O = L
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn12726(m, aV)
	a = m.M
	O = L
g:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af == -2 {
		goto u
	}
	aW = Fn10098(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(aW) {
		goto v
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ag == -2 {
		goto w
	}
	aX = Fn10098(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(aX) {
		goto x
	}
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ah == -2 {
		goto y
	}
	aY = Fn10098(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(aY) < 0 {
		goto z
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ai == -2 {
		goto A
	}
	aZ = Fn10098(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(aZ) < 1 {
		goto B
	}
A:
	if i < 0 {
		goto C
	}
	aj = 2
D:
	switch aj {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		J = h
		goto c
	}
	aE = Fn1669(m, Z)
	a = m.M
	if aE == 0 {
		goto G
	}
	J = aE
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br < 1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bs)
	a = m.M
	goto a
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt < 1 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bu)
	a = m.M
	goto f
H:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aQ
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aP
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aO
	ca = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aN
	cb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cb
	bo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp < aD {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bq)
	a = m.M
	goto a
B:
	if ai == -1 {
		goto N
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	u = b + 136
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if G != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 17179869184
P:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	az = bm
	aA = bn
	aM = b0<<32 | b1
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	v = b + 136
	g = Fn12722(m, 72)
	a = m.M
	if g == aB {
		goto R
	}
	if l3 == 0 {
		Y = 1
		goto h
	}
	I = Fn12722(m, l3)
	a = m.M
	if I == 0 {
		goto S
	}
	if l3 == 0 {
		Y = I
		goto h
	}
	base.MemoryCopy(m, I, l2, l3)
	Y = I
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	b3 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	Fn8835(m, b+136, b+64)
	a = m.M
	if i != 0 {
		Fn12726(m, h)
		a = m.M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bj != 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = bk
	goto c
E:
	ay = Fn1650(m, Z)
	a = m.M
	if ay == 0 {
		goto T
	}
	J = ay
	goto c
z:
	if ah == -1 {
		goto U
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	s = b + 136
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if D != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 17179869184
W:
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = bh
	av = bi
	aL = bS<<32 | bT
X:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	t = b + 136
	f = Fn12722(m, 72)
	a = m.M
	if f == aw {
		goto Y
	}
	if l3 == 0 {
		W = 1
		goto i
	}
	F = Fn12722(m, l3)
	a = m.M
	if F == 0 {
		goto Z
	}
	if l3 == 0 {
		W = F
		goto i
	}
	base.MemoryCopy(m, F, l2, l3)
	W = F
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	bV = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
x:
	if ag == -1 {
		goto aa
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	q = b + 136
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if A != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 17179869184
ac:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = be
	ar = bf
	aK = bK<<32 | bL
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483627
	r = b + 136
	e = Fn12722(m, 72)
	a = m.M
	if e == as {
		goto ae
	}
	if l3 == 0 {
		U = 1
		goto j
	}
	C = Fn12722(m, l3)
	a = m.M
	if C == 0 {
		goto af
	}
	if l3 == 0 {
		U = C
		goto j
	}
	base.MemoryCopy(m, C, l2, l3)
	U = C
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	bN = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
v:
	if af == -1 {
		goto ag
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	n = b + 136
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 17179869184
ai:
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aJ = bH<<32 | bI
	an = a7
	ao = a8
aj:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto I
	}
	if l3 == 0 {
		S = 1
		goto k
	}
	a9 = m.G0
	o = a9 - 16
	m.G0 = o
	if 1 <= uint32(l3) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	ba = Fn12730(m, o+12, 4, l3)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ba != 0 {
		goto al
	}
	ap = bb
am:
	p = ap
an:
	m.G0 = o + 16
	if p == 0 {
		goto H
	}
	if l3 == 0 {
		S = p
		goto k
	}
	base.MemoryCopy(m, p, l2, l3)
	S = p
k:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
t:
	if !(N < 1) {
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, a0)
		a = m.M
	}
	if ad == -1 {
		goto ao
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto ap
	}
	P = 4
l:
	al = w
	aI = bF<<32 | base.I64_extend_i32_u(w)
	am = P
aq:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto K
	}
	if l3 == 0 {
		Q = 1
		goto m
	}
	x = Fn12723(m, l3)
	a = m.M
	if x == 0 {
		goto J
	}
	if l3 == 0 {
		Q = x
		goto m
	}
	base.MemoryCopy(m, x, l2, l3)
	Q = x
m:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
C:
	aj = i ^ -2147483648
	goto D
ao:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = -2147483648
	aI = bG
	am = N
	goto aq
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = w << 2
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	if 4 <= uint32(j) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	a3 = Fn12730(m, k+12, 4, j)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 != 0 {
		goto as
	}
	ak = a4
at:
	l = ak
au:
	m.G0 = k + 16
	if l == 0 {
		goto L
	}
	if j == 0 {
		P = l
		goto l
	}
	base.MemoryCopy(m, l, a1, j)
	P = l
	goto l
ar:
	a5 = Fn12722(m, j)
	a = m.M
	l = a5
	goto au
as:
	ak = 0
	goto at
ag:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aJ = bJ
	an = O
	ao = -2147483648
	goto aj
ah:
	z = y << 2
	R = Fn12722(m, z)
	a = m.M
	if R == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if z == 0 {
		goto aw
	}
	base.MemoryCopy(m, R, a6, z)
aw:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	goto ai
av:
	Fn8633(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bc = Fn12722(m, l3)
	a = m.M
	p = bc
	goto an
al:
	ap = 0
	goto am
aa:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aq = l1
	ar = -2147483648
	aK = bM
	goto ad
ab:
	B = A << 2
	T = Fn12722(m, B)
	a = m.M
	if T == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if B == 0 {
		goto ay
	}
	base.MemoryCopy(m, T, bd, B)
ay:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	goto ac
ax:
	Fn8633(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	au = l1
	av = -2147483648
	aL = bU
	goto X
V:
	E = D << 2
	V = Fn12722(m, E)
	a = m.M
	if V == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	if E == 0 {
		goto aA
	}
	base.MemoryCopy(m, V, bg, E)
aA:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	goto W
az:
	Fn8633(m, 4, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	az = l1
	aA = -2147483648
	aM = b2
	goto Q
O:
	H = G << 2
	X = Fn12722(m, H)
	a = m.M
	if X == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	if H == 0 {
		goto aC
	}
	base.MemoryCopy(m, X, bl, H)
aC:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = G
	goto P
aB:
	Fn8633(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 8, 72)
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
s:
	if i == 0 {
		goto a
	}
	Fn12726(m, h)
	a = m.M
	goto a
q:
	aF = i ^ -2147483648
	goto r
}
func Fn10845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, F, P, aW, aX, Q, j, k, R, aY, S, T, U, V, aZ int32
	var G, a0, H, a1, W, a2, X, a3, Y, a4, v, a5, l, a6, n, a7 int32
	var a8, Z, a9, o, I, aa, ab, e, ac, ad, p, ba, w, x, J, bb int32
	var bc, ae, af, f, ag, ah, q, bd, y, z, K, be, bf, ai, aj, g int32
	var ak, al, r, bg, A, B, L, bh, bi, am, an, ao, s, bj, h, c int32
	var ap, aq, ar, bk, bl, t, bm, C, D, N, bn, bo, as, at, au, u int32
	var bp, i, d, av, aw, ax, bq, br, bs, ay, E, bt, bu, bv, bw, az int32
	var aA, aB int32
	var bx, by, bz, bA, O, bB, bC, bD, bE, bF, bG, bH, bI, aC, bJ, bK int64
	var bL, aD, bM, bN, bO, aE, bP, bQ, bR, aF, bS, aG, aH, aI, aJ, aK int64
	var bT, bU, bV, aL, bW, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bX, bY int64
	var bZ, b0 int64
	aV = m.G0
	b = aV - 176
	m.G0 = b
	Fn10904(m, b+96, l2, l3)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == -1 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW
	bx = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
a:
	m.G0 = b + 176
	return
h:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aX {
	default:
	case 1:
		goto i
	case 2:
		Q = F
		goto d
	}
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10191(m, b+24, b+104)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == -1 {
		goto j
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
f:
	if k < 0 {
		goto k
	}
	az = 2
l:
	switch az {
	case 0, 1:
		goto a
	case 2:
		goto m
	default:
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(Q)
	goto e
i:
	if F&255 != 0 {
		goto e
	}
	Q = 0
	goto d
j:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == -2 {
		goto n
	}
	T = b + 136
	Fn10382(m, T, b+8, l1)
	a = m.M
	U = Fn10098(m, T, 19766104)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U&255 != 0 {
		goto o
	}
	if !(V < 1) {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, aZ)
		a = m.M
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G == -2 {
		goto p
	}
	a0 = Fn10098(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(a0) {
		goto q
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if H == -2 {
		goto r
	}
	a1 = Fn10098(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(a1) {
		goto s
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if W == -2 {
		goto t
	}
	a2 = Fn10098(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(a2) < 0 {
		goto u
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if X == -2 {
		goto v
	}
	a3 = Fn10098(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(a3) < 1 {
		goto w
	}
v:
	if k < 0 {
		goto x
	}
	Y = 2
y:
	switch Y {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		E = j
		goto c
	}
	ay = Fn1669(m, O)
	a = m.M
	if ay == 0 {
		goto B
	}
	E = ay
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bt < 1 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bu)
	a = m.M
	goto a
b:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bv < 1 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bw)
	a = m.M
	goto f
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8571(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aU
	bX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aT
	bY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aS
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aR
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br < ax {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12726(m, bs)
	a = m.M
	goto a
w:
	if X == -1 {
		goto H
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	t = b + 136
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if C != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 17179869184
J:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	as = bn
	at = bo
	aL = bT<<32 | bU
K:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = at
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	u = b + 136
	bp = m.G0
	i = bp - 48
	m.G0 = i
	d = Fn12722(m, 72)
	a = m.M
	if d == au {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = av + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	aw = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bW
	aM = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aQ
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = i + 48
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	Fn8835(m, b+136, b+64)
	a = m.M
	if k != 0 {
		Fn12726(m, j)
		a = m.M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk != 0 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E = bl
	goto c
z:
	ar = Fn1650(m, O)
	a = m.M
	if ar == 0 {
		goto N
	}
	E = ar
	goto c
u:
	if W == -1 {
		goto O
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	r = b + 136
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if A != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 17179869184
Q:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	am = bh
	an = bi
	aF = bP<<32 | bQ
R:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	s = b + 136
	bj = m.G0
	h = bj - 48
	m.G0 = h
	c = Fn12722(m, 72)
	a = m.M
	if c == ao {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	aq = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	bS = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bS
	aG = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aK
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = h + 48
	goto b
s:
	if H == -1 {
		goto U
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	q = b + 136
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if y != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 17179869184
W:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ai = be
	aE = bM<<32 | bN
	aj = bf
X:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak + 1
Y:
	al = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	if G == -1 {
		goto Z
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	p = b + 136
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 17179869184
ab:
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ae = bb
	aD = bJ<<32 | bK
	af = bc
ac:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag + 1
ad:
	ah = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	if !(V < 1) {
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, a4)
		a = m.M
	}
	if S == -1 {
		goto ae
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto af
	}
	I = 4
g:
	aa = v
	aC = bH<<32 | base.I64_extend_i32_u(v)
	ab = I
ag:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ac {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac + 1
ah:
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
x:
	Y = k ^ -2147483648
	goto y
ae:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = -2147483648
	aC = bI
	ab = U
	goto ag
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = v << 2
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	if 4 <= uint32(l) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	a7 = Fn12730(m, n+12, 4, l)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if a7 != 0 {
		goto aj
	}
	Z = a8
ak:
	o = Z
al:
	m.G0 = n + 16
	if o == 0 {
		goto F
	}
	if l == 0 {
		I = o
		goto g
	}
	base.MemoryCopy(m, o, a5, l)
	I = o
	goto g
ai:
	a9 = Fn12722(m, l)
	a = m.M
	o = a9
	goto al
aj:
	Z = 0
	goto ak
Z:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ae = G
	aD = bL
	af = -2147483648
	goto ac
aa:
	x = w << 2
	J = Fn12722(m, x)
	a = m.M
	if J == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	if x == 0 {
		goto an
	}
	base.MemoryCopy(m, J, ba, x)
an:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	goto ab
am:
	Fn8633(m, 4, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ai = H
	aE = bO
	aj = -2147483648
	goto X
V:
	z = y << 2
	K = Fn12722(m, z)
	a = m.M
	if K == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	if z == 0 {
		goto ap
	}
	base.MemoryCopy(m, K, bd, z)
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	goto W
ao:
	Fn8633(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	am = l1
	an = -2147483648
	aF = bR
	goto R
P:
	B = A << 2
	L = Fn12722(m, B)
	a = m.M
	if L == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	if B == 0 {
		goto ar
	}
	base.MemoryCopy(m, L, bg, B)
ar:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	goto Q
aq:
	Fn8633(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	as = l1
	at = -2147483648
	aL = bV
	goto K
I:
	D = C << 2
	N = Fn12722(m, D)
	a = m.M
	if N == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	if D == 0 {
		goto at
	}
	base.MemoryCopy(m, N, bm, D)
at:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	goto J
as:
	Fn8633(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if k == 0 {
		goto a
	}
	Fn12726(m, j)
	a = m.M
	goto a
k:
	az = k ^ -2147483648
	goto l
}
func Fn11001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b3, b, as, b4, b5, b6, b7, P, at, aK, b8, aL, aM, aN, aO int32
	var aP, aQ, b9, au, av, aR, aS, aT, ca, cb, j, aU, aV, aW, aX, cc int32
	var cd, aY, k, ce, cf, aZ, aw, Q, ax, ay, a0, a1, a2, az, a3, cg int32
	var a4, aA, aB, ch, ci, a5, l, cj, ck, a6, R, a7, a8, S, a9, ba int32
	var bb, cl, n, o, T, cm, bc, H, bd, cn, co, p, cp, cq, be, U int32
	var cr, cs, ct, cu, q, bf, bg, cv, cw, cx, cy, V, bh, cz, bi, c int32
	var cA, r, W, bj, I, s, cB, t, bk, X, cC, cD, cE, Y, bl, bm int32
	var bn, bo, cF, bp, bq, cG, g, cH, cI, br, Z, cJ, cK, cL, cM, u int32
	var bs, bt, cN, cO, cP, cQ, aa, bu, cR, bv, d, cS, v, ab, bw, cT int32
	var J, w, cU, x, bx, ac, cV, cW, cX, ad, by, bz, bA, bB, ae, cY int32
	var bC, cZ, c0, c1, aC, bD, c2, K, af, c3, c4, aD, ag, h, i, y int32
	var c5, c6, bE, ah, c7, c8, c9, da, z, bF, bG, db, dc, dd, de, ai int32
	var bH, df, bI, e, dg, A, aj, bJ, L, B, dh, C, bK, ak, di, dj int32
	var dk, al, bL, bM, bN, bO, dl, bP, dm, dn, do, bQ, dp, N, am, bR int32
	var bS, bT, bU, dq, aE, dr, D, ds, E, aF, aG, aH, aI, aJ, bV, bW int32
	var bX, bY, bZ, an, O, F, ao, ap, dt, du, b0, aq, b1, b2, dv, G int32
	var dw, dx, f, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed int64
	_, _ = b8, dy
	ar = 0
	b3 = m.G0
	b = b3 - 256
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, _consts[80]))
	if as <= -1 {
		goto t
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = as + 1
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if b5 == b4 {
		goto u
	}
	b6 = 0
	b7 = m.G0
	P = b7 - 16
	m.G0 = P
	at = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if at == 1 {
		goto v
	}
	aK = at
w:
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aK)
	if at != 1 {
		goto e
	}
	b8 = 0
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(P)+15)) = uint8(aL)
	if aL == aM {
		goto x
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[95]))
	if aO == aN {
		goto y
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[96]))
	b9 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, _consts[97])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[95])) = aP
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(aP)
	au = aN
z:
	av = *(*int32)(unsafe.Add(a, uint32(aQ+au)))
	aR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aS
	if aS != 0 {
		goto j
	}
	Fn2144(m, av)
	a = m.M
j:
	aT = au + 4
	if aO<<2 != aT {
		au = aT
		goto z
	}
	if b9 == 0 {
		goto e
	}
	Fn12725(m, aQ)
	a = m.M
e:
	m.G0 = P + 16
u:
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	default:
	}
	cb = m.G0
	j = cb - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(j))) = 19589652
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16780778, j+8, 19589672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = dz + -1
	m.G0 = b + 256
	return f
c:
	if an == 0 {
		f = ao
		goto a
	}
	if ap != 1 {
		goto G
	}
	if O != 0 {
		goto H
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = du + 88
	aq = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = F
	if aq == dt {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b2
	if b2 != 0 {
		goto d
	}
	Fn2144(m, aq)
	a = m.M
d:
	f = 0
	goto a
k:
	an = bV
	O = bW
	F = bX
	ao = bY
	ap = bZ
	goto c
f:
	an = aF
	O = aG
	F = aH
	ao = aI
	ap = aJ
	goto c
I:
	Fn8544(m, 19764928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8544(m, 19764928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8570(m, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ds = m.G0
	E = ds - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(E))) = 19579800
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(E)
	Fn8594(m, 16963262, E+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dr = m.G0
	D = dr - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(D))) = 19579800
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(D)
	Fn8594(m, 16963262, D+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dq = m.G0
	aE = dq - 16
	m.G0 = aE
	if as != -1 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, aE+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aK = b6
	goto w
y:
	ca = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(ca)
	goto e
x:
	Fn10203(m, P+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bT = 20199428
	bU = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741824 <= bU {
		f = bT
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bU + 1
	f = bT
	goto a
E:
	bR = 20199428
	bS = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741824 <= bS {
		f = bR
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bS + 1
	f = bR
	goto a
D:
	if l0 == 0 {
		goto K
	}
	if l1 == 0 {
		goto I
	}
	y = Fn2159(m, l0, l1, 2)
	a = m.M
	if y != 0 {
		goto R
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = c6 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = c5
	if ah == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c8 = *(*int32)(unsafe.Add(a, _consts[90]))
	if c8 == 2 {
		goto T
	}
	c9 = 0
	da = m.G0
	z = da - 16
	m.G0 = z
	bF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = c9
	bG = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b + 255
	db = *(*int32)(unsafe.Add(a, _consts[90]))
	if db != 2 {
		goto U
	}
	Fn4273(m, bG)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bF
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if dd == dc {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = z + 16
T:
	de = *(*int32)(unsafe.Add(a, _consts[91]))
	if c7 == de {
		goto J
	}
	ai = b + 16
	bH = 0
	df = m.G0
	bI = 48
	e = df - bI
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bH)
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dg)
	Fn11411(m, e+36, e+47)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = d5
	m.G0 = e + bI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
V:
	L = b + 16
	d6 = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d9
	bP = L
W:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	do = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bV = 1
	bW = dn
	bX = dm
	bY = bP
	bZ = do
	goto k
C:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if cc == 3 {
		aZ = 20512664
		goto X
	}
	cd = m.G0
	aY = 16
	k = cd - aY
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	Fn8573(m, b+128, 20512624, 4599, 19579800, 10, k+4)
	a = m.M
	m.G0 = k + aY
	ce = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ce != 0 {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aZ = cf
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aw == Q {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw+172)))
	if ax != 0 {
		goto Y
	}
	ay = aw
Z:
	if ay != Q {
		goto aa
	}
	aB = 1
n:
	if aB != 0 {
		goto m
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if ch == 3 {
		a6 = 20512664
		goto ab
	}
	ci = m.G0
	a5 = 16
	l = ci - a5
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	Fn8573(m, b+128, 20512624, 4599, 19579800, 10, l+4)
	a = m.M
	m.G0 = l + a5
	cj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cj != 0 {
		goto O
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a6 = ck
ab:
	R = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a8 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8 + 1
ad:
	S = Fn12723(m, 8)
	a = m.M
	if S == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = l1
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn8641(m, b+56, 19938634, 5, b+96)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741824 <= bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = bb + 1
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cl == 0 {
		h = l1
		i = R
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto af
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T == 0 {
		goto ag
	}
	m.T0[T].(func(*base.Module, int32))(m, o)
	a = m.M
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cm == 0 {
		h = T
		i = o
		goto b
	}
	Fn12726(m, o)
	a = m.M
	h = T
	i = o
b:
	aF = 0
	aG = h
	aH = i
	aI = 20199428
	aJ = ar
	goto f
B:
	aW = 20199428
	aX = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741824 <= aX {
		f = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = aX + 1
	f = aW
	goto a
A:
	aU = 20199428
	aV = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741824 <= aV {
		f = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = aV + 1
	f = aU
	goto a
af:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c3 < c4 {
		goto ah
	}
	Fn8601(m, n)
	a = m.M
	h = l1
	i = o
	goto b
m:
	bc = 12
	H = *(*int32)(unsafe.Add(a, uint32(l1+bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+bc)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Fn2159(m, cn, co, 2)
	a = m.M
	if p != 0 {
		goto ai
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	be = cq + 88
	U = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cp
	if U == 0 {
		goto aj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cs = *(*int32)(unsafe.Add(a, _consts[90]))
	if cs == 2 {
		goto ak
	}
	ct = 0
	cu = m.G0
	q = cu - 16
	m.G0 = q
	bf = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ct
	bg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 255
	cv = *(*int32)(unsafe.Add(a, _consts[90]))
	if cv != 2 {
		goto al
	}
	Fn4273(m, bg)
	a = m.M
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bf
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cx == cw {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 16
ak:
	cy = *(*int32)(unsafe.Add(a, _consts[91]))
	if cr == cy {
		goto M
	}
	V = b + 176
	bh = 0
	cz = m.G0
	bi = 48
	c = cz - bi
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bh)
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cA)
	Fn11411(m, c+36, c+47)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = dD
	m.G0 = c + bi
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
am:
	I = b + 176
	dE = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	bp = I
an:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	bC = bp
ao:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bV = 1
	bW = c0
	bX = cZ
	bY = bC
	bZ = c1
	goto k
g:
	aB = aA
	goto n
Y:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if a2 < 1 {
		aA = a1
		goto g
	}
	az = ax + 16
	a3 = a2
ap:
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if cg == Q {
		goto aq
	}
	a4 = a3 + -1
	if a4 == 0 {
		aA = a1
		goto g
	}
	az = az + 4
	a3 = a4
	goto ap
ar:
	aA = base.B2i32(Q == 20217688)
	goto g
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(ay+128)))
	if a0 != 0 {
		ay = a0
		goto Z
	}
	goto ar
aq:
	aB = 1
	goto n
p:
	bD = 0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if c2 != 0 {
		goto as
	}
	K = 20150632
at:
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		aF = bD
		aG = l1
		aH = af
		aI = K
		aJ = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
	an = bD
	O = l1
	F = af
	ao = K
	ap = H
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(aC)
	goto p
au:
	aC = base.B2i32(H == 0)
	goto h
av:
	bq = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if cG != 1 {
		aC = bq
		goto h
	}
	if bd == 0 {
		goto au
	}
	if H == 0 {
		aC = bq
		goto h
	}
	g = Fn2159(m, bd, H, 2)
	a = m.M
	if g != 0 {
		goto aw
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	br = cI + 88
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cH
	if Z == 0 {
		goto ax
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cK = *(*int32)(unsafe.Add(a, _consts[90]))
	if cK == 2 {
		goto ay
	}
	cL = 0
	cM = m.G0
	u = cM - 16
	m.G0 = u
	bs = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cL
	bt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 255
	cN = *(*int32)(unsafe.Add(a, _consts[90]))
	if cN != 2 {
		goto az
	}
	Fn4273(m, bt)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = bs
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cP == cO {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = u + 16
ay:
	cQ = *(*int32)(unsafe.Add(a, _consts[91]))
	if cJ == cQ {
		goto L
	}
	aa = b + 216
	bu = 0
	cR = m.G0
	bv = 48
	d = cR - bv
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bu)
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cS)
	Fn11411(m, d+36, d+47)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = dT
	m.G0 = d + bv
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 1
aA:
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(cT)
	J = b + 216
	dU = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	ae = J
i:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cY != 1 {
		goto p
	}
	bC = ae
	goto ao
ai:
	s = b + 128
	cB = m.G0
	t = cB - 48
	m.G0 = t
	bk = Fn2163(m, p)
	a = m.M
	if -1 < bk {
		goto aB
	}
	X = Fn4125(m)
	a = m.M
	if X == 0 {
		goto aC
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cD = *(*int32)(unsafe.Add(a, _consts[90]))
	if cD == 2 {
		goto aD
	}
	Fn8564(m, t+47)
	a = m.M
aD:
	cE = *(*int32)(unsafe.Add(a, _consts[91]))
	if cC == cE {
		goto aE
	}
	Fn8565(m, t+8, X)
	a = m.M
aF:
	Y = t + 8
	dI = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dL
	bm = 1
aG:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bm)
	m.G0 = t + 48
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto r
	}
	Fn2144(m, p)
	a = m.M
r:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if cF != 1 {
		goto av
	}
	bp = p
	goto an
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	r = b + 176
	W = Fn12722(m, 8)
	a = m.M
	if W != 0 {
		goto aH
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn11406(m, q+4)
	a = m.M
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(W))) = 19765396
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bj)
	goto am
aE:
	Fn8570(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(base.B2i32(bk != bl))
	bm = bl
	goto aG
aC:
	Fn8566(m, t+8)
	a = m.M
	goto aF
aw:
	w = b + 88
	cU = m.G0
	x = cU - 48
	m.G0 = x
	bx = Fn2163(m, g)
	a = m.M
	if -1 < bx {
		goto aI
	}
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto aJ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cW = *(*int32)(unsafe.Add(a, _consts[90]))
	if cW == 2 {
		goto aK
	}
	Fn8564(m, x+47)
	a = m.M
aK:
	cX = *(*int32)(unsafe.Add(a, _consts[91]))
	if cV == cX {
		goto aL
	}
	Fn8565(m, x+8, ac)
	a = m.M
aM:
	ad = x + 8
	dY = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = d1
	bz = 1
aN:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bz)
	m.G0 = x + 48
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		ae = g
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		ae = g
		goto i
	}
	Fn2144(m, g)
	a = m.M
	ae = g
	goto i
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	v = b + 216
	ab = Fn12722(m, 8)
	a = m.M
	if ab != 0 {
		goto aO
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn11406(m, u+4)
	a = m.M
	goto q
aO:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ab))) = 19765396
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bw)
	goto aA
aL:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(base.B2i32(bx != by))
	bz = by
	goto aN
aJ:
	Fn8566(m, x+8)
	a = m.M
	goto aM
as:
	K = 20150616
	goto at
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		h = l1
		i = aD
		goto b
	}
	ag = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		h = l1
		i = ag
		goto b
	}
	Fn2144(m, n)
	a = m.M
	h = l1
	i = ag
	goto b
aP:
	bQ = 0
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if dp != 0 {
		goto aQ
	}
	N = 20150616
aR:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		aF = bQ
		aG = l1
		aH = am
		aI = N
		aJ = ar
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
	an = bQ
	O = l1
	F = am
	ao = N
	ap = ar
	goto c
R:
	B = b + 128
	dh = m.G0
	C = dh - 48
	m.G0 = C
	bK = Fn2163(m, y)
	a = m.M
	if -1 < bK {
		goto aS
	}
	ak = Fn4125(m)
	a = m.M
	if ak == 0 {
		goto aT
	}
	di = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dj = *(*int32)(unsafe.Add(a, _consts[90]))
	if dj == 2 {
		goto aU
	}
	Fn8564(m, C+47)
	a = m.M
aU:
	dk = *(*int32)(unsafe.Add(a, _consts[91]))
	if di == dk {
		goto aV
	}
	Fn8565(m, C+8, ak)
	a = m.M
aW:
	al = C + 8
	ea = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ed
	bM = 1
aX:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bM)
	m.G0 = C + 48
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if dl == 0 {
		goto aP
	}
	bP = y
	goto W
S:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	A = b + 16
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto aY
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11406(m, z+4)
	a = m.M
	goto l
aY:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bJ)
	goto V
aV:
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(base.B2i32(bK != bL))
	bM = bL
	goto aX
aT:
	Fn8566(m, C+8)
	a = m.M
	goto aW
aQ:
	N = 20150632
	goto aR
Q:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dw = *(*int32)(unsafe.Add(a, uint32(F+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(F+12)))
	Fn8567(m, O, dw, dx)
	a = m.M
	goto d
G:
	dv = m.G0
	G = dv - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(G))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(G)
	Fn8594(m, 16780778, G+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cu, dW, cv, bb, bc, dX, dY, dZ, d0, d1, d2, bd, be, c, ap, aq int32
	var J, bf, bg, bh, ar, D, as, bi, bj, bk, bl, y, at, cw, bm, d3 int32
	var au, d4, cx, bn, cy, d5, K, d6, av, bo, cz, cA, d7, bp, d8, d9 int32
	var cB, cC, ea, eb, ec, cD, L, bq, br, N, d, O, bs, aw, P, z int32
	var bt, bu, Q, A, E, e, bv, R, F, ax, f, S, B, ay, T, bw int32
	var cE, bx, b, by, bz, bA, cF, cG, bB, bC, bD, bE, bF, cH, cI, ed int32
	var g, U, cJ, bG, bH, az, cK, bI, cL, cM, aA, bJ, cN, cO, cP, ee int32
	var bK, cQ, cR, bL, cS, ef, h, eg, i, eh, j, cT, bM, bN, bO, cU int32
	var bP, ei, k, aB, V, W, bQ, bR, aC, cV, bS, cW, cX, aD, bT, cY int32
	var cZ, ej, bU, c0, c1, bV, c2, ek, l, el, n, em, o, aE, bW, en int32
	var p, X, c3, aF, c4, c5, bX, c6, aG, bY, Y, bZ, c7, c8, b0, c9 int32
	var da, db, b1, aH, b2, aI, dc, b3, b4, b5, b6, dd, de, aJ, df, b7 int32
	var dg, dh, aK, b8, di, dj, dk, eo, b9, dl, dm, ca, dn, ep, q, eq int32
	var r, er, s, cb, cc, cd, es, t, do, Z, aL, aM, aa, C, ab, aN int32
	var aO, ac, G, aP, aQ, ad, H, ae, I, aR, af, ce, aS, cf, aT, aU int32
	var cg, ch, ci, cj, ck, dp, ag, cl, cm, aV, dq, cn, dr, ds, aW, co int32
	var dt, du, dv, et, cp, dw, dx, cq, dy, eu, u, ev, v, ew, w, dz int32
	var cr, cs, dA, ah, ai, aj, ak, aX, aY, al, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, dB, ct, am, an, ao, ex, ey, ez, dC, eA int32
	var dD, dE, eB, x int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV int64
	cu = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	cv = dW & 31
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == cu {
		ct = l0
		am = l1
		an = l2
		ao = cv
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = l0
	be = l1
	c = l2
	ap = cv
	aq = bb
	J = bc
	bf = bc + bb*20
	bg = l2 + 65
	bh = l1 + 72
	ar = l2 + 64
	D = dX
	as = dY
	bi = dZ
	bj = d0
	bk = d1
	bl = d2
	y = 0
	at = bc
	cw = cu
s:
	if y == aq {
		goto t
	}
	bm = y << (uint(ap) % 32)
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if d3 == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(J+y*20)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cx = int32(uint32(bm) >> (uint(d4) % 32))
	if uint32(cx) < 2 {
		goto v
	}
	if au == 0 {
		goto w
	}
	bn = cx + -2
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(cy) <= uint32(bn) {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = d5 + bn*12
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = au
	bo = d6 + 4
y:
	if uint32(D) <= uint32(av) {
		cB = av
		goto k
	}
	cz = as + av<<3
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != d8 {
		goto z
	}
	Fn11028(m, K)
	a = m.M
z:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(d9+bp<<2))) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bp + 1
	if cA != 0 {
		av = cA
		bo = bo + 4
		goto y
	}
u:
	cC = *(*int32)(unsafe.Add(a, uint32(J+y*20)))
	if cC != 0 {
		goto A
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bX = bd
	c6 = be
	aG = c
	bY = ap
	Y = aq
	bZ = J
	c7 = bf
	c8 = bg
	b0 = bh
	c9 = ar
	da = D
	db = as
	b1 = bi
	aH = bj
	b2 = bk
	aI = bl
	dc = y
	b3 = at
	b4 = bm
	b5 = ea
	b6 = 0
	dd = 1
B:
	de = 0
	if bX != 0 {
		cb = de
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if aJ == 0 {
		cb = de
		goto b
	}
	if uint32(Y) <= uint32(aJ) {
		dn = aJ
		goto C
	}
	df = aJ
D:
	b7 = bZ + df*20
	dg = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dg != 0 {
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dh == 0 {
		goto c
	}
	aK = dh
F:
	if uint32(aI) <= uint32(aK) {
		goto G
	}
	b8 = b2 + aK*9
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dj = b6 & 255
	if uint32(dj) <= uint32(di) {
		goto H
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b8)+5))
	if dk != 0 {
		aK = dk
		goto F
	}
c:
	ca = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if uint32(ca) < uint32(Y) {
		df = ca
		goto D
	}
	dn = ca
C:
	ep = m.G0
	q = ep - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dn
	dO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dO | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dO | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eB = m.G0
	x = eB - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dE
	dV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dV | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dV | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19620812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ex = *(*int32)(unsafe.Add(a, uint32(am)+336))
	*(*int32)(unsafe.Add(a, uint32(an)+328)) = ex << (uint(ao) % 32)
	ey = *(*int32)(unsafe.Add(a, uint32(am)+340))
	*(*int32)(unsafe.Add(a, uint32(an)+332)) = ey << (uint(ao) % 32)
	ez = *(*int32)(unsafe.Add(a, uint32(am)+348))
	if ct != 0 {
		goto I
	}
	dC = 0
J:
	*(*int32)(unsafe.Add(a, uint32(an)+340)) = dC
	eA = *(*int32)(unsafe.Add(a, uint32(am)+344))
	if ct != 0 {
		goto K
	}
	dD = eA << (uint(ao) % 32)
L:
	*(*int32)(unsafe.Add(a, uint32(an)+336)) = dD
	return
M:
	ct = ah
	am = ai
	an = aj
	ao = ak
	goto j
t:
	Fn8672(m, 19631636, 43, 19621268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8611(m, cB, D, 19620908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19620460, 73, 19620496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32(D) <= uint32(au) {
		cB = au
		goto k
	}
	Fn8611(m, bn, cy, 19620512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8624(m, 19620528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dB = a9 + 20
	if dB != al {
		bd = ah
		be = ai
		c = aj
		ap = ak
		aq = aX
		J = aY
		bf = al
		bg = aZ
		bh = a0
		ar = a1
		D = a2
		as = a3
		bi = a4
		bj = a5
		bk = a6
		bl = a7
		y = a8 + 1
		at = dB
		cw = ba
		goto s
	}
	goto M
m:
	if aS == 256 {
		ah = Z
		ai = aL
		aj = aM
		ak = aa
		aX = C
		aY = ab
		al = aN
		aZ = aO
		a0 = ac
		a1 = G
		a2 = aP
		a3 = aQ
		a4 = ad
		a5 = H
		a6 = ae
		a7 = I
		a8 = aR
		a9 = af
		ba = aU
		goto a
	}
	if Z == 0 {
		goto N
	}
	cg = aS
	ch = aU
O:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(G+cg))))
	if ch&255 == ci {
		ck = ch
		goto P
	}
	cj = ce + ci
	if uint32(aT) <= uint32(cj) {
		dE = cj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cf+cj<<2))) = 0
	ck = ci
P:
	dp = cg + 1
	if dp != 256 {
		cg = dp
		ch = ck
		goto O
	}
	ah = Z
	ai = aL
	aj = aM
	ak = aa
	aX = C
	aY = ab
	al = aN
	aZ = aO
	a0 = ac
	a1 = G
	a2 = aP
	a3 = aQ
	a4 = ad
	a5 = H
	a6 = ae
	a7 = I
	a8 = aR
	a9 = af
	ba = ck
	goto a
A:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cD = 0
	L = bd
	bq = be
	br = c
	N = ap
	d = aq
	O = J
	bs = bf
	aw = bg
	P = bh
	z = ar
	bt = D
	bu = as
	Q = bi
	A = bj
	E = bk
	e = bl
	bv = y
	R = at
	F = bm
	ax = cC
	f = cD
	S = eb
	B = ec
	ay = cD
	T = cw
Q:
	if uint32(e) <= uint32(ax) {
		goto R
	}
	bw = E + ax*9
	cE = *(*int32)(unsafe.Add(a, uint32(bw)+5))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+1))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if uint32(f) < uint32(b) {
		goto S
	}
	aB = ay
	V = f
	W = T
d:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+b))))
	if aB&1 == 0 {
		goto T
	}
	if W&255 == bQ {
		X = W
		goto n
	}
T:
	if bx != 1 {
		goto U
	}
	bR = 0
V:
	if L != 0 {
		aE = bR
		goto e
	}
	if bx != 1 {
		aE = bR
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aC != 0 {
		goto W
	}
	aE = 0
e:
	bW = F + bQ
	if uint32(bW) < uint32(B) {
		goto X
	}
	en = m.G0
	p = en - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bW
	dN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dN | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dN | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19620812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if 255 < uint32(aF) {
		ah = L
		ai = bq
		aj = br
		ak = N
		aX = d
		aY = O
		al = bs
		aZ = aw
		a0 = P
		a1 = z
		a2 = bt
		a3 = bu
		a4 = Q
		a5 = A
		a6 = E
		a7 = e
		a8 = bv
		a9 = R
		ba = X
		goto a
	}
	c4 = V + 2
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(z+aF))))
	if X&255 == c5 {
		Z = L
		aL = bq
		aM = br
		aa = N
		C = d
		ab = O
		aN = bs
		aO = aw
		ac = P
		G = z
		aP = bt
		aQ = bu
		ad = Q
		H = A
		ae = E
		I = e
		aR = bv
		af = R
		ce = F
		aS = c4
		cf = S
		aT = B
		aU = X
		goto m
	}
	bX = L
	c6 = bq
	aG = br
	bY = N
	Y = d
	bZ = O
	c7 = bs
	c8 = aw
	b0 = P
	c9 = z
	da = bt
	db = bu
	b1 = Q
	aH = A
	b2 = E
	aI = e
	dc = bv
	b3 = R
	b4 = F
	b5 = c5
	b6 = aF
	dd = c4
	goto B
f:
	ei = m.G0
	k = ei - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bP
	dJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dJ | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dJ | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19620812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	U = f
	cJ = ay
	bG = T
aa:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z+U))))
	if cJ&1 == 0 {
		goto ab
	}
	if bG&255 == bH {
		bN = bG
		goto ac
	}
ab:
	az = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if az != 0 {
		goto ad
	}
	cT = 0
ae:
	bM = F + bH
	if uint32(B) <= uint32(bM) {
		bP = bM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S+bM<<2))) = cT << (uint(N) % 32)
	bN = bH
ac:
	bO = 1
	cU = U + bO
	if cU != b {
		U = cU
		cJ = bO
		bG = bN
		goto aa
	}
	aB = bO
	V = b
	W = bN
	goto d
R:
	ed = m.G0
	g = ed - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	dF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dF | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dF | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if L == 0 {
		goto Z
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+f))))
	if ay&base.B2i32(T&255 == by) != 0 {
		bA = T
		goto af
	}
	bz = F + by
	if uint32(B) <= uint32(bz) {
		bP = bz
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S+bz<<2))) = 0
	bA = by
af:
	cF = 1
	if f+cF == b {
		aB = cF
		V = b
		W = bA
		goto d
	}
	cG = f ^ -1 + b
	bB = aw + f
	bC = bA
ag:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC&255 == bD {
		bF = bC
		goto ah
	}
	bE = F + bD
	if uint32(B) <= uint32(bE) {
		bP = bE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S+bE<<2))) = 0
	bF = bD
ah:
	cH = 1
	cI = cG + -1
	if cI != 0 {
		cG = cI
		bB = bB + cH
		bC = bF
		goto ag
	}
	aB = cH
	V = b
	W = bF
	goto d
ad:
	if uint32(d) <= uint32(az) {
		cS = az
		goto ai
	}
	cK = az
aj:
	bI = O + cK*20
	cL = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if cL != 0 {
		goto ak
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cM == 0 {
		goto g
	}
	aA = cM
al:
	if uint32(e) <= uint32(aA) {
		goto am
	}
	bJ = E + aA*9
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	cO = U & 255
	if uint32(cO) <= uint32(cN) {
		goto an
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)+5))
	if cP != 0 {
		aA = cP
		goto al
	}
g:
	bL = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if uint32(bL) < uint32(d) {
		cK = bL
		goto aj
	}
	cS = bL
ai:
	ef = m.G0
	h = ef - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cS
	dG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dG | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dG | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eh = m.G0
	j = eh - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bK
	dI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dI | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dI | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eg = m.G0
	i = eg - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	dH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dH | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dH | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR != 1 {
		cT = cR
		goto ae
	}
	goto g
ak:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(P+U))))
	bK = cL + ee
	if uint32(A) <= uint32(bK) {
		goto ao
	}
	cQ = Q + bK<<2
	goto o
an:
	if cN != cO {
		goto g
	}
	cQ = bJ + 1
	goto o
n:
	c3 = 1
	aF = V + c3
	if cE != 0 {
		ax = cE
		f = aF
		ay = c3
		T = X
		goto Q
	}
	goto Y
U:
	bR = bx
	goto V
W:
	if uint32(d) <= uint32(aC) {
		c2 = aC
		goto ap
	}
	cV = aC
aq:
	bS = O + cV*20
	cW = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if cW != 0 {
		goto ar
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if cX == 0 {
		goto h
	}
	aD = cX
as:
	if uint32(e) <= uint32(aD) {
		goto at
	}
	bT = E + aD*9
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if uint32(b) <= uint32(cY) {
		goto au
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bT)+5))
	if cZ != 0 {
		aD = cZ
		goto as
	}
h:
	bV = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if uint32(bV) < uint32(d) {
		cV = bV
		goto aq
	}
	c2 = bV
ap:
	ek = m.G0
	l = ek - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c2
	dK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dK | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dK | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	em = m.G0
	o = em - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	dM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dM | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dM | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	el = m.G0
	n = el - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	dL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dL | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dL | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 != 1 {
		aE = c1
		goto e
	}
	goto h
ar:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(P+b))))
	bU = cW + ej
	if uint32(A) <= uint32(bU) {
		goto av
	}
	c0 = Q + bU<<2
	goto p
au:
	if b != cY {
		goto h
	}
	c0 = bT + 1
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(S+bW<<2))) = aE << (uint(N) % 32)
	X = bQ
	goto n
b:
	cc = b4 + b5&255
	cd = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(cc) < uint32(cd) {
		goto aw
	}
	es = m.G0
	t = es - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cc
	dR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dR | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dR | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19620812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	er = m.G0
	s = er - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b9
	dQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dQ | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dQ | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eq = m.G0
	r = eq - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aK
	dP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dP | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dP | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm != 1 {
		cb = dm
		goto b
	}
	goto c
E:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b0+b6))))
	b9 = dg + eo
	if uint32(aH) <= uint32(b9) {
		goto ax
	}
	dl = b1 + b9<<2
	goto q
H:
	if di != dj {
		goto c
	}
	dl = b8 + 1
	goto q
aw:
	do = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(do+cc<<2))) = cb << (uint(bY) % 32)
	Z = bX
	aL = c6
	aM = aG
	aa = bY
	C = Y
	ab = bZ
	aN = c7
	aO = c8
	ac = b0
	G = c9
	aP = da
	aQ = db
	ad = b1
	H = aH
	ae = b2
	I = aI
	aR = dc
	af = b3
	ce = b4
	aS = dd
	cf = do
	aT = cd
	aU = b5
	goto m
N:
	ag = aS
	cl = aU
ay:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(G+ag))))
	if cl&255 == cm {
		cs = cl
		goto az
	}
	aV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aV != 0 {
		goto aA
	}
	dz = 0
aB:
	cr = ce + cm
	if uint32(aT) <= uint32(cr) {
		dE = cr
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cf+cr<<2))) = dz << (uint(aa) % 32)
	cs = cm
az:
	dA = ag + 1
	if dA != 256 {
		ag = dA
		cl = cs
		goto ay
	}
	ah = Z
	ai = aL
	aj = aM
	ak = aa
	aX = C
	aY = ab
	al = aN
	aZ = aO
	a0 = ac
	a1 = G
	a2 = aP
	a3 = aQ
	a4 = ad
	a5 = H
	a6 = ae
	a7 = I
	a8 = aR
	a9 = af
	ba = cs
	goto a
aA:
	if uint32(C) <= uint32(aV) {
		dy = aV
		goto aC
	}
	dq = aV
aD:
	cn = ab + dq*20
	dr = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if dr != 0 {
		goto aE
	}
	ds = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ds == 0 {
		goto i
	}
	aW = ds
aF:
	if uint32(I) <= uint32(aW) {
		goto aG
	}
	co = ae + aW*9
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	du = ag & 255
	if uint32(du) <= uint32(dt) {
		goto aH
	}
	dv = *(*int32)(unsafe.Add(a, uint32(co)+5))
	if dv != 0 {
		aW = dv
		goto aF
	}
i:
	cq = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if uint32(cq) < uint32(C) {
		dq = cq
		goto aD
	}
	dy = cq
aC:
	eu = m.G0
	u = eu - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dy
	dS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dS | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dS | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ew = m.G0
	w = ew - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cp
	dU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dU | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dU | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ev = m.G0
	v = ev - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aW
	dT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dT | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dT | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx != 1 {
		dz = dx
		goto aB
	}
	goto i
aE:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ag))))
	cp = dr + et
	if uint32(H) <= uint32(cp) {
		goto aI
	}
	dw = ad + cp<<2
	goto r
aH:
	if dt != du {
		goto i
	}
	dw = co + 1
	goto r
I:
	dC = ez << (uint(ao) % 32)
	goto J
K:
	dD = 0
	goto L
}
