//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p49"
	"unsafe"
)

func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 40009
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
	Fn750(m, f2+39855, 591, f2+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 40009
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
	Fn750(m, fF+39855, 600, fF+3987)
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
	f9 = Fn797(m, bR, b+64, a8, b+124, f8+40009)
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
	gc = Fn798(m, l3, b+64, b+96, l2, aq, gb+40009, 1)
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
	bJ = 601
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
	Fn750(m, eZ+39855, eR, eZ+3987)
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
	bu = 602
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
	ai = 606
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
	ad = 601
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
	eD = 606
	goto az
aB:
	bG = 0
	eF = bG
	aj = bG
	ak = bG
	al = eA
	eG = h
	eH = 609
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
	eD = 608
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
	ai = 606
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
	bJ = 602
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
	ad = 608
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
	ad = 608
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
	bJ = 609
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
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, iN, b, c, iO, iP, cS, iQ, iR, iS, cT, iT, b1, X, iU, cU int32
	var b2, cV, b3, cW, iV, cX, cY, cZ, iW, b4, iX, aE, c0, c1, iY, iZ int32
	var i0, b5, b6, aF, c2, aG, aH, Y, Z, i1, i2, R, c3, i3, b7, i4 int32
	var aI, c4, c5, i5, i6, i7, b8, b9, i8, c6, i9, c7, ja, jb, w, c8 int32
	var c9, jc, jd, bg, bh, da, db, dc, dd, de, aJ, df, ca, je, aK, dg int32
	var dh, cb, di, dj, H, jf, jg, jh, ji, jj, jk, aa, jl, dk, jm, dl int32
	var jn, jo, x, dm, dn, do, dp, jp, jq, bi, cc, dq, dr, ds, dt, du int32
	var an, dv, aL, jr, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, aN, js, jt, ju, jv, dJ, dK, ao, dL, dM, jw, jx, bj, dN int32
	var dO, dP, dQ, dR, dS, dT, cd, jy, jz, jA, jB, ab, jC, jD, ac, jE int32
	var dU, jF, dV, jG, jH, f, S, bk, dW, dX, dY, dZ, d0, jI, ce, jJ int32
	var aO, d1, d2, jK, jL, jM, d3, I, jN, d4, jO, d5, jP, jQ, u, d6 int32
	var d7, d8, jR, cf, jS, aP, d9, ea, jT, jU, jV, eb, ap, jW, jX, cg int32
	var ch, ec, ed, ee, ef, aQ, eg, aq, eh, jY, jZ, ei, ej, ek, el, em int32
	var en, eo, j0, j1, j2, bl, ci, ep, eq, er, es, et, eu, ev, aR, j3 int32
	var bm, ew, ex, cj, ey, ez, eA, eB, eC, eD, ck, eE, j4, eF, j5, j6 int32
	var j7, bn, eG, eH, cl, eI, eJ, g, h, i, j, bo, eK, eL, y, T int32
	var J, U, eM, bp, eN, eO, eP, bq, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var j8, ad, V, j9, eY, ka, kb, kc, kd, ke, cm, eZ, cn, e0, kf, e1 int32
	var co, e2, kg, kh, cp, e3, cq, e4, e5, ki, cr, kj, aS, e6, e7, kk int32
	var kl, km, e8, ae, e9, kn, fa, fb, fc, ar, fd, v, ko, kp, z, fe int32
	var ff, br, kq, kr, ks, kt, fg, fh, fi, fj, as, fk, fl, fm, aT, ku int32
	var kv, kw, kx, fn, fo, fp, at, fq, ky, kz, kA, fr, bs, fs, ft, fu int32
	var fv, aU, kB, kC, kD, kE, fw, fx, fy, n, fz, fA, kF, cs, kG, aV int32
	var fB, fC, kH, kI, kJ, fD, d, fE, kK, ct, kL, aW, fF, fG, kM, kN int32
	var kO, fH, K, kP, fI, kQ, fJ, kR, kS, o, fK, fL, fM, kT, fN, kU int32
	var cu, kV, fO, kW, kX, p, af, fP, cv, kY, fQ, fR, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, bt, la, cw, bu, fS, e, ag, cx, lb int32
	var fT, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, aX, k, fU int32
	var fV, fW, aY, lo, lp, cy, fX, fY, fZ, f0, f1, f2, cz, lq, l, ah int32
	var f3, f4, lr, bv, bw, cA, L, cB, f5, ls, f6, f7, cC, lt, aZ, cD int32
	var f8, lu, f9, ga, lv, gb, bx, by, cE, gc, lw, gd, ge, lx, gf, ly int32
	var lz, lA, gg, gh, gi, gj, gk, gl, lB, lC, cF, cG, gm, gn, gp, gq int32
	var au, gr, gs, ai, lD, aj, gt, a0, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, bz, gE, gF, gG, gH, gI, lE, lF, gJ, bA, gK, gL, gM, gN int32
	var gO, av, bB, bC, lG, lH, bD, gP, gQ, gR, gS, gT, gU, bE, gV, gW int32
	var cH, aw, ax, bF, gX, gY, gZ, g0, g1, g2, A, B, C, D, E, F int32
	var G, g3, g4, g5, g6, g7, g8, g9, ha, a1, a2, hb, a3, a4, a5, a6 int32
	var a7, a8, ay, ak, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, N, lI, lJ, ht, hu, hv, cI, hw, a9, hx, cJ int32
	var hy, az, aA, cK, cL, hz, hA, hB, hC, bG, hD, hE, hF, hG, hH, hI int32
	var aB, bH, bI, lK, lL, bJ, hJ, hK, hL, hM, hN, hO, aC, ba, W, hP int32
	var bK, lM, bL, bM, hQ, hR, hS, hT, hU, hV, q, al, bN, hW, hX, hY int32
	var bO, hZ, h0, h1, bP, h2, h3, h4, O, cM, lN, h5, h6, h7, cN, h8 int32
	var bb, h9, cO, ia, P, Q, cP, bc, lO, lP, lQ, lR, ib, ic, am, id int32
	var ie, lS, lT, bQ, ig, ih, bd, ii, bR, ij, ik, il, im, in, io, bS int32
	var ip, iq, bT, ir, is, bU, it, iu, iv, iw, ix, bV, iy, iz, iA, iB int32
	var iC, iD, aD, bW, bX, lU, lV, bY, iE, iF, iG, iH, iI, iJ, r, s int32
	var bZ, iK, iL, be, bf, cQ, lW, iM, b0, cR int32
	_, _, _ = lH, lL, lV
	t = 0
	iN = m.G0
	b = iN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iO {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		cR = t
	}
ar:
	m.G0 = b + 64
	return cR
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1364(m, l0)
	a = m.M
	cR = b0
	goto ar
f:
	cQ = 0
	lW = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if lW == cQ {
		b0 = cQ
		goto h
	}
	iM = m.G1
	Fn1480(m)
	a = m.M
	Fn1351(m, iM+49986, bf, iM+4081)
	a = m.M
	b0 = cQ
	goto h
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bZ == 0 {
		be = r
		bf = s
		goto f
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		be = r
		bf = s
		goto f
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		be = r
		bf = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	be = r
	bf = s
	goto f
g:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bp == eM {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == eP {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eQ {
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eR
	if eR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	if U == eS {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+88))
	j8 = m.G13
	if eX == 0 {
		ba = y
		W = J
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	V = *(*int32)(unsafe.Add(a, uint32(j8)))
	if ad == V {
		goto u
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j9)+84))
	if eY&67108864 == 0 {
		goto by
	}
	ka = Fn1492(m, ad, V)
	a = m.M
	cp = ka
as:
	if cp == 0 {
		ba = y
		W = J
		goto i
	}
u:
	e3 = m.G1
	Fn1351(m, e3+49966, J, e3+4081)
	a = m.M
	Fn1478(m, y, b+48, b+40, b+44)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e4 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[16])))
	cr = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[17])))
	kj = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cr, kj)
	a = m.M
	if aS == 0 {
		goto bA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e6 {
		ae = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6 + 1
	ae = aS
at:
	e9 = 642
	kn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fa = m.Env.PyObject_IsInstance(m, kn, ae)
	a = m.M
	if fa != -1 {
		goto bB
	}
	fi = 0
	fj = ae
bC:
	as = 0
	a1 = fi
	a2 = fj
	hb = e9
	a3 = as
	a4 = as
	a5 = as
	a6 = as
	a7 = as
	a8 = as
bD:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	if a4 == ak {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a5 == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ho {
		goto B
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hp
	if hp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a7 == 0 {
		goto C
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hq {
		goto C
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hr
	if hr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	N = *(*int32)(unsafe.Add(a, uint32(hs)))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hs))) = lI
	if N == 0 {
		goto bE
	}
	lJ = m.G5
	if N != lJ {
		goto bF
	}
bE:
	ht = 0
	if N == ht {
		goto D
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hu {
		goto D
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hv
	if hv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	hy = 0
	az = hy
	aA = hy
	cK = ht
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	Fn1478(m, ay, b+16, b+20, b+24)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hz {
		goto au
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hA
	if hA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
au:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cK
	if bG == hB {
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hD {
		goto E
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hE
	if hE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
E:
	if az == 0 {
		goto F
	}
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		goto F
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	if aA == 0 {
		goto G
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hH {
		goto G
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hI
	if hI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bI == 0 {
		goto av
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lK == aB {
		goto av
	}
	lL = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = bI
	if bJ == 0 {
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hJ {
		goto H
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hK
	if hK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto I
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hN {
		goto J
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hO
	if hO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	ba = ay
	W = hb
i:
	hP = *(*int32)(unsafe.Add(a, uint32(ba)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(hP)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hP))) = lM
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hS {
		goto L
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hT
	if hT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if bL == 0 {
		goto M
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hU {
		goto M
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hV
	if hV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
M:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == al {
		goto N
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto N
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
N:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hY
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == hY {
		goto O
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hZ {
		goto O
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h0
	if h0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == h1 {
		goto P
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h2 {
		goto P
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h3
	if h3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
P:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	O = *(*int32)(unsafe.Add(a, uint32(h4)))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(h4))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	if O == cM {
		goto bH
	}
	lN = m.G5
	if O != lN {
		goto bI
	}
bH:
	h5 = 0
	if O == h5 {
		goto Q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h6 {
		goto Q
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h7
	if h7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	ia = 0
	P = ia
	Q = ia
	cP = h5
bJ:
	Fn1478(m, q, b+52, b+56, b+60)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lO = m.G22
	if bc == lO {
		goto aw
	}
	lP = m.G21
	if bc == lP {
		goto aw
	}
	lQ = m.G5
	if bc != lQ {
		goto bK
	}
aw:
	lR = m.G22
	ic = base.B2i32(bc == lR)
bL:
	if ic == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	id = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < id {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = id + 1
bM:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	bQ = m.Env.PyObject_VectorcallMethod(m, lT, b+4, int32(-2147483647), ie)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ig {
		goto ax
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ih
	if ih != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bQ != 0 {
		goto bN
	}
	bd = 664
bO:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = cP
	if bR == 0 {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ij {
		goto R
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ik
	if ik != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
R:
	if P == 0 {
		goto S
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < il {
		goto S
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = im
	if im != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < in {
		goto T
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = io
	if io != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ip {
		goto U
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq
	if iq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
U:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT == 0 {
		goto V
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU == 0 {
		r = q
		s = bd
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		r = q
		s = bd
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		r = q
		s = bd
		goto b
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = q
	s = bd
	goto b
a:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bo == 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eK {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eL
	if eL != 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	y = g
	T = h
	J = i
	U = j
	goto g
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[16])))
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[19])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jI, ce, jJ)
	a = m.M
	if aO == dZ {
		goto bQ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		I = aO
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	I = aO
az:
	jN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[20])))
	jO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if d5 == 0 {
		goto bR
	}
	jP = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, I, d4)
	a = m.M
	u = jP
bS:
	if u == 0 {
		g = l1
		h = I
		i = S
		j = f
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto aA
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	d8 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[16])))
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[21])))
	jS = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cf, jS)
	a = m.M
	if aP == 0 {
		goto bT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		ap = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d9 + 1
	ap = aP
aB:
	jW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jX = m.G27
	if jW == jX {
		goto bU
	}
	aQ = u
	eg = cT
	aq = 0
	eh = -2147483646
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	jY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jY
	jZ = Fn1337(m, aQ, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jZ
	if aq == 0 {
		goto W
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ek = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eo != 0 {
		goto bW
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
k:
	dW = 0
	g = l1
	h = dW
	i = bk
	j = dW
	goto a
aE:
	jE = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[22])))
	jF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dV == 0 {
		goto bX
	}
	jG = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ac, dU)
	a = m.M
	f = jG
bY:
	S = 632
	if f != 0 {
		goto bP
	}
	bk = S
	goto k
bx:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c2
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if l2 != 0 {
		goto bZ
	}
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	Fn1322(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn1322(m, Z)
	a = m.M
	Fn1322(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn1491(m, Y, b+24, b+20, b+16)
	a = m.M
	Fn1478(m, Y, b+36, b+32, b+28)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[19])))
	R = Fn1336(m, i2)
	a = m.M
	if R != 0 {
		goto b0
	}
	cd = c2
aF:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1479(m, Y, jy, jz, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1322(m, jB)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	jC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn1322(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	jD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1322(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	g = Y
	h = ab
	i = 636
	j = cd
	goto a
bw:
	iP = m.G5
	if l2 == iP {
		goto b1
	}
	cS = 610
	if l2 == 0 {
		r = l1
		s = cS
		goto b
	}
	iQ = m.G1
	iR = m.G10
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+36199)
	a = m.M
	r = l1
	s = cS
	goto b
b1:
	cT = b + 8
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = iT
b2:
	X = *(*int32)(unsafe.Add(a, uint32(b1)))
	if X == 0 {
		goto b3
	}
	iU = m.G5
	if X != iU {
		goto b4
	}
b3:
	cU = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if cU != 0 {
		b1 = cU
		goto b2
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	cX = b2
b5:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	cZ = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[16])))
	b4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[19])))
	iX = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b4, iX)
	a = m.M
	if aE == cY {
		goto b6
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	ac = aE
	goto aE
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cV + 1
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	cW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cW + 1
b9:
	iV = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	cX = iV
	goto b5
b6:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aG
	}
	iY = m.G13
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c1, iZ)
	a = m.M
	if i0 != 0 {
		goto ca
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	g = l1
	h = b5
	i = 632
	j = b5
	goto a
aG:
	b6 = Fn1354(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	if b6 != 0 {
		ac = b6
		goto aE
	}
	bk = 632
	goto k
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	jl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[23])))
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dl == 0 {
		goto cb
	}
	jn = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, aa, dk)
	a = m.M
	x = jn
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	dm = 636
	if x == 0 {
		bk = dm
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto aI
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	jp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jq = m.G27
	if jp == jq {
		goto cd
	}
	du = b + 8
	an = dp
	dv = -2147483647
	aL = x
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	jr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	aM = Fn1337(m, aL, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if an == 0 {
		goto X
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dy {
		goto aJ
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dz
	if dz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	if aM != 0 {
		goto cf
	}
	g = l1
	h = 0
	i = dm
	j = dA
	goto a
b0:
	i8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[23])))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if c7 == 0 {
		goto cg
	}
	ja = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, c6)
	a = m.M
	w = ja
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w != 0 {
		goto ci
	}
	cd = R
	goto aF
bZ:
	c3 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[16])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[19])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, i3, b7, i4)
	a = m.M
	if aI == 0 {
		goto cj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c4 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aa = aI
	goto aH
cj:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aK
	}
	i5 = m.G13
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, c5, i6)
	a = m.M
	if i7 != 0 {
		goto cl
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	g = l1
	h = b8
	i = 636
	j = b8
	goto a
aK:
	b9 = Fn1354(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	if b9 != 0 {
		aa = b9
		goto aH
	}
	bk = 636
	goto k
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cg:
	jb = m.Env.PyObject_GetAttr(m, R, c6)
	a = m.M
	w = jb
	goto ch
ci:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto aL
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jd = m.G27
	if jc == jd {
		goto cm
	}
	de = b + 8
	aJ = w
	df = -2147483647
	ca = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	je = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = je
	aK = Fn1337(m, aJ, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn1322(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto aM
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	if aK == cb {
		cd = cb
		goto aF
	}
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto aN
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dj
	if dj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	jf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1479(m, Y, jf, jg, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1376(m, Y, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	g = Y
	h = H
	i = 634
	j = H
	goto a
cm:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
co:
	db = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < db {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = db + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto aO
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	de = b + 4
	aJ = bh
	df = 2
	ca = bg
	goto cn
cb:
	jo = m.Env.PyObject_GetAttr(m, aa, dk)
	a = m.M
	x = jo
	goto cc
cd:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dr + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto aP
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	du = b + 4
	an = cc
	dv = 2
	aL = bi
	goto ce
cf:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto aQ
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	if aF == 0 {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if aH == 0 {
		goto Z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if aG == 0 {
		goto aa
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto aa
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	js = m.G22
	if aN == js {
		goto aR
	}
	jt = m.G21
	if aN == jt {
		goto aR
	}
	ju = m.G5
	if aN != ju {
		goto cs
	}
aR:
	jv = m.G22
	dK = base.B2i32(aN == jv)
ct:
	if dK == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL + 1
cu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dM
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	bj = m.Env.PyObject_VectorcallMethod(m, jx, b+4, int32(-2147483647), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto aS
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	if bj != 0 {
		goto cv
	}
	be = l1
	bf = 664
	goto f
cs:
	dJ = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto ct
	}
	r = l1
	s = 663
	goto b
l:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		b0 = dR
		goto h
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	b0 = dT
	goto h
cv:
	dP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto l
bX:
	jH = m.Env.PyObject_GetAttr(m, ac, dU)
	a = m.M
	f = jH
	goto bY
bQ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aT
	}
	jK = m.G13
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, d2, jL)
	a = m.M
	if jM != 0 {
		goto cw
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
aT:
	d3 = Fn1354(m, ce)
	a = m.M
	if d3 != 0 {
		I = d3
		goto az
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bR:
	jQ = m.Env.PyObject_GetAttr(m, I, d4)
	a = m.M
	u = jQ
	goto bS
aU:
	cl = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = l1
	h = cl
	i = S
	j = f
	goto a
bT:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cx
	}
	jT = m.G13
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ea, jU)
	a = m.M
	if jV == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eb = Fn1354(m, cf)
	a = m.M
	if eb == 0 {
		goto aU
	}
	ap = eb
	goto aB
bU:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ec {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ec + 1
cy:
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ed {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ed + 1
cz:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto aV
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	aQ = cg
	eg = b + 4
	aq = ch
	eh = 3
	goto bV
bW:
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j1 = m.G27
	if j0 == j1 {
		goto cA
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	et = j2
	eu = -2147483647
	ev = cT
	aR = f
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	j3 = Fn1337(m, aR, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bm == 0 {
		goto ab
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto aX
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aX:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eC != 0 {
		goto cC
	}
	eD = 0
	y = l1
	T = eD
	J = 632
	U = eD
	goto g
cA:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ep {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ep + 1
cD:
	eq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eq + 1
cE:
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto aY
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	et = bl
	eu = 2
	ev = b + 4
	aR = ci
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eC
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eE {
		eF = ck
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eE + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = j4
cF:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j7
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto ac
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eH
	if eH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cR = eF
	goto ar
by:
	kb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if -1 < kc {
		goto m
	}
	if -1 < eY {
		goto m
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if kd&1073741824 == 0 {
		goto m
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if ke&64 == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cm == 0 {
		goto cG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if eZ < 1 {
		ba = y
		W = J
		goto i
	}
	cn = cm + 16
	e0 = eZ
cH:
	kf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if kf == V {
		goto u
	}
	e1 = e0 + -1
	if e1 == 0 {
		ba = y
		W = J
		goto i
	}
	cn = cn + 4
	e0 = e1
	goto cH
m:
	kh = m.Env.PyErr_GivenExceptionMatches(m, ad, V)
	a = m.M
	cp = kh
	goto as
cG:
	co = ad
cI:
	if co == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(co)+128))
	if e2 != V {
		co = e2
		goto cI
	}
	goto u
cJ:
	kg = m.G15
	cp = base.B2i32(V == kg)
	goto as
aZ:
	a1 = g3
	a2 = 0
	hb = g4
	a3 = g5
	a4 = g6
	a5 = g7
	a6 = g8
	a7 = g9
	a8 = ha
	goto bD
c:
	g3 = A
	g4 = B
	g5 = C
	g6 = D
	g7 = E
	g8 = F
	g9 = 0
	ha = G
	goto aZ
a0:
	A = gX
	B = gY
	C = gZ
	D = 0
	E = g0
	F = g1
	G = g2
	goto c
d:
	bF = 0
	gX = aw
	gY = ax
	gZ = bF
	g0 = bF
	g1 = bF
	g2 = bF
	goto a0
a1:
	aw = 0
	ax = 642
	goto d
bA:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cK
	}
	kk = m.G13
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e7, kl)
	a = m.M
	if km == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e8 = Fn1354(m, cr)
	a = m.M
	if e8 == 0 {
		goto a1
	}
	ae = e8
	goto at
a2:
	cH = 0
	A = gV
	B = gW
	C = cH
	D = n
	E = cH
	F = cH
	G = v
	goto c
a3:
	gV = 0
	gW = 650
	goto a2
a4:
	gV = d
	gW = 651
	goto a2
e:
	gO = m.Env.PyThreadState_Get(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == 0 {
		goto a5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if lG == av {
		goto a5
	}
	lH = m.Env.PyException_SetTraceback(m, bC, av)
	a = m.M
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(gO)+88))
	*(*int32)(unsafe.Add(a, uint32(gO)+88)) = bC
	if bD == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gP {
		goto ad
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ
	if gQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ad:
	if bB == 0 {
		goto ae
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gR {
		goto ae
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gS
	if gS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	if av == 0 {
		goto af
	}
	gT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gT {
		goto af
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gU
	if gU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	aw = bE
	ax = 660
	goto d
a6:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto a7
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a7:
	if fk == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ku = m.G22
	if aT == ku {
		goto a8
	}
	kv = m.G21
	if aT == kv {
		goto a8
	}
	kw = m.G5
	if aT != kw {
		goto cL
	}
a8:
	kx = m.G22
	fp = base.B2i32(aT == kx)
cM:
	if fp == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fq {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fq + 1
cN:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ky
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	fr = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kA, b+4, int32(-2147483646), fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto a9
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	if bs != 0 {
		goto cO
	}
	aw = fr
	ax = 645
	goto d
bB:
	fb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fb {
		goto ba
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fc
	if fc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ba:
	if fa == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fd + 1
cP:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	z = m.Env.PyObject_VectorcallMethod(m, kp, b+4, int32(-2147483647), v)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto bb
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ff
	if ff != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	if z == 0 {
		br = 0
		gX = br
		gY = e9
		gZ = br
		g0 = br
		g1 = br
		g2 = v
		goto a0
	}
	kq = m.G22
	if z == kq {
		goto bc
	}
	kr = m.G21
	if z == kr {
		goto bc
	}
	ks = m.G5
	if z != ks {
		goto cQ
	}
bc:
	kt = m.G22
	fk = base.B2i32(z == kt)
	goto a6
cQ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fg <= fh {
		fk = fh
		goto a6
	}
	fi = fg
	fj = z
	goto bC
cL:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if fn <= fo {
		fp = fo
		goto cM
	}
	aw = fn
	ax = 644
	goto d
n:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kB = m.G22
	if aU == kB {
		goto bd
	}
	kC = m.G21
	if aU == kC {
		goto bd
	}
	kD = m.G5
	if aU != kD {
		goto cR
	}
bd:
	kE = m.G22
	fy = base.B2i32(aU == kE)
cS:
	if fy == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fz + 1
cT:
	fA = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[16])))
	cs = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[26])))
	kG = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cs, kG)
	a = m.M
	if aV == 0 {
		goto cU
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fB {
		d = aV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB + 1
	d = aV
be:
	fE = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[16])))
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[27])))
	kL = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kK, ct, kL)
	a = m.M
	if aW == 0 {
		goto cV
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fF {
		K = aW
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fF + 1
	K = aW
bf:
	kP = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[28])))
	kQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fJ == 0 {
		goto cW
	}
	kR = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, K, fI)
	a = m.M
	o = kR
cX:
	if o != 0 {
		goto cY
	}
	fK = 0
	A = d
	B = 651
	C = fK
	D = n
	E = K
	F = fK
	G = v
	goto c
cO:
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto n
cR:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if fw <= fx {
		fy = fx
		goto cS
	}
	aw = fw
	ax = 648
	goto d
cU:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cZ
	}
	kH = m.G13
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fC, kI)
	a = m.M
	if kJ == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fD = Fn1354(m, cs)
	a = m.M
	if fD == 0 {
		goto a3
	}
	d = fD
	goto be
cV:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c0
	}
	kM = m.G13
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, fG, kN)
	a = m.M
	if kO == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fH = Fn1354(m, ct)
	a = m.M
	if fH == 0 {
		goto a4
	}
	K = fH
	goto bf
cW:
	kS = m.Env.PyObject_GetAttr(m, K, fI)
	a = m.M
	o = kS
	goto cX
cY:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bg
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	kT = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[29])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if fO == 0 {
		goto c1
	}
	kW = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, cu, fN)
	a = m.M
	p = kW
c2:
	af = 652
	if p != 0 {
		goto c3
	}
	fP = 0
	A = d
	B = af
	C = o
	D = n
	E = fP
	F = fP
	G = v
	goto c
c1:
	kX = m.Env.PyObject_GetAttr(m, cu, fN)
	a = m.M
	p = kX
	goto c2
c3:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kY = m.G26
	if cv != kY {
		goto c4
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if fQ <= 1073741823 {
		goto c5
	}
	e = p
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lb = m.G26
	if cx != lb {
		goto c6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		k = ag
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT + 1
	lc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = lc
ah:
	if aX != 0 {
		k = aX
		goto bh
	}
	A = d
	B = af
	C = o
	D = n
	E = 0
	F = e
	G = v
	goto c
bi:
	if 1073741823 < cw {
		e = bu
		goto ag
	}
	fS = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fS
	if fS != 0 {
		e = bu
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = bu
	goto ag
c4:
	kZ = m.G24
	if cv != kZ {
		goto c7
	}
	k0 = m.G24
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+44))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bt = k2
bj:
	if bt != 0 {
		goto c8
	}
	A = d
	B = af
	C = o
	D = n
	E = p
	F = 0
	G = v
	goto c
c5:
	fR = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fR
	cw = fR
	bu = p
	goto bi
c7:
	k3 = m.G25
	if cv == k3 {
		k4 = m.G25
		k5 = *(*int32)(unsafe.Add(a, uint32(k4)+44))
		k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		bt = k6
		goto bj
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[30])))
	k9 = m.Env.PyObject_Format(m, p, k8)
	a = m.M
	bt = k9
	goto bj
c8:
	la = *(*int32)(unsafe.Add(a, uint32(p)))
	cw = la
	bu = bt
	goto bi
bh:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fW = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[31])))
	lo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = 2
	fX = lo + lp + cy
	fY = 25
	fZ = 31
	f0 = 7
	f1 = fV<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fV)>>(uint(cy)%32))&f0 | (fU<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fU)>>(uint(cy)%32))&f0)
	f2 = 4
	if f1 < f2 {
		goto c9
	}
	cz = f2
da:
	lq = *(*int32)(unsafe.Add(a, uint32(fW+192672+cz<<2)))
	l = m.Env.PyUnicode_New(m, fX, lq)
	a = m.M
	if l == 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	ah = cz >> 1
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f3&32 == 0 {
		goto db
	}
	if f3&64 != 0 {
		goto dc
	}
	f4 = 28
dd:
	bv = l + f4
de:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ah) % 32))
	if bw < fX {
		goto o
	}
	cA = int32(1) << (uint(ah) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == 0 {
		goto ai
	}
	if bw < L {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cB&32 == 0 {
		goto df
	}
	if cB&64 != 0 {
		goto dg
	}
	f5 = 28
dh:
	f6 = e + f5
di:
	if int32(uint32(cB)>>2)&7 != cA {
		goto dj
	}
	f7 = L << (uint(ah) % 32)
	if f7 == 0 {
		goto ai
	}
	base.MemoryCopy(m, bv, f6, f7)
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		bx = L
		goto bk
	}
	if bw-aZ < L {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if cD&32 == 0 {
		goto dk
	}
	if cD&64 != 0 {
		goto dl
	}
	f8 = 28
dm:
	f9 = aY + f8
dn:
	if int32(uint32(cD)>>2)&7 == cA {
		goto do
	}
	ga = 0
	lv = m.Env.PyUnicode_CopyCharacters(m, l, L, aY, ga, aZ)
	a = m.M
	if ga <= lv {
		goto aj
	}
ak:
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = d
	B = af
	C = o
	D = n
	E = k
	F = e
	G = v
	goto c
c6:
	ld = m.G24
	if cx == ld {
		le = m.G24
		lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
		lg = m.T0[lf].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lg
		goto ah
	}
	lh = m.G25
	if cx == lh {
		li = m.G25
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lk
		goto ah
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[30])))
	ln = m.Env.PyObject_Format(m, ag, lm)
	a = m.M
	aX = ln
	goto ah
c9:
	cz = f1
	goto da
db:
	lr = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = lr
	goto de
dc:
	f4 = 20
	goto dd
p:
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lC = m.G27
	if lB == lC {
		goto dp
	}
	au = d
	gr = -2147483648
	gs = b + 8
	ai = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	lD = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[32])))
	if aj != 0 {
		goto dr
	}
	gE = au
	gF = o
	gG = ai
	gH = l
ds:
	gI = 0
	g3 = gE
	g4 = 650
	g5 = gF
	g6 = n
	g7 = gI
	g8 = gI
	g9 = gG
	ha = gH
	goto aZ
o:
	ly = m.G1
	lz = m.G34
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+54868)
	a = m.M
	goto ak
df:
	ls = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f6 = ls
	goto di
dg:
	f5 = 20
	goto dh
dj:
	cC = 0
	lt = m.Env.PyUnicode_CopyCharacters(m, l, cC, e, cC, L)
	a = m.M
	if lt < cC {
		goto ak
	}
	goto ai
bk:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if by == 0 {
		goto p
	}
	if bw-by < bx {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cE&32 == 0 {
		goto dt
	}
	if cE&64 != 0 {
		goto du
	}
	gc = 28
dv:
	gd = k + gc
dw:
	if int32(uint32(cE)>>2)&7 == cA {
		goto dx
	}
	ge = 0
	lx = m.Env.PyUnicode_CopyCharacters(m, l, bx, k, ge, by)
	a = m.M
	if lx < ge {
		goto ak
	}
	goto p
dk:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	f9 = lu
	goto dn
dl:
	f8 = 20
	goto dm
aj:
	bx = aZ + L
	goto bk
do:
	gb = aZ << (uint(ah) % 32)
	if gb == 0 {
		goto aj
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(L<<(uint(ah)%32))), f9, gb)
	goto aj
dt:
	lw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gd = lw
	goto dw
du:
	gc = 20
	goto dv
dx:
	gf = by << (uint(ah) % 32)
	if gf == 0 {
		goto p
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(bx<<(uint(ah)%32))), gd, gf)
	goto p
dp:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gm {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gm + 1
dy:
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gn {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gn + 1
dz:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto bn
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gq
	if gq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bn:
	au = cF
	gr = 1
	gs = b + 4
	ai = cG
	goto dq
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	gJ = 0
	bA = m.Env.PyObject_VectorcallMethod(m, lF, b+4, int32(-2147483646), gJ)
	a = m.M
	Fn1322(m, n)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bo:
	if bA != 0 {
		goto dB
	}
	aw = gJ
	ax = 649
	goto d
dr:
	gt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gt {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt + 1
dC:
	a0 = m.Env.PyObject_Vectorcall(m, au, gs, gr, aj)
	a = m.M
	if ai == 0 {
		goto al
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto al
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gv
	if gv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto bp
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gx
	if gx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gy {
		goto bq
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gz
	if gz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto br
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
br:
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gC {
		goto bs
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gD
	if gD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	if a0 != 0 {
		goto dA
	}
	bz = 0
	gE = bz
	gF = bz
	gG = bz
	gH = bz
	goto ds
dB:
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gM {
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gN
	if gN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
bF:
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hw {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw + 1
dD:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if a9 != 0 {
		goto dE
	}
	cJ = 0
bt:
	az = cI
	aA = cJ
	cK = N
	goto bG
dE:
	hx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hx {
		cJ = a9
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hx + 1
	cJ = a9
	goto bt
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h8 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h8 + 1
dF:
	bb = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bb != 0 {
		goto dG
	}
	cO = 0
bu:
	P = cN
	Q = cO
	cP = O
	goto bJ
dG:
	h9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h9 {
		cO = bb
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h9 + 1
	cO = bb
	goto bu
j:
	ix = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = cP
	if bV == 0 {
		goto am
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		goto am
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
am:
	if P == 0 {
		goto an
	}
	iA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	if Q == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iC {
		goto ao
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iD
	if iD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == 0 {
		goto bv
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if lU == aD {
		goto bv
	}
	lV = m.Env.PyException_SetTraceback(m, bX, aD)
	a = m.M
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = bX
	if bY == 0 {
		goto ap
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		goto ap
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iF
	if iF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ap:
	if bW == 0 {
		goto aq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	if aD == 0 {
		r = q
		s = W
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iI {
		r = q
		s = W
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ
	if iJ != 0 {
		r = q
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	r = q
	s = W
	goto b
bN:
	iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iv {
		goto j
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iw
	if iw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto j
bK:
	ib = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if 0 <= ib {
		ic = ib
		goto bL
	}
	bd = 663
	goto bO
}
func Fn5305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h8, b, cZ, h9, bt, c0, b9, c1, ca, c2, ia, ib, cb, c3, cc, c4 int32
	var bu, ic, id, ie, ig, ih, c5, cd, ce, c6, ii, c7, c8, cf, am, an int32
	var ij, ik, il, im, c9, Y, c, e, da, in, cg, io, aI, db, dc, ip int32
	var iq, ir, dd, ch, de, Z, is, df, it, dg, iu, iv, s, dh, di, dj int32
	var dk, iw, ix, bv, ci, dl, dm, dn, do, aJ, dp, ao, dq, N, dr, ds int32
	var dt, du, E, dv, iy, dw, iz, dx, iA, iB, i, cj, ck, dy, iC, O int32
	var dz, iD, iE, F, dA, dB, dC, dD, dE, dF, iF, dG, dH, aa, iG, dI int32
	var dJ, iH, iI, dK, dL, dM, d, dN, iJ, dO, dP, ab, dQ, dR, dS, bw int32
	var iK, ac, dT, iL, bx, by, dU, dV, dW, dX, ap, aK, dY, dZ, d0, G int32
	var d1, d2, d3, d4, d5, d6, d7, aL, aM, iM, cl, ad, iN, d8, cm, d9 int32
	var cn, ea, iO, bz, j, k, eb, iP, ec, ed, iQ, co, iR, aN, ee, ef int32
	var iS, iT, iU, eg, cp, iV, iW, eh, ei, ej, P, iX, iY, bA, cq, ek int32
	var el, em, en, aq, aO, eo, ep, g, eq, er, es, et, eu, ev, cr, cs int32
	var bB, iZ, i0, i1, i2, ar, ew, ex, ae, ey, ez, f, ct, eA, i3, cu int32
	var i4, aP, eB, eC, i5, i6, i7, eD, cv, Q, i8, i9, bC, bD, eE, eF int32
	var eG, eH, as, aQ, eI, eJ, n, eK, eL, eM, eN, eO, eP, eQ, eR, cw int32
	var eS, ja, eT, jb, eU, jc, jd, p, eV, eW, eX, je, jf, af, eY, cx int32
	var eZ, e0, e1, e2, cy, jg, jh, o, cz, ji, jj, R, jk, jl, cA, cB int32
	var e3, e4, e5, e6, cC, aR, e7, e8, e9, aS, fa, fb, fc, fd, at, fe int32
	var ff, bE, bF, jm, jn, H, jo, fg, jp, fh, jq, jr, ag, fi, fj, js int32
	var fk, jt, fl, ju, jv, aT, I, jw, fm, jx, fn, jy, jz, l, jA, jB int32
	var cD, fo, fp, cE, jC, cF, aU, fq, fr, au, jD, fs, ft, fu, fv, ah int32
	var jE, fw, fx, fy, fz, fA, jF, bG, jG, jH, jI, jJ, J, fB, jK, jL int32
	var av, aV, fC, fD, cG, cH, fE, fF, ai, aW, bH, bI, K, fG, fH, fI int32
	var fJ, fK, fL, jM, jN, fM, q, fN, fO, fP, jO, jP, fQ, jQ, jR, fR int32
	var jS, jT, jU, S, cI, jV, jW, fS, fT, fU, fV, jX, jY, cJ, jZ, j0 int32
	var j1, fW, j2, cK, j3, j4, j5, j6, aX, fX, fY, fZ, f0, cL, f1, f2 int32
	var bJ, f3, bK, bL, bM, bN, bO, j7, bP, j8, j9, ka, f4, aj, f5, f6 int32
	var kb, kc, T, kd, f7, ke, f8, kf, kg, L, f9, ga, kh, ki, cM, cN int32
	var gb, gc, gd, ge, aY, gf, gg, cO, aZ, gh, gi, a0, gj, gk, gl, aw int32
	var bQ, gm, gn, kj, kk, kl, km, kn, ko, ax, gp, kp, kq, kr, ks, U int32
	var V, ak, al, kt, ku, gq, cP, ay, cQ, a1, t, gr, gs, gt, gu, kv int32
	var kw, kx, ky, kz, cR, gv, gw, gx, kA, bR, bS, kB, kC, kD, gy, kE int32
	var kF, kG, az, a2, kH, gz, kI, gA, kJ, kK, h, gB, gC, gD, kL, kM int32
	var kN, u, v, w, x, y, z, bT, gE, gF, gG, gH, gI, kO, kP, cS int32
	var gJ, cT, gK, gL, gM, gN, A, B, C, D, W, bU, gO, gP, gQ, aA int32
	var aB, aC, aD, kQ, gR, kR, kS, kT, gS, kU, kV, kW, kX, r, gT, gU int32
	var gV, gW, kY, kZ, k0, k1, k2, cU, gX, gY, k3, cV, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, bV, g8, g9, ha, hb, hc, hd, he, cW, hf, cX int32
	var hg, bW, hh, hi, hj, hk, k4, hl, hm, k5, hn, k6, k7, bX, cY, a3 int32
	var bY, a4, a5, a6, ho, bZ, hp, hq, hr, hs, ht, hu, k8, hv, k9, hw int32
	var la, lb, lc, hx, ld, le, lf, lg, aE, hy, hz, hA, hB, a7, a8, a9 int32
	var ba, bb, bc, aF, aG, b0, hC, hD, aH, bd, be, X, bf, bg, bh, bi int32
	var bj, b1, hE, hF, hG, hH, b2, hI, hJ, b3, hK, hL, hM, bk, bl, bm int32
	var bn, bo, bp, bq, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int32
	var b4, hZ, h0, b5, h1, h2, br, b6, lh, li, lj, b7, h3, h4, b8, h5 int32
	var h6, h7, bs int32
	var lk int64
	_, _, _ = ie, kN, lj
	h8 = m.G0
	b = h8 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cZ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h9
	lk = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lk
	if l3 == 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto h
	}
	if bt == 0 {
		goto ab
	}
	c0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto ac
	case 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu + 81760
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu + 27185
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bu+122245, b+16)
	a = m.M
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == 0 {
		goto o
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h5 {
		goto o
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h6
	if h6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
o:
	h7 = m.G1
	Fn4944(m, h7+81709, 1457, h7+3579)
	a = m.M
	bs = 0
j:
	m.G0 = b + 160
	return bs
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 == 0 {
		goto i
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < h3 {
		goto i
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = h4
	if h4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6 + 81760
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6 + 27185
	lh = m.G10
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, b6+122245, b+48)
	a = m.M
	goto h
bf:
	br = am + 2
	goto d
bg:
	br = am + 3
	goto d
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	da = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[36])))
	cg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[37])))
	io = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, in, cg, io)
	a = m.M
	if aI == e {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = db + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Z = aI
bj:
	is = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[38])))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dg == 0 {
		goto bk
	}
	iu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, Z, df)
	a = m.M
	s = iu
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	dh = 1458
	if s != 0 {
		goto bm
	}
	hC = 0
	hD = dh
bn:
	aH = 0
	bd = aH
	be = aH
	X = hC
	bf = aH
	bg = aH
	bh = aH
	bi = hD
	bj = aH
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b1 == 0 {
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hE {
		goto p
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF
	if hF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hG {
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hH
	if hH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b2 == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hI {
		goto r
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hJ
	if hJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b3 == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
s:
	hM = m.G1
	Fn4944(m, hM+81709, bi, hM+3579)
	a = m.M
	bk = bd
	bl = be
	bm = 0
	bn = bf
	bo = bg
	bp = bh
	bq = bj
bo:
	if bk == 0 {
		goto t
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hN {
		goto t
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hO
	if hO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ
	if hQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if bp == 0 {
		goto v
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hR {
		goto v
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hS
	if hS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	if bo == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if bq == 0 {
		goto x
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hV {
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hW
	if hW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
x:
	if bl == 0 {
		goto y
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hX {
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hY
	if hY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b4 == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b5 == 0 {
		bs = bm
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h1 {
		bs = bm
		goto j
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h2
	if h2 != 0 {
		bs = bm
		goto j
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bs = bm
	goto j
ad:
	c5 = (2 - l2) & 3
	if c5 == 0 {
		cf = l2
		goto bp
	}
	cd = l2
	ce = b + 80 + l2<<2
	c6 = c5
bq:
	ii = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ii == 0 {
		br = cd
		goto d
	}
	c7 = cd + 1
	c8 = c6 + -1
	if c8 != 0 {
		cd = c7
		ce = ce + 4
		c6 = c8
		goto bq
	}
	cf = c7
bp:
	if uint32(l2+1) < 3 {
		goto k
	}
	am = cf
	an = b + 80 + cf<<2
br:
	ij = *(*int32)(unsafe.Add(a, uint32(an)))
	if ij == 0 {
		br = am
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if ik != 0 {
		goto bs
	}
	br = am + 1
	goto d
bc:
	ig = m.G1
	ih = Fn5146(m, l3, c0, b+88, b+80, l2, bt, ig+81760)
	a = m.M
	if ih < 0 {
		goto h
	}
	goto ad
ab:
	if l2 != 2 {
		goto be
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = c3 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = c4 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	goto k
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = c2 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	ia = m.G1
	ib = Fn5146(m, l3, c0, b+88, b+80, l2, bt, ia+81760)
	a = m.M
	if ib < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto ad
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < c1 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = c1 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	goto ac
bs:
	il = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if il == 0 {
		goto bf
	}
	im = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if im == 0 {
		goto bg
	}
	c9 = am + 4
	if c9 != 2 {
		am = c9
		an = an + 16
		goto br
	}
	goto k
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto ae
	}
	ip = m.G13
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dc, iq)
	a = m.M
	if ir != 0 {
		goto bx
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = dd
by:
	hC = de
	hD = 1458
	goto bn
ae:
	ch = Fn4947(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	if ch != 0 {
		Z = ch
		goto bj
	}
	de = 0
	goto by
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bk:
	iv = m.Env.PyObject_GetAttr(m, Z, df)
	a = m.M
	s = iv
	goto bl
bm:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G27
	if iw == ix {
		goto bz
	}
	aJ = s
	dp = -2147483647
	ao = dk
	dq = b + 92
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	N = Fn4931(m, aJ, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	if ao == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ag:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	if N == E {
		bd = E
		be = E
		X = E
		bf = E
		bg = E
		bh = E
		bi = dh
		bj = E
		goto l
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dv
	iy = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[39])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dx == dv {
		goto bB
	}
	iA = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	i = iA
bC:
	cj = 0
	ck = 1459
	if i == cj {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dy + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	iC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if O == 0 {
		aF = cj
		aG = i
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dz + 1
bF:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[41])))
	F = m.Env.PyObject_VectorcallMethod(m, iE, b+88, int32(-2147483647), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if F != 0 {
		goto bG
	}
bD:
	aF = cj
	aG = 0
e:
	b0 = 0
	bd = N
	be = aF
	X = aG
	bf = b0
	bg = b0
	bh = b0
	bi = ck
	bj = b0
	goto l
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dl {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dl + 1
bH:
	dm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dm {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dm + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	aJ = bv
	dp = 2
	ao = ci
	dq = b + 88
	goto bA
bB:
	iB = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	i = iB
	goto bC
bG:
	iF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[42])))
	aa = m.Env.X_PyType_Lookup(m, dG, dH)
	a = m.M
	if aa == 0 {
		goto bJ
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dI != 0 {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		d = aa
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ + 1
	d = aa
al:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	iJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[43])))
	ab = m.Env.X_PyType_Lookup(m, dO, dP)
	a = m.M
	if ab == dN {
		goto bL
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+136))
	if dR != 0 {
		goto bM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ac = ab
	dT = dQ
bO:
	iL = m.G27
	if dT == iL {
		goto bP
	}
	ap = 0
	aK = ac
	dY = b + 92
	dZ = -2147483648
bQ:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	G = Fn4931(m, aK, dY, dZ)
	a = m.M
	if ap == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto B
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	if G == d5 {
		goto C
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto an
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	aL = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	cl = iM
bR:
	ad = *(*int32)(unsafe.Add(a, uint32(cl)))
	if ad == 0 {
		goto bS
	}
	iN = m.G5
	if ad != iN {
		goto bT
	}
bS:
	d8 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if d8 != 0 {
		cl = d8
		goto bR
	}
	cm = 0
	bz = cm
	j = cm
	k = cm
bU:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eb
	iP = m.G5
	if G == iP {
		goto bV
	}
	ec = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ec + 1
bW:
	cY = 0
	a3 = eb
	bY = G
	a4 = cY
	a5 = cY
	a6 = cY
bX:
	ho = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = bz
	if bZ == 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hp {
		goto D
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hq
	if hq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hr {
		goto E
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hs
	if hs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ht {
		goto F
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hu
	if hu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	k8 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[44])))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(k9)+64))
	if hw != 0 {
		goto bY
	}
	la = m.Env.PyObject_Call(m, d, hv, int32(0))
	a = m.M
	aE = la
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto ap
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aE != 0 {
		goto bZ
	}
	bd = N
	be = a3
	X = 0
	bf = G
	bg = a4
	bh = a5
	bi = ck
	bj = a6
	goto l
bK:
	dL = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, aa, F, dG)
	a = m.M
	if dL != 0 {
		d = dL
		goto al
	}
	dM = 0
	aF = dM
	aG = dM
	goto e
bJ:
	iH = m.G4
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	m.Env.PyErr_SetObject(m, iI, dH)
	a = m.M
	dK = 0
	aF = dK
	aG = dK
	goto e
f:
	bk = N
	bl = a7
	bm = a8
	bn = a9
	bo = ba
	bp = bb
	bq = bc
	goto bo
a:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	gQ = m.G1
	Fn4944(m, gQ+81709, W, gQ+3579)
	a = m.M
	Fn5254(m, aM, b+148, b+156, b+152)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aD == 0 {
		goto H
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if gR != 0 {
		goto b0
	}
	kR = m.Env.PyObject_Call(m, d, aD, int32(0))
	a = m.M
	r = kR
aq:
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto ar
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	gV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gW
	if gW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
as:
	if r == 0 {
		goto H
	}
	kY = m.G22
	if r == kY {
		goto at
	}
	kZ = m.G21
	if r == kZ {
		goto at
	}
	k0 = m.G5
	if r != k0 {
		goto b1
	}
at:
	k1 = m.G22
	cU = base.B2i32(r == k1)
b2:
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto b3
	}
	k3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, k3, aA, aB, aC)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
H:
	hg = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bz
	if bW == 0 {
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hh {
		goto I
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hi
	if hi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hj {
		goto J
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hk
	if hk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	k4 = m.G5
	hl = 0
	if k == hl {
		bX = k4
		goto K
	}
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	k5 = m.G5
	if 1073741823 < hm {
		bX = k5
		goto K
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	k6 = m.G5
	if hn != 0 {
		bX = k6
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	k7 = m.G5
	bX = k7
K:
	bd = N
	be = A
	X = hl
	bf = bX
	bg = B
	bh = C
	bi = ck
	bj = D
	goto l
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	cS = m.Env.PyObject_VectorcallMethod(m, kP, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gJ < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
L:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gN
	if cS == gN {
		A = az
		B = n
		C = f
		D = a2
		W = gB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a3 = az
	bY = cS
	a4 = n
	a5 = f
	a6 = a2
	goto bX
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bT == 0 {
		goto M
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
M:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gG
	if y == gG {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gH {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gI
	if gI != 0 {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = u
	B = v
	C = w
	D = x
	W = z
	goto a
b6:
	iZ = m.G22
	if g == iZ {
		goto av
	}
	i0 = m.G21
	if g == i0 {
		goto av
	}
	i1 = m.G5
	if g != i1 {
		goto b7
	}
av:
	i2 = m.G22
	ex = base.B2i32(g == i2)
b8:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ex != 0 {
		goto b9
	}
	if 1073741823 < ae {
		goto aw
	}
	ey = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ey
	if ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ez {
		f = Y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez + 1
	f = Y
ax:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ct
	eA = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[36])))
	cu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[46])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cu, i4)
	a = m.M
	if aP == ct {
		goto ca
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	Q = aP
cc:
	i8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i9 = m.G27
	if i8 == i9 {
		goto cd
	}
	as = 0
	aQ = Q
	eI = -2147483647
	eJ = aL
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	n = Fn4931(m, aQ, eJ, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if as == 0 {
		goto N
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto N
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if n != 0 {
		goto cf
	}
	eP = eM
cg:
	eQ = eP
	eR = 1464
ch:
	cw = 0
	u = cw
	v = cw
	w = f
	x = cw
	y = eQ
	z = eR
	goto b
O:
	bB = 0
	u = bB
	v = bB
	w = bB
	x = bB
	y = cr
	z = cs
	goto b
az:
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G27
	if iX == iY {
		goto ci
	}
	aq = 0
	aO = P
	eo = aL
	ep = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	g = Fn4931(m, aO, eo, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if aq == 0 {
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
P:
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	ev = 1463
	if g != 0 {
		goto b6
	}
	cr = eu
	cs = ev
	goto O
C:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = 0
	aG = eh
	goto e
bL:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto C
bM:
	bw = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, ab, F, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	if bw == 0 {
		goto C
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ac = bw
	dT = iK
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dU + 1
ck:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dV {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dV + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	ap = bx
	aK = by
	dY = b + 88
	dZ = 1
	goto bQ
bT:
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d9 + 1
cm:
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ea + 1
cn:
	iO = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bz = ad
	j = cn
	k = iO
	goto bU
bV:
	ed = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[36])))
	co = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[47])))
	iR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, co, iR)
	a = m.M
	if aN == 0 {
		goto co
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	P = aN
	goto az
co:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aD
	}
	iS = m.G13
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, ef, iT)
	a = m.M
	if iU != 0 {
		goto cq
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eg
	cr = eg
	cs = 1463
	goto O
aD:
	cp = Fn4947(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	if cp != 0 {
		P = cp
		goto az
	}
	cr = 0
	cs = 1463
	goto O
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aB:
	aF = 0
	aG = eh
	goto e
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ek {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ek + 1
cr:
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	aq = cq
	aO = bA
	eo = b + 88
	ep = 2
	goto cj
b7:
	ar = 0
	ew = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ew < ar {
		u = ar
		v = ar
		w = ar
		x = ar
		y = ar
		z = ev
		goto b
	}
	ex = ew
	goto b8
b9:
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	if ae == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	f = g
	goto ax
cf:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eS
	ja = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[48])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eU == eS {
		goto ct
	}
	jc = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	p = jc
cu:
	eV = 1466
	if p != 0 {
		goto cv
	}
	eW = 0
	A = eW
	B = n
	C = f
	D = eW
	W = eV
	goto a
ca:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto aF
	}
	i5 = m.G13
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eC, i6)
	a = m.M
	if i7 != 0 {
		goto cw
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eP = eD
	goto cg
aF:
	cv = Fn4947(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cv
	if cv != 0 {
		Q = cv
		goto cc
	}
	eQ = 0
	eR = 1464
	goto ch
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cd:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eE {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eE + 1
cx:
	eF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	as = bC
	aQ = bD
	eI = 2
	eJ = b + 88
	goto ce
ct:
	jd = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	p = jd
	goto cu
cv:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	af = m.Env.PyObject_VectorcallMethod(m, jf, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if eY < 1073741824 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
R:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e2
	if af != 0 {
		goto cB
	}
	A = e2
	B = n
	C = f
	D = 0
	W = eV
	goto a
cA:
	cx = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e0 = cx
cD:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto R
cC:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ
	goto cD
cB:
	cy = 1466
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[42])))
	o = Fn5264(m, af, jh)
	a = m.M
	if o != 0 {
		goto cE
	}
	bJ = 0
S:
	f3 = 0
	u = f3
	v = n
	w = f
	x = f3
	y = bJ
	z = cy
	goto b
aH:
	kH = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[39])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gA == 0 {
		goto cF
	}
	kJ = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	h = kJ
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gB = 1475
	if h == 0 {
		A = az
		B = n
		C = f
		D = a2
		W = gB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
cH:
	if az != 0 {
		goto b4
	}
	gD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gD + 84287
	kL = m.G41
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, gD+8717, b)
	a = m.M
	u = 0
	v = n
	w = f
	x = a2
	y = h
	z = 1475
	goto b
c:
	Fn4894(m, ak)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4894(m, kt)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, ku)
	a = m.M
	gq = m.G1
	Fn4944(m, gq+81709, al, gq+3579)
	a = m.M
	Fn5254(m, bE, b+156, b+152, b+148)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cQ
	a1 = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if a1 == 0 {
		bS = ay
		goto T
	}
	t = Fn4980(m, o, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	gr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gr {
		goto aI
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gs
	if gs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aJ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	if t == 0 {
		bS = ay
		goto T
	}
	kv = m.G22
	if t == kv {
		goto aK
	}
	kw = m.G21
	if t == kw {
		goto aK
	}
	kx = m.G5
	if t != kx {
		goto cI
	}
aK:
	ky = m.G22
	cR = base.B2i32(t == ky)
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	if cR < gx {
		bS = ay
		goto T
	}
	if cR != 0 {
		goto cK
	}
	kA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, kA, cP, ay, cQ)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	bS = bR
T:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5258(m, bE, kB, kC, kD)
	a = m.M
	u = U
	v = n
	w = f
	x = V
	y = bS
	z = cy
	goto b
m:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4894(m, j7)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	Fn4894(m, bN)
	a = m.M
	Fn4894(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	Fn4894(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	j8 = m.G11
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = Fn5256(m, bF, j9)
	a = m.M
	if ka != 0 {
		goto cL
	}
	gp = 1468
cM:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5258(m, bF, kp, kq, kr)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(b)+156))
	U = bP
	V = 0
	ak = ks
	al = gp
	goto c
n:
	bM = bK
	bN = 0
	bO = bL
	goto m
aM:
	bK = 0
	bL = at
	goto n
cE:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[43])))
	R = Fn5264(m, af, jj)
	a = m.M
	if R == cz {
		goto aN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jl = m.G27
	if jk == jl {
		goto cN
	}
	cC = cz
	aR = R
	e7 = aL
	e8 = -2147483648
cO:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	aS = Fn4931(m, aR, e7, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	Fn4894(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if aS == 0 {
		goto aN
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto aP
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aP:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, bE, b+144, b+140, b+136)
	a = m.M
	bF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, bF, b+132, b+128, b+124)
	a = m.M
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[50])))
	H = Fn4925(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		goto aM
	}
	jo = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[51])))
	jp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fh == 0 {
		goto cP
	}
	jq = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, H, fg)
	a = m.M
	ag = jq
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	if ag == 0 {
		bK = H
		bL = at
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fi {
		goto aR
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fj
	if fj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	js = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[52])))
	jt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fl == 0 {
		goto cR
	}
	ju = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, f, fk)
	a = m.M
	aT = ju
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	if aT == 0 {
		goto aM
	}
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		bK = aT
		bL = at
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aT
	jw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[53])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fn == 0 {
		goto cT
	}
	jy = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	l = jy
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	if l != 0 {
		goto cV
	}
	bM = 0
	bN = I
	bO = at
	goto m
aN:
	cL = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f1 {
		bJ = cL
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f2
	if f2 != 0 {
		bJ = cL
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bJ = cL
	goto S
cN:
	cA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e3 + 1
cW:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < e4 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = e4 + 1
cX:
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		goto aS
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e6
	if e6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	cC = cB
	aR = cA
	e7 = b + 88
	e8 = 1
	goto cO
cP:
	jr = m.Env.PyObject_GetAttr(m, H, fg)
	a = m.M
	ag = jr
	goto cQ
cR:
	jv = m.Env.PyObject_GetAttr(m, f, fk)
	a = m.M
	aT = jv
	goto cS
cT:
	jz = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	l = jz
	goto cU
cV:
	jA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jB = m.G29
	if jA != jB {
		goto cY
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		fp = cD
		goto cZ
	}
	fo = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fo
	fp = fo
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	cF = fp
	aU = l
c0:
	if 1073741823 < cF {
		goto aT
	}
	fq = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aT:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fr
	au = m.Env.PyNumber_Add(m, I, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	if au != 0 {
		goto c1
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bM = fr
	bN = I
	bO = jD
	goto m
cY:
	cE = m.Env.PySequence_Tuple(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	if cE == 0 {
		bM = l
		bN = I
		bO = at
		goto m
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = jC
	aU = cE
	goto c0
c1:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aU
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	fu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fu {
		goto aV
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fv
	if fv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	ah = Fn4980(m, ag, au)
	a = m.M
	if ah == 0 {
		jE = *(*int32)(unsafe.Add(a, uint32(b)+148))
		bK = jE
		bL = 0
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fz {
		goto aX
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fA
	if fA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4894(m, jF)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	jG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn4894(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	jH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4894(m, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[54])))
	J = Fn4925(m, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	fB = 1471
	if J == 0 {
		U = 0
		V = ah
		ak = fy
		al = fB
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jL = m.G27
	if jK == jL {
		goto c2
	}
	ai = J
	aW = 0
	bH = -2147483646
	bI = aL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	K = Fn4931(m, ai, bI, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	Fn4894(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fG {
		goto aY
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fH
	if fH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aY:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fI
	if K != 0 {
		goto c3
	}
	U = fI
	V = ah
	ak = 0
	al = fB
	goto c
c2:
	av = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fC {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fC + 1
c4:
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	cG = 3
	cH = b + 88
	fE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fE {
		ai = av
		aW = aV
		bH = cG
		bI = cH
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fF
	if fF != 0 {
		ai = av
		aW = aV
		bH = cG
		bI = cH
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ai = av
	aW = aV
	bH = cG
	bI = cH
	goto U
c3:
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fJ {
		goto aZ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fK
	if fK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fL + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fM = 0
	q = m.Env.PyObject_VectorcallMethod(m, jN, b+88, int32(-2147483646), fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto a0
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if q == 0 {
		U = 0
		V = K
		ak = fM
		al = 1472
		goto c
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fP
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[56])))
	if jP == fP {
		goto a1
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jQ = m.G9
	jR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[57])))
	if fQ == jQ {
		goto c7
	}
	jS = m.G33
	if fQ != jS {
		goto c8
	}
c7:
	jT = Fn4930(m, q, fR)
	a = m.M
	S = jT
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	cI = 1473
	if S == 0 {
		fW = cI
		goto a2
	}
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[58])))
	fS = Fn5306(m, S, jW)
	a = m.M
	if fS < 0 {
		U = q
		V = K
		ak = S
		al = cI
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fV
	if fS != 0 {
		goto a1
	}
	jX = m.G55
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	cJ = 0
	Fn4979(m, jY, cJ, cJ, cJ)
	a = m.M
	U = q
	V = K
	ak = fV
	al = cI
	goto c
da:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4894(m, j2)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4894(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4894(m, j4)
	a = m.M
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[44])))
	aX = Fn4980(m, o, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a4:
	if aX == 0 {
		u = q
		v = n
		w = f
		x = K
		y = cK
		z = cy
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fZ {
		goto a5
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f0
	if f0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	az = q
	a2 = K
	goto aH
a2:
	U = q
	V = K
	ak = 0
	al = fW
	goto c
a1:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[59])))
	j1 = m.Env.PyObject_SetItem(m, q, j0, N)
	a = m.M
	if -1 < j1 {
		goto da
	}
	fW = 1474
	goto a2
c8:
	jU = m.Env.PyObject_GetItem(m, q, fR)
	a = m.M
	S = jU
	goto c9
cL:
	f4 = m.G1
	Fn4944(m, f4+81709, 1468, f4+3579)
	a = m.M
	Fn5254(m, bF, b+152, b+148, b+156)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = f5 + 1
db:
	f6 = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[60])))
	T = Fn4925(m, kc)
	a = m.M
	if T == f6 {
		aw = f6
		goto g
	}
	kd = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[61])))
	ke = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if f8 == 0 {
		goto dc
	}
	kf = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, T, f7)
	a = m.M
	L = kf
dd:
	if L != 0 {
		goto de
	}
	aw = T
g:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn4894(m, aw)
	a = m.M
	Fn5257(m, bQ, b+108, b+104, b+100)
	a = m.M
	Fn5254(m, bQ, b+120, b+116, b+112)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gm {
		goto a6
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gn
	if gn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5258(m, bQ, kj, kk, kl)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4969(m, bQ, km, kn, ko)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	gp = 1470
	goto cM
dc:
	kg = m.Env.PyObject_GetAttr(m, T, f7)
	a = m.M
	L = kg
	goto dd
de:
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	kh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ki = m.G27
	if kh == ki {
		goto df
	}
	aY = L
	gf = -2147483647
	gg = aL
	cO = 0
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	aZ = Fn4931(m, aY, gg, gf)
	a = m.M
	Fn4894(m, cO)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gh {
		goto a8
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gi
	if gi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a8:
	a0 = 0
	if aZ == a0 {
		aw = a0
		goto g
	}
	gj = 0
	Fn4979(m, aZ, gj, gj, aj)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gk {
		aw = a0
		goto g
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	if gl != 0 {
		aw = a0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aw = a0
	goto g
df:
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gb {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gb + 1
dh:
	gc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gc + 1
di:
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gd {
		goto a9
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ge
	if ge != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	aY = cM
	gf = 2
	gg = b + 88
	cO = cN
	goto dg
cK:
	Fn4894(m, cP)
	a = m.M
	Fn4894(m, ay)
	a = m.M
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gy
	Fn4894(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gy
	kE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5258(m, bE, kE, kF, kG)
	a = m.M
	az = U
	a2 = V
	goto aH
cI:
	kz = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cR = kz
	goto cJ
cF:
	kK = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	h = kK
	goto cG
b5:
	cT = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gL = cT
dk:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto L
dj:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK
	goto dk
b0:
	kS = m.G1
	kT = m.Env.Py_EnterRecursiveCall(m, kS+12537)
	a = m.M
	if kT != 0 {
		goto ba
	}
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, d, aD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gS != 0 {
		r = gS
		goto aq
	}
	kU = m.Env.PyErr_Occurred(m)
	a = m.M
	if kU != 0 {
		goto ba
	}
	kV = m.G1
	kW = m.G16
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	m.Env.PyErr_SetString(m, kX, kV+50997)
	a = m.M
ba:
	r = 0
	goto aq
b1:
	k2 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	cU = k2
	goto b2
b3:
	if aA == 0 {
		goto V
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto V
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g0
	if g0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g1
	if aB == g1 {
		goto W
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g2 {
		goto W
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g3
	if g3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g4
	if aC == g4 {
		goto X
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto X
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bz
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g8
	if bV == g8 {
		goto Y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g9 {
		goto Y
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ha
	if ha != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	if j == 0 {
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hb {
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hc
	if hc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	if k == 0 {
		goto aa
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto aa
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cW = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if !(hf <= 1073741823) {
		a7 = A
		a8 = cW
		a9 = cW
		ba = B
		bb = C
		bc = D
		goto f
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = hf + 1
	a7 = A
	a8 = cX
	a9 = cX
	ba = B
	bb = C
	bc = D
	goto f
bY:
	lb = m.G1
	lc = m.Env.Py_EnterRecursiveCall(m, lb+12537)
	a = m.M
	if lc != 0 {
		goto bb
	}
	hx = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, d, hv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hx != 0 {
		aE = hx
		goto ao
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		goto bb
	}
	le = m.G1
	lf = m.G16
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	m.Env.PyErr_SetString(m, lg, le+50997)
	a = m.M
bb:
	aE = 0
	goto ao
bZ:
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		a7 = a3
		a8 = bY
		a9 = G
		ba = a4
		bb = a5
		bc = a6
		goto f
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		a7 = a3
		a8 = bY
		a9 = G
		ba = a4
		bb = a5
		bc = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	a7 = a3
	a8 = bY
	a9 = G
	ba = a4
	bb = a5
	bc = a6
	goto f
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, ja, b, dl, bJ, dm, cn, dn, co, do, cp, dp, jb, jc, cq, dq int32
	var cr, dr, cs, ds, bK, jd, je, jf, jg, jh, dt, du, ct, cu, ji, cv int32
	var cw, aI, aJ, jj, jk, jl, jm, dv, aK, v, F, al, jn, dw, jo, dx int32
	var jp, jq, G, cx, jr, dy, js, dz, jt, ju, dA, jv, jw, jx, jy, dB int32
	var dC, cy, dD, dE, d, dF, dG, jz, jA, jB, jC, dH, dI, cz, dJ, a2 int32
	var af, dK, dL, jD, bL, dM, dN, c, dO, dP, dQ, dR, jE, cA, jF, a3 int32
	var dS, dT, jG, jH, jI, bM, cB, cC, ag, jJ, dU, jK, dV, jL, jM, am int32
	var cD, cE, jN, dW, jO, dX, jP, jQ, H, jR, dY, jS, dZ, jT, jU, aL int32
	var cF, d0, d1, jV, jW, bN, bO, d2, d3, d4, d5, aM, d6, a4, d7, e int32
	var d8, d9, ea, eb, ec, ed, ee, ef, cG, eg, jX, eh, jY, ei, jZ, j0 int32
	var I, j1, ej, j2, ek, j3, j4, an, el, em, en, j5, cH, j6, a5, eo int32
	var ep, j7, j8, j9, eq, aN, er, es, et, eu, ka, ev, kb, ew, kc, kd int32
	var J, ex, ke, ey, kf, ez, kg, kh, bP, eA, eB, eC, bQ, ki, cI, ao int32
	var kj, eD, cJ, eE, cK, eF, kk, aO, K, L, eG, kl, cL, km, a6, eH int32
	var eI, kn, ko, kp, eJ, N, kq, eK, kr, eL, ks, kt, w, eM, eN, eO int32
	var ku, eP, kv, eQ, kw, kx, o, ky, eR, kz, eS, kA, kB, O, kC, eT int32
	var kD, eU, kE, kF, x, eV, eW, kG, kH, bR, cM, eX, eY, eZ, e0, a7 int32
	var y, e1, e2, kI, ah, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, cN, bS, fg, fh, fi, fj, fk, fl, fm, cO, fn, fo, fp, fq int32
	var z, A, B, bT, fr, fs, P, C, Q, ft, bU, fu, fv, fw, bV, fx int32
	var fy, fz, fA, fB, fC, fD, fE, kJ, ap, ai, kK, fF, kL, kM, kN, kO int32
	var kP, cP, fG, fH, cQ, kQ, fI, cR, fJ, kR, kS, cS, fK, aq, fL, fM int32
	var kT, cT, kU, a8, fN, fO, kV, kW, kX, fP, R, kY, fQ, kZ, fR, k0 int32
	var k1, S, fS, fT, k2, k3, cU, cV, fU, fV, fW, fX, a9, aP, fY, fZ int32
	var ba, f0, f1, f2, f3, bb, f4, f5, f6, D, bc, bW, f7, f8, f9, T int32
	var ga, k4, gb, gc, gd, cW, ge, bd, gf, cX, gg, gh, be, bf, gi, gj int32
	var gk, bX, gl, gm, gn, gp, gq, gr, aQ, bY, bZ, k5, k6, b0, gs, gt int32
	var gu, gv, gw, gx, cY, aR, gy, b1, gz, gA, gB, gC, cZ, gD, gE, f int32
	var gF, k7, c0, k8, bg, gG, gH, gI, k9, la, lb, gJ, b2, lc, bh, c1 int32
	var gK, gL, gM, gN, gO, ld, le, gP, c2, gQ, gR, g, lf, gS, lg, gT int32
	var lh, li, U, b3, c3, lj, gU, lk, gV, ll, lm, p, gW, gX, ln, bi int32
	var lo, lp, c4, lq, lr, ls, V, lt, lu, lv, lw, lx, c5, gY, gZ, g0 int32
	var ly, bj, g1, g2, g3, g4, g5, lz, c6, lA, bk, g6, g7, lB, lC, lD int32
	var g8, c7, g9, lE, c8, lF, bl, ha, hb, lG, lH, lI, hc, W, lJ, hd int32
	var lK, he, lL, lM, r, hf, c9, hg, hh, lN, hi, lO, hj, lP, lQ, aj int32
	var hk, hl, lR, hm, lS, hn, lT, lU, X, lV, ho, lW, hp, lX, lY, b4 int32
	var hq, hr, lZ, l4, da, db, hs, ht, hu, hv, ar, aS, hw, hx, l5, bm int32
	var hy, l6, hz, hA, hB, hC, dc, hD, hE, dd, hF, hG, hH, hI, hJ, de int32
	var hK, hL, hM, as, l7, hN, l8, hO, l9, ma, q, hP, bn, hQ, hR, mb int32
	var hS, mc, hT, md, me, b5, mf, hU, mg, hV, mh, mi, Y, hW, mj, hX int32
	var mk, hY, ml, mm, at, hZ, h0, mn, mo, b6, df, h1, h2, h3, h4, aT int32
	var h5, h6, h7, mp, au, h8, mq, b7, h9, ia, dg, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, b8, dh, mr, ms, mt, ip, di, bo int32
	var bp, bq, br, bs, mu, mv, mw, mx, iq, ir, is, it, my, mz, mA, iu int32
	var bt, bu, bv, bw, bx, iv, iw, b9, ca, cb, cc, h, i, j, k, l int32
	var n, av, aw, ax, ay, az, aA, aB, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var ix, Z, s, aa, ab, ac, ad, t, ak, ae, u, cd, iy, iz, ce, iA int32
	var iB, cf, iC, iD, iE, iF, iG, iH, iI, iJ, iK, dj, by, bz, bA, bB int32
	var bC, bD, bE, bF, iL, iM, aC, aD, E, aE, aF, aG, aH, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, cg, iX, iY, ch, iZ, i0, ci, i1, i2 int32
	var bG, cj, mB, mC, mD, ck, i3, i4, cl, i5, i6, cm, i7, i8, i9, bH int32
	var bI int32
	var mE, mF int64
	_, _, _ = jf, k6, mD
	dk = 0
	ja = m.G0
	b = ja - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dl = m.G1
	mE = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mF
	if l3 == dk {
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto j
	}
	if bJ == 0 {
		goto ai
	}
	dm = l1 + l2<<2
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK + 18069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK + 27185
	jd = m.G10
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bK+122245, b)
	a = m.M
k:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cl == 0 {
		goto r
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i5 {
		goto r
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = i6
	if i6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
r:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cm == 0 {
		goto s
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i7 {
		goto s
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i8
	if i8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
s:
	i9 = m.G1
	Fn4944(m, i9+18018, 2606, i9+3579)
	a = m.M
	bH = 0
	bI = b
l:
	m.G0 = bI + 128
	return bH
j:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ck == 0 {
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i3 {
		goto k
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = i4
	if i4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj + 18069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj + 27185
	mB = m.G10
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, cj+122245, b+32)
	a = m.M
	goto j
bx:
	bG = aJ + 2
	goto f
by:
	bG = aJ + 3
	goto f
bz:
	bG = l2 + cu
	goto f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	jn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[64])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if dx == al {
		goto bA
	}
	jp = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, F, dw)
	a = m.M
	G = jp
bB:
	if G != 0 {
		goto bC
	}
	cx = 0
	b9 = cx
	ca = cx
	cb = cx
	cc = 2610
t:
	h = b9
	i = ca
	j = cb
	k = 0
	l = 0
	n = cc
a:
	av = h
	aw = i
	ax = j
	ay = k
	az = l
	aA = n
	aB = 0
c:
	aU = av
	aV = 0
	aW = aw
	aX = ax
	aY = ay
	aZ = az
	a0 = aA
	a1 = aB
g:
	ix = 0
	Z = aU
	s = aV
	aa = aW
	ab = aX
	ac = aY
	ad = aZ
	t = ix
	ak = a0
	ae = a1
	u = ix
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cd == 0 {
		goto u
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iy {
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iz
	if iz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
u:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ce == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	if s == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if u == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	iK = m.G1
	Fn4944(m, iK+18018, ak, iK+3579)
	a = m.M
	dj = 0
	if aa == dj {
		aC = Z
		aD = dj
		E = b
		aE = ab
		aF = ac
		aG = ad
		aH = ae
		goto A
	}
	by = Z
	bz = dj
	bA = b
	bB = aa
	bC = ab
	bD = ac
	bE = ad
	bF = ae
al:
	iL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iL {
		aC = by
		aD = bz
		E = bA
		aE = bC
		aF = bD
		aG = bE
		aH = bF
		goto A
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM
	if iM != 0 {
		aC = by
		aD = bz
		E = bA
		aE = bC
		aF = bD
		aG = bE
		aH = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aC = by
	aD = bz
	E = bA
	aE = bC
	aF = bD
	aG = bE
	aH = bF
A:
	if aC == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iN {
		goto B
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iO
	if iO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	if aE == 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	if aF == 0 {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iR {
		goto D
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iS
	if iS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	if aG == 0 {
		goto E
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iT {
		goto E
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iU
	if iU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto F
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	cg = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cg == 0 {
		goto G
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iX {
		goto G
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iY
	if iY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
G:
	ch = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if ch == 0 {
		goto H
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iZ {
		goto H
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = i0
	if i0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
H:
	ci = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if ci == 0 {
		bH = aD
		bI = E
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < i1 {
		bH = aD
		bI = E
		goto l
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i2
	if i2 != 0 {
		bH = aD
		bI = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	bH = aD
	bI = E
	goto l
am:
	dt = 3
	du = l2 & dt
	if du == dt {
		cw = l2
		goto bD
	}
	ct = b + 64 + l2<<2
	cu = 0
bE:
	ji = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ji == 0 {
		goto bz
	}
	cv = cu + 1
	if du^cv != 3 {
		ct = ct + 4
		cu = cv
		goto bE
	}
	cw = l2 + cv
bD:
	if uint32(l2) < 3 {
		goto m
	}
	aI = b + 64 + cw<<2
	aJ = cw
bF:
	jj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if jj == 0 {
		bG = aJ
		goto f
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if jk != 0 {
		goto bG
	}
	bG = aJ + 1
	goto f
bu:
	jg = m.G1
	jh = Fn5146(m, l3, dm, b+80, b+64, l2, bJ, jg+18069)
	a = m.M
	if jh < 0 {
		goto j
	}
	goto am
ai:
	if l2 != 3 {
		goto bw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dr {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dr + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ds {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ds + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	goto m
aj:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dp {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dp + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	jb = m.G1
	jc = Fn5146(m, l3, dm, b+80, b+64, l2, bJ, jb+18069)
	a = m.M
	if jc < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto am
ak:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = do + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	goto aj
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	goto ak
bG:
	jl = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if jl == 0 {
		goto bx
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if jm == 0 {
		goto by
	}
	dv = aJ + 4
	if dv != 3 {
		aI = aI + 16
		aJ = dv
		goto bF
	}
	goto m
bA:
	jq = m.Env.PyObject_GetAttr(m, F, dw)
	a = m.M
	G = jq
	goto bB
bC:
	jr = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[65])))
	js = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(js)+64))
	if dz == 0 {
		goto bN
	}
	jt = m.G1
	ju = m.Env.Py_EnterRecursiveCall(m, jt+12537)
	a = m.M
	if ju != 0 {
		goto an
	}
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, G, dy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dA != 0 {
		d = dA
		goto ao
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv != 0 {
		goto an
	}
	jw = m.G1
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+50997)
	a = m.M
an:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	dD = dB
bO:
	dE = 0
	bt = dE
	bu = G
	bv = dE
	bw = dD
	bx = 2610
ap:
	iv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iv {
		b9 = bt
		ca = bv
		cb = bw
		cc = bx
		goto t
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iw
	if iw != 0 {
		b9 = bt
		ca = bv
		cb = bw
		cc = bx
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	b9 = bt
	ca = bv
	cb = bw
	cc = bx
	goto t
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jz = m.G22
	if aK == jz {
		goto ar
	}
	jA = m.G21
	if aK == jA {
		goto ar
	}
	jB = m.G5
	if aK != jB {
		goto bP
	}
ar:
	jC = m.G22
	dJ = base.B2i32(aK == jC)
bQ:
	if dJ != 0 {
		goto bR
	}
	a2 = 0
	bo = a2
	bp = a2
	bq = a2
	br = a2
	bs = a2
bS:
	mu = m.G22
	if d == mu {
		goto as
	}
	mv = m.G21
	if d == mv {
		goto as
	}
	mw = m.G5
	if d != mw {
		goto bT
	}
as:
	mx = m.G22
	is = base.B2i32(d == mx)
bU:
	if is == 0 {
		goto at
	}
	it = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[59])))
	mA = m.Env.PyObject_SetItem(m, F, mz, d)
	a = m.M
	if it <= mA {
		goto at
	}
	aU = bo
	aV = it
	aW = d
	aX = bp
	aY = bq
	aZ = br
	a0 = 2650
	a1 = bs
	goto g
bN:
	dC = 0
	cy = m.Env.PyObject_Call(m, G, dy, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cy
	if cy != 0 {
		d = cy
		goto ao
	}
	dD = dC
	goto bO
bP:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bQ
	}
	cz = 0
	h = dH
	i = d
	j = cz
	k = cz
	l = cz
	n = 2611
	goto a
bR:
	af = m.Env.PySequence_List(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	dK = 0
	if af == dK {
		goto au
	}
	dL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if dL == 0 {
		goto bV
	}
	jD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(jD+dL<<2+-4)))
	dM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dM {
		c = bL
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dM + 1
	c = bL
av:
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aw:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	dR = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[36])))
	cA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[66])))
	jF = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cA, jF)
	a = m.M
	if a3 == dQ {
		goto bW
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	ag = a3
bY:
	jJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[67])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dV == 0 {
		goto bZ
	}
	jL = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	am = jL
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	cD = 2613
	cE = 0
	if am == cE {
		goto ax
	}
	jN = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[68])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dX == 0 {
		goto b1
	}
	jP = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	H = jP
b2:
	if H == 0 {
		goto ax
	}
	jR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[69])))
	jS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if dZ == 0 {
		goto b3
	}
	jT = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, H, dY)
	a = m.M
	aL = jT
b4:
	if aL != 0 {
		goto b5
	}
	cF = 0
	aU = c
	aV = H
	aW = d
	aX = cE
	aY = cF
	aZ = cF
	a0 = cD
	a1 = cF
	goto g
au:
	di = 0
	h = di
	i = d
	j = dK
	k = di
	l = di
	n = 2612
	goto a
bV:
	dN = Fn5144(m, af, -1)
	a = m.M
	if dN == 0 {
		goto au
	}
	c = dN
	goto av
bW:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ay
	}
	jG = m.G13
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, dT, jH)
	a = m.M
	if jI != 0 {
		goto b6
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	h = c
	i = d
	j = bM
	k = bM
	l = bM
	n = 2613
	goto a
ay:
	cB = Fn4947(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	if cB != 0 {
		ag = cB
		goto bY
	}
	cC = 0
	h = c
	i = d
	j = cC
	k = cC
	l = cC
	n = 2613
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	jM = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	am = jM
	goto b0
ax:
	ip = 0
	h = c
	i = d
	j = cE
	k = ip
	l = ip
	n = cD
	goto a
b1:
	jQ = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	H = jQ
	goto b2
b3:
	jU = m.Env.PyObject_GetAttr(m, H, dY)
	a = m.M
	aL = jU
	goto b4
b5:
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto az
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	jV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jW = m.G27
	if jV == jW {
		goto b7
	}
	aM = 0
	d6 = b + 84
	a4 = ag
	d7 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	e = Fn4931(m, a4, d6, d7)
	a = m.M
	if aM == 0 {
		goto I
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		goto I
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d9
	if d9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ec {
		goto aB
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed
	if ed != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ee {
		goto aC
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ef
	if ef != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	if e != 0 {
		goto b9
	}
	eg = 0
	h = c
	i = d
	j = eg
	k = cG
	l = eg
	n = cD
	goto a
b7:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d2 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d2 + 1
ca:
	d3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = d3 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	aM = bN
	d6 = b + 80
	a4 = bO
	d7 = 3
	goto b8
b9:
	jX = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[68])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if ei == 0 {
		goto cc
	}
	jZ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	I = jZ
cd:
	if I == 0 {
		goto J
	}
	j1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[70])))
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if ek == 0 {
		goto ce
	}
	j3 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, I, ej)
	a = m.M
	an = j3
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an != 0 {
		goto cg
	}
	bt = c
	bu = I
	bv = d
	bw = e
	bx = 2615
	goto ap
cc:
	j0 = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	I = j0
	goto cd
J:
	h = c
	i = d
	j = e
	k = cG
	l = 0
	n = 2615
	goto a
ce:
	j4 = m.Env.PyObject_GetAttr(m, I, ej)
	a = m.M
	an = j4
	goto cf
cg:
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		goto aE
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	if em != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	en = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[36])))
	cH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[71])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cH, j6)
	a = m.M
	if a5 == 0 {
		goto ch
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		aN = a5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eo + 1
	aN = a5
aF:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto aG
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aH:
	if an == aN {
		goto ci
	}
	ka = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[68])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if ew == 0 {
		goto cj
	}
	kc = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	J = kc
ck:
	if J != 0 {
		goto cl
	}
	ex = 0
	h = c
	i = d
	j = e
	k = ex
	l = ex
	n = 2616
	goto a
ch:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cm
	}
	j7 = m.G13
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ep, j8)
	a = m.M
	if j9 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eq = Fn4947(m, cH)
	a = m.M
	if eq == 0 {
		goto J
	}
	aN = eq
	goto aF
h:
	gF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[36])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[71])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, k7, c0, k8)
	a = m.M
	if bg == 0 {
		goto cn
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gG < 1073741824 {
		goto co
	}
	if f == bg {
		goto K
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gO + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	gP = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, le, b+80, int32(-2147483646), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	gQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gQ {
		goto aJ
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gR
	if gR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if c2 != 0 {
		g = c2
		goto L
	}
	av = c
	aw = d
	ax = e
	ay = f
	az = 0
	aA = 2631
	aB = gP
	goto c
ci:
	eC = b + 84
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cI = ki
cq:
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ao == 0 {
		goto cr
	}
	kj = m.G5
	if ao != kj {
		goto cs
	}
cr:
	eD = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if eD != 0 {
		cI = eD
		goto cq
	}
	cJ = 0
	aO = cJ
	K = cJ
	L = cJ
ct:
	eG = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[36])))
	cL = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[72])))
	km = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cL, km)
	a = m.M
	if a6 == 0 {
		goto cu
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eH {
		N = a6
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eH + 1
	N = a6
aK:
	kq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[73])))
	kr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if eL == 0 {
		goto cv
	}
	ks = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, N, eK)
	a = m.M
	w = ks
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	eM = 2622
	if w != 0 {
		goto cx
	}
	z = N
	A = eM
	B = 0
d:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bT == 0 {
		P = z
		C = A
		Q = B
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fr {
		P = z
		C = A
		Q = B
		goto i
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fs
	if fs != 0 {
		P = z
		C = A
		Q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	P = z
	C = A
	Q = B
i:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bU == ft {
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
M:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fw
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV == fw {
		goto N
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fx {
		goto N
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fy
	if fy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
N:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fz
	if Q == fz {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if P == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fE = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	kJ = m.G11
	if fE == 0 {
		aR = C
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if ap == ai {
		goto Q
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kK)+84))
	if fF&67108864 == 0 {
		goto cy
	}
	kL = Fn5253(m, ap, ai)
	a = m.M
	cS = kL
aL:
	if cS == 0 {
		aR = C
		goto n
	}
Q:
	fK = m.G1
	Fn4944(m, fK+18018, C, fK+3579)
	a = m.M
	Fn5254(m, bQ, b+120, b+116, b+124)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fL {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL + 1
cz:
	fM = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[36])))
	cT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[60])))
	kU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cT, kU)
	a = m.M
	if a8 == 0 {
		goto cA
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fN {
		R = a8
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fN + 1
	R = a8
aM:
	kY = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[61])))
	kZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fR == 0 {
		goto cB
	}
	k0 = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, R, fQ)
	a = m.M
	S = k0
cC:
	if S == 0 {
		D = R
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fS {
		goto aN
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fT
	if fT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	k2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k3 = m.G27
	if k2 == k3 {
		goto cD
	}
	a9 = S
	aP = 0
	fY = -2147483647
	fZ = eC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	ba = Fn4931(m, a9, fZ, fY)
	a = m.M
	if aP == 0 {
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f0 {
		goto R
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f1
	if f1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aO:
	bb = 0
	if ba == bb {
		D = bb
		goto e
	}
	f4 = 0
	Fn4979(m, ba, f4, f4, aq)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		D = bb
		goto e
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	if f6 != 0 {
		D = bb
		goto e
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	D = bb
e:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	if D == bW {
		goto S
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f7 {
		goto S
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f8
	if f8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	T = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	if T == ga {
		goto cF
	}
	k4 = m.G5
	if T != k4 {
		goto cG
	}
cF:
	gb = 0
	if T == gb {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	gg = 0
	gh = gb
	be = gg
	bf = gg
cH:
	Fn5254(m, bc, b+112, b+108, b+104)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto aP
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gj
	if gj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	gk = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gh
	if bX == 0 {
		goto U
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gl {
		goto U
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gm
	if gm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
U:
	if bf == 0 {
		goto V
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gn {
		goto V
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gp
	if gp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
V:
	if be == 0 {
		goto W
	}
	gq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gq {
		goto W
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gr
	if gr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bZ == 0 {
		goto aQ
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if k5 == aQ {
		goto aQ
	}
	k6 = m.Env.PyException_SetTraceback(m, bZ, aQ)
	a = m.M
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = bZ
	if b0 == 0 {
		goto X
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gs {
		goto X
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gt
	if gt != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
X:
	if bY == 0 {
		goto Y
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gu {
		goto Y
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gv
	if gv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if aQ == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	aR = 2626
n:
	gy = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aO
	if b1 == 0 {
		goto aa
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gz {
		goto aa
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gA
	if gA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aa:
	if K == 0 {
		goto ab
	}
	gB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gB {
		goto ab
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gC
	if gC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	cZ = 0
	if L == cZ {
		goto ac
	}
	gD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gD {
		goto ac
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gE
	if gE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = c
	i = d
	j = e
	k = cZ
	l = 0
	n = aR
	goto a
cj:
	kd = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	J = kd
	goto ck
cl:
	ke = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[70])))
	kf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if ez == 0 {
		goto cI
	}
	kg = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, J, ey)
	a = m.M
	bP = kg
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	if bP != 0 {
		goto cK
	}
	bt = c
	bu = J
	bv = d
	bw = e
	bx = 2616
	goto ap
cI:
	kh = m.Env.PyObject_GetAttr(m, J, ey)
	a = m.M
	bP = kh
	goto cJ
cK:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f = bP
	goto h
cs:
	eE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE + 1
cL:
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < eF {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = eF + 1
cM:
	kk = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	aO = ao
	K = cK
	L = kk
	goto ct
aS:
	fq = 0
	z = fq
	A = fp
	B = fq
	goto d
aT:
	fp = 2622
	goto aS
cu:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto cN
	}
	kn = m.G13
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, eI, ko)
	a = m.M
	if kp == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eJ = Fn4947(m, cL)
	a = m.M
	if eJ == 0 {
		goto aT
	}
	N = eJ
	goto aK
cv:
	kt = m.Env.PyObject_GetAttr(m, N, eK)
	a = m.M
	w = kt
	goto cw
cx:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aU:
	ku = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[67])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eQ == 0 {
		goto cO
	}
	kw = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, c, eP)
	a = m.M
	o = kw
cP:
	if o != 0 {
		goto cQ
	}
	fp = 2623
	goto aS
cO:
	kx = m.Env.PyObject_GetAttr(m, c, eP)
	a = m.M
	o = kx
	goto cP
cQ:
	ky = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[53])))
	kz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if eS == 0 {
		goto cR
	}
	kA = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, v, eR)
	a = m.M
	O = kA
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O != 0 {
		goto cT
	}
	P = o
	C = 2623
	Q = 0
	goto i
cR:
	kB = m.Env.PyObject_GetAttr(m, v, eR)
	a = m.M
	O = kB
	goto cS
cT:
	kC = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[74])))
	kD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eU == 0 {
		goto cU
	}
	kE = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, O, eT)
	a = m.M
	x = kE
cV:
	if x != 0 {
		goto cW
	}
	z = o
	A = 2623
	B = 0
	goto d
cU:
	kF = m.Env.PyObject_GetAttr(m, O, eT)
	a = m.M
	x = kF
	goto cV
cW:
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	kG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kH = m.G27
	if kG == kH {
		goto cX
	}
	a7 = w
	y = 0
	e1 = eC
	e2 = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	kI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	if ah == 0 {
		goto cZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e3 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e3 + 1
c0:
	e4 = m.Env.PyObject_Vectorcall(m, a7, e1, e2, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e4
	if y == 0 {
		goto ad
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e5 {
		goto ad
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e6
	if e6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto aW
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aW:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto aX
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fa
	if fa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fb {
		goto aY
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fc
	if fc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fe {
		goto aZ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ff
	if ff != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aZ:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	if e4 == cN {
		z = cN
		A = eM
		B = fd
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if K == fg {
		goto ae
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto ae
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if aO == 0 {
		goto af
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
af:
	if L == 0 {
		f = bS
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		f = bS
		goto h
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		f = bS
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = bS
	goto h
cX:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eX {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX + 1
c1:
	eY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eY + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto a0
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a0:
	a7 = bR
	y = cM
	e1 = b + 80
	e2 = 2
	goto cY
cZ:
	if y == 0 {
		P = o
		C = 2622
		Q = x
		goto i
	}
	cO = 2622
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		z = o
		A = cO
		B = x
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		z = o
		A = cO
		B = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	z = o
	A = cO
	B = x
	goto d
cy:
	kM = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+84))
	if -1 < kN {
		goto o
	}
	if -1 < fF {
		goto o
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if kO&1073741824 == 0 {
		goto o
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if kP&64 == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if cP == 0 {
		goto c3
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if fG < 1 {
		aR = C
		goto n
	}
	fH = fG
	cQ = cP + 16
c4:
	kQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kQ == ai {
		goto Q
	}
	fI = fH + -1
	if fI == 0 {
		aR = C
		goto n
	}
	fH = fI
	cQ = cQ + 4
	goto c4
o:
	kS = m.Env.PyErr_GivenExceptionMatches(m, ap, ai)
	a = m.M
	cS = kS
	goto aL
c3:
	cR = ap
c5:
	if cR == 0 {
		goto c6
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if fJ != ai {
		cR = fJ
		goto c5
	}
	goto Q
c6:
	kR = m.G15
	cS = base.B2i32(ai == kR)
	goto aL
cA:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a1
	}
	kV = m.G13
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fO, kW)
	a = m.M
	if kX != 0 {
		goto c7
	}
	D = 0
	goto e
a1:
	fP = Fn4947(m, cT)
	a = m.M
	if fP != 0 {
		R = fP
		goto aM
	}
	D = 0
	goto e
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cB:
	k1 = m.Env.PyObject_GetAttr(m, R, fQ)
	a = m.M
	S = k1
	goto cC
cD:
	cU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fU {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fU + 1
c8:
	fV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fV {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fV + 1
c9:
	fW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fW {
		goto a2
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fX
	if fX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a2:
	a9 = cU
	aP = cV
	fY = 2
	fZ = b + 80
	goto cE
cG:
	cW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ge {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ge + 1
da:
	bd = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bd != 0 {
		goto db
	}
	cX = 0
a3:
	gh = T
	be = cX
	bf = cW
	goto cH
db:
	gf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gf {
		cX = bd
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gf + 1
	cX = bd
	goto a3
ac:
	h = c
	i = d
	j = e
	k = cZ
	l = 0
	n = aR
	goto a
L:
	lf = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[68])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if gT == 0 {
		goto dc
	}
	lh = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, c, gS)
	a = m.M
	U = lh
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	b3 = 2633
	c3 = 0
	if U == c3 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = c3
		goto c
	}
	lj = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[69])))
	lk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gV == 0 {
		goto de
	}
	ll = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, U, gU)
	a = m.M
	p = ll
df:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	if p == 0 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = c3
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gW {
		goto a4
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gX
	if gX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ln = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[76])))
	lo = m.G5
	if bi != lo {
		goto dg
	}
	lp = m.G5
	if p != lp {
		goto p
	}
	bj = 1
q:
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a5:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g3
	if bj == g3 {
		goto dh
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	g5 = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[36])))
	c6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[77])))
	lA = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lz, c6, lA)
	a = m.M
	if bk == g4 {
		goto di
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = g6 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	as = bk
dk:
	l7 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[78])))
	l8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if hO == 0 {
		goto dl
	}
	l9 = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, as, hN)
	a = m.M
	q = l9
dm:
	hP = 2634
	bn = 0
	if q == bn {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = hP
		aB = bn
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	mb = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[67])))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if hT == 0 {
		goto dn
	}
	md = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, c, hS)
	a = m.M
	b5 = md
do:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	if b5 != 0 {
		goto dp
	}
	aU = c
	aV = q
	aW = d
	aX = e
	aY = f
	aZ = g
	a0 = 2635
	a1 = bn
	goto g
K:
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		g = gL
		goto L
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	g = gN
	goto L
a7:
	if 1073741823 < c1 {
		goto a8
	}
	gK = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if f != bh {
		goto aI
	}
	goto K
cn:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto a9
	}
	k9 = m.G13
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gI, la)
	a = m.M
	if lb != 0 {
		goto dq
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gJ
	h = c
	i = d
	j = e
	k = f
	l = gJ
	n = 2628
	goto a
co:
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gH
	bh = bg
	c1 = gH
	goto a7
a9:
	b2 = Fn4947(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	if b2 != 0 {
		goto dr
	}
	h = c
	i = d
	j = e
	k = f
	l = 0
	n = 2628
	goto a
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dr:
	lc = *(*int32)(unsafe.Add(a, uint32(b2)))
	bh = b2
	c1 = lc
	goto a7
a8:
	if f != bh {
		goto aI
	}
	goto K
dc:
	li = m.Env.PyObject_GetAttr(m, c, gS)
	a = m.M
	U = li
	goto dd
de:
	lm = m.Env.PyObject_GetAttr(m, U, gU)
	a = m.M
	p = lm
	goto df
ds:
	ly = m.Env.PyUnicode_Equal(m, p, bi)
	a = m.M
	bj = base.B2i32(ly != 0)
	goto q
p:
	V = m.Env.PyObject_RichCompare(m, p, bi, int32(2))
	a = m.M
	if V == 0 {
		h = c
		i = d
		j = e
		k = f
		l = g
		n = b3
		goto a
	}
	lt = m.G22
	if V == lt {
		goto ba
	}
	lu = m.G21
	if V == lu {
		goto ba
	}
	lv = m.G5
	if V != lv {
		goto dt
	}
ba:
	lw = m.G22
	c5 = base.B2i32(V == lw)
du:
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto bb
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	g0 = 0
	if c5 < g0 {
		av = c
		aw = d
		ax = e
		ay = f
		az = g
		aA = b3
		aB = g0
		goto c
	}
	bj = c5
	goto q
dg:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lq = m.G25
	if c4 == lq {
		goto p
	}
	lr = m.G24
	if c4 != lr {
		goto dv
	}
	if p != bi {
		goto p
	}
	bj = 1
	goto q
dv:
	ls = m.G26
	if c4 != ls {
		goto p
	}
	if p != bi {
		goto ds
	}
	bj = 1
	goto q
dt:
	lx = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	c5 = lx
	goto du
bc:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[79])))
	mt = m.Env.PyObject_SetItem(m, F, ms, b8)
	a = m.M
	if dh <= mt {
		bo = c
		bp = e
		bq = f
		br = g
		bs = b8
		goto bS
	}
	aU = c
	aV = dh
	aW = d
	aX = e
	aY = f
	aZ = g
	a0 = 2648
	a1 = b8
	goto g
dh:
	g9 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[36])))
	c8 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[77])))
	lF = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c8, lF)
	a = m.M
	if bl == 0 {
		goto dw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ha {
		W = bl
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ha + 1
	W = bl
bd:
	lJ = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[80])))
	lK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	he = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if he == 0 {
		goto dx
	}
	lL = m.T0[he].(func(*base.Module, int32, int32) int32)(m, W, hd)
	a = m.M
	r = lL
dy:
	hf = 2642
	if r != 0 {
		goto dz
	}
	c9 = 0
	Z = c
	s = c9
	aa = d
	ab = e
	ac = f
	ad = g
	t = c9
	ak = hf
	ae = c9
	u = W
	goto b
di:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto be
	}
	lB = m.G13
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, g7, lC)
	a = m.M
	if lD != 0 {
		goto dA
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g8
	av = c
	aw = d
	ax = e
	ay = f
	az = g
	aA = 2634
	aB = g8
	goto c
be:
	c7 = Fn4947(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	if c7 != 0 {
		as = c7
		goto dk
	}
	h = c
	i = d
	j = e
	k = f
	l = g
	n = 2634
	goto a
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
bf:
	h = c
	i = d
	j = e
	k = f
	l = g
	n = 2642
	goto a
dw:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto dB
	}
	lG = m.G13
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hb, lH)
	a = m.M
	if lI == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hc = Fn4947(m, c8)
	a = m.M
	if hc == 0 {
		goto bf
	}
	W = hc
	goto bd
dx:
	lM = m.Env.PyObject_GetAttr(m, W, hd)
	a = m.M
	r = lM
	goto dy
dz:
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto bg
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hh
	if hh != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	lN = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[67])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if hj == 0 {
		goto dC
	}
	lP = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	aj = lP
dD:
	hk = 0
	if aj != 0 {
		goto dE
	}
	hl = 0
	Z = c
	s = hl
	aa = d
	ab = e
	ac = f
	ad = g
	t = r
	ak = 2643
	ae = hk
	u = hl
	goto b
dC:
	lQ = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	aj = lQ
	goto dD
dE:
	lR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[68])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if hn == 0 {
		goto dF
	}
	lT = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, c, hm)
	a = m.M
	X = lT
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if X == 0 {
		goto bh
	}
	lV = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[81])))
	lW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if hp == 0 {
		goto dH
	}
	lX = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, X, ho)
	a = m.M
	b4 = lX
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	if b4 == 0 {
		goto bh
	}
	hq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hq {
		goto bi
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hr
	if hr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l4 = m.G27
	if lZ == l4 {
		goto dJ
	}
	ar = 0
	aS = r
	hw = b + 80 | 4
	hx = -2147483647
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	l5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		hK = ar
		hL = aS
		hM = aj
		goto dL
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hy {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy + 1
dM:
	l6 = m.Env.PyObject_Vectorcall(m, aS, hw, hx, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l6
	if ar == 0 {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto bj
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hD = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hD {
		goto bk
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hE
	if hE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hF {
		goto bl
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = hG
	if hG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hH {
		goto bm
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hI
	if hI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hJ != 0 {
		b8 = hJ
		goto bc
	}
	de = 0
	hK = de
	hL = de
	hM = de
dL:
	Z = c
	s = hK
	aa = d
	ab = e
	ac = f
	ad = g
	t = hL
	ak = hf
	ae = 0
	u = hM
	goto b
dF:
	lU = m.Env.PyObject_GetAttr(m, c, hm)
	a = m.M
	X = lU
	goto dG
bh:
	Z = c
	s = 0
	aa = d
	ab = e
	ac = f
	ad = g
	t = r
	ak = 2646
	ae = hk
	u = aj
	goto b
dH:
	lY = m.Env.PyObject_GetAttr(m, X, ho)
	a = m.M
	b4 = lY
	goto dI
dJ:
	da = *(*int32)(unsafe.Add(a, uint32(r)+8))
	db = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hs {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hs + 1
dN:
	ht = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ht {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ht + 1
dO:
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		goto bn
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hv
	if hv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bn:
	ar = db
	aS = da
	hw = b + 80
	hx = 2
	goto dK
dl:
	ma = m.Env.PyObject_GetAttr(m, as, hN)
	a = m.M
	q = ma
	goto dm
dn:
	me = m.Env.PyObject_GetAttr(m, c, hS)
	a = m.M
	b5 = me
	goto do
dp:
	mf = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[68])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hV == 0 {
		goto dP
	}
	mh = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	Y = mh
dQ:
	if Y != 0 {
		goto dR
	}
	hW = 0
	Z = c
	s = q
	aa = d
	ab = e
	ac = f
	ad = g
	t = hW
	ak = 2638
	ae = bn
	u = hW
	goto b
dP:
	mi = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	Y = mi
	goto dQ
dR:
	mj = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[81])))
	mk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if hY == 0 {
		goto dS
	}
	ml = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, Y, hX)
	a = m.M
	at = ml
dT:
	if at != 0 {
		goto dU
	}
	Z = c
	s = q
	aa = d
	ab = e
	ac = f
	ad = g
	t = 0
	ak = 2638
	ae = bn
	u = Y
	goto b
dS:
	mm = m.Env.PyObject_GetAttr(m, Y, hX)
	a = m.M
	at = mm
	goto dT
dU:
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bo:
	mn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mo = m.G27
	if mn == mo {
		goto dV
	}
	aT = q
	h5 = 0
	h6 = b + 80 | 4
	h7 = -2147483647
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h5
	mp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[82])))
	if au == 0 {
		im = aT
		in = at
		goto dX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h8 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = h8 + 1
dY:
	mq = m.Env.PyObject_Vectorcall(m, aT, h6, h7, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mq
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b7 == 0 {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < h9 {
		goto ah
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ia
	if ia != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ib = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ib {
		goto bp
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ic
	if ic != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < id {
		goto bq
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ie
	if ie != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	ig = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ig {
		goto br
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ih
	if ih != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
br:
	ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ii {
		goto bs
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ij
	if ij != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ik != 0 {
		b8 = ik
		goto bc
	}
	il = 0
	im = il
	in = il
dX:
	io = 0
	Z = c
	s = im
	aa = d
	ab = e
	ac = f
	ad = g
	t = in
	ak = hP
	ae = io
	u = io
	goto b
dV:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	df = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = h1 + 1
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < h2 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = h2 + 1
d0:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h3 {
		goto bt
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h4
	if h4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	aT = df
	h5 = b6
	h6 = b + 80
	h7 = 2
	goto dW
bT:
	iq = 0
	ir = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iq <= ir {
		is = ir
		goto bU
	}
	aU = bo
	aV = iq
	aW = d
	aX = bp
	aY = bq
	aZ = br
	a0 = 2649
	a1 = bs
	goto g
at:
	iu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iu {
		by = bo
		bz = F
		bA = b
		bB = d
		bC = bp
		bD = bq
		bE = br
		bF = bs
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iu + 1
	by = bo
	bz = F
	bA = b
	bB = d
	bC = bp
	bD = bq
	bE = br
	bF = bs
	goto al
}
func Fn6105(m *base.Module, l0 int32) int32 {
	a := m.M
	var hM, c, hN, cJ, hO, hP, hQ, cK, cL, bP, b4, cM, cN, cO, cP, cQ int32
	var cR, b5, hR, hS, hT, hU, b6, cS, b7, cT, hV, cU, b8, hW, cV, hX int32
	var cW, cX, cY, cZ, c0, c1, c2, b9, u, a8, c3, c4, ca, hY, hZ, ax int32
	var bQ, ap, h0, h1, c5, c6, h2, c7, c8, cb, a9, h3, h4, cc, bR, cd int32
	var ce, bS, bT, cf, cg, bU, ch, h5, c9, da, bV, h6, bW, db, dc, h7 int32
	var dd, de, ci, bX, df, h8, dg, dh, cj, ck, di, dj, dk, dl, dm, cl int32
	var cm, h9, ia, ib, dn, ba, ic, do, id, dp, dq, ie, dr, ig, ih, ds int32
	var bb, dt, du, dv, dw, ii, ij, dx, ik, il, cn, im, dy, in, io, ip int32
	var co, iq, ir, is, it, cp, iu, iv, dz, iw, ix, iy, dA, iz, dB, dC int32
	var iA, iB, iC, iD, iE, iF, iG, aj, iH, iI, bY, ay, dD, dE, iJ, iK int32
	var iL, dF, dG, dH, cq, cr, iM, q, bZ, dI, dJ, dK, ak, dL, az, dM int32
	var iN, iO, iP, dN, dO, aA, dP, iQ, iR, iS, dQ, dR, aB, dS, iT, iU int32
	var iV, dT, dU, aC, dV, iW, iX, iY, dW, dX, dY, dZ, aD, iZ, i0, i1 int32
	var i2, i3, cs, i4, n, bc, d0, d1, d2, d3, J, d4, aE, d5, i5, i6 int32
	var i7, d6, d7, aF, d8, i8, i9, ja, d9, ea, aG, eb, jb, jc, jd, ec int32
	var ed, aH, ee, je, jf, jg, ef, eg, aI, eh, jh, ji, jj, ei, ej, ek int32
	var el, bd, jk, jl, aJ, em, jm, jn, jo, en, eo, ep, eq, jp, ct, jq int32
	var aq, er, jr, es, aK, et, js, jt, ju, eu, ev, ew, ex, ey, jv, cu int32
	var jw, ar, ez, jx, eA, aL, eB, jy, jz, jA, eC, eD, eE, eF, cv, jB int32
	var jC, eG, jD, as, eH, jE, eI, aM, eJ, jF, jG, jH, eK, eL, eM, eN int32
	var jI, jJ, K, jK, jL, jM, jN, eO, eP, eQ, eR, eS, eT, jO, jP, L int32
	var aN, be, jQ, jR, at, jS, jT, aO, aP, eU, eV, eW, eX, jU, aQ, eY int32
	var eZ, aR, e0, e1, e2, e3, cw, e4, jV, jW, jX, e5, e6, jY, jZ, r int32
	var j0, j1, al, j2, j3, aS, j4, aT, e7, e8, T, e9, fa, fb, fc, bf int32
	var b0, j5, j6, aU, j7, aV, fd, fe, j8, aW, ff, fg, N, fh, fi, fj int32
	var fk, j9, ka, au, kb, kc, aX, kd, aY, fl, fm, fn, fo, ke, aZ, fp int32
	var fq, a0, fr, fs, ft, fu, a1, fv, fw, fx, fy, fz, fA, kf, kg, kh int32
	var fB, fC, fD, ki, o, fE, b1, p, fF, fG, fH, fI, t, fJ, cx, fK int32
	var kj, kk, s, fL, kl, km, fM, fN, U, fO, fP, kn, ko, kp, bg, kq int32
	var kr, ks, kt, V, ku, bh, kv, kw, kx, fQ, ky, kz, fR, fS, fT, kA int32
	var kB, av, kC, fU, kD, kE, kF, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var cy, kG, f4, kH, b, kI, kJ, f5, f6, f7, kK, kL, f8, cz, cA, W int32
	var f9, kM, kN, kO, bi, kP, kQ, kR, kS, X, kT, bj, kU, kV, kW, ga int32
	var kX, kY, gb, gc, gd, ge, Y, gf, gg, kZ, k0, k1, bk, k2, k3, k4 int32
	var k5, Z, k6, bl, k7, k8, k9, gh, la, lb, gi, gj, gk, b2, F, gl int32
	var lc, ld, le, gm, lf, lg, lh, bm, li, lj, lk, ll, aa, lm, bn, ln int32
	var lo, lp, gn, lq, lr, gp, gq, gr, gs, G, gt, cB, gu, ls, lt, lu int32
	var gv, lv, lw, lx, bo, ly, lz, lA, lB, ab, lC, bp, lD, lE, lF, gw int32
	var lG, lH, gx, gy, gz, bq, v, gA, lI, lJ, lK, gB, lL, lM, lN, gC int32
	var lO, lP, lQ, br, lR, lS, lT, lU, ac, lV, bs, lW, lX, lY, gD, lZ int32
	var l1, gE, gF, gG, gH, ad, gI, gJ, l2, l3, l4, bt, l5, l6, l7, l8 int32
	var ae, l9, bu, ma, mb, mc, gK, md, me, gL, gM, gN, cC, af, gO, mf int32
	var mg, mh, bv, mi, mj, mk, ml, ag, mm, bw, mn, mo, mp, gP, mq, mr int32
	var gQ, gR, gS, gT, ah, gU, gV, ms, mt, mu, bx, mv, mw, mx, my, ai int32
	var mz, by, mA, mB, mC, gW, mD, mE, gX, gY, gZ, g0, mF, mG, g1, mH int32
	var aw, mI, g2, mJ, mK, mL, g3, g4, g5, g6, H, g7, cD, g8, mM, mN int32
	var mO, g9, mP, mQ, mR, bz, mS, mT, mU, mV, am, mW, bA, ha, mX, mY int32
	var mZ, hb, hc, a2, hd, m0, m1, m2, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, an, ao, cE, w, x, y, z, hp, bB, bC, bD, hq, A int32
	var B, C, D, E, O, I, P, Q, R, S, hr, hs, a3, a4, a5, a6 int32
	var a7, ht, hu, bE, bF, bG, bH, i, j, k, l, hv, hw, bI, bJ, bK int32
	var f, g, h, hx, hy, bL, bM, bN, bO, hz, hA, hB, m3, m4, m5, cF int32
	var cG, hC, hD, hE, hF, hG, d, e, m6, hH, m7, m8, cH, hI, b3, m9 int32
	var hJ, hK, na, nb, nc, nd, ne, nf, hL, cI int32
	var ng, nh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hV, ku, kC, kT, k6, lm, lC, lV, l9, mm, mz, mI, mW
	hM = m.G0
	c = hM - 256
	m.G0 = c
	hN = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[83])))
	if cJ == 0 {
		goto aT
	}
	if cJ != l0 {
		goto aU
	}
	cI = 0
z:
	m.G0 = c + 256
	return cI
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK + 1
aV:
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[83]))) = l0
	bP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[84]))) = bP
	b4 = 0
	if bP != 0 {
		goto aW
	}
	d = b4
	e = 1
a:
	m6 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[83])))
	if hH == 0 {
		goto aX
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[84])))
	if d^1|base.B2i32(m8 == 0) != 0 {
		b3 = hH
		goto aY
	}
	cH = m.G1
	Fn6125(m, cH+35610, e, cH+2338)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[83])))
	if hI == 0 {
		goto g
	}
	b3 = hI
aY:
	m9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[83]))) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hJ {
		goto g
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hK
	if hK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
g:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[83])))
	if nf != 0 {
		goto aZ
	}
	hL = -1
a0:
	cI = hL
	goto z
aU:
	hO = m.G1
	hP = m.G6
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.Env.PyErr_SetString(m, hQ, hO+118865)
	a = m.M
	cI = -1
	goto z
aW:
	cM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + 1
a1:
	cN = m.G1
	cO = m.Env.PyImport_AddModuleRef(m, cN+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[85]))) = cO
	if cO == 0 {
		d = b4
		e = 1
		goto a
	}
	cP = m.G1
	cQ = m.Env.PyImport_AddModuleRef(m, cP+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[86]))) = cQ
	if cQ == 0 {
		d = b4
		e = 1
		goto a
	}
	cR = 0
	b5 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[83])))
	hS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85])))
	hT = m.Env.PyObject_SetAttrString(m, hR, b5+93996, hS)
	a = m.M
	if !(cR <= hT) {
		d = cR
		e = 1
		goto a
	}
	hU = m.G7
	b6 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if b6&-65536 == 51314688 {
		goto a2
	}
	cS = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(b6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(b6)>>(uint(cS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7 + 35615
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b7 + 53884
	cT = c + 48
	hV = m.Env.PyOS_snprintf(m, cT, int32(200), b7+71310, c+cS)
	a = m.M
	cU = 1
	b8 = 0
	hW = m.Env.PyErr_WarnEx(m, b8, cT, cU)
	a = m.M
	if hW < b8 {
		d = b8
		e = cU
		goto a
	}
a2:
	cV = 0
	hX = m.G1
	cW = m.Env.PyTuple_New(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[87]))) = cW
	if cW == 0 {
		d = cV
		e = 1
		goto a
	}
	cX = 0
	cY = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, cY+122704, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[88]))) = cZ
	if cZ == 0 {
		d = cX
		e = 1
		goto a
	}
	c0 = 0
	c1 = m.G1
	c2 = m.Env.PyUnicode_FromStringAndSize(m, c1+122704, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[89]))) = c2
	if c2 == 0 {
		d = c0
		e = 1
		goto a
	}
	b9 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, b9, int32(2127))
	a = m.M
	if u == b9 {
		d = b9
		e = 1
		goto a
	}
	a8 = u + 16
	c3 = 0
	c4 = c3
	ca = c3
a3:
	hY = m.G1
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+417072+ca))))
	ax = c4
	bQ = hZ | 65280
	ap = ca + 1
a4:
	if bQ&1 == 0 {
		goto a5
	}
	h0 = m.G1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+417072+ap))))
	*(*uint8)(unsafe.Add(a, uint32(a8+ax))) = uint8(h1)
	c5 = 1
	bS = ax + c5
	bT = ap + c5
a6:
	if 2127 <= uint32(bS) {
		goto a7
	}
	if bQ&512 == 0 {
		c4 = bS
		ca = bT
		goto a3
	}
	ax = bS
	bQ = int32(uint32(bQ) >> 1)
	ap = bT
	goto a4
a7:
	if bT != 1530 {
		goto a8
	}
	cf = 0
	cg = cf
	bU = cf
	ch = cf
a9:
	h5 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+416496+bU))))
	da = 0
	bV = m.Env.PyUnicode_DecodeUTF8(m, a8+cg, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bV
	if bV == da {
		bW = bV
		goto A
	}
	if uint32(ch) < 28 {
		bW = bV
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = h6
A:
	if bW != 0 {
		goto ba
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	hG = 1
bb:
	d = 0
	e = hG
	goto a
a5:
	c6 = ap + 2
	h2 = m.G1
	c7 = h2 + 417072 + ap
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	cb = c8 & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+1))))
	if c8 <= -1 {
		goto bc
	}
	cc = c6
	bR = a9
	cd = cb
C:
	ce = bR + 3
	if ce == 0 {
		goto bd
	}
	base.MemoryCopy(m, a8+ax, a8+(ax-(cd+bR))+-3, ce)
bd:
	bS = ce + ax
	bT = cc
	goto a6
bc:
	if !(base.I32_extend8_s(a9) < 0) {
		cc = c6
		bR = a9 & 31
		cd = a9<<2&384 + cb
		goto C
	}
	h3 = m.G1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+417072+ap+2))))
	cc = ap + 3
	bR = h4
	cd = a9<<7&16256 + cb
	goto C
D:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = hE
	e = hF
	goto a
a8:
	m3 = m.G1
	m4 = m.G6
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetString(m, m5, m3+70322)
	a = m.M
	cF = 1
	cG = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		d = cG
		e = cF
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		d = cG
		e = cF
		goto a
	}
	hE = cG
	hF = cF
	goto D
be:
	ci = dd
	bX = -48
bf:
	df = m.G1
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(df+417024+bX+48))))
	dg = h8 & 511
	dh = m.Env.PyBytes_FromStringAndSize(m, a8+ci, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df+954660+bX+744))) = dh
	if dh != 0 {
		goto bg
	}
	cj = 1
	ck = 0
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		d = ck
		e = cj
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj == 0 {
		hE = ck
		hF = cj
		goto D
	}
	d = ck
	e = cj
	goto a
ba:
	h7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h7+954660+bU+176))) = bW
	dd = cg + c9
	de = ch + 1
	if de != 130 {
		cg = dd
		bU = bU + 4
		ch = de
		goto a9
	}
	goto be
bh:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cl = 176
bi:
	cm = 1
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9+954660+cl)))
	ib = m.Env.PyObject_Hash(m, ia)
	a = m.M
	if ib == -1 {
		hG = cm
		goto bb
	}
	dn = cl + 4
	if dn != 744 {
		cl = dn
		goto bi
	}
	ba = 0
	ic = m.G1
	do = m.Env.PyLong_FromLong(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[90]))) = do
	if do == ba {
		d = ba
		e = cm
		goto a
	}
	id = m.G1
	dp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[91]))) = dp
	if dp == 0 {
		d = ba
		e = cm
		goto a
	}
	dq = 1
	ie = m.G1
	dr = m.Env.PyLong_FromLong(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[92]))) = dr
	if dr == 0 {
		d = ba
		e = dq
		goto a
	}
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig != 0 {
		goto d
	}
	ih = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ih
	ds = 1
	bb = m.Env.PyTuple_Pack(m, ds, c)
	a = m.M
	if bb == 0 {
		goto bj
	}
	dt = m.G1
	du = Fn6106(m, 0, dt+819824, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[93]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dv {
		dx = du
		goto bk
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dw
	if dw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[93])))
	dx = ij
bk:
	if dx != 0 {
		goto F
	}
bj:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto F
	}
	d = ds
	e = 1
	goto a
bg:
	dk = bX + 4
	if dk != 0 {
		ci = ci + dg
		bX = dk
		goto bf
	}
	goto bh
d:
	hB = 1
	d = hB
	e = hB
	goto a
F:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto d
	}
	cn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[93])))
	dy = Fn6106(m, im, cn+819912, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[94]))) = dy
	if dy != 0 {
		goto bm
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto d
	}
bm:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[95])))
	if ip == 0 {
		goto bn
	}
	co = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[83])))
	ir = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[96])))
	is = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[97])))
	it = m.Env.PyObject_SetAttr(m, iq, ir, is)
	a = m.M
	if it < 0 {
		goto d
	}
bn:
	cp = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cp == 0 {
		goto d
	}
	iu = m.G1
	iv = m.Env.PyDict_GetItemString(m, cp, iu+35615)
	a = m.M
	if iv != 0 {
		goto bo
	}
	dz = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[83])))
	ix = m.Env.PyDict_SetItemString(m, cp, dz+35615, iw)
	a = m.M
	if ix < 0 {
		goto d
	}
bo:
	iy = Fn6107(m)
	a = m.M
	if iy < 0 {
		goto d
	}
	dA = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iz
	dB = 1
	dC = m.Env.PyTuple_FromArray(m, c+48, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[99]))) = dC
	if dC == 0 {
		d = dB
		e = 1
		goto a
	}
	iA = Fn6108(m)
	a = m.M
	if iA < 0 {
		goto d
	}
	iB = Fn6109(m)
	a = m.M
	if iB < 0 {
		goto d
	}
	iC = Fn6110(m)
	a = m.M
	if iC < 0 {
		goto d
	}
	iD = Fn6111(m)
	a = m.M
	if iD < 0 {
		goto d
	}
	iE = Fn6112(m)
	a = m.M
	if iE < 0 {
		goto d
	}
	iF = Fn6113(m)
	a = m.M
	if iF < 0 {
		goto d
	}
	iG = Fn6114(m)
	a = m.M
	if iG < 0 {
		goto d
	}
	aj = 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[100])))
	bY = 0
	ay = Fn6115(m, iI, bY, bY, bY, bY)
	a = m.M
	if ay == 0 {
		d = aj
		e = 5
		goto a
	}
	dD = 0
	dE = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[84])))
	iK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[100])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ay)
	a = m.M
	if dD <= iL {
		goto bp
	}
	dF = 0
	A = 5
	B = ay
	C = dD
	D = dF
	E = dF
f:
	O = A
	I = B
	P = 0
	Q = C
	R = D
	S = E
h:
	hr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hr {
		goto G
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hs
	if hs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if P == 0 {
		bE = O
		bF = Q
		bG = R
		bH = S
		goto l
	}
	a3 = O
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
m:
	ht = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ht {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hu
	if hu != 0 {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bE = a3
	bF = a5
	bG = a6
	bH = a7
l:
	if bG == 0 {
		bI = bE
		bJ = bF
		bK = bH
		goto n
	}
	i = bE
	j = bF
	k = bG
	l = bH
c:
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bI = i
	bJ = j
	bK = l
n:
	if bK == 0 {
		bL = bI
		bM = bJ
		goto o
	}
	f = bI
	g = bJ
	h = bK
b:
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hx {
		bL = f
		bM = g
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hy
	if hy != 0 {
		bL = f
		bM = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bL = f
	bM = g
o:
	if bM == 0 {
		d = aj
		e = bL
		goto a
	}
	bN = bL
	bO = bM
H:
	hz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hz {
		d = aj
		e = bN
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hA
	if hA != 0 {
		d = aj
		e = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	d = aj
	e = bN
	goto a
bp:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	cq = m.G1
	ng = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nh
	cr = 0
	iM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[103])))
	q = Fn6115(m, iM, c+48, 4, cr, cr)
	a = m.M
	if q == 0 {
		d = aj
		e = 6
		goto a
	}
	bZ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[104])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	ak = 6
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	az = Fn6116(m, q, dL)
	a = m.M
	if az == 0 {
		bB = ak
		bC = q
		bD = cr
		goto j
	}
	dM = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[84])))
	iP = m.Env.PyDict_SetItem(m, iO, dL, az)
	a = m.M
	if iP < dM {
		w = ak
		x = q
		y = az
		z = dM
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	aA = Fn6116(m, q, dK)
	a = m.M
	if aA == 0 {
		an = ak
		ao = q
		goto i
	}
	dP = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[84])))
	iS = m.Env.PyDict_SetItem(m, iR, dK, aA)
	a = m.M
	if iS < dP {
		w = ak
		x = q
		y = aA
		z = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	aB = Fn6116(m, q, dJ)
	a = m.M
	if aB == 0 {
		an = ak
		ao = q
		goto i
	}
	dS = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[84])))
	iV = m.Env.PyDict_SetItem(m, iU, dJ, aB)
	a = m.M
	if iV < dS {
		w = ak
		x = q
		y = aB
		z = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	aC = Fn6116(m, q, dI)
	a = m.M
	if aC == 0 {
		an = ak
		ao = q
		goto i
	}
	dV = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[84])))
	iY = m.Env.PyDict_SetItem(m, iX, dI, aC)
	a = m.M
	if iY < dV {
		w = ak
		x = q
		y = aC
		z = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
M:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	aD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	cs = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[111])))
	n = Fn6115(m, i4, c+48, 5, cs, cs)
	a = m.M
	if n != 0 {
		goto bq
	}
	d = aj
	e = 7
	goto a
j:
	hq = 0
	A = bB
	B = bC
	C = bD
	D = hq
	E = hq
	goto f
e:
	hp = 0
	O = w
	I = x
	P = y
	Q = z
	R = hp
	S = hp
	goto h
i:
	cE = 0
	A = an
	B = ao
	C = cE
	D = cE
	E = cE
	goto f
bq:
	bc = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[109])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[108])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[107])))
	J = 7
	d4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[106])))
	aE = Fn6116(m, n, d4)
	a = m.M
	if aE == 0 {
		bB = J
		bC = n
		bD = cs
		goto j
	}
	d5 = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[84])))
	i7 = m.Env.PyDict_SetItem(m, i6, d4, aE)
	a = m.M
	if i7 < d5 {
		w = J
		x = n
		y = aE
		z = d5
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	aF = Fn6116(m, n, d3)
	a = m.M
	if aF == 0 {
		an = J
		ao = n
		goto i
	}
	d8 = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[84])))
	ja = m.Env.PyDict_SetItem(m, i9, d3, aF)
	a = m.M
	if ja < d8 {
		w = J
		x = n
		y = aF
		z = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	aG = Fn6116(m, n, d2)
	a = m.M
	if aG == 0 {
		an = J
		ao = n
		goto i
	}
	eb = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[84])))
	jd = m.Env.PyDict_SetItem(m, jc, d2, aG)
	a = m.M
	if jd < eb {
		w = J
		x = n
		y = aG
		z = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	aH = Fn6116(m, n, d1)
	a = m.M
	if aH == 0 {
		an = J
		ao = n
		goto i
	}
	ee = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[84])))
	jg = m.Env.PyDict_SetItem(m, jf, d1, aH)
	a = m.M
	if jg < ee {
		w = J
		x = n
		y = aH
		z = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	aI = Fn6116(m, n, d0)
	a = m.M
	if aI == 0 {
		an = J
		ao = n
		goto i
	}
	eh = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[84])))
	jj = m.Env.PyDict_SetItem(m, ji, d0, aI)
	a = m.M
	if jj < eh {
		w = J
		x = n
		y = aI
		z = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto T
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bd = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[112])))
	aJ = Fn6115(m, jl, bd, bd, bd, bd)
	a = m.M
	if aJ == 0 {
		d = aj
		e = 9
		goto a
	}
	em = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[84])))
	jn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[112])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, aJ)
	a = m.M
	if !(0 <= jo) {
		en = 0
		A = 9
		B = aJ
		C = bd
		D = en
		E = en
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	eq = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jp
	ct = 0
	jq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[114])))
	aq = Fn6115(m, jq, c+48, 1, ct, ct)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	er = 10
	jr = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[113])))
	aK = Fn6116(m, aq, es)
	a = m.M
	if aK == 0 {
		bB = er
		bC = aq
		bD = ct
		goto j
	}
	et = 0
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[84])))
	ju = m.Env.PyDict_SetItem(m, jt, es, aK)
	a = m.M
	if ju < et {
		w = er
		x = aq
		y = aK
		z = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	ew = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ey = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jv
	cu = 0
	jw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[116])))
	ar = Fn6115(m, jw, c+48, 1, cu, cu)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	ez = 11
	jx = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[115])))
	aL = Fn6116(m, ar, eA)
	a = m.M
	if aL == 0 {
		bB = ez
		bC = ar
		bD = cu
		goto j
	}
	eB = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[84])))
	jA = m.Env.PyDict_SetItem(m, jz, eA, aL)
	a = m.M
	if jA < eB {
		w = ez
		x = ar
		y = aL
		z = eB
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	cv = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[118])))
	eG = 1
	jD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[119])))
	as = Fn6115(m, jC, c+48, eG, jD, eG)
	a = m.M
	if as == 0 {
		d = 1
		e = 13
		goto a
	}
	eH = 13
	jE = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[117])))
	aM = Fn6116(m, as, eI)
	a = m.M
	if aM == 0 {
		an = eH
		ao = as
		goto i
	}
	eJ = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[84])))
	jH = m.Env.PyDict_SetItem(m, jG, eI, aM)
	a = m.M
	if jH < eJ {
		w = eH
		x = as
		y = aM
		z = eJ
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[106])))
	K = Fn6117(m, jJ)
	a = m.M
	if K == 0 {
		d = 1
		e = 15
		goto a
	}
	jK = m.G22
	if K == jK {
		goto ab
	}
	jL = m.G21
	if K == jL {
		goto ab
	}
	jM = m.G5
	if K != jM {
		goto br
	}
ab:
	jN = m.G22
	eR = base.B2i32(K == jN)
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if eR == 0 {
		goto k
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[104])))
	L = Fn6117(m, jP)
	a = m.M
	if L != 0 {
		goto bt
	}
	d = 1
	e = 16
	goto a
br:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eO <= eP {
		eR = eP
		goto bs
	}
	eQ = 0
	A = 15
	B = K
	C = eO
	D = eQ
	E = eQ
	goto f
ad:
	A = hl
	B = hm
	C = hn
	D = 0
	E = ho
	goto f
ae:
	i = 17
	j = 0
	k = hk
	l = r
	goto c
af:
	A = 17
	B = hi
	C = 0
	D = hj
	E = r
	goto f
ag:
	a3 = 17
	a4 = hg
	a5 = 0
	a6 = hh
	a7 = r
	goto m
k:
	ki = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ki
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o != 0 {
		goto bu
	}
	d = 1
	e = 20
	goto a
bt:
	aN = 0
	be = 16
	jQ = m.G5
	jR = m.G26
	at = m.Env.PyNumber_Or(m, jR, jQ)
	a = m.M
	if at == aN {
		bB = be
		bC = L
		bD = aN
		goto j
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[107])))
	aO = Fn6117(m, jT)
	a = m.M
	if aO == 0 {
		w = be
		x = L
		y = at
		z = aN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aP == 0 {
		O = be
		I = L
		P = at
		Q = aN
		R = aO
		S = 0
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto ah
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eV
	if eV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	jU = m.G29
	aQ = Fn6118(m, jU, aP)
	a = m.M
	if aQ == 0 {
		hl = be
		hm = L
		hn = aN
		ho = aP
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	aR = Fn6118(m, L, aQ)
	a = m.M
	if aR == 0 {
		A = be
		B = L
		C = aN
		D = aQ
		E = 0
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	cw = 0
	e4 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[84])))
	jW = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[120])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, aR)
	a = m.M
	if !(cw <= jX) {
		f = 16
		g = cw
		h = aR
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[104])))
	r = Fn6117(m, jZ)
	a = m.M
	if r == 0 {
		d = 1
		e = 17
		goto a
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[107])))
	al = Fn6117(m, j1)
	a = m.M
	if al == 0 {
		f = 17
		g = cw
		h = r
		goto b
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[107])))
	aS = Fn6117(m, j3)
	a = m.M
	if aS == 0 {
		hk = al
		goto ae
	}
	j4 = m.G29
	aT = Fn6118(m, j4, aS)
	a = m.M
	if aT == 0 {
		hi = aS
		hj = al
		goto af
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
an:
	T = Fn6119(m, al, aT)
	a = m.M
	if T == 0 {
		hg = aT
		hh = al
		goto ag
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e9 {
		goto ao
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fa
	if fa != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	fb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fb {
		goto ap
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc
	if fc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ap:
	bf = 0
	b0 = 17
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[107])))
	aU = Fn6117(m, j6)
	a = m.M
	if aU == bf {
		hl = b0
		hm = T
		hn = bf
		ho = r
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	j7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aV == 0 {
		O = b0
		I = T
		P = aU
		Q = bf
		R = 0
		S = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	j8 = m.G29
	aW = Fn6118(m, j8, aV)
	a = m.M
	if aW == 0 {
		A = b0
		B = T
		C = bf
		D = aV
		E = r
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	N = Fn6119(m, T, aW)
	a = m.M
	if N == 0 {
		O = b0
		I = T
		P = aW
		Q = bf
		R = 0
		S = r
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
at:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[107])))
	au = Fn6117(m, ka)
	a = m.M
	if au == 0 {
		hk = N
		goto ae
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[107])))
	aX = Fn6117(m, kc)
	a = m.M
	if aX == 0 {
		hg = au
		hh = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	kd = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kd
	aY = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aY == 0 {
		O = 17
		I = aX
		P = au
		Q = 0
		R = N
		S = r
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fl {
		goto au
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	ke = m.G29
	aZ = Fn6118(m, ke, aY)
	a = m.M
	if aZ == 0 {
		i = 17
		j = aY
		k = N
		l = r
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto aw
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aw:
	a0 = Fn6119(m, N, aZ)
	a = m.M
	if a0 == 0 {
		hi = aZ
		hj = N
		goto af
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto ay
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	if fu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ay:
	a1 = Fn6118(m, r, a0)
	a = m.M
	if a1 == 0 {
		f = 17
		g = a0
		h = r
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto az
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aA:
	fz = 0
	fA = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[84])))
	kg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[121])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, a1)
	a = m.M
	if !(fz <= kh) {
		fB = 0
		A = 17
		B = a1
		C = fz
		D = fB
		E = fB
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto k
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fE + 1
bv:
	b1 = 20
	p = Fn6120(m, o)
	a = m.M
	if p == 0 {
		fF = 0
		A = b1
		B = o
		C = o
		D = fF
		E = fF
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	fI = 0
	t = Fn6121(m, p)
	a = m.M
	if t == 0 {
		fJ = 0
		O = b1
		I = o
		P = fI
		Q = fJ
		R = fJ
		S = p
		goto h
	}
	cx = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[122])))
	kj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[123])))
	kk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[124])))
	s = Fn6122(m, t, p, fK, fK, kj, kk)
	a = m.M
	if s == 0 {
		O = b1
		I = o
		P = fI
		Q = t
		R = 0
		S = p
		goto h
	}
	if p == o {
		goto bw
	}
	fL = 0
	kl = m.G1
	km = m.Env.PyDict_SetItemString(m, s, kl+95045, o)
	a = m.M
	if km < fL {
		O = b1
		I = o
		P = fL
		Q = t
		R = s
		S = p
		goto h
	}
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		i = 25
		j = t
		k = s
		l = p
		goto c
	}
	fO = 25
	fP = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[125])))
	ko = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[126])))
	kp = m.Env.PyDict_SetItem(m, U, kn, ko)
	a = m.M
	if kp < 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	bg = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[127])))
	kr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	ks = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	kt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[128])))
	V = Fn6123(m, bg+819664, kq, kr, ks, kt)
	a = m.M
	if V == 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = U
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh + 1
	if bh == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kw = m.G9
	kx = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[129])))
	if kv != kw {
		goto bx
	}
	ky = m.Env.PyDict_SetItem(m, s, fQ, V)
	a = m.M
	fR = ky
by:
	if 0 <= fR {
		goto bz
	}
	a3 = 25
	a4 = V
	a5 = t
	a6 = s
	a7 = p
	goto m
bx:
	kz = m.Env.PyObject_SetItem(m, s, fQ, V)
	a = m.M
	fR = kz
	goto by
bz:
	fS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[122])))
	av = Fn6124(m, t, kB, p, s)
	a = m.M
	if av == 0 {
		i = 20
		j = t
		k = s
		l = p
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	fU = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[84])))
	kE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[122])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, av)
	a = m.M
	if !(0 <= kF) {
		a3 = 20
		a4 = av
		a5 = t
		a6 = s
		a7 = p
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aE:
	fX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fX {
		goto aF
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fY
	if fY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		goto aG
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	f3 = 0
	cy = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[87])))
	f4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[130])))
	kH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[123])))
	b = Fn6122(m, f3, kG, f4, f4, kH, f3)
	a = m.M
	if b == 0 {
		d = 1
		e = 29
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = m.G9
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[87])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[131])))
	if kI != kJ {
		goto bA
	}
	kK = m.Env.PyDict_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kK
bB:
	cz = 0
	if cz <= f8 {
		goto bC
	}
	f = 35
	g = cz
	h = b
	goto b
bA:
	kL = m.Env.PyObject_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kL
	goto bB
bC:
	cA = 37
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		f = cA
		g = cz
		h = b
		goto b
	}
	f9 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[125])))
	kN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[120])))
	kO = m.Env.PyDict_SetItem(m, W, kM, kN)
	a = m.M
	if !(0 <= kO) {
		f = cA
		g = W
		h = b
		goto b
	}
	bi = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[132])))
	kQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[123])))
	kR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[84])))
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[133])))
	X = Fn6123(m, bi+819680, kP, kQ, kR, kS)
	a = m.M
	if X == 0 {
		f = cA
		g = W
		h = b
		goto b
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj + 1
	if bj == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kV = m.G9
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[134])))
	if kU != kV {
		goto bD
	}
	kX = m.Env.PyDict_SetItem(m, b, ga, X)
	a = m.M
	gb = kX
bE:
	gc = 0
	if gc <= gb {
		goto bF
	}
	i = 37
	j = gc
	k = X
	l = b
	goto c
bD:
	kY = m.Env.PyObject_SetItem(m, b, ga, X)
	a = m.M
	gb = kY
	goto bE
bF:
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aI:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		f = 50
		g = 0
		h = b
		goto b
	}
	gf = 50
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[125])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[126])))
	k1 = m.Env.PyDict_SetItem(m, Y, kZ, k0)
	a = m.M
	if !(0 <= k1) {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	bk = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[135])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[123])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[84])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[136])))
	Z = Fn6123(m, bk+819696, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bl {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl + 1
	if bl == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G9
	k9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[137])))
	if k7 != k8 {
		goto bG
	}
	la = m.Env.PyDict_SetItem(m, b, gh, Z)
	a = m.M
	gi = la
bH:
	if 0 <= gi {
		goto bI
	}
	f = 50
	g = Z
	h = b
	goto b
bG:
	lb = m.Env.PyObject_SetItem(m, b, gh, Z)
	a = m.M
	gi = lb
	goto bH
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	b2 = 54
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		f = b2
		g = 0
		h = b
		goto b
	}
	gl = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[138])))
	ld = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[107])))
	le = m.Env.PyDict_SetItem(m, F, lc, ld)
	a = m.M
	if le < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	gm = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[125])))
	lg = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[126])))
	lh = m.Env.PyDict_SetItem(m, F, lf, lg)
	a = m.M
	if lh < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	bm = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[139])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[123])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	ll = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[140])))
	aa = Fn6123(m, bm+819712, li, lj, lk, ll)
	a = m.M
	if aa == 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = F
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
	if bn == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lo = m.G9
	lp = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[141])))
	if ln != lo {
		goto bJ
	}
	lq = m.Env.PyDict_SetItem(m, b, gn, aa)
	a = m.M
	gp = lq
bK:
	gq = 0
	if gq <= gp {
		goto bL
	}
	i = 54
	j = gq
	k = aa
	l = b
	goto c
bJ:
	lr = m.Env.PyObject_SetItem(m, b, gn, aa)
	a = m.M
	gp = lr
	goto bK
bL:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aK
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 59
		g = 0
		h = b
		goto b
	}
	gt = 0
	cB = 59
	gu = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[142])))
	lt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[126])))
	lu = m.Env.PyDict_SetItem(m, G, ls, lt)
	a = m.M
	if lu < gt {
		i = cB
		j = gt
		k = G
		l = b
		goto c
	}
	gv = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[125])))
	lw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[126])))
	lx = m.Env.PyDict_SetItem(m, G, lv, lw)
	a = m.M
	if !(0 <= lx) {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	bo = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[143])))
	lz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123])))
	lA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[84])))
	lB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[144])))
	ab = Fn6123(m, bo+819728, ly, lz, lA, lB)
	a = m.M
	if ab == 0 {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
	if bp == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[145])))
	if lD != lE {
		goto bM
	}
	lG = m.Env.PyDict_SetItem(m, b, gw, ab)
	a = m.M
	gx = lG
bN:
	if 0 <= gx {
		goto bO
	}
	f = 59
	g = ab
	h = b
	goto b
bM:
	lH = m.Env.PyObject_SetItem(m, b, gw, ab)
	a = m.M
	gx = lH
	goto bN
bO:
	gy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gy {
		goto aL
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gz
	if gz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	bq = 62
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = bq
		g = 0
		h = b
		goto b
	}
	gA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[146])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[147])))
	lK = m.Env.PyDict_SetItem(m, v, lI, lJ)
	a = m.M
	if lK < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gB = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[148])))
	lM = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[107])))
	lN = m.Env.PyDict_SetItem(m, v, lL, lM)
	a = m.M
	if lN < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gC = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[125])))
	lP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[149])))
	lQ = m.Env.PyDict_SetItem(m, v, lO, lP)
	a = m.M
	if lQ < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	br = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[150])))
	lS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[123])))
	lT = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[84])))
	lU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[151])))
	ac = Fn6123(m, br+819744, lR, lS, lT, lU)
	a = m.M
	if ac == 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = v
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs + 1
	if bs == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[152])))
	if lW != lX {
		goto bP
	}
	lZ = m.Env.PyDict_SetItem(m, b, gD, ac)
	a = m.M
	gE = lZ
bQ:
	gF = 0
	if gF <= gE {
		goto bR
	}
	i = 62
	j = gF
	k = ac
	l = b
	goto c
bP:
	l1 = m.Env.PyObject_SetItem(m, b, gD, ac)
	a = m.M
	gE = l1
	goto bQ
bR:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		f = 75
		g = 0
		h = b
		goto b
	}
	gI = 75
	gJ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[125])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[121])))
	l4 = m.Env.PyDict_SetItem(m, ad, l2, l3)
	a = m.M
	if !(0 <= l4) {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	bt = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[153])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[123])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[154])))
	ae = Fn6123(m, bt+819760, l5, l6, l7, l8)
	a = m.M
	if ae == 0 {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mb = m.G9
	mc = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[155])))
	if ma != mb {
		goto bS
	}
	md = m.Env.PyDict_SetItem(m, b, gK, ae)
	a = m.M
	gL = md
bT:
	if 0 <= gL {
		goto bU
	}
	f = 75
	g = ae
	h = b
	goto b
bS:
	me = m.Env.PyObject_SetItem(m, b, gK, ae)
	a = m.M
	gL = me
	goto bT
bU:
	gM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gM {
		goto aN
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gN
	if gN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	cC = 83
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		f = cC
		g = 0
		h = b
		goto b
	}
	gO = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[125])))
	mg = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[126])))
	mh = m.Env.PyDict_SetItem(m, af, mf, mg)
	a = m.M
	if mh < 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	bv = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[156])))
	mj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	mk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[84])))
	ml = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[157])))
	ag = Fn6123(m, bv+819776, mi, mj, mk, ml)
	a = m.M
	if ag == 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
	if bw == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mo = m.G9
	mp = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[158])))
	if mn != mo {
		goto bV
	}
	mq = m.Env.PyDict_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mq
bW:
	gR = 0
	if gR <= gQ {
		goto bX
	}
	i = 83
	j = gR
	k = ag
	l = b
	goto c
bV:
	mr = m.Env.PyObject_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mr
	goto bW
bX:
	gS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		f = 86
		g = 0
		h = b
		goto b
	}
	gU = 86
	gV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[125])))
	mt = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[126])))
	mu = m.Env.PyDict_SetItem(m, ah, ms, mt)
	a = m.M
	if !(0 <= mu) {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	bx = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[159])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[123])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	my = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[160])))
	ai = Fn6123(m, bx+819792, mv, mw, mx, my)
	a = m.M
	if ai == 0 {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
	if by == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G9
	mC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[129])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, b, gW, ai)
	a = m.M
	gX = mD
bZ:
	if 0 <= gX {
		goto b0
	}
	f = 86
	g = ai
	h = b
	goto b
bY:
	mE = m.Env.PyObject_SetItem(m, b, gW, ai)
	a = m.M
	gX = mE
	goto bZ
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gY {
		goto aP
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gZ
	if gZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	g0 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[87])))
	mG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[130])))
	g1 = 29
	mH = m.G8
	aw = Fn6124(m, mH, mG, mF, b)
	a = m.M
	if aw == 0 {
		f = g1
		g = 0
		h = b
		goto b
	}
	mI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	g2 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[84])))
	mK = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[130])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, aw)
	a = m.M
	if mL < 0 {
		f = g1
		g = aw
		h = b
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g3 {
		goto aQ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g4
	if g4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 1
		e = 90
		goto a
	}
	g7 = 0
	cD = 90
	g8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[161])))
	mN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[107])))
	mO = m.Env.PyDict_SetItem(m, H, mM, mN)
	a = m.M
	if mO < g7 {
		f = cD
		g = g7
		h = H
		goto b
	}
	g9 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[125])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[126])))
	mR = m.Env.PyDict_SetItem(m, H, mP, mQ)
	a = m.M
	if !(0 <= mR) {
		f = cD
		g = 0
		h = H
		goto b
	}
	bz = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[162])))
	mT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[123])))
	mU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	mV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[163])))
	am = Fn6123(m, bz+819808, mS, mT, mU, mV)
	a = m.M
	if am == 0 {
		f = cD
		g = 0
		h = H
		goto b
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = H
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
	if bA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	ha = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[84])))
	mY = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[162])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, am)
	a = m.M
	if !(0 <= mZ) {
		bN = 90
		bO = am
		goto H
	}
	hb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hb {
		goto aS
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hc
	if hc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aS:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	hd = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[84])))
	m1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[164])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, a2)
	a = m.M
	if !(0 <= m2) {
		bN = 1
		bO = a2
		goto H
	}
	he = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < he {
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hf
	if hf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
aX:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na != 0 {
		goto g
	}
	nb = m.G1
	nc = m.G3
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+35610)
	a = m.M
	goto g
aZ:
	hL = 0
	goto a0
}
func Fn6327(m *base.Module, l0 int32) int32 {
	a := m.M
	var iU, b, iV, dm, iW, iX, iY, dn, do, bW, cp, dp, dq, dr, ds, dt int32
	var du, cq, iZ, i0, i1, i2, cr, dv, cs, dw, i3, dx, ct, i4, dy, i5 int32
	var dz, dA, dB, dC, dD, dE, dF, cu, y, bj, dG, dH, cv, i6, i7, aR int32
	var bX, at, i8, i9, dI, dJ, ja, dK, dL, cw, bk, jb, jc, cx, bY, cy int32
	var cz, bZ, b0, cA, b1, cB, cC, jd, je, dM, dN, b2, jf, b3, dO, dP int32
	var jg, dQ, dR, jh, O, dS, ji, dT, jj, dU, jk, dV, jl, dW, jm, dX int32
	var jn, dY, jo, dZ, jp, d0, d1, d2, cD, jq, jr, js, d3, jt, ju, d4 int32
	var bl, d5, d6, d7, d8, jv, jw, d9, jx, jy, jz, jA, cE, jB, jC, jD int32
	var jE, cF, jF, jG, ea, jH, jI, jJ, eb, jK, ec, ed, jL, jM, ee, jN int32
	var cG, au, jO, av, ef, jP, eg, aS, eh, jQ, jR, jS, ei, ej, ek, el int32
	var b4, jT, jU, jV, cH, jW, z, cI, em, en, aT, eo, aU, ep, jX, jY int32
	var jZ, eq, er, aV, es, j0, j1, j2, et, eu, aW, ev, j3, j4, j5, ew int32
	var ex, ey, ez, eA, j6, cJ, j7, aw, eB, j8, eC, aX, eD, j9, ka, kb int32
	var eE, eF, eG, eH, b5, kc, kd, ke, eI, kf, H, eJ, eK, b6, eL, aY int32
	var eM, kg, kh, ki, eN, eO, aZ, eP, kj, kk, kl, eQ, eR, eS, eT, km int32
	var kn, I, ko, kp, kq, kr, eU, eV, eW, eX, eY, b7, ks, kt, ku, eZ int32
	var kv, J, e0, e1, b8, e2, a0, e3, kw, kx, ky, e4, e5, a1, e6, kz int32
	var kA, kB, e7, e8, e9, fa, cK, kC, kD, fb, kE, ax, fc, kF, fd, a2 int32
	var fe, kG, kH, kI, ff, fg, fh, fi, cL, kJ, kK, fj, kL, ay, fk, kM int32
	var fl, a3, fm, kN, kO, kP, fn, fo, fp, fq, cM, kQ, kR, fr, kS, az int32
	var fs, kT, ft, a4, fu, kU, kV, kW, fv, fw, fx, fy, kX, kY, B, aA int32
	var a5, kZ, k0, aB, k1, k2, a6, aC, fz, fA, fB, fC, k3, k4, a7, fD int32
	var a8, cN, fE, fF, fG, fH, a9, fI, fJ, fK, fL, cO, fM, k5, k6, k7 int32
	var fN, fO, k8, k9, K, la, lb, ba, aD, fP, fQ, fR, fS, lc, ld, bb int32
	var fT, bc, fU, fV, fW, fX, bd, fY, fZ, f0, f1, f2, f3, le, lf, lg int32
	var f4, f5, lh, li, be, f6, f7, q, f8, f9, ga, gb, p, gc, gd, s int32
	var cP, ge, lj, lk, h, gf, ll, lm, gg, gh, bf, A, gi, gj, ln, lo int32
	var lp, gk, gl, lq, lr, ls, cQ, gm, lt, lu, lv, bm, lw, lx, ly, lz int32
	var P, lA, bn, lB, lC, lD, gn, lE, lF, gp, gq, gr, gs, bo, C, gt int32
	var gu, lG, lH, lI, cR, gv, lJ, lK, lL, bp, lM, lN, lO, lP, Q, lQ int32
	var bq, lR, lS, lT, gw, lU, lV, gx, gy, gz, gA, br, D, gB, gC, lW int32
	var lX, lY, cS, gD, lZ, l1, l2, bs, l3, l4, l5, l6, R, l7, bt, l8 int32
	var l9, ma, gE, mb, mc, gF, gG, gH, gI, gJ, md, me, aE, mf, gK, gL int32
	var mg, mh, mi, gM, gN, gO, gP, gQ, gR, gS, gT, mj, mk, bg, r, gU int32
	var gV, gW, f, gX, gY, gZ, g, cT, g0, ml, mm, c, g1, mn, mo, g2 int32
	var g3, aF, t, g4, g5, mp, mq, mr, g6, g7, ms, mt, mu, g8, g9, mv int32
	var mw, mx, cU, ha, my, mz, mA, bu, mB, mC, mD, mE, L, mF, mG, cV int32
	var hb, bv, mH, mI, mJ, hc, mK, mL, hd, he, hf, hg, bw, E, hh, hi int32
	var mM, mN, mO, cW, hj, mP, mQ, mR, bx, mS, mT, mU, mV, S, mW, by int32
	var mX, mY, mZ, hk, m0, m1, hl, hm, hn, ho, b9, T, cX, hp, m2, m3 int32
	var m4, bz, m5, m6, m7, m8, U, m9, bA, na, nb, nc, hq, nd, ne, hr int32
	var hs, ht, hu, bB, F, hv, hw, nf, ng, nh, cY, hx, ni, nj, nk, bC int32
	var nl, nm, nn, no, V, np, bD, nq, nr, ns, hy, nt, nu, hz, hA, hB int32
	var hC, bE, W, cZ, hD, nv, nw, nx, bF, ny, nz, nA, nB, aG, nC, bG int32
	var hE, nD, nE, aH, hF, hG, nF, nG, nH, hH, nI, nJ, hI, hJ, hK, hL int32
	var bH, G, hM, hN, nK, nL, nM, c0, hO, nN, nO, nP, bI, nQ, nR, nS int32
	var nT, X, nU, bJ, nV, nW, nX, hP, nY, nZ, hQ, hR, hS, hT, n0, n1 int32
	var aI, hU, n2, hV, hW, n3, n4, n5, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var bh, h5, h6, n6, n7, n8, h7, h8, ak, al, am, h9, bi, ia, an, ao int32
	var ap, aq, ar, as, ib, i, j, k, l, n, o, ic, Y, Z, aa, id int32
	var ca, ie, ig, ih, ii, ij, ik, il, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, im, da, db, dc, dd, cb, cc, cd, ce, cf, de, ab, ac, u, v int32
	var w, x, cg, aJ, aK, aL, df, in, io, ip, iq, ir, is, it, ad, ae int32
	var af, ag, ah, N, ai, aj, iu, iv, ch, ci, cj, ck, cl, cm, cn, iw int32
	var ix, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, iy, iz, aM int32
	var aN, aO, aP, aQ, iA, iB, iC, iD, iE, iF, iG, iH, iI, dg, dh, iJ int32
	var iK, n9, oa, ob, di, dj, iL, iM, iN, iO, d, e, oc, iP, od, oe int32
	var dk, iQ, co, of, iR, iS, og, oh, oi, oj, ok, ol, iT, dl int32
	_, _, _, _, _, _, _, _, _, _, _, _ = i3, lA, lQ, l7, mf, mF, mW, m9, np, nC, nU, n2
	iU = m.G0
	b = iU - 256
	m.G0 = b
	iV = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[165])))
	if dm == 0 {
		goto a0
	}
	if dm != l0 {
		goto a1
	}
	dl = 0
J:
	m.G0 = b + 256
	return dl
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn + 1
a2:
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[165]))) = l0
	bW = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[166]))) = bW
	cp = 0
	if bW != 0 {
		goto a3
	}
	d = cp
	e = 1
a:
	oc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[165])))
	if iP == 0 {
		goto a4
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[166])))
	if d^1|base.B2i32(oe == 0) != 0 {
		co = iP
		goto a5
	}
	dk = m.G1
	Fn6343(m, dk+70140, e, dk+3353)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[165])))
	if iQ == 0 {
		goto h
	}
	co = iQ
a5:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[165]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iR {
		goto h
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iS
	if iS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
h:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[165])))
	if ol != 0 {
		goto a6
	}
	iT = -1
a7:
	dl = iT
	goto J
a1:
	iW = m.G1
	iX = m.G6
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.Env.PyErr_SetString(m, iY, iW+121420)
	a = m.M
	dl = -1
	goto J
a3:
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
a8:
	dq = m.G1
	dr = m.Env.PyImport_AddModuleRef(m, dq+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[167]))) = dr
	if dr == 0 {
		d = cp
		e = 1
		goto a
	}
	ds = m.G1
	dt = m.Env.PyImport_AddModuleRef(m, ds+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[168]))) = dt
	if dt == 0 {
		d = cp
		e = 1
		goto a
	}
	du = 0
	cq = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[165])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[167])))
	i1 = m.Env.PyObject_SetAttrString(m, iZ, cq+93996, i0)
	a = m.M
	if !(du <= i1) {
		d = du
		e = 1
		goto a
	}
	i2 = m.G7
	cr = *(*int32)(unsafe.Add(a, uint32(i2)))
	if cr&-65536 == 51314688 {
		goto a9
	}
	dv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cr)>>(uint(dv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs + 70145
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs + 53884
	dw = b + 48
	i3 = m.Env.PyOS_snprintf(m, dw, int32(200), cs+71310, b+dv)
	a = m.M
	dx = 1
	ct = 0
	i4 = m.Env.PyErr_WarnEx(m, ct, dw, dx)
	a = m.M
	if i4 < ct {
		d = ct
		e = dx
		goto a
	}
a9:
	dy = 0
	i5 = m.G1
	dz = m.Env.PyTuple_New(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[169]))) = dz
	if dz == 0 {
		d = dy
		e = 1
		goto a
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyBytes_FromStringAndSize(m, dB+122704, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[170]))) = dC
	if dC == 0 {
		d = dA
		e = 1
		goto a
	}
	dD = 0
	dE = m.G1
	dF = m.Env.PyUnicode_FromStringAndSize(m, dE+122704, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[171]))) = dF
	if dF == 0 {
		d = dD
		e = 1
		goto a
	}
	cu = 0
	y = m.Env.PyBytes_FromStringAndSize(m, cu, int32(2807))
	a = m.M
	if y == cu {
		d = cu
		e = 1
		goto a
	}
	bj = y + 16
	dG = 0
	dH = dG
	cv = dG
ba:
	i6 = m.G1
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6+421264+cv))))
	aR = dH
	bX = i7 | 65280
	at = cv + 1
bb:
	if bX&1 == 0 {
		goto bc
	}
	i8 = m.G1
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8+421264+at))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aR))) = uint8(i9)
	dI = 1
	bZ = aR + dI
	b0 = at + dI
bd:
	if 2807 <= uint32(bZ) {
		goto be
	}
	if bX&512 == 0 {
		dH = bZ
		cv = b0
		goto ba
	}
	aR = bZ
	bX = int32(uint32(bX) >> 1)
	at = b0
	goto bb
be:
	if b0 != 1631 {
		goto bf
	}
	cA = 0
	b1 = cA
	cB = cA
	cC = cA
bg:
	jd = m.G1
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd+420832+b1))))
	dM = je & 511
	dN = 0
	b2 = m.Env.PyUnicode_DecodeUTF8(m, bj+cB, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	if b2 == dN {
		b3 = b2
		goto K
	}
	if uint32(cC) < 20 {
		b3 = b2
		goto K
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b3 = jf
K:
	if b3 != 0 {
		goto bh
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	d = 0
	e = 1
	goto a
bc:
	dJ = at + 2
	ja = m.G1
	dK = ja + 421264 + at
	dL = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	cw = dL & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dK+1))))
	if dL <= -1 {
		goto bi
	}
	cx = dJ
	bY = bk
	cy = cw
L:
	cz = bY + 3
	if cz == 0 {
		goto bj
	}
	base.MemoryCopy(m, bj+aR, bj+(aR-(cy+bY))+-3, cz)
bj:
	bZ = cz + aR
	b0 = cx
	goto bd
bi:
	if !(base.I32_extend8_s(bk) < 0) {
		cx = dJ
		bY = bk & 31
		cy = bk<<2&384 + cw
		goto L
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+421264+at+2))))
	cx = at + 3
	bY = jc
	cy = bk<<7&16256 + cw
	goto L
M:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = iN
	e = iO
	goto a
bf:
	n9 = m.G1
	oa = m.G6
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.Env.PyErr_SetString(m, ob, n9+70322)
	a = m.M
	di = 1
	dj = 0
	iL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iL {
		d = dj
		e = di
		goto a
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iM
	if iM != 0 {
		d = dj
		e = di
		goto a
	}
	iN = dj
	iO = di
	goto M
bk:
	jh = m.G1
	O = bj + dQ
	dS = m.Env.PyBytes_FromStringAndSize(m, O, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[172]))) = dS
	if dS == 0 {
		goto d
	}
	ji = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, O+20, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[173]))) = dT
	if dT == 0 {
		goto d
	}
	jj = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, O+58, int32(85))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[174]))) = dU
	if dU == 0 {
		goto d
	}
	jk = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, O+143, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[175]))) = dV
	if dV == 0 {
		goto d
	}
	jl = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, O+162, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[176]))) = dW
	if dW == 0 {
		goto d
	}
	jm = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, O+177, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[177]))) = dX
	if dX == 0 {
		goto d
	}
	jn = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, O+199, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[178]))) = dY
	if dY == 0 {
		goto d
	}
	jo = m.G1
	dZ = m.Env.PyBytes_FromStringAndSize(m, O+244, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[179]))) = dZ
	if dZ == 0 {
		goto d
	}
	jp = m.G1
	d0 = m.Env.PyBytes_FromStringAndSize(m, O+358, int32(79))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[180]))) = d0
	if d0 == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto N
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	cD = 124
bl:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq+955972+cD)))
	js = m.Env.PyObject_Hash(m, jr)
	a = m.M
	if js == -1 {
		goto s
	}
	d3 = cD + 4
	if d3 != 592 {
		cD = d3
		goto bl
	}
	jt = m.Env.PyErr_Occurred(m)
	a = m.M
	if jt != 0 {
		goto e
	}
	ju = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ju
	d4 = 1
	bl = m.Env.PyTuple_Pack(m, d4, b)
	a = m.M
	if bl == 0 {
		goto bm
	}
	d5 = m.G1
	d6 = Fn6328(m, 0, d5+823088, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[181]))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d7 {
		d9 = d6
		goto bn
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d8
	if d8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bo:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[181])))
	d9 = jw
bn:
	if d9 != 0 {
		goto O
	}
bm:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto O
	}
	d = d4
	e = 1
	goto a
bh:
	jg = m.G1
	*(*int32)(unsafe.Add(a, uint32(jg+955972+b1+124))) = b3
	dQ = cB + dM
	dR = cC + 1
	if dR != 108 {
		b1 = b1 + 4
		cB = dQ
		cC = dR
		goto bg
	}
	goto bk
d:
	dg = 1
	dh = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		d = dh
		e = dg
		goto a
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK == 0 {
		iN = dh
		iO = dg
		goto M
	}
	d = dh
	e = dg
	goto a
e:
	iI = 1
	d = iI
	e = iI
	goto a
O:
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy != 0 {
		goto e
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[182])))
	if jA == 0 {
		goto bp
	}
	cE = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[165])))
	jC = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[183])))
	jD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[184])))
	jE = m.Env.PyObject_SetAttr(m, jB, jC, jD)
	a = m.M
	if jE < 0 {
		goto e
	}
bp:
	cF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cF == 0 {
		goto e
	}
	jF = m.G1
	jG = m.Env.PyDict_GetItemString(m, cF, jF+70145)
	a = m.M
	if jG != 0 {
		goto bq
	}
	ea = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[165])))
	jI = m.Env.PyDict_SetItemString(m, cF, ea+70145, jH)
	a = m.M
	if jI < 0 {
		goto e
	}
bq:
	jJ = Fn6329(m)
	a = m.M
	if jJ < 0 {
		goto e
	}
	eb = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jK
	ec = 1
	ed = m.Env.PyTuple_FromArray(m, b+48, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[186]))) = ed
	if ed == 0 {
		d = ec
		e = 1
		goto a
	}
	jL = Fn6330(m)
	a = m.M
	if jL < 0 {
		goto e
	}
	jM = Fn6331(m)
	a = m.M
	if jM < 0 {
		goto e
	}
	ee = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jN
	cG = 0
	au = 1
	jO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[188])))
	av = Fn6332(m, jO, b+48, au, cG, cG)
	a = m.M
	if av == 0 {
		d = au
		e = 5
		goto a
	}
	ef = 5
	jP = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[187])))
	aS = Fn6333(m, av, eg)
	a = m.M
	if aS == 0 {
		aJ = ef
		aK = cG
		aL = av
		goto l
	}
	eh = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[166])))
	jS = m.Env.PyDict_SetItem(m, jR, eg, aS)
	a = m.M
	if jS < eh {
		u = aS
		v = ef
		w = eh
		x = av
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	b4 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	cH = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[192])))
	z = Fn6332(m, jW, b+48, 3, cH, cH)
	a = m.M
	if z != 0 {
		goto br
	}
	d = au
	e = 6
	goto a
n:
	if aQ == 0 {
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto t
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	if aP == 0 {
		goto u
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iC {
		goto u
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iD
	if iD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	if aN == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if aO == 0 {
		d = au
		e = aM
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iG {
		d = au
		e = aM
		goto a
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iH
	if iH != 0 {
		d = au
		e = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = au
	e = aM
	goto a
w:
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		aM = bQ
		aN = bR
		aO = bS
		aP = bT
		aQ = bU
		goto n
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		aM = bQ
		aN = bR
		aO = bS
		aP = bT
		aQ = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	aM = bQ
	aN = bR
	aO = bS
	aP = bT
	aQ = bU
	goto n
o:
	if bP == 0 {
		aM = bK
		aN = bL
		aO = bM
		aP = bN
		aQ = bO
		goto n
	}
	bQ = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bP
	goto w
R:
	iw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iw {
		bK = ci
		bL = cj
		bM = ck
		bN = cl
		bO = cm
		bP = cn
		goto o
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ix
	if ix != 0 {
		bK = ci
		bL = cj
		bM = ck
		bN = cl
		bO = cm
		bP = cn
		goto o
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bK = ci
	bL = cj
	bM = ck
	bN = cl
	bO = cm
	bP = cn
	goto o
i:
	iu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iu {
		goto S
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iv
	if iv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if ad == 0 {
		bK = ae
		bL = af
		bM = ag
		bN = ah
		bO = ai
		bP = aj
		goto o
	}
	ch = ad
	ci = ae
	cj = af
	ck = ag
	cl = ah
	cm = ai
	cn = aj
	goto R
T:
	it = 0
	ad = it
	ae = in
	af = io
	ag = ip
	ah = iq
	N = ir
	ai = is
	aj = it
	goto i
l:
	df = 0
	in = aJ
	io = df
	ip = aK
	iq = df
	ir = aL
	is = df
	goto T
c:
	cg = 0
	ad = u
	ae = v
	af = cg
	ag = w
	ah = cg
	N = x
	ai = cg
	aj = cg
	goto i
br:
	cI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[191])))
	en = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[190])))
	aT = 6
	eo = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[189])))
	aU = Fn6333(m, z, eo)
	a = m.M
	if aU == 0 {
		aJ = aT
		aK = cH
		aL = z
		goto l
	}
	ep = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[166])))
	jZ = m.Env.PyDict_SetItem(m, jY, eo, aU)
	a = m.M
	if jZ < ep {
		u = aU
		v = aT
		w = ep
		x = z
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eq {
		goto U
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = er
	if er != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	aV = Fn6333(m, z, en)
	a = m.M
	if aV == 0 {
		ab = aT
		ac = z
		goto f
	}
	es = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[166])))
	j2 = m.Env.PyDict_SetItem(m, j1, en, aV)
	a = m.M
	if j2 < es {
		u = aV
		v = aT
		w = es
		x = z
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	aW = Fn6333(m, z, em)
	a = m.M
	if aW == 0 {
		ab = aT
		ac = z
		goto f
	}
	ev = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[166])))
	j5 = m.Env.PyDict_SetItem(m, j4, em, aW)
	a = m.M
	if j5 < ev {
		u = aW
		v = aT
		w = ev
		x = z
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
W:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	eA = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	cJ = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[194])))
	aw = Fn6332(m, j7, b+48, 1, cJ, cJ)
	a = m.M
	if aw != 0 {
		goto bs
	}
	d = 1
	e = 8
	goto a
f:
	aJ = ab
	aK = 0
	aL = ac
	goto l
bs:
	eB = 8
	j8 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[193])))
	aX = Fn6333(m, aw, eC)
	a = m.M
	if aX == 0 {
		aJ = eB
		aK = cJ
		aL = aw
		goto l
	}
	eD = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[166])))
	kb = m.Env.PyDict_SetItem(m, ka, eC, aX)
	a = m.M
	if kb < eD {
		u = aX
		v = eB
		w = eD
		x = aw
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto Z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	b5 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[197])))
	eI = 2
	kf = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[198])))
	H = Fn6332(m, ke, b+48, eI, kf, eI)
	a = m.M
	if H == 0 {
		d = 1
		e = 10
		goto a
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[196])))
	b6 = 10
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[195])))
	aY = Fn6333(m, H, eL)
	a = m.M
	if aY == 0 {
		ab = b6
		ac = H
		goto f
	}
	eM = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[166])))
	ki = m.Env.PyDict_SetItem(m, kh, eL, aY)
	a = m.M
	if ki < eM {
		u = aY
		v = b6
		w = eM
		x = H
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	aZ = Fn6333(m, H, eK)
	a = m.M
	if aZ == 0 {
		ab = b6
		ac = H
		goto f
	}
	eP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[166])))
	kl = m.Env.PyDict_SetItem(m, kk, eK, aZ)
	a = m.M
	if kl < eP {
		u = aZ
		v = b6
		w = eP
		x = H
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		goto ab
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[189])))
	I = Fn6334(m, kn)
	a = m.M
	if I == 0 {
		d = 1
		e = 12
		goto a
	}
	ko = m.G22
	if I == ko {
		goto ad
	}
	kp = m.G21
	if I == kp {
		goto ad
	}
	kq = m.G5
	if I != kq {
		goto bt
	}
ad:
	kr = m.G22
	eW = base.B2i32(I == kr)
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto ae
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	if eW == 0 {
		goto p
	}
	b7 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[201])))
	eZ = 2
	kv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[202])))
	J = Fn6332(m, ku, b+48, eZ, kv, eZ)
	a = m.M
	if J != 0 {
		goto bv
	}
	d = 1
	e = 13
	goto a
bt:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if eU <= eV {
		eW = eV
		goto bu
	}
	aJ = 12
	aK = eU
	aL = I
	goto l
q:
	de = 0
	ad = cb
	ae = cc
	af = de
	ag = cd
	ah = de
	N = ce
	ai = de
	aj = cf
	goto i
x:
	dd = 0
	bQ = da
	bR = dd
	bS = db
	bT = dd
	bU = dd
	bV = dc
	goto w
y:
	im = 0
	ch = c5
	ci = c6
	cj = im
	ck = im
	cl = c7
	cm = c8
	cn = c9
	goto R
z:
	c5 = c1
	c6 = c2
	c7 = 0
	c8 = c3
	c9 = c4
	goto y
af:
	c1 = ik
	c2 = 19
	c3 = 0
	c4 = il
	goto z
ag:
	ij = 0
	bQ = ie
	bR = ij
	bS = ig
	bT = ij
	bU = ih
	bV = ii
	goto w
r:
	cb = s
	cc = ca
	cd = 0
	ce = h
	cf = p
	goto q
g:
	id = 0
	ad = s
	ae = Y
	af = id
	ag = Z
	ah = id
	N = h
	ai = aa
	aj = p
	goto i
b:
	ic = 0
	ad = i
	ae = j
	af = ic
	ag = k
	ah = l
	N = n
	ai = ic
	aj = o
	goto i
j:
	ib = 0
	ad = ib
	ae = an
	af = ao
	ag = ap
	ah = aq
	N = ar
	ai = ib
	aj = as
	goto i
p:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[196])))
	be = Fn6334(m, li)
	a = m.M
	if be != 0 {
		goto bw
	}
	d = 1
	e = 22
	goto a
bv:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[200])))
	b8 = 13
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[199])))
	a0 = Fn6333(m, J, e2)
	a = m.M
	if a0 == 0 {
		ab = b8
		ac = J
		goto f
	}
	e3 = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[166])))
	ky = m.Env.PyDict_SetItem(m, kx, e2, a0)
	a = m.M
	if ky < e3 {
		u = a0
		v = b8
		w = e3
		x = J
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e4 {
		goto ah
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5
	if e5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	a1 = Fn6333(m, J, e1)
	a = m.M
	if a1 == 0 {
		ab = b8
		ac = J
		goto f
	}
	e6 = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[166])))
	kB = m.Env.PyDict_SetItem(m, kA, e1, a1)
	a = m.M
	if kB < e6 {
		u = a1
		v = b8
		w = e6
		x = J
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	cK = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[204])))
	fb = 1
	kE = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[205])))
	ax = Fn6332(m, kD, b+48, fb, kE, fb)
	a = m.M
	if ax == 0 {
		d = 1
		e = 14
		goto a
	}
	fc = 14
	kF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[203])))
	a2 = Fn6333(m, ax, fd)
	a = m.M
	if a2 == 0 {
		ab = fc
		ac = ax
		goto f
	}
	fe = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[166])))
	kI = m.Env.PyDict_SetItem(m, kH, fd, a2)
	a = m.M
	if kI < fe {
		u = a2
		v = fc
		w = fe
		x = ax
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	cL = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[207])))
	fj = 1
	kL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[208])))
	ay = Fn6332(m, kK, b+48, fj, kL, fj)
	a = m.M
	if ay == 0 {
		d = 1
		e = 15
		goto a
	}
	fk = 15
	kM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[206])))
	a3 = Fn6333(m, ay, fl)
	a = m.M
	if a3 == 0 {
		ab = fk
		ac = ay
		goto f
	}
	fm = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[166])))
	kP = m.Env.PyDict_SetItem(m, kO, fl, a3)
	a = m.M
	if kP < fm {
		u = a3
		v = fk
		w = fm
		x = ay
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		goto am
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
am:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto an
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
an:
	cM = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[210])))
	fr = 1
	kS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[211])))
	az = Fn6332(m, kR, b+48, fr, kS, fr)
	a = m.M
	if az == 0 {
		d = 1
		e = 16
		goto a
	}
	fs = 16
	kT = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[209])))
	a4 = Fn6333(m, az, ft)
	a = m.M
	if a4 == 0 {
		ab = fs
		ac = az
		goto f
	}
	fu = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[166])))
	kW = m.Env.PyDict_SetItem(m, kV, ft, a4)
	a = m.M
	if kW < fu {
		u = a4
		v = fs
		w = fu
		x = az
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	fx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fx {
		goto ap
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fy
	if fy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[187])))
	B = Fn6334(m, kY)
	a = m.M
	if B == 0 {
		d = 1
		e = 18
		goto a
	}
	aA = 0
	a5 = 18
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[203])))
	aB = Fn6334(m, k0)
	a = m.M
	if aB == aA {
		aJ = a5
		aK = aA
		aL = B
		goto l
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[196])))
	a6 = Fn6334(m, k2)
	a = m.M
	if a6 == 0 {
		u = aB
		v = a5
		w = aA
		x = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = Fn6335(m, b+48, 2)
	a = m.M
	if aC == 0 {
		cb = aB
		cc = a5
		cd = aA
		ce = B
		cf = a6
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fB {
		goto ar
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fC
	if fC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[200])))
	a7 = Fn6334(m, k4)
	a = m.M
	if a7 == 0 {
		fD = 0
		in = a5
		io = fD
		ip = aA
		iq = fD
		ir = B
		is = aC
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a8 == 0 {
		cN = 0
		ad = cN
		ae = a5
		af = cN
		ag = aA
		ah = cN
		N = B
		ai = aC
		aj = a7
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto as
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	fG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fG {
		goto at
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fH
	if fH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
at:
	a9 = Fn6336(m, B, a8)
	a = m.M
	if a9 == 0 {
		u = a8
		v = a5
		w = aA
		x = B
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto au
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		goto av
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL
	if fL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
av:
	cO = 0
	fM = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[166])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[212])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, a9)
	a = m.M
	if !(cO <= k7) {
		da = 18
		db = cO
		dc = a9
		goto x
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fN {
		goto aw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aw:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[187])))
	K = Fn6334(m, k9)
	a = m.M
	if K == 0 {
		d = 1
		e = 19
		goto a
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[203])))
	ba = Fn6334(m, lb)
	a = m.M
	if ba == 0 {
		da = 19
		db = cO
		dc = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	aD = Fn6335(m, b+48, 1)
	a = m.M
	if aD == 0 {
		ik = ba
		il = K
		goto af
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fP {
		goto ax
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fQ
	if fQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ax:
	fR = 0
	fS = 19
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[200])))
	bb = Fn6334(m, ld)
	a = m.M
	if bb == 0 {
		fT = 0
		an = fS
		ao = fT
		ap = fR
		aq = fT
		ar = aD
		as = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bc == 0 {
		cb = bb
		cc = fS
		cd = fR
		ce = aD
		cf = K
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fU {
		goto ay
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fV
	if fV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto az
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
az:
	bd = Fn6336(m, K, bc)
	a = m.M
	if bd == 0 {
		ie = 19
		ig = 0
		ih = bc
		ii = K
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	f0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f0 {
		goto aB
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f1
	if f1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	f2 = 0
	f3 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[166])))
	lf = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[213])))
	lg = m.Env.PyDict_SetItem(m, le, lf, bd)
	a = m.M
	if lg < f2 {
		ik = bd
		il = f2
		goto af
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto p
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	f6 = 22
	f7 = 0
	q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if q == 0 {
		f8 = 0
		c5 = be
		c6 = f6
		c7 = f7
		c8 = f8
		c9 = f8
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f9 {
		goto aC
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ga
	if ga != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aC:
	gb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gb {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gb + 1
bx:
	p = Fn6337(m, q)
	a = m.M
	if p == 0 {
		c5 = q
		c6 = f6
		c7 = f7
		c8 = q
		c9 = 0
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto aD
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	s = Fn6338(m, p)
	a = m.M
	if s == 0 {
		ie = 22
		ig = 0
		ih = q
		ii = p
		goto ag
	}
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[214])))
	lj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[215])))
	lk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[216])))
	h = Fn6339(m, s, p, ge, ge, lj, lk)
	a = m.M
	if h == 0 {
		c1 = s
		c2 = 22
		c3 = q
		c4 = p
		goto z
	}
	if p == q {
		goto by
	}
	gf = 0
	ll = m.G1
	lm = m.Env.PyDict_SetItemString(m, h, ll+95045, q)
	a = m.M
	if !(gf <= lm) {
		Y = 22
		Z = gf
		aa = q
		goto g
	}
by:
	gg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gg {
		goto aE
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gh
	if gh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aE:
	bf = 32
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		ca = bf
		goto r
	}
	gi = 0
	gj = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[217])))
	lo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[199])))
	lp = m.Env.PyDict_SetItem(m, A, ln, lo)
	a = m.M
	if lp < gi {
		Y = bf
		Z = gi
		aa = A
		goto g
	}
	gk = 0
	gl = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[218])))
	lr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[219])))
	ls = m.Env.PyDict_SetItem(m, A, lq, lr)
	a = m.M
	if ls < gk {
		Y = bf
		Z = gk
		aa = A
		goto g
	}
	cQ = 0
	gm = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[220])))
	lu = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[221])))
	lv = m.Env.PyDict_SetItem(m, A, lt, lu)
	a = m.M
	if lv < cQ {
		Y = bf
		Z = cQ
		aa = A
		goto g
	}
	bm = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[222])))
	lx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[215])))
	ly = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[166])))
	lz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[223])))
	P = Fn6340(m, bm+822944, lw, lx, ly, lz)
	a = m.M
	if P == 0 {
		Y = bf
		Z = cQ
		aa = A
		goto g
	}
	lA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	if bn == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	lB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lC = m.G9
	lD = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[224])))
	if lB != lC {
		goto bz
	}
	lE = m.Env.PyDict_SetItem(m, h, gn, P)
	a = m.M
	gp = lE
bA:
	gq = 0
	if gp < gq {
		i = s
		j = bf
		k = gq
		l = P
		n = h
		o = p
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	bo = 37
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		ca = bo
		goto r
	}
	gt = 0
	gu = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[193])))
	lH = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[203])))
	lI = m.Env.PyDict_SetItem(m, C, lG, lH)
	a = m.M
	if lI < gt {
		i = s
		j = bo
		k = gt
		l = C
		n = h
		o = p
		goto b
	}
	cR = 0
	gv = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[220])))
	lK = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[200])))
	lL = m.Env.PyDict_SetItem(m, C, lJ, lK)
	a = m.M
	if lL < cR {
		i = s
		j = bo
		k = cR
		l = C
		n = h
		o = p
		goto b
	}
	bp = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[225])))
	lN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[215])))
	lO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[166])))
	lP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[226])))
	Q = Fn6340(m, bp+822960, lM, lN, lO, lP)
	a = m.M
	if Q == 0 {
		i = s
		j = bo
		k = cR
		l = C
		n = h
		o = p
		goto b
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = C
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
	if bq == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	lR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lS = m.G9
	lT = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[227])))
	if lR != lS {
		goto bB
	}
	lU = m.Env.PyDict_SetItem(m, h, gw, Q)
	a = m.M
	gx = lU
bC:
	gy = 0
	if gx < gy {
		Y = bo
		Z = gy
		aa = Q
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto aG
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	br = 40
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ca = br
		goto r
	}
	gB = 0
	gC = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[228])))
	lX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[200])))
	lY = m.Env.PyDict_SetItem(m, D, lW, lX)
	a = m.M
	if lY < gB {
		Y = br
		Z = gB
		aa = D
		goto g
	}
	cS = 0
	gD = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[220])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[200])))
	l2 = m.Env.PyDict_SetItem(m, D, lZ, l1)
	a = m.M
	if l2 < cS {
		Y = br
		Z = cS
		aa = D
		goto g
	}
	bs = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[229])))
	l4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[215])))
	l5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[166])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[230])))
	R = Fn6340(m, bs+822976, l3, l4, l5, l6)
	a = m.M
	if R == 0 {
		Y = br
		Z = cS
		aa = D
		goto g
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = D
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	if bt == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l9 = m.G9
	ma = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[231])))
	if l8 != l9 {
		goto bD
	}
	mb = m.Env.PyDict_SetItem(m, h, gE, R)
	a = m.M
	gF = mb
bE:
	gG = 0
	if gF < gG {
		i = s
		j = br
		k = gG
		l = R
		n = h
		o = p
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aH
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	gJ = 22
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[214])))
	aE = Fn6341(m, s, me, p, h)
	a = m.M
	if aE == 0 {
		ca = gJ
		goto r
	}
	mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	gK = 0
	gL = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[166])))
	mh = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[214])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, aE)
	a = m.M
	if mi < gK {
		i = s
		j = gJ
		k = gK
		l = aE
		n = h
		o = p
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gM {
		goto aI
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gN
	if gN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto aJ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gP
	if gP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	gQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gQ {
		goto aK
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gR
	if gR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gS {
		goto aL
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gT
	if gT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[195])))
	bg = Fn6334(m, mk)
	a = m.M
	if bg != 0 {
		goto bF
	}
	d = 1
	e = 66
	goto a
bz:
	lF = m.Env.PyObject_SetItem(m, h, gn, P)
	a = m.M
	gp = lF
	goto bA
bB:
	lV = m.Env.PyObject_SetItem(m, h, gw, Q)
	a = m.M
	gx = lV
	goto bC
bD:
	mc = m.Env.PyObject_SetItem(m, h, gE, R)
	a = m.M
	gF = mc
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	r = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if r == 0 {
		da = 66
		db = 0
		dc = bg
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gU {
		goto aM
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gV
	if gV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	gW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gW + 1
bG:
	f = Fn6337(m, r)
	a = m.M
	if f == 0 {
		c1 = r
		c2 = 66
		c3 = 0
		c4 = r
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aN:
	gZ = 0
	g = Fn6338(m, f)
	a = m.M
	if g == 0 {
		u = r
		v = 66
		w = gZ
		x = f
		goto c
	}
	cT = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[232])))
	ml = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[215])))
	mm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[233])))
	c = Fn6339(m, g, f, g0, g0, ml, mm)
	a = m.M
	if c == 0 {
		cb = r
		cc = 66
		cd = gZ
		ce = f
		cf = g
		goto q
	}
	if f == r {
		goto bH
	}
	g1 = 0
	mn = m.G1
	mo = m.Env.PyDict_SetItemString(m, c, mn+95045, r)
	a = m.M
	if !(g1 <= mo) {
		i = r
		j = 66
		k = g1
		l = c
		n = f
		o = g
		goto b
	}
bH:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		goto aO
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	aF = 73
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bi = aF
		goto m
	}
	g4 = 0
	g5 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[234])))
	mq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[235])))
	mr = m.Env.PyDict_SetItem(m, t, mp, mq)
	a = m.M
	if mr < g4 {
		i = t
		j = aF
		k = g4
		l = c
		n = f
		o = g
		goto b
	}
	g6 = 0
	g7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[236])))
	mt = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[206])))
	mu = m.Env.PyDict_SetItem(m, t, ms, mt)
	a = m.M
	if mu < g6 {
		i = t
		j = aF
		k = g6
		l = c
		n = f
		o = g
		goto b
	}
	g8 = 0
	g9 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[237])))
	mw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[238])))
	mx = m.Env.PyDict_SetItem(m, t, mv, mw)
	a = m.M
	if mx < g8 {
		i = t
		j = aF
		k = g8
		l = c
		n = f
		o = g
		goto b
	}
	cU = 0
	ha = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[220])))
	mz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[221])))
	mA = m.Env.PyDict_SetItem(m, t, my, mz)
	a = m.M
	if mA < cU {
		i = t
		j = aF
		k = cU
		l = c
		n = f
		o = g
		goto b
	}
	bu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[239])))
	mC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[215])))
	mD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[166])))
	mE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[240])))
	L = Fn6340(m, bu+822992, mB, mC, mD, mE)
	a = m.M
	if L == 0 {
		i = t
		j = aF
		k = cU
		l = c
		n = f
		o = g
		goto b
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mG = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = cV
	hb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = t
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bv + 1
	if bv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G9
	mJ = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[224])))
	if mH != mI {
		goto bJ
	}
	mK = m.Env.PyDict_SetItem(m, c, hc, L)
	a = m.M
	hd = mK
bK:
	he = 0
	if hd < he {
		ak = aF
		al = he
		am = L
		goto k
	}
	hf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hf {
		goto aP
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hg
	if hg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	bw = 83
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bi = bw
		goto m
	}
	hh = 0
	hi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[241])))
	mN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[190])))
	mO = m.Env.PyDict_SetItem(m, E, mM, mN)
	a = m.M
	if mO < hh {
		ak = bw
		al = hh
		am = E
		goto k
	}
	cW = 0
	hj = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[220])))
	mQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[242])))
	mR = m.Env.PyDict_SetItem(m, E, mP, mQ)
	a = m.M
	if mR < cW {
		ak = bw
		al = cW
		am = E
		goto k
	}
	bx = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[243])))
	mT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[215])))
	mU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[166])))
	mV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[244])))
	S = Fn6340(m, bx+823008, mS, mT, mU, mV)
	a = m.M
	if S == 0 {
		ak = bw
		al = cW
		am = E
		goto k
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = E
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	if by == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	mX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = m.G9
	mZ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[227])))
	if mX != mY {
		goto bL
	}
	m0 = m.Env.PyDict_SetItem(m, c, hk, S)
	a = m.M
	hl = m0
bM:
	hm = 0
	if hl < hm {
		i = S
		j = bw
		k = hm
		l = c
		n = f
		o = g
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hn {
		goto aQ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ho
	if ho != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	b9 = 93
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		bi = b9
		goto m
	}
	cX = 0
	hp = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[220])))
	m3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[209])))
	m4 = m.Env.PyDict_SetItem(m, T, m2, m3)
	a = m.M
	if m4 < cX {
		i = T
		j = b9
		k = cX
		l = c
		n = f
		o = g
		goto b
	}
	bz = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[245])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[215])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[166])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[246])))
	U = Fn6340(m, bz+823024, m5, m6, m7, m8)
	a = m.M
	if U == 0 {
		i = T
		j = b9
		k = cX
		l = c
		n = f
		o = g
		goto b
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bA + 1
	if bA == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nb = m.G9
	nc = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[247])))
	if na != nb {
		goto bN
	}
	nd = m.Env.PyDict_SetItem(m, c, hq, U)
	a = m.M
	hr = nd
bO:
	hs = 0
	if hr < hs {
		ak = b9
		al = hs
		am = U
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ht {
		goto aR
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	bB = 96
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		bi = bB
		goto m
	}
	hv = 0
	hw = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[241])))
	ng = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[190])))
	nh = m.Env.PyDict_SetItem(m, F, nf, ng)
	a = m.M
	if nh < hv {
		ak = bB
		al = hv
		am = F
		goto k
	}
	cY = 0
	hx = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[220])))
	nj = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[242])))
	nk = m.Env.PyDict_SetItem(m, F, ni, nj)
	a = m.M
	if nk < cY {
		ak = bB
		al = cY
		am = F
		goto k
	}
	bC = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[248])))
	nm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[215])))
	nn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[166])))
	no = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[249])))
	V = Fn6340(m, bC+823040, nl, nm, nn, no)
	a = m.M
	if V == 0 {
		ak = bB
		al = cY
		am = F
		goto k
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = F
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bD + 1
	if bD == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = m.G9
	ns = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[236])))
	if nq != nr {
		goto bP
	}
	nt = m.Env.PyDict_SetItem(m, c, hy, V)
	a = m.M
	hz = nt
bQ:
	hA = 0
	if hz < hA {
		i = V
		j = bB
		k = hA
		l = c
		n = f
		o = g
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hB {
		goto aS
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hC
	if hC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	bE = 99
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		bi = bE
		goto m
	}
	cZ = 0
	hD = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[220])))
	nw = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[250])))
	nx = m.Env.PyDict_SetItem(m, W, nv, nw)
	a = m.M
	if nx < cZ {
		an = bE
		ao = W
		ap = cZ
		aq = c
		ar = f
		as = g
		goto j
	}
	bF = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[251])))
	nz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[215])))
	nA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[166])))
	nB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[252])))
	aG = Fn6340(m, bF+823056, ny, nz, nA, nB)
	a = m.M
	if aG == 0 {
		an = bE
		ao = W
		ap = cZ
		aq = c
		ar = f
		as = g
		goto j
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = W
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
	if bG == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hE
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = Fn6342(m, nE, b+52, -2147483647)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	if aH != 0 {
		goto bR
	}
	an = bE
	ao = 0
	ap = hE
	aq = c
	ar = f
	as = g
	goto j
m:
	ia = 0
	an = bi
	ao = ia
	ap = ia
	aq = c
	ar = f
	as = g
	goto j
bJ:
	mL = m.Env.PyObject_SetItem(m, c, hc, L)
	a = m.M
	hd = mL
	goto bK
k:
	h9 = 0
	ad = h9
	ae = ak
	af = h9
	ag = al
	ah = c
	N = f
	ai = am
	aj = g
	goto i
bL:
	m1 = m.Env.PyObject_SetItem(m, c, hk, S)
	a = m.M
	hl = m1
	goto bM
bN:
	ne = m.Env.PyObject_SetItem(m, c, hq, U)
	a = m.M
	hr = ne
	goto bO
bP:
	nu = m.Env.PyObject_SetItem(m, c, hy, V)
	a = m.M
	hz = nu
	goto bQ
bR:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G9
	nH = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[254])))
	if nF != nG {
		goto bS
	}
	nI = m.Env.PyDict_SetItem(m, c, hH, aH)
	a = m.M
	hI = nI
bT:
	hJ = 0
	if hI < hJ {
		i = aH
		j = bE
		k = hJ
		l = c
		n = f
		o = g
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hK {
		goto aU
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hL
	if hL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	bH = 103
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		bi = bH
		goto m
	}
	hM = 0
	hN = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[255])))
	nL = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[242])))
	nM = m.Env.PyDict_SetItem(m, G, nK, nL)
	a = m.M
	if nM < hM {
		i = G
		j = bH
		k = hM
		l = c
		n = f
		o = g
		goto b
	}
	c0 = 0
	hO = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[220])))
	nO = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[242])))
	nP = m.Env.PyDict_SetItem(m, G, nN, nO)
	a = m.M
	if nP < c0 {
		i = G
		j = bH
		k = c0
		l = c
		n = f
		o = g
		goto b
	}
	bI = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[256])))
	nR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[215])))
	nS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166])))
	nT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[257])))
	X = Fn6340(m, bI+823072, nQ, nR, nS, nT)
	a = m.M
	if X == 0 {
		i = G
		j = bH
		k = c0
		l = c
		n = f
		o = g
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = G
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
	if bJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nW = m.G9
	nX = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[231])))
	if nV != nW {
		goto bU
	}
	nY = m.Env.PyDict_SetItem(m, c, hP, X)
	a = m.M
	hQ = nY
bV:
	hR = 0
	if hR <= hQ {
		goto bW
	}
	an = bH
	ao = hR
	ap = X
	aq = c
	ar = f
	as = g
	goto j
bS:
	nJ = m.Env.PyObject_SetItem(m, c, hH, aH)
	a = m.M
	hI = nJ
	goto bT
bU:
	nZ = m.Env.PyObject_SetItem(m, c, hP, X)
	a = m.M
	hQ = nZ
	goto bV
bW:
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aV:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[232])))
	aI = Fn6341(m, g, n1, f, c)
	a = m.M
	if aI == 0 {
		hU = 0
		an = 66
		ao = hU
		ap = hU
		aq = c
		ar = f
		as = g
		goto j
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	hV = 0
	hW = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[166])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[232])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, aI)
	a = m.M
	if !(hV <= n5) {
		an = 66
		ao = hV
		ap = aI
		aq = c
		ar = f
		as = g
		goto j
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hZ {
		goto aX
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h0
	if h0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	h1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h1 {
		goto aY
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h2
	if h2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aY:
	h3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h3 {
		goto aZ
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	if h4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		goto e
	}
	h5 = 0
	h6 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[166])))
	n7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[258])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, bh)
	a = m.M
	if !(h5 <= n8) {
		aJ = 1
		aK = h5
		aL = bh
		goto l
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h7 {
		goto h
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h8
	if h8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
a4:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og != 0 {
		goto h
	}
	oh = m.G1
	oi = m.G3
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	m.Env.PyErr_SetString(m, oj, oh+70140)
	a = m.M
	goto h
a6:
	iT = 0
	goto a7
}
