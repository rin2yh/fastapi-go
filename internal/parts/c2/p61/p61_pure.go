//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p60"
	"unsafe"
)

func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 39606
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6388
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+122245, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn750(m, f2+39436, 612, f2+3987)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 39606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27185
	h1 = m.G10
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+122245, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn750(m, fF+39436, 621, fF+3987)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[3])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn797(m, bR, b+64, a8, b+124, f8+39606)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn798(m, l3, b+64, b+96, l2, aq, gb+39606, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[4])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 6849
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[6])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G27
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn742(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[7])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 622
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn750(m, eZ+39436, eR, eZ+3987)
	a = m.M
	Fn805(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G22
	if l == hV {
		goto an
	}
	hW = m.G21
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G22
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[7])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 623
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[8])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[9])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[10])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G27
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[11])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 627
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G22
	if k == gL {
		goto ay
	}
	gM = m.G21
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G22
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 622
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 627
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 630
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[12])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G27
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 629
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[9])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[13])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn752(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+61584)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 627
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G27
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 623
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G9
	bz = Fn742(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G9
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G13
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 629
	goto e
aM:
	bD = Fn752(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 629
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[14])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 630
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G28
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12537)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+50997)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12537)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+50997)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f4, b, a2, aq, a3, bM, a4, bN, a5, bO, a6, bP, f5, f6, a7 int32
	var bQ, a8, a9, ba, bR, bS, bT, bb, bc, f7, bU, bV, f8, f9, bd, bW int32
	var be, bX, ga, bY, gb, gc, bZ, gd, ar, b0, as, b1, ge, at, b2, au int32
	var b3, gf, b4, gg, b5, av, b6, bf, bg, b7, gh, b8, b9, bh, D, E int32
	var gi, gj, gk, gl, ca, aw, cb, cc, ax, cd, bi, bj, bk, ce, bl, cf int32
	var gm, ay, cg, ch, gn, az, ci, cj, gp, ck, gq, cl, O, P, Q, cm int32
	var j, bm, gr, cn, gs, co, gt, R, gu, cp, cq, gv, gw, gx, gy, n int32
	var gz, cr, cs, v, gA, ct, cu, cv, c, gB, cw, cx, w, cy, cz, cA int32
	var aA, gC, x, cB, gD, aB, bn, cC, cD, cE, cF, S, cG, cH, F, bo int32
	var T, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, U, gE, bp, y, gF int32
	var cS, bq, cT, br, cU, gG, aC, e, f, gH, cV, gI, cW, gJ, gK, k int32
	var gL, gM, gN, gO, cX, cY, gP, gQ, bs, cZ, c0, gR, gS, c1, c2, c3 int32
	var c4, c5, gT, c6, gU, c7, gV, gW, o, bt, bu, gX, c8, gY, c9, gZ int32
	var g0, g, da, db, dc, dd, g1, bv, g2, V, de, df, g3, g4, g5, dg int32
	var p, g6, g7, bw, bx, dh, di, dj, dk, z, dl, G, dm, g8, A, dn int32
	var d, do, dp, dq, dr, ds, dt, du, dv, dw, g9, ha, hb, hc, hd, he int32
	var hf, hg, W, dx, dy, dz, dA, by, hh, bz, dB, dC, X, hi, hj, hk int32
	var aD, bA, dD, dE, dF, dG, Y, dH, dI, dJ, hl, aE, dK, dL, bB, dM int32
	var dN, dO, dP, dQ, dR, hm, bC, hn, Z, dS, dT, ho, hp, hq, dU, bD int32
	var dV, t, hr, hs, aF, bE, dW, dX, dY, dZ, B, d0, aa, d1, ht, u int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, hu, ec, h, hv, ed, hw int32
	var hx, i, hy, hz, ee, aG, ef, hA, eg, hB, hC, hD, bF, aH, eh, ei int32
	var ej, ek, el, H, ab, em, aI, en, eo, ep, eq, er, es, hE, et, hF int32
	var eu, hG, hH, hI, ev, hJ, hK, hL, hM, I, ew, ex, ey, ez, eA, bG int32
	var eB, eC, eD, eE, ac, ad, bH, ae, af, ag, ah, ai, eF, aj, ak, al int32
	var eG, eH, aJ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bI, bJ, C, am int32
	var eR, aK, eS, eT, eU, eV, eW, aL, eX, eY, eZ, J, K, L, N, hN int32
	var e0, hO, hP, hQ, e1, hR, hS, hT, hU, l, e2, e3, e4, e5, hV, hW int32
	var hX, hY, hZ, bK, e6, e7, h0, bL, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aN, fs, ft int32
	var fu, fv, fw, fx, q, aO, fy, fz, fA, aP, fB, fC, aQ, fD, fE, fF int32
	var r, s, fG, fH, aR, fI, fJ, aS, fK, fL, aT, fM, fN, aU, fO, fP int32
	var aV, fQ, fR, an, aW, h1, h2, h3, aX, fS, fT, aY, fU, fV, aZ, fW int32
	var fX, a0, fY, fZ, a1, f0, f1, f2, ao int32
	var f3, h4, h5, h6 int64
	_, _, _ = gu, gx, h3
	ap = 0
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f3
	a2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == ap {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 65147
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	gu = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aU
	}
	cp = R + 6388
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto aW
	}
	cq = 4
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, R+122245, b)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == 0 {
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fW {
		goto m
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fX
	if fX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fY {
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ
	if fZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto o
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	f2 = m.G1
	Fn750(m, f2+64997, 685, f2+3987)
	a = m.M
	ao = 0
i:
	m.G0 = b + 128
	return ao
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 65147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 27185
	h1 = m.G10
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, aW+122245, b+32)
	a = m.M
	goto g
aY:
	an = E + 2
	goto b
aZ:
	an = E + 3
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto a0
	}
	fA = 0
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto p
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto p
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	fF = m.G1
	Fn750(m, fF+64997, 694, fF+3987)
	a = m.M
	r = fA
	s = 0
c:
	if r == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == 0 {
		ao = s
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fQ {
		ao = s
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fR
	if fR != 0 {
		ao = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ao = s
	goto i
a2:
	gy = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	n = gy
	goto ab
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	gr = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[3])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if co == bm {
		goto a2
	}
	gt = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	n = gt
	goto ab
W:
	switch l2 + -2 {
	case 0:
		bi = ap
		bj = 0
		goto ac
	case 1:
		cc = ap
		goto ad
	case 2:
		goto a3
	default:
		goto aT
	}
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+87)))
	if f6&4 == 0 {
		goto a4
	}
	a7 = l2 << 2
	bQ = l1 + a7
	a8 = b + 64 + a7
	a9 = 0
a5:
	ba = a9 << 2
	bR = *(*int32)(unsafe.Add(a, uint32(l3+16+ba)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bS == 0 {
		goto a6
	}
	bT = bS
	bb = a8 + 4
	bc = b + 96 + a7
a7:
	f7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f7 == bR {
		goto a8
	}
	bU = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bV != 0 {
		bT = bV
		bb = bb + bU
		bc = bc + bU
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = m.G1
	f9 = Fn797(m, bR, b+64, a8, b+124, f8+65147)
	a = m.M
	switch f9 + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto a9
	}
ae:
	bY = a9 + 1
	if bY != aq {
		a9 = bY
		goto a5
	}
ba:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bZ != 0 {
		as = bZ
		goto bb
	}
	gd = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = ar
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 != 0 {
		au = b1
		goto bd
	}
	ge = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	au = at
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 != 0 {
		av = b3
		goto bf
	}
	gf = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < b4 {
		goto bg
	}
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(gg))) = b4 + 1
bg:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	av = b5
bf:
	if 1 < l2 {
		O = au
		P = as
		Q = av
		goto j
	}
	b6 = (2 - l2) & 3
	if b6 == 0 {
		bh = l2
		goto bh
	}
	bf = b + 96 + l2<<2
	bg = l2
	b7 = b6
bi:
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gh == 0 {
		an = bg
		goto b
	}
	b8 = bg + 1
	b9 = b7 + -1
	if b9 != 0 {
		bf = bf + 4
		bg = b8
		b7 = b9
		goto bi
	}
	bh = b8
bh:
	if uint32(l2+1) < 3 {
		O = au
		P = as
		Q = av
		goto j
	}
	D = b + 96 + bh<<2
	E = bh
bj:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if gi == 0 {
		an = E
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if gj != 0 {
		goto bk
	}
	an = E + 1
	goto b
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	goto X
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto Y
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto Z
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto aa
a4:
	gb = m.G1
	gc = Fn798(m, l3, b+64, b+96, l2, aq, gb+65147, 1)
	a = m.M
	if gc < 0 {
		goto g
	}
	goto ba
a9:
	be = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+ga<<2))) = be
	goto ae
a8:
	bd = *(*int32)(unsafe.Add(a, uint32(bQ+ba)))
	bW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	goto ae
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if gk == 0 {
		goto aY
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if gl == 0 {
		goto aZ
	}
	ca = E + 4
	if ca != 2 {
		D = D + 16
		E = ca
		goto bj
	}
	O = au
	P = as
	Q = av
	goto j
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ce {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	if bj != 0 {
		ch = bj
		goto bt
	}
	gm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ch = ay
bt:
	if bi != 0 {
		cj = bi
		goto bv
	}
	gn = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[4])))
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ci {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ci + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	cj = az
bv:
	gp = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ck {
		goto bx
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = ck + 1
bx:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	O = cj
	P = ch
	Q = cl
	goto j
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	bi = cc
	bj = ax
	goto ac
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	cc = aw
	goto ad
aU:
	cp = R + 6849
	goto aV
aW:
	cq = 2
	goto aX
a0:
	gz = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[5])))
	v = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if v == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gA)+136))
	if ct != 0 {
		goto bB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		c = v
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cu + 1
	c = v
af:
	gB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[6])))
	w = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if w == 0 {
		goto bC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bD
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	x = w
	cB = cy
bF:
	gD = m.G27
	if cB == gD {
		goto bG
	}
	S = x
	cG = b + 68
	cH = -2147483648
	F = 0
bH:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	T = Fn742(m, S, cG, cH, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if F == bo {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if T == cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cR = b + 64 | 4
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bp = gE
bI:
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == 0 {
		goto bJ
	}
	gF = m.G5
	if y != gF {
		goto bK
	}
bJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cS != 0 {
		bp = cS
		goto bI
	}
	bq = 0
	aC = bq
	e = bq
	f = bq
bL:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[7])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cW == 0 {
		goto bM
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, j, cV)
	a = m.M
	k = gJ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bO
	}
	bI = 0
	bJ = 695
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = bI
	am = 0
	eR = bJ
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	if am == eU {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	eZ = m.G1
	Fn750(m, eZ+64997, eR, eZ+3987)
	a = m.M
	Fn805(m, U, b+124, b+116, b+120)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if e0 != 0 {
		goto bQ
	}
	hO = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = hO
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	if l == 0 {
		goto B
	}
	hV = m.G22
	if l == hV {
		goto an
	}
	hW = m.G21
	if l == hW {
		goto an
	}
	hX = m.G5
	if l != hX {
		goto bR
	}
an:
	hY = m.G22
	bK = base.B2i32(l == hY)
bS:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto ao
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if bK < 0 {
		goto B
	}
	if bK != 0 {
		goto bT
	}
	h0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, h0, J, K, L)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
B:
	fr = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aC
	if aN == 0 {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	if e == 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto D
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		q = C
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		q = C
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
E:
	fA = q
	goto a1
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	if ak == eK {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto G
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eN {
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO
	if eO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	C = eG
	am = eF
	eR = eH
	goto bP
d:
	eF = ae
	aj = af
	ak = ag
	al = ah
	eG = 0
	eH = ai
	goto ap
e:
	bH = 0
	ae = bH
	af = bH
	ag = bH
	ah = ac
	ai = ad
	goto d
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	if c1 == c4 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[7])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bV
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, j, c6)
	a = m.M
	o = gV
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bt = 0
	bu = 696
	if o == bt {
		ac = bt
		ad = bu
		goto e
	}
	gX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[16])))
	gY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c9 == 0 {
		goto bX
	}
	gZ = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, o, c8)
	a = m.M
	g = gZ
bY:
	if g == 0 {
		ac = bt
		ad = bu
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	dd = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[9])))
	bv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[10])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if V == dc {
		goto bZ
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		p = V
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
	p = V
at:
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G27
	if g6 == g7 {
		goto b0
	}
	z = 0
	dl = -2147483648
	G = p
	dm = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[11])))
	if A == 0 {
		dv = z
		dw = G
		goto b2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
b3:
	d = m.Env.PyObject_Vectorcall(m, G, dm, dl, A)
	a = m.M
	if z == 0 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if d != 0 {
		goto b4
	}
	du = 0
	dv = du
	dw = du
b2:
	ae = g
	af = dv
	ag = 0
	ah = dw
	ai = 700
	goto d
aw:
	q = 0
	goto a
bA:
	gR = m.G4
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetObject(m, gS, cs)
	a = m.M
	goto aw
bB:
	cv = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cr)
	a = m.M
	if cv == 0 {
		goto aw
	}
	c = cv
	goto af
x:
	bs = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		q = bs
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		q = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bs
	goto a
bC:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto x
bD:
	aA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto x
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	x = aA
	cB = gC
	goto bF
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cC + 1
b5:
	cD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto ax
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	S = aB
	cG = b + 64
	cH = 1
	F = bn
	goto bH
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cT + 1
b7:
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
b8:
	gG = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aC = y
	e = br
	f = gG
	goto bL
bM:
	gK = m.Env.PyObject_GetAttr(m, j, cV)
	a = m.M
	k = gK
	goto bN
bO:
	gL = m.G22
	if k == gL {
		goto ay
	}
	gM = m.G21
	if k == gM {
		goto ay
	}
	gN = m.G5
	if k != gN {
		goto b9
	}
ay:
	gO = m.G22
	c1 = base.B2i32(k == gO)
	goto aq
b9:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cX <= cY {
		c1 = cY
		goto aq
	}
	ac = cX
	ad = 695
	goto e
az:
	eE = 0
	ae = eB
	af = eE
	ag = eE
	ah = eC
	ai = eD
	goto d
aA:
	eB = g
	eC = 0
	eD = 700
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 703
	goto ap
K:
	em = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aC
	if aI == 0 {
		goto L
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	hE = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[12])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if eu != 0 {
		goto ca
	}
	hG = m.Env.PyObject_Call(m, c, et, int32(0))
	a = m.M
	I = hG
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I != 0 {
		goto cb
	}
	q = H
	goto a
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hs = m.G27
	if hr == hs {
		goto cc
	}
	B = 0
	d0 = cR
	aa = t
	d1 = -2147483645
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	ht = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		eb = B
		goto ce
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
cf:
	d3 = m.Env.PyObject_Vectorcall(m, aa, d0, d1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if B == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d3 != 0 {
		goto cg
	}
	eb = d8
ce:
	eB = eb
	eC = 0
	eD = 702
	goto az
ch:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	H = dV
	ab = dQ
	goto K
bU:
	dR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[9])))
	bC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[17])))
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bC, hn)
	a = m.M
	if Z == 0 {
		goto ci
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dS + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	t = Z
	goto aE
bV:
	gW = m.Env.PyObject_GetAttr(m, j, c6)
	a = m.M
	o = gW
	goto bW
bX:
	g0 = m.Env.PyObject_GetAttr(m, o, c8)
	a = m.M
	g = g0
	goto bY
bZ:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ck
	}
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, df, g4)
	a = m.M
	if g5 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	dg = Fn752(m, bv)
	a = m.M
	if dg == 0 {
		goto aA
	}
	p = dg
	goto at
b0:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dh + 1
cl:
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < di {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = di + 1
cm:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	z = bx
	dl = 1
	G = bw
	dm = b + 64
	goto b1
b4:
	g9 = m.G5
	if d != g9 {
		goto cn
	}
	ha = m.G1
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+61584)
	a = m.M
	hd = m.G5
	dx = hd
co:
	dy = 0
	ae = g
	af = dy
	ag = dx
	ah = dy
	ai = 700
	goto d
f:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = m.G27
	if hi == hj {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = g
	dH = -2147483645
	dI = hk
	dJ = cR
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	hl = m.Env.PyObject_VectorcallDict(m, Y, dJ, dH, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aE == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dM {
		goto aI
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if dN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		goto aJ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dP
	if dP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dQ != 0 {
		goto ch
	}
	bI = 0
	bJ = 696
	goto aj
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	hh = m.G9
	bz = Fn742(m, hh, b+68, -2147483647, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if bz != 0 {
		goto cs
	}
	ae = g
	af = 0
	ag = d
	ah = by
	ai = bu
	goto d
ct:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz <= 1073741823 {
		goto cu
	}
	X = W
	goto f
cn:
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hf = m.G9
	if he != hf {
		goto cr
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if hg == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
		X = d
		goto f
	}
	W = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if W != 0 {
		goto ct
	}
	dx = d
	goto co
cu:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		X = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = W
	goto f
cs:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aK
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	X = bz
	goto f
cp:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD + 1
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dE + 1
cw:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	Y = bA
	dH = 4
	dI = aD
	dJ = b + 64
	goto cq
ci:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aM
	}
	ho = m.G13
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dT, hp)
	a = m.M
	if hq != 0 {
		goto cx
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	ac = dU
	ad = 702
	goto e
aM:
	bD = Fn752(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if bD != 0 {
		t = bD
		goto aE
	}
	ac = 0
	ad = 702
	goto e
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cc:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW + 1
cy:
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	B = bE
	d0 = b + 64
	aa = aF
	d1 = 4
	goto cd
cg:
	hu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[14])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ed == 0 {
		goto cA
	}
	hw = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	i = hw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto cC
	}
	bI = h
	bJ = 703
	goto aj
cA:
	hx = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	i = hx
	goto cB
cC:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hz = m.G28
	if hy != hz {
		goto cD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee <= aG {
		goto aO
	}
	if aG <= ee>>1 {
		goto aO
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ef + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG + 1
	hA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+aG<<2))) = h
k:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el <= 1073741823 {
		goto cF
	}
	H = h
	ab = h
	goto K
cD:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hD, b+64, int32(-2147483646), bF)
	a = m.M
	if aH == bF {
		eA = bF
		goto aB
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto k
aO:
	eg = 0
	hB = m.Env.PyList_Append(m, i, h)
	a = m.M
	if eg <= hB {
		goto k
	}
	eA = eg
	goto aB
cF:
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	H = h
	ab = h
	goto K
ca:
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+12537)
	a = m.M
	if hI != 0 {
		goto aQ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		I = ev
		goto aC
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		goto aQ
	}
	hK = m.G1
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+50997)
	a = m.M
aQ:
	I = 0
	goto aC
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(ey <= 1073741823) {
		r = H
		s = ab
		goto c
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ez
	if ez != 0 {
		r = H
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = H
	s = ab
	goto c
bQ:
	hP = m.G1
	hQ = m.Env.Py_EnterRecursiveCall(m, hP+12537)
	a = m.M
	if hQ != 0 {
		goto aR
	}
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e1 != 0 {
		l = e1
		goto ak
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR != 0 {
		goto aR
	}
	hS = m.G1
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+50997)
	a = m.M
aR:
	l = 0
	goto ak
bR:
	hZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bK = hZ
	goto bS
bT:
	if J == 0 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	if K == fa {
		goto R
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fd
	if L == fd {
		goto S
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto S
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aC
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fh
	if aM == fh {
		goto T
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	if e == 0 {
		goto U
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto V
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(fp <= 1073741823) {
		r = C
		s = fo
		goto c
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	r = C
	s = fq
	goto c
}
func Fn1160(m *base.Module, l0 int32) int32 {
	a := m.M
	var gc, d, gd, ch, ge, gf, gg, ci, cj, bc, bF, ck, cl, cm, cn, co int32
	var cp, bG, gh, gi, gj, gk, bH, cq, bI, cr, gl, cs, bJ, gm, ct, gn int32
	var cu, cv, cw, cx, cy, cz, cA, bK, v, aF, cB, cC, bL, gp, gq, al int32
	var bd, S, gr, gs, cD, cE, gt, cF, cG, bM, aG, gu, gv, bN, be, bO int32
	var bP, bf, bg, bQ, bh, bR, bS, gw, cH, cI, bi, gx, bj, cJ, cK, gy int32
	var cL, cM, gz, bk, cN, gA, cO, gB, cP, gC, cQ, cR, cS, bT, gD, gE int32
	var gF, cT, gG, cU, aH, cV, cW, cX, cY, gH, gI, cZ, gJ, gK, gL, gM int32
	var bU, gN, gO, gP, gQ, bV, gR, gS, c0, gT, gU, gV, gW, gX, gY, gZ int32
	var am, g0, g1, c1, an, c2, c3, g2, g3, g4, c4, c5, bl, g5, g6, ao int32
	var c6, g7, g8, g9, c7, c8, c9, ha, hb, T, da, hc, db, ap, dc, hd int32
	var he, hf, dd, de, df, dg, dh, hg, hh, U, di, hi, dj, aq, dk, hj int32
	var hk, hl, dl, dm, dn, do, dp, hm, hn, V, dq, ho, dr, ar, ds, hp int32
	var hq, hr, dt, du, dv, dw, hs, ht, N, hu, dx, hv, dy, hw, hx, W int32
	var dz, dA, hy, hz, aI, as, dB, dC, dD, dE, bW, dF, hA, hB, hC, dG int32
	var dH, hD, hE, O, hF, dI, hG, dJ, hH, hI, X, dK, dL, r, dM, dN int32
	var dO, bm, c, bX, dP, dQ, dR, e, dS, bY, dT, hJ, hK, b, dU, hL int32
	var hM, dV, dW, x, dX, bZ, dY, hN, hO, hP, b0, dZ, hQ, hR, hS, aJ int32
	var hT, hU, hV, hW, F, hX, aK, hY, hZ, h0, d0, h1, h2, d1, d2, d3 int32
	var d4, at, h, d5, d6, h3, h4, h5, d7, d8, h6, h7, h8, d9, ea, h9 int32
	var ia, ib, b1, eb, ic, id, ie, aL, ig, ih, ii, ij, t, ik, bn, il int32
	var im, ec, ed, in, io, P, ip, ee, iq, ef, ir, is, b2, eg, eh, it int32
	var iu, aM, iv, iw, ix, ei, iy, iz, ej, ek, el, em, i, en, au, eo int32
	var iA, iB, iC, ep, eq, iD, iE, iF, er, es, iG, iH, iI, b3, et, iJ int32
	var iK, iL, aN, iM, iN, iO, iP, u, iQ, aO, iR, iS, eu, ev, iT, iU int32
	var Q, iV, ew, iW, ex, iX, iY, b4, ey, ez, iZ, i0, aP, i1, i2, i3 int32
	var eA, i4, i5, eB, eC, eD, eE, aQ, G, b5, eF, i6, i7, i8, aR, i9 int32
	var ja, jb, jc, Y, jd, aS, eG, je, jf, Z, eH, eI, jg, jh, ji, eJ int32
	var jj, jk, eK, eL, eM, eN, eO, jl, jm, aa, jn, eP, eQ, jo, jp, jq int32
	var eR, eS, eT, eU, eV, eW, eX, eY, jr, js, av, eZ, e0, s, e1, e2 int32
	var e3, b6, e4, e5, e6, w, e7, e8, e9, bo, fa, y, b7, fb, jt, ju int32
	var H, fc, jv, jw, fd, fe, ff, jx, jy, R, jz, jA, jB, aT, fg, jC int32
	var jD, aU, fh, fi, fj, aw, fk, fl, fm, fn, jE, jF, jG, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, ax, fy, fz, jH, jI, jJ, fA, fB, fC int32
	var b8, fD, fE, b9, ab, ac, ad, ae, af, fF, bp, bq, br, fG, fH, ca int32
	var fI, fJ, fK, I, J, K, L, fL, z, A, B, C, D, E, bs, bt int32
	var bu, bv, bw, bx, by, ag, ay, az, aA, aB, aC, aD, aE, fM, fN, j int32
	var k, l, n, o, p, q, fO, fP, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, fQ, fR, a7, a8, a9, ba, bb, bz, bA, bB, bC, bD int32
	var fS, fT, ah, ai, aj, ak, fU, fV, fW, fX, fY, fZ, f0, cb, cc, f1 int32
	var f2, jK, jL, jM, cd, ce, f3, f4, f5, f6, f, g, jN, f7, jO, jP int32
	var cf, f8, bE, jQ, f9, ga, jR, jS, jT, jU, jV, jW, gb, cg int32
	_, _, _, _, _, _, _ = gl, hX, ik, iQ, jd, jn, jz
	gc = m.G0
	d = gc - 256
	m.G0 = d
	gd = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[18])))
	if ch == 0 {
		goto at
	}
	if ch != l0 {
		goto au
	}
	cg = 0
x:
	m.G0 = d + 256
	return cg
at:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
av:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[18]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[19]))) = bc
	bF = 0
	if bc != 0 {
		goto aw
	}
	f = bF
	g = 1
a:
	jN = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[18])))
	if f7 == 0 {
		goto ax
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[19])))
	if f^1|base.B2i32(jP == 0) != 0 {
		bE = f7
		goto ay
	}
	cf = m.G1
	Fn1178(m, cf+59002, g, cf+3178)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[18])))
	if f8 == 0 {
		goto e
	}
	bE = f8
ay:
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[18]))) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
e:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[18])))
	if jW != 0 {
		goto az
	}
	gb = -1
aA:
	cg = gb
	goto x
au:
	ge = m.G1
	gf = m.G6
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+120851)
	a = m.M
	cg = -1
	goto x
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
aB:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20]))) = cm
	if cm == 0 {
		f = bF
		g = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[21]))) = co
	if co == 0 {
		f = bF
		g = 1
		goto a
	}
	cp = 0
	bG = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[18])))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[20])))
	gj = m.Env.PyObject_SetAttrString(m, gh, bG+93996, gi)
	a = m.M
	if !(cp <= gj) {
		f = cp
		g = 1
		goto a
	}
	gk = m.G7
	bH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if bH&-65536 == 51314688 {
		goto aC
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bH)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI + 59007
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bI + 53884
	cr = d + 48
	gl = m.Env.PyOS_snprintf(m, cr, int32(200), bI+71310, d+cq)
	a = m.M
	cs = 1
	bJ = 0
	gm = m.Env.PyErr_WarnEx(m, bJ, cr, cs)
	a = m.M
	if gm < bJ {
		f = bJ
		g = cs
		goto a
	}
aC:
	ct = 0
	gn = m.G1
	cu = m.Env.PyTuple_New(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[22]))) = cu
	if cu == 0 {
		f = ct
		g = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+122704, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23]))) = cx
	if cx == 0 {
		f = cv
		g = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+122704, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[24]))) = cA
	if cA == 0 {
		f = cy
		g = 1
		goto a
	}
	bK = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bK, int32(1430))
	a = m.M
	if v == bK {
		f = bK
		g = 1
		goto a
	}
	aF = v + 16
	cB = 0
	cC = cB
	bL = cB
aD:
	gp = m.G1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+171744+bL))))
	al = cC
	bd = gq | 65280
	S = bL + 1
aE:
	if bd&1 == 0 {
		goto aF
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+171744+S))))
	*(*uint8)(unsafe.Add(a, uint32(aF+al))) = uint8(gs)
	cD = 1
	bf = al + cD
	bg = S + cD
aG:
	if 1430 <= uint32(bf) {
		goto aH
	}
	if bd&512 == 0 {
		cC = bf
		bL = bg
		goto aD
	}
	al = bf
	bd = int32(uint32(bd) >> 1)
	S = bg
	goto aE
aH:
	if bg != 840 {
		goto aI
	}
	bQ = 0
	bh = bQ
	bR = bQ
	bS = bQ
aJ:
	gw = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(gw+171440+bh))))
	cI = 0
	bi = m.Env.PyUnicode_DecodeUTF8(m, aF+bR, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	if bi == cI {
		bj = bi
		goto y
	}
	if uint32(bS) < 16 {
		bj = bi
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bj = gx
y:
	if bj != 0 {
		goto aK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	f = 0
	g = 1
	goto a
aF:
	cE = S + 2
	gt = m.G1
	cF = gt + 171744 + S
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	bM = cG & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	if cG <= -1 {
		goto aL
	}
	bN = cE
	be = aG
	bO = bM
z:
	bP = be + 3
	if bP == 0 {
		goto aM
	}
	base.MemoryCopy(m, aF+al, aF+(al-(bO+be))+-3, bP)
aM:
	bf = bP + al
	bg = bN
	goto aG
aL:
	if !(base.I32_extend8_s(aG) < 0) {
		bN = cE
		be = aG & 31
		bO = aG<<2&384 + bM
		goto z
	}
	gu = m.G1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+171744+S+2))))
	bN = S + 3
	be = gv
	bO = aG<<7&16256 + bM
	goto z
A:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = f5
	g = f6
	goto a
aI:
	jK = m.G1
	jL = m.G6
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+70322)
	a = m.M
	cd = 1
	ce = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f3 {
		f = ce
		g = cd
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f4
	if f4 != 0 {
		f = ce
		g = cd
		goto a
	}
	f5 = ce
	f6 = cd
	goto A
aN:
	gz = m.G1
	bk = aF + cL
	cN = m.Env.PyBytes_FromStringAndSize(m, bk, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[25]))) = cN
	if cN == 0 {
		goto h
	}
	gA = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, bk+44, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[26]))) = cO
	if cO == 0 {
		goto h
	}
	gB = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, bk+90, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[27]))) = cP
	if cP == 0 {
		goto h
	}
	gC = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, bk+143, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[28]))) = cQ
	if cQ == 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bT = 116
aO:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD+907556+bT)))
	gF = m.Env.PyObject_Hash(m, gE)
	a = m.M
	if gF == -1 {
		goto k
	}
	cT = bT + 4
	if cT != 424 {
		bT = cT
		goto aO
	}
	gG = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	cU = 1
	aH = m.Env.PyTuple_Pack(m, cU, d)
	a = m.M
	if aH == 0 {
		goto aP
	}
	cV = m.G1
	cW = Fn1161(m, 0, cV+746800, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[29]))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cX {
		cZ = cW
		goto aQ
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cY
	if cY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[29])))
	cZ = gI
aQ:
	if cZ != 0 {
		goto C
	}
aP:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto C
	}
	f = cU
	g = 1
	goto a
aK:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy+907556+bh+116))) = bj
	cL = bR + cH
	cM = bS + 1
	if cM != 73 {
		bh = bh + 4
		bR = cL
		bS = cM
		goto aJ
	}
	goto aN
h:
	cb = 1
	cc = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f1 {
		f = cc
		g = cb
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	if f2 == 0 {
		f5 = cc
		f6 = cb
		goto A
	}
	f = cc
	g = cb
	goto a
C:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK != 0 {
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[30])))
	if gM == 0 {
		goto aS
	}
	bU = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	gO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	gP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	gQ = m.Env.PyObject_SetAttr(m, gN, gO, gP)
	a = m.M
	if gQ < 0 {
		goto c
	}
aS:
	bV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bV == 0 {
		goto c
	}
	gR = m.G1
	gS = m.Env.PyDict_GetItemString(m, bV, gR+59007)
	a = m.M
	if gS != 0 {
		goto aT
	}
	c0 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[18])))
	gU = m.Env.PyDict_SetItemString(m, bV, c0+59007, gT)
	a = m.M
	if gU < 0 {
		goto c
	}
aT:
	gV = Fn1162(m)
	a = m.M
	if gV < 0 {
		goto c
	}
	gW = Fn1163(m)
	a = m.M
	if gW < 0 {
		goto c
	}
	gX = Fn1164(m)
	a = m.M
	if gX < 0 {
		goto c
	}
	gY = Fn1165(m)
	a = m.M
	if gY < 0 {
		goto c
	}
	gZ = Fn1166(m)
	a = m.M
	if gZ < 0 {
		goto c
	}
	am = 1
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[33])))
	c1 = 0
	an = Fn1167(m, g1, c1, c1)
	a = m.M
	if an != 0 {
		goto aU
	}
	f = am
	g = 3
	goto a
c:
	f0 = 1
	f = f0
	g = f0
	goto a
aU:
	c2 = 0
	c3 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[19])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, an)
	a = m.M
	if c2 <= g4 {
		goto aV
	}
	I = an
	J = 3
	K = 0
	L = c2
f:
	fL = 0
	z = I
	A = J
	B = K
	C = L
	D = fL
	E = fL
d:
	bs = z
	bt = A
	bu = B
	bv = 0
	bw = C
	bx = D
	by = E
l:
	ag = bs
	ay = bt
	az = 0
	aA = bu
	aB = bv
	aC = bw
	aD = bx
	aE = by
i:
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto D
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	if aC == 0 {
		aV = ay
		aW = az
		aX = aA
		aY = aB
		aZ = aD
		a0 = aE
		goto m
	}
	j = ay
	k = az
	l = aA
	n = aB
	o = aC
	p = aD
	q = aE
b:
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fO {
		aV = j
		aW = k
		aX = l
		aY = n
		aZ = p
		a0 = q
		goto m
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fP
	if fP != 0 {
		aV = j
		aW = k
		aX = l
		aY = n
		aZ = p
		a0 = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aV = j
	aW = k
	aX = l
	aY = n
	aZ = p
	a0 = q
m:
	if aX == 0 {
		a7 = aV
		a8 = aW
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		goto n
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		bb = a6
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a7 = a1
	a8 = a2
	a9 = a4
	ba = a5
	bb = a6
n:
	if ba == 0 {
		ah = a7
		ai = a8
		aj = a9
		ak = bb
		goto o
	}
	bz = a7
	bA = a8
	bB = a9
	bC = ba
	bD = bb
aW:
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		ah = bz
		ai = bA
		aj = bB
		ak = bD
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		ah = bz
		ai = bA
		aj = bB
		ak = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ah = bz
	ai = bA
	aj = bB
	ak = bD
o:
	if ak == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ai == 0 {
		f = am
		g = ah
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fY {
		f = am
		g = ah
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fZ
	if fZ != 0 {
		f = am
		g = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = am
	g = ah
	goto a
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	bl = 0
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[35])))
	ao = Fn1167(m, g6, bl, bl)
	a = m.M
	if ao == 0 {
		f = am
		g = 4
		goto a
	}
	c6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[19])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[35])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, ao)
	a = m.M
	if !(0 <= g9) {
		I = ao
		J = 4
		K = 0
		L = bl
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	c9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[37])))
	T = Fn1167(m, hb, d+48, 1)
	a = m.M
	if T == 0 {
		f = 1
		g = 6
		goto a
	}
	da = 6
	hc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[36])))
	ap = Fn1168(m, T, db)
	a = m.M
	if ap == 0 {
		I = T
		J = da
		K = 0
		L = bl
		goto f
	}
	dc = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[19])))
	hf = m.Env.PyDict_SetItem(m, he, db, ap)
	a = m.M
	if !(dc <= hf) {
		I = T
		J = da
		K = dc
		L = ap
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto I
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	dh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[39])))
	U = Fn1167(m, hh, d+48, 1)
	a = m.M
	if U == 0 {
		f = 1
		g = 8
		goto a
	}
	di = 8
	hi = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[38])))
	aq = Fn1168(m, U, dj)
	a = m.M
	if aq == 0 {
		fI = U
		fJ = di
		goto J
	}
	dk = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[19])))
	hl = m.Env.PyDict_SetItem(m, hk, dj, aq)
	a = m.M
	if hl < dk {
		I = U
		J = di
		K = dk
		L = aq
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	dp = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[41])))
	V = Fn1167(m, hn, d+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	f = 1
	g = 9
	goto a
J:
	fK = 0
	I = fI
	J = fJ
	K = fK
	L = fK
	goto f
aX:
	dq = 9
	ho = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[40])))
	ar = Fn1168(m, V, dr)
	a = m.M
	if ar == 0 {
		fI = V
		fJ = dq
		goto J
	}
	ds = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[19])))
	hr = m.Env.PyDict_SetItem(m, hq, dr, ar)
	a = m.M
	if hr < ds {
		I = V
		J = dq
		K = ds
		L = ar
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[35])))
	N = Fn1169(m, ht)
	a = m.M
	if N == 0 {
		goto O
	}
	hu = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[42])))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dy == 0 {
		goto aY
	}
	hw = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, N, dx)
	a = m.M
	W = hw
aZ:
	if W != 0 {
		goto a0
	}
	e1 = 11
	e2 = 0
	e3 = N
a1:
	b6 = 0
	a1 = e1
	a2 = e2
	a3 = e3
	a4 = b6
	a5 = b6
	a6 = b6
	goto E
O:
	f = 1
	g = 11
	goto a
aY:
	hx = m.Env.PyObject_GetAttr(m, N, dx)
	a = m.M
	W = hx
	goto aZ
P:
	ca = 0
	bz = fG
	bA = ca
	bB = ca
	bC = fH
	bD = ca
	goto aW
j:
	bs = bp
	bt = bq
	bu = c
	bv = br
	bw = b
	bx = e
	by = 0
	goto l
g:
	fF = 0
	j = ab
	k = fF
	l = ac
	n = fF
	o = ad
	p = ae
	q = af
	goto b
r:
	ab = b9
	ac = c
	ad = b
	ae = e
	af = 0
	goto g
a2:
	e4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e6 + 1
a3:
	w = Fn1171(m, s)
	a = m.M
	if w != 0 {
		goto a4
	}
	e7 = 0
	a1 = e0
	a2 = eZ
	a3 = s
	a4 = e7
	a5 = s
	a6 = e7
	goto E
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[31])))
	aI = Fn1169(m, hz)
	a = m.M
	if aI == 0 {
		fG = 11
		fH = W
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aI
	as = Fn1170(m, W, d+52, -2147483647)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	dD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dD {
		goto T
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dE
	if dE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if as == 0 {
		goto O
	}
	bW = 0
	dF = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[19])))
	hB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[43])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, as)
	a = m.M
	if !(bW <= hC) {
		I = as
		J = 11
		K = 0
		L = bW
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dG {
		goto U
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dH
	if dH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[40])))
	O = Fn1169(m, hE)
	a = m.M
	if O == 0 {
		f = 1
		g = 14
		goto a
	}
	hF = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[44])))
	hG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dJ == 0 {
		goto a5
	}
	hH = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	X = hH
a6:
	if X != 0 {
		goto a7
	}
	I = O
	J = 14
	K = 0
	L = bW
	goto f
a5:
	hI = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	X = hI
	goto a6
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto V
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	r = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if r == 0 {
		fG = 14
		fH = X
		goto P
	}
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dM {
		goto W
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dN
	if dN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
a8:
	bm = 14
	c = Fn1171(m, r)
	a = m.M
	if c == 0 {
		bX = 0
		z = r
		A = bm
		B = bX
		C = bX
		D = r
		E = bX
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	dR = 0
	e = Fn1172(m, c)
	a = m.M
	if e == 0 {
		dS = 0
		z = r
		A = bm
		B = c
		C = dS
		D = dS
		E = dR
		goto d
	}
	bY = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[45])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[46])))
	hK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[47])))
	b = Fn1173(m, e, c, dT, dT, hJ, hK)
	a = m.M
	if b == 0 {
		z = r
		A = bm
		B = c
		C = 0
		D = e
		E = dR
		goto d
	}
	if c == r {
		goto a9
	}
	dU = 0
	hL = m.G1
	hM = m.Env.PyDict_SetItemString(m, b, hL+95045, r)
	a = m.M
	if hM < dU {
		z = r
		A = bm
		B = c
		C = b
		D = e
		E = dU
		goto d
	}
a9:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		ab = 22
		ac = c
		ad = b
		ae = e
		af = 0
		goto g
	}
	dX = 0
	bZ = 22
	dY = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[48])))
	hO = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[49])))
	hP = m.Env.PyDict_SetItem(m, x, hN, hO)
	a = m.M
	if hP < dX {
		z = x
		A = bZ
		B = c
		C = b
		D = e
		E = dX
		goto d
	}
	b0 = 0
	dZ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[50])))
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[51])))
	hS = m.Env.PyDict_SetItem(m, x, hQ, hR)
	a = m.M
	if hS < b0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	aJ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52])))
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[19])))
	hW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[53])))
	F = Fn1174(m, aJ+746736, hT, hU, hV, hW)
	a = m.M
	if F == 0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	hX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
	if aK == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hZ = m.G9
	h0 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[54])))
	if hY != hZ {
		goto ba
	}
	h1 = m.Env.PyDict_SetItem(m, b, d0, F)
	a = m.M
	d1 = h1
bb:
	d2 = 0
	if d2 <= d1 {
		goto bc
	}
	j = 22
	k = 0
	l = c
	n = d2
	o = b
	p = e
	q = F
	goto b
ba:
	h2 = m.Env.PyObject_SetItem(m, b, d0, F)
	a = m.M
	d1 = h2
	goto bb
bc:
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d3 {
		goto Z
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d4
	if d4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	at = 25
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = at
		goto r
	}
	d5 = 0
	d6 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[55])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[56])))
	h5 = m.Env.PyDict_SetItem(m, h, h3, h4)
	a = m.M
	if !(d5 <= h5) {
		j = at
		k = 0
		l = c
		n = d5
		o = b
		p = e
		q = h
		goto b
	}
	d7 = 0
	d8 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[57])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[58])))
	h8 = m.Env.PyDict_SetItem(m, h, h6, h7)
	a = m.M
	if !(d7 <= h8) {
		j = at
		k = 0
		l = c
		n = d7
		o = b
		p = e
		q = h
		goto b
	}
	d9 = 0
	ea = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[59])))
	ia = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[60])))
	ib = m.Env.PyDict_SetItem(m, h, h9, ia)
	a = m.M
	if !(d9 <= ib) {
		j = at
		k = 0
		l = c
		n = d9
		o = b
		p = e
		q = h
		goto b
	}
	b1 = 0
	eb = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[50])))
	id = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[38])))
	ie = m.Env.PyDict_SetItem(m, h, ic, id)
	a = m.M
	if !(b1 <= ie) {
		j = at
		k = 0
		l = c
		n = b1
		o = b
		p = e
		q = h
		goto b
	}
	aL = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	ih = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[46])))
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[19])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[62])))
	t = Fn1174(m, aL+746752, ig, ih, ii, ij)
	a = m.M
	if t == 0 {
		j = at
		k = 0
		l = c
		n = b1
		o = b
		p = e
		q = h
		goto b
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	bn = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[63])))
	ec = m.Env.PyObject_CallObject(m, im, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = ec
	ed = 25
	if ec == 0 {
		ag = t
		ay = ed
		az = bn
		aA = c
		aB = 0
		aC = b
		aD = e
		aE = h
		goto i
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[40])))
	P = Fn1169(m, io)
	a = m.M
	if P == 0 {
		ag = t
		ay = 29
		az = bn
		aA = c
		aB = 0
		aC = b
		aD = e
		aE = h
		goto i
	}
	ip = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[64])))
	iq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if ef == 0 {
		goto bd
	}
	ir = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, P, ee)
	a = m.M
	b2 = ir
be:
	if b2 != 0 {
		goto bf
	}
	ag = t
	ay = 29
	az = bn
	aA = c
	aB = P
	aC = b
	aD = e
	aE = h
	goto i
bd:
	is = m.Env.PyObject_GetAttr(m, P, ee)
	a = m.M
	b2 = is
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = h
	it = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = b2
	iu = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = iu + 532
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	if aM == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iw = m.G9
	ix = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[65])))
	if iv != iw {
		goto bg
	}
	iy = m.Env.PyDict_SetItem(m, b, ei, t)
	a = m.M
	ej = iy
bh:
	ek = 0
	if ej < ek {
		z = t
		A = ed
		B = c
		C = b
		D = e
		E = ek
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bi
	}
	ab = 42
	ac = c
	ad = b
	ae = e
	af = 0
	goto g
bg:
	iz = m.Env.PyObject_SetItem(m, b, ei, t)
	a = m.M
	ej = iz
	goto bh
bi:
	en = 0
	au = 42
	eo = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[55])))
	iB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[56])))
	iC = m.Env.PyDict_SetItem(m, i, iA, iB)
	a = m.M
	if iC < en {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = en
		goto d
	}
	ep = 0
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
	iE = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	iF = m.Env.PyDict_SetItem(m, i, iD, iE)
	a = m.M
	if iF < ep {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = ep
		goto d
	}
	er = 0
	es = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[66])))
	iH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[67])))
	iI = m.Env.PyDict_SetItem(m, i, iG, iH)
	a = m.M
	if iI < er {
		z = i
		A = au
		B = c
		C = b
		D = e
		E = er
		goto d
	}
	b3 = 0
	et = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[50])))
	iK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[51])))
	iL = m.Env.PyDict_SetItem(m, i, iJ, iK)
	a = m.M
	if iL < b3 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	aN = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[68])))
	iN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	iO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[19])))
	iP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	u = Fn1174(m, aN+746768, iM, iN, iO, iP)
	a = m.M
	if u == 0 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	iQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	aO = 0
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[63])))
	eu = m.Env.PyObject_CallObject(m, iS, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = eu
	if eu == aO {
		bs = i
		bt = au
		bu = c
		bv = aO
		bw = b
		bx = e
		by = u
		goto l
	}
	ev = 46
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[40])))
	Q = Fn1169(m, iU)
	a = m.M
	if Q == 0 {
		bs = i
		bt = ev
		bu = c
		bv = aO
		bw = b
		bx = e
		by = u
		goto l
	}
	iV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[70])))
	iW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if ex == 0 {
		goto bj
	}
	iX = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, Q, ew)
	a = m.M
	b4 = iX
bk:
	if b4 == 0 {
		ag = i
		ay = ev
		az = Q
		aA = c
		aB = aO
		aC = b
		aD = e
		aE = u
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ey {
		goto ac
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ez
	if ez != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = i
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(iZ)+8)) = b4
	i0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = i0 + 533
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
	if aP == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = m.G9
	i3 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[71])))
	if i1 != i2 {
		goto bl
	}
	i4 = m.Env.PyDict_SetItem(m, b, eA, u)
	a = m.M
	eB = i4
bm:
	eC = 0
	if eC <= eB {
		goto bn
	}
	j = 42
	k = 0
	l = c
	n = eC
	o = b
	p = e
	q = u
	goto b
bj:
	iY = m.Env.PyObject_GetAttr(m, Q, ew)
	a = m.M
	b4 = iY
	goto bk
bl:
	i5 = m.Env.PyObject_SetItem(m, b, eA, u)
	a = m.M
	eB = i5
	goto bm
bn:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto ad
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	aQ = 58
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b9 = aQ
		goto r
	}
	b5 = 0
	eF = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[50])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[72])))
	i8 = m.Env.PyDict_SetItem(m, G, i6, i7)
	a = m.M
	if !(b5 <= i8) {
		j = aQ
		k = 0
		l = c
		n = G
		o = b
		p = e
		q = b5
		goto b
	}
	aR = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[73])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46])))
	jb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[19])))
	jc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[74])))
	Y = Fn1174(m, aR+746784, i9, ja, jb, jc)
	a = m.M
	if Y == 0 {
		j = aQ
		k = 0
		l = c
		n = G
		o = b
		p = e
		q = b5
		goto b
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
	if aS == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eG
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	Z = Fn1170(m, jf, d+52, -2147483647)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto ae
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	if Z == 0 {
		ab = aQ
		ac = c
		ad = b
		ae = e
		af = eG
		goto g
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jh = m.G9
	ji = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[76])))
	if jg != jh {
		goto bo
	}
	jj = m.Env.PyDict_SetItem(m, b, eJ, Z)
	a = m.M
	eK = jj
bp:
	eL = 0
	if eL <= eK {
		goto bq
	}
	j = aQ
	k = 0
	l = c
	n = eL
	o = b
	p = e
	q = Z
	goto b
bo:
	jk = m.Env.PyObject_SetItem(m, b, eJ, Z)
	a = m.M
	eK = jk
	goto bp
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	eO = 14
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[45])))
	aa = Fn1177(m, e, jm, c, b)
	a = m.M
	if aa == 0 {
		b9 = eO
		goto r
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	eP = 0
	eQ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[19])))
	jp = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[45])))
	jq = m.Env.PyDict_SetItem(m, jo, jp, aa)
	a = m.M
	if !(eP <= jq) {
		j = eO
		k = 0
		l = c
		n = eP
		o = b
		p = e
		q = aa
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto ai
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[45])))
	av = Fn1169(m, js)
	a = m.M
	if av == 0 {
		f = 1
		g = 75
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = av
	eZ = 0
	e0 = 75
	s = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if s != 0 {
		goto a2
	}
	e1 = e0
	e2 = eZ
	e3 = av
	goto a1
a4:
	e8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e8 {
		goto ak
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e9
	if e9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bo = 75
	fa = 0
	y = Fn1172(m, w)
	a = m.M
	if y == 0 {
		ab = bo
		ac = 0
		ad = w
		ae = s
		af = fa
		goto g
	}
	b7 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[77])))
	jt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[46])))
	ju = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[78])))
	H = Fn1173(m, y, w, fb, fb, jt, ju)
	a = m.M
	if H == 0 {
		ab = bo
		ac = y
		ad = w
		ae = s
		af = fa
		goto g
	}
	if w == s {
		goto br
	}
	fc = 0
	jv = m.G1
	jw = m.Env.PyDict_SetItemString(m, H, jv+95045, s)
	a = m.M
	if jw < fc {
		fD = fc
		fE = s
		goto bs
	}
br:
	fd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fd {
		goto al
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fe
	if fe != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	ff = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[77])))
	R = Fn1177(m, y, jy, w, H)
	a = m.M
	if R != 0 {
		goto bt
	}
	fD = ff
	fE = 0
bs:
	j = bo
	k = 0
	l = y
	n = fD
	o = w
	p = fE
	q = H
	goto b
bt:
	jz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[36])))
	aT = Fn1169(m, jB)
	a = m.M
	if aT == 0 {
		b8 = ff
		goto w
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fg
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jD
	aU = Fn1170(m, aT, d+52, -2147483647)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
am:
	if aU == 0 {
		b8 = fg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = R
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fj
	aw = Fn1170(m, aU, d+52, -2147483647)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
an:
	if aw == 0 {
		b8 = fj
		goto w
	}
	fm = 0
	fn = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[19])))
	jF = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[77])))
	jG = m.Env.PyDict_SetItem(m, jE, jF, aw)
	a = m.M
	if fm <= jG {
		goto bu
	}
	j = bo
	k = aw
	l = y
	n = fm
	o = w
	p = R
	q = H
	goto b
w:
	j = 74
	k = 0
	l = y
	n = b8
	o = w
	p = R
	q = H
	goto b
bu:
	fo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fo {
		goto ao
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	fs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fs {
		goto aq
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fu {
		goto ar
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto c
	}
	fy = 0
	fz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[19])))
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[80])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ax)
	a = m.M
	if !(fy <= jJ) {
		fA = 0
		ab = 1
		ac = fy
		ad = ax
		ae = fA
		af = fA
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto e
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
ax:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR != 0 {
		goto e
	}
	jS = m.G1
	jT = m.G3
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.Env.PyErr_SetString(m, jU, jS+59002)
	a = m.M
	goto e
az:
	gb = 0
	goto aA
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g9, b, cV, ha, bk, cW, cb, cX, cc, cY, hb, hc, cd, cZ, ce, c0 int32
	var bl, hd, he, hf, hg, hh, c1, cf, cg, c2, hi, c3, c4, ch, ap, aq int32
	var hj, hk, hl, hm, c5, aw, c, ar, k, c6, hn, ho, c7, c8, bm, hp int32
	var c9, ax, e, ci, da, ay, az, t, q, y, u, v, w, hq, hr, db int32
	var hs, cj, dc, ck, dd, de, cl, cm, df, dg, ht, hu, hv, dh, di, dj int32
	var hw, as, hx, cn, hy, dk, hz, co, hA, hB, hC, hD, hE, hF, hG, hH int32
	var aA, hI, dl, dm, hJ, hK, hL, dn, hM, do, r, aB, dp, dq, dr, ds int32
	var hN, hO, cp, cq, dt, du, dv, dw, at, dx, aC, dy, dz, dA, dB, dC int32
	var dD, dE, dF, bn, f, dG, dH, dI, dJ, hP, hQ, o, dK, dL, bo, dM int32
	var hR, hS, dN, dO, dP, bp, dQ, hT, dR, hU, cr, bq, br, bs, dS, d int32
	var bt, aD, x, F, n, i, j, hV, hW, dT, hX, cs, dU, ct, dV, cu int32
	var dW, cv, dX, dY, hY, hZ, h0, dZ, d0, s, cw, d1, d2, d3, d4, h1 int32
	var h2, h, d5, d6, d7, d8, h3, h4, h5, h6, d9, ea, eb, ec, h7, cx int32
	var h8, aE, ed, ee, h9, ia, ib, ef, z, ic, eg, id, eh, ie, ig, A int32
	var ei, ej, ek, ih, ii, cy, cz, el, em, en, eo, ep, aF, au, eq, g int32
	var er, es, et, eu, ev, ew, ex, ij, ik, il, im, ey, ez, eA, eB, in int32
	var cA, io, aG, eC, eD, ip, iq, ir, eE, B, is, eF, it, eG, iu, iv int32
	var C, eH, eI, eJ, iw, ix, cB, cC, eK, eL, eM, eN, aH, av, eO, eP int32
	var iy, iz, bu, eQ, eR, eS, eT, eU, eV, eW, iA, iB, aI, aJ, eX, eY int32
	var cD, cE, eZ, e0, G, K, bv, bw, e1, bx, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, iC, iD, l, fc, fd, aK, fe, iE, iF, ff, fg, by int32
	var fh, iG, fi, cF, fj, fk, aL, iH, iI, iJ, iK, fl, fm, fn, iL, iM int32
	var iN, bz, fo, cG, fp, cH, fq, fr, aM, aN, fs, ft, p, fu, fv, iO int32
	var cI, L, aO, fw, iP, iQ, fx, fy, fz, fA, fB, H, D, fC, fD, fE int32
	var fF, fG, fH, fI, iR, iS, aP, aQ, fJ, fK, cJ, cK, fL, fM, I, N int32
	var bA, bB, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, iT, cL, cM int32
	var fY, fZ, f0, iU, f1, f2, iV, iW, iX, f3, f4, cN, cO, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, cP, cQ, cR, cS, cT, cU, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, gq, O, P, Q, R, S int32
	var J, T, U, V, W, X, Y, gr, gs, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, gt, gu, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var gv, gw, gx, gy, gz, gA, gB, gC, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, gD, a0, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, gO, gP, aj int32
	var ak, E, al, am, an, ao, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var b6, g0, g1, b7, g2, g3, bh, b8, iY, iZ, i0, b9, g4, g5, ca, g6 int32
	var g7, g8, bi, bj int32
	var i1 int64
	_, _, _, _, _ = hf, iK, iN, iX, i0
	g9 = m.G0
	b = g9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ha
	i1 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i1
	if l3 == 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto d
	}
	if bk == 0 {
		goto R
	}
	cW = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto S
	case 2:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 44158
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl + 27185
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, bl+122245, b+48)
	a = m.M
e:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto o
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g6 {
		goto o
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g7
	if g7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	g8 = m.G1
	Fn1707(m, g8+44122, 381, g8+3009)
	a = m.M
	bi = b
	bj = 0
f:
	m.G0 = bi + 128
	return bj
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 == 0 {
		goto e
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g4 {
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g5
	if g5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 44158
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8 + 27185
	iY = m.G10
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, b8+122245, b+80)
	a = m.M
	goto d
aV:
	bh = ap + 2
	goto a
aW:
	bh = ap + 3
	goto a
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = 0
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aX
	}
	gD = 398
aY:
	a0 = 0
	gE = a0
	gF = a0
	gG = b
	gH = ar
	gI = k
	gJ = gD
	gK = a0
	gL = a0
	gM = a0
aZ:
	gN = m.G1
	Fn1707(m, gN+44122, gJ, gN+3009)
	a = m.M
	a1 = gE
	a2 = gF
	a3 = gG
	a4 = gH
	a5 = gI
	a6 = gK
	a7 = gL
	a8 = gM
p:
	if a5 == 0 {
		aj = a1
		ak = a2
		E = a3
		al = a4
		am = a6
		an = a7
		ao = a8
		goto q
	}
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	bd = a5
	be = a6
	bf = a7
	bg = a8
T:
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		aj = a9
		ak = ba
		E = bb
		al = bc
		am = be
		an = bf
		ao = bg
		goto q
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gP
	if gP != 0 {
		aj = a9
		ak = ba
		E = bb
		al = bc
		am = be
		an = bf
		ao = bg
		goto q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aj = a9
	ak = ba
	E = bb
	al = bc
	am = be
	an = bf
	ao = bg
q:
	if ao == 0 {
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gQ {
		goto r
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gR
	if gR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gU {
		goto t
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gV
	if gV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if an == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if b6 == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if b7 == 0 {
		bi = E
		bj = al
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g2 {
		bi = E
		bj = al
		goto f
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g3
	if g3 != 0 {
		bi = E
		bj = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bi = E
	bj = al
	goto f
U:
	c1 = (2 - l2) & 3
	if c1 == 0 {
		ch = l2
		goto a0
	}
	cf = l2
	cg = b + 104 + l2<<2
	c2 = c1
a1:
	hi = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hi == 0 {
		bh = cf
		goto a
	}
	c3 = cf + 1
	c4 = c2 + -1
	if c4 != 0 {
		cf = c3
		cg = cg + 4
		c2 = c4
		goto a1
	}
	ch = c3
a0:
	if uint32(l2+1) < 3 {
		goto g
	}
	ap = ch
	aq = b + 104 + ch<<2
a2:
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if hj == 0 {
		bh = ap
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if hk != 0 {
		goto a3
	}
	bh = ap + 1
	goto a
aS:
	hg = m.G1
	hh = Fn1792(m, l3, cW, b+112, b+104, l2, bk, hg+44158)
	a = m.M
	if hh < 0 {
		goto d
	}
	goto U
R:
	if l2 != 2 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	goto g
S:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = cY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	hb = m.G1
	hc = Fn1792(m, l3, cW, b+112, b+104, l2, bk, hb+44158)
	a = m.M
	if hc < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto U
aT:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cX + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	goto S
a3:
	hl = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if hl == 0 {
		goto aV
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if hm == 0 {
		goto aW
	}
	c5 = ap + 4
	if c5 != 2 {
		ap = c5
		aq = aq + 16
		goto a2
	}
	goto g
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hn = m.G28
	if c6 == hn {
		goto a8
	}
	ho = m.G29
	if c6 != ho {
		goto a9
	}
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		c8 = 0
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c7 + 1
	c8 = 0
ba:
	e = aw
	ci = c8
	da = 0
bb:
	ay = b + 116
	az = 0
	t = az
	q = az
	y = da
	u = az
	v = az
	w = az
x:
	if ci != 0 {
		goto bc
	}
	hq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hr = m.G28
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hq != hr {
		goto bd
	}
	if db <= y {
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(hs+y<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if dc < 1073741824 {
		de = dc
		cl = cj
		goto V
	}
	cm = cj
W:
	bn = y + 1
	f = cm
be:
	if q == 0 {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dI + 1
bf:
	dJ = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	o = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto X
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bo = 0
	if o != 0 {
		goto bg
	}
	dQ = 0
bh:
	cP = 0
	cQ = t
	cR = dQ
	cS = u
	cT = v
	cU = w
Y:
	gg = 0
	O = cP
	P = cQ
	Q = f
	R = cR
	S = gg
	J = e
	T = 400
	U = cS
	V = cT
	W = cU
	X = gg
	Y = bo
b:
	gr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gr {
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if R == 0 {
		Z = O
		aa = P
		ab = Q
		ac = S
		ad = T
		ae = U
		af = V
		ag = W
		ah = X
		ai = Y
		goto z
	}
	bV = O
	bW = P
	bX = Q
	bY = R
	bZ = S
	b0 = T
	b1 = U
	b2 = V
	b3 = W
	b4 = X
	b5 = Y
bi:
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gt {
		Z = bV
		aa = bW
		ab = bX
		ac = bZ
		ad = b0
		ae = b1
		af = b2
		ag = b3
		ah = b4
		ai = b5
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gu
	if gu != 0 {
		Z = bV
		aa = bW
		ab = bX
		ac = bZ
		ad = b0
		ae = b1
		af = b2
		ag = b3
		ah = b4
		ai = b5
		goto z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	Z = bV
	aa = bW
	ab = bX
	ac = bZ
	ad = b0
	ae = b1
	af = b2
	ag = b3
	ah = b4
	ai = b5
z:
	if Z == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ah == 0 {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gB {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	if gC != 0 {
		aR = aa
		aS = b
		aT = ab
		aU = ar
		aV = k
		aW = ad
		aX = ae
		aY = af
		aZ = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aR = aa
	aS = b
	aT = ab
	aU = ar
	aV = k
	aW = ad
	aX = ae
	aY = af
	aZ = ag
i:
	gE = aX
	gF = aR
	gG = aS
	gH = aU
	gI = aV
	gJ = aW
	gK = aY
	gL = aZ
	gM = aT
	goto aZ
j:
	gq = 0
	O = bL
	P = bM
	Q = bN
	R = bO
	S = gq
	J = bP
	T = bQ
	U = bR
	V = bS
	W = bT
	X = gq
	Y = bU
	goto b
k:
	bL = bC
	bM = bD
	bN = bE
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = 0
	goto j
aa:
	gp = 0
	bC = gp
	bD = gh
	bE = gi
	bF = gp
	bG = gj
	bH = gk
	bI = gl
	bJ = gm
	bK = gn
	goto k
a9:
	bm = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if bm == 0 {
		gD = 399
		goto aY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hp)+112))
	if c9 != 0 {
		e = bm
		ci = c9
		da = -1
		goto bb
	}
	ax = 0
	gh = ax
	gi = ax
	gj = bm
	gk = 399
	gl = ax
	gm = ax
	gn = ax
	goto aa
ab:
	bL = d
	bM = h
	bN = f
	bO = 0
	bP = e
	bQ = 406
	bR = n
	bS = i
	bT = j
	bU = bo
	goto j
ac:
	gf = 0
	O = d
	P = h
	Q = f
	R = gf
	S = gb
	J = e
	T = gc
	U = gd
	V = i
	W = j
	X = gf
	Y = ge
	goto b
ad:
	ga = 0
	O = d
	P = h
	Q = f
	R = f7
	S = ev
	J = e
	T = f8
	U = f9
	V = i
	W = j
	X = ga
	Y = ga
	goto b
ae:
	f7 = 0
	f8 = f5
	f9 = f6
	goto ad
D:
	bC = d
	bD = h
	bE = f
	bF = cN
	bG = e
	bH = cO
	bI = g
	bJ = i
	bK = j
	goto k
af:
	f5 = f4
	f6 = g
	goto ae
ag:
	f4 = 408
	goto af
ah:
	bL = d
	bM = h
	bN = f
	bO = l
	bP = e
	bQ = aK
	bR = g
	bS = i
	bT = j
	bU = fl
	goto j
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		goto aj
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	iU = Fn1822(m)
	a = m.M
	if iU != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fY
	f1 = m.G1
	if L != 0 {
		goto bk
	}
	f2 = 27185
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1 + f2
	iV = m.G17
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, f1+52540, b+32)
	a = m.M
bj:
	f3 = 0
	O = d
	P = h
	Q = f
	R = 0
	S = f3
	J = e
	T = aK
	U = g
	V = i
	W = j
	X = L
	Y = f3
	goto b
E:
	bC = d
	bD = h
	bE = f
	bF = cL
	bG = e
	bH = cM
	bI = g
	bJ = D
	bK = H
	goto k
F:
	a9 = g
	ba = h
	bb = b
	bc = fO
	bd = k
	be = D
	bf = H
	bg = f
	goto T
bm:
	cL = fX
	cM = 417
	goto E
h:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
bn:
	hw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[85])))
	if as == 0 {
		goto al
	}
	hx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[86])))
	if cn == 4 {
		goto bo
	}
	switch cn + -128 {
	case 0:
		goto bp
	case 1:
		goto al
	case 2:
		goto bq
	default:
	}
	switch cn + -1 {
	case 0:
		goto br
	default:
	case 2:
		goto bs
	}
al:
	hH = m.G0
	aA = hH - 16
	m.G0 = aA
	hI = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[87])))
	if dl != 0 {
		dn = dl
		goto bt
	}
	dm = 0
	hJ = Fn1840(m)
	a = m.M
	if hJ < dm {
		do = dm
		goto bu
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[87])))
	dn = hL
bt:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	hM = Fn1696(m, dn, aA+12, -2147483647)
	a = m.M
	do = hM
bu:
	m.G0 = aA + 16
	r = do
c:
	if r != 0 {
		goto bv
	}
	dp = 0
bw:
	dq = 0
	bV = dq
	bW = t
	bX = q
	bY = c
	bZ = 0
	b0 = 418
	b1 = u
	b2 = v
	b3 = w
	b4 = dp
	b5 = dq
	goto bi
bc:
	df = m.T0[ci].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if df != 0 {
		bn = y
		f = df
		goto be
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto h
	}
	ht = m.G18
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = Fn1731(m, dg, hu)
	a = m.M
	if hv != 0 {
		goto bx
	}
	gh = t
	gi = q
	gj = e
	gk = 399
	gl = u
	gm = v
	gn = w
	goto aa
V:
	*(*int32)(unsafe.Add(a, uint32(cl))) = de + 1
	cm = cl
	goto W
bd:
	if db <= y {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dd {
		cm = ck
		goto W
	}
	de = dd
	cl = ck
	goto V
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
br:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[88])))
	hG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, hF)
	a = m.M
	r = hG
	goto c
bs:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[88])))
	hD = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, k, hC, 0)
	a = m.M
	r = hD
	goto c
bq:
	co = 0
	hA = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, co, co, co)
	a = m.M
	r = hA
	goto c
bp:
	dk = 0
	hz = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, k, dk, dk)
	a = m.M
	r = hz
	goto c
bo:
	hy = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	r = hy
	goto c
by:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hO = m.G27
	if hN == hO {
		goto bz
	}
	at = 0
	dx = -2147483647
	aC = c
	dy = ay
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	dz = Fn1696(m, aC, dy, dx)
	a = m.M
	if at == 0 {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
an:
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ao:
	if dz == 0 {
		goto bB
	}
	a9 = u
	ba = t
	bb = b
	bc = dz
	bd = k
	be = v
	bf = w
	bg = q
	goto T
bv:
	aB = m.Env.PySequence_List(m, r)
	a = m.M
	if aB != 0 {
		goto by
	}
	dp = r
	goto bw
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dt {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dt + 1
bC:
	du = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = du + 1
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	at = cq
	dx = 2
	aC = cp
	dy = b + 112
	goto bA
bB:
	aR = t
	aS = b
	aT = q
	aU = ar
	aV = k
	aW = 418
	aX = u
	aY = v
	aZ = w
	goto i
l:
	x = t
	F = bt
	n = u
	i = v
	j = w
aq:
	if aD != 0 {
		goto bE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = m.G28
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hV != hW {
		goto bF
	}
	if dT <= F {
		goto m
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(hX+F<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if dU < 1073741824 {
		cu = cs
		dW = dU
		goto ar
	}
	cv = cs
as:
	s = cv
	cw = F + 1
bG:
	if x == 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d3 + 1
bH:
	d4 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	h = m.Env.PyObject_VectorcallMethod(m, h2, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if h != 0 {
		goto bI
	}
	bL = d
	bM = s
	bN = f
	bO = 0
	bP = e
	bQ = 402
	bR = n
	bS = i
	bT = j
	bU = bo
	goto j
au:
	if 1073741823 < cr {
		d = bq
		bt = br
		aD = bs
		goto l
	}
	dS = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		d = bq
		bt = br
		aD = bs
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = bq
	bt = br
	aD = bs
	goto l
bJ:
	hT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dR != 0 {
		goto bK
	}
	cP = bp
	cQ = t
	cR = o
	cS = u
	cT = v
	cU = w
	goto Y
bg:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hR = m.G28
	if dM == hR {
		goto bL
	}
	hS = m.G29
	if dM != hS {
		goto bM
	}
bL:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if dN <= 1073741823 {
		goto bN
	}
	d = o
	bt = 0
	aD = 0
	goto l
bM:
	bp = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if bp != 0 {
		goto bJ
	}
	dQ = o
	goto bh
bN:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	dP = 0
	cr = dO
	bq = o
	br = dP
	bs = dP
	goto au
bK:
	hU = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = hU
	bq = bp
	br = -1
	bs = dR
	goto au
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		t = x
		q = f
		y = bn
		u = n
		v = i
		w = j
		goto x
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		t = x
		q = f
		y = bn
		u = n
		v = i
		w = j
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = x
	q = f
	y = bn
	u = n
	v = i
	w = j
	goto x
bE:
	dX = m.T0[aD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dX != 0 {
		s = dX
		cw = F
		goto bG
	}
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto m
	}
	hY = m.G18
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn1731(m, dY, hZ)
	a = m.M
	if h0 != 0 {
		goto bO
	}
	cP = d
	cQ = x
	cR = 0
	cS = n
	cT = i
	cU = j
	goto Y
ar:
	*(*int32)(unsafe.Add(a, uint32(cu))) = dW + 1
	cv = cu
	goto as
bF:
	if dT <= F {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dV {
		cv = ct
		goto as
	}
	cu = ct
	dW = dV
	goto ar
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bI:
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	h3 = m.G22
	if h == h3 {
		goto aw
	}
	h4 = m.G21
	if h == h4 {
		goto aw
	}
	h5 = m.G5
	if h != h5 {
		goto bP
	}
aw:
	h6 = m.G22
	eb = base.B2i32(h == h6)
bQ:
	if eb == 0 {
		x = h
		F = cw
		goto aq
	}
	ec = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[91])))
	cx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[92])))
	h8 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h7, cx, h8)
	a = m.M
	if aE == 0 {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		z = aE
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed + 1
	z = aE
ax:
	ic = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[93])))
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if eh == 0 {
		goto bS
	}
	ie = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, z, eg)
	a = m.M
	A = ie
bT:
	ei = 406
	if A != 0 {
		goto bU
	}
	gb = z
	gc = ei
	gd = n
	ge = bo
	goto ac
bP:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto bQ
	}
	bC = d
	bD = h
	bE = f
	bF = d9
	bG = e
	bH = 404
	bI = n
	bJ = i
	bK = j
	goto k
bR:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bV
	}
	h9 = m.G13
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ee, ia)
	a = m.M
	if ib == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ef = Fn1710(m, cx)
	a = m.M
	if ef == 0 {
		goto ab
	}
	z = ef
	goto ax
bS:
	ig = m.Env.PyObject_GetAttr(m, z, eg)
	a = m.M
	A = ig
	goto bT
bU:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G27
	if ih == ii {
		goto bW
	}
	ep = -2147483647
	aF = A
	au = 0
	eq = ay
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	g = Fn1696(m, aF, eq, ep)
	a = m.M
	if au == 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		goto I
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
az:
	ev = 0
	if g != 0 {
		goto bY
	}
	f5 = ei
	f6 = n
	goto ae
bW:
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < el {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = el + 1
bZ:
	em = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < em {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = em + 1
b0:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	ep = 2
	aF = cy
	au = cz
	eq = b + 112
	goto bX
bY:
	if n == 0 {
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ew {
		goto J
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	ij = m.G22
	if g == ij {
		goto aB
	}
	ik = m.G21
	if g == ik {
		goto aB
	}
	il = m.G5
	if g != il {
		goto b1
	}
aB:
	im = m.G22
	eA = base.B2i32(g == im)
b2:
	if eA != 0 {
		goto b3
	}
	eB = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[91])))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[94])))
	io = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, in, cA, io)
	a = m.M
	if aG == 0 {
		goto b4
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eC {
		B = aG
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC + 1
	B = aG
aC:
	is = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[95])))
	it = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eG == 0 {
		goto b5
	}
	iu = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, B, eF)
	a = m.M
	C = iu
b6:
	eH = 408
	if C != 0 {
		goto b7
	}
	gb = ev
	gc = eH
	gd = g
	ge = B
	goto ac
b1:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ey <= ez {
		eA = ez
		goto b2
	}
	cN = ey
	cO = 407
	goto D
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fa + 1
b8:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	l = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	aK = 413
	if l == 0 {
		f4 = aK
		goto af
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iE = m.G29
	if fe == iE {
		goto b9
	}
	iF = m.G28
	if fe != iF {
		goto ca
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ff != 2 {
		aL = ff
		goto aE
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fh {
		fi = fg
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fh + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fi = iG
cb:
	cF = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fj <= 1073741823 {
		cH = cF
		fq = fj
		fr = by
		goto aF
	}
	aM = cF
	aN = by
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		H = aM
		D = aN
		goto n
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft == 0 {
		fz = l
		fA = aM
		fB = aN
		goto aH
	}
	H = aM
	D = aN
n:
	if i == 0 {
		goto K
	}
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto K
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fE {
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fF
	if fF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	fG = 0
	fH = m.Env.PyDict_Contains(m, k, D)
	a = m.M
	if fG <= fH {
		goto cc
	}
	cL = fG
	cM = 415
	goto E
b4:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cd
	}
	ip = m.G13
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, eD, iq)
	a = m.M
	if ir == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	eE = Fn1710(m, cA)
	a = m.M
	if eE == 0 {
		goto ag
	}
	B = eE
	goto aC
b5:
	iv = m.Env.PyObject_GetAttr(m, B, eF)
	a = m.M
	C = iv
	goto b6
b7:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ix = m.G27
	if iw == ix {
		goto ce
	}
	aH = C
	av = 0
	eO = -2147483646
	eP = ay
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iz
	bu = Fn1696(m, aH, eP, eO)
	a = m.M
	if av == 0 {
		goto M
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	if bu != 0 {
		goto cg
	}
	cN = 0
	cO = eH
	goto D
ce:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eK {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eK + 1
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	aH = cB
	av = cC
	eO = 3
	eP = b + 112
	goto cf
cg:
	eU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eU {
		goto aL
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eV
	if eV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aL:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cj:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iB = m.G27
	if iA == iB {
		goto ck
	}
	G = 0
	K = c
	bv = -2147483648
	bw = ay
N:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	bx = Fn1696(m, K, bw, bv)
	a = m.M
	if G == e1 {
		goto O
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto O
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	if bx != 0 {
		goto cl
	}
	cN = 0
	cO = 412
	goto D
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cm:
	eY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eY {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY + 1
cn:
	cD = 1
	cE = b + 112
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		G = aJ
		K = aI
		bv = cD
		bw = cE
		goto N
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		G = aJ
		K = aI
		bv = cD
		bw = cE
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = aJ
	K = aI
	bv = cD
	bw = cE
	goto N
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto aN
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(e8 <= 1073741823) {
		a1 = g
		a2 = h
		a3 = b
		a4 = bx
		a5 = k
		a6 = i
		a7 = j
		a8 = f
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		a1 = g
		a2 = h
		a3 = b
		a4 = bx
		a5 = k
		a6 = i
		a7 = j
		a8 = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a1 = g
	a2 = h
	a3 = b
	a4 = bx
	a5 = k
	a6 = i
	a7 = j
	a8 = f
	goto p
aH:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	H = fA
	D = fB
	goto n
co:
	fu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aO:
	iO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	L = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if L != 0 {
		goto cp
	}
	fY = 0
	goto ai
aP:
	f7 = l
	f8 = aK
	f9 = g
	goto ad
ca:
	p = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if p != 0 {
		goto co
	}
	goto aP
aF:
	*(*int32)(unsafe.Add(a, uint32(cH))) = fq + 1
	aM = cH
	aN = fr
	goto aG
cq:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fo {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fo + 1
cr:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= fp {
		aM = cG
		aN = bz
		goto aG
	}
	cH = cG
	fq = fp
	fr = bz
	goto aF
aE:
	if aL < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iH = m.G1
	iI = m.G17
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+122329, b)
	a = m.M
	goto aP
b9:
	fk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fk == 2 {
		goto cq
	}
	aL = fk
	goto aE
cs:
	fl = 0
	if aL < fl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	fm = m.G1
	if aL == 1 {
		goto ct
	}
	fn = 27185
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm + fn
	iL = m.G17
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, fm+52540, b+16)
	a = m.M
	goto ah
ct:
	fn = 122704
	goto cu
cp:
	aO = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aO == 0 {
		fY = 1
		goto ai
	}
	fw = 0
	iP = m.T0[cI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iQ = Fn1821(m, iP)
	a = m.M
	if !(fw <= iQ) {
		O = d
		P = h
		Q = f
		R = fw
		S = aO
		J = e
		T = aK
		U = g
		V = i
		W = j
		X = L
		Y = p
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		H = aO
		D = L
		goto n
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		H = aO
		D = L
		goto n
	}
	fz = p
	fA = aO
	fB = L
	goto aH
cc:
	if fH != 1 {
		goto cv
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fI + 1
cw:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iS = m.G27
	if iR == iS {
		goto cx
	}
	I = 0
	N = c
	bA = -2147483648
	bB = ay
P:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	fO = Fn1696(m, N, bB, bA)
	a = m.M
	if I == fN {
		goto Q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fP {
		goto Q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fQ
	if fQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	fR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	if fO != 0 {
		goto cy
	}
	cL = 0
	cM = 416
	goto E
cv:
	fX = 0
	iT = m.Env.PyDict_SetItem(m, k, D, H)
	a = m.M
	if fX <= iT {
		x = h
		F = cw
		n = g
		i = D
		j = H
		goto aq
	}
	goto bm
cx:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ + 1
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cA:
	cJ = 1
	cK = b + 112
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		I = aQ
		N = aP
		bA = cJ
		bB = cK
		goto P
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		I = aQ
		N = aP
		bA = cJ
		bB = cK
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aQ
	N = aP
	bA = cJ
	bB = cK
	goto P
cy:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto aR
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto F
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto F
bk:
	f2 = 122704
	goto bl
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, cJ, hu, bE, bF, cK, bG, cL, hv, hw, cM, hx, cN, hy, cO int32
	var bH, hz, bg, hA, hB, hC, bh, cP, cQ, bi, cR, bI, bJ, cS, hD, cT int32
	var hE, hF, hG, aC, an, hH, cU, cV, cW, hI, hJ, hK, bj, cX, cY, cZ int32
	var Z, c0, bk, d, bK, hL, hM, c1, c2, aD, ao, aE, aF, aG, aH, aI int32
	var c3, hN, bL, hO, aJ, c4, c5, hP, hQ, hR, c6, E, hS, c7, hT, c8 int32
	var hU, hV, aa, c9, da, db, hW, hX, F, hY, hZ, h0, h1, h2, bM, dc int32
	var dd, de, df, bN, dg, dh, T, h3, bO, ab, h4, di, bP, dj, bQ, dk int32
	var h5, j, ac, k, dl, h6, bR, h7, aK, dm, dn, h8, h9, ia, do, G int32
	var ib, dp, ic, dq, id, ie, H, dr, ds, ig, ih, bS, bT, dt, du, dv int32
	var dw, ap, aL, dx, dy, f, dz, dA, dB, dC, dD, ii, ij, dE, dF, bl int32
	var dG, ik, dH, bU, dI, dJ, aM, il, im, in, io, dK, dL, ip, iq, ir int32
	var bm, dM, bV, dN, dO, dP, bW, aN, aO, dQ, dR, i, dS, dT, is, bX int32
	var B, ad, it, iu, dU, dV, dW, dX, dY, U, V, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aq, ar, d7, d8, d9, iv, bY, iw, aP, ea, eb, ix, iy int32
	var iz, ec, I, iA, iB, bZ, b0, ed, ee, ef, eg, eh, aQ, as, ei, ej int32
	var ek, el, em, en, eo, c, g, iC, iD, iE, iF, ep, eq, er, b1, es int32
	var et, eu, iG, b2, iH, aR, ev, ew, iI, iJ, iK, ex, J, iL, iM, b3 int32
	var b4, ey, ez, eA, eB, eC, aS, at, eD, l, eE, eF, eG, eH, b5, eI int32
	var iN, b6, iO, aT, eJ, eK, iP, iQ, iR, eL, K, iS, eM, iT, eN, iU int32
	var iV, L, eO, eP, iW, iX, b7, b8, eQ, eR, eS, eT, eU, aU, au, eV int32
	var W, eW, eX, eY, eZ, iY, e0, iZ, e1, i0, i1, ae, e2, e3, e, e4 int32
	var e5, e6, i2, b9, i3, aV, e7, e8, i4, i5, i6, e9, N, i7, fa, i8 int32
	var fb, i9, ja, af, fc, fd, fe, ff, fg, jb, fh, jc, fi, jd, je, n int32
	var ca, jf, aW, jg, jh, cb, ji, jj, jk, fj, O, jl, jm, jn, jo, jp int32
	var cc, fk, fl, jq, aX, fm, fn, jr, fo, js, fp, jt, ju, ag, bn, fq int32
	var fr, fs, ft, ah, fu, jv, cd, jw, aY, fv, fw, jx, jy, jz, fx, P int32
	var jA, jB, aZ, a0, fy, fz, ce, cf, fA, fB, ai, X, bo, bp, fC, o int32
	var fD, fE, fF, fG, fH, jC, jD, bq, fI, fJ, fK, fL, jE, fM, jF, fN int32
	var jG, jH, cg, ch, ci, fO, aj, ak, fP, fQ, fR, cj, br, bs, fS, fT int32
	var fU, fV, fW, jI, fX, fY, jJ, jK, jL, Y, fZ, f0, f1, f2, f3, f4 int32
	var jM, h, jN, al, jO, s, jP, jQ, jR, a1, ck, cl, f5, f6, cm, cn int32
	var f7, co, jS, cp, f8, jT, f9, cq, ga, cr, cs, gb, gc, ct, gd, jU int32
	var p, bt, jV, jW, ge, cu, gf, C, gg, gh, jX, gi, q, gj, t, gk int32
	var gl, gm, gn, a2, gp, gq, gr, gs, Q, R, S, gt, gu, a3, gv, gw int32
	var gx, gy, gz, gA, gB, bu, gC, gD, gE, gF, gG, gH, cv, cw, cx, cy int32
	var gI, bv, gJ, gK, gL, gM, gN, gO, bw, bx, by, bz, gP, gQ, a4, a5 int32
	var a6, am, a7, cz, cA, cB, cC, cD, gR, gS, cE, cF, cG, cH, cI, bA int32
	var a8, a9, ba, bb, bc, bd, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, bB, u, v, w, x, y, z, A int32
	var hb, av, aw, ax, ay, az, aA, aB, hc, hd, he, hf, hg, hh, hi, hj int32
	var hk, hl, hm, hn, ho, r, D, bC, hp, hq, bD, hr, hs, be, bf int32
	var jY int64
	_, _, _, _, _, _ = hC, hH, hK, io, ir, jL
	ht = m.G0
	b = ht - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cJ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hu
	jY = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jY
	if l3 == 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto s
	}
	if bE == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 20613
	hH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a9
	}
	cU = an + 6388
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	if l2 < 1 {
		goto bb
	}
	cV = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	if l2 < 1 {
		goto bd
	}
	cW = an + 27185
be:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cW
	hI = m.G10
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, an+122245, b)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj == 0 {
		goto t
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cX {
		goto t
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cY
	if cY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	cZ = m.G1
	Fn4561(m, cZ+20577, 92, cZ+2802)
	a = m.M
	be = b
	bf = 0
j:
	m.G0 = be + 128
	return bf
d:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if bC == 0 {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hp {
		goto u
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hq
	if hq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+124))
	if bD == 0 {
		be = r
		bf = D
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hr {
		be = r
		bf = D
		goto j
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hs
	if hs != 0 {
		be = r
		bf = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	be = r
	bf = D
	goto j
X:
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	r = hn
	D = ho
	goto d
v:
	if aA == 0 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hc {
		goto w
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hd
	if hd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if aB == 0 {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < he {
		goto x
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hf
	if hf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if ay == 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hg {
		goto y
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hh
	if hh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	if aw == 0 {
		goto z
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hi {
		goto z
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hj
	if hj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
z:
	if av == 0 {
		r = ax
		D = az
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hk {
		r = ax
		D = az
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hl
	if hl != 0 {
		r = ax
		D = az
		goto d
	}
	hm = av
	hn = ax
	ho = az
	goto X
a:
	hb = m.G1
	Fn4561(m, hb+20577, z, hb+2802)
	a = m.M
	av = u
	aw = v
	ax = w
	ay = x
	az = 0
	aA = y
	aB = A
	goto v
Y:
	bB = 0
	u = g9
	v = bB
	w = b
	x = bB
	y = bB
	z = ha
	A = bB
	goto a
Z:
	g9 = g8
	ha = 103
	goto Y
e:
	if aD != 0 {
		goto aa
	}
	c3 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[100])))
	bL = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[101])))
	hO = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bL, hO)
	a = m.M
	if aJ == 0 {
		goto bf
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c4 {
		E = aJ
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c4 + 1
	E = aJ
ab:
	hS = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[102])))
	hT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if c8 == 0 {
		goto bg
	}
	hU = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, E, c7)
	a = m.M
	aa = hU
bh:
	if aa != 0 {
		goto bi
	}
	c9 = 0
	bw = c9
	bx = c9
	by = E
	bz = 103
bj:
	gP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gP {
		a4 = bw
		a5 = bx
		a6 = bz
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gQ
	if gQ != 0 {
		a4 = bw
		a5 = bx
		a6 = bz
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a4 = bw
	a5 = bx
	a6 = bz
A:
	am = 0
	if a4 == am {
		cE = a5
		cF = am
		cG = am
		cH = a6
		cI = am
		goto bk
	}
	a7 = a4
	cz = am
	cA = a5
	cB = am
	cC = am
	cD = a6
ac:
	gR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gR {
		goto ad
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gS
	if gS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ad:
	cE = cA
	cF = cC
	cG = cB
	cH = cD
	cI = cz
bk:
	bA = 0
	if cE == bA {
		u = bA
		v = bA
		w = b
		x = cF
		y = cG
		z = cH
		A = cI
		goto a
	}
	a8 = bA
	a9 = cE
	ba = cF
	bb = cG
	bc = cH
	bd = cI
ae:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gU {
		u = gT
		v = a8
		w = b
		x = ba
		y = bb
		z = bc
		A = bd
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gV
	if gV != 0 {
		u = gT
		v = a8
		w = b
		x = ba
		y = bb
		z = bc
		A = bd
		goto a
	}
	gW = a8
	gX = a9
	gY = ba
	gZ = bb
	g0 = bc
	g1 = bd
bl:
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	g2 = 0
	g3 = gW
	g4 = gY
	g5 = gZ
	g6 = g0
	g7 = g1
bm:
	u = g2
	v = g3
	w = b
	x = g4
	y = g5
	z = g6
	A = g7
	goto a
B:
	c0 = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = b + 108
	bK = base.B2i32(Z == c0)
	if Z == c0 {
		aD = bK
		ao = bk
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		goto e
	}
	hL = m.G21
	if Z == hL {
		aD = bK
		ao = bk
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		goto e
	}
	hM = m.G5
	if Z == hM {
		aD = bK
		ao = bk
		aE = d
		aF = d
		aG = d
		aH = d
		aI = d
		goto e
	}
	c1 = 0
	c2 = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if c2 < c1 {
		g8 = c1
		goto Z
	}
	aD = c2
	ao = bk
	aE = d
	aF = d
	aG = d
	aH = d
	aI = d
	goto e
U:
	switch l2 + -1 {
	case 0:
		bI = 0
		goto af
	case 1:
		goto bn
	default:
		goto a8
	}
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bh == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto i
V:
	hv = m.G1
	hw = Fn4602(m, l3, l1+l2<<2, b+104, b+120, l2, bE, hv+20613)
	a = m.M
	if hw < 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cM != 0 {
		bH = cM
		goto bo
	}
	hx = m.G21
	cN = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cN {
		goto bp
	}
	hy = m.G21
	*(*int32)(unsafe.Add(a, uint32(hy))) = cN + 1
bp:
	cO = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	bH = cO
bo:
	if l2 != 0 {
		Z = bH
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hz != 0 {
		Z = bH
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg + 20613
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg + 122704
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, bg+122245, b+80)
	a = m.M
	goto s
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cL + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	goto V
a7:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cK + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	goto W
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cS + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if bI != 0 {
		Z = bI
		goto B
	}
	hD = m.G21
	cT = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cT {
		goto bt
	}
	hE = m.G21
	*(*int32)(unsafe.Add(a, uint32(hE))) = cT + 1
bt:
	hF = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = b + 108
	aD = 0
	ao = hG
	aE = aC
	aF = aC
	aG = aC
	aH = aC
	aI = aC
	goto e
bn:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cR + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	bI = bi
	goto af
a9:
	cU = an + 6849
	goto ba
bb:
	cV = 1
	goto bc
bd:
	cW = an + 122704
	goto be
ag:
	g8 = 0
	goto Z
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if f4 != 0 {
		goto bv
	}
	h = 0
bw:
	jN = m.G51
	al = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = m.G10
	if h == al {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(jO)))
	if h == s {
		goto k
	}
	jP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto ah
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if jR&64 == 0 {
		goto ah
	}
	if al == 0 {
		goto bx
	}
	a1 = 1
	if h == al {
		p = a1
		goto b
	}
	if h == s {
		p = a1
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ck != 0 {
		goto by
	}
	cl = h
bz:
	if cl == 0 {
		goto bA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if f5 != al {
		cl = f5
		goto bz
	}
	p = a1
b:
	bt = p
C:
	ge = bt
bB:
	if ge != 0 {
		goto k
	}
	cu = 0
	cv = cu
	cw = cu
	cx = cu
	cy = 109
bC:
	gI = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = ac
	if bv == 0 {
		goto D
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gJ {
		goto D
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gK
	if gK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
D:
	if k == 0 {
		goto E
	}
	gL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gL {
		goto E
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gM
	if gM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	gN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gN {
		goto F
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gO
	if gO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if cx == 0 {
		a4 = cv
		a5 = cw
		a6 = cy
		goto A
	}
	bw = cv
	bx = cw
	by = cx
	bz = cy
	goto bj
ai:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	goto c
l:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f1 {
		goto c
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f2
	if f2 != 0 {
		goto c
	}
	f3 = f
	goto ai
f:
	if Y == 0 {
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fZ {
		goto c
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f0
	if f0 != 0 {
		goto c
	}
	f3 = Y
	goto ai
aj:
	fV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	jI = Fn4623(m)
	a = m.M
	if jI != 0 {
		Y = B
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fU
	fX = m.G1
	if B != 0 {
		goto bD
	}
	fY = 27185
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX + fY
	jJ = m.G17
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, fX+52540, b+64)
	a = m.M
	Y = B
	goto f
al:
	g9 = fT
	ha = 114
	goto Y
am:
	fT = 0
	goto al
g:
	iC = m.G22
	if c == iC {
		goto an
	}
	iD = m.G21
	if c == iD {
		goto an
	}
	iE = m.G5
	if c != iE {
		goto bF
	}
an:
	iF = m.G22
	er = base.B2i32(c == iF)
bG:
	if er != 0 {
		goto bH
	}
	b1 = 0
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == b1 {
		goto bI
	}
	et = 0
	av = b1
	aw = et
	ax = b
	ay = et
	az = es
	aA = c
	aB = g
	goto v
bJ:
	d9 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[100])))
	bY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[103])))
	iw = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bY, iw)
	a = m.M
	if aP == 0 {
		goto bK
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		I = aP
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea + 1
	I = aP
ao:
	iA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iB = m.G27
	if iA == iB {
		goto bL
	}
	eh = -2147483647
	aQ = I
	as = 0
	ei = aF
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	ej = Fn4564(m, aQ, ei, eh)
	a = m.M
	if as == 0 {
		goto G
	}
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ek {
		goto G
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = el
	if el != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto ap
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	eo = 0
	if ej == eo {
		fT = eo
		goto al
	}
	c = ej
	g = 0
	goto g
aa:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bO = h3
bN:
	ab = *(*int32)(unsafe.Add(a, uint32(bO)))
	if ab == 0 {
		goto bO
	}
	h4 = m.G5
	if ab != h4 {
		goto bP
	}
bO:
	di = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if di != 0 {
		bO = di
		goto bN
	}
	bP = 0
	j = bP
	ac = bP
	k = bP
bQ:
	dl = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[100])))
	bR = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[104])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bR, h7)
	a = m.M
	if aK == 0 {
		goto bR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		G = aK
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
	G = aK
aq:
	ib = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[105])))
	ic = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dq == 0 {
		goto bS
	}
	id = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, G, dp)
	a = m.M
	H = id
bT:
	if H != 0 {
		goto bU
	}
	aq = G
	ar = 0
H:
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d7 {
		Y = ar
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d8
	if d8 != 0 {
		Y = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = ar
	goto f
bf:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bV
	}
	hP = m.G13
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, c5, hQ)
	a = m.M
	if hR == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	c6 = Fn4563(m, bL)
	a = m.M
	if c6 == 0 {
		goto ag
	}
	E = c6
	goto ab
bg:
	hV = m.Env.PyObject_GetAttr(m, E, c7)
	a = m.M
	aa = hV
	goto bh
bi:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto ar
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[106])))
	F = m.Env.PyObject_RichCompare(m, aa, hX, int32(5))
	a = m.M
	if F != 0 {
		goto bW
	}
	df = 0
bX:
	bN = 0
	a7 = aa
	cz = bN
	cA = df
	cB = bN
	cC = bN
	cD = 103
	goto ac
bY:
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	if bM == 0 {
		goto bJ
	}
	goto aa
bW:
	hY = m.G22
	if F == hY {
		goto at
	}
	hZ = m.G21
	if F == hZ {
		goto at
	}
	h0 = m.G5
	if F != h0 {
		goto bZ
	}
at:
	h1 = m.G22
	bM = base.B2i32(F == h1)
b0:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto au
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	if dd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	de = 0
	if de <= bM {
		goto bY
	}
	df = de
	goto bX
bZ:
	h2 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bM = h2
	goto b0
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj + 1
b1:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dk {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dk + 1
b2:
	h5 = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	j = h5
	ac = ab
	k = bQ
	goto bQ
bR:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto b3
	}
	h8 = m.G13
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, dn, h9)
	a = m.M
	if ia == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	do = Fn4563(m, bR)
	a = m.M
	if do == 0 {
		goto c
	}
	G = do
	goto aq
bS:
	ie = m.Env.PyObject_GetAttr(m, G, dp)
	a = m.M
	H = ie
	goto bT
bU:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	ig = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ih = m.G27
	if ig == ih {
		goto b4
	}
	ap = 0
	aL = H
	dx = -2147483647
	dy = aE
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	f = Fn4564(m, aL, dy, dx)
	a = m.M
	if ap == 0 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aw:
	if f == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ii = m.G29
	if dD == ii {
		goto b6
	}
	ij = m.G28
	if dD != ij {
		goto b7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dE != 2 {
		aM = dE
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dG {
		dH = dF
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dG + 1
	ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dH = ik
b8:
	bU = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dI <= 1073741823 {
		dO = dI
		dP = bl
		bW = bU
		goto ay
	}
	aN = bl
	aO = bU
az:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		U = aN
		V = aO
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR == 0 {
		dW = f
		dX = aN
		dY = aO
		goto aA
	}
	U = aN
	V = aO
m:
	if k == 0 {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	if j == 0 {
		c = U
		g = V
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		c = U
		g = V
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d4
	if d4 != 0 {
		c = U
		g = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = U
	g = V
	goto g
b4:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dt {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dt + 1
b9:
	du = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < du {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = du + 1
ca:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto aB
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	ap = bT
	aL = bS
	dx = 2
	dy = b + 104
	goto b5
cb:
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d5 {
		aq = i
		ar = B
		goto H
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d6
	if d6 != 0 {
		aq = i
		ar = B
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aq = i
	ar = B
	goto H
aA:
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	U = dX
	V = dY
	goto m
b7:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto aC
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	is = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(is)+112))
	B = m.T0[bX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if B != 0 {
		goto cc
	}
	fU = 0
	goto aj
ay:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dO + 1
	aN = dP
	aO = bW
	goto az
cd:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dM + 1
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dN {
		aN = bm
		aO = bV
		goto az
	}
	dO = dN
	dP = bm
	bW = bV
	goto ay
ax:
	if aM < 3 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	il = m.G1
	im = m.G17
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, il+122329, b+32)
	a = m.M
	goto l
b6:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dJ == 2 {
		goto cd
	}
	aM = dJ
	goto ax
cf:
	if aM < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	dK = m.G1
	if aM != 0 {
		goto cg
	}
	dL = 27185
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK + dL
	ip = m.G17
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, dK+52540, b+48)
	a = m.M
	goto l
cg:
	dL = 122704
	goto ch
cc:
	ad = m.T0[bX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad == 0 {
		fU = 1
		goto aj
	}
	it = m.T0[bX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	iu = Fn4616(m, it)
	a = m.M
	if iu < 0 {
		goto cb
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dU {
		U = B
		V = ad
		goto m
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dV
	if dV != 0 {
		U = B
		V = ad
		goto m
	}
	dW = i
	dX = B
	dY = ad
	goto aA
bK:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto ci
	}
	ix = m.G13
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, eb, iy)
	a = m.M
	if iz == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ec = Fn4563(m, bY)
	a = m.M
	if ec == 0 {
		goto am
	}
	I = ec
	goto ao
bL:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ed {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ed + 1
cj:
	ee = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ee {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ee + 1
ck:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eh = 2
	aQ = bZ
	as = b0
	ei = b + 104
	goto bM
n:
	fS = 0
	u = br
	v = fS
	w = b
	x = fS
	y = c
	z = bs
	A = g
	goto a
bF:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ep <= eq {
		er = eq
		goto bG
	}
	br = ep
	bs = 116
	goto n
bH:
	eu = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[100])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[107])))
	iH = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b2, iH)
	a = m.M
	if aR == 0 {
		goto cl
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		J = aR
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
	J = aR
aE:
	iL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iM = m.G27
	if iL == iM {
		goto cm
	}
	eC = -2147483647
	aS = J
	at = 0
	eD = aG
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	l = Fn4564(m, aS, eD, eC)
	a = m.M
	if at == 0 {
		goto L
	}
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto L
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
L:
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto aF
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	b5 = 0
	if l != 0 {
		goto co
	}
	br = b5
	bs = 119
	goto n
bI:
	br = b1
	bs = 117
	goto n
aG:
	br = 0
	bs = 119
	goto n
cl:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cp
	}
	iI = m.G13
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, ew, iJ)
	a = m.M
	if iK == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	ex = Fn4563(m, b2)
	a = m.M
	if ex == 0 {
		goto aG
	}
	J = ex
	goto aE
cm:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ey {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ey + 1
cq:
	ez = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ez {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ez + 1
cr:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	eC = 2
	aS = b3
	at = b4
	eD = b + 104
	goto cn
co:
	eI = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[100])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[108])))
	iO = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iN, b6, iO)
	a = m.M
	if aT == 0 {
		goto cs
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eJ {
		K = aT
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eJ + 1
	K = aT
aI:
	iS = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[109])))
	iT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eN == 0 {
		goto ct
	}
	iU = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, K, eM)
	a = m.M
	L = iU
cu:
	if L != 0 {
		goto cv
	}
	a7 = K
	cz = g
	cA = 0
	cB = c
	cC = l
	cD = 121
	goto ac
M:
	u = cj
	v = 0
	w = b
	x = l
	y = c
	z = 121
	A = g
	goto a
cs:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto cw
	}
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, eK, iQ)
	a = m.M
	if iR == 0 {
		cj = b5
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eL = Fn4563(m, b6)
	a = m.M
	if eL == 0 {
		cj = b5
		goto M
	}
	K = eL
	goto aI
ct:
	iV = m.Env.PyObject_GetAttr(m, K, eM)
	a = m.M
	L = iV
	goto cu
cv:
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto aJ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eP
	if eP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iX = m.G27
	if iW == iX {
		goto cx
	}
	eU = -2147483647
	aU = L
	au = 0
	eV = aH
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	W = Fn4564(m, aU, eV, eU)
	a = m.M
	if au == 0 {
		goto N
	}
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto N
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
N:
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto aK
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aK:
	if W != 0 {
		goto cz
	}
	cj = 0
	goto M
cx:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eQ + 1
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eR + 1
cB:
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eS {
		goto aL
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eT
	if eT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	eU = 2
	aU = b7
	au = b8
	eV = b + 104
	goto cy
cz:
	iY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[110])))
	iZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if e1 == 0 {
		goto cC
	}
	i0 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, W, e0)
	a = m.M
	ae = i0
cD:
	if ae != 0 {
		goto cE
	}
	a8 = 0
	a9 = W
	ba = l
	bb = c
	bc = 121
	bd = g
	goto ae
cC:
	i1 = m.Env.PyObject_GetAttr(m, W, e0)
	a = m.M
	ae = i1
	goto cD
cE:
	e2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e2 {
		goto aM
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e3
	if e3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aM:
	e = Fn4617(m, ae)
	a = m.M
	if e != 0 {
		goto cF
	}
	aj = ae
	ak = 121
o:
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		g2 = fP
		g3 = e
		g4 = l
		g5 = c
		g6 = ak
		g7 = g
		goto bm
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		u = fP
		v = e
		w = b
		x = l
		y = c
		z = ak
		A = g
		goto a
	}
	gW = e
	gX = aj
	gY = l
	gZ = c
	g0 = ak
	g1 = g
	goto bl
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		goto aN
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	e6 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[100])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[108])))
	i3 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, i2, b9, i3)
	a = m.M
	if aV == 0 {
		goto cG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e7 {
		N = aV
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7 + 1
	N = aV
aO:
	i7 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[111])))
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fb == 0 {
		goto cH
	}
	i9 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, N, fa)
	a = m.M
	af = i9
cI:
	if af != 0 {
		goto cJ
	}
	a8 = e
	a9 = N
	ba = l
	bb = c
	bc = 122
	bd = g
	goto ae
aP:
	u = fO
	v = e
	w = b
	x = l
	y = c
	z = 122
	A = g
	goto a
aQ:
	fO = 0
	goto aP
cG:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto cK
	}
	i4 = m.G13
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, e8, i5)
	a = m.M
	if i6 == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e9 = Fn4563(m, b9)
	a = m.M
	if e9 == 0 {
		goto aQ
	}
	N = e9
	goto aO
cH:
	ja = m.Env.PyObject_GetAttr(m, N, fa)
	a = m.M
	af = ja
	goto cI
cJ:
	fc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fc {
		goto aR
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fd
	if fd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	fe = m.Env.PyObject_IsInstance(m, e, af)
	a = m.M
	if fe == -1 {
		aj = af
		ak = 122
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	if fe != 0 {
		goto cL
	}
	ah = e
p:
	fu = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[100])))
	cd = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[112])))
	jw = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cd, jw)
	a = m.M
	if aY == 0 {
		goto cM
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		P = aY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv + 1
	P = aY
aT:
	jA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jB = m.G27
	if jA == jB {
		goto cN
	}
	ai = P
	X = 0
	bo = -2147483648
	bp = aI
O:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	o = Fn4564(m, ai, bp, bo)
	a = m.M
	if X == fC {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fE
	if fE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	fF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fF {
		goto aU
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fG
	if fG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	if o == 0 {
		goto Q
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fH {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fH + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bq = m.Env.PyObject_VectorcallMethod(m, jD, b+104, int32(-2147483646), int32(0))
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aV
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aV:
	if bq != 0 {
		goto cP
	}
	ch = o
	ci = 127
aW:
	u = ch
	v = ah
	w = b
	x = l
	y = c
	z = ci
	A = g
	goto a
cL:
	jb = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[114])))
	jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if fi == 0 {
		goto cQ
	}
	jd = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, e, fh)
	a = m.M
	n = jd
cR:
	ca = 0
	if n == ca {
		fO = ca
		goto aP
	}
	jf = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[115])))
	jg = m.G5
	if aW != jg {
		goto cS
	}
	jh = m.G5
	if n != jh {
		goto q
	}
	aX = 1
r:
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto aX
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	if aX != 0 {
		goto cT
	}
	ah = e
	goto p
cQ:
	je = m.Env.PyObject_GetAttr(m, e, fh)
	a = m.M
	n = je
	goto cR
cU:
	jq = m.Env.PyUnicode_Equal(m, n, aW)
	a = m.M
	aX = base.B2i32(jq != 0)
	goto r
q:
	fj = 122
	O = m.Env.PyObject_RichCompare(m, n, aW, int32(2))
	a = m.M
	if O == 0 {
		aj = n
		ak = fj
		goto o
	}
	jl = m.G22
	if O == jl {
		goto aY
	}
	jm = m.G21
	if O == jm {
		goto aY
	}
	jn = m.G5
	if O != jn {
		goto cV
	}
aY:
	jo = m.G22
	cc = base.B2i32(O == jo)
cW:
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aZ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	if cc < 0 {
		aj = n
		ak = fj
		goto o
	}
	aX = cc
	goto r
cS:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ji = m.G25
	if cb == ji {
		goto q
	}
	jj = m.G24
	if cb != jj {
		goto cX
	}
	if n != aW {
		goto q
	}
	aX = 1
	goto r
cX:
	jk = m.G26
	if cb != jk {
		goto q
	}
	if n != aW {
		goto cU
	}
	aX = 1
	goto r
cV:
	jp = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cc = jp
	goto cW
cT:
	jr = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[110])))
	js = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fp == 0 {
		goto cY
	}
	jt = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, fo)
	a = m.M
	ag = jt
cZ:
	if ag != 0 {
		goto c0
	}
	u = ca
	v = e
	w = b
	x = l
	y = c
	z = 124
	A = g
	goto a
cY:
	ju = m.Env.PyObject_GetAttr(m, e, fo)
	a = m.M
	ag = ju
	goto cZ
c0:
	bn = Fn4617(m, ag)
	a = m.M
	if bn == 0 {
		aj = ag
		ak = 124
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fq {
		goto a0
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	if fr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		ah = bn
		goto p
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	if ft != 0 {
		ah = bn
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ah = bn
	goto p
Q:
	ch = 0
	ci = 126
	goto aW
cM:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto c1
	}
	jx = m.G13
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fw, jy)
	a = m.M
	if jz == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fx = Fn4563(m, cd)
	a = m.M
	if fx == 0 {
		goto Q
	}
	P = fx
	goto aT
cN:
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fy {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy + 1
c2:
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fz + 1
c3:
	ce = 1
	cf = b + 104
	fA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fA {
		ai = aZ
		X = a0
		bo = ce
		bp = cf
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fB
	if fB != 0 {
		ai = aZ
		X = a0
		bo = ce
		bp = cf
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ai = aZ
	X = a0
	bo = ce
	bp = cf
	goto O
cP:
	fK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fK {
		goto a1
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL
	if fL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a1:
	jE = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[116])))
	jF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fN == 0 {
		goto c4
	}
	jG = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, o, fM)
	a = m.M
	cg = jG
c5:
	if cg == 0 {
		goto c6
	}
	av = o
	aw = ah
	ax = b
	ay = l
	az = cg
	aA = c
	aB = g
	goto v
c4:
	jH = m.Env.PyObject_GetAttr(m, o, fM)
	a = m.M
	cg = jH
	goto c5
c6:
	ch = o
	ci = 128
	goto aW
bD:
	fY = 122704
	goto bE
bv:
	jM = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	h = jM
	goto bw
k:
	gf = m.G1
	Fn4561(m, gf+20577, 109, gf+2802)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(T)+88))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = gg
	if C != 0 {
		goto c7
	}
	gh = *(*int32)(unsafe.Add(a, uint32(T)+92))
	jX = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	Q = gg
	R = gi
	S = jX
h:
	if S == 0 {
		goto R
	}
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		goto R
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 != 0 {
		goto c8
	}
	cv = Q
	cw = R
	cx = C
	cy = 111
	goto bC
ah:
	jV = m.Env.PyErr_GivenExceptionMatches(m, h, al)
	a = m.M
	if jV != 0 {
		goto k
	}
	jW = m.Env.PyErr_GivenExceptionMatches(m, h, s)
	a = m.M
	ge = jW
	goto bB
bx:
	f9 = 1
	if h == s {
		p = f9
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cq == 0 {
		goto c9
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if 1 <= ga {
		goto da
	}
	bt = 0
	goto C
bA:
	jS = m.G15
	if al == jS {
		p = a1
		goto b
	}
	cp = h
db:
	if cp == 0 {
		goto dc
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if f8 != s {
		cp = f8
		goto db
	}
	p = a1
	goto b
by:
	f6 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if !(1 <= f6) {
		bt = 0
		goto C
	}
	cm = ck + 16
	cn = f6 + -1
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = base.B2i32(f7 == al) | base.B2i32(f7 == s)
	if co != 0 {
		p = co
		goto b
	}
	if cn != 0 {
		cm = cm + 4
		cn = cn + -1
		goto dd
	}
	p = co
	goto b
dc:
	jT = m.G15
	bt = base.B2i32(s == jT)
	goto C
c9:
	ct = h
de:
	if ct == 0 {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if gd != s {
		ct = gd
		goto de
	}
	p = f9
	goto b
da:
	cr = cq + 16
	cs = ga + -1
dg:
	gb = *(*int32)(unsafe.Add(a, uint32(cr)))
	gc = base.B2i32(gb == s)
	if gb == s {
		p = gc
		goto b
	}
	if cs != 0 {
		cr = cr + 4
		cs = cs + -1
		goto dg
	}
	p = gc
	goto b
df:
	jU = m.G15
	p = base.B2i32(s == jU)
	goto b
c7:
	q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gj + 1
dh:
	t = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	if t == 0 {
		goto a2
	}
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gk + 1
a2:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gl + 1
di:
	gm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gm + 1
dj:
	gn = *(*int32)(unsafe.Add(a, uint32(T)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = C
	gp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gp {
		goto a3
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gq
	if gq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	if t == 0 {
		Q = q
		R = 0
		S = a2
		goto h
	}
dk:
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		Q = q
		R = t
		S = a2
		goto h
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		Q = q
		R = t
		S = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	Q = q
	R = t
	S = a2
	goto h
a3:
	if t != 0 {
		goto dk
	}
	Q = q
	R = 0
	S = a2
	goto h
c8:
	gv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	gx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gx {
		goto a5
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gy
	if gy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto a6
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ac
	if bu == 0 {
		goto S
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gC {
		goto S
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gD
	if gD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	gE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gE {
		goto T
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gF
	if gF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if j == 0 {
		r = b
		D = a3
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		r = b
		D = a3
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		r = b
		D = a3
		goto d
	}
	hm = j
	hn = b
	ho = a3
	goto X
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6488(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, e, eR, bt, eS, eT, eU, bu, bv, aC, aQ, bw, bx, by, bz, bA int32
	var bB, aR, eV, eW, eX, eY, aS, bC, aT, bD, eZ, bE, aU, e0, bF, e1 int32
	var bG, bH, bI, bJ, bK, bL, bM, aV, o, ag, bN, bO, aW, e2, e3, O int32
	var aD, G, e4, e5, bP, bQ, e6, bR, bS, aX, ah, e7, e8, aY, aE, aZ int32
	var a0, aF, aG, a1, aH, a2, a3, e9, fa, bT, bU, aI, fb, aJ, bV, bW int32
	var fc, bX, bY, fd, H, bZ, fe, b0, ff, b1, fg, b2, fh, b3, fi, b4 int32
	var fj, b5, b6, b7, a4, a5, a6, fk, fl, fm, b8, fn, b9, fo, ca, fp int32
	var fq, cb, ai, cc, cd, ce, cf, fr, fs, cg, ft, fu, fv, fw, a7, fx int32
	var fy, fz, fA, a8, fB, fC, ch, fD, fE, fF, fG, fH, fI, fJ, P, fK int32
	var fL, aK, Q, ci, cj, fM, fN, fO, ck, cl, cm, fP, a9, fQ, I, cn int32
	var fR, co, R, fS, fT, fU, cp, cq, cr, cs, aj, fV, fW, fX, ba, fY int32
	var i, ak, ct, cu, cv, cw, y, cx, S, fZ, f0, f1, cy, cz, T, f2 int32
	var f3, f4, cA, cB, U, f5, f6, f7, cC, cD, V, f8, f9, ga, cE, cF int32
	var W, gb, gc, gd, cG, cH, cI, cJ, bb, ge, gf, bc, gg, z, cK, cL int32
	var aL, cM, X, gh, gi, gj, cN, cO, Y, gk, gl, gm, cP, cQ, cR, cS int32
	var bd, gn, gp, cT, gq, J, cU, gr, cV, Z, gs, gt, gu, cW, cX, cY int32
	var cZ, be, gv, gw, c0, gx, K, c1, gy, c2, aa, gz, gA, gB, c3, c4 int32
	var c5, c6, bf, gC, gD, c7, gE, L, c8, gF, c9, ab, gG, gH, gI, da int32
	var db, dc, dd, gJ, gK, A, gL, gM, gN, gO, de, df, dg, dh, di, dj int32
	var gP, bg, gQ, N, dk, gR, dl, ac, gS, gT, gU, dm, dn, do, dp, v int32
	var dq, bh, dr, gV, gW, gX, ds, gY, gZ, g0, al, g1, g2, g3, g4, C int32
	var g5, am, dt, du, g6, g7, g8, dv, dw, p, dx, aM, dy, g9, ha, hb int32
	var dz, dA, hc, hd, he, bi, dB, hf, hg, hh, an, hi, hj, hk, hl, B int32
	var hm, hn, bj, dC, ao, dD, dE, ho, hp, hq, dF, dG, q, dH, aN, dI int32
	var hr, hs, ht, dJ, dK, hu, hv, hw, dL, hx, hy, hz, ap, hA, hB, hC int32
	var hD, D, hE, aq, dM, dN, hF, hG, hH, dO, dP, dQ, hI, hJ, ar, hK int32
	var hL, ad, dR, dS, dT, dU, hM, hN, hO, dV, dW, l, dX, ae, dY, hP int32
	var hQ, hR, dZ, d0, hS, hT, hU, d1, hV, hW, hX, as, hY, hZ, h0, h1 int32
	var r, h2, h3, h4, d2, d3, h5, h6, d4, h7, h8, at, d5, h9, ia, ib int32
	var d6, d7, n, aO, d8, ic, id, ie, d9, ig, ih, ii, ea, ij, ik, il int32
	var au, im, in, io, ip, s, iq, ir, is, eb, ec, bk, it, iu, ed, iv int32
	var iw, av, ee, ef, ix, iy, iz, eg, eh, w, ei, bl, ej, iA, iB, iC int32
	var ek, iD, iE, iF, aw, iG, iH, iI, iJ, E, iK, ax, el, iL, iM, iN int32
	var em, en, x, bm, eo, iO, iP, iQ, ep, iR, iS, iT, ay, iU, iV, iW int32
	var iX, F, iY, az, eq, er, iZ, i0, i1, es, et, af, eu, ev, i2, i3 int32
	var i4, ew, ex, d, f, g, ey, ez, aA, aB, j, k, h, eA, eB, t int32
	var u, eC, eD, eE, bn, bo, eF, eG, i5, i6, i7, bp, bq, eH, eI, eJ int32
	var eK, b, c, i8, eL, i9, ja, br, eM, aP, jb, eN, eO, jc, jd, je int32
	var jf, jg, jh, eP, bs int32
	var ji int64
	_, _, _, _, _, _, _, _ = eZ, g5, hm, hE, h2, iq, iK, iY
	eQ = m.G0
	e = eQ - 256
	m.G0 = e
	eR = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[117])))
	if bt == 0 {
		goto ad
	}
	if bt != l0 {
		goto ae
	}
	bs = 0
q:
	m.G0 = e + 256
	return bs
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bu {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu + 1
af:
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[117]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118]))) = aC
	aQ = 0
	if aC != 0 {
		goto ag
	}
	b = aQ
	c = 1
a:
	i8 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[117])))
	if eL == 0 {
		goto ah
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[118])))
	if b^1|base.B2i32(ja == 0) != 0 {
		aP = eL
		goto ai
	}
	br = m.G1
	Fn6502(m, br+21914, c, br+1981)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	if eM == 0 {
		goto f
	}
	aP = eM
ai:
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[117]))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto f
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
f:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[117])))
	if jh != 0 {
		goto aj
	}
	eP = -1
ak:
	bs = eP
	goto q
ae:
	eS = m.G1
	eT = m.G6
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+118034)
	a = m.M
	bs = -1
	goto q
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
al:
	bx = m.G1
	by = m.Env.PyImport_AddModuleRef(m, bx+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119]))) = by
	if by == 0 {
		b = aQ
		c = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[120]))) = bA
	if bA == 0 {
		b = aQ
		c = 1
		goto a
	}
	bB = 0
	aR = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[119])))
	eX = m.Env.PyObject_SetAttrString(m, eV, aR+93996, eW)
	a = m.M
	if !(bB <= eX) {
		b = bB
		c = 1
		goto a
	}
	eY = m.G7
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	if aS&-65536 == 51314688 {
		goto am
	}
	bC = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aS)>>(uint(bC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT + 21919
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT + 53884
	bD = e + 48
	eZ = m.Env.PyOS_snprintf(m, bD, int32(200), aT+71310, e+bC)
	a = m.M
	bE = 1
	aU = 0
	e0 = m.Env.PyErr_WarnEx(m, aU, bD, bE)
	a = m.M
	if e0 < aU {
		b = aU
		c = bE
		goto a
	}
am:
	bF = 0
	e1 = m.G1
	bG = m.Env.PyTuple_New(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[121]))) = bG
	if bG == 0 {
		b = bF
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+122704, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+122704, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[123]))) = bM
	if bM == 0 {
		b = bK
		c = 1
		goto a
	}
	aV = 0
	o = m.Env.PyBytes_FromStringAndSize(m, aV, int32(1760))
	a = m.M
	if o == aV {
		b = aV
		c = 1
		goto a
	}
	ag = o + 16
	bN = 0
	bO = bN
	aW = bN
an:
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+427456+aW))))
	O = bO
	aD = e3 | 65280
	G = aW + 1
ao:
	if aD&1 == 0 {
		goto ap
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+427456+G))))
	*(*uint8)(unsafe.Add(a, uint32(ag+O))) = uint8(e5)
	bP = 1
	aF = O + bP
	aG = G + bP
aq:
	if 1760 <= uint32(aF) {
		goto ar
	}
	if aD&512 == 0 {
		bO = aF
		aW = aG
		goto an
	}
	O = aF
	aD = int32(uint32(aD) >> 1)
	G = aG
	goto ao
ar:
	if aG != 1258 {
		goto as
	}
	a1 = 0
	aH = a1
	a2 = a1
	a3 = a1
at:
	e9 = m.G1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+427088+aH))))
	bT = fa & 63
	bU = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ag+a2, bT, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	if aI == bU {
		aJ = aI
		goto r
	}
	if uint32(a3) < 27 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aJ = fb
r:
	if aJ != 0 {
		goto au
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	b = 0
	c = 1
	goto a
ap:
	bQ = G + 2
	e6 = m.G1
	bR = e6 + 427456 + G
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	aX = bS & 255
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bR+1))))
	if bS <= -1 {
		goto av
	}
	aY = bQ
	aE = ah
	aZ = aX
t:
	a0 = aE + 3
	if a0 == 0 {
		goto aw
	}
	base.MemoryCopy(m, ag+O, ag+(O-(aZ+aE))+-3, a0)
aw:
	aF = a0 + O
	aG = aY
	goto aq
av:
	if !(base.I32_extend8_s(ah) < 0) {
		aY = bQ
		aE = ah & 31
		aZ = ah<<2&384 + aX
		goto t
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+427456+G+2))))
	aY = G + 3
	aE = e8
	aZ = ah<<7&16256 + aX
	goto t
u:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = eJ
	c = eK
	goto a
as:
	i5 = m.G1
	i6 = m.G6
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetString(m, i7, i5+70322)
	a = m.M
	bp = 1
	bq = 0
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eH {
		b = bq
		c = bp
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	if eI != 0 {
		b = bq
		c = bp
		goto a
	}
	eJ = bq
	eK = bp
	goto u
ax:
	fd = m.G1
	H = ag + bX
	bZ = m.Env.PyBytes_FromStringAndSize(m, H, int32(108))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[124]))) = bZ
	if bZ == 0 {
		goto g
	}
	fe = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, H+108, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[125]))) = b0
	if b0 == 0 {
		goto g
	}
	ff = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, H+280, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[126]))) = b1
	if b1 == 0 {
		goto g
	}
	fg = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, H+343, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[127]))) = b2
	if b2 == 0 {
		goto g
	}
	fh = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, H+434, int32(160))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[128]))) = b3
	if b3 == 0 {
		goto g
	}
	fi = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, H+594, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[129]))) = b4
	if b4 == 0 {
		goto g
	}
	fj = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, H+666, int32(120))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[130]))) = b5
	if b5 == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	a4 = 128
ay:
	a5 = 1
	a6 = 0
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+957236+a4)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		b = a6
		c = a5
		goto a
	}
	b8 = a4 + 4
	if b8 != 516 {
		a4 = b8
		goto ay
	}
	fn = m.G1
	b9 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[131]))) = b9
	if b9 == 0 {
		b = a6
		c = a5
		goto a
	}
	fo = m.G1
	ca = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[132]))) = ca
	if ca == 0 {
		b = a6
		c = a5
		goto a
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto d
	}
	fq = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	cb = 1
	ai = m.Env.PyTuple_Pack(m, cb, e)
	a = m.M
	if ai == 0 {
		goto az
	}
	cc = m.G1
	cd = Fn6489(m, 0, cc+825040, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[133]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		cg = cd
		goto aA
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[133])))
	cg = fs
aA:
	if cg != 0 {
		goto w
	}
az:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto w
	}
	b = cb
	c = 1
	goto a
au:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc+957236+aH+128))) = aJ
	bX = a2 + bT
	bY = a3 + 1
	if bY != 90 {
		aH = aH + 4
		a2 = bX
		a3 = bY
		goto at
	}
	goto ax
g:
	bn = 1
	bo = 0
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		b = bo
		c = bn
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG == 0 {
		eJ = bo
		eK = bn
		goto u
	}
	b = bo
	c = bn
	goto a
d:
	eE = 1
	b = eE
	c = eE
	goto a
w:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto d
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[134])))
	if fw == 0 {
		goto aC
	}
	a7 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[117])))
	fy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[135])))
	fz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[136])))
	fA = m.Env.PyObject_SetAttr(m, fx, fy, fz)
	a = m.M
	if fA < 0 {
		goto d
	}
aC:
	a8 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a8 == 0 {
		goto d
	}
	fB = m.G1
	fC = m.Env.PyDict_GetItemString(m, a8, fB+21919)
	a = m.M
	if fC != 0 {
		goto aD
	}
	ch = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[117])))
	fE = m.Env.PyDict_SetItemString(m, a8, ch+21919, fD)
	a = m.M
	if fE < 0 {
		goto d
	}
aD:
	fF = Fn6490(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn6491(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	fH = Fn6492(m)
	a = m.M
	if fH < 0 {
		goto d
	}
	fI = Fn6493(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn6494(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	P = 1
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[137])))
	aK = 0
	Q = Fn6495(m, fL, aK, aK, aK, aK)
	a = m.M
	if Q == 0 {
		b = P
		c = 5
		goto a
	}
	ci = 0
	cj = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[118])))
	fN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[137])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, Q)
	a = m.M
	if ci <= fO {
		goto aE
	}
	d = Q
	f = 5
	g = ci
b:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if g == 0 {
		b = P
		c = f
		goto a
	}
	aA = f
	aB = g
h:
	j = aA
	k = 0
	h = aB
c:
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eB
	if eB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if k == 0 {
		b = P
		c = j
		goto a
	}
	t = j
	u = k
e:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		b = P
		c = t
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		b = P
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = P
	c = t
	goto a
aE:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fP
	a9 = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[139])))
	I = Fn6495(m, fQ, e+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 1
		c = 6
		goto a
	}
	cn = 6
	fR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[138])))
	R = Fn6496(m, I, co)
	a = m.M
	if R == 0 {
		d = I
		f = cn
		g = a9
		goto b
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[118])))
	fU = m.Env.PyDict_SetItem(m, fT, co, R)
	a = m.M
	if !(0 <= fU) {
		d = I
		f = cn
		g = R
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	if cs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aj = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fX
	ji = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = ji
	ba = 0
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	i = Fn6495(m, fY, e+48, 5, ba, ba)
	a = m.M
	if i == 0 {
		b = 1
		c = 7
		goto a
	}
	ak = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145])))
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[143])))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[142])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[141])))
	y = 7
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	S = Fn6496(m, i, cx)
	a = m.M
	if S == 0 {
		d = i
		f = y
		g = ba
		goto b
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[118])))
	f1 = m.Env.PyDict_SetItem(m, f0, cx, S)
	a = m.M
	if !(0 <= f1) {
		d = i
		f = y
		g = S
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	T = Fn6496(m, i, cw)
	a = m.M
	if T == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[118])))
	f4 = m.Env.PyDict_SetItem(m, f3, cw, T)
	a = m.M
	if f4 < 0 {
		d = i
		f = y
		g = T
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto D
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	if cB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = Fn6496(m, i, cv)
	a = m.M
	if U == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[118])))
	f7 = m.Env.PyDict_SetItem(m, f6, cv, U)
	a = m.M
	if f7 < 0 {
		d = i
		f = y
		g = U
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	V = Fn6496(m, i, cu)
	a = m.M
	if V == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[118])))
	ga = m.Env.PyDict_SetItem(m, f9, cu, V)
	a = m.M
	if ga < 0 {
		d = i
		f = y
		g = V
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	W = Fn6496(m, i, ct)
	a = m.M
	if W == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[118])))
	gd = m.Env.PyDict_SetItem(m, gc, ct, W)
	a = m.M
	if gd < 0 {
		d = i
		f = y
		g = W
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bb = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gf
	bc = 0
	gg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[148])))
	z = Fn6495(m, gg, e+48, 2, bc, bc)
	a = m.M
	if z == 0 {
		b = 1
		c = 9
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[147])))
	aL = 9
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[146])))
	X = Fn6496(m, z, cM)
	a = m.M
	if X == 0 {
		d = z
		f = aL
		g = bc
		goto b
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[118])))
	gj = m.Env.PyDict_SetItem(m, gi, cM, X)
	a = m.M
	if !(0 <= gj) {
		d = z
		f = aL
		g = X
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	Y = Fn6496(m, z, cL)
	a = m.M
	if Y == 0 {
		d = z
		f = aL
		g = 0
		goto b
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[118])))
	gm = m.Env.PyDict_SetItem(m, gl, cL, Y)
	a = m.M
	if gm < 0 {
		d = z
		f = aL
		g = Y
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	bd = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[150])))
	cT = 1
	gq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[151])))
	J = Fn6495(m, gp, e+48, cT, gq, cT)
	a = m.M
	if J == 0 {
		b = 1
		c = 11
		goto a
	}
	cU = 11
	gr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[149])))
	Z = Fn6496(m, J, cV)
	a = m.M
	if Z == 0 {
		d = J
		f = cU
		g = 0
		goto b
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[118])))
	gu = m.Env.PyDict_SetItem(m, gt, cV, Z)
	a = m.M
	if gu < 0 {
		d = J
		f = cU
		g = Z
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto M
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	be = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	c0 = 1
	gx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[154])))
	K = Fn6495(m, gw, e+48, c0, gx, c0)
	a = m.M
	if K == 0 {
		b = 1
		c = 12
		goto a
	}
	c1 = 12
	gy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[152])))
	aa = Fn6496(m, K, c2)
	a = m.M
	if aa == 0 {
		d = K
		f = c1
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[118])))
	gB = m.Env.PyDict_SetItem(m, gA, c2, aa)
	a = m.M
	if gB < 0 {
		d = K
		f = c1
		g = aa
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bf = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[156])))
	c7 = 1
	gE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[157])))
	L = Fn6495(m, gD, e+48, c7, gE, c7)
	a = m.M
	if L == 0 {
		b = 1
		c = 13
		goto a
	}
	c8 = 13
	gF = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[155])))
	ab = Fn6496(m, L, c9)
	a = m.M
	if ab == 0 {
		d = L
		f = c8
		g = 0
		goto b
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[118])))
	gI = m.Env.PyDict_SetItem(m, gH, c9, ab)
	a = m.M
	if gI < 0 {
		d = L
		f = c8
		g = ab
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto Q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[140])))
	A = Fn6497(m, gK)
	a = m.M
	if A == 0 {
		b = 1
		c = 15
		goto a
	}
	gL = m.G22
	if A == gL {
		goto R
	}
	gM = m.G21
	if A == gM {
		goto R
	}
	gN = m.G5
	if A != gN {
		goto aF
	}
R:
	gO = m.G22
	dg = base.B2i32(A == gO)
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if dg == 0 {
		goto i
	}
	dj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	bg = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[159])))
	N = Fn6495(m, gQ, e+48, 1, bg, bg)
	a = m.M
	if N != 0 {
		goto aH
	}
	b = 1
	c = 16
	goto a
aF:
	de = 0
	df = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if de <= df {
		dg = df
		goto aG
	}
	d = A
	f = 15
	g = de
	goto b
i:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto aI
	}
	b = 1
	c = 19
	goto a
aH:
	dk = 16
	gR = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[158])))
	ac = Fn6496(m, N, dl)
	a = m.M
	if ac == 0 {
		d = N
		f = dk
		g = bg
		goto b
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[118])))
	gU = m.Env.PyDict_SetItem(m, gT, dl, ac)
	a = m.M
	if !(0 <= gU) {
		d = N
		f = dk
		g = ac
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dm {
		goto T
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dn
	if dn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dp
	if dp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
aI:
	dq = 0
	bh = 19
	dr = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[160])))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[161])))
	gX = m.Env.PyDict_SetItem(m, v, gV, gW)
	a = m.M
	if gX < dq {
		d = v
		f = bh
		g = dq
		goto b
	}
	ds = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[162])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[163])))
	g0 = m.Env.PyDict_SetItem(m, v, gY, gZ)
	a = m.M
	if !(0 <= g0) {
		d = v
		f = bh
		g = 0
		goto b
	}
	al = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164])))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
	g3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
	g4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	C = Fn6498(m, al+824928, g1, g2, g3, g4)
	a = m.M
	if C == 0 {
		d = v
		f = bh
		g = 0
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = v
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
	if am == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	dt = 0
	du = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[118])))
	g7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[164])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, C)
	a = m.M
	if !(dt <= g8) {
		j = 19
		k = dt
		h = C
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dw
	if dw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 36
		goto a
	}
	dx = 0
	aM = 36
	dy = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[167])))
	ha = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[168])))
	hb = m.Env.PyDict_SetItem(m, p, g9, ha)
	a = m.M
	if hb < dx {
		j = aM
		k = dx
		h = p
		goto c
	}
	dz = 0
	dA = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[169])))
	hd = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[170])))
	he = m.Env.PyDict_SetItem(m, p, hc, hd)
	a = m.M
	if he < dz {
		j = aM
		k = dz
		h = p
		goto c
	}
	bi = 0
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[162])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[163])))
	hh = m.Env.PyDict_SetItem(m, p, hf, hg)
	a = m.M
	if hh < bi {
		j = aM
		k = bi
		h = p
		goto c
	}
	an = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[171])))
	hj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[165])))
	hk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	hl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[172])))
	B = Fn6498(m, an+824944, hi, hj, hk, hl)
	a = m.M
	if B == 0 {
		j = aM
		k = bi
		h = p
		goto c
	}
	hm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hn = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bj
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	dD = 0
	dE = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[118])))
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[171])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, B)
	a = m.M
	if !(dD <= hq) {
		d = B
		f = 36
		g = dD
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dF {
		goto V
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dG
	if dG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = 1
		c = 57
		goto a
	}
	dH = 0
	aN = 57
	dI = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[167])))
	hs = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[141])))
	ht = m.Env.PyDict_SetItem(m, q, hr, hs)
	a = m.M
	if ht < dH {
		d = q
		f = aN
		g = dH
		goto b
	}
	dJ = 0
	dK = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[174])))
	hv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[175])))
	hw = m.Env.PyDict_SetItem(m, q, hu, hv)
	a = m.M
	if hw < dJ {
		d = q
		f = aN
		g = dJ
		goto b
	}
	dL = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[162])))
	hy = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[163])))
	hz = m.Env.PyDict_SetItem(m, q, hx, hy)
	a = m.M
	if !(0 <= hz) {
		d = q
		f = aN
		g = 0
		goto b
	}
	ap = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[176])))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	hD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[177])))
	D = Fn6498(m, ap+824960, hA, hB, hC, hD)
	a = m.M
	if D == 0 {
		d = q
		f = aN
		g = 0
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
	if aq == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	dM = 0
	dN = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[118])))
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[176])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, D)
	a = m.M
	if !(dM <= hH) {
		j = 57
		k = dM
		h = D
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	dQ = 69
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[146])))
	ar = Fn6497(m, hJ)
	a = m.M
	if ar == 0 {
		b = 1
		c = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hL
	ad = Fn6499(m, ar, e+52, -2147483647)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if ad == 0 {
		b = 1
		c = dQ
		goto a
	}
	dT = 0
	dU = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[118])))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[178])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, ad)
	a = m.M
	if !(dT <= hO) {
		j = 69
		k = dT
		h = ad
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 72
		goto a
	}
	dX = 0
	ae = 72
	dY = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[167])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[141])))
	hR = m.Env.PyDict_SetItem(m, l, hP, hQ)
	a = m.M
	if hR < dX {
		j = ae
		k = dX
		h = l
		goto c
	}
	dZ = 0
	d0 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[174])))
	hT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[179])))
	hU = m.Env.PyDict_SetItem(m, l, hS, hT)
	a = m.M
	if hU < dZ {
		j = ae
		k = dZ
		h = l
		goto c
	}
	d1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[162])))
	hW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[163])))
	hX = m.Env.PyDict_SetItem(m, l, hV, hW)
	a = m.M
	if hX < 0 {
		aA = ae
		aB = l
		goto h
	}
	as = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[118])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[181])))
	r = Fn6498(m, as+824976, hY, hZ, h0, h1)
	a = m.M
	if r == 0 {
		aA = ae
		aB = l
		goto h
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[182])))
	d2 = 0
	d3 = m.Env.PyObject_CallObject(m, h4, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d3
	if d3 == d2 {
		j = ae
		k = r
		h = l
		goto c
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[178])))
	d4 = Fn6497(m, h6)
	a = m.M
	if d4 == 0 {
		j = ae
		k = r
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	h7 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(h7)+8)) = d4
	h8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = h8 + 3518
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	if at == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	d5 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	ia = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[180])))
	ib = m.Env.PyDict_SetItem(m, h9, ia, r)
	a = m.M
	if !(0 <= ib) {
		t = 72
		u = r
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 83
		goto a
	}
	aO = 83
	d8 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[167])))
	id = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[141])))
	ie = m.Env.PyDict_SetItem(m, n, ic, id)
	a = m.M
	if ie < 0 {
		t = aO
		u = n
		goto e
	}
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[174])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[183])))
	ii = m.Env.PyDict_SetItem(m, n, ig, ih)
	a = m.M
	if ii < 0 {
		t = aO
		u = n
		goto e
	}
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[162])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[163])))
	il = m.Env.PyDict_SetItem(m, n, ij, ik)
	a = m.M
	if il < 0 {
		t = aO
		u = n
		goto e
	}
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[184])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[165])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[118])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[185])))
	s = Fn6498(m, au+824992, im, in, io, ip)
	a = m.M
	if s == 0 {
		t = aO
		u = n
		goto e
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[182])))
	eb = 0
	ec = m.Env.PyObject_CallObject(m, is, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = ec
	bk = 83
	if ec == eb {
		j = bk
		k = n
		h = s
		goto c
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[178])))
	ed = Fn6497(m, iu)
	a = m.M
	if ed == 0 {
		j = bk
		k = n
		h = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = n
	iv = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = ed
	iw = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = iw + 3519
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	if av == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ee = 0
	ef = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[118])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[184])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, s)
	a = m.M
	if iz < ee {
		j = bk
		k = ee
		h = s
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = 1
		c = 105
		goto a
	}
	ei = 0
	bl = 105
	ej = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[167])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[186])))
	iC = m.Env.PyDict_SetItem(m, w, iA, iB)
	a = m.M
	if iC < ei {
		j = bl
		k = ei
		h = w
		goto c
	}
	ek = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[162])))
	iE = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[163])))
	iF = m.Env.PyDict_SetItem(m, w, iD, iE)
	a = m.M
	if iF < 0 {
		aA = bl
		aB = w
		goto h
	}
	aw = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[187])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[165])))
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[118])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[188])))
	E = Fn6498(m, aw+825008, iG, iH, iI, iJ)
	a = m.M
	if E == 0 {
		aA = bl
		aB = w
		goto h
	}
	iK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	if ax == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	el = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[118])))
	iM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[187])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, E)
	a = m.M
	if !(0 <= iN) {
		t = 105
		u = E
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto ab
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		b = 1
		c = 115
		goto a
	}
	bm = 115
	eo = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[167])))
	iP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[147])))
	iQ = m.Env.PyDict_SetItem(m, x, iO, iP)
	a = m.M
	if iQ < 0 {
		t = bm
		u = x
		goto e
	}
	ep = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[162])))
	iS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[163])))
	iT = m.Env.PyDict_SetItem(m, x, iR, iS)
	a = m.M
	if iT < 0 {
		t = bm
		u = x
		goto e
	}
	ay = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[189])))
	iV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	iW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
	iX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[190])))
	F = Fn6498(m, ay+825024, iU, iV, iW, iX)
	a = m.M
	if F == 0 {
		t = bm
		u = x
		goto e
	}
	iY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	if az == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	eq = 0
	er = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[118])))
	i0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[189])))
	i1 = m.Env.PyDict_SetItem(m, iZ, i0, F)
	a = m.M
	if !(eq <= i1) {
		j = 115
		k = eq
		h = F
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < es {
		goto ac
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = et
	if et != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto d
	}
	eu = 0
	ev = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[118])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[191])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, af)
	a = m.M
	if !(eu <= i4) {
		j = 1
		k = eu
		h = af
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ew {
		goto f
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ex
	if ex != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
ah:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto f
	}
	jd = m.G1
	je = m.G3
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+21914)
	a = m.M
	goto f
aj:
	eP = 0
	goto ak
}
func Fn7960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, fZ, b, bS, aw, bT, ba, bU, bb, bV, bc, bW, f0, f1, bd, bX int32
	var be, bY, bf, bZ, ax, f2, f3, f4, f5, f6, b0, b1, bg, bh, f7, bi int32
	var bj, R, S, f8, f9, ga, gb, b2, v, gc, bk, b3, ay, b4, gd, b5 int32
	var b6, ae, ge, gf, b7, b8, b9, ca, cb, cc, c, cd, ce, gg, bl, gh int32
	var af, cf, cg, gi, gj, gk, ch, bm, B, gl, ci, gm, cj, gn, gp, w int32
	var k, ck, cl, gq, gr, az, bn, cm, cn, co, cp, cq, ag, cr, cs, ct int32
	var gs, aA, cu, cv, aB, cw, cx, y, gt, cy, cz, C, gu, cA, cB, gv int32
	var gw, cC, g, cD, gx, cE, cF, D, cG, cH, cI, aC, gy, E, cJ, gz int32
	var aD, aE, cK, cL, cM, cN, ah, T, cO, cP, cQ, aF, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, aG, aH, gA, bo, F, gB, c0, bp, c1, bq, c2 int32
	var gC, G, i, j, c3, gD, br, gE, ai, c4, c5, gF, gG, gH, bs, gI int32
	var gJ, bt, c6, c7, H, gK, c8, gL, c9, gM, gN, q, da, db, dc, gO int32
	var bu, gP, aj, dd, de, gQ, gR, gS, bv, ak, gT, gU, aI, bw, df, dg int32
	var dh, di, al, U, dj, dk, gV, gW, am, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, gX, gY, aJ, aK, dv, dw, dx, dy, V, dz, an, dA, bx int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, gZ, dM, g0, dN, g1 int32
	var aL, aM, dO, dP, l, aN, dQ, dR, ao, aO, dS, dT, dU, W, X, Y int32
	var Z, g2, dV, g3, g4, g5, dW, g6, g7, g8, g9, n, dX, dY, dZ, d0 int32
	var ha, hb, hc, hd, he, by, d1, d2, hf, bz, d3, aP, d4, d5, d6, d7 int32
	var ap, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aQ, ej, ek, el int32
	var em, en, eo, ep, hg, hh, eq, hi, hj, hk, hl, aa, er, es, et, eu int32
	var ev, o, aR, aS, aq, hm, hn, ho, hp, bA, I, hq, bB, hr, hs, ht int32
	var ew, ex, bC, ey, hu, bD, hv, ar, ez, eA, hw, hx, hy, eB, bE, eC int32
	var J, hz, eD, hA, eE, hB, hC, h, eF, eG, eH, eI, hD, bF, hE, as int32
	var eJ, eK, hF, hG, hH, eL, x, hI, eM, hJ, eN, hK, hL, p, bG, eO int32
	var eP, eQ, aT, at, hM, hN, hO, hP, K, hQ, eR, hR, hS, hT, hU, hV int32
	var bH, bI, eS, eT, eU, eV, ab, L, eW, eX, hW, hX, N, eY, hY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, hZ, h0, h1, aU, bJ, e8, e9, fa int32
	var fb, fc, ac, fd, fe, h2, O, ff, h3, aV, fg, fh, bK, fi, fj, fk int32
	var fl, fm, fn, fo, fp, bL, bM, bN, fq, fr, fs, bO, bP, d, e, f int32
	var aW, r, z, s, A, t, u, P, aX, ft, fu, aY, fv, fw, aZ, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bQ, a0, a1, a2, fI, fJ int32
	var Q, ad, fK, fL, a3, fM, fN, a4, fO, fP, a5, fQ, fR, au, a6, h4 int32
	var h5, h6, a7, fS, fT, a8, fU, fV, a9, fW, fX, fY, av int32
	var h7, h8 int64
	_, _, _, _ = f4, ge, hT, h6
	bR = 0
	fZ = m.G0
	b = fZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bS = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h8
	if l3 == bR {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto f
	}
	if aw == 0 {
		goto S
	}
	bT = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax + 27185
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, ax+122245, b+16)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == 0 {
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fU {
		goto k
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fV
	if fV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a9 == 0 {
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
l:
	fY = m.G1
	Fn7809(m, fY+106451, 842, fY+1441)
	a = m.M
	av = 0
h:
	m.G0 = b + 128
	return av
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a7 == 0 {
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fS {
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fT
	if fT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 27185
	h4 = m.G10
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, a6+122245, b+48)
	a = m.M
	goto f
aQ:
	au = S + 2
	goto e
aR:
	au = S + 3
	goto e
aS:
	au = l2 + bh
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	b3 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[194])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[195])))
	if b4 < 1 {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if gd != 12 {
		goto V
	}
	b5 = m.G1
	b6 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[195]))) = b6
	ae = *(*int32)(unsafe.Add(a, uint32(b5+971476+b6<<2)+1808))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	ge = m.Env.PyObject_Init(m, ae, ay)
	a = m.M
	m.Env.PyObject_GC_Track(m, ae)
	a = m.M
	c = ae
aT:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[196])))
	bl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[197])))
	gh = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bl, gh)
	a = m.M
	if af == cd {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cf {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cf + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	B = af
aW:
	gl = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[198])))
	gm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cj == 0 {
		goto aX
	}
	gn = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, B, ci)
	a = m.M
	w = gn
aY:
	k = 844
	if w == 0 {
		bP = k
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto W
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gr = m.G27
	if gq == gr {
		goto aZ
	}
	cq = 0
	ag = w
	cr = b + 84
	cs = -2147483648
a0:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	gs = Fn7802(m, ag, cr, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gs
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == ct {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		d = aB
		e = c
		f = k
		goto a
	}
	gt = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[199])))
	C = m.Env.X_PyType_Lookup(m, cy, cz)
	a = m.M
	if C == 0 {
		goto a1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gu)+136))
	if cA != 0 {
		goto a2
	}
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		g = C
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cB + 1
	g = C
Y:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	gx = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[200])))
	D = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if D == cD {
		goto a3
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+136))
	if cH != 0 {
		goto a4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = D
	cJ = cG
a6:
	gz = m.G27
	if cJ == gz {
		goto a7
	}
	ah = E
	T = 0
	cO = b + 84
	cP = -2147483648
a8:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	aF = Fn7802(m, ah, cO, cP)
	a = m.M
	if T == cQ {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	if aF == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		goto aa
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cX
	if cX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	aG = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bo = gA
a9:
	F = *(*int32)(unsafe.Add(a, uint32(bo)))
	if F == 0 {
		goto ba
	}
	gB = m.G5
	if F != gB {
		goto bb
	}
ba:
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if c0 != 0 {
		bo = c0
		goto a9
	}
	bp = 0
	G = bp
	i = bp
	j = bp
bc:
	c3 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[196])))
	br = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[197])))
	gE = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gD, br, gE)
	a = m.M
	if ai == 0 {
		goto bd
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c4 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	H = ai
bf:
	gK = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[201])))
	gL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if c9 == 0 {
		goto bg
	}
	gM = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, H, c8)
	a = m.M
	q = gM
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q != 0 {
		goto bi
	}
	ao = 845
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	dU = m.G1
	Fn7809(m, dU+106451, ao, dU+1441)
	a = m.M
	Fn7942(m, aH, b+124, b+116, b+120)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if Z == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g2)+64))
	if dV != 0 {
		goto bj
	}
	g3 = m.Env.PyObject_Call(m, g, Z, int32(0))
	a = m.M
	n = g3
ac:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ae:
	if n == 0 {
		goto r
	}
	ha = m.G22
	if n == ha {
		goto af
	}
	hb = m.G21
	if n == hb {
		goto af
	}
	hc = m.G5
	if n != hc {
		goto bk
	}
af:
	hd = m.G22
	by = base.B2i32(n == hd)
bl:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto ag
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if by < 0 {
		goto r
	}
	if by != 0 {
		goto bm
	}
	hf = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7834(m, hf, W, X, Y)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
r:
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = G
	if aP == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ap = 0
	if i == ap {
		d = ap
		e = c
		f = k
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d8 {
		d = ap
		e = c
		f = k
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d9
	if d9 != 0 {
		d = ap
		e = c
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = ap
	e = c
	f = k
a:
	aW = 0
	r = d
	z = e
	s = aW
	A = aW
	t = aW
	u = aW
	P = f
c:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY == 0 {
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto v
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fw
	if fw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fx {
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fy
	if fy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fz {
		goto x
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fA
	if fA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if s == 0 {
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if r == 0 {
		goto A
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fF {
		goto A
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fG
	if fG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	fH = m.G1
	Fn7809(m, fH+106451, P, fH+1441)
	a = m.M
	bQ = 0
	if A == bQ {
		Q = bQ
		ad = z
		goto B
	}
	a0 = bQ
	a1 = z
	a2 = A
bn:
	fI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fI {
		Q = a0
		ad = a1
		goto B
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ
	if fJ != 0 {
		Q = a0
		ad = a1
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	Q = a0
	ad = a1
B:
	fK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto C
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fM {
		goto C
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fN
	if fN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fO {
		goto D
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fP
	if fP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		av = Q
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fQ {
		av = Q
		goto h
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fR
	if fR != 0 {
		av = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	av = Q
	goto h
ai:
	b0 = 3
	b1 = l2 & b0
	if b1 == b0 {
		bj = l2
		goto bo
	}
	bg = b + 104 + l2<<2
	bh = 0
bp:
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if f7 == 0 {
		goto aS
	}
	bi = bh + 1
	if b1^bi != 3 {
		bg = bg + 4
		bh = bi
		goto bp
	}
	bj = l2 + bi
bo:
	if uint32(l2) < 3 {
		goto i
	}
	R = b + 104 + bj<<2
	S = bj
bq:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if f8 == 0 {
		au = S
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if f9 != 0 {
		goto br
	}
	au = S + 1
	goto e
aN:
	f5 = m.G1
	f6 = Fn7913(m, l3, bT, b+80, b+104, l2, aw, f5+107534)
	a = m.M
	if f6 < 0 {
		goto f
	}
	goto ai
S:
	if l2 != 3 {
		goto aP
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	goto i
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bW {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bW + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	f0 = m.G1
	f1 = Fn7913(m, l3, bT, b+80, b+104, l2, aw, f0+107534)
	a = m.M
	if f1 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto ai
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bV + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	goto T
aO:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	goto U
br:
	ga = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if ga == 0 {
		goto aQ
	}
	gb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if gb == 0 {
		goto aR
	}
	b2 = S + 4
	if b2 != 3 {
		R = R + 16
		S = b2
		goto bq
	}
	goto i
V:
	gf = *(*int32)(unsafe.Add(a, uint32(ay)+152))
	b7 = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, ay, 0)
	a = m.M
	if b7 != 0 {
		c = b7
		goto aT
	}
	b8 = 0
	b9 = 842
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		d = b8
		e = ca
		f = b9
		goto a
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	d = b8
	e = cc
	f = b9
	goto a
aU:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aj
	}
	gi = m.G13
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cg, gj)
	a = m.M
	if gk != 0 {
		goto by
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	d = ch
	e = c
	f = 844
	goto a
aj:
	bm = Fn7812(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	if bm != 0 {
		B = bm
		goto aW
	}
	d = 0
	e = c
	f = 844
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aX:
	gp = m.Env.PyObject_GetAttr(m, B, ci)
	a = m.M
	w = gp
	goto aY
m:
	d = 0
	e = c
	f = bP
	goto a
aZ:
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cm + 1
bz:
	cn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cn + 1
bA:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	cq = az
	ag = bn
	cr = b + 80
	cs = 1
	goto a0
a2:
	cC = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, C, y, cy)
	a = m.M
	if cC == 0 {
		d = aB
		e = c
		f = k
		goto a
	}
	g = cC
	goto Y
a1:
	gv = m.G4
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetObject(m, gw, cz)
	a = m.M
	d = aB
	e = c
	f = k
	goto a
d:
	o = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	aR = 847
	if o == 0 {
		bP = aR
		goto m
	}
	aS = 0
	aq = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[202])))
	hn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[203])))
	ho = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[196])))
	hp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[204])))
	bA = Fn7799(m, aq+847552, aS, hm, c, hn, ho, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	if bA == aS {
		d = aS
		e = c
		f = aR
		goto a
	}
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	if I == 0 {
		d = aS
		e = c
		f = aR
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bA
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[205])))
	ht = m.Env.PyDict_SetItem(m, o, hs, I)
	a = m.M
	if ht < bB {
		d = bB
		e = c
		f = aR
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ew {
		goto al
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ex
	if ex != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	ey = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[196])))
	bD = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[206])))
	hv = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bD, hv)
	a = m.M
	if ar == bC {
		goto bB
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ez {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ez + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	J = ar
bD:
	hz = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[207])))
	hA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eE == 0 {
		goto bE
	}
	hB = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, J, eD)
	a = m.M
	h = hB
bF:
	if h != 0 {
		goto bG
	}
	fr = 0
	fs = 848
bH:
	bO = 0
	r = fr
	z = c
	s = bO
	A = o
	t = bO
	u = bO
	P = fs
	goto c
am:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	goto d
E:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto an
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	if aa == 0 {
		bP = k
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < et {
		goto d
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eu
	if eu != 0 {
		goto d
	}
	ev = aa
	goto am
bI:
	hg = m.G1
	hh = m.Env.Py_EnterRecursiveCall(m, hg+12537)
	a = m.M
	if hh != 0 {
		goto ao
	}
	eq = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, g, dM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eq != 0 {
		aa = eq
		goto E
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi != 0 {
		goto ao
	}
	hj = m.G1
	hk = m.G16
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetString(m, hl, hj+50997)
	a = m.M
ao:
	aa = 0
	goto E
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		ao = l
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		ao = l
		goto j
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		ao = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ao = l
	goto j
p:
	bt = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		d = bt
		e = c
		f = k
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		d = bt
		e = c
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = bt
	e = c
	f = k
	goto a
a3:
	gI = m.G4
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetObject(m, gJ, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto p
a4:
	aC = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, D, y, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC == 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	E = aC
	cJ = gy
	goto a6
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK + 1
bJ:
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cL + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	ah = aE
	T = aD
	cO = b + 80
	cP = 1
	goto a8
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c1 + 1
bL:
	bq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
bM:
	gC = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = gC
	j = bq
	goto bc
bd:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aq
	}
	gF = m.G13
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, c5, gG)
	a = m.M
	if gH != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	l = 845
	goto b
aq:
	bs = Fn7812(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	if bs != 0 {
		H = bs
		goto bf
	}
	l = 845
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bg:
	gN = m.Env.PyObject_GetAttr(m, H, c8)
	a = m.M
	q = gN
	goto bh
bi:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto ar
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	dc = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[196])))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[208])))
	gP = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bu, gP)
	a = m.M
	if aj == 0 {
		goto bO
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	ak = aj
bQ:
	gT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gU = m.G27
	if gT == gU {
		goto bR
	}
	al = q
	U = 0
	dj = aG
	dk = -2147483646
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gW
	am = Fn7802(m, al, dj, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if U == 0 {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto as
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	if am == dr {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
au:
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bU:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G27
	if gX == gY {
		goto bV
	}
	V = 0
	dz = -2147483647
	an = v
	dA = aG
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	bx = Fn7802(m, an, dA, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if V == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bx != 0 {
		goto bX
	}
	l = 846
	goto b
bO:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aw
	}
	gQ = m.G13
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, de, gR)
	a = m.M
	if gS != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	l = 845
	goto b
aw:
	bv = Fn7812(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	if bv != 0 {
		ak = bv
		goto bQ
	}
	l = 845
	goto b
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bR:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < df {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = df + 1
bZ:
	dg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dg + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ax:
	al = aI
	U = bw
	dj = b + 80
	dk = 3
	goto bS
bT:
	aL = 845
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		l = aL
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		l = aL
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		l = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	l = aL
	goto b
bV:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dv + 1
b1:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dw + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	V = aJ
	dz = 2
	an = aK
	dA = b + 80
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	if j == dF {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto H
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	gZ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[210])))
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	if dN != 0 {
		goto bI
	}
	g1 = m.Env.PyObject_Call(m, g, dM, int32(0))
	a = m.M
	aa = g1
	goto E
bm:
	if W == 0 {
		goto K
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto K
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ec
	if X == ec {
		goto L
	}
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	if Y == ef {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto M
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	ei = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = G
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ej
	if aQ == ej {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ek {
		goto N
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = el
	if el != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	em = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < em {
		goto O
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = en
	if en != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if i == 0 {
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep == 0 {
		ev = i
		goto am
	}
	goto d
bj:
	g4 = m.G1
	g5 = m.Env.Py_EnterRecursiveCall(m, g4+12537)
	a = m.M
	if g5 != 0 {
		goto az
	}
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		n = dW
		goto ac
	}
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 != 0 {
		goto az
	}
	g7 = m.G1
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.Env.PyErr_SetString(m, g9, g7+50997)
	a = m.M
az:
	n = 0
	goto ac
bk:
	he = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	by = he
	goto bl
bB:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aA
	}
	hw = m.G13
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, eA, hx)
	a = m.M
	if hy != 0 {
		goto b3
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	eC = eB
b4:
	fr = eC
	fs = 848
	goto bH
aA:
	bE = Fn7812(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE != 0 {
		J = bE
		goto bD
	}
	eC = 0
	goto b4
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bE:
	hC = m.Env.PyObject_GetAttr(m, J, eD)
	a = m.M
	h = hC
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	eI = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[196])))
	bF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[206])))
	hE = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bF, hE)
	a = m.M
	if as == eH {
		goto b5
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eJ {
		x = as
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eJ + 1
	x = as
aC:
	hI = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[211])))
	hJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eN == 0 {
		goto b6
	}
	hK = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, x, eM)
	a = m.M
	p = hK
b7:
	bG = 850
	if p != 0 {
		goto b8
	}
	eO = 0
	r = eO
	z = c
	s = x
	A = o
	t = h
	u = eO
	P = bG
	goto c
P:
	fq = 0
	r = bL
	z = c
	s = fq
	A = o
	t = bM
	u = fq
	P = bN
	goto c
aD:
	bL = 0
	bM = h
	bN = 850
	goto P
b5:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b9
	}
	hF = m.G13
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eK, hG)
	a = m.M
	if hH == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eL = Fn7812(m, bF)
	a = m.M
	if eL == 0 {
		goto aD
	}
	x = eL
	goto aC
b6:
	hL = m.Env.PyObject_GetAttr(m, x, eM)
	a = m.M
	p = hL
	goto b7
b8:
	eP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	aT = 0
	at = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[202])))
	hN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[203])))
	hO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[196])))
	hP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[212])))
	K = Fn7799(m, at+847568, aT, hM, aT, hN, hO, hP)
	a = m.M
	if K == 0 {
		r = p
		z = c
		s = 0
		A = o
		t = h
		u = aT
		P = 851
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hQ == 0 {
		eR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = eR + 80035
		hR = m.G41
		hS = *(*int32)(unsafe.Add(a, uint32(hR)))
		hT = m.Env.PyErr_Format(m, hS, eR+8717, b)
		a = m.M
		r = p
		z = c
		s = K
		A = o
		t = h
		u = aT
		P = 851
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hV = m.G27
	if hU == hV {
		goto ca
	}
	ab = p
	L = 0
	eW = -2147483648
	eX = aG
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hW
	hX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[213])))
	if N == 0 {
		r = ab
		z = c
		s = K
		A = o
		t = h
		u = L
		P = bG
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eY {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eY + 1
cc:
	hY = m.Env.PyObject_Vectorcall(m, ab, eX, eW, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hY
	if L == 0 {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aF
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e5 {
		goto aH
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e6
	if e6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e7 != 0 {
		goto cd
	}
	bL = 0
	bM = h
	bN = bG
	goto P
ca:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eS {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eS + 1
ce:
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
cf:
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	ab = bH
	L = bI
	eW = 1
	eX = b + 80
	goto cb
cd:
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h0 = m.G27
	if hZ == h0 {
		goto cg
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fc = h1
	ac = h
	fd = -2147483648
	fe = aG
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
	h2 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[214])))
	if O == 0 {
		fp = ac
		goto ci
	}
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ff + 1
cj:
	h3 = m.Env.PyObject_Vectorcall(m, ac, fe, fd, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h3
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto R
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fg {
		goto R
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fh
	if fh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fi {
		goto aJ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj
	if fj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	fm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fo != 0 {
		goto ck
	}
	fp = 0
ci:
	bL = 0
	bM = fp
	bN = 848
	goto P
cg:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e8 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e8 + 1
cl:
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e9 + 1
cm:
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	fc = aU
	ac = bJ
	fd = 1
	fe = b + 80
	goto ch
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a0 = fo
	a1 = c
	a2 = o
	goto bn
}
func Fn10426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, ge, b, ci, aM, cj, bx, ck, by, cl, bz, cm, bA, gf, gg, bB int32
	var cn, bC, co, bD, cp, aN, gh, gi, gj, bE, gk, gl, cq, cr, bF, bG int32
	var gm, bH, bI, U, V, gn, gp, gq, gr, cs, p, bJ, q, bK, ct, aO int32
	var cu, gs, cv, cw, aq, gt, gu, cx, cy, cz, cA, cB, cC, g, cD, c int32
	var gv, cE, gw, cF, gx, gy, r, W, gz, cG, gA, cH, gB, gC, s, cI int32
	var cJ, cK, gD, gE, cL, gF, gG, gH, bL, cM, cN, J, cO, gI, gJ, cP int32
	var gK, cQ, cR, bM, gL, cS, aP, bN, cT, cU, cV, j, B, gM, gN, cW int32
	var X, gO, bO, cX, bP, cY, bQ, cZ, gP, aQ, bR, bS, c0, gQ, gR, gS int32
	var c1, c2, bT, c3, c4, d, bU, c5, gT, c6, gU, gV, gW, c7, gX, gY int32
	var c8, gZ, c9, da, db, dc, K, dd, de, g0, g1, bV, bW, df, dg, g2 int32
	var aR, aS, ar, bX, bY, l, dh, di, C, L, t, dj, u, v, w, D int32
	var N, g3, aT, g4, dk, dl, dm, O, dn, do, dp, aU, dq, g5, dr, ds int32
	var Y, g6, g7, dt, du, dv, dw, dx, dy, dz, E, dA, dB, g8, as, g9 int32
	var ha, hb, hc, hd, x, dC, dD, he, hf, dE, hg, hh, hi, dF, at, aV int32
	var dG, dH, dI, hj, hk, F, n, dJ, dK, dL, hl, hm, hn, ho, dM, dN int32
	var dO, dP, dQ, hp, dR, hq, dS, hr, hs, P, aW, dT, dU, bZ, ht, dV int32
	var au, hu, i, dW, dX, dY, dZ, d0, d1, d2, d3, hv, d4, hw, d5, hx int32
	var hy, Z, hz, hA, aa, d6, d7, d8, d9, k, ea, eb, ec, hB, hC, ab int32
	var ed, ee, ef, b0, b1, eg, eh, hD, hE, hF, aX, ei, ej, ek, el, hG int32
	var hH, hI, em, en, eo, b2, av, ep, eq, hJ, hK, hL, hM, hN, er, es int32
	var y, et, eu, ev, aY, ew, ex, ey, ez, eA, b3, eB, eC, hO, eD, eE int32
	var b4, aw, G, eF, hP, Q, eG, eH, eI, eJ, eK, ax, hQ, hR, hS, eL int32
	var aZ, a0, eM, eN, eO, eP, eQ, eR, eS, a1, hT, hU, b5, b6, b7, a2 int32
	var eT, b8, hV, hW, hX, hY, hZ, h0, R, ay, eU, ac, ad, f, eV, eW int32
	var b9, h1, eX, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, a3, eY int32
	var id, eZ, ie, e0, ig, ih, h, ca, ii, e1, e2, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, a4, iu, a5, cb, e3, e, o, a6, e4, a7 int32
	var e5, a8, e6, iv, iw, ix, iy, iz, iA, iB, cc, iC, iD, e7, e8, e9 int32
	var iE, iF, fa, iG, cd, fb, iH, iI, a9, ba, S, ce, fc, fd, fe, ff int32
	var iJ, cf, iK, iL, fg, fh, z, A, cg, fi, fj, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, T, ae, bk, bl, H, af, ag, ah, ai, aj, ak, I int32
	var al, am, an, ao, ap, fk, fl, fm, az, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, bm, fx, fy, bn, fz, fA, bo, fB, fC, fD, fE, fF, aA int32
	var aB, aC, aD, aE, aF, bp, aG, aH, aI, aJ, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bq, f0 int32
	var f1, br, f2, f3, bs, f4, f5, aK, bt, iM, iN, iO, bu, f6, f7, bv int32
	var f8, f9, bw, ga, gb, gc, aL int32
	var iP, iQ, gd int64
	_, _, _, _, _, _, _, _, _ = gj, gt, gW, g6, hk, hI, hL, h0, iO
	ch = 0
	ge = m.G0
	b = ge - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	ci = m.G1
	iP = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iQ
	if l3 == ch {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto j
	}
	if aM == 0 {
		goto W
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN + 18630
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + 27185
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aN+122245, b+64)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bv == 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f8 {
		goto q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f9
	if f9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw == 0 {
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		goto r
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	gc = m.G1
	Fn10279(m, gc+18587, 247, gc+1946)
	a = m.M
	aL = 0
l:
	m.G0 = b + 176
	return aL
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f6 {
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f7
	if f7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt + 18630
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt + 27185
	iM = m.G10
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, bt+122245, b+96)
	a = m.M
	goto j
aS:
	aK = V + 2
	goto g
aT:
	aK = V + 3
	goto g
aU:
	aK = l2 + bG
	goto g
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bK
	ct = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[217])))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[218])))
	if cu < 1 {
		goto Z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if gs != 12 {
		goto Z
	}
	cv = m.G1
	cw = cu + -1
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[218]))) = cw
	aq = *(*int32)(unsafe.Add(a, uint32(cv+999316+cw<<2)+1432))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	gt = m.Env.PyObject_Init(m, aq, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, aq)
	a = m.M
	g = aq
aV:
	cD = 0
	c = m.Env.PyList_New(m, cD)
	a = m.M
	if c != 0 {
		goto aW
	}
	bb = cD
	bc = 0
	bd = g
	be = 253
s:
	bf = bb
	bg = bc
	bh = 0
	bi = bd
	bj = be
t:
	T = 0
	fm = T
	az = bf
	fn = bg
	fo = bh
	fp = T
	fq = T
	fr = bi
	fs = bj
	ft = T
	fu = T
	fv = T
	fw = T
aX:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bm == 0 {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fx {
		goto u
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fy
	if fy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bn == 0 {
		goto v
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fz {
		goto v
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	if fA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto w
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fB {
		goto w
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fC
	if fC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if az == 0 {
		goto x
	}
	fD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fD {
		goto x
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fE
	if fE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	fF = m.G1
	Fn10279(m, fF+18587, fs, fF+1946)
	a = m.M
	aA = fm
	aB = 0
	aC = fn
	aD = fo
	aE = fp
	aF = fq
	bp = fr
	aG = ft
	aH = fu
	aI = fv
	aJ = fw
aY:
	if aC == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if aD == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fJ
	if fJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	if aA == 0 {
		goto A
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fK {
		goto A
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fL
	if fL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	if aG == 0 {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aH == 0 {
		goto C
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fO {
		goto C
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fP
	if fP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	if aI == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fQ {
		goto D
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fR
	if fR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	if aJ == 0 {
		goto E
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		goto E
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	if aF == 0 {
		goto F
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fU {
		goto F
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fV
	if fV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if aE == 0 {
		goto G
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto G
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	fY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bq == 0 {
		goto H
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto H
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br == 0 {
		goto I
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		goto I
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bs == 0 {
		aL = aB
		goto l
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f4 {
		aL = aB
		goto l
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f5
	if f5 != 0 {
		aL = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aL = aB
	goto l
ab:
	cq = 3
	cr = l2 & cq
	if cr == cq {
		bI = l2
		goto aZ
	}
	bF = b + 144 + l2<<2
	bG = 0
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gm == 0 {
		goto aU
	}
	bH = bG + 1
	if cr^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a0
	}
	bI = l2 + bH
aZ:
	if uint32(l2) < 3 {
		goto m
	}
	U = b + 144 + bI<<2
	V = bI
a1:
	gn = *(*int32)(unsafe.Add(a, uint32(U)))
	if gn == 0 {
		aK = V
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if gp != 0 {
		goto a2
	}
	aK = V + 1
	goto g
aP:
	bE = 0
	gk = m.G1
	gl = Fn10384(m, l3, cj, b+128, bE, b+144, l2, aM, gk+18630, bE)
	a = m.M
	if gl < bE {
		goto j
	}
	goto ab
W:
	if l2 != 3 {
		goto aR
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cn + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	goto m
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = 0
	gf = m.G1
	gg = Fn10384(m, l3, cj, b+128, bA, b+144, l2, aM, gf+18630, bA)
	a = m.M
	if gg < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto ab
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	goto X
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	goto Y
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if gq == 0 {
		goto aS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if gr == 0 {
		goto aT
	}
	cs = V + 4
	if cs != 3 {
		U = U + 16
		V = cs
		goto a1
	}
	goto m
c:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto ac
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	fm = af
	az = ag
	fn = ah
	fo = ai
	fp = aj
	fq = ak
	fr = g
	fs = al
	ft = am
	fu = an
	fv = ao
	fw = ap
	goto aX
n:
	H = 0
	af = H
	ag = bk
	ah = bl
	ai = H
	aj = H
	ak = H
	I = c
	al = 253
	am = H
	an = H
	ao = H
	ap = H
	goto c
d:
	bk = ae
	bl = 0
	goto n
Z:
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	cx = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, aO, 0)
	a = m.M
	if cx != 0 {
		g = cx
		goto aV
	}
	cy = 247
	cz = 0
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if !(cB <= 1073741823) {
		bb = cz
		bc = 0
		bd = cA
		be = cy
		goto s
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bb = cz
	bc = 0
	bd = cC
	be = cy
	goto s
aW:
	gv = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[219])))
	gw = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cF == 0 {
		goto a9
	}
	gx = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, bJ, cE)
	a = m.M
	r = gx
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	W = 0
	if r == W {
		ae = W
		goto d
	}
	gz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[220])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cH == 0 {
		goto bb
	}
	gB = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, r, cG)
	a = m.M
	s = gB
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	if s == 0 {
		ae = W
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto ad
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gD = m.G9
	gE = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[221])))
	if cK == gD {
		goto bd
	}
	gF = m.G33
	if cK != gF {
		goto be
	}
bd:
	gG = Fn10411(m, s, cL)
	a = m.M
	bL = gG
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	if bL == 0 {
		ae = W
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gI = m.G28
	if cO == gI {
		goto bg
	}
	gJ = m.G29
	if cO != gJ {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		cQ = J
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cQ = gK
bi:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	aP = cQ
	bN = cR
bj:
	cT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	j = cV
bk:
	B = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bN != 0 {
		goto bl
	}
	gM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gN = m.G28
	cW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gM != gN {
		goto bm
	}
	if cW <= X {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gO+X<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cX < 1073741824 {
		bQ = bO
		cZ = cX
		goto ag
	}
	aQ = bO
	bR = X
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR + 1
	f = aQ
bn:
	if j == 0 {
		goto J
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto J
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h1 = m.G26
	if b9 != h1 {
		goto bo
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
bq:
	id = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[222])))
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if e0 == 0 {
		goto br
	}
	ig = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, q, eZ)
	a = m.M
	h = ig
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	if h != 0 {
		goto bt
	}
	z = f
	A = 0
e:
	cg = 0
	fi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fi {
		bk = A
		bl = cg
		goto n
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fj
	if fj != 0 {
		bk = A
		bl = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bk = A
	bl = cg
	goto n
a9:
	gy = m.Env.PyObject_GetAttr(m, bJ, cE)
	a = m.M
	r = gy
	goto ba
bb:
	gC = m.Env.PyObject_GetAttr(m, r, cG)
	a = m.M
	s = gC
	goto bc
be:
	gH = m.Env.PyObject_GetItem(m, s, cL)
	a = m.M
	bL = gH
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -1
	bM = m.Env.PyObject_GetIter(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	if bM == 0 {
		ae = W
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	if cS == 0 {
		ae = W
		goto d
	}
	aP = J
	bN = cS
	goto bj
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	j = f
	goto bk
bu:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c5
	gT = m.G5
	if p != gT {
		goto bv
	}
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 + 19817
	gU = m.G4
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, c6+122409, b)
	a = m.M
	bf = c5
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
bw:
	bU = 0
	if j == bU {
		ae = bU
		goto d
	}
	z = j
	A = bU
	goto e
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	if j == bT {
		goto K
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto K
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bu
	}
	bb = bT
	bc = c
	bd = g
	be = 254
	goto s
bl:
	bS = m.T0[bN].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	if bS != 0 {
		f = bS
		goto bn
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto o
	}
	gQ = m.G18
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn10303(m, c0, gR)
	a = m.M
	if gS == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ag:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cZ + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aQ = bQ
	bR = gP
	goto ah
bm:
	if cW <= X {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B+X<<2+16)))
	cY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cY {
		aQ = bP
		bR = X
		goto ah
	}
	bQ = bP
	cZ = cY
	goto ag
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gX = m.G9
	gY = m.G1
	if c7 == gX {
		goto bx
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[223])))
	gZ = m.G33
	if c7 != gZ {
		goto by
	}
bx:
	c9 = m.Env.PyDict_Size(m, p)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		ar = p
		bX = c9
		bY = 1
		goto ak
	}
	db = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = da + db
	ar = p
	bX = c9
	bY = db
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	if ar != 0 {
		l = ar
		dh = bX
		di = bY
		goto al
	}
	bf = 0
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
al:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	L = C
	t = C
	dj = C
	u = C
	v = C
	w = C
	D = C
bz:
	N = dj
bA:
	g3 = Fn10410(m, l, dh, b+164, b+168, b+160, di)
	a = m.M
	switch g3 + 1 {
	case 0:
		af = N
		ag = 0
		ah = c
		ai = d
		aj = L
		ak = t
		I = l
		al = 255
		am = D
		an = w
		ao = v
		ap = u
		goto c
	case 1:
		goto bB
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g4
	if aT == 0 {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if N == dm {
		goto M
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto M
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dp = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[224])))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[225])))
	if dq < 1 {
		goto am
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if g5 != 20 {
		goto am
	}
	dr = m.G1
	ds = dq + -1
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[225]))) = ds
	Y = *(*int32)(unsafe.Add(a, uint32(dr+999316+ds<<2)+1468))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(Y))) = gd
	g6 = m.Env.PyObject_Init(m, Y, aU)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	E = Y
bC:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
bE:
	g8 = m.G2
	as = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[226])))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[227])))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[228])))
	hc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[229])))
	hd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[230])))
	x = Fn10399(m, g9, g8+5652, ha, E, hb, hc, hd)
	a = m.M
	if x == 0 {
		at = E
		goto N
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	he = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(hf)
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dE
	if he == dE {
		goto bF
	}
	hg = m.G1
	hh = m.G17
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+54409)
	a = m.M
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	ac = dF
	ad = 256
h:
	af = O
	ag = ac
	ah = c
	ai = d
	aj = L
	ak = t
	I = l
	al = ad
	am = D
	an = w
	ao = v
	ap = u
	goto c
ao:
	l = K
	dh = 0
	di = dc
	goto al
by:
	if c8 == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	dc = 0
	K = m.Env.PyObject_VectorcallMethod(m, c8, b+128, int32(-2147483647), dc)
	a = m.M
	if K != 0 {
		goto bH
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	bf = dd
	bg = c
	bh = d
	bi = g
	bj = 255
	goto t
p:
	ar = aR
	bX = aS
	bY = 0
	goto ak
bG:
	g2 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aR = g2
	aS = 0
	goto p
bH:
	de = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g0 = m.G29
	if de == g0 {
		goto ao
	}
	g1 = m.G28
	if de == g1 {
		goto ao
	}
	bV = m.Env.PyObject_GetIter(m, K)
	a = m.M
	bW = 0
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		aR = bV
		aS = bW
		goto p
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		aR = bV
		aS = bW
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aR = bV
	aS = bW
	goto p
i:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	ac = eU
	ad = ay
	goto h
b:
	af = O
	ag = R
	ah = c
	ai = d
	aj = L
	ak = t
	I = l
	al = 260
	am = i
	an = w
	ao = v
	ap = u
	goto c
ap:
	af = O
	ag = eK
	ah = c
	ai = d
	aj = Q
	ak = G
	I = l
	al = 263
	am = i
	an = ab
	ao = y
	ap = aY
	goto c
aq:
	hW = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hW
	hX = m.G1
	hY = m.G10
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+64768, b+16)
	a = m.M
	ay = aW
	goto i
bI:
	af = O
	ag = b8
	ah = c
	ai = d
	aj = b7
	ak = a2
	I = l
	al = 264
	am = i
	an = ab
	ao = y
	ap = aY
	goto c
bJ:
	hp = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[231])))
	hq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dS == 0 {
		goto bK
	}
	hr = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, q, dR)
	a = m.M
	P = hr
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	aW = 259
	if P == 0 {
		ac = F
		ad = aW
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dU)+56))
	if bZ == 0 {
		goto aq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if ht == 0 {
		goto aq
	}
	dV = m.G5
	au = m.Env.PySlice_New(m, P, dV, dV)
	a = m.M
	if au == 0 {
		ay = aW
		goto i
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, dT, au)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	if i == 0 {
		ac = F
		ad = aW
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	if D == d0 {
		goto O
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d3 + 1
bM:
	hv = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[222])))
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d5 == 0 {
		goto bN
	}
	hx = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, q, d4)
	a = m.M
	Z = hx
bO:
	if Z == 0 {
		R = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	aa = m.Env.PyObject_VectorcallMethod(m, hA, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	if aa == 0 {
		R = F
		goto b
	}
	k = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if k == 0 {
		R = F
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ea {
		goto av
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eb
	if eb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ec
	hB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	ab = m.T0[hC].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab == ec {
		goto bP
	}
	ed = m.Env.PySequence_List(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	if ed != 0 {
		goto bQ
	}
	R = ab
	goto b
bF:
	hj = m.G5
	hk = Fn10297(m, x, hj, b+128)
	a = m.M
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(F)
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	dJ = 256
	if n == F {
		ac = F
		ad = dJ
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hl = m.G22
	if n == hl {
		goto ax
	}
	hm = m.G21
	if n == hm {
		goto ax
	}
	hn = m.G5
	if n != hn {
		goto bR
	}
ax:
	ho = m.G22
	dN = base.B2i32(n == ho)
bS:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	if dN == dQ {
		N = O
		goto bA
	}
	goto bJ
N:
	aV = 256
	dG = m.G1
	Fn10279(m, dG+32667, aV, dG+1946)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		ay = aV
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		ay = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ay = aV
	goto i
bB:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto az
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
bT:
	aA = N
	aB = d
	aC = c
	aD = d
	aE = L
	aF = t
	bp = g
	aG = D
	aH = w
	aI = v
	aJ = u
	goto aY
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)+152))
	dt = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, aU, 0)
	a = m.M
	if dt != 0 {
		E = dt
		goto bC
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		at = du
		goto N
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	at = dw
	goto N
bR:
	dM = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bS
	}
	ac = 0
	ad = dJ
	goto h
bK:
	hs = m.Env.PyObject_GetAttr(m, q, dR)
	a = m.M
	P = hs
	goto bL
bN:
	hy = m.Env.PyObject_GetAttr(m, q, d4)
	a = m.M
	Z = hy
	goto bO
bQ:
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eo
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	av = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if eo < av {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 1
	ep = m.G1
	if av != 0 {
		goto bV
	}
	eq = 122704
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep + eq
	hJ = m.G17
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, ep+52540, b+48)
	a = m.M
	R = ab
	goto b
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	if eg == b0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if eh == 0 {
		goto f
	}
	hD = m.G18
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = Fn10303(m, eh, hE)
	a = m.M
	if hF != 0 {
		goto bX
	}
	R = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + 27185
	hG = m.G17
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, el+52540, b+32)
	a = m.M
	R = b0
	goto b
bX:
	aX = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+88)) = ei
	if aX == ei {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ej {
		goto f
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ek
	if ek != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto f
bU:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = av + -1
	hM = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+av<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	if w == 0 {
		goto P
	}
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto P
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	aY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if u == ev {
		goto R
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto R
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
bY:
	if t == 0 {
		goto S
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto S
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		eC = b3
		goto bZ
	}
	eB = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	eC = eB
bZ:
	hO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= hO {
		goto b0
	}
	b5 = eC
	b6 = y
	b7 = L
	a2 = d
b1:
	if 1073741823 < b5 {
		goto aC
	}
	eT = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	hV = m.Env.PyObject_SetItem(m, a2, aY, O)
	a = m.M
	if b8 <= hV {
		L = b7
		t = a2
		dj = O
		u = aY
		v = y
		w = ab
		D = i
		goto bz
	}
	goto bI
bV:
	eq = 27185
	goto bW
b0:
	eD = 0
	eE = y
	b4 = eD
	aw = L
	G = d
	eF = eD
b2:
	hP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(hP+b4)))
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	if aw == 0 {
		goto T
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eH {
		goto T
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eI
	if eI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	eJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eJ + 1
b4:
	eK = 0
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == eK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hQ
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[233])))
	eL = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, hS, b+128, int32(-2147483645), eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a0 == eL {
		goto U
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	if aZ == 0 {
		goto ap
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eS = eF + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hT = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if eS < hT {
		eE = a1
		b4 = b4 + 4
		aw = Q
		G = aZ
		eF = eS
		goto b2
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	b5 = hU
	b6 = a1
	b7 = Q
	a2 = aZ
	goto b1
bo:
	h2 = m.G24
	if b9 != h2 {
		goto b5
	}
	h3 = m.G24
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
	h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a3 = h5
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	eY = 0
	if a3 == eY {
		z = f
		A = eY
		goto e
	}
	goto bq
b5:
	h6 = m.G25
	if b9 == h6 {
		h7 = m.G25
		h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
		h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		a3 = h9
		goto aF
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[234])))
	ic = m.Env.PyObject_Format(m, f, ib)
	a = m.M
	a3 = ic
	goto aF
br:
	ih = m.Env.PyObject_GetAttr(m, q, eZ)
	a = m.M
	h = ih
	goto bs
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ii = m.G26
	if ca != ii {
		goto b6
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if e1 <= 1073741823 {
		goto b7
	}
	e = h
V:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a6 != 0 {
		goto b8
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e4 < 1073741824 {
		a8 = e
		e6 = e4
		goto aG
	}
	ba = e
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	S = ba
aI:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iJ <= cf {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cf + 1
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iK+cf<<2))) = S
	goto ai
aL:
	if 1073741823 < cb {
		e = a5
		goto V
	}
	e3 = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	if e3 != 0 {
		e = a5
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = a5
	goto V
b6:
	ij = m.G24
	if ca != ij {
		goto ca
	}
	ik = m.G24
	il = *(*int32)(unsafe.Add(a, uint32(ik)+44))
	im = m.T0[il].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a4 = im
aM:
	if a4 != 0 {
		goto cb
	}
	z = f
	A = 0
	goto e
b7:
	e2 = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	a5 = h
	cb = e2
	goto aL
ca:
	in = m.G25
	if ca == in {
		io = m.G25
		ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
		iq = m.T0[ip].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a4 = iq
		goto aM
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[234])))
	it = m.Env.PyObject_Format(m, h, is)
	a = m.M
	a4 = it
	goto aM
cb:
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = a4
	cb = iu
	goto aL
cc:
	if a6 <= a7^2147483647 {
		goto cd
	}
	iv = m.G1
	iw = m.G34
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetString(m, ix, iv+13639)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	z = f
	A = e
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	S = a8
	goto aI
b8:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 != 0 {
		goto cc
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= e5 {
		ba = o
		goto aH
	}
	a8 = o
	e6 = e5
	goto aG
cd:
	if o == e {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)))
	if iy != 1 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iz != -1 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iB = m.G26
	if iA != iB {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cc&3 != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iD = m.G26
	if iC != iD {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e8 = 2
	e9 = 7
	if uint32(int32(uint32(cc)>>(uint(e8)%32))&e9) < uint32(int32(uint32(e7)>>(uint(e8)%32))&e9) {
		goto a
	}
	if cc&64 == 0 {
		goto ce
	}
	if e7&64 == 0 {
		goto a
	}
ce:
	iE = m.Env.PyUnicode_Resize(m, b+172, a7+a6)
	a = m.M
	if iE != 0 {
		goto aN
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fa = 0
	iG = m.Env.PyUnicode_CopyCharacters(m, iF, a6, e, fa, a7)
	a = m.M
	if iG < fa {
		goto aN
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		ba = cd
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fb + 1
	iH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a9 = iH
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	if a9 == 0 {
		z = f
		A = e
		goto e
	}
	S = a9
	goto aI
a:
	iI = m.Env.PyUnicode_Concat(m, o, e)
	a = m.M
	a9 = iI
	goto cf
b9:
	iL = m.Env.PyList_Append(m, c, S)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	if iL == 0 {
		goto ai
	}
	z = f
	A = 0
	goto e
}
